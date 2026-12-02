package slop

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// DetectNegationAffirmation
// ---------------------------------------------------------------------------

func TestDetectNegationAffirmation(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantCount int
		wantEx    []string // substrings expected in at least one example
	}{
		{
			name:      "clean content — no match",
			content:   "<p>The system is a cache. It stores keys.</p>",
			wantCount: 0,
		},
		{
			name:      "single two-sentence pattern",
			content:   "<p>The shift is not syntax. It is logic.</p>",
			wantCount: 1,
			wantEx:    []string{"is not syntax"},
		},
		{
			name:      "plural subject",
			content:   "<p>These tools are not replacements. They are supplements.</p>",
			wantCount: 1,
			wantEx:    []string{"are not replacements"},
		},
		{
			name:      "past tense",
			content:   "<p>The update was not a patch. It was a rewrite.</p>",
			wantCount: 1,
			wantEx:    []string{"was not a patch"},
		},
		{
			name:      "multiple occurrences",
			content:   "<p>The API is not stateful. It is stateless.</p><p>The model is not deterministic. It is probabilistic.</p>",
			wantCount: 2,
		},
		{
			name: "inside code block — excluded",
			content: `<pre><code>// This is not syntax. It is logic.
func foo() {}</code></pre>`,
			wantCount: 0,
		},
		{
			name: "pattern in prose but also code — only prose counted",
			content: `<pre><code>// The cache is not empty. It is full.</code></pre>
<p>The approach is not optional. It is required.</p>`,
			wantCount: 1,
		},
		{
			name:      "empty content",
			content:   "",
			wantCount: 0,
		},
		{
			name:    "This subject variant",
			content: "<p>This design is not accidental. This is intentional.</p>",
			// "This is not accidental" should not match — the trailing subject must
			// be It/They/This/These/Those and the preceding clause needs "is not".
			// "This design is not accidental. This is intentional." — no match
			// because the affirmation subject is "This" which IS in our list,
			// so this DOES match.
			wantCount: 1,
		},
		// [SPEC-152] restated-subject + interrogative reframing — the verbatim
		// Tourmaline sentence. Affirmation subject "The question" is a restated
		// noun, not a pronoun, so the original pronoun-only matcher missed it.
		{
			name:      "restated subject (Tourmaline asset question)",
			content:   "<p>The asset question is not whether Tourmaline owns hydrocarbons. The question is how much economic value those assets create per share after capital spending.</p>",
			wantCount: 1,
			wantEx:    []string{"is not whether"},
		},
		// [SPEC-152] verb negation, copula-free — the verbatim Tourmaline sentence.
		// "does not need ... It does need" evades the copula-only matcher.
		{
			name:      "verb negation (Tourmaline does not need)",
			content:   "<p>Tourmaline does not need perfect commodity markets to work as an investment. It does need credible evidence that management can protect returns when commodity pricing is less favorable.</p>",
			wantCount: 1,
			wantEx:    []string{"does not need"},
		},
		// [SPEC-152] precision: a restated-determiner sentence with a DIFFERENT
		// head noun is ordinary prose, not antithesis — must not fire.
		{
			name:      "restated determiner, different noun — no match",
			content:   "<p>Revenue was not strong. The company cut guidance.</p>",
			wantCount: 0,
		},
		// [SPEC-152] precision: verb negation with a DIFFERENT verb is a normal
		// contrast, not the repeated-verb antithesis — must not fire.
		{
			name:      "verb negation, different verb — no match",
			content:   "<p>Sales did not grow. Costs did fall.</p>",
			wantCount: 0,
		},
		// [SPEC-152] variant 5: interrogative reframe split by a short confirming
		// sentence ("It does.") — the evasion the enhance LLM produced on the
		// post-21417 refresh. Verbatim from that rewrite.
		{
			name:      "interrogative reframe bridged by short sentence",
			content:   "<p>The valuation debate is not whether Tourmaline owns a large asset base. It does. The debate is whether the market should value that asset base closer to long-cycle reserves.</p>",
			wantCount: 1,
			wantEx:    []string{"is not whether"},
		},
		// [SPEC-152] precision: a short intervening sentence WITHOUT the double
		// "is not whether ... is whether/how" interrogative framing is ordinary
		// prose — variant 5 must not fire.
		{
			name:      "short intervening sentence, not interrogative — no match",
			content:   "<p>The plan is not final. It changes. The team is small.</p>",
			wantCount: 0,
		},
		// [SPEC-152] variant 2 in isolation: restated head noun, NOT interrogative
		// and NOT a pronoun affirmation (so only variant 2 can fire).
		{
			name:      "restated subject only (no interrogative, no pronoun)",
			content:   "<p>The cache is not the bottleneck. The cache is the fix.</p>",
			wantCount: 1,
			wantEx:    []string{"is not the bottleneck"},
		},
		// [SPEC-152] variant 3 in isolation: interrogative reframe where the two
		// subjects DIFFER ("test" vs "win"), so variant 2 cannot fire — proves
		// variant 3 stands alone.
		{
			name:      "interrogative reframe only (subjects differ)",
			content:   "<p>The real test is not whether prices rise. The win is how fast margins recover.</p>",
			wantCount: 1,
			wantEx:    []string{"is not whether"},
		},
		// [SPEC-152] summation across DIFFERENT variants: a variant-1 instance and
		// a variant-4 instance in one document count as 2 (merge must not collapse
		// distinct, non-overlapping instances).
		{
			name:      "two different variants — counts both",
			content:   "<p>The API is not stateful. It is stateless.</p><p>The fund does not need perfect markets. It does need discipline.</p>",
			wantCount: 2,
		},
		// [SPEC-152] code-block exclusion applies to the new variants too: a
		// restated-subject instance inside <code> must not fire.
		{
			name:      "new variant inside code block — excluded",
			content:   "<pre><code>The cache is not the bottleneck. The cache is the fix.</code></pre>",
			wantCount: 0,
		},
		// [SPEC-152] variant 7: the antithesis compressed into one sentence.
		// Verbatim from the Karmada opening that --slop-check missed.
		{
			name:      "single-sentence comma antithesis (Karmada)",
			content:   "<p>Karmada’s CNCF graduation is a maturity signal, not an instruction to add a control plane.</p>",
			wantCount: 1,
			wantEx:    []string{"maturity signal"},
		},
		// [SPEC-152] the sentence terminator is followed by an HTML entity
		// (&rdquo;) before the pronoun; the matcher must tolerate it.
		{
			name:      "two-sentence antithesis with HTML entities",
			content:   "<p>The right question is not &ldquo;should we use Karmada?&rdquo; It is &ldquo;which boundary are you managing?&rdquo;</p>",
			wantCount: 1,
		},
		// Precision: a comma contrast with no articles is ordinary prose.
		{
			name:      "comma contrast without articles — no match",
			content:   "<p>The result is fast, not cheap.</p>",
			wantCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectNegationAffirmation(tc.content)
			if got.Count != tc.wantCount {
				t.Errorf("Count = %d, want %d", got.Count, tc.wantCount)
			}
			if tc.wantCount == 0 {
				if got.Description != "" || got.Instruction != "" {
					t.Error("zero-count result should have empty Description/Instruction")
				}
				return
			}
			if got.Description == "" {
				t.Error("non-zero count should have Description set")
			}
			if got.Instruction == "" {
				t.Error("non-zero count should have Instruction set")
			}
			for _, want := range tc.wantEx {
				found := false
				for _, ex := range got.Examples {
					if strings.Contains(strings.ToLower(ex), strings.ToLower(want)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected example containing %q, got %v", want, got.Examples)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// [SPEC-079] DetectNotOnlyButAlso
// ---------------------------------------------------------------------------

func TestDetectNotOnlyButAlso(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantCount int
		wantEx    []string
	}{
		{
			name: "SpaceX motivating sentence",
			content: "<p>In 2026, SpaceX is not only scaling the constellation to new heights " +
				"(aiming for 1 million satellites by 2028) but is also integrating advanced optical " +
				"laser communication, inter-satellite links, and direct-to-device connectivity.</p>",
			wantCount: 1,
			wantEx:    []string{"not only scaling"},
		},
		{
			name:      "not only X but Y (without 'also')",
			content:   "<p>The protocol is not only fast but reliable.</p>",
			wantCount: 1,
			wantEx:    []string{"not only fast"},
		},
		{
			name:      "with comma before 'but'",
			content:   "<p>The framework is not only scalable, but also maintainable.</p>",
			wantCount: 1,
		},
		{
			name:      "clean content — no match",
			content:   "<p>The system is fast and reliable.</p>",
			wantCount: 0,
		},
		{
			name: "not only with no 'but' within range — must not fire",
			content: "<p>Not only is the writing terse. " +
				"The next paragraph starts. But the pattern shouldn't cross sentences.</p>",
			wantCount: 0,
		},
		{
			name:      "'not only' and 'but' in separate sentences",
			content:   "<p>This is not only useful. But it requires care.</p>",
			wantCount: 0,
		},
		{
			name:      "inside <code> — excluded",
			content:   "<pre><code>// X is not only A but also B\nfn foo() {}</code></pre>",
			wantCount: 0,
		},
		{
			name: "multiple in different paragraphs",
			content: "<p>The tool is not only fast but also accurate.</p>" +
				"<p>Users are not only happy but also engaged.</p>",
			wantCount: 2,
		},
		{
			name:      "empty content",
			content:   "",
			wantCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectNotOnlyButAlso(tc.content)
			if got.Count != tc.wantCount {
				t.Errorf("Count = %d, want %d (examples=%v)", got.Count, tc.wantCount, got.Examples)
			}
			if tc.wantCount == 0 {
				if got.Description != "" || got.Instruction != "" {
					t.Error("zero-count result should have empty Description/Instruction")
				}
				return
			}
			if got.Description == "" {
				t.Error("non-zero count should have Description set")
			}
			if got.Instruction == "" {
				t.Error("non-zero count should have Instruction set")
			}
			for _, want := range tc.wantEx {
				found := false
				for _, ex := range got.Examples {
					if strings.Contains(strings.ToLower(ex), strings.ToLower(want)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected example containing %q, got %v", want, got.Examples)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// DetectAISlopWords
// ---------------------------------------------------------------------------

func TestDetectAISlopWords(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantCount int
		wantWords []string // expected in examples
	}{
		{
			name:      "clean content",
			content:   "<p>The tool shows improved performance. While costs rose, quality stayed high.</p>",
			wantCount: 0,
		},
		{
			name:      "elevated",
			content:   "<p>This elevated the team's productivity significantly.</p>",
			wantCount: 1,
			wantWords: []string{"elevated"},
		},
		{
			name:      "demonstrates",
			content:   "<p>This demonstrates the power of caching.</p>",
			wantCount: 1,
			wantWords: []string{"demonstrates"},
		},
		{
			name:      "demonstrating",
			content:   "<p>The graph is demonstrating clear upward trend.</p>",
			wantCount: 1,
			wantWords: []string{"demonstrating"},
		},
		{
			name:      "demonstration",
			content:   "<p>A demonstration of the system revealed flaws.</p>",
			wantCount: 1,
			wantWords: []string{"demonstration"},
		},
		{
			name:      "whereas",
			content:   "<p>Whereas Python is interpreted, Go is compiled.</p>",
			wantCount: 1,
			wantWords: []string{"whereas"},
		},
		{
			name:      "multiple slop words",
			content:   "<p>This elevated response demonstrates real whereas clarity.</p>",
			wantCount: 3,
		},
		{
			name: "in code block — excluded",
			content: `<pre><code>// whereas this demonstrates elevated patterns
func foo() {}</code></pre>`,
			wantCount: 0,
		},
		{
			name: "prose and code mixed",
			content: `<pre><code>// whereas elevated</code></pre>
<p>This demonstrates progress whereas competitors stalled.</p>`,
			wantCount: 2, // demonstrates + whereas in prose only
		},
		{
			name:      "case insensitive",
			content:   "<p>WHEREAS the system DEMONSTRATES an ELEVATED baseline.</p>",
			wantCount: 3,
		},
		{
			name:      "elevate (verb root, not in list)",
			content:   "<p>We must elevate our standards.</p>",
			wantCount: 1, // "elevate" is caught by the regex `elevated?`
		},
		{
			name:      "empty",
			content:   "",
			wantCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectAISlopWords(tc.content)
			if got.Count != tc.wantCount {
				t.Errorf("Count = %d, want %d (examples: %v)", got.Count, tc.wantCount, got.Examples)
			}
			if tc.wantCount == 0 {
				if got.Instruction != "" {
					t.Error("zero-count result should have empty Instruction")
				}
				return
			}
			for _, w := range tc.wantWords {
				found := false
				for _, ex := range got.Examples {
					if strings.Contains(strings.ToLower(ex), strings.ToLower(w)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected example containing %q, got %v", w, got.Examples)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// DetectVerbSubstitutions
// ---------------------------------------------------------------------------

func TestDetectVerbSubstitutions(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantCount int
		wantWords []string
	}{
		{
			name:      "clean content",
			content:   "<p>The module is a cache layer. It handles eviction.</p>",
			wantCount: 0,
		},
		{
			name:      "stands as",
			content:   "<p>This stands as the best example of clean architecture.</p>",
			wantCount: 1,
			wantWords: []string{"stands as"},
		},
		{
			name:      "serves as",
			content:   "<p>The library serves as a bridge between the two systems.</p>",
			wantCount: 1,
			wantWords: []string{"serves as"},
		},
		{
			name:      "acts as",
			content:   "<p>The middleware acts as a proxy for all requests.</p>",
			wantCount: 1,
			wantWords: []string{"acts as"},
		},
		{
			name:      "served as (past tense)",
			content:   "<p>The script served as a workaround until the fix landed.</p>",
			wantCount: 1,
			wantWords: []string{"served as"},
		},
		{
			name:      "multiple",
			content:   "<p>Redis stands as the cache. Kafka serves as the bus.</p>",
			wantCount: 2,
		},
		{
			name: "in code block — excluded",
			content: `<pre><code>// stands as the primary handler
func handler() {}</code></pre>`,
			wantCount: 0,
		},
		{
			name:      "case insensitive",
			content:   "<p>It STANDS AS a symbol of efficiency.</p>",
			wantCount: 1,
		},
		{
			name:      "empty",
			content:   "",
			wantCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectVerbSubstitutions(tc.content)
			if got.Count != tc.wantCount {
				t.Errorf("Count = %d, want %d", got.Count, tc.wantCount)
			}
			for _, w := range tc.wantWords {
				found := false
				for _, ex := range got.Examples {
					if strings.Contains(strings.ToLower(ex), strings.ToLower(w)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected example containing %q, got %v", w, got.Examples)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// DetectBegsTheQuestion
// ---------------------------------------------------------------------------

func TestDetectBegsTheQuestion(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantCount int
	}{
		{
			name:      "clean — raises the question",
			content:   "<p>This raises the question of whether caching is worth it.</p>",
			wantCount: 0,
		},
		{
			name:      "misuse — begs the question",
			content:   "<p>Which begs the question: is latency the real bottleneck?</p>",
			wantCount: 1,
		},
		{
			name:      "begging the question",
			content:   "<p>This approach begging the question of scale is wrong.</p>",
			wantCount: 1,
		},
		{
			name:      "multiple",
			content:   "<p>This begs the question of cost. It also begs the question of complexity.</p>",
			wantCount: 2,
		},
		{
			name:      "empty",
			content:   "",
			wantCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectBegsTheQuestion(tc.content)
			if got.Count != tc.wantCount {
				t.Errorf("Count = %d, want %d", got.Count, tc.wantCount)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// StripCodeBlocks
// ---------------------------------------------------------------------------

func TestStripCodeBlocks(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantIn  string // substring that should be PRESENT after strip
		wantOut string // substring that should be ABSENT after strip
	}{
		{
			name:    "pre block removed",
			input:   "<p>prose</p><pre><code>code here</code></pre><p>more prose</p>",
			wantIn:  "prose",
			wantOut: "code here",
		},
		{
			name:    "standalone code block removed",
			input:   "<p>start</p><code>inline code</code><p>end</p>",
			wantIn:  "start",
			wantOut: "inline code",
		},
		{
			name:    "multiline pre removed",
			input:   "<pre>\nline1\nline2\n</pre>",
			wantOut: "line1",
		},
		{
			name:   "no code blocks — unchanged",
			input:  "<p>just prose content here</p>",
			wantIn: "just prose content here",
		},
		{
			name:  "empty input",
			input: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StripCodeBlocks(tc.input)
			if tc.wantIn != "" && !strings.Contains(got, tc.wantIn) {
				t.Errorf("expected %q to be present in output, got: %q", tc.wantIn, got)
			}
			if tc.wantOut != "" && strings.Contains(got, tc.wantOut) {
				t.Errorf("expected %q to be absent from output, got: %q", tc.wantOut, got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// StylePoints
// ---------------------------------------------------------------------------

func TestStylePoints(t *testing.T) {
	cases := []struct {
		name          string
		issue         StyleIssue
		perOccurrence int
		cap           int
		want          int
	}{
		{
			name:          "zero count → 0",
			issue:         StyleIssue{Count: 0},
			perOccurrence: 4,
			cap:           16,
			want:          0,
		},
		{
			name:          "single occurrence",
			issue:         StyleIssue{Count: 1},
			perOccurrence: 4,
			cap:           16,
			want:          4,
		},
		{
			name:          "below cap",
			issue:         StyleIssue{Count: 3},
			perOccurrence: 4,
			cap:           16,
			want:          12,
		},
		{
			name:          "exactly at cap",
			issue:         StyleIssue{Count: 4},
			perOccurrence: 4,
			cap:           16,
			want:          16,
		},
		{
			name:          "above cap — clamped",
			issue:         StyleIssue{Count: 10},
			perOccurrence: 4,
			cap:           16,
			want:          16,
		},
		{
			name:          "ai-slop rates (3pt/cap 15)",
			issue:         StyleIssue{Count: 6},
			perOccurrence: 3,
			cap:           15,
			want:          15,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StylePoints(tc.issue, tc.perOccurrence, tc.cap)
			if got != tc.want {
				t.Errorf("StylePoints = %d, want %d", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// BuildSurgicalStyleInstructions
// ---------------------------------------------------------------------------

func TestBuildSurgicalStyleInstructions(t *testing.T) {
	t.Run("clean content returns empty string", func(t *testing.T) {
		clean := "<p>The system is a cache. It stores session data efficiently.</p>"
		got := BuildSurgicalStyleInstructions(clean)
		if got != "" {
			t.Errorf("expected empty instructions for clean content, got %q", got)
		}
	})

	t.Run("negation issue produces non-empty instructions", func(t *testing.T) {
		content := "<p>The lock is not a mutex. It is a semaphore.</p>"
		got := BuildSurgicalStyleInstructions(content)
		if got == "" {
			t.Error("expected instructions for content with negation-then-affirmation")
		}
		if !strings.Contains(got, "negation-then-affirmation") {
			t.Errorf("instructions should mention negation-then-affirmation, got: %q", got)
		}
		if !strings.Contains(got, "SURGICAL") {
			t.Errorf("instructions should include SURGICAL keyword, got: %q", got)
		}
		if !strings.Contains(got, "OUTPUT RULE") {
			t.Errorf("instructions should include OUTPUT RULE, got: %q", got)
		}
	})

	t.Run("slop words produce instructions", func(t *testing.T) {
		content := "<p>This demonstrates elevated performance whereas competitors declined.</p>"
		got := BuildSurgicalStyleInstructions(content)
		if got == "" {
			t.Error("expected instructions for content with AI-slop words")
		}
		if !strings.Contains(got, "AI-slop vocabulary") {
			t.Errorf("instructions should mention AI-slop vocabulary, got: %q", got)
		}
	})

	t.Run("multiple issues all appear in instructions", func(t *testing.T) {
		content := `<p>The design is not accidental. It is intentional.</p>
<p>This demonstrates elevated performance whereas Redis stands as the standard.</p>`
		got := BuildSurgicalStyleInstructions(content)
		if !strings.Contains(got, "negation-then-affirmation") {
			t.Error("should mention negation-then-affirmation")
		}
		if !strings.Contains(got, "AI-slop vocabulary") {
			t.Error("should mention AI-slop vocabulary")
		}
		if !strings.Contains(got, "verb substitution") {
			t.Error("should mention verb substitution")
		}
	})

	t.Run("instructions include actual example matches", func(t *testing.T) {
		content := "<p>The API is not stateful. It is stateless.</p>"
		got := BuildSurgicalStyleInstructions(content)
		// The matched text should appear quoted in the instructions
		if !strings.Contains(got, "is not stateful") {
			t.Errorf("instructions should quote the matched instance, got: %q", got)
		}
	})
}

// ---------------------------------------------------------------------------
// HasFixableStyleIssues
// ---------------------------------------------------------------------------

func TestHasFixableStyleIssues(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "clean content",
			content: "<p>The system stores data. Performance improved by 30 percent.</p>",
			want:    false,
		},
		{
			name:    "negation pattern",
			content: "<p>The cache is not optional. It is required.</p>",
			want:    true,
		},
		{
			name:    "slop word",
			content: "<p>This demonstrates the value of caching.</p>",
			want:    true,
		},
		{
			name:    "verb substitution",
			content: "<p>Redis serves as the session store.</p>",
			want:    true,
		},
		{
			name:    "begs the question",
			content: "<p>Which begs the question of scalability.</p>",
			want:    true,
		},
		{
			name:    "all in code blocks — no issues",
			content: `<pre><code>// This demonstrates elevated patterns whereas stands as example</code></pre>`,
			want:    false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := HasFixableStyleIssues(tc.content)
			if got != tc.want {
				t.Errorf("HasFixableStyleIssues = %v, want %v", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// deduplicateStrings
// ---------------------------------------------------------------------------

func TestDeduplicateStrings(t *testing.T) {
	t.Run("deduplicates case-insensitively", func(t *testing.T) {
		in := []string{"Elevated", "elevated", "ELEVATED", "whereas"}
		got := deduplicateStrings(in, 10)
		if len(got) != 2 {
			t.Errorf("expected 2 unique entries, got %d: %v", len(got), got)
		}
	})

	t.Run("respects max limit", func(t *testing.T) {
		in := []string{"a", "b", "c", "d", "e"}
		got := deduplicateStrings(in, 3)
		if len(got) != 3 {
			t.Errorf("expected 3 entries (max), got %d", len(got))
		}
	})

	t.Run("empty input", func(t *testing.T) {
		got := deduplicateStrings(nil, 5)
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})
}

// ---------------------------------------------------------------------------
// ApplyMechanicalStyleFix
// ---------------------------------------------------------------------------

func TestApplyMechanicalStyleFix(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantSubst int    // expected substitution count
		wantIn    string // substring expected in output
		wantOut   string // substring NOT expected in output
	}{
		{
			name:      "serves as → is",
			input:     "<p>This tool serves as a bridge between systems.</p>",
			wantSubst: 1,
			wantIn:    "is a bridge",
			wantOut:   "serves as",
		},
		{
			name:      "served as → was",
			input:     "<p>The library served as the backbone of the stack.</p>",
			wantSubst: 1,
			wantIn:    "was the backbone",
			wantOut:   "served as",
		},
		{
			name:      "stands as → is",
			input:     "<p>The approach stands as the best option.</p>",
			wantSubst: 1,
			wantIn:    "is the best option",
			wantOut:   "stands as",
		},
		{
			name:      "acting as → working as",
			input:     "<p>The proxy is acting as a gateway.</p>",
			wantSubst: 1,
			wantIn:    "working as a gateway",
			wantOut:   "acting as",
		},
		{
			name:      "elevated → raised",
			input:     "<p>This elevated the risk significantly.</p>",
			wantSubst: 1,
			wantIn:    "raised the risk",
			wantOut:   "elevated",
		},
		{
			name:      "demonstrates → shows",
			input:     "<p>The benchmark demonstrates a 2× speedup.</p>",
			wantSubst: 1,
			wantIn:    "shows a 2×",
			wantOut:   "demonstrates",
		},
		{
			name:      "whereas → while",
			input:     "<p>Whereas Python is dynamic, Go is compiled.</p>",
			wantSubst: 1,
			wantIn:    "While Python",
			wantOut:   "Whereas",
		},
		{
			name:      "begs the question → raises the question",
			input:     "<p>This begs the question of whether it scales.</p>",
			wantSubst: 1,
			wantIn:    "raises the question",
			wantOut:   "begs the question",
		},
		{
			name:      "multiple issues in one pass",
			input:     "<p>It serves as a proxy. The benchmark demonstrates speed. Whereas others fail.</p>",
			wantSubst: 3,
		},
		{
			name:      "no substitutions on clean content",
			input:     "<p>The system is a cache. It stores keys efficiently.</p>",
			wantSubst: 0,
		},
		{
			name:      "code blocks are protected",
			input:     "<p>Clean prose.</p><pre><code>// serves as comment\ndemonstrates usage</code></pre>",
			wantSubst: 0,
			wantIn:    "serves as comment", // must survive inside code block
		},
		{
			name:      "sentence-initial capitalisation preserved",
			input:     "<p>Whereas Go is fast, Python is flexible.</p>",
			wantSubst: 1,
			wantIn:    "While Go is fast",
			wantOut:   "Whereas",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, count := ApplyMechanicalStyleFix(tc.input)
			if count != tc.wantSubst {
				t.Errorf("substitution count: got %d, want %d\noutput: %s", count, tc.wantSubst, got)
			}
			if tc.wantIn != "" && !strings.Contains(got, tc.wantIn) {
				t.Errorf("expected output to contain %q\ngot: %s", tc.wantIn, got)
			}
			if tc.wantOut != "" && strings.Contains(got, tc.wantOut) {
				t.Errorf("expected output NOT to contain %q\ngot: %s", tc.wantOut, got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// DetectFluffPhrases [SPEC-010]
// ---------------------------------------------------------------------------

func TestDetectFluffPhrases(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantCount int
		wantEx    []string // substrings expected in at least one example
	}{
		{
			name:      "clean content — no fluff",
			content:   "<p>Go 1.22 ships with improved range-over-func support and faster GC.</p>",
			wantCount: 0,
		},
		{
			name:      "in the world of",
			content:   "<p>In the world of cloud computing, latency matters.</p>",
			wantCount: 1,
			wantEx:    []string{"in the world of"},
		},
		{
			name:      "in today's landscape",
			content:   "<p>In today's rapidly evolving landscape, developers must adapt.</p>",
			wantCount: 1,
			wantEx:    []string{"in today's"},
		},
		{
			name:      "it's worth noting",
			content:   "<p>It's worth noting that the API changed in v2.</p>",
			wantCount: 1,
		},
		{
			name:      "needless to say",
			content:   "<p>Needless to say, performance improved.</p>",
			wantCount: 1,
		},
		{
			name:      "without further ado",
			content:   "<p>Without further ado, let's get started.</p>",
			wantCount: 1,
		},
		{
			name:      "delve into",
			content:   "<p>Let's delve into the implementation details.</p>",
			wantCount: 1,
			wantEx:    []string{"delve into"},
		},
		{
			name:      "dive deep into",
			content:   "<p>We will dive deep into the architecture.</p>",
			wantCount: 1,
		},
		{
			name:      "in order to",
			content:   "<p>In order to deploy, run the following command.</p>",
			wantCount: 1,
		},
		{
			name:      "utilize",
			content:   "<p>The system utilizes a distributed cache.</p>",
			wantCount: 1,
		},
		{
			name:      "paradigm shift",
			content:   "<p>This represents a paradigm shift in how we build software.</p>",
			wantCount: 1,
		},
		{
			name:      "the fact that",
			content:   "<p>The fact that latency is high suggests a network issue.</p>",
			wantCount: 1,
		},
		{
			name:      "multiple fluff phrases",
			content:   "<p>In the world of AI, it's worth noting that we should utilize all tools.</p>",
			wantCount: 3,
		},
		{
			name: "inside code block — excluded",
			content: `<pre><code>// In order to initialize, call setup()
// utilize the config object
</code></pre>`,
			wantCount: 0,
		},
		{
			name: "prose and code mixed — only prose flagged",
			content: `<pre><code>// in order to configure
func setup() {}</code></pre>
<p>In order to deploy, run make deploy.</p>`,
			wantCount: 1,
		},
		{
			name:      "empty content",
			content:   "",
			wantCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectFluffPhrases(tc.content)
			if got.Count != tc.wantCount {
				t.Errorf("Count = %d, want %d (examples: %v)", got.Count, tc.wantCount, got.Examples)
			}
			if tc.wantCount == 0 {
				if got.Description != "" || got.Instruction != "" {
					t.Error("zero-count result should have empty Description/Instruction")
				}
				return
			}
			if got.Description == "" {
				t.Error("non-zero count should have Description set")
			}
			if got.Instruction == "" {
				t.Error("non-zero count should have Instruction set")
			}
			for _, want := range tc.wantEx {
				found := false
				for _, ex := range got.Examples {
					if strings.Contains(strings.ToLower(ex), strings.ToLower(want)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected example containing %q, got %v", want, got.Examples)
				}
			}
		})
	}
}

// HasFixableStyleIssues and BuildSurgicalStyleInstructions regression guard. [SPEC-010]
func TestHasFixableStyleIssuesIncludesFluff(t *testing.T) {
	t.Run("fluff phrase triggers HasFixableStyleIssues", func(t *testing.T) {
		content := "<p>In the world of distributed systems, we must utilize caching.</p>"
		if !HasFixableStyleIssues(content) {
			t.Error("expected HasFixableStyleIssues=true for content with fluff phrases")
		}
	})
	t.Run("BuildSurgicalStyleInstructions includes fluff section", func(t *testing.T) {
		content := "<p>In the world of cloud, we need to utilize distributed storage.</p>"
		got := BuildSurgicalStyleInstructions(content)
		if got == "" {
			t.Error("expected non-empty instructions for content with fluff phrases")
		}
		if !strings.Contains(got, "filler") {
			t.Errorf("instructions should mention filler/fluff, got: %q", got)
		}
	})
}

// ============================================================
// SPEC-038: rhetorical Q&A / dramatic fragment / staccato burst
// ============================================================

// [SPEC-038] TestDetectRhetoricalQAndA exercises the slop pattern observed
// in author-bio output: a short rhetorical question immediately answered
// by an equally short statement. Real-world example from the slop tool:
// "John? Who's John?" / "Why does this matter? It..."
func TestDetectRhetoricalQAndA(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantHit bool
	}{
		{
			name:    "classic short Q-A self-answer fires",
			input:   "She writes faster than she thinks. John? Who's John? That was several context windows ago.",
			wantHit: true,
		},
		{
			name:    "short question answered short",
			input:   "Is this important? Absolutely.",
			wantHit: true,
		},
		{
			name:    "regular interrogative sentence does NOT fire (no short answer)",
			input:   "What does this mean for developers? Engineers should plan an audit window in their next sprint and rotate any leaked credentials.",
			wantHit: false,
		},
		{
			name:    "discourse connector after ? is not a self-answer",
			input:   "Why does this happen? Because attackers prefer pull_request_target for its write scope.",
			wantHit: false,
		},
		{
			name:    "no question mark, no match",
			input:   "This is a normal declarative sentence. And another one.",
			wantHit: false,
		},
		{
			name:    "code block excluded",
			input:   `<pre><code>if foo? bar.</code></pre>`,
			wantHit: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectRhetoricalQAndA(c.input)
			if (got.Count > 0) != c.wantHit {
				t.Errorf("count=%d (hit=%v), want hit=%v\nexamples: %v", got.Count, got.Count > 0, c.wantHit, got.Examples)
			}
		})
	}
}

// [SPEC-038] TestDetectDramaticFragment exercises broetry-style paragraphs:
// a <p> tag containing ≤4 prose words used as manufactured emphasis.
func TestDetectDramaticFragment(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantHit bool
	}{
		{
			name:    "three-word dramatic paragraph fires",
			input:   `<p>Big things ahead.</p><p>The market has been steady for months but volatility is rising as earnings approach.</p>`,
			wantHit: true,
		},
		{
			name:    "one-word fragment fires",
			input:   `<p>Brutal.</p>`,
			wantHit: true,
		},
		{
			name:    "five-word paragraph does NOT fire (just past threshold)",
			input:   `<p>Five words is the limit.</p>`,
			wantHit: false,
		},
		{
			name:    "image-only paragraph is skipped",
			input:   `<p><img src="x.webp" alt="Diagram"/></p>`,
			wantHit: false,
		},
		{
			name:    "figcaption / inside <figure> is skipped",
			input:   `<figure><img src="x.webp"/><figcaption>Trading floor view.</figcaption></figure>`,
			wantHit: false,
		},
		{
			name:    "WP TOC widget is skipped",
			input:   `<nav class="wp-block-toc"><p>Table of Contents</p><ul><li>X</li></ul></nav>`,
			wantHit: false,
		},
		{
			name:    "wp-block-* class skipped",
			input:   `<p class="wp-block-paragraph">Big news today.</p>`,
			wantHit: false,
		},
		{
			name:    "colon-terminated list-lead-in is skipped",
			input:   `<p>Examples:</p><ul><li>X</li></ul>`,
			wantHit: false,
		},
		{
			name:    "date / attribution paragraph is skipped",
			input:   `<p>Updated 2026-05-12</p>`,
			wantHit: false,
		},
		{
			name:    "<p> with strong+span counts plain text",
			input:   `<p><strong>Boom.</strong> <em>Gone.</em></p>`,
			wantHit: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectDramaticFragment(c.input)
			if (got.Count > 0) != c.wantHit {
				t.Errorf("count=%d (hit=%v), want hit=%v\nexamples: %v", got.Count, got.Count > 0, c.wantHit, got.Examples)
			}
		})
	}
}

// [SPEC-038] TestDetectStaccatoBurst exercises the rapid-fire AI rhythm:
// 5+ consecutive sentences ≤8 words. Real-world example from the slop tool:
// "John? Who's John? That was several context windows ago. John just left
// me. And I have to LIVE!"
func TestDetectStaccatoBurst(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantHit bool
	}{
		{
			name:    "five short sentences fires",
			input:   `<p>The breach was massive. Logs leaked overnight. Engineers scrambled. Rotation began. Trust evaporated.</p>`,
			wantHit: true,
		},
		{
			name:    "four short + one long does NOT fire",
			input:   `<p>The breach was massive. Logs leaked overnight. Engineers scrambled. Rotation began. Trust between teams eroded as the postmortem revealed missing controls and slow incident response across multiple business units.</p>`,
			wantHit: false,
		},
		{
			name:    "mix of long and short does NOT fire",
			input:   `<p>The attack used pull_request_target to gain write access. Logs were leaked. Engineering teams across three regions scrambled to identify the blast radius. Tokens rotated. The postmortem highlighted slow incident response and weak commit signing across multiple repositories.</p>`,
			wantHit: false,
		},
		{
			name:    "burst across paragraphs is bounded — each paragraph counted separately",
			input:   `<p>Short one. Short two.</p><p>Short three. Short four. Short five.</p>`,
			wantHit: false,
		},
		{
			name:    "code block excluded",
			input:   `<pre><code>a. b. c. d. e. f. g. h.</code></pre>`,
			wantHit: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectStaccatoBurst(c.input)
			if (got.Count > 0) != c.wantHit {
				t.Errorf("count=%d (hit=%v), want hit=%v\nexamples: %v", got.Count, got.Count > 0, c.wantHit, got.Examples)
			}
		})
	}
}

// TestDetectCommaSplice covers the disconnected two-clause construction:
// "The token meter climbs, the ticket sits untouched." It must not fire when
// the clauses are joined by a conjunction, a relative pronoun, or a verb list.
func TestDetectCommaSplice(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantHit bool
	}{
		{
			name:    "token meter example fires",
			input:   `<p>Your support-triage agent has been calling the same Jira endpoint for eleven minutes. It gets a 502, re-plans, calls again with a slightly different payload, gets the same 502, and starts over. The token meter climbs, the ticket sits untouched, and the trace shows no branch that ends this.</p>`,
			wantHit: true,
		},
		{
			name:    "plain two-clause splice fires",
			input:   `<p>The deploy finished, the tests never ran.</p>`,
			wantHit: true,
		},
		{
			name:    "while connector does not fire",
			input:   `<p>The deploy finished while the tests never ran.</p>`,
			wantHit: false,
		},
		{
			name:    "and connector does not fire",
			input:   `<p>The deploy finished, and the tests never ran.</p>`,
			wantHit: false,
		},
		{
			name:    "adjective list does not fire",
			input:   `<p>The tool is fast, reliable, and secure.</p>`,
			wantHit: false,
		},
		{
			name:    "verb list does not fire",
			input:   `<p>It gets a 502, re-plans, calls again, and starts over.</p>`,
			wantHit: false,
		},
		{
			name:    "relative clause does not fire",
			input:   `<p>The report, which was published yesterday, shows growth.</p>`,
			wantHit: false,
		},
		{
			name:    "code block excluded",
			input:   `<pre><code>The deploy finished, the tests never ran.</code></pre>`,
			wantHit: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectCommaSplice(c.input)
			if (got.Count > 0) != c.wantHit {
				t.Errorf("count=%d (hit=%v), want hit=%v\nexamples: %v", got.Count, got.Count > 0, c.wantHit, got.Examples)
			}
		})
	}
}

// [SPEC-038] TestHasFixableStyleIssues_IncludesNewDetectors confirms the
// orchestrator picks up the three new detectors.
func TestHasFixableStyleIssues_IncludesNewDetectors(t *testing.T) {
	// Rhetorical Q&A on its own should flip HasFixableStyleIssues to true
	// even without any other style issue present.
	in := `<p>The breach happened overnight. Are we safe? Probably not. Investigators are still mapping the blast radius.</p>`
	if !HasFixableStyleIssues(in) {
		t.Error("expected rhetorical Q&A to flip HasFixableStyleIssues, got false")
	}
}

// [SPEC-038] TestBuildSurgicalStyleInstructions_NewDetectors confirms the
// instructions block lists the new patterns when they fire.
func TestBuildSurgicalStyleInstructions_NewDetectors(t *testing.T) {
	in := `<p>The breach was massive. Logs leaked overnight. Engineers scrambled. Rotation began. Trust evaporated.</p><p>Brutal.</p>`
	got := BuildSurgicalStyleInstructions(in)
	if !strings.Contains(got, "staccato burst") {
		t.Errorf("instructions should mention staccato burst, got: %q", got)
	}
	if !strings.Contains(got, "broetry-style") {
		t.Errorf("instructions should mention broetry-style fragment, got: %q", got)
	}
}

// ============================================================
// SPEC-040: capability-to-outcome inflation detector
// ============================================================

// [SPEC-040] TestDetectCapabilityToOutcome — the post-17840 regression
// scenario. The agent took a documented credential-harvesting CAPABILITY
// from research and inflated it to a confirmed OUTCOME with a quantifier
// ("thousands of credentials stolen"), no source.
func TestDetectCapabilityToOutcome(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantHit bool
	}{
		{
			name:    "post-17840 case: thousands of credentials stolen",
			input:   `<p>Attackers stole thousands of developer credentials over the weekend.</p>`,
			wantHit: true,
		},
		{
			name:    "millions of accounts compromised fires",
			input:   `<p>The breach saw millions of accounts compromised in under a week.</p>`,
			wantHit: true,
		},
		{
			name:    "hundreds of tokens leaked fires",
			input:   `<p>Hundreds of GitHub tokens were leaked through the misconfiguration.</p>`,
			wantHit: true,
		},
		{
			name:    "spanning words between noun and verb still matches",
			input:   `<p>Thousands of credentials were silently exfiltrated to attacker-controlled servers.</p>`,
			wantHit: true,
		},
		{
			name:    "past tense outcome WITHOUT quantifier does NOT fire (acceptable framing)",
			input:   `<p>One developer's npm token was leaked through the cache poisoning vector.</p>`,
			wantHit: false,
		},
		{
			name:    "capability framing (attempted to) does NOT fire",
			input:   `<p>The malware attempted to harvest credentials from infected hosts.</p>`,
			wantHit: false,
		},
		{
			name:    "specific number with source-implying phrasing — currently still fires (let LLM resolve)",
			input:   `<p>Per the postmortem, 84 credentials were extracted before takedown.</p>`,
			wantHit: false, // "84" isn't in the quantifier list — specific numbers are not matched
		},
		{
			name:    "code block excluded",
			input:   `<pre><code>thousands of credentials stolen</code></pre>`,
			wantHit: false,
		},
		{
			name:    "across-sentence boundary does NOT match (period in between)",
			input:   `<p>Thousands of credentials exist. They were never stolen.</p>`,
			wantHit: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectCapabilityToOutcome(c.input)
			if (got.Count > 0) != c.wantHit {
				t.Errorf("count=%d (hit=%v), want hit=%v\nexamples: %v",
					got.Count, got.Count > 0, c.wantHit, got.Examples)
			}
		})
	}
}

// [SPEC-040] TestCapabilityToOutcome_HookedIntoOrchestrator — make sure
// the new detector flips HasFixableStyleIssues + appears in the surgical
// instructions block.
func TestCapabilityToOutcome_HookedIntoOrchestrator(t *testing.T) {
	in := `<p>The breach was contained quickly. However, thousands of developer credentials were stolen before the patch landed, the report said.</p>`
	if !HasFixableStyleIssues(in) {
		t.Error("expected capability-to-outcome inflation to flip HasFixableStyleIssues")
	}
	got := BuildSurgicalStyleInstructions(in)
	if !strings.Contains(got, "capability-to-outcome") {
		t.Errorf("instructions should mention capability-to-outcome detector, got: %q", got)
	}
	if !strings.Contains(got, "attempted to") {
		t.Errorf("instructions should suggest 'attempted to' rewrite, got: %q", got)
	}
}

// ============================================================
// SPEC-045: uncited appeal-to-authority
// ============================================================

// [SPEC-045] TestDetectUncitedAppealToAuthority covers the post-17893
// regression. The layoffs post lost -16 points for "studies show" /
// "experts say" framings without an <a href> in the paragraph.
func TestDetectUncitedAppealToAuthority(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantHit bool
	}{
		{
			name:    "studies show without link fires",
			input:   `<p>Recent studies show that AI hiring has cooled significantly in the second half of 2026.</p>`,
			wantHit: true,
		},
		{
			name:    "experts say without link fires",
			input:   `<p>Experts say the next wave of layoffs will hit middle management hardest.</p>`,
			wantHit: true,
		},
		{
			name:    "studies show WITH link in same paragraph passes",
			input:   `<p>Recent <a href="https://example.com/study" target="_blank">studies show</a> AI hiring cooled in Q2 2026.</p>`,
			wantHit: false,
		},
		{
			name:    "studies show + any link in same paragraph passes (lenient)",
			input:   `<p>Recent studies show AI hiring cooled, per <a href="https://layoffs.fyi">layoffs.fyi data</a>.</p>`,
			wantHit: false,
		},
		{
			name:    "link in a DIFFERENT paragraph does NOT save uncited paragraph",
			input:   `<p>The <a href="https://example.com">layoffs.fyi tracker</a> documents company-level data.</p><p>Studies show 12% of tech workers were affected.</p>`,
			wantHit: true,
		},
		{
			name:    "no authority phrase, no flag",
			input:   `<p>The layoffs hit several large tech firms during 2026.</p>`,
			wantHit: false,
		},
		{
			name:    "code block excluded",
			input:   `<pre><code>experts say "this is fine"</code></pre>`,
			wantHit: false,
		},
		{
			name:    "according to studies / the report finds both flag",
			input:   `<p>According to studies, AI is replacing entry-level coding jobs.</p><p>The report finds 40% of new graduates are reconsidering CS majors.</p>`,
			wantHit: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectUncitedAppealToAuthority(c.input)
			if (got.Count > 0) != c.wantHit {
				t.Errorf("count=%d (hit=%v), want hit=%v\nexamples: %v",
					got.Count, got.Count > 0, c.wantHit, got.Examples)
			}
		})
	}
}

// [SPEC-045] TestUncitedAppeal_HookedIntoOrchestrator confirms the new
// detector flips HasFixableStyleIssues + lands in the surgical
// instruction block.
func TestUncitedAppeal_HookedIntoOrchestrator(t *testing.T) {
	in := `<p>Studies show that 47% of tech workers were affected by 2026 layoffs.</p>`
	if !HasFixableStyleIssues(in) {
		t.Error("expected uncited authority to flip HasFixableStyleIssues")
	}
	got := BuildSurgicalStyleInstructions(in)
	if !strings.Contains(got, "uncited appeal-to-authority") {
		t.Errorf("instructions should mention uncited appeal-to-authority, got: %q", got)
	}
}

// [SPEC-058] TestDetectTransitionOpener exercises paragraph openers that
// start with a templated transition word ("Consequently," / "Moreover," /
// "Furthermore," etc.). The pattern is comma-anchored so the same word
// used mid-sentence ("the team, notably the lead, ...") does not fire.
func TestDetectTransitionOpener(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantHit bool
		wantN   int
	}{
		{
			name:    "clean paragraph — no opener",
			input:   `<p>Nvidia closed at $890.50 on May 15, up 4.2% on heavy volume.</p>`,
			wantHit: false,
		},
		{
			name:    "Consequently opener",
			input:   `<p>Consequently, the team shipped a hot fix the same evening.</p>`,
			wantHit: true,
			wantN:   1,
		},
		{
			name:    "Moreover opener",
			input:   `<p>Moreover, the new pricing tiers cut storage costs by 30%.</p>`,
			wantHit: true,
			wantN:   1,
		},
		{
			name:    "Furthermore + Notably + Indeed across three paragraphs",
			input:   `<p>Furthermore, latency dropped to 12ms.</p><p>Notably, the cache hit rate climbed.</p><p>Indeed, customers noticed within a week.</p>`,
			wantHit: true,
			wantN:   3,
		},
		{
			name:    "In essence and In short open paragraphs",
			input:   `<p>In essence, the migration is a one-way door.</p><p>In short, plan for downtime.</p>`,
			wantHit: true,
			wantN:   2,
		},
		{
			name:    "notably mid-sentence — does not fire",
			input:   `<p>The team, notably the lead engineer, pushed back on the deadline.</p>`,
			wantHit: false,
		},
		{
			name:    "Indeed inside a sentence — does not fire",
			input:   `<p>The result was, indeed, exactly what the simulation predicted.</p>`,
			wantHit: false,
		},
		{
			name:    "code block excluded",
			input:   `<pre><code>// Consequently, we ship the patch</code></pre>`,
			wantHit: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectTransitionOpener(c.input)
			if (got.Count > 0) != c.wantHit {
				t.Errorf("count=%d (hit=%v), want hit=%v\nexamples: %v",
					got.Count, got.Count > 0, c.wantHit, got.Examples)
			}
			if c.wantHit && c.wantN > 0 && got.Count != c.wantN {
				t.Errorf("count=%d, want %d (examples: %v)", got.Count, c.wantN, got.Examples)
			}
		})
	}
}

// [SPEC-058] TestTransitionOpener_HookedIntoOrchestrator confirms the
// detector flips HasFixableStyleIssues and shows up in the surgical
// instruction block so the enhance step can fix it.
func TestTransitionOpener_HookedIntoOrchestrator(t *testing.T) {
	in := `<p>Consequently, the engineering team rewrote the storage layer in Rust.</p>`
	if !HasFixableStyleIssues(in) {
		t.Error("expected transition-word opener to flip HasFixableStyleIssues")
	}
	got := BuildSurgicalStyleInstructions(in)
	if !strings.Contains(got, "transition-word paragraph opener") {
		t.Errorf("instructions should mention transition-word paragraph opener, got: %q", got)
	}
}

// ---------------------------------------------------------------------------
// [SPEC-070] DetectVendorFanboyTone
// ---------------------------------------------------------------------------

func TestDetectVendorFanboyTone(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantCount int
		wantEx    []string
	}{
		{
			name:      "clean analytical prose — no match",
			content:   "<p>The model achieves 87% accuracy on MMLU per the official benchmark.</p>",
			wantCount: 0,
		},
		{
			name:      "industry-leading",
			content:   "<p>Acme's new product is industry-leading in throughput.</p>",
			wantCount: 1,
			wantEx:    []string{"industry-leading"},
		},
		{
			name:      "industry leading with space (no hyphen)",
			content:   "<p>The platform offers industry leading uptime guarantees.</p>",
			wantCount: 1,
			wantEx:    []string{"industry leading"},
		},
		{
			name:      "best-in-class",
			content:   "<p>Vendor X claims best-in-class performance across workloads.</p>",
			wantCount: 1,
			wantEx:    []string{"best-in-class"},
		},
		{
			name:      "next-generation",
			content:   "<p>This release marks Acme's next-generation inference stack.</p>",
			wantCount: 1,
			wantEx:    []string{"next-generation"},
		},
		{
			name:      "world's first (apostrophe variants)",
			content:   "<p>It is the world's first end-to-end pipeline.</p>",
			wantCount: 1,
			wantEx:    []string{"world's first"},
		},
		{
			name:      "game-changing",
			content:   "<p>The launch is a game-changing moment for the industry.</p>",
			wantCount: 1,
			wantEx:    []string{"game-changing"},
		},
		{
			name:      "cutting-edge",
			content:   "<p>The team relies on cutting-edge accelerators in production.</p>",
			wantCount: 1,
			wantEx:    []string{"cutting-edge"},
		},
		{
			name:      "state-of-the-art",
			content:   "<p>Their state-of-the-art training cluster ships next quarter.</p>",
			wantCount: 1,
			wantEx:    []string{"state-of-the-art"},
		},
		{
			name:      "groundbreaking",
			content:   "<p>Acme released a groundbreaking new model on Monday.</p>",
			wantCount: 1,
			wantEx:    []string{"groundbreaking"},
		},
		{
			name:      "unparalleled / unmatched / unrivaled",
			content:   "<p>The benchmarks show unparalleled accuracy, unmatched throughput, and unrivaled cost efficiency.</p>",
			wantCount: 3,
		},
		{
			name:      "multiple superlatives in one paragraph",
			content:   "<p>Acme delivers an industry-leading, next-generation, game-changing platform.</p>",
			wantCount: 3,
		},
		{
			name:      "revolutionary alone is fine; revolutionary new is flagged",
			content:   "<p>The revolutionary period changed everything. But Acme's revolutionary new model is hype.</p>",
			wantCount: 1,
			wantEx:    []string{"revolutionary new"},
		},
		{
			name:      "code block is ignored",
			content:   `<p>Clean paragraph.</p><pre><code># industry-leading throughput per docs</code></pre>`,
			wantCount: 0,
		},
		{
			name:      "first-of-its-kind",
			content:   "<p>Acme's first-of-its-kind architecture is now generally available.</p>",
			wantCount: 1,
			wantEx:    []string{"first-of-its-kind"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectVendorFanboyTone(c.content)
			if got.Count != c.wantCount {
				t.Errorf("count=%d, want %d (examples: %v)", got.Count, c.wantCount, got.Examples)
			}
			for _, ex := range c.wantEx {
				found := false
				for _, e := range got.Examples {
					if strings.Contains(strings.ToLower(e), strings.ToLower(ex)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected example containing %q, got %v", ex, got.Examples)
				}
			}
		})
	}
}

// [SPEC-070] Wiring: DetectVendorFanboyTone must flip HasFixableStyleIssues
// and feed BuildSurgicalStyleInstructions so the existing enhance/regenerate
// path applies to fanboy prose without a new escalation class.
func TestVendorFanboyTone_HookedIntoOrchestrator(t *testing.T) {
	in := `<p>Acme's next-generation platform is industry-leading on every benchmark.</p>`
	if !HasFixableStyleIssues(in) {
		t.Error("expected vendor marketing superlatives to flip HasFixableStyleIssues")
	}
	got := BuildSurgicalStyleInstructions(in)
	if !strings.Contains(got, "vendor marketing superlatives") {
		t.Errorf("instructions should mention vendor marketing superlatives, got: %q", got)
	}
}
