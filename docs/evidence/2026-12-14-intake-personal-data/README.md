# Intake checker rejects personal and network data

Date: 2026-12-14. Branch: `fix/intake-personal-data-2026-12-14`.
Evidence class: `REPO`.

## Gap

`docs/VALIDATOR-RECRUITMENT.md` tells candidates not to put names, email
addresses, phone numbers or public IPs in the intake record, and the record is
committed to the repository. `check_operator_intake.py` did not enforce it: an
`operator_id` of `alice@example.com` and a `host.provider` of `203.0.113.7`
both passed with no errors.

That is the wrong failure direction for a privacy rule. A candidate who ignores
the guidance publishes personal data into the repository the moment the record
is committed, and the checker reports `"ok": true`.

## Fix

`_looks_personal` rejects a string that contains an email address, an IPv4
address, a phone number, or an IPv6 address in compressed (`::`) or fully
expanded form. It runs over every string value, so a leaked identifier fails
regardless of which field carries it.

Phone numbers are detected by shape rather than by a digit run: the value must
be 9-15 digits with `+`, parentheses or spaces, and must not contain a
`YYYY-MM-DD` date.

Three false-positive traps were handled deliberately, because a checker that
rejects valid records gets bypassed:

- IPv4 octets are range-checked, so a Windows build number such as
  `10.0.22631` is not an address;
- IPv6 is only flagged for `::` or eight-group forms, so `09:00-13:00` drill
  windows and `10:00:00` clock times still pass;
- a bare digit run such as `1234567890` is an asset tag or machine ID, not a
  phone number.

The first version of the phone rule used `\+?\d[\d ()-]{7,}\d` and was
rejected in review: it matched the substring `2026-01-10` inside any value, so
an ISO date in a drill window or an organisation reference would have been
refused. `checks.txt` records the probe that caught it. The same review found
that list items were never passed to the personal-data check at all, so an email
address in `drills.available_windows` passed; list items are now checked too.

## Tests

Five cases added to `test_check_operator_intake.py` (21 total):

| Case | Expectation |
|---|---|
| `operator_id` = email | rejected |
| `host.provider` = IPv4 | rejected |
| `host.machine_id` = `fe80::1`, `::1`, full 8-group address | rejected |
| `organisation_ref` = phone number | rejected |
| `host.os` = `Windows 11 10.0.22631`, drill windows with clock times | accepted |
| drill window = `2026-01-10` | accepted |
| drill window = `alice@example.com` | rejected |
| `host.asset_tag` = `1234567890`, `organisation_ref` = `org-2026-01-10` | accepted |

24 tests in total. Replacing the check body with `return False` fails the five
rejection cases and leaves the other 19 passing (`checks.txt`).

## Non-claims

`REPO` evidence. The check is a heuristic: it catches pasted identifiers, not a
determined person writing an address in an unusual form. Handling of
applications stays out of band, and outreach remains unauthorized.
