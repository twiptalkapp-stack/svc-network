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

# A reproducible artifact is only usable if a stranger can tie it to a commit.
# The record is derived from the package itself, then checked back against it.
if [ -n "${GITHUB_RUN_ID:-}" ]; then
  python3 "$ROOT/scripts/release/release_record.py" make \
    --package-dir "$A" \
    --commit "$GITHUB_SHA" \
    --workflow-run "https://github.com/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID" \
    --out "$A/release-record.json"
  python3 "$ROOT/scripts/release/release_record.py" check \
    "$A/release-record.json" --package-dir "$A"
else
  echo "skip: release record needs GITHUB_RUN_ID, GITHUB_SHA and GITHUB_REPOSITORY"
fi
