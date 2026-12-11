# Local-first launcher package evidence

Commit: `eb74d90468a6d7c8ae8c0937fe29a6477fd5638d`

Commands:

```bash
./scripts/package-laptop.sh --out /tmp/svc-laptop-final --version 0.1.0
./scripts/verify-package.sh /tmp/svc-laptop-final/svc-laptop-0.1.0-linux-amd64.tar.gz --sums /tmp/svc-laptop-final/SHA256SUMS
./scripts/verify-package.sh /tmp/svc-laptop-final/svc-laptop-0.1.0-windows-amd64.zip --sums /tmp/svc-laptop-final/SHA256SUMS
```

Observed archive hashes:

```text
b157e156f3d84f60f83938c90230936ce5d52816baae001d140590fedb07f9e0  svc-laptop-0.1.0-linux-amd64.tar.gz
edc0b0c8bc0da47d8e8918c1f94385e964db97dc3beaabbf64114cbb1dd029e8  svc-laptop-0.1.0-windows-amd64.zip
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
