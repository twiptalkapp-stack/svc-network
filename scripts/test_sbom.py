#!/usr/bin/env python3
"""Tests for scripts/sbom.py."""

import hashlib
import importlib.util
import io
import json
import re
import subprocess
import sys
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "sbom.py"
spec = importlib.util.spec_from_file_location("sbom", SCRIPT)
sbom = importlib.util.module_from_spec(spec)
spec.loader.exec_module(sbom)

GO_MOD = """module example.test/node

go 1.22

require (
\tgithub.com/alpha/beta v1.2.3
\tgithub.com/gamma/delta v0.4.0 // indirect
)

require github.com/single/line v9.9.9

replace github.com/alpha/beta => ../local/beta
"""

GO_SUM = """github.com/gamma/delta v0.4.0 h1:bbb
github.com/alpha/beta v1.2.3/go.mod h1:ccc
github.com/alpha/beta v1.2.3 h1:aaa
"""

CARGO_LOCK = """version = 3

[[package]]
name = "svc-validator"
version = "0.1.0"

[[package]]
name = "serde"
version = "1.0.200"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "dddd"
"""


def fixture_root(tmp: Path) -> Path:
    (tmp / "node").mkdir(parents=True, exist_ok=True)
    (tmp / "node" / "go.mod").write_text(GO_MOD)
    (tmp / "node" / "go.sum").write_text(GO_SUM)
    (tmp / "Cargo.lock").write_text(CARGO_LOCK)
    return tmp


def run_cli(args):
    out, err = io.StringIO(), io.StringIO()
    with redirect_stdout(out), redirect_stderr(err):
        code = sbom.main(args)
    return code, out.getvalue(), err.getvalue()


class ParseTests(unittest.TestCase):
    def test_require_block_and_single_line_are_both_read(self):
        doc = sbom.parse_go_mod(GO_MOD)
        self.assertEqual(doc["module"], "example.test/node")
        self.assertEqual(doc["go"], "1.22")
        paths = [r["path"] for r in doc["requires"]]
        self.assertEqual(paths, ["github.com/alpha/beta", "github.com/gamma/delta", "github.com/single/line"])
        indirect = {r["path"]: r["indirect"] for r in doc["requires"]}
        self.assertTrue(indirect["github.com/gamma/delta"])
        self.assertFalse(indirect["github.com/alpha/beta"])

    def test_replace_is_recorded(self):
        doc = sbom.parse_go_mod(GO_MOD)
        self.assertEqual(
            doc["replaces"],
            [
                {
                    "path": "github.com/alpha/beta",
                    "version": "",
                    "replacement": "../local/beta",
                    "replacement_version": "",
                }
            ],
        )

    def test_malformed_require_is_rejected(self):
        with self.assertRaises(ValueError):
            sbom.parse_go_mod("module x\n\nrequire (\n\tlonely\n)\n")

    def test_go_sum_is_sorted_and_complete(self):
        entries = sbom.parse_go_sum(GO_SUM)
        self.assertEqual(len(entries), 3)
        self.assertEqual(entries, sorted(entries, key=lambda e: (e["module"], e["version"], e["hash"])))

    def test_malformed_go_sum_is_rejected(self):
        with self.assertRaises(ValueError):
            sbom.parse_go_sum("github.com/a/b v1.0.0\n")

    def test_cargo_packages_are_sorted_with_checksums(self):
        doc = sbom.parse_cargo_lock(CARGO_LOCK)
        self.assertEqual([p["name"] for p in doc["packages"]], ["serde", "svc-validator"])
        serde = doc["packages"][0]
        self.assertEqual(serde["checksum"], "dddd")
        self.assertEqual(serde["version"], "1.0.200")


class BuildTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = fixture_root(Path(self.tmp.name))

    def tearDown(self):
        self.tmp.cleanup()

    def test_render_is_byte_identical_across_runs(self):
        first = sbom.render(sbom.build(self.root))
        second = sbom.render(sbom.build(self.root))
        self.assertEqual(first, second)
        self.assertEqual(sbom.digest(first), sbom.digest(second))

    def test_output_has_no_clock_or_host_fields(self):
        text = sbom.render(sbom.build(self.root))
        self.assertIsNone(re.search(r"\d{4}-\d{2}-\d{2}", text))
        doc = json.loads(text)
        self.assertNotIn("generated", doc)
        self.assertNotIn("host", doc)

    def test_counts_match_the_lists(self):
        doc = sbom.build(self.root)
        self.assertEqual(doc["counts"]["go_requires"], len(doc["go"]["requires"]))
        self.assertEqual(doc["counts"]["go_sum_entries"], len(doc["go_sum"]))
        self.assertEqual(doc["counts"]["rust_packages"], len(doc["rust"]["packages"]))

    def test_missing_lock_file_fails_closed(self):
        (self.root / "Cargo.lock").unlink()
        code, _, err = run_cli(["--root", str(self.root)])
        self.assertEqual(code, 2)
        self.assertIn("missing dependency lock file", err)

    def test_changed_dependency_changes_the_digest(self):
        before = sbom.digest(sbom.render(sbom.build(self.root)))
        (self.root / "node" / "go.mod").write_text(GO_MOD.replace("v1.2.3", "v1.2.4"))
        after = sbom.digest(sbom.render(sbom.build(self.root)))
        self.assertNotEqual(before, after)

    def test_expect_sha256_pin(self):
        text = sbom.render(sbom.build(self.root))
        want = sbom.digest(text)
        code, out, _ = run_cli(["--root", str(self.root), "--expect-sha256", want])
        self.assertEqual(code, 0)
        self.assertEqual(out, text)

        code, _, err = run_cli(["--root", str(self.root), "--expect-sha256", "0" * 64])
        self.assertEqual(code, 3)
        self.assertIn("SBOM SHA-256 mismatch", err)

        code, _, err = run_cli(["--root", str(self.root), "--expect-sha256", "abc"])
        self.assertEqual(code, 2)
        self.assertIn("64 hexadecimal characters", err)

    def test_out_writes_the_same_bytes_it_prints(self):
        target = Path(self.tmp.name) / "sbom.json"
        code, _, err = run_cli(["--root", str(self.root), "--out", str(target)])
        self.assertEqual(code, 0)
        code, out, _ = run_cli(["--root", str(self.root)])
        self.assertEqual(target.read_text(), out)
        self.assertIn("sha256=", err)


class ArtifactTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = fixture_root(Path(self.tmp.name))
        self.bin = Path(self.tmp.name) / "bin"
        self.bin.mkdir()
        (self.bin / "svc-node").write_bytes(b"node-bytes\n")
        (self.bin / "cometbft").write_bytes(b"comet-bytes\n")

    def tearDown(self):
        self.tmp.cleanup()

    def test_artifacts_name_every_file_with_its_digest(self):
        doc = sbom.build(self.root, self.bin)
        self.assertEqual(sorted(doc["artifacts"]), ["cometbft", "svc-node"])
        self.assertEqual(
            doc["artifacts"]["svc-node"], hashlib.sha256(b"node-bytes\n").hexdigest()
        )

    def test_artifacts_are_sorted_and_byte_stable(self):
        first = sbom.render(sbom.build(self.root, self.bin))
        second = sbom.render(sbom.build(self.root, self.bin))
        self.assertEqual(first, second)
        self.assertLess(first.index('"cometbft"'), first.index('"svc-node"'))

    def test_changed_binary_changes_the_sbom_digest(self):
        before = sbom.digest(sbom.render(sbom.build(self.root, self.bin)))
        (self.bin / "svc-node").write_bytes(b"other-bytes\n")
        after = sbom.digest(sbom.render(sbom.build(self.root, self.bin)))
        self.assertNotEqual(before, after)

    def test_without_the_flag_there_is_no_artifacts_key(self):
        self.assertNotIn("artifacts", sbom.build(self.root))

    def test_missing_artifact_directory_fails_closed(self):
        code, _, err = run_cli(
            ["--root", str(self.root), "--artifacts", str(Path(self.tmp.name) / "nope")]
        )
        self.assertEqual(code, 2)
        self.assertIn("artifact directory not found", err)

    def test_empty_artifact_directory_fails_closed(self):
        empty = Path(self.tmp.name) / "empty"
        empty.mkdir()
        code, _, err = run_cli(["--root", str(self.root), "--artifacts", str(empty)])
        self.assertEqual(code, 2)
        self.assertIn("artifact directory is empty", err)

    def test_symlinked_artifact_fails_closed(self):
        (self.bin / "link").symlink_to(self.bin / "svc-node")
        code, _, err = run_cli(["--root", str(self.root), "--artifacts", str(self.bin)])
        self.assertEqual(code, 2)
        self.assertIn("not a regular file: link", err)

    def test_subdirectory_fails_closed(self):
        (self.bin / "nested").mkdir()
        code, _, err = run_cli(["--root", str(self.root), "--artifacts", str(self.bin)])
        self.assertEqual(code, 2)
        self.assertIn("not a regular file: nested", err)

    def test_cli_writes_artifacts_and_reports_the_digest(self):
        target = Path(self.tmp.name) / "sbom.json"
        code, _, err = run_cli(
            ["--root", str(self.root), "--artifacts", str(self.bin), "--out", str(target)]
        )
        self.assertEqual(code, 0)
        doc = json.loads(target.read_text())
        self.assertEqual(sorted(doc["artifacts"]), ["cometbft", "svc-node"])
        self.assertIn(f"sha256={sbom.digest(target.read_text())}", err)


