# ai-slop-detector

Deterministic AI-slop detection for prose. Pure Go, standard library only, no database, no model calls, no framework.

It takes text in and returns findings out:

```go
import slop "github.com/aguzmans/ai-slop-detector"

report := slop.AnalyzeSlop(text, slop.SlopOptions{
    Format: slop.FormatPlain, // tweets, LinkedIn, markdown
})

for _, f := range report.Findings {
    fmt.Println(f.Kind, f.Issue.Count, f.Issue.Examples, f.Issue.Instruction)
}
```

## Why a separate module

The detector is intentionally independent of any publisher, database, scoring system, or agent framework. Input is a string plus options; output is a report. Callers keep their own policy: which findings block, which penalize, and which trigger a rewrite.

That makes it usable from:

- a WordPress pipeline,
- an X/Twitter publisher,
- a LinkedIn publisher,
- a CLI or pre-commit hook,
- a queue worker that only wants the findings.

## Install

```bash
go get github.com/aguzmans/ai-slop-detector
```

## Formats

- `slop.FormatHTML` (default): the input is HTML; `<pre>` and `<code>` are ignored.
- `slop.FormatPlain`: the input is plain text; blank-line-separated blocks are wrapped as paragraphs so paragraph- and lead-scoped detectors still work. Text is HTML-escaped first.

## Output

```go
type Report struct {
    Findings []Finding
}

type Finding struct {
    CatalogID string
    Kind      Kind
    Scope     Scope
    Severity  Severity
    Label     string
    Issue     StyleIssue
}

type StyleIssue struct {
    Count       int
    Examples    []string
    Description string
    Instruction string
}
```

`Severity` is a hint from the catalog (`advisory`, `penalty`, `block`). The caller decides what to do with it. `Report.CountKind(kind)` and `Report.Get(kind)` are convenience helpers.

## Selecting detectors

Pass `Kinds` to run only a subset, in that order:

```go
report := slop.AnalyzeSlop(text, slop.SlopOptions{
    Format: slop.FormatPlain,
    Kinds:  []slop.SlopKind{slop.KindCommaSplice, slop.KindFluff},
})
```

With no `Kinds`, every non-advisory catalog entry runs. Advisory entries run only when named.

## Catalog

Each tell is one row in `catalog.go`:

```go
{ID: "SLOP-019", Kind: KindCommaSplice, Scope: ScopeBody,
    Severity: SeverityPenalty, Label: "comma-spliced clauses",
    Detect: DetectCommaSplice, PromptText: CommaSplicePromptRule}
```

Adding a tell means adding one detector and one catalog row. The prompt text, detector, and report stay in the same place.

Current families include antithesis reframes, fluff, AI vocabulary, verb substitutions, rhetorical Q&A, dramatic fragments, staccato bursts, comma splices, transition openers, vendor tone, uncited authority, capability-to-outcome inflation, heading significance, and sourcing tells.

## CLI

```bash
go run ./cmd/slopcheck -plain -json < draft.txt
go run ./cmd/slopcheck -file draft.html
```

Flags: `-plain`, `-json`, `-file`, `-fail-on-findings`.

## Design rules

- No I/O in the detector. It does not read files, call APIs, or touch a database.
- No LLM calls. The same input returns the same findings.
- No publisher policy. Blocking, scoring, and rewriting belong to the caller.
- One catalog. Do not create a second regex list for a tell.

## License

MIT. See `LICENSE`.
