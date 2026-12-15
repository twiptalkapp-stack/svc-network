# H10 restart diagnostics

Date: 2026-12-14. Branch: `chore/h10-restart-diagnostics-2026-12-14`.
Evidence class: `REPO`.

## Gap

PR #75's first CI run failed the single-host SSH harness at `H10_restart` and
the rerun passed. The failure line was:

```
FAIL H10_restart: Stopping one of four keeps finality; restart catches up
     (before={...: 5} during={...: 11} recovered=False)
```

That detail cannot separate two very different situations:

- the restarted node was syncing but slower than `--health-timeout`;
- the restarted node's RPC never came back at all.

The same code path also recorded the criterion twice — once from the check and
once from the exception handler — and `verify_evidence.py` rejects duplicate
check ids, so a failed run would report `duplicate check ids: ['H10_restart']`
instead of the actual reason.

## Change

| Piece | Behaviour |
|---|---|
| `poll_for_height` | polls a probe until the height reaches the frozen target or the deadline passes; returns `(recovered, last_height, polls, last_error)` |
| criterion detail | now `before=... during=... recovered=... frozen=... last_height=... polls=... [last_error=...]` |
| failure path | appends the restarted node's log tail to the detail and records it as `log_tail` in the evidence JSON |
| criterion count | exactly one `H10_restart` per run on every path (success, timeout, early error) |

No pass criterion changed: the check still requires the other three hosts to
advance and the restarted node to reach the frozen height.

## Tests

`scripts/multihost/test_restart_poll.py`, wired into the `unit` job:

| Test | Property |
|---|---|
| `test_reports_recovery_as_soon_as_target_height_is_reached` | early recovery stops polling |
| `test_timeout_keeps_the_last_height_so_slow_sync_is_visible` | stuck height is reported |
| `test_timeout_keeps_the_last_rpc_error_so_a_dead_node_is_visible` | dead RPC is reported |
| `test_error_is_retained_after_a_later_recovery` | an earlier error survives a later success |
| `test_long_errors_are_truncated` | error text is bounded |
| `test_unexpected_payload_shape_is_not_treated_as_a_height` | malformed status is an error, not a height |
| `test_recovery_records_one_passing_criterion_with_poll_detail` | one criterion, diagnostic detail |
| `test_timeout_records_one_failing_criterion_with_log_tail` | one criterion, log tail attached |

Against the old harness the two `RestartCheckTests` fail and the six helper
tests error out; see `checks.txt`.

## Non-claims

- No gate closed. O1 and F6 remain BLOCKED.
- This is a diagnosis improvement for an existing gate, not new evidence that
  any real-world requirement is met.
- The flake itself is still unexplained; the next occurrence will say which of
  the two situations it was.
