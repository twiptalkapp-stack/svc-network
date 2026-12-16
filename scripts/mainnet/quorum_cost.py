#!/usr/bin/env python3
"""Quorum cost from explicitly approved staking parameters.

No value in this file is a proposal. It reads a genesis file or explicit
arguments and reports what the approved numbers imply: the stake needed to
reach one third and two thirds of voting power, how many minimum-self-bond
validators that takes, and whether one operator funding every slot could reach
quorum alone.

Usage:
  quorum_cost.py --genesis genesis.json
  quorum_cost.py --validator-stake 1000 --validator-stake 1000 --validator-stake 1000 \
                 --validator-stake 1000 --min-self-bond 1000
"""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


class CostError(Exception):
    pass


def validator_stakes(genesis: dict) -> list[int]:
    """Read validator power from a genesis document.

    CometBFT genesis carries `validators[].power` and the SVC app state carries
    the staking parameters; the power is the voting weight the chain will use.
    """
    try:
        validators = genesis["validators"]
    except (KeyError, TypeError):
        raise CostError("genesis has no validators array")
    stakes = []
    for entry in validators:
        power = entry.get("power")
        if power is None:
            raise CostError(f"validator {entry.get('name', '?')} has no power")
        stakes.append(int(power))
    if not stakes:
        raise CostError("genesis has no validators")
    if any(s <= 0 for s in stakes):
        raise CostError("validator power must be positive")
    return stakes


def quorum_costs(stakes: list[int], min_self_bond: int | None = None) -> dict:
    """Cost to reach more than one third and more than two thirds of power.

    Thresholds are strict: a halt needs strictly more than 1/3, conflicting
    finality strictly more than 2/3. Integer arithmetic keeps the boundary
    exact.
    """
    total = sum(stakes)
    one_third = total // 3 + 1
    two_thirds = (2 * total) // 3 + 1
    largest = max(stakes)
    result = {
        "validators": len(stakes),
        "total_power": total,
        "largest_share_bps": (largest * 10000) // total,
        "stake_for_one_third_plus_one": one_third,
        "stake_for_two_thirds_plus_one": two_thirds,
        "one_third_is_largest": largest >= one_third,
        "two_thirds_is_largest": largest >= two_thirds,
        "validators_for_two_thirds": None,
        "validators_for_one_third": None,
    }
    ordered = sorted(stakes, reverse=True)
    for label, threshold, key in (
            ("validators_for_two_thirds", two_thirds, "validators_for_two_thirds"),
            ("validators_for_one_third", one_third, "validators_for_one_third")):
        running = 0
        count = 0
        for stake in ordered:
            running += stake
            count += 1
            if running >= threshold:
                break
        result[key] = count if running >= threshold else None
    if min_self_bond:
        if min_self_bond <= 0:
            raise CostError("min self bond must be positive")
        result["min_self_bond"] = min_self_bond
        result["min_bond_validators_for_two_thirds"] = -(-two_thirds // min_self_bond)
        result["min_bond_validators_for_one_third"] = -(-one_third // min_self_bond)
        result["slots_needed_at_min_bond"] = result["min_bond_validators_for_two_thirds"]
        result["max_validators_can_reach_two_thirds"] = (
            result["min_bond_validators_for_two_thirds"] <= len(stakes)
            if result["min_bond_validators_for_two_thirds"] else None)
    return result


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis", help="genesis JSON to read validator power from")
    parser.add_argument("--validator-stake", action="append", type=int, default=[],
                        help="voting power of one validator, repeat per validator")
    parser.add_argument("--min-self-bond", type=int, default=0,
                        help="approved minimum self bond, in the same unit as the stakes")
    parser.add_argument("--json", action="store_true", help="emit JSON")
    args = parser.parse_args(argv)

    try:
        stakes = args.validator_stake
        if args.genesis:
            stakes = validator_stakes(json.loads(Path(args.genesis).read_text()))
        if not stakes:
            parser.error("give --genesis or at least one --validator-stake")
        result = quorum_costs(stakes, args.min_self_bond or None)
    except (CostError, OSError, json.JSONDecodeError) as exc:
        print(f"quorum cost: {exc}", file=sys.stderr)
        return 1

    if args.json:
        print(json.dumps(result, indent=2, sort_keys=True))
        return 0
    print(f"validators: {result['validators']}, total power: {result['total_power']}")
    print(f"largest validator share: {result['largest_share_bps'] / 100:.2f}%")
    print(f"stake for >1/3 (halt): {result['stake_for_one_third_plus_one']}"
          f" = {result['validators_for_one_third']} validators")
    print(f"stake for >2/3 (conflicting finality): {result['stake_for_two_thirds_plus_one']}"
          f" = {result['validators_for_two_thirds']} validators")
    if "min_self_bond" in result:
        print(f"at the approved minimum self bond: {result['min_bond_validators_for_one_third']}"
              f" slots for >1/3, {result['min_bond_validators_for_two_thirds']} slots for >2/3")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
