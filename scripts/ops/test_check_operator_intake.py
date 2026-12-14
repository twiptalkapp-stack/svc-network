import copy
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from check_operator_intake import check_records  # noqa: E402

CHECKER = HERE / "check_operator_intake.py"
EXAMPLE = HERE.parents[1] / "config" / "operator-intake.example.json"


def record(**overrides):
    base = json.loads(EXAMPLE.read_text())
    base["example"] = False
    base["operator_id"] = "operator-1"
    base["host"]["asset_tag"] = "SERIAL-1"
    base["host"]["machine_id"] = "machine-1"
    base["access"]["ssh_account_owner"] = "operator-1"
    base["drills"]["available_windows"] = ["2026-01-10", "2026-01-11"]
    for path, value in overrides.items():
        target = base
        parts = path.split(".")
        for part in parts[:-1]:
            target = target[part]
        target[parts[-1]] = value
    return base


class IntakeTests(unittest.TestCase):
    def test_complete_record_passes(self):
        errors, warnings = check_records([("r1", record())])
        self.assertEqual(errors, [])
        self.assertEqual(warnings, [])

    def test_example_record_is_refused(self):
        errors, _ = check_records([("r1", record(example=True))])
        self.assertTrue(any("marked example" in e for e in errors), errors)

    def test_missing_field_is_reported(self):
        broken = record()
        del broken["host"]["machine_id"]
        errors, _ = check_records([("r1", broken)])
        self.assertTrue(any("host.machine_id: missing" in e for e in errors), errors)

    def test_unknown_field_is_reported(self):
        broken = record()
        broken["host"]["serial_number"] = "x"
        errors, _ = check_records([("r1", broken)])
        self.assertTrue(any("unexpected field 'serial_number'" in e for e in errors), errors)

    def test_placeholder_value_is_reported(self):
        errors, _ = check_records([("r1", record(**{"host.asset_tag": "REQUIRED_asset_tag"}))])
        self.assertTrue(any("placeholder value" in e for e in errors), errors)

    def test_false_acknowledgement_is_reported(self):
        errors, _ = check_records([("r1", record(**{"attestation.no_reward_promised": False}))])
        self.assertTrue(any("attestation.no_reward_promised" in e for e in errors), errors)

    def test_missing_watermark_is_reported(self):
        errors, _ = check_records([("r1", record(**{"keys.watermark": False}))])
        self.assertTrue(any("keys.watermark" in e for e in errors), errors)

    def test_unsupported_architecture_is_reported(self):
        errors, _ = check_records([("r1", record(**{"host.arch": "arm64"}))])
        self.assertTrue(any("host.arch" in e for e in errors), errors)

    def test_unknown_custody_model_is_reported(self):
        errors, _ = check_records([("r1", record(**{"keys.custody_model": "text-file"}))])
        self.assertTrue(any("keys.custody_model" in e for e in errors), errors)

    def test_no_drill_window_is_reported(self):
        errors, _ = check_records([("r1", record(**{"drills.available_windows": []}))])
        self.assertTrue(any("no drill windows" in e for e in errors), errors)

    def test_duplicate_operator_is_reported(self):
        errors, _ = check_records([("r1", record()), ("r2", record())])
        self.assertTrue(any("operators are not independent" in e for e in errors), errors)

    def test_duplicate_machine_id_is_reported(self):
        second = record(**{"operator_id": "operator-2",
                           "host.asset_tag": "SERIAL-2",
                           "access.ssh_account_owner": "operator-2"})
        errors, _ = check_records([("r1", record()), ("r2", second)])
        self.assertTrue(any("host.machine_id" in e and "not independent" in e for e in errors), errors)

    def test_shared_provider_region_is_a_warning(self):
        second = record(**{"operator_id": "operator-2",
                           "host.asset_tag": "SERIAL-2",
                           "host.machine_id": "machine-2",
                           "access.ssh_account_owner": "operator-2"})
        errors, warnings = check_records([("r1", record()), ("r2", second)])
        self.assertEqual(errors, [])
        self.assertTrue(any("shares provider/region" in w for w in warnings), warnings)

    def test_key_material_value_is_rejected(self):
        errors, _ = check_records([("r1", record(**{"host.asset_tag": "-----BEGIN PRIVATE KEY-----"}))])
        self.assertTrue(any("key material" in e for e in errors), errors)

    def test_secret_field_name_is_rejected(self):
        broken = record()
        broken["keys"]["mnemonic"] = "x"
        errors, _ = check_records([("r1", broken)])
        self.assertTrue(any("secret material" in e for e in errors), errors)

    def test_email_address_is_rejected(self):
        errors, _ = check_records([("r1", record(operator_id="alice@example.com"))])
        self.assertTrue(any("pseudonymous" in e for e in errors), errors)

    def test_ipv4_address_is_rejected(self):
        errors, _ = check_records([("r1", record(**{"host.provider": "203.0.113.7"}))])
        self.assertTrue(any("pseudonymous" in e for e in errors), errors)

    def test_ipv6_addresses_are_rejected(self):
        for value in ("fe80::1", "2001:0db8:0000:0000:0000:0000:0000:0001", "::1"):
            errors, _ = check_records([("r1", record(**{"host.machine_id": value}))])
            self.assertTrue(any("pseudonymous" in e for e in errors), (value, errors))

    def test_phone_number_is_rejected(self):
        for value in ("+44 20 7946 0958", "(020) 7946 0958", "020 7946 0958"):
            errors, _ = check_records([("r1", record(organisation_ref=value))])
            self.assertTrue(any("pseudonymous" in e for e in errors), (value, errors))

    def test_identifiers_that_resemble_phone_numbers_are_accepted(self):
        errors, _ = check_records([("r1", record(
            **{"host.asset_tag": "1234567890", "organisation_ref": "org-2026-01-10"}))])
        self.assertEqual(errors, [])

    def test_personal_data_inside_drill_windows_is_rejected(self):
        errors, _ = check_records([("r1", record(
            **{"drills.available_windows": ["2026-01-10", "alice@example.com"]}))])
        self.assertTrue(any("available_windows[1]" in e for e in errors), errors)

    def test_plain_dates_in_drill_windows_are_accepted(self):
        errors, _ = check_records([("r1", record(
            **{"drills.available_windows": ["2026-01-10", "2026-01-11"]}))])
        self.assertEqual(errors, [])

    def test_version_numbers_and_clock_times_are_not_personal_data(self):
        errors, _ = check_records([("r1", record(**{
            "host.os": "Windows 11 10.0.22631",
            "drills.available_windows": ["2026-12-15T09:00-13:00Z", "2026-12-16 10:00:00"],
        }))])
        self.assertEqual(errors, [])

    def test_host_below_documented_minimums_is_rejected(self):
        for path, value in (("host.cpu_cores", 1), ("host.mem_gb", 1), ("host.disk_free_gb", 9)):
            errors, _ = check_records([("r1", record(**{path: value}))])
            self.assertTrue(any("below the documented minimum" in e for e in errors), (path, errors))

    def test_host_at_documented_minimums_is_accepted(self):
        errors, _ = check_records([("r1", record(**{
            "host.cpu_cores": 2, "host.mem_gb": 2, "host.disk_free_gb": 10}))])
        self.assertEqual(errors, [])

    def test_single_drill_window_is_rejected(self):
        errors, _ = check_records([("r1", record(**{"drills.available_windows": ["2026-01-10"]}))])
        self.assertTrue(any("at least 2 windows" in e for e in errors), errors)

    def test_duplicate_drill_windows_are_rejected(self):
        errors, _ = check_records([("r1", record(**{
            "drills.available_windows": ["2026-01-10", "2026-01-10"]}))])
        self.assertTrue(any("duplicate windows" in e for e in errors), errors)

    def test_cli_exit_codes(self):
        with tempfile.TemporaryDirectory() as tmp:
            good = Path(tmp) / "good.json"
            good.write_text(json.dumps(record()))
            bad = Path(tmp) / "bad.json"
            bad.write_text(json.dumps(record(**{"host.mem_gb": 0})))
            example = Path(tmp) / "example.json"
            example.write_text(json.dumps(record(example=True)))

            ok = subprocess.run([sys.executable, str(CHECKER), str(good)],
                                capture_output=True, text=True, timeout=60)
            self.assertEqual(ok.returncode, 0, ok.stdout + ok.stderr)
            self.assertIn('"ok": true', ok.stdout)

            fail = subprocess.run([sys.executable, str(CHECKER), str(bad)],
                                  capture_output=True, text=True, timeout=60)
            self.assertEqual(fail.returncode, 1, fail.stdout + fail.stderr)

            refused = subprocess.run([sys.executable, str(CHECKER), str(example)],
                                     capture_output=True, text=True, timeout=60)
            self.assertEqual(refused.returncode, 1, refused.stdout + refused.stderr)
            allowed = subprocess.run([sys.executable, str(CHECKER), "--allow-example", str(example)],
                                     capture_output=True, text=True, timeout=60)
            self.assertEqual(allowed.returncode, 0, allowed.stdout + allowed.stderr)

            broken = Path(tmp) / "broken.json"
            broken.write_text("{not json")
            usage = subprocess.run([sys.executable, str(CHECKER), str(broken)],
                                   capture_output=True, text=True, timeout=60)
            self.assertEqual(usage.returncode, 1, usage.stdout + usage.stderr)
            self.assertIn("invalid JSON", usage.stdout)


if __name__ == "__main__":
    unittest.main(verbosity=2)
