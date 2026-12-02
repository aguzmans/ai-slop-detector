package slop

import "testing"

// [SPEC-232] Secondhand/laundered citation detector: fires on citations that
// route through an intermediary, stays quiet on a direct primary citation.
func TestDetectSecondhandCitation(t *testing.T) {
	fires := []string{
		`<p>Benchmarkit's 2025 report, cited by CloudZero, puts median gross margin at 77%.</p>`,
		`<p>ICONIQ's survey via TechTimes projects AI margins near 52%.</p>`,
		`<p>Gartner, cited in InfoWorld, forecasts triple usage by 2027.</p>`,
		`<p>The figure, as reported by PYMNTS, matches the earlier estimate.</p>`,
	}
	for _, c := range fires {
		if got := DetectSecondhandCitation(c).Count; got == 0 {
			t.Errorf("expected secondhand-citation to fire on %q", c)
		}
	}
	clean := []string{
		`<p>Median gross margin is 77% (<a href="https://benchmarkit.ai/report">Benchmarkit 2025</a>).</p>`,
		`<p>We fetched the data via the REST API and cached it locally.</p>`, // "via" without a source noun
		`<p>Gartner forecasts triple usage by 2027 in its own press release.</p>`,
	}
	for _, c := range clean {
		if got := DetectSecondhandCitation(c).Count; got != 0 {
			t.Errorf("expected NO secondhand-citation on %q, got %d", c, got)
		}
	}
}

// [SPEC-232] Relay-attribution detector only fires when attribution-first prose
// dominates (density threshold), not on a normally-cited post.
func TestDetectRelayAttribution(t *testing.T) {
	// Dense relay: nearly every sentence fronts an authority. Short doc so the
	// per-1k-words density is high.
	relay := `<p>According to CloudZero, margins are tight. Benchmarkit reports a 14% rise.
ICONIQ says inference dominates COGS. According to TechTimes, growth slowed to 25%.
Phoenix Strategy notes valuations track NRR.</p>`
	if got := DetectRelayAttribution(relay).Count; got < attributionDensityMinCount {
		t.Errorf("expected relay-attribution to fire on dense relay prose, got %d", got)
	}

	// Balanced: facts lead, one attribution across a long body -> below threshold.
	balanced := `<p>Median private SaaS gross margin sits near 77%. Subscription lines run higher,
often 80% or more, because the marginal cost of another seat is small. Cloud
delivery still carries real variable COGS: compute, storage, egress, and support
all scale with usage. According to the 2025 Benchmarkit survey, the blended figure
has held steady for three years. Teams that treat gross margin as fixed miss the
inference bill entirely, which is where AI-native products diverge from classic
SaaS. The gap is 20 to 30 points and it shows up as a variable, not a one-time,
cost. That single difference reshapes how a finance team models unit economics.</p>`
	if got := DetectRelayAttribution(balanced).Count; got != 0 {
		t.Errorf("expected NO relay-attribution on balanced prose, got %d", got)
	}
}

// [SPEC-232] Overclaim/scope detector fires on universal-law phrasing, stays
// quiet on the scoped/hedged rewrite.
func TestDetectOverclaimScope(t *testing.T) {
	fires := []string{
		`<p>Small models outperform frontier models on these tasks.</p>`,
		`<p>The only way to identify this is at the customer level.</p>`,
		`<p>Every business needs to track this metric.</p>`,
		`<p>This approach will always win.</p>`,
		`<p>Quantization universally improves throughput.</p>`,
	}
	for _, c := range fires {
		if got := DetectOverclaimScope(c).Count; got == 0 {
			t.Errorf("expected overclaim to fire on %q", c)
		}
	}
	clean := []string{
		`<p>On schema-bound extraction, fine-tuned small models matched GPT-class models in AT&T's deployment.</p>`,
		`<p>One way to identify this is at the customer level.</p>`,
		`<p>Many businesses track this metric.</p>`,
		`<p>This approach often wins for high-volume tasks.</p>`,
	}
	for _, c := range clean {
		if got := DetectOverclaimScope(c).Count; got != 0 {
			t.Errorf("expected NO overclaim on %q, got %d", c, got)
		}
	}
}
