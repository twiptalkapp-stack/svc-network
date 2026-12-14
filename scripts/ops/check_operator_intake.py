#!/usr/bin/env python3
"""Validate validator intake records for the private testnet.

The intake record is the only artefact a candidate produces before any host is
touched. It has to be complete enough to screen, free of personal data and key
material, and internally honest about the acknowledgements in
`docs/VALIDATOR-RECRUITMENT.md`.

This checker enforces the mechanical part: schema, no placeholders, no secrets,
explicit acknowledgements, and independence across records. It cannot detect a
hypervisor, one person answering twice, or shared physical space. Those remain
human judgements and are recorded as warnings where software can only hint.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

SCHEMA_VERSION = 2

REQUIRED_ACKNOWLEDGEMENTS = (
    "independent_of_coordinator",
    "no_shared_admin",
    "not_production_activation",
    "no_reward_promised",
    "no_funds_or_production_keys",
)

# Documented per-validator minimums: docs/LAPTOP-VALIDATOR.md section 2.
MIN_CPU_CORES = 2
MIN_MEM_GB = 2
MIN_DISK_FREE_GB = 10
MIN_DRILL_WINDOWS = 2

P2P_KINDS = {"public", "nat-forwarded", "vpn"}
CUSTODY_MODELS = {"host-local-encrypted", "hsm", "tpm", "remote-signer"}

SCHEMA = {
    "schema_version": None,
    "example": None,
    "operator_id": None,
    "organisation_ref": None,
    "host": {
        "os": None,
        "arch": None,
        "asset_tag": None,
        "machine_id": None,
        "provider": None,
        "region": None,
        "power_control": None,
        "cpu_cores": None,
        "disk_free_gb": None,
        "mem_gb": None,
        "p2p_advertise_kind": None,
        "firewall_changeable": None,
    },
    "access": {"ssh_account_owner": None},
    "keys": {"custody_model": None, "watermark": None},
    "drills": {"available_windows": None},
    "attestation": {name: None for name in REQUIRED_ACKNOWLEDGEMENTS},
}

PLACEHOLDER_PATTERNS = (
    re.compile(r"^\s*$"),
    re.compile(r"required", re.IGNORECASE),
    re.compile(r"todo|tbd|fixme|changeme|unknown", re.IGNORECASE),
    re.compile(r"^<.*>$"),
    re.compile(r"^\.\.\.$"),
)

SECRET_FIELD_PATTERN = re.compile(r"seed|mnemonic|passw|secret|private_key|priv_key|token", re.IGNORECASE)
SECRET_VALUE_PATTERNS = (
    re.compile(r"-----BEGIN [A-Z ]*PRIVATE KEY-----"),
    re.compile(r"^[A-Za-z0-9+/=]{64,}$"),
    re.compile(r"^[0-9a-fA-F]{64,}$"),
    re.compile(r"\b[a-z]+1[02-9ac-hj-np-z]{20,}\b"),
)


# The intake record is committed to the repository, so personal and network
# identifiers must fail closed. Octets are range-checked so a build number like
# "10.0.22631" is not mistaken for an address, and IPv6 is only flagged when the
# token is compressed ("::") or fully expanded, so clock times still pass.
_OCTET = r"(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)"
_DATE = re.compile(r"\d{4}-\d{2}-\d{2}")
_PHONE_SHAPE = re.compile(r"^\+?[\d ()-]{9,}$")
PERSONAL_DATA_PATTERNS = (
    re.compile(r"[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}"),
    re.compile(rf"\b{_OCTET}(?:\.{_OCTET}){{3}}\b"),
)


def _looks_phone(value: str) -> bool:
    token = value.strip()
    if not _PHONE_SHAPE.match(token) or _DATE.search(token):
        return False
    digits = re.sub(r"\D", "", token)
    if not 9 <= len(digits) <= 15:
        return False
    # A bare digit run is an asset tag or machine ID, not a phone number.
    return "+" in token or "(" in token or " " in token


def _looks_ipv6(value: str) -> bool:
    for token in re.split(r"[\s,;/]+", value):
        if token.count(":") < 2:
            continue
        parts = token.split(":")
        if not all(len(p) <= 4 and re.fullmatch(r"[0-9A-Fa-f]*", p) for p in parts):
            continue
        if "::" in token or token.count(":") == 7:
            return True
    return False


def _is_placeholder(value) -> bool:
    if not isinstance(value, str):
        return False
    return any(p.search(value) for p in PLACEHOLDER_PATTERNS)


def _looks_secret(value: str) -> bool:
    return any(p.search(value.strip()) for p in SECRET_VALUE_PATTERNS)


def _looks_personal(value: str) -> bool:
    return (any(p.search(value) for p in PERSONAL_DATA_PATTERNS)
            or _looks_ipv6(value) or _looks_phone(value))


def _walk(value, schema, path, errors, warnings):
    if isinstance(schema, dict):
        if not isinstance(value, dict):
            errors.append(f"{path or 'record'}: expected an object")
            return
        for key in value:
            if key not in schema:
                errors.append(f"{path or 'record'}: unexpected field {key!r}")
        for key, sub in schema.items():
            where = f"{path}.{key}" if path else key
            if key not in value:
                errors.append(f"{where}: missing")
                continue
            _walk(value[key], sub, where, errors, warnings)
        return

    if isinstance(value, list):
        if path == "drills.available_windows":
            if not value:
                errors.append(f"{path}: no drill windows offered")
            for i, item in enumerate(value):
                if not isinstance(item, str) or _is_placeholder(item):
                    errors.append(f"{path}[{i}]: not a usable window")
                elif _looks_secret(item):
                    errors.append(f"{path}[{i}]: value looks like key material")
                elif _looks_personal(item):
                    errors.append(f"{path}[{i}]: value looks like personal or network data")
        return

    if isinstance(value, str):
        if _is_placeholder(value):
            errors.append(f"{path}: placeholder value {value!r}")
        if _looks_secret(value):
            errors.append(f"{path}: value looks like key material; intake records must not carry keys")
        if _looks_personal(value):
            errors.append(
                f"{path}: value looks like an email address, IP address or phone number; "
                "intake records stay pseudonymous"
            )
    return


def _check_field_names(record: dict, path: str, errors: list[str]) -> None:
    for key, value in record.items():
        where = f"{path}.{key}" if path else key
        if SECRET_FIELD_PATTERN.search(key) and key not in ("keys", "custody_model"):
            errors.append(f"{where}: field name suggests secret material")
        if isinstance(value, dict):
            _check_field_names(value, where, errors)
        elif isinstance(value, str) and _looks_secret(value):
            errors.append(f"{where}: value looks like key material")


def _check_semantics(record: dict, errors: list[str], warnings: list[str]) -> None:
    if record.get("schema_version") != SCHEMA_VERSION:
        errors.append(f"schema_version: expected {SCHEMA_VERSION}")
    if record.get("example") is True:
        errors.append("record is marked example: true; a real candidate must set example: false")

    host = record.get("host") or {}
    if host.get("arch") not in ("x86_64", "amd64"):
        errors.append("host.arch: only x86_64/amd64 hosts are supported by the current builds")
    if host.get("p2p_advertise_kind") not in P2P_KINDS:
        errors.append(f"host.p2p_advertise_kind: expected one of {sorted(P2P_KINDS)}")
    for flag in ("power_control", "firewall_changeable"):
        if host.get(flag) is not True:
            errors.append(f"host.{flag}: must be true; the operator needs physical and firewall control")
    for num in ("cpu_cores", "disk_free_gb", "mem_gb"):
        value = host.get(num)
        if not isinstance(value, int) or isinstance(value, bool) or value <= 0:
            errors.append(f"host.{num}: must be a positive integer")
    for num, minimum in (("cpu_cores", MIN_CPU_CORES), ("mem_gb", MIN_MEM_GB),
                         ("disk_free_gb", MIN_DISK_FREE_GB)):
        value = host.get(num)
        if isinstance(value, int) and not isinstance(value, bool) and 0 < value < minimum:
            errors.append(f"host.{num}: {value} is below the documented minimum of {minimum}")

    keys = record.get("keys") or {}
    if keys.get("custody_model") not in CUSTODY_MODELS:
        errors.append(f"keys.custody_model: expected one of {sorted(CUSTODY_MODELS)}")
    if keys.get("watermark") is not True:
        errors.append("keys.watermark: must be true; a signer without an independent watermark can double-sign")

    attestation = record.get("attestation") or {}
    for name in REQUIRED_ACKNOWLEDGEMENTS:
        if attestation.get(name) is not True:
            errors.append(f"attestation.{name}: must be explicitly true")

    windows = record.get("drills", {}).get("available_windows") or []
    usable = [w for w in windows if isinstance(w, str) and not _is_placeholder(w)]
    if len(usable) < MIN_DRILL_WINDOWS:
        errors.append(
            f"drills.available_windows: offer at least {MIN_DRILL_WINDOWS} windows "
            "(one restart drill and one partition/rejoin drill)"
        )
    if len(set(usable)) != len(usable):
        errors.append("drills.available_windows: duplicate windows are not two windows")

    if host.get("p2p_advertise_kind") == "vpn":
        warnings.append("host.p2p_advertise_kind is vpn; confirm the tunnel is not shared with another operator")


def check_records(records: list[tuple[str, dict]]) -> tuple[list[str], list[str]]:
    errors: list[str] = []
    warnings: list[str] = []
    seen: dict[str, str] = {}

    for label, record in records:
        prefix = f"{label}: "
        local_errors: list[str] = []
        local_warnings: list[str] = []
        _walk(record, SCHEMA, "", local_errors, local_warnings)
        _check_field_names(record, "", local_errors)
        _check_semantics(record, local_errors, local_warnings)
        errors.extend(prefix + e for e in local_errors)
        warnings.extend(prefix + w for w in local_warnings)

        for field, value in (
            ("operator_id", record.get("operator_id")),
            ("host.asset_tag", (record.get("host") or {}).get("asset_tag")),
            ("host.machine_id", (record.get("host") or {}).get("machine_id")),
            ("access.ssh_account_owner", (record.get("access") or {}).get("ssh_account_owner")),
        ):
            if not isinstance(value, str) or _is_placeholder(value):
                continue
            key = f"{field}={value}"
            if key in seen:
                errors.append(f"{prefix}{field} {value!r} is also used by {seen[key]}; operators are not independent")
            else:
                seen[key] = label

        provider = (record.get("host") or {}).get("provider")
        region = (record.get("host") or {}).get("region")
        if isinstance(provider, str) and isinstance(region, str) and provider and region:
            key = f"location={provider}/{region}"
            if key in seen:
                warnings.append(f"{prefix}host shares provider/region with {seen[key]}; confirm separate operators")
            else:
                seen[key] = label

    return errors, warnings


def load(path: str) -> tuple[dict, str | None]:
    try:
        return json.loads(Path(path).read_text()), None
    except OSError as exc:
        return {}, str(exc)
    except json.JSONDecodeError as exc:
        return {}, f"invalid JSON: {exc}"


def main() -> int:
    ap = argparse.ArgumentParser(description="Validate validator intake records")
    ap.add_argument("records", nargs="+", help="one or more intake JSON files")
    ap.add_argument("--allow-example", action="store_true",
                    help="accept records marked example: true (for checking the template itself)")
    args = ap.parse_args()

    records: list[tuple[str, dict]] = []
    errors: list[str] = []
    for path in args.records:
        record, err = load(path)
        if err:
            errors.append(f"{path}: {err}")
            continue
        records.append((path, record))

    file_errors, warnings = check_records(records)
    errors.extend(file_errors)
    if args.allow_example:
        errors = [e for e in errors if "marked example: true" not in e]

    result = {"ok": not errors, "records": len(records), "errors": errors, "warnings": warnings}
    print(json.dumps(result, indent=2))
    return 0 if not errors else 1


if __name__ == "__main__":
    sys.exit(main())
