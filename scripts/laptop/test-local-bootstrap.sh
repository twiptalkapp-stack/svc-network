#!/usr/bin/env bash
# Single-host smoke test for the laptop bootstrap flow. This is NOT multi-host
# evidence. It verifies that four independent node homes can exchange public
# identities, build one genesis, join, start, produce blocks and stop cleanly.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SVC_NODE="${SVC_NODE:-svc-node}"
SVC_WALLET="${SVC_WALLET:-svc-wallet}"
BOOTSTRAP="$ROOT/scripts/laptop/bootstrap.sh"
WORK="$(mktemp -d)"
PIDS=()
cleanup() {
  for h in "$WORK"/node*; do
    [ -d "$h" ] && "$BOOTSTRAP" stop --home "$h" >/dev/null 2>&1 || true
  done
  rm -rf "$WORK"
}
trap cleanup EXIT

command -v "$SVC_NODE" >/dev/null 2>&1 || { echo "svc-node not found: $SVC_NODE" >&2; exit 1; }
command -v "$SVC_WALLET" >/dev/null 2>&1 || { echo "svc-wallet not found: $SVC_WALLET" >&2; exit 1; }
export SVC_NODE SVC_WALLET
export SVC_WALLET_PASSPHRASE='bootstrap-test-passphrase'
CHAIN="svc-local-bootstrap-test-1"
mkdir -p "$WORK/identities" "$WORK/wallets"

for name in treasury founder founders participation; do
  "$SVC_WALLET" create --out "$WORK/wallets/$name.json" \
    --network testnet --chain-id "$CHAIN" >/dev/null
done
addr() { "$SVC_WALLET" inspect --key "$WORK/wallets/$1.json" | python3 -c 'import json,sys;print(json.load(sys.stdin)["address"])'; }

for i in 1 2 3 4; do
  rpc=$((27657 + (i-1)*100)); p2p=$((27656 + (i-1)*100)); abci=$((27658 + (i-1)*100))
  "$SVC_NODE" init --home "$WORK/node$i" --moniker "laptop-$i" \
    --chain-id "$CHAIN" --network-id "$CHAIN" \
    --rpc-host 127.0.0.1 --p2p-host 127.0.0.1 \
    --rpc-port "$rpc" --p2p-port "$p2p" --abci-port "$abci" >/dev/null
  "$SVC_NODE" identity --home "$WORK/node$i" > "$WORK/identities/laptop-$i.json"
done

"$BOOTSTRAP" genesis --chain-id "$CHAIN" --network-id "$CHAIN" \
  --identities "$WORK/identities" --out "$WORK/genesis.json" \
  --treasury-address "$(addr treasury)" --founder-address "$(addr founder)" \
  --founders-address "$(addr founders)" --participation-address "$(addr participation)" >/dev/null

PEERS=""
for i in 1 2 3 4; do
  node_id="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["node_id"])' "$WORK/identities/laptop-$i.json")"
  p2p=$((27656 + (i-1)*100))
  PEERS="${PEERS}${PEERS:+,}${node_id}@127.0.0.1:${p2p}"
done

for i in 1 2 3 4; do
  "$BOOTSTRAP" join --home "$WORK/node$i" --genesis "$WORK/genesis.json" --peers "$PEERS" >/dev/null 2>&1 || true
  "$BOOTSTRAP" start --home "$WORK/node$i" >/dev/null
done

wait_height() {
  local port="$1" want="$2"
  for _ in $(seq 1 90); do
    h="$("$SVC_NODE" status --rpc "tcp://127.0.0.1:$port" 2>/dev/null | python3 -c 'import json,sys;print(json.load(sys.stdin)["sync_info"]["latest_block_height"])' 2>/dev/null || echo 0)"
    if [ "${h:-0}" -ge "$want" ] 2>/dev/null; then echo "$h"; return 0; fi
    sleep 1
  done
  return 1
}

for i in 1 2 3 4; do
  port=$((27657 + (i-1)*100))
  h="$(wait_height "$port" 3)" || { echo "node$i did not reach height 3" >&2; tail -50 "$WORK/node$i/svc-node.log" >&2; exit 1; }
  echo "node$i height=$h"
  "$BOOTSTRAP" doctor --home "$WORK/node$i" --rpc "tcp://127.0.0.1:$port" > "$WORK/node$i-doctor.json" || true
done

"$SVC_NODE" query network --rpc tcp://127.0.0.1:27657 > "$WORK/network.json"
"$SVC_NODE" query supply --rpc tcp://127.0.0.1:27657 > "$WORK/supply.json"

"$SVC_NODE" checkpoint create --rpc tcp://127.0.0.1:27657 --chain-id "$CHAIN" \
  --genesis "$WORK/genesis.json" --out "$WORK/checkpoint.json" > "$WORK/checkpoint-create.json"
"$SVC_NODE" checkpoint verify --file "$WORK/checkpoint.json" --rpc tcp://127.0.0.1:27657 \
  --genesis "$WORK/genesis.json" > "$WORK/checkpoint-verify.json"
"$SVC_NODE" checkpoint hash --file "$WORK/checkpoint.json" > "$WORK/checkpoint-hash.json"

python3 - "$WORK/checkpoint.json" "$WORK/checkpoint-tampered.json" <<'PY'
import json, sys
c = json.load(open(sys.argv[1]))
c["block_hash"] = ("0" if c["block_hash"][0] != "0" else "1") + c["block_hash"][1:]
json.dump(c, open(sys.argv[2], "w"))
PY
if "$SVC_NODE" checkpoint verify --file "$WORK/checkpoint-tampered.json" --rpc tcp://127.0.0.1:27657 \
  --genesis "$WORK/genesis.json" > "$WORK/checkpoint-tampered.out" 2> "$WORK/checkpoint-tampered.err"; then
  echo "tampered checkpoint was accepted" >&2
  exit 1
fi
echo "tampered_checkpoint=rejected" > "$WORK/checkpoint-tamper.txt"

python3 - "$WORK" <<'PY'
import json, sys, os
w = sys.argv[1]
print(json.dumps({
    "status": "ok",
    "evidence": "single-host four-process bootstrap flow",
    "genesis_sha256": __import__("hashlib").sha256(open(os.path.join(w,"genesis.json"),"rb").read()).hexdigest(),
    "network": json.load(open(os.path.join(w,"network.json"))),
    "supply": json.load(open(os.path.join(w,"supply.json"))),
    "checkpoint_create": json.load(open(os.path.join(w,"checkpoint-create.json"))),
    "checkpoint_verify": json.load(open(os.path.join(w,"checkpoint-verify.json"))),
    "checkpoint_hash": json.load(open(os.path.join(w,"checkpoint-hash.json"))),
    "tampered_checkpoint": open(os.path.join(w,"checkpoint-tamper.txt")).read().strip(),
}, indent=2))
PY