class RepositoryTests(unittest.TestCase):
    def test_this_repository_builds_a_consistent_sbom(self):
        text = sbom.render(sbom.build(ROOT))
        doc = json.loads(text)
        self.assertEqual(doc["schema"], sbom.SCHEMA)
        self.assertGreater(doc["counts"]["go_requires"], 0)
        self.assertGreater(doc["counts"]["go_sum_entries"], 0)
        self.assertGreaterEqual(doc["counts"]["rust_packages"], 1)
        self.assertEqual(text, sbom.render(sbom.build(ROOT)))

    def test_commit_matches_git_head_when_git_is_available(self):
        try:
            head = subprocess.run(
                ["git", "-C", str(ROOT), "rev-parse", "HEAD"],
                capture_output=True,
                text=True,
                check=True,
            ).stdout.strip()
        except (OSError, subprocess.CalledProcessError):
            self.skipTest("git is not available")
        self.assertEqual(sbom.build(ROOT)["commit"], head)


class GitBindingTests(unittest.TestCase):
    """The SBOM must not attribute modified dependency files to a commit."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = fixture_root(Path(self.tmp.name))
        self.git("init", "-q")

    def tearDown(self):
        self.tmp.cleanup()

    def git(self, *args):
        subprocess.run(
            [
                "git",
                "-C",
                str(self.root),
                "-c",
                "user.name=test",
                "-c",
                "user.email=test@example.test",
                *args,
            ],
            check=True,
            capture_output=True,
        )

    def commit_fixture(self):
        self.git("add", "-A")
        self.git("commit", "-qm", "fixture")

    def test_inputs_record_each_lock_file_hash(self):
        doc = sbom.build(self.root)
        self.assertEqual(
            sorted(doc["inputs"]), ["Cargo.lock", "node/go.mod", "node/go.sum"]
        )
        for name, want in doc["inputs"].items():
            self.assertEqual(
                want, hashlib.sha256((self.root / name).read_bytes()).hexdigest()
            )

    def test_clean_tree_is_reported_and_accepted(self):
        self.commit_fixture()
        doc = sbom.build(self.root)
        self.assertEqual(doc["working_tree"], "clean")
        self.assertEqual(doc["commit"], sbom.git_state(self.root)["commit"])
        code, _, err = run_cli(["--root", str(self.root), "--require-clean"])
        self.assertEqual(code, 0, err)

    def test_modified_input_is_dirty_and_fails_when_required(self):
        self.commit_fixture()
        with (self.root / "node" / "go.mod").open("a") as handle:
            handle.write("\nrequire github.com/extra/dep v0.0.1\n")
        doc = sbom.build(self.root)
        self.assertEqual(doc["working_tree"], "dirty")

        code, _, err = run_cli(["--root", str(self.root), "--require-clean"])
        self.assertEqual(code, 4)
        self.assertIn("do not match HEAD", err)

        code, out, err = run_cli(["--root", str(self.root)])
        self.assertEqual(code, 0)
        self.assertIn("warning:", err)
        self.assertEqual(json.loads(out)["working_tree"], "dirty")

    def test_missing_git_is_unavailable_and_fails_when_required(self):
        plain = Path(self.tmp.name) / "plain"
        fixture_root(plain)
        doc = sbom.build(plain)
        self.assertEqual(doc["working_tree"], "unavailable")
        self.assertEqual(doc["commit"], "unknown")
        code, _, err = run_cli(["--root", str(plain), "--require-clean"])
        self.assertEqual(code, 4)
        self.assertIn("working tree: unavailable", err)

    def test_changed_input_changes_the_input_digest(self):
        self.commit_fixture()
        before = sbom.build(self.root)["inputs"]["node/go.sum"]
        with (self.root / "node" / "go.sum").open("a") as handle:
            handle.write("github.com/extra/dep v0.0.1 h1:zzz\n")
        after = sbom.build(self.root)["inputs"]["node/go.sum"]
        self.assertNotEqual(before, after)


if __name__ == "__main__":
    unittest.main()
