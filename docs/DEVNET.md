# SVC Local Devnet Runbook

Status: local development network. Devnet tokens have no value. This is not a
public testnet and must never be used for mainnet. No public network parameters
are defined here.

The devnet runs real CometBFT BFT consensus. Each node is an independent process
with its own key material, block store and SVC ledger state. Four validators
plus one full node are used in the automated verification.

## What exists

- `node/` Go module: SVC ABCI ledger application and `svc-node` CLI.
- CometBFT v0.38.27 as the BFT consensus, P2P and RPC layer.
- Ledger: transfers, monthly vesting claims, supply invariants, deterministic
  state hashing.
- Genesis: shared genesis builder with validator set and approved allocations.
- Keys: ed25519 account keys, validator and node keys with 0600 permissions.
- Harness: `scripts/devnet/run_devnet.py` starts, verifies and tears down a
  multi-node network, including restart and partition tests.

## What does not exist yet

Governance, fee market, public chain IDs, public seed nodes and an Android
light client. A parameter-gated PoS module (validator registration, delegation,
stake-based selection, unbonding, rewards and slashing) exists but is disabled
by default and has no approved economic parameters; see `docs/POS-STAKING.md`.
Those remaining items require the founder decisions in
`docs/DECISION-REGISTER.md` and are not simulated.

## Prerequisites

- Linux x64 (the harness also needs `sudo`, `iproute2`, `tar`, `python3`).
- Go 1.25 or newer.
- No funds, no public endpoints, no production keys.

## Option A: use the packaged binaries

```bash
tar -xzf svc-devnet-0.1.0-linux-x64.tar.gz
cd svc-devnet-0.1.0-linux-x64
sha256sum -c MANIFEST.sha256
./bin/svc-node version
./bin/cometbft version
```

The package pins CometBFT and records both binary hashes in `BUILD-INFO.txt`.

## Option B: build from source

```bash
cd node
go build -trimpath -o ../bin/svc-node ./cmd/svc-node
GOBIN=$PWD/../bin go install github.com/cometbft/cometbft/cmd/cometbft@v0.38.27
```

## Single node

```bash
mkdir -p work/keys work/nodes/v0
./bin/svc-node keys generate --out work/keys/treasury.json
./bin/svc-node keys generate --out work/keys/founder.json
./bin/svc-node keys generate --out work/keys/founders.json
./bin/svc-node keys generate --out work/keys/participation.json
./bin/svc-node keys generate --out work/keys/alice.json

./bin/svc-node init --home work/nodes/v0 --moniker v0 \
  --chain-id svc-local-devnet-1 --network-id svc-local-devnet-1 \
  --rpc-port 27657 --p2p-port 27656 --abci-port 27658

./bin/svc-node genesis build --chain-id svc-local-devnet-1 \
  --network-id svc-local-devnet-1 --genesis-time "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --validator-home work/nodes/v0 \
  --treasury-key work/keys/treasury.json \
  --founder-key work/keys/founder.json \
  --founders-key work/keys/founders.json \
  --participation-key work/keys/participation.json \
  --out work/genesis.json

cp work/genesis.json work/nodes/v0/config/genesis.json
./bin/svc-node start --home work/nodes/v0
```

A single validator cannot produce blocks until it has more than two-thirds of
the voting power. With one validator that is satisfied, so a single-node devnet
does produce blocks. It is still not a blockchain test: use the multi-node
harness for real consensus evidence.

## Four validators and one full node

The harness does all of this automatically. To do it by hand:

```bash
# 1. Create four validator homes and one full-node home.
for i in 0 1 2 3; do
  ./bin/svc-node init --home work/nodes/v$i --moniker v$i \
    --chain-id svc-local-devnet-1 --network-id svc-local-devnet-1 \
    --p2p-host 127.0.0.$((i+2)) --p2p-port $((27606+i*10)) \
    --rpc-port $((27607+i*10)) --abci-port $((27608+i*10))
done
./bin/svc-node init --home work/nodes/full0 --moniker full0 \
  --chain-id svc-local-devnet-1 --network-id svc-local-devnet-1 \
  --p2p-port 27646 --rpc-port 27647 --abci-port 27648

# 2. Mesh the validators and give the full node one seed.
./bin/svc-node config peers --home work/nodes/v0 \
  --persistent-peers "<v1-nodeid>@127.0.0.3:27616,<v2-nodeid>@127.0.0.4:27626,<v3-nodeid>@127.0.0.5:27636"
# ... repeat for v1..v3, then:
./bin/svc-node config peers --home work/nodes/full0 --seeds "<v0-nodeid>@127.0.0.2:27606"

# 3. Build one genesis and copy it to every node.
./bin/svc-node genesis build --chain-id svc-local-devnet-1 \
  --network-id svc-local-devnet-1 --genesis-time "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --validator-home work/nodes/v0 --validator-home work/nodes/v1 \
  --validator-home work/nodes/v2 --validator-home work/nodes/v3 \
  --treasury-key work/keys/treasury.json --founder-key work/keys/founder.json \
  --founders-key work/keys/founders.json \
  --participation-key work/keys/participation.json --out work/genesis.json
for d in work/nodes/*; do cp work/genesis.json "$d/config/genesis.json"; done

# 4. Start every node.
for d in work/nodes/*; do ./bin/svc-node start --home "$d" & done
```

