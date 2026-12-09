#!/usr/bin/env python3
"""Tests for svc-monitor.py against a real local HTTP JSON-RPC server.

No mocks of the monitor's own code: the server speaks the same JSON-RPC shape
as CometBFT, and the CLI is invoked as a subprocess for the integration test.
"""

import importlib.util
import json
import subprocess
import sys
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

HERE = Path(__file__).resolve().parent
MONITOR = HERE / "svc-monitor.py"

spec = importlib.util.spec_from_file_location("svc_monitor", MONITOR)
svc_monitor = importlib.util.module_from_spec(spec)
sys.modules["svc_monitor"] = svc_monitor
spec.loader.exec_module(svc_monitor)


class FakeState:
    def __init__(self):
        self.height = 10
        self.advance = 1
        self.catching_up = False
        self.peers = 3
        self.network = "svc-local-test-1"
        self.validator = "ABC123"
        self.fail_status = False
        self.lock = threading.Lock()


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        req = json.loads(self.rfile.read(length))
        state = self.server.state
        with state.lock:
            if state.fail_status:
                payload = {"jsonrpc": "2.0", "id": 1,
                           "error": {"code": -32603, "message": "boom"}}
            elif req["method"] == "status":
                height = state.height
                state.height += state.advance
                payload = {"jsonrpc": "2.0", "id": 1, "result": {
                    "node_info": {"network": state.network, "moniker": "fake"},
                    "sync_info": {"latest_block_height": str(height),
                                  "catching_up": state.catching_up},
                    "validator_info": {"address": state.validator},
                }}
            elif req["method"] == "net_info":
                payload = {"jsonrpc": "2.0", "id": 1,
                           "result": {"n_peers": str(state.peers)}}
            else:
                payload = {"jsonrpc": "2.0", "id": 1,
                           "error": {"code": -32601, "message": "method not found"}}
        body = json.dumps(payload).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


class Server:
    def __init__(self):
        self.state = FakeState()
        self.httpd = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.httpd.state = self.state
        self.thread = threading.Thread(target=self.httpd.serve_forever, daemon=True)
        self.thread.start()

    @property
    def url(self):
        host, port = self.httpd.server_address
        return f"http://{host}:{port}"

    def close(self):
        self.httpd.shutdown()
        self.httpd.server_close()
        self.thread.join(timeout=5)


class MonitorTests(unittest.TestCase):
    def setUp(self):
        self.server = Server()

    def tearDown(self):
        self.server.close()

    def test_sample_reads_status_and_peers(self):
        node = svc_monitor.Node(name="n1", url=self.server.url)
        st = svc_monitor.sample(node, timeout=5)
        self.assertTrue(st["reachable"])
        self.assertEqual(st["peers"], 3)
        self.assertEqual(st["network"], "svc-local-test-1")
        self.assertFalse(st["catching_up"])

    def test_unreachable_is_critical(self):
        node = svc_monitor.Node(name="dead", url="http://127.0.0.1:1")
        svc_monitor.sample(node, timeout=1)
        alerts = svc_monitor.evaluate(node, None, Args(), "svc-local-test-1")
        self.assertEqual([a.rule for a in alerts], ["reachable"])
        self.assertEqual(alerts[0].severity, "critical")

    def test_catching_up_and_no_peers_are_critical(self):
        self.server.state.catching_up = True
        self.server.state.peers = 0
        node = svc_monitor.Node(name="n1", url=self.server.url)
        svc_monitor.sample(node, timeout=5)
        alerts = svc_monitor.evaluate(node, None, Args(), "svc-local-test-1")
        rules = {a.rule for a in alerts}
        self.assertIn("catching_up", rules)
        self.assertIn("peers", rules)

    def test_stalled_height_is_critical(self):
        self.server.state.advance = 0
        node = svc_monitor.Node(name="n1", url=self.server.url)
        svc_monitor.sample(node, timeout=5)
        alerts = svc_monitor.evaluate(node, 10, Args(), "svc-local-test-1")
        self.assertIn("progress", {a.rule for a in alerts})

    def test_network_mismatch_is_critical(self):
        node = svc_monitor.Node(name="n1", url=self.server.url)
        svc_monitor.sample(node, timeout=5)
        alerts = svc_monitor.evaluate(node, None, Args(), "svc-local-other-1")
        self.assertIn("network", {a.rule for a in alerts})

    def test_spread_and_metrics(self):
        n1 = svc_monitor.Node(name="n1", url=self.server.url)
        n2 = svc_monitor.Node(name="n2", url=self.server.url)
        svc_monitor.sample(n1, timeout=5)
        svc_monitor.sample(n2, timeout=5)
        n1.state["height"], n2.state["height"] = 100, 10
        self.assertIsNotNone(svc_monitor.spread_alert([n1, n2], 50))
        text = svc_monitor.metrics_text([n1, n2], [], "svc-local-test-1")
        self.assertIn('svc_node_height{node="n1"} 100', text)
        self.assertIn("svc_cluster_height_spread 90", text)

    def test_prometheus_rules_reference_emitted_metrics(self):
        import re
        rules = (HERE / "prometheus-svc-rules.yml").read_text()
        n1 = svc_monitor.Node(name="n1", url=self.server.url)
        n2 = svc_monitor.Node(name="n2", url=self.server.url)
        svc_monitor.sample(n1, timeout=5)
        svc_monitor.sample(n2, timeout=5)
        text = svc_monitor.metrics_text([n1, n2], [], "svc-local-test-1")
        for metric in set(re.findall(r"\b(svc_[a-z_]+)", rules)):
            self.assertIn(metric, text, metric)

    def test_cli_healthy_exit_zero(self):
        proc = subprocess.run(
            [sys.executable, str(MONITOR), "--node", f"n1={self.server.url}",
             "--chain-id", "svc-local-test-1", "--cycles", "2", "--interval", "0.05",
             "--metrics-file", "/tmp/svc-monitor-test.prom"],
            capture_output=True, text=True, timeout=30,
        )
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertIn('"status": "ok"', proc.stdout)

    def test_cli_alert_exit_one(self):
        self.server.state.peers = 0
        proc = subprocess.run(
            [sys.executable, str(MONITOR), "--node", f"n1={self.server.url}",
             "--cycles", "1"],
            capture_output=True, text=True, timeout=30,
        )
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertIn('"status": "alert"', proc.stdout)


class Args:
    min_peers = 1
    min_height = 1
    height_tolerance = 50


if __name__ == "__main__":
    unittest.main(verbosity=2)
