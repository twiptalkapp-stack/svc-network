import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from verify_evidence import REQUIRED_CRITERIA, verify  # noqa: E402


def good_evidence():
    hosts = []
    transfers = []
    for i in range(6):
        name = f"v{i + 1}"
        hosts.append({
            "name": name,
            "target": f"operator{i + 1}@192.0.2.{11 + i}",
            "p2p_advertise": f"192.0.2.{11 + i}",
            "facts": {"machine_id": f"machine-{i + 1}", "clock": str(1_700_000_000 + i)},
            "identity": {"chain_id": "svc-local-drill-1", "network_id": "svc-local-drill"},
        })
        transfers.append({
            "host": name, "label": "genesis.json", "direction": "upload",
            "sha256": "a" * 64,
        })
        for label, digest in (("svc-node", "b"), ("svc-wallet", "c"), ("cometbft", "d")):
            transfers.append({
                "host": name, "label": label, "direction": "upload",
                "sha256": digest * 64,
            })
    return {
        "schema_version": 1,
        "status": "ok",
        "scope": {"multi_host": True, "orchestration_only": False, "distinct_machines": 6},
        "hosts": hosts,
        "checks": [{"id": cid, "passed": True} for cid in REQUIRED_CRITERIA],
        "key_isolation": {"private_keys_uploaded": 0, "private_keys_downloaded": 0, "violations": []},
        "transfers": transfers,
        "network": {"chain_id": "svc-local-drill-1", "network_id": "svc-local-drill",
                    "genesis_sha256": "a" * 64},
    }


