#!/usr/bin/env python3
"""Verify SHA256SUMS manifests under docs/evidence.

Every evidence directory must carry a manifest, and the manifest must cover
every file in that directory, so a file added after the checksums were written
cannot sit unverified. Relative paths are resolved against the manifest
directory; absolute paths are recorded external artifacts and are reported, not
read. A local entry that is missing or has the wrong digest fails the check.
"""
from __future__ import annotations

import hashlib
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
EVIDENCE = Path("docs") / "evidence"
MANIFEST = "SHA256SUMS"


def digest(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def manifest_entries(manifest: Path, root: Path, fail) -> tuple[set[Path], int, int, int]:
    """Verify each entry; return resolved local paths, verified, external and entry counts."""
    rel = manifest.relative_to(root)
    covered: set[Path] = set()
    verified = external = entries = 0
    for lineno, raw in enumerate(manifest.read_text().splitlines(), 1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        parts = line.split(maxsplit=1)
        if len(parts) != 2:
            fail(f"{rel}:{lineno}: malformed entry")
            continue
        entries += 1
        want, name = parts[0].lower(), parts[1].lstrip("*")
        if "\\" in name:
            fail(f"{rel}:{lineno}: non-portable path separator in {name!r}; "
                 "manifests must use POSIX '/'")
            continue
        path = Path(name)
        if path.is_absolute():
            external += 1
            print(f"external {rel}: {name}")
            continue
        target = (manifest.parent / path).resolve()
        if not target.is_file() and (root / path).is_file():
            target = (root / path).resolve()
        if not target.is_file():
            fail(f"{rel}:{lineno}: missing {name}")
            continue
        if digest(target) != want:
            fail(f"{rel}:{lineno}: digest mismatch for {name}")
            continue
        covered.add(target)
        verified += 1
    return covered, verified, external, entries


def main(root: Path = ROOT) -> int:
    evidence = root / EVIDENCE
    if not evidence.is_dir():
        print(f"FAIL: no evidence directory at {evidence}", file=sys.stderr)
        return 1
    dirs = sorted(p for p in evidence.iterdir() if p.is_dir())
    if not dirs:
        print("FAIL: no evidence directories found", file=sys.stderr)
        return 1

    failed = 0
    verified = external = 0

    def fail(message: str) -> None:
        nonlocal failed
        print(f"FAIL {message}", file=sys.stderr)
        failed += 1

    for directory in dirs:
        files = [f for f in directory.rglob("*") if f.is_file() and f.name != MANIFEST]
        manifest = directory / MANIFEST
        if not files:
            fail(f"{directory.name}: evidence directory has no files")
            continue
        if not manifest.is_file():
            fail(f"{directory.name}: no {MANIFEST}")
            continue
        covered, local, ext, entries = manifest_entries(manifest, root, fail)
        verified += local
        external += ext
        if entries == 0:
            fail(f"{directory.name}/{MANIFEST}: empty manifest")
            continue
        for f in sorted(files):
            if f.resolve() not in covered:
                fail(f"{directory.name}: {f.relative_to(directory)} is not listed in {MANIFEST}")

    print(f"evidence checksums: {verified} verified, {external} external, {failed} failed")
    if failed:
        return 1
    print("EVIDENCE CHECKSUM CHECK PASSED")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
