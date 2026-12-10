package slop

import (
	"strings"
	"testing"
)

// Covers the gaps found on 2026-12-03 while testing slopcheck 0.0.3 against
// drafts and crafted samples: marketing jargon ("robust", "seamless",
// "empower", "unlock") scored clean, "Here's what you need to know" scored
// clean, and the contracted antithesis "X isn't just a patch, it's a rethink"
// scored clean. Each case pins the detection AND the precision guard that
// keeps ordinary technical prose clean.
func TestCorporateJargonDetector(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantCount int
		wantEx    []string
	}{
		{
			name:      "marketing sentence",
			input:     "We leverage a robust and seamless platform to empower teams and unlock value.",
			wantCount: 4,
			wantEx:    []string{"robust", "seamless", "empower", "unlock"},
		},
		{
			name:      "leverage without article still counts as fluff",
			input:     "Teams should leverage caching before adding replicas.",
			wantCount: 0,
		},
		{
			name:      "technical robustness stays clean",
			input:     "The kernel robustness tests pass after the patch.",
			wantCount: 0,
		},
		{
			name:      "plain incident prose stays clean",
			input:     "A malicious USB drive takes over an unpatched Linux machine when plugged in.",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			issue := DetectCorporateJargon(tc.input)
			if tc.name == "leverage without article still counts as fluff" {
				// leverage is deliberately the fluff detector's job, not jargon's.
				if issue.Count != 0 {
					t.Fatalf("jargon detector must not claim leverage: %+v", issue)
				}
				fluff := DetectFluffPhrases(tc.input)
				if fluff.Count != 1 {
					t.Fatalf("fluff detector should flag leverage once, got %+v", fluff)
				}
				return
			}
			if issue.Count != tc.wantCount {
				t.Fatalf("count = %d, want %d (%+v)", issue.Count, tc.wantCount, issue)
			}
			for _, want := range tc.wantEx {
				found := false
				for _, got := range issue.Examples {
					if got == want {
						found = true
					}
				}
				if !found {
					t.Fatalf("example %q missing from %v", want, issue.Examples)
				}
			}
		})
	}
}

func TestContractedAntithesis(t *testing.T) {
	fires := []string{
		"This isn't just a patch, it's a rethink of how the company approaches security.",
		"The release wasn't only a fix, it was a rebuild of the scheduler.",
	}
	for _, in := range fires {
		if got := DetectNegationAffirmation(in); got.Count == 0 {
			t.Fatalf("contracted antithesis not detected: %q", in)
		}
	}

	clean := []string{
		"It isn't small, it's medium.",
		"The build isn't reproducible on arm64 yet.",
	}
	for _, in := range clean {
		if got := DetectNegationAffirmation(in); got.Count != 0 {
			t.Fatalf("plain contrast wrongly flagged: %q (%+v)", in, got)
		}
	}
}

func TestDirectAddressFiller(t *testing.T) {
	fires := []string{
		"Here's what you need to know: the fix ships on Friday.",
		"Here is what you should know: the number was wrong.",
	}
	for _, in := range fires {
		if got := DetectFluffPhrases(in); got.Count == 0 {
			t.Fatalf("direct-address filler not detected: %q", in)
		}
	}

	clean := []string{
		"The report does not say what the outage cost.",
	}
	for _, in := range clean {
		if got := DetectFluffPhrases(in); got.Count != 0 {
			t.Fatalf("plain sentence wrongly flagged: %q (%+v)", in, got)
		}
	}
}

