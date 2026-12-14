# SVC local-first mainnet launch architecture

Status: implemented and tested in local simulation only. The Mainnet chain ID
`svc-mainnet-1` is approved. No Mainnet genesis, production key, seed, signed
release or live network exists. Mainnet remains fail-closed.

This design lets the founder start the first validator from a Windows 10/11
laptop using local, verified files. The laptop is a bootstrap operator, not a
permanent authority. After enough independent validators are online, the
network continues if the founder laptop, OpenHands, ChatGPT, Siviio or any
other hosted service is offline.

## 1. Trust model

- All runtime inputs are local files: `svc-launcher`, `svc-node`, CometBFT,
  genesis, the launch bundle and public handoff files.
- The launcher makes no network call to a control plane. It does not require
  OpenHands, OpenAI, Siviio, a cloud account or a hosted dashboard.
- The first validator starts from the same genesis as every other validator.
  It cannot finalise alone when the genesis set needs more than one signer.
- Consensus safety and liveness use CometBFT's existing more-than-two-thirds
  voting-power rule. The launch `min_validators` value is an operational
  readiness gate, not a new consensus parameter.
- Public handoff files contain only node ID, public P2P endpoint, validator
  public key, chain identity and genesis hash. They never contain private keys.
- Private validator keys, node keys and signing state stay in the local home.
  Production custody, HSM/remote-signer choice and key ceremony remain founder
  decisions.

## 2. Launch bundle

A bundle is a directory with these files:

```
launch-bundle.json
genesis.json
svc-node[.exe]
cometbft[.exe]
mainnet-manifest.json        # mainnet profile only
```

`launch-bundle.json` contains:

```json
{
  "schema_version": 1,
  "profile": "mainnet",
  "chain_id": "REQUIRED_MAINNET_CHAIN_ID",
  "network_id": "REQUIRED_MAINNET_NETWORK_ID",
  "genesis_file": "genesis.json",
  "genesis_sha256": "REQUIRED_SHA256",
  "node_binary": "svc-node.exe",
  "node_binary_sha256": "REQUIRED_SHA256",
  "comet_binary": "cometbft.exe",
  "comet_binary_sha256": "REQUIRED_SHA256",
  "min_validators": 0,
  "bootstrap": {
    "allow_single_validator": false,
    "note": "REQUIRED_LAUNCH_POLICY_NOTE"
  },
  "peers": ["REQUIRED_NODE_ID@REQUIRED_HOST:REQUIRED_PORT"],
  "signatures": [
    {
      "key_id": "REQUIRED_RELEASE_KEY_ID",
      "signature": "REQUIRED_BASE64_ED25519_SIGNATURE"
    }
  ]
}
```

The template keeps `REQUIRED_MAINNET_CHAIN_ID` because the full identity
package is not approved. A test and the repository safety check fail if any
identity, hash or signature field in the shipped template stops being a
`REQUIRED` placeholder; populating it is a founder release action. The approved Mainnet chain ID `svc-mainnet-1` is
recorded in D7. Do not substitute it into a production bundle until the network
ID, genesis file/hash, allocations, custody and activation are approved.

`signature` (one object) is still accepted for older local-sim bundles, but a
mainnet bundle is verified only against the founder release trust set.

`svc-launcher verify` rejects a bundle unless the genesis file belongs to the
bundle: the genesis `chain_id` must equal the bundle `chain_id`, the genesis
`app_state.network_id` must equal the bundle `network_id`, and a non-mainnet
bundle must not carry a genesis whose `app_state.profile` is `mainnet`. The
verified output reports both identities (`genesis_chain_id`,
`genesis_network_id`) so an operator can compare them with the published
network. A genesis file the node cannot load is also rejected.

`svc-launcher verify` rejects a mainnet bundle unless:

- the mainnet manifest passes `mainnet.Validate` and matches the bundle chain
  and network IDs;
- the manifest contains no `REQUIRED`, placeholder or template values;
- the genesis app state is bound to the manifest: chain ID, network ID,
  genesis time, denom, decimals, max supply, allocation set, staking state and
  validator powers must match exactly;
- genesis and both binary hashes match;
- the bundle signatures meet the threshold in the founder release trust set.
  The public key carried inside the bundle is not trusted by itself.

