"""The 2026-12-16 F1, F2 and treasury policies must read the same everywhere.

Five founder decisions were approved that day:

1. the production genesis timestamp is UTC and set once at freeze;
2. four separately verified allocation destinations;
3. treasury custody is a mandatory 2-of-3 multisig with three distinct
   custodians;
4. the initial four validators are four independent operators;
5. there is no geographic distribution quota, and geography is not a gate.

These are approvals, not closures: every gate they touch stays open until the
addresses, custodians, operators and evidence exist. This test only checks that
the documents agree.
"""

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

DOCS = [
    "docs/MAINNET-BLOCKER-REGISTER.md",
    "docs/LAUNCH-BLOCKER-MATRIX.md",
    "docs/LAUNCH-BLOCKER-LEDGER.md",
    "docs/GATE-ACTION-PACKS.md",
    "docs/DECISION-REGISTER.md",
]

REQUIRED = {
    "genesis time set once": ["set once"],
    "four destinations": ["four", "destinations"],
    "separately verified": ["separately verified"],
    "2-of-3 treasury": ["2-of-3"],
    "three distinct custodians": ["distinct custodians"],
    "no administrator bypass": ["bypass"],
    "four independent operators": ["four independent operators"],
    "no geographic quota": ["no geographic quota"],
    "permissionless admission": ["permissionless admission"],
    "uniform bond": ["uniform bond"],
    "rewards from participation only": ["no additional minting"],
    "deterministic penalties": ["proportionate"],
    "uniform unbonding": ["uniform unbonding"],
    "permissionless delegation": ["permissionless delegation"],
    "delegator exit rights": ["undelegate at any time"],
    "commission disclosure": ["commission", "before delegation"],
    "no validator cap": ["no permanent maximum"],
}

FORBIDDEN = [
    "admission by founder approval",
    "additional minting is permitted",
    "geographic distribution is required",
    "minimum number of countries is",
    "at least two countries",
    "geographic diversity is required",
]


class PolicyConsistency(unittest.TestCase):
    def test_every_document_records_all_five_decisions(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text().lower()
            for label, phrases in REQUIRED.items():
                for phrase in phrases:
                    self.assertIn(phrase, text, f"{name} does not record {label!r} ({phrase!r})")

    def test_no_document_imposes_a_geographic_quota(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text().lower()
            for phrase in FORBIDDEN:
                self.assertNotIn(phrase, text, f"{name} imposes a geographic quota: {phrase}")

    def test_the_five_decision_records_exist(self) -> None:
        names = [
            "2026-12-16-founder-f2-permissionless-admission",
            "2026-12-16-founder-f2-uniform-bond",
            "2026-12-16-founder-f2-rewards-from-participation",
            "2026-12-16-founder-f2-deterministic-penalties",
            "2026-12-16-founder-f2-uniform-unbonding",
            "2026-12-16-founder-f2-permissionless-delegation",
            "2026-12-16-founder-f2-delegator-exit-rights",
            "2026-12-16-founder-f2-commission-disclosure",
            "2026-12-16-founder-f2-no-validator-cap",
            "2026-12-16-founder-f1-genesis-time",
            "2026-12-16-founder-f1-four-destinations",
            "2026-12-16-founder-treasury-2of3",
            "2026-12-16-founder-f2-four-independent-operators",
            "2026-12-16-founder-f2-no-geographic-quota",
        ]
        for name in names:
            path = ROOT / "docs/evidence" / name / "DECISION.md"
            self.assertTrue(path.is_file(), f"missing decision record {name}")
            self.assertIn("2026-12-16", path.read_text())

    def test_the_decisions_do_not_claim_a_closed_gate(self) -> None:
        register = (ROOT / "docs/MAINNET-BLOCKER-REGISTER.md").read_text()
        for gate in ("F1", "F2"):
            row = next(line for line in register.splitlines() if line.startswith(f"| {gate} | Founder"))
            self.assertNotIn("| CLOSED |", row, f"{gate} is marked CLOSED by a policy approval")


    def test_the_consolidated_f2_policy_names_every_open_parameter(self) -> None:
        text = (ROOT / "docs/F2-VALIDATOR-STAKING-POLICY.md").read_text()
        self.assertIn("No numeric value in this document is approved", text)
        for name in (
            "MinSelfBond", "MinDelegation", "MaxValidators", "MinCommissionBps",
            "MaxCommissionBps", "EpochBlocks", "UnbondingSeconds", "PowerScale",
            "SlashDoubleSignBps", "SlashDowntimeBps", "JailSeconds",
            "DowntimeWindowBlocks", "MaxDowntimeBlocks", "SlashDestination",
            "EvidenceMaxAgeSeconds", "FeePolicy.MinFee",
        ):
            self.assertIn(name, text, f"the consolidated policy does not name {name}")

    def test_the_consolidated_policy_keeps_d12_authority_intact(self) -> None:
        text = (ROOT / "docs/F2-VALIDATOR-STAKING-POLICY.md").read_text()
        self.assertIn("pause-only authority", text)
        self.assertIn("timelock", text)


if __name__ == "__main__":
    sys.exit(unittest.main())
