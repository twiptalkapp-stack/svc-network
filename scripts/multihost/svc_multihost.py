#!/usr/bin/env python3
"""SSH orchestration harness for a disposable private SVC testnet.

The harness drives several already-prepared machines over SSH through a full
validator lifecycle: safe preflight, per-host node-home init, public-identity
exchange, one coordinator-built genesis, hash-verified distribution, peer
configuration, start, health checks and (optionally) a stop/restart/rejoin
check. It writes machine-readable evidence.

Safety properties, enforced in code:

* Private validator, node and signer keys are generated on each host by
  ``svc-node init`` and are never read, copied or uploaded by this harness.
* Only public artifacts move between machines: identity JSON (public fields),
  ``genesis.json`` and ``peers.txt``. Transfers are rejected if the payload
  looks like secret key material.
* Every upload is SHA-256 verified on the remote host.
* ``orchestration_only`` is set when all hosts share one machine identity
  (for example an SSH loopback rehearsal). Such a run is never reported as
  multi-host evidence.

This is private/disposable testnet engineering. It embeds no public chain ID,
genesis, seed, checkpoint or economic parameter and starts no public network.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import time
from dataclasses import dataclass, field
from pathlib import Path

HARNESS_NAME = "svc-multihost"
HARNESS_VERSION = "0.1.0"
SCHEMA_VERSION = 1

PRIVATE_KEY_BASENAMES = {
    "priv_validator_key.json",
    "node_key.json",
    "priv_validator_state.json",
    "id_rsa",
    "id_ed25519",
    "id_ecdsa",
    "id_dsa",
}
PRIVATE_KEY_SUFFIXES = (".pem", ".key", ".p12", ".pfx", ".jks", ".keystore", ".ppk")
SECRET_CONTENT_PATTERNS = [
    re.compile(rb"-----BEGIN (RSA |EC |OPENSSH |DSA |PGP )?PRIVATE KEY-----"),
    re.compile(rb'"priv_key"\s*:'),
    re.compile(rb'"private_key"\s*:'),
    re.compile(rb'"secret"\s*:'),
]


def poll_for_height(probe, target: int, deadline: float, interval: float,
                    sleep=time.sleep, clock=time.time):
    """Poll a node until it reports a height >= target, or the deadline passes.

    Returns (recovered, last_height, polls, last_error) so a timeout can be
    reported with the evidence needed to tell "still syncing" from "RPC down".
    """
    last_height = None
    last_error = ""
    polls = 0
    while clock() < deadline:
        polls += 1
        rc, height, err = probe()
        if rc == 0 and height is not None:
            last_height = height
            if height >= target:
                return True, last_height, polls, last_error
        else:
            last_error = (err or "").strip()[-200:]
        sleep(interval)
    return False, last_height, polls, last_error


class HarnessError(RuntimeError):
    pass


def now_utc() -> str:
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def looks_like_private_key(name: str, data: bytes) -> str:
    base = os.path.basename(name)
    if base in PRIVATE_KEY_BASENAMES:
        return f"forbidden private-key filename {base}"
    if base.endswith(PRIVATE_KEY_SUFFIXES):
        return f"forbidden private-key suffix on {base}"
    for pat in SECRET_CONTENT_PATTERNS:
        if pat.search(data):
            return f"payload matches secret pattern {pat.pattern!r}"
    return ""


class Result:
    def __init__(self, rc: int, out: str, err: str):
        self.rc = rc
        self.out = out
        self.err = err

    def json(self):
        try:
            return json.loads(self.out)
        except json.JSONDecodeError as exc:
            raise HarnessError(f"expected JSON output, got: {self.out[:400]!r} ({exc})")


class Transport:
    """Runs shell snippets and moves files. Implementations: SSH and local."""

    def run(self, script: str, timeout: float = 60.0) -> Result:  # pragma: no cover
        raise NotImplementedError

    def put_file(self, path: str, data: bytes, mode: int = 0o600) -> None:  # pragma: no cover
        raise NotImplementedError

    def get_file(self, path: str, timeout: float = 60.0) -> bytes:  # pragma: no cover
        raise NotImplementedError


class SSHTransport(Transport):
    def __init__(self, target: str, port: int, key: str, known_hosts: str,
                 strict: str = "accept-new", extra_opts: list[str] | None = None):
        self.target = target
        self.port = port
        self.key = key
        self.known_hosts = known_hosts
        self.strict = strict
        self.extra_opts = extra_opts or []

    def _base(self) -> list[str]:
        cmd = [
            "ssh",
            "-i", self.key,
            "-p", str(self.port),
            "-o", "BatchMode=yes",
            "-o", "IdentitiesOnly=yes",
            "-o", f"StrictHostKeyChecking={self.strict}",
            "-o", f"UserKnownHostsFile={self.known_hosts}",
            "-o", "ConnectTimeout=15",
            "-o", "ServerAliveInterval=15",
            "-o", "ServerAliveCountMax=3",
        ]
        for opt in self.extra_opts:
            cmd += ["-o", opt]
        cmd.append(self.target)
        return cmd

    def run(self, script: str, timeout: float = 60.0) -> Result:
        proc = subprocess.run(
            self._base() + ["bash -s"], input=script, text=True,
            capture_output=True, timeout=timeout,
        )
        return Result(proc.returncode, proc.stdout, proc.stderr)

    def put_file(self, path: str, data: bytes, mode: int = 0o600) -> None:
        q = shlex.quote(path)
        parent = shlex.quote(os.path.dirname(path))
        pre = subprocess.run(
            self._base() + [f"umask 077 && mkdir -p {parent} && cat > {q}"],
            input=data, capture_output=True, timeout=120,
        )
        if pre.returncode != 0:
            raise HarnessError(f"upload failed for {path}: {pre.stderr.decode(errors='replace')[:400]}")
        post = subprocess.run(
            self._base() + [f"chmod {mode:o} {q}"], capture_output=True, timeout=60,
        )
        if post.returncode != 0:
            raise HarnessError(f"chmod failed for {path}: {post.stderr.decode(errors='replace')[:400]}")

    def get_file(self, path: str, timeout: float = 60.0) -> bytes:
        proc = subprocess.run(
            self._base() + [f"cat {shlex.quote(path)}"], capture_output=True, timeout=timeout,
        )
        if proc.returncode != 0:
            raise HarnessError(f"download failed for {path}: {proc.stderr.decode(errors='replace')[:400]}")
        return proc.stdout


class LocalTransport(Transport):
    """Runs commands on the local machine in a per-host working directory.

    Used only to rehearse the orchestration logic on one machine. The
    orchestrator labels such runs ``orchestration_only``.
    """

    def __init__(self, workdir: str, env: dict[str, str] | None = None):
        self.workdir = workdir
        os.makedirs(workdir, exist_ok=True)
        self.env = os.environ.copy()
        if env:
            self.env.update(env)

    def run(self, script: str, timeout: float = 60.0) -> Result:
        proc = subprocess.run(
            ["bash", "-s"], input=script, text=True, capture_output=True,
            timeout=timeout, cwd=self.workdir, env=self.env,
        )
        return Result(proc.returncode, proc.stdout, proc.stderr)

    def put_file(self, path: str, data: bytes, mode: int = 0o600) -> None:
        os.makedirs(os.path.dirname(path) or ".", exist_ok=True)
        with open(path, "wb") as f:
            f.write(data)
        os.chmod(path, mode)

    def get_file(self, path: str, timeout: float = 60.0) -> bytes:
        with open(path, "rb") as f:
            return f.read()


def _parse_probe(text: str) -> dict[str, str]:
    facts: dict[str, str] = {}
    for line in text.splitlines():
        if not line.startswith("PROBE "):
            continue
        body = line[len("PROBE "):]
        if "=" not in body:
            continue
        k, v = body.split("=", 1)
        facts[k.strip()] = v.strip()
    return facts


KEY_PERMISSIONS = {
    "home": ("home_perm", "700"),
    "node_key": ("perm_node_key", "600"),
    "validator_key": ("perm_validator_key", "600"),
    "validator_state": ("perm_validator_state", "600"),
}


def key_permission_problems(facts: dict[str, str]) -> list[str]:
    """Return problems for key/home permissions. Missing values are failures.

    These facts must be re-probed after ``init`` creates the keys; the
    preflight probe runs before the home exists and reports nothing.
    """
    problems = []
    for key, (fact, want) in KEY_PERMISSIONS.items():
        val = facts.get(fact, "")
        if not val:
            problems.append(f"{key} permission not reported")
        elif val != want:
            problems.append(f"{key} perm {val} != {want}")
    return problems


def perm_probe_script(home: str) -> str:
    """Emit current permissions for the node home and its key files."""
    return f"""