The trust set is a separate founder-governed file:

```json
{
  "schema_version": 1,
  "threshold": 2,
  "keys": [
    {"id": "founder-release-1", "public_key": "<base64 ed25519>"},
    {"id": "founder-release-2", "public_key": "<base64 ed25519>"}
  ]
}
```

Verify with:

```text
svc-launcher verify --bundle BUNDLE_DIR --trust release-trust.json
```

`VerifyBundle` refuses a mainnet bundle when no trust set is supplied. The
threshold, key IDs, holders and revocation process are founder decisions. This
repository contains no production release key.

The same binding is available offline as:

```text
svc-node mainnet verify-genesis --manifest mainnet-manifest.json --genesis genesis.json \
  --expect-digest <published-manifest-digest> --expect-sha256 <published-genesis-sha256>
```

Operators pass the published manifest digest and genesis SHA-256 so a
structurally valid but different manifest or genesis file fails closed. Without
the pins the command only checks structural agreement with the manifest.

The launcher takes the same pins for the bundle itself:

```text
svc-launcher verify --bundle BUNDLE_DIR --trust release-trust.json \
  --expect-digest <published-bundle-digest> \
  --expect-genesis-sha256 <published-genesis-sha256>
```

Both values are optional and both are 64 hex characters, compared without case.
A malformed value fails before any bundle file is read. A mismatch prints the
published and the computed value, so an operator can tell a substituted bundle
from a wrong publication. Without the flags the launcher prints the computed
digest and checks nothing against a publication.

The signature is over the canonical JSON with the `signature` and `signatures`
fields removed. The release signing key, certificate, threshold and publication
channel are founder decisions. The launcher also supports Authenticode verification through the
Windows wrapper, but no production certificate is present in this repository.

## 3. Bootstrap ceremony

1. Each independent operator installs the verified package and runs
   `svc-node init` once for a local identity. The command prints the public
   node ID, validator address and validator public key. The operator sends a
   public handoff, never a private key.
2. The coordinator collects the approved public identities and builds the
   founder-approved genesis and mainnet manifest. The Mainnet chain ID
   `svc-mainnet-1` is approved. This step remains blocked until the founder
   supplies the network ID, genesis time, allocations, staking parameters,
   governance decision and activation decision.
3. The coordinator creates the bundle, signs it and publishes its SHA-256 and
   signature out of band.
4. Every operator runs `svc-launcher verify --bundle <dir>` before preparing a
   home. A mismatch stops the launch.
5. The founder starts the bootstrap node with an explicit acknowledgement that
   it will wait for quorum. The chain must not finalise with one signer when
   the genesis set requires more.
6. Independent validators join from the public handoff seed. Peer exchange
   discovers the rest. No central peer service is required.
7. `svc-launcher status` reports the local height. A height above zero means
   the node has seen finality. Activation of value-bearing transactions is a
   separate, explicit founder decision.

The local simulation uses the same flow with `profile: local-sim`,
`svc-local-*` identities and generated test keys. It does not create a mainnet
or production secret.

## 4. Windows commands

From an extracted, verified package:

```powershell
# Verify every packaged file and, if a release certificate exists, the launcher signature.
.\scripts\launch.ps1 -Command verify-package -VerifySignature

# Verify a launch bundle before doing anything else.
.\scripts\launch.ps1 -Command verify -Bundle C:\SVC\bundle

# Prepare the founder bootstrap home. The acknowledgement is required.
.\scripts\launch.ps1 -Command prepare -Bundle C:\SVC\bundle `
  -Home C:\SVC\node -Role bootstrap -Moniker founder-bootstrap `
  -AdvertiseHost 203.0.113.10 -RpcPort 36057 -P2pPort 36056 -AbciPort 36058 `
  -AckStartWithoutQuorum -HandoffOut C:\SVC\handoff-founder.json

# Start in the foreground. Ctrl+C stops it cleanly.
.\scripts\launch.ps1 -Command start -Home C:\SVC\node

# Or start in the background and stop by the recorded PID.
.\scripts\launch.ps1 -Command start -Home C:\SVC\node -Background
.\scripts\launch.ps1 -Command stop -Home C:\SVC\node

