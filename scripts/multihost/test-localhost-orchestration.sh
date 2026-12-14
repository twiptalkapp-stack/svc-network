#!/usr/bin/env bash
# ORCHESTRATION-ONLY rehearsal of the SSH multi-host harness on one machine.
#
# This starts a throwaway user-level sshd on 127.0.0.1, points four inventory
# "hosts" at it, and drives the full lifecycle: preflight, init, identity
# exchange, genesis, distribution, start, health and stop/restart/rejoin.
#
# It is NOT multi-host evidence. All four "hosts" share one kernel and one
# machine identity. The harness detects that and marks the evidence
# orchestration_only=true, multi_host=false. Never quote this run as a
# physical multi-host validation.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
HARNESS="$ROOT/scripts/multihost/svc_multihost.py"
WORK="${SVC_ORCH_WORK:-$(mktemp -d /tmp/svc-orch-XXXXXX)}"
BIN_DIR="${SVC_ORCH_BIN:-}"
SSHD_PID=""

log() { echo "[orchestration-only] $*"; }

cleanup() {
  if [ -n "$SSHD_PID" ] && kill -0 "$SSHD_PID" 2>/dev/null; then
    kill "$SSHD_PID" 2>/dev/null || true
    wait "$SSHD_PID" 2>/dev/null || true
  fi
  if [ "${SVC_ORCH_KEEP:-0}" != "1" ]; then
    rm -rf "$WORK"
  else
    log "kept workdir $WORK"
  fi
}
trap cleanup EXIT

for tool in ssh sshd ssh-keygen python3; do
  command -v "$tool" >/dev/null 2>&1 || { echo "missing tool: $tool" >&2; exit 1; }
done

# ---- build or reuse operator binaries ---------------------------------------
if [ -z "$BIN_DIR" ]; then
  BIN_DIR="$WORK/bin"
  mkdir -p "$BIN_DIR"
  log "building operator binaries into $BIN_DIR"
  ( cd "$ROOT/node"
    go build -trimpath -buildvcs=false -o "$BIN_DIR/svc-node" ./cmd/svc-node
    go build -trimpath -buildvcs=false -o "$BIN_DIR/svc-wallet" ./cmd/svc-wallet
    GOBIN="$BIN_DIR" go install github.com/cometbft/cometbft/cmd/cometbft@v0.38.27
  )
fi
for b in svc-node svc-wallet cometbft; do
  [ -x "$BIN_DIR/$b" ] || { echo "missing binary: $BIN_DIR/$b" >&2; exit 1; }
done

# ---- throwaway sshd ---------------------------------------------------------
SSH_DIR="$WORK/ssh"
mkdir -p "$SSH_DIR"
ssh-keygen -q -t ed25519 -N '' -f "$SSH_DIR/client_key" -C svc-orch-client
ssh-keygen -q -t ed25519 -N '' -f "$SSH_DIR/host_key" -C svc-orch-host
cp "$SSH_DIR/client_key.pub" "$SSH_DIR/authorized_keys"
chmod 600 "$SSH_DIR/authorized_keys" "$SSH_DIR/client_key"

SSH_PORT="$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')"
cat > "$SSH_DIR/sshd_config" <<EOF
Port $SSH_PORT
ListenAddress 127.0.0.1
HostKey $SSH_DIR/host_key
PidFile $SSH_DIR/sshd.pid
AuthorizedKeysFile $SSH_DIR/authorized_keys
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
UsePAM no
StrictModes no
PermitRootLogin no
LogLevel ERROR
EOF

log "starting throwaway sshd on 127.0.0.1:$SSH_PORT"
# -D keeps sshd in the foreground so $! is the sshd process, not a daemon parent.
/usr/sbin/sshd -D -f "$SSH_DIR/sshd_config" -E "$SSH_DIR/sshd.log" &
SSHD_PID=$!
for _ in $(seq 1 50); do
  if python3 -c "import socket,sys;s=socket.socket();s.settimeout(0.3);sys.exit(0 if s.connect_ex(('127.0.0.1',$SSH_PORT))==0 else 1)"; then
    break
  fi
  sleep 0.2
done
if ! kill -0 "$SSHD_PID" 2>/dev/null; then
  echo "sshd failed to start; log:" >&2; cat "$SSH_DIR/sshd.log" >&2; exit 1
