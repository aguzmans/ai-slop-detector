#!/bin/sh
# Fail a release when the docs still name an older version.
#
# README.md is user-facing: its download and install commands must name the
# version being released, and must not mix versions. CHANGELOG.md must have the
# matching section. The release workflow runs this before GoReleaser, so a tag
# with stale docs cannot publish artifacts.
set -eu

tag="${1:-}"
case "$tag" in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  *) echo "usage: $0 vX.Y.Z" >&2; exit 2 ;;
esac
version="${tag#v}"

versions="$(
  {
    grep -oE 'ai-slop-detector_[0-9]+\.[0-9]+\.[0-9]+' README.md \
      | sed 's/^ai-slop-detector_//' || true
    grep -oE 'releases/download/v[0-9]+\.[0-9]+\.[0-9]+' README.md \
      | sed 's#^.*/v##' || true
  } | sort -u
)"
count="$(printf '%s\n' "$versions" | awk 'NF' | wc -l | tr -d ' ')"

if [ "$count" -ne 1 ]; then
  echo "README.md must name exactly one release version; found:" >&2
  printf '%s\n' "$versions" >&2
  echo "Update the download and install examples for $tag." >&2
  exit 1
fi

if [ "$versions" != "$version" ]; then
  echo "README.md names $versions but the release tag is $tag." >&2
  echo "Update the download and install examples for $tag." >&2
  exit 1
fi

if ! grep -q "^## v$version" CHANGELOG.md; then
  echo "CHANGELOG.md has no '## v$version' section." >&2
  exit 1
fi

echo "release docs match $tag"
