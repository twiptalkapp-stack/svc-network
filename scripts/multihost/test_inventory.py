#!/usr/bin/env python3
"""Offline inventory validation tests. No SSH or host access."""
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCRIPT = HERE / "svc_multihost.py"
EXAMPLE = HERE / "inventory.example.json"


def validate(doc, *extra):
    with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as f:
        json.dump(doc, f)
        path = f.name
    try:
        return subprocess.run(
            [sys.executable, str(SCRIPT), "--inventory", path, "--validate-inventory", *extra],
            capture_output=True, text=True, timeout=30,
        )
    finally:
        Path(path).unlink(missing_ok=True)


class InventoryTests(unittest.TestCase):
    def setUp(self):
        self.base = json.loads(EXAMPLE.read_text())

    def test_example_valid(self):
        proc = validate(self.base)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertIn('"ok": true', proc.stdout)

    def test_public_chain_id_rejected(self):
        self.base["network"]["chain_id"] = "svc-mainnet-1"
        self.assertNotEqual(validate(self.base).returncode, 0)

    def test_duplicate_ssh_rejected(self):
        self.base["hosts"][1]["ssh"] = self.base["hosts"][0]["ssh"]
        self.assertNotEqual(validate(self.base).returncode, 0)

    def test_shared_ssh_allowed_only_with_flag(self):
        for host in self.base["hosts"]:
            host["ssh"] = "operator@127.0.0.1"
        self.assertNotEqual(validate(self.base).returncode, 0)
        self.assertEqual(validate(self.base, "--allow-shared-ssh-target").returncode, 0)

    def test_secret_field_rejected(self):
        self.base["hosts"][0]["private_key"] = "nope"
        self.assertNotEqual(validate(self.base).returncode, 0)

    def test_shared_home_path_allowed(self):
        for host in self.base["hosts"]:
            host["home"] = "$HOME/.svc/node"
        self.assertEqual(validate(self.base).returncode, 0)

    def test_p2p_seeds_allowed(self):
        self.base["network"]["p2p_seeds"] = ["10.0.0.11:26656"]
        self.assertEqual(validate(self.base).returncode, 0)

    def test_empty_allocation_rejected(self):
        self.base["allocations"] = {"treasury": ""}
        self.assertNotEqual(validate(self.base).returncode, 0)


if __name__ == "__main__":
    unittest.main()
