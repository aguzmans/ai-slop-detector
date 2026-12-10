package slop

import (
	"fmt"
	"regexp"
	"strings"
)

// StyleIssue represents a detected style problem with enough context for
// a surgical LLM fix — count, a capped list of example matches, and a
// human-readable description of what to replace with what.
type StyleIssue struct {
	Count       int
	Examples    []string // up to maxStyleExamples deduplicated matches
	Description string   // e.g. "negation-then-affirmation pattern used 2 time(s)"
	Instruction string   // one-line fix directive for the enhance prompt
}

// maxStyleExamples is the number of example matches surfaced to the LLM.
// Enough to locate every instance in a typical post; more would bloat the prompt.
const maxStyleExamples = 5

// stripCodeBlocks removes <pre> and <code> blocks from HTML so style
// detectors do not flag code comments or code samples as prose issues.
// Exported so it can be reused by tests and other packages.
func StripCodeBlocks(content string) string {
	s := reStripPre.ReplaceAllString(content, "")
	return reStripCode.ReplaceAllString(s, "")
}

var (
	reStripPre  = regexp.MustCompile(`(?s)<pre[^>]*>.*?</pre>`)
	reStripCode = regexp.MustCompile(`(?s)<code[^>]*>.*?</code>`)
)

// [SPEC-152] DetectNegationAffirmation finds the negation-then-affirmation
// AI-tell across its surface variants — "X is not Y. It is Z." (pronoun+copula),
// "The question is not A. The question is B." (restated subject), "X is not
// whether A. X is how B." (interrogative reframe), and "X does not need A. It
// does need B." (verb negation). Each variant has its own matcher in utils.go;
// negationAffirmationSpans aggregates and de-overlaps them. Code blocks are
// excluded before matching.
func DetectNegationAffirmation(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	spans := negationAffirmationSpans(plain)
	count := len(spans)
	if count == 0 {
		return StyleIssue{}
	}
	matches := make([]string, 0, count)
	for _, s := range spans {
		matches = append(matches, plain[s.start:s.end])
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"negation-then-affirmation pattern used %d time(s) (e.g., 'X is not Y. It is Z.' / 'X is no longer Y. It is Z.' / 'The question is not A. The question is B.' / 'X does not need A. It does need B.')",
			count,
		),
		Instruction: "drop the negation clause and state the affirmation directly " +
			"(BAD: 'The system is not a database. It is a cache.' → GOOD: 'The system is a cache.'; " +
			"BAD: 'The supply chain is no longer the story of one bottleneck. It is a map of four pressure points.' → GOOD: 'The supply chain now spans four pressure points.'; " +
			"BAD: 'The question is not whether X. The question is how much Y.' → GOOD: 'The question is how much Y.')",
	}
}

// [SPEC-079] DetectNotOnlyButAlso finds the additive AI-tell
// "not only X but also Y" / "not only X but Y" pattern — cousin of
// DetectNegationAffirmation's contrastive shape. The motivating case
// is the SpaceX post sentence "SpaceX is not only scaling the
// constellation to new heights ... but is also integrating ...".
// Code blocks are excluded so example prose inside <code> doesn't fire.
func DetectNotOnlyButAlso(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := NotOnlyButAlsoRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"'not only ... but also' pattern used %d time(s) (e.g., 'X is not only A but also B.')",
			count,
		),
		Instruction: "drop the 'not only ... but also' framing and state both clauses directly " +
			"(BAD: 'X is not only A but also B.' → GOOD: 'X is A and B.' or 'X does A. It also does B.')",
	}
}

// DetectAISlopWords finds high-frequency AI-slop vocabulary: "elevated",
// "demonstrates/demonstrating/demonstration", "whereas".
// Code blocks are excluded.
func DetectAISlopWords(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := slopVocabRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"AI-slop vocabulary used %d time(s) ('elevated', 'demonstrates', 'whereas')",
			count,
		),
		Instruction: "replace each flagged word with a plainer alternative in-place " +
			"('elevated'→'raised'/'increased', 'demonstrates'→'shows'/'is', " +
			"'demonstrating'→'showing', 'demonstration'→'example'/'proof', 'whereas'→'while'/'but')",
	}
}

// DetectVerbSubstitutions finds "stands as / serves as / acts as" patterns
// used in place of the plain verb "is" or "works as".
// Code blocks are excluded.
func DetectVerbSubstitutions(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := verbSubstitutionRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"verb substitution used %d time(s) (e.g., 'stands as', 'serves as', 'acts as')",
			count,
		),
		Instruction: "replace each flagged phrase with the plain verb " +
			"('stands as'→'is', 'serves as'→'is'/'works as', 'acts as'→'is'/'works as')",
	}
}

// DetectBegsTheQuestion finds misuse of "begs the question" to mean
// "raises the question".
func DetectBegsTheQuestion(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := beggingTheQuestionRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:       count,
		Examples:    examples,
		Description: fmt.Sprintf("'begs the question' misused %d time(s)", count),
		Instruction: "replace 'begs the question' with 'raises the question' or 'invites the question'",
	}
}

// StylePoints returns the quality-score penalty for a StyleIssue, applying
// the same per-occurrence rate and cap used in AnalyzeContentQuality.
// This lets callers compute expected point loss without re-running the scorer.
func StylePoints(issue StyleIssue, perOccurrence, cap int) int {
	if issue.Count == 0 {
		return 0
	}
	p := issue.Count * perOccurrence
	if p > cap {
		return cap
	}
	return p
}

// DetectFluffPhrases finds high-confidence AI-tell filler phrases ("in the world
// of", "it's worth noting", "delve into", "utilize", etc.) that add no
// informational value. Definitive and probable tiers are reported together as
// one StyleIssue so the fix instruction is a single block in the prompt.
// Code blocks are excluded. [SPEC-010]
func DetectFluffPhrases(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	defMatches := definitiveFluffRe.FindAllString(plain, -1)
	probMatches := probableFluffRe.FindAllString(plain, -1)
	all := append(defMatches, probMatches...)
	count := len(all)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(all, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"filler/fluff phrases used %d time(s) (e.g., 'in the world of', 'it's worth noting', 'delve into', 'utilize')",
			count,
		),
		Instruction: "delete or rewrite each flagged phrase: remove filler openers entirely, " +
			"replace 'in order to' with 'to', 'utilize' with 'use', 'leverage' with 'use', " +
			"'delve/dive deep into' with the plain verb (e.g., 'explore', 'cover', 'examine')",
	}
}

// DetectCorporateJargon finds enterprise-marketing vocabulary that sounds
// impressive and names no measurable thing ("robust", "seamless", "empower",
// "unlock", "streamline", "best practices"). It is the adjective/verb layer
// that survives DetectFluffPhrases. Code blocks are excluded.
func DetectCorporateJargon(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := corporateJargonRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"marketing jargon used %d time(s) ('robust', 'seamless', 'empower', 'unlock')",
			count,
		),
		Instruction: "replace each flagged word with the concrete, measurable claim it is standing in for: " +
			"'robust'→the failure it survives, 'seamless'→the step the user skips, " +
			"'empower'/'unlock'→what the user can now do, 'streamline'→which step disappeared",
	}
}

// DetectSignpostAdverbs finds sentence-opening signpost adverbs ("Moreover,",
// "Furthermore,", "Notably,") anywhere in the text, not only at the start of
// an attribution paragraph. Code blocks are excluded.
func DetectSignpostAdverbs(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := signpostAdverbRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"signpost adverb used %d time(s) ('Moreover,', 'Furthermore,', 'Notably,')",
			count,
		),
		Instruction: "delete the signpost and connect the sentences by their content; " +
			"if the second sentence adds a separate fact, start a new sentence with that fact",
	}
}

