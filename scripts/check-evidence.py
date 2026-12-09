#!/usr/bin/env python3
"""Verify SHA256SUMS manifests under docs/evidence.

Relative paths are resolved against the manifest directory. Absolute paths are
recorded external artifacts and are reported, not read. A local entry that is
missing or has the wrong digest fails the check.
"""
from __future__ import annotations

import hashlib
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def digest(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main() -> int:
    manifests = sorted((ROOT / "docs" / "evidence").rglob("SHA256SUMS"))
    if not manifests:
        print("FAIL: no evidence manifests found", file=sys.stderr)
        return 1

    failed = 0
    verified = external = 0
    for manifest in manifests:
        rel = manifest.relative_to(ROOT)
        local = 0
        for lineno, raw in enumerate(manifest.read_text().splitlines(), 1):
            line = raw.strip()
            if not line or line.startswith("#"):
                continue
            parts = line.split(maxsplit=1)
            if len(parts) != 2:
                print(f"FAIL {rel}:{lineno}: malformed entry", file=sys.stderr)
                failed += 1
                continue
            want, name = parts[0].lower(), parts[1].lstrip("*")
            path = Path(name)
            if path.is_absolute():
                external += 1
                print(f"external {rel}: {name}")
                continue
            target = (manifest.parent / path).resolve()
            if not target.is_file() and (ROOT / path).is_file():
                target = (ROOT / path).resolve()
            if not target.is_file():
                print(f"FAIL {rel}:{lineno}: missing {name}", file=sys.stderr)
                failed += 1
                continue
            got = digest(target)
            if got != want:
                print(f"FAIL {rel}:{lineno}: digest mismatch for {name}", file=sys.stderr)
                failed += 1
                continue
            local += 1
            verified += 1
        if local == 0 and external == 0:
            print(f"FAIL {rel}: empty manifest", file=sys.stderr)
            failed += 1
        elif local == 0:
            print(f"skip {rel}: external artifacts only")

    print(f"evidence checksums: {verified} verified, {external} external, {failed} failed")
    if failed:
        return 1
    print("EVIDENCE CHECKSUM CHECK PASSED")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
