package slop

import (
	"regexp"
	"sort"
	"strings"
)

func StripHTMLTags(s string) string {
	re := regexp.MustCompile("<[^>]*>")
	return re.ReplaceAllString(s, "")
}

var negAffirmRe = regexp.MustCompile(`(?i)\b(?:is|are|was|were)\s+not\s+[^.!?\n]{1,120}[.!?](?:&[a-zA-Z]+;)*\s+(?:It|They|This|These|Those)\s+(?:is|are|was|were)\b`)

// [SPEC-152] The negation-then-affirmation AI-tell has surface forms beyond
// the pronoun+copula shape negAffirmRe matches. Each variant below is a
// separate matcher; negationAffirmationSpans aggregates them so the detector
// (style_checks.go DetectNegationAffirmation) and the quality scorer
// (AnalyzeContentQuality) share one count. RE2 has no backreferences, so the
// "same head noun" / "same verb" constraints that keep these precise are
// enforced in Go after a capturing regex locates each candidate.

// negAffirmRestatedRe matches "<nounA> is/are/was/were not <clause>. <det>
// <nounB> is/are/was/were ..." — the affirmation restates the subject noun
// instead of using a pronoun. Group 1 = nounA (word before the copula),
// group 2 = nounB; the caller requires nounA == nounB so unrelated sentence
// pairs ("Revenue was not strong. The company cut guidance.") do not fire.
// Motivating case (https://sesamedisk.com/tourmaline-oil-2026-stock-outlook/):
//
//	"The asset question is not whether Tourmaline owns hydrocarbons.
//	 The question is how much economic value those assets create per share."
var negAffirmRestatedRe = regexp.MustCompile(`(?i)\b(\w+)\s+(?:is|are|was|were)\s+not\s+[^.!?\n]{1,160}[.!?]\s+(?:the|that|this|these|those|a|an|its|their)\s+(\w+)\s+(?:is|are|was|were)\b`)

// negAffirmInterrogativeRe matches "is/are not whether|if <clause>. ... is/are
// how|what|why|... " — question-reframing antithesis. The "not whether ... is
// how much" shape is almost never legitimate prose, so no backreference check
// is needed. Same Tourmaline case as above (it satisfies both this and the
// restated-subject variant; overlapping spans are merged to one count).
var negAffirmInterrogativeRe = regexp.MustCompile(`(?i)\b(?:is|are|was|were)\s+not\s+(?:whether|if)\b[^.!?\n]{1,160}[.!?]\s+[^.!?\n]{0,80}?\b(?:is|are|was|were)\s+(?:how|what|why|whether|when|where|which|who)\b`)

// negAffirmVerbRe matches the copula-free verb-negation form "<subj> do|does|did
// not <verbA> <clause>. <subj2> do|does|did <verbB> ...". Group 1 = verbA,
// group 2 = verbB; the caller requires verbA == verbB ("does not need ... does
// need") so ordinary contrasts ("Sales did not grow. Costs did fall.") do not
// fire. Motivating case (same Tourmaline post):
//
//	"Tourmaline does not need perfect commodity markets to work as an
//	 investment. It does need credible evidence that management can protect
//	 returns ..."
var negAffirmVerbRe = regexp.MustCompile(`(?i)\b(?:do|does|did)\s+not\s+(\w+)\b[^.!?\n]{1,160}[.!?]\s+[^.!?\n]{0,40}?\b(?:do|does|did)\s+(\w+)\b`)

// negAffirmInterjectedRe matches the interrogative reframe split by a short
// confirming sentence: "<X> is not whether A. It does. <X> is whether B." This
// is the evasion the enhance LLM produced when told to fix the plain
// interrogative form — it inserted a confirming beat between the two halves,
// which defeats negAffirmInterrogativeRe's adjacency assumption. Discovered
// 2026-06-20 on the refresh of post 21417 (Tourmaline):
//
//	"The valuation debate is not whether Tourmaline owns a large asset base.
//	 It does. The debate is whether the market should value that asset base
//	 closer to long-cycle reserves ..."
//
// Precision: requires the interrogative shape on BOTH sides ("is not
// whether/if" ... "is whether/how/what/...") AND that the intervening sentence
// be short (<=40 chars, a confirming beat like "It does."). The double
// interrogative reframing across a one-sentence bridge is almost never
// legitimate prose, so no backreference check is needed.
var negAffirmInterjectedRe = regexp.MustCompile(`(?i)\b(?:is|are|was|were)\s+not\s+(?:whether|if)\b[^.!?\n]{1,160}[.!?]\s+[^.!?\n]{1,40}[.!?]\s+[^.!?\n]{0,80}?\b(?:is|are|was|were)\s+(?:how|what|why|whether|when|where|which|who)\b`)