set +e
H={_remote_path_expr(home)}
emit() {{ printf 'PROBE %s=%s\\n' "$1" "$2"; }}
emit home_perm "$(stat -c %a "$H" 2>/dev/null)"
emit perm_node_key "$(stat -c %a "$H/config/node_key.json" 2>/dev/null)"
emit perm_validator_key "$(stat -c %a "$H/config/priv_validator_key.json" 2>/dev/null)"
emit perm_validator_state "$(stat -c %a "$H/data/priv_validator_state.json" 2>/dev/null)"
emit probe_ok 1
"""


def _int(facts: dict[str, str], key: str, default: int = 0) -> int:
    try:
        return int(facts.get(key, "") or default)
    except ValueError:
        return default


def _remote_path_expr(p: str) -> str:
    """Quote a remote path but allow a leading $HOME/~ to expand remotely."""
    if p.startswith("$HOME"):
        return '"${HOME}"' + shlex.quote(p[len("$HOME"):])
    if p.startswith("~"):
        return '"${HOME}"' + shlex.quote(p[1:])
    return shlex.quote(p)


def probe_script(home: str, bin_dir: str, ports: dict[str, int]) -> str:
    return f"""
set +e
H={_remote_path_expr(home)}
B={_remote_path_expr(bin_dir)}
emit() {{ printf 'PROBE %s=%s\\n' "$1" "$2"; }}
emit uname_s "$(uname -s 2>/dev/null)"
emit uname_m "$(uname -m 2>/dev/null)"
emit hostname "$(hostname 2>/dev/null || cat /proc/sys/kernel/hostname 2>/dev/null || echo unknown)"
emit remote_home "$HOME"
emit machine_id "$(cat /etc/machine-id 2>/dev/null || cat /var/lib/dbus/machine-id 2>/dev/null || hostname 2>/dev/null || echo unknown)"
emit boot_id "$(cat /proc/sys/kernel/random/boot_id 2>/dev/null || echo unknown)"
emit user "$(id -un 2>/dev/null)"
emit uid "$(id -u 2>/dev/null)"
emit nproc "$(nproc 2>/dev/null || echo 1)"
emit clock "$(date +%s 2>/dev/null)"
mem_kb="$(awk '/^MemTotal:/{{print $2}}' /proc/meminfo 2>/dev/null)"
if [ -n "$mem_kb" ]; then emit mem_mb "$((mem_kb / 1024))"; else emit mem_mb 0; fi
parent="$(dirname "$H")"
mkdir -p "$parent" 2>/dev/null
free_mb="$(df -Pm "$parent" 2>/dev/null | awk 'NR==2{{print $4}}')"
emit disk_free_mb "${{free_mb:-0}}"
emit svc_node "$(command -v svc-node 2>/dev/null)"
emit svc_wallet "$(command -v svc-wallet 2>/dev/null)"
emit cometbft "$(command -v cometbft 2>/dev/null)"
emit bin_svc_node "$([ -x "$B/svc-node" ] && echo "$B/svc-node")"
emit bin_svc_wallet "$([ -x "$B/svc-wallet" ] && echo "$B/svc-wallet")"
emit bin_cometbft "$([ -x "$B/cometbft" ] && echo "$B/cometbft")"
emit home_exists "$([ -d "$H" ] && echo 1 || echo 0)"
emit home_nonempty "$([ -d "$H" ] && [ -n "$(ls -A "$H" 2>/dev/null)" ] && echo 1 || echo 0)"
emit home_perm "$(stat -c %a "$H" 2>/dev/null)"
emit perm_node_key "$(stat -c %a "$H/config/node_key.json" 2>/dev/null)"
emit perm_validator_key "$(stat -c %a "$H/config/priv_validator_key.json" 2>/dev/null)"
emit perm_validator_state "$(stat -c %a "$H/data/priv_validator_state.json" 2>/dev/null)"
if [ -f "$H/svc-node.pid" ]; then
  pid="$(cat "$H/svc-node.pid" 2>/dev/null)"
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then emit pid_running 1; else emit pid_running 0; fi
else
  emit pid_running 0
