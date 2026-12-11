#!/usr/bin/env python3
"""Offline inventory validation tests. No SSH or host access."""
import importlib.util
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCRIPT = HERE / "svc_multihost.py"
EXAMPLE = HERE / "inventory.example.json"


def load_harness():
    spec = importlib.util.spec_from_file_location("svc_multihost", SCRIPT)
    mod = importlib.util.module_from_spec(spec)
    sys.modules["svc_multihost"] = mod
    spec.loader.exec_module(mod)
    return mod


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

    def test_local_transport_allows_shared_ssh(self):
        # The local transport never connects over SSH, so a one-machine
        # rehearsal must not be rejected by the duplicate-SSH guard.
        for host in self.base["hosts"]:
            host["ssh"] = "local"
        self.assertNotEqual(validate(self.base).returncode, 0)
        self.assertEqual(validate(self.base, "--transport", "local").returncode, 0)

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


class KeyPermissionTests(unittest.TestCase):
    """H11 must verify real permissions, not silently skip missing facts."""

    def test_missing_permissions_are_failures(self):
        mod = load_harness()
        problems = mod.key_permission_problems({})
        self.assertEqual(len(problems), 4)
        self.assertTrue(all("not reported" in p for p in problems))

    def test_correct_permissions_pass(self):
        mod = load_harness()
        facts = {
            "home_perm": "700",
            "perm_node_key": "600",
            "perm_validator_key": "600",
            "perm_validator_state": "600",
        }
        self.assertEqual(mod.key_permission_problems(facts), [])

    def test_wrong_permissions_flagged(self):
        mod = load_harness()
        facts = {
            "home_perm": "755",
            "perm_node_key": "644",
            "perm_validator_key": "600",
            "perm_validator_state": "600",
        }
        problems = mod.key_permission_problems(facts)
        self.assertTrue(any("home perm 755" in p for p in problems))
        self.assertTrue(any("node_key perm 644" in p for p in problems))

    def test_perm_probe_targets_key_files(self):
        mod = load_harness()
        script = mod.perm_probe_script("/srv/node")
        self.assertIn("node_key.json", script)
        self.assertIn("priv_validator_key.json", script)
        self.assertIn("priv_validator_state.json", script)


if __name__ == "__main__":
    unittest.main()
