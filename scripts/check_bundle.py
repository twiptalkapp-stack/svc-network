#!/usr/bin/env python3
"""Check that a built SVC bundle describes itself consistently.

Every producer writes the same three statements: MANIFEST.sha256 lists the
files, BUILD-INFO.txt names the SBOM and each binary, and sbom.json names the
SBOM schema and each binary's digest. This module is the one implementation of
those comparisons, so the Linux verifier, the Windows verifier and their tests
cannot drift apart.

A failure exits non-zero with the reason on stderr. Success prints
`sbom=ok` or `sbom=not-declared`.

usage: check_bundle.py ROOT ARCHIVE_NAME [--top EXTRACT_DIR] [--expect-sbom-sha256 HEX64]
"""
import hashlib
import json
import pathlib
import posixpath
import re
import sys

# The binaries each product ships. A bundle in one of these families may not add
# or drop a name, even when the SBOM, the manifest and BUILD-INFO.txt were all
# rewritten to agree: that is the difference between a consistent bundle and the
# bundle this product ships.
FAMILIES = {
    "svc-laptop": {"cometbft", "svc-launcher", "svc-node", "svc-wallet"},
    "svc-validator": {"svc-validator"},
}
SCHEMA = "svc-sbom-v1"


class BundleError(Exception):
    pass


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def read_text(path):
    # PowerShell 5.1's Set-Content -Encoding utf8 writes a BOM, and the Windows
    # producers use CRLF, so both are normalised here.
    return path.read_text(encoding="utf-8-sig", errors="replace")


def parse_build_info(path):
    """Parse BUILD-INFO.txt into a dict, refusing anything ambiguous."""
    if not path.is_file():
        raise BundleError("BUILD-INFO.txt missing")
    info = {}
    for line in read_text(path).splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        # The earliest separator wins: a row like
        # build_epoch_utc=2026-12-15T00:00:00Z must not split at the ':'.
        cuts = [i for i in (line.find(":"), line.find("=")) if i >= 0]
        if not cuts:
            raise BundleError(f"BUILD-INFO.txt line is not a key/value pair: {line}")
        key = line[:min(cuts)].strip()
        value = line[min(cuts) + 1:].strip()
        if not key or not value:
            raise BundleError(f"BUILD-INFO.txt line has an empty key or value: {line}")
        if key in info:
            # Two readings of one key are an ambiguity, not something to merge:
            # no two readers may disagree about which value is in force.
            raise BundleError(f"BUILD-INFO.txt repeats the key {key}")
        info[key] = value
    return info


def product_of(info):
    if "package" in info and "product" in info:
        raise BundleError("BUILD-INFO.txt declares both package and product")
    product = info.get("package") or info.get("product") or ""
    if not product:
        raise BundleError("BUILD-INFO.txt does not name a package or product")
    return product


def shipped_binaries(root):
    bin_dir = root / "bin"
    if not bin_dir.is_dir():
        return []
    return sorted(p.name for p in bin_dir.iterdir() if p.is_file())


def check_no_links(root):
    for path in sorted(root.rglob("*")):
        if path.is_symlink():
            raise BundleError(f"package contains a link: {path.relative_to(root).as_posix()}")


