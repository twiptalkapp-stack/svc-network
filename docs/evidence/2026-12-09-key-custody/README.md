# Validator key custody evidence — 2026-12-09

Scope: disposable `svc-local-keyev-1` home created with `svc-node init` on
loopback. No private key is printed, copied or committed. Only public identity
and custody metadata appear here.

## Files

| File | SHA-256 | Shows |
|---|---|---|
| `local-file-status.json` | `d89986fa08d80e5e6f88f8aac38cb92c137fbaa6bcf1acf62bcdb46735fd3b4c` | 0600 key files, 0700 dirs, `signer_mode: local-file`, `key_at_rest: plaintext-json`, `hsm: false` |
| `remote-socket-status.json` | `1a0ac663873348d45c985df8f1a582c613a57a0024e8b0f97dc809168c51c58b` | `priv_validator_laddr` set; `signer_mode: remote-socket`, `remote_signer_configured: true`, still `key_at_rest: plaintext-json`, `hsm: false` |

The remote-socket run only edits the config address. It does not start a remote
signer and does not prove that remote signing works.

## Reproduce

```bash
go build -o /tmp/svc-node ./cmd/svc-node
D=$(mktemp -d)
/tmp/svc-node init --home "$D" --moniker keyev \
  --chain-id svc-local-keyev-1 --network-id svc-local-keyev-1 \
  --rpc-port 28657 --p2p-port 28656 --p2p-host 127.0.0.1 \
  --rpc-host 127.0.0.1 --abci-port 28658
/tmp/svc-node validator-key status --home "$D"
sed -i 's|^priv_validator_laddr = .*|priv_validator_laddr = "tcp://127.0.0.1:28659"|' \
  "$D/config/config.toml"
/tmp/svc-node validator-key status --home "$D"
rm -rf "$D"
```

## Limits

- This is not an HSM, TPM or remote-signer test.
- CometBFT v0.38.27 `FilePV` stores the validator key as plaintext JSON.
- OS full-disk encryption is still required for a powered-off laptop.
