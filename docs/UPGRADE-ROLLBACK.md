# Upgrade and rollback safety

Status: versioned state migration and a validated backup-copy command exist and
are locally tested. A full node upgrade has not been performed. Rollback of
consensus state is not always possible; this document separates what can be
restored from what cannot.

## Versioned state

The persisted app state carries `schema_version`. Current version: `2`.
Version 2 added `creation_height` to unbonding entries so evidence can slash
stake that left the bonded set after the infraction.

`svc-node state migrate`:

1. decodes and checks the source version;
2. refuses unknown versions and unknown fields;
3. rewrites the document deterministically;
4. decodes the result with strict field checking and runs `CheckInvariants`;
5. writes the original to a new `.v<from>.bak` file that is never overwritten;
6. replaces the live file through an atomic rename with an fsync of the file and
   directory.

A failed migration leaves the original untouched. The command refuses to run if
the state is already current.

```bash
svc-node state verify --file ~/.svc/node1/data/state.json
svc-node state migrate --file ~/.svc/node1/data/state.json
svc-node state verify --file ~/.svc/node1/data/state.json
```

`state verify` prints the schema version, source schema version, whether the
document is migratable, height, chain ID and app hash. Record these values
before and after the upgrade.

## Pre-upgrade checklist

- [ ] Stop the node cleanly and confirm the process is gone.
- [ ] Record the signer watermark: `svc-node signer status --state ...`.
- [ ] Snapshot the **whole node home** (app state, CometBFT block store, WAL,
      config, keys) or use a filesystem snapshot. App state alone is not a
      rollback.
- [ ] Record SHA-256 of the new binary and of the state file.
- [ ] Run `state verify` and `doctor`.
- [ ] Confirm staking is disabled or that the approved migration procedure
      covers live staking. The v1 to v2 migration marks unknown unbonding
      creation heights as height 1, which is conservative but can over-slash
      old stake. Do not run it on live value without an approved plan.

## Forward-fix versus rollback

| Situation | Safe action |
|---|---|
| New binary fails before signing any block | Stop, restore the whole home snapshot, restart the old binary. |
| New binary signed blocks and the chain advanced | Forward-fix. Rolling back the app state alone is inconsistent with the block store and signer watermark. |
| Migration produced an invalid state | The original is untouched; restore from the `.v<from>.bak` copy or the home snapshot. |
| Migration produced a valid but wrong state | Stop. Do not sign. Restore the whole home snapshot only if no validator signed a later height. Otherwise forward-fix and document the loss. |
| Signer watermark advanced past the restore point | Do not restore. A rolled-back signer can double-sign. Keep the watermark and escalate. |

Irreversible boundaries:

- CometBFT block store and WAL can contain blocks later than the app state.
- A validator signature at height H cannot be unsent. The guard prevents a
  second different signature at H, but it cannot make the first one disappear.
- Double-sign evidence, jailing and tombstones are consensus state. Deleting
  them is a safety regression, not a rollback.
- Slashing already applied to balances cannot be reversed without a supply
  change, which requires an approved decision.
- The 64 KiB encoded-transaction limit is a consensus rule. Mixed versions can
  diverge on a block containing a larger transaction, so every validator must
  upgrade together.

## Restore a state backup (copy only)

`state rollback` validates a backup and writes an unchanged copy to a new path.
It never overwrites live state.

```bash
svc-node state rollback \
  --backup ~/.svc/node1/data/state.json.v1.bak \
  --out /tmp/state.restored.json
```

The backup must be current-schema and pass invariants, or previous-schema and
migratable. The command refuses an existing output, the same path, or a corrupt
backup. To use the copy, stop the node, compare hashes, move the live state
aside, move the restored file into place, and start the old binary. Never do
this while the node is running.

## Upgrade procedure (private testnet)

```bash
# 1. Offline build and hash
cd node && go build -trimpath -o /tmp/svc-node-new ./cmd/svc-node
sha256sum /tmp/svc-node-new

# 2. Stop and snapshot
# stop the node, copy the whole home to a new path, record the signer watermark

# 3. Migrate and verify
/tmp/svc-node-new state verify --file "$HOME/.svc/node1/data/state.json"
/tmp/svc-node-new state migrate --file "$HOME/.svc/node1/data/state.json"
/tmp/svc-node-new state verify --file "$HOME/.svc/node1/data/state.json"

# 4. Start and check health, peers, height and app hash
# 5. Record the commands, hashes and output in docs/evidence/<date>/
```

If the node does not reach the previous height or the app hash diverges, stop
and follow the table above. Do not delete the backup or the snapshot.

## Tests

```bash
cd node
go test ./internal/ledger -run 'Migrate|Restore' -count=1 -v
```

Covered: v1 to v2 creation height, current-version byte identity, unknown
version rejection, invalid state rejection, backup creation without overwriting,
existing output refusal, validated restore copy, corrupt backup rejection and
in-place restore refusal.
