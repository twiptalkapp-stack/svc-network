# Founder decision record: SVC Mainnet chain ID

Decision ID: `D7-CHAIN-ID-2026-12-13`
Date: 2026-12-13
Status: **APPROVED - chain ID only**

## Decision

Approve `svc-mainnet-1` as the proposed permanent SVC Mainnet chain ID.

Exact founder instruction: "approve `svc-mainnet-1` as the proposed permanent
SVC Mainnet chain ID."

## Scope

This decision approves the Mainnet **chain ID only**. It does not approve:

- the Mainnet network ID;
- the genesis time;
- the genesis file or its SHA-256;
- allocation addresses or the custody model;
- validator identities, staking parameters or seeds;
- an activation authorization, release signature, deployment or launch.

The testnet chain ID remains unapproved. `svc-testnet-1` is still only a
candidate.

## Source and signature status

The decision was received as a founder instruction in the OpenHands session on
2026-12-13. No cryptographic signature was supplied with the instruction. This
record is a documentation entry and F1 evidence; it is not a signed activation
authorization and does not satisfy F5.

## Recorded in

- `docs/DECISION-REGISTER.md` D7.
- `docs/MAINNET-BLOCKER-REGISTER.md` F1 evidence.
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` F1 package.

## Remaining F1 decisions

F1 remains **BLOCKED** until the founder records:

1. Mainnet network ID.
2. Genesis time.
3. Exact genesis file and published SHA-256.
4. Allocation addresses for treasury, founder, other founders and the
   participation pool.
5. Custody model and custody attestation for those allocations.

F1 also depends on the later F5 activation authorization, but F5 is a separate
blocker and is not closed by this decision.
