# F1 address-format protocol review

Date: 2026-12-13
Code baseline reviewed: `770bf6f` (base of PR #64; address code unchanged by
PR #64). PR #64 head at review time: `bc914c3`.
Status: **engineering review only. F1 remains BLOCKED. This is not a founder
decision, not an independent security audit, and not an approval to change the
address format.**

This review addresses F1 step 2 in
`docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`: "Complete the protocol review of the
network-independent, no-checksum address format and record the risk decision
before production use." It records the engineering analysis and a recommended
risk decision for founder approval. It does not approve a checksum, network
prefix, encoding change, production address, genesis, key or signature.

## 1. Scope

In scope:

- the canonical SVC account-address derivation and validation rules;
- the wallet, key and ledger implementations that must agree on them;
- genesis allocation validation and the governance escrow exclusion;
- the security consequences of a network-independent, no-checksum format;
- off-chain controls that can reduce the risk without a consensus change.

Out of scope and not changed:

- consensus, ledger, staking, genesis, key, supply, vesting, reward, treasury
  or validator policy;
- production keys, genesis, signatures, deployment or activation;
- a new address format, checksum, prefix, mnemonic or multisig account type;
- the 2-of-3 treasury custody validation, which is a separate F1 item.

## 2. Specification under review

The only canonical account-address rule is:

```text
address = "svc" + lowercase_hex( SHA-256(ed25519_public_key)[:20] )
```

Properties:

| Property | Value |
|---|---|
| Prefix | `svc` (global, not a network marker) |
| Hash | SHA-256 over the 32-byte ed25519 public key |
| Truncation | first 20 bytes (160 bits) |
| Encoding | lowercase hexadecimal |
| Total length | 43 characters (`3 + 40`) |
| Network binding | none in the address |
| Checksum | none |
| Case handling | lowercase only; uppercase is rejected |

Reference implementations that must agree:

- `node/internal/wallet/keystore.go:128` (`Address`)
- `node/internal/wallet/address.go:36` (`ValidateAddress`)
- `node/internal/keys/keys.go:44` (`Address`)
- `node/internal/ledger/tx.go:114` (`ValidAddress`)
- `node/internal/ledger/tx.go:126` (`AddressFromPublicKey`)
- `node/internal/ledger/state.go:192` (`ValidateAllocationSet`)

Cross-implementation agreement is already regression-tested in
`node/internal/wallet/address_test.go`:
`TestDeriveAddressMatchesAllDerivations` and
`TestAddressValidationAgreesWithLedger`.

## 3. Findings

### F-1. Derivation is deterministic and consistent

All three derivation paths use SHA-256 over the same 32-byte public key, take
the same first 20 bytes, and prepend `svc`. The wallet test compares
`wallet.Address`, `keys.Address` and `ledger.AddressFromPublicKey` for the same
key. An independent Python implementation of the specification reproduces the
same address for RFC 8032 public test vectors
(`scripts/security/address_format_check.py`).

### F-2. Validation is shape-only

`ValidateAddress` and `ledger.ValidAddress` enforce length, prefix and lowercase
hex only. They do not and cannot detect a mistyped value that is still 43
characters of the right shape. This is the intended behaviour of the current
format, not an implementation defect.

### F-3. 160-bit truncation is acceptable for this use

The truncated digest is 160 bits:

- targeted preimage or second-preimage work is about `2^160`;
- a birthday collision between two independently generated addresses is about
  `2^80`.

Both are far beyond feasible. The relevant risk is not hash collision; it is a
wrong-but-valid address caused by a typo, copy/paste error, compromised display
or social engineering.

### F-4. No network prefix creates address reuse across networks

The same public key produces the same address on a local devnet, a future
private testnet and Mainnet. The address therefore does not identify the
network. This is a deliberate simplification, but it means an operator or user
cannot distinguish networks from the address alone.

Mitigations already present:

- the keystore is bound to a network and chain ID, and Mainnet keystore
  creation is fail-closed (`wallet.ErrMainnetDisabled`);
- transaction signatures bind the chain ID, so a signed transaction from one
  chain is not valid on another;
- the genesis allocation list is the authoritative binding of role to address.

Residual risk: a user can still copy a Mainnet address into a testnet tool, or
the reverse, and the address itself will not warn them.

### F-5. No checksum means a typo can be accepted

Because every lowercase hex character is valid, changing one hex digit keeps
the address shape-valid. A human or UI that compares only the prefix and length
will accept the wrong address. There is no in-band integrity check.

This is the principal residual risk of the current format. It is a user-error
and interface risk, not a consensus-safety risk: the ledger still sends funds to
whatever valid address is signed, and the signature binds the destination.

### F-6. Canonicalization is strict

Validation rejects uppercase, wrong length, non-hex characters and the wrong
prefix. There is no Unicode normalization, whitespace trimming or alternative
encoding in the consensus validator. `ParsePublicKey` trims surrounding
whitespace before base64 decoding, which affects input handling only, not the
address bytes.

### F-7. Allocation-address exclusions are partially policy-only

`ValidateAllocationSet` rejects duplicate allocation addresses and the
governance escrow address. It does not reject the governance burn address as an
allocation address; policy forbids that use. This is a documentation and
operational-control gap, not an address-format defect. It is recorded here so a
future reviewer does not assume the code enforces every policy exclusion.

## 4. Threat model

| Threat | Likelihood | Impact | Existing control | Residual risk |
|---|---|---|---|---|
| Single-character typo in a destination address | Medium | Loss of funds to a valid wrong address | Shape validation only | **High without UI checksum/confirmation** |
| Copy/paste substitution by malware | Low/Medium | Loss of funds | None in-band | High; needs endpoint security and confirmation |
| Homoglyph or case confusion | Low | Rejected or wrong address | Lowercase hex only; uppercase rejected | Low |
| Cross-network address reuse | Medium | User sends on the wrong network | Chain-ID binding in keystore and transactions; genesis allowlist | Medium for UI/operator error |
| Hash collision | Negligible | Address takeover | 160-bit truncation | Negligible |
| Governance escrow/burn address misuse | Low | Allocation locked or burned | Escrow rejected in code; burn forbidden by policy | Low; policy-only for burn |
| Display compromise (wallet/explorer) | Low/Medium | Wrong address shown | None in-band | High; needs independent verification |

## 5. Options considered

| Option | Change class | Assessment |
|---|---|---|
| A. Retain the format and add off-chain controls | None (recommended) | Preserves consensus compatibility; reduces user-error risk with checksum-like display, confirmation and allowlists. |
| B. Append a checksum to the address string | Consensus/format change | Would break every existing address and genesis, require a migration and a founder decision. Not approved. |
| C. Add a per-network prefix | Consensus/format change | Same migration cost; does not solve typos. Not approved. |
| D. Use bech32m or base58check | Consensus/format change | Strong checksum, but a new encoding and migration. Not approved. |
| E. Use the full 32-byte digest | Consensus/format change | Longer addresses; does not solve typos. Not approved. |

Recommendation: **Option A**. Do not change the consensus address format now.
The format is deterministic, cross-implementation consistent and collision
resistant. The actionable gap is user-facing integrity and network confirmation,
which can be addressed without a protocol change.

## 6. Recommended off-chain controls

These controls do not change the address format. They are requirements for the
wallet, custody procedure and release UI before production use.

1. **Genesis allowlist binding.** The four allocation addresses are copied from
   the founder-approved genesis, not typed from chat or email. The manifest and
   genesis must agree byte-for-byte.
2. **Public-key-only derivation.** Derive every allocation address from the
   approved public key with `svc-wallet derive` and run
   `svc-wallet allocation-preflight` before genesis assembly.
3. **Two-person address verification.** Two people independently derive and
   compare the full 43-character address out of band.
4. **Display checksum, not address checksum.** A wallet may show a locally
   computed short fingerprint (for example, the first 8 hex characters of a
   second hash) next to the address. It must be labelled as a display aid and
   must not be parsed as part of the address.
5. **Send confirmation.** Before signing, show the full destination address and
   require explicit confirmation. Warn when the destination is new.
6. **Network banner.** The wallet and CLI must show the active network and chain
   ID next to the address, because the address itself does not encode it.
7. **Address reuse warning.** Warn when an allocation address is also used as a
   transaction destination or validator operator address.
8. **Governance burn exclusion.** Enforce the policy exclusion of the governance
   burn address in genesis tooling even though the ledger currently rejects only
   the escrow address.
9. **Audit logging.** Record address derivation, preflight and genesis assembly
   outputs with hashes, without logging private key material.

## 7. Decision required

The founder must record one of:

- **Accept the residual risk** of the network-independent, no-checksum format
  and approve the off-chain controls in section 6; or
- **Authorize a protocol change** (checksum, prefix, encoding or length) with a
  migration plan and a new decision ID.

Until that decision is recorded, F1 remains BLOCKED. This review does not
select the decision.

## 8. Verification performed

| Check | Command | Result |
|---|---|---|
| Independent specification implementation | `python3 scripts/security/address_format_check.py` | PASS |
| Wallet/keys/ledger agreement (existing Go test) | `go test ./internal/wallet/... -run 'TestDeriveAddressMatchesAllDerivations|TestAddressValidationAgreesWithLedger'` | PASS in PR CI, not rerun locally (no Go toolchain) |
| Allocation validation (existing Go test) | `go test ./internal/wallet/... -run TestFourAllocationAddressesPassLedgerValidation` | PASS in PR CI, not rerun locally |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS |

The Python check reproduces these RFC 8032 public-key vectors:

| Public key (base64) | Canonical address |
|---|---|
| `11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo=` | `svc21fe31dfa154a261626bf854046fd2271b7bed4b` |
| `PUAXw+hDiVqStwqnTRt+vJyYLM8uxJaMwM1V8Sr0Zgw=` | `svc39f713d0a644253f04529421b9f51b9b08979d08` |
| `/FHNjmIYoaONpH7QAjDwWAgW7RO6MwOsXeuRFUiQgCU=` | `svcdac073e0123bdea59dd9b3bda9cf6037f63aca82` |
| `J4EX/BRMcjQPZ9DyMW6Dhs7/vyskKMnFH+98WX8dQm4=` | `svc91384c411e5af29648f17f922b402655b11ecaec` |

## 9. Non-claims

- This is not an independent third-party audit.
- This is not a founder decision or an approval of the address format.
- No production key, address, genesis, signature, deployment or network start
  was created.
- No consensus, ledger, staking, genesis, key, supply, vesting, reward, treasury
  or validator policy was changed.
- F1 remains BLOCKED, and no readiness percentage changes.

## 10. Next action

Record the founder decision in `docs/DECISION-REGISTER.md` (D7/D8) and
`docs/MAINNET-ALLOCATION-CUSTODY.md`. If Option A is selected, turn section 6
into approved wallet and custody requirements. If a protocol change is selected,
open a separate protocol-change package with a migration and compatibility plan.

## 11. Decision recorded (2026-12-13)

The founder recorded decision `F1-D3-2026-12-13` approving **Option A**: retain
the address format unchanged and mitigate the retained residual risk with the
off-chain safeguards in section 6. The exact record is
`docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.

This does not change the analysis above. The format is unchanged, validation
remains shape-only, and the residual risk is accepted rather than eliminated.
No checksum, per-network prefix, encoding change, production key, address,
genesis, signature, deployment or activation is approved. F1 remains BLOCKED for
the remaining values and for implementation and verification of the safeguards.
