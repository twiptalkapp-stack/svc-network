#!/usr/bin/env bash
# Build a secret-free audit package from tracked files only.
# This never uploads anything and never contacts a remote service.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

out="${1:-/tmp/svc-audit-$(git rev-parse --short HEAD).tar.gz}"
if [[ -e "$out" ]]; then
  echo "refusing to overwrite $out" >&2
  exit 1
fi

bash scripts/check-repo-safety.sh >/dev/null

sensitive="$(git ls-files | grep -E '(^|/)(\.env(\..*)?|.*\.pem|.*\.key|id_ed25519|priv_validator_key\.json|node_key\.json|signer-state\.json)$' || true)"
if [[ -n "$sensitive" ]]; then
  echo "refusing: tracked sensitive-looking files:" >&2
  echo "$sensitive" >&2
  exit 1
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
git archive --format=tar --prefix=svc-audit/ HEAD | tar -x -C "$tmp"

{
  echo "SVC independent-review package"
  echo "commit: $(git rev-parse HEAD)"
  echo "commit_time: $(git show -s --format=%cI HEAD)"
  echo "generated: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "go: $(go version 2>/dev/null || echo unknown)"
  echo "scope: source, tests, docs and configuration templates only"
  echo "excluded: private keys, secrets, node homes, build outputs, evidence logs"
  echo "files:"
  (cd "$tmp/svc-audit" && find . -type f | sort | sed 's|^\./||' | while read -r f; do
    printf '%s  %s\n' "$(sha256sum "$f" | cut -d' ' -f1)" "$f"
  done)
} > "$tmp/svc-audit/AUDIT-PACKAGE-MANIFEST.txt"

tar -C "$tmp" -czf "$out" svc-audit
echo "package: $out"
sha256sum "$out"