fi
: > "$SSH_DIR/known_hosts"
SSH_USER="$(id -un)"
SSH_TARGET="${SSH_USER}@127.0.0.1"
ssh -i "$SSH_DIR/client_key" -p "$SSH_PORT" \
  -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new \
  -o UserKnownHostsFile="$SSH_DIR/known_hosts" "$SSH_TARGET" true \
  || { echo "ssh loopback failed" >&2; cat "$SSH_DIR/sshd.log" >&2; exit 1; }
log "ssh loopback OK"

# ---- inventory --------------------------------------------------------------
export SVC_WALLET_PASSPHRASE='orchestration-only-passphrase'
export PATH="$BIN_DIR:$PATH"
CHAIN="svc-local-orch-$(date +%s)-1"
# Probe the wildcard address, which is what the node binds, and stay below the
# ephemeral range: a runner's outbound connection can hold a port on its private
# IP while a loopback probe still reports the port free.
BASE_P2P="$(python3 "$ROOT/scripts/multihost/free_ports.py" --hosts 4 --step 10 --extra 3)"
BASE_RPC=$((BASE_P2P + 1))
BASE_ABCI=$((BASE_P2P + 2))
mkdir -p "$WORK/hosts"
INVENTORY="$WORK/inventory.json"
python3 - "$INVENTORY" "$CHAIN" "$SSH_TARGET" "$SSH_PORT" "$WORK" "$BASE_P2P" "$BASE_RPC" "$BASE_ABCI" <<'PY'
import json, sys
out, chain, target, port, work, p2p, rpc, abci = sys.argv[1:]
hosts = []
for i in range(4):
    n = i + 1
    hosts.append({
        "name": f"orch-node{n}",
        "ssh": target,
        "ssh_port": int(port),
        "home": f"{work}/hosts/node{n}",
        "bin_dir": f"{work}/bin",
        "p2p_port": int(p2p) + i * 10,
        "rpc_port": int(rpc) + i * 10,
        "abci_port": int(abci) + i * 10,
        "p2p_advertise": "127.0.0.1",
    })
inv = {
    "network": {"chain_id": chain, "network_id": chain},
    "hosts": hosts,
}
json.dump(inv, open(out, "w"), indent=2)
PY

# ---- preflight-only gate ----------------------------------------------------
PRE_EVIDENCE="$WORK/preflight-evidence.json"
log "running preflight-only (must create no keys)"
python3 "$HARNESS" \
  --inventory "$INVENTORY" \
  --workdir "$WORK/coordinator-preflight" \
  --evidence "$PRE_EVIDENCE" \
  --transport ssh \
  --allow-shared-ssh-target \
  --ssh-key "$SSH_DIR/client_key" \
  --known-hosts "$SSH_DIR/known_hosts" \
  --upload-binaries "$BIN_DIR" \
  --preflight-only
python3 - "$PRE_EVIDENCE" "$INVENTORY" <<'PY'
import json, os, sys
path, inv_path = sys.argv[1], sys.argv[2]
ev = json.load(open(path))
inv = json.load(open(inv_path))
checks = {c["id"]: c for c in ev.get("checks", [])}
problems = []
if ev.get("status") != "ok":
    problems.append("status != ok")
if ev.get("preflight_only") is not True:
    problems.append("preflight_only not set")
if not checks.get("H1_preflight", {}).get("passed"):
    problems.append("H1_preflight did not pass")
for cid in ("H2_binaries", "H4_identity", "H5_genesis", "H11_key_isolation"):
    if cid in checks:
        problems.append(f"{cid} unexpectedly ran")
for h in inv["hosts"]:
    if os.path.exists(h["home"]):
        problems.append(f"home created during preflight: {h['home']}")
ki = ev.get("key_isolation", {})
if ki.get("private_keys_uploaded") or ki.get("private_keys_downloaded"):
    problems.append("key transfer during preflight")
if problems:
    print("PREFLIGHT FAIL:", "; ".join(problems))
    sys.exit(1)
print("PREFLIGHT-ONLY PASSED: no key created")
PY

