#!/usr/bin/env python3
"""Run a disposable 4-VM SVC private testnet on one physical host.

This is real multi-VM execution: four separate QEMU x86_64 guests, each with
its own kernel and network stack, on a multicast L2 network. It is NOT four
physical laptops or four independently hosted machines, and the evidence says
so explicitly.

Requirements: qemu-system-x86_64, cpio, gzip, unsquashfs, the Alpine virt
kernel/initramfs/modloop assets, and the static Linux binaries from the laptop
package. The script downloads Alpine assets into a cache if they are missing.
"""
import argparse
import hashlib
import http.server
import json
import os
import shutil
import signal
import socketserver
import subprocess
import sys
import tarfile
import tempfile
import threading
import time
import urllib.parse
import urllib.request

ALPINE_VERSION = "3.22.1"
ALPINE_BASE = f"https://dl-cdn.alpinelinux.org/alpine/v3.22/releases/x86_64"
ASSETS = {
    "alpine-minirootfs-3.22.1-x86_64.tar.gz": f"{ALPINE_BASE}/alpine-minirootfs-3.22.1-x86_64.tar.gz",
    "vmlinuz-virt": f"{ALPINE_BASE}/netboot/vmlinuz-virt",
    "initramfs-virt": f"{ALPINE_BASE}/netboot/initramfs-virt",
    "modloop-virt": f"{ALPINE_BASE}/netboot/modloop-virt",
}


def run(cmd, **kw):
    return subprocess.run(cmd, check=True, text=True, capture_output=True, **kw)


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def ensure_assets(cache):
    os.makedirs(cache, exist_ok=True)
    for name, url in ASSETS.items():
        path = os.path.join(cache, name)
        if not os.path.exists(path) or os.path.getsize(path) == 0:
            print(f"downloading {name}", flush=True)
            urllib.request.urlretrieve(url, path)
    return {name: os.path.join(cache, name) for name in ASSETS}


INIT = r"""#!/bin/sh
export PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev
VM=""; IP=""; CHAIN=""; COORD=""; HTTPPORT="8080"
for x in $(cat /proc/cmdline); do
  case "$x" in
    svc.vm=*) VM="${x#svc.vm=}" ;;
    svc.ip=*) IP="${x#svc.ip=}" ;;
    svc.chain=*) CHAIN="${x#svc.chain=}" ;;
    svc.coord=*) COORD="${x#svc.coord=}" ;;
    svc.http=*) HTTPPORT="${x#svc.http=}" ;;
  esac
done
hostname "svc-vm$VM"
echo "SVC_VM_START vm=$VM ip=$IP chain=$CHAIN"
modprobe e1000 2>&1 || true
sleep 1
LAN=""; MGMT=""
for dev in eth0 eth1; do
  mac=$(ifconfig "$dev" 2>/dev/null | awk '/HWaddr/{print $5}')
  case "$mac" in
    52:54:00:00:00:*) LAN="$dev" ;;
    52:54:00:00:01:*) MGMT="$dev" ;;
  esac
done
[ -n "$LAN" ] || { echo "NO_LAN_IFACE"; sleep 3600; }
ifconfig lo up
ifconfig "$LAN" "$IP" netmask 255.255.255.0 up
ifconfig "$MGMT" 10.0.2.15 netmask 255.255.255.0 up
route add default gw 10.0.2.2 2>&1 || true
echo "SVC_VM_NET lan=$LAN ip=$IP mgmt=$MGMT"

HOME=/root/.svc/node
mkdir -p "$HOME"
/usr/local/bin/svc-node init --home "$HOME" --moniker "vm$VM" \
  --chain-id "$CHAIN" --network-id "$CHAIN" \
  --rpc-host 0.0.0.0 --p2p-host 0.0.0.0 \
  --rpc-port 26657 --p2p-port 26656 --abci-port 26658 >/tmp/init.log 2>&1 || {
    echo "INIT_FAILED"; cat /tmp/init.log; sleep 3600; }
# TCG guests are slower than native; keep consensus timeouts generous.
sed -i 's/^timeout_commit = .*/timeout_commit = "2s"/' "$HOME/config/config.toml"
sed -i 's/^timeout_propose = .*/timeout_propose = "2s"/' "$HOME/config/config.toml"
sed -i 's/^timeout_prevote = .*/timeout_prevote = "1s"/' "$HOME/config/config.toml"
sed -i 's/^timeout_precommit = .*/timeout_precommit = "1s"/' "$HOME/config/config.toml"
/usr/local/bin/svc-node identity --home "$HOME" >/tmp/identity.json 2>/tmp/identity.err || {
  echo "IDENTITY_FAILED"; cat /tmp/identity.err; sleep 3600; }

post_identity() {
  len=$(wc -c < /tmp/identity.json | tr -d ' ')
  { printf 'POST /identity?vm=%s HTTP/1.0\r\nHost: 10.0.2.2\r\nContent-Length: %s\r\n\r\n' "$VM" "$len"
    cat /tmp/identity.json
  } | nc 10.0.2.2 "$HTTPPORT" | grep -q '200'
}
posted=0
for i in $(seq 1 180); do
  if post_identity; then echo "IDENTITY_POSTED"; posted=1; break; fi
  sleep 1
done
[ "$posted" = 1 ] || { echo "IDENTITY_POST_FAILED"; sleep 3600; }

got=0
for i in $(seq 1 240); do
  if wget -q -O /tmp/genesis.json "$COORD/genesis.json" && [ -s /tmp/genesis.json ]; then
    echo "GENESIS_RECEIVED"; got=1; break
  fi
  sleep 1
done
[ "$got" = 1 ] || { echo "GENESIS_TIMEOUT"; sleep 3600; }
cp /tmp/genesis.json "$HOME/config/genesis.json"
chmod 600 "$HOME/config/genesis.json"
wget -q -O /tmp/peers.txt "$COORD/peers.txt" || { echo "PEERS_FAILED"; sleep 3600; }
/usr/local/bin/svc-node config peers --home "$HOME" --persistent-peers "$(cat /tmp/peers.txt)" >/tmp/peers.log 2>&1 || {
  echo "CONFIG_PEERS_FAILED"; cat /tmp/peers.log; sleep 3600; }
/usr/local/bin/svc-node doctor --home "$HOME" >/tmp/doctor.json 2>&1 || true
echo "SVC_VM_STARTING_NODE"
/usr/local/bin/svc-node start --home "$HOME" >/tmp/svc-node.log 2>&1 &
sleep 2
cat /tmp/svc-node.log
tail -f /tmp/svc-node.log
"""


