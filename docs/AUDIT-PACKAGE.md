# Independent security review package

Status: prepared locally. No auditor is engaged, no independent review has
happened, and no source, secret or evidence has been transmitted to anyone.
This is a checklist and a local packaging procedure for the founder to use
later.

## Scope for a reviewer

In scope:

- `node/internal/ledger`: balances, allocations, vesting, transactions, nonces,
  supply invariants, staking registry, delegation, unbonding, rewards, downtime,
  double-sign evidence, slashing, jailing and tombstones.
- `node/internal/app`: ABCI lifecycle, transaction decoding, evidence and
  downtime processing, commit and reload.
- `node/internal/genesis` and `node/internal/mainnet`: genesis assembly and the
  fail-closed mainnet manifest.
- `node/internal/signer`: the signer boundary, watermark guard, crash recovery
  and CometBFT `privval` adapter. Hardware integration is out of scope because it
  does not exist.
- `node/internal/home`: generated CometBFT configuration and local-only guards.
- `node/cmd/svc-node`: state migration/restore, signer and manifest commands.
- `scripts/multihost` and `scripts/ops`: harness, evidence verifier and monitor.
- The protocol rules documented in `docs/POS-STAKING.md`, `docs/NETWORKS.md`,
  `docs/PRODUCTION-SIGNER.md`, `docs/MAINNET-MANIFEST.md`,
  `docs/UPGRADE-ROLLBACK.md` and `docs/ABUSE-RESISTANCE.md`.

Out of scope:

- CometBFT itself. Pin the module version from `node/go.mod` and review it
  separately if needed.
- The Windows supervisor and packaging, unless the founder includes them.
- Any production HSM, KMS or remote-signer implementation; none exists.
- Mainnet economics, governance, network ID, genesis time (the chain ID
  `svc-mainnet-1` is approved), validator identities, seeds and activation.
  These are open founder decisions, not code.

## Threat model

Assets: validator signing keys, founder allocation keys, treasury and
participation balances, chain liveness and safety, genesis integrity, state
files, signing watermark and operator hosts.

Adversaries: a remote unauthenticated peer, a malicious validator, a compromised
operator laptop, a rollback of a signer host, a malicious transaction sender, a
supply-chain attacker in the build, and an operator who makes a mistake during
upgrade or restore.

Trust boundaries:

- the ABCI app trusts CometBFT for consensus ordering but validates every
  transaction and every evidence item itself;
- the signer trusts the guard state file, not the caller;
- the mainnet manifest trusts nothing until the founder trust set verifies the
  digest;
- the harness trusts SSH host keys and records every transfer hash;
- no component trusts a remote configuration source.

## Invariants to check

1. Total supply never exceeds 10,000,000,000 SVC and equals the sum of account
   balances, locked participation and unclaimed vesting.
2. Allocation IDs, totals, kinds, tranche counts and addresses are exactly the
   approved set; no allocation can be added or resized by a transaction.
3. A transaction is bound to the chain ID, signed by the sender, uses the exact
   account nonce, pays the approved fee policy and cannot spend more than the
   liquid balance or claimable vesting amount.
4. Staking cannot be enabled without explicit, complete parameters; no default
   economic value exists.
5. A validator cannot evade slashing by unbonding after an infraction: evidence
   reaches unbonding entries created at or after the infraction height, and the
   evidence window never exceeds the unbonding period.
6. Evidence is rejected if it is from the future, older than the approved
   window, for an unknown validator, or already recorded; a rejected item cannot
   mask a valid one.
7. A jailed or tombstoned validator cannot re-enter the active set without the
   approved unjail path, and a tombstoned validator can never re-enter.
8. The active set, voting power, rewards and slashing use the same bonded stake
   accounting.
9. The signer never signs two different payloads at the same height, round and
   step, including across a crash; it fails closed on a watermark regression.
10. A state migration is deterministic, validated before write, backed up and
    atomic; a failed migration leaves the original untouched.
