# Four-VM testnet evidence, 2026-12-09

Topology: four separate QEMU x86_64 VMs on **one physical host**, multicast L2
10.10.0.0/24, TCG emulation. This is **not** four physical laptops and **not**
four independently hosted machines. It does not satisfy the true multi-host
gate.

Result: all four VMs reached height 9 after a VM4 freeze/resume; VM1-VM3 kept
finalizing while VM4 was frozen; VM4 caught up after resume. Checkpoint create,
verify and tamper rejection also passed against the live chain.

Files:
- `evidence.json`: machine-readable result, identities, heights, checkpoint result.
- `run.log`: harness output.
- `vm1.log`..`vm4.log`: guest node logs.

No private keys, wallet files or genesis are included.
