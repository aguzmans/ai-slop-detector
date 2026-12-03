package slop

import (
	"html"
	"strings"
)

// [SPEC-214] Single shared AI-slop catalog + detection interface.
//
// Before this file the slop DETECTORS (the Detect* funcs in style_checks.go)
// were composed and invoked independently in 6 places, backed by duplicated
// vocab lists and with no single source of truth, so prompt / detection /
// rewrite could drift (the "Why X Matters" heading was caught by none of
// them). The catalog below is that single source: every tell is one row that
// names its detector, kind, scope, severity, and (optionally) the prompt
// wording the generation side must ban. AnalyzeSlop runs a selected, ordered
// subset of the catalog and returns a SlopReport that every caller consumes
// while keeping its own per-phase POLICY (what blocks vs. penalizes vs.
// triggers a rewrite stays at the caller — SPEC-212 finding).
//
// Adding a new tell is one catalog row: it becomes visible to the detector
// interface, the surgical-rewrite prompt, and SPEC-215 persistence at once.
//
// Related VOCABULARY/REPLACEMENT systems (search here first — they are separate
// by design, at a different granularity than these detectors, so they are NOT
// merged into this catalog; kept cross-referenced so a new banned word is easy
// to place):
//   - utils/style_checks.go ApplyMechanicalStyleFix / mechanicalRules — the
//     deterministic in-place replacer for verb-substitution/vocab/begs-question,
//     reusing this package's slopVocabRe/verbSubstitutionRe/beggingTheQuestionRe.
//   - pipeline/steps_strip_slop.go slopRules — SPEC-082 word→replacement rules
//     with per-word thresholds (leverage→use, utilize→use, ...), applied as a
//     pipeline step. Word-level + threshold-gated, which is why it stays separate
//     from the detector-count model here.
//   - ai/anti_ai_tells.go AntiAITellRulesCore/Detailed — the PROMPT copy of the
//     banned words (generation side). Only the significance-heading rule is
//     catalog-sourced so far (SignificanceHeadingPromptRule, drift-guarded).

// SlopKind identifies a family of AI-slop. Values are stable string IDs so
// they can be persisted (SPEC-215) and matched across process restarts.
type SlopKind string

const (
	KindNegationAffirmation SlopKind = "negation_affirmation"
	KindNotOnlyButAlso      SlopKind = "not_only_but_also"
	KindAbstractReframe     SlopKind = "abstract_reframe"
	KindFluff               SlopKind = "fluff"
	KindVocab               SlopKind = "vocab"
	KindVerbSubstitution    SlopKind = "verb_substitution"
	KindRhetoricalQA        SlopKind = "rhetorical_qa"
	KindDramaticFragment    SlopKind = "dramatic_fragment"
	KindStaccatoBurst       SlopKind = "staccato_burst"
	KindCommaSplice         SlopKind = "comma_splice"
	KindTransitionOpener    SlopKind = "transition_opener"
	KindVendorFanboy        SlopKind = "vendor_fanboy"
	KindBegsTheQuestion     SlopKind = "begs_the_question"
	KindUncitedAuthority    SlopKind = "uncited_authority"
	KindCapabilityToOutcome SlopKind = "capability_to_outcome"
	KindSignificanceHeading SlopKind = "significance_heading"
	KindSecondhandCitation  SlopKind = "secondhand_citation"
	KindRelayAttribution    SlopKind = "relay_attribution"
	KindOverclaimScope      SlopKind = "overclaim_scope"
	KindCorporateJargon     SlopKind = "corporate_jargon"
	KindSignpostAdverb      SlopKind = "signpost_adverb"
	KindAnnouncementHype    SlopKind = "announcement_hype"
	KindShortDramaticRun    SlopKind = "short_dramatic_run"
)

// SlopScope is where a tell applies. It is metadata stamped onto findings for
// observability/persistence; caller-driven selection is by Kind.
type SlopScope string

const (
	ScopeAny     SlopScope = "any"
	ScopeBody    SlopScope = "body"
	ScopeLead    SlopScope = "lead"
	ScopeHeading SlopScope = "heading"
)

// SlopSeverity is a HINT the catalog carries; the actual block/penalty/rewrite
// decision stays at the caller. Advisory entries are excluded from the default
// (empty-Kinds) selection so adding one never shifts an existing caller's
// behavior or the 80 auto-publish threshold — they run only when named.
type SlopSeverity string

