# Changelog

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
