# tx recipient confirmation

Date: 2026-12-14. Branch: `feat/tx-recipient-confirmation-2026-12-14`.
Evidence class: `REPO`.

## Gap

`F1-D3-2026-12-13` keeps the `svc` + 40 hex address format and requires
off-chain safeguards. `svc-wallet` implemented them; the command that signs
value transfers did not.

An SVC address has no checksum and no network prefix, so a mistyped address is a
valid address and a devnet address is a valid mainnet address. `svc-node tx
transfer --to svcdeadbeef` was accepted by the client and rejected only by the
node, after signing, and the destination was never printed.

## Change

| Path | Before | After |
|---|---|---|
| `tx transfer` / `tx claim` recipient | whatever `--to` held, signed unseen | non-canonical `--to` refused before the key is loaded |
| destination display | none | full address, display-only fingerprint and chain ID on stderr before signing |
| `--expect-to` | did not exist | compares the full 43-character address, fails closed with both fingerprints |

The node-side `CodeInvalidFormat` check for a bad recipient is unchanged, so
this is defence in depth. `--expect-to` is optional; existing commands behave
the same except for the stderr banner, and stdout JSON is untouched.

## Tests

| Test | Asserts |
|---|---|
| `TestTxRejectsNonCanonicalRecipient` | short, uppercase and wrong-prefix recipients are refused, nothing broadcast |
| `TestTxRefusesMismatchedExpectTo` | refusal names both fingerprints, nothing broadcast |
| `TestTxAcceptsMatchingExpectTo` | exactly one broadcast |
| `TestTxPrintsTheDestinationBeforeSigning` | stderr carries the full address, fingerprint, chain ID and the network caveat |
| `TestTransferRejectsMalformedRecipient` (`internal/ledger`) | the node still rejects a malformed recipient with `CodeInvalidFormat` on a correctly signed transfer |

`checks.txt` section 2 removes the `confirmRecipient` call and shows the three
client tests failing, so they are not vacuous.

## Harness impact

`scripts/devnet/run_devnet.py` case `C6_invalid_transaction_rejection` sent
`--to svcdeadbeef` and expected node code 1. The client now refuses first, so
the case asserts the refusal names the reason and that the treasury balance did
not move, and the node-side check moved to
`TestTransferRejectsMalformedRecipient`. The first CI run of this branch failed
exactly there; the harness change is in the same PR.

## Non-claims

- `REPO` evidence only. No address-format decision, no policy change, no
  network started, no funds moved.
- The fingerprint is a display aid, not a checksum. This does not close F1: the
  founder-only items (production keys, custodians, network ID, genesis) remain.
