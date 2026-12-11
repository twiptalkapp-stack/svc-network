# Physical host attestation template

Each operator signs their own copy. The coordinator must not sign on behalf of an
operator. Use a real signature method agreed by the founder (for example a
detached GPG signature over this file). A typed name alone is not a signature.

## Operator statement

I, **<full legal name>**, operator of host **<host name>**, attest that:

1. I personally control the physical machine described below. It is not a VM,
   WSL instance, container, cloud instance or a machine shared with another
   operator in this run.
2. I installed the SVC artifact whose SHA-256 is recorded in this bundle, and I
   verified the hash before running it.
3. I ran the commands and observed the results recorded in my evidence JSON and
   logs. I did not copy results from another host.
4. I did not send, copy, print or disclose any private key, vault password or
   seed phrase. My key was generated on this host and remains on this host or in
   my sealed backup.
5. I observed the restart, partition/rejoin and power-loss steps assigned to my
   host, or I was present when they were performed.
6. I understand this is a private test chain and not a mainnet authorization.

## Host identity

| Field | Value |
|---|---|
| Host name | |
| Manufacturer / model | |
| Serial number or asset tag | |
| Physical location | |
| Windows edition/version/build, or Linux kernel | |
| CPU / RAM | |
| P2P address (non-loopback) | |
| SSH account (not a shared account) | |
| Artifact SHA-256 | |
| Genesis SHA-256 | |
| Node home | |
| Operator name | |
| Operator contact | |
| Date/time UTC | |

## Evidence references

| Item | File or value |
|---|---|
| Collector JSON | |
| Collector JSON SHA-256 | |
| Start log | |
| Restart/rejoin log | |
| Partition log | |
| Power-loss log | |
| Photo of serial/asset tag | |
| Photo of OS About page | |

## Signature

Signature method: **<GPG key fingerprint / other approved method>**

Signature file: **<path>**

Signed at (UTC): **<timestamp>**

## Reviewer check

| Check | Result | Reviewer |
|---|---|---|
| Host serial/photo matches the table | | |
| Operator identity matches the signature | | |
| Artifact and genesis hashes match the bundle | | |
| Evidence JSON hash matches `SHA256SUMS` | | |
| No private key material in the bundle | | |
| Host is not a VM or shared machine | | |
| Reviewer is independent of coordinator and operator | | |

A reviewer who cannot confirm an item marks the run failed; do not infer a pass.
