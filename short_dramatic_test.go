package slop

import "testing"

func TestShortDramaticRun_OpeningTriplet(t *testing.T) {
	content := `<p>The joint statement is real. The Anthropic paper is real. The RSA break is not. Here is what the evidence actually supports, and what would have to happen before the rumor becomes a security event.</p>`
	got := DetectShortDramaticRun(content)
	if got.Count != 1 {
		t.Fatalf("expected one short-dramatic run, got %d (%v)", got.Count, got.Examples)
	}
	if len(got.Examples) != 1 || got.Examples[0] == "" {
		t.Fatalf("expected the run as an example, got %v", got.Examples)
	}
}

func TestShortDramaticRun_LeadFourVeryShort(t *testing.T) {
	content := `<p>Alpha is here. Beta is here. Gamma is here. Delta is next.</p>`
	if got := DetectShortDramaticRun(content); got.Count != 1 {
		t.Fatalf("expected the four-sentence lead run, got %d (%v)", got.Count, got.Examples)
	}
}

func TestShortDramaticRun_BodyFourWithNegation(t *testing.T) {
	long := `<p>This paragraph is deliberately long enough that it cannot be mistaken for a clipped run, because the detector treats the first three substantial paragraphs as the lead.</p>`
	content := long + long + long + `<p>The disk is full. The cache is full. The queue is full. The retry is not.</p>`
	if got := DetectShortDramaticRun(content); got.Count != 1 {
		t.Fatalf("expected the body run, got %d (%v)", got.Count, got.Examples)
	}
}

func TestShortDramaticRun_PlainShortSentencesPass(t *testing.T) {
	content := `<p>Docker wrote a runtime. It boots in milliseconds. The team shipped it.</p>`
	if got := DetectShortDramaticRun(content); got.Count != 0 {
		t.Fatalf("plain concise prose should pass, got %d (%v)", got.Count, got.Examples)
	}
}

func TestShortDramaticRun_TwoOfThreeWithNegation(t *testing.T) {
	long := `<p>This paragraph is deliberately long enough that it cannot be mistaken for a clipped run, because the detector treats the first three substantial paragraphs as the lead.</p>`
	content := long + long + long + `<p>No breach. No key dumped in a pastebin. No CVE, because there was no vulnerability to assign one to.</p>`
	got := DetectShortDramaticRun(content)
	if got.Count != 1 {
		t.Fatalf("expected two-of-three negative fragments to fire, got %d (%v)", got.Count, got.Examples)
	}
}

func TestShortDramaticRun_TwoOfThreeWithBuriedNotPasses(t *testing.T) {
	long := `<p>This paragraph is deliberately long enough that it cannot be mistaken for a clipped run, because the detector treats the first three substantial paragraphs as the lead.</p>`
	content := long + long + long + `<p>The patch shipped. The build passed. The fix is not a rewrite of the scheduler.</p>`
	if got := DetectShortDramaticRun(content); got.Count != 0 {
		t.Fatalf("a single buried negation should not fire, got %d (%v)", got.Count, got.Examples)
	}
}

func TestShortDramaticRun_TwoOfThreeWithoutNegationPasses(t *testing.T) {
	long := `<p>This paragraph is deliberately long enough that it cannot be mistaken for a clipped run, because the detector treats the first three substantial paragraphs as the lead.</p>`
	content := long + long + long + `<p>The build passed. The deploy is healthy. The team will review the rollout metrics on Friday.</p>`
	if got := DetectShortDramaticRun(content); got.Count != 0 {
		t.Fatalf("plain short-then-long prose should pass, got %d (%v)", got.Count, got.Examples)
	}
}

func TestShortDramaticRun_FiveSentencesLeftToStaccato(t *testing.T) {
	content := `<p>One. Two. Three. Four. Five.</p>`
	if got := DetectShortDramaticRun(content); got.Count != 0 {
		t.Fatalf("five-sentence runs belong to staccato_burst, got %d (%v)", got.Count, got.Examples)
	}
	if got := DetectStaccatoBurst(content); got.Count == 0 {
		t.Fatal("expected staccato_burst to catch the five-sentence run")
	}
}

func TestShortDramaticRun_LongSentencesPass(t *testing.T) {
	content := `<p>This sentence is long enough to carry its own context without relying on a clipped follow-up. This one also has enough words to avoid the short-run heuristic entirely.</p>`
	if got := DetectShortDramaticRun(content); got.Count != 0 {
		t.Fatalf("long sentences should pass, got %d (%v)", got.Count, got.Examples)
	}
}

func TestLeadSlop_CatchesShortDramaticOpening(t *testing.T) {
	content := `<p>The joint statement is real. The Anthropic paper is real. The RSA break is not. Here is what the evidence actually supports, and what would have to happen before the rumor becomes a security event.</p>`
	if got := DetectLeadSlop(content); got.Count == 0 {
		t.Fatal("expected the short-dramatic opening to trip the lead gate")
	}
}
