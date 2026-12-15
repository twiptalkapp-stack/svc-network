#!/usr/bin/env bash
# Multi-laptop SVC private-testnet bootstrap helper.
#
# Private keys never leave their laptop. Only public identity JSON, one genesis
# file and peer addresses are exchanged. No official chain ID, genesis, seed or
# network parameter is embedded here.
set -euo pipefail

SVC_NODE="${SVC_NODE:-svc-node}"
usage() {
  cat <<'EOF'
usage: bootstrap.sh <command> [flags]

  identity  --home HOME [--public-host HOST:PORT]
  genesis   --chain-id ID --network-id ID --out FILE --identities DIR
            --treasury-address ADDR --founder-address ADDR
            --founders-address ADDR --participation-address ADDR
            [--validator-power N] [--genesis-time RFC3339]
  join      --home HOME --genesis FILE [--peers "id@host:port,..."]
  start     --home HOME
  stop      --home HOME
  status    --home HOME
  doctor    --home HOME [--rpc URL]
  backup    --home HOME --out FILE [--include-secrets]
  restore   --home HOME --archive FILE
  reset     --home HOME --yes
EOF
}

cmd="${1:-}"
if [ $# -gt 0 ]; then shift; fi

is_zombie() {
  [ -r "/proc/$1/stat" ] || return 1
  [ "$(awk '{print $3}' "/proc/$1/stat" 2>/dev/null)" = "Z" ]
}

# Seconds a SIGTERM gets before stop gives up (or escalates under --force).
STOP_GRACE="${SVC_STOP_GRACE:-30}"

# Wait for a pid to disappear, without depending on seq: an empty iteration
# list would make the wait a no-op and report a live process as stopped.
wait_stop() {
  pid="$1"; limit="$2"
  deadline=$((SECONDS + limit))
  while [ "$SECONDS" -lt "$deadline" ]; do
    kill -0 "$pid" 2>/dev/null || return 0
    is_zombie "$pid" && return 0
    sleep 1
  done
  return 0
}

# Say what the process is doing, so a stop that timed out is diagnosable from
# the log alone.
describe_pid() {
  pid="$1"
  if [ -r "/proc/$pid/stat" ]; then
    echo "  stat: $(cat "/proc/$pid/stat" 2>/dev/null || true)" >&2
  fi
  if [ -r "/proc/$pid/cmdline" ]; then
    echo "  cmdline: $(tr '\0' ' ' < "/proc/$pid/cmdline" 2>/dev/null || true)" >&2
  fi
  if command -v ps >/dev/null 2>&1; then
    ps -o pid,ppid,stat,etime,args -p "$pid" >&2 2>/dev/null || true
  fi
  if [ -r "/proc/$pid/task/$pid/stack" ]; then
    echo "  kernel stack:" >&2
    cat "/proc/$pid/task/$pid/stack" >&2 2>/dev/null || true
  fi
}
case "$cmd" in
  identity)
    home=""; public_host=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --home) home="$2"; shift 2 ;;
        --public-host) public_host="$2"; shift 2 ;;
        *) echo "unknown flag: $1" >&2; exit 2 ;;
      esac
    done
    [ -n "$home" ] || { echo "--home is required" >&2; exit 2; }
    if [ -n "$public_host" ]; then
      "$SVC_NODE" identity --home "$home" --public-host "$public_host"
    else
      "$SVC_NODE" identity --home "$home"
    fi
    ;;
  genesis)
    chain=""; network=""; out=""; identities=""; power=10; gtime=""
    treasury=""; founder=""; founders=""; participation=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --chain-id) chain="$2"; shift 2 ;;
        --network-id) network="$2"; shift 2 ;;
        --out) out="$2"; shift 2 ;;
        --identities) identities="$2"; shift 2 ;;
        --treasury-address) treasury="$2"; shift 2 ;;
        --founder-address) founder="$2"; shift 2 ;;
        --founders-address) founders="$2"; shift 2 ;;
        --participation-address) participation="$2"; shift 2 ;;
        --validator-power) power="$2"; shift 2 ;;
        --genesis-time) gtime="$2"; shift 2 ;;
        *) echo "unknown flag: $1" >&2; exit 2 ;;
      esac
    done
    for v in chain network out identities treasury founder founders participation; do
      [ -n "${!v}" ] || { echo "--$v is required" >&2; exit 2; }
    done
    [ -d "$identities" ] || { echo "identities directory not found: $identities" >&2; exit 1; }
    args=(genesis build --chain-id "$chain" --network-id "$network" --out "$out"
      --treasury-address "$treasury" --founder-address "$founder"
      --founders-address "$founders" --participation-address "$participation")
    [ -n "$gtime" ] && args+=(--genesis-time "$gtime")
    count=0
    shopt -s nullglob
    for f in "$identities"/*.json; do
      moniker="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["moniker"])' "$f")"
      pub="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["validator_pubkey"])' "$f")"
      cid="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["chain_id"])' "$f")"
      nid="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["network_id"])' "$f")"
      [ "$cid" = "$chain" ] || { echo "$f: chain_id $cid != $chain" >&2; exit 1; }
      [ "$nid" = "$network" ] || { echo "$f: network_id $nid != $network" >&2; exit 1; }
      args+=(--validator "${moniker}:${pub}:${power}")
      count=$((count + 1))
    done
    [ "$count" -gt 0 ] || { echo "no identity JSON files in $identities" >&2; exit 1; }
    echo "assembling genesis from $count public identities"
    "$SVC_NODE" "${args[@]}"
    ;;
  join)
    home=""; genesis_file=""; peers=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --home) home="$2"; shift 2 ;;
        --genesis) genesis_file="$2"; shift 2 ;;
        --peers) peers="$2"; shift 2 ;;
        *) echo "unknown flag: $1" >&2; exit 2 ;;
      esac
    done
    [ -n "$home" ] && [ -n "$genesis_file" ] || { echo "--home and --genesis are required" >&2; exit 2; }
    "$SVC_NODE" genesis verify --file "$genesis_file"
    cp "$genesis_file" "$home/config/genesis.json"
    chmod 600 "$home/config/genesis.json"
    if [ -n "$peers" ]; then
      "$SVC_NODE" config peers --home "$home" --persistent-peers "$peers"
    fi
    "$SVC_NODE" doctor --home "$home" || true
    ;;
  start)
    home=""; while [ $# -gt 0 ]; do case "$1" in --home) home="$2"; shift 2 ;; *) echo "unknown flag: $1" >&2; exit 2 ;; esac; done
    [ -n "$home" ] || { echo "--home is required" >&2; exit 2; }
    [ -f "$home/svc-node.pid" ] && kill -0 "$(cat "$home/svc-node.pid")" 2>/dev/null && { echo "already running (pid $(cat "$home/svc-node.pid"))" >&2; exit 1; }
    nohup "$SVC_NODE" start --home "$home" >> "$home/svc-node.log" 2>&1 &
    echo $! > "$home/svc-node.pid"
    echo "started pid $(cat "$home/svc-node.pid"); log: $home/svc-node.log"
    ;;
  stop)
    home=""; force=0
    while [ $# -gt 0 ]; do case "$1" in --home) home="$2"; shift 2 ;; --force) force=1; shift ;; *) echo "unknown flag: $1" >&2; exit 2 ;; esac; done
    [ -n "$home" ] || { echo "--home is required" >&2; exit 2; }
    if [ -f "$home/svc-node.pid" ]; then
      pid="$(cat "$home/svc-node.pid")"
      if kill -0 "$pid" 2>/dev/null; then
        # A pid file that outlived its process can name an unrelated process
        # after the pid is reused. Signalling it would stop something else on
        # the host, so refuse and let the operator look.
        if [ -r "/proc/$pid/cmdline" ]; then
          cmdline="$(tr '\0' ' ' < "/proc/$pid/cmdline" 2>/dev/null || true)"
          case "$cmdline" in
            *"$(basename "$SVC_NODE")"*) ;;
            *)
              echo "pid $pid is not $(basename "$SVC_NODE"): $cmdline" >&2
              echo "refusing to signal it; check $home/svc-node.pid" >&2
              exit 1
              ;;
          esac
        fi
        kill -TERM "$pid"
        wait_stop "$pid" "$STOP_GRACE"
        if kill -0 "$pid" 2>/dev/null && ! is_zombie "$pid" && [ "$force" -eq 1 ]; then
          echo "pid $pid did not stop gracefully after ${STOP_GRACE}s; forcing" >&2
          kill -KILL "$pid" 2>/dev/null || true
          wait_stop "$pid" 5
        fi
        if kill -0 "$pid" 2>/dev/null && ! is_zombie "$pid"; then
          echo "pid $pid did not stop after ${STOP_GRACE}s (force=$force)" >&2
          describe_pid "$pid" >&2
          exit 1
        fi
      fi
      rm -f "$home/svc-node.pid"
      echo "stopped"
    else
      echo "no pid file; node may not be running" >&2
    fi
    ;;
  status)
    home=""; while [ $# -gt 0 ]; do case "$1" in --home) home="$2"; shift 2 ;; *) echo "unknown flag: $1" >&2; exit 2 ;; esac; done
    [ -n "$home" ] || { echo "--home is required" >&2; exit 2; }
    port="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["rpc_port"])' "$home/config/svc-node.json")"
    "$SVC_NODE" status --rpc "tcp://127.0.0.1:$port"
    ;;
  doctor)
    home=""; rpc=""
    while [ $# -gt 0 ]; do case "$1" in --home) home="$2"; shift 2 ;; --rpc) rpc="$2"; shift 2 ;; *) echo "unknown flag: $1" >&2; exit 2 ;; esac; done
    [ -n "$home" ] || { echo "--home is required" >&2; exit 2; }
    if [ -n "$rpc" ]; then "$SVC_NODE" doctor --home "$home" --rpc "$rpc"; else "$SVC_NODE" doctor --home "$home"; fi
    ;;
  backup)
    home=""; out=""; secrets=0
    while [ $# -gt 0 ]; do case "$1" in --home) home="$2"; shift 2 ;; --out) out="$2"; shift 2 ;; --include-secrets) secrets=1; shift ;; *) echo "unknown flag: $1" >&2; exit 2 ;; esac; done
    [ -n "$home" ] && [ -n "$out" ] || { echo "--home and --out are required" >&2; exit 2; }
    exclude=(--exclude=config/node_key.json --exclude=config/priv_validator_key.json --exclude=config/priv_validator_key.json.enc --exclude=data/priv_validator_state.json)
    [ "$secrets" -eq 1 ] && exclude=()
    ( umask 077; tar -czf "$out" -C "$home" "${exclude[@]}" . )
    chmod 600 "$out"
    echo "backup written: $out (secrets included: $secrets)"
    ;;
  restore)
    home=""; archive=""
    while [ $# -gt 0 ]; do case "$1" in --home) home="$2"; shift 2 ;; --archive) archive="$2"; shift 2 ;; *) echo "unknown flag: $1" >&2; exit 2 ;; esac; done
    [ -n "$home" ] && [ -n "$archive" ] || { echo "--home and --archive are required" >&2; exit 2; }
    [ -e "$home" ] && { echo "$home already exists; restore into a new path" >&2; exit 1; }
    python3 - "$archive" <<'PY'
import sys, tarfile
path = sys.argv[1]
try:
    tf = tarfile.open(path, "r:gz")
except (tarfile.TarError, OSError) as exc:
    print(f"invalid backup archive: {exc}", file=sys.stderr)
    raise SystemExit(2)
with tf:
    for member in tf.getmembers():
        name = member.name
        if name in ("", ".", "./"):
            continue
        if "\x00" in name or "\\" in name or name.startswith("/") or (len(name) > 1 and name[1] == ":"):
            print(f"unsafe archive path: {name!r}", file=sys.stderr)
            raise SystemExit(2)
        if any(part == ".." for part in name.split("/")):
            print(f"unsafe archive path: {name!r}", file=sys.stderr)
            raise SystemExit(2)
        if member.issym() or member.islnk() or member.isdev() or member.isfifo():
            print(f"unsafe archive member type: {name!r}", file=sys.stderr)
            raise SystemExit(2)
PY
    (umask 077; mkdir -p "$home")
    tar -xzf "$archive" -C "$home"
    find "$home" -type d -exec chmod 700 {} +
    for f in config/node_key.json config/priv_validator_key.json config/priv_validator_key.json.enc data/priv_validator_state.json; do
      if [ -e "$home/$f" ]; then chmod 600 "$home/$f"; fi
    done
    "$SVC_NODE" doctor --home "$home" || true
    ;;
  reset)
    home=""; yes=0
    while [ $# -gt 0 ]; do case "$1" in --home) home="$2"; shift 2 ;; --yes) yes=1; shift ;; *) echo "unknown flag: $1" >&2; exit 2 ;; esac; done
    [ -n "$home" ] || { echo "--home is required" >&2; exit 2; }
    [ "$yes" -eq 1 ] || { echo "reset requires --yes; it moves the home to a timestamped backup" >&2; exit 1; }
    backup="$home.reset.$(date +%s)"
    mv "$home" "$backup"
    echo "moved $home to $backup"
    ;;
  help|-h|--help|"") usage ;;
  *) usage; echo "unknown command: $cmd" >&2; exit 2 ;;
esac