// DetectAnnouncementHype finds launch-post affect that names no fact
// ("we're excited to share", "thrilled to announce") and the empty
// "the landscape is shifting" framing. Code blocks are excluded.
func DetectAnnouncementHype(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := announcementHypeRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"announcement hype used %d time(s) ('excited to share', 'the landscape is shifting')",
			count,
		),
		Instruction: "replace the affect with the fact it is covering: what shipped, for whom, and what changes",
	}
}

// DetectRhetoricalQAndA finds the "question-then-its-own-answer" AI-tell:
// a short question followed by a short self-answer ("John? Who's John?"
// or "Is X important? Yes."). The pattern is heavily used in AI-generated
// "engaging" prose; readers experience it as smarmy filler.
//
// Heuristic: question (max 80 chars, max 12 words) followed by a short
// reply (max 60 chars, max 10 words) ending in . ! or ?. Code blocks are
// excluded. False-positive guard: skips matches where the answer starts
// with a coordinating conjunction or a participle ("Because...", "Since...",
// "Thinking..."), which usually indicate continued discourse rather than
// a self-answer.
func DetectRhetoricalQAndA(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	all := rhetoricalQARe.FindAllString(plain, -1)
	matches := make([]string, 0, len(all))
	for _, m := range all {
		if rhetoricalQAFalsePositive(m) {
			continue
		}
		matches = append(matches, m)
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"rhetorical question-then-answer pattern used %d time(s) (e.g., 'John? Who's John?' or 'Why does this matter? It...')",
			count,
		),
		Instruction: "delete the question and state the point directly. " +
			"Self-answered questions are filler — the reader does not need to be quizzed before being told.",
	}
}

func rhetoricalQAFalsePositive(match string) bool {
	// Skip the answer-portion starting with a discourse connector that
	// typically signals continued exposition rather than a curt reply.
	lower := strings.ToLower(strings.TrimSpace(match))
	// Find the position of the `?` and look at the first content word
	// after it.
	q := strings.Index(lower, "?")
	if q < 0 {
		return true
	}
	after := strings.TrimSpace(lower[q+1:])
	for _, prefix := range []string{
		"because ", "since ", "thinking ", "considering ", "given ",
		"when ", "while ", "if ", "after ", "before ",
	} {
		if strings.HasPrefix(after, prefix) {
			return true
		}
	}
	return false
}

// DetectDramaticFragment finds "broetry" / dramatic-fragment paragraphs —
// standalone <p> tags containing four or fewer prose words. AI-generated
// content reaches for them as manufactured emphasis (e.g. "And then.\n"
// "Everything changed."). They survive as fake punch lines that no
// human writer would leave in.
//
// False-positive guards (do NOT flag):
//   - <p> containing any non-emphasis tag (img, figure, br, etc.)
//   - <p> that's actually inside <figure> / <table> / <nav> wrapping
//   - <p> with the .has-* / wp-block-* class (deliberate WP widgets)
//   - <p> that's a colon-terminated lead-in to a list (e.g. "Examples:")
func DetectDramaticFragment(content string) StyleIssue {
	// Strip code blocks first; <pre>/<code> never qualify.
	plain := StripCodeBlocks(content)

	// Walk <p>...</p> blocks. Skip ones inside <figure>/<nav>/<table>/<aside>.
	masked := dramaticFragmentSkipWrapperRe.ReplaceAllString(plain, "")

	all := dramaticFragmentParaRe.FindAllStringSubmatch(masked, -1)
	matches := make([]string, 0, len(all))
	for _, m := range all {
		body := strings.TrimSpace(m[1])
		// Skip <p> with WP-widget classes — those are deliberate UI elements.
		if strings.Contains(m[0], "wp-block-") || strings.Contains(m[0], "has-") {
			continue
		}
		// Skip if body contains any HTML tag other than <strong>/<em>/<b>/<i>/<a>.
		if dramaticFragmentNonProseTagRe.MatchString(body) {
			continue
		}
		// Strip inline tags to get plain text for word counting.
		text := dramaticFragmentInlineStripRe.ReplaceAllString(body, "")
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		// Skip colon-terminated lead-ins ("Examples:", "Note:" etc.).
		if strings.HasSuffix(text, ":") {
			continue
		}
		wordCount := len(strings.Fields(text))
		if wordCount == 0 || wordCount > 4 {
			continue
		}
		// Skip pure attribution / date paragraphs ("Updated 2026-05-12").
		if dramaticFragmentDateRe.MatchString(text) {
			continue
		}
		matches = append(matches, text)
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"broetry-style dramatic fragment used %d time(s) (≤4-word standalone paragraph for manufactured emphasis)",
			count,
		),
		Instruction: "merge the short paragraph into the surrounding text, or expand it into a full thought. " +
			"Drop the manufactured pause.",
	}
}

// DetectStaccatoBurst finds runs of 5+ consecutive short sentences
// (≤8 words each) that read as a rapid-fire AI rhythm. Real expert prose
// varies sentence length; AI defaults to staccato when it's trying to
// sound punchy.
//
// Heuristic: split paragraphs into sentences (period/question/exclaim
// terminator) and slide a window: any window of 5 consecutive sentences
// where ALL are ≤8 words is one offense. Counts overlapping windows
// once per unique starting sentence.
func DetectStaccatoBurst(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	// Process per-paragraph so staccato runs can't span unrelated
	// sections accidentally.
	paragraphs := staccatoParaSplitRe.Split(plain, -1)
	var matches []string
	for _, para := range paragraphs {
		// Strip remaining tags.
		text := dramaticFragmentInlineStripRe.ReplaceAllString(para, "")
		text = staccatoNonProseTagRe.ReplaceAllString(text, "")
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		sentences := staccatoSentenceSplitRe.Split(text, -1)
		short := 0
		burstStart := -1
		for i, s := range sentences {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			wc := len(strings.Fields(s))
			if wc > 0 && wc <= 8 {
				if short == 0 {
					burstStart = i
				}
				short++
				if short == 5 {
					// Capture the burst for the example list.
					end := i
					if end >= len(sentences) {
						end = len(sentences) - 1
					}
					exampleParts := sentences[burstStart : end+1]
					matches = append(matches, strings.TrimSpace(strings.Join(exampleParts, ". ")))
				}
			} else {
				short = 0
				burstStart = -1
			}
		}
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"staccato burst used %d time(s) (5+ consecutive sentences of ≤8 words each — AI rapid-fire rhythm)",
			count,
		),
		Instruction: "vary the rhythm — combine adjacent short sentences with conjunctions, " +
			"or expand at least one of them with a concrete detail. Aim for a mix of short and medium-length sentences.",
	}
}

// DetectShortDramaticRun finds clipped runs of three or four short
// declaratives — the manufactured-emphasis rhythm that staccato_burst misses
// because it starts at five sentences. The motivating case was an article
// opening: "The statement is real. The paper is real. The break is not."
//
// Precision guards:
//   - A three-sentence run in the lead fires on a repeated predicate or a
//     negation; a four-sentence lead run also fires when every sentence is
//     at most six words.
//   - In the body, three sentences need both a repeated predicate and a
//     negation; four need either.
//   - Five-sentence runs are left to staccato_burst, so the two detectors do
//     not double-count the same run.
func DetectShortDramaticRun(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	paragraphs := staccatoParaSplitRe.Split(plain, -1)
	var matches []string
	paraIndex := 0
	for _, para := range paragraphs {
		text := dramaticFragmentInlineStripRe.ReplaceAllString(para, "")
		text = staccatoNonProseTagRe.ReplaceAllString(text, "")
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		lead := paraIndex < 3
		paraIndex++

		sentences := staccatoSentenceSplitRe.Split(text, -1)
		for i := 0; i < len(sentences); {
			matched := false
			for _, n := range []int{4, 3} {
				if i+n > len(sentences) {
					continue
				}
				run := sentences[i : i+n]
				for k := range run {
					run[k] = strings.TrimSpace(run[k])
				}
				// Five or more short sentences belong to staccato_burst.
				if shortDramaticInsideFiveRun(sentences, i, i+n) {
					continue
				}
				if shortDramaticRun(run, lead) {
					matches = append(matches, strings.Join(run, ". "))
					i += n
					matched = true
					break
				}
			}
			if !matched {
				i++
			}
		}
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"short dramatic sentence run used %d time(s) (3-4 consecutive sentences with at least two ≤8 words, often with a repeated predicate or a closing negation — clipped AI emphasis)",
			count,
		),
		Instruction: "merge the run into one or two complete sentences, or give each sentence a concrete detail. " +
			"Do not stack short declaratives for emphasis, especially in the opening.",
	}
}

