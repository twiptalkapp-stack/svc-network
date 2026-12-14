#!/usr/bin/env python3
"""Focused tests for the multi-host restart poll helper. No SSH or node required."""

import importlib.util
import sys
import types
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCRIPT = HERE / "svc_multihost.py"

spec = importlib.util.spec_from_file_location("svc_multihost", SCRIPT)
svc_multihost = importlib.util.module_from_spec(spec)
sys.modules["svc_multihost"] = svc_multihost
spec.loader.exec_module(svc_multihost)


class FakeClock:
    def __init__(self, start: float = 0.0):
        self.t = start

    def clock(self) -> float:
        return self.t

    def sleep(self, seconds: float) -> None:
        self.t += seconds


def run(probe, target, *, steps, interval=1.0):
    fake = FakeClock()
    return svc_multihost.poll_for_height(
        probe, target, fake.t + steps * interval, interval,
        sleep=fake.sleep, clock=fake.clock)


class RestartPollTests(unittest.TestCase):
    def test_reports_recovery_as_soon_as_target_height_is_reached(self):
        heights = iter([1, 4, 7])

        recovered, last_height, polls, last_error = run(
            lambda: (0, next(heights), ""), 7, steps=5)

        self.assertTrue(recovered)
        self.assertEqual(last_height, 7)
        self.assertEqual(polls, 3)
        self.assertEqual(last_error, "")

    def test_timeout_keeps_the_last_height_so_slow_sync_is_visible(self):
        recovered, last_height, polls, last_error = run(
            lambda: (0, 3, ""), 5, steps=3)

        self.assertFalse(recovered)
        self.assertEqual(last_height, 3)
        self.assertEqual(polls, 3)
        self.assertEqual(last_error, "")

    def test_timeout_keeps_the_last_rpc_error_so_a_dead_node_is_visible(self):
        recovered, last_height, polls, last_error = run(
            lambda: (1, None, "connection refused"), 5, steps=2)

        self.assertFalse(recovered)
        self.assertIsNone(last_height)
        self.assertEqual(polls, 2)
        self.assertEqual(last_error, "connection refused")

    def test_error_is_retained_after_a_later_recovery(self):
        answers = iter([(1, None, "rpc unavailable"), (0, 9, "")])

        recovered, last_height, polls, last_error = run(
            lambda: next(answers), 5, steps=4)

        self.assertTrue(recovered)
        self.assertEqual(last_height, 9)
        self.assertEqual(polls, 2)
        self.assertEqual(last_error, "rpc unavailable")

    def test_long_errors_are_truncated(self):
        recovered, _, _, last_error = run(
            lambda: (1, None, "x" * 500), 5, steps=1)

        self.assertFalse(recovered)
        self.assertEqual(len(last_error), 200)

    def test_unexpected_payload_shape_is_not_treated_as_a_height(self):
        recovered, last_height, _, last_error = run(
            lambda: (0, None, "unexpected status payload"), 5, steps=1)

        self.assertFalse(recovered)
        self.assertIsNone(last_height)
        self.assertEqual(last_error, "unexpected status payload")


class FakeResult:
    def __init__(self, rc=0, out="", err="", payload=None):
        self.rc = rc
        self.out = out
        self.err = err
        self._payload = payload

    def json(self):
        if self._payload is None:
            raise ValueError("no json payload")
        return self._payload


class FakeHost:
    def __init__(self, name, heights):
        self.name = name
        self.home = f"/tmp/{name}"
        self.rpc_port = 26657
        self._heights = iter(heights)

    def svc(self, args):
        return FakeResult(payload={"sync_info": {"latest_block_height": str(next(self._heights))}})

    def run(self, command, timeout=None):
        return FakeResult(out="stopped")


class FakeHarness(svc_multihost.Orchestrator):
    def __init__(self, hosts, args):
        self.hosts = hosts
        self.args = args
        self.criteria = []

    def start_one(self, host):
        pass

    def _log_tail(self, host, lines=20):
        return "fake node log tail"

    def add_criterion(self, cid, desc, passed, detail, **extra):
        self.criteria.append({"id": cid, "description": desc, "passed": passed,
                              "detail": detail, **extra})


def restart_args(**overrides):
    base = dict(restart_check=True, restart_gap=0, health_timeout=0.05, poll_interval=0.01)
    base.update(overrides)
    return types.SimpleNamespace(**base)


class RestartCheckTests(unittest.TestCase):
    def test_recovery_records_one_passing_criterion_with_poll_detail(self):
        hosts = [FakeHost("a", [5, 6]), FakeHost("b", [5, 6]), FakeHost("c", [5, 6]),
                 FakeHost("victim", [6, 6])]
        harness = FakeHarness(hosts, restart_args())

        harness.restart_check()

        self.assertEqual([c["id"] for c in harness.criteria], ["H10_restart"])
        criterion = harness.criteria[0]
        self.assertTrue(criterion["passed"])
        self.assertIn("frozen=6", criterion["detail"])
        self.assertIn("last_height=6", criterion["detail"])
        self.assertIn("recovered=True", criterion["detail"])

    def test_timeout_records_one_failing_criterion_with_log_tail(self):
        hosts = [FakeHost("a", [5, 6]), FakeHost("b", [5, 6]), FakeHost("c", [5, 6]),
                 FakeHost("victim", [2, 2, 2, 2, 2, 2])]
        harness = FakeHarness(hosts, restart_args())

        with self.assertRaises(svc_multihost.HarnessError):
            harness.restart_check()

        self.assertEqual([c["id"] for c in harness.criteria], ["H10_restart"])
        criterion = harness.criteria[0]
        self.assertFalse(criterion["passed"])
        self.assertIn("last_height=2", criterion["detail"])
        self.assertIn("log: fake node log tail", criterion["detail"])
        self.assertEqual(criterion["log_tail"], "fake node log tail")


if __name__ == "__main__":
    unittest.main(verbosity=2)
