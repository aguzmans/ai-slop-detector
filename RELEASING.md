# Releasing

## Versioning

Tags are SemVer: `vMAJOR.MINOR.PATCH`.

- **Patch** (`v0.0.2`): detector fixes, CLI fixes, docs, examples.
- **Minor** (`v0.1.0`): new detectors, new options, new CLI features.
- **Major** (`v1.0.0`): breaking Go API changes.

The Go module and the `slopcheck` CLI share a version.

## Cutting a release

```bash
git checkout master
git pull
go test ./...
git tag -a v0.0.2 -m "slopcheck binaries and examples"
git push origin v0.0.2
```

Pushing a `v*` tag runs `.github/workflows/release.yml`, which invokes
GoReleaser. The release contains:

| Artifact | Platforms |
|---|---|
| `ai-slop-detector_v0.0.2_linux_amd64.tar.gz` | Linux x86-64 |
| `ai-slop-detector_v0.0.2_linux_arm64.tar.gz` | Linux ARM64 |
| `ai-slop-detector_v0.0.2_darwin_amd64.tar.gz` | macOS Intel |
| `ai-slop-detector_v0.0.2_darwin_arm64.tar.gz` | macOS Apple Silicon |
| `ai-slop-detector_v0.0.2_windows_amd64.zip` | Windows x86-64 |
| `ai-slop-detector_v0.0.2_windows_arm64.zip` | Windows ARM64 |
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
VERSION=v0.0.2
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
go get github.com/aguzmans/ai-slop-detector@v0.0.2
```

CLI users can install from source or download an archive:

```bash
go install github.com/aguzmans/ai-slop-detector/cmd/slopcheck@v0.0.2
slopcheck -version
```
