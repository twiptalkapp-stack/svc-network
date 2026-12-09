#!/usr/bin/env bash
# Build a reproducible Linux x64 SVC local devnet operator package.
#
# The package contains the SVC node, the pinned CometBFT consensus engine, the
# local-only devnet profile template and the operator runbook. It contains no
# keys, no genesis file and no public network parameters.
set -euo pipefail

REPO=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
VERSION=${VERSION:-0.1.0}
OUT=${OUT:-$REPO/dist}
COMETBFT_VERSION=${COMETBFT_VERSION:-v0.38.27}
GO=${GO:-go}
SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH:-1700000000}

mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
NAME="svc-devnet-${VERSION}-linux-x64"
STAGE="$OUT/$NAME"
rm -rf "$STAGE"
mkdir -p "$STAGE/bin" "$STAGE/config" "$STAGE/scripts/devnet" "$STAGE/docs" "$OUT/tools"

echo "== build svc-node =="
(cd "$REPO/node" && "$GO" build -trimpath -buildvcs=false -o "$STAGE/bin/svc-node" ./cmd/svc-node)

echo "== build cometbft $COMETBFT_VERSION =="
GOBIN="$OUT/tools" "$GO" install "github.com/cometbft/cometbft/cmd/cometbft@${COMETBFT_VERSION}"
cp "$OUT/tools/cometbft" "$STAGE/bin/cometbft"
chmod 0755 "$STAGE/bin/svc-node" "$STAGE/bin/cometbft"

cp "$REPO/config/devnet.toml" "$STAGE/config/devnet.toml"
cp "$REPO/scripts/devnet/run_devnet.py" "$STAGE/scripts/devnet/run_devnet.py"
cp "$REPO/docs/DEVNET.md" "$STAGE/docs/DEVNET.md"
cp "$REPO/docs/SECURITY-REVIEW.md" "$STAGE/docs/SECURITY-REVIEW.md"
cp "$REPO/docs/TESTNET-EXERCISE.md" "$STAGE/docs/TESTNET-EXERCISE.md"
cp "$REPO/docs/READINESS-AUDIT.md" "$STAGE/docs/READINESS-AUDIT.md" 2>/dev/null || true
cp "$REPO/docs/DECISION-REGISTER.md" "$STAGE/docs/DECISION-REGISTER.md" 2>/dev/null || true

GIT_SHA=$(git -C "$REPO" rev-parse HEAD 2>/dev/null || echo unknown)
cat > "$STAGE/BUILD-INFO.txt" <<INFO
product=svc-devnet
version=$VERSION
git_sha=$GIT_SHA
go_version=$("$GO" version)
cometbft_module=$COMETBFT_VERSION
cometbft_binary_version=$("$STAGE/bin/cometbft" version)
svc_node_sha256=$(sha256sum "$STAGE/bin/svc-node" | cut -d' ' -f1)
cometbft_sha256=$(sha256sum "$STAGE/bin/cometbft" | cut -d' ' -f1)
platform=linux-x64
build_epoch_utc=$(date -u -d "@$SOURCE_DATE_EPOCH" +%Y-%m-%dT%H:%M:%SZ)
source_date_epoch=$SOURCE_DATE_EPOCH
reproducible=true
scope=local-devnet-only
tokens_have_value=false
INFO

cat > "$STAGE/README-DEVNET.md" <<'README'
# SVC local devnet package

This package runs a private, loopback-only SVC development network. Devnet
tokens have no value. It is not a public testnet and must never be used for
mainnet.

Quick start (Linux x64):

```bash
cd svc-devnet-<version>-linux-x64
./bin/svc-node keys generate --out ./keys/treasury.json
./bin/svc-node keys generate --out ./keys/founder.json
./bin/svc-node keys generate --out ./keys/founders.json
./bin/svc-node keys generate --out ./keys/participation.json
./bin/svc-node init --home ./nodes/v0 --moniker v0 \
  --chain-id svc-local-devnet-1 --network-id svc-local-devnet-1 \
  --rpc-port 27657 --p2p-port 27656 --abci-port 27658
./bin/svc-node genesis build --chain-id svc-local-devnet-1 \
  --network-id svc-local-devnet-1 --genesis-time "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --validator-home ./nodes/v0 --treasury-key ./keys/treasury.json \
  --founder-key ./keys/founder.json --founders-key ./keys/founders.json \
  --participation-key ./keys/participation.json --out ./genesis.json
cp ./genesis.json ./nodes/v0/config/genesis.json
./bin/svc-node start --home ./nodes/v0
```

The multi-node harness in `scripts/devnet/run_devnet.py` builds and verifies a
complete four-validator devnet, including partition and recovery tests.

Full instructions: `docs/DEVNET.md`.
README

echo "== manifest =="
(cd "$STAGE" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256)

echo "== archive =="
tar --sort=name --mtime="@$SOURCE_DATE_EPOCH" --owner=0 --group=0 --numeric-owner \
  -C "$OUT" -czf "$OUT/$NAME.tar.gz" "$NAME"
(cd "$OUT" && sha256sum "$NAME.tar.gz" > SHA256SUMS.txt)

echo "== verify =="
TMP=$(mktemp -d)
tar -xzf "$OUT/$NAME.tar.gz" -C "$TMP"
(cd "$TMP/$NAME" && sha256sum -c MANIFEST.sha256 >/dev/null)
"$TMP/$NAME/bin/svc-node" version
"$TMP/$NAME/bin/cometbft" version
rm -rf "$TMP"
echo "package: $OUT/$NAME.tar.gz"
cat "$OUT/SHA256SUMS.txt"