const (
	SeverityAdvisory SlopSeverity = "advisory"
	SeverityPenalty  SlopSeverity = "penalty"
	SeverityBlock    SlopSeverity = "block"
)

// SlopFormat tells AnalyzeSlop whether the input is HTML or plain text.
// Plain text is wrapped into <p> blocks so the paragraph and lead detectors
// work for tweets, LinkedIn posts, and other non-HTML publishers.
type SlopFormat string

const (
	FormatHTML  SlopFormat = "html"
	FormatPlain SlopFormat = "plain"
)

// SignificanceHeadingPromptRule is the canonical prompt wording for the
// manufactured-significance heading tell. It is the SINGLE source shared by
// the prompt (ai.AntiAITellRulesCore embeds this exact text — enforced by a
// drift test) and the detector (KindSignificanceHeading below), so the two
// cannot diverge. [SPEC-214 / SPEC-213 A2]
const SignificanceHeadingPromptRule = `- NO MANUFACTURED-SIGNIFICANCE HEADINGS: do not title a section "Why X Matters", "What X Means for Y", "The Real Reason ...", or otherwise editorialize that a topic is important in a heading. Name the section by the concrete thing it covers (e.g. "Break-Even Math for JIT", not "Why 5 Microseconds Matters").`

// [SPEC-232] Canonical prompt wording for the three sourcing tells, shared by
// the generation prompt (ai.AntiAITellRulesCore embeds these verbatim — drift
// tests enforce it) and the detectors below, so prompt and detector cannot
// diverge (same pattern as SignificanceHeadingPromptRule).
const SecondhandCitationPromptRule = `- CITE THE PRIMARY SOURCE, NOT AN AGGREGATOR: do not write "X's report cited by Y", "survey via Z", or otherwise cite an intermediary that is itself quoting the primary source. Open the underlying report/paper/press release, confirm the figure there, and link THAT. Relaying an aggregator propagates its errors (wrong model version, stale number) straight into your post.`

const RelayAttributionPromptRule = `- DO NOT PARROT ONE SOURCE OR FRONT THE AUTHORITY: lead with the fact and let the citation support it, rather than opening sentence after sentence with "According to X" / "X reports". State the claim, then cite it (fact first, <a href> attached). Synthesize across at least two independent primary sources for any load-bearing statistic; a post that restates a single source top to bottom is a rewrite, not analysis.`

const OverclaimScopePromptRule = `- SCOPE CLAIMS TO THEIR EVIDENCE: a result from one company, benchmark, or domain is not a universal law. Do not write "outperforms frontier models", "the only way", "every business", "always/never" unless the source establishes exactly that. Name the condition instead ("on MATH500", "in AT&T's deployment", "for schema-bound tasks"). Replace absolutes with the qualified reality ("often", "many", "one way").`

// CorporateJargonPromptRule backs KindCorporateJargon. The tell is the
// enterprise-marketing word that sounds impressive and names nothing
// measurable; the fix is the measurable claim, not a synonym.
const CorporateJargonPromptRule = `- NO MARKETING ADJECTIVES: do not write "robust", "seamless", "frictionless", "empower", "unlock", "streamline", "best practices", or "value-add". Each one hides a measurable claim: name the failure it survives, the step the user skips, or the thing the user can now do. "A robust cache" → "the cache survives a broker restart"; "seamless migration" → "the migration needs no downtime".`

// SignpostAdverbPromptRule backs KindSignpostAdverb: the sentence-opening
// "Moreover,"/"Furthermore," that narrates structure instead of content.
const SignpostAdverbPromptRule = `- NO SIGNPOST ADVERBS: do not open a sentence with "Moreover,", "Furthermore,", "Additionally,", "Consequently,", "Notably,", or "In addition,". The connection between two facts is carried by the facts themselves. If the second sentence adds a separate fact, start it with that fact.`

// AnnouncementHypePromptRule backs KindAnnouncementHype: launch-post affect
// and empty "the landscape is shifting" framing.
const AnnouncementHypePromptRule = `- NO ANNOUNCEMENT AFFECT: do not write "we're excited to share", "thrilled to announce", or "the landscape is shifting/evolving". State what shipped, for whom, and what changes; the reader supplies the enthusiasm.`

