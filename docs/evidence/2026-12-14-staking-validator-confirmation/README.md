# staking validator confirmation

Date: 2026-12-14. Branch: `feat/staking-validator-confirmation-2026-12-14`.
Evidence class: `REPO`.

## Gap

PR #120 added the off-chain recipient safeguard to `tx transfer` and `tx claim`.
The staking commands were left as they were: `tx stake-create` signed whatever
`--validator-pubkey` held, and `tx delegate`, `tx undelegate` and `tx unjail`
signed whatever `--validator` held. None of them printed the validator the
transaction would act on.

A consensus address is 40 hex characters with no checksum, so an operator who
pastes one from a chat message cannot tell a typo from a valid address. A
malformed value was also only rejected by the node, after signing.

## Change

| Command | Before | After |
|---|---|---|
| `tx stake-create` | no address printed | the consensus address derived from `--validator-pubkey` is printed with moniker, commission and self bond before signing |
| `tx stake-create` with a malformed `--validator-pubkey` | signed, rejected by the node | refused before the key is loaded |
| `tx delegate` / `tx undelegate` / `tx unjail` | any `--validator`, upper-cased and signed | non-40-hex `--validator` refused before the key is loaded; the upper-case address is printed |
| `--expect-validator ADDR` | did not exist | compares the derived address (`stake-create`) or `--validator`, fails closed with both values |

The node-side checks in `internal/ledger/tx.go` (`ConsensusAddressFromB64`,
`ValidConsensusAddress`) are unchanged, so this is defence in depth. Existing
commands behave the same except for the stderr banner and the earlier refusal of
a value the node would have rejected anyway.

## Tests

| Test | Asserts |
|---|---|
| `TestTxDelegateRejectsMalformedValidator` | `1234`, an `svc` address and `ZZ` are refused, nothing broadcast |
| `TestTxDelegateRefusesMismatchedExpectValidator` | refusal names both addresses, nothing broadcast |
| `TestTxDelegatePrintsTheValidatorBeforeSigning` | lowercase `--validator` is normalised, exactly one broadcast, banner carries the address and the network caveat |
| `TestTxUnjailRejectsMalformedValidator` | `unjail` refuses a malformed address too |
| `TestTxCreateValidatorPrintsTheDerivedConsensusAddress` | offline dry run prints the derived consensus address, moniker, commission and chain ID |
| `TestTxCreateValidatorRefusesMismatchedExpectValidator` | derived address is compared with `--expect-validator` |
| `TestTxCreateValidatorRejectsMalformedPubKey` | a non-base64 pubkey is refused with `--validator-pubkey` in the message |

`checks.txt` section 2 removes the two confirmation calls and shows the tests
failing, so they are not vacuous.

## Non-claims

- `REPO` evidence only. No validator was contacted, no key was generated, no
  network was started and no parameter was chosen.
- This does not decide the validator set, the commission bounds or the self-bond
  floor; those stay with F2.
