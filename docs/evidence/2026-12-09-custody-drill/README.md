# Key custody and start-guard drill, 2026-12-09

Runs a disposable local `svc-local-*` node, stops it, encrypts the CometBFT
validator key into the default vault, verifies `validator-key status`, proves
that `svc-node start` refuses a vault-only start, decrypts the key, compares
SHA-256, restores it and restarts the node.

Result: initial height 3, restored height 4, decrypt hash match, start guard
blocked. Single-host local evidence only; no public network or production key.
