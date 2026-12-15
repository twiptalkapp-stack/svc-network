#!/usr/bin/env bash
# Verify a downloaded SVC laptop/devnet package without rebuilding it.
#
# Checks the archive SHA-256 against SHA256SUMS, every file against
# MANIFEST.sha256, that MANIFEST.sha256 lists every file in the archive,
# rejects secret/network files, and runs the packaged binaries when the host
# can execute them.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ARCHIVE=""
SUMS=""
EXPECT_SBOM=""
JSON=0
while [ $# -gt 0 ]; do
  case "$1" in
    --sums) SUMS="$2"; shift 2 ;;
    --expect-sbom-sha256) EXPECT_SBOM="$2"; shift 2 ;;
    --json) JSON=1; shift ;;
    -h|--help)
      echo "usage: $0 ARCHIVE [--sums SHA256SUMS] [--expect-sbom-sha256 HEX64] [--json]"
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

# Extract a zip without requiring the external `unzip` tool, rejecting
# absolute paths and parent traversal (zip-slip).
extract_zip() {
  python3 - "$1" "$2" <<'PY'
import sys, zipfile
archive, dest = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(archive) as z:
    for info in z.infolist():
        name = info.filename
        parts = name.replace("\\", "/").split("/")
        if name.startswith("/") or any(p == ".." for p in parts):
            raise SystemExit(f"unsafe archive member: {name}")
    z.extractall(dest)
PY
}

# Reject anything that is not a PE x86-64 executable, so a Windows package
# cannot ship the wrong ABI even when it cannot be executed on this host.
check_pe_x64() {
  python3 - "$1" <<'PY'
import struct, sys
path = sys.argv[1]
with open(path, "rb") as f:
    data = f.read()
if len(data) < 0x40 or data[:2] != b"MZ":
    raise SystemExit("not an MZ executable")
off = struct.unpack_from("<I", data, 0x3C)[0]
if off + 24 > len(data) or data[off:off + 4] != b"PE\0\0":
    raise SystemExit("missing PE signature")
machine = struct.unpack_from("<H", data, off + 4)[0]
if machine != 0x8664:
    raise SystemExit(f"PE machine {machine:#06x} is not x86-64 (0x8664)")
PY
}

name="$(basename "$ARCHIVE")"
# Windows PowerShell writes checksum files with CRLF; strip CR so a package
# built on Windows verifies identically on Linux.
expected="$(tr -d '\r' < "$SUMS" | awk -v n="$name" '$2 == n {print $1}')"
[ -n "$expected" ] || fail "no checksum for $name in $SUMS"
actual="$(sha256sum "$ARCHIVE" | awk '{print $1}')"
[ "$actual" = "$expected" ] || fail "archive sha256 $actual != $expected"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
case "$ARCHIVE" in
  *.tar.gz|*.tgz) tar -xzf "$ARCHIVE" -C "$TMP" ;;
  *.zip) extract_zip "$ARCHIVE" "$TMP" ;;
  *) fail "unsupported archive type" ;;
esac

manifest="$(find "$TMP" -name MANIFEST.sha256 -type f -print -quit)"
[ -n "$manifest" ] || fail "MANIFEST.sha256 missing"
root="$(dirname "$manifest")"
# A tar member can be a symlink, and every digest check follows links, so a
# bundle could ship bin/svc-node -> /etc/passwd and still hash consistently.
bad_entry="$(find "$TMP" ! -type f ! -type d -print -quit)"
[ -z "$bad_entry" ] || fail "package contains a non-regular entry: ${bad_entry#"$TMP"/}"
( cd "$root" && tr -d '\r' < MANIFEST.sha256 | sha256sum -c - >/dev/null ) || fail "manifest mismatch"

# Everything the bundle says about itself is checked in one place, so the
# Windows verifier and this one cannot drift apart: manifest coverage, the
# version identity, and the binding of each binary to the SBOM.
sbom_state="$(python3 "$HERE/check_bundle.py" "$root" "$name" --top "$TMP" ${EXPECT_SBOM:+--expect-sbom-sha256 "$EXPECT_SBOM"})" \
  || fail "the bundle does not describe itself consistently"
sbom_state="${sbom_state#sbom=}"

bad="$(find "$root" -type f \( -name 'priv_validator_key.json' -o -name 'node_key.json' \
  -o -name 'priv_validator_state.json' -o -name 'genesis.json' -o -name '*.wallet.json' \
  -o -name '*.enc' \) -print -quit)"
[ -z "$bad" ] || fail "package contains forbidden file: ${bad#"$root"/}"

pe_checked=0
while IFS= read -r exe; do
  [ -n "$exe" ] || continue
  check_pe_x64 "$exe" || fail "not a PE x86-64 executable: ${exe#"$root"/}"
  pe_checked=$((pe_checked + 1))
done < <(find "$root" -type f -name '*.exe' -print)

ran=""
if [ "$(uname -s)" = "Linux" ] && [ -x "$root/bin/svc-node" ]; then
  "$root/bin/svc-node" version >/dev/null
  ran="svc-node"
  if [ -x "$root/bin/svc-launcher" ]; then
    "$root/bin/svc-launcher" version >/dev/null
    ran="$ran,svc-launcher"
  fi
  "$root/bin/cometbft" version >/dev/null
  ran="$ran,cometbft"
fi

if [ "$JSON" = 1 ]; then
  printf '{"ok":true,"archive":"%s","sha256":"%s","manifest":"ok","sbom":"%s","pe_x64_checked":%d,"binaries_run":"%s"}\n' \
    "$name" "$actual" "$sbom_state" "$pe_checked" "$ran"
else
  echo "ok: $name sha256=$actual manifest=ok sbom=$sbom_state pe_x64_checked=$pe_checked binaries_run=${ran:-none}"
fi
