# Genesis verification checklist

Date: 2026-12-14
Status: procedure only. Nothing here has been executed for a production
genesis, and nothing here authorizes one.

The checklist exists so that, when the founder's F1/F2/F5 inputs exist, the
genesis can be verified by two people with commands instead of trust. It is the
`E2`/`F6` verification half that a repository can prepare.

A quick fail-closed smoke of the first command, on the shipped template:

```
$ svc-node mainnet template > tpl.json && svc-node mainnet digest --manifest tpl.json
error: chain_id still contains the placeholder "required"
```

## 0. Roles

| Role | Who | May not be |
|---|---|---|
| Builder | produces the manifest and the genesis from it | the same person as the verifier |
| Independent verifier | rebuilds and compares every hash from a clean checkout | the builder, and not the implementer of the code |
| Founder signer | signs the authorization statement with a founder key | the builder, unless the founder is the builder and that is recorded as such |

An agent may prepare files and run commands. An agent may not sign, may not act
as the independent verifier, and may not declare the result accepted.

## 1. Freeze the manifest

```bash
svc-node mainnet verify --manifest mainnet-manifest.json --trust founder-trust.json
svc-node mainnet digest --manifest mainnet-manifest.json
```

- Record the digest. Every later step pins it.
- A failure here means a placeholder, a duplicate allocation address, a staking
  mismatch or a missing field. Fix the input, not the check.
- The digest must be published before signatures are collected, so a signature
  cannot be re-pointed at a different manifest afterwards.

## 2. Sign the exact statement

```bash
svc-node mainnet authorization-statement --manifest mainnet-manifest.json --out statement.txt
sha256sum statement.txt
svc-node mainnet verify-authorization --manifest mainnet-manifest.json --trust founder-trust.json
```

- The founder signs `statement.txt` bytes, not a rendering of them.
- `verify-authorization` reads the `authorization` block from the manifest and
  reports the digest it verified. That digest must equal the one from step 1.
- Duplicate founder keys do not count twice; the threshold counts distinct raw
  keys.

## 3. Build the genesis

```bash
svc-node mainnet build-genesis --manifest mainnet-manifest.json \
  --manifest-digest <digest from step 1> --out genesis.json
sha256sum genesis.json
```

- `build-genesis` is deterministic: the same manifest and digest produce the
  same bytes. Rebuild into a second path and compare before publishing.
- Publish the genesis SHA-256 through the same channel as the manifest digest.

## 4. Verify the genesis against the manifest

```bash
svc-node mainnet verify-genesis --manifest mainnet-manifest.json \
  --genesis genesis.json --expect-digest <digest> --expect-sha256 <genesis sha256>
```

- `--expect-digest` and `--expect-sha256` are the published values. A mismatch
  fails closed; there is no "close enough".
- The check binds the genesis document to the manifest, rejects trailing
  `app_state` data, and rejects duplicate or missing genesis validators.

## 5. Verify the allocation keys

```bash
svc-wallet allocation-preflight --genesis genesis.json \
  --treasury-public-key <b64> --founder-public-key <b64> \
  --founders-public-key <b64> --participation-public-key <b64>
```

- Run this on each custodian's machine with that custodian's key, not once with
  all four on one machine.
- Compare the full address out of band and the display-only fingerprint. The
  address format has no checksum, so the comparison is the control.

## 6. Independent rebuild

On a clean machine, from the published commit:

```bash
git clone https://github.com/twiptalkapp-stack/svc-network.git
cd svc-network && git checkout <published commit>
# rebuild the tools, then repeat steps 3 and 4 with the same manifest
```

- The genesis bytes and the binary hashes must match the published values.
- If they do not, stop. A difference is either a build-environment leak or a
  different input; both are blocking.
- The verifier records their own machine, toolchain and hashes. Their record,
  not the builder's, is the evidence.

## 7. Record

Every step records: command, exit code, digest or hash, machine and toolchain,
UTC time, and who ran it. Use
`docs/templates/DRILL-EVIDENCE-TEMPLATE.md` and verify the bundle with
`python3 scripts/check-evidence.py`.

Evidence classes must stay separate:

- `REPO`: commands ran and passed in this repository.
- `REAL-WORLD`: real hosts, real operators, real audit.
- `FOUNDER-AUTH`: a founder signed or approved something.

A local run of this checklist is `REPO` evidence. It is not a launch
authorization and it is not an independent verification unless an independent
person actually ran step 6.

## 8. What this checklist cannot do

- It cannot produce the values in `docs/LAUNCH-INPUTS-REQUIRED.md`.
- It cannot substitute for the external audit or the independent verifier.
- It cannot turn a simulation into `REAL-WORLD` evidence.
- It cannot authorize activation. That is the F6 GO, and it is the founder's.
