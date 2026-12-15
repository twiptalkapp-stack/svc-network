# SVC Wallet Address Lifecycle

Status: protocol-side wallet library and CLI implemented and tested. This does
not modify the Siviio app, does not activate a network, and does not claim that
send/receive works end-to-end.

## Root cause of the missing address

The SVC Network repository had no wallet implementation. It contained node
account-key generation (`svc-node keys generate`) and the canonical address
derivation used by the ledger, but no user wallet lifecycle: no encrypted
keystore, no import/export, no backup/restore, no empty/locked/wrong-network
states and no UI-facing public-information contract. The Siviio wallet is a
separate product and is not in this workspace, so its UI cannot be inspected or
changed here. The reported "no addresses" state is consistent with the app
lacking an SVC address-derivation and keystore flow, not with a chain-side
address being absent.

This workstream adds the protocol-side implementation the wallet needs. It does
not fabricate an address, display a balance, or claim that the Siviio screen is
fixed. Integration must consume this canonical format and must not reimplement
address derivation differently.

## Canonical address format

The current protocol derives an account address as:

```
address = "svc" + lowercase_hex( SHA-256(ed25519_public_key)[:20] )
```

It is 43 characters: `svc` plus 40 lowercase hex characters. The same
derivation is used by `node/internal/keys`, `node/internal/ledger` and
`node/internal/wallet`. Addresses are protocol-level and therefore
network-independent: the same key produces the same address on a devnet,
private testnet or mainnet.

The protocol does not define a per-network prefix, checksum or mnemonic
standard today. The `svc` prefix is global, not a Mainnet/testnet marker. The
same public key therefore produces the same address on a devnet, private
testnet or Mainnet. The approved Mainnet chain ID `svc-mainnet-1` does not
change address derivation.

Address validation is shape-only: exactly 43 characters, the `svc` prefix and
40 lowercase hex characters. There is no checksum, so a mistyped address can
still be shape-valid. The genesis allocation list and the keystore AAD are the
authoritative bindings, not a checksum.

Changing the prefix, adding a checksum or adopting a mnemonic standard is a
protocol decision (see D7/D8/D9) and must not be invented by a wallet
implementation. The wallet therefore binds the *keystore* to a network and
chain ID, while leaving the address format canonical.

**Unresolved risk (2026-12-13):** the network-independent, no-checksum format is
retained. Founder decision `F1-D3-2026-12-13` (Option A) accepted the retained
residual risk after the protocol review and approved off-chain safeguards:
a display-only visual fingerprint, full-address confirmation, an active-network
banner and independently verified allocation addresses. The risk is not
eliminated by the encoding, and the safeguards must be implemented and verified
before production use. F1 decision 1 does not approve a format change, and no
checksum, per-network prefix or encoding change may be added by wallet or
application code. See
`docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.

## Public-key-only derivation and allocation preflight

The following commands accept only public keys or public addresses. They never
create a keystore, private key, seed phrase, genesis, signature or network
authorization:

```bash
# Derive one canonical address from a base64 ed25519 public key.
svc-wallet derive --public-key "11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo="

# Validate one address's shape.
svc-wallet validate-address --address svc21fe31dfa154a261626bf854046fd2271b7bed4b

# Derive and validate the four genesis allocation addresses.
svc-wallet allocation-preflight \
  --treasury-public-key "<base64>" \
  --founder-public-key "<base64>" \
  --founders-public-key "<base64>" \
  --participation-public-key "<base64>"
