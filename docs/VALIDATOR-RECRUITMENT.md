# Validator recruitment and onboarding package

Status: **prepared, not executed.** Nobody has been contacted. This document is
an internal package for recruiting independent testnet operators once the
founder authorizes outreach. It is not published anywhere and creates no
obligation to any applicant.

## 0. What this is, and what it is not

| This package is | This package is not |
|---|---|
| A structure for finding, screening and onboarding testnet operators | An offer, a contract or a promise of compensation |
| A way to produce real multi-operator evidence for O1/F2 | Mainnet activation, a token sale, or an investment opportunity |
| A privacy-preserving intake record and a checker for it | A request for keys, seed phrases, funds or personal identity documents |

Three statements must accompany every conversation, and appear in the intake
record as acknowledgements:

1. **Recruitment is not production activation.** No public testnet or Mainnet is
   being started, and no launch date is implied. Testnet participation does not
   create a Mainnet role.
2. **No reward is promised or guaranteed.** No token, fee share, grant, airdrop
   or payment is offered by this package. Any future compensation decision is a
   separate founder decision that does not exist today.
3. **No funds or production keys are involved.** Operators never send, receive
   or custody SVC, and never generate production validator keys for this work.

The repository's own gates remain authoritative: see
`docs/MAINNET-BLOCKER-REGISTER.md` (F2, O1) and
`docs/evidence/2026-12-13-readiness-campaign/CAMPAIGN-REGISTER.md`.

## 1. Candidate eligibility

A candidate is eligible to be screened when all of the following hold. None of
these is a reward criterion; they are the minimum to produce evidence that
means anything.

| Area | Requirement | Why |
|---|---|---|
| Independent control | Controls the host personally or through their own organisation; not employed by, contracted to, or directed by the coordinator | Six VMs owned by one person are one operator |
| Hardware | A dedicated x86_64 Linux host (or Windows 10/11 host for the Windows kit) with at least 2 CPU cores, 2 GB RAM and 10 GB free disk, that they can power-cycle | Power-loss and partition drills need physical access; the minimums are the ones the package documents |
| Network | A stable connection with a routable, non-loopback address for P2P, and the ability to change firewall rules | The harness rejects loopback P2P |
| Access | Their own SSH account and key; no shared login with another candidate | Duplicate SSH targets are rejected as non-independent |
| Time | Availability for the scheduled drill windows, including one restart and one partition/rejoin | Half-attended drills are not evidence |
| Key handling | Willing to keep validator keys on their own host, or on their own HSM/remote signer; will not upload private keys | Key isolation is a hard verifier rule |
| Honesty | Accepts that the coordinator and reviewer will check hashes, attestations and timestamps | The claim depends on attestations being true |

Not required, and deliberately not asked for: identity documents, home address,
bank details, tax information, existing token holdings, or social media accounts.

## 2. Operator independence screening

Screening answers one question: *would this host and this person still be
independent if the coordinator disappeared?* It is recorded, not assumed.

| Check | How it is screened | Recorded as |
|---|---|---|
| Distinct person | Different operator pseudonym per host, confirmed in conversation | `operator_id` |
| Distinct organisation | Not the same employer or contracting entity as the coordinator or another operator | `organisation_ref` (pseudonymous) |
| Distinct hardware | Serial or asset tag, photographed by the operator | `host.asset_tag` |
| Distinct OS install | Machine ID from the host | `host.machine_id` |
| Distinct network path | Different provider and region from other accepted hosts, non-loopback P2P | `host.provider`, `host.region`, `host.p2p_advertise_kind` |
| Distinct access | Own SSH account and key | `access.ssh_account_owner` |
| Key custody | Own custody model, no shared vault | `keys.custody_model` |
| No coordinator dependence | Operator can run the documented commands without the coordinator typing on their host | `attestation.independent_of_coordinator` |
| No shared administration | Operator does not hold admin on another candidate's host | `attestation.no_shared_admin` |

`scripts/ops/check_operator_intake.py` enforces the mechanical part: required
fields, no placeholder values, no secret-looking content, explicit
acknowledgements, and cross-file uniqueness of `operator_id`, `asset_tag`,
`machine_id` and SSH account owner. It cannot detect a hypervisor, one person
answering twice, or a friend's spare laptop in the same building. Those stay
human judgements recorded in the reviewer's notes.

## 3. Infrastructure questionnaire

Candidates answer these in the intake record. Values are declarations; the
harness verifies what it can at preflight.

| Field | Question |
|---|---|
| `host.os`, `host.arch` | Which OS and architecture does the host run? |
| `host.asset_tag` | What serial or asset tag identifies the physical machine? |
| `host.machine_id` | What does the OS report as machine ID? |
| `host.provider`, `host.region` | Who provides the network and where is the host? |
| `host.power_control` | Can you power-cycle it yourself, on site or via a console? |
| `host.cpu_cores`, `host.mem_gb`, `host.disk_free_gb` | How many cores, how much memory and how much free disk does it have? |
| `host.p2p_advertise_kind` | Is the P2P address public, NAT-forwarded, or VPN-tunnelled? |
| `host.firewall_changeable` | Can you open and close ports yourself? |
| `access.ssh_account_owner` | Whose account and key will be used? |
| `keys.custody_model` | Host-local encrypted key, HSM, TPM, or remote signer? |
| `keys.watermark` | Does your signer have an independent watermark or state file? |
| `drills.available_windows` | Which windows can you attend for restart and partition drills? |
| `attestation.*` | Do you accept the three statements in section 0? |

