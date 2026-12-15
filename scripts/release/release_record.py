#!/usr/bin/env python3
"""Build and check a machine-readable release record.

A package proves what it contains. A release record proves which commit and
which CI run produced it, so a third party can rebuild and compare. The record
is derived from the package, never hand written: `make` reads BUILD-INFO.txt,
SHA256SUMS and the artifact itself, and refuses when any of them disagrees.

usage:
  release_record.py make  --package-dir DIR --commit SHA --workflow-run URL --out FILE
  release_record.py check FILE [--package-dir DIR]
"""

import argparse
import hashlib
import json
import re
import shutil
import sys
import tarfile
import tempfile
import zipfile
from pathlib import Path

SCHEMA = "svc-release-record-v1"
REQUIRED = (
    "schema",
    "version",
    "package",
    "package_sha256",
    "sbom_sha256",
    "commit",
    "workflow_run",
    "cometbft_version",
    "go_version",
    "source_date_epoch",
    "verification",
)
BUILD_INFO_KEYS = (
    "package",
    "version",
    "sbom_sha256",
    "cometbft_version",
    "go_version",
    "source_date_epoch",
)
HEX40 = re.compile(r"^[0-9a-f]{40}$")
HEX64 = re.compile(r"^[0-9a-f]{64}$")
RUN_URL = re.compile(r"^https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/actions/runs/[0-9]+$")
EPOCH = re.compile(r"^\d+$")
OPEN_ENDED = ("tbd", "todo", "unknown", "in progress", "ongoing", "asap", "n/a")


class RecordError(Exception):
    pass


def read_build_info(path):
    fields = {}
    for line in path.read_text().splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        cut = min([i for i in (line.find(":"), line.find("=")) if i >= 0], default=-1)
        if cut < 1:
            raise RecordError(f"BUILD-INFO.txt line is not a key/value pair: {line}")
        fields[line[:cut].strip()] = line[cut + 1:].strip()
    return fields


def read_sums(path):
    entries = {}
    for line in path.read_text().splitlines():
        if not line.strip():
            continue
        parts = line.split(None, 1)
        if len(parts) != 2 or not HEX64.match(parts[0]):
            raise RecordError(f"SHA256SUMS line is not '<sha256>  <name>': {line}")
        entries[parts[1].strip().lstrip("*")] = parts[0]
    return entries


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def extract(artifact, dest):
    """Unpack the published artifact so the record comes from it, not a staging dir."""
    dest = Path(dest)
    if artifact.name.endswith(".tar.gz") or artifact.name.endswith(".tgz"):
        with tarfile.open(artifact) as archive:
            for member in archive.getmembers():
                name = Path(member.name)
                if name.is_absolute() or ".." in name.parts or member.issym() or member.islnk():
                    raise RecordError(f"{artifact.name} contains an unsafe entry: {member.name}")
            archive.extractall(dest)
        return
    if artifact.name.endswith(".zip"):
        with zipfile.ZipFile(artifact) as archive:
            for name in archive.namelist():
                if Path(name).is_absolute() or ".." in Path(name).parts:
                    raise RecordError(f"{artifact.name} contains an unsafe entry: {name}")
            archive.extractall(dest)
        return
    raise RecordError(f"{artifact.name} is neither a .tar.gz nor a .zip")


def metadata_dir(package_dir, artifact):
    """Where BUILD-INFO.txt and sbom.json live: beside the artifact, or inside it."""
    package_dir = Path(package_dir)
    if (package_dir / "BUILD-INFO.txt").is_file():
        return package_dir, None
    work = tempfile.mkdtemp(prefix="svc-record-")
    extract(artifact, work)
    root = Path(work)
    if not (root / "BUILD-INFO.txt").is_file():
        raise RecordError(f"{artifact.name} contains no BUILD-INFO.txt")
    return root, work


def verify_sbom(package_dir, declared):
    """A record that names an SBOM digest must name the SBOM the package ships."""
    sbom = Path(package_dir) / "sbom.json"
    if not sbom.is_file():
        raise RecordError(f"{sbom} is missing, so the recorded SBOM digest names nothing")
    actual = digest(sbom)
    if actual != declared:
        raise RecordError(f"sbom.json sha256 {actual} != BUILD-INFO sbom_sha256 {declared}")