class VerifyEvidenceTest(unittest.TestCase):
    def test_complete_six_host_evidence_passes(self):
        self.assertEqual(verify(good_evidence(), 6, 60), [])

    def test_orchestration_evidence_fails(self):
        path = Path(__file__).resolve().parents[2] / "docs/evidence/2026-12-09-multihost-orchestration/evidence.json"
        evidence = json.loads(path.read_text())
        problems = verify(evidence, 4, 60)
        self.assertTrue(any("scope.multi_host" in p for p in problems))

    def test_missing_restart_fails(self):
        evidence = good_evidence()
        evidence["checks"] = [c for c in evidence["checks"] if not c["id"].startswith("H10")]
        self.assertTrue(any("H10" in p for p in verify(evidence, 6, 60)))

    def test_duplicate_machine_fails(self):
        evidence = good_evidence()
        evidence["hosts"][1]["facts"]["machine_id"] = evidence["hosts"][0]["facts"]["machine_id"]
        self.assertTrue(any("machine IDs" in p for p in verify(evidence, 6, 60)))

    def test_loopback_target_fails(self):
        evidence = good_evidence()
        evidence["hosts"][0]["target"] = "operator@127.0.0.1"
        self.assertTrue(any("loopback SSH target" in p for p in verify(evidence, 6, 60)))

    def test_key_upload_fails(self):
        evidence = good_evidence()
        evidence["key_isolation"]["private_keys_uploaded"] = 1
        self.assertTrue(any("private keys were uploaded" in p for p in verify(evidence, 6, 60)))

    def test_clock_skew_fails(self):
        evidence = good_evidence()
        evidence["hosts"][5]["facts"]["clock"] = str(1_700_000_000 + 600)
        self.assertTrue(any("clock spread" in p for p in verify(evidence, 6, 60)))

    def test_genesis_mismatch_fails(self):
        evidence = good_evidence()
        for t in evidence["transfers"]:
            if t["host"] == "v3" and t["label"] == "genesis.json":
                t["sha256"] = "b" * 64
        self.assertTrue(any("different genesis" in p for p in verify(evidence, 6, 60)))

    def test_missing_binary_upload_fails(self):
        evidence = good_evidence()
        evidence["transfers"] = [t for t in evidence["transfers"]
                                 if not (t["host"] == "v3" and t["label"] == "svc-node")]
        problems = verify(evidence, 6, 60)
        self.assertTrue(any("v3 has no svc-node upload record" in p for p in problems), problems)

    def test_different_binary_build_fails(self):
        evidence = good_evidence()
        for t in evidence["transfers"]:
            if t["host"] == "v5" and t["label"] == "svc-node":
                t["sha256"] = "e" * 64
        problems = verify(evidence, 6, 60)
        self.assertTrue(any("different svc-node builds" in p for p in problems), problems)

    def test_malformed_binary_hash_fails(self):
        evidence = good_evidence()
        for t in evidence["transfers"]:
            if t["host"] == "v2" and t["label"] == "cometbft":
                t["sha256"] = "z" * 64
        problems = verify(evidence, 6, 60)
        self.assertTrue(any("v2 cometbft hash is malformed" in p for p in problems), problems)

    def test_wrong_host_count_fails(self):
        evidence = good_evidence()
        evidence["hosts"] = evidence["hosts"][:5]
        self.assertTrue(any("expected 6" in p for p in verify(evidence, 6, 60)))

    def test_loopback_p2p_with_port_fails(self):
        evidence = good_evidence()
        evidence["hosts"][0]["p2p_advertise"] = "127.0.0.1:26656"
        self.assertTrue(any("loopback P2P" in p for p in verify(evidence, 6, 60)))

    def test_ipv6_loopback_ssh_target_fails(self):
        evidence = good_evidence()
        evidence["hosts"][0]["target"] = "operator@[::1]:22"
        self.assertTrue(any("loopback SSH target" in p for p in verify(evidence, 6, 60)))

    def test_unspecified_ssh_target_fails(self):
        evidence = good_evidence()
        evidence["hosts"][0]["target"] = "operator@0.0.0.0:22"
        self.assertTrue(any("loopback SSH target" in p for p in verify(evidence, 6, 60)))

    def test_duplicate_check_id_fails(self):
        evidence = good_evidence()
        for check in evidence["checks"]:
            if check["id"] == "H10_restart":
                check["passed"] = False
        evidence["checks"].append({"id": "H10_restart", "passed": True})
        self.assertTrue(any("duplicate check" in p for p in verify(evidence, 6, 60)))

    def test_duplicate_host_name_fails(self):
        evidence = good_evidence()
        evidence["hosts"][1]["name"] = evidence["hosts"][0]["name"]
        self.assertTrue(any("host names are not distinct" in p for p in verify(evidence, 6, 60)))

    def test_malformed_genesis_hash_fails(self):
        evidence = good_evidence()
        evidence["transfers"][0]["sha256"] = "z" * 64
        self.assertTrue(any("malformed sha256" in p for p in verify(evidence, 6, 60)))

    def test_private_key_transfer_label_fails(self):
        evidence = good_evidence()
        evidence["transfers"].append({
            "host": "v1", "label": "priv_validator_key.json", "direction": "download",
            "sha256": "a" * 64,
        })
        self.assertTrue(any("secret key material" in p for p in verify(evidence, 6, 60)))


    def test_missing_chain_id_fails(self):
        evidence = good_evidence()
        del evidence["network"]["chain_id"]
        self.assertTrue(any("network.chain_id" in p for p in verify(evidence, 6, 60)))

    def test_missing_network_id_fails(self):
        evidence = good_evidence()
        del evidence["network"]["network_id"]
        self.assertTrue(any("network.network_id" in p for p in verify(evidence, 6, 60)))

    def test_missing_genesis_hash_fails(self):
        evidence = good_evidence()
        del evidence["network"]["genesis_sha256"]
        self.assertTrue(any("genesis_sha256" in p for p in verify(evidence, 6, 60)))

    def test_genesis_hash_mismatch_fails(self):
        evidence = good_evidence()
        evidence["network"]["genesis_sha256"] = "b" * 64
        self.assertTrue(any("genesis hash does not match" in p for p in verify(evidence, 6, 60)))

    def test_host_identity_mismatch_fails(self):
        evidence = good_evidence()
        evidence["hosts"][2]["identity"]["chain_id"] = "svc-local-other-1"
        self.assertTrue(any("identity chain_id" in p for p in verify(evidence, 6, 60)))

    def test_host_identity_missing_fails(self):
        evidence = good_evidence()
        del evidence["hosts"][4]["identity"]
        self.assertTrue(any("identity chain_id" in p for p in verify(evidence, 6, 60)))


if __name__ == "__main__":
    unittest.main()