// [SPEC-152] negAffirmNoLongerRe matches the same antithesis shape as negAffirmRe
// but with the negation carried by "no longer" instead of the literal "not" —
// the exact evasion observed live on post 26955
// (https://sesamedisk.com/geopolitical-risks-semiconductor-supply-2026/):
//
//	"...the 2026 semiconductor supply chain is no longer the story of one
//	 bottleneck. It is a map of four overlapping geopolitical pressure points."
//
// The whole SPEC-152 family was hard-anchored on the token "not", so the model
// routed around it with "no longer". Same follow-on shape (terminator + It|They|
// This|These|Those + copula) keeps it precise.
var negAffirmNoLongerRe = regexp.MustCompile(`(?i)\b(?:is|are|was|were)\s+no\s+longer\s+[^.!?\n]{1,120}[.!?]\s+(?:It|They|This|These|Those)\s+(?:is|are|was|were)\b`)

// [SPEC-152] negAffirmCommaRe matches the same antithesis compressed into one
// sentence: "X is a Y, not a Z." The two-sentence matchers require a sentence
// terminator and a following pronoun, so this form slipped through on the
// Karmada post:
//
//	"Karmada's CNCF graduation is a maturity signal, not an instruction to add
//	 a control plane."
//
// Requiring articles on both sides ("a/an/the") keeps ordinary comma contrasts
// such as "the result is fast, not cheap" out of the hard lead gate.
var negAffirmCommaRe = regexp.MustCompile(`(?i)\b(?:is|are|was|were)\s+(?:a|an|the)\s+[^,.;!?\n]{1,80},\s+not\s+(?:a|an|the)\s+[^.;!?\n]{1,100}`)

// negAffirmContractedRe matches the contracted single-sentence antithesis
// "X isn't just a patch, it's a rethink": the negated copula is contracted and
// the affirmation is joined by a comma, so negAffirmCommaRe (needs "is a ...,
// not a ...") and negAffirmRe (needs a sentence terminator) both miss it.
// Motivating case found 2026-12-03 while testing slopcheck 0.0.3 on drafts.
// The just/only/merely/simply qualifier keeps plain contrasts ("it isn't
// small, it's medium") out.
var negAffirmContractedRe = regexp.MustCompile(`(?i)\b(?:isn't|aren't|wasn't|weren't|is\s+not|are\s+not|was\s+not|were\s+not)\s+(?:just|only|merely|simply)\s+[^,.!?\n]{1,80},\s*(?:it|they|this|that|these|those)(?:'s|'re|\s+(?:is|are|was|were))\b`)

// negAffirmSpan is a [start,end) byte range of one matched antithesis instance.
type negAffirmSpan struct{ start, end int }

// negationAffirmationSpans runs every negation-then-affirmation variant matcher
// over plain (code already stripped) and returns the merged, de-overlapped
// spans. One physical instance that satisfies two variants is counted once.
func negationAffirmationSpans(plain string) []negAffirmSpan {
	var spans []negAffirmSpan
	// Variant 1: pronoun + copula (original negAffirmRe).
	for _, m := range negAffirmRe.FindAllStringIndex(plain, -1) {
		spans = append(spans, negAffirmSpan{m[0], m[1]})
	}
	// Variant 2: restated subject — keep only pairs with the same head noun.
	for _, m := range negAffirmRestatedRe.FindAllStringSubmatchIndex(plain, -1) {
		if sameHeadWord(plain[m[2]:m[3]], plain[m[4]:m[5]]) {
			spans = append(spans, negAffirmSpan{m[0], m[1]})
		}
	}
	// Variant 3: interrogative reframing.
	for _, m := range negAffirmInterrogativeRe.FindAllStringIndex(plain, -1) {
		spans = append(spans, negAffirmSpan{m[0], m[1]})
	}
	// Variant 4: verb negation — keep only pairs that repeat the same verb.
	for _, m := range negAffirmVerbRe.FindAllStringSubmatchIndex(plain, -1) {
		if sameHeadWord(plain[m[2]:m[3]], plain[m[4]:m[5]]) {
			spans = append(spans, negAffirmSpan{m[0], m[1]})
		}
	}
	// Variant 5: interrogative reframe split by a short confirming sentence.
	for _, m := range negAffirmInterjectedRe.FindAllStringIndex(plain, -1) {
		spans = append(spans, negAffirmSpan{m[0], m[1]})
	}
	// Variant 6: "no longer X. It is Y." — negation carried by "no longer"
	// instead of "not" (the token-literal gap the model exploited on post 26955).
	for _, m := range negAffirmNoLongerRe.FindAllStringIndex(plain, -1) {
		spans = append(spans, negAffirmSpan{m[0], m[1]})
	}
	// Variant 7: single-sentence comma antithesis — "X is a Y, not a Z."
	// (the Karmada opening; no sentence terminator or pronoun follow-on).
	for _, m := range negAffirmCommaRe.FindAllStringIndex(plain, -1) {
		spans = append(spans, negAffirmSpan{m[0], m[1]})
	}
	// Variant 8: contracted single-sentence antithesis — "X isn't just a
	// patch, it's a rethink" (comma-joined, no sentence terminator).
	for _, m := range negAffirmContractedRe.FindAllStringIndex(plain, -1) {
		spans = append(spans, negAffirmSpan{m[0], m[1]})
	}
	return mergeNegAffirmSpans(spans)
}