fi
# A listening socket is not the only thing that blocks a wildcard bind: any
# socket bound to the port on any local address does, including an outbound
# connection whose local address is this host's private IP. The node binds
# 0.0.0.0, so a listener-only check reports such a port free and the start then
# fails with "address already in use".
port_in_use() {{
  p="$1"
  if [ -r /proc/net/tcp ]; then
    hex=$(printf '%04X' "$p")
    grep -qiE ":$hex " /proc/net/tcp /proc/net/tcp6 2>/dev/null && return 0
    return 1
  fi
  if command -v ss >/dev/null 2>&1; then
    ss -H -ltn 2>/dev/null | awk '{{print $4}}' | grep -qE "[:.]$p$" && return 0
    ss -H -tan 2>/dev/null | awk '{{print $4}}' | grep -qE "[:.]$p$" && return 0
  elif command -v netstat >/dev/null 2>&1; then
    netstat -ltn 2>/dev/null | awk '{{print $4}}' | grep -qE "[:.]$p$" && return 0
    netstat -ant 2>/dev/null | awk '{{print $4}}' | grep -qE "[:.]$p$" && return 0
  fi
  return 1
}}
emit port_used_p2p "$(port_in_use {ports['p2p']} && echo 1 || echo 0)"
emit port_used_rpc "$(port_in_use {ports['rpc']} && echo 1 || echo 0)"
emit port_used_abci "$(port_in_use {ports['abci']} && echo 1 || echo 0)"
emit probe_ok 1
"""


@dataclass
class Host:
    name: str
    target: str
    home: str
    bin_dir: str
    p2p_port: int
    rpc_port: int
    abci_port: int
    p2p_advertise: str
    transport: Transport
    ssh_port: int = 22
    facts: dict[str, str] = field(default_factory=dict)
    identity: dict = field(default_factory=dict)
    doctor: dict = field(default_factory=dict)
    checks: dict[str, dict] = field(default_factory=dict)
    node_pid: str = ""

    def _binary(self, *fact_keys: str, default: str) -> str:
        for key in fact_keys:
            if self.facts.get(key):
                return self.facts[key]
        return default

    @property
    def svc_node(self) -> str:
        return self._binary("bin_svc_node", "svc_node", default="svc-node")

    @property
    def svc_wallet(self) -> str:
        return self._binary("bin_svc_wallet", "svc_wallet", default="svc-wallet")

    @property
    def cometbft(self) -> str:
        return self._binary("bin_cometbft", "cometbft", default="cometbft")

    def has_binaries(self) -> bool:
        return bool(self.facts.get("bin_svc_node") or self.facts.get("svc_node")) and \
            bool(self.facts.get("bin_svc_wallet") or self.facts.get("svc_wallet")) and \
            bool(self.facts.get("bin_cometbft") or self.facts.get("cometbft"))

    def run(self, script: str, timeout: float = 60.0) -> Result:
        return self.transport.run(script, timeout=timeout)

    def svc(self, args: list[str], timeout: float = 60.0) -> Result:
        cmd = " ".join([shlex.quote(self.svc_node)] + [shlex.quote(a) for a in args])
        return self.run(cmd, timeout=timeout)

    def record(self, cid: str, passed: bool, detail: str, **extra) -> None:
        self.checks[cid] = {"passed": passed, "detail": detail, **extra}


class Orchestrator:
    def __init__(self, args, inventory: dict):
        self.args = args
        self.inv = inventory
        self.net = inventory["network"]
        self.chain_id = self.net["chain_id"]
        self.network_id = self.net.get("network_id", self.chain_id)
        self.workdir = Path(args.workdir).resolve()
        self.workdir.mkdir(parents=True, exist_ok=True)
        self.evidence_dir = self.workdir / "evidence"
        self.evidence_dir.mkdir(exist_ok=True)
        self.hosts: list[Host] = []
        self.transfers: list[dict] = []
        self.criteria: list[dict] = []
        self.key_violations: list[str] = []
        self.genesis_path = self.workdir / "genesis.json"
        self.genesis_sha = ""
        self.peers = ""
        self.status = "failed"
        self.error = ""
        self.allocations_evidence: dict = {}
        self.keys_created = False

    # ---- setup -----------------------------------------------------------
    def build_hosts(self) -> None:
        ssh_cfg = self.inv.get("ssh", {})
        for i, spec in enumerate(self.inv["hosts"]):
            name = spec["name"]
            if self.args.transport == "ssh":
                transport = SSHTransport(
                    target=spec["ssh"],
                    port=int(spec.get("ssh_port", ssh_cfg.get("port", 22))),
                    key=self.args.ssh_key or ssh_cfg.get("key", ""),
                    known_hosts=self.args.known_hosts or ssh_cfg.get("known_hosts", ""),
                    strict=self.args.strict_host_key,
                    extra_opts=self.args.ssh_opt,
                )
            else:
                transport = LocalTransport(str(self.workdir / "hosts" / name))
            base = int(self.net.get("base_p2p_port", 26656))
            self.hosts.append(Host(
                name=name,
                target=spec.get("ssh", "local"),
                home=spec.get("home") or "$HOME/.svc/" + name,
                bin_dir=spec.get("bin_dir", self.args.bin_dir or "$HOME/.svc/bin"),
                p2p_port=int(spec.get("p2p_port", base + i * 10)),
                rpc_port=int(spec.get("rpc_port", int(self.net.get("base_rpc_port", 26657)) + i * 10)),
                abci_port=int(spec.get("abci_port", int(self.net.get("base_abci_port", 26658)) + i * 10)),
                p2p_advertise=spec.get("p2p_advertise", spec.get("p2p_host", "")),
                transport=transport,
                ssh_port=int(spec.get("ssh_port", ssh_cfg.get("port", 22))),
            ))

    def _normalize_paths(self, host: Host) -> None:
        remote_home = host.facts.get("remote_home", "")
        if remote_home:
            for attr in ("home", "bin_dir"):
                val = getattr(host, attr)
                if val.startswith("$HOME"):
                    setattr(host, attr, remote_home + val[len("$HOME"):])
                elif val.startswith("~"):
                    setattr(host, attr, remote_home + val[1:])

    def add_criterion(self, cid: str, desc: str, passed: bool, detail: str, **extra) -> None:
        self.criteria.append({"id": cid, "description": desc, "passed": passed,
                              "detail": detail, **extra})
        print(f"[multihost] {'PASS' if passed else 'FAIL'} {cid}: {desc}"
              + ("" if passed else f" ({detail})"), flush=True)

    # ---- file movement ---------------------------------------------------
    def put_public(self, host: Host, remote_path: str, data: bytes, label: str) -> str:
        bad = looks_like_private_key(remote_path, data)
        if bad:
            self.key_violations.append(f"{host.name}:{remote_path}: {bad}")
            raise HarnessError(f"refusing to upload secret-looking payload to {host.name}: {bad}")
        host.transport.put_file(remote_path, data, mode=0o600)
        remote_sha = host.run(f"sha256sum {shlex.quote(remote_path)} | awk '{{print $1}}'").out.strip()
        local_sha = sha256_bytes(data)
        if remote_sha != local_sha:
            raise HarnessError(f"{host.name}: upload checksum mismatch for {label}: {remote_sha} != {local_sha}")
        self.transfers.append({"direction": "upload", "host": host.name, "path": remote_path,
                               "label": label, "bytes": len(data), "sha256": local_sha})
        return local_sha

    def get_public(self, host: Host, remote_path: str, label: str) -> bytes:
        base = os.path.basename(remote_path)
        if base in PRIVATE_KEY_BASENAMES or base.endswith(PRIVATE_KEY_SUFFIXES):
            self.key_violations.append(f"{host.name}:{remote_path}: refused download")
            raise HarnessError(f"refusing to download private-key file {remote_path} from {host.name}")
        data = host.transport.get_file(remote_path)
        bad = looks_like_private_key(remote_path, data)
        if bad:
            self.key_violations.append(f"{host.name}:{remote_path}: {bad}")
            raise HarnessError(f"refusing to accept secret-looking download from {host.name}: {bad}")
        self.transfers.append({"direction": "download", "host": host.name, "path": remote_path,
                               "label": label, "bytes": len(data), "sha256": sha256_bytes(data)})
        return data

    # ---- phases ----------------------------------------------------------
    def preflight(self) -> None:
        ok = True
        details = []
        require_binaries = not self.args.upload_binaries
        for host in self.hosts:
            try:
                res = host.run(probe_script(host.home, host.bin_dir, {
                    "p2p": host.p2p_port, "rpc": host.rpc_port, "abci": host.abci_port}))
            except Exception as exc:  # noqa: BLE001
                host.record("preflight", False, f"ssh/probe failed: {exc}")
                ok = False
                details.append(f"{host.name}: unreachable ({exc})")
                continue
            facts = _parse_probe(res.out)
            host.facts = facts
            self._normalize_paths(host)
            if facts.get("probe_ok") != "1":
                host.record("preflight", False, f"probe did not complete: {res.err[:300]}")
                ok = False
                details.append(f"{host.name}: probe incomplete")
                continue
            problems = []
            if facts.get("uname_s") != "Linux":
                problems.append(f"os {facts.get('uname_s')} (Linux required for this build)")
            if facts.get("uname_m") not in ("x86_64", "amd64"):
                problems.append(f"arch {facts.get('uname_m')} (x86_64 required)")
            if require_binaries and not host.has_binaries():
                problems.append("svc-node/svc-wallet/cometbft not found")
            if _int(facts, "disk_free_mb") < self.args.min_disk_mb:
                problems.append(f"disk {facts.get('disk_free_mb')}MB < {self.args.min_disk_mb}MB")
            if _int(facts, "mem_mb") < self.args.min_mem_mb:
                problems.append(f"mem {facts.get('mem_mb')}MB < {self.args.min_mem_mb}MB")
            for p in ("p2p", "rpc", "abci"):
                if facts.get(f"port_used_{p}") == "1":
                    problems.append(f"port {p} in use")
            if facts.get("home_nonempty") == "1":
                problems.append(f"home {host.home} already populated (refusing to clobber keys)")
            if facts.get("pid_running") == "1":
                problems.append("node already running")
            if problems:
                host.record("preflight", False, "; ".join(problems))
                ok = False
                details.append(f"{host.name}: " + "; ".join(problems))
            else:
                host.record("preflight", True, "ok")
        self.add_criterion("H1_preflight",
                           "Every host passes SSH, OS, arch, binary, resource and port preflight", ok,
                           "; ".join(details) if details else "all hosts ok")

    def upload_binaries(self) -> None:
        if not self.args.upload_binaries:
            return
        src = Path(self.args.upload_binaries)
        ok = True
        details = []
        for host in self.hosts:
            for name in ("svc-node", "svc-wallet", "cometbft"):
                local = src / name
                if not local.exists():
                    ok = False
                    details.append(f"{host.name}: missing local {local}")
                    continue
                data = local.read_bytes()
                remote = f"{host.bin_dir}/{name}"
                try:
                    host.transport.put_file(remote, data, mode=0o755)
                    remote_sha = host.run(f"sha256sum {shlex.quote(remote)} | awk '{{print $1}}'").out.strip()
                    if remote_sha != sha256_bytes(data):
                        raise HarnessError(f"checksum mismatch for {name}")
                    host.facts[f"bin_{name.replace('-', '_')}"] = remote
                    self.transfers.append({"direction": "upload", "host": host.name, "path": remote,
                                           "label": name, "bytes": len(data), "sha256": remote_sha})
                except Exception as exc:  # noqa: BLE001
                    ok = False
                    details.append(f"{host.name}:{name}: {exc}")
        self.add_criterion("H2_binaries", "Operator binaries uploaded and checksum-verified on every host", ok,
                           "; ".join(details) if details else "uploaded")

    def init_homes(self) -> None:
        ok = True
        details = []
        for host in self.hosts:
            script = "set -e\n"
            script += f'"{host.svc_node}" init --home {shlex.quote(host.home)} --moniker {shlex.quote(host.name)} '
            script += f"--chain-id {shlex.quote(self.chain_id)} --network-id {shlex.quote(self.network_id)} "
            script += f"--rpc-host 127.0.0.1 --p2p-host 0.0.0.0 "
            script += f"--rpc-port {host.rpc_port} --p2p-port {host.p2p_port} --abci-port {host.abci_port}\n"
            try:
                res = host.run(script, timeout=120)
                if res.rc != 0:
                    raise HarnessError(res.err.strip() or res.out.strip())
                host.record("init", True, "ok")
            except Exception as exc:  # noqa: BLE001
                ok = False
                host.record("init", False, str(exc))
                details.append(f"{host.name}: {exc}")
        self.add_criterion("H3_init", "Each host initialises a fresh node home with local keys", ok,
                           "; ".join(details) if details else "all homes initialised")

    def collect_identities(self) -> None:
        ok = True
        details = []
        seen_nodes, seen_vals = set(), set()
        for host in self.hosts:
            try:
                res = host.svc(["identity", "--home", host.home,
                                "--public-host", host.p2p_advertise])
                if res.rc != 0:
                    raise HarnessError(res.err.strip() or res.out.strip())
                ident = res.json()
                bad = looks_like_private_key("identity.json", res.out.encode())
                if bad:
                    raise HarnessError(bad)
                if ident.get("chain_id") != self.chain_id:
                    raise HarnessError(f"chain_id {ident.get('chain_id')} != {self.chain_id}")
                if ident.get("network_id") != self.network_id:
                    raise HarnessError(f"network_id {ident.get('network_id')} != {self.network_id}")
                if not ident.get("node_id") or not ident.get("validator_pubkey"):
                    raise HarnessError("missing public identity fields")
                if ident["node_id"] in seen_nodes:
                    raise HarnessError("duplicate node_id")
                if ident["validator_pubkey"] in seen_vals:
                    raise HarnessError("duplicate validator_pubkey")
                seen_nodes.add(ident["node_id"])
                seen_vals.add(ident["validator_pubkey"])
                host.identity = ident
                host.record("identity", True, "ok")
            except Exception as exc:  # noqa: BLE001
                ok = False
                host.record("identity", False, str(exc))
                details.append(f"{host.name}: {exc}")
        self.add_criterion("H4_identity", "Public identities are unique and match chain/network", ok,
                           "; ".join(details) if details else f"{len(seen_nodes)} unique validators")

    def ensure_allocations(self) -> dict[str, str]:
        alloc = self.inv.get("allocations") or {}
        need = ["treasury", "founder", "founders", "participation"]
        if all(alloc.get(k) for k in need):
            self.allocations_evidence = {"provided_in_inventory": True,
                                         "addresses": {k: alloc[k] for k in need}}
            return {k: alloc[k] for k in need}
        if not self.args.create_allocations:
            raise HarnessError("inventory has no allocations and --create-allocations was not set")
        passphrase = os.environ.get("SVC_WALLET_PASSPHRASE", "")
        if not passphrase:
            raise HarnessError("--create-allocations requires SVC_WALLET_PASSPHRASE")
        wallet = shutil.which("svc-wallet")
        if not wallet:
            raise HarnessError("svc-wallet not on PATH for coordinator allocation creation")
        outdir = self.workdir / "allocations"
        outdir.mkdir(exist_ok=True)
        addrs = {}
        for name in need:
            path = outdir / f"{name}.wallet.json"
            if not path.exists():
                proc = subprocess.run(
                    [wallet, "create", "--out", str(path), "--network", "testnet",
                     "--chain-id", self.chain_id],
                    capture_output=True, text=True, env={**os.environ, "SVC_WALLET_PASSPHRASE": passphrase},
                )
                if proc.returncode != 0:
                    raise HarnessError(f"wallet create {name}: {proc.stderr.strip()[:300]}")
            info = subprocess.run([wallet, "inspect", "--key", str(path)],
                                  capture_output=True, text=True)
            if info.returncode != 0:
                raise HarnessError(f"wallet inspect {name}: {info.stderr.strip()[:300]}")
            addrs[name] = json.loads(info.stdout)["address"]
        # Record only public addresses and keystore hashes, never contents.
        self.allocations_evidence = {
            "addresses": addrs,
            "keystore_sha256": {p.name: sha256_file(p) for p in sorted(outdir.glob("*.wallet.json"))},
            "keystores_stay_local": True,
        }
        return addrs

    def build_genesis(self) -> None:
        addrs = self.ensure_allocations()
        ident_dir = self.workdir / "identities"
        ident_dir.mkdir(exist_ok=True)
        for host in self.hosts:
            if not host.identity:
                raise HarnessError(f"{host.name}: no identity")
            (ident_dir / f"{host.name}.json").write_text(json.dumps(host.identity, indent=2))
        cmd = [shutil.which("svc-node") or "svc-node", "genesis", "build",
               "--chain-id", self.chain_id, "--network-id", self.network_id,
               "--out", str(self.genesis_path),
               "--treasury-address", addrs["treasury"],
               "--founder-address", addrs["founder"],
               "--founders-address", addrs["founders"],
               "--participation-address", addrs["participation"]]
        peers = []
        for host in self.hosts:
            cmd += ["--validator", f"{host.name}:{host.identity['validator_pubkey']}:{self.args.power}"]
            peers.append(f"{host.identity['node_id']}@{host.p2p_advertise}:{host.p2p_port}")
        proc = subprocess.run(cmd, capture_output=True, text=True)
        if proc.returncode != 0:
            raise HarnessError(f"genesis build failed: {proc.stderr.strip()[:500]}")
        verify = subprocess.run([cmd[0], "genesis", "verify", "--file", str(self.genesis_path)],
                                capture_output=True, text=True)
        if verify.returncode != 0:
            raise HarnessError(f"genesis verify failed: {verify.stderr.strip()[:500]}")
        self.genesis_sha = sha256_file(self.genesis_path)
        self.peers = ",".join(peers)
        self.add_criterion("H5_genesis", "One coordinator-built genesis verifies and is hash-pinned", True,
                           f"sha256={self.genesis_sha}", genesis_sha256=self.genesis_sha,
                           validators=len(self.hosts))

    def distribute(self) -> None:
        data = self.genesis_path.read_bytes()
        peers = (self.peers + "\n").encode()
        ok = True
        details = []
        for host in self.hosts:
            try:
                remote_genesis = f"{host.home}/config/genesis.json"
                self.put_public(host, remote_genesis, data, "genesis.json")
                self.put_public(host, f"{host.home}/config/peers.txt", peers, "peers.txt")
                res = host.svc(["config", "peers", "--home", host.home,
                                "--persistent-peers", self.peers])
                if res.rc != 0:
                    raise HarnessError(f"config peers: {res.err.strip()[:300]}")
                host.record("distribute", True, "genesis+peers verified")
            except Exception as exc:  # noqa: BLE001
                ok = False
                host.record("distribute", False, str(exc))
                details.append(f"{host.name}: {exc}")
        self.add_criterion("H6_distribute", "Genesis and peer list delivered with remote SHA-256 match", ok,
                           "; ".join(details) if details else "all hosts match")

    def doctor_prestart(self) -> None:
        ok = True
        details = []
        for host in self.hosts:
            try:
                res = host.svc(["doctor", "--home", host.home], timeout=120)
                doc = res.json()
                host.doctor = doc
                if not doc.get("ok"):
                    errs = [c for c in doc.get("checks", []) if c.get("status") == "error"]
                    raise HarnessError(f"doctor errors: {errs}")
                host.record("doctor_prestart", True, "ok")
            except Exception as exc:  # noqa: BLE001
                ok = False
                host.record("doctor_prestart", False, str(exc))
                details.append(f"{host.name}: {exc}")
        self.add_criterion("H7_doctor_prestart", "Pre-start doctor reports no errors on every host", ok,
                           "; ".join(details) if details else "all ok")

    def _launch_script(self, host: Host) -> str:
        script = "set -e\n"
        script += f'cd {shlex.quote(host.home)}\n'
        script += 'if command -v setsid >/dev/null 2>&1; then\n'
        script += f'  setsid "{host.svc_node}" start --home {shlex.quote(host.home)} >> {shlex.quote(host.home)}/svc-node.log 2>&1 < /dev/null &\n'
        script += 'else\n'
        script += f'  nohup "{host.svc_node}" start --home {shlex.quote(host.home)} >> {shlex.quote(host.home)}/svc-node.log 2>&1 < /dev/null &\n'
        script += 'fi\n'
        script += 'pid=$!\n'
        script += f'echo "$pid" > {shlex.quote(host.home)}/svc-node.pid\n'
        script += 'echo "$pid"\n'
        return script

    def _log_tail(self, host: Host, lines: int = 20) -> str:
        try:
            res = host.run(
                f'tail -n {lines} {shlex.quote(host.home)}/svc-node.log 2>/dev/null || true',
                timeout=30)
            return res.out.strip()[-2000:]
        except Exception:  # noqa: BLE001
            return ""

    def start_nodes(self) -> None:
        ok = True
        details = []
        for host in self.hosts:
            try:
                res = host.run(self._launch_script(host), timeout=60)
                if res.rc != 0:
                    raise HarnessError(res.err.strip()[:300])
                host.node_pid = res.out.strip().splitlines()[-1] if res.out.strip() else ""
                host.record("start", True, f"pid {host.node_pid}")
            except Exception as exc:  # noqa: BLE001
                ok = False
                host.record("start", False, str(exc))
                details.append(f"{host.name}: {exc}")
        if ok:
            time.sleep(self.args.start_settle)
            for host in self.hosts:
                probe = host.run(
                    f'pid=$(cat {shlex.quote(host.home)}/svc-node.pid 2>/dev/null); '
                    f'if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then echo alive; else echo dead; fi',
                    timeout=30)
                if probe.out.strip() != "alive":
                    ok = False
                    tail = self._log_tail(host)
                    host.record("start", False, "process exited after launch", log_tail=tail)
                    details.append(f"{host.name}: process exited after launch; log: {tail}")
        self.add_criterion("H8_start", "Node process launched on every host", ok,
                           "; ".join(details) if details else "started and still running")

    def wait_health(self) -> None:
        deadline = time.time() + self.args.health_timeout
        last: dict = {}
        healthy = False
        while time.time() < deadline:
            healthy = True
            last = {}
            for host in self.hosts:
                try:
                    res = host.svc(["doctor", "--home", host.home,
                                    "--rpc", f"tcp://127.0.0.1:{host.rpc_port}"], timeout=60)
                    doc = res.json()
                    host.doctor = doc
                    checks = {c["name"]: c for c in doc.get("checks", [])}
                    height = int(checks.get("height", {}).get("detail", "0") or 0)
                    peers = int(checks.get("peers", {}).get("detail", "0") or 0)
                    catching = checks.get("sync", {}).get("detail", "") != "catching_up=false"
                    net_ok = checks.get("rpc_network", {}).get("status") == "ok"
                    val = checks.get("validator_address", {}).get("detail", "")
                    last[host.name] = {"height": height, "peers": peers,
                                       "catching_up": catching, "network_ok": net_ok,
                                       "validator_address": val}
                    if height < self.args.min_height or peers < 1 or catching or not net_ok:
                        healthy = False
                except Exception as exc:  # noqa: BLE001
                    last[host.name] = {"error": str(exc)}
                    healthy = False
            if healthy:
                break
            time.sleep(self.args.poll_interval)
        for host in self.hosts:
            entry = last.setdefault(host.name, {})
            unhealthy = ("error" in entry or entry.get("height", 0) < self.args.min_height
                         or entry.get("peers", 0) < 1 or entry.get("catching_up")
                         or not entry.get("network_ok"))
            if unhealthy:
                tail = self._log_tail(host)
                if tail:
                    entry["log_tail"] = tail
                host.record("health", False, json.dumps(entry, sort_keys=True), log_tail=tail)
            else:
                host.record("health", True, json.dumps(entry, sort_keys=True))
        heights = [v.get("height", 0) for v in last.values() if "height" in v]
        converged = bool(heights) and (max(heights) - min(heights)) <= self.args.height_tolerance
        ok = healthy and converged
        detail = json.dumps(last, sort_keys=True)
        self.add_criterion("H9_health", "All nodes finalise blocks, have peers and agree on the network", ok, detail,
                           heights=last, height_tolerance=self.args.height_tolerance)
        if not ok:
            raise HarnessError(f"health check failed: {detail}")

    def restart_check(self) -> None:
        if not self.args.restart_check:
            return
        if len(self.hosts) < 4:
            self.add_criterion("H10_restart", "Stop/restart/rejoin with 3-of-4 liveness", False,
                               "needs at least 4 hosts", skipped=True)
            return
        victim = self.hosts[-1]
        recorded = False
        try:
            before = {}
            for host in self.hosts[:-1]:
                res = host.svc(["status", "--rpc", f"tcp://127.0.0.1:{host.rpc_port}"])
                before[host.name] = int(res.json()["sync_info"]["latest_block_height"])
            stop = victim.run(
                f'if [ -f {shlex.quote(victim.home)}/svc-node.pid ]; then '
                f'pid=$(cat {shlex.quote(victim.home)}/svc-node.pid); '
                f'kill -TERM "$pid" 2>/dev/null; '
                f'for i in $(seq 1 30); do kill -0 "$pid" 2>/dev/null || break; sleep 1; done; '
                f'kill -0 "$pid" 2>/dev/null && kill -KILL "$pid" 2>/dev/null; '
                f'rm -f {shlex.quote(victim.home)}/svc-node.pid; fi; echo stopped')
            if stop.rc != 0:
                raise HarnessError(stop.err.strip()[:300])
            time.sleep(self.args.restart_gap)
            during = {}
            for host in self.hosts[:-1]:
                res = host.svc(["status", "--rpc", f"tcp://127.0.0.1:{host.rpc_port}"])
                during[host.name] = int(res.json()["sync_info"]["latest_block_height"])
            advanced = all(during[n] > before[n] for n in before)
            self.start_one(victim)
            frozen = max(during.values())

            def probe():
                res = victim.svc(["status", "--rpc", f"tcp://127.0.0.1:{victim.rpc_port}"])
                if res.rc != 0:
                    return res.rc, None, res.err
                try:
                    return 0, int(res.json()["sync_info"]["latest_block_height"]), ""
                except (KeyError, TypeError, ValueError) as exc:
                    return 1, None, f"unexpected status payload: {exc}"

            recovered, last_height, polls, last_error = poll_for_height(
                probe, frozen, time.time() + self.args.health_timeout, self.args.poll_interval)
            ok = advanced and recovered
            detail = (f"before={before} during={during} recovered={recovered} "
                      f"frozen={frozen} last_height={last_height} polls={polls}")
            if last_error:
                detail += f" last_error={last_error}"
            extra = {}
            if not ok:
                tail = self._log_tail(victim)
                detail += f" log: {tail}"
                extra["log_tail"] = tail
            self.add_criterion("H10_restart", "Stopping one of four keeps finality; restart catches up",
                               ok, detail, **extra)
            recorded = True
            if not ok:
                raise HarnessError(f"restart/rejoin check failed: {detail}"[:600])
        except HarnessError as exc:
            if not recorded:
                self.add_criterion("H10_restart", "Stop/restart/rejoin with 3-of-4 liveness", False,
                                   str(exc)[:300])
            raise
        except Exception as exc:  # noqa: BLE001
            self.add_criterion("H10_restart", "Stop/restart/rejoin with 3-of-4 liveness", False, str(exc)[:300])
            raise

    def start_one(self, host: Host) -> None:
        res = host.run(self._launch_script(host), timeout=60)
        if res.rc != 0:
            raise HarnessError(res.err.strip()[:300])

    def key_isolation_check(self) -> None:
        ok = True
        details = []
        for host in self.hosts:
            try:
                res = host.run(perm_probe_script(host.home), timeout=60)
                if res.rc != 0:
                    raise HarnessError(res.err.strip()[:200] or "permission probe failed")
                host.facts.update(_parse_probe(res.out))
            except Exception as exc:  # noqa: BLE001
                ok = False
                details.append(f"{host.name}: permission probe failed: {exc}")
                host.record("key_isolation", False, f"permission probe failed: {exc}")
                continue
            problems = key_permission_problems(host.facts)
            perms = {key: host.facts.get(fact, "") for key, (fact, _) in KEY_PERMISSIONS.items()}
            if problems:
                ok = False
                details.extend(f"{host.name}: {p}" for p in problems)
                host.record("key_isolation", False, "; ".join(problems), perms=perms)
            else:
                host.record("key_isolation", True, "ok", perms=perms)
        if self.key_violations:
            ok = False
            details.extend(self.key_violations)
        uploaded = [t for t in self.transfers if t["direction"] == "upload"]
        downloaded = [t for t in self.transfers if t["direction"] == "download"]
        self.add_criterion("H11_key_isolation",
                           "No private key moved; only public artifacts transferred; local perms 0600/0700",
                           ok, "; ".join(details) if details else "clean",
                           uploads=sorted({t["label"] for t in uploaded}),
                           downloads=sorted({t["label"] for t in downloaded}))

    def cleanup(self) -> None:
        if self.args.keep:
            self.add_criterion("H12_cleanup", "Nodes left running for inspection (--keep)", True, "kept")
            return
        ok = True
        details = []
        for host in self.hosts:
            script = (
                f'if [ -f {shlex.quote(host.home)}/svc-node.pid ]; then '
                f'pid=$(cat {shlex.quote(host.home)}/svc-node.pid); '
                f'kill -TERM "$pid" 2>/dev/null; '
                f'for i in $(seq 1 30); do kill -0 "$pid" 2>/dev/null || break; sleep 1; done; '
                f'kill -0 "$pid" 2>/dev/null && kill -KILL "$pid" 2>/dev/null; '
                f'rm -f {shlex.quote(host.home)}/svc-node.pid; fi; echo stopped')
            try:
                res = host.run(script, timeout=60)
                if res.rc != 0:
                    raise HarnessError(res.err.strip()[:200])
            except Exception as exc:  # noqa: BLE001
                ok = False
                details.append(f"{host.name}: {exc}")
        self.add_criterion("H12_cleanup", "Node processes stopped cleanly on every host", ok,
                           "; ".join(details) if details else "stopped")

    # ---- scope detection -------------------------------------------------
    def scope(self) -> dict:
        machine_ids = sorted({h.facts.get("machine_id", "") for h in self.hosts if h.facts})
        boot_ids = sorted({h.facts.get("boot_id", "") for h in self.hosts if h.facts})
        loopback = all(h.p2p_advertise in ("127.0.0.1", "localhost", "::1") for h in self.hosts)
        distinct_machines = len([m for m in machine_ids if m])
        orchestration_only = distinct_machines <= 1 or loopback
        limitations = [
            "Harness evidence describes orchestration and single-machine rehearsal; it is not a physical multi-host proof.",
            "No public testnet, mainnet, token, staking or economic parameter is activated.",
            "Firewall/NAT traversal, cross-site latency and independent operator action are not exercised by a loopback run.",
        ]
        if orchestration_only:
            claim = ("ORCHESTRATION-ONLY: all hosts resolved to one machine identity or loopback; "
                     "this is NOT multi-host evidence.")
        else:
            claim = ("Distinct machine identities observed over SSH; still a disposable private testnet, "
                     "not a public network.")
        return {
            "orchestration_only": orchestration_only,
            "multi_host": not orchestration_only,
            "distinct_machines": distinct_machines,
            "machine_ids": machine_ids,
            "boot_ids": boot_ids,
            "all_loopback_p2p": loopback,
            "claim": claim,
            "limitations": limitations,
        }

    def evidence(self) -> dict:
        hosts = []
        for h in self.hosts:
            hosts.append({
                "name": h.name,
                "target": h.target,
                "home": h.home,
                "ports": {"p2p": h.p2p_port, "rpc": h.rpc_port, "abci": h.abci_port},
                "p2p_advertise": h.p2p_advertise,
                "facts": h.facts,
                "identity": h.identity,
                "checks": h.checks,
                "doctor_ok": h.doctor.get("ok") if h.doctor else None,
            })
        return {
            "schema_version": SCHEMA_VERSION,
            "harness": {"name": HARNESS_NAME, "version": HARNESS_VERSION},
            "status": self.status,
            "error": self.error,
            "preflight_only": bool(getattr(self.args, "preflight_only", False)),
            "require_distinct_machines": bool(getattr(self.args, "require_distinct_machines", False)),
            "date_utc": now_utc(),
            "scope": self.scope(),
            "network": {
                "chain_id": self.chain_id,
                "network_id": self.network_id,
                "genesis_sha256": self.genesis_sha,
                "validators": len(self.hosts),
                "power": self.args.power,
            },
            "allocations": self.allocations_evidence or {"provided_in_inventory": True},
            "checks": self.criteria,
            "hosts": hosts,
            "transfers": self.transfers,
            "key_isolation": {
                "private_keys_uploaded": sum(1 for t in self.transfers
                                             if t["direction"] == "upload"
                                             and os.path.basename(t["path"]) in PRIVATE_KEY_BASENAMES),
                "private_keys_downloaded": sum(1 for t in self.transfers
                                               if t["direction"] == "download"
                                               and os.path.basename(t["path"]) in PRIVATE_KEY_BASENAMES),
                "violations": self.key_violations,
            },
            "not_a_public_network": True,
        }

    # ---- driver ----------------------------------------------------------
    def run(self) -> dict:
        self.build_hosts()
        try:
            self.preflight()
            if not all(c["passed"] for c in self.criteria):
                raise HarnessError("preflight failed; no node was initialised")
            if self.args.require_distinct_machines:
                scope = self.scope()
                if not scope["multi_host"]:
                    raise HarnessError("require-distinct-machines: " + scope["claim"])
            if self.args.preflight_only:
                self.status = "ok"
                return self.evidence()
            self.upload_binaries()
            self.init_homes()
            self.keys_created = True
            self.collect_identities()
            self.build_genesis()
            self.distribute()
            self.doctor_prestart()
            self.start_nodes()
            self.wait_health()
            self.restart_check()
            self.key_isolation_check()
            self.status = "ok"
        except Exception as exc:  # noqa: BLE001
            self.error = str(exc)
            self.status = "failed"
            if self.keys_created:
                try:
                    self.key_isolation_check()
                except Exception:  # noqa: BLE001
                    pass
        finally:
            if not self.args.preflight_only:
                try:
                    self.cleanup()
                except Exception as exc:  # noqa: BLE001
                    self.error = (self.error + "; " if self.error else "") + f"cleanup: {exc}"
        return self.evidence()


def load_inventory(path: str, allow_shared_ssh: bool = False) -> dict:
    with open(path) as f:
        inv = json.load(f)
    for key in ("network", "hosts"):
        if key not in inv:
            raise HarnessError(f"inventory missing {key!r}")
    net = inv["network"]
    if not net.get("chain_id"):
        raise HarnessError("inventory network.chain_id is required")
    for key in ("chain_id", "network_id"):
        value = net.get(key, net["chain_id"] if key == "network_id" else "")
        if not str(value).startswith("svc-local-"):
            raise HarnessError(f"network.{key} must start with svc-local- (private/devnet only)")
    hosts = inv["hosts"]
    if len(hosts) < 1:
        raise HarnessError("inventory needs at least one host")
    for field in ("name", "ssh", "home"):
        values = [str(h.get(field, "")).strip() for h in hosts]
        if any(not v for v in values):
            raise HarnessError(f"every host needs a non-empty {field}")
    for field in ("name",):
        values = [str(h[field]).strip() for h in hosts]
        if len(set(values)) != len(values):
            raise HarnessError(f"duplicate host {field}")
    if not allow_shared_ssh:
        values = [str(h["ssh"]).strip() for h in hosts]
        if len(set(values)) != len(values):
            raise HarnessError("duplicate host ssh (use --allow-shared-ssh-target only for one-host orchestration)")
    for h in hosts:
        if not all(c.isalnum() or c in "-_." for c in str(h["name"])):
            raise HarnessError(f"unsafe host name {h['name']!r}")
    alloc = inv.get("allocations")
    if alloc is not None:
        if not isinstance(alloc, dict) or not alloc:
            raise HarnessError("allocations must be a non-empty object")
        for name, addr in alloc.items():
            if not isinstance(addr, str) or not addr.strip():
                raise HarnessError(f"allocation {name!r} needs a public address")
    def find_secret(obj, path=""):
        if isinstance(obj, dict):
            for k, v in obj.items():
                if any(word in k.lower() for word in ("priv_key", "private_key", "secret", "passphrase", "mnemonic", "secret_seed")):
                    raise HarnessError(f"inventory contains secret-like field {path}{k}")
                find_secret(v, f"{path}{k}.")
        elif isinstance(obj, list):
            for i, v in enumerate(obj):
                find_secret(v, f"{path}{i}.")
    find_secret(inv)
    return inv


def main() -> int:
    ap = argparse.ArgumentParser(description="SSH orchestration harness for a disposable SVC private testnet")
    ap.add_argument("--inventory", required=True, help="inventory JSON (see inventory.example.json)")
    ap.add_argument("--workdir", default="", help="coordinator working directory")
    ap.add_argument("--evidence", default="", help="evidence JSON output (default WORKDIR/evidence/multihost.json)")
    ap.add_argument("--transport", choices=["ssh", "local"], default="ssh",
                    help="ssh for real hosts; local only rehearses orchestration on one machine")
    ap.add_argument("--ssh-key", default="", help="SSH private key for host access")
    ap.add_argument("--known-hosts", default="", help="known_hosts file")
    ap.add_argument("--strict-host-key", default="accept-new", help="StrictHostKeyChecking value")
    ap.add_argument("--ssh-opt", action="append", default=[], help="extra ssh -o option (repeatable)")
    ap.add_argument("--bin-dir", default="", help="default remote bin dir (inventory can override)")
    ap.add_argument("--upload-binaries", default="", help="local dir with svc-node/svc-wallet/cometbft to upload")
    ap.add_argument("--create-allocations", action="store_true",
                    help="create coordinator wallets locally when inventory has no addresses")
    ap.add_argument("--power", type=int, default=10, help="genesis validator power")
    ap.add_argument("--min-height", type=int, default=3, help="minimum block height per node")
    ap.add_argument("--height-tolerance", type=int, default=100, help="max height spread across nodes")
    ap.add_argument("--health-timeout", type=int, default=300, help="seconds to wait for health")
    ap.add_argument("--poll-interval", type=float, default=2.0)
    ap.add_argument("--start-settle", type=float, default=3.0,
                    help="seconds to wait after launch before checking node liveness")
    ap.add_argument("--restart-check", action="store_true", help="stop one of four and verify rejoin")
    ap.add_argument("--restart-gap", type=float, default=10.0)
    ap.add_argument("--min-disk-mb", type=int, default=512)
    ap.add_argument("--min-mem-mb", type=int, default=256)
    ap.add_argument("--keep", action="store_true", help="leave nodes running for inspection")
    ap.add_argument("--preflight-only", action="store_true",
                    help="run H1 and exit; no key is generated, no binary is uploaded")
    ap.add_argument("--validate-inventory", action="store_true",
                    help="validate the inventory offline and exit; no SSH connection")
    ap.add_argument("--allow-shared-ssh-target", action="store_true",
                    help="allow several host entries to use one SSH target (one-host orchestration only)")
    ap.add_argument("--require-distinct-machines", action="store_true",
                    help="fail unless preflight observes at least two distinct machine IDs and non-loopback P2P")
    args = ap.parse_args()

    # The local transport never uses SSH targets, so duplicate "ssh" values in
    # a one-machine rehearsal must not be rejected as a multi-host mistake.
    allow_shared_ssh = args.allow_shared_ssh_target or args.transport == "local"

    if args.validate_inventory:
        try:
            inv = load_inventory(args.inventory, allow_shared_ssh)
        except (HarnessError, OSError, ValueError) as exc:
            print(f"error: {exc}", file=sys.stderr)
            return 2
        print(json.dumps({"ok": True, "hosts": len(inv["hosts"]),
                          "chain_id": inv["network"]["chain_id"],
                          "secret_fields": 0}, sort_keys=True))
        return 0
    if not args.workdir:
        print("error: --workdir is required", file=sys.stderr)
        return 2
    if args.transport == "ssh" and not args.ssh_key:
        print("error: --transport ssh requires --ssh-key", file=sys.stderr)
        return 2
    if args.transport == "ssh" and not args.known_hosts:
        print("error: --transport ssh requires --known-hosts", file=sys.stderr)
        return 2
    if args.transport == "local" and not args.upload_binaries:
        print("error: --transport local requires --upload-binaries", file=sys.stderr)
        return 2

    try:
        inv = load_inventory(args.inventory, allow_shared_ssh)
        orch = Orchestrator(args, inv)
        ev = orch.run()
    except HarnessError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2

    out = Path(args.evidence) if args.evidence else Path(args.workdir) / "evidence" / "multihost.json"
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(ev, indent=2, sort_keys=True) + "\n")
    print(f"[multihost] evidence: {out}", flush=True)
    print(f"[multihost] status: {ev['status']} scope: "
          f"{'orchestration-only' if ev['scope']['orchestration_only'] else 'multi-host'}", flush=True)
    return 0 if ev["status"] == "ok" else 1


if __name__ == "__main__":
    sys.exit(main())
