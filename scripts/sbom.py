#!/usr/bin/env python3
"""Write a deterministic software bill of materials for a release build.

The inventory is read from the lock files that already pin the build
(`node/go.mod`, `node/go.sum`, `Cargo.lock`), not from a toolchain query, so it
is offline, repeatable and identical on every host that builds the same commit.

Two builds of one commit must produce one `sbom.json`. The output has no
timestamps, every list is sorted and the JSON keys are sorted, so a digest
mismatch means the dependency set changed, not the clock or the host.

With `--artifacts DIR` the inventory also names the digest of each file in that
directory, so a package can ship one SBOM that describes both its dependencies
and the exact binaries beside it. The digest of the SBOM then binds the whole
bundle: rewriting a binary without rewriting the SBOM changes one or the other.

This is inventory, not attestation. It says which dependencies the build claims
and which bytes it shipped; it does not prove the artifact was built from them.
Binding the SBOM to a signed release needs the release keys that E2 still waits
on.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import subprocess
import sys
import tomllib
from pathlib import Path

SCHEMA = "svc-sbom-v1"


def _read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def parse_go_mod(text: str) -> dict:
    """Return the module, Go version, requires and replaces declared by go.mod."""
    module = ""
    go_version = ""
    requires: list[dict] = []
    replaces: list[dict] = []
    block = None
    for raw in text.splitlines():
        line = raw.split("//", 1)[0].strip()
        if not line:
            continue
        if block is None:
            if line.startswith("require ("):
                block = "require"
                continue
            if line.startswith("replace ("):
                block = "replace"
                continue
            if line.startswith("module "):
                module = line[len("module "):].strip()
                continue
            if line.startswith("go "):
                go_version = line[len("go "):].strip()
                continue
            if line.startswith("require "):
                requires.append(_go_require(line[len("require "):], raw))
                continue
            if line.startswith("replace "):
                replaces.append(_go_replace(line[len("replace "):]))
                continue
            continue
        if line == ")":
            block = None
            continue
        if block == "require":
            requires.append(_go_require(line, raw))
        else:
            replaces.append(_go_replace(line))
    requires.sort(key=lambda r: (r["path"], r["version"]))
    replaces.sort(key=lambda r: (r["path"], r["version"]))
    return {
        "module": module,
        "go": go_version,
        "requires": requires,
        "replaces": replaces,
    }


def _go_require(line: str, raw: str) -> dict:
    parts = line.split()
    if len(parts) < 2:
        raise ValueError(f"malformed go.mod require line: {raw.strip()!r}")
    return {
        "path": parts[0],
        "version": parts[1],
        "indirect": "// indirect" in raw,
    }


def _go_replace(line: str) -> dict:
    left, _, right = line.partition("=>")
    left_parts = left.split()
    right_parts = right.split()
    if not left_parts or not right_parts:
        raise ValueError(f"malformed go.mod replace line: {line!r}")
    return {
        "path": left_parts[0],
        "version": left_parts[1] if len(left_parts) > 1 else "",
        "replacement": right_parts[0],
        "replacement_version": right_parts[1] if len(right_parts) > 1 else "",
    }


def parse_go_sum(text: str) -> list[dict]:
    """Return every go.sum entry as module, version and hash, sorted."""
    entries: list[dict] = []
    for raw in text.splitlines():
        line = raw.strip()
        if not line:
            continue
        parts = line.split()
        if len(parts) != 3:
            raise ValueError(f"malformed go.sum line: {raw!r}")
        entries.append({"module": parts[0], "version": parts[1], "hash": parts[2]})
    entries.sort(key=lambda e: (e["module"], e["version"], e["hash"]))
    return entries


def parse_cargo_lock(text: str) -> dict:
    """Return the Cargo.lock packages with their checksums, sorted."""
    doc = tomllib.loads(text)
    packages = []
    for pkg in doc.get("package", []):
        entry = {
            "name": str(pkg.get("name", "")),
            "version": str(pkg.get("version", "")),
            "checksum": str(pkg.get("checksum", "")),
            "source": str(pkg.get("source", "")),
        }
        if not entry["name"] or not entry["version"]:
            raise ValueError("Cargo.lock package without name or version")
        packages.append(entry)
    packages.sort(key=lambda p: (p["name"], p["version"], p["source"]))
    return {"lock_version": doc.get("version"), "packages": packages}


INPUTS = ("node/go.mod", "node/go.sum", "Cargo.lock")


def _git(root: Path, *args: str) -> str | None:
    try:
        out = subprocess.run(
            ["git", "-C", str(root), *args],
            capture_output=True,
            text=True,
            check=True,
        )
        return out.stdout
    except (OSError, subprocess.CalledProcessError):
        return None


def git_state(root: Path) -> dict:
    """Return the commit and whether the dependency inputs match it.

    A dirty input means the SBOM describes file content that the named commit
    does not contain, so the commit must not be read as the inventory's source.
    """
    head = _git(root, "rev-parse", "HEAD")
    if head is None:
        return {"commit": "unknown", "working_tree": "unavailable"}
    status = _git(root, "status", "--porcelain", "--", *INPUTS)
    dirty = status is None or status.strip() != ""
    return {
        "commit": head.strip() or "unknown",
        "working_tree": "dirty" if dirty else "clean",
    }


def input_digests(root: Path) -> dict:
    return {
        name: hashlib.sha256((root / name).read_bytes()).hexdigest()
        for name in sorted(INPUTS)
    }


def artifact_digests(directory: Path) -> dict:
    """Return the SHA-256 of every regular file in `directory`.

    A symlink or a subdirectory is refused rather than followed: the SBOM must
    name the bytes that are shipped, and a link names something else.
    """
    if not directory.is_dir():
        raise ValueError(f"artifact directory not found: {directory}")
    digests = {}
    for entry in sorted(directory.iterdir(), key=lambda item: item.name):
        if entry.is_symlink() or not entry.is_file():
            raise ValueError(f"artifact is not a regular file: {entry.name}")
        digests[entry.name] = hashlib.sha256(entry.read_bytes()).hexdigest()
    if not digests:
        raise ValueError(f"artifact directory is empty: {directory}")
    return digests


def build(root: Path, artifacts: Path | None = None) -> dict:
    go_mod = root / "node" / "go.mod"
    go_sum = root / "node" / "go.sum"
    cargo_lock = root / "Cargo.lock"
    for path in (go_mod, go_sum, cargo_lock):
        if not path.is_file():
            raise FileNotFoundError(f"missing dependency lock file: {path}")

    go = parse_go_mod(_read(go_mod))
    sums = parse_go_sum(_read(go_sum))
    rust = parse_cargo_lock(_read(cargo_lock))
    state = git_state(root)
    doc = {
        "schema": SCHEMA,
        "commit": state["commit"],
        "working_tree": state["working_tree"],
        "inputs": input_digests(root),
        "go": go,
        "go_sum": sums,
        "rust": rust,
        "counts": {
            "go_requires": len(go["requires"]),
            "go_replaces": len(go["replaces"]),
            "go_sum_entries": len(sums),
            "rust_packages": len(rust["packages"]),
        },
    }
    if artifacts is not None:
        doc["artifacts"] = artifact_digests(artifacts)
    return doc


def render(doc: dict) -> str:
    return json.dumps(doc, sort_keys=True, indent=2) + "\n"


def digest(data: str) -> str:
    return hashlib.sha256(data.encode("utf-8")).hexdigest()


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--root", default=str(Path(__file__).resolve().parent.parent))
    parser.add_argument("--out", default="-", help="output path, - for stdout")
    parser.add_argument(
        "--expect-sha256",
        default="",
        help="fail unless the rendered SBOM has this SHA-256",
    )
    parser.add_argument(
        "--artifacts",
        default="",
        help="also record the SHA-256 of every regular file in this directory",
    )
    parser.add_argument(
        "--require-clean",
        action="store_true",
        help="fail unless the dependency inputs match HEAD in a git checkout",
    )
    args = parser.parse_args(argv)

    root = Path(args.root)
    artifacts = Path(args.artifacts) if args.artifacts else None
    try:
        doc = build(root, artifacts)
    except (OSError, ValueError, tomllib.TOMLDecodeError) as exc:
        print(f"error: cannot build the SBOM: {exc}", file=sys.stderr)
        return 2

    tree = doc["working_tree"]
    if args.require_clean and tree != "clean":
        print(
            "error: the dependency inputs do not match HEAD "
            f"(working tree: {tree}); commit or revert them first",
            file=sys.stderr,
        )
        return 4
    if tree == "dirty":
        print(
            "warning: dependency inputs differ from HEAD; the SBOM names "
            f"commit {doc['commit']} but describes modified files",
            file=sys.stderr,
        )
    text = render(doc)

    if args.expect_sha256:
        want = args.expect_sha256.strip().lower()
        if len(want) != 64 or any(c not in "0123456789abcdef" for c in want):
            print("error: --expect-sha256 must be 64 hexadecimal characters", file=sys.stderr)
            return 2
        actual = digest(text)
        if actual != want:
            print(
                f"error: SBOM SHA-256 mismatch: expected {want}, got {actual}",
                file=sys.stderr,
            )
            return 3

    if args.out == "-":
        sys.stdout.write(text)
    else:
        Path(args.out).write_text(text, encoding="utf-8")
        print(f"wrote {args.out} sha256={digest(text)}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