class Coordinator:
    def __init__(self, args):
        self.args = args
        self.identities = {}
        self.lock = threading.Lock()
        self.ready = threading.Event()
        self.genesis = None
        self.peers = None
        self.error = None
        self.wallets = {}
        self.server = None

    def make_wallets(self):
        passphrase = "vm-testnet-passphrase"
        os.environ["SVC_WALLET_PASSPHRASE"] = passphrase
        for name in ("treasury", "founder", "founders", "participation"):
            path = os.path.join(self.args.out, f"{name}.wallet.json")
            run([self.args.svc_wallet, "create", "--out", path, "--network", "testnet", "--chain-id", self.args.chain_id])
            info = json.loads(run([self.args.svc_wallet, "inspect", "--key", path]).stdout)
            self.wallets[name] = info["address"]

    def build(self):
        try:
            with self.lock:
                ids = dict(self.identities)
            if len(ids) != 4:
                raise RuntimeError(f"expected 4 identities, got {len(ids)}")
            cmd = [
                self.args.svc_node, "genesis", "build",
                "--chain-id", self.args.chain_id, "--network-id", self.args.chain_id,
                "--out", os.path.join(self.args.out, "genesis.json"),
                "--treasury-address", self.wallets["treasury"],
                "--founder-address", self.wallets["founder"],
                "--founders-address", self.wallets["founders"],
                "--participation-address", self.wallets["participation"],
            ]
            peers = []
            for vm in sorted(ids, key=int):
                info = ids[vm]
                cmd += ["--validator", f"vm{vm}:{info['validator_pubkey']}:10"]
                peers.append(f"{info['node_id']}@10.10.0.{10 + int(vm)}:26656")
            run(cmd)
            run([self.args.svc_node, "genesis", "verify", "--file", os.path.join(self.args.out, "genesis.json")])
            self.peers = ",".join(peers)
            with open(os.path.join(self.args.out, "peers.txt"), "w") as f:
                f.write(self.peers + "\n")
            self.genesis = open(os.path.join(self.args.out, "genesis.json"), "rb").read()
            self.ready.set()
            print("coordinator: genesis built", flush=True)
        except Exception as e:  # noqa: BLE001
            self.error = str(e)
            print(f"coordinator error: {e}", flush=True)
            self.ready.set()

    def start(self):
        state = self

        class Handler(http.server.BaseHTTPRequestHandler):
            def log_message(self, *a):
                pass

            def do_POST(self):
                if not self.path.startswith("/identity"):
                    self.send_error(404)
                    return
                q = urllib.parse.parse_qs(urllib.parse.urlparse(self.path).query)
                vm = q.get("vm", [""])[0]
                n = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(n)
                try:
                    info = json.loads(body)
                    if not info.get("node_id") or not info.get("validator_pubkey"):
                        raise ValueError("missing public identity fields")
                    with state.lock:
                        state.identities[vm] = info
                    self.send_response(200)
                    self.end_headers()
                    self.wfile.write(b"ok\n")
                    if len(state.identities) == 4 and not state.ready.is_set():
                        threading.Thread(target=state.build, daemon=True).start()
                except Exception as e:  # noqa: BLE001
                    self.send_error(400, str(e))

            def do_GET(self):
                if self.path == "/genesis.json":
                    if not state.ready.is_set() or state.genesis is None:
                        self.send_error(404)
                        return
                    self.send_response(200)
                    self.send_header("Content-Length", str(len(state.genesis)))
                    self.end_headers()
                    self.wfile.write(state.genesis)
                    return
                if self.path == "/peers.txt":
                    if not state.ready.is_set() or state.peers is None:
                        self.send_error(404)
                        return
                    data = (state.peers + "\n").encode()
                    self.send_response(200)
                    self.send_header("Content-Length", str(len(data)))
                    self.end_headers()
                    self.wfile.write(data)
                    return
                if self.path == "/health":
                    self.send_response(200)
                    self.end_headers()
                    self.wfile.write(b"ok\n")
                    return
                self.send_error(404)

        class Server(socketserver.ThreadingMixIn, http.server.HTTPServer):
            daemon_threads = True
            allow_reuse_address = True

        self.server = Server(("0.0.0.0", self.args.http_port), Handler)
        threading.Thread(target=self.server.serve_forever, daemon=True).start()


