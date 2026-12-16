# F1 four separately verified allocation destinations

| Field | Value |
|---|---|
| Gate | F1 |
| Decision | The production genesis plan must carry four **separately verified** allocation destinations: (1) treasury, (2) founder vesting, (3) other founders' vesting, (4) participation allocation |
| Verification | each destination is independently checked against its intended allocation before production genesis approval |
| Decided by | Founder |
| Decided at | 2026-12-16 |
| Recorded by | OpenHands agent, from the founder's written instruction of 2026-12-16 |
| Class | `FOUNDER-AUTH` for the policy; `REPO` for the preflight tooling |

## What already exists

`svc-wallet allocation-preflight` accepts public keys only and checks the four
fixed allocations through `ledger.ValidateAllocationSet`; the manifest validator
rejects placeholder addresses. What does not exist is the four real addresses,
the named custodians, or the human comparison record.

## What "independently verified" requires

For each of the four destinations, a record that states the address, the
allocation it belongs to, who verified it, when, and the method used. A single
person comparing all four at once does not satisfy "separately verified" unless
the record shows each destination checked on its own.

## Not authorised here

No production wallet, key, seed phrase or genesis is created by this record.
