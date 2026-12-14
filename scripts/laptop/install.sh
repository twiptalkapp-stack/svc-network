#!/usr/bin/env bash
# Install the SVC laptop validator package into a user-owned prefix.
# No root, no service manager changes, no keys are created automatically.
set -euo pipefail

SRC="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PREFIX="${SVC_PREFIX:-$HOME/.local}"
FORCE=0
while [ $# -gt 0 ]; do
  case "$1" in
    --prefix) PREFIX="$2"; shift 2 ;;
    --force) FORCE=1; shift ;;
    -h|--help)
      echo "usage: $0 [--prefix DIR] [--force]"
      echo "default prefix: \$HOME/.local (binaries in PREFIX/bin)"
      exit 0 ;;
    *) echo "unknown argument: $1" >&2; exit 2 ;;
  esac
done

BINDIR="$PREFIX/bin"
SHAREDIR="$PREFIX/share/svc"

# A manifest that names files proves those files are intact. It does not prove
# they are the only files, so a binary the manifest omits is refused here too.
verify_manifest() {
  local src="$1" manifest="$1/MANIFEST.sha256"
  [ -f "$manifest" ] || return 0
  ( cd "$src" && tr -d '\r' < MANIFEST.sha256 | sha256sum -c - >/dev/null ) || return 1
  local listed actual unlisted
  listed="$(tr -d '\r' < "$manifest" | awk '{ $1=""; sub(/^[ *]+/, ""); print }' | sed 's|^\./||' | LC_ALL=C sort)"
  actual="$( cd "$src" && find . -type f ! -name MANIFEST.sha256 | sed 's|^\./||' | LC_ALL=C sort)"
  unlisted="$(printf '%s\n%s\n' "$listed" "$actual" | LC_ALL=C sort | uniq -u)"
  if [ -n "$unlisted" ]; then
    echo "package contains files not listed in MANIFEST.sha256: $(echo "$unlisted" | tr '\n' ' ')" >&2
    return 1
  fi
  # find -type f skips a symlink, so an unlisted link would otherwise pass
  # unexamined. A package holds regular files and directories only.
  local special
  special="$( cd "$src" && find . ! -type f ! -type d | sed 's|^\./||' | LC_ALL=C sort)"
  if [ -n "$special" ]; then
    echo "package contains entries that are not regular files: $(echo "$special" | tr '\n' ' ')" >&2
    return 1
  fi
}

if ! verify_manifest "$SRC"; then
  echo "package checksum verification failed" >&2
  exit 1
fi

mkdir -p "$BINDIR" "$SHAREDIR" "$HOME/.svc"
chmod 700 "$HOME/.svc"

for b in svc-node svc-wallet svc-launcher cometbft; do
  if [ -e "$BINDIR/$b" ] && [ "$FORCE" -ne 1 ]; then
    echo "$BINDIR/$b already exists; rerun with --force to upgrade" >&2
    exit 1
  fi
done

install -m 0755 "$SRC/bin/svc-node" "$BINDIR/svc-node"
install -m 0755 "$SRC/bin/svc-wallet" "$BINDIR/svc-wallet"
install -m 0755 "$SRC/bin/svc-launcher" "$BINDIR/svc-launcher"
install -m 0755 "$SRC/bin/cometbft" "$BINDIR/cometbft"
mkdir -p "$SHAREDIR/docs" "$SHAREDIR/config"
cp -a "$SRC/docs/." "$SHAREDIR/docs/"
cp -a "$SRC/config/." "$SHAREDIR/config/"
cp -a "$SRC/SECURITY.md" "$SHAREDIR/SECURITY.md"
cp -a "$SRC/BUILD-INFO.txt" "$SHAREDIR/BUILD-INFO.txt"
cp -a "$SRC/VERSION" "$SHAREDIR/VERSION"
cp -a "$SRC/MANIFEST.sha256" "$SHAREDIR/MANIFEST.sha256"

"$BINDIR/svc-node" version
"$BINDIR/svc-wallet" version
"$BINDIR/svc-launcher" version
"$BINDIR/cometbft" version

cat <<EOF

SVC laptop validator installed.

  binaries: $BINDIR
  docs:     $SHAREDIR/docs
  data:     $HOME/.svc

Add the binary directory to PATH if needed:
  export PATH="$BINDIR:\$PATH"

Next steps:
  1. Read $SHAREDIR/docs/LAPTOP-VALIDATOR.md
  2. Initialise a node with a disposable svc-local-* chain ID.
  3. Exchange only public identities with the other laptops.
  4. Build one genesis, install it everywhere, then start.
  5. Run: svc-node doctor --home <node-home>

This package contains no keys and no official network parameters.
EOF