def make(package_dir, commit, workflow_run):
    package_dir = Path(package_dir)
    sums_path = package_dir / "SHA256SUMS"
    if not sums_path.is_file():
        raise RecordError(f"{sums_path} is missing")
    if not HEX40.match(commit):
        raise RecordError(f"--commit is not a 40-character lowercase SHA: {commit}")
    if commit == "0" * 40:
        raise RecordError("--commit is the zero SHA, which names no commit")
    if not RUN_URL.match(workflow_run):
        raise RecordError(f"--workflow-run is not a GitHub Actions run URL: {workflow_run}")

    sums = read_sums(sums_path)
    if len(sums) != 1:
        raise RecordError(f"SHA256SUMS must name exactly one package, found {len(sums)}")
    (name, recorded), = sums.items()
    artifact = package_dir / name
    if not artifact.is_file():
        raise RecordError(f"SHA256SUMS names {name}, which is not in {package_dir}")
    actual = digest(artifact)
    if actual != recorded:
        raise RecordError(f"{name} sha256 {actual} != SHA256SUMS {recorded}")

    info_root, work = metadata_dir(package_dir, artifact)
    try:
        info = read_build_info(info_root / "BUILD-INFO.txt")
        missing = [k for k in BUILD_INFO_KEYS if not info.get(k)]
        if missing:
            raise RecordError("BUILD-INFO.txt is missing " + ", ".join(missing))
        if not EPOCH.match(info["source_date_epoch"]):
            raise RecordError("BUILD-INFO.txt source_date_epoch is not a whole number of seconds")
        if info["version"] not in name:
            raise RecordError(f"package name {name} does not carry version {info['version']}")
        verify_sbom(info_root, info["sbom_sha256"])
    finally:
        if work:
            shutil.rmtree(work, ignore_errors=True)

    return {
        "schema": SCHEMA,
        "version": info["version"],
        "package": name,
        "package_sha256": recorded,
        "sbom_sha256": info["sbom_sha256"],
        "commit": commit,
        "workflow_run": workflow_run,
        "cometbft_version": info["cometbft_version"],
        "go_version": info["go_version"],
        "source_date_epoch": info["source_date_epoch"],
        "verification": [
            f"sha256sum -c SHA256SUMS  # expects {recorded}  {name}",
            f"python3 scripts/check_bundle.py {name}",
            f"git clone https://github.com/{workflow_run.split('/')[3]}/{workflow_run.split('/')[4]} && git checkout {commit}",
            "rebuild with scripts/package-laptop.sh and compare SHA256SUMS",
        ],
    }


def check(record_path, package_dir=None):
    record_path = Path(record_path)
    try:
        record = json.loads(record_path.read_text())
    except json.JSONDecodeError as exc:
        raise RecordError(f"{record_path} is not JSON: {exc}") from exc
    missing = [k for k in REQUIRED if not record.get(k)]
    if missing:
        raise RecordError(f"{record_path}: missing " + ", ".join(missing))
    if record["schema"] != SCHEMA:
        raise RecordError(f"{record_path}: schema {record['schema']} != {SCHEMA}")
    for key in ("package_sha256", "sbom_sha256"):
        if not HEX64.match(record[key]):
            raise RecordError(f"{record_path}: {key} is not a SHA-256")
    if not HEX40.match(record["commit"]) or record["commit"] == "0" * 40:
        raise RecordError(f"{record_path}: commit is not a real 40-character SHA")
    if not RUN_URL.match(record["workflow_run"]):
        raise RecordError(f"{record_path}: workflow_run is not a GitHub Actions run URL")
    if not EPOCH.match(record["source_date_epoch"]):
        raise RecordError(f"{record_path}: source_date_epoch is not a whole number of seconds")
    if record["version"] not in record["package"]:
        raise RecordError(f"{record_path}: package {record['package']} does not carry version {record['version']}")
    if not isinstance(record["verification"], list) or len(record["verification"]) < 3:
        raise RecordError(f"{record_path}: verification must list at least three commands")
    for key, value in record.items():
        if isinstance(value, str) and any(word in value.lower() for word in OPEN_ENDED):
            raise RecordError(f"{record_path}: {key} contains open-ended wording: {value}")

    if package_dir:
        package_dir = Path(package_dir)
        artifact = package_dir / record["package"]
        if not artifact.is_file():
            raise RecordError(f"{artifact} is missing")
        actual = digest(artifact)
        if actual != record["package_sha256"]:
            raise RecordError(f"{record['package']} sha256 {actual} != record {record['package_sha256']}")
        info_root, work = metadata_dir(package_dir, artifact)
        try:
            info = read_build_info(info_root / "BUILD-INFO.txt")
            if info.get("sbom_sha256") != record["sbom_sha256"]:
                raise RecordError(f"BUILD-INFO sbom_sha256 {info.get('sbom_sha256')} != record {record['sbom_sha256']}")
            verify_sbom(info_root, record["sbom_sha256"])
        finally:
            if work:
                shutil.rmtree(work, ignore_errors=True)
    return record


def main(argv):
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    make_p = sub.add_parser("make")
    make_p.add_argument("--package-dir", required=True)
    make_p.add_argument("--commit", required=True)
    make_p.add_argument("--workflow-run", required=True)
    make_p.add_argument("--out", required=True)
    check_p = sub.add_parser("check")
    check_p.add_argument("record")
    check_p.add_argument("--package-dir")
    args = parser.parse_args(argv)
    try:
        if args.command == "make":
            record = make(args.package_dir, args.commit, args.workflow_run)
            out = Path(args.out)
            out.parent.mkdir(parents=True, exist_ok=True)
            out.write_text(json.dumps(record, indent=2, sort_keys=True) + "\n")
            print(f"wrote {out} for {record['package']} at {record['commit']}")
            return 0
        record = check(args.record, args.package_dir)
        print(f"release record ok: {record['package']} at {record['commit']}")
        return 0
    except RecordError as exc:
        print(f"FAIL: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
