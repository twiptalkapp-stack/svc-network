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
  chmod +x "$dir/pkg/bin/svc-node" "$dir/pkg/bin/cometbft"
  ( cd "$dir/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
    xargs -0 sha256sum > MANIFEST.sha256 )
  ( cd "$dir" && tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
    sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
}

make_pkg "$WORK/good"
"$VERIFY" "$WORK/good/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null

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

echo "ok: package verifier accepts a good package and rejects bad checksums and forbidden files"
