# F1 genesis-time rule: set once, UTC, when the production genesis is frozen

| Field | Value |
|---|---|
| Gate | F1 |
| Decision | The permanent production genesis timestamp must be UTC and is set **once**, when the final production genesis is frozen and approved |
| Not permitted | guessing it, backdating it, or shifting it to accommodate deployment delays |
| Change rule | any later change requires explicit founder approval and regenerated genesis evidence |
| Decided by | Founder |
| Decided at | 2026-12-16 |
| Recorded by | OpenHands agent, from the founder's written instruction of 2026-12-16 |
| Class | `FOUNDER-AUTH` for the decision; `REPO` for recording it |

## What this closes and what it does not

It fixes the rule for choosing the value. It does not supply the value: no
genesis time has been recorded, and no production genesis exists. F1 stays open
until the timestamp is set at freeze time and the genesis hash is published.

## Consequences the implementation must respect

- `genesis_time` in `config/mainnet.toml` remains a required, non-placeholder
  value; the manifest validator already refuses `REQUIRED_` tokens.
- A deployment delay after freeze does not authorise editing the timestamp; the
  genesis is regenerated only with explicit founder approval and new evidence.
- The timestamp is written in UTC, and the recorded evidence must state the zone
  explicitly so a later reader cannot reinterpret it as local time.