// shortDramaticRun decides whether one 3-4 sentence run is the manufactured
// emphasis shape rather than ordinary concise prose.
func shortDramaticRun(sentences []string, lead bool) bool {
	negation := false
	allVeryShort := true
	shortCount := 0
	negationOpeners := 0
	for _, s := range sentences {
		if shortDramaticNegRe.MatchString(s) {
			negation = true
		}
		if shortDramaticNegOpenerRe.MatchString(s) {
			negationOpeners++
		}
		if shortDramaticWordCount(s) > 6 {
			allVeryShort = false
		}
		if shortDramaticWordCount(s) <= 8 {
			shortCount++
		}
	}
	repeated := shortDramaticRepeatedPredicate(sentences)
	switch len(sentences) {
	case 3:
		if shortCount < 2 {
			return false
		}
		// A two-short-plus-long window is only the negative quick-fire shape
		// when at least two sentences open with a negation. One "not" buried
		// in a long sentence is ordinary prose.
		if shortCount == 2 {
			return negationOpeners >= 2
		}
		if lead {
			return negation || repeated
		}
		return negation && repeated
	case 4:
		if shortCount < 2 {
			return false
		}
		if shortCount < 4 {
			return negationOpeners >= 2 || repeated
		}
		return negation || repeated || (lead && allVeryShort)
	}
	return false
}

// shortDramaticInsideFiveRun reports whether the window sits inside a run of
// five or more consecutive short sentences, which staccato_burst owns.
func shortDramaticInsideFiveRun(sentences []string, start, end int) bool {
	left, right := start, end
	for left > 0 {
		wc := shortDramaticWordCount(strings.TrimSpace(sentences[left-1]))
		if wc == 0 || wc > 8 {
			break
		}
		left--
	}
	for right < len(sentences) {
		wc := shortDramaticWordCount(strings.TrimSpace(sentences[right]))
		if wc == 0 || wc > 8 {
			break
		}
		right++
	}
	return right-left >= 5
}

// shortDramaticWordCount counts word-like tokens; punctuation and HTML tags
// have already been stripped by the caller.
func shortDramaticWordCount(s string) int {
	return len(shortDramaticWordRe.FindAllString(s, -1))
}

// shortDramaticRepeatedPredicate reports whether two sentences in the run
// share a predicate bigram ("is real", "was clear", "does work"). Requiring a
// predicate word keeps a repeated subject ("The cat... The cat...") from
// firing on its own.
func shortDramaticRepeatedPredicate(sentences []string) bool {
	counts := make(map[string]int)
	for _, s := range sentences {
		words := shortDramaticWordRe.FindAllString(strings.ToLower(s), -1)
		seen := make(map[string]bool)
		for i := 0; i+1 < len(words); i++ {
			if !shortDramaticPredicateWords[words[i]] && !shortDramaticPredicateWords[words[i+1]] {
				continue
			}
			bg := words[i] + " " + words[i+1]
			if seen[bg] {
				continue
			}
			seen[bg] = true
			counts[bg]++
		}
	}
	for _, n := range counts {
		if n >= 2 {
			return true
		}
	}
	return false
}

// DetectCommaSplice finds two independent clauses joined by only a comma —
// the asyndeton that makes AI prose read as disconnected staccato:
// "The token meter climbs, the ticket sits untouched." It is deliberately
// conservative: both sides need a subject-like opener and a finite verb, and
// the second side must not start with a conjunction or relative pronoun.
func DetectCommaSplice(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	paragraphs := staccatoParaSplitRe.Split(plain, -1)
	var matches []string
	for _, para := range paragraphs {
		text := dramaticFragmentInlineStripRe.ReplaceAllString(para, "")
		text = staccatoNonProseTagRe.ReplaceAllString(text, "")
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		for _, sentence := range staccatoSentenceSplitRe.Split(text, -1) {
			sentence = strings.TrimSpace(sentence)
			if !strings.Contains(sentence, ",") {
				continue
			}
			segs := strings.Split(sentence, ",")
			for i := 0; i+1 < len(segs); i++ {
				a := strings.TrimSpace(segs[i])
				b := strings.TrimSpace(segs[i+1])
				if commaSpliceConnector(b) || !commaSpliceClause(a) || !commaSpliceClause(b) {
					continue
				}
				matches = append(matches, a+", "+b)
			}
		}
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"comma-spliced clauses used %d time(s) (two independent clauses joined by a comma with no conjunction)",
			count,
		),
		Instruction: "name the relationship between the clauses (while, but, because, so, whereas) " +
			"or split them into separate sentences; do not default to \"and\".",
	}
}

func commaSpliceConnector(seg string) bool {
	fields := strings.Fields(seg)
	if len(fields) == 0 {
		return true
	}
	first := strings.ToLower(strings.Trim(fields[0], `.,;:!?"'()[]`))
	return commaSpliceConnectors[first]
}

func commaSpliceClause(seg string) bool {
	seg = strings.TrimSpace(strings.Trim(seg, `"'()[]`))
	if seg == "" {
		return false
	}
	fields := strings.Fields(seg)
	if len(fields) < 3 {
		return false
	}
	first := strings.ToLower(strings.Trim(fields[0], `.,;:!?"'()[]`))
	if !commaSpliceSubjects[first] {
		return false
	}
	for i := 1; i < len(fields); i++ {
		w := strings.ToLower(strings.Trim(fields[i], `.,;:!?"'()[]`))
		if w == "" {
			continue
		}
		if commaSpliceVerbs[w] {
			return true
		}
		if strings.HasSuffix(w, "ed") && len(w) > 3 {
			return true
		}
	}
	return false
}

var (
	commaSpliceSubjects = map[string]bool{
		"the": true, "a": true, "an": true, "it": true, "this": true, "that": true,
		"these": true, "those": true, "they": true, "we": true, "you": true,
		"he": true, "she": true, "i": true,
	}
	commaSpliceConnectors = map[string]bool{
		"and": true, "but": true, "or": true, "nor": true, "for": true, "so": true,
		"yet": true, "while": true, "whereas": true, "although": true, "though": true,
		"because": true, "since": true, "as": true, "when": true, "if": true,
		"unless": true, "after": true, "before": true, "until": true, "which": true,
		"who": true, "whom": true, "whose": true, "that": true, "where": true,
		"then": true, "however": true, "therefore": true, "thus": true,
		"instead": true, "rather": true, "plus": true, "also": true, "still": true,
		"meanwhile": true,
	}
	commaSpliceVerbs = map[string]bool{
		"is": true, "are": true, "was": true, "were": true, "be": true, "been": true,
		"has": true, "have": true, "had": true, "does": true, "do": true, "did": true,
		"can": true, "could": true, "will": true, "would": true, "shall": true,
		"should": true, "may": true, "might": true, "must": true,
		"got": true, "ran": true, "went": true, "saw": true, "took": true,
		"gave": true, "made": true, "knew": true, "said": true, "told": true,
		"climbs": true, "sits": true, "shows": true, "gets": true, "calls": true,
		"starts": true, "re-plans": true, "runs": true, "works": true, "needs": true,
		"makes": true, "takes": true, "gives": true, "keeps": true, "holds": true,
		"moves": true, "grows": true, "drops": true, "rises": true, "falls": true,
		"adds": true, "cuts": true, "sets": true, "puts": true, "sends": true,
		"reads": true, "writes": true, "sees": true, "finds": true, "thinks": true,
		"knows": true, "says": true, "tells": true, "wants": true, "uses": true,
		"tries": true, "goes": true, "comes": true, "becomes": true, "remains": true,
		"stays": true, "appears": true, "seems": true, "looks": true, "feels": true,
		"sounds": true, "means": true, "matters": true, "helps": true, "hurts": true,
		"costs": true, "pays": true, "saves": true, "spends": true, "builds": true,
		"breaks": true, "fixes": true, "changes": true, "turns": true, "returns": true,
		"follows": true, "leads": true, "leaves": true, "opens": true, "closes": true,
		"stops": true, "ends": true, "continues": true, "includes": true,
		"contains": true, "covers": true, "reaches": true, "passes": true,
		"fails": true, "succeeds": true, "wins": true, "loses": true, "exists": true,
		"lives": true, "dies": true,
	}
)

