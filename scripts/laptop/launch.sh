#!/usr/bin/env sh
# Local-first launch helper. No hosted service is contacted.
set -eu
ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
exec "$ROOT/bin/svc-launcher" "$@"