// The catalog row must be selectable by kind (the CLI's -kinds path) and must
// be included in the default non-advisory selection.
func TestCorporateJargonIsPenaltyAndDefault(t *testing.T) {
	entry, ok := CatalogEntry(KindCorporateJargon)
	if !ok {
		t.Fatal("KindCorporateJargon missing from catalog")
	}
	if entry.Severity != SeverityPenalty {
		t.Fatalf("severity = %q, want penalty", entry.Severity)
	}
	report := AnalyzeSlop("A robust and seamless migration.", SlopOptions{Format: FormatPlain})
	if report.CountKind(KindCorporateJargon) == 0 {
		t.Fatal("default selection did not run the jargon detector")
	}
	onlyJargon := AnalyzeSlop("A robust and seamless migration.", SlopOptions{
		Format: FormatPlain,
		Kinds:  []SlopKind{KindCorporateJargon},
	})
	if len(onlyJargon.Findings) != 1 || onlyJargon.Findings[0].Kind != KindCorporateJargon {
		t.Fatalf("explicit kind selection wrong: %+v", onlyJargon.Findings)
	}
}

// The plain-text path HTML-escapes input, which used to turn every apostrophe
// into &#39; and silently disable the apostrophe-bearing tells. This pins the
// end-to-end path (AnalyzeSlop, not the detector directly).
func TestPlainPathKeepsApostrophes(t *testing.T) {
	content := "Here's what you need to know: this isn't just a patch, it's a rethink."
	report := AnalyzeSlop(content, SlopOptions{Format: FormatPlain})
	if report.CountKind(KindFluff) == 0 {
		t.Fatal("direct-address filler missed through AnalyzeSlop plain path")
	}
	if report.CountKind(KindNegationAffirmation) == 0 {
		t.Fatal("contracted antithesis missed through AnalyzeSlop plain path")
	}
}

func TestSignpostAdverbs(t *testing.T) {
	fires := "The fix ships Friday. Moreover, the cache warms on boot. Furthermore, the retry count drops."
	if got := DetectSignpostAdverbs(fires); got.Count != 2 {
		t.Fatalf("signpost count = %d, want 2 (%+v)", got.Count, got)
	}
	clean := "The fix ships Friday because the cache warms on boot and the retry count drops."
	if got := DetectSignpostAdverbs(clean); got.Count != 0 {
		t.Fatalf("plain causal sentence flagged: %+v", got)
	}
}

func TestAnnouncementHype(t *testing.T) {
	fires := "We're excited to share the launch. Thrilled to announce 2.0. The landscape is shifting."
	if got := DetectAnnouncementHype(fires); got.Count != 3 {
		t.Fatalf("hype count = %d, want 2 (%+v)", got.Count, got)
	}
	clean := "The regulator published the final rule; banks have until March to comply."
	if got := DetectAnnouncementHype(clean); got.Count != 0 {
		t.Fatalf("plain news sentence flagged: %+v", got)
	}
}

// TestFixableStyleKindsIncludesV04 pins the v0.0.5 wiring: every new style
// tell from v0.0.4 must be in the surgical/enhance policy list, not just the
// self-check tool. This is the regression guard for the drift where
// corporate_jargon/signpost_adverb/announcement_hype were detectable but not
// fixable by the pipeline.
func TestFixableStyleKindsIncludesV04(t *testing.T) {
	want := []SlopKind{
		KindCorporateJargon,
		KindSignpostAdverb,
		KindAnnouncementHype,
		KindShortDramaticRun,
	}
	got := make(map[SlopKind]bool, len(FixableStyleKinds()))
	for _, k := range FixableStyleKinds() {
		got[k] = true
	}
	for _, k := range want {
		if !got[k] {
			t.Errorf("FixableStyleKinds missing %q", k)
		}
	}

	content := `<p>We're excited to share a robust, seamless platform. Moreover, it unlocks value. ` +
		`This paragraph deliberately contains enough words to break the run and let the next case stand alone without the five-sentence staccato detector. ` +
		`The launch is real. The demo is real. The benchmark is not.</p>`
	if !HasFixableStyleIssues(content) {
		t.Fatal("HasFixableStyleIssues missed v0.0.4 style tells")
	}
	instr := BuildSurgicalStyleInstructions(content)
	for _, label := range []string{"marketing jargon", "signpost adverb", "announcement hype", "short dramatic sentence run"} {
		if !strings.Contains(instr, label) {
			t.Errorf("surgical instructions missing %q:\n%s", label, instr)
		}
	}
}
