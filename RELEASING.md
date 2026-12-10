# Releasing

## Versioning

Tags are SemVer: `vMAJOR.MINOR.PATCH`.

- **Patch** (`vX.Y.Z`): detector fixes, CLI fixes, docs, examples.
- **Minor** (`v0.1.0`): new detectors, new options, new CLI features.
- **Major** (`v1.0.0`): breaking Go API changes.

The Go module and the `slopcheck` CLI share a version.

## Cutting a release

Docs are part of the release, not a follow-up. Before tagging, update every
version string in `README.md` (download names, archive names, and the
`releases/download/vX.Y.Z/...` URL) and add the matching `## vX.Y.Z` section to
`CHANGELOG.md`. Then run the same guard the release workflow runs:

```bash
VERSION=vX.Y.Z
git checkout master
git pull
./scripts/check-release-docs.sh "$VERSION"
go test ./...
git add README.md CHANGELOG.md
git commit -m "docs: release $VERSION"
git tag -a "$VERSION" -m "slopcheck binaries and examples"
git push origin master
git push origin "$VERSION"
```

`.github/workflows/release.yml` runs `scripts/check-release-docs.sh` before
GoReleaser. A tag whose README or CHANGELOG does not name that exact version
fails the release instead of publishing stale docs.

Pushing a `v*` tag runs the workflow, which invokes GoReleaser. The release
contains:

| Artifact | Platforms |
|---|---|
| `ai-slop-detector_X.Y.Z_linux_amd64.tar.gz` | Linux x86-64 |
| `ai-slop-detector_X.Y.Z_linux_arm64.tar.gz` | Linux ARM64 |
| `ai-slop-detector_X.Y.Z_darwin_amd64.tar.gz` | macOS Intel |
| `ai-slop-detector_X.Y.Z_darwin_arm64.tar.gz` | macOS Apple Silicon |
| `ai-slop-detector_X.Y.Z_windows_amd64.zip` | Windows x86-64 |
| `ai-slop-detector_X.Y.Z_windows_arm64.zip` | Windows ARM64 |
| `checksums.txt` | SHA-256 for every archive |

## Verify a local build

```bash
goreleaser check
goreleaser release --snapshot --clean
./dist/slopcheck_linux_amd64/slopcheck -version
```

## Manual fallback

If Actions is unavailable, cross-compile and create the release:

```bash
VERSION=vX.Y.Z
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    ext=""
    [ "$os" = windows ] && ext=".exe"
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build \
      -trimpath -ldflags "-s -w -X main.version=$VERSION" \
      -o "dist/slopcheck_${os}_${arch}${ext}" ./cmd/slopcheck
  done
done
```

Then create the GitHub release and upload the binaries and checksums.

## Consumers

Libraries pin a tag:

```bash
go get github.com/aguzmans/ai-slop-detector@vX.Y.Z
```

CLI users can install from source or download an archive:

```bash
go install github.com/aguzmans/ai-slop-detector/cmd/slopcheck@vX.Y.Z
slopcheck -version
```