// Regexes for the new SPEC-038 detectors. Declared at file scope so they
// compile once at package init.
var (
	// Rhetorical Q&A — capital-letter start (lower bound for catching
	// sentence-initial questions), 4-80 char question body, then short
	// 1-60 char answer ending in . ! or ?. Anchored to <p> end OR sentence
	// terminator so we don't span across paragraphs.
	rhetoricalQARe = regexp.MustCompile(`[A-Z][^.?!\n<>]{3,80}\?\s+[A-Z][^.?!\n<>]{1,60}[.!?]`)

	// Dramatic fragment — a <p>...</p> block. Captures the inner body.
	// Non-greedy, no line spanning.
	dramaticFragmentParaRe = regexp.MustCompile(`(?s)<p\b[^>]*>(.*?)</p>`)

	// Wrappers around <p> that signal it's NOT prose flow — figure
	// captions, navigation lists, tables, asides. Mask these whole
	// blocks before walking <p>.
	dramaticFragmentSkipWrapperRe = regexp.MustCompile(`(?s)<(?:figure|figcaption|nav|table|aside|blockquote|footer|header)\b[^>]*>.*?</(?:figure|figcaption|nav|table|aside|blockquote|footer|header)>`)

	// Any opening tag that ISN'T one of the safe inline-emphasis tags.
	// Used to skip <p> blocks containing images, line breaks, links to
	// images, etc.
	dramaticFragmentNonProseTagRe = regexp.MustCompile(`<(?:img|figure|figcaption|br|hr|nav|table|aside|video|audio|iframe|svg|button|input|select|ul|ol|li|h1|h2|h3|h4|h5|h6)\b`)

	// Inline emphasis tags allowed to remain — stripped to get plain text
	// word count without losing the content.
	dramaticFragmentInlineStripRe = regexp.MustCompile(`</?(?:strong|em|b|i|a|span|code|small|sub|sup|u|mark)\b[^>]*>`)

	// Pure attribution / date / signature patterns that shouldn't flag.
	dramaticFragmentDateRe = regexp.MustCompile(`^(?:Updated|Posted|By|Published|©)\b|^\d{4}[-/]\d{1,2}[-/]\d{1,2}`)

	// Staccato burst — split content into "paragraphs" by either <p>
	// tags or double newlines, so a burst is bounded to one logical
	// paragraph (we don't want lists to inflate sentence counts).
	staccatoParaSplitRe = regexp.MustCompile(`(?:</?p\b[^>]*>|\n\n+)`)

	// Strip remaining block tags inside a paragraph (h2/h3/li slipping
	// through if the input is malformed HTML).
	staccatoNonProseTagRe = regexp.MustCompile(`<[^>]+>`)

	// Sentence split — period, exclaim, or question followed by space
	// or end of string. Leaves the terminator behind, which is fine for
	// word counting on each split chunk.
	staccatoSentenceSplitRe = regexp.MustCompile(`[.!?]\s+`)

	// Short-dramatic run — word tokens, negation cues, and the predicate
	// vocabulary used to decide whether a 3-4 sentence run is manufactured
	// emphasis rather than ordinary concise prose.
	shortDramaticWordRe      = regexp.MustCompile(`[A-Za-z0-9][A-Za-z0-9’'-]*`)
	shortDramaticNegRe       = regexp.MustCompile(`(?i)\b(?:is|are|was|were|does|do|did|has|have|had|can|could|will|would|should|must)\s+not\b|\b(?:never|no|none|nobody|nothing)\b`)
	shortDramaticNegOpenerRe = regexp.MustCompile(`(?i)^\s*(?:no|not|none|nobody|nothing|never)\b`)
)

// shortDramaticPredicateWords is deliberately a verb/copula set: a repeated
// bigram only counts as a repeated predicate when one side is in this map.
var shortDramaticPredicateWords = map[string]bool{
	"is": true, "are": true, "was": true, "were": true, "be": true, "been": true, "being": true,
	"has": true, "have": true, "had": true, "does": true, "do": true, "did": true,
	"can": true, "could": true, "will": true, "would": true, "should": true, "must": true,
	"may": true, "might": true, "seems": true, "seem": true, "looks": true, "look": true,
	"feels": true, "feel": true, "becomes": true, "become": true, "means": true, "mean": true,
	"shows": true, "show": true, "proves": true, "prove": true,
}

// DetectCapabilityToOutcome [SPEC-040] finds the pattern where the post
// takes a real malware/attack CAPABILITY documented in research and
// inflates it to a confirmed OUTCOME, especially when paired with a
// quantifier. Real failure: post 17840 said "thousands of developer
// credentials stolen" — the malware ATTEMPTED to harvest credentials
// (capability, sourced), but no source confirmed the theft (outcome),
// let alone "thousands" (quantifier).
//
// Heuristic: match sentences containing
//
//	(quantifier_phrase) (sensitive_noun) ... (past_tense_outcome_verb)
//
// within a window of ~10 words. The quantifier+noun+verb triple is the
// load-bearing pattern; isolated past-tense outcome verbs ("X was
// breached" without a quantifier) pass through. The detector flags;
// the enhance step asks the LLM to either cite a source for the
// quantified outcome or hedge to "attempted to <infinitive>".
func DetectCapabilityToOutcome(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	var all []string
	for _, re := range capabilityToOutcomePatterns {
		all = append(all, re.FindAllString(plain, -1)...)
	}
	count := len(all)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(all, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"capability-to-outcome inflation: %d instance(s) of (quantifier + sensitive noun + past-tense outcome) "+
				"that the post may not have a source for (e.g., 'thousands of credentials stolen')",
			count,
		),
		Instruction: "for each flagged sentence: either (a) include an <a href> in the SAME paragraph that " +
			"explicitly confirms the quantified outcome from a primary source, OR (b) hedge to capability " +
			"framing — replace the past-tense verb with 'attempted to <infinitive>' and drop the quantifier. " +
			"Example: 'thousands of credentials stolen' → 'attempted to harvest credentials' (unless the source " +
			"explicitly quantifies the theft).",
	}
}