11. A mainnet manifest with any placeholder, missing decision or unsigned
    authorization fails validation; the devnet startup refusal is unchanged.

## Architecture in one page

```
operator / wallet
      |
      v
CometBFT RPC (loopback) --> mempool --> ABCI CheckTx --> ledger.Validate
      |                                      |
      | consensus (BFT)                      v
      +--> ABCI FinalizeBlock --> ledger.Execute, staking, evidence, downtime
      |                                      |
      |                                      v
      +--> ABCI Commit --> state.json (atomic, schema v2)
      |
      +--> priv_validator_laddr --> svc-node signer (guard + file/HSM interface)
```

Genesis is built from public validator keys and approved allocations. The
mainnet manifest is a separate, signed decision package. It does not create a
genesis or start a network.

## Test and evidence index

| Area | Command | Evidence |
|---|---|---|
| Full Go suite | `cd node && go test ./... -count=1` | local pass |
| Race, signer | `cd node && go test ./internal/signer -race -count=1` | local pass |
| Slashing/evidence | `cd node && go test ./internal/ledger -run 'Slash|Evidence|Unbonding' -v` | local pass |
| Migration/restore | `cd node && go test ./internal/ledger -run 'Migrate|Restore' -v` | local pass |
| Mainnet manifest | `cd node && go test ./internal/mainnet -v` | local pass |
| Repo safety | `bash scripts/check-repo-safety.sh` | pass |
| Multihost evidence | `python3 scripts/multihost/verify_evidence.py --evidence ... --expect-validators 6` | prepared; no physical run |
| Devnet integration | `python3 scripts/devnet/run_devnet.py ...` | historical local evidence |
| Six-laptop run | `docs/SIX-VALIDATOR-LAN-RUNBOOK.md` | not executed |

## Known limitations and questions for a reviewer

1. Is the evidence age check plus unbonding creation height sufficient to make
   undelegate-before-evidence unprofitable for every admissible evidence path?
2. Can a validator re-enter the active set with a stale or duplicated evidence
   record, or after a jail expiry that should have been a tombstone?
3. Does reward accounting conserve supply under delegation, commission,
   slashing and unbonding at the same height?
4. Can a crafted transaction or memo cause unbounded allocation before the size
   check, or a divergent error path between `CheckTx` and `FinalizeBlock`?
5. Does the signer guard remain safe if the state file is copied, truncated,
   replaced by a symlink, or restored from a snapshot?
6. Is the v1 to v2 migration's height-1 default acceptable only while staking
   is disabled? What is the safe production procedure?
7. Does the mainnet manifest digest cover every field that matters, and can a
   founder signature be replayed on a different manifest or decision?
8. Are the devnet-only P2P settings (`allow_duplicate_ip`, non-strict address
   book, PEX) fully excluded from any production path?
9. What monitoring is missing for equivocation, partition, disk-full and
   signer-watermark anomalies?
10. Which founder decisions (D2-D5, D7-D12; the D7 chain ID is already
    approved) must be fixed before a reviewer can assess economic security
    rather than mechanics?

## Building the package locally

```bash
bash scripts/audit/make-audit-package.sh /tmp/svc-audit.tar.gz
sha256sum /tmp/svc-audit.tar.gz
```

The script:

- runs the repository safety check;
- refuses if a tracked file looks like a private key or secret;
- exports tracked files only, so node homes, build outputs, local state and
  untracked evidence are excluded;
- adds `AUDIT-PACKAGE-MANIFEST.txt` with the commit, Go version, timestamp and a
  SHA-256 for every file;
- writes the archive locally and prints its SHA-256.

It does not upload, email or transmit the package. Sending it to a reviewer is a
founder decision and requires explicit consent. A paid audit is out of scope for
this task.

## Engagement status

- Auditor engaged: **no**
- Independent review performed: **no**
- Secrets or source transmitted: **no**
- Paid service used: **no**
