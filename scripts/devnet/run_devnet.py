#!/usr/bin/env python3
"""Start, exercise and verify a genuine multi-node SVC local devnet.

This harness runs real CometBFT BFT consensus processes, one per validator,
each driving the SVC ABCI ledger application in-process. It verifies shared
genesis identity, peer discovery, block sync, transaction validation, BFT
commit finality, restart recovery, partition/rejoin behaviour and key safety.

It is a LOCAL DEVNET only. It builds no testnet or mainnet parameters, uses
zero-value tokens, binds to loopback and is not a public network.

Usage:
    python3 scripts/devnet/run_devnet.py --workdir /tmp/svc-devnet \
        --json-out artifacts/devnet-evidence.json
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import http.client
import json
import os
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
import threading
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Callable

IP = shutil.which("ip") or "/usr/sbin/ip"
TC = shutil.which("tc") or "/usr/sbin/tc"
REPO = Path(__file__).resolve().parents[2]
NODE_DIR = REPO / "node"
COMETBFT_VERSION = "v0.38.27"
CHAIN_ID = "svc-local-devnet-1"
NETWORK_ID = "svc-local-devnet-1"
GENESIS_OFFSET_SECONDS = 31 * 24 * 60 * 60  # one monthly tranche has elapsed
BASE_PORT = 27600
# Two devnets on one host collide because every node offset is fixed. A run
# picks the first block that binds on the wildcard address, so suites can run
# side by side; --base-port pins one when a caller needs a known value.
BASE_PORT_CANDIDATES = [27600 + 50 * i for i in range(60)]
NODE_PORT_OFFSETS = (6, 7, 8)
# `svc-node init` defaults. A devnet block must never cover them, or a node that
# uses the defaults (doctor, a laptop runbook step, a test) talks to the devnet.
DEFAULT_NODE_PORTS = (27656, 27657, 27658)
ASVC = 100_000_000  # 1 SVC in base units


class CheckFailed(RuntimeError):
    pass


def log(msg: str) -> None:
    print(f"[devnet] {msg}", file=sys.stderr, flush=True)


def run(cmd, cwd=None, env=None, timeout=600, check=True):
    proc = subprocess.run(
        cmd, cwd=str(cwd) if cwd else None, env=env,
        capture_output=True, text=True, timeout=timeout,
    )
    if check and proc.returncode != 0:
        raise CheckFailed(
            f"command failed ({proc.returncode}): {' '.join(cmd)}\n"
            f"stdout:\n{proc.stdout[-4000:]}\nstderr:\n{proc.stderr[-4000:]}"
        )
    return proc


def run_retry(cmd, attempts=4, delay=2.0, cwd=None, env=None, timeout=600):
    """Run a command that fetches from the network, retrying transient failures.

    `go install ...@version` resolves the module through proxy.golang.org. The
    proxy returns sporadic stream errors under load, and a single one aborts a
    whole devnet run, so retry the fetch before failing the check.
    """
    proc = None
    for attempt in range(1, attempts + 1):
        proc = run(cmd, cwd=cwd, env=env, timeout=timeout, check=False)
        if proc.returncode == 0:
            return proc
        if attempt < attempts:
            log(f"retrying after failure ({attempt}/{attempts}): {' '.join(cmd)}")
            time.sleep(delay * 2 ** (attempt - 1))
    raise CheckFailed(
        f"command failed after {attempts} attempts ({proc.returncode}): {' '.join(cmd)}\n"
        f"stdout:\n{proc.stdout[-4000:]}\nstderr:\n{proc.stderr[-4000:]}"
    )


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def wait_port(port: int, timeout: float = 30.0, host: str = "127.0.0.1") -> None:
    deadline = time.time() + timeout
    while time.time() < deadline:
        with socket.socket() as s:
            s.settimeout(0.5)
            if s.connect_ex((host, port)) == 0:
                return
        time.sleep(0.1)
    raise CheckFailed(f"port {port} did not open within {timeout}s")


def wait_until(fn: Callable[[], bool], timeout: float, desc: str, interval: float = 0.25,
               diagnostics: Callable[[], str] | None = None) -> None:
    deadline = time.time() + timeout
    last_error = ""
    while time.time() < deadline:
        try:
            if fn():
                return
        except Exception as exc:  # noqa: BLE001 - retry until timeout
            last_error = str(exc)
        time.sleep(interval)
    detail = ""
    if diagnostics is not None:
        try:
            detail = diagnostics()
        except Exception as exc:  # noqa: BLE001 - diagnostics must not mask the timeout
            detail = f"diagnostics failed: {exc}"
    raise CheckFailed(
        f"timeout after {timeout}s waiting for {desc}"
        + (f" (last error: {last_error})" if last_error else "")
        + (f" ({detail})" if detail else "")
    )


class RPC:
    def __init__(self, host: str, port: int):
        self.url = f"http://{host}:{port}"

    def call(self, method: str, params=None, timeout: float = 15.0):
        body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": method,
                           "params": params or {}}).encode()
        req = urllib.request.Request(self.url, data=body,
                                     headers={"Content-Type": "application/json"})
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            payload = json.loads(resp.read())
        if payload.get("error"):
            err = payload["error"]
            raise CheckFailed(f"rpc {method}: {err.get('message')} ({err.get('code')})")
        return payload["result"]

    def status(self, timeout: float = 15.0):
        return self.call("status", timeout=timeout)

    def net_info(self):
        return self.call("net_info")

    def genesis(self):
        return self.call("genesis")["genesis"]

    def block(self, height: int):
        return self.call("block", {"height": str(height)})

    def commit(self, height: int):
        res = self.call("commit", {"height": str(height)})
        return {"header": res["signed_header"]["header"],
                "commit": res["signed_header"]["commit"],
                "canonical": res["canonical"]}

    def abci_query(self, path: str, data=None):
        params = {"path": path, "height": "0"}
        if data:
            params["data"] = data.hex()
        return self.call("abci_query", params)["response"]

    def query_json(self, path: str, data=None):
        resp = self.abci_query(path, data)
        if resp["code"] != 0:
            raise CheckFailed(f"query {path}: code {resp['code']} {resp.get('log')}")
        return json.loads(base64.b64decode(resp["value"]))

    def broadcast(self, raw: bytes):
        return self.call("broadcast_tx_commit",
                         {"tx": base64.b64encode(raw).decode()}, timeout=30.0)


@dataclass
class Node:
    name: str
    home: Path
    rpc_port: int
    p2p_port: int
    abci_port: int
    validator: bool
    p2p_host: str = "127.0.0.1"
    rpc_host: str = "127.0.0.1"
    bind_rpc_host: str = "127.0.0.1"
    netns: str = ""
    ns_if: str = ""
    node_id: str = ""
    validator_address: str = ""
    validator_pubkey: str = ""
    proc: subprocess.Popen | None = None
    log_path: Path = field(default_factory=Path)

    @property
    def rpc(self):
        return RPC(self.rpc_host, self.rpc_port)

    @property
    def p2p_endpoint(self) -> str:
        return f"{self.node_id}@{self.p2p_host}:{self.p2p_port}"

    def height(self, timeout: float = 15.0) -> int:
        return int(self.rpc.status(timeout=timeout)["sync_info"]["latest_block_height"])

    def start(self, binary: Path, cometbft: Path) -> None:
        cmd = [str(binary), "start", "--home", str(self.home), "--cometbft", str(cometbft)]
        if self.netns:
            cmd = ["sudo", "-n", IP, "netns", "exec", self.netns,
                   "setpriv", "--reuid", str(os.getuid()), "--regid", str(os.getgid()),
                   "--init-groups"] + cmd
        logf = open(self.log_path, "ab")
        self.proc = subprocess.Popen(
            cmd, stdout=logf, stderr=subprocess.STDOUT, start_new_session=True,
        )
        logf.close()

    def committed_height(self) -> int:
        path = self.home / "data" / "svc-app-state.json"
        try:
            state = json.loads(path.read_text())
        except FileNotFoundError:
            raise CheckFailed(f"{self.name}: committed state is missing at {path}") from None
        except json.JSONDecodeError as exc:
            raise CheckFailed(f"{self.name}: committed state at {path} is not JSON: {exc}") from None
        try:
            return int(state["height"])
        except (KeyError, TypeError, ValueError):
            raise CheckFailed(f"{self.name}: committed state at {path} has no integer height") from None

    def running_pid(self) -> int:
        """The process id, or a CheckFailed that names the node and why it is gone."""
        if self.proc is None:
            raise CheckFailed(f"{self.name}: node is not running (never started or already stopped)")
        code = self.proc.poll()
        if code is not None:
            raise CheckFailed(f"{self.name}: node exited with status {code}; see {self.log_path}")
        return self.proc.pid

    def isolate(self, mode: str) -> None:
        if mode == "netns":
            run(["sudo", "-n", IP, "netns", "exec", self.netns,
                 "ip", "link", "set", self.ns_if, "down"])
            return
        os.kill(cometbft_child_pid(self.running_pid()), signal.SIGSTOP)

    def restore(self, mode: str) -> None:
        if mode == "netns":
            run(["sudo", "-n", IP, "netns", "exec", self.netns,
                 "ip", "link", "set", self.ns_if, "up"])
            return
        os.kill(cometbft_child_pid(self.running_pid()), signal.SIGCONT)

    def impair(self, delay_ms: int, loss_percent: float) -> None:
        if not self.netns:
            raise CheckFailed("network impairment requires netns mode")
        cmd = ["sudo", "-n", IP, "netns", "exec", self.netns,
               TC, "qdisc", "replace", "dev", self.ns_if, "root", "netem"]
        if delay_ms > 0:
            cmd += ["delay", f"{delay_ms}ms"]
        if loss_percent > 0:
            cmd += ["loss", f"{loss_percent}%"]
        run(cmd)

    def clear_impair(self) -> None:
        if not self.netns:
            return
        run(["sudo", "-n", IP, "netns", "exec", self.netns,
             TC, "qdisc", "del", "dev", self.ns_if, "root"], check=False)

    def stop(self, timeout: float = 25.0) -> None:
        if self.proc is None:
            return
        if self.proc.poll() is None:
            try:
                os.killpg(os.getpgid(self.proc.pid), signal.SIGTERM)
            except (ProcessLookupError, PermissionError):
                pass
            try:
                self.proc.wait(timeout=timeout)
            except subprocess.TimeoutExpired:
                try:
                    os.killpg(self.proc.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                self.proc.wait(timeout=10)
        self.proc = None

    def tail(self, lines: int = 40) -> str:
        try:
            data = self.log_path.read_text(errors="replace").splitlines()
            return "\n".join(data[-lines:])
        except FileNotFoundError:
            return "<no log>"


class Report:
    def __init__(self):
        self.criteria = []
        self.metrics = {}

    def run(self, cid: str, desc: str, fn: Callable[[], dict | None]) -> bool:
        started = time.time()
        try:
            details = fn() or {}
            self.criteria.append({"id": cid, "description": desc, "passed": True,
                                  "details": details, "seconds": round(time.time() - started, 2)})
            log(f"PASS {cid}: {desc}")
            return True
        except Exception as exc:  # noqa: BLE001 - report every failure
            self.criteria.append({"id": cid, "description": desc, "passed": False,
                                  "details": {"error": str(exc)},
                                  "seconds": round(time.time() - started, 2)})
            log(f"FAIL {cid}: {desc}: {exc}")
            return False

    def all_passed(self) -> bool:
        return all(c["passed"] for c in self.criteria)


def _children(pid: int) -> list[int]:
    out = []
    for task in Path(f"/proc/{pid}/task").glob("*"):
        try:
            out += [int(x) for x in (task / "children").read_text().split()]
        except FileNotFoundError:
            pass
    return out


def cometbft_child_pid(pid: int) -> int:
    # Start at the children: the svc-node command line carries "--cometbft <path>",
    # so the parent matches the pattern too.
    stack = list(_children(pid))
    seen = set()
    while stack:
        p = stack.pop()
        if p in seen:
            continue
        seen.add(p)
        try:
            cmd = Path(f"/proc/{p}/cmdline").read_bytes().replace(b"\0", b" ").decode()
        except FileNotFoundError:
            continue
        if "cometbft" in cmd and " start" in cmd:
            return p
        stack.extend(_children(p))
    raise CheckFailed("cometbft child process not found")


def netns_available() -> bool:
    return run(["sudo", "-n", IP, "netns", "list"], check=False).returncode == 0


def setup_topology(nodes: list[Node], mode: str) -> None:
    if mode != "netns":
        return
    run(["sudo", "-n", IP, "link", "add", "svcbr0", "type", "bridge"], check=False)
    run(["sudo", "-n", IP, "link", "set", "svcbr0", "up"])
    run(["sudo", "-n", IP, "addr", "add", "10.10.0.1/24", "dev", "svcbr0"], check=False)
    for i, n in enumerate(nodes):
        ns, ns_if = f"svcn{i}", f"svce{i}"
        n.netns, n.ns_if = ns, ns_if
        run(["sudo", "-n", IP, "netns", "add", ns])
        run(["sudo", "-n", IP, "netns", "exec", ns, IP, "link", "set", "lo", "up"])
        run(["sudo", "-n", IP, "link", "add", f"svcv{i}", "type", "veth", "peer", "name", ns_if])
        run(["sudo", "-n", IP, "link", "set", ns_if, "netns", ns])
        run(["sudo", "-n", IP, "link", "set", f"svcv{i}", "master", "svcbr0"])
        run(["sudo", "-n", IP, "link", "set", f"svcv{i}", "up"])
        run(["sudo", "-n", IP, "netns", "exec", ns, IP, "addr", "add",
             f"10.10.0.{10 + i}/24", "dev", ns_if])
        run(["sudo", "-n", IP, "netns", "exec", ns, IP, "link", "set", ns_if, "up"])


def teardown_topology(nodes: list[Node]) -> None:
    for i, n in enumerate(nodes):
        if n.netns:
            run(["sudo", "-n", IP, "netns", "del", n.netns], check=False)
        run(["sudo", "-n", IP, "link", "del", f"svcv{i}"], check=False)
    run(["sudo", "-n", IP, "link", "del", "svcbr0"], check=False)


def build_binaries(build_dir: Path) -> tuple[Path, Path]:
    build_dir.mkdir(parents=True, exist_ok=True)
    svc = build_dir / "svc-node"
    comet = build_dir / "cometbft"
    log("building svc-node")
    run(["go", "build", "-trimpath", "-buildvcs=false", "-o", str(svc), "./cmd/svc-node"], cwd=NODE_DIR)
    log(f"installing cometbft {COMETBFT_VERSION}")
    env = os.environ.copy()
    env["GOBIN"] = str(build_dir)
    run_retry(["go", "install", f"github.com/cometbft/cometbft/cmd/cometbft@{COMETBFT_VERSION}"],
              cwd=build_dir, env=env)
    return svc, comet


try:
    import fcntl
except ImportError:  # Windows: the bind probe is the only guard
    fcntl = None

_PORT_LOCKS: dict = {}


def _lock_dir() -> Path:
    lock_dir = Path(tempfile.gettempdir()) / "svc-devnet-port-locks"
    lock_dir.mkdir(exist_ok=True)
    return lock_dir


def _lock_block(base: int):
    """Take a per-block advisory lock so two runs cannot pick the same block.

    The bind probe alone races: both runs can probe a free block at once. The
    lock is held for the life of the process and released by the kernel on exit.
    Returns the file descriptor, None when locking is unavailable, or False when
    another process holds the block.
    """
    if fcntl is None:
        return None
    fd = os.open(_lock_dir() / f"{base}.lock", os.O_CREAT | os.O_RDWR, 0o600)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        os.close(fd)
        return False
    _PORT_LOCKS[base] = fd
    return fd


def _release_block(base: int) -> None:
    """Drop one block lock.

    A block that fails the bind probe must give its lock back: keeping it would
    reserve a block this process never uses and starve every other run until the
    process exits.
    """
    fd = _PORT_LOCKS.pop(base, None)
    if fd is None:
        return
    try:
        os.close(fd)
    except OSError:
        pass


def block_free(base: int, total: int) -> bool:
    """Report whether every port the nodes need binds on the wildcard address."""
    for i in range(total):
        for off in NODE_PORT_OFFSETS:
            port = base + i * 10 + off
            s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            # A port left in TIME_WAIT by a finished run is still usable by a
            # server that sets SO_REUSEADDR, so the probe must set it too.
            s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            try:
                s.bind(("0.0.0.0", port))
            except OSError:
                return False
            finally:
                s.close()
    return True


def release_blocks() -> None:
    """Drop every block this process holds. A run holds one until it exits."""
    for base in list(_PORT_LOCKS):
        _release_block(base)


def choose_base_port(total: int, preferred: int = 0, hold: bool = True) -> int:
    """Return a base port whose whole block is free.

    preferred pins the base; an occupied pinned block is an error rather than a
    silent move, so a caller that needs a known value hears about the conflict.
    """
    if preferred:
        if not 1024 <= preferred <= 65000 - total * 10:
            raise CheckFailed(f"--base-port {preferred} is outside the usable range for {total} nodes")
        if hold and _lock_block(preferred) is False:
            raise CheckFailed(f"--base-port {preferred}: port block is already in use")
        if not block_free(preferred, total):
            _release_block(preferred)
            raise CheckFailed(f"--base-port {preferred}: port block is already in use")
        return preferred
    for base in BASE_PORT_CANDIDATES:
        span = range(base, base + max(total - 1, 0) * 10 + 9)
        if any(port in span for port in DEFAULT_NODE_PORTS):
            continue
        if hold and _lock_block(base) is False:
            continue
        if block_free(base, total):
            return base
        _release_block(base)
    raise CheckFailed(f"no free devnet port block for {total} nodes")


def init_nodes(workdir: Path, svc: Path, validators: int, full_nodes: int, mode: str,
               base_port: int = 0) -> list[Node]:
    nodes = []
    total = validators + full_nodes
    base_port = choose_base_port(total, base_port)
    for i in range(total):
        port = base_port + i * 10
        is_val = i < validators
        if mode == "netns":
            p2p_host = f"10.10.0.{10 + i}"
            rpc_host = f"10.10.0.{10 + i}"
            bind_rpc = "0.0.0.0"
        else:
            p2p_host = f"127.0.0.{i + 2}"
            rpc_host = "127.0.0.1"
            bind_rpc = "127.0.0.1"
        node = Node(
            name=("v" if is_val else "full") + str(i if is_val else i - validators),
            home=workdir / "nodes" / f"node{i}",
            rpc_port=port + 7, p2p_port=port + 6, abci_port=port + 8,
            validator=is_val, p2p_host=p2p_host, rpc_host=rpc_host, bind_rpc_host=bind_rpc,
        )
        node.log_path = workdir / "logs" / f"{node.name}.log"
        out = run([
            str(svc), "init", "--home", str(node.home), "--moniker", node.name,
            "--chain-id", CHAIN_ID, "--network-id", NETWORK_ID,
            "--rpc-port", str(node.rpc_port), "--p2p-port", str(node.p2p_port),
            "--p2p-host", node.p2p_host, "--rpc-host", node.bind_rpc_host,
            "--abci-port", str(node.abci_port),
        ]).stdout
        info = json.loads(out)
        node.node_id = info["node_id"]
        node.validator_address = info["validator_address"]
        node.validator_pubkey = info["validator_pubkey"]
        nodes.append(node)
    validators_list = [n for n in nodes if n.validator]
    for n in nodes:
        if n.validator:
            peers = [v.p2p_endpoint for v in validators_list if v is not n]
            run([str(svc), "config", "peers", "--home", str(n.home),
                 "--persistent-peers", ",".join(peers)])
        else:
            # A full node is given one seed and no persistent peers, so any
            # further peers must come from address-book discovery.
            run([str(svc), "config", "peers", "--home", str(n.home),
                 "--seeds", validators_list[0].p2p_endpoint])
    return nodes


def make_keys(workdir: Path, svc: Path) -> dict[str, Path]:
    keys_dir = workdir / "keys"
    keys_dir.mkdir(parents=True, exist_ok=True)
    os.chmod(keys_dir, 0o700)
    out = {}
    for name in ["treasury", "founder", "founders", "participation", "alice", "bob"]:
        path = keys_dir / f"{name}.json"
        run([str(svc), "keys", "generate", "--out", str(path)])
        out[name] = path
    return out


def build_genesis(workdir: Path, svc: Path, nodes: list[Node], keys: dict[str, Path]):
    genesis = workdir / "genesis.json"
    genesis_time = time.strftime("%Y-%m-%dT%H:%M:%SZ",
                                 time.gmtime(time.time() - GENESIS_OFFSET_SECONDS))
    cmd = [str(svc), "genesis", "build",
           "--chain-id", CHAIN_ID, "--network-id", NETWORK_ID,
           "--genesis-time", genesis_time, "--out", str(genesis),
           "--treasury-key", str(keys["treasury"]),
           "--founder-key", str(keys["founder"]),
           "--founders-key", str(keys["founders"]),
           "--participation-key", str(keys["participation"])]
    for n in nodes:
        if n.validator:
            # Public-key path only: the genesis builder never reads a private
            # validator key, which is also how a multi-host genesis is built.
            key = json.loads((n.home / "config" / "priv_validator_key.json").read_text())
            cmd += ["--validator", f"{n.name}:{key['pub_key']['value']}:10"]
    info = json.loads(run(cmd).stdout)
    for n in nodes:
        shutil.copyfile(genesis, n.home / "config" / "genesis.json")
        os.chmod(n.home / "config" / "genesis.json", 0o644)
    run([str(svc), "genesis", "verify", "--file", str(genesis)])
    return genesis, info


def start_nodes(nodes: list[Node], svc: Path, comet: Path, wait_height: int = 1) -> None:
    for n in nodes:
        n.start(svc, comet)
        wait_port(n.rpc_port, timeout=45, host=n.rpc_host)
    for n in nodes:
        wait_until(lambda n=n: n.height() >= wait_height, 90,
                   f"{n.name} reaching height {wait_height}")


def node_heights(nodes: list[Node]) -> dict[str, int]:
    return {n.name: n.height() for n in nodes}


def safe_node_heights(nodes: list[Node], timeout: float = 5.0) -> tuple[dict[str, Any], dict[str, str]]:
    """Snapshot per-node heights, recording an unreachable node instead of raising."""
    heights: dict[str, Any] = {}
    errors: dict[str, str] = {}
    for n in nodes:
        try:
            heights[n.name] = n.height(timeout=timeout)
        except Exception as exc:  # noqa: BLE001 - one failed node must not hide the others
            heights[n.name] = None
            errors[n.name] = str(exc)
    return heights, errors


def height_progress_diagnostics(nodes: list[Node], baseline: dict[str, int]) -> str:
    latest, errors = safe_node_heights(nodes)
    text = f"baseline heights {baseline}; latest heights {latest}"
    if errors:
        text += f"; height query errors {errors}"
    return text


def validator_powers(genesis: dict) -> dict[str, int]:
    return {v["address"].upper(): int(v["power"]) for v in genesis["validators"]}


def key_address(svc: Path, path: Path) -> str:
    return json.loads(run([str(svc), "keys", "address", "--key", str(path)]).stdout)["address"]


def comet_pid(n: Node) -> int:
    return cometbft_child_pid(n.running_pid())


def c1_identity(ctx) -> dict:
    nodes = ctx["nodes"]
    docs = {n.name: n.rpc.genesis() for n in nodes}
    hashes = {n.name: sha256_file(n.home / "config" / "genesis.json") for n in nodes}
    canonical = {n: json.dumps(d, sort_keys=True) for n, d in docs.items()}
    if len(set(canonical.values())) != 1:
        raise CheckFailed("nodes returned different /genesis documents")
    if len(set(hashes.values())) != 1 or hashes[nodes[0].name] != ctx["genesis_sha"]:
        raise CheckFailed(f"genesis file hashes differ: {hashes}")
    for n in nodes:
        st = n.rpc.status()
        if st["node_info"]["network"] != CHAIN_ID:
            raise CheckFailed(f"{n.name} network {st['node_info']['network']}")
        if st["node_info"]["id"] != n.node_id:
            raise CheckFailed(f"{n.name} node id mismatch")
    doc = docs[nodes[0].name]
    if doc["chain_id"] != CHAIN_ID:
        raise CheckFailed("chain id mismatch")
    if doc["app_state"]["network_id"] != NETWORK_ID:
        raise CheckFailed("network id mismatch")
    vals = ctx["validators"]
    if len(doc["validators"]) != len(vals):
        raise CheckFailed("validator set size mismatch")

    # The four validators must be four independent processes with four
    # independent identities and data directories, not one process pretending.
    if len({n.node_id for n in nodes}) != len(nodes):
        raise CheckFailed("nodes share a node ID")
    if len({n.validator_address for n in vals}) != len(vals):
        raise CheckFailed("validators share an address")
    if len({str(n.home) for n in nodes}) != len(nodes):
        raise CheckFailed("nodes share a home directory")
    if len({n.running_pid() for n in nodes}) != len(nodes):
        raise CheckFailed("nodes share a process")
    if len({comet_pid(n) for n in nodes}) != len(nodes):
        raise CheckFailed("nodes share a consensus process")

    genesis_vals = {v["address"].upper(): v for v in doc["validators"]}
    if set(genesis_vals) != {n.validator_address.upper() for n in vals}:
        raise CheckFailed("genesis validator set does not match the validator homes")
    validator_keys = {}
    for n in vals:
        key = json.loads((n.home / "config" / "priv_validator_key.json").read_text())
        if key["address"].upper() != n.validator_address.upper():
            raise CheckFailed(f"{n.name} private validator key does not match its address")
        if key["pub_key"]["value"] != genesis_vals[n.validator_address.upper()]["pub_key"]["value"]:
            raise CheckFailed(f"{n.name} validator key is not the genesis key")
        validator_keys[n.name] = key["pub_key"]["value"]
    if len(set(validator_keys.values())) != len(validator_keys):
        raise CheckFailed("validator public keys are not distinct")

    node_keys = {}
    for n in nodes:
        nk = json.loads((n.home / "config" / "node_key.json").read_text())
        node_keys[n.name] = nk["priv_key"]["value"]
    if len(set(node_keys.values())) != len(nodes):
        raise CheckFailed("node keys are not distinct")

    allocs = {a["id"]: a for a in doc["app_state"]["allocations"]}
    expected = {"treasury": ("50000000000000000", "liquid"),
                "founder": ("250000000000000000", "vesting"),
                "founders": ("50000000000000000", "vesting"),
                "participation": ("650000000000000000", "locked")}
    for aid, (total, kind) in expected.items():
        if allocs.get(aid, {}).get("total") != total or allocs[aid].get("kind") != kind:
            raise CheckFailed(f"allocation {aid} does not match the approved schedule")
    if sum(int(a["total"]) for a in allocs.values()) != 10**18:
        raise CheckFailed("genesis allocations do not sum to max supply")

    return {"genesis_sha256": ctx["genesis_sha"], "chain_id": CHAIN_ID,
            "network_id": NETWORK_ID, "validators": len(doc["validators"]),
            "node_ids": sorted(n.node_id for n in nodes),
            "validator_addresses": sorted(n.validator_address for n in vals),
            "processes": {n.name: n.running_pid() for n in nodes},
            "consensus_processes": {n.name: comet_pid(n) for n in nodes},
            "distinct_node_keys": len(set(node_keys.values())),
            "distinct_validator_keys": len(set(validator_keys.values()))}


def c2_discovery(ctx) -> dict:
    validators = ctx["validators"]
    full = ctx["full"]
    out = {}
    wait_until(lambda: all(len(n.rpc.net_info()["peers"]) >= 2 for n in validators),
               60, "validators to connect to at least two peers")
    for n in validators:
        peers = n.rpc.net_info()["peers"]
        out[n.name] = len(peers)
        if len(peers) < 2:
            raise CheckFailed(f"{n.name} has {len(peers)} peers")
    if full:
        f = full[0]
        wait_until(lambda: len(f.rpc.net_info()["peers"]) >= 2, 90,
                   "full node to discover peers from its seed")
        peer_ids = {p["node_info"]["id"] for p in f.rpc.net_info()["peers"]}
        seed_id = validators[0].node_id
        discovered = peer_ids - {seed_id}
        if not discovered:
            raise CheckFailed("full node connected only to its seed; no discovery")
        out[f.name] = {"peers": len(peer_ids), "discovered_beyond_seed": len(discovered)}
    return out


def c3_sync(ctx) -> dict:
    nodes = ctx["nodes"]
    target = 8
    # A shared CI runner can be several times slower than a local host, so allow
    # generous headroom before treating slow block production as a liveness fault.
    wait_until(lambda: all(n.height() >= target for n in nodes), 180,
               f"all nodes to reach height {target}")
    heights = node_heights(nodes)
    if max(heights.values()) - min(heights.values()) > 2:
        raise CheckFailed(f"nodes are not in sync: {heights}")
    h = min(heights.values()) - 1
    hashes = {}
    app_hashes = {}
    for n in nodes:
        blk = n.rpc.block(h)
        hashes[n.name] = blk["block_id"]["hash"]
        app_hashes[n.name] = blk["block"]["header"]["app_hash"]
    if len(set(hashes.values())) != 1:
        raise CheckFailed(f"block {h} hash differs across nodes: {hashes}")
    if len(set(app_hashes.values())) != 1:
        raise CheckFailed(f"app hash differs across nodes at height {h}: {app_hashes}")
    prev = nodes[0].rpc.block(h - 1)
    cur = nodes[0].rpc.block(h)
    if cur["block"]["header"]["last_block_id"]["hash"] != prev["block_id"]["hash"]:
        raise CheckFailed("block header does not link to the previous block hash")
    before = node_heights(nodes)
    # Poll for progress rather than sampling one fixed window: under CPU
    # contention a block can take longer than a couple of seconds to arrive,
    # which is slow progress, not a stall. A genuine halt still fails on timeout.
    wait_until(lambda: all(n.height() > before[n.name] for n in nodes), 60,
               f"all nodes to advance beyond {before}",
               diagnostics=lambda: height_progress_diagnostics(nodes, before))
    after = node_heights(nodes)
    return {"height": h, "block_hash": hashes[nodes[0].name],
            "app_hash": app_hashes[nodes[0].name], "heights": after}


def c4_finality(ctx) -> dict:
    validators = ctx["validators"]
    powers = ctx["powers"]
    h = min(n.height() for n in validators) - 1
    signed_header = validators[0].rpc.commit(h)
    commit = signed_header["commit"]
    if int(signed_header["header"]["height"]) != h:
        raise CheckFailed("commit height mismatch")
    signed = [s for s in commit["signatures"] if int(s["block_id_flag"]) == 2]
    total_power = sum(powers.values())
    signed_power = sum(powers.get(s["validator_address"].upper(), 0) for s in signed)
    if len(signed) < (2 * len(validators) // 3) + 1:
        raise CheckFailed(f"only {len(signed)} commit signatures")
    if signed_power * 3 < total_power * 2:
        raise CheckFailed(f"signed power {signed_power}/{total_power} below 2/3")
    blk = validators[0].rpc.block(h)
    if commit["block_id"]["hash"] != blk["block_id"]["hash"]:
        raise CheckFailed("commit block id does not match block")
    nxt = validators[0].rpc.block(h + 1)["block"]["last_commit"]
    if nxt["block_id"]["hash"] != commit["block_id"]["hash"]:
        raise CheckFailed("next block does not link to the previous commit")
    return {"height": h, "signed_validators": len(signed),
            "signed_power": signed_power, "total_power": total_power,
            "threshold": ">2/3 voting power"}


def c5_transfer(ctx) -> dict:
    svc = ctx["svc"]
    nodes = ctx["nodes"]
    validators = ctx["validators"]
    rpc0 = f"tcp://{validators[0].rpc_host}:{validators[0].rpc_port}"
    amount = 10 * ASVC
    res = json.loads(run([
        str(svc), "tx", "transfer", "--key", str(ctx["keys"]["treasury"]),
        "--chain-id", CHAIN_ID, "--to", ctx["alice"], "--amount", str(amount), "--rpc", rpc0,
    ]).stdout)
    if res["code"] != 0:
        raise CheckFailed(f"transfer rejected: {res}")
    wait_until(lambda: all(int(n.rpc.query_json("/balance", ctx["alice"].encode())["liquid"]) >= amount
                           for n in nodes), 90, "funding visible on every node, including the full node")
    balances = {n.name: n.rpc.query_json("/balance", ctx["alice"].encode())["liquid"] for n in nodes}
    treasury_balances = {n.name: n.rpc.query_json("/balance", ctx["treasury"].encode())["liquid"] for n in nodes}
    if len(set(balances.values())) != 1:
        raise CheckFailed(f"alice balance differs across nodes: {balances}")
    if len(set(treasury_balances.values())) != 1:
        raise CheckFailed(f"treasury balance differs across nodes: {treasury_balances}")
    supply = validators[0].rpc.query_json("/supply")
    if supply["max_supply"] != "1000000000000000000":
        raise CheckFailed(f"max supply {supply['max_supply']}")
    total = int(supply["circulating"]) + int(supply["vesting_unclaimed"]) + int(supply["locked"])
    if total != int(supply["max_supply"]):
        raise CheckFailed(f"supply categories do not add up: {supply}")
    ctx["funding_tx"] = res
    return {"tx_hash": res["hash"], "height": res["height"],
            "alice": balances[nodes[0].name], "treasury": treasury_balances[nodes[0].name],
            "supply": supply}


def c6_rejections(ctx) -> dict:
    svc = ctx["svc"]
    validators = ctx["validators"]
    rpc0 = f"tcp://{validators[0].rpc_host}:{validators[0].rpc_port}"
    treasury = ctx["keys"]["treasury"]
    cases = {}

    def expect_fail(label, extra, want_code):
        proc = run([str(svc), "tx", "transfer", "--key", str(treasury), "--chain-id", CHAIN_ID,
                    "--to", ctx["alice"], "--rpc", rpc0] + extra, check=False)
        if proc.returncode == 0:
            raise CheckFailed(f"{label} was accepted")
        try:
            body = json.loads(proc.stdout)
        except json.JSONDecodeError:
            raise CheckFailed(f"{label}: no JSON result: {proc.stdout} {proc.stderr}")
        code = body.get("check_code") or body.get("code")
        if code != want_code:
            raise CheckFailed(f"{label}: code {code}, want {want_code} ({body})")
        cases[label] = {"code": code, "log": body.get("log", "")}

    # The tx client refuses to sign for a chain id the endpoint does not report,
    # so this case signs offline for a foreign chain id and broadcasts the bytes
    # directly to prove the node still rejects them on its own.
    treasury_addr = key_address(svc, treasury)
    acct = validators[0].rpc.query_json("/account", treasury_addr.encode())
    foreign = json.loads(run([
        str(svc), "tx", "transfer", "--key", str(treasury), "--chain-id", "svc-local-other-1",
        "--to", ctx["alice"], "--amount", "1", "--nonce", str(int(acct["nonce"])), "--dry-run",
        "--rpc", rpc0,
    ]).stdout)
    res = validators[0].rpc.broadcast(json.dumps(foreign["tx"]).encode())
    if res["check_tx"]["code"] != 6:
        raise CheckFailed(f"wrong_chain_id: code {res['check_tx']['code']}, want 6")
    cases["wrong_chain_id"] = {"code": res["check_tx"]["code"], "log": res["check_tx"].get("log", "")}

    proc = run([str(svc), "tx", "transfer", "--key", str(treasury), "--chain-id", "svc-local-other-1",
                "--to", ctx["alice"], "--amount", "1", "--rpc", rpc0], check=False)
    if proc.returncode == 0 or "does not match endpoint chain" not in proc.stderr:
        raise CheckFailed(f"wrong_chain_id: client did not refuse to sign ({proc.returncode}) {proc.stderr}")
    cases["wrong_chain_id_client_refusal"] = {"stderr": proc.stderr.strip()}
    expect_fail("overspend", ["--amount", str(500_000_000 * ASVC)], 4)
    expect_fail("zero_amount", ["--amount", "0"], 1)
    expect_fail("non_zero_fee", ["--amount", "1", "--fee", "1"], 9)
    # The tx client now refuses a non-canonical recipient before signing, so the
    # node never sees this transaction. Prove the refusal names the reason and
    # that the treasury balance did not move; the node-side format check is
    # covered by internal/ledger TestTransferRejectsMalformedRecipient.
    before = validators[0].rpc.query_json("/balance", ctx["treasury"].encode())["liquid"]
    proc = run([str(svc), "tx", "transfer", "--key", str(treasury), "--chain-id", CHAIN_ID,
                "--to", "svcdeadbeef", "--amount", "1", "--rpc", rpc0], check=False)
    if proc.returncode == 0 or "is not a canonical SVC address" not in proc.stderr:
        raise CheckFailed(f"bad_recipient: client did not refuse to sign ({proc.returncode}) {proc.stderr}")
    after = validators[0].rpc.query_json("/balance", ctx["treasury"].encode())["liquid"]
    if after != before:
        raise CheckFailed(f"bad_recipient: treasury balance moved {before} -> {after}")
    cases["bad_recipient_client_refusal"] = {"stderr": proc.stderr.strip(), "balance": after}

    proc = run([str(svc), "tx", "transfer", "--key", str(treasury), "--chain-id", CHAIN_ID,
                "--to", ctx["alice"], "--amount", "1", "--nonce", "0", "--rpc", rpc0], check=False)
    if proc.returncode == 0:
        raise CheckFailed("replayed nonce was accepted")
    cases["replayed_nonce"] = {"code": json.loads(proc.stdout).get("check_code")}
    if cases["replayed_nonce"]["code"] != 3:
        raise CheckFailed(f"replayed nonce code {cases['replayed_nonce']}")

    participation = ctx["keys"]["participation"]
    participation_addr = key_address(svc, participation)
    proc = run([str(svc), "tx", "claim", "--key", str(participation), "--chain-id", CHAIN_ID,
                "--to", participation_addr, "--amount", "1", "--rpc", rpc0], check=False)
    if proc.returncode == 0:
        raise CheckFailed("locked pool claim was accepted")
    cases["locked_pool_claim"] = {"code": json.loads(proc.stdout).get("check_code")}
    if cases["locked_pool_claim"]["code"] != 7:
        raise CheckFailed(f"locked claim code {cases['locked_pool_claim']}")

    dry = json.loads(run([str(svc), "tx", "transfer", "--key", str(treasury), "--chain-id", CHAIN_ID,
                          "--to", ctx["alice"], "--amount", "1", "--dry-run", "--rpc", rpc0]).stdout)
    signed = dry["tx"]
    sig = bytearray(base64.b64decode(signed["signature"]))
    sig[0] ^= 0xFF
    signed["signature"] = base64.b64encode(bytes(sig)).decode()
    res = validators[0].rpc.broadcast(json.dumps(signed).encode())
    if res["check_tx"]["code"] != 2:
        raise CheckFailed(f"tampered signature accepted: {res}")
    cases["tampered_signature"] = {"code": res["check_tx"]["code"]}
    res = validators[0].rpc.broadcast(b"{not json")
    if res["check_tx"]["code"] != 1:
        raise CheckFailed(f"malformed tx accepted: {res}")
    cases["malformed_json"] = {"code": res["check_tx"]["code"]}
    return cases


def c7_vesting(ctx) -> dict:
    svc = ctx["svc"]
    validators = ctx["validators"]
    rpc0 = f"tcp://{validators[0].rpc_host}:{validators[0].rpc_port}"
    founder = ctx["keys"]["founder"]
    founder_addr = key_address(svc, founder)
    alloc = validators[0].rpc.query_json("/allocation", b"founder")
    claimable = int(alloc["claimable"])
    tranche = 2_500_000_000 * ASVC // 48
    if claimable != tranche:
        raise CheckFailed(f"claimable {claimable} != one tranche {tranche} ({alloc})")
    over = run([str(svc), "tx", "claim", "--key", str(founder), "--chain-id", CHAIN_ID,
                "--to", founder_addr, "--amount", str(claimable * 3), "--rpc", rpc0], check=False)
    if over.returncode == 0:
        raise CheckFailed("over-claim was accepted")
    res = json.loads(run([str(svc), "tx", "claim", "--key", str(founder), "--chain-id", CHAIN_ID,
                          "--to", founder_addr, "--amount", str(claimable), "--rpc", rpc0]).stdout)
    if res["code"] != 0:
        raise CheckFailed(f"claim rejected: {res}")
    wait_until(lambda: all(
        int(n.rpc.query_json("/balance", founder_addr.encode())["liquid"]) == claimable
        for n in ctx["nodes"]), 60, "claim to appear on every node")
    allocs = {n.name: n.rpc.query_json("/allocation", b"founder") for n in ctx["nodes"]}
    for name, a in allocs.items():
        if int(a["claimable"]) != 0:
            raise CheckFailed(f"{name}: claimable after claim: {a}")
        if a["allocation"]["claimed"] != str(claimable):
            raise CheckFailed(f"{name}: claimed accounting: {a}")
    after = allocs[ctx["nodes"][0].name]
    supplies = {n.name: n.rpc.query_json("/supply") for n in ctx["nodes"]}
    if len({json.dumps(v, sort_keys=True) for v in supplies.values()}) != 1:
        raise CheckFailed("supply view differs across nodes after the claim")
    supply = supplies[ctx["nodes"][0].name]
    if int(supply["circulating"]) + int(supply["vesting_unclaimed"]) + int(supply["locked"]) != int(supply["max_supply"]):
        raise CheckFailed(f"supply invariant broken after claim: {supply}")
    balances = {n.name: n.rpc.query_json("/balance", founder_addr.encode())["liquid"] for n in ctx["nodes"]}
    if len(set(balances.values())) != 1 or int(balances[ctx["nodes"][0].name]) != claimable:
        raise CheckFailed(f"founder balance differs after claim: {balances}")
    return {"tranche_base_units": claimable, "tx_hash": res["hash"],
            "claimed": after["allocation"]["claimed"], "supply": supply,
            "balances": balances}


def c8_restart(ctx) -> dict:
    svc, comet = ctx["svc"], ctx["comet"]
    nodes = ctx["nodes"]
    validators = ctx["validators"]
    victim = validators[-1]
    others = [n for n in nodes if n is not victim]
    before = victim.height()
    victim.stop()
    wait_until(lambda: all(n.height() >= before + 3 for n in others), 60,
               "remaining nodes to advance while one is stopped")
    victim.start(svc, comet)
    wait_port(victim.rpc_port, 45, host=victim.rpc_host)
    wait_until(lambda: victim.height() >= min(n.height() for n in others) - 1, 90,
               "restarted node to catch up")
    h = min(n.height() for n in others) - 1
    hashes = {n.name: n.rpc.block(h)["block"]["header"]["app_hash"] for n in others + [victim]}
    if len(set(hashes.values())) != 1:
        raise CheckFailed(f"app hash differs after restart: {hashes}")
    return {"stopped_height": before, "caught_up_height": victim.height(),
            "app_hash": hashes[victim.name]}


def c9_partition(ctx, skip: bool) -> dict:
    if skip:
        return {"skipped": "--skip-partition"}
    mode = ctx["network_mode"]
    nodes = ctx["nodes"]
    validators = ctx["validators"]
    victim = validators[1]
    others = [n for n in nodes if n is not victim]
    h0 = victim.committed_height()
    victim.isolate(mode)
    try:
        wait_until(lambda: all(n.height() >= h0 + 4 for n in others), 60,
                   "majority to keep producing while one validator is isolated")
        time.sleep(2)
        h1 = victim.committed_height()
        if h1 > h0 + 1:
            raise CheckFailed(f"isolated validator advanced from {h0} to {h1}")
        h = min(n.height() for n in others) - 1
        commit = others[0].rpc.commit(h)["commit"]
        signed = [s for s in commit["signatures"] if int(s["block_id_flag"]) == 2]
        if len(signed) < 3:
            raise CheckFailed(f"majority commit has only {len(signed)} signatures")
    finally:
        victim.restore(mode)
    wait_until(lambda: victim.height() >= min(n.height() for n in others) - 1, 120,
               "isolated validator to rejoin and catch up")
    h = min(n.height() for n in nodes) - 1
    hashes = {n.name: n.rpc.block(h)["block"]["header"]["app_hash"] for n in nodes}
    if len(set(hashes.values())) != 1:
        raise CheckFailed(f"app hash differs after rejoin: {hashes}")
    return {"isolation": mode, "height_before": h0, "height_while_isolated": h1,
            "rejoined_height": victim.height(),
            "majority_commit_signatures": len(signed), "app_hash": hashes[victim.name]}


def c16_latency_and_loss(ctx, delay_ms: int, loss_percent: float) -> dict:
    if delay_ms <= 0 and loss_percent <= 0:
        return {"skipped": "set --latency-ms and/or --loss-percent"}
    if ctx["network_mode"] != "netns":
        raise CheckFailed("latency/loss injection requires --network-mode netns")
    nodes = ctx["nodes"]
    validators = ctx["validators"]
    victim = validators[1]
    others = [n for n in nodes if n is not victim]
    h0 = victim.committed_height()
    victim.impair(delay_ms, loss_percent)
    try:
        wait_until(lambda: all(n.height() >= h0 + 4 for n in others), 90,
                   "majority to keep producing under latency/loss")
        h1 = victim.committed_height()
        if h1 <= h0:
            raise CheckFailed(f"impaired validator made no progress: {h0} -> {h1}")
        h = min(n.height() for n in others) - 1
        commit = others[0].rpc.commit(h)["commit"]
        signed = [s for s in commit["signatures"] if int(s["block_id_flag"]) == 2]
        if len(signed) < 3:
            raise CheckFailed(f"majority commit has only {len(signed)} signatures under latency/loss")
    finally:
        victim.clear_impair()
    wait_until(lambda: victim.height() >= min(n.height() for n in others) - 1, 120,
               "impaired validator to catch up after impairment removal")
    h = min(n.height() for n in nodes) - 1
    hashes = {n.name: n.rpc.block(h)["block"]["header"]["app_hash"] for n in nodes}
    if len(set(hashes.values())) != 1:
        raise CheckFailed(f"app hash differs after latency/loss recovery: {hashes}")
    return {"delay_ms": delay_ms, "loss_percent": loss_percent,
            "height_before": h0, "height_under_impairment": h1,
            "recovered_height": victim.height(),
            "majority_commit_signatures": len(signed), "app_hash": hashes[victim.name]}


def c10_key_safety(ctx) -> dict:
    workdir = ctx["workdir"]
    nodes = ctx["nodes"]
    genesis_path = ctx["genesis_path"]
    checked = 0
    secrets = []
    for path in (workdir / "keys").glob("*.json"):
        data = json.loads(path.read_text())
        mode = path.stat().st_mode & 0o777
        if mode != 0o600:
            raise CheckFailed(f"{path.name} mode {oct(mode)}")
        secrets.append(data["private_key"])
        checked += 1
    for n in nodes:
        for name in ["node_key.json", "priv_validator_key.json"]:
            p = n.home / "config" / name
            mode = p.stat().st_mode & 0o777
            if mode != 0o600:
                raise CheckFailed(f"{p} mode {oct(mode)}")
            checked += 1
        if (n.home.stat().st_mode & 0o777) != 0o700:
            raise CheckFailed(f"{n.home} mode {oct(n.home.stat().st_mode & 0o777)}")
    text = genesis_path.read_text()
    if "priv_key" in text or "private_key" in text:
        raise CheckFailed("genesis contains private key material")
    leaked = set()
    for n in nodes:
        logtext = n.log_path.read_text(errors="replace")
        if "priv_key" in logtext or "private_key" in logtext:
            leaked.add(n.name)
        for secret in secrets:
            if secret in logtext:
                leaked.add(n.name)
    if leaked:
        raise CheckFailed(f"private key material found in logs: {sorted(leaked)}")
    return {"key_files_checked": checked, "log_files_scanned": len(nodes),
            "genesis_contains_keys": False}


def c11_repo_scan(ctx) -> dict:
    script = REPO / "scripts" / "check-repo-safety.sh"
    if script.exists():
        run(["bash", str(script)], cwd=REPO)
    tracked = run(["git", "ls-files"], cwd=REPO).stdout.splitlines()
    # Flag key material, not source files that happen to live in a `keys`
    # package. The authoritative gate is scripts/check-repo-safety.sh.
    bad = [f for f in tracked
           if os.path.basename(f) in {"node_key.json", "priv_validator_key.json",
                                      "priv_validator_state.json"}
           or f.endswith((".pem", ".key", ".p12", ".pfx", ".jks"))
           or ("/keys/" in f and f.endswith(".json"))]
    if bad:
        raise CheckFailed(f"key-like files are tracked: {bad}")
    return {"repo_safety_script": str(script.relative_to(REPO)) if script.exists() else "absent",
            "tracked_key_files": 0}


BUILD_ENV_KEYS = ("GOFLAGS", "GOOS", "GOARCH", "CGO_ENABLED", "GOAMD64", "GOEXPERIMENT", "GOFIPS140", "GODEBUG")


def build_info(path: Path) -> str:
    """Return `go version -m` output, which records the settings that produced the binary."""
    try:
        return run(["go", "version", "-m", str(path)], cwd=NODE_DIR).stdout.strip()
    except (CheckFailed, OSError) as exc:
        return f"unavailable: {exc}"


def _go_version() -> str:
    try:
        return run(["go", "version"], cwd=NODE_DIR).stdout.strip()
    except (CheckFailed, OSError) as exc:
        return f"unavailable: {exc}"


def reproducibility_diagnostics(first: Path, rebuild: Path, second: Path, first_sha: str,
                                rebuild_sha: str, second_sha: str) -> dict:
    """Everything needed to attribute a rebuild mismatch without a rerun."""
    return {
        "first_sha256": first_sha,
        "rebuild_sha256": rebuild_sha,
        "second_rebuild_sha256": second_sha,
        "first_matches_second": first_sha == second_sha,
        "rebuild_matches_second": rebuild_sha == second_sha,
        "go_version": _go_version(),
        "env": {k: os.environ.get(k, "") for k in BUILD_ENV_KEYS},
        "first_build_info": build_info(first),
        "rebuild_build_info": build_info(rebuild),
    }


def c12_reproducible(ctx) -> dict:
    again = ctx["workdir"] / "build" / "svc-node-rebuild"
    run(["go", "build", "-trimpath", "-buildvcs=false", "-o", str(again), "./cmd/svc-node"], cwd=NODE_DIR)
    a = sha256_file(ctx["svc"])
    b = sha256_file(again)
    if a != b:
        third = ctx["workdir"] / "build" / "svc-node-rebuild-2"
        run(["go", "build", "-trimpath", "-buildvcs=false", "-o", str(third), "./cmd/svc-node"], cwd=NODE_DIR)
        c = sha256_file(third)
        report = ctx["workdir"] / "build" / "c12-reproducibility.json"
        report.write_text(json.dumps(
            reproducibility_diagnostics(ctx["svc"], again, third, a, b, c), indent=2) + "\n")
        raise CheckFailed(
            f"rebuild differs: first={a[:12]} rebuild={b[:12]} second_rebuild={c[:12]} "
            f"(second rebuild {'matches the first' if c == a else 'matches the rebuild' if c == b else 'matches neither'}); "
            f"diagnostics: {report}")
    return {"sha256": a, "reproducible_with_trimpath": True}


def c13_liveness_threshold(ctx) -> dict:
    """Validators holding more than one third of power must halt finality."""
    svc, comet = ctx["svc"], ctx["comet"]
    validators = ctx["validators"]
    if len(validators) < 4:
        return {"skipped": "needs at least 4 validators"}
    # CometBFT finalises only with strictly more than 2/3 of voting power. With
    # equal power, stopping n - floor(2n/3) validators leaves at most 2/3.
    stop_count = len(validators) - (2 * len(validators)) // 3
    stopped = validators[-stop_count:]
    survivors = [n for n in ctx["nodes"] if n not in stopped]
    for n in stopped:
        n.stop()
    wait_until(lambda: all(n.proc is None or n.proc.poll() is not None for n in stopped),
               30, "validators to stop")
    try:
        last = None
        stable_since = time.time()
        while time.time() - stable_since < 4.0:
            current = {n.name: n.committed_height() for n in survivors}
            if current != last:
                last = current
                stable_since = time.time()
            time.sleep(0.5)
        stalled = last
        time.sleep(4.0)
        after = {n.name: n.committed_height() for n in survivors}
        if after != stalled:
            raise CheckFailed(
                f"{stop_count}/{len(validators)} validators stopped but finality continued: {stalled} -> {after}")
    finally:
        for n in stopped:
            n.start(svc, comet)
            wait_port(n.rpc_port, 45, host=n.rpc_host)
    base = max(stalled.values())
    wait_until(lambda: all(n.height() >= base + 2 for n in survivors), 120,
               "chain to resume after the stopped validators return")
    wait_until(lambda: min(n.height() for n in ctx["nodes"]) >= base + 2, 120,
               "restarted validators to catch up")
    h = min(n.height() for n in ctx["nodes"]) - 1
    hashes = {n.name: n.rpc.block(h)["block"]["header"]["app_hash"] for n in ctx["nodes"]}
    if len(set(hashes.values())) != 1:
        raise CheckFailed(f"app hash differs after liveness recovery: {hashes}")
    return {"stopped_validators": [n.name for n in stopped],
            "validator_count": len(validators),
            "stalled_committed_heights": stalled,
            "resumed_height": h,
            "app_hash": hashes[ctx["nodes"][0].name],
            "rule": f"{len(validators)} equal-power validators need more than 2/3; "
                    f"{len(validators) - stop_count} cannot finalise"}


def c14_cross_node_replay(ctx) -> dict:
    svc = ctx["svc"]
    validators = ctx["validators"]
    target = validators[2]
    rpc_target = f"tcp://{target.rpc_host}:{target.rpc_port}"
    dry = json.loads(run([str(svc), "tx", "transfer", "--key", str(ctx["keys"]["treasury"]),
                          "--chain-id", CHAIN_ID, "--to", ctx["bob"], "--amount", "1",
                          "--nonce", "0", "--dry-run", "--rpc", rpc_target]).stdout)
    res = target.rpc.broadcast(json.dumps(dry["tx"]).encode())
    if res["check_tx"]["code"] != 3:
        raise CheckFailed(f"stale nonce accepted on a different node: {res}")
    amount = 3 * ASVC
    sent = json.loads(run([str(svc), "tx", "transfer", "--key", str(ctx["keys"]["alice"]),
                           "--chain-id", CHAIN_ID, "--to", ctx["bob"], "--amount", str(amount),
                           "--rpc", rpc_target]).stdout)
    if sent["code"] != 0:
        raise CheckFailed(f"transfer through {target.name} failed: {sent}")
    wait_until(lambda: all(int(n.rpc.query_json("/balance", ctx["bob"].encode())["liquid"]) >= amount
                           for n in ctx["nodes"]), 60,
               "cross-node transfer to be visible on every node")
    balances = {n.name: n.rpc.query_json("/balance", ctx["bob"].encode())["liquid"] for n in ctx["nodes"]}
    if len(set(balances.values())) != 1:
        raise CheckFailed(f"bob balance differs across nodes: {balances}")
    return {"stale_nonce_code": res["check_tx"]["code"], "submitted_via": target.name,
            "tx_hash": sent["hash"], "height": sent["height"],
            "bob": balances[ctx["nodes"][0].name]}


def rss_kib(pid: int) -> int:
    try:
        for line in Path(f"/proc/{pid}/status").read_text().splitlines():
            if line.startswith("VmRSS:"):
                return int(line.split()[1])
    except (OSError, ValueError):
        return -1
    return -1


def mempool_cap(node: Node) -> int:
    text = (node.home / "config" / "config.toml").read_text()
    section = False
    for line in text.splitlines():
        line = line.strip()
        if line.startswith("["):
            section = line == "[mempool]"
            continue
        if section and line.startswith("size"):
            return int(line.split("=", 1)[1].strip())
    raise CheckFailed(f"{node.name}: no mempool.size in config.toml")


def unconfirmed(rpc: RPC) -> int:
    return int(rpc.call("num_unconfirmed_txs", timeout=10.0)["n_txs"])


def post_raw(url: str, body: bytes, timeout: float) -> tuple[int, bytes]:
    req = urllib.request.Request(url, data=body, headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            return resp.status, resp.read(4096)
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read(4096)
    except Exception as exc:  # noqa: BLE001 - a refused connection is a measured outcome
        return 0, str(exc).encode()


class _Conn:
    """One keep-alive HTTP connection, so a burst measures the node and not the
    cost of opening a socket per request."""

    def __init__(self, url: str):
        rest = url.split("//", 1)[1]
        host, port = rest.split(":")
        self.host = host
        self.port = int(port)
        self.conn: http.client.HTTPConnection | None = None

    def post(self, body: bytes, timeout: float = 15.0) -> tuple[int, bytes]:
        try:
            if self.conn is None:
                self.conn = http.client.HTTPConnection(self.host, self.port, timeout=timeout)
            self.conn.request("POST", "/", body, {"Content-Type": "application/json"})
            resp = self.conn.getresponse()
            data = resp.read(8192)
            return resp.status, data
        except Exception as exc:  # noqa: BLE001 - a refused connection is a measured outcome
            self.close()
            return 0, str(exc).encode()

    def close(self) -> None:
        if self.conn is not None:
            try:
                self.conn.close()
            finally:
                self.conn = None


def c17_load_containment(ctx, txs: int, seconds: float) -> dict:
    """Flood every RPC with valid signed transactions and oversized bodies.

    Two phases. First a burst of signed transactions, fast enough to fill the
    mempool, which is where a missing or raised cap would show. Then a sustained
    flood of replays for `seconds`, which is where liveness under load shows.

    Acceptance criteria, all measured:
      1. the mempool never holds more than its configured size
      2. the chain advances by >= 3 blocks during the sustained phase
      3. no oversized body is accepted
      4. no node process exits and resident memory growth stays bounded
      5. after the flood the mempool drains to <= 5% of its cap and the chain
         still advances
    """
    validators = ctx["validators"]
    svc = ctx["svc"]
    rpc0 = validators[0].rpc
    cap = mempool_cap(validators[0])
    acct = rpc0.query_json("/account", ctx["treasury"].encode())
    base_nonce = int(acct["nonce"])

    signed: list[bytes] = []
    for i in range(txs):
        proc = run([
            str(svc), "tx", "transfer", "--key", str(ctx["keys"]["treasury"]),
            "--chain-id", CHAIN_ID, "--to", ctx["alice"], "--amount", "1",
            "--nonce", str(base_nonce + i), "--dry-run", "--rpc", rpc0.url,
        ], check=False)
        if proc.returncode != 0:
            raise CheckFailed(f"load: could not sign tx {i}: {proc.stderr.strip()[:200]}")
        signed.append(json.dumps(json.loads(proc.stdout)["tx"]).encode())

    before = {n.name: {"height": n.height(), "rss": rss_kib(n.proc.pid)} for n in validators}
    before["comet"] = {n.name: rss_kib(cometbft_child_pid(n.proc.pid)) for n in validators}
    start_height = max(v["height"] for v in before.values() if isinstance(v, dict) and "height" in v)

    samples: list[dict] = []
    stop = threading.Event()

    def sample() -> None:
        while not stop.is_set():
            row = {"t": round(time.time(), 3)}
            for n in validators:
                try:
                    row[n.name] = {"height": n.height(timeout=5.0),
                                   "mempool": unconfirmed(n.rpc)}
                except Exception as exc:  # noqa: BLE001 - a dead node is a measured outcome
                    row[n.name] = {"error": str(exc)[:120]}
            samples.append(row)
            time.sleep(0.05)

    def flood_chunk(chunk: list[bytes], index: int) -> tuple[int, int, dict[str, int]]:
        """Synchronous broadcast over one keep-alive connection.

        Sync, not async: `broadcast_tx_async` returns before CheckTx runs, so its
        "accepted" count says nothing about admission. Sync returns the CheckTx
        code, which is the only honest admission signal.
        """
        conn = _Conn(validators[index % len(validators)].rpc.url)
        ok = bad = 0
        reasons: dict[str, int] = {}
        try:
            for raw in chunk:
                body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "broadcast_tx_sync",
                                   "params": {"tx": base64.b64encode(raw).decode()}}).encode()
                status, payload = conn.post(body)
                if status != 200:
                    bad += 1
                    reasons[f"http {status}"] = reasons.get(f"http {status}", 0) + 1
                    continue
                try:
                    parsed = json.loads(payload)
                except json.JSONDecodeError:
                    bad += 1
                    reasons["not json"] = reasons.get("not json", 0) + 1
                    continue
                if parsed.get("error"):
                    bad += 1
                    msg = str(parsed["error"].get("message", "rpc error"))[:80]
                    reasons[msg] = reasons.get(msg, 0) + 1
                    continue
                code = int(parsed.get("result", {}).get("code", 0))
                if code == 0:
                    ok += 1
                else:
                    bad += 1
                    key = f"code {code}"
                    reasons[key] = reasons.get(key, 0) + 1
        finally:
            conn.close()
        return ok, bad, reasons

    sampler = threading.Thread(target=sample, daemon=True)
    sampler.start()
    accepted = rejected = 0
    reject_reasons: dict[str, int] = {}
    try:
        workers = 16
        chunks = [signed[i::workers] for i in range(workers)]
        with ThreadPoolExecutor(max_workers=workers) as pool:
            results = list(pool.map(lambda pair: flood_chunk(*pair),
                                    ((chunk, i) for i, chunk in enumerate(chunks))))
        for ok, bad, reasons in results:
            accepted += ok
            rejected += bad
            for reason, count in reasons.items():
                reject_reasons[reason] = reject_reasons.get(reason, 0) + count

        big_tx = os.urandom(100 * 1024)
        big_status, big_payload = post_raw(
            validators[0].rpc.url,
            json.dumps({"jsonrpc": "2.0", "id": 1, "method": "broadcast_tx_sync",
                        "params": {"tx": base64.b64encode(big_tx).decode()}}).encode(),
            20.0)
        big_text = big_payload.decode("utf-8", "replace")
        big_refused = big_status != 200 or '"error"' in big_text
        oversized = [b"{" + b"x" * (1 << 20) + b"}" for _ in range(64)]
        oversized_status: list[int] = []
        with ThreadPoolExecutor(max_workers=4) as pool:
            for status, _ in pool.map(
                    lambda body: post_raw(validators[0].rpc.url, body, 20.0), oversized):
                oversized_status.append(status)

        # Sustained phase: replay the same signed transactions at a fixed rate.
        # Replays are rejected as stale nonces, so the load is pure request
        # pressure, which is what liveness has to survive.
        sustained_start = max(n.height() for n in validators)
        deadline = time.time() + seconds
        sent = 0
        with ThreadPoolExecutor(max_workers=4) as pool:
            while time.time() < deadline:
                batch = [signed[(sent + i) % len(signed)] for i in range(40)]
                list(pool.map(lambda pair: flood_chunk(*pair),
                              ((batch[i::4], i) for i in range(4))))
                sent += len(batch)
    finally:
        stop.set()
        sampler.join(timeout=10)

    max_mempool = 0
    for row in samples:
        for name, value in row.items():
            if isinstance(value, dict) and "mempool" in value:
                max_mempool = max(max_mempool, value["mempool"])
    heights = [row[n.name]["height"] for row in samples for n in validators
               if isinstance(row.get(n.name), dict) and "height" in row[n.name]]
    advanced_during = (max(heights) - start_height) if heights else 0
    sustained_end = max(n.height() for n in validators)
    advanced_sustained = sustained_end - sustained_start

    drain_deadline = time.time() + 60
    drained = False
    while time.time() < drain_deadline:
        if unconfirmed(rpc0) <= max(5, cap // 20):
            drained = True
            break
        time.sleep(1.0)
    after_height = max(n.height() for n in validators)
    time.sleep(2.0)
    still_advancing = max(n.height() for n in validators) > after_height
    final_mempool = unconfirmed(rpc0)
    final_nonce = int(rpc0.query_json("/account", ctx["treasury"].encode())["nonce"])
    committed = final_nonce - base_nonce

    growth = {}
    for n in validators:
        growth[n.name] = {
            "svc_node_kib": rss_kib(n.proc.pid) - before[n.name]["rss"],
            "cometbft_kib": rss_kib(cometbft_child_pid(n.proc.pid)) - before["comet"][n.name],
        }
    alive = [n.name for n in validators if n.proc.poll() is None]

    accepted_oversized = [s for s in oversized_status if s == 200]

    metrics = {
        "mempool_cap": cap,
        "transactions_signed": len(signed),
        "burst_admitted": accepted,
        "burst_rejected": rejected,
        "reject_reasons": reject_reasons,
        "max_mempool_observed": max_mempool,
        "sustained_requests": sent,
        "blocks_advanced_burst": advanced_during,
        "blocks_advanced_sustained": advanced_sustained,
        "oversized_http_statuses": sorted(set(oversized_status)),
        "oversize_tx_bytes": len(big_tx),
        "oversize_tx_status": big_status,
        "oversize_tx_refused": big_refused,
        "oversize_tx_response": big_text[:160],
        "mempool_cap_exercised": max_mempool >= (cap * 9) // 10,
        "single_account_mempool_slots": max_mempool,
        "final_mempool": final_mempool,
        "committed_transfers": committed,
        "rss_growth_kib": growth,
        "samples": len(samples),
    }
    # CheckTx admits only the exact next nonce, so one account can hold at most
    # one mempool slot. A flood from a single account therefore cannot fill the
    # cap; if that rule regresses, this bound fails.
    if max_mempool > 2:
        raise CheckFailed(f"one account held {max_mempool} mempool slots: {metrics}")
    if max_mempool > cap:
        raise CheckFailed(f"mempool held {max_mempool} transactions, cap is {cap}: {metrics}")
    if advanced_sustained < 3:
        raise CheckFailed(f"chain advanced {advanced_sustained} blocks during the sustained phase: {metrics}")
    if not big_refused:
        raise CheckFailed(f"a {len(big_tx)} byte transaction was accepted: {big_text[:200]}")
    if accepted_oversized:
        raise CheckFailed(f"oversized body accepted with HTTP 200: {accepted_oversized[:3]}")
    if len(alive) != len(validators):
        raise CheckFailed(f"node exited during the flood: alive {alive}")
    if any(g["svc_node_kib"] > 256 * 1024 for g in growth.values()):
        raise CheckFailed(f"svc-node memory grew more than 256 MiB: {growth}")
    if any(g["cometbft_kib"] > 512 * 1024 for g in growth.values()):
        raise CheckFailed(f"cometbft memory grew more than 512 MiB: {growth}")
    if not drained:
        raise CheckFailed(f"mempool did not drain within 60s: {final_mempool} of {cap}")
    if not still_advancing:
        raise CheckFailed("chain stopped advancing after the flood")
    if committed < accepted:
        raise CheckFailed(f"only {committed} of {accepted} admitted transfers committed: {metrics}")

    return metrics


def c15_genesis_tamper(ctx) -> dict:
    svc = ctx["svc"]
    src = ctx["genesis_path"]
    doc = json.loads(src.read_text())
    work = ctx["workdir"] / "tamper"
    work.mkdir(exist_ok=True)
    results = {}

    def check(label, mutate):
        d = json.loads(json.dumps(doc))
        mutate(d)
        path = work / f"{label}.json"
        path.write_text(json.dumps(d, indent=2))
        proc = run([str(svc), "genesis", "verify", "--file", str(path)], check=False)
        if proc.returncode == 0:
            raise CheckFailed(f"tampered genesis accepted: {label}")
        results[label] = "rejected"

    def set_total(d):
        for a in d["app_state"]["allocations"]:
            if a["id"] == "treasury":
                a["total"] = "50000000000000001"

    check("treasury_total", set_total)
    check("max_supply", lambda d: d["app_state"].__setitem__("max_supply", "2000000000000000000"))
    check("chain_id", lambda d: d.__setitem__("chain_id", "svc-testnet-1"))

    home = work / "home"
    if home.exists():
        shutil.rmtree(home)
    shutil.copytree(ctx["validators"][0].home, home)
    evil = dict(doc)
    evil["chain_id"] = "svc-local-evil-1"
    (home / "config" / "genesis.json").write_text(json.dumps(evil, indent=2))
    proc = run([str(svc), "start", "--home", str(home), "--cometbft", "/nonexistent"],
               check=False, timeout=30)
    output = (proc.stdout or "") + (proc.stderr or "")
    if proc.returncode == 0 or "refuse to start" not in output:
        raise CheckFailed(f"node started with a mismatched genesis: {proc.returncode} {output[-300:]}")
    results["node_start"] = "refused"
    return results


def main() -> int:
    parser = argparse.ArgumentParser(description="SVC local devnet integration harness")
    parser.add_argument("--workdir", default="", help="working directory (default: mktemp)")
    parser.add_argument("--validators", type=int, default=4)
    parser.add_argument("--full-nodes", type=int, default=1)
    parser.add_argument("--json-out", default="")
    parser.add_argument("--keep", action="store_true", help="keep the work directory")
    parser.add_argument("--skip-partition", action="store_true")
    parser.add_argument("--network-mode", choices=["auto", "netns", "loopback"], default="auto")
    parser.add_argument("--latency-ms", type=int, default=0, help="netns-only one-way delay for C16")
    parser.add_argument("--base-port", type=int, default=0,
                        help="pin the node port block base; 0 picks a free block")
    parser.add_argument("--loss-percent", type=float, default=0.0, help="netns-only packet loss for C16")
    parser.add_argument("--skip-load", action="store_true", help="skip C17 load containment")
    parser.add_argument("--load-txs", type=int, default=1100,
                        help="signed transactions to flood in C17 (default 1100, above the 1000 mempool cap)")
    parser.add_argument("--load-seconds", type=float, default=10.0,
                        help="sustained replay flood duration in C17 (default 10)")
    args = parser.parse_args()
    if args.validators < 4:
        parser.error("--validators must be at least 4: C2, C8, C9 and C14 need a"
                     " majority that outlives one or two stopped validators")

    workdir = Path(args.workdir) if args.workdir else Path(tempfile.mkdtemp(prefix="svc-devnet-"))
    workdir = workdir.resolve()
    for sub in ["nodes", "keys", "logs", "build"]:
        (workdir / sub).mkdir(parents=True, exist_ok=True)
    os.chmod(workdir / "keys", 0o700)

    mode = args.network_mode
    if mode == "auto":
        mode = "netns" if netns_available() else "loopback"
    log(f"network isolation mode: {mode}")
    report = Report()
    report.metrics["network_mode"] = mode
    nodes = []
    ctx = {"workdir": workdir, "network_mode": mode}
    started_at = time.time()

    try:
        svc, comet = build_binaries(workdir / "build")
        ctx.update({"svc": svc, "comet": comet})
        report.metrics["svc_node_sha256"] = sha256_file(svc)
        report.metrics["cometbft_sha256"] = sha256_file(comet)
        report.metrics["svc_node_version"] = run([str(svc), "version"]).stdout.strip()
        report.metrics["cometbft_version"] = run([str(comet), "version"]).stdout.strip()
        report.metrics["go_version"] = run(["go", "version"]).stdout.strip()
        report.metrics["cometbft_module"] = COMETBFT_VERSION

        nodes = init_nodes(workdir, svc, args.validators, args.full_nodes, mode, args.base_port)
        setup_topology(nodes, mode)
        keys = make_keys(workdir, svc)
        genesis_path, genesis_info = build_genesis(workdir, svc, nodes, keys)
        genesis_sha = sha256_file(genesis_path)
        ctx.update({
            "nodes": nodes,
            "validators": [n for n in nodes if n.validator],
            "full": [n for n in nodes if not n.validator],
            "keys": keys,
            "genesis_path": genesis_path,
            "genesis_sha": genesis_sha,
            "alice": key_address(svc, keys["alice"]),
            "bob": key_address(svc, keys["bob"]),
            "treasury": key_address(svc, keys["treasury"]),
        })
        report.metrics.update({
            "chain_id": CHAIN_ID,
            "network_id": NETWORK_ID,
            "genesis_sha256": genesis_sha,
            "genesis_time": genesis_info["genesis_time"],
            "validators": [{"name": n.name, "node_id": n.node_id,
                            "validator_address": n.validator_address,
                            "p2p_port": n.p2p_port, "rpc_port": n.rpc_port}
                           for n in nodes],
        })

        start_nodes(nodes, svc, comet, wait_height=1)
        log(f"nodes started: {node_heights(nodes)}")
        ctx["powers"] = validator_powers(json.loads(genesis_path.read_text()))

        if not report.run("C1_shared_genesis_identity",
                          "All nodes serve byte-identical genesis with the same chain/network ID and validator set",
                          lambda: c1_identity(ctx)):
            raise CheckFailed("genesis identity failed; aborting")
        report.run("C2_peer_discovery",
                   "Validators mesh and a full node discovers peers from one seed", lambda: c2_discovery(ctx))
        if not report.run("C3_block_sync_and_state_consistency",
                          "All nodes agree on block hash and app hash at a common height and keep advancing",
                          lambda: c3_sync(ctx)):
            raise CheckFailed("no consistent block production; aborting")
        report.run("C4_bft_commit_finality",
                   "A commit carries signatures from >2/3 of voting power and links the block chain",
                   lambda: c4_finality(ctx))
        report.run("C5_transaction_validation_and_commit",
                   "A signed transfer commits and balances and supply agree on every node",
                   lambda: c5_transfer(ctx))
        report.run("C6_invalid_transaction_rejection",
                   "Signature, chain ID, nonce, balance, fee, recipient and locked-pool violations are rejected",
                   lambda: c6_rejections(ctx))
        report.run("C7_monthly_vesting_claim",
                   "Exactly one 48-tranche founder tranche is claimable and accounting is enforced",
                   lambda: c7_vesting(ctx))
        report.run("C8_restart_and_recovery",
                   "A stopped validator restarts from disk, re-syncs and reaches the same app hash",
                   lambda: c8_restart(ctx))
        report.run("C9_partition_and_rejoin",
                   "An isolated validator stalls, the majority finalises, and the node rejoins to the same state",
                   lambda: c9_partition(ctx, args.skip_partition))
        report.run("C16_latency_and_loss",
                   "A delayed/lossy validator keeps up, the majority finalises, and the node recovers to the same state",
                   lambda: c16_latency_and_loss(ctx, args.latency_ms, args.loss_percent))
        if args.skip_load:
            log("C17_load_containment skipped by --skip-load")
        else:
            report.run("C17_load_containment",
                       "Under a signed-transaction burst and a sustained replay flood the chain keeps "
                       "finalising, an over-size transaction is refused, memory stays bounded and the "
                       "mempool drains",
                       lambda: c17_load_containment(ctx, args.load_txs, args.load_seconds))
        report.run("C10_key_safety",
                   "Key files are 0600, homes 0700, genesis holds no keys and logs leak no key material",
                   lambda: c10_key_safety(ctx))
        report.run("C11_repository_secret_scan",
                   "Repository safety scan passes and no key material is tracked in git",
                   lambda: c11_repo_scan(ctx))
        report.run("C12_reproducible_build",
                   "A second -trimpath build of svc-node is byte-identical",
                   lambda: c12_reproducible(ctx))
        report.run("C13_liveness_threshold",
                   "Validators holding more than one third of power cannot finalise; the chain resumes when they return",
                   lambda: c13_liveness_threshold(ctx))
        report.run("C14_cross_node_replay_and_execution",
                   "A stale nonce is rejected on another node and a fresh transfer executes there",
                   lambda: c14_cross_node_replay(ctx))
        report.run("C15_genesis_tamper_rejection",
                   "Altered allocations, max supply, chain ID or genesis refuse verification and startup",
                   lambda: c15_genesis_tamper(ctx))
    except Exception as exc:  # noqa: BLE001 - top-level harness failure
        log(f"harness aborted: {exc}")
        report.criteria.append({"id": "harness", "description": "harness completed",
                                "passed": False, "details": {"error": str(exc)}})
    finally:
        for n in nodes:
            try:
                n.stop()
            except Exception:  # noqa: BLE001
                pass
        if nodes:
            teardown_topology(nodes)
        if not report.all_passed():
            for n in nodes:
                log(f"--- {n.name} log tail ---\n{n.tail(40)}")

    evidence = {
        "harness": "svc-local-devnet",
        "generated_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "duration_seconds": round(time.time() - started_at, 1),
        "workdir": str(workdir),
        "repo_commit": run(["git", "rev-parse", "HEAD"], cwd=REPO, check=False).stdout.strip(),
        "git_dirty": bool(run(["git", "status", "--porcelain"], cwd=REPO, check=False).stdout.strip()),
        "platform": {"system": os.uname().sysname, "release": os.uname().release,
                     "machine": os.uname().machine, "python": sys.version.split()[0]},
        "criteria": report.criteria,
        "metrics": report.metrics,
        "passed": report.all_passed(),
        "local_devnet_only": True,
        "tokens_have_no_value": True,
    }
    if args.json_out:
        out = Path(args.json_out)
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_text(json.dumps(evidence, indent=2) + "\n")
        log(f"evidence written to {out}")
    else:
        print(json.dumps(evidence, indent=2))

    if not args.keep and not args.workdir:
        shutil.rmtree(workdir, ignore_errors=True)
    return 0 if report.all_passed() else 1


if __name__ == "__main__":
    sys.exit(main())
