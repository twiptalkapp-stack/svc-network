# Post-quantum evaluation and migration plan

Status: **evaluation plus isolated, non-consensus groundwork.** SVC uses
classical cryptography today. No post-quantum scheme is approved, activated or
wired into consensus, transactions, addresses, keys or genesis. Changing the
signature scheme changes addresses, transaction formats, validator consensus
keys, light-client verification and genesis, so it is founder decision D9, not
an engineering default. Options and the exact approval are in
`docs/MAINNET-GO-DECISION-PACKAGES.md` section 3.

The only code added is `node/internal/pqc`: a registry of standard algorithm
identifiers and exact encoding lengths, with tests. It does not generate keys,
sign, verify, derive addresses or affect the app hash.

## 1. Current cryptographic inventory

| Purpose | Primitive | Where |
|---|---|---|
| Account signatures | Ed25519 | `node/internal/ledger`, `node/internal/wallet` |
| Validator consensus signatures | Ed25519 (CometBFT v0.38) | `node/internal/keys`, `node/internal/signer` |
| Node identity | Ed25519 | CometBFT node key |
| Hashing | SHA-256 | state hash, checkpoints, manifests, evidence |
| Key vault | AES-256-GCM with scrypt KDF | `node/internal/keys/vault.go` |
| Transport | CometBFT P2P/RPC; TLS is deployment-dependent | not a chain primitive |

Addresses are derived from Ed25519 public keys. The transaction signature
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

## 3. Standardized candidates

All sizes below are fixed encoded lengths from the cited NIST standard and are
recorded in `node/internal/pqc/registry.go`. They are not benchmarks.

| Algorithm | Standard | Category | Public key | Private key | Signature / ciphertext |
|---|---|---|---|---|---|
| ML-KEM-768 | FIPS 203 | 3 | 1,184 B | 2,400 B | 1,088 B ciphertext, 32 B secret |
| ML-KEM-1024 | FIPS 203 | 5 | 1,568 B | 3,168 B | 1,568 B ciphertext, 32 B secret |
| ML-DSA-44 | FIPS 204 | 2 | 1,312 B | 2,560 B | 2,420 B signature |
| ML-DSA-65 | FIPS 204 | 3 | 1,952 B | 4,032 B | 3,309 B signature |
| ML-DSA-87 | FIPS 204 | 5 | 2,592 B | 4,896 B | 4,627 B signature |
| SLH-DSA-SHA2-128s | FIPS 205 | 1 | 32 B | 64 B | 7,856 B signature |
| SLH-DSA-SHA2-128f | FIPS 205 | 1 | 32 B | 64 B | 17,088 B signature |

Practical reading:

- **ML-KEM** is a key-encapsulation mechanism. It is a candidate for transport
  or key agreement, not for account or validator signatures. It does not
  replace Ed25519 signatures.
- **ML-DSA-65** is the usual signature candidate for a hybrid with Ed25519. A
  hybrid public key is about 1,984 bytes (32 + 1,952) and a hybrid signature is
  about 3,373 bytes (64 + 3,309), before framing. That is roughly 50-60x the
  current Ed25519 account key and signature footprint.
- **SLH-DSA-128s** has a tiny public key but a 7,856-byte signature and high
  signing cost. It is a conservative hash-based fallback, not a good fit for
  every validator vote.
- **ML-DSA-87 / ML-KEM-1024** raise the security category but increase size and
  CPU cost further. Category 5 is not automatically required for every use.

These are standards, not implementation endorsements. Library maturity,
side-channel behaviour, randomness, key generation, serialization and HSM
support must be evaluated separately.

## 4. Scheme options

| Option | Advantages | Costs / risks |
|---|---|---|
| Hybrid Ed25519 + ML-DSA-65 | Keeps classical security; adds a PQ path; can be versioned and benchmarked before activation | Larger keys/signatures; two signatures to verify; wallet, address, transaction and consensus changes; HSM support immature |
| PQ-only ML-DSA-65 | Removes the classical dependency | No fallback if the PQ implementation is flawed; larger keys/signatures; address and tooling breakage; HSM availability uncertain |
| PQ-only SLH-DSA-SHA2-128s | Conservative hash-based assumption; small public key | 7,856-byte signatures; high CPU and bandwidth cost; poor fit for every validator vote |
| Hybrid transport only (X25519 + ML-KEM) | Protects key agreement against harvest-now-decrypt-later | Does not protect on-chain signatures; not a consensus migration |
| Defer to a later fork | No immediate engineering cost | Long-lived founder, treasury and validator keys remain exposed; migration gets harder |

No option is approved. A hybrid signature scheme is the usual conservative
migration shape, but it is still a consensus and address-format change. Hybrid
transport is useful but does not satisfy a signature migration.

## 5. Concrete migration plan

Each phase has an explicit entry and exit condition. Phases 0-1 are
non-consensus and can be done now. Phases 2-6 are consensus-, address- or
custody-breaking and need D9 approval plus a coordinated upgrade.

### Phase 0 — inventory and decision record (now)

- Record every long-lived key: founder, treasury, participation, validator
  operator, consensus, node identity, release signing, checkpoint publisher.
- Record key lifetime, custody location, rotation owner and whether the public
  key is already on chain.
- Write the D9 decision: hybrid, PQ-only, defer or reject; first-mainnet
  inclusion; migration stage; approved algorithms and parameters.
- Exit: signed decision record. No code change.

### Phase 1 — isolated verification groundwork (partly implemented)

- Keep the `node/internal/pqc` registry as the single source of algorithm IDs
  and encoded lengths. Never infer an algorithm from key length.
