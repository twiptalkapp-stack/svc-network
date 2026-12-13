# Trusted Checkpoints for Light Clients

Status: local checkpoint creation and verification implemented and tested
against a live four-process devnet. This is **not** an official checkpoint and
does not publish a chain ID, genesis, seed or public testnet. The Siviio app's
light-client screen is a separate product and is not modified here.

## What a checkpoint is

A checkpoint is a public statement that a specific block at a specific height
has a specific block hash, app hash and validator-set hash, under a specific
genesis hash and chain ID:

```json
{
  "schema_version": 1,
  "chain_id": "svc-local-example-1",
  "height": 42,
  "block_hash": "...",
  "app_hash": "...",
  "validator_set_hash": "...",
  "timestamp": "2026-12-09T07:00:00.123456789Z",
  "genesis_sha256": "...",
  "source_rpc": "http://127.0.0.1:26657",
  "created_at": "2026-12-09T07:00:01Z"
}
```

`checkpoint_hash` is the SHA-256 of the canonical compact JSON. A light client
must receive this hash through a trusted out-of-band channel and pin it. A
checkpoint fetched from the same RPC endpoint it is meant to protect is not a
trust anchor.

## Commands

Create a checkpoint from a running local chain:

```bash
svc-node checkpoint create \
  --rpc tcp://127.0.0.1:26657 \
  --chain-id svc-local-example-1 \
  --genesis ./genesis.json \
  --out ./checkpoint.json
```

Verify the checkpoint against a live node and the genesis file:

```bash
svc-node checkpoint verify \
  --file ./checkpoint.json \
  --rpc tcp://127.0.0.1:26657 \
  --genesis ./genesis.json
```

Inspect or hash without a network:

```bash
svc-node checkpoint inspect --file ./checkpoint.json
svc-node checkpoint hash    --file ./checkpoint.json
```

Only `svc-local-*` chain IDs are accepted in this build. Mainnet and public
testnet IDs are rejected until official parameters are approved.

## What verification proves

`checkpoint verify` proves that the live node's commit at the checkpoint height
matches the checkpoint's chain ID, height, block hash, app hash, validator-set
hash, timestamp and genesis SHA-256. It does **not** prove that the checkpoint
was produced by an honest majority, and it does not implement the full CometBFT
light-client header chain or weak-subjectivity logic. It is a bootstrap and
consistency check.

## Evidence

The local four-process bootstrap test creates a checkpoint at the latest height,
verifies it, prints its hash, then tampers with `block_hash` and confirms that
verification fails:

```bash
scripts/laptop/test-local-bootstrap.sh
```

The output is captured in `docs/evidence/2026-12-09-local-checkpoint/`.

## Remaining work

- A real light-client verifier that follows the CometBFT skipping/header chain
  from a pinned checkpoint. The current `svc-node light verify` path does this
  for local chains.
- Weak-subjectivity period and checkpoint freshness policy (D13). The verifier
  now requires an explicit maximum age and supports a publisher threshold with
  detached Ed25519 signatures, but no period, freshness value, publisher key or
  custody model is approved. Options and the exact founder approval are in
  `docs/MAINNET-GO-DECISION-PACKAGES.md`.
- Signed checkpoint distribution and a trusted publisher key. The verification
  and signing primitives exist; distribution, key custody and an independent
  publisher do not.
- A Siviio-side consumer of this format. That is separate product work and is
  outside this repository.

## Trust-policy evidence

`docs/evidence/2026-12-12-light-client/summary.json` records a live local run
with an explicit checkpoint maximum age and adversarial checks for stale
checkpoints, wrong pins, tampered blocks, expired trust, weak trust and
mainnet/public-testnet chain IDs.