// mergeNegAffirmSpans sorts spans by start and collapses any that overlap, so a
// single instance matched by multiple variants counts once.
func mergeNegAffirmSpans(spans []negAffirmSpan) []negAffirmSpan {
	if len(spans) < 2 {
		return spans
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	out := make([]negAffirmSpan, 0, len(spans))
	out = append(out, spans[0])
	for _, s := range spans[1:] {
		last := &out[len(out)-1]
		if s.start <= last.end { // overlap — extend the existing span
			if s.end > last.end {
				last.end = s.end
			}
			continue
		}
		out = append(out, s)
	}
	return out
}

// sameHeadWord compares two captured words case-insensitively, ignoring a
// trailing plural "s", for the restated-subject and verb-negation backreference
// checks ("question"/"question", "need"/"need", "tools"/"tool").
func sameHeadWord(a, b string) bool {
	a = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(a)), "s")
	b = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(b)), "s")
	return a != "" && a == b
}

// [SPEC-209] abstractReframeRes catches the STRUCTURAL slop that survives after
// the lexical tells (em-dash, "delve", "tapestry", etc.) are already filtered:
// anthropomorphic reframing, hollow metaphor, and explainer scaffolding. This is
// where the remaining AI voice actually lives — observed live on post 26955
// ("That is the market's way of saying ... who gets squeezed ...") and across
// 11/12 posts in the 2026-08 sample. Each pattern is high-confidence; the
// demonstrative guard on "matters because" (only "that/this <noun> matters
// because") keeps ordinary causal prose ("latency matters because users leave")
// from firing. The apostrophe class ['\x{2019}] covers WP's curly-quote rewrite.
var abstractReframeRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b\w+['\x{2019}]s\s+way\s+of\s+(?:saying|showing|telling|putting\s+it)\b`),                                                                      // "the market's way of saying"
	regexp.MustCompile(`(?i)\b(?:numbers?|data|figures?|charts?|spread|sequence|market|graph|trend)\s+tells?\s+(?:a|the|its|their|us|the\s+same)\b[^.!?\n]{0,25}\bstory\b`), // "the numbers tell a story"
	regexp.MustCompile(`(?i)\bpaints?\s+a\b[^.!?\n]{0,25}\bpicture\b`),                                                                                                      // "paints a picture"
	regexp.MustCompile(`(?i)\bwho\s+gets\s+(?:squeezed|burned|crushed|left\s+behind)\b`),                                                                                    // hollow metaphor
	regexp.MustCompile(`(?i)\bat\s+the\s+heart\s+of\b`),                                                                                                                     // filler
	regexp.MustCompile(`(?i)\bunderscores?\s+why\b`),                                                                                                                        // explainer tic
	regexp.MustCompile(`(?i)\bthe\s+key\s+takeaway\b`),                                                                                                                      // explainer tic
	regexp.MustCompile(`(?i)\b(?:here['\x{2019}]?s|here\s+is)\s+why\s+(?:this|that|it)\b`),                                                                                  // "here's why this"
	regexp.MustCompile(`(?i)\b(?:that|this)\s+\w+\s+matters\s+because\b`),                                                                                                   // "That concentration matters because"
	regexp.MustCompile(`(?i)\b(?:is|are|was|were)\s+the\s+whole\s+(?:decision|point|story|game|thing)\b`),                                                                   // "The distinction is the whole decision."
}

// abstractReframeMatches returns every abstract-reframe / explainer-tic match in
// plain (the caller strips code blocks first). Shared by the detector
// (style_checks.go DetectAbstractReframe) and the quality scorer so they agree
// on one count. [SPEC-209]
func abstractReframeMatches(plain string) []string {
	var out []string
	for _, re := range abstractReframeRes {
		out = append(out, re.FindAllString(plain, -1)...)
	}
	return out
}