- Add isolated test vectors for ML-DSA-65 and SLH-DSA-128s verification in a
  package that is not imported by ledger, wallet, signer or consensus.
- Benchmark key generation, signing and verification on the target validator
  hardware; record CPU, memory and signature size.
- Add negative tests for malformed keys, wrong lengths, wrong algorithm IDs and
  downgrade attempts.
- Exit: reproducible vectors and benchmarks, no consensus wiring.

### Phase 2 — versioned transaction and address envelope (needs D9)

- Add an explicit `signature_scheme` and `public_key` encoding to a new
  transaction version. Do not overload the current Ed25519 field.
- Add a version byte or scheme tag to address derivation. Old and new addresses
  must not collide.
- Define a domain-separated signing payload that binds chain ID, scheme,
  sender, nonce, type and payload. Reject a signature under the wrong scheme.
- Keep the current Ed25519 scheme active for the first mainnet version unless
  the founder explicitly includes PQ in genesis.
- Exit: new envelope passes deterministic encoding, replay, downgrade and
  cross-scheme tests. This is consensus-breaking.

### Phase 3 — dual-signature transition (needs D9 and a fork height)

- Accept a hybrid transaction type that carries both Ed25519 and ML-DSA
  signatures. Require both to verify during the transition.
- Add a deterministic activation height and a rejection rule for hybrid
  transactions before it.
- Define whether the address is derived from the classical key, the PQ key or a
  commitment to both. This choice must be made once and tested.
- Exit: old nodes reject hybrid transactions deterministically; new nodes agree
  on the app hash. This is a coordinated upgrade.

### Phase 4 — validator consensus key migration (needs D9 and CometBFT work)

- CometBFT v0.38 uses Ed25519 consensus keys. A PQ consensus key needs either
  upstream support, a reviewed fork, or a new consensus engine.
- Add a validator key-rotation transaction and a signer watermark that refuses
  to sign under two schemes at the same height.
- Rehearse a rotation ceremony with the HSM/remote signer. Prove anti-rollback
  and double-sign protection.
- Exit: a private testnet completes a rotation and a restart without
  equivocation. This is the highest-risk phase.

### Phase 5 — light client, wallet and custody (needs D9)

- Update checkpoint and header verification to understand the active signature
  scheme and the transition window.
- Update wallet keystore, backup, recovery and address display. Do not silently
  reinterpret an old key as a new scheme.
- Require HSM or remote-signer support for the new key before validator use.
- Exit: wallet and light-client compatibility tests pass on the private
  testnet.

### Phase 6 — retire classical-only signatures (needs a later decision)

- Deprecate Ed25519-only transactions only after the hybrid path has operated
  long enough and the founder approves deprecation.
- Keep a documented rollback/forward-fix plan. A validator cannot safely roll
  back after signing with a new scheme.
- Exit: separate activation decision and a new genesis or versioned migration.

## 6. What is implemented now

- `node/internal/pqc/registry.go`: algorithm IDs, kind (KEM or signature),
  standard, NIST category and exact encoded lengths.
- `node/internal/pqc/registry_test.go`: registry completeness, exact-length
  validation, KEM/signature separation and unknown-algorithm rejection.
- No ledger, wallet, signer, consensus, address or genesis code imports this
  package.
- No key generation, signing or verification is implemented for ML-DSA or
  SLH-DSA. Go 1.26 exposes `crypto/mlkem` but not a public ML-DSA package, so a
  future implementation must choose a reviewed library or a newer standard
  library API.

## 7. References

- NIST FIPS 203, *Module-Lattice-Based Key-Encapsulation Mechanism Standard*:
  <https://nvlpubs.nist.gov/nistpubs/FIPS/NIST.FIPS.203.pdf>
- NIST FIPS 204, *Module-Lattice-Based Digital Signature Standard*:
  <https://nvlpubs.nist.gov/nistpubs/FIPS/NIST.FIPS.204.pdf>
- NIST FIPS 205, *Stateless Hash-Based Digital Signature Standard*:
  <https://nvlpubs.nist.gov/nistpubs/FIPS/NIST.FIPS.205.pdf>
- NIST Post-Quantum Cryptography project:
  <https://csrc.nist.gov/projects/post-quantum-cryptography>

The registry records the fixed encoded lengths from these standards. It does
not claim that any Go implementation is certified or side-channel safe.

## 8. Risks and open questions

- **Size and throughput.** A 3.3 KB signature per transaction or vote changes
  block size, propagation, storage and fee economics. No benchmark exists.
- **Address compatibility.** Any scheme or derivation change breaks existing
  addresses, wallets, explorer indexes and custody records.
- **Consensus support.** CometBFT v0.38 has no PQ consensus key. A fork or a
  new engine is a major protocol project.
- **Library and HSM maturity.** No PQ HSM integration is proven here. Side
  channels, randomness and key generation need independent review.
- **Downgrade attacks.** A verifier must bind the scheme into the signed
  payload and reject a classical signature where a hybrid signature is
  required.
- **Quantum timeline.** The migration trigger is uncertain. Long-lived keys
  create exposure even before a chain-wide migration.
- **No certification claim.** Using FIPS 203/204/205 algorithms does not make
  this implementation FIPS-certified.

## 9. Residual risk

- No PQ consensus, transaction, address, wallet or HSM integration exists.
- No decision has been made on hybrid versus PQ-only, signature sizes, address
  format, activation height or wallet compatibility.
- A future migration will be consensus-breaking and cannot be rehearsed on
  mainnet without a fork/upgrade plan.
- This document and the registry do not reduce current classical security risk;
  they record it and make the next decision cheaper.
