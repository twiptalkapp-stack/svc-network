#!/usr/bin/env bash
# Tests for scripts/laptop/install.sh. Builds throwaway packages and installs
# them into a temporary prefix with an isolated HOME.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
INSTALL="$ROOT/scripts/laptop/install.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

make_pkg() {
  local dir="$1"
  mkdir -p "$dir/pkg/bin" "$dir/pkg/docs" "$dir/pkg/config" "$dir/pkg/scripts"
  cp "$INSTALL" "$dir/pkg/scripts/install.sh"
  chmod +x "$dir/pkg/scripts/install.sh"
  for b in svc-node svc-wallet svc-launcher cometbft; do
    printf '#!/bin/sh\necho %s 0.1.0\n' "$b" > "$dir/pkg/bin/$b"
    chmod +x "$dir/pkg/bin/$b"
  done
  printf 'usage\n' > "$dir/pkg/docs/README.md"
  printf 'allow_mainnet = false\n' > "$dir/pkg/config/mainnet.toml"
  printf 'security\n' > "$dir/pkg/SECURITY.md"
  printf 'package: svc-laptop\n' > "$dir/pkg/BUILD-INFO.txt"
  printf '0.1.0\n' > "$dir/pkg/VERSION"
  ( cd "$dir/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
    xargs -0 sha256sum > MANIFEST.sha256 )
}

run_install() {
  local pkg="$1" prefix="$2"
  shift 2
  HOME="$WORK/home-$RANDOM" "$pkg/scripts/install.sh" --prefix "$prefix" "$@" >"$WORK/out.txt" 2>&1
}

mkdir -p "$WORK"

# A well-formed package installs every binary and keeps the manifest.
make_pkg "$WORK/good"
run_install "$WORK/good/pkg" "$WORK/prefix-good"
for b in svc-node svc-wallet svc-launcher cometbft; do
  [ -x "$WORK/prefix-good/bin/$b" ] || { echo "FAIL: $b not installed" >&2; exit 1; }
done
[ -f "$WORK/prefix-good/share/svc/MANIFEST.sha256" ] || { echo "FAIL: manifest not copied" >&2; exit 1; }
[ -d "$WORK/prefix-good/share/svc/config" ] || { echo "FAIL: config not copied" >&2; exit 1; }

# An extra file the manifest does not name is refused before anything is copied.
make_pkg "$WORK/unlisted"
printf '#!/bin/sh\necho hijacked\n' > "$WORK/unlisted/pkg/bin/svc-node.sh"
chmod +x "$WORK/unlisted/pkg/bin/svc-node.sh"
if run_install "$WORK/unlisted/pkg" "$WORK/prefix-unlisted"; then
  echo "FAIL: install accepted a package with an unlisted file" >&2
  exit 1
fi
grep -q "not listed in MANIFEST.sha256" "$WORK/out.txt" || {
  echo "FAIL: missing unlisted-file message" >&2; cat "$WORK/out.txt" >&2; exit 1; }
[ ! -e "$WORK/prefix-unlisted" ] || {
  echo "FAIL: unlisted package created the prefix" >&2; exit 1; }

# A symlink the manifest does not name is refused, and one it cannot describe
# is refused too: find -type f skips links, so they need their own check.
make_pkg "$WORK/symlink"
ln -s /etc/hostname "$WORK/symlink/pkg/bin/svc-node-link"
if run_install "$WORK/symlink/pkg" "$WORK/prefix-symlink"; then
  echo "FAIL: install accepted a package containing a symlink" >&2
  exit 1
fi
grep -q "not regular files" "$WORK/out.txt" || {
  echo "FAIL: missing non-regular-entry message" >&2; cat "$WORK/out.txt" >&2; exit 1; }
[ ! -e "$WORK/prefix-symlink" ] || {
  echo "FAIL: symlink package created the prefix" >&2; exit 1; }

# A tampered binary is refused.
make_pkg "$WORK/tampered"
printf '#!/bin/sh\necho evil\n' > "$WORK/tampered/pkg/bin/svc-node"
if run_install "$WORK/tampered/pkg" "$WORK/prefix-tampered"; then
  echo "FAIL: install accepted a tampered binary" >&2
  exit 1
fi

# A manifest entry with no file is refused.
make_pkg "$WORK/missing"
rm -f "$WORK/missing/pkg/bin/svc-launcher"
if run_install "$WORK/missing/pkg" "$WORK/prefix-missing"; then
  echo "FAIL: install accepted a package missing a manifest entry" >&2
  exit 1
fi

# An existing binary blocks an upgrade unless --force is given.
if run_install "$WORK/good/pkg" "$WORK/prefix-good"; then
  echo "FAIL: install overwrote an existing binary without --force" >&2
  exit 1
fi
run_install "$WORK/good/pkg" "$WORK/prefix-good" --force
[ -x "$WORK/prefix-good/bin/svc-node" ] || { echo "FAIL: --force upgrade failed" >&2; exit 1; }

echo "ok: installer verifies manifest coverage, checksums and overwrite rules"
