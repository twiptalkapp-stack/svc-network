#!/usr/bin/env bash
# Build deterministic Linux and Windows SVC laptop validator packages.
#
# The package contains real svc-node and CometBFT binaries plus the local
# svc-wallet tool. It contains no keys, genesis, chain ID or seed values.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="$ROOT/dist/laptop"
VERSION="0.1.0"
COMET_VERSION="v0.38.27"
TARGETS="linux/amd64,windows/amd64"
SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-0}"
export SOURCE_DATE_EPOCH

while [ $# -gt 0 ]; do
  case "$1" in
    --out) OUT="$2"; shift 2 ;;
    --version) VERSION="$2"; shift 2 ;;
    --comet-version) COMET_VERSION="$2"; shift 2 ;;
    --targets) TARGETS="$2"; shift 2 ;;
    -h|--help)
      echo "usage: $0 [--out DIR] [--version V] [--comet-version vX.Y.Z] [--targets linux/amd64,windows/amd64]"
      exit 0 ;;
    *) echo "unknown argument: $1" >&2; exit 2 ;;
  esac
done

mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

GO_BIN="${GO_BIN:-go}"
if ! command -v "$GO_BIN" >/dev/null 2>&1; then
  echo "go toolchain not found (set GO_BIN)" >&2
  exit 1
fi
GO_VERSION="$("$GO_BIN" version)"

echo "building CometBFT $COMET_VERSION in an isolated module"
mkdir -p "$WORK/comet"
( cd "$WORK/comet"
  "$GO_BIN" mod init svc-comet-build >/dev/null 2>&1
  "$GO_BIN" get "github.com/cometbft/cometbft/cmd/cometbft@${COMET_VERSION}" >/dev/null
)