// capabilityToOutcomePatterns are the two phrasings the detector covers.
// Both fire on the (quantifier + sensitive-noun + past-tense-outcome) triple;
// what differs is whether the verb comes before or after the noun phrase.
//
// Quantifier phrases (the load-bearing trigger): thousands of, millions of,
// hundreds of, dozens of, many, several, countless, a wave of, an army of, etc.
// Sensitive nouns: credentials, tokens, keys, accounts, users, systems,
// machines, hosts, devices, records, passwords, secrets, sessions.
// Past-tense outcome verbs: stolen, leaked, exfiltrated, compromised,
// breached, drained, harvested, exposed, dumped, hijacked, extracted.
//
// Adjectives BETWEEN the quantifier and the noun are common ("thousands of
// developer credentials", "hundreds of GitHub tokens") — the regex allows
// up to 3 intervening word tokens.
//
// Up to ~80 chars between the noun and the verb so patterns like
// "thousands of credentials were silently exfiltrated" still match.
// Non-greedy on the gap; sentence terminators (. ! ?) break the match
// so we don't span across sentences.
var capabilityToOutcomePatterns = []*regexp.Regexp{
	// Pattern A: quantifier + (adjective)* + sensitive-noun + ... + past-tense verb
	// Example: "thousands of developer credentials were stolen"
	regexp.MustCompile(`(?i)\b(?:thousands|millions|hundreds|dozens|tens of thousands|countless|an army of|a wave of|many|several)\s+(?:of\s+)?(?:[a-z][a-z'’-]+\s+){0,3}(?:credential|token|key|account|user|system|machine|host|device|record|password|secret|session)s?\b[^.!?\n]{0,80}\b(?:stolen|leaked|exfiltrat(?:ed|es|ing)|compromised|breached|drained|harvested|exposed|dumped|hijacked|extracted)\b`),
	// Pattern B: past-tense verb + quantifier + (adjective)* + sensitive-noun
	// Example: "attackers stole thousands of developer credentials"
	regexp.MustCompile(`(?i)\b(?:stole|leaked|exfiltrated|compromised|breached|drained|harvested|exposed|dumped|hijacked|extracted)\s+(?:thousands|millions|hundreds|dozens|tens of thousands|countless|an army of|a wave of|many|several)\s+(?:of\s+)?(?:[a-z][a-z'’-]+\s+){0,3}(?:credential|token|key|account|user|system|machine|host|device|record|password|secret|session)s?\b`),
}

// DetectUncitedAppealToAuthority [SPEC-045] flags appeal-to-authority
// phrases ("studies show", "research suggests", "experts say", etc.)
// that don't have a working <a href> link in the same paragraph.
//
// Real-world driver: post 17893 (AI-driven tech layoffs) lost -16 points
// for uncited appeal-to-authority claims. The AntiAITellRulesDetailed
// prompt block already tells the model not to do this; the deterministic
// detector here gives the enhance step concrete examples to fix.
//
// Heuristic:
//  1. Walk every <p>...</p>.
//  2. If the paragraph contains an appeal-to-authority phrase
//     ("studies show", "research suggests", "the report finds",
//     "experts say", "according to studies", "data shows", etc.)
//     AND does NOT contain at least one <a href> link, flag it.
//  3. <a href> to ANY URL counts — the model is supposed to drop the
//     framing or add a real link; this gate doesn't validate the link's
//     relevance (that's SPEC-029's job).
func DetectUncitedAppealToAuthority(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	var matches []string
	for _, m := range appealToAuthorityParaRe.FindAllStringSubmatch(plain, -1) {
		if len(m) < 2 {
			continue
		}
		paraBody := m[1]
		if strings.Contains(strings.ToLower(paraBody), "<a ") {
			// Has at least one link; passes the gate. We don't try to
			// match the link to the specific authority phrase — that's
			// too brittle to do reliably with regex.
			continue
		}
		// Check each authority phrase against the paragraph body.
		lower := strings.ToLower(paraBody)
		for _, phrase := range appealToAuthorityPhrases {
			if strings.Contains(lower, phrase) {
				// Capture the appeal phrase in context for the enhance
				// instruction.
				if idx := strings.Index(lower, phrase); idx >= 0 {
					start := idx - 20
					if start < 0 {
						start = 0
					}
					end := idx + len(phrase) + 60
					if end > len(paraBody) {
						end = len(paraBody)
					}
					matches = append(matches, strings.TrimSpace(paraBody[start:end]))
				}
				break // one flag per paragraph; don't multi-count phrases in the same para
			}
		}
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"uncited appeal-to-authority used %d time(s) (e.g., 'studies show' / 'experts say' / 'the report finds') with no <a href> in the same paragraph",
			count,
		),
		Instruction: "for each flagged paragraph: either (a) add a working <a href> to a specific primary source confirming the claim, OR (b) drop the appeal-to-authority framing entirely and state the claim directly without 'studies show' / 'experts say'.",
	}
}

// appealToAuthorityPhrases is the set of high-confidence framings that
// require a hyperlink to a primary source. All phrases are lowercased so
// the strings.Contains check above can run directly against the
// lowercased paragraph body.
var appealToAuthorityPhrases = []string{
	"studies show", "studies suggest", "studies indicate",
	"research shows", "research suggests", "research indicates",
	"research reveals", "research demonstrates",
	"data show", "data shows", "data reveal", "data reveals", "data indicate",
	"evidence shows", "evidence suggests",
	"statistics show", "the numbers show", "the numbers indicate",
	"figures indicate", "results suggest", "results show",
	"experts say", "experts agree", "experts predict", "experts warn",
	"scientists agree", "scientists say", "scientists warn",
	"analysts predict", "analysts warn", "economists warn", "economists say",
	"according to studies", "according to research", "according to the report",
	"according to experts", "according to analysts",
	"the report finds", "the study concluded", "the study found",
	"the analysis suggests", "the analysis finds", "the research finds",
	"surveys show", "polls show", "polls indicate",
}

// appealToAuthorityParaRe captures the body of every <p>...</p> tag so
// the detector can check link-presence on a paragraph granularity. Non-
// greedy match, no line spanning constraint — paragraphs in WordPress
// post HTML are explicit <p> blocks.
var appealToAuthorityParaRe = regexp.MustCompile(`(?is)<p\b[^>]*>(.*?)</p>`)

// [SPEC-058] transitionOpenerRe — paragraphs that open with a signposting
// transition word ("Consequently,", "Moreover,", ...). These survive the
// prompt because the model treats them as smooth-flow cohesion; readers
// see them as templated AI-essay scaffolding. Match is anchored at the
// start of the paragraph body (after any leading whitespace) and requires
// a trailing comma so plain narrative use of the same word inside a
// sentence ("the team, notably the lead engineer, ...") doesn't fire.
var transitionOpenerRe = regexp.MustCompile(`(?i)^\s*(?:Consequently|Moreover|Furthermore|Therefore|Additionally|Notably|Indeed|In\s+essence|In\s+short|In\s+conclusion),`)

// DetectTransitionOpener flags <p> paragraphs that open with a templated
// transition word. One flag per paragraph; the example carries the
// opener plus a short context window so the LLM can locate the
// paragraph for surgical rewrite.
func DetectTransitionOpener(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	var matches []string
	for _, m := range appealToAuthorityParaRe.FindAllStringSubmatch(plain, -1) {
		if len(m) < 2 {
			continue
		}
		body := strings.TrimSpace(m[1])
		if !transitionOpenerRe.MatchString(body) {
			continue
		}
		end := 80
		if end > len(body) {
			end = len(body)
		}
		matches = append(matches, body[:end])
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"transition-word paragraph opener used %d time(s) (e.g., 'Consequently,' / 'Moreover,' / 'Furthermore,' / 'Notably,')",
			count,
		),
		Instruction: "rewrite each flagged paragraph to open with content, not a signpost. Drop the transition word and connect ideas through what the paragraph says, not by announcing the connection.",
	}
}

