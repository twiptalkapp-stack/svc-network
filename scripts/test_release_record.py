#!/usr/bin/env python3
"""Tests for scripts/release/release_record.py.

Fixtures are real files on disk: a package directory holding an artifact, a
SHA256SUMS line that matches it and a BUILD-INFO.txt that describes it. Each
case mutates one thing and asserts the tool refuses or accepts for the right
reason.
"""

import hashlib
import io
import json
import subprocess
import tarfile
import zipfile
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TOOL = ROOT / "scripts" / "release" / "release_record.py"
COMMIT = "4f72ee7607bc3cae3475ca4f81667561616f671c"
RUN = "https://github.com/twiptalkapp-stack/svc-network/actions/runs/49535285479"


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


class Package:
    def __init__(self, root, version="0.1.0", name=None):
        self.dir = Path(root) / "dist"
        self.dir.mkdir(parents=True, exist_ok=True)
        self.version = version
        self.name = name or f"svc-laptop-{version}-linux-amd64.tar.gz"
        self.artifact = self.dir / self.name
        self.artifact.write_bytes(b"fake package bytes\n")
        self.sbom = self.dir / "sbom.json"
        self.sbom.write_text('{"schema": "svc-sbom-v1", "artifacts": {}}\n')
        self.write_sums()
        self.write_info()

    def write_sums(self):
        (self.dir / "SHA256SUMS").write_text(f"{sha(self.artifact)}  {self.name}\n")

    def write_info(self, **overrides):
        fields = {
            "package": "svc-laptop",
            "version": self.version,
            "target": "linux/amd64",
            "go_version": "go1.23.4",
            "cometbft_version": "v0.38.27",
            "source_date_epoch": "0",
            "sbom_sha256": sha(self.sbom),
            "contains_keys": "false",
        }
        fields.update(overrides)
        lines = [f"{k}: {v}" for k, v in fields.items() if v is not None]
        (self.dir / "BUILD-INFO.txt").write_text("\n".join(lines) + "\n")


class ReleaseRecordTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.pkg = Package(self.root)
        self.out = self.root / "record.json"

    def run_tool(self, *args):
        return subprocess.run(
            [sys.executable, str(TOOL), *map(str, args)],
            capture_output=True, text=True,
        )

    def make(self, **kwargs):
        args = {
            "--package-dir": self.pkg.dir,
            "--commit": COMMIT,
            "--workflow-run": RUN,
            "--out": self.out,
        }
        args.update(kwargs)
        return self.run_tool("make", *[x for pair in args.items() for x in pair])

    def test_make_records_the_commit_and_the_artifact_digest(self):
        result = self.make()
        self.assertEqual(result.returncode, 0, result.stderr)
        record = json.loads(self.out.read_text())
        self.assertEqual(record["schema"], "svc-release-record-v1")
        self.assertEqual(record["commit"], COMMIT)
        self.assertEqual(record["package_sha256"], sha(self.pkg.artifact))
        self.assertEqual(record["sbom_sha256"], sha(self.pkg.sbom))
        self.assertGreaterEqual(len(record["verification"]), 3)
        self.assertIn(COMMIT, " ".join(record["verification"]))

    def test_check_accepts_the_record_it_wrote(self):
        self.assertEqual(self.make().returncode, 0)
        result = self.run_tool("check", self.out, "--package-dir", self.pkg.dir)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_make_refuses_a_digest_that_does_not_match_the_artifact(self):
        self.pkg.artifact.write_bytes(b"swapped after packing\n")
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("!= SHA256SUMS", result.stderr)
        self.assertFalse(self.out.exists())

    def test_make_refuses_a_sums_file_naming_two_packages(self):
        extra = self.pkg.dir / "other.tar.gz"
        extra.write_bytes(b"x")
        with open(self.pkg.dir / "SHA256SUMS", "a") as handle:
            handle.write(f"{sha(extra)}  other.tar.gz\n")
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("exactly one package", result.stderr)

    def test_make_refuses_a_sums_file_naming_a_missing_artifact(self):
        (self.pkg.dir / "SHA256SUMS").write_text(f"{'b' * 64}  gone.tar.gz\n")
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("not in", result.stderr)

    def test_make_refuses_build_info_without_the_sbom_digest(self):
        self.pkg.write_info(sbom_sha256=None)
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("sbom_sha256", result.stderr)

    def test_make_refuses_a_build_info_sbom_digest_that_does_not_match_the_shipped_sbom(self):
        self.pkg.write_info(sbom_sha256="a" * 64)
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("sbom.json sha256", result.stderr)

    def test_make_refuses_a_package_without_an_sbom(self):
        self.pkg.sbom.unlink()
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("names nothing", result.stderr)

    def test_make_refuses_a_short_commit(self):
        result = self.make(**{"--commit": "4f72ee76"})
        self.assertEqual(result.returncode, 1)
        self.assertIn("40-character", result.stderr)

    def test_make_refuses_the_zero_commit(self):
        result = self.make(**{"--commit": "0" * 40})
        self.assertEqual(result.returncode, 1)
        self.assertIn("zero SHA", result.stderr)

    def test_make_refuses_a_run_url_that_is_not_a_run(self):
        result = self.make(**{"--workflow-run": "https://example.com/build/7"})
        self.assertEqual(result.returncode, 1)
        self.assertIn("Actions run URL", result.stderr)

    def test_make_refuses_a_package_name_that_disagrees_with_the_version(self):
        self.pkg = Package(self.root, version="0.1.0", name="svc-laptop-9.9.9-linux-amd64.tar.gz")
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("does not carry version", result.stderr)

    def test_check_refuses_a_missing_field(self):
        self.assertEqual(self.make().returncode, 0)
        record = json.loads(self.out.read_text())
        del record["workflow_run"]
        self.out.write_text(json.dumps(record))
        result = self.run_tool("check", self.out)
        self.assertEqual(result.returncode, 1)
        self.assertIn("missing workflow_run", result.stderr)

    def test_check_refuses_open_ended_wording(self):
        self.assertEqual(self.make().returncode, 0)
        record = json.loads(self.out.read_text())
        record["cometbft_version"] = "TBD"
        self.out.write_text(json.dumps(record))
        result = self.run_tool("check", self.out)
        self.assertEqual(result.returncode, 1)
        self.assertIn("open-ended", result.stderr)

    def test_check_refuses_a_record_whose_package_changed(self):
        self.assertEqual(self.make().returncode, 0)
        self.pkg.artifact.write_bytes(b"changed after the record was written\n")
        result = self.run_tool("check", self.out, "--package-dir", self.pkg.dir)
        self.assertEqual(result.returncode, 1)
        self.assertIn("!= record", result.stderr)

    def test_check_refuses_a_record_whose_build_info_sbom_changed(self):
        self.assertEqual(self.make().returncode, 0)
        self.pkg.sbom.write_text('{"schema": "svc-sbom-v1", "artifacts": {"x": 1}}\n')
        self.pkg.write_info(sbom_sha256=sha(self.pkg.sbom))
        (self.pkg.dir / "SHA256SUMS").write_text(f"{sha(self.pkg.artifact)}  {self.pkg.name}\n")
        result = self.run_tool("check", self.out, "--package-dir", self.pkg.dir)
        self.assertEqual(result.returncode, 1)
        self.assertIn("sbom_sha256", result.stderr)

    def build_archive(self, kind="tar.gz"):
        """A real archive whose metadata lives inside it, as the packager writes it."""
        stage = self.root / "stage"
        (stage / "bin").mkdir(parents=True, exist_ok=True)
        (stage / "bin" / "svc-node").write_bytes(b"binary\n")
        sbom = stage / "sbom.json"
        sbom.write_text('{"schema": "svc-sbom-v1", "artifacts": {"svc-node": "x"}}\n')
        (stage / "BUILD-INFO.txt").write_text(
            "\n".join([
                "package: svc-laptop",
                f"version: {self.pkg.version}",
                "go_version: go1.23.4",
                "cometbft_version: v0.38.27",
                "source_date_epoch: 0",
                f"sbom_sha256: {sha(sbom)}",
            ]) + "\n")
        out = self.pkg.dir / (self.pkg.name if kind == "tar.gz" else self.pkg.name.replace(".tar.gz", ".zip"))
        self.pkg.artifact.unlink()
        if kind == "tar.gz":
            with tarfile.open(out, "w:gz") as archive:
                archive.add(stage, arcname=".")
        else:
            with zipfile.ZipFile(out, "w") as archive:
                for path in sorted(stage.rglob("*")):
                    if path.is_file():
                        archive.write(path, path.relative_to(stage).as_posix())
        self.pkg.name = out.name
        self.pkg.artifact = out
        self.pkg.write_sums()
        (self.pkg.dir / "BUILD-INFO.txt").unlink(missing_ok=True)
        (self.pkg.dir / "sbom.json").unlink(missing_ok=True)
        return out

    def test_make_reads_metadata_from_a_tar_gz_artifact(self):
        self.build_archive("tar.gz")
        result = self.make()
        self.assertEqual(result.returncode, 0, result.stderr)
        record = json.loads(self.out.read_text())
        self.assertEqual(record["package"], self.pkg.name)

    def test_make_reads_metadata_from_a_zip_artifact(self):
        self.build_archive("zip")
        result = self.make()
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_check_re_reads_metadata_from_the_artifact(self):
        self.build_archive("tar.gz")
        self.assertEqual(self.make().returncode, 0)
        result = self.run_tool("check", self.out, "--package-dir", self.pkg.dir)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_make_refuses_an_archive_without_build_info(self):
        self.pkg.artifact.unlink()
        with tarfile.open(self.pkg.dir / self.pkg.name, "w:gz") as archive:
            data = b"nothing useful\n"
            info = tarfile.TarInfo("README.txt")
            info.size = len(data)
            archive.addfile(info, io.BytesIO(data))
        self.pkg.artifact = self.pkg.dir / self.pkg.name
        self.pkg.write_sums()
        (self.pkg.dir / "BUILD-INFO.txt").unlink()
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("contains no BUILD-INFO.txt", result.stderr)

    def test_make_refuses_an_archive_with_an_escaping_path(self):
        self.pkg.artifact.unlink()
        with tarfile.open(self.pkg.dir / self.pkg.name, "w:gz") as archive:
            data = b"x"
            info = tarfile.TarInfo("../escape.txt")
            info.size = len(data)
            archive.addfile(info, io.BytesIO(data))
        self.pkg.artifact = self.pkg.dir / self.pkg.name
        self.pkg.write_sums()
        (self.pkg.dir / "BUILD-INFO.txt").unlink()
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("unsafe entry", result.stderr)

    def test_make_refuses_a_non_numeric_source_date_epoch(self):
        self.pkg.write_info(source_date_epoch="yesterday")
        result = self.make()
        self.assertEqual(result.returncode, 1)
        self.assertIn("source_date_epoch", result.stderr)

    def test_check_refuses_an_unknown_schema(self):
        self.assertEqual(self.make().returncode, 0)
        record = json.loads(self.out.read_text())
        record["schema"] = "svc-release-record-v2"
        self.out.write_text(json.dumps(record))
        result = self.run_tool("check", self.out)
        self.assertEqual(result.returncode, 1)
        self.assertIn("schema", result.stderr)


if __name__ == "__main__":
    unittest.main(verbosity=2)
