# Security policy

## Reporting a vulnerability

Do not open a public issue for a security vulnerability. Use GitHub's private
vulnerability reporting for this repository (Security tab -> Report a
vulnerability). Include a description, affected commit, and reproduction steps.

## Scope

This repository contains the SVC validator supervisor (`svc-validator`), its
build scripts, CI workflow, configuration templates and documentation. It does
not contain the SVC consensus node, genesis files, network parameters or keys.

## Key and secret handling

- Never commit validator keys, node keys, seed phrases, wallet files, `.env`
  files or credentials. `.gitignore` and the CI `secret-scan` job enforce this.
- Builds and release archives must never contain key material.
- Generate validator keys locally with the official SVC node tooling.
- Backups exclude key material unless explicitly requested.

## Mainnet

Mainnet is fail-closed. Enabling it requires verified official parameters, both
security flags in `config/mainnet.toml`, and the
`SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK` environment variable. Do not enable
mainnet without founder approval and a completed security review.

## Release integrity

Release artifacts must be accompanied by SHA-256 checksums. Do not trust an
artifact whose checksum was not obtained through an independent, official
channel.
