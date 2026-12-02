package slop

import "testing"

// [SPEC-152] The "no longer … It is …" antithesis (negation carried by "no
// longer" instead of the literal "not") must be caught — the exact evasion that
// shipped on post 26955.
func TestNegationAffirmation_NoLongerVariant(t *testing.T) {
	slop := "<p>The 2026 semiconductor supply chain is no longer the story of one bottleneck. It is a map of four overlapping geopolitical pressure points.</p>"
	if got := DetectNegationAffirmation(slop).Count; got == 0 {
		t.Error("'no longer X. It is Y.' antithesis must be detected (variant 6)")
	}
	// Ordinary "no longer" with no affirmation follow-on must NOT fire.
	clean := "<p>The driver is no longer supported. Upgrade before the next release.</p>"
	if got := DetectNegationAffirmation(clean).Count; got != 0 {
		t.Errorf("plain 'no longer' without affirmation must not fire, got %d", got)
	}
}

// [SPEC-209] The structural reframe / explainer slop that survives the lexical
// filters must be caught.
func TestDetectAbstractReframe(t *testing.T) {
	positives := []string{
		"That is the market's way of saying the chip trade has become a story about supply.",
		"That concentration matters because HBM is the memory that AI accelerators need.",
		"The numbers tell a clear story.",
		"The lead-time spread tells the same story about scarcity.",
		"a story about who gets squeezed when the physical supply chain tightens",
		"This is the tension at the heart of the AI compute market.",
		"The scale underscores why pricing matters here.",
		"The key takeaway: paying for speed only makes sense past a threshold.",
		"The distinction is the whole decision.",
	}
	for _, p := range positives {
		if got := DetectAbstractReframe("<p>" + p + "</p>").Count; got == 0 {
			t.Errorf("expected reframe slop to be detected in: %q", p)
		}
	}

	// False-positive guards: ordinary prose must NOT fire.
	negatives := []string{
		"Latency matters because users abandon slow pages.",   // no demonstrative before "matters because"
		"The API returns the story object as JSON.",           // "story" but not a reframe
		"We placed the cache at the edge of the network.",     // not "at the heart of"
		"The cluster tells clients which node is the leader.", // "tells" but no "story"
	}
	for _, n := range negatives {
		if got := DetectAbstractReframe("<p>" + n + "</p>").Count; got != 0 {
			t.Errorf("false positive on ordinary prose: %q (count=%d)", n, got)
		}
	}
}

// Both new families must flow through the shared gate so enhance_quality is told
// to fix them and the quality scorer penalises them.
func TestStructuralSlop_WiredIntoGate(t *testing.T) {
	slop := "<p>The supply chain is no longer the story of one bottleneck. It is a map of pressure points. That is the market's way of saying who gets squeezed.</p>"
	if !HasFixableStyleIssues(slop) {
		t.Error("structural slop must make HasFixableStyleIssues true")
	}
	if instr := BuildSurgicalStyleInstructions(slop); instr == "" {
		t.Error("structural slop must produce surgical fix instructions")
	}
}
