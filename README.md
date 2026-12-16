<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/brand/svc-lockup-on-dark.svg">
    <img src="assets/brand/svc-lockup-on-light.svg" alt="SVC — INDEPENDENT. PERMISSIONLESS. VERIFIABLE." width="600">
  </picture>
</p>

SVC Network

Current workstream status, test evidence and the founder decision register are
tracked in [`docs/STATUS.md`](docs/STATUS.md). The PoS module is implemented but
disabled by default; see [`docs/POS-STAKING.md`](docs/POS-STAKING.md). Brand
assets and usage are in [`docs/BRAND-IDENTITY.md`](docs/BRAND-IDENTITY.md).

Powering a More Open, Decentralized Financial Future.

SVC Network is an independent, permissionless Proof-of-Stake blockchain designed to enable secure, transparent and borderless value transfer. Built for global participation, SVC aims to put network security, governance and participation in the hands of its community.

🌐 Our Vision

To build a resilient, globally accessible blockchain where participation is open, governance is decentralized, and value can move without dependence on a central authority.

⚡ Core Features

- Proof-of-Stake: A consensus architecture designed for decentralized network security.
- Global Validators: Support for independent validators participating in network consensus.
- Delegated Staking: A framework for broader participation in network security.
- Fixed Supply: A maximum supply of 10 billion SVC.
- Decentralized Governance: Designed to support community-driven decision-making.
- Network Independence: SVC operates independently of the Siviio platform.
- Transparent Infrastructure: Open-source development and verifiable network rules.

🪙 SVC Tokenomics

Allocation| Amount| Share
Treasury| 500 million| 5%
Founder| 2.5 billion| 25%
Other Founders| 500 million| 5%
Participation| 6.5 billion| 65%
Total| 10 billion| 100%

SVC has a planned maximum supply of 10 billion tokens and 8 decimal places. The protocol is designed without inflation or unilateral administrative minting.

🏗️ Technology

The project uses:

- Rust-based blockchain components.
- CometBFT consensus infrastructure.
- Explicitly isolated testnet and mainnet network profiles.
- Independent validator infrastructure.
- Android light-client architecture.

🖥️ Windows Validator (testnet / mainnet)

The repository includes a Windows 10/11 x64 validator supervisor,
`svc-validator`, built with the MSVC Rust toolchain. The included
`windows-latest` workflow produces the native `svc-validator.exe` package. It
provides one workflow: `install -> validate -> start -> status/logs -> stop ->
backup`, with strict testnet/mainnet separation. See the validation report for
current artifact status.

- [Install and operate on Windows](docs/INSTALL-WINDOWS.md)
- [Windows GUI and service plan (planned, not implemented)](docs/WINDOWS-GUI-PLAN.md)
- [Network profiles and separation](docs/NETWORKS.md)
- [Key management](docs/KEY-MANAGEMENT.md)
- [Validation report](docs/VALIDATION-REPORT.md)
- [Threat and readiness assessment](docs/THREAT-READINESS.md)
- [GitHub `main` branch protection](docs/GITHUB-BRANCH-PROTECTION.md)
- [Security policy](SECURITY.md)

```powershell
pwsh .\scripts\build-windows.ps1 -OutDir dist
svc-validator install  --profile testnet --root "C:\ProgramData\SVC\svc-validator"
svc-validator validate --profile testnet --root "C:\ProgramData\SVC\svc-validator"
svc-validator start    --profile testnet --root "C:\ProgramData\SVC\svc-validator" --dry-run
```

The supervisor launches the official SVC validator node executable; it does not
contain consensus logic. No network parameters (chain ID, network ID, genesis,
seeds) are shipped because the repository does not contain verified values.
Supply them from official documentation. Mainnet is fail-closed and is not
launchable without verified parameters and explicit approval. No release is
published by this repository.

🔒 Network Status

SVC Network is under active development.

The repository contains blockchain infrastructure and testnet-related implementation. Mainnet remains inactive and is not available for production use. Testnet and production readiness must be established through the appropriate testing, security and operational procedures.

🤝 Contributing

We welcome developers, blockchain researchers, security specialists and community members interested in building decentralized infrastructure.

Contributions should prioritize security, transparency, reliability and decentralization.

📜 Project Independence

SVC Network is an independent blockchain. Its operation and consensus are not controlled by Siviio. SVC is not required to use Siviio Marketplace.

⚠️ Disclaimer

SVC is a blockchain project under development. No mainnet launch, token listing, market price or investment return is guaranteed. Testnet tokens have no monetary value.

---

SVC Network — Decentralized by Design. Built for Global Participation.