The minimums are the ones the package documents in `docs/LAPTOP-VALIDATOR.md`:
2 CPU cores, 2 GB RAM and 10 GB free disk per validator. The checker rejects a
host below any of them, and requires at least two distinct drill windows, because
one restart and one partition/rejoin drill cannot both fit in a single window.
Records carry `schema_version: 2`; a record written against an earlier schema is
refused rather than silently reinterpreted.

Do not put names, email addresses, phone numbers, public IPs or key material in
the intake file. Contact details are handled out of band by the founder; the
repository keeps pseudonyms only. The checker enforces this: a value that looks
like an email address, an IPv4 or IPv6 address, a phone number or key material
is an error, not a warning. Version numbers and clock times in drill windows are
not mistaken for addresses.

## 4. Private-testnet onboarding

The order matters: nothing is installed before hashes are verified, and no key
is created before the operator accepts the statements in section 0.

1. **Accept and record.** The operator fills `config/operator-intake.example.json`
   as their own file, sets every field, and confirms the three statements. Run
   `python3 scripts/ops/check_operator_intake.py <their-file>` and keep the
   output. A file marked `"example": true` is refused.
2. **Receive hashes, not binaries by chat.** The coordinator publishes the
   source commit, Go version, build command and SHA-256 for `svc-node`,
   `svc-wallet` and `cometbft`. The operator re-computes the hashes locally.
3. **Preflight only.** The coordinator runs the harness with
   `--require-distinct-machines --preflight-only`. Preflight creates no keys and
   fails on collapsed machine IDs or loopback P2P.
4. **Install and init on their own host.** The operator runs the documented
   `init`/`start` commands themselves. See `docs/PRIVATE-TESTNET.md`,
   `docs/SIX-VALIDATOR-LAN-RUNBOOK.md` and, for Windows,
   `docs/physical/WINDOWS-10-11-VALIDATION-KIT.md`.
5. **Doctor before start.** `svc-node doctor --home <home>` must report no
   errors. Warnings are discussed, not ignored.
6. **Join the private run.** The coordinator assembles the genesis, distributes
   the genesis hash, and runs the sequence in
   `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md` section 5.
7. **Watch the node.** Each operator runs `scripts/ops/svc-monitor.py` against
   their own node with `--chain-id` and `--genesis-file` pinned, so a wrong
   network or a swapped genesis is an alert rather than a silent drift.
8. **Drill and attest.** Restart, partition/rejoin and power-loss drills are
   observed by the operator on their own host. Each operator signs their own
   attestation with `docs/physical/ATTESTATION-TEMPLATE.md`.
9. **Verify.** The coordinator runs `scripts/multihost/verify_evidence.py`, then
   an independent reviewer re-runs it. Evidence is stored per
   `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md` section 7.

## 5. Security and key handling

Rules for operators, with the reason:

| Rule | Reason |
|---|---|
| Never upload, paste or email a private key, vault file or node home | The verifier fails on any private-key transfer; a leaked key cannot be un-leaked |
| Generate keys on the host that will use them | Keys that travel have been exposed to at least two machines |
| Keep `priv_validator_key.json` owner-only, or use an HSM/TPM/remote signer with an independent watermark | A restored snapshot without a watermark can double-sign |
| Never share an SSH account, key or vault with another operator | Shared access destroys the independence claim |
| Do not reuse a Mainnet key, address or seed phrase anywhere in this work | Testnet work must not touch production material |
| Report a suspected key exposure immediately; the host is removed from the run | Containment beats a heroic recovery |
| Do not install unverified binaries, and do not disable checksum checks | The only verified artifact is the published one |
| Keep console logs free of keys, tokens and personal data | Logs are committed as evidence |

See `docs/KEY-MANAGEMENT.md` and `docs/PRODUCTION-SIGNER.md` for the full
guidance. Nothing in this package asks an operator to handle Mainnet keys.

## 6. What the operator returns

- the filled intake record (pseudonymous, no personal data);
- local hash output for the three binaries;
- their `doctor` output;
- their collector evidence JSON and its SHA-256;
- console logs for restart, partition/rejoin and power loss;
- a signed attestation, in their own words, that the host is theirs and that
  they ran the commands.

A coordinator-written attestation for all operators is not evidence.

## 7. Handling applications

- **Outreach is on hold** until the founder authorizes it. This package is not
  published, and no applicant is contacted by the repository maintainers.
- Applications are stored outside the repository. The repository keeps only
  pseudonymous intake records for accepted operators.
- Unsuccessful applications are deleted once the drill is complete; the reason
  for rejection is recorded without personal data.
- No applicant is added to any marketing list, and no contact detail is shared
  with a third party.
- An accepted operator may withdraw at any time; withdrawal is recorded and the
  host is dropped from the run rather than replaced silently.

## 8. Non-claims

- No public testnet or Mainnet exists, and nothing here starts one.
- Recruitment does not imply a Mainnet validator slot, a token allocation, a
  fee share or any reward.
- A completed private run with independent operators is necessary evidence for
  O1/F2, not sufficient for Mainnet GO. Real-world gates stay open until the
  founder, external reviewers and independent operators produce real evidence.
- This package does not change approved tokenomics, protocol identity or any
  policy decision.