// [SPEC-079] NotOnlyButAlsoRe detects the additive AI-tell "not only X
// but also Y" / "not only X but Y" — the cousin of negAffirmRe's
// contrastive shape. The prompt rules already ban "Not just X, but Y"
// (contrastive) but the additive "not only" variant slipped through.
// Real failure (post on https://sesamedisk.com/spacex-2026-disruption-dominance/):
//
//	"In 2026, SpaceX is not only scaling the constellation to new heights
//	(aiming for 1 million satellites by 2028) but is also integrating
//	advanced optical laser communication..."
//
// Match: "not only" + clause + (",")? + "but" + optional "also" + a word.
// The [^.!?\n]{1,120} anchor keeps the match within one sentence so a
// stray "not only" in one sentence and "but" in a later sentence do not
// produce a false positive.
var NotOnlyButAlsoRe = regexp.MustCompile(`(?i)\bnot\s+only\b[^.!?\n]{1,120}\bbut(?:\s+also)?\b\s+\w+`)

// verbSubstitutionRe detects "stands as / serves as / acts as" — these are
// AI-tell verb substitutions for "is" or "works as" and signal puffery rather
// than description. We deliberately exclude "marks" and "represents" from
// this regex: they have legitimate context-dependent uses (a date marks an
// anniversary; an icon represents a user) that cannot be safely flagged
// without semantic understanding. Those stay prompt-only.
var verbSubstitutionRe = regexp.MustCompile(`(?i)\b(?:stands?|stood|standing|serves?|served|serving|acts?|acted|acting)\s+as\b`)

// slopVocabRe detects high-frequency AI-slop vocabulary that survives the
// prompt rules: "elevated", "demonstrates/demonstrating/demonstration",
// "whereas". These are textbook AI-essay puffery — observed leaking through
// even when the prose otherwise scores ≥80. We penalize per-occurrence to
// nudge the next attempt toward plainer alternatives.
//
// Excludes: "demonstrate" with object pronouns where the verb is fine
// (e.g., "demonstrate a feature in the demo"). For now we accept those
// false positives — the cost of a false positive is one rewrite, the cost
// of letting the slop ship is reader-visible.
var slopVocabRe = regexp.MustCompile(`(?i)\b(?:elevated?|elevates|elevating|demonstrates?|demonstrating|demonstration|whereas)\b`)

// [SPEC-070] vendorMarketingRe matches marketing superlatives that vendors
// use in their own press releases. When these appear in our writing the
// post starts sounding like it was copied from a launch page. Plain prose
// + specific numbers + attribution beat any of these adjectives.
// Order matters in regex alternation: list multi-word phrases first so the
// longer match wins (e.g., "world's first" before bare "first" would never
// be a substring concern, but keeping it explicit aids readability).
var vendorMarketingRe = regexp.MustCompile(`(?i)\b(?:` +
	`industry[-\s]leading|industry[-\s]first|industry[-\s]standard|` +
	`best[-\s]in[-\s]class|world[-\s]class|world['\x{2019}]?s\s+(?:first|leading|best)|world[-\s](?:first|leading)|` +
	`next[-\s]generation|next[-\s]gen|next[-\s]level|` +
	`state[-\s]of[-\s]the[-\s]art|cutting[-\s]edge|bleeding[-\s]edge|` +
	`game[-\s]chang(?:er|ing)|paradigm[-\s]shift(?:ing)?|` +
	`groundbreaking|revolutionary\s+new|transformative\s+(?:platform|product|approach|technology|solution|tool|model)|` +
	`unparalleled|unmatched|unrivaled|` +
	`first[-\s]of[-\s]its[-\s]kind|one[-\s]of[-\s]a[-\s]kind|` +
	`mission[-\s]critical(?:\s+(?:platform|solution))|` +
	`enterprise[-\s]grade(?:\s+(?:platform|solution))` +
	`)\b`)

// beggingTheQuestionRe detects the misuse of "begs the question" to mean
// "raises the question" — a classic register error in AI-generated prose.
// Logical "begging the question" (petitio principii) virtually never appears
// in blog posts about software, so any occurrence here is the misuse.
var beggingTheQuestionRe = regexp.MustCompile(`(?i)\bbeg(?:s|ging|ged)?\s+the\s+question\b`)

