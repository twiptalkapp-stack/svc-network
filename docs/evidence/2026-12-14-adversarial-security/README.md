# Adversarial security exercise: evidence

`scripts/sim/adversarial.py` runs 15 attack classes against this repository's
own simulation and test harness, then writes a verdict that separates what was
exercised from what cannot be established here. See
`docs/ADVERSARIAL-SECURITY.md` for scope and the attack table.

## Result at this head

Slow tier, which is the complete exercise:

```
$ python3 scripts/sim/adversarial.py --tier all --strict --jobs 1 --evidence-dir /tmp/adv-all
{"failed": 0, "passed": 15, "launch_blockers": 3}
```

Fast tier, which is what the pull-request job runs:

```
$ python3 scripts/sim/adversarial.py --tier fast --strict --jobs 3 --evidence-dir /tmp/adv4
{"failed": 0, "passed": 11}
```

| Attack | Severity | Fast tier |
|---|---|---|
| A01 consensus manipulation and liveness | high | skipped-tier (needs the devnet) |
| A02 Sybil, equivocation, double sign | high | passed |
| A03 51% control assumptions | high | skipped-tier (needs the devnet) |
| A04 partition, eclipse, cross-chain replay | high | skipped-tier (needs the devnet) |
| A05 transaction and mempool abuse | medium | passed |
| A06 malformed input and parser fuzzing | medium | passed |
| A07 signing threshold bypass | high | passed |
| A08 unauthorized mint, treasury, vesting | high | passed |
| A09 chain ID and genesis confusion | high | passed |
| A10 state corruption and recovery | medium | passed |
| A11 RPC and API surface | medium | passed |
| A12 supply chain and package tampering | high | passed |
| A13 peer discovery abuse | medium | passed |
| A14 upgrade and migration abuse | medium | passed |
| A15 resource exhaustion | medium | skipped-tier (needs the devnet) |

`skipped-tier` is not a pass. The `slow` tier runs A01, A03, A04 and A15 on the
local devnet; it is not part of the pull-request job because it starts several
nodes and takes minutes. The slow-tier run at head `9fede7f` passed all four:
the devnet finalised with a quorum and survived one validator stopping (A01),
ran four validators and reported the one-third liveness threshold (A03),
healed a partition and refused a foreign chain ID and a replay (A04), and kept
finality under injected latency and loss (A15). Its logs, verdict and hashes
are in `slow-tier/`.

## Findings

| ID | Attack | Severity | Status | Note |
|---|---|---|---|---|
| ADV-001 | A11 | medium | fixed | `doctor` reported a permissive RPC config as safe; fixed in PR #91, retested by `TestRpcConfigChecks` and the A11 runtime check |
| ADV-002 | A11 | medium | mitigated | CometBFT RPC has no authentication or rate limiting; `rpc_bind` warns when the bind is not loopback, and an operator must keep it behind a firewall |
| ADV-003 | A15 | low | untested | no per-peer request rate limiting in the application; needs a load test against a real deployment |
| ADV-004 | A02 | medium | untested | Sybil resistance is stake-based only; no simulation establishes stake distribution across independent owners |
| ADV-005 | all | high | external | novel exploits and adversarial review need an independent party |

An `open` finding at or above `--fail-on` (default `critical,high`) fails the
run. `untested` and `external` are not passes; they mark the boundary of what a
repository exercise can prove and they stay launch blockers in the combined
verdict (`scripts/sim/readiness_verdict.py`) until real evidence exists. The
verdict and `findings.json` record them as `launch_blockers` with
`mainnet_ready: false`.

## Why each check fails closed

- Go checks run with `-v` and must print `--- PASS:` for each named selector, so
  a renamed test cannot turn a check green (`scripts/sim/matrix.py`).
- Bash checks must print a marker; the A11 doctor check first asserts the doctor
  exits non-zero on a fresh home, then asserts the RPC rows say `ok`.
- The verdict separates `passed`, `failed`, `skipped-tier` and `error`, and the
  exit code counts only `passed` as coverage.

## Boundaries

No production key, genesis, signature, address, deployment, public testnet or
protocol activation. Ephemeral identities, loopback networking, synthetic
balances. This evidence is `REPO` class. F1, F2, F3, F5, F6, E2 and O1 stay
blocked: an independent audit, real validators and founder authorization are
still required.

## Files

- `checks.txt`: command transcript, including the unit tests and the full fast
  tier log.
- `slow-tier/`: the complete `--tier all --strict` run: per-attack logs,
  the devnet result files (`adv-*.json`), `SECURITY-VERDICT.md`,
  `findings.json`, `environment.txt`.
- `SHA256SUMS`: hashes of every file in this directory, including `slow-tier/`.