build_one() {
  local goos="$1" goarch="$2"
  local ext=""
  [ "$goos" = "windows" ] && ext=".exe"
  local target="$goos/$goarch"
  local stage="$WORK/stage-$goos-$goarch"
  local pkgname="svc-laptop-${VERSION}-${goos}-${goarch}"
  mkdir -p "$stage/bin" "$stage/scripts" "$stage/config" "$stage/docs"

  echo "building $target"
  ( cd "$ROOT/node"
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -buildvcs=false -o "$stage/bin/svc-node$ext" ./cmd/svc-node
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -buildvcs=false -o "$stage/bin/svc-wallet$ext" ./cmd/svc-wallet
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -buildvcs=false -ldflags "-X main.version=$VERSION" -o "$stage/bin/svc-launcher$ext" ./cmd/svc-launcher
  )
  ( cd "$WORK/comet"
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -buildvcs=false -o "$stage/bin/cometbft$ext" github.com/cometbft/cometbft/cmd/cometbft
  )

  cp "$ROOT/docs/LAPTOP-VALIDATOR.md" "$stage/docs/LAPTOP-VALIDATOR.md"
  cp "$ROOT/docs/PRIVATE-TESTNET.md" "$stage/docs/PRIVATE-TESTNET.md"
  cp "$ROOT/docs/WALLET.md" "$stage/docs/WALLET.md"
  cp "$ROOT/docs/CHECKPOINTS.md" "$stage/docs/CHECKPOINTS.md"
  cp "$ROOT/docs/GOVERNANCE.md" "$stage/docs/GOVERNANCE.md"
  cp "$ROOT/docs/VALIDATOR-KEY-CUSTODY.md" "$stage/docs/VALIDATOR-KEY-CUSTODY.md"
  cp "$ROOT/docs/MAINNET-LAUNCH.md" "$stage/docs/MAINNET-LAUNCH.md"
  cp "$ROOT/SECURITY.md" "$stage/SECURITY.md"
  cp "$ROOT/config/staking.template.json" "$stage/config/staking.template.json"
  cp "$ROOT/config/governance.template.json" "$stage/config/governance.template.json"
  cp "$ROOT/config/mainnet-launch-bundle.template.json" "$stage/config/mainnet-launch-bundle.template.json"
  cp "$ROOT/scripts/launch/healthcheck.py" "$stage/scripts/healthcheck.py"

  if [ "$goos" = "windows" ]; then
    cp "$ROOT/scripts/laptop/install.ps1" "$stage/scripts/install.ps1"
    cp "$ROOT/scripts/laptop/uninstall.ps1" "$stage/scripts/uninstall.ps1"
    cp "$ROOT/scripts/laptop/bootstrap.ps1" "$stage/scripts/bootstrap.ps1"
    cp "$ROOT/scripts/laptop/launch.ps1" "$stage/scripts/launch.ps1"
    cp "$ROOT/scripts/laptop/README-WINDOWS.txt" "$stage/README-LAPTOP.txt"
    cp "$ROOT/scripts/check_bundle.py" "$stage/scripts/check_bundle.py"
  else
    cp "$ROOT/scripts/laptop/install.sh" "$stage/scripts/install.sh"
    cp "$ROOT/scripts/laptop/uninstall.sh" "$stage/scripts/uninstall.sh"
    cp "$ROOT/scripts/laptop/bootstrap.sh" "$stage/scripts/bootstrap.sh"
    cp "$ROOT/scripts/laptop/launch.sh" "$stage/scripts/launch.sh"
    cp "$ROOT/scripts/laptop/README-LINUX.txt" "$stage/README-LAPTOP.txt"
    cp "$ROOT/scripts/check_bundle.py" "$stage/scripts/check_bundle.py"
    chmod +x "$stage/scripts/install.sh" "$stage/scripts/uninstall.sh" "$stage/scripts/bootstrap.sh" "$stage/scripts/launch.sh"
  fi

  printf '%s\n' "$VERSION" > "$stage/VERSION"
  python3 "$ROOT/scripts/sbom.py" --root "$ROOT" --out "$stage/sbom.json" --require-clean --artifacts "$stage/bin"
  {
    echo "package: svc-laptop"
    echo "version: $VERSION"
    echo "target: $target"
    echo "go_version: $GO_VERSION"
    echo "cometbft_version: $COMET_VERSION"
    echo "source_date_epoch: $SOURCE_DATE_EPOCH"
    echo "reproducible_flags: -trimpath -buildvcs=false CGO_ENABLED=0"
    echo "svc_node_sha256: $(sha256sum "$stage/bin/svc-node$ext" | awk '{print $1}')"
    echo "svc_wallet_sha256: $(sha256sum "$stage/bin/svc-wallet$ext" | awk '{print $1}')"
    echo "svc_launcher_sha256: $(sha256sum "$stage/bin/svc-launcher$ext" | awk '{print $1}')"
    echo "cometbft_sha256: $(sha256sum "$stage/bin/cometbft$ext" | awk '{print $1}')"
    echo "sbom_sha256: $(sha256sum "$stage/sbom.json" | awk '{print $1}')"
    echo "contains_keys: false"
    echo "contains_network_parameters: false"
  } > "$stage/BUILD-INFO.txt"

  ( cd "$stage"
    find . -type f ! -name MANIFEST.sha256 -printf '%P\n' | LC_ALL=C sort | while read -r f; do
      printf '%s  %s\n' "$(sha256sum "$f" | awk '{print $1}')" "$f"
    done > MANIFEST.sha256
  )

  local outfile
  if [ "$goos" = "windows" ]; then
    outfile="$OUT/$pkgname.zip"
    python3 - "$stage" "$outfile" <<'PY'
import os, sys, zipfile
stage, out = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(stage):
        dirs.sort(); files.sort()
        for name in files:
            p = os.path.join(root, name)
            rel = os.path.relpath(p, stage).replace(os.sep, "/")
            info = zipfile.ZipInfo(rel, date_time=(1980,1,1,0,0,0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = (0o755 if rel.startswith("bin/") or rel.startswith("scripts/") else 0o644) << 16
            with open(p, "rb") as f:
                z.writestr(info, f.read())
PY
  else
    outfile="$OUT/$pkgname.tar.gz"
    ( cd "$stage" && tar --sort=name --mtime="@0" --owner=0 --group=0 --numeric-owner -cf - . | gzip -n > "$outfile" )
  fi
  ( cd "$OUT" && sha256sum "$(basename "$outfile")" ) >> "$OUT/SHA256SUMS"
  echo "wrote $outfile"
}

: > "$OUT/SHA256SUMS"
IFS=',' read -ra LIST <<< "$TARGETS"
for t in "${LIST[@]}"; do
  goos="${t%%/*}"; goarch="${t##*/}"
  build_one "$goos" "$goarch"
done

echo "package build complete:"
cat "$OUT/SHA256SUMS"
