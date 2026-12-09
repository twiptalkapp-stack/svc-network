#!/usr/bin/env bash
# Multi-node incident drill for a disposable local SVC testnet.
# Starts four validators, verifies healthy monitoring, stops one validator,
# verifies the remaining three keep finalizing, restarts it, verifies catch-up,
# and runs a checkpoint verify. Single-host only; not multi-host evidence.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BIN_DIR="${SVC_OPS_BIN:-}"
WORK="$(mktemp -d /tmp/svc-incident-drill-XXXXXX)"
KEEP="${SVC_INCIDENT_KEEP:-0}"
BOOTSTRAP="$ROOT/scripts/laptop/bootstrap.sh"
log() { echo "[incident-drill] $*"; }
cleanup() {
  for h in "$WORK"/node*; do
    [ -d "$h" ] && "$BOOTSTRAP" stop --home "$h" --force >/dev/null 2>&1 || true
  done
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
export SVC_NODE="$BIN_DIR/svc-node" SVC_WALLET="$BIN_DIR/svc-wallet"
for b in svc-node svc-wallet cometbft; do command -v "$b" >/dev/null || { echo "missing $b" >&2; exit 1; }; done

CHAIN="svc-local-incident-$(date +%s)-1"
export SVC_WALLET_PASSPHRASE='incident-drill-passphrase'
BASE="${SVC_INCIDENT_PORT_BASE:-29600}"
mkdir -p "$WORK/identities" "$WORK/wallets"
addr() { svc-wallet inspect --key "$WORK/wallets/$1.json" | python3 -c 'import json,sys;print(json.load(sys.stdin)["address"])'; }
for name in treasury founder founders participation; do
  svc-wallet create --out "$WORK/wallets/$name.json" --network testnet --chain-id "$CHAIN" >/dev/null
done

for i in 1 2 3 4; do
  rpc=$((BASE + i*100 + 57)); p2p=$((BASE + i*100 + 56)); abci=$((BASE + i*100 + 58))
  svc-node init --home "$WORK/node$i" --moniker "incident-$i" \
    --chain-id "$CHAIN" --network-id "$CHAIN" \
    --rpc-host 127.0.0.1 --p2p-host 127.0.0.1 \
    --rpc-port "$rpc" --p2p-port "$p2p" --abci-port "$abci" >/dev/null
  svc-node identity --home "$WORK/node$i" > "$WORK/identities/incident-$i.json"
done

"$BOOTSTRAP" genesis --chain-id "$CHAIN" --network-id "$CHAIN" \
  --identities "$WORK/identities" --out "$WORK/genesis.json" \
  --treasury-address "$(addr treasury)" --founder-address "$(addr founder)" \
  --founders-address "$(addr founders)" --participation-address "$(addr participation)" >/dev/null
PEERS=""
for i in 1 2 3 4; do
  id="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["node_id"])' "$WORK/identities/incident-$i.json")"
  p2p=$((BASE + i*100 + 56))
  PEERS="${PEERS}${PEERS:+,}${id}@127.0.0.1:${p2p}"
done
for i in 1 2 3 4; do
  "$BOOTSTRAP" join --home "$WORK/node$i" --genesis "$WORK/genesis.json" --peers "$PEERS" >/dev/null 2>&1 || true
  "$BOOTSTRAP" start --home "$WORK/node$i" >/dev/null
done

rpc_port() { echo $((BASE + $1*100 + 57)); }
wait_height() {
  local port="$1" want="$2" tries="${3:-90}"
  for _ in $(seq 1 "$tries"); do
    h="$(svc-node status --rpc "tcp://127.0.0.1:$port" 2>/dev/null | python3 -c 'import json,sys;print(json.load(sys.stdin)["sync_info"]["latest_block_height"])' 2>/dev/null || echo 0)"
    if [ "${h:-0}" -ge "$want" ] 2>/dev/null; then echo "$h"; return 0; fi
    sleep 1
  done
  return 1
}
height() { svc-node status --rpc "tcp://127.0.0.1:$(rpc_port "$1")" | python3 -c 'import json,sys;print(json.load(sys.stdin)["sync_info"]["latest_block_height"])'; }

for i in 1 2 3 4; do wait_height "$(rpc_port "$i")" 3 >/dev/null || { echo "node$i did not reach 3" >&2; exit 1; }; done
log "all four reached height 3"

monitor() {
  python3 "$ROOT/scripts/ops/svc-monitor.py" \
    --node "n1=http://127.0.0.1:$(rpc_port 1)" \
    --node "n2=http://127.0.0.1:$(rpc_port 2)" \
    --node "n3=http://127.0.0.1:$(rpc_port 3)" \
    --node "n4=http://127.0.0.1:$(rpc_port 4)" \
    --chain-id "$CHAIN" --min-peers 1 --min-height 3 --height-tolerance 50 \
    --cycles 1 --evidence "$1"
}
monitor "$WORK/monitor-healthy.json" >/dev/null || { echo "healthy monitor failed" >&2; exit 1; }
log "healthy monitor pass"

"$BOOTSTRAP" stop --home "$WORK/node4" --force >/dev/null
log "node4 stopped"
sleep 10
H1="$(height 1)"; H2="$(height 2)"; H3="$(height 3)"
log "heights with node4 down: $H1 $H2 $H3"
[ "$H1" -ge 5 ] && [ "$H2" -ge 5 ] && [ "$H3" -ge 5 ] || { echo "majority did not advance" >&2; exit 1; }

set +e
monitor "$WORK/monitor-degraded.json" >/dev/null
MRC=$?
set -e
[ "$MRC" -ne 0 ] || { echo "degraded monitor unexpectedly healthy" >&2; exit 1; }
python3 - "$WORK/monitor-degraded.json" <<'PY'
import json,sys
d=json.load(open(sys.argv[1])); last=d["cycles"][-1]
alerts=last.get("alerts",[])
assert any(a.get("node")=="n4" and a.get("rule")=="reachable" for a in alerts), alerts
print("degraded monitor alert present:", [a["rule"] for a in alerts])
PY
log "degraded monitor correctly alerted"

"$BOOTSTRAP" start --home "$WORK/node4" >/dev/null
wait_height "$(rpc_port 4)" $((H1 + 2)) 180 >/dev/null || { echo "node4 did not catch up" >&2; exit 1; }
monitor "$WORK/monitor-recovered.json" >/dev/null || { echo "recovered monitor failed" >&2; exit 1; }
H4="$(height 4)"
log "node4 recovered to $H4"

svc-node checkpoint create --rpc "tcp://127.0.0.1:$(rpc_port 1)" --chain-id "$CHAIN" \
  --genesis "$WORK/genesis.json" --out "$WORK/checkpoint.json" >/dev/null
svc-node checkpoint verify --file "$WORK/checkpoint.json" --rpc "tcp://127.0.0.1:$(rpc_port 1)" \
  --genesis "$WORK/genesis.json" >/dev/null
log "checkpoint verify pass"

python3 - "$WORK" "$CHAIN" "$H1" "$H2" "$H3" "$H4" "$MRC" <<'PY'
import json,sys,os,datetime
w,chain,h1,h2,h3,h4,mrc=sys.argv[1:]
d={
 "status":"ok",
 "scope":"single-host disposable local chain",
 "chain_id":chain,
 "healthy_monitor_exit":0,
 "degraded_monitor_exit":int(mrc),
 "heights_with_validator4_down":{"n1":int(h1),"n2":int(h2),"n3":int(h3)},
 "validator4_recovered_height":int(h4),
 "checkpoint_verified":True,
 "generated_at":datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
}
json.dump(d, open(os.path.join(w,"incident-drill.json"),"w"), indent=2, sort_keys=True)
open(os.path.join(w,"incident-drill.json"),"a").write("\n")
print(json.dumps(d, indent=2, sort_keys=True))
PY
log "done"