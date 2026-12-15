#!/usr/bin/env bash
# Tests for `bootstrap.sh stop`: it must stop the node it started, and it must
# never signal a pid that is no longer that node.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BOOTSTRAP="$ROOT/scripts/laptop/bootstrap.sh"
WORK="$(mktemp -d /tmp/svc-stop-test-XXXXXX)"
trap 'pkill -f "$WORK/bin/" 2>/dev/null || true; rm -rf "$WORK"' EXIT
mkdir -p "$WORK/bin" "$WORK/home"
SVC_NODE="$WORK/bin/svc-node"
export SVC_NODE

cat > "$SVC_NODE" <<'EOF'
#!/usr/bin/env bash
trap 'exit 0' TERM
while :; do sleep 0.2; done
EOF
cat > "$WORK/bin/stubborn-node" <<'EOF'
#!/usr/bin/env bash
trap '' TERM
while :; do sleep 0.2; done
EOF
chmod +x "$SVC_NODE" "$WORK/bin/stubborn-node"

fail() { echo "FAIL: $*" >&2; exit 1; }
pidfile="$WORK/home/svc-node.pid"

start_stub() {
  "$1" >/dev/null 2>&1 &
  echo $! > "$pidfile"
  disown 2>/dev/null || true
  sleep 0.3
}

# A stub that exits on TERM is stopped, and the pid file goes away.
start_stub "$SVC_NODE"
out="$("$BOOTSTRAP" stop --home "$WORK/home" 2>&1)" || fail "stop of a well-behaved node failed: $out"
[ "$out" = "stopped" ] || fail "unexpected output: $out"
[ ! -f "$pidfile" ] || fail "pid file survived a successful stop"

# A node that ignores TERM is not reported as stopped. stop runs in the same
# environment as start, so SVC_NODE names the binary that is running.
SVC_NODE="$WORK/bin/stubborn-node"
start_stub "$SVC_NODE"
export SVC_STOP_GRACE=2
set +e
out="$("$BOOTSTRAP" stop --home "$WORK/home" 2>&1)"
code=$?
set -e
[ "$code" -eq 1 ] || fail "stop of a TERM-ignoring node exited $code, expected 1"
case "$out" in
  *"did not stop after 2s"*) ;;
  *) fail "timeout message missing: $out" ;;
esac
case "$out" in
  *"cmdline:"*) ;;
  *) fail "no process description in: $out" ;;
esac
[ -f "$pidfile" ] || fail "pid file removed although the node is still running"
kill -KILL "$(cat "$pidfile")" 2>/dev/null || true
rm -f "$pidfile"

# --force escalates and still reports success.
start_stub "$SVC_NODE"
forced_pid="$(cat "$pidfile")"
out="$("$BOOTSTRAP" stop --home "$WORK/home" --force 2>&1)" || fail "forced stop failed: $out"
case "$out" in
  *"did not stop gracefully"*) ;;
  *) fail "force escalation not reported: $out" ;;
esac
sleep 0.5
kill -0 "$forced_pid" 2>/dev/null && fail "forced stop left the process alive"
[ ! -f "$pidfile" ] || fail "pid file survived a forced stop"

# A pid file naming an unrelated live process is refused, not signalled.
sleep 60 &
other=$!
echo "$other" > "$pidfile"
set +e
out="$("$BOOTSTRAP" stop --home "$WORK/home" 2>&1)"
code=$?
set -e
[ "$code" -eq 1 ] || fail "stop of a foreign pid exited $code, expected 1"
case "$out" in
  *"refusing to signal"*) ;;
  *) fail "foreign pid not refused: $out" ;;
esac
kill -0 "$other" 2>/dev/null || fail "the unrelated process was signalled"
kill "$other" 2>/dev/null || true
rm -f "$pidfile"

# A pid file whose process is already gone is a no-op success.
sleep 60 &
dead=$!
kill -KILL "$dead"
wait "$dead" 2>/dev/null || true
echo "$dead" > "$pidfile"
out="$("$BOOTSTRAP" stop --home "$WORK/home" 2>&1)" || fail "stop of a dead pid failed: $out"
[ "$out" = "stopped" ] || fail "unexpected output for a dead pid: $out"

# No pid file at all is reported, not treated as an error.
rm -f "$pidfile"
out="$("$BOOTSTRAP" stop --home "$WORK/home" 2>&1)" || fail "stop without a pid file failed: $out"
case "$out" in
  *"no pid file"*) ;;
  *) fail "missing pid file not reported: $out" ;;
esac

echo "ok: bootstrap stop waits for the node, refuses a foreign pid and escalates only with --force"