def build_initramfs(assets, bin_dir, out):
    root = tempfile.mkdtemp(prefix="svc-vmroot-")
    try:
        with tarfile.open(assets["alpine-minirootfs-3.22.1-x86_64.tar.gz"], "r:gz") as t:
            t.extractall(root)
        for name in ("svc-node", "svc-wallet", "cometbft"):
            shutil.copy2(os.path.join(bin_dir, name), os.path.join(root, "usr/local/bin", name))
            os.chmod(os.path.join(root, "usr/local/bin", name), 0o755)
        modloop = tempfile.mkdtemp(prefix="svc-modloop-")
        try:
            run(["unsquashfs", "-q", "-d", modloop, assets["modloop-virt"]])
            modules = os.path.join(modloop, "modules", "6.12.115-0-virt")
            os.makedirs(os.path.join(root, "lib/modules"), exist_ok=True)
            shutil.copytree(modules, os.path.join(root, "lib/modules/6.12.115-0-virt"))
        finally:
            shutil.rmtree(modloop, ignore_errors=True)
        with open(os.path.join(root, "init"), "w") as f:
            f.write(INIT)
        os.chmod(os.path.join(root, "init"), 0o755)
        cmd = "find . -print0 | cpio --null -o -H newc 2>/dev/null | gzip -n > " + out
        run(["bash", "-c", cmd], cwd=root)
    finally:
        shutil.rmtree(root, ignore_errors=True)


def rpc_height(svc_node, port, timeout=10):
    p = subprocess.run([svc_node, "status", "--rpc", f"tcp://127.0.0.1:{port}"],
                       text=True, capture_output=True, timeout=timeout)
    if p.returncode != 0:
        raise RuntimeError(p.stderr.strip())
    return int(json.loads(p.stdout)["sync_info"]["latest_block_height"])


