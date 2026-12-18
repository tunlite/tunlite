#!/bin/sh
# Build a local hardware acceptance kit from the already verified stable rehearsal.
set -eu
[ "$#" = 2 ] || { echo "usage: $0 <v1.0.0 dist directory> <new output directory>" >&2; exit 2; }
root="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
dist="$(CDPATH= cd -- "$1" && pwd)"
mkdir "$2"
out="$(CDPATH= cd -- "$2" && pwd)"
cd "$root"
scripts/verify-release.sh v1.0.0 "$dist"
kit="$out/tunlite-check"
mkdir -p "$kit/scripts" "$kit/skill/use-tunlite" "$kit/dist"
cp "$dist/"* "$kit/dist/"
cp skill/use-tunlite/SKILL.md "$kit/skill/use-tunlite/"
cp scripts/tunlite-migrate.js scripts/test-offline.sh scripts/test-macos-system-e2e.sh scripts/package-release.sh scripts/verify-release.sh "$kit/scripts/"
cp docs/OFFLINE_CHECK.md "$kit/README.md"
for target in darwin-arm64 darwin-amd64 linux-amd64 linux-arm64; do
  mkdir -p "$kit/bin/$target"
  for pkg in cli service; do
    CGO_ENABLED=0 GOOS="${target%-*}" GOARCH="${target#*-}" go test -trimpath -buildvcs=false -ldflags="-s -w" -c -o "$kit/bin/$target/$pkg.test" "./internal/$pkg"
  done
done
cd "$out"
COPYFILE_DISABLE=1 tar -czf tunlite-check.tar.gz tunlite-check
shasum -a 256 tunlite-check.tar.gz > tunlite-check.tar.gz.sha256
cat tunlite-check.tar.gz.sha256
