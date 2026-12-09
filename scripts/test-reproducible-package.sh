#!/usr/bin/env bash
# Build the laptop package twice and require byte-identical output.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="${1:-linux/amd64}"
A="$(mktemp -d)"
B="$(mktemp -d)"
trap 'rm -rf "$A" "$B"' EXIT

export SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-0}"

"$ROOT/scripts/package-laptop.sh" --out "$A" --version 0.1.0 --targets "$TARGET" >/dev/null
"$ROOT/scripts/package-laptop.sh" --out "$B" --version 0.1.0 --targets "$TARGET" >/dev/null

for f in "$A"/*; do
  name="$(basename "$f")"
  if ! cmp -s "$f" "$B/$name"; then
    echo "FAIL: $name is not byte-identical across two builds" >&2
    exit 1
  fi
done

echo "ok: $TARGET package is byte-identical across two builds"
