# SVC light-client header verification

Status: implemented and live-tested for private/disposable `svc-local-*`
chains. Weak-subjectivity policy is **not** decided; it remains a founder
decision (D13).

## What it does

`svc-node light verify` verifies a CometBFT header chain from a checkpoint
whose file hash you pin out of band.

1. Loads the checkpoint and checks its file SHA-256 against `--checkpoint-sha256`.
2. Optionally checks a local genesis file against the checkpoint's
   `genesis_sha256`.
3. Fetches the trusted light block at the checkpoint height and proves it
   matches the checkpoint: height, block hash, app hash, validator-set hash and
   timestamp.
4. Rejects an expired checkpoint under the caller-supplied trusting period and
   a checkpoint older than `--checkpoint-max-age` or created in the future.
5. If `--publisher-threshold` is set, requires that many distinct trusted
   publisher signatures over the canonical checkpoint hash. Publisher keys are
   supplied out of band with `--publisher-keys`; signatures come from
   `--checkpoint-signatures`.
6. Verifies the target header:
   - `adjacent` for target = checkpoint + 1 (`light.VerifyAdjacent`);
   - `full-chain` for every header from checkpoint + 1 to target
     (`light.VerifyAdjacent` per step, capped by `--max-headers`);
   - `non-adjacent` for one jump (`light.VerifyNonAdjacent`, using the
     caller-supplied trust level, which must be at least 1/3);
7. Prints text or JSON (`--json`) with the verified heights, hashes, mode,
   header count, checkpoint maximum age and publisher threshold.

## What it does not do

- It does not create trust. A checkpoint is public data; trust comes from
  distributing its hash out of band and pinning it.
- It does not choose a weak-subjectivity period, trust level, checkpoint
  maximum age or publisher set. There are no defaults: `--trusting-period`,
  `--trust-numerator`, `--trust-denominator` and `--checkpoint-max-age` are
  required and recorded in the result. The trust level must be at least 1/3.
  SVC has no founder-approved values yet (D13).
- It does not verify a public testnet or mainnet. Only `svc-local-*` chain IDs
  are accepted; `svc-mainnet-*` and `svc-testnet-*` are refused.
- It does not store light-client state or serve proofs to other processes.

## Usage

```bash
# Create a checkpoint from a running local chain (existing command).
svc-node checkpoint create \
  --rpc http://127.0.0.1:27607 --chain-id svc-local-devnet-1 \
  --genesis /tmp/svc/genesis.json --height 5 --out /tmp/checkpoint.json

# Pin the file hash out of band, then verify.
CP_SHA=$(sha256sum /tmp/checkpoint.json | cut -d' ' -f1)
svc-node light verify \
  --checkpoint /tmp/checkpoint.json --checkpoint-sha256 "$CP_SHA" \
  --rpc http://127.0.0.1:27607 \
  --trusting-period 24h --trust-numerator 1 --trust-denominator 3 \
  --checkpoint-max-age 168h \
  --target-height 10 --json

# Full header chain instead of one non-adjacent jump.
svc-node light verify ... --full-chain --max-headers 1000

# Also pin a local genesis file.
svc-node light verify ... --genesis /tmp/svc/genesis.json

# Require two independent publisher signatures.
svc-node light verify ... \
  --publisher-threshold 2 \
  --publisher-keys "pub-a=$PUB_A_BASE64,pub-b=$PUB_B_BASE64" \
  --checkpoint-signatures /tmp/checkpoint-signatures.json
```

The signatures file is JSON: `{"signatures":[{"key_id":"pub-a","signature":"<base64>"}]}`.

Flags:

| Flag | Meaning |
|---|---|
| `--checkpoint` | Checkpoint JSON file (required) |
| `--checkpoint-sha256` | Pinned file hash (required, no default) |
| `--rpc` | CometBFT RPC endpoint (required) |
| `--trusting-period` | Weak-subjectivity period (required, > 0, no default) |
| `--trust-numerator` | Trust threshold numerator (required, > 0, no default) |
| `--trust-denominator` | Trust threshold denominator (required, > numerator, no default) |
| `--checkpoint-max-age` | Maximum checkpoint age, e.g. `168h` (required, > 0, no default) |
| `--publisher-threshold` | Minimum distinct trusted publisher signatures (default 0, disabled) |
| `--publisher-keys` | Comma-separated `keyid=base64-ed25519-pubkey` trust anchors |
| `--checkpoint-signatures` | JSON file with detached publisher signatures; requires a positive `--publisher-threshold` |
| `--target-height` | Target height, default latest |
| `--full-chain` | Verify every header instead of one jump |
| `--max-headers` | Full-chain resource cap, default 1000 |
| `--max-clock-drift` | Allowed future drift, default 10s |
| `--genesis` | Optional genesis file to pin |
| `--timeout` | Overall timeout, default 60s |
| `--json` | Machine-readable output |

## Trust model

The checkpoint hash is the root of trust. If an attacker can change both the
checkpoint file and the pinned hash you use, verification proves nothing. The
trusting period bounds how long a checkpoint remains acceptable; a short period
is safer but needs more frequent out-of-band distribution. The exact period,
the trust level and the distribution method are unresolved founder decisions
(D13). Do not describe a passing verification as a production security
guarantee.

## Evidence

`docs/evidence/2026-12-09-light-client/` records a live 4-validator loopback
run covering:

- checkpoint creation and pinning;
- non-adjacent, full-chain and adjacent verification;
- wrong pin, tampered block hash, expired trust and weak-trust rejection;
- mainnet and public-testnet chain-ID refusal.

`docs/evidence/2026-12-12-light-client/summary.json` repeats the live run after
the freshness and publisher-policy change and adds a stale-checkpoint rejection
check. All 13 checks pass.

The run is single-host and local-only. It does not validate multi-host
operation or a public network.

## Limits

- CometBFT v0.38.27 light verification with an explicit caller-supplied trust
  level of at least 1/3.
- The RPC provider is trusted for availability, not for truth: signatures and
  hashes are checked locally.
- No HSM or remote-signer involvement; no key is read by this command.
