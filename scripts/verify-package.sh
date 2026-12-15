#!/usr/bin/env bash
# Verify a downloaded SVC laptop/devnet package without rebuilding it.
#
# Checks the archive SHA-256 against SHA256SUMS, every file against
# MANIFEST.sha256, that MANIFEST.sha256 lists every file in the archive,
# rejects secret/network files, and runs the packaged binaries when the host
# can execute them.
set -euo pipefail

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

# Require every regular file in the package to appear in MANIFEST.sha256.
check_manifest_covers_archive() {
  python3 - "$1" "$2" <<'PY'
import os, pathlib, sys

top = pathlib.Path(sys.argv[1])
root = pathlib.Path(sys.argv[2])
listed = set()
for line in (root / "MANIFEST.sha256").read_text(errors="replace").splitlines():
    line = line.strip()
    if not line:
        continue
    parts = line.split(None, 1)
    if len(parts) != 2:
        print(f"malformed manifest line: {line!r}", file=sys.stderr)
        raise SystemExit(1)
    listed.add(os.path.normpath(parts[1].lstrip("*").strip()))

actual = set()
for dirpath, _, filenames in os.walk(top):
    for name in filenames:
        if name == "MANIFEST.sha256":
            continue
        path = pathlib.Path(dirpath, name)
        try:
            actual.add(str(path.relative_to(root)))
        except ValueError:
            actual.add(f"../{path.relative_to(top)}")

unlisted = sorted(actual - listed)
if unlisted:
    print("unlisted package members: " + ", ".join(unlisted), file=sys.stderr)
    raise SystemExit(1)
PY
}

# Bind the shipped binaries to the SBOM the bundle declares. A laptop package
# must declare one; another product may not, and then this prints not-declared
# instead of passing silently.
check_sbom_binding() {
  python3 - "$1" "$EXPECT_SBOM" <<'PY'
import hashlib, json, pathlib, sys

root = pathlib.Path(sys.argv[1])
expect = sys.argv[2].strip().lower()


def fail(message):
    print(message, file=sys.stderr)
    raise SystemExit(1)


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


info_path = root / "BUILD-INFO.txt"
if not info_path.is_file():
    fail("BUILD-INFO.txt missing")
info = {}
for line in info_path.read_text(errors="replace").splitlines():
    line = line.strip()
    if not line or line.startswith("#"):
        continue
    for sep in (":", "="):
        if sep in line:
            key, _, value = line.partition(sep)
            info[key.strip()] = value.strip()
            break

product = info.get("package") or info.get("product") or ""
declared = info.get("sbom_sha256", "").lower()
if not declared:
    if product == "svc-laptop":
        fail("laptop package does not declare sbom_sha256")
    print("not-declared")
    raise SystemExit(0)

sbom_path = root / "sbom.json"
if not sbom_path.is_file():
    fail("BUILD-INFO.txt names an SBOM but sbom.json is missing")
actual = sha256(sbom_path)
if actual != declared:
    fail(f"sbom.json sha256 {actual} != BUILD-INFO sbom_sha256 {declared}")
if expect and actual != expect:
    fail(f"sbom.json sha256 {actual} != expected {expect}")

try:
    doc = json.loads(sbom_path.read_text())
except ValueError as exc:
    fail(f"sbom.json is not valid JSON: {exc}")
if not isinstance(doc, dict):
    fail("sbom.json is not a JSON object")

artifacts = doc.get("artifacts")
if artifacts is None:
    if product == "svc-laptop":
        fail("laptop SBOM names no artifacts")
    print("not-declared")
    raise SystemExit(0)
if not isinstance(artifacts, dict) or not artifacts:
    fail("sbom.json artifacts is not a non-empty object")

bin_dir = root / "bin"
if not bin_dir.is_dir():
    fail("package has an SBOM with artifacts but no bin directory")
for name in sorted(artifacts):
    if name.startswith("/") or ".." in pathlib.PurePosixPath(name).parts:
        fail(f"SBOM names an unsafe artifact path: {name}")
    path = bin_dir / name
    if not path.is_file():
        fail(f"SBOM names an artifact that is not shipped: bin/{name}")
    if sha256(path) != str(artifacts[name]).lower():
        fail(f"artifact digest mismatch: bin/{name}")

shipped = sorted(p.name for p in bin_dir.iterdir() if p.is_file())
unlisted = [name for name in shipped if name not in artifacts]
if unlisted:
    fail("binaries not named in the SBOM: " + ", ".join(unlisted))

# BUILD-INFO's own per-binary rows must agree with the bytes and the SBOM.
rows = {"svc_node_sha256": "svc-node", "svc_wallet_sha256": "svc-wallet",
        "svc_launcher_sha256": "svc-launcher", "cometbft_sha256": "cometbft"}
for key, stem in rows.items():
    if key not in info:
        continue
    name = next((n for n in shipped if n == stem or n == f"{stem}.exe"), None)
    if name is None:
        fail(f"BUILD-INFO.txt names {key} but bin/{stem} is not shipped")
    if info[key].lower() != sha256(bin_dir / name):
        fail(f"BUILD-INFO.txt {key} does not match bin/{name}")
    if info[key].lower() != str(artifacts.get(name, "")).lower():
        fail(f"BUILD-INFO.txt {key} disagrees with the SBOM for bin/{name}")

print("ok")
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
( cd "$root" && tr -d '\r' < MANIFEST.sha256 | sha256sum -c - >/dev/null ) || fail "manifest mismatch"

# sha256sum -c only checks the files the manifest names, so an extra member
# (a shim earlier on PATH, a shadowing library, a stale binary) would pass.
check_manifest_covers_archive "$TMP" "$root" || fail "package contains files not listed in MANIFEST.sha256"

sbom_state="$(check_sbom_binding "$root")" || fail "the bundle does not match its SBOM"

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
