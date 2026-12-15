#!/usr/bin/env python3
"""Tests for scripts/check-evidence.py."""

import hashlib
import importlib.util
import io
import shutil
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent / "check-evidence.py"
spec = importlib.util.spec_from_file_location("check_evidence", SCRIPT)
check_evidence = importlib.util.module_from_spec(spec)
spec.loader.exec_module(check_evidence)


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


class EvidenceCoverageTest(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name)
        self.dir = self.root / "docs" / "evidence" / "2026-01-01-example"
        self.dir.mkdir(parents=True)

    def tearDown(self):
        self._tmp.cleanup()

    def run_check(self) -> tuple[int, str]:
        out = io.StringIO()
        err = io.StringIO()
        with redirect_stdout(out), redirect_stderr(err):
            code = check_evidence.main(self.root)
        return code, out.getvalue() + err.getvalue()

    def write(self, name: str, data: bytes = b"x") -> Path:
        path = self.dir / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)
        return path

    def manifest(self, *lines: str) -> None:
        (self.dir / "SHA256SUMS").write_text("\n".join(lines) + "\n")

    def test_full_coverage_passes(self):
        a = self.write("README.md", b"a")
        self.manifest(f"{sha256(b'a')}  README.md")
        code, out = self.run_check()
        self.assertEqual(code, 0, out)
        self.assertIn("PASSED", out)

    def test_missing_manifest_fails(self):
        self.write("README.md")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("no SHA256SUMS", out)

    def test_unlisted_file_fails(self):
        self.write("README.md", b"a")
        self.write("late.txt", b"b")
        self.manifest(f"{sha256(b'a')}  README.md")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("late.txt is not listed", out)

    def test_digest_mismatch_fails(self):
        self.write("README.md", b"a")
        self.manifest(f"{sha256(b'tampered')}  README.md")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("digest mismatch", out)

    def test_all_entries_bad_is_not_reported_as_empty(self):
        self.write("README.md", b"a")
        self.manifest(f"{sha256(b'tampered')}  README.md")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertNotIn("empty manifest", out)

    def test_empty_manifest_fails(self):
        self.write("README.md", b"a")
        (self.dir / "SHA256SUMS").write_text("# only a comment\n")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("empty manifest", out)

    def test_stale_entry_fails(self):
        self.write("README.md", b"a")
        self.manifest(f"{sha256(b'a')}  README.md", f"{sha256(b'gone')}  gone.txt")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("missing gone.txt", out)

    def test_backslash_separator_is_rejected(self):
        self.write("sim/run.txt", b"c")
        self.manifest(f"{sha256(b'c')}  sim\\run.txt")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("non-portable path separator", out)

    def test_nested_file_must_be_listed(self):
        self.write("sim/run.txt", b"c")
        self.manifest(f"{sha256(b'c')}  sim/run.txt")
        self.assertEqual(self.run_check()[0], 0)
        self.write("sim/extra.txt", b"d")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("sim/extra.txt is not listed", out)

    def test_empty_directory_fails(self):
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("no files", out)

    def test_absolute_external_entry_is_reported_not_read(self):
        self.write("README.md", b"a")
        self.manifest(f"{sha256(b'a')}  README.md", f"{'0' * 64}  /tmp/not-present.tar.gz")
        code, out = self.run_check()
        self.assertEqual(code, 0, out)
        self.assertIn("external", out)

    def test_no_evidence_directory_fails(self):
        shutil.rmtree(self.root / "docs")
        code, out = self.run_check()
        self.assertEqual(code, 1)
        self.assertIn("no evidence directory", out)


if __name__ == "__main__":
    unittest.main()