// FixableStyleKinds is the single list of catalog kinds that the
// enhance/surgical-rewrite path is allowed to repair. It is the source of
// truth for both HasFixableStyleIssues and BuildSurgicalStyleInstructions;
// add a new style tell here and both surfaces pick it up.
//
// Sourcing tells (secondhand_citation, relay_attribution, overclaim_scope) are
// deliberately absent: they are handled by the naturalness/quality policy, not
// by the surgical style block. Advisory tells are also absent by design.
func FixableStyleKinds() []SlopKind {
	return []SlopKind{
		KindNegationAffirmation,
		KindVocab,
		KindVerbSubstitution,
		KindBegsTheQuestion,
		KindFluff,
		KindRhetoricalQA,
		KindDramaticFragment,
		KindStaccatoBurst,
		KindShortDramaticRun,
		KindCommaSplice,
		KindCapabilityToOutcome,
		KindUncitedAuthority,
		KindTransitionOpener,
		KindVendorFanboy,
		KindAbstractReframe,
		KindCorporateJargon,
		KindSignpostAdverb,
		KindAnnouncementHype,
	}
}

// HasFixableStyleIssues returns true when any style detector fires.
// Used by enhance_quality to decide whether to include the surgical
// style-fix block in the enhancement prompt.
func HasFixableStyleIssues(content string) bool {
	return len(AnalyzeSlop(content, SlopOptions{Kinds: FixableStyleKinds()}).Findings) > 0
}

// [SPEC-070] DetectVendorFanboyTone finds vendor marketing superlatives —
// the phrases that show up in launch press releases ("industry-leading",
// "next-generation", "game-changing", "world's first", "best-in-class").
// When these appear in our prose the article reads like an echo of the
// vendor's own page. Code blocks are stripped before matching so a
// comment that quotes a vendor's marketing copy isn't flagged.
//
// Wired into HasFixableStyleIssues and BuildSurgicalStyleInstructions so
// detection drives the same regenerate/escalate path as the existing
// SPEC-010 style checks. Caller (passesAllSEOQuality) gets it for free.
func DetectVendorFanboyTone(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := vendorMarketingRe.FindAllString(plain, -1)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"vendor marketing superlatives used %d time(s) (e.g., 'industry-leading', 'next-generation', 'game-changing', 'world's first', 'best-in-class') — these read like press-release copy",
			count,
		),
		Instruction: "rewrite each flagged phrase: drop the superlative entirely OR replace with a specific number + source " +
			"(BAD: 'X is industry-leading' → GOOD: 'X claims 99.9% uptime per their SLA' or 'X leads the 2026 MLPerf Inference benchmark per MLCommons'). " +
			"If you cannot back the superlative with a specific verifiable number, just drop the adjective.",
	}
}

// [SPEC-209] DetectAbstractReframe finds the STRUCTURAL slop that survives the
// lexical filters — the AI voice that remains once em-dashes and "delve"-class
// vocabulary are gone. It catches anthropomorphic reframing ("the market's way
// of saying", "the numbers tell a story"), hollow metaphor ("who gets
// squeezed"), and explainer scaffolding ("at the heart of", "underscores why",
// "the key takeaway", "That X matters because"). Code blocks are stripped first.
// Wired into HasFixableStyleIssues, BuildSurgicalStyleInstructions, and the
// quality scorer so detection drives the same gate + surgical-rewrite path.
func DetectAbstractReframe(content string) StyleIssue {
	plain := StripCodeBlocks(content)
	matches := abstractReframeMatches(plain)
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"abstract-reframing / explainer-tic slop used %d time(s) (e.g., 'the market's way of saying', 'the numbers tell a story', 'who gets squeezed', 'at the heart of', 'X matters because') — reframing scaffolding a human writer would not use",
			count,
		),
		Instruction: "state the point plainly and cut the reframe " +
			"(BAD: 'That is the market's way of saying demand is soft.' → GOOD: 'Demand is soft.'; " +
			"BAD: 'The numbers tell a clear story.' → GOOD: state what the numbers show; " +
			"BAD: 'That concentration matters because HBM is scarce.' → GOOD: 'HBM is scarce, so the concentration raises supply risk.')",
	}
}

// leadParaRe extracts <p> paragraph bodies in document order so the opening
// prose can be scrutinized separately from the rest of the article.
var leadParaRe = regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`)

// leadMinParaChars is the length below which a <p> is treated as boilerplate
// (a "Table of Contents" label, a one-line caption) rather than narrative prose.
const leadMinParaChars = 120

// leadParaCount is how many substantial opening paragraphs count as "the lead".
// [SPEC-211] Set to 3: slop anywhere in the first three paragraphs is what a
// reader forms their first impression from, so it is treated as a hard signal.
const leadParaCount = 3

// ExtractLead returns the article's opening narrative prose: the first
// leadParaCount substantial <p> paragraphs, skipping the TOC label and other
// short boilerplate. This is the text every reader sees first, and the surface
// [SPEC-211] guards.
func ExtractLead(content string) string {
	var paras []string
	for _, m := range leadParaRe.FindAllStringSubmatch(content, -1) {
		txt := strings.TrimSpace(StripHTMLTags(m[1]))
		if len(txt) < leadMinParaChars || strings.EqualFold(txt, "Table of Contents") {
			continue
		}
		paras = append(paras, txt)
		if len(paras) >= leadParaCount {
			break
		}
	}
	return strings.Join(paras, " ")
}

// [SPEC-211] DetectLeadSlop scrutinizes ONLY the article's opening for the
// strongest AI-voice tells — the antithesis reframe ("X is not Y. It is Z." /
// "no longer ... it is"), the additive "not only ... but also", and abstract
// reframing ("the market's way of saying"). Slop in the lead is what a reader
// meets first, so it is treated as a hard publish gate (see stepPublish), not a
// soft score penalty that a high overall score can mask. Returns the aggregated
// StyleIssue; Count 0 means the lead is clean. Only the reframe family is
// checked here — softer prose tics (fluff words, transition openers) are left to
// the whole-article surgical pass, so the hard gate stays high-precision.
func DetectLeadSlop(content string) StyleIssue {
	lead := ExtractLead(content)
	if lead == "" {
		return StyleIssue{}
	}
	// [SPEC-214] the lead hard-gate is a thin adapter over AnalyzeSlop: same
	// three reframe-family detectors, same order, scoped to the lead. Only the
	// reframe family is checked here — softer tics stay in the whole-article pass.
	var examples []string
	count := 0
	report := AnalyzeSlop(lead, SlopOptions{
		Scope: ScopeLead,
		Kinds: []SlopKind{KindNegationAffirmation, KindNotOnlyButAlso, KindAbstractReframe, KindShortDramaticRun},
	})
	for _, f := range report.Findings {
		count += f.Issue.Count
		examples = append(examples, f.Issue.Examples...)
	}
	if count == 0 {
		return StyleIssue{}
	}
	return StyleIssue{
		Count:       count,
		Examples:    deduplicateStrings(examples, maxStyleExamples),
		Description: fmt.Sprintf("AI-slop in the article's opening paragraph(s) (%d instance(s))", count),
		Instruction: "rewrite the opening to state its point plainly; remove antithesis " +
			"('X is not A. It is B.' / 'not only X but also Y'), abstract reframing, and clipped " +
			"three- or four-sentence runs from the first paragraphs.",
	}
}

// [SPEC-214] headingTextRe extracts the inner text of every <h1..h6> heading so
// the significance-heading detector can scrutinize section titles separately
// from body prose.
var headingTextRe = regexp.MustCompile(`(?is)<h[1-6][^>]*>(.*?)</h[1-6]>`)

// [SPEC-214] significanceHeadingRes match manufactured-significance section
// titles — "Why X Matters", "What X Means (for Y)", "The Real Reason ...".
// These are the heading-scoped tell that NO prior detector caught (the live
// "Why 5 Microseconds Matters in 2026" heading). The body "X matters because"
// causal form is already handled by abstractReframeRes; this is heading-only.
var significanceHeadingRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^\s*why\s+.+\bmatters?\b`),
	regexp.MustCompile(`(?i)^\s*what\s+.+\bmeans?\b`),
	regexp.MustCompile(`(?i)^\s*the\s+real\s+reason\b`),
}

