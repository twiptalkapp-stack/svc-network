#!/usr/bin/env bash
# Key-custody and recovery drill for a disposable local SVC node.
# Verifies encrypted-at-rest vault creation, custody status, start guard,
# decrypt hash equality, and restart after restore. No public network.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BIN_DIR="${SVC_OPS_BIN:-}"
WORK="$(mktemp -d /tmp/svc-custody-drill-XXXXXX)"
PID=""
KEEP="${SVC_CUSTODY_KEEP:-0}"
log() { echo "[custody-drill] $*"; }
cleanup() {
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    kill -TERM "$PID" 2>/dev/null || true
    for _ in $(seq 1 20); do kill -0 "$PID" 2>/dev/null || break; sleep 1; done
    kill -0 "$PID" 2>/dev/null && kill -KILL "$PID" 2>/dev/null || true
  fi
  if [ "$KEEP" != "1" ]; then rm -rf "$WORK"; else log "kept $WORK"; fi
}
trap cleanup EXIT

if [ -z "$BIN_DIR" ]; then
  BIN_DIR="$WORK/bin"; mkdir -p "$BIN_DIR"
  ( cd "$ROOT/node"
    go build -trimpath -buildvcs=false -o "$BIN_DIR/svc-node" ./cmd/svc-node
    go build -trimpath -buildvcs=false -o "$BIN_DIR/svc-wallet" ./cmd/svc-wallet
    GOBIN="$BIN_DIR" go install github.com/cometbft/cometbft/cmd/cometbft@v0.38.27
  )
fi
export PATH="$BIN_DIR:$PATH"
for b in svc-node svc-wallet cometbft; do command -v "$b" >/dev/null || { echo "missing $b" >&2; exit 1; }; done

CHAIN="svc-local-custody-drill-$(date +%s)-1"
export SVC_WALLET_PASSPHRASE='custody-drill-wallet-passphrase'
export SVC_VALIDATOR_KEY_PASSPHRASE='custody-drill-validator-passphrase'
mkdir -p "$WORK/wallets"
addr() { svc-wallet inspect --key "$WORK/wallets/$1.json" | python3 -c 'import json,sys;print(json.load(sys.stdin)["address"])'; }
for name in treasury founder founders participation; do
  svc-wallet create --out "$WORK/wallets/$name.json" --network testnet --chain-id "$CHAIN" >/dev/null
done

read -r RPC P2P ABCI < <(python3 - <<'PY'
import socket
ports=[]
for _ in range(3):
    s=socket.socket(); s.bind(("127.0.0.1",0)); ports.append(s.getsockname()[1]); s.close()
print(*ports)
PY
)
HOME_DIR="$WORK/node"
svc-node init --home "$HOME_DIR" --moniker custody-drill \
  --chain-id "$CHAIN" --network-id "$CHAIN" \
  --rpc-host 127.0.0.1 --p2p-host 127.0.0.1 \
  --rpc-port "$RPC" --p2p-port "$P2P" --abci-port "$ABCI" >/dev/null
PUB="$(svc-node identity --home "$HOME_DIR" | python3 -c 'import json,sys;print(json.load(sys.stdin)["validator_pubkey"])')"
svc-node genesis build --chain-id "$CHAIN" --network-id "$CHAIN" --out "$WORK/genesis.json" \
  --treasury-address "$(addr treasury)" --founder-address "$(addr founder)" \
  --founders-address "$(addr founders)" --participation-address "$(addr participation)" \
  --validator "custody-drill:${PUB}:10" >/dev/null
svc-node genesis verify --file "$WORK/genesis.json" >/dev/null
cp "$WORK/genesis.json" "$HOME_DIR/config/genesis.json"
chmod 600 "$HOME_DIR/config/genesis.json"

