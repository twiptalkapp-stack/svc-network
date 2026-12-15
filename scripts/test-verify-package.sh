#!/usr/bin/env bash
# Negative and positive tests for scripts/verify-package.sh.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERIFY="$ROOT/scripts/verify-package.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

make_pkg() {
  local dir="$1"
  mkdir -p "$dir/pkg/bin"
  printf '#!/bin/sh\necho 0.1.0\n' > "$dir/pkg/bin/svc-node"
  printf '#!/bin/sh\necho v0.38.27\n' > "$dir/pkg/bin/cometbft"
  printf '#!/bin/sh\necho dev\n' > "$dir/pkg/bin/svc-launcher"
  printf '#!/bin/sh\necho 0.1.0\n' > "$dir/pkg/bin/svc-wallet"
  chmod +x "$dir/pkg/bin/svc-node" "$dir/pkg/bin/cometbft" "$dir/pkg/bin/svc-launcher" \
    "$dir/pkg/bin/svc-wallet"
  printf '0.1.0\n' > "$dir/pkg/VERSION"
  write_sbom "$dir/pkg" svc-laptop
  ( cd "$dir/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
    xargs -0 sha256sum > MANIFEST.sha256 )
  ( cd "$dir" && tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
    sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
}

# A package describes itself: sbom.json names every binary, BUILD-INFO.txt names
# the SBOM digest, and `product` decides whether an SBOM is required.
write_sbom() {
  local pkg="$1" product="${2:-svc-laptop}"
  python3 - "$pkg" "$product" <<'PY'
import hashlib, json, pathlib, sys

pkg = pathlib.Path(sys.argv[1])
product = sys.argv[2]
artifacts = {
    path.name: hashlib.sha256(path.read_bytes()).hexdigest()
    for path in sorted((pkg / "bin").iterdir())
}
(pkg / "sbom.json").write_text(
    json.dumps({"schema": "svc-sbom-v1", "artifacts": artifacts}, sort_keys=True, indent=2) + "\n"
)
digest = hashlib.sha256((pkg / "sbom.json").read_bytes()).hexdigest()
rows = ["package: " + product, "version: 0.1.0", "sbom_sha256: " + digest]
for name, value in sorted(artifacts.items()):
    stem = name[:-4] if name.endswith(".exe") else name
    rows.append(f"{stem.replace('-', '_')}_sha256: {value}")
(pkg / "BUILD-INFO.txt").write_text("\n".join(rows) + "\n")
PY
}

# Repack after a deliberate edit so a test fails for the reason it names.
repack() {
  local dir="$1"
  ( cd "$dir/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
    xargs -0 sha256sum > MANIFEST.sha256 )
  ( cd "$dir" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
    tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
    sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
}

make_pkg "$WORK/good"
"$VERIFY" "$WORK/good/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null

make_win_pkg() {
  local dir="$1" machine="$2" crlf="${3:-lf}"
  mkdir -p "$dir/pkg/bin"
  for name in svc-node svc-wallet svc-launcher cometbft; do
    python3 - "$dir/pkg/bin/$name.exe" "$machine" <<'PY'
import struct, sys
path, machine = sys.argv[1], int(sys.argv[2], 0)
buf = bytearray(0x100)
buf[0:2] = b"MZ"
struct.pack_into("<I", buf, 0x3C, 0x80)
buf[0x80:0x84] = b"PE\0\0"
struct.pack_into("<H", buf, 0x84, machine)
open(path, "wb").write(buf)
PY
  done
  write_sbom "$dir/pkg" svc-laptop
  printf '0.1.0\r\n' > "$dir/pkg/VERSION"
  ( cd "$dir/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
    xargs -0 sha256sum > MANIFEST.sha256 )
  if [ "$crlf" = crlf ]; then
    python3 - "$dir/pkg/MANIFEST.sha256" <<'PY'
import sys
p = sys.argv[1]
data = open(p, "rb").read().replace(b"\n", b"\r\n")
open(p, "wb").write(data)
PY
  fi
  python3 - "$dir" <<'PY'
import os, sys, zipfile
d = sys.argv[1]
stage = os.path.join(d, "pkg")
out = os.path.join(d, "svc-win-0.1.0-windows-amd64.zip")
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(stage):
        dirs.sort(); files.sort()
        for n in files:
            p = os.path.join(root, n)
            z.write(p, os.path.relpath(p, d))
PY
  ( cd "$dir" && sha256sum svc-win-0.1.0-windows-amd64.zip > SHA256SUMS )
  if [ "$crlf" = crlf ]; then
    python3 - "$dir/SHA256SUMS" <<'PY'
import sys
p = sys.argv[1]
data = open(p, "rb").read().replace(b"\n", b"\r\n")
open(p, "wb").write(data)
PY
  fi
}

# A correct x86-64 PE is accepted; the wrong ABI is rejected without running it.
make_win_pkg "$WORK/win-good" 0x8664
"$VERIFY" "$WORK/win-good/svc-win-0.1.0-windows-amd64.zip" >/dev/null

# CRLF checksum and manifest files (as written by Windows PowerShell) verify too.
make_win_pkg "$WORK/win-crlf" 0x8664 crlf
"$VERIFY" "$WORK/win-crlf/svc-win-0.1.0-windows-amd64.zip" >/dev/null

make_win_pkg "$WORK/win-arm64" 0xAA64
if "$VERIFY" "$WORK/win-arm64/svc-win-0.1.0-windows-amd64.zip" >/dev/null 2>&1; then
  echo "FAIL: ARM64 PE accepted" >&2
  exit 1
fi

make_win_pkg "$WORK/win-notpe" 0x8664
printf 'not a PE\n' > "$WORK/win-notpe/pkg/bin/svc-node.exe"
( cd "$WORK/win-notpe/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256 )
python3 - "$WORK/win-notpe" <<'PY'
import os, sys, zipfile
d = sys.argv[1]; stage = os.path.join(d, "pkg")
out = os.path.join(d, "svc-win-0.1.0-windows-amd64.zip")
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(stage):
        dirs.sort(); files.sort()
        for n in files:
            p = os.path.join(root, n); z.write(p, os.path.relpath(p, d))
PY
( cd "$WORK/win-notpe" && sha256sum svc-win-0.1.0-windows-amd64.zip > SHA256SUMS )
if "$VERIFY" "$WORK/win-notpe/svc-win-0.1.0-windows-amd64.zip" >/dev/null 2>&1; then
  echo "FAIL: non-PE .exe accepted" >&2
  exit 1
fi

make_pkg "$WORK/badsum"
printf '0000000000000000000000000000000000000000000000000000000000000000  svc-test-0.1.0-linux-x64.tar.gz\n' \
  > "$WORK/badsum/SHA256SUMS"
if "$VERIFY" "$WORK/badsum/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: wrong archive checksum accepted" >&2
  exit 1
fi

make_pkg "$WORK/secret"
printf '{}\n' > "$WORK/secret/pkg/genesis.json"
( cd "$WORK/secret/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256 )
( cd "$WORK/secret" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/secret/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package containing genesis.json accepted" >&2
  exit 1
fi

make_pkg "$WORK/state"
printf '{}\n' > "$WORK/state/pkg/priv_validator_state.json"
( cd "$WORK/state/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256 )
( cd "$WORK/state" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/state/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package containing priv_validator_state.json accepted" >&2
  exit 1
fi

# An extra member that the manifest does not name must be rejected: sha256sum -c
# only checks listed files, so a shim or stale binary would otherwise pass.
make_pkg "$WORK/unlisted-tar"
printf '#!/bin/sh\necho hijacked\n' > "$WORK/unlisted-tar/pkg/bin/svc-node.sh"
chmod +x "$WORK/unlisted-tar/pkg/bin/svc-node.sh"
( cd "$WORK/unlisted-tar" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/unlisted-tar/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: tar package with an unlisted member accepted" >&2
  exit 1
fi

make_win_pkg "$WORK/unlisted-zip" 0x8664
printf 'stale\n' > "$WORK/unlisted-zip/pkg/bin/extra.dll"
python3 - "$WORK/unlisted-zip" <<'PY'
import os, sys, zipfile
d = sys.argv[1]; stage = os.path.join(d, "pkg")
out = os.path.join(d, "svc-win-0.1.0-windows-amd64.zip")
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(stage):
        dirs.sort(); files.sort()
        for n in files:
            p = os.path.join(root, n); z.write(p, os.path.relpath(p, d))
PY
( cd "$WORK/unlisted-zip" && sha256sum svc-win-0.1.0-windows-amd64.zip > SHA256SUMS )
if "$VERIFY" "$WORK/unlisted-zip/svc-win-0.1.0-windows-amd64.zip" >/dev/null 2>&1; then
  echo "FAIL: zip package with an unlisted member accepted" >&2
  exit 1
fi

# A member outside the package root (next to it in the archive) is unlisted too.
make_pkg "$WORK/stray-root"
( cd "$WORK/stray-root" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  printf 'stray\n' > stray.txt && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg stray.txt && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/stray-root/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with a file outside the package root accepted" >&2
  exit 1
fi

# A manifest that names a file the archive does not contain stays rejected.
make_pkg "$WORK/missing-member"
( cd "$WORK/missing-member" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  rm -f pkg/bin/svc-launcher && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/missing-member/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package missing a manifest member accepted" >&2
  exit 1
fi

# The SBOM binding: a binary swapped with a regenerated manifest is caught only
# by the digest the SBOM names.
make_pkg "$WORK/sbom-swap"
printf '#!/bin/sh\necho 0.1.0-tampered\n' > "$WORK/sbom-swap/pkg/bin/svc-launcher"
chmod +x "$WORK/sbom-swap/pkg/bin/svc-launcher"
repack "$WORK/sbom-swap"
if "$VERIFY" "$WORK/sbom-swap/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with a binary that disagrees with the SBOM accepted" >&2
  exit 1
fi

# A rewritten SBOM that BUILD-INFO.txt does not name is refused.
make_pkg "$WORK/sbom-rewritten"
printf '{"schema":"svc-sbom-v1","artifacts":{}}\n' > "$WORK/sbom-rewritten/pkg/sbom.json"
repack "$WORK/sbom-rewritten"
if "$VERIFY" "$WORK/sbom-rewritten/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with an SBOM BUILD-INFO.txt does not name accepted" >&2
  exit 1
fi

# A missing sbom.json is refused when BUILD-INFO.txt names one.
make_pkg "$WORK/sbom-missing"
rm -f "$WORK/sbom-missing/pkg/sbom.json"
repack "$WORK/sbom-missing"
if "$VERIFY" "$WORK/sbom-missing/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package whose declared SBOM is missing accepted" >&2
  exit 1
fi

# A laptop package that declares no SBOM at all is refused.
make_pkg "$WORK/sbom-absent"
sed -i '/^sbom_sha256:/d' "$WORK/sbom-absent/pkg/BUILD-INFO.txt"
repack "$WORK/sbom-absent"
if "$VERIFY" "$WORK/sbom-absent/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: laptop package without an SBOM accepted" >&2
  exit 1
fi

# A binary the SBOM omits is refused even though the manifest names it.
make_pkg "$WORK/sbom-partial"
python3 - "$WORK/sbom-partial/pkg" <<'PY'
import hashlib, json, pathlib, sys
pkg = pathlib.Path(sys.argv[1])
doc = json.loads((pkg / "sbom.json").read_text())
doc["artifacts"].pop("cometbft")
(pkg / "sbom.json").write_text(json.dumps(doc, sort_keys=True, indent=2) + "\n")
digest = hashlib.sha256((pkg / "sbom.json").read_bytes()).hexdigest()
lines = ["sbom_sha256: " + digest if l.startswith("sbom_sha256:") else l
         for l in (pkg / "BUILD-INFO.txt").read_text().splitlines()]
(pkg / "BUILD-INFO.txt").write_text("\n".join(lines) + "\n")
PY
repack "$WORK/sbom-partial"
if "$VERIFY" "$WORK/sbom-partial/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package whose SBOM omits a binary accepted" >&2
  exit 1
fi

# A product with no SBOM is accepted, and the verifier says so instead of
# implying it checked one.
make_pkg "$WORK/product-nosbom"
rm -f "$WORK/product-nosbom/pkg/bin/svc-wallet" "$WORK/product-nosbom/pkg/bin/svc-launcher"
python3 - "$WORK/product-nosbom/pkg" <<'PY'
import hashlib, json, pathlib, sys
pkg = pathlib.Path(sys.argv[1])
doc = json.loads((pkg / "sbom.json").read_text())
doc["artifacts"] = {p.name: hashlib.sha256(p.read_bytes()).hexdigest()
                    for p in sorted((pkg / "bin").iterdir())}
(pkg / "sbom.json").write_text(json.dumps(doc, sort_keys=True, indent=2) + "\n")
PY
sed -i 's/^package: svc-laptop$/product=svc-devnet/; /^sbom_sha256:/d' \
  "$WORK/product-nosbom/pkg/BUILD-INFO.txt"
repack "$WORK/product-nosbom"
out="$("$VERIFY" "$WORK/product-nosbom/svc-test-0.1.0-linux-x64.tar.gz")"
case "$out" in
  *"sbom=not-declared"*) ;;
  *) echo "FAIL: verifier did not report a missing SBOM declaration: $out" >&2; exit 1 ;;
esac

# An out-of-band SBOM digest that does not match is refused, and the matching
# one is accepted. This is how an operator pins the release they expect.
make_pkg "$WORK/pinned"
good="$(sha256sum "$WORK/pinned/pkg/sbom.json" | awk '{print $1}')"
"$VERIFY" "$WORK/pinned/svc-test-0.1.0-linux-x64.tar.gz" --expect-sbom-sha256 "$good" >/dev/null
if "$VERIFY" "$WORK/pinned/svc-test-0.1.0-linux-x64.tar.gz" \
  --expect-sbom-sha256 0000000000000000000000000000000000000000000000000000000000000000 >/dev/null 2>&1; then
  echo "FAIL: verifier accepted an SBOM that does not match the expected digest" >&2
  exit 1
fi

# A BUILD-INFO.txt with a repeated key is ambiguous, not a duplicate to merge:
# two readers could pick different values, so it is refused.
make_pkg "$WORK/dup-key"
printf 'sbom_sha256: %s\n' "$(printf '0%.0s' $(seq 64))" >> "$WORK/dup-key/pkg/BUILD-INFO.txt"
repack "$WORK/dup-key"
if "$VERIFY" "$WORK/dup-key/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with a repeated BUILD-INFO key accepted" >&2
  exit 1
fi

# package and product are the same statement made twice; both is a contradiction.
make_pkg "$WORK/two-products"
printf 'product: svc-devnet\n' >> "$WORK/two-products/pkg/BUILD-INFO.txt"
repack "$WORK/two-products"
if "$VERIFY" "$WORK/two-products/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package declaring both package and product accepted" >&2
  exit 1
fi

# A line that is not a key/value pair is refused rather than skipped.
make_pkg "$WORK/malformed"
printf 'this line is not a pair\n' >> "$WORK/malformed/pkg/BUILD-INFO.txt"
repack "$WORK/malformed"
if "$VERIFY" "$WORK/malformed/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with a malformed BUILD-INFO line accepted" >&2
  exit 1
fi

# Relabelling the product inside the bundle cannot opt out of the SBOM: the
# archive the operator downloaded is named svc-laptop, so an SBOM is required.
make_pkg "$WORK/relabel"
sed -i 's/^package: svc-laptop$/product=svc-devnet/; /^sbom_sha256:/d' \
  "$WORK/relabel/pkg/BUILD-INFO.txt"
repack "$WORK/relabel"
mv "$WORK/relabel/svc-test-0.1.0-linux-x64.tar.gz" "$WORK/relabel/svc-laptop-0.1.0-linux-x64.tar.gz"
( cd "$WORK/relabel" && sha256sum svc-laptop-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/relabel/svc-laptop-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: a relabelled laptop bundle opted out of the SBOM" >&2
  exit 1
fi

# Renaming the archive does not help either: the wallet and launcher are what
# only a laptop bundle ships, so its shape decides even under a neutral name.
make_pkg "$WORK/relabel-neutral"
sed -i 's/^package: svc-laptop$/product=svc-devnet/; /^sbom_sha256:/d' \
  "$WORK/relabel-neutral/pkg/BUILD-INFO.txt"
repack "$WORK/relabel-neutral"
mv "$WORK/relabel-neutral/svc-test-0.1.0-linux-x64.tar.gz" "$WORK/relabel-neutral/bundle.tar.gz"
( cd "$WORK/relabel-neutral" && sha256sum bundle.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/relabel-neutral/bundle.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: a relabelled and renamed laptop bundle opted out of the SBOM" >&2
  exit 1
fi

# An artifact path that leaves bin/ is refused.
make_pkg "$WORK/traversal"
printf 'stray\n' > "$WORK/traversal/pkg/notes.txt"
python3 - "$WORK/traversal/pkg" <<'PY'
import hashlib, json, pathlib, sys
pkg = pathlib.Path(sys.argv[1])
doc = json.loads((pkg / "sbom.json").read_text())
doc["artifacts"]["../notes.txt"] = hashlib.sha256((pkg / "notes.txt").read_bytes()).hexdigest()
(pkg / "sbom.json").write_text(json.dumps(doc, sort_keys=True, indent=2) + "\n")
digest = hashlib.sha256((pkg / "sbom.json").read_bytes()).hexdigest()
lines = ["sbom_sha256: " + digest if l.startswith("sbom_sha256:") else l
         for l in (pkg / "BUILD-INFO.txt").read_text().splitlines()]
(pkg / "BUILD-INFO.txt").write_text("\n".join(lines) + "\n")
PY
repack "$WORK/traversal"
if "$VERIFY" "$WORK/traversal/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package whose SBOM names a path outside bin/ accepted" >&2
  exit 1
fi

# An SBOM with the wrong schema is refused.
make_pkg "$WORK/bad-schema"
python3 - "$WORK/bad-schema/pkg" <<'PY'
import hashlib, json, pathlib, sys
pkg = pathlib.Path(sys.argv[1])
doc = json.loads((pkg / "sbom.json").read_text())
doc["schema"] = "svc-sbom-v2"
(pkg / "sbom.json").write_text(json.dumps(doc, sort_keys=True, indent=2) + "\n")
digest = hashlib.sha256((pkg / "sbom.json").read_bytes()).hexdigest()
lines = ["sbom_sha256: " + digest if l.startswith("sbom_sha256:") else l
         for l in (pkg / "BUILD-INFO.txt").read_text().splitlines()]
(pkg / "BUILD-INFO.txt").write_text("\n".join(lines) + "\n")
PY
repack "$WORK/bad-schema"
if "$VERIFY" "$WORK/bad-schema/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with an unknown SBOM schema accepted" >&2
  exit 1
fi

# An extra binary that the SBOM, the manifest and BUILD-INFO.txt all agree on is
# still refused: a laptop bundle ships a fixed set.
make_pkg "$WORK/extra-binary"
printf '#!/bin/sh\necho smuggled\n' > "$WORK/extra-binary/pkg/bin/svc-helper"
chmod +x "$WORK/extra-binary/pkg/bin/svc-helper"
python3 - "$WORK/extra-binary/pkg" <<'PY'
import hashlib, json, pathlib, sys
pkg = pathlib.Path(sys.argv[1])
doc = json.loads((pkg / "sbom.json").read_text())
for path in sorted((pkg / "bin").iterdir()):
    doc["artifacts"][path.name] = hashlib.sha256(path.read_bytes()).hexdigest()
(pkg / "sbom.json").write_text(json.dumps(doc, sort_keys=True, indent=2) + "\n")
digest = hashlib.sha256((pkg / "sbom.json").read_bytes()).hexdigest()
lines = ["sbom_sha256: " + digest if l.startswith("sbom_sha256:") else l
         for l in (pkg / "BUILD-INFO.txt").read_text().splitlines()]
(pkg / "BUILD-INFO.txt").write_text("\n".join(lines) + "\n")
PY
repack "$WORK/extra-binary"
if "$VERIFY" "$WORK/extra-binary/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with an extra binary accepted" >&2
  exit 1
fi

# A tar member that is a symlink hashes consistently against its target, so the
# verifier must refuse the entry itself.
make_pkg "$WORK/symlink-member"
ln -s /etc/hostname "$WORK/symlink-member/pkg/bin/svc-link"
( cd "$WORK/symlink-member/pkg" && find . -type f ! -name MANIFEST.sha256 -print0 | sort -z | \
  xargs -0 sha256sum > MANIFEST.sha256 )
( cd "$WORK/symlink-member" && rm -f svc-test-0.1.0-linux-x64.tar.gz && \
  tar -czf svc-test-0.1.0-linux-x64.tar.gz pkg && \
  sha256sum svc-test-0.1.0-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/symlink-member/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package with a symlink member accepted" >&2
  exit 1
fi

# The real devnet BUILD-INFO.txt uses key=value with a colon inside a timestamp.
# That row must parse as one key, not as a key named after a truncated timestamp.
make_pkg "$WORK/devnet-format"
rm -f "$WORK/devnet-format/pkg/bin/svc-wallet" "$WORK/devnet-format/pkg/bin/svc-launcher"
cat > "$WORK/devnet-format/pkg/BUILD-INFO.txt" <<'INFO'
product=svc-devnet
version=0.1.0
git_sha=0000000000000000000000000000000000000000
go_version=go version go1.26.12 linux/amd64
cometbft_binary_version=0.38.27
svc_node_sha256=unused
platform=linux-x64
build_epoch_utc=2026-12-15T00:00:00Z
source_date_epoch=0
reproducible=true
scope=local-devnet-only
tokens_have_value=false
INFO
repack "$WORK/devnet-format"
mv "$WORK/devnet-format/svc-test-0.1.0-linux-x64.tar.gz" \
  "$WORK/devnet-format/svc-devnet-0.1.0-linux-x64.tar.gz"
( cd "$WORK/devnet-format" && sha256sum svc-devnet-0.1.0-linux-x64.tar.gz > SHA256SUMS )
out="$("$VERIFY" "$WORK/devnet-format/svc-devnet-0.1.0-linux-x64.tar.gz")"
case "$out" in
  *"sbom=not-declared"*) ;;
  *) echo "FAIL: devnet-format BUILD-INFO.txt did not verify: $out" >&2; exit 1 ;;
esac

# A release is identified by one version: the archive name, VERSION and
# BUILD-INFO.txt must agree, so a bundle cannot claim two releases at once.
make_pkg "$WORK/version-mismatch"
printf '0.2.0\n' > "$WORK/version-mismatch/pkg/VERSION"
repack "$WORK/version-mismatch"
if "$VERIFY" "$WORK/version-mismatch/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package whose VERSION disagrees with BUILD-INFO accepted" >&2
  exit 1
fi

# Dropping VERSION from a laptop bundle is not a way to skip the comparison.
make_pkg "$WORK/version-absent"
rm -f "$WORK/version-absent/pkg/VERSION"
repack "$WORK/version-absent"
if "$VERIFY" "$WORK/version-absent/svc-test-0.1.0-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: laptop package with no VERSION file accepted" >&2
  exit 1
fi

# An archive named for another release is refused even when everything inside
# agrees with itself.
make_pkg "$WORK/version-renamed"
repack "$WORK/version-renamed"
mv "$WORK/version-renamed/svc-test-0.1.0-linux-x64.tar.gz" "$WORK/version-renamed/svc-test-0.9.9-linux-x64.tar.gz"
( cd "$WORK/version-renamed" && sha256sum svc-test-0.9.9-linux-x64.tar.gz > SHA256SUMS )
if "$VERIFY" "$WORK/version-renamed/svc-test-0.9.9-linux-x64.tar.gz" >/dev/null 2>&1; then
  echo "FAIL: package whose archive name claims another version accepted" >&2
  exit 1
fi

echo "ok: package verifier accepts a good package and rejects bad checksums, forbidden files, manifest coverage gaps, ambiguous BUILD-INFO keys, relabelled products, unsafe artifact paths, unexpected binaries, symlinks, SBOM mismatches and disagreeing versions"
