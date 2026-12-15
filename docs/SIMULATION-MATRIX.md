# Mainnet-like simulation matrix

Status: **simulation harness. Not evidence of Mainnet readiness in the
real-world sense.** Nothing here activates a network, signs with production
keys, moves value or authorizes a launch.

## 1. What this is for

Mainnet readiness has two kinds of gap. One is code that behaves incorrectly
under an adversarial condition. The other is a real-world fact: independent
operators, custody, external infrastructure and founder authorization. A
simulation can close the first kind only. This matrix exists so the first kind
is closed systematically and reproducibly, and so nobody mistakes it for the
second.

Every scenario states:

- what it **proves**, in terms of observable assertions;
- what it **cannot prove**, so a passing row is never read as more than it is.

## 2. How to run it

```bash
python3 scripts/sim/matrix.py --list                 # every scenario
python3 scripts/sim/matrix.py --tier fast            # what CI runs on each PR
python3 scripts/sim/matrix.py --tier all --strict    # full local run
python3 scripts/sim/matrix.py --only S11-multinode-consensus-and-failure-injection
```

`--strict` turns a missing prerequisite (no Go toolchain, no CometBFT, no
Windows runner) into a failure instead of a skip. CI uses `--strict` so coverage
cannot quietly disappear.

Output:

```
<evidence-dir>/
  environment.txt        git sha, platform, toolchain versions, UTC time
  results.json           per scenario: status, per-step assertions, log hash
  SHA256SUMS             every log and the report
  <scenario-id>/*.log    full stdout/stderr of each command
```

Statuses: `passed`, `failed`, `skipped-prereq` (a tool or file is absent),
`partial-prereq` (some steps ran), `skipped-platform` (Windows-only on Linux).
A skip is never counted as a pass, and `results.json` keeps the reason.

Each step runs at the repository root unless it names a working directory; Go
steps run in `node/`, where `go.mod` lives. Log files are named from a short slug
and a digest of the step name, because a Go test selector runs to hundreds of
bytes and the filesystem refuses names over 255. `scripts/sim/test_matrix.py`
checks both properties, the scenario inventory and the claim fields, and runs in
the unit job.

A `go test -run` selector exits 0 when it matches nothing, so a renamed test
would quietly remove coverage. Every Go step runs with `-v` and must print
`--- PASS:` for each named test, and `scripts/sim/test_matrix.py` proves a
selector that matches nothing fails the step.

## 3. Scenarios

| ID | Area | Tier | Asserts |
|---|---|---|---|
| S01 supply and allocations | F1 | fast | Approved 10B supply literals, allocation sum equals max supply, tranche schedules sum exactly, supply stays at cap across transfers, fees, claims and staking, unapproved supply is rejected |
| S02 wallet address format | F1 | fast | Address derivation and encoding round-trip, network mismatch refused (F1-D3 format) |
| S03 vesting, treasury, governance | F3 | fast | Claim boundaries, fee and slash destination, governance disabled means no state change |
| S04 validator join, leave, slashing | F2 | fast | Create/delegate/epoch selection, undelegate/unbonding, jail/unjail, double sign slashed once, replay cannot slash twice |
| S05 malformed and malicious input | E2 | fast | Trailing-data and malformed transaction rejection, no mint type, fuzz seed corpus runs clean |
| S06 identity mismatch fails closed | F6 | fast | Devnet or foreign chain/network ID rejected, genesis drift rejected, monitor detects a pinned-genesis mismatch |
| S07 upgrade, migration, restart | O1 | fast | State round-trip, deterministic migration, corrupt or truncated state refused |
| S08 signing threshold and watermark | F5 | fast | Threshold needs distinct keys, one key cannot count twice, statement binding, double-sign and rollback refused, crash recovery (ephemeral test keys) |
| S09 manifest and evidence integrity | E2 | fast | Extra, missing, modified or unlisted archive member refused; evidence checksums and clock skew refused |
| S10 monitoring and incident drill | O1 | fast | Monitor detects stall, genesis mismatch and divergence; Prometheus rules parse; incident drill produces a decision record |
| S11 multinode consensus and failure injection | O1 | slow | Four validators plus a full node share one genesis, finalise, survive restart, partition/rejoin, injected latency and loss, and refuse a cross-node replay; tampered genesis rejected |
| S12 launch and founder failover | O1 | slow | Bundle verified, founder node prepared, three validators join from handoff files, finality continues after the founder node stops |
| S13 package lifecycle (Linux) | O1 | slow | Package builds, verifies, installs into a private prefix, runs `svc-node version`, uninstalls and leaves no binary |
| S14 package lifecycle (Windows) | O1 | windows | Installer manifest coverage and Windows smoke on a real Windows runner |

Mapping to the founder's list: genesis/config validation (S06), fixed supply and
allocations (S01), wallet/address handling (S02), treasury/reward/vesting (S01,
S03), validator join/leave and consensus (S04, S11), signing threshold with test
keys (S08), upgrade/restart/recovery (S07, S11), monitoring (S10), failure
injection (S05, S11, S12), evidence/manifest/release verification (S09),
Windows and Linux package lifecycle (S13, S14), multi-operator scenarios (S11,
S12 — same host, so not independent operators).

## 4. What simulation cannot establish

These stay blocked no matter how many rows pass:

- **Operator independence.** Every simulated node runs on one host under one
  coordinator. Distinct machine IDs in a report are not distinct owners.
- **Custody and signer identities.** Test keys are generated and destroyed
  locally. A passing threshold test says the code counts distinct keys; it says
  nothing about who holds them.
- **External infrastructure.** Real networks, firewalls, NAT, hosting providers
  and power loss at a real site are not simulated.
- **Independent verification.** The same author writes the scenario and the
  assertion. An external verifier must reproduce the evidence independently.
- **Production authorization.** No scenario can substitute for the founder's
  signed decisions, the frozen manifest digest or the GO statement.
- **Value-bearing behaviour.** Balances are synthetic. No funds move.

A later public or private testnet smoke test is the next step for the
"does the already-passing package work on real independent machines" question.
It is optional and separate, and it is not authorization to activate a network.

## 5. Adding a scenario

1. Add a `Scenario(...)` entry to `scripts/sim/matrix.py` with `intent`,
   `proves`, `cannot_prove` and at least one assertion beyond `exit==0`.
2. Prefer an existing test or script over a new one; the matrix is an index and
   an evidence collector, not a second test suite.
3. Run `--only <id> --strict` and confirm the assertions fail when the check is
   removed.
4. Record the evidence and add a row here and to the campaign register.
