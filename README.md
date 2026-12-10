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

## Quick start (first time in a terminal)

You do not need Go to use the CLI. Download the archive for your computer,
unpack it, and run `slopcheck`.

1. Open the [releases page](https://github.com/aguzmans/ai-slop-detector/releases/latest).
2. Download the file that matches your OS and CPU:
   - Linux: `ai-slop-detector_0.0.6_linux_amd64.tar.gz` (or `arm64`)
   - macOS: `ai-slop-detector_0.0.6_darwin_amd64.tar.gz` (Intel) or `_arm64` (Apple Silicon)
   - Windows: `ai-slop-detector_0.0.6_windows_amd64.zip` (or `arm64`)
3. Unpack it and confirm the binary runs.

Linux and macOS:

```bash
tar xzf ai-slop-detector_0.0.6_linux_amd64.tar.gz
./slopcheck -version
```

Windows PowerShell:

```powershell
Expand-Archive .\ai-slop-detector_0.0.6_windows_amd64.zip -DestinationPath .
.\slopcheck.exe -version
```

4. Check a draft. HTML is the default; add `-plain` for text, `-json` for
   machine-readable output, and `-fail-on-findings` to exit 1 when anything
   fires.

```bash
./slopcheck -plain draft.txt
./slopcheck -file draft.html -json
cat draft.txt | ./slopcheck -plain
```

If the release ships a `checksums.txt`, verify the archive before unpacking:
`sha256sum -c checksums.txt --ignore-missing` on Linux, or
`shasum -a 256 -c checksums.txt` on macOS.

## Why a separate module

The detector is intentionally independent of any publisher, database, scoring system, or agent framework. Input is a string plus options; output is a report. Callers keep their own policy: which findings block, which penalize, and which trigger a rewrite.

That makes it usable from:

- a WordPress pipeline,
- an X/Twitter publisher,
- a LinkedIn publisher,
- a CLI or pre-commit hook,
- a queue worker that only wants the findings.

## Install

As a library:

```bash
go get github.com/aguzmans/ai-slop-detector
```

As the `slopcheck` CLI:

```bash
go install github.com/aguzmans/ai-slop-detector/cmd/slopcheck@latest
```

Prebuilt binaries are attached to every release for Linux, macOS, and Windows
(amd64 and arm64). Download from
[github.com/aguzmans/ai-slop-detector/releases](https://github.com/aguzmans/ai-slop-detector/releases).

```bash
curl -L -o slopcheck.tar.gz \
  https://github.com/aguzmans/ai-slop-detector/releases/download/v0.0.6/ai-slop-detector_0.0.6_linux_amd64.tar.gz
tar xzf slopcheck.tar.gz
./slopcheck -version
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

Current families include antithesis reframes, fluff, AI vocabulary, marketing jargon, signpost adverbs, announcement hype, verb substitutions, rhetorical Q&A, dramatic fragments, staccato bursts, short dramatic sentence runs, comma splices, transition openers, vendor tone, uncited authority, capability-to-outcome inflation, heading significance, and sourcing tells.

## CLI

```bash
go run ./cmd/slopcheck -plain -json < draft.txt
go run ./cmd/slopcheck -file draft.html
slopcheck -version
```

Flags: `-plain`, `-json`, `-file`, `-fail-on-findings`, `-kinds`, `-version`.

`-kinds` takes a comma-separated list of catalog kinds and runs only those, advisory ones included:

```bash
slopcheck -plain -kinds corporate_jargon,signpost_adverb < draft.txt
```

An unknown kind exits 2 and prints the valid list.

## Examples

Runnable programs live in [`examples/`](examples/):

```bash
go run ./examples/tweet    # plain text, exit 1 on findings
go run ./examples/blog     # HTML article
go run ./examples/subset   # only comma-splice and antithesis detectors
```

See [`examples/README.md`](examples/README.md) for the options each one uses.

## Releases

Releases are SemVer tags. Pushing a `v*` tag builds the CLI for Linux, macOS,
and Windows on amd64 and arm64, then publishes archives and checksums. See
[`RELEASING.md`](RELEASING.md) and [`CHANGELOG.md`](CHANGELOG.md).

## Design rules

- No I/O in the detector. It does not read files, call APIs, or touch a database.
- No LLM calls. The same input returns the same findings.
- No publisher policy. Blocking, scoring, and rewriting belong to the caller.
- One catalog. Do not create a second regex list for a tell.

## License

MIT. See `LICENSE`.
