# Windows CI runtime evidence

Source: GitHub Actions run `48272701669`, job `148194431399` on
`windows-latest`, head `c1594a8` (merged as `eaeeb89`).

The job ran Go and Rust tests, built `svc-devnet-0.1.0-windows-x64.zip`,
verified its checksum and manifest, and executed the packaged `svc-node.exe`
and `cometbft.exe` version commands. The package SHA-256 was
`9f9948ff85a1399f8f826c27ecf91c0e53d3d0e9c6715122f37d47c4b37cd437`.

This is Windows runtime evidence for the packaged binaries. It is not a
physical Windows laptop install, service, reboot or firewall rehearsal.
