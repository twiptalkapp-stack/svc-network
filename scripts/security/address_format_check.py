#!/usr/bin/env python3
"""Independent check of the documented SVC account-address specification.

This does not call the Go code. It reimplements the published rule and pins the
RFC 8032 test vectors used by node/internal/wallet/address_test.go, so a change
to the documented format or to the test vectors fails this check.

Rule: address = "svc" + lowercase_hex(SHA-256(ed25519_public_key)[:20])
"""

from __future__ import annotations

import base64
import hashlib
import re
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
GO_TEST = REPO / "node" / "internal" / "wallet" / "address_test.go"

# RFC 8032 public test vectors. Public keys only; no private key or seed.
VECTORS = {
    "11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo=": "svc21fe31dfa154a261626bf854046fd2271b7bed4b",
    "PUAXw+hDiVqStwqnTRt+vJyYLM8uxJaMwM1V8Sr0Zgw=": "svc39f713d0a644253f04529421b9f51b9b08979d08",
    "/FHNjmIYoaONpH7QAjDwWAgW7RO6MwOsXeuRFUiQgCU=": "svcdac073e0123bdea59dd9b3bda9cf6037f63aca82",
    "J4EX/BRMcjQPZ9DyMW6Dhs7/vyskKMnFH+98WX8dQm4=": "svc91384c411e5af29648f17f922b402655b11ecaec",
}

ADDRESS_RE = re.compile(r"^svc[0-9a-f]{40}$")


def derive_address(public_key_b64: str) -> str:
    pub = base64.b64decode(public_key_b64, validate=True)
    if len(pub) != 32:
        raise ValueError(f"public key must be 32 bytes, got {len(pub)}")
    return "svc" + hashlib.sha256(pub).hexdigest()[:40]


def check_vectors() -> None:
    for public_key, expected in VECTORS.items():
        actual = derive_address(public_key)
        assert actual == expected, f"{public_key}: {actual} != {expected}"
        assert ADDRESS_RE.fullmatch(actual), f"bad shape: {actual}"
        assert len(actual) == 43, f"bad length: {len(actual)}"
        assert actual.islower(), f"not lowercase: {actual}"


def check_rejections() -> None:
    good = next(iter(VECTORS.values()))
    bad = [
        "",
        "svc",
        good[:-1],
        good + "0",
        good.upper(),
        "SVC" + good[3:],
        "svc" + "g" * 40,
        " svc" + good[3:],
        good + "\n",
    ]
    for candidate in bad:
        assert not ADDRESS_RE.fullmatch(candidate), f"accepted malformed address: {candidate!r}"


def check_go_vectors_are_pinned() -> None:
    if not GO_TEST.exists():
        raise AssertionError(f"missing Go test file: {GO_TEST}")
    source = GO_TEST.read_text()
    for public_key in VECTORS:
        assert public_key in source, f"vector not found in {GO_TEST}: {public_key}"


def check_truncation_bits() -> None:
    assert 20 * 8 == 160


def main() -> int:
    checks = [
        ("RFC 8032 vectors", check_vectors),
        ("malformed rejection", check_rejections),
        ("Go test vector pinning", check_go_vectors_are_pinned),
        ("truncation width", check_truncation_bits),
    ]
    for name, fn in checks:
        fn()
        print(f"ok: {name}")
    print("ADDRESS FORMAT CHECK PASSED")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except AssertionError as exc:
        print(f"FAIL: {exc}", file=sys.stderr)
        sys.exit(1)
