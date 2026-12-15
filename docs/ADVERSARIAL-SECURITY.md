# Adversarial security exercise

`scripts/sim/adversarial.py` runs a defensive exercise against this
repository's own simulation and test harness. It is not an audit, not a
penetration test of a live service, and it closes no gate.

## 1. Authorized scope

Every check executes one of these, on this machine, as the repository owner:

- a Go test or fuzz seed run from `node/`,
- a bash or Python test already shipped in `scripts/`,
- a devnet the harness starts on loopback with ephemeral identities,
- a node home generated under a temporary directory.

Nothing contacts a public network, a third-party system, a real wallet, a
production key or production infrastructure. Nothing generates or uses a
production key, genesis, signature or address. Nothing deploys or activates a
network.

If you want a check to reach outside the machine, do not add it here. That is a
different authorization, and the answer is an external engagement, not a
repository script.

## 2. Attack classes

| ID | Attack class | Severity | What a pass establishes |
|---|---|---|---|
| A01 | consensus manipulation and liveness | high | finality holds with a quorum, survives one validator stopping |
| A02 | Sybil, equivocation and double sign | high | one slash per double sign, one key cannot fill two slots |
| A03 | 51% control assumptions | high | the harness runs more than one validator and reports a threshold |
| A04 | partition, eclipse and cross-chain replay | high | a partition heals, a foreign chain ID and a replay are refused |
| A05 | transaction and mempool abuse | medium | oversized or malformed transactions are refused before state change |
| A06 | malformed input and parser fuzzing | medium | seeded corpora do not panic or accept bad input |
| A07 | signing threshold bypass | high | distinct keys are required and the statement is bound to the payload |
| A08 | unauthorized mint, treasury and vesting | high | supply stays at the cap, locked balance cannot move early |
| A09 | chain ID and genesis confusion | high | devnet-like identity, allocation drift and app-hash drift are refused |
| A10 | state corruption and recovery | medium | corrupt or truncated state is refused, migration is deterministic |
| A11 | RPC and API surface | medium | generated RPC binds loopback, empty CORS, unsafe off |
| A12 | supply chain and package tampering | high | module hashes match, unlisted package files are refused |
| A13 | peer discovery abuse | medium | strict address book, duplicate-IP rules, devnet relaxations flagged |
| A14 | upgrade and migration abuse | medium | migration is deterministic, a regressed state is refused |
| A15 | resource exhaustion | medium | size limits at decode, finality under injected latency and loss |

`A03`, `A04`, `A15` and the devnet part of `A01` need the `slow` tier. The fast
tier skips them and reports `skipped-tier`, which is not a pass.

## 3. How to run it

```bash
python3 scripts/sim/adversarial.py --list
python3 scripts/sim/adversarial.py --tier fast --strict --evidence-dir /tmp/adv
python3 scripts/sim/adversarial.py --tier all --strict --jobs 2
python3 scripts/sim/adversarial.py --only A11 --evidence-dir /tmp/adv-a11
```

Output:

```
<evidence-dir>/
  environment.txt          repository path, tier, strict flag, attack count
  SECURITY-VERDICT.md      per-attack result, findings, what cannot be established
  findings.json            machine-readable results and findings
  SHA256SUMS               every log and report
  <attack-id>/*.log        full stdout/stderr of each check
```

The exit code is 1 when any check fails, or when an `open` finding is at or
above `--fail-on` (default `critical,high`). A skip is never a pass, and
`--strict` turns a missing prerequisite into a failure.

`--require-launch-clear` additionally fails while any `open`, `untested` or
`external` finding remains. That is the mode the combined readiness verdict
uses (`scripts/sim/readiness_verdict.py`). It is not the default, because the
external audit would otherwise keep every pull-request run red forever; the
findings are still launch blockers, and both `SECURITY-VERDICT.md` and
`findings.json` carry them as `launch_blockers` with `mainnet_ready: false`.

### Combined verdict provenance

`scripts/sim/matrix.py` and `scripts/sim/adversarial.py` both record `git_sha`,
`platform` and `date_utc`, in `results.json` and `findings.json`. A verdict
copies them into `READINESS-VERDICT.json` under `provenance` and prints the
commits at the top of `READINESS-VERDICT.md`. Both workflow verdict jobs pass
`--expect-commit "${{ github.sha }}"`, so a verdict built from an artifact of
another head fails with exit code 2 instead of being published. The same exit
code covers a Linux matrix, a Windows matrix and an adversarial run from
different commits: one verdict never mixes heads, and an artifact that records no
commit cannot satisfy an expected one.

### Combined verdict tier coverage

A verdict names the tiers that ran. `readiness_verdict.py` reads the `tier`
field that `matrix.py` writes into `results.json` and records
`coverage.tiers_ran` and `coverage.tiers_missing` in the verdict, and
`READINESS-VERDICT.md` prints both under "Tier coverage". An artifact that
records no tier proves no coverage at all, so it is listed as unnamed instead of
being guessed at.

The strict tier (`slow`) runs only on `workflow_dispatch`, so the verdict that
every pull request produces covers `fast` and `windows` and states that `slow`
did not run. `--require-tier <tier>` turns that statement into a gate: the
combined job passes `--require-tier slow --require-tier windows`, and a run whose
artifact is missing either tier exits 2 instead of publishing a verdict.

## 4. Findings