```

`allocation-preflight` checks the fixed totals, kinds, tranche counts, unique
addresses, canonical shape and the governance-escrow exclusion through
`ledger.ValidateAllocationSet`. It is a dry run with a synthetic timestamp; it
does not build or approve a genesis. The four allocations are:

| ID | Total (base units) | SVC | Kind | Tranches |
|---|---|---|---|---|
| `treasury` | `50000000000000000` | 500,000,000 | liquid | 0 |
| `founder` | `250000000000000000` | 2,500,000,000 | vesting | 48 |
| `founders` | `50000000000000000` | 500,000,000 | vesting | 24 |
| `participation` | `650000000000000000` | 6,500,000,000 | locked | 0 |

The four addresses must be distinct and must not equal the governance escrow
address. The current ledger does not reject the governance burn address as an
allocation address; do not use it.

## Address safeguards (F1 decision 3)

`F1-D3-2026-12-13` retains the address format and requires four off-chain
safeguards. The wallet implements the tooling parts. None of them changes the
address format, validation, consensus or genesis.

| Safeguard | Tooling |
|---|---|
| Display-only fingerprint | `derive`, `validate-address` and `allocation-preflight` print `fingerprint`: the first 4 bytes of `SHA-256("svc-address-fingerprint-v1|" + address)` as `xxxx-xxxx`. It is a second, domain-separated hash. It is never part of the address, never parsed by validation and never signed. |
| Full-address confirmation | `validate-address --expect ADDR`, `allocation-preflight --expect-<id>-address ADDR` and `svc-node tx transfer/claim --expect-to ADDR` compare the full 43-character address. A mismatch fails closed with both addresses and both fingerprints in the error. `svc-node tx stake-create/delegate/undelegate/unjail --expect-validator ADDR` applies the same rule to the 40-hex consensus address. |
| Active-network banner | `derive`, `validate-address`, `allocation-preflight`, `address` and `verify` print `network_banner`. For a keystore-bound command it names the keystore network and chain ID; for a public-key-only command it states that no network is bound. |
| Independently verified allocation addresses | `allocation-preflight` prints the full address and fingerprint for each of the four allocations, plus `allocation_digest` (sha256 over the ID, address, total, kind and tranche count in sorted ID order) so two independent operators can compare one value. `--genesis FILE` additionally requires the derived set to match the genesis allocation allowlist byte-for-byte and to fund no other allocation, and reports the genesis chain ID, network ID, profile and file SHA-256. A mismatch fails closed with both addresses and both fingerprints. |

The fingerprint is a display aid, not a checksum. A wrong address has a
different fingerprint with high probability, but the fingerprint never makes a
wrong address invalid. Never truncate the address to the fingerprint, and never
parse or store the fingerprint as address material.

Example:

```bash
svc-wallet validate-address \
  --address "$ADDRESS" \
  --expect "$RECORDED_ALLOCATION_ADDRESS"

svc-wallet allocation-preflight \
  --treasury-public-key "<base64>" --founder-public-key "<base64>" \
  --founders-public-key "<base64>" --participation-public-key "<base64>" \
  --expect-treasury-address "$TREASURY_ADDRESS"
```

## Mainnet compatibility and remaining gap

Mainnet addresses use the same canonical format. Public-key-only derivation is
therefore Mainnet-compatible, but it is not a Mainnet keystore or a launch
authorization. `svc-wallet create --network mainnet` and any chain ID containing
`mainnet` remain rejected. Production key generation, custody and Mainnet
keystore support are blocked on D8/D9 and the founder-approved ceremony. See
`docs/MAINNET-ALLOCATION-CUSTODY.md`.

The current protocol has no mnemonic, no address checksum, no multisig account
type and no HSM-backed account signer. Those are design gaps, not features this
wallet invents.

## Network separation and mainnet fail-closed

- `svc-wallet create` and `import` accept `--network testnet` only.
- The chain ID must be a private/disposable `svc-local-*` chain. Public
  `svc-testnet-*` IDs are rejected until founder approval.
- A chain ID containing `mainnet` is rejected even on the testnet profile.
- `--network mainnet` returns `mainnet wallets are disabled`. Mainnet remains
  fail-closed; this build creates no mainnet address or keystore.
- A keystore records `network` and `chain_id`. Unlock and status checks reject
  a keystore bound to a different network or chain.
- Never reuse a key across networks unless the protocol explicitly allows it.
  The current address format is network-independent, so the keystore binding is
  the guard against accidental cross-network use.

## Keystore format

The encrypted keystore is JSON with no private-key field:

```json
{
  "type": "svc-wallet-keystore",
  "version": 1,
  "network": "testnet",
  "chain_id": "svc-local-example-1",
  "address": "svc...",
  "public_key": "<base64 ed25519 public key>",
  "created_at": "2026-12-09T00:00:00Z",
  "crypto": {
    "cipher": "aes-256-gcm",
    "kdf": "scrypt",
    "kdf_params": {"n": 32768, "r": 8, "p": 1, "salt": "<base64>"},
    "nonce": "<base64>",
    "ciphertext": "<base64>"
  }
}
```

- Keys are generated locally with `crypto/rand` ed25519.
- The 64-byte private key is encrypted with AES-256-GCM.
- The passphrase key is derived with scrypt (N=32768, r=8, p=1, 32-byte key).
- The public fields are authenticated as AAD, so changing the address, network,
  chain ID or public key breaks decryption.
- Files are written with mode 0600 and `O_EXCL`; existing keystores are never
  overwritten. On Unix, group/other-readable files are rejected.
- The passphrase is read from `SVC_WALLET_PASSPHRASE` or prompted on a terminal.
  It is never accepted on the command line and never printed.

## CLI

Build:

```bash
cd node
go build -trimpath -o ../bin/svc-wallet ./cmd/svc-wallet
```

Create a private-testnet wallet:

```bash
export SVC_WALLET_PASSPHRASE='use-a-long-unique-passphrase'
svc-wallet create --out ~/.svc/wallet-testnet.json \
  --network testnet --chain-id svc-local-example-1
