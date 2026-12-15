#!/usr/bin/env python3
"""Tests for the required-status-check drift check.

The check exists so the document an administrator follows before Mainnet cannot
name a context that no pull-request run produces. Each test pins one way that
could happen.
"""

from __future__ import annotations

import sys
import tempfile
import textwrap
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import importlib.util

_spec = importlib.util.spec_from_file_location(
    "check_required_contexts", Path(__file__).resolve().parent / "check-required-contexts.py")
crc = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(crc)


def workflow(jobs: dict[str, str], triggers: str = "pull_request") -> str:
    lines = ["on:", f"  {triggers}: {{}}", "jobs:"]
    for job_id, body in jobs.items():
        lines.append(f"  {job_id}:")
        lines.extend(textwrap.indent(textwrap.dedent(body).strip(), "    ").splitlines())
    return "\n".join(lines) + "\n"


def document(contexts: list[str], payload: list[str] | None = None,
             workflows: tuple[str, ...] = ("ci.yml",)) -> str:
    payload = contexts if payload is None else payload
    files = ", ".join(f"`.github/workflows/{w}`" for w in workflows)
    listed = "\n".join(contexts)
    entries = ",\n".join(f'          {{"context": "{c}"}}' for c in payload)
    return f"""# Branch protection

### Required status checks

These contexts run on `pull_request` from {files}:

```
{listed}
```

## Ruleset payload

```json
{{
      "required_status_checks": [
{entries}
      ]
}}
```
"""


class CheckTests(unittest.TestCase):
    def run_check(self, doc: str, files: dict[str, str]) -> dict:
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            for name, text in files.items():
                (tmp / name).write_text(text)
            return crc.check(doc, tmp)

    def test_a_consistent_document_passes(self):
        result = self.run_check(
            document(["Build"]),
            {"ci.yml": workflow({"build": "name: Build\nruns-on: ubuntu-latest\nsteps: []"})})
        self.assertEqual(result["problems"], [])
        self.assertEqual(result["contexts"], ["Build"])

    def test_a_context_no_job_produces_is_reported(self):
        result = self.run_check(
            document(["Build", "Ghost"]),
            {"ci.yml": workflow({"build": "name: Build\nruns-on: ubuntu-latest\nsteps: []"})})
        self.assertEqual(len(result["problems"]), 1)
        self.assertIn("`Ghost` is documented but no job", result["problems"][0])

    def test_a_dispatch_only_context_is_reported(self):
        result = self.run_check(
            document(["Slow tier"]),
            {"ci.yml": workflow({"slow": "name: Slow tier\nif: github.event_name == 'workflow_dispatch'"
                                        "\nruns-on: ubuntu-latest\nsteps: []"})})
        self.assertEqual(len(result["problems"]), 1)
        self.assertIn("never reports on a pull request", result["problems"][0])

    def test_a_workflow_without_a_pull_request_trigger_is_reported(self):
        result = self.run_check(
            document(["Build"]),
            {"ci.yml": workflow({"build": "name: Build\nruns-on: ubuntu-latest\nsteps: []"},
                                triggers="workflow_dispatch")})
        self.assertEqual(len(result["problems"]), 1)
        self.assertIn("never reports on a pull request", result["problems"][0])

    def test_a_payload_that_disagrees_with_the_list_is_reported(self):
        result = self.run_check(
            document(["Build"], payload=[]),
            {"ci.yml": workflow({"build": "name: Build\nruns-on: ubuntu-latest\nsteps: []"})})
        self.assertEqual(result["problems"], ["the ruleset payload is missing: Build"])

    def test_a_payload_with_an_undocumented_context_is_reported(self):
        result = self.run_check(
            document(["Build"], payload=["Build", "Old name"]),
            {"ci.yml": workflow({"build": "name: Build\nruns-on: ubuntu-latest\nsteps: []"})})
        self.assertEqual(result["problems"],
                         ["the ruleset payload lists undocumented contexts: Old name"])

    def test_a_document_without_the_section_is_unusable(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises(ValueError):
                crc.check("# nothing here\n", Path(tmp))

    def test_the_repository_document_matches_the_repository_workflows(self):
        result = crc.check(crc.DEFAULT_DOC.read_text(), crc.REPO / ".github/workflows")
        self.assertEqual(result["problems"], [], "\n".join(result["problems"]))
        self.assertEqual(len(result["contexts"]), 16)


if __name__ == "__main__":
    unittest.main()
