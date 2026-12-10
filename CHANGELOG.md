# Changelog

## v0.0.7

- Tighten the two-of-three short-run rule: a 3-4 sentence window with only two short sentences now fires only when at least two sentences open with a negation, or a repeated predicate is present. This keeps ordinary prose with one buried "not" clean.
- Preserve the original all-short behavior and the 5+ word staccato split.
- Add a regression test for a single buried negation.

## v0.0.6

- Broaden `short_dramatic_run`: a 3-4 sentence window now fires when at least two sentences are ≤8 words and the window contains a negation or repeated predicate. This catches negative quick-fire runs with a longer explanatory tail (`No breach. No key dumped. No CVE, because ...`) that the all-short threshold missed.
- Keep five-sentence all-short runs with `staccato_burst`, so the two detectors do not double-count.
- Add regression tests for the two-of-three negation case and a plain short-then-long paragraph that must stay clean.

## v0.0.5

- Add `FixableStyleKinds()` as the single policy list for surgical style fixes, and route both `HasFixableStyleIssues` and `BuildSurgicalStyleInstructions` through `AnalyzeSlop`.
- Include the v0.0.4 style detectors in that list: `corporate_jargon`, `signpost_adverb`, `announcement_hype`, and `short_dramatic_run`. Previously the detectors fired in `slopcheck` but the enhance/surgical-rewrite path skipped them, so the agent could not fix what the self-check reported.
- Regression test pins the four kinds in the policy list and verifies both entry points surface them.

## v0.0.4

- Fix: the plain-text path HTML-escaped apostrophes to `&#39;`, which silently disabled every apostrophe-bearing tell (`Here's what you need to know`, `isn't just X, it's Y`). Apostrophes now survive normalization.
- Add `corporate_jargon` (SLOP-020): `robust`, `seamless`, `frictionless`, `empower`, `unlock`, `streamline`, `synergy`, `best practices`, `value-add`. A sentence built from these scored clean before.
- Add `signpost_adverb` (SLOP-021): `Moreover,` / `Furthermore,` / `Additionally,` / `Consequently,` / `Notably,` / `In addition,` anywhere in the body, not only paragraph openers inside an attribution paragraph.
- Add `announcement_hype` (SLOP-022): `we're excited to share`, `thrilled to announce`, `the landscape is shifting`.
- Add `short_dramatic_run` (SLOP-023): three or four consecutive ≤8-word sentences that read as clipped emphasis (`The statement is real. The paper is real. The break is not.`). `staccato_burst` starts at five, so this closes the opening-run gap; lead runs also trip the hard lead gate.
- Add `negation_affirmation` variant 8: contracted comma antithesis (`X isn't just A, it's B`).
- Extend fluff: `Here's what you need to know` / `Here is what you should know` / `Let's dive in`; `leverage` now matches without a following article (previously only `leverage the/this/...`).
- CLI: add `-kinds` to select detectors, including advisory ones.

## v0.0.3

- Publish the first downloadable `slopcheck` archives for Linux, macOS, and Windows on amd64 and arm64, plus `checksums.txt`.
- Add the release workflow to `master`; tag pushes build and upload the archives.
- Archive names follow GoReleaser: `ai-slop-detector_0.0.3_<os>_<arch>`.

## v0.0.2

- Add `slopcheck -version`; GoReleaser injects the tag at build time.
- Add runnable examples for plain text, HTML, and detector subsets.
- Add GoReleaser configuration and release docs.

## v0.0.1

- Initial release: deterministic HTML and plain-text AI-slop detection.