# ---- strict distinct-machine gate ------------------------------------------
STRICT_EVIDENCE="$WORK/strict-preflight-evidence.json"
log "checking --require-distinct-machines rejects a one-machine inventory"
set +e
python3 "$HARNESS" \
  --inventory "$INVENTORY" \
  --workdir "$WORK/coordinator-strict" \
  --evidence "$STRICT_EVIDENCE" \
  --transport ssh \
  --allow-shared-ssh-target \
  --require-distinct-machines \
  --ssh-key "$SSH_DIR/client_key" \
  --known-hosts "$SSH_DIR/known_hosts" \
  --upload-binaries "$BIN_DIR" \
  --preflight-only > "$WORK/strict-preflight.log" 2>&1
STRICT_RC=$?
set -e
if [ "$STRICT_RC" -eq 0 ]; then
  echo "STRICT-DISTINCT FAIL: one-machine inventory was accepted" >&2
  cat "$WORK/strict-preflight.log" >&2
  exit 1
fi
python3 - "$STRICT_EVIDENCE" <<'PY'
import json, sys
ev = json.load(open(sys.argv[1]))
if ev.get("status") != "failed":
    raise SystemExit("STRICT-DISTINCT FAIL: evidence status is not failed")
if "require-distinct-machines" not in ev.get("error", ""):
    raise SystemExit("STRICT-DISTINCT FAIL: error does not name the strict gate")
if ev.get("scope", {}).get("multi_host") is not False:
    raise SystemExit("STRICT-DISTINCT FAIL: scope incorrectly claims multi-host")
print("STRICT-DISTINCT PASSED: one-machine run rejected")
PY

# ---- run harness ------------------------------------------------------------
EVIDENCE="$WORK/multihost-evidence.json"
log "running harness (orchestration-only, ssh transport over loopback)"
set +e
python3 "$HARNESS" \
  --inventory "$INVENTORY" \
  --workdir "$WORK/coordinator" \
  --evidence "$EVIDENCE" \
  --transport ssh \
  --allow-shared-ssh-target \
  --ssh-key "$SSH_DIR/client_key" \
  --known-hosts "$SSH_DIR/known_hosts" \
  --upload-binaries "$BIN_DIR" \
  --create-allocations \
  --restart-check \
  --min-height 5 \
  --height-tolerance 300 \
  --health-timeout 300 \
  --restart-gap 8
rc=$?
set -e

[ -f "$EVIDENCE" ] || { echo "no evidence produced" >&2; exit 1; }
python3 - "$EVIDENCE" "$rc" <<'PY'
import json, sys
path, rc = sys.argv[1], int(sys.argv[2])
ev = json.load(open(path))
scope = ev.get("scope", {})
ki = ev.get("key_isolation", {})
checks = {c["id"]: c for c in ev.get("checks", [])}
print("status:", ev.get("status"))
print("orchestration_only:", scope.get("orchestration_only"))
print("multi_host:", scope.get("multi_host"))
print("distinct_machines:", scope.get("distinct_machines"))
print("private_keys_uploaded:", ki.get("private_keys_uploaded"))
print("private_keys_downloaded:", ki.get("private_keys_downloaded"))
for cid in ("H1_preflight", "H4_identity", "H5_genesis", "H6_distribute",
            "H9_health", "H10_restart", "H11_key_isolation", "H12_cleanup"):
    c = checks.get(cid, {})
    print(f"{cid}: passed={c.get('passed')}")
problems = []
if rc != 0:
    problems.append(f"harness exit {rc}")
if ev.get("status") != "ok":
    problems.append("status != ok")
if scope.get("orchestration_only") is not True:
    problems.append("run was not labelled orchestration_only")
if scope.get("multi_host") is not False:
    problems.append("run wrongly claimed multi_host")
if ki.get("private_keys_uploaded") or ki.get("private_keys_downloaded"):
    problems.append("private key transfer detected")
for cid in ("H1_preflight", "H4_identity", "H5_genesis", "H6_distribute",
            "H9_health", "H11_key_isolation", "H12_cleanup"):
    if not checks.get(cid, {}).get("passed"):
        problems.append(f"{cid} did not pass")
if problems:
    print("FAIL:", "; ".join(problems))
    sys.exit(1)
print("ORCHESTRATION-ONLY SMOKE PASSED (not multi-host evidence)")
PY
