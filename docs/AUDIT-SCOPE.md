# Audit scope: what must be tested before launch, what is public after launch

Date: 2026-12-15
Decision basis: `F-POLICY-2026-12-15-LAUNCH`
(`docs/evidence/2026-12-15-founder-launch-policy-clarification/DECISION.md`)

The objective is a functioning, transparent, independently verifiable chain.
Users and independent technical reviewers inspect it and judge for themselves.
That objective does not require a traditional external audit, endorsement or
certification before activation. It does require that no known critical defect
and no unverified essential control ships.

## 1. The split

| Category | Meaning | Pre-launch? |
|---|---|---|
| A. Operational or security defect | A reproducible failure, a known critical vulnerability, or a control that has not been verified | Yes, hard gate |
| A. Unverified essential control | A control whose failure loses funds, corrupts consensus or allows unauthorised activation, with no evidence that it works | Yes, hard gate |
| B. Optional assurance | A third-party audit, endorsement, certification, marketing review or long-tail review of already-tested code | No, post-launch |

An audit finding that names a defect moves the defect into category A. The audit
report itself stays category B.

## 2. Reassessment of ADV-005

`docs/ADVERSARIAL-SECURITY.md` section 8 records ADV-005 (independent security
assurance) as `untested` because no third-party audit exists.

Under `F-POLICY-2026-12-15-LAUNCH` it is split:

| Part | Category | Status |
|---|---|---|
| Third-party audit report | B | Post-launch, tracked as `E1` in `docs/LAUNCH-BLOCKER-LEDGER.md` with a target date and no owner yet |
| Any critical finding the audit would reveal | A | Not waived. A finding becomes a hard gate the moment it is known, from any source |
| Internal fresh-context review of the candidate | A, satisfied | Recorded in `docs/evidence/2026-12-12-independent-review/`, `docs/evidence/2026-12-12-mainnet-s21-s25/` and `docs/evidence/2026-12-13-independent-d12-u2-security-review/` |
| Adversarial simulation in strict slow tier | A, satisfied | `devnet` run 49535285479, job `Adversarial security exercise (slow tier, strict)` |

Nothing in ADV-005's other findings is downgraded. A finding that describes a
defect stays a defect.

## 3. Minimum safe launch evidence

| Area | Minimum evidence | Where it is |
|---|---|---|
| Code review | Fresh-context review of the mainnet candidate with every Critical/High finding fixed or explicitly accepted | `docs/evidence/2026-12-12-independent-review/`, `docs/evidence/2026-12-12-mainnet-s21-s25/` |
| Reproducible build | Two builds from one commit with the same archive SHA-256; published SHA-256 and SBOM; bundle verifier refuses a tampered manifest and a tampered artifact | `Reproducible laptop package` job; `docs/evidence/2026-12-15-validator-bundle-binding/`; `docs/evidence/2026-12-15-installer-shared-checker/` |
| Artifact verification | Any user can run `scripts/check_bundle.py` and `scripts/verify-package.sh` against a published package | `scripts/check_bundle.py`, `scripts/verify-package.sh` |
| Adversarial simulation | Fast and strict slow tiers green on the exact head | run 49535285479 |
| Mainnet-like simulation | Matrix in fast and strict slow tiers green on the exact head | run 49535285479 |
| Validator independence | Distinct hosts and distinct operators, recorded per host | `P2`, `docs/templates/DRILL-EVIDENCE-TEMPLATE.md`; **not yet satisfied** |
| Custody controls | Start guards, pinned digest, offline keys, hardware signer | `Key custody and start-guard drill`; `P1` hardware **not yet satisfied** |
| Incident response | Kill/restart drill, degraded monitoring, checkpoint continuity, runbook | `Multi-node incident drill`; `docs/INCIDENT-RUNBOOK.md` |
| Release enforcement | Branch protection, signed bundle, required checks | `R1`, `E2`; **not yet satisfied** |
| Supply chain | `go mod verify`, `govulncheck`, SBOM, checksummed manifest | `Dependency and vulnerability audit`; package manifest |
| Public inspectability | Source, SBOM, checksums, verification scripts and this inventory published with the release | `docs/TEST-EVIDENCE-INVENTORY.md` |

Rows marked **not yet satisfied** are hard gates. The list is not a wish list:
each one has a closure test in `docs/LAUNCH-BLOCKER-LEDGER.md`.

## 4. What a member of the public can verify after launch

- Rebuild the node and the laptop package from the published commit and compare
  the archive SHA-256 with the published value.
- Run `scripts/check_bundle.py` against the published package: it refuses a
  modified file, a symlink, an unlisted file and a version mismatch.
- Read the manifest, the SBOM and the checksums, and confirm the genesis hash
  against the published sidecar with `svc-node mainnet verify-genesis`.
- Read every test in `docs/TEST-EVIDENCE-INVENTORY.md` and re-run the ones that
  need no external infrastructure.
- Read the register, the ledger and this document, and check that no gate is
  marked closed without an evidence path.

## 5. What must be tested before launch and cannot be simulated

| Control | Test | Owner state |
|---|---|---|
| Hardware signer | Sign with the device; verify the signature | `UNASSIGNED` (P1) |
| Distinct hosts | Six-host kit with per-host records | `UNASSIGNED` (P2) |
| Public testnet | Independent operators, partition and rejoin, alert storm | `UNASSIGNED` (O1) |
| On-call | Alert reaches a real route within the documented threshold | `UNASSIGNED` (O2) |
| Signed release | Signature verifies against the approved trust set | `ASSIGNED` to the founder role (E2) |
| Activation | Signed authorization over the exact digest | `ASSIGNED` to the founder role (F5) |

## 6. Non-claims

This document does not close `E1`, does not claim any audit, and does not assert
that a public reviewer will approve the chain. It records which assurance is a
precondition and which is not, and it keeps every known defect a hard gate.
