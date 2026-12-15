# Operations readiness matrix

Status: internal assessment for a private testnet. Not a production operations
claim. Mainnet remains fail-closed.

The authoritative blocker register is `docs/MAINNET-BLOCKER-REGISTER.md`. Owner,
prerequisite, step and acceptance-evidence packages are in
`docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`. Record each operational drill with
`docs/templates/DRILL-EVIDENCE-TEMPLATE.md` and verify the bundle with
`python3 scripts/check-evidence.py`.

## 1. Matrix

| Area | Implemented | Exercised | Gap before mainnet |
|---|---|---|---|
| Monitoring | `scripts/ops/svc-monitor.py` checks reachability, peers, progress, catching-up, network/genesis, validator address, height spread and minimum height; optional Prometheus textfile output | Single-node live smoke and a loopback four-validator alert exercise (`docs/evidence/2026-12-09-alert-exercise/`) | Deployed monitoring with real retention, multi-host targets, paging and on-call ownership |
| Alerting | JSON/text alert delivery and example Prometheus rules | CI `Multi-node alert and recovery exercise`; loopback only | Real pager integration, escalation policy, alert-fatigue review, DDoS/alert-storm test |
| Backup and restore | Wallet keystore backup/restore, validator vault, node-home archive, signer watermark | Custody drill (`docs/evidence/2026-12-09-custody-drill/`); restore rejects unsafe members and fixes permissions | HSM/remote-signer backup ceremony, offsite encrypted copies, restore into a fresh host, key-rotation drill |
| Incident response | `docs/INCIDENT-RUNBOOK.md` with severity, roles, first five minutes and alert mapping | Tabletop and loopback exercises only | Real incident exercise with independent reviewer and founder decision log |
| Upgrade and rollback | Versioned state migration, atomic backup, `state rollback` to a new path, forward-fix rule after signing | Migration/rollback tests | Coordinated-upgrade protocol, on-chain signalling, rehearsed upgrade on a public testnet |
| Chain identity | Chain-ID binding in transactions, genesis hash pinning, fail-closed mainnet manifest; Mainnet chain ID `svc-mainnet-1` approved | Devnet tamper and replay tests | Founder-approved network ID, genesis, seeds and activation authority |
| Key custody | 0600/0700 permissions, encrypted vault, signature verification, symlink refusal, zeroing | Signer race tests and custody drill | HSM or remote signer with anti-rollback, production ceremony, rotation, disaster recovery |
| Release | `-trimpath`, `-buildvcs=false`, `CGO_ENABLED=0`, fixed `SOURCE_DATE_EPOCH`, byte-identical rebuild, `go mod verify`, `govulncheck` | CI package and reproducibility checks | Signed release, SBOM, checksums, independent artifact verification, release notes |
| Branch protection | Exact ruleset, required checks, review and no-force-push policy documented | Not active; automation token lacks administration permission | An administrator applies the ruleset and verifies it with a test PR |
| Capacity and performance | Local soak and simulation | 60-minute soak; 150-block simulation; no load generator | Multi-host throughput/latency, disk and memory headroom, DDoS behaviour |
| On-call | Runbook only | None | Named rotation, contact tree, service-level targets approved by the founder |
| Operator recruitment | `docs/VALIDATOR-RECRUITMENT.md` with eligibility, independence screening, intake record and `scripts/ops/check_operator_intake.py` | Intake checker tests only | Founder-authorized outreach, real applicants, screening decisions recorded by a reviewer |

## 2. Required operational evidence before GO

- A multi-host run with the monitor, alerts, restart, partition and power-loss
  steps, all on distinct physical hosts.
- A restore from backup into a clean host, with the public key and height
  checked, and the old host destroyed.
- A signer watermark rollback attempt that is refused, and an HSM/remote-signer
  failover that does not double-sign.
- A coordinated upgrade and a forward-fix on a disposable chain.
- A release artifact verified by a second person from the published hash.
- Branch protection active and proven by a rejected direct push or failing
  required check.

## 3. Non-claims

- No production monitoring, paging or on-call service exists.
- No HSM or remote signer was tested.
- No public testnet, mainnet, value-bearing transaction or production
  deployment occurred.
- The loopback alert exercise and local soak are not multi-host validation.
