#!/usr/bin/env python3
"""Tests for the founder authorization template guard.

Each test mutates a copy of docs/templates and requires the checker to fail, so
an approval or a key cannot slip into a file that is not a decision record.
"""
from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "mainnet" / "check_authorization_pack.py"


class AuthorizationPackTests(unittest.TestCase):
    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.tmp)
        shutil.copytree(ROOT / "docs" / "templates", self.tmp / "docs" / "templates")
        shutil.copy(ROOT / "docs" / "MAINNET-FOUNDER-AUTHORIZATION-PACK.md",
                    self.tmp / "docs" / "MAINNET-FOUNDER-AUTHORIZATION-PACK.md")

    def run_check(self):
        env = dict(os.environ, SVC_AUTH_PACK_ROOT=str(self.tmp))
        return subprocess.run([sys.executable, str(CHECKER)], capture_output=True,
                              text=True, env=env)

    def mutate_json(self, name, fn):
        path = self.tmp / "docs" / "templates" / name
        data = json.loads(path.read_text())
        fn(data)
        path.write_text(json.dumps(data, indent=2))

    def test_repository_templates_pass(self):
        result = subprocess.run([sys.executable, str(CHECKER)], capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("PASSED", result.stdout)

    def test_address_in_template_fails(self):
        self.mutate_json("allocation-wallet-register.json",
                         lambda d: d["wallets"][0].update(address="svc" + "a" * 40))
        result = self.run_check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("has a value", result.stderr)

    def test_digest_in_template_fails(self):
        self.mutate_json("release-signer-register.json",
                         lambda d: d["policy_decision"].update(decision_id="0" * 64))
        result = self.run_check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("has a value", result.stderr)

    def test_numeric_value_in_template_fails(self):
        self.mutate_json("validator-operator-register.json",
                         lambda d: d["active_set"].update(approved_size=7))
        result = self.run_check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("has a value", result.stderr)

    def test_missing_blocker_in_pack_fails(self):
        pack = self.tmp / "docs" / "MAINNET-FOUNDER-AUTHORIZATION-PACK.md"
        pack.write_text(pack.read_text().replace("O2", "O9"))
        result = self.run_check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("does not mention blocker O2", result.stderr)

    def test_markdown_template_without_placeholder_fails(self):
        path = self.tmp / "docs" / "templates" / "final-go-authorization.md"
        path.write_text(path.read_text().replace("REQUIRED_", "APPROVED_"))
        result = self.run_check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("no REQUIRED_ placeholder", result.stderr)

    def test_pem_block_in_template_fails(self):
        path = self.tmp / "docs" / "templates" / "production-manifest-review-checklist.md"
        path.write_text(path.read_text() + "\n-----BEGIN PRIVATE KEY-----\n")
        result = self.run_check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("PEM block", result.stderr)


if __name__ == "__main__":
    unittest.main()
