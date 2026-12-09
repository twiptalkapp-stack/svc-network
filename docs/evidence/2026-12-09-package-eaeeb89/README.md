# Laptop package reproducibility on eaeeb89

Date: 2026-12-09. Source: `eaeeb899846fa06d73771a06b3f4886a451a47eb`.

Two independent builds of `scripts/package-laptop.sh --version 0.1.0` with
`SOURCE_DATE_EPOCH=0` produced byte-identical archives:

| Archive | SHA-256 |
|---|---|
| `svc-laptop-0.1.0-linux-amd64.tar.gz` | `cd782a1b201f146a26d1ab98d99d5b35ac90571a988252817f6526e3f83521dd` |
| `svc-laptop-0.1.0-windows-amd64.zip` | `ac51b3cf3805e621be237de040484e03e66667c2a861ce6c56d82c6a0782a283` |

`scripts/verify-package.sh` accepted both archives, checked the archive
checksum, every `MANIFEST.sha256` entry, rejected forbidden key/genesis files,
and ran the packaged Linux `svc-node` and `cometbft`. Windows execution is not
possible on this Linux host; the Windows CI job covers packaged `.exe`
execution.

The package checksum file now stores archive basenames rather than absolute
paths, so a verifier can use it after download. This does not change archive
bytes. No keys, genesis, seeds, checkpoints or network parameters are in the
packages.
