# Multi-node incident drill, 2026-12-09

Starts four local validators, runs the operational monitor, stops validator 4,
verifies the remaining three still finalize, confirms the monitor alerts on the
unreachable validator, restarts it, verifies catch-up, and runs checkpoint
verify.

Result: n1-n3 advanced to height 10 with validator 4 down; monitor exited 1 with
a `reachable` alert; validator 4 recovered to height 14; checkpoint verified.
Single-host local evidence only; not multi-host.
