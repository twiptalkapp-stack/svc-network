#!/usr/bin/env bash
# Live single-node smoke test for scripts/ops/svc-monitor.py.
#
# Starts one real svc-node + CometBFT, waits for blocks, runs the monitor
# against the real RPC endpoint, and asserts exit code 0 and healthy evidence.
# Disposable local test only. No public network or economic parameter.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BIN_DIR="${SVC_OPS_BIN:-}"
WORK="$(mktemp -d /tmp/svc-ops-live-XXXXXX)"
PID=""

log() { echo "[ops-live] $*"; }
cleanup() {
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    kill -TERM "$PID" 2>/dev/null || true
    for _ in $(seq 1 20); do kill -0 "$PID" 2>/dev/null || break; sleep 1; done
    kill -0 "$PID" 2>/dev/null && kill -KILL "$PID" 2>/dev/null || true
  fi
  if [ "${SVC_OPS_KEEP:-0}" != "1" ]; then rm -rf "$WORK"; else log "kept $WORK"; fi
}
trap cleanup EXIT

if [ -z "$BIN_DIR" ]; then
  BIN_DIR="$WORK/bin"
  mkdir -p "$BIN_DIR"
  ( cd "$ROOT/node"
    go build -trimpath -buildvcs=false -o "$BIN_DIR/svc-node" ./cmd/svc-node
    go build -trimpath -buildvcs=false -o "$BIN_DIR/svc-wallet" ./cmd/svc-wallet
    GOBIN="$BIN_DIR" go install github.com/cometbft/cometbft/cmd/cometbft@v0.38.27
  )
fi
export PATH="$BIN_DIR:$PATH"
for b in svc-node svc-wallet cometbft; do
  command -v "$b" >/dev/null 2>&1 || { echo "missing $b in $BIN_DIR" >&2; exit 1; }
done

CHAIN="svc-local-ops-live-$(date +%s)-1"
export SVC_WALLET_PASSPHRASE='ops-live-passphrase'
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
svc-node init --home "$HOME_DIR" --moniker ops-live \
  --chain-id "$CHAIN" --network-id "$CHAIN" \
  --rpc-host 127.0.0.1 --p2p-host 127.0.0.1 \
  --rpc-port "$RPC" --p2p-port "$P2P" --abci-port "$ABCI" >/dev/null
svc-node identity --home "$HOME_DIR" > "$WORK/identity.json"
PUB="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["validator_pubkey"])' "$WORK/identity.json")"

svc-node genesis build --chain-id "$CHAIN" --network-id "$CHAIN" \
  --out "$WORK/genesis.json" \
  --treasury-address "$(addr treasury)" --founder-address "$(addr founder)" \
  --founders-address "$(addr founders)" --participation-address "$(addr participation)" \
  --validator "ops-live:${PUB}:10" >/dev/null
svc-node genesis verify --file "$WORK/genesis.json" >/dev/null
cp "$WORK/genesis.json" "$HOME_DIR/config/genesis.json"
chmod 600 "$HOME_DIR/config/genesis.json"

svc-node start --home "$HOME_DIR" >"$WORK/node.log" 2>&1 &
PID=$!
log "node pid $PID, rpc 127.0.0.1:$RPC"

for _ in $(seq 1 90); do
  h="$(svc-node status --rpc "tcp://127.0.0.1:$RPC" 2>/dev/null | python3 -c 'import json,sys;print(json.load(sys.stdin)["sync_info"]["latest_block_height"])' 2>/dev/null || echo 0)"
  if [ "${h:-0}" -ge 3 ] 2>/dev/null; then log "height $h"; break; fi
  sleep 1
done
[ "${h:-0}" -ge 3 ] 2>/dev/null || { echo "node did not reach height 3" >&2; tail -50 "$WORK/node.log" >&2; exit 1; }

EVIDENCE="$WORK/monitor-evidence.json"
MON_LOG="$WORK/monitor.log"
set +e
python3 "$ROOT/scripts/ops/svc-monitor.py" \
  --node "n1=http://127.0.0.1:$RPC" \
  --chain-id "$CHAIN" \
  --min-peers 0 --min-height 2 --height-tolerance 5 \
  --cycles 3 --interval 2.0 \
  --metrics-file "$WORK/svc.prom" \
  --evidence "$EVIDENCE" >"$MON_LOG" 2>&1
rc=$?
set -e
if [ "$rc" -ne 0 ]; then
  echo "monitor exited $rc; output:" >&2
  cat "$MON_LOG" >&2
fi

python3 - "$EVIDENCE" "$rc" <<'PY'
import json, sys
path, rc = sys.argv[1], int(sys.argv[2])
ev = json.load(open(path))
last = ev["cycles"][-1]
assert rc == 0, f"monitor exit {rc}"
assert last["status"] == "ok", last
assert last["nodes"]["n1"]["reachable"] is True
assert last["nodes"]["n1"]["height"] >= 2
print("OPS-LIVE MONITOR SMOKE PASSED: reachable, height", last["nodes"]["n1"]["height"],
      "peers", last["nodes"]["n1"]["peers"])
PY

if [ "${SVC_OPS_KEEP:-0}" = "1" ]; then
  cp "$EVIDENCE" "$WORK/kept-monitor-evidence.json"
fi
log "done"
