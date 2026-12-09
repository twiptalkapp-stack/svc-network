#!/usr/bin/env bash
# Verify a downloaded SVC laptop/devnet package without rebuilding it.
#
# Checks the archive SHA-256 against SHA256SUMS, every file against
# MANIFEST.sha256, rejects secret/network files, and runs the packaged
# binaries when the host can execute them.
set -euo pipefail

ARCHIVE=""
SUMS=""
JSON=0
while [ $# -gt 0 ]; do
  case "$1" in
    --sums) SUMS="$2"; shift 2 ;;
    --json) JSON=1; shift ;;
    -h|--help)
      echo "usage: $0 ARCHIVE [--sums SHA256SUMS] [--json]"
      exit 0 ;;
    -*) echo "unknown argument: $1" >&2; exit 2 ;;
    *) ARCHIVE="$1"; shift ;;
  esac
done
[ -n "$ARCHIVE" ] || { echo "usage: $0 ARCHIVE [--sums SHA256SUMS] [--json]" >&2; exit 2; }
[ -f "$ARCHIVE" ] || { echo "archive not found: $ARCHIVE" >&2; exit 1; }
ARCHIVE="$(cd "$(dirname "$ARCHIVE")" && pwd)/$(basename "$ARCHIVE")"
[ -n "$SUMS" ] || SUMS="$(dirname "$ARCHIVE")/SHA256SUMS"
[ -f "$SUMS" ] || { echo "checksum file not found: $SUMS" >&2; exit 1; }

fail() { echo "FAIL: $*" >&2; exit 1; }

name="$(basename "$ARCHIVE")"
expected="$(awk -v n="$name" '$2 == n {print $1}' "$SUMS")"
[ -n "$expected" ] || fail "no checksum for $name in $SUMS"
actual="$(sha256sum "$ARCHIVE" | awk '{print $1}')"
[ "$actual" = "$expected" ] || fail "archive sha256 $actual != $expected"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
case "$ARCHIVE" in
  *.tar.gz|*.tgz) tar -xzf "$ARCHIVE" -C "$TMP" ;;
  *.zip) command -v unzip >/dev/null || fail "unzip is required for zip packages"
         unzip -q "$ARCHIVE" -d "$TMP" ;;
  *) fail "unsupported archive type" ;;
esac

manifest="$(find "$TMP" -name MANIFEST.sha256 -type f -print -quit)"
[ -n "$manifest" ] || fail "MANIFEST.sha256 missing"
root="$(dirname "$manifest")"
( cd "$root" && sha256sum -c MANIFEST.sha256 >/dev/null ) || fail "manifest mismatch"

bad="$(find "$root" -type f \( -name 'priv_validator_key.json' -o -name 'node_key.json' \
  -o -name 'genesis.json' -o -name '*.enc' \) -print -quit)"
[ -z "$bad" ] || fail "package contains forbidden file: ${bad#"$root"/}"

ran=""
if [ "$(uname -s)" = "Linux" ] && [ -x "$root/bin/svc-node" ]; then
  "$root/bin/svc-node" version >/dev/null
  "$root/bin/cometbft" version >/dev/null
  ran="svc-node,cometbft"
fi

if [ "$JSON" = 1 ]; then
  printf '{"ok":true,"archive":"%s","sha256":"%s","manifest":"ok","binaries_run":"%s"}\n' \
    "$name" "$actual" "$ran"
else
  echo "ok: $name sha256=$actual manifest=ok binaries_run=${ran:-none}"
fi
