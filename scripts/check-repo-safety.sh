#!/usr/bin/env bash
# Repository safety gate: fails if secrets, key material, build outputs or
# unsafe mainnet defaults are committed. Runs in CI and locally.
# Self-tested by scripts/test_check_repo_safety.py: a rule that stops firing
# fails that suite instead of passing silently.
set -uo pipefail

status=0
fail() { echo "FAIL: $*" >&2; status=1; }
ok() { echo "ok: $*"; }
# $1=label $2=exit code $3=matches
judge() {
  if [ "$2" -eq 0 ]; then
    fail "$1"; printf '%s\n' "$3" >&2
  elif [ "$2" -eq 1 ]; then
    ok "$1"
  else
    fail "$1: search command errored (exit $2)"
  fi
}

echo "== 1. secret-bearing file names must not be tracked =="
m=$(git ls-files | grep -E '(^|/)(priv_validator_key\.json|node_key\.json|priv_validator_state\.json|keyring[^/]*|\.env(\..*)?|id_rsa[^/]*|id_ed25519[^/]*|[^/]+\.(pem|key|p12|pfx|jks|keystore|ppk))$')
judge "no secret-bearing file names tracked" $? "$m"

echo "== 2. secret-like content must not be present =="
pattern='-----BEGIN (RSA|EC|OPENSSH|DSA|PGP) PRIVATE KEY-----|ghp_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{60,}|AKIA[0-9A-Z]{16}|xox[abprs]-[A-Za-z0-9-]{10,}|AIza[0-9A-Za-z_-]{35}'
m=$(git grep -I -n -E -e "$pattern" -- . ':(exclude)scripts/check-repo-safety.sh')
judge "no secret-like content found" $? "$m"

echo "== 3. build outputs must not be tracked =="
m=$(git ls-files | grep -E '(^|/)(target|dist|build|out|coverage)/|\.(exe|dll|pdb|zip|msi|nupkg|tar|gz)$')
judge "no build outputs tracked" $? "$m"

echo "== 4. mainnet must remain fail-closed by default =="
if ! grep -qE '^allow_mainnet = false$' config/mainnet.toml; then
  fail "config/mainnet.toml must default allow_mainnet = false"
fi
if ! grep -qE '^mainnet_acknowledged = false$' config/mainnet.toml; then
  fail "config/mainnet.toml must default mainnet_acknowledged = false"
fi
if grep -qE '^allow_mainnet = true$' config/testnet.toml; then
  fail "config/testnet.toml must not enable mainnet"
fi
if grep -qE '^allow_mainnet = true$' config/devnet.toml; then
  fail "config/devnet.toml must not enable mainnet"
fi
if grep -qE '^mainnet_acknowledged = true$' config/devnet.toml; then
  fail "config/devnet.toml must not acknowledge mainnet"
fi
ok "mainnet fail-closed defaults present"

echo "== 5. network templates must keep REQUIRED placeholders =="
for f in config/testnet.toml config/mainnet.toml config/devnet.toml; do
  if ! grep -q 'REQUIRED_' "$f"; then
    fail "$f lost its REQUIRED placeholders (possible fabricated parameters)"
  fi
done
ok "REQUIRED placeholders present"

echo "== 6. devnet profile must stay local-only =="
if ! grep -qE '^chain_id = "svc-local-' config/devnet.toml; then
  fail "config/devnet.toml must use an svc-local- chain_id"
fi
if ! grep -qE '^network_id = "svc-local-' config/devnet.toml; then
  fail "config/devnet.toml must use an svc-local- network_id"
fi
if grep -qiE 'mainnet|testnet' config/devnet.toml | grep -vqE '^#'; then
  # Comments may mention the words; only flag value lines.
  if grep -E '^(chain_id|network_id|listen|seeds)' config/devnet.toml | grep -qiE 'mainnet|testnet'; then
    fail "config/devnet.toml must not reference public networks in values"
  fi
fi
ok "devnet profile is local-only"

echo "== 7. launch bundle template must stay a placeholder =="
for field in chain_id network_id genesis_sha256 node_binary_sha256 comet_binary_sha256; do
  if ! grep -q "\"$field\": \"REQUIRED_" config/mainnet-launch-bundle.template.json; then
    fail "launch bundle template $field must stay a REQUIRED placeholder"
  fi
done
for field in key_id public_key signature; do
  if ! grep -q "\"$field\": \"REQUIRED_" config/mainnet-launch-bundle.template.json; then
    fail "launch bundle template signature.$field must stay a REQUIRED placeholder"
  fi
done
ok "launch bundle template is a placeholder"

echo "== 8. founder authorization templates must stay empty =="
if ! python3 scripts/mainnet/check_authorization_pack.py; then
  fail "founder authorization templates gained a value or a key"
fi
ok "founder authorization templates are empty"

echo "== 9. python test scripts must not skip or shadow test classes =="
# CI runs several test_*.py files directly. A class defined after the
# `if __name__ == "__main__":` block never runs, and a second class with the
# same name silently replaces the first, so a suite can report OK while whole
# test classes are dead.
if ! python3 - <<'PY'
import pathlib, sys

bad = []
for path in sorted(pathlib.Path(".").rglob("test_*.py")):
    if ".git" in path.parts:
        continue
    lines = path.read_text().splitlines()
    classes = [(i, line.split("(")[0][len("class "):].strip())
               for i, line in enumerate(lines) if line.startswith("class ")]
    for i, line in enumerate(lines):
        if line.startswith("if __name__") and classes and i < classes[-1][0]:
            bad.append(f"{path}:{i + 1}: __main__ block precedes class {classes[-1][1]}")
    seen = {}
    for i, name in classes:
        if name in seen:
            bad.append(f"{path}:{i + 1}: class {name} redefines line {seen[name]}")
        seen[name] = i + 1
for line in bad:
    print(line, file=sys.stderr)
sys.exit(1 if bad else 0)
PY
then
  fail "a python test script defines a class after its __main__ block or reuses a class name"
fi
ok "python test scripts define every class before the __main__ block"

echo "== 10. shipped config must not carry a production-shaped address =="
# A config file is consumed by a real node. Section 5 only proves that some
# REQUIRED_ placeholder survives in each file, so a real address could be added
# beside it. The address format is 43 characters and has no checksum, so a
# leaked address in a shipped profile is the one place a wrong value is used
# without a human comparing it. Test fixtures and evidence keep their synthetic
# addresses; only config/ is scanned.
m=$(git grep -I -n -E '\bsvc[0-9a-f]{40}\b' -- 'config/*.toml' 'config/*.json')
judge "no production-shaped svc address in config/" $? "$m"

if [ "$status" -ne 0 ]; then
  echo "REPO SAFETY CHECK FAILED" >&2
  exit 1
fi
echo "REPO SAFETY CHECK PASSED"