// DetectSignificanceHeading [SPEC-214] flags section HEADINGS that editorialize
// importance instead of naming the concrete thing the section covers. This is
// the generation-side gap that SPEC-213 A2 bans in the prompt; sourcing both
// from the one catalog keeps prompt and detector from drifting. Advisory
// severity — it is NOT wired into the quality score or the surgical rewrite
// prompt (that would shift the 80 auto-publish threshold); it exists so the
// tell is queryable and persistable (SPEC-215).
func DetectSignificanceHeading(content string) StyleIssue {
	var matches []string
	for _, m := range headingTextRe.FindAllStringSubmatch(content, -1) {
		if len(m) < 2 {
			continue
		}
		text := strings.TrimSpace(StripHTMLTags(m[1]))
		if text == "" {
			continue
		}
		for _, re := range significanceHeadingRes {
			if re.MatchString(text) {
				matches = append(matches, text)
				break
			}
		}
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	examples := deduplicateStrings(matches, maxStyleExamples)
	return StyleIssue{
		Count:    count,
		Examples: examples,
		Description: fmt.Sprintf(
			"manufactured-significance heading used %d time(s) (e.g., 'Why X Matters' / 'What X Means for Y' / 'The Real Reason ...') — name the concrete thing the section covers",
			count,
		),
		Instruction: "rename each flagged heading to the concrete thing it covers " +
			"(BAD: 'Why 5 Microseconds Matters' → GOOD: 'Break-Even Math for JIT'). Do not editorialize importance in a heading.",
	}
}

// BuildSurgicalStyleInstructions formats a compact, surgical fix instruction
// block for the enhance prompt. Returns an empty string when no issues exist.
// The instruction explicitly forbids full rewrites — only the listed instances
// may be changed.
func BuildSurgicalStyleInstructions(content string) string {
	// [SPEC-214] the whole-article surgical set is a thin adapter over
	// AnalyzeSlop. The Kinds list preserves the exact prior detector order so
	// the emitted prompt block is byte-identical. AnalyzeSlop already returns
	// only detectors that fired.
	report := AnalyzeSlop(content, SlopOptions{Kinds: FixableStyleKinds()})
	if len(report.Findings) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("- FIX STYLE ISSUES (SURGICAL — only change the listed instances, do NOT rewrite any other text):\n")
	for _, f := range report.Findings {
		iss := f.Issue
		sb.WriteString(fmt.Sprintf("  • %s → %s\n", iss.Description, iss.Instruction))
		sb.WriteString("    Instances found:\n")
		for _, ex := range iss.Examples {
			sb.WriteString(fmt.Sprintf("      - %q\n", truncateString(ex, 120)))
		}
	}
	sb.WriteString("  OUTPUT RULE: reproduce the COMPLETE article; change ONLY the flagged instances above.\n")
	return sb.String()
}

// deduplicateStrings returns a case-folded-deduplicated slice capped at max.
func deduplicateStrings(ss []string, max int) []string {
	seen := make(map[string]bool, len(ss))
	out := make([]string, 0, max)
	for _, s := range ss {
		k := strings.ToLower(strings.TrimSpace(s))
		if !seen[k] {
			seen[k] = true
			out = append(out, strings.TrimSpace(s))
		}
		if len(out) >= max {
			break
		}
	}
	return out
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// ApplyMechanicalStyleFix performs deterministic find-and-replace on the three
// patterns that don't need LLM restructuring:
//   - verb substitutions (serves as / stands as / acts as → is/was/works as)
//   - AI-slop vocabulary (elevated → raised, demonstrates → shows, whereas → while)
//   - "begs the question" misuse → "raises the question"
//
// Code blocks are protected via placeholder swap so replacements never touch code.
// Returns the fixed content and the total number of substitutions applied.
// Negation-then-affirmation is intentionally excluded — it requires sentence
// restructuring that deterministic replacement cannot do safely.
func ApplyMechanicalStyleFix(content string) (string, int) {
	content, blocks := extractCodeBlocks(content)
	total := 0
	for _, rule := range mechanicalRules {
		content = rule.re.ReplaceAllStringFunc(content, func(m string) string {
			r := rule.pick(m)
			if r == m {
				return m
			}
			total++
			return r
		})
	}
	return restoreCodeBlocks(content, blocks), total
}

// mechanicalRule pairs a compiled regex with a case-preserving picker function.
type mechanicalRule struct {
	re   *regexp.Regexp
	pick func(match string) string
}

// preserveCase applies replacement r to match m, preserving sentence-initial
// capitalisation. If the first rune of m is uppercase, the first rune of r is
// uppercased; otherwise r is returned as-is.
func preserveCase(m, r string) string {
	if len(m) == 0 || len(r) == 0 {
		return r
	}
	if m[0] >= 'A' && m[0] <= 'Z' {
		return strings.ToUpper(r[:1]) + r[1:]
	}
	return r
}

// mechanicalRules reuses the package-level detector regexes (verbSubstitutionRe,
// slopVocabRe, beggingTheQuestionRe from utils.go) so the detection and
// replacement patterns are always in sync.
var mechanicalRules = []mechanicalRule{
	{re: verbSubstitutionRe, pick: pickVerbSubstitution},
	{re: slopVocabRe, pick: pickSlopVocab},
	{re: beggingTheQuestionRe, pick: pickBegsTheQuestion},
}

// pickVerbSubstitution maps each verb form to its plain-verb equivalent.
// progressive (-ing as) → "working as"; past → "was"; plural base → "are"; else → "is".
func pickVerbSubstitution(m string) string {
	lower := strings.ToLower(m)
	if strings.HasSuffix(lower, "ing as") {
		return preserveCase(m, "working as")
	}
	if lower == "served as" || lower == "acted as" || lower == "stood as" {
		return preserveCase(m, "was")
	}
	if lower == "serve as" || lower == "act as" || lower == "stand as" {
		return preserveCase(m, "are")
	}
	return preserveCase(m, "is")
}

// pickSlopVocab maps each matched slop word to its plain alternative.
func pickSlopVocab(m string) string {
	switch strings.ToLower(m) {
	case "elevate":
		return preserveCase(m, "raise")
	case "elevated":
		return preserveCase(m, "raised")
	case "elevates":
		return preserveCase(m, "raises")
	case "elevating":
		return preserveCase(m, "raising")
	case "demonstrate":
		return preserveCase(m, "show")
	case "demonstrates":
		return preserveCase(m, "shows")
	case "demonstrating":
		return preserveCase(m, "showing")
	case "demonstration":
		return preserveCase(m, "example")
	case "whereas":
		return preserveCase(m, "while")
	default:
		return m
	}
}

// pickBegsTheQuestion maps beg/begs/begging/begged to raise/raises/raising/raised.
func pickBegsTheQuestion(m string) string {
	lower := strings.ToLower(m)
	switch {
	case strings.HasPrefix(lower, "begging"):
		return preserveCase(m, "raising the question")
	case strings.HasPrefix(lower, "begged"):
		return preserveCase(m, "raised the question")
	default:
		return preserveCase(m, "raises the question")
	}
}

// extractCodeBlocks replaces every <pre>...</pre> and <code>...</code> block
// with a unique placeholder token and returns the modified content plus a
// slice of the original blocks in order. restoreCodeBlocks reverses this.
func extractCodeBlocks(content string) (string, []string) {
	var blocks []string
	for _, re := range []*regexp.Regexp{reStripPre, reStripCode} {
		content = re.ReplaceAllStringFunc(content, func(m string) string {
			blocks = append(blocks, m)
			return fmt.Sprintf("\x00CODEBLOCK%d\x00", len(blocks)-1)
		})
	}
	return content, blocks
}

// restoreCodeBlocks reverses extractCodeBlocks.
func restoreCodeBlocks(content string, blocks []string) string {
	for i, b := range blocks {
		content = strings.ReplaceAll(content, fmt.Sprintf("\x00CODEBLOCK%d\x00", i), b)
	}
	return content
}

// [SPEC-232] Secondhand ("laundered") citation tell: the post cites an
// intermediary that is itself citing a primary source ("Benchmarkit's report
// cited by CloudZero", "ICONIQ's survey via TechTimes", "Gartner, cited by
// InfoWorld"). This is an appeal-to-authority AND a provenance defect — the
// writer never touched the primary, so the intermediary's errors ride straight
// through (this is how the "Gemma 3 9B" / "Llama 3.3 8B" version mix-ups got in:
// relayed from an aggregator, never checked against the model card). Distinct
// from SLOP-013 (uncited authority): here the citation EXISTS but points at a
// middleman. High-precision by construction — "via X" only fires when preceded
// by a source noun, so ordinary "via HTTP / via the API" does not match.
// Note: the capital-letter gate ([A-Z], case-sensitive) requires an actual
// proper-noun source after "via/per", so ordinary "via the API" / "per request"
// do not match. It is kept OUTSIDE any (?i) group so the source-noun words can
// be case-insensitive without the gate collapsing to "any letter".
var secondhandCitationRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bcited\s+(?:by|in)\b`),
	regexp.MustCompile(`(?i:report|reports|survey|study|studies|data|figures?|research|findings?|analysis|numbers|estimates?|forecast)\s+(?i:via|per)\s+[A-Z]`),
	regexp.MustCompile(`(?i)\bas\s+(?:reported|cited|relayed|summarized)\s+by\b`),
}

// DetectSecondhandCitation flags citations that route through an intermediary
// instead of the primary source.
func DetectSecondhandCitation(content string) StyleIssue {
	plain := StripHTMLTags(StripCodeBlocks(content))
	var matches []string
	for _, re := range secondhandCitationRes {
		for _, m := range re.FindAllStringIndex(plain, -1) {
			start := m[0] - 25
			if start < 0 {
				start = 0
			}
			end := m[1] + 25
			if end > len(plain) {
				end = len(plain)
			}
			matches = append(matches, strings.TrimSpace(plain[start:end]))
		}
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	return StyleIssue{
		Count:    count,
		Examples: deduplicateStrings(matches, maxStyleExamples),
		Description: fmt.Sprintf(
			"secondhand/laundered citation used %d time(s) (e.g., 'Benchmarkit's report cited by CloudZero', 'ICONIQ survey via TechTimes') — the post cites an aggregator that is itself citing the primary source",
			count,
		),
		Instruction: "go to the PRIMARY source and cite it directly: open the underlying report/press release/paper, confirm the figure there, and link THAT (e.g. cite Gartner's own press release, not 'Gartner cited by InfoWorld'). If you cannot reach the primary, drop the claim rather than laundering it through the intermediary.",
	}
}

// [SPEC-232] Attribution-density / relay-prose tell. A post that opens sentence
// after sentence with "According to X" / "X reports" reads as a parrot of its
// sources rather than an analysis: the warrant becomes WHO said it, not the
// evidence. This penalizes the STRUCTURE, not the citation — the fix keeps the
// <a href> but leads with the fact. Fires only above a density threshold so a
// normally-cited post is untouched; the median post measured 2.1 attributions
// per 1k words, the relay-heavy offenders 4-6.
var (
	// [A-Z] proper-noun gates are case-sensitive (outside any (?i) group) so a
	// real source name is required; only the verb/"according to" lists are
	// case-insensitive.
	attributionOpenerRe        = regexp.MustCompile(`(?:^|[.!?]\s+|[:;]\s+)(?:(?i:according to )|(?i:as )[A-Z][\w.]+ (?i:says|said|reports|reported|notes|noted|explains|explained|argues|argued|describes|described|states|stated|writes|wrote|found|forecasts|confirms|confirmed)\b|[A-Z][\w.&'-]+ (?i:says|said|reports|reported|notes|noted|explains|explained|argues|argued|describes|described|states|stated|writes|wrote|forecasts|confirms|confirmed)\b)`)
	attributionDensityMinCount = 4
	attributionDensityPer1k    = 3.5
)

// DetectRelayAttribution flags attribution-first prose when it dominates.
func DetectRelayAttribution(content string) StyleIssue {
	plain := StripHTMLTags(StripCodeBlocks(content))
	words := len(strings.Fields(plain))
	if words == 0 {
		return StyleIssue{}
	}
	var matches []string
	for _, m := range attributionOpenerRe.FindAllString(plain, -1) {
		matches = append(matches, strings.TrimSpace(m))
	}
	count := len(matches)
	density := float64(count) / float64(words) * 1000
	if count < attributionDensityMinCount || density < attributionDensityPer1k {
		return StyleIssue{}
	}
	return StyleIssue{
		Count:    count,
		Examples: deduplicateStrings(matches, maxStyleExamples),
		Description: fmt.Sprintf(
			"attribution-first relay prose: %d sentences (%.1f per 1k words) open with 'According to X' / 'X reports' — the post reads as a paraphrase of its sources rather than analysis",
			count, density,
		),
		Instruction: "restructure so the FACT leads and the source supports it, keeping the hyperlink: BAD 'According to CloudZero, median gross margin is 77%.' -> GOOD 'Median private SaaS gross margin sits near 77% (<a href=...>Benchmarkit 2025</a>).' Do not open consecutive sentences with an attribution. Synthesize across sources instead of relaying one at a time.",
	}
}

// [SPEC-232] Overclaim / scope-inflation tell: a domain- or benchmark-specific
// finding stated as a universal law ("SLMs outperform frontier models", "the
// only way to identify this"). Deliberately narrow, high-precision phrasing so
// hedged/legitimate uses ("often outperforms on this benchmark") do not fire.
var overclaimScopeRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bthe only way to\b`),
	regexp.MustCompile(`(?i)\boutperform(?:s|ed)?\s+(?:\w+\s+){0,3}?(?:frontier|larger|bigger|leading|all(?:\s+other)?|every(?:\s+other)?)\s+(?:models?|competitors?|systems?|llms?)\b`),
	regexp.MustCompile(`(?i)\bin all cases\b`),
	regexp.MustCompile(`(?i)\bwill (?:always|never)\b`),
	regexp.MustCompile(`(?i)\b(?:every|any)\s+(?:business|company|team|enterprise|organization|organisation|developer)\b`),
	regexp.MustCompile(`(?i)\b(?:universally|invariably)\b`),
}

// DetectOverclaimScope flags unqualified universal-law claims.
func DetectOverclaimScope(content string) StyleIssue {
	plain := StripHTMLTags(StripCodeBlocks(content))
	var matches []string
	for _, re := range overclaimScopeRes {
		for _, m := range re.FindAllString(plain, -1) {
			matches = append(matches, strings.TrimSpace(m))
		}
	}
	count := len(matches)
	if count == 0 {
		return StyleIssue{}
	}
	return StyleIssue{
		Count:    count,
		Examples: deduplicateStrings(matches, maxStyleExamples),
		Description: fmt.Sprintf(
			"overclaim / scope inflation used %d time(s) (e.g., 'outperform frontier models', 'the only way', 'every business') — a domain- or benchmark-specific result stated as a universal law",
			count,
		),
		Instruction: "scope the claim to the evidence that supports it: name the domain, benchmark, or condition (BAD: 'SLMs outperform frontier models' -> GOOD: 'On schema-bound extraction, fine-tuned SLMs matched GPT-class models in AT&T's deployment'). Replace absolutes ('the only way', 'every', 'always') with the qualified reality ('one way', 'many', 'often').",
	}
}
