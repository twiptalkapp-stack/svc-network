# Authorization templates

These files define the shape of the records a Mainnet launch needs. They hold
**no values**. Every field is empty, zero or a `REQUIRED_` placeholder.

Rules:

- A private key, seed phrase, password or recovery share must never appear in
  any of these files, in a commit, or in a review comment.
- Public keys, addresses and identifiers may be recorded once the founder
  approves them in a dated decision record under `docs/evidence/`.
- Filling a template in does not approve anything. The decision record is the
  approval; the template is only where the approved values are collected.
- `python3 scripts/mainnet/check_authorization_pack.py` fails if a template
  gains a value, a key-shaped string or a 64-character hex digest.

| File | Blocker | Owner |
|---|---|---|
| `allocation-wallet-register.json` | F1 | Founder |
| `treasury-custodian-register.json` | F1, F3 | Founder |
| `validator-operator-register.json` | F2, P2 | Founder plus operators |
| `release-signer-register.json` | E2, F5 | Founder plus signers |
| `production-manifest-review-checklist.md` | F1-F6, E2 | Independent reviewer |
| `final-go-authorization.md` | F6 | Founder |
| `DRILL-EVIDENCE-TEMPLATE.md` | P2, O1 | Operators |

The narrative that ties these together is
`docs/MAINNET-FOUNDER-AUTHORIZATION-PACK.md`.
