# Post-quantum migration readiness — assessment only

Status: **assessment, not implementation.** SVC uses classical cryptography
today. No post-quantum signature scheme is implemented, activated or tested in
consensus. Changing the signature scheme changes addresses, transactions,
consensus keys, genesis and light-client verification, so it is a founder
decision (D9), not an engineering default. The concise options, proposed
migration shape and exact approval are in
`docs/MAINNET-GO-DECISION-PACKAGES.md`.

## 1. Current cryptographic inventory

| Purpose | Primitive | Where |
|---|---|---|
| Account signatures | ed25519 | `node/internal/ledger`, `node/internal/wallet` |
| Validator consensus signatures | ed25519 (CometBFT v0.38) | `node/internal/keys`, `node/internal/signer` |
| Node identity | ed25519 | CometBFT node key |
| Hashing | SHA-256 | state hash, checkpoints, manifests, evidence |
| Key vault | AES-256-GCM with scrypt KDF | `node/internal/keys/vault.go` |
| Transport | CometBFT P2P/RPC; TLS is deployment-dependent | not a chain primitive |

Addresses are derived from ed25519 public keys. The transaction signature
domain binds chain ID, sender, nonce, type and payload. Checkpoints bind block,
app and validator-set hashes.

## 2. Threat model

- **Shor's algorithm** breaks the discrete-log assumptions behind EdDSA/ECDSA.
  A cryptographically relevant quantum computer could forge account and
  validator signatures for keys whose public keys are known.
- **Grover's algorithm** gives a quadratic speed-up against symmetric search.
  AES-256 and SHA-256 retain a large margin for the expected migration horizon,
  but the exact security level depends on the attack and parameter.
- **Long-lived keys are the main exposure.** Treasury, founder, participation
  and validator keys may live for years. A future quantum adversary could target
  keys whose public keys are already on chain.
- **"Harvest now, decrypt later"** primarily affects confidential data, not
  public signatures. SVC does not claim confidentiality of on-chain data.
- **Consensus is the hard part.** Validator votes are size- and
  latency-sensitive. A large PQ signature in every vote changes block size,
  propagation, storage and light-client proofs.

## 3. Options

| Option | Advantages | Costs / risks |
|---|---|---|
| Hybrid Ed25519 + ML-DSA (FIPS 204) | Classical security retained; PQ migration path; can be rolled out per transaction/validator | Larger keys/signatures; two signatures to verify; wallet, genesis and consensus changes; HSM support immature |
| PQ-only (ML-DSA or SLH-DSA) | Removes classical dependency | No fallback if the PQ scheme is broken or misimplemented; larger signatures; address and tooling breakage; HSM availability |
| Dual-chain / sidecar PQ commitment | Lower consensus disruption | Complex; does not protect the base chain's signatures; weak security story |
| Delay | No immediate cost | Long-lived keys remain exposed; migration becomes harder and more urgent |

No option is approved. A hybrid scheme is the usual conservative migration
shape, but it is still a consensus and address-format change.

## 4. Migration stages (proposal, not approved)

1. **Inventory and agility.** Add a versioned signature/address scheme
   identifier without changing the active scheme. Record key lifetimes and
   custody. This can be designed now; it changes serialization and needs a
   schema decision.
2. **Off-consensus evaluation.** Test a PQ library and hybrid verification in
   isolation, including malformed keys, large signatures, timing and memory.
   Do not put it in consensus until reviewed.
3. **Transaction dual-signature.** Accept a hybrid transaction type in a new
   genesis/version. Old nodes must reject it deterministically, so this is a
   coordinated upgrade.
4. **Validator key migration.** Add a rotation transaction and a consensus-key
   transition. The signer guard and HSM must support the new key and watermark.
5. **Light client and wallet.** Update address derivation, checkpoint
   verification, wallet keystore, backups and recovery.
6. **Retire classical-only signatures.** Only after the PQ path has operated
   long enough and the founder approves deprecation.

Each stage needs a new genesis hash or a versioned state migration, test
vectors, wallet compatibility and a rollback/forward-fix plan. A validator
cannot safely roll back after signing with a new scheme.

## 5. What can be done now without inventing a scheme

- Keep cryptographic operations behind small interfaces so a scheme can be
  replaced without rewriting ledger, wallet and signer logic.
- Version address and signature domains now, while no mainnet identity exists.
- Reduce long-lived key exposure: plan rotation, separate custody, and avoid
  reusing founder/treasury keys for validator operations.
- Ask HSM/remote-signer vendors for ML-DSA support and anti-rollback guarantees.
- Track NIST FIPS 203/204/205 and the NIST migration guidance; do not claim
  certification.
- Add PQ test vectors only in an isolated package, never in consensus, until a
  founder decision.

## 6. Residual risk

- No PQ code, test vector, benchmark or HSM integration exists.
- No decision has been made on hybrid versus PQ-only, signature sizes, address
  format, activation height or wallet compatibility.
- A future migration will be consensus-breaking and cannot be rehearsed on
  mainnet without a fork/upgrade plan.
- This document does not reduce current classical security risk; it records it.
