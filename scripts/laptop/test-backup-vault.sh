#!/usr/bin/env bash
# Default backup must exclude plaintext and encrypted validator keys.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BOOTSTRAP="$ROOT/scripts/laptop/bootstrap.sh"
export SVC_NODE=true
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
HOME_DIR="$WORK/home"
mkdir -p "$HOME_DIR/config" "$HOME_DIR/data"
printf 'plaintext\n' > "$HOME_DIR/config/priv_validator_key.json"
printf 'vault\n' > "$HOME_DIR/config/priv_validator_key.json.enc"
printf 'node\n' > "$HOME_DIR/config/node_key.json"
printf 'state\n' > "$HOME_DIR/data/priv_validator_state.json"

"$BOOTSTRAP" backup --home "$HOME_DIR" --out "$WORK/default.tar.gz" >/dev/null
if tar -tzf "$WORK/default.tar.gz" | grep -qE 'priv_validator_key|node_key|priv_validator_state'; then
  echo "FAIL: default backup included secret files" >&2
  exit 1
fi

"$BOOTSTRAP" backup --home "$HOME_DIR" --out "$WORK/full.tar.gz" --include-secrets >/dev/null
for f in config/priv_validator_key.json config/priv_validator_key.json.enc config/node_key.json; do
  tar -tzf "$WORK/full.tar.gz" | grep -q "./$f" || { echo "FAIL: --include-secrets omitted $f" >&2; exit 1; }
done

"$BOOTSTRAP" restore --home "$WORK/restored" --archive "$WORK/full.tar.gz" >/dev/null
[ -f "$WORK/restored/config/priv_validator_key.json.enc" ] || { echo "FAIL: restore lost vault" >&2; exit 1; }
echo "ok: default backup excludes keys and vault; --include-secrets and restore preserve them"