def check_manifest(root, top=None):
    manifest = root / "MANIFEST.sha256"
    if not manifest.is_file():
        raise BundleError("MANIFEST.sha256 missing")
    if not manifest.is_file():
        raise BundleError("MANIFEST.sha256 missing")
    listed = {}
    for line in read_text(manifest).splitlines():
        line = line.strip()
        if not line:
            continue
        parts = line.split(None, 1)
        if len(parts) != 2:
            raise BundleError(f"MANIFEST.sha256 line is not a digest and a path: {line}")
        # `find . | xargs sha256sum` writes ./bin/x, so normalise before compare.
        digest, name = parts[0].lower(), posixpath.normpath(parts[1].lstrip("*").strip())
        if not re.fullmatch(r"[0-9a-f]{64}", digest):
            raise BundleError(f"MANIFEST.sha256 has a malformed digest: {line}")
        if name.startswith("/") or ".." in pathlib.PurePosixPath(name).parts:
            raise BundleError(f"MANIFEST.sha256 names an unsafe path: {name}")
        if name in listed:
            raise BundleError(f"MANIFEST.sha256 lists {name} twice")
        listed[name] = digest
    for name, digest in sorted(listed.items()):
        path = root / name
        if not path.is_file():
            raise BundleError(f"MANIFEST.sha256 names a file that is not shipped: {name}")
        actual = sha256(path)
        if actual != digest:
            raise BundleError(f"manifest digest mismatch: {name}")
    # sha256sum -c only checks the files the manifest names, so an extra member
    # (a shim earlier on PATH, a shadowing library, a stale binary) would pass.
    unlisted = [p.relative_to(root).as_posix() for p in sorted(root.rglob("*"))
                if p.is_file() and p.name != "MANIFEST.sha256"
                and p.relative_to(root).as_posix() not in listed]
    if unlisted:
        raise BundleError("files not listed in MANIFEST.sha256: " + ", ".join(unlisted))
    if top is not None:
        # A member beside the package root is unlisted too, and the manifest
        # check above cannot see it because it reads inside the root only.
        strays = sorted(p.relative_to(top).as_posix() for p in top.rglob("*")
                        if p.is_file() and not p.is_relative_to(root))
        if strays:
            raise BundleError("archive members outside the package root: " + ", ".join(strays))


def check_version(root, info, archive):
    declared = info.get("version", "")
    if not declared:
        raise BundleError("BUILD-INFO.txt does not state a version")
    version_file = root / "VERSION"
    on_disk = read_text(version_file).strip() if version_file.is_file() else ""
    family = family_of(root, info, archive)
    if family == "svc-laptop" and not on_disk:
        # Deleting VERSION must not be a way to skip the comparison.
        raise BundleError("laptop package has no VERSION file")
    if on_disk and on_disk != declared:
        raise BundleError(f"VERSION says {on_disk}, BUILD-INFO.txt says {declared}")
    named = re.search(r"(\d+\.\d+\.\d+)", archive)
    if named and named.group(1) != declared:
        raise BundleError(f"archive name says {named.group(1)}, BUILD-INFO.txt says {declared}")


def family_of(root, info, archive):
    """Which known product this bundle is, or None if it is another product.

    The product inside BUILD-INFO.txt is the first statement, but it is also the
    one an attacker can rewrite, so the archive name and the binaries present
    decide too. Relabelling the product therefore cannot opt a laptop bundle out
    of its checks.
    """
    product = product_of(info)
    if product in FAMILIES:
        return product
    if any((root / "bin" / n).exists() for n in
           ("svc-wallet", "svc-wallet.exe", "svc-launcher", "svc-launcher.exe")):
        return "svc-laptop"
    for family in FAMILIES:
        if family in archive:
            return family
    return None


