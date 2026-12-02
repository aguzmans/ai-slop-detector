# Examples

Each directory is a runnable `main` package.

```bash
go run ./examples/tweet    # plain text, exit 1 on findings
go run ./examples/blog     # HTML article, print every tell
go run ./examples/subset   # run only comma-splice and antithesis detectors
```

The interesting part is the `SlopOptions` value:

| Example | Format | Kinds |
|---|---|---|
| `tweet` | `FormatPlain` | all |
| `blog` | `FormatHTML` | all |
| `subset` | `FormatPlain` | comma splice + antithesis |

Use `SlopOptions.Kinds` when a caller only owns one class of editing: a social publisher can block comma splices without rewriting headings, and a CMS can block headings without touching body copy.

The detector never decides policy. It returns findings; the caller decides whether to warn, rewrite, or reject.