HEIGHT=""
start_node() {
  svc-node start --home "$HOME_DIR" >"$WORK/node.log" 2>&1 &
  PID=$!
  for _ in $(seq 1 90); do
    h="$(svc-node status --rpc "tcp://127.0.0.1:$RPC" 2>/dev/null | python3 -c 'import json,sys;print(json.load(sys.stdin)["sync_info"]["latest_block_height"])' 2>/dev/null || echo 0)"
    if [ "${h:-0}" -ge 2 ] 2>/dev/null; then HEIGHT="$h"; return 0; fi
    kill -0 "$PID" 2>/dev/null || { echo "node exited" >&2; tail -50 "$WORK/node.log" >&2; return 1; }
    sleep 1
  done
  return 1
}
stop_node() {
  [ -n "$PID" ] || return 0
  kill -TERM "$PID" 2>/dev/null || true
  for _ in $(seq 1 20); do kill -0 "$PID" 2>/dev/null || break; sleep 1; done
  kill -0 "$PID" 2>/dev/null && kill -KILL "$PID" 2>/dev/null || true
  wait "$PID" 2>/dev/null || true
  PID=""
}

start_node || { echo "initial node did not reach height 2" >&2; exit 1; }
H1="$HEIGHT"
log "initial height $H1"
stop_node

KEY="$HOME_DIR/config/priv_validator_key.json"
VAULT="$HOME_DIR/config/priv_validator_key.json.enc"
BEFORE="$(sha256sum "$KEY" | awk '{print $1}')"
svc-node validator-key encrypt --home "$HOME_DIR" --remove-plaintext >/dev/null
[ ! -e "$KEY" ] || { echo "plaintext key still exists" >&2; exit 1; }

STATUS="$(svc-node validator-key status --home "$HOME_DIR")"
python3 - "$STATUS" <<'PY'
import json,sys
d=json.loads(sys.argv[1])
assert d["ok"] is True, d
assert d["key_at_rest"]=="encrypted-vault", d
assert d["key_at_rest"]=="encrypted-vault"
PY
log "encrypted vault status ok"

set +e
GUARD="$(svc-node start --home "$HOME_DIR" 2>&1)"
GRC=$?
set -e
[ "$GRC" -ne 0 ] || { echo "start guard did not block vault-only start" >&2; exit 1; }
printf '%s' "$GUARD" | grep -q "encrypted at rest" || { echo "guard message missing: $GUARD" >&2; exit 1; }
log "start guard blocked vault-only start"

RESTORED="$WORK/restored-priv-validator-key.json"
svc-node validator-key decrypt --in "$VAULT" --out "$RESTORED" >/dev/null
AFTER="$(sha256sum "$RESTORED" | awk '{print $1}')"
[ "$BEFORE" = "$AFTER" ] || { echo "decrypted key hash mismatch" >&2; exit 1; }
cp "$RESTORED" "$KEY"
chmod 600 "$KEY"
log "decrypt hash matches; plaintext restored"

start_node || { echo "restored node did not reach height 2" >&2; exit 1; }
H2="$HEIGHT"
log "restored height $H2"
stop_node

python3 - "$WORK" "$CHAIN" "$H1" "$H2" "$BEFORE" "$AFTER" <<'PY'
import json,sys,os,datetime
w,chain,h1,h2,before,after=sys.argv[1:]
d={
 "status":"ok",
 "scope":"single-host disposable local chain",
 "chain_id":chain,
 "initial_height":int(h1),
 "restored_height":int(h2),
 "key_at_rest_initial":"plaintext-json",
 "key_at_rest_encrypted":"encrypted-vault",
 "start_guard_blocked":True,
 "decrypt_hash_matches":before==after,
 "key_sha256_before":before,
 "key_sha256_after":after,
 "generated_at":datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
}
json.dump(d, open(os.path.join(w,"custody-drill.json"),"w"), indent=2, sort_keys=True)
open(os.path.join(w,"custody-drill.json"),"a").write("\n")
print(json.dumps(d, indent=2, sort_keys=True))
PY
log "done"