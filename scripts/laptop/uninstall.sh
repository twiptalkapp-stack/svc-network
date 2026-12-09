#!/usr/bin/env bash
# Remove SVC laptop validator binaries. Node data and keys are preserved by
# default; --purge renames the data directory to a timestamped backup.
set -euo pipefail

PREFIX="${SVC_PREFIX:-$HOME/.local}"
PURGE=0
while [ $# -gt 0 ]; do
  case "$1" in
    --prefix) PREFIX="$2"; shift 2 ;;
    --purge) PURGE=1; shift ;;
    -h|--help)
      echo "usage: $0 [--prefix DIR] [--purge]"
      exit 0 ;;
    *) echo "unknown argument: $1" >&2; exit 2 ;;
  esac
done

BINDIR="$PREFIX/bin"
SHAREDIR="$PREFIX/share/svc"
for b in svc-node svc-wallet cometbft; do
  rm -f "$BINDIR/$b"
done
rm -rf "$SHAREDIR"

if [ "$PURGE" -eq 1 ] && [ -d "$HOME/.svc" ]; then
  backup="$HOME/.svc.removed.$(date +%s)"
  mv "$HOME/.svc" "$backup"
  echo "node data and keys moved to $backup (not deleted)"
else
  echo "node data and keys left in $HOME/.svc"
fi