// ShortDramaticRunPromptRule backs KindShortDramaticRun: the clipped
// three- or four-sentence run that manufactures emphasis, especially in an
// opening. "The statement is real. The paper is real. The break is not." is
// the motivating shape.
const ShortDramaticRunPromptRule = `- NO SHORT-DRAMATIC RUNS: do not stack three or four clipped declaratives to manufacture emphasis ("The statement is real. The paper is real. The break is not."). Connect the facts in one or two complete sentences, or give each sentence enough context to stand on its own. This is a hard rule for the opening.`

// CommaSplicePromptRule backs KindCommaSplice. The tell is a comma splice:
// two independent clauses joined by only a comma, which reads as disconnected
// staccato ("The meter climbs, the ticket sits untouched").
const CommaSplicePromptRule = `- CONNECT CLAUSES, DO NOT SPLICE THEM: do not join two independent clauses with only a comma ("The meter climbs, the ticket sits untouched"). Name the relationship: "The meter climbs while the ticket sits untouched", "The meter climbs, but the ticket sits untouched", or split into two sentences. Do not default to "and"; use it only when the clauses are genuinely additive.`

// SlopEntry is one catalog row: a detector plus its metadata.
type SlopEntry struct {
	ID         string
	Kind       SlopKind
	Scope      SlopScope
	Severity   SlopSeverity
	Label      string                  // human label used by the naturalness report
	Detect     func(string) StyleIssue // the primitive; unchanged behavior
	PromptText string                  // banned phrasing injected on the generation side (optional)
}

