import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent / "mainnet"))

import quorum_cost  # noqa: E402

ROOT = Path(__file__).resolve().parent.parent


class QuorumCost(unittest.TestCase):
    def test_four_equal_validators_need_two_for_two_thirds(self) -> None:
        result = quorum_cost.quorum_costs([1, 1, 1, 1])
        self.assertEqual(result["total_power"], 4)
        self.assertEqual(result["stake_for_one_third_plus_one"], 2)
        self.assertEqual(result["stake_for_two_thirds_plus_one"], 3)
        self.assertEqual(result["validators_for_one_third"], 2)
        self.assertEqual(result["validators_for_two_thirds"], 3)
        self.assertFalse(result["one_third_is_largest"])
        self.assertFalse(result["two_thirds_is_largest"])

    def test_one_dominant_validator_reaches_both_thresholds(self) -> None:
        result = quorum_cost.quorum_costs([70, 10, 10, 10])
        self.assertTrue(result["one_third_is_largest"])
        self.assertTrue(result["two_thirds_is_largest"])
        self.assertEqual(result["validators_for_two_thirds"], 1)

    def test_min_self_bond_turns_stake_into_slot_count(self) -> None:
        result = quorum_cost.quorum_costs([100, 100, 100, 100], min_self_bond=50)
        self.assertEqual(result["stake_for_two_thirds_plus_one"], 267)
        self.assertEqual(result["min_bond_validators_for_two_thirds"], 6)

    def test_thresholds_are_strict(self) -> None:
        # Exactly 1/3 is not enough to halt, so the cost is one unit more.
        result = quorum_cost.quorum_costs([1, 1, 1])
        self.assertEqual(result["stake_for_one_third_plus_one"], 2)
        self.assertEqual(result["stake_for_two_thirds_plus_one"], 3)

    def test_genesis_power_is_read(self) -> None:
        genesis = {"validators": [{"name": "a", "power": 10}, {"name": "b", "power": 10}]}
        self.assertEqual(quorum_cost.validator_stakes(genesis), [10, 10])

    def test_genesis_without_power_is_refused(self) -> None:
        with self.assertRaises(quorum_cost.CostError):
            quorum_cost.validator_stakes({"validators": [{"name": "a"}]})

    def test_cli_reads_a_genesis_file(self) -> None:
        with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as handle:
            json.dump({"validators": [{"power": 25}, {"power": 25}, {"power": 25},
                                      {"power": 25}]}, handle)
            path = handle.name
        proc = subprocess.run([sys.executable, str(ROOT / "scripts/mainnet/quorum_cost.py"),
                               "--genesis", path, "--json"],
                              capture_output=True, text=True)
        Path(path).unlink()
        self.assertEqual(proc.returncode, 0, proc.stderr)
        result = json.loads(proc.stdout)
        self.assertEqual(result["stake_for_two_thirds_plus_one"], 67)

    def test_cli_without_input_fails(self) -> None:
        proc = subprocess.run([sys.executable, str(ROOT / "scripts/mainnet/quorum_cost.py")],
                              capture_output=True, text=True)
        self.assertNotEqual(proc.returncode, 0)


if __name__ == "__main__":
    unittest.main()