| Status | Meaning |
|---|---|
| `open` | the exercise observed the weakness and no change has closed it |
| `fixed` | a change removed it; the finding names the change and the retest |
| `mitigated` | an operator control contains it; the finding names the residual risk |
| `untested` | the class cannot be exercised here; the finding names why |
| `external` | only an independent audit or verifier can address it |

`untested` and `external` are not passes. They are the boundary of what this
repository can prove, and they remain launch blockers in the combined verdict
until the real-world evidence exists.

## 5. Evidence classes

- `REPO`: proven by executing code in this repository. Logs and hashes are in
  the evidence directory.
- `REAL-WORLD`: needs independent validators, external audit, custody or
  network evidence. Blocked until that evidence exists.
- `FOUNDER-AUTH`: needs a founder decision or signature. No simulation
  substitutes for it.

A passing exercise therefore leaves F1, F2, F3, F5, F6, E2 and O1 blocked. It
records which attack classes the code refuses today.

## 6. Adding an attack

1. Name the attacker goal, not the tool.
2. Add checks that fail closed: a `go test -run` selector must print
   `--- PASS:` for the tests it names, and a bash step must print a marker the
   assertion can match.
3. Write `establishes` and `cannot_establish`. The second is the honest limit.
4. If a weakness is known, add it to `FINDINGS` with a status and, for
   `fixed`/`mitigated`, the evidence and the retest.
5. `python3 scripts/sim/test_adversarial.py` must pass.

## 7. Result at head `c5dd481`

`--tier all --strict` passed all 15 attack classes on a Linux host, including
the four that need the local devnet (A01, A03, A04, A15):

```
$ python3 scripts/sim/adversarial.py --tier all --strict --jobs 1 --evidence-dir /tmp/adv-all
{"failed": 0, "passed": 15, "launch_blockers": 3}
```

The three launch blockers are ADV-003 (low; repository containment now
measured, real infrastructure still `untested`), ADV-004 (medium, `untested`)
and ADV-005 (high, `external`). `mainnet_ready: false`. ADV-003 and ADV-004 are
not separate gates: they are the unverified halves of O1 and of F2+P2. See
`docs/ADV-003-ADV-004-CLOSURE.md`. Evidence is
in `docs/evidence/2026-12-14-adversarial-security/slow-tier/`.

The pull-request job still runs the fast tier, which reports 11 passed and 4
`skipped-tier`. Only the `slow` tier exercises the devnet-backed classes.

## 8. The three launch blockers, exactly

The verdict refuses `mainnet_ready` while any finding is `open`, `untested` or
`external`. Three are, and none of them is closed by a repository change.

| ID | Severity | Status | Attack | Precondition | Component | Software defect? | Smallest safe remediation | Still needs |
|---|---|---|---|---|---|---|---|---|
| ADV-003 | low | `mitigated` (repository), `untested` (real infrastructure) | A15 resource-exhaustion | An attacker can open connections or replay requests at a node faster than it drains them | CometBFT mempool, node `config.toml`, genesis block cap; the ABCI app does no per-peer accounting | No. The containment is an architectural choice, and the repository-side gap was that the chosen limits were not enforced | `home.CheckMainnetMempoolLimits` refuses, at mainnet start, a missing, raised or inconsistent `mempool.size` / `max_txs_bytes` / `max_tx_bytes` (`docs/evidence/2026-12-15-mempool-containment/`); devnet `C17_load_containment` now measures it: 1,100 signed transfers accepted with 0 false rejections, 12 blocks committed during a 10 s replay flood, a 100 KiB transaction refused with `Tx too large. Max size is 65536`, 64/64 1 MiB bodies refused, memory growth under 40 MiB, mempool drained (`docs/evidence/2026-12-15-load-containment/`). Mempool cap saturation is not exercised on this devnet. | A load test against real infrastructure (O1) and an operator decision that mempool and block caps are the intended control |
| ADV-004 | medium | `untested` | A02 sybil-equivocation-and-double-sign | An attacker accumulates a large stake share or many identities | Staking economics and validator set composition | No. Stake-based Sybil resistance is the approved model, and the simulation uses ephemeral identities with synthetic stake | None available. The code-side properties that can be shown are shown: a double sign is slashed once, a replay cannot slash twice, one key cannot fill two authorization slots, a candidate below `MinSelfBond` is not active, and a tombstoned validator cannot return (A02 checks plus the staking tests named in `docs/ADV-003-ADV-004-CLOSURE.md`). The economic adequacy itself depends on values the founder has not approved. | Real validators with independent owners (P2), the approved numbers (F2), and a quorum-cost computation plus a non-implementer review of the staking economics |
| ADV-005 | high | `external` | all classes | Unknown | Whole system | No. It is the absence of an independent review | None available in-repository; see the split below | An external security audit and an independent verifier, post-launch under `F-POLICY-2026-12-15-LAUNCH` |

ADV-005 splits in two under `F-POLICY-2026-12-15-LAUNCH`
(`docs/AUDIT-SCOPE.md`). The audit report itself is optional post-launch
assurance, tracked as `E1`. Any defect the audit would name stays a hard gate,
and the pre-launch substitute is the recorded evidence: fresh-context reviews,
the strict slow-tier adversarial exercise on the exact head, and the release and
bundle verification chain. The verdict still reports `mainnet_ready: false`,
because the tool does not distinguish an optional assurance gap from a defect
gap and must not guess.

`ADV-001` (doctor reported a permissive RPC config as safe) and `ADV-002`
(CometBFT RPC has no authentication or rate limiting, contained by network
policy) are `fixed` and `mitigated` and are not launch blockers.
