#!/usr/bin/env python3
"""Fail-closed check on the founder authorization templates.

The templates in docs/templates/ must stay empty. This check rejects a
template that gains a value, a key-shaped string, an SVC address, a digest, or
a number that is not a structural constant, so an approval cannot leak into a
file that is not a decision record.
"""
from __future__ import annotations

import json
import os
import re
import sys
from pathlib import Path

# Overridable so tests can point the checker at a mutated copy.
ROOT = Path(os.environ.get("SVC_AUTH_PACK_ROOT") or Path(__file__).resolve().parents[2]).resolve()
TEMPLATES = ROOT / "docs" / "templates"
PACK = ROOT / "docs" / "MAINNET-FOUNDER-AUTHORIZATION-PACK.md"

JSON_TEMPLATES = [
    "allocation-wallet-register.json",
    "treasury-custodian-register.json",
    "validator-operator-register.json",
    "release-signer-register.json",
]
MARKDOWN_TEMPLATES = [
    "production-manifest-review-checklist.md",
    "final-go-authorization.md",
]

BLOCKERS = ["F1", "F2", "F3", "F4", "F5", "F6", "R1", "P1", "P2", "E1", "E2", "O1", "O2"]

# Values that carry structure, not an approval. Anything else must be empty.
STRUCTURAL_STRINGS = {
    "svc-allocation-wallet-register/v1",
    "svc-treasury-custodian-register/v1",
    "svc-validator-operator-register/v1",
    "svc-release-signer-register/v1",
    "TEMPLATE - NOT A DECISION - NO APPROVED VALUES",
    "treasury-custodian-register.json",
    "A2 - treasury funded, treasury owned",
    "allocation-1",
    "custodian-1",
    "validator-1",
}
STRUCTURAL_NUMBERS = {0, 2, 3, 4, 6}

HEX40 = re.compile(r"\b[0-9a-fA-F]{40,}\b")
BECH32 = re.compile(r"\bsvc[0-9a-z]{38,}\b")
BASE64ISH = re.compile(r"\b[A-Za-z0-9+/]{40,}={0,2}\b")
PEM = re.compile(r"-----BEGIN [A-Z ]+-----")


def fail(msg: str) -> None:
    print(f"FAIL: {msg}", file=sys.stderr)


def walk_strings(node, path=""):
    if isinstance(node, dict):
        for k, v in node.items():
            yield from walk_strings(v, f"{path}.{k}" if path else k)
    elif isinstance(node, list):
        for i, v in enumerate(node):
            yield from walk_strings(v, f"{path}[{i}]")
    else:
        yield path, node


def check_json(name: str) -> int:
    path = TEMPLATES / name
    try:
        data = json.loads(path.read_text())
    except json.JSONDecodeError as exc:
        fail(f"{name}: invalid JSON: {exc}")
        return 1
    errors = 0
    for field, value in walk_strings(data):
        if not isinstance(value, str):
            if isinstance(value, bool):
                continue
            if isinstance(value, int) and value not in STRUCTURAL_NUMBERS:
                fail(f"{name}: {field} has a value ({value}); templates stay empty")
                errors += 1
            continue
        if value == "":
            continue
        if field.split(".")[0].split("[")[0] == "instructions":
            continue
        if value in STRUCTURAL_STRINGS:
            continue
        fail(f"{name}: {field} has a value ({value!r}); templates stay empty")
        errors += 1
    return errors


def check_markdown(name: str) -> int:
    path = TEMPLATES / name
    text = path.read_text()
    errors = 0
    if "TEMPLATE" not in text:
        fail(f"{name}: missing the TEMPLATE status line")
        errors += 1
    if "REQUIRED_" not in text:
        fail(f"{name}: has no REQUIRED_ placeholder, so it may have been filled in")
        errors += 1
    return errors


def check_secret_shapes(name: str, text: str) -> int:
    errors = 0
    if HEX40.search(text):
        fail(f"{name}: contains a 40+ character hex string (key, digest or address)")
        errors += 1
    if BECH32.search(text):
        fail(f"{name}: contains an svc address")
        errors += 1
    if PEM.search(text):
        fail(f"{name}: contains a PEM block")
        errors += 1
    for match in BASE64ISH.finditer(text):
        if match.group(0).startswith("REQUIRED_"):
            continue
        fail(f"{name}: contains a base64-looking string ({match.group(0)[:12]}...)")
        errors += 1
    return errors


def main() -> int:
    errors = 0
    if not PACK.is_file():
        fail(f"missing {PACK.relative_to(ROOT)}")
        return 1
    pack = PACK.read_text()
    for blocker in BLOCKERS:
        if not re.search(rf"\b{blocker}\b", pack):
            fail(f"the authorization pack does not mention blocker {blocker}")
            errors += 1
    for name in JSON_TEMPLATES + MARKDOWN_TEMPLATES:
        if not (TEMPLATES / name).is_file():
            fail(f"missing docs/templates/{name}")
            errors += 1
    if errors:
        return 1
    for name in JSON_TEMPLATES:
        errors += check_json(name)
    for name in MARKDOWN_TEMPLATES:
        errors += check_markdown(name)
    for name in JSON_TEMPLATES + MARKDOWN_TEMPLATES:
        errors += check_secret_shapes(f"docs/templates/{name}", (TEMPLATES / name).read_text())
    if errors:
        print(f"AUTHORIZATION PACK CHECK FAILED ({errors} problem(s))", file=sys.stderr)
        return 1
    print("AUTHORIZATION PACK CHECK PASSED")
    return 0


if __name__ == "__main__":
    sys.exit(main())