.\scripts\launch.ps1 -Command status -Home C:\SVC\node
.\scripts\launch.ps1 -Command backup -Home C:\SVC\node -Out C:\SVC\backup.zip
```

A joining validator uses `-Role join` and one or more `-Seed` values from
public handoffs:

```powershell
.\scripts\launch.ps1 -Command prepare -Bundle C:\SVC\bundle `
  -Home C:\SVC\node -Role join -Moniker validator-2 `
  -AdvertiseHost 203.0.113.11 -RpcPort 36067 -P2pPort 36066 -AbciPort 36068 `
  -AckStartWithoutQuorum -Seed "NODE_ID@203.0.113.10:36056" `
  -HandoffOut C:\SVC\handoff-validator-2.json
```

`prepare` refuses mainnet bundles until a founder-authorized mainnet bundle
exists. Local simulation bundles are the only bundles accepted for home
preparation today.

## 5. Loss of the founder laptop or hosted services

- If more than two thirds of the genesis voting power is online on independent
  machines, the chain continues. The founder laptop can be shut down, lost or
  offline permanently.
- No validator depends on OpenHands, ChatGPT, Siviio, a hosted dashboard or a
  founder-controlled RPC endpoint at runtime.
- A stopped validator restarts from its local home and catches up from peers.
- If the remaining online set is at or below two thirds, finality stops. This
  is the intended safety rule, not a hosted-service outage.
- The founder laptop must not be the only seed forever. Every operator should
  retain at least two independent public handoff endpoints and a static peer
  list after activation.
- Losing a validator key loses that validator identity. Restoring an old
  `priv_validator_state.json` after the node has signed later blocks can cause
  double-signing. Stop the node before restoring state.

## 6. Monitoring and recovery

Local checks:

```text
svc-launcher status --home <home>       # height, quorum_ready, public identity
tail -f <home>/svc-node.log
curl http://127.0.0.1:<rpc>/status
curl http://127.0.0.1:<rpc>/net_info
```

Watch height, peer count, app hash agreement, disk space, clock skew, key file
permissions and backup age. Do not expose RPC publicly. Expose only P2P, or
run over WireGuard/Tailscale.

`svc-launcher backup` excludes validator keys, node keys and signing state by
default. An offline, encrypted backup with `--include-secrets` is required to
restore a signing validator. Keep it off the node and never publish it.

## 7. What is proven, and what is not

Executed in this repository:

- launcher unit tests for bundle hashing, tamper rejection, mainnet fail-closed,
  quorum acknowledgement, public-only handoff and secret-excluding backup;
- a local four-validator simulation where the founder bootstrap node cannot
  finalise alone, three independent validators join, the founder node is
  stopped, the remaining three continue, and the founder node catches up to
  the same app hash after restart;
- real multi-process CometBFT consensus on one Linux host, with local network
  namespaces for partition and latency/loss checks in the devnet harness.

Not executed and not claimed:

- physical Windows 10/11 multi-laptop validation;
- a live mainnet, public testnet, production keys or value-bearing transaction;
- production HSM, remote signer or key ceremony;
- a signed production release, Authenticode certificate or published mainnet
  bundle;
- independent third-party audit (internal adversarial review only).

## 8. Remaining founder decisions and credentials

No production values are invented here. The following must be supplied and
approved before a mainnet bundle can pass verification:

- official mainnet network ID (the chain ID `svc-mainnet-1` is approved);
- genesis time and the exact monthly vesting month rule;
- allocation addresses and custody for treasury, founder, other founders and
  participation pool;
- staking parameters: minimum self-bond, delegation minimum, commission bounds,
  epoch, slashing fractions, unbonding period, reward/inflation policy;
- governance decision ID, authority and model;
- activation decision ID, approval time and notes;
- release signing key, signature publication channel and, if used, Authenticode
  certificate;
- public P2P endpoints and at least two independent seed/peer handoffs;
- independent validator hosting, operators and on-call contacts;
- explicit launch authorization before any production key generation, genesis
  publication, deployment or value-bearing activation.

Until all of those are supplied and verified, the correct decision is
**NO-GO for mainnet**.