def check_sbom(root, info, archive, expect=""):
    """Bind the shipped binaries to the SBOM the bundle declares."""
    product = product_of(info)
    family = family_of(root, info, archive)
    required = family is not None

    declared = info.get("sbom_sha256", "").lower()
    if not declared:
        if required:
            raise BundleError(f"{family} package does not declare sbom_sha256")
        return "not-declared"
    if not re.fullmatch(r"[0-9a-f]{64}", declared):
        raise BundleError(f"BUILD-INFO.txt sbom_sha256 is not a SHA-256: {declared}")

    sbom_path = root / "sbom.json"
    if sbom_path.is_symlink():
        raise BundleError("sbom.json is a symlink")
    if not sbom_path.is_file():
        raise BundleError("BUILD-INFO.txt names an SBOM but sbom.json is missing")
    actual = sha256(sbom_path)
    if actual != declared:
        raise BundleError(f"sbom.json sha256 {actual} != BUILD-INFO sbom_sha256 {declared}")
    if expect and actual != expect:
        # The operator may know the digest out of band; BUILD-INFO.txt alone is
        # written by whoever produced the archive.
        raise BundleError(f"sbom.json sha256 {actual} != expected {expect}")

    try:
        doc = json.loads(read_text(sbom_path))
    except ValueError as exc:
        raise BundleError(f"sbom.json is not valid JSON: {exc}")
    if not isinstance(doc, dict):
        raise BundleError("sbom.json is not a JSON object")
    if doc.get("schema") != SCHEMA:
        raise BundleError(f"sbom.json schema is {doc.get('schema')!r}, expected {SCHEMA!r}")

    artifacts = doc.get("artifacts")
    if artifacts is None:
        if required:
            raise BundleError(f"{product} SBOM names no artifacts")
        return "not-declared"
    if not isinstance(artifacts, dict) or not artifacts:
        raise BundleError("sbom.json artifacts is not a non-empty object")

    bin_dir = root / "bin"
    if not bin_dir.is_dir():
        raise BundleError("package has an SBOM with artifacts but no bin directory")
    for name in sorted(artifacts):
        if name.startswith("/") or "\\" in name or ".." in pathlib.PurePosixPath(name).parts:
            raise BundleError(f"SBOM names an unsafe artifact path: {name}")
        path = bin_dir / name
        if path.is_symlink():
            raise BundleError(f"SBOM names a symlinked artifact: bin/{name}")
        if not path.is_file():
            raise BundleError(f"SBOM names an artifact that is not shipped: bin/{name}")
        if sha256(path) != str(artifacts[name]).lower():
            raise BundleError(f"artifact digest mismatch: bin/{name}")

    unlisted = [n for n in shipped_binaries(root) if n not in artifacts]
    if unlisted:
        raise BundleError("binaries not named in the SBOM: " + ", ".join(unlisted))

    if family:
        named = {n[:-4] if n.endswith(".exe") else n for n in artifacts}
        unexpected = sorted(named - FAMILIES[family])
        missing = sorted(FAMILIES[family] - named)
        if unexpected:
            raise BundleError(f"SBOM names binaries a {family} bundle does not ship: "
                              + ", ".join(unexpected))
        if missing:
            raise BundleError(f"SBOM omits binaries a {family} bundle ships: " + ", ".join(missing))

    # BUILD-INFO's own per-binary rows must agree with the bytes and the SBOM.
    for key, value in sorted(info.items()):
        if not key.endswith("_sha256") or key == "sbom_sha256":
            continue
        stem = key[: -len("_sha256")].replace("_", "-")
        for candidate in (stem, stem + ".exe"):
            if candidate in artifacts:
                if str(artifacts[candidate]).lower() != value.lower():
                    raise BundleError(f"BUILD-INFO.txt {key} disagrees with the SBOM for {candidate}")
                break
    return "ok"


USAGE = ("usage: check_bundle.py ROOT ARCHIVE_NAME "
         "[--top EXTRACT_DIR] [--expect-sbom-sha256 HEX64]")


def take_option(args, name):
    """Remove `name VALUE` from args and return VALUE, or None if absent."""
    if name not in args:
        return None
    i = args.index(name)
    if i + 1 >= len(args):
        raise SystemExit(f"{name} needs a value")
    value = args[i + 1]
    del args[i:i + 2]
    return value


def main(argv):
    args = list(argv[1:])
    try:
        expect = (take_option(args, "--expect-sbom-sha256") or "").strip().lower()
        top = take_option(args, "--top")
    except SystemExit as exc:
        print(f"{exc}\n{USAGE}", file=sys.stderr)
        return 2
    if len(args) != 2:
        print(USAGE, file=sys.stderr)
        return 2
    root = pathlib.Path(args[0])
    archive = args[1]
    try:
        info = parse_build_info(root / "BUILD-INFO.txt")
        check_no_links(root)
        check_manifest(root, pathlib.Path(top) if top else None)
        check_version(root, info, archive)
        state = check_sbom(root, info, archive, expect)
    except BundleError as exc:
        print(exc, file=sys.stderr)
        return 1
    print(f"sbom={state}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
