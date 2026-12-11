# Production signer design and custody gate

Status: interface and guard implemented and locally tested. Hardware integration
is not implemented. The file signer remains dev-only. This document does not
claim that a production signer exists.

## What is implemented

`node/internal/signer` defines a narrow key boundary:

```go
type Signer interface {
    PublicKey() (ed25519.PublicKey, error)
    Sign(msg []byte) ([]byte, error)
    Mode() string
}
```

An HSM, KMS or remote signer adapter implements this interface without importing
CometBFT. `Guard` wraps a `Signer` with a persisted `(height, round, step)`
watermark and a two-phase reservation:

1. For a new watermark, write a reservation containing the watermark and the
   SHA-256 of the exact sign bytes. fsync the file and the parent directory.
2. Ask the key to sign.
3. Write the signature into the state file, fsync, then release the signature to
   the caller.

The state file contains no private key material. It is written atomically with
mode `0600`, and the guard refuses symlinks, non-regular files, unknown schema
versions, another chain ID, or another public key. The guard also holds an
exclusive `<state>.lock` file, so two signer processes cannot share one
watermark. A lock left by a crash fails closed; remove it only after confirming
that no signer process is running.

Crash matrix:

| Crash point | Restart behaviour |
| --- | --- |
| Before reservation is durable | No record; the request can be retried normally. |
| After reservation, before signing | Same payload at the same watermark is allowed and signed. A different payload at that watermark is refused. |
| After signing, before signature is durable | Same payload is re-signed (ed25519 is deterministic) and the same signature is returned. A different payload is refused. |
| After signature is durable | Retry returns the stored signature without touching the key. |

Requests below the persisted watermark fail closed. Requests above it are
accepted and move the watermark forward. `PrivValidator` adapts the guard to
CometBFT's `types.PrivValidator` and signs the canonical vote and proposal bytes
produced by CometBFT.

## What is not implemented

- No HSM, KMS, TPM or remote-signer integration is implemented. The `Signer`
  interface is the integration point; wiring it to real hardware is an external
  gate.
- The file signer is labelled `file-dev-only`. It loads a plaintext
  `priv_validator_key.json`, holds the key in process memory, and trusts the
  host. It must not hold mainnet value.
- There is no on-chain validator key rotation transaction. Rotating a consensus
  key today requires an approved staking change or a coordinated validator
  update. Treat rotation as a founder/engineering decision, not a supported
  ceremony.
- A rollback of the signer state file (for example restoring a VM snapshot)
  rolls the watermark back and defeats the guard. Only an HSM with internal
  monotonic state, or an independently stored append-only record, removes that
  risk. Until then, operators must not restore a signer host from a snapshot and
  must verify the watermark before starting.

## Running the guarded remote signer (devnet only)

The node exposes CometBFT's `priv_validator_laddr`; the signer process dials it
and answers signing requests. The connection uses CometBFT's secret connection.
The file signer refuses any chain ID that does not start with `svc-local-`, so a
mainnet or testnet chain cannot accidentally use the dev-only key path.

Node `config.toml`:

```toml
priv_validator_laddr = "tcp://127.0.0.1:26659"
```

Signer host:

```bash
svc-node signer serve \
  --node tcp://127.0.0.1:26659 \
  --chain-id svc-local-example-1 \
  --key /secure/path/priv_validator_key.json \
  --state /secure/path/signer-state.json
```

Validate configuration without signing:

```bash
svc-node signer serve ... --dry-run
```

Inspect the watermark without opening the key:

```bash
svc-node signer status --state /secure/path/signer-state.json
```

The status output is non-secret. Alert when `reserved` is true and
`signature_present` is false for longer than one signing attempt: it means a
reservation exists but no signature was durably recorded.

## Key custody ceremony (template, not yet approved)

This is a template for the founder and operators. It is not an approved
procedure and it has not been rehearsed.

1. Generate the consensus key on a dedicated, network-isolated host with a
   trusted operating system image. Record the tool version and the public key.
2. Create three sealed backups on separate media, held by separate people.
   Record serial numbers and storage locations. Never photograph or paste the
   key into chat, tickets or logs.
3. Rehearse restore on a spare host and compare the public key. Destroy the
   rehearsal copy.
4. Store the signer watermark on a medium that is not part of routine VM
   snapshots. Record its height after every signing session.
5. Before starting a signer, verify that the watermark height is not below the
   last height the node observed. If it is, stop and escalate; do not start.
6. Decommission by stopping the signer, archiving the public key and watermark,
   and destroying every private key copy under a witnessed procedure.

Founder decisions still required: custody model, number of backups, holders,
storage locations, restore rehearsal cadence, rotation policy and the approved
hardware. These are listed in `docs/DECISION-REGISTER.md`; none are decided by
this code.

## Tests

Local, offline:

```bash
cd node
go test ./internal/signer -count=1 -v
```

Covered: signature verification, idempotent retry, equivocation refusal,
watermark regression, crash recovery from a reservation, corrupt state, chain
and key mismatch, file permission enforcement, exclusive state locking,
concurrent same-watermark requests, symlink refusal, and CometBFT vote/proposal
adapters.

The guard verifies the signature returned by the `Signer` against the exact
sign bytes and the configured public key before it persists or releases it. It
also verifies a stored signature before returning it after a retry. A signer
adapter that returns a well-formed but invalid signature therefore fails closed
instead of poisoning the watermark. `FileSigner.Close` zeroes the in-memory
private key on a clean signer shutdown; this is best-effort and does not replace
an HSM.