// slopCatalog is the one place tells live. Order is the DEFAULT iteration
// order; callers that need a specific order pass an explicit Kinds slice.
var slopCatalog = []SlopEntry{
	{ID: "SLOP-001", Kind: KindNegationAffirmation, Scope: ScopeAny, Severity: SeverityPenalty, Label: "negation-then-affirmation", Detect: DetectNegationAffirmation},
	{ID: "SLOP-002", Kind: KindAbstractReframe, Scope: ScopeAny, Severity: SeverityPenalty, Label: "abstract-reframing", Detect: DetectAbstractReframe},
	{ID: "SLOP-003", Kind: KindNotOnlyButAlso, Scope: ScopeAny, Severity: SeverityPenalty, Label: "not-only-but-also", Detect: DetectNotOnlyButAlso},
	{ID: "SLOP-004", Kind: KindFluff, Scope: ScopeBody, Severity: SeverityPenalty, Label: "fluff phrases", Detect: DetectFluffPhrases},
	{ID: "SLOP-005", Kind: KindVocab, Scope: ScopeBody, Severity: SeverityPenalty, Label: "AI-slop vocabulary", Detect: DetectAISlopWords},
	{ID: "SLOP-006", Kind: KindVerbSubstitution, Scope: ScopeBody, Severity: SeverityPenalty, Label: "verb substitutions", Detect: DetectVerbSubstitutions},
	{ID: "SLOP-007", Kind: KindRhetoricalQA, Scope: ScopeBody, Severity: SeverityPenalty, Label: "rhetorical Q&A", Detect: DetectRhetoricalQAndA},
	{ID: "SLOP-008", Kind: KindDramaticFragment, Scope: ScopeBody, Severity: SeverityPenalty, Label: "dramatic fragment", Detect: DetectDramaticFragment},
	{ID: "SLOP-009", Kind: KindStaccatoBurst, Scope: ScopeBody, Severity: SeverityPenalty, Label: "staccato burst", Detect: DetectStaccatoBurst},
	{ID: "SLOP-019", Kind: KindCommaSplice, Scope: ScopeBody, Severity: SeverityPenalty, Label: "comma-spliced clauses", Detect: DetectCommaSplice, PromptText: CommaSplicePromptRule},
	{ID: "SLOP-010", Kind: KindTransitionOpener, Scope: ScopeBody, Severity: SeverityPenalty, Label: "transition openers", Detect: DetectTransitionOpener},
	{ID: "SLOP-011", Kind: KindVendorFanboy, Scope: ScopeBody, Severity: SeverityPenalty, Label: "vendor-fanboy tone", Detect: DetectVendorFanboyTone},
	{ID: "SLOP-012", Kind: KindBegsTheQuestion, Scope: ScopeBody, Severity: SeverityPenalty, Label: "begs the question", Detect: DetectBegsTheQuestion},
	{ID: "SLOP-013", Kind: KindUncitedAuthority, Scope: ScopeBody, Severity: SeverityPenalty, Label: "uncited authority", Detect: DetectUncitedAppealToAuthority},
	{ID: "SLOP-014", Kind: KindCapabilityToOutcome, Scope: ScopeBody, Severity: SeverityPenalty, Label: "capability-to-outcome", Detect: DetectCapabilityToOutcome},
	// Advisory: closes the "Why X Matters" detector gap. Excluded from the
	// default selection so it never shifts an existing caller's output; runs
	// only when named in SlopOptions.Kinds. Prompt side is SignificanceHeadingPromptRule.
	{ID: "SLOP-015", Kind: KindSignificanceHeading, Scope: ScopeHeading, Severity: SeverityAdvisory, Label: "significance heading", Detect: DetectSignificanceHeading, PromptText: SignificanceHeadingPromptRule},
	// [SPEC-232] Sourcing tells: single-source parroting, laundered citations,
	// and scope inflation. Penalty severity; wired explicitly into the quality
	// scorer (utils.AnalyzeContentQuality) and the naturalness rewrite loop
	// (pipeline naturalness_judge) by naming their Kinds, and into the generation
	// prompt via the *PromptRule consts above.
	{ID: "SLOP-016", Kind: KindSecondhandCitation, Scope: ScopeBody, Severity: SeverityPenalty, Label: "secondhand citation", Detect: DetectSecondhandCitation, PromptText: SecondhandCitationPromptRule},
	{ID: "SLOP-017", Kind: KindRelayAttribution, Scope: ScopeBody, Severity: SeverityPenalty, Label: "relay attribution", Detect: DetectRelayAttribution, PromptText: RelayAttributionPromptRule},
	{ID: "SLOP-018", Kind: KindOverclaimScope, Scope: ScopeBody, Severity: SeverityPenalty, Label: "overclaim scope", Detect: DetectOverclaimScope, PromptText: OverclaimScopePromptRule},
	// Enterprise-marketing vocabulary that survives the fluff list; a penalty,
	// never a block (found 2026-12-03: "robust/seamless/empower/unlock" scored
	// clean). Prompt side is CorporateJargonPromptRule.
	{ID: "SLOP-020", Kind: KindCorporateJargon, Scope: ScopeBody, Severity: SeverityPenalty, Label: "marketing jargon", Detect: DetectCorporateJargon, PromptText: CorporateJargonPromptRule},
	// Signpost adverbs mid-text ("Moreover,") and launch-post affect. Both are
	// penalties: they read as AI even when the facts are fine.
	{ID: "SLOP-021", Kind: KindSignpostAdverb, Scope: ScopeBody, Severity: SeverityPenalty, Label: "signpost adverbs", Detect: DetectSignpostAdverbs, PromptText: SignpostAdverbPromptRule},
	{ID: "SLOP-022", Kind: KindAnnouncementHype, Scope: ScopeBody, Severity: SeverityPenalty, Label: "announcement hype", Detect: DetectAnnouncementHype, PromptText: AnnouncementHypePromptRule},
	// Clipped runs of three or four short declaratives ("The statement is real.
	// The paper is real. The break is not.") that staccato_burst misses because
	// it requires five. Lead runs are also wired into the hard lead gate.
	{ID: "SLOP-023", Kind: KindShortDramaticRun, Scope: ScopeBody, Severity: SeverityPenalty, Label: "short dramatic sentence run", Detect: DetectShortDramaticRun, PromptText: ShortDramaticRunPromptRule},
}

// catalogByKind indexes slopCatalog for O(1) lookup by kind.
var catalogByKind = func() map[SlopKind]SlopEntry {
	m := make(map[SlopKind]SlopEntry, len(slopCatalog))
	for _, e := range slopCatalog {
		m[e.Kind] = e
	}
	return m
}()

// CatalogEntry returns the catalog row for a kind (ok=false if unknown).
func CatalogEntry(kind SlopKind) (SlopEntry, bool) {
	e, ok := catalogByKind[kind]
	return e, ok
}

