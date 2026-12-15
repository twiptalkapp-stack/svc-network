#!/usr/bin/env python3
"""Self-test for the repository safety gate.

`scripts/check-repo-safety.sh` is the check that keeps secrets, key material,
build outputs and enabled mainnet defaults out of the tree. Every rule is a
regular expression or a `grep` that can stop matching without anything noticing:
a typo in a pattern, an inverted `judge`, or a file that moved would leave the
gate green forever.

Each test copies the repository, introduces one violation the gate claims to
catch, and requires the gate to fail and to name that rule. A rule that stops
firing fails this suite instead of passing silently.
"""

from __future__ import annotations

import subprocess
import tempfile
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
SCRIPT = "scripts/check-repo-safety.sh"


class SafetyGateTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory()
        cls.clone = Path(cls._tmp.name) / "clone"
        subprocess.run(["git", "clone", "-q", "--no-hardlinks", str(REPO), str(cls.clone)],
                       check=True, capture_output=True)
        listed = subprocess.run(["git", "-C", str(REPO), "ls-files", "-z"],
                                check=True, capture_output=True).stdout.decode()
        cls.tracked = [name for name in listed.split("\0") if name]

    @classmethod
    def sync(cls) -> None:
        """Reset the clone to the tree under test, uncommitted edits included."""
        subprocess.run(["git", "-C", str(cls.clone), "reset", "-q", "--hard", "HEAD"], check=True)
        subprocess.run(["git", "-C", str(cls.clone), "clean", "-qfd"], check=True)
        for name in cls.tracked:
            source, target = REPO / name, cls.clone / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(source.read_bytes())
        subprocess.run(["git", "-C", str(cls.clone), "add", "-A"], check=True)

    @classmethod
    def tearDownClass(cls) -> None:
        cls._tmp.cleanup()

    def setUp(self) -> None:
        self.sync()

    def run_gate(self) -> subprocess.CompletedProcess:
        return subprocess.run(["bash", SCRIPT], cwd=self.clone, capture_output=True,
                              text=True, timeout=300)

    def assert_gate_fails(self, rule: str) -> None:
        result = self.run_gate()
        self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
        self.assertIn(rule, result.stderr, result.stdout + result.stderr)
        self.assertIn("REPO SAFETY CHECK FAILED", result.stderr)

    def stage(self, relative: str, content: str) -> None:
        path = self.clone / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content)
        subprocess.run(["git", "-C", str(self.clone), "add", "-f", relative], check=True)

    def test_the_unmodified_clone_passes(self):
        result = self.run_gate()
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("REPO SAFETY CHECK PASSED", result.stdout)

    def test_a_tracked_private_key_file_fails(self):
        self.stage("ops/id_rsa", "not a real key\n")
        self.assert_gate_fails("secret-bearing file names")

    def test_tracked_key_material_fails(self):
        # Assembled at runtime: the gate scans test files too, and this one must
        # stay clean so the suite can prove the clean tree passes.
        self.stage("docs/leak.md", "-----BEGIN RSA " + "PRIVATE KEY-----\n")
        self.assert_gate_fails("secret-like content")

    def test_a_github_token_fails(self):
        self.stage("docs/leak.md", "token ghp_" + "a" * 36 + "\n")
        self.assert_gate_fails("secret-like content")

    def test_an_enabled_mainnet_default_fails(self):
        path = self.clone / "config/mainnet.toml"
        path.write_text(path.read_text().replace("allow_mainnet = false", "allow_mainnet = true"))
        self.assert_gate_fails("must default allow_mainnet = false")

    def test_a_removed_placeholder_fails(self):
        path = self.clone / "config/testnet.toml"
        path.write_text(path.read_text().replace("REQUIRED_", "svc-fabricated-"))
        self.assert_gate_fails("lost its REQUIRED placeholders")

    def test_a_production_shaped_address_in_config_fails(self):
        path = self.clone / "config/devnet.toml"
        path.write_text(path.read_text() + '\n# svc' + "0" * 40 + "\n")
        self.assert_gate_fails("no production-shaped svc address")

    def test_a_test_class_after_the_main_block_fails(self):
        self.stage("scripts/test_late_class.py", "import unittest\n\nif __name__ == '__main__':\n"
                                                 "    unittest.main()\n\n\nclass Late(unittest.TestCase):\n"
                                                 "    pass\n")
        self.assert_gate_fails("__main__ block precedes class")


if __name__ == "__main__":
    unittest.main()