// definitiveFluffRe matches filler opener phrases that add no informational
// value — "in the world of X", "in today's landscape", "it's worth noting",
// "it is important to note", etc. These are the highest-confidence AI-tell
// openers; virtually no human tech writer starts sentences this way. [SPEC-010]
var definitiveFluffRe = regexp.MustCompile(`(?i)\b(?:` +
	`in (?:the world of|today's (?:rapidly evolving |digital |fast-paced )?(?:landscape|era|world|age|environment))|` +
	`(?:it(?:'s| is) (?:worth(?:\s+noting|\s+mentioning)?|important to note|crucial to understand|essential to (?:note|understand)))|` +
	`(?:at the end of the day)|` +
	`(?:needless to say)|` +
	`(?:without (?:further )?ado)|` +
	`(?:here(?:'|\x{2019})?s\s+(?:what\s+(?:you|we)\s+(?:need|should|must)\s+(?:to\s+)?know|the\s+thing))|` +
	`(?:here\s+is\s+what\s+(?:you|we)\s+(?:need|should|must)\s+(?:to\s+)?know)|` +
	`(?:let(?:'|\x{2019})?s\s+(?:dive\s+in|break\s+it\s+down))|` +
	`(?:as (?:we|you) (?:can see|know|(?:all )?(?:know|understand|agree)))|` +
	`(?:in (?:this|our) (?:day and age|modern world|digital age))` +
	`)\b`)

// probableFluffRe matches hedging and padding constructions that are probable
// AI-tells in tech writing: "delve into", "dive deep", "explore the", "the fact
// that", "in order to" (redundant), "utilize" (instead of "use"). [SPEC-010]
var probableFluffRe = regexp.MustCompile(`(?i)\b(?:` +
	`(?:delve(?:s|d|ing)?\s+(?:deeper?\s+)?into)|` +
	`(?:dive(?:s|d|ing)?\s+deep(?:er)?\s+into)|` +
	`(?:in\s+order\s+to)|` +
	`(?:utiliz(?:e|es|ed|ing|ation))|` +
	`(?:leverag(?:e|es|ed|ing))|` +
	`(?:game[\s-]changer)|` +
	`(?:paradigm\s+shift)|` +
	`(?:the\s+fact\s+that)|` +
	`(?:touch\s+base)|` +
	`(?:move\s+the\s+needle)|` +
	`(?:at\s+(?:its|the)\s+core)` +
	`)\b`)

// corporateJargonRe matches the enterprise-marketing vocabulary that survives
// the fluff list: adjectives and verbs that sound impressive and say nothing
// measurable. "We leverage a robust, seamless platform to empower teams and
// unlock value" scored clean before this row existed (found 2026-12-03 while
// testing slopcheck 0.0.3). Kept separate from probableFluffRe so the finding
// names its own family and the fix is "say the measurable thing".
//
// "robustness"/"robustness testing" stays out on purpose: that is a technical
// term, not marketing. A penalty, never a block.
var corporateJargonRe = regexp.MustCompile(`(?i)\b(?:` +
	`robust(?:ly)?|seamless(?:ly)?|frictionless|` +
	`empower(?:s|ed|ing)?|unlock(?:s|ed|ing)?|` +
	`streamlin(?:e|es|ed|ing)|synerg(?:y|ies|istic)|` +
	`best[-\s]practices?|value[-\s]add(?:ed|ing)?` +
	`)\b`)

// signpostAdverbRe matches the sentence-opening signpost adverbs that narrate
// the structure instead of the content ("Moreover,", "Furthermore,", "That is
// why ..."). DetectTransitionOpener only checks paragraph openers inside an
// attribution paragraph, so a signpost mid-text ("The fix ships Friday.
// Moreover, the cache warms on boot.") scored clean — found 2026-12-03.
// Capitalisation is required: a lower-case "moreover," is the same filler in a
// different costume, but the capital form is what AI drafts actually emit and
// matching it case-sensitively keeps "the team, moreover, said" out.
var signpostAdverbRe = regexp.MustCompile(`\b(?:Moreover|Furthermore|Additionally|Consequently|Notably|In addition|What is more),\s`)

// announcementHypeRe matches the launch-post affect that names no fact:
// "we're excited to share", "thrilled to announce". The emotion is the
// content; there is nothing to quote or measure. [found 2026-12-03]
var announcementHypeRe = regexp.MustCompile(`(?i)\b(?:` +
	`(?:we(?:'|’)?re\s+|we\s+are\s+)?(?:excited|thrilled|proud|happy)\s+to\s+(?:share|announce|unveil|introduce)|` +
	`(?:the|this)\s+landscape\s+(?:is\s+)?(?:shifting|evolving|changing)` +
	`)\b`)
