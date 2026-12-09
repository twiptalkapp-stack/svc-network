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

python3 - "$WORK/traversal.tar.gz" <<'PY'
import io, sys, tarfile
with tarfile.open(sys.argv[1], "w:gz") as tf:
    data = b"escape"
    info = tarfile.TarInfo("../escaped")
    info.size = len(data)
    tf.addfile(info, io.BytesIO(data))
PY
if "$BOOTSTRAP" restore --home "$WORK/restored-traversal" --archive "$WORK/traversal.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: path-traversal archive accepted" >&2
  exit 1
fi
[ ! -e "$WORK/escaped" ] || { echo "FAIL: traversal wrote outside the restore home" >&2; exit 1; }

python3 - "$WORK/symlink.tar.gz" <<'PY'
import sys, tarfile
with tarfile.open(sys.argv[1], "w:gz") as tf:
    info = tarfile.TarInfo("config/evil-link")
    info.type = tarfile.SYMTYPE
    info.linkname = "/etc/passwd"
    tf.addfile(info)
PY
if "$BOOTSTRAP" restore --home "$WORK/restored-symlink" --archive "$WORK/symlink.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: symlink archive accepted" >&2
  exit 1
fi

"$BOOTSTRAP" restore --home "$WORK/restored" --archive "$WORK/full.tar.gz" >/dev/null
[ -f "$WORK/restored/config/priv_validator_key.json.enc" ] || { echo "FAIL: restore lost vault" >&2; exit 1; }
python3 - "$WORK/restored" <<'PY'
import os, stat, sys
root = sys.argv[1]
checks = {
    ".": 0o700,
    "config": 0o700,
    "config/priv_validator_key.json": 0o600,
    "config/priv_validator_key.json.enc": 0o600,
    "config/node_key.json": 0o600,
    "data/priv_validator_state.json": 0o600,
}
for rel, want in checks.items():
    path = os.path.join(root, rel)
    got = stat.S_IMODE(os.stat(path).st_mode)
    if got != want:
        raise SystemExit(f"FAIL: {rel} mode {got:04o}, want {want:04o}")
PY
echo "ok: default backup excludes keys and vault; --include-secrets and restore preserve them; unsafe archives rejected; restore permissions tightened"
