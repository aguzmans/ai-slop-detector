package slop

import (
	"reflect"
	"testing"
)

// slopSampleContent triggers a spread of detectors so the equivalence checks
// below exercise real firings, not just empty results.
const slopSampleContent = `<h2>Why 5 Microseconds Matters in 2026</h2>
<p>The system is not a database. It is a cache. It is not only fast but also reliable.
That is the market's way of saying demand is soft. Studies show adoption is rising.
This solution will leverage synergy to utilize best-in-class, industry-leading tooling.
The report demonstrates that whereas latency fell, throughput elevated.</p>
<p>Consequently, the numbers tell a story. It stands as a testament. This begs the question.</p>`

// [SPEC-214] AnalyzeSlop must wrap each catalog detector FAITHFULLY: for any
// content, a single-kind query returns exactly what the underlying Detect*
// function returns. This is the byte-identical guarantee every caller
// migration relies on.
func TestAnalyzeSlop_WrapsDetectorsFaithfully(t *testing.T) {
	for _, e := range slopCatalog {
		want := e.Detect(slopSampleContent)
		report := AnalyzeSlop(slopSampleContent, SlopOptions{Kinds: []SlopKind{e.Kind}})
		got, fired := report.Get(e.Kind)
		if want.Count == 0 {
			if fired {
				t.Errorf("%s: detector did not fire but AnalyzeSlop reported a finding", e.Kind)
			}
			continue
		}
		if !fired {
			t.Errorf("%s: detector fired (count %d) but AnalyzeSlop returned no finding", e.Kind, want.Count)
			continue
		}
		if !reflect.DeepEqual(got.Issue, want) {
			t.Errorf("%s: AnalyzeSlop Issue != direct Detect result\n got: %+v\nwant: %+v", e.Kind, got.Issue, want)
		}
	}
}

// [SPEC-214] The default (empty-Kinds) selection excludes advisory entries, so
// adding the significance-heading detector never shifts an existing caller's
// output or the auto-publish threshold.
func TestAnalyzeSlop_DefaultExcludesAdvisory(t *testing.T) {
	report := AnalyzeSlop(slopSampleContent, SlopOptions{})
	if _, fired := report.Get(KindSignificanceHeading); fired {
		t.Error("advisory significance_heading must NOT appear in the default selection")
	}
	// But it fires when explicitly requested.
	req := AnalyzeSlop(slopSampleContent, SlopOptions{Kinds: []SlopKind{KindSignificanceHeading}})
	if req.CountKind(KindSignificanceHeading) == 0 {
		t.Error("significance_heading should fire on the sample when explicitly requested")
	}
}

// [SPEC-214] The scorer (AnalyzeContentQuality caller #6) reads these six kinds
// via AnalyzeSlop. Confirm each equals the count the inline regex produced, so
// no penalty and no 80-threshold behavior shifts.
func TestAnalyzeSlop_ScorerKindCountsMatchRawRegex(t *testing.T) {
	noCode := StripCodeBlocks(slopSampleContent)
	report := AnalyzeSlop(slopSampleContent, SlopOptions{Kinds: []SlopKind{
		KindNegationAffirmation, KindNotOnlyButAlso, KindAbstractReframe,
		KindVerbSubstitution, KindVocab, KindBegsTheQuestion,
	}})
	cases := []struct {
		kind SlopKind
		raw  int
	}{
		{KindNegationAffirmation, len(negationAffirmationSpans(noCode))},
		{KindNotOnlyButAlso, len(NotOnlyButAlsoRe.FindAllStringIndex(noCode, -1))},
		{KindAbstractReframe, len(abstractReframeMatches(noCode))},
		{KindVerbSubstitution, len(verbSubstitutionRe.FindAllStringIndex(noCode, -1))},
		{KindVocab, len(slopVocabRe.FindAllStringIndex(noCode, -1))},
		{KindBegsTheQuestion, len(beggingTheQuestionRe.FindAllStringIndex(noCode, -1))},
	}
	for _, c := range cases {
		if got := report.CountKind(c.kind); got != c.raw {
			t.Errorf("%s: AnalyzeSlop count %d != raw regex count %d", c.kind, got, c.raw)
		}
	}
}

// [SPEC-214] DetectSignificanceHeading: fires only on manufactured-significance
// HEADINGS, never on ordinary section titles or body prose.
func TestDetectSignificanceHeading(t *testing.T) {
	fire := []string{
		`<h2>Why 5 Microseconds Matters in 2026</h2>`,
		`<h3>What JIT Means for Startups</h3>`,
		`<h2 id="x">The Real Reason Prices Rose</h2>`,
	}
	for _, s := range fire {
		if DetectSignificanceHeading(s).Count == 0 {
			t.Errorf("expected significance heading to fire on %q", s)
		}
	}
	quiet := []string{
		`<h2>Break-Even Math for JIT</h2>`,
		`<h2>Installation and Setup</h2>`,
		`<p>Why this matters is that latency fell.</p>`, // body prose, not a heading
	}
	for _, s := range quiet {
		if DetectSignificanceHeading(s).Count != 0 {
			t.Errorf("did NOT expect significance heading to fire on %q", s)
		}
	}
}

func TestAnalyzeSlop_PlainTextFormat(t *testing.T) {
	report := AnalyzeSlop(
		"The token meter climbs, the ticket sits untouched.",
		SlopOptions{Format: FormatPlain},
	)
	if got := report.CountKind(KindCommaSplice); got != 1 {
		t.Errorf("plain-text comma splice count = %d, want 1; findings: %+v", got, report.Findings)
	}
}
