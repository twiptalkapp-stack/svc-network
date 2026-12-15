#!/usr/bin/env python3
"""Tests for scripts/check_bundle.py, the shared bundle self-description check."""
import hashlib
import json
import pathlib
import subprocess
import sys
import tempfile
import unittest

CHECK = pathlib.Path(__file__).with_name("check_bundle.py")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def write_bundle(root, product, binaries, version="0.1.0", sbom=True,
                 extra_info=(), version_file=True, encoding="utf-8", newline="\n",
                 sbom_artifacts=None):
    root.mkdir(parents=True, exist_ok=True)
    (root / "bin").mkdir()
    rows = []
    artifacts = {}
    for name in binaries:
        data = b"#!/bin/sh\necho " + name.encode() + b"\n"
        (root / "bin" / name).write_bytes(data)
        artifacts[name] = digest(data)
        rows.append(f"{name.replace('-', '_').replace('.exe', '')}_sha256: {artifacts[name]}")
    if sbom:
        doc = {"schema": "svc-sbom-v1",
               "artifacts": sbom_artifacts if sbom_artifacts is not None else artifacts}
        (root / "sbom.json").write_text(
            json.dumps(doc, sort_keys=True, indent=2) + "\n", encoding="utf-8")
        rows.append(f"sbom_sha256: {digest((root / 'sbom.json').read_bytes())}")
    if version_file:
        (root / "VERSION").write_text(version + "\n", encoding="utf-8")
    info = [f"package: {product}", f"version: {version}"] + rows + list(extra_info)
    (root / "BUILD-INFO.txt").write_bytes(
        (newline.join(info) + newline).encode(encoding))
    lines = []
    for path in sorted(root.rglob("*")):
        if path.is_file() and path.name != "MANIFEST.sha256":
            rel = path.relative_to(root).as_posix()
            lines.append(f"{digest(path.read_bytes())}  {rel}")
    (root / "MANIFEST.sha256").write_text("\n".join(lines) + "\n", encoding="utf-8")
    return root


def run(root, archive, *args):
    return subprocess.run([sys.executable, str(CHECK), str(root), archive, *args],
                          capture_output=True, text=True)


class BundleTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name) / "pkg"
        self.addCleanup(self.tmp.cleanup)

    def test_laptop_bundle_binds_its_binaries(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"])
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz")
        self.assertEqual(out.returncode, 0, out.stderr)
        self.assertEqual(out.stdout.strip(), "sbom=ok")

    def test_validator_bundle_written_the_way_powershell_writes_it(self):
        # Set-Content -Encoding utf8 emits a BOM and CRLF; both must be accepted.
        write_bundle(self.root, "svc-validator", ["svc-validator.exe"],
                     encoding="utf-8-sig", newline="\r\n")
        out = run(self.root, "svc-validator-0.1.0-windows-x64.zip")
        self.assertEqual(out.returncode, 0, out.stderr)
        self.assertEqual(out.stdout.strip(), "sbom=ok")

    def test_validator_bundle_may_not_ship_another_binary(self):
        write_bundle(self.root, "svc-validator", ["svc-validator.exe"])
        helper = self.root / "bin" / "svc-helper.exe"
        helper.write_bytes(b"MZ")
        sbom = json.loads((self.root / "sbom.json").read_text())
        sbom["artifacts"]["svc-helper.exe"] = digest(b"MZ")
        (self.root / "sbom.json").write_text(json.dumps(sbom, sort_keys=True, indent=2) + "\n")
        write_manifest(self.root, sbom_digest=digest((self.root / "sbom.json").read_bytes()))
        out = run(self.root, "svc-validator-0.1.0-windows-x64.zip")
        self.assertEqual(out.returncode, 1)
        self.assertIn("does not ship: svc-helper", out.stderr)

    def test_a_bundle_without_an_sbom_is_not_declared_rather_than_ok(self):
        write_bundle(self.root, "svc-devnet", ["cometbft", "svc-node"],
                     sbom=False, version_file=False)
        out = run(self.root, "svc-devnet-0.1.0-linux-x64.tar.gz")
        self.assertEqual(out.returncode, 0, out.stderr)
        self.assertEqual(out.stdout.strip(), "sbom=not-declared")

    def test_a_laptop_bundle_must_declare_an_sbom(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"], sbom=False)
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz")
        self.assertEqual(out.returncode, 1)
        self.assertIn("does not declare sbom_sha256", out.stderr)

    def test_relabelled_product_still_needs_an_sbom(self):
        write_bundle(self.root, "other-product",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"], sbom=False)
        out = run(self.root, "svc-thing-0.1.0-linux-amd64.tar.gz")
        self.assertEqual(out.returncode, 1)
        self.assertIn("does not declare sbom_sha256", out.stderr)

    def test_repeated_key_is_refused(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"])
        with (self.root / "BUILD-INFO.txt").open("a") as handle:
            handle.write("version: 0.2.0\n")
        write_manifest(self.root)
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz")
        self.assertEqual(out.returncode, 1)
        self.assertIn("repeats the key version", out.stderr)

    def test_a_colon_in_a_value_does_not_split_the_key(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"],
                     extra_info=["build_epoch_utc=2026-12-15T00:00:00Z"])
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz")
        self.assertEqual(out.returncode, 0, out.stderr)

    def test_a_swapped_binary_is_refused_even_with_a_fresh_manifest(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"])
        (self.root / "bin" / "svc-wallet").write_bytes(b"#!/bin/sh\necho swapped\n")
        write_manifest(self.root)
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz")
        self.assertEqual(out.returncode, 1)
        self.assertIn("artifact digest mismatch: bin/svc-wallet", out.stderr)

    def test_a_file_beside_the_package_root_is_refused(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"])
        top = self.root.parent
        (top / "stray.txt").write_text("stray\n")
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz", "--top", str(top))
        self.assertEqual(out.returncode, 1)
        self.assertIn("outside the package root: stray.txt", out.stderr)

    def test_expected_sbom_digest_is_enforced(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"])
        actual = digest((self.root / "sbom.json").read_bytes())
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz",
                  "--expect-sbom-sha256", actual)
        self.assertEqual(out.returncode, 0, out.stderr)
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz",
                  "--expect-sbom-sha256", "0" * 64)
        self.assertEqual(out.returncode, 1)
        self.assertIn("!= expected", out.stderr)

    def test_manifest_entries_written_as_dot_slash_still_match(self):
        write_bundle(self.root, "svc-laptop",
                     ["cometbft", "svc-launcher", "svc-node", "svc-wallet"])
        manifest = self.root / "MANIFEST.sha256"
        lines = [line.replace("  ", "  ./") for line in manifest.read_text().splitlines()]
        manifest.write_text("\n".join(lines) + "\n")
        out = run(self.root, "svc-laptop-0.1.0-linux-amd64.tar.gz")
        self.assertEqual(out.returncode, 0, out.stderr)


def write_manifest(root, sbom_digest=None):
    """Rewrite MANIFEST.sha256 and, when given, the sbom_sha256 row that names it."""
    info = (root / "BUILD-INFO.txt").read_text(encoding="utf-8-sig").splitlines()
    if sbom_digest:
        info = [line if not line.startswith("sbom_sha256") else f"sbom_sha256: {sbom_digest}"
                for line in info]
        (root / "BUILD-INFO.txt").write_text("\n".join(info) + "\n", encoding="utf-8")
    lines = []
    for path in sorted(root.rglob("*")):
        if path.is_file() and path.name != "MANIFEST.sha256":
            rel = path.relative_to(root).as_posix()
            lines.append(f"{digest(path.read_bytes())}  {rel}")
    (root / "MANIFEST.sha256").write_text("\n".join(lines) + "\n", encoding="utf-8")


if __name__ == "__main__":
    unittest.main()