`node_id` is printed by `svc-node init` and stored in
`<home>/config/node_key.json` (public id only in logs).

For nodes on different hosts, build genesis from public data only with
`--validator name:base64_pubkey:power` and `--treasury-address` (and the other
address flags) instead of `--validator-home` and key files. See
`docs/TESTNET-EXERCISE.md`.

## Verify the network

```bash
./bin/svc-node status --rpc tcp://127.0.0.1:27607
./bin/svc-node query network --rpc tcp://127.0.0.1:27607
./bin/svc-node query supply --rpc tcp://127.0.0.1:27607
./bin/svc-node query balance --address <addr> --rpc tcp://127.0.0.1:27607
./bin/svc-node query allocation --id founder --rpc tcp://127.0.0.1:27607
```

All nodes must report the same `chain_id`, `network_id` and app hash at the same
height. Compare `/block?height=N` across nodes and confirm
`block.header.app_hash` matches.

## Submit transactions

```bash
./bin/svc-node tx transfer --key work/keys/treasury.json \
  --chain-id svc-local-devnet-1 --to <alice-address> --amount 1000000000 \
  --rpc tcp://127.0.0.1:27607

./bin/svc-node tx claim --key work/keys/founder.json \
  --chain-id svc-local-devnet-1 --to <founder-address> \
  --amount 5208333333333333 --rpc tcp://127.0.0.1:27607
```

Before signing, `tx` reads the endpoint's `node_info.network` and refuses when
it differs from `--chain-id`, so a transaction cannot be signed against the
wrong network. The confirmation is skipped only for a `--dry-run` with an
explicit `--nonce`, which signs offline and prints `chain_id` in its output.

`tx transfer` and `tx claim` also print the full recipient address, its
display-only fingerprint and the chain ID to stderr before signing, and reject a
recipient that is not a canonical `svc` address. Pass `--expect-to ADDR` with
the address you verified out of band: a mismatch refuses to sign and shows both
fingerprints.

The staking commands use the same rule. `tx stake-create` prints the consensus
address derived from `--validator-pubkey`, with the moniker, commission and self
bond, and `tx delegate`, `tx undelegate` and `tx unjail` print the `--validator`
address. A validator argument that is not 40 hex characters is refused before
the key is loaded. Pass `--expect-validator ADDR` with the consensus address you
verified out of band: a mismatch refuses to sign.

Amounts are base units (`asvc`, 8 decimals). Transfers must be sequential per
key because nonces are strict. A rejected transaction exits non-zero and prints
an ABCI code: 1 invalid format, 2 bad signature, 3 bad nonce, 4 insufficient
funds, 6 wrong chain ID, 7 operation not allowed, 9 fee policy violation.

## Run the automated verification

```bash
python3 scripts/devnet/run_devnet.py --workdir /tmp/svc-devnet --keep \
  --json-out artifacts/devnet-evidence.json
```

The harness builds both binaries, creates four validators and one full node,
and checks:

Ports come from a block starting at 27600 (node `i` uses `base + i*10 + 6..8`).
The harness binds each port on the wildcard address before it starts anything,
and moves to the next free block when the first one is taken, so two devnets can
run on one host. `--base-port` pins the block and fails closed if it is in use.
No block may cover 27656-27658, the `svc-node init` defaults, so a node that
uses the defaults never talks to a devnet by accident. `--validators` below 4 is
rejected: C2, C8, C9 and C14 need a majority that survives stopped validators.

