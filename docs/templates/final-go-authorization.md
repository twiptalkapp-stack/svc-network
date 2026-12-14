# Final Mainnet GO authorization

Status: **TEMPLATE. Unsigned and non-binding.**
This file is the shape of the authorization, not an authorization. An unsigned
copy of this file grants nothing.

## 1. What is being authorized

| Field | Value |
|---|---|
| Decision ID | `REQUIRED_DECISION_ID` |
| Chain ID | `REQUIRED_CHAIN_ID` |
| Network ID | `REQUIRED_NETWORK_ID` |
| Manifest path | `REQUIRED_PATH` |
| Manifest SHA-256 | `REQUIRED_64_HEX_SHA256` |
| Genesis SHA-256 | `REQUIRED_64_HEX_SHA256` |
| Release bundle SHA-256 | `REQUIRED_64_HEX_SHA256` |
| Activation time (UTC, RFC3339) | `REQUIRED_ACTIVATION_TIME` |
| Active set size | `REQUIRED_INTEGER` |

## 2. Evidence that must already exist

Each row must point at a committed or published artifact. A row that points at
a simulation, a single-host run or a plan is not satisfied.

| Gate | Artifact | Satisfied |
|---|---|---|
| F1 identity and custody decisions | `REQUIRED_PATH` | [ ] |
| F2 parameter and validator decisions | `REQUIRED_PATH` | [ ] |
| F3 governance and treasury decisions | `REQUIRED_PATH` | [ ] |
| F4 vesting rule decision | `REQUIRED_PATH` | [ ] |
| E1 independent audit with no open Critical/High | `REQUIRED_PATH` | [ ] |
| E2 signed release and independent verification | `REQUIRED_PATH` | [ ] |
| P1 signer hardware attestation | `REQUIRED_PATH` | [ ] |
| P2 operator drill evidence, verifier exit 0 | `REQUIRED_PATH` | [ ] |
| O1 public testnet drills | `REQUIRED_PATH` | [ ] |
| O2 production operations readiness | `REQUIRED_PATH` | [ ] |
| R1 branch protection decision | `REQUIRED_PATH` | [ ] |

## 3. Explicit statements

The signer confirms, in their own words:

1. The manifest digest above is the digest they reviewed, and it has not
   changed since review.
2. No gate in section 2 is satisfied by simulation output.
3. They understand that signing authorizes deployment of the chain identified
   in section 1 and nothing else.
4. They know how to revoke this authorization before the activation time, and
   who to tell.

## 4. Signatures

Threshold: `REQUIRED_INTEGER` of `REQUIRED_INTEGER` keys from the approved
activation trust set (`release-signer-register.json`).

| Key ID | Signer identity | Signed at (UTC) | Signature |
|---|---|---|---|
| `REQUIRED_KEY_ID` | `REQUIRED_IDENTITY` | `REQUIRED_TIMESTAMP` | `REQUIRED_SIGNATURE` |

## 5. Non-claims

This authorization does not:

- assert that any audit, drill or verification listed in section 2 was
  performed by this repository or by an AI agent;
- transfer custody of any key;
- authorize any action after the activation window without a new decision.
