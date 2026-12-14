# Launch inputs still required from the founder and the operators

Date: 2026-12-14
Status: the authoritative register is `docs/MAINNET-BLOCKER-REGISTER.md`. This
page exists to answer one question: *what exactly has to be supplied, in what
format, and which command proves it was accepted?* It adds no policy, no value
and no approval.

Every entry below is `FOUNDER-AUTH` or `REAL-WORLD` evidence. Nothing on this
page can be closed by repository work, and an agent must not fill any of it in.

## 1. Where the inputs land

All mainnet values live in one manifest file, validated by
`svc-node mainnet verify`. The template is printed by:

```bash
svc-node mainnet template > mainnet-manifest.json
```

`REQUIRED_` strings are placeholders and fail validation by design. The
manifest is then frozen: `svc-node mainnet digest --manifest
mainnet-manifest.json` prints the SHA-256 that every later step pins.

## 2. Founder inputs

| Input | Manifest field | Accepted form | Gate | Decision |
|---|---|---|---|---|
| Mainnet network ID | `network_id` | non-placeholder string, distinct from `chain_id` if that is the policy | F1 | D7 |
| Genesis time | `genesis_time` | RFC 3339 UTC, `Z` suffix, in the past at build time | F1 | D7 |
| Treasury address and custodian | `allocations[treasury].address` | valid SVC address, not the governance escrow address, four distinct addresses across allocations | F1 | D7, F1-D1 |
| Founder allocation address | `allocations[founder].address` | as above; derived from a key the founder controls | F1 | D7, F1-D1 |
| Other-founders allocation address | `allocations[founders].address` | as above | F1 | D7, F1-D1 |
| Participation pool address | `allocations[participation].address` | as above, locked kind | F1 | D7, F1-D1 |
| Custody policy and named custodians | outside the manifest | signed record: 2-of-3 treasury arrangement, key holders, recovery procedure | F1 | F1-D2 |
| Vesting month rule | outside the manifest until decided | `fixed-30-day` (current build) or `calendar-month-UTC` | F4 | D8 |
| Staking parameters | `staking.params.min_self_bond`, `min_delegation`, `power_scale`, `slash_destination` | positive base-unit amounts, `power_scale` as a base-unit string, slash destination address or burn | F2 | D2-D5 |
| Validator set | `staking.validators[]` and `validators[]` | at least four independent operators; operator address must equal a liquid genesis allocation holder; distinct consensus keys and distinct operators | F2 | D2-D5 |
| Self-bond funding source | outside the manifest | explicit approval of A2 (treasury-funded, treasury-owned bonds) plus the structural design that makes it safe | F2 | F2-D1 |
| Minimum fee | `fee_policy.min_fee` | base-unit amount, `treasury` destination | F3 | D3 |
| Governance decision | `governance.decision_id`, `authority`, `model` | non-placeholder IDs; `governance.enabled=false` at launch | F3 | D10, D12 |
| Activation decision | `activation.decision_id`, `approved_at`, `notes` | RFC 3339 approval time not in the future at verification | F5 | A16 |
| Founder trust set | `--trust` file for `mainnet verify` | threshold plus distinct Ed25519 public keys, base64 | F5 | A16 |
| Signed authorization | `authorization` block in the manifest | signatures over the exact statement bytes from `mainnet authorization-statement`, threshold satisfied, digest bound | F5 | A16 |
| Release trust keys and threshold | release bundle `signature` block | distinct Ed25519 keys, threshold, published channel | E2 | A11 |
| Seed and peer handoffs | `seeds[]`, `persistent_peers[]` | `node_id@host:port`, at least two independent handoffs | O1 | A8 |
| Public testnet identity | `config/testnet.toml` | chain ID, network ID, genesis, seeds; currently `REQUIRED_` placeholders | O1 | A8 |
| GO authorization | outside the repository | signed Mainnet GO naming the frozen manifest digest, genesis hash and release hash | F6 | A17 |

## 3. Operator and infrastructure inputs

| Input | Who supplies it | Evidence form |
|---|---|---|
| Four to six physical hosts on distinct machines and networks | Independent operators | `docs/physical/ATTESTATION-TEMPLATE.md`, serial and asset tags, signed attestations |
| HSM, TPM, KMS or remote signer per validator | Each operator | Device attestation, watermark rollback refusal, failover drill |
| Firewall, NAT and cross-site latency data | Operators | `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md` H1-H12 records |
| On-call rotation, escalation tree, service-level targets | Operations owner | Signed roster and paging configuration |
| Incident exercise with an independent reviewer | Operations owner | `docs/templates/DRILL-EVIDENCE-TEMPLATE.md` bundle |
| Independent audit report | External auditor | Signed report, no open Critical/High |
| Independent verifier of the release | A second person, not the implementer | Rebuild from the published hash and compare, recorded |

## 4. Commands that prove an input was accepted

```bash
# 1. Manifest shape, placeholders, allocation and staking invariants
svc-node mainnet verify --manifest mainnet-manifest.json [--trust founder-trust.json]

# 2. Frozen manifest digest (publish this; every later step pins it)
svc-node mainnet digest --manifest mainnet-manifest.json

# 3. Exact bytes the founder signs
svc-node mainnet authorization-statement --manifest mainnet-manifest.json --out statement.txt

# 4. Threshold signatures over that digest (read from manifest.authorization)
svc-node mainnet verify-authorization --manifest mainnet-manifest.json \
  --trust founder-trust.json

# 5. Deterministic genesis from the frozen manifest
svc-node mainnet build-genesis --manifest mainnet-manifest.json \
  --manifest-digest <digest> --out genesis.json

# 6. Genesis matches the manifest and the published hash
svc-node mainnet verify-genesis --manifest mainnet-manifest.json \
  --genesis genesis.json --expect-digest <digest> --expect-sha256 <genesis sha256>

# 7. Allocation keys match the genesis allowlist before anything is funded
svc-wallet allocation-preflight --genesis genesis.json \
  --treasury-public-key <b64> --founder-public-key <b64> \
  --founders-public-key <b64> --participation-public-key <b64>
```

A step that prints an error is the fail-closed behaviour working. No step
produces, signs or deploys a production genesis; that requires the F6 GO.

## 5. What an agent must not do with these inputs

- Do not invent, guess or "example-fill" any value above.
- Do not generate production keys, genesis, signatures or a release.
- Do not choose the address format, the vesting rule, the staking numbers or
  the custody model.
- Do not treat a local devnet, a simulation run or a CI check as evidence that
  any row here is satisfied.
