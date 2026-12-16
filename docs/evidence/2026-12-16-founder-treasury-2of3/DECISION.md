# Treasury custody: mandatory 2-of-3 multisig, three distinct custodians

| Field | Value |
|---|---|
| Gate | F1 (custody) and F3 (treasury policy) |
| Decision | Treasury custody is a mandatory **2-of-3 multisig** with three distinct custodians |
| Separation | no one person may control two signing shares |
| Authorization | any two of the three may authorize treasury transactions |
| Recovery | recovery and signer-replacement procedures must be documented and tested before Mainnet |
| Bypass | no individual administrator may bypass the threshold |
| Decided by | Founder |
| Decided at | 2026-12-16 |
| Recorded by | OpenHands agent, from the founder's written instruction of 2026-12-16 |
| Class | `FOUNDER-AUTH` for the policy; `REPO` for documentation; `REAL-WORLD` for custody evidence |

## Status change

`docs/DECISION-REGISTER.md` previously recorded the 2-of-3 treasury arrangement
as intended policy pending technical and security validation. It is now approved
mandatory policy. The validation work is still outstanding, and so are the three
named custodians, the actual addresses and any custody evidence.

## What this does not authorise

Generating production keys, establishing live custody, moving funds, signing,
deployment or launch. No administrator bypass exists in the approved policy, and
none may be added without a new founder decision.