| Check | What it proves |
|---|---|
| C1 | Every node serves byte-identical genesis and the same chain/network ID |
| C2 | Validators mesh; the full node discovers peers beyond its single seed |
| C3 | Block hashes and app hashes agree at a common height and heights advance |
| C4 | A commit carries more than two-thirds of voting power and links blocks |
| C5 | A signed transfer commits and balances/supply agree on every node |
| C6 | Bad signature, chain ID, nonce, balance, fee, recipient and locked pool are rejected |
| C7 | Exactly one founder tranche is claimable and accounting is enforced |
| C8 | A stopped validator restarts, re-syncs and reaches the same app hash |
| C9 | An isolated validator stalls; the majority finalises; it rejoins to the same state |
| C10 | Keys are 0600, homes 0700, genesis has no keys, logs leak no key material |
| C11 | The repository safety scan passes and no key files are tracked |
| C12 | A second `-trimpath` build is byte-identical |
| C13 | Two of four validators (50% power) cannot finalise; production resumes when they return |
| C14 | A stale nonce is rejected on a different node and a fresh transfer executes there |
| C15 | Altered allocations, max supply, chain ID or genesis are rejected by verification and startup |
| C16 | A validator with injected delay and packet loss keeps up; the majority finalises; it recovers to the same app hash |

C9 uses real network namespaces by default. If the host cannot create them, the
harness falls back to `--network-mode loopback`, which freezes the consensus
process instead, and records the mode in the evidence JSON.

C16 is opt-in and requires `--network-mode netns --latency-ms N --loss-percent P`.
It applies Linux `tc netem` to one validator's namespace, verifies the majority
still finalises and the impaired node progresses, then removes the impairment
and requires all nodes to converge to the same app hash. It is skipped when both
values are zero. It is real local CometBFT consensus with injected network
impairment, not a wide-area or physical multi-host test.

The latest recorded run is in `docs/evidence/devnet-evidence-20261209.json`
(15/15 checks passed, four validators plus one full node, real namespace
partition).

## Windows

The supervisor is Windows-only; the node and CometBFT binaries are also built
for Windows x64.

```powershell
Expand-Archive svc-devnet-0.1.0-windows-x64.zip -DestinationPath .
cd svc-devnet-0.1.0-windows-x64
Get-FileHash .\bin\svc-node.exe -Algorithm SHA256
.\bin\svc-node.exe version

.\bin\svc-node.exe keys generate --out .\keys\treasury.json
.\bin\svc-node.exe init --home .\nodes\v0 --moniker v0 `
  --chain-id svc-local-devnet-1 --network-id svc-local-devnet-1 `
  --rpc-port 27657 --p2p-port 27656 --abci-port 27658
.\bin\svc-node.exe genesis build --chain-id svc-local-devnet-1 `
  --network-id svc-local-devnet-1 --genesis-time (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ") `
  --validator-home .\nodes\v0 --treasury-key .\keys\treasury.json `
  --founder-key .\keys\founder.json --founders-key .\keys\founders.json `
  --participation-key .\keys\participation.json --out .\genesis.json
Copy-Item .\genesis.json .\nodes\v0\config\genesis.json
.\bin\svc-node.exe start --home .\nodes\v0
```

The supervisor devnet profile is `config/devnet.toml`. After creating a genesis,
fill `chain.genesis_file`, `chain.genesis_sha256`, `node.binary` and
`node.home_dir`, then run:

```powershell
svc-validator validate --profile devnet
svc-validator start --profile devnet
```

The supervisor refuses a devnet profile whose chain or network ID mentions
testnet or mainnet, whose genesis document names a different chain, whose RPC is
not loopback, or whose seeds are not loopback or private.

## Security rules

- Never commit key files, genesis files with real allocations, or seeds.
- Key files are created 0600 and never overwritten. Homes are 0700.
- Devnet keys are unencrypted at rest because the network is local and
  valueless. Do not reuse them anywhere.
- Never enable mainnet flags for a devnet profile.
- Do not expose the RPC listener beyond loopback.
- Do not weaken the harness checks to make CI pass.

## Troubleshooting

- `dial tcp ... connection refused`: the node is not up yet, or the RPC port is
  wrong. Check the node log.
- No blocks with one validator: confirm the genesis contains that validator with
  power greater than zero and that its `priv_validator_key.json` matches.
- Peers do not connect: confirm `persistent_peers` uses the peer's node ID and
  its P2P host/port, and that `addr_book_strict = false` and
  `allow_duplicate_ip = true` are set by `svc-node init`.
- `bad nonce`: transactions from one key must be submitted in nonce order.
- Restart after a crash: `svc-node start` replays the CometBFT WAL and resumes
  from the last committed height.
