# Local-first launcher package evidence

Commit: `2bb865e908afee27751a60fba6d36daea9bd3136`

Commands:

```bash
./scripts/package-laptop.sh --out /tmp/svc-laptop-final --version 0.1.0
./scripts/verify-package.sh /tmp/svc-laptop-final/svc-laptop-0.1.0-linux-amd64.tar.gz --sums /tmp/svc-laptop-final/SHA256SUMS
./scripts/verify-package.sh /tmp/svc-laptop-final/svc-laptop-0.1.0-windows-amd64.zip --sums /tmp/svc-laptop-final/SHA256SUMS
```

Observed archive hashes:

```text
3953143ed92df4a50746c2e91df0b2928e03c78cfd1cbf255d4ddd56ae2ac447  svc-laptop-0.1.0-linux-amd64.tar.gz
730156870c17878ba944c9f6e0a0cb0701a3235d9d086e8cc818a25e284af9e3  svc-laptop-0.1.0-windows-amd64.zip
```

Verifier results:

```text
ok: svc-laptop-0.1.0-linux-amd64.tar.gz ... binaries_run=svc-node,svc-launcher,cometbft
ok: svc-laptop-0.1.0-windows-amd64.zip ... pe_x64_checked=4 binaries_run=none
```

The Linux package ran `svc-node`, `svc-launcher` and CometBFT version commands.
The Windows package passed manifest and PE x64 checks but was not executed on a
physical Windows host in this run. No keys, genesis or network parameters are
included.
