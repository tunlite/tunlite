#!/bin/sh
# Exercise the installer against already verified archives without touching HOME.
set -eu
version="${1:?expected release version}"
dist="$(CDPATH= cd -- "${2:-dist}" && pwd)"
root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
temporary="$(mktemp -d /tmp/tunlite-bootstrap.XXXXXXXX)"
trap 'rm -rf "$temporary"' EXIT HUP INT TERM
prefix="$temporary/test prefix"
# Keep spaces and URL metacharacters in the original dist path out of file://.
ln -s "$dist" "$temporary/release"
export HOME="$temporary"
TUNLITE_RELEASE_BASE_URL="file://$temporary/release" \
  sh "$root/bootstrap.sh" --version "$version" --install-dir "$prefix/bin"
test "$("$prefix/bin/tunlite" version)" = "${version#v}"
cmp "$prefix/share/tunlite/skills/use-tunlite/SKILL.md" "$root/skill/use-tunlite/SKILL.md"
