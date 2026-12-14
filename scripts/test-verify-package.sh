#!/usr/bin/env bash
# Negative and positive tests for scripts/verify-package.sh.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERIFY="$ROOT/scripts/verify-package.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

make_pkg() {
  local dir="$1"
  mkdir -p "$dir/pkg/bin"
  printf '#!/bin/sh\necho 0.1.0\n' > "$dir/pkg/bin/svc-node"
  printf '#!/bin/sh\necho v0.38.27\n' > "$dir/pkg/bin/cometbft"
  printf '#!/bin/sh\necho dev\n' > "$dir/pkg/bin/svc-launcher"
  chmod +x "$dir/pkg/bin/svc-node" "$dir/pkg/bin/cometbft" "$dir/pkg/bin/svc-launcher"
  ( cd "$dir/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
    xargs -0 sha256sum > MANIFEST.sha256 )
  ( cd "$dir" && tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
    sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
}

make_pkg "$WORK/good"
"$VERIFY" "$WORK/good/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null

make_win_pkg() {
  local dir="$1" machine="$2" crlf="${3:-lf}"
  mkdir -p "$dir/pkg/bin"
  python3 - "$dir/pkg/bin/svc-node.exe" "$machine" <<'PY'
import struct, sys
path, machine = sys.argv[1], int(sys.argv[2], 0)
buf = bytearray(0x100)
buf[0:2] = b"MZ"
struct.pack_into("<I", buf, 0x3C, 0x80)
buf[0x80:0x84] = b"PE\0\0"
struct.pack_into("<H", buf, 0x84, machine)
open(path, "wb").write(buf)
PY
  ( cd "$dir/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
    xargs -0 sha256sum > MANIFEST.sha256 )
  if [ "$crlf" = crlf ]; then
    python3 - "$dir/pkg/MANIFEST.sha256" <<'PY'
import sys
p = sys.argv[1]
data = open(p, "rb").read().replace(b"\n", b"\r\n")
open(p, "wb").write(data)
PY
  fi
  python3 - "$dir" <<'PY'
import os, sys, zipfile
d = sys.argv[1]
stage = os.path.join(d, "pkg")
out = os.path.join(d, "svc-win-0.1.0-windows-amd64.zip")
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(stage):
        dirs.sort(); files.sort()
        for n in files:
            p = os.path.join(root, n)
            z.write(p, os.path.relpath(p, d))
PY
  ( cd "$dir" && sha256sum svc-win-0.1.0-windows-amd64.zip > SHA256SUMS )
  if [ "$crlf" = crlf ]; then
    python3 - "$dir/SHA256SUMS" <<'PY'
import sys
p = sys.argv[1]
data = open(p, "rb").read().replace(b"\n", b"\r\n")
open(p, "wb").write(data)
PY
  fi
}

# A correct x86-64 PE is accepted; the wrong ABI is rejected without running it.
make_win_pkg "$WORK/win-good" 0x8664
"$VERIFY" "$WORK/win-good/svc-win-0.1.0-windows-amd64.zip" >/dev/null

# CRLF checksum and manifest files (as written by Windows PowerShell) verify too.
make_win_pkg "$WORK/win-crlf" 0x8664 crlf
"$VERIFY" "$WORK/win-crlf/svc-win-0.1.0-windows-amd64.zip" >/dev/null

make_win_pkg "$WORK/win-arm64" 0xAA64
if "$VERIFY" "$WORK/win-arm64/svc-win-0.1.0-windows-amd64.zip" >/dev/null 2>&1; then
  echo "FAIL: ARM64 PE accepted" >&2
  exit 1
fi

make_win_pkg "$WORK/win-notpe" 0x8664
printf 'not a PE\n' > "$WORK/win-notpe/pkg/bin/svc-node.exe"
( cd "$WORK/win-notpe/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256 )
python3 - "$WORK/win-notpe" <<'PY'
import os, sys, zipfile
d = sys.argv[1]; stage = os.path.join(d, "pkg")
out = os.path.join(d, "svc-win-0.1.0-windows-amd64.zip")
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(stage):
        dirs.sort(); files.sort()
        for n in files:
            p = os.path.join(root, n); z.write(p, os.path.relpath(p, d))
PY
( cd "$WORK/win-notpe" && sha256sum svc-win-0.1.0-windows-amd64.zip > SHA256SUMS )
if "$VERIFY" "$WORK/win-notpe/svc-win-0.1.0-windows-amd64.zip" >/dev/null 2>&1; then
  echo "FAIL: non-PE .exe accepted" >&2
  exit 1
fi

make_pkg "$WORK/badsum"
printf '0000000000000000000000000000000000000000000000000000000000000000  svc-test-0.1.0-linux-x64.tar.gz\n' \
  > "$WORK/badsum/SHA256SUMS"
if "$VERIFY" "$WORK/badsum/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: wrong archive checksum accepted" >&2
  exit 1
fi

make_pkg "$WORK/secret"
printf '{}\n' > "$WORK/secret/pkg/genesis.json"
( cd "$WORK/secret/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256 )
( cd "$WORK/secret" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/secret/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package containing genesis.json accepted" >&2
  exit 1
fi

make_pkg "$WORK/state"
printf '{}\n' > "$WORK/state/pkg/priv_validator_state.json"
( cd "$WORK/state/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256 )
( cd "$WORK/state" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/state/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package containing priv_validator_state.json accepted" >&2
  exit 1
fi

# An extra member that the manifest does not name must be rejected: sha256sum -c
# only checks listed files, so a shim or stale binary would otherwise pass.
make_pkg "$WORK/unlisted-tar"
printf '#!/bin/sh\necho hijacked\n' > "$WORK/unlisted-tar/pkg/bin/svc-node.sh"
chmod +x "$WORK/unlisted-tar/pkg/bin/svc-node.sh"
( cd "$WORK/unlisted-tar" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/unlisted-tar/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: tar package with an unlisted member accepted" >&2
  exit 1
fi

make_win_pkg "$WORK/unlisted-zip" 0x8664
printf 'stale\n' > "$WORK/unlisted-zip/pkg/bin/extra.dll"
python3 - "$WORK/unlisted-zip" <<'PY'
import os, sys, zipfile
d = sys.argv[1]; stage = os.path.join(d, "pkg")
out = os.path.join(d, "svc-win-0.1.0-windows-amd64.zip")
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(stage):
        dirs.sort(); files.sort()
        for n in files:
            p = os.path.join(root, n); z.write(p, os.path.relpath(p, d))
PY
( cd "$WORK/unlisted-zip" && sha256sum svc-win-0.1.0-windows-amd64.zip > SHA256SUMS )
if "$VERIFY" "$WORK/unlisted-zip/svc-win-0.1.0-windows-amd64.zip" >/dev/null 2>&1; then
  echo "FAIL: zip package with an unlisted member accepted" >&2
  exit 1
fi

# A member outside the package root (next to it in the archive) is unlisted too.
make_pkg "$WORK/stray-root"
( cd "$WORK/stray-root" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  printf 'stray\n' > stray.txt && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg stray.txt && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/stray-root/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with a file outside the package root accepted" >&2
  exit 1
fi

# A manifest that names a file the archive does not contain stays rejected.
make_pkg "$WORK/missing-member"
( cd "$WORK/missing-member" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  rm -f pkg/bin/svc-launcher && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/missing-member/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package missing a manifest member accepted" >&2
  exit 1
fi

echo "ok: package verifier accepts a good package and rejects bad checksums, forbidden files and manifest coverage gaps"
