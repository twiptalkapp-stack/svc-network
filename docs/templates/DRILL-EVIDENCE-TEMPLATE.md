# Drill evidence record template

Use one copy per drill. Do not combine a failed run with a later passing run.
Do not record a result that was not observed on the named host.

## 1. Identification

| Field | Value |
|---|---|
| Drill ID | |
| Drill type | power loss / partition and rejoin / disk full / clock skew / restart / signer rollback attempt |
| Date and time UTC | |
| Operator legal name | |
| Host name and serial/asset tag | |
| Physical or virtual | |
| Network and chain ID | |
| Source commit | |
| Artifact SHA-256 | |
| Genesis SHA-256 | |
| Node home | |
| Coordinator | |
| Independent reviewer | |

## 2. Preconditions

- [ ] Artifact hash verified locally before execution.
- [ ] Genesis hash matches the approved value.
- [ ] The node reached the stated starting height and was not catching up.
- [ ] The peer set and P2P address are recorded.
- [ ] A backup exists and its restore path was tested separately.
- [ ] The stop conditions below are understood.

## 3. Stop conditions

Stop the drill and record a failure if any of the following occurs:

- the node signs two different payloads at the same height, round and step;
- the signer watermark regresses;
- the node reports a different genesis or app hash from its peers;
- a private key, vault password or seed phrase leaves the host;
- the node cannot rejoin after the stated recovery window;
- the operator cannot explain an observed result from logs.

## 4. Commands and observations

| Step | Command or action | Expected | Observed | Timestamp UTC | Height |
|---|---|---|---|---|---|
| 1 | | | | | |
| 2 | | | | | |
| 3 | | | | | |

## 5. Result

| Field | Value |
|---|---|
| Result | pass / fail / inconclusive |
| First failing step | |
| Peer height at failure | |
| Recovery action | |
| Time to rejoin | |
| App hash after rejoin | |
| Signer watermark before | |
| Signer watermark after | |
| Double-sign observed | yes / no |

## 6. Evidence bundle

```
docs/evidence/YYYY-MM-DD-<drill>/
  README.md
  drill.json
  run.log
  monitor-before.json
  monitor-during.json
  monitor-after.json
  SHA256SUMS
```

Every file in the bundle must be listed in `SHA256SUMS`. Run
`python3 scripts/check-evidence.py` and record the exit code.

## 7. Attestation

I, **<full legal name>**, attest that I personally ran or directly observed
the steps above on the named host, and that the recorded results are what I
observed. I did not copy results from another host.

Signature method: **<GPG key fingerprint or other founder-approved method>**

Signature:

## 8. Reviewer check

- [ ] The reviewer is independent of the operator and coordinator.
- [ ] The reviewer re-ran the evidence verifier and recorded the exit code.
- [ ] The reviewer checked the host identity, serial/asset tag and artifact hash.
- [ ] The reviewer confirmed the bundle checksums.
- [ ] The reviewer confirmed that no failed run was merged with a later run.
