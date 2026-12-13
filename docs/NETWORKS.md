# Network profiles: testnet and mainnet

SVC ships two isolated profiles. Both use the same verified supervisor binary;
only the profile configuration differs.

## Approved identity: Mainnet chain ID only

The founder decision recorded on 2026-12-13 approves `svc-mainnet-1` as the
permanent SVC Mainnet chain ID. The exact record is
`docs/evidence/2026-12-13-founder-chain-id-decision/DECISION.md`.

This is a decision record, not a genesis or launch authorization. The repository
still contains no approved Mainnet network ID, genesis file, genesis SHA-256,
seed or bootnode address. The testnet chain ID remains unapproved; `svc-testnet-1`
is only a candidate.

The shipped profiles remain fail-closed templates with `REQUIRED_` placeholders.
The approved chain ID is not substituted into `config/mainnet.toml` until the
full identity package is approved; a chain ID alone would not make the profile
launchable. You must obtain the remaining verified official values out-of-band
and pin them in the profile. The supervisor refuses to start while any value is
a placeholder.

## Profile comparison

| Item | Testnet | Mainnet |
|---|---|---|
| Config template | `config/testnet.toml` | `config/mainnet.toml` |
| Default root | `%ProgramData%\SVC\svc-validator\testnet` | `%ProgramData%\SVC\svc-validator\mainnet` |
| Listener isolation range | `26000-26999` | `36000-36999` |
| Launchable by default | No (placeholders must be filled) | No (fail-closed gate) |
| Extra gate | none | `allow_mainnet`, `mainnet_acknowledged`, `SVC_MAINNET_ACK` |

The listener ranges are a local isolation policy of this supervisor, not chain
parameters. They guarantee two profiles on one host cannot bind the same ports.

## Separation guarantees

The validator enforces these at `validate` and again at `start`:

1. **Identity** - `network` in the config must equal `--profile`.
2. **Cross-token guard** - a `chain_id` or `network_id` containing the opposite
   network name is rejected (for example `...-mainnet-...` in a testnet
   profile).
3. **Port isolation** - each listener port must fall inside the selected
   profile's range.
4. **Data isolation** - `node.home_dir` must resolve inside the selected
   profile root.
5. **Genesis pinning** - the SHA-256 of `genesis_file` must equal
   `genesis_sha256`.
6. **Binary sanity** - the node executable must be a Windows x64 PE.
7. **Pid ownership** - `stop` refuses a pid file that belongs to another
   network.

## Filling a profile safely

```powershell
# 1. Install the profile (writes the template)
svc-validator install --profile testnet --root "C:\ProgramData\SVC\svc-validator"

# 2. Edit config/validator.toml and replace every REQUIRED_ value

# 3. Validate
svc-validator validate --profile testnet --root "C:\ProgramData\SVC\svc-validator"

# 4. Confirm the exact launch plan without starting
svc-validator start --profile testnet --root "C:\ProgramData\SVC\svc-validator" --dry-run
```

## Mainnet activation checklist (not authorized by this build)

Mainnet remains fail-closed until all of the following are true:

- [x] Mainnet chain ID approved: `svc-mainnet-1` (2026-12-13 decision record).
- [ ] Official mainnet genesis, network ID and seeds are published.
- [ ] The remaining values are verified out-of-band (hash, source, signer).
- [ ] The approved chain ID and genesis SHA-256 are pinned in
  `config/mainnet.toml` when the full identity package is ready.
- [ ] The security review is complete.
- [ ] The founder explicitly approves mainnet activation.
- [ ] Only then: set both security flags and `SVC_MAINNET_ACK`.

This build does not activate mainnet, does not publish a release, and makes no
tokenomics changes.
