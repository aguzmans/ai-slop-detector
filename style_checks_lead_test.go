package slop

import "testing"

// [SPEC-211] The live failure: post 27190 ("How to Run Linux MicroVM on Mac")
// auto-published with an antithesis-reframe opener. The lead gate must catch it.
func TestDetectLeadSlop_CatchesAntithesisOpener(t *testing.T) {
	content := `<p>The most revealing number in the story of running Linux on Apple hardware is not a benchmark. It is a sentence from Docker's engineering team explaining why they wrote their own microVM runtime from scratch for macOS support.</p>
<nav class="wp-block-toc"><p><strong>Table of Contents</strong></p></nav>
<h2>Why the Old Stack Failed</h2>
<p>For two decades, running Linux on a Mac meant emulating an x86 machine inside QEMU or running containers that shared the host kernel, and both approaches broke when Apple moved to ARM silicon in 2020.</p>`
	got := DetectLeadSlop(content)
	if got.Count == 0 {
		t.Fatal("expected lead slop to be detected on the 27190 antithesis opener")
	}
}

// The Karmada opener that --slop-check missed: a single-sentence comma
// antithesis plus a pseudo-profound copula. Both must trip the hard lead gate.
func TestDetectLeadSlop_CatchesKarmadaCommaOpener(t *testing.T) {
	content := `<p>Karmada's CNCF graduation is a maturity signal, not an instruction to add a control plane. The distinction is the whole decision. The project has been a CNCF sandbox project since 2021 and graduated in September 2026.</p>`
	got := DetectLeadSlop(content)
	if got.Count == 0 {
		t.Fatal("expected the Karmada comma-antithesis opener to trip the lead gate")
	}
}

// A plain, direct opener (the hand-fixed version) must NOT trip the gate.
func TestDetectLeadSlop_CleanOpenerPasses(t *testing.T) {
	content := `<p>Running Linux on Apple hardware runs into a problem the cloud never had to solve. Docker's engineering team found that Firecracker, the most widely deployed microVM runtime, has no native support for macOS, so they wrote their own from scratch.</p>
<h2>Why the Old Stack Failed</h2>
<p>For two decades, running Linux on a Mac meant emulating an x86 machine inside QEMU or running containers that shared the host kernel.</p>`
	if got := DetectLeadSlop(content); got.Count != 0 {
		t.Fatalf("clean opener should pass the lead gate, got %d (%v)", got.Count, got.Examples)
	}
}

// Slop deeper in the article (past the first three paragraphs) must NOT trip the
// lead gate — the gate is deliberately scoped to the opening to stay high-precision.
func TestDetectLeadSlop_IgnoresSlopBelowTheLead(t *testing.T) {
	content := `<p>Running Linux on Apple hardware runs into a problem the cloud never had to solve, because the microVM stack that powers AWS Lambda assumes Linux and KVM underneath it.</p>
<p>A microVM boots a real kernel in tens of milliseconds, which is what makes it usable for per-request isolation on developer machines and in CI runners alike.</p>
<p>Apple's Virtualization framework exposes just enough of the hypervisor for a native VMM to schedule guest CPUs and map memory without emulating a full PC underneath.</p>
<h2>The Trade-offs</h2>
<p>This is not a benchmark. It is a design choice about where the isolation boundary sits when the guest and host share an architecture.</p>`
	// The antithesis slop is in the fourth paragraph — past the 3-paragraph lead.
	if got := DetectLeadSlop(content); got.Count != 0 {
		t.Fatalf("lead gate should ignore slop below the opening, got %d (%v)", got.Count, got.Examples)
	}
}

// The TOC label and short captions must be skipped when locating the lead.
func TestExtractLead_SkipsBoilerplate(t *testing.T) {
	content := `<nav class="wp-block-toc"><p><strong>Table of Contents</strong></p></nav>
<p>Short caption.</p>
<p>This is the first substantial narrative paragraph of the article, long enough to clear the boilerplate threshold and be treated as the real opening prose.</p>`
	lead := ExtractLead(content)
	if lead == "" || len(lead) < leadMinParaChars {
		t.Fatalf("expected the first substantial paragraph as the lead, got %q", lead)
	}
	if lead == "Table of Contents" || lead == "Short caption." {
		t.Fatalf("boilerplate leaked into the lead: %q", lead)
	}
}