```

Inspect public data (no passphrase):

```bash
svc-wallet inspect --key ~/.svc/wallet-testnet.json
svc-wallet status  --key ~/.svc/wallet-testnet.json \
  --network testnet --chain-id svc-local-example-1
```

Unlock and print the receive address:

```bash
svc-wallet address --key ~/.svc/wallet-testnet.json \
  --network testnet --chain-id svc-local-example-1
```

Import a legacy `svc-node keys generate` key:

```bash
svc-wallet import --key legacy-key.json --out ~/.svc/wallet-testnet.json \
  --network testnet --chain-id svc-local-example-1
```

Backup and restore the encrypted keystore (no decryption):

```bash
svc-wallet backup  --key ~/.svc/wallet-testnet.json --out /media/offline/wallet-backup.json
svc-wallet restore --key /media/offline/wallet-backup.json --out ~/.svc/wallet-testnet.json
```

Verify structure, and decrypt when a passphrase is available:

```bash
svc-wallet verify --key ~/.svc/wallet-testnet.json \
  --network testnet --chain-id svc-local-example-1
```

## UI state contract

`wallet.Inspect` and `wallet.Unlock` expose these states for an empty/loading
and error UI:

| State | Meaning | UI action |
|---|---|---|
| `empty` | No keystore at the path. | Show create/import. Never show a fabricated address. |
| `locked` | Valid public keystore, passphrase not entered. | Show unlock. Public address may be displayed only after an explicit reveal. |
| `ready` | Passphrase verified and key decrypted. | Show receive address and copy action. |
| `wrong_network` | Keystore network or chain ID does not match the selected profile. | Refuse to show/use it; offer the correct profile or import. |
| `corrupt` | File unreadable, malformed, tampered or permission-unsafe. | Show an error and backup/restore guidance. Never fall back to another key. |

There is no loading state in the local library because reading a small local
file is synchronous. A UI should render its own loading indicator while reading
or prompting, then render exactly one of the states above.

## Security rules

- Private keys, passphrases and decrypted key bytes never leave the device.
- The CLI never prints private key material; tests assert that serialized
  keystores and public info contain no private key.
- Never put a keystore in git, logs, crash reports, analytics, a server, a
  genesis file or a repository.
- Back up the encrypted keystore and keep the passphrase separately. Losing
  either makes the key unrecoverable; there is no seed phrase in the current
  protocol.
- Do not display a balance or enable send/receive until an end-to-end
  transaction path is tested against a real node and account state.

## Tests

```bash
cd node
go test ./internal/wallet/... ./cmd/svc-wallet/... -count=1
go test ./internal/wallet/... ./cmd/svc-wallet/... -race -count=1
```

Covered: canonical address agreement with the ledger/node, public-key-only
derivation, malformed public-key and address rejection, the four-allocation
preflight against `ledger.ValidateAllocationSet`, duplicate and escrow address
rejection, create/decrypt, wrong passphrase, wrong network, wrong chain ID,
mainnet refusal, public testnet chain-ID refusal, AAD and ciphertext tamper
detection, 0600 permissions, no-overwrite, legacy import, encrypted
backup/restore, UI state transitions, and absence of private-key material in
serialized output.