// AllSlopKinds returns every catalog kind in catalog order, INCLUDING advisory
// entries. Used by SPEC-215 persistence, which records the full slop profile
// (the significance-heading advisory included) even though the scorer excludes
// advisory entries.
func AllSlopKinds() []SlopKind {
	kinds := make([]SlopKind, 0, len(slopCatalog))
	for _, e := range slopCatalog {
		kinds = append(kinds, e.Kind)
	}
	return kinds
}

// SlopFinding is one fired detector: its catalog metadata plus the underlying
// StyleIssue (count, examples, description, fix instruction).
type SlopFinding struct {
	CatalogID string
	Kind      SlopKind
	Scope     SlopScope
	Severity  SlopSeverity
	Label     string
	Issue     StyleIssue
}

// SlopReport is the read-only verdict AnalyzeSlop returns. Findings are in the
// order the detectors ran (caller-supplied Kinds order, else catalog order),
// and ONLY include detectors that fired (Count > 0).
type SlopReport struct {
	Findings []SlopFinding
}

// TotalCount sums the occurrence counts across all findings.
func (r SlopReport) TotalCount() int {
	n := 0
	for _, f := range r.Findings {
		n += f.Issue.Count
	}
	return n
}

// CountKind returns the occurrence count for one kind (0 if it did not fire).
func (r SlopReport) CountKind(kind SlopKind) int {
	for _, f := range r.Findings {
		if f.Kind == kind {
			return f.Issue.Count
		}
	}
	return 0
}

// Get returns the finding for a kind (ok=false if it did not fire).
func (r SlopReport) Get(kind SlopKind) (SlopFinding, bool) {
	for _, f := range r.Findings {
		if f.Kind == kind {
			return f, true
		}
	}
	return SlopFinding{}, false
}

// SlopOptions selects which catalog subset AnalyzeSlop runs.
//
//   - Kinds (ordered): run exactly these kinds, in this order. Byte-identical
//     migration relies on this — a caller passes the same detectors in the same
//     order it used before.
//   - Kinds empty: run every NON-advisory catalog entry, in catalog order.
//   - Scope: metadata stamped onto every finding (for SPEC-215 persistence);
//     does not affect selection.
type SlopOptions struct {
	Kinds  []SlopKind
	Scope  SlopScope
	Format SlopFormat
}

// AnalyzeSlop runs the selected catalog detectors over content and returns the
// findings that fired. This is the single detection interface the 6 historical
// compositions become thin adapters over. Pure/deterministic — no I/O, no LLM
// (the naturalness judge stays at its pipeline caller). [SPEC-214]
func AnalyzeSlop(content string, opts SlopOptions) SlopReport {
	content = normalizeInput(content, opts.Format)
	scope := opts.Scope
	if scope == "" {
		scope = ScopeAny
	}

	var entries []SlopEntry
	if len(opts.Kinds) > 0 {
		for _, k := range opts.Kinds {
			if e, ok := catalogByKind[k]; ok {
				entries = append(entries, e)
			}
		}
	} else {
		for _, e := range slopCatalog {
			if e.Severity == SeverityAdvisory {
				continue
			}
			entries = append(entries, e)
		}
	}

	var report SlopReport
	for _, e := range entries {
		issue := e.Detect(content)
		if issue.Count == 0 {
			continue
		}
		report.Findings = append(report.Findings, SlopFinding{
			CatalogID: e.ID,
			Kind:      e.Kind,
			Scope:     scope,
			Severity:  e.Severity,
			Label:     e.Label,
			Issue:     issue,
		})
	}
	return report
}

// normalizeInput wraps plain-text blocks in <p> tags so paragraph- and
// lead-scoped detectors behave the same as they do on HTML. HTML input is
// passed through untouched.
func normalizeInput(content string, format SlopFormat) string {
	if format != FormatPlain {
		return content
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	blocks := strings.Split(content, "\n\n")
	var b strings.Builder
	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		b.WriteString("<p>")
		escaped := html.EscapeString(block)
		// Detectors match apostrophe-bearing tells ("Here's what you need to
		// know", "isn't just X, it's Y"). Escaping turned every apostrophe into
		// &#39;, so those patterns silently never fired on plain input. Put the
		// apostrophe back; a bare ' cannot open a tag, so escaping it buys
		// nothing.
		escaped = strings.ReplaceAll(escaped, "&#39;", "'")
		b.WriteString(escaped)
		b.WriteString("</p>\n")
	}
	return b.String()
}
