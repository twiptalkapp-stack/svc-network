# SVC pre-launch threat and readiness assessment

Scope: the `twiptalkapp-stack/svc-network` repository and the Windows validator
supervisor in this branch. This is an assessment, not a launch approval.

## 1. Repository and code integrity

- The repository is **public**: anyone can clone, fork and inspect it. That is
  expected for open-source infrastructure and is not changed here.
- Protect the canonical branch: require pull requests, at least one review,
  status checks (secret scan, build, verify), and block force-pushes and
  deletions. These are GitHub settings and require founder action.
- Prefer signed commits and signed tags for releases.
- CI pins third-party actions to commit SHAs and runs with
  `permissions: contents: read` (least privilege).
- The supervisor has no third-party Rust dependencies, which keeps the supply
  chain small and auditable.
- Builds are reproducible from source; every artifact carries a SHA-256
  manifest, and a second CI job re-downloads and re-verifies it.

## 2. Canonical genesis and network identity protection

- The repository ships **no** network ID, genesis file, genesis hash or seeds.
  The Mainnet chain ID `svc-mainnet-1` is approved as a founder decision, but
  templates still use `REQUIRED_` placeholders and mainnet is fail-closed.
- The canonical identity of SVC is defined by the official genesis file and its
  SHA-256, the chain ID, and the peer/seed set, not by this code repository.
- Publish the canonical genesis and its SHA-256 through multiple independent
  official channels (website, signed announcement, release notes) so users can
  cross-check. Pin the hash in the validator config and verify out-of-band.
- A fork of this code cannot become "SVC" unless it also controls the canonical
  genesis/chain ID, seeds, domains, release signing and community recognition.

## 3. Validator key custody

- Keys are never generated, stored, packaged or transmitted by this software.
- Generate keys on the validator host with official tooling; store them on
  encrypted volumes or an HSM; restrict access to the service account.
- Use separate keys and data roots per network. The supervisor rejects a data
  directory outside the selected profile root.
- Backups exclude key files by default. Offline, encrypted backups only.
- Rotate keys per the official process; treat any suspected exposure as
  compromise and stop the validator.

## 4. Release signing and distribution

- Sign release artifacts and publish SHA-256 checksums through an independent
  channel. Consider Authenticode code signing for `svc-validator.exe`.
- Consider SLSA provenance or a signed build attestation for CI artifacts.
- Never publish a release automatically from a feature branch. Release
  publication requires separate approval.
- Users must verify the checksum before running an artifact.

## 5. Network bootstrap and seed authenticity

- Seeds and persistent peers are `REQUIRED_` placeholders; none are invented.
- Publish a signed seed/peer list and, where possible, DNS seeds with DNSSEC.
- Avoid relying on a single seed source. Cross-check peer IDs and addresses.
- The supervisor warns when `p2p.seeds` is empty and validates the
  `nodeid@host:port` format of any supplied seed.

## 6. Consensus security

- This repository does not implement consensus. Consensus security depends on
  the official SVC node, its audit status, slashing/finality design and
  validator diversity.
- Before mainnet: complete independent security audits, a public bug bounty, a
  sustained multi-validator testnet soak, DoS/partition testing, and an upgrade
  and incident-response plan.
- Monitor validator liveness, double-signing risk, and key access.

## 7. Domain, website and social impersonation

- Register and protect official domains and social handles; enable MFA.
- Publish the only official URLs, artifact hashes and seed lists in one
  canonical location, and link to it from every channel.
- Expect typosquatting and fake "SVC" wallets, validators and releases. Warn
  users to verify hashes and domains.
- Use TLS everywhere and monitor certificate transparency for look-alike
  domains.

## 8. What the public source enables

- **Copying and forking:** anyone can fork the code and run an independent
  network. This is normal open-source behavior and does not affect the
  canonical SVC network.
- **Impersonation:** a fork or copy can be presented as "SVC" to users. This is
  a social/identity risk, mitigated by canonical domains, signed releases,
  published genesis hashes and community recognition, not by hiding the code.
- **Takeover of the canonical network:** not possible from source alone. It
  would require control of validator keys, the canonical genesis/chain ID, the
  seed set, release signing and official channels. Keep those controls
  independent and audited.

## 9. Steps to establish an authoritative canonical launch

1. Freeze and publish the official genesis, approved chain ID, network ID and
   seed list.
2. Publish the genesis SHA-256 and release checksums via signed, independent
   channels.
3. Produce reproducible, signed release artifacts and a verification guide.
4. Complete independent security audits and a testnet soak with diverse
   validators.
5. Enable branch protection, required reviews and status checks.
6. Announce official domains and social handles; publish an impersonation
   warning.
7. Activate mainnet only after explicit founder approval and the checklist in
   `docs/NETWORKS.md`.

## 10. Current status

- No secrets, keys or credentials were found in the tracked tree (see the CI
  `secret-scan` job and `scripts/check-repo-safety.sh`).
- No official network parameters are present; mainnet remains fail-closed.
- Repository visibility is public and unchanged.
