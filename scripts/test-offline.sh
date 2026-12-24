#!/bin/sh
# Exercise the verified release without Go, downloads, or a source checkout.
set -eu

fail() {
  printf 'tunlite: %s\n' "$1" >&2
  exit 1
}

[ "$(id -u)" != 0 ] || fail 'run as the logged-in user, without sudo'
mode=${1:-user}
case "$#:$mode" in
  0:user|1:user|1:system) ;;
  *) echo 'usage: sh scripts/test-offline.sh [user|system]' >&2; exit 2 ;;
esac
cd "$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd -P)"
version=v1.0.0
case "$(uname -s):$(uname -m)" in
  Darwin:x86_64) platform=darwin-amd64; archive=macos ;;
  Darwin:arm64) platform=darwin-arm64; archive=macos ;;
  Linux:x86_64|Linux:amd64) platform=linux-amd64; archive=linux_x64 ;;
  Linux:aarch64|Linux:arm64) platform=linux-arm64; archive=linux_arm64 ;;
  *) fail 'requires macOS or Linux on x86_64 or arm64' ;;
esac

# Only fixed labels enter the report. Keep diagnostics in a private temporary
# directory and print them to the local terminal on failure.
report="offline-$platform-$mode.txt"
summary="$(mktemp "./.$report.XXXXXX")"
temporary=''
stage=setup
finish() {
  status=$?
  trap - EXIT HUP INT TERM
  if [ -n "$temporary" ]; then
    rm -rf "$temporary" || status=1
  fi
  if [ "$status" -eq 0 ]; then
    result=PASS
  else
    result=FAIL
  fi
  printf 'result=%s\nstage=%s\n' "$result" "$stage" >>"$summary"
  mv -f "$summary" "$report"
  printf 'tunlite: %s (%s), report: %s\n' "$result" "$stage" "$report"
  exit "$status"
}
trap finish EXIT
trap 'exit 1' HUP INT TERM
printf 'version=%s\nplatform=%s\nmode=%s\nutc=%s\n' \
  "$version" "$platform" "$mode" "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" >"$summary"

unset TUNLITE_HOME TUNLITE_SSH TUNLITE_SYSTEM_E2E_SELFTEST
unset TUNLITE_NATIVE_SERVICE_PROVIDER_HELPER TUNLITE_TEST_FOREGROUND_MARKER TUNLITE_TEST_SSH_PROCESS
export TUNLITE_LANG=en
if [ "$mode" = system ]; then
  stage=LaunchDaemon
  [ "$(uname -s)" = Darwin ] || fail 'system mode requires macOS'
  [ -t 0 ] && [ -t 1 ] && [ -t 2 ] || fail 'system mode requires a terminal without redirection'
  # This gate verifies the supplied archives itself. Preserve all three TTYs.
  TUNLITE_REAL_SYSTEM_E2E=1 scripts/test-macos-system-e2e.sh "$version" dist
  exit 0
fi

stage=upgrade-input
if [ "${TUNLITE_REAL_UPGRADE_E2E:-}" = 1 ] || [ -n "${TUNLITE_PREVIOUS_BINARY:-}" ]; then
  case "${TUNLITE_PREVIOUS_BINARY:-}" in
    /*) [ -f "$TUNLITE_PREVIOUS_BINARY" ] && [ -x "$TUNLITE_PREVIOUS_BINARY" ] ||
          fail 'TUNLITE_PREVIOUS_BINARY must be an executable file' ;;
    *) fail 'set TUNLITE_PREVIOUS_BINARY to the absolute path of the verified previous release' ;;
  esac
else
  printf 'upgrade=NOT_REQUESTED\n' >>"$summary"
fi

stage=verify
scripts/verify-release.sh "$version" dist
printf 'verify=PASS\n' >>"$summary"
stage=extract
temporary="$(mktemp -d "${TMPDIR:-/tmp}/tunlite-offline.XXXXXX")"
tar -xzf "dist/tunlite_${version#v}_$archive.tar.gz" -C "$temporary" tunlite
export TUNLITE_RELEASE_BINARY="$temporary/tunlite"
export TUNLITE_EXPECTED_RELEASE_VERSION="${version#v}"
export TUNLITE_REAL_SERVICE=1 TUNLITE_REAL_RELEASE_E2E=1
export TUNLITE_HOME="$temporary/home"
export PATH="$PATH:/usr/sbin"

run_test() {
  stage="$2"
  printf 'tunlite: running %s\n' "$stage"
  log="$temporary/$1.log"
  if "bin/$platform/$1.test" -test.v -test.count=1 -test.run "^$stage\$" >"$log" 2>&1 &&
     grep -q "^--- PASS: $stage " "$log" && ! grep -q '^--- SKIP:' "$log"; then
    printf '%s=PASS\n' "$stage" >>"$summary"
    printf 'tunlite: %s passed\n' "$stage"
  else
    cat "$log" >&2
    fail "$stage failed, skipped or did not run"
  fi
}

# A failed journal read can look like a provider timeout after repeated polls.
# Check access as this user without requesting elevated privileges.
if [ "$(uname -s)" = Linux ]; then
  stage=user-journal
  journalctl --user -n 0 --no-pager >/dev/null ||
    fail 'cannot read the user journal. Check journalctl --user -n 0 --no-pager as this login user before retrying'
  printf 'user-journal=PASS\n' >>"$summary"
fi
run_test service TestRealNativeServiceLifecycle
run_test cli TestReleaseBinaryRealOpenSSHNativeServiceTraffic

if [ -n "${TUNLITE_PREVIOUS_BINARY:-}" ]; then
  export TUNLITE_REAL_UPGRADE_E2E=1
  run_test cli TestReleaseBinaryUpgradeKeepsNativeSSH
fi