def wait_heights(svc_node, ports, want, timeout):
    deadline = time.time() + timeout
    last = {}
    while time.time() < deadline:
        ok = True
        for port in ports:
            try:
                h = rpc_height(svc_node, port)
                last[port] = h
                if h < want:
                    ok = False
            except Exception:
                ok = False
        if ok:
            return last
        time.sleep(2)
    raise RuntimeError(f"heights did not reach {want}: {last}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    ap.add_argument("--bin-dir", required=True, help="directory containing svc-node, svc-wallet, cometbft")
    ap.add_argument("--alpine-cache", default="/tmp/svc-alpine-cache")
    ap.add_argument("--chain-id", default="svc-local-vm-testnet-1")
    ap.add_argument("--http-port", type=int, default=18080)
    ap.add_argument("--rpc-base", type=int, default=28657)
    ap.add_argument("--mcast-port", type=int, default=12345)
    ap.add_argument("--timeout", type=int, default=420)
    args = ap.parse_args()
    os.makedirs(args.out, exist_ok=True)
    for name in ("svc-node", "svc-wallet", "cometbft"):
        if not os.path.exists(os.path.join(args.bin_dir, name)):
            sys.exit(f"missing binary: {os.path.join(args.bin_dir, name)}")
    args.svc_node = os.path.join(args.bin_dir, "svc-node")
    args.svc_wallet = os.path.join(args.bin_dir, "svc-wallet")

    print("preparing Alpine assets", flush=True)
    assets = ensure_assets(args.alpine_cache)
    initramfs = os.path.abspath(os.path.join(args.out, "initramfs-svc.gz"))
    print("building initramfs", flush=True)
    build_initramfs(assets, args.bin_dir, initramfs)
    print(f"initramfs: {initramfs} ({os.path.getsize(initramfs)} bytes)", flush=True)

    coord = Coordinator(args)
    coord.make_wallets()
    coord.start()
    print(f"coordinator listening on :{args.http_port}", flush=True)

    procs = {}
    ports = {}
    logs = {}
    try:
        for vm in range(1, 5):
            rpc_port = args.rpc_base + (vm - 1) * 100
            ports[vm] = rpc_port
            log = os.path.join(args.out, f"vm{vm}.log")
            logs[vm] = log
            cmd = [
                "qemu-system-x86_64", "-m", "1024", "-smp", "1",
                "-kernel", assets["vmlinuz-virt"], "-initrd", initramfs,
                "-append", f"console=ttyS0 svc.vm={vm} svc.ip=10.10.0.{10+vm} "
                           f"svc.chain={args.chain_id} svc.coord=http://10.0.2.2:{args.http_port} "
                           f"svc.http={args.http_port}",
                "-display", "none", "-serial", f"file:{log}", "-no-reboot",
                "-netdev", f"socket,id=lan,mcast=230.0.0.1:{args.mcast_port}",
                "-device", f"e1000,netdev=lan,mac=52:54:00:00:00:{vm:02x}",
                "-netdev", f"user,id=mgmt,hostfwd=tcp:127.0.0.1:{rpc_port}-:26657",
                "-device", f"e1000,netdev=mgmt,mac=52:54:00:00:01:{vm:02x}",
            ]
            qlog = open(os.path.join(args.out, f"qemu{vm}.log"), "wb")
            procs[vm] = subprocess.Popen(cmd, stdout=qlog, stderr=subprocess.STDOUT)
            print(f"started vm{vm} qemu pid {procs[vm].pid}, rpc 127.0.0.1:{rpc_port}", flush=True)
            time.sleep(1)

        if not coord.ready.wait(args.timeout):
            raise RuntimeError("timed out waiting for identities/genesis")
        if coord.error:
            raise RuntimeError(coord.error)
        print("genesis ready", flush=True)

        heights = wait_heights(args.svc_node, list(ports.values()), 3, args.timeout)
        print(f"all four VMs reached height 3: {heights}", flush=True)
        time.sleep(4)
        before = {vm: rpc_height(args.svc_node, ports[vm]) for vm in ports}
        print(f"heights before pause: {before}", flush=True)

        # Freeze one VM (simulated host failure) and confirm the remaining three
        # still finalize because 3/4 voting power is more than two thirds.
        os.kill(procs[4].pid, signal.SIGSTOP)
        frozen_at = before[4]
        time.sleep(12)
        during = {}
        for vm in (1, 2, 3):
            during[vm] = rpc_height(args.svc_node, ports[vm])
        if during[1] <= before[1]:
            raise RuntimeError(f"remaining validators did not advance: {before} -> {during}")
        print(f"heights with vm4 frozen: {during}", flush=True)
        os.kill(procs[4].pid, signal.SIGCONT)
        time.sleep(2)
        recovered = wait_heights(args.svc_node, [ports[4]], frozen_at + 2, 180)
        print(f"vm4 recovered: {recovered}", flush=True)
        after = {vm: rpc_height(args.svc_node, ports[vm]) for vm in ports}
        print(f"heights after recovery: {after}", flush=True)

        network = json.loads(run([args.svc_node, "query", "network", "--rpc", f"tcp://127.0.0.1:{ports[1]}"]).stdout)
        supply = json.loads(run([args.svc_node, "query", "supply", "--rpc", f"tcp://127.0.0.1:{ports[1]}"]).stdout)

        checkpoint_path = os.path.join(args.out, "checkpoint.json")
        checkpoint_create = json.loads(run([
            args.svc_node, "checkpoint", "create",
            "--rpc", f"tcp://127.0.0.1:{ports[1]}",
            "--chain-id", args.chain_id,
            "--genesis", os.path.join(args.out, "genesis.json"),
            "--out", checkpoint_path,
        ]).stdout)
        checkpoint_verify = json.loads(run([
            args.svc_node, "checkpoint", "verify",
            "--file", checkpoint_path,
            "--rpc", f"tcp://127.0.0.1:{ports[1]}",
            "--genesis", os.path.join(args.out, "genesis.json"),
        ]).stdout)
        tampered_path = os.path.join(args.out, "checkpoint-tampered.json")
        with open(checkpoint_path) as f:
            tampered = json.load(f)
        tampered["block_hash"] = ("0" if tampered["block_hash"][0] != "0" else "1") + tampered["block_hash"][1:]
        with open(tampered_path, "w") as f:
            json.dump(tampered, f)
        tamper = subprocess.run([
            args.svc_node, "checkpoint", "verify",
            "--file", tampered_path,
            "--rpc", f"tcp://127.0.0.1:{ports[1]}",
            "--genesis", os.path.join(args.out, "genesis.json"),
        ], text=True, capture_output=True)
        if tamper.returncode == 0:
            raise RuntimeError("tampered checkpoint was accepted")
        print("tampered checkpoint rejected", flush=True)

        identities = {}
        for vm in range(1, 5):
            identities[vm] = {
                "node_id": coord.identities[str(vm)]["node_id"],
                "validator_pubkey": coord.identities[str(vm)]["validator_pubkey"],
                "ip": f"10.10.0.{10+vm}",
                "rpc_host_port": ports[vm],
            }
        evidence = {
            "status": "ok",
            "topology": "4 separate QEMU x86_64 VMs on one physical host, TCG, multicast L2 10.10.0.0/24",
            "not_multi_host": "This is not four physical laptops and not four independently hosted machines; it is four separate VMs on one host.",
            "date_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "host": {
                "kernel": os.uname().release,
                "machine": os.uname().machine,
                "qemu": run(["qemu-system-x86_64", "--version"]).stdout.splitlines()[0],
            },
            "guest": {"alpine": ALPINE_VERSION, "kernel": "6.12.115-0-virt", "vcpus": 1, "memory_mb": 1024},
            "chain_id": args.chain_id,
            "genesis_sha256": sha256(os.path.join(args.out, "genesis.json")),
            "initramfs_sha256": sha256(initramfs),
            "identities": identities,
            "heights": {"before_pause": before, "with_vm4_frozen": during, "after_recovery": after},
            "network_query": network,
            "supply_query": supply,
            "checkpoint_create": checkpoint_create,
            "checkpoint_verify": checkpoint_verify,
            "tampered_checkpoint": "rejected",
            "logs": {f"vm{vm}": logs[vm] for vm in logs},
            "limitations": [
                "Four VMs on one physical host, not four physical laptops or separate networks.",
                "QEMU TCG emulation, not KVM or bare metal performance.",
                "VM4 failure was a process freeze/resume, not a host power loss or disk failure.",
                "No public testnet, mainnet, token, staking or economic parameter is activated.",
            ],
        }
        with open(os.path.join(args.out, "evidence.json"), "w") as f:
            json.dump(evidence, f, indent=2, sort_keys=True)
            f.write("\n")
        print(json.dumps(evidence, indent=2, sort_keys=True), flush=True)
    finally:
        for p in procs.values():
            if p.poll() is None:
                p.terminate()
        for p in procs.values():
            try:
                p.wait(timeout=10)
            except subprocess.TimeoutExpired:
                p.kill()
        if coord.server:
            coord.server.shutdown()


if __name__ == "__main__":
    main()
