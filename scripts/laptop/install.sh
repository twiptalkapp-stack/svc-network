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

CHECK="$SRC/scripts/check_bundle.py"
command -v python3 >/dev/null 2>&1 || {
  echo "python3 is required to verify the package (bootstrap.sh needs it too)" >&2
  exit 1
}
[ -f "$CHECK" ] || { echo "package is missing scripts/check_bundle.py" >&2; exit 1; }

# The bundle is checked by the module the Linux verifier and the Windows
# verifier also use, so an installer cannot accept what they refuse: manifest
# coverage, one version, and every binary bound to the SBOM.
if ! python3 "$CHECK" "$SRC" "$(basename "$SRC")"; then
  echo "package verification failed; refusing to install" >&2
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
cp -a "$SRC/sbom.json" "$SHAREDIR/sbom.json"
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
