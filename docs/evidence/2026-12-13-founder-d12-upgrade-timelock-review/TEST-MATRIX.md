# D12 upgrade-timelock and legacy RewardPool test matrix

Status: **DESIGN/REVIEW ONLY. TESTS NOT IMPLEMENTED OR RUN.**

Go was unavailable in the review environment. This matrix defines acceptance
tests for the recommended narrow on-chain schedule-plan design and the
fail-closed legacy `RewardPool` migration.

## 1. Schedule plan and timelock

| Test | Purpose | Expected result |
|---|---|---|
| `TestParticipationScheduleProposalRequiresAuthority` | Only the approved schedule authority may propose | Unauthorized proposer rejected |
| `TestParticipationScheduleTimelockNotElapsed` | Activation before timelock end is rejected | No activation |
| `TestParticipationScheduleActivationAtHeight` | Activation at/after timelock switches active hash | Active hash changes once |
| `TestParticipationScheduleCancelBeforeActivation` | Cancel before activation | Pending plan canceled; no release |
| `TestParticipationScheduleCancelAfterActivationRejected` | Cancel after activation | Rejected |
| `TestParticipationScheduleReplayRejected` | Duplicate propose/cancel replay | Rejected |
| `TestParticipationScheduleDomainBinding` | Chain/domain binding | Cross-chain/type replay rejected |
| `TestParticipationScheduleExpiryRejected` | Expired proposal | Rejected |
| `TestParticipationScheduleHashMismatchRejected` | Canonical schedule/hash mismatch | Rejected |
| `TestParticipationScheduleOnePendingPlan` | Only one pending plan | Second proposal rejected |
| `TestParticipationScheduleUnsupportedBinaryFailsClosed` | Unknown active hash | No release; state fails closed |
| `TestParticipationPauseOnlyCannotAmend` | Pause authority cannot change hash | Rejected |
| `TestParticipationPauseCannotRedirect` | Pause cannot move funds | No balance change |
| `TestParticipationUnpauseRequiresTimelock` | Early unpause | Rejected |
| `TestParticipationUnpauseAuthority` | Only approved authority/upgrade | Unauthorized rejected |

## 2. Deterministic release

| Test | Purpose | Expected result |
|---|---|---|
| `TestZeroReleaseDefault` | Default state | `Released=0`; no release |
| `TestReleaseAtEpoch` | Due epoch | Scheduled bounded amount released |
| `TestNoReleaseBeforeStart` | Before start epoch | No release |
| `TestNoReleaseAfterEnd` | After end condition | No release |
| `TestPerEpochCap` | Per-epoch bound | Amount capped |
| `TestTotalCap` | 6.5B cumulative bound | Amount capped; no over-release |
| `TestRemainingReserve` | Reserve bound | Amount capped by reserve |
| `TestDoubleReleaseRejected` | Same epoch twice | Rejected/idempotent |
| `TestRestartDoesNotReRelease` | Reload state | No duplicate release |
| `TestNoCatchUpOrBoundedCatchUp` | Missed epochs | Policy-defined behavior |
| `TestFixedDestination` | Destination | Only participation reward pool |
| `TestNoMint` | All release paths | `MaxSupply` unchanged |

## 3. Supply and accounting

| Test | Purpose | Expected result |
|---|---|---|
| `TestParticipationReservedReleasedInvariant` | `reserved + released == 6.5B` | Holds |
| `TestParticipationReleasedEqualsPoolPlusDistributed` | `released == pool + distributed` | Holds |
| `TestSupplyConservationWithParticipation` | Full supply equation | Holds |
| `TestFeesSeparateFromParticipation` | Fee credit | No participation change |
| `TestTreasuryBondSeparateFromParticipation` | Treasury principal | Not in participation pool |
| `TestSlashingDoesNotTouchParticipationPool` | Slash bonded/unbonding | Participation pool unchanged |
| `TestNoNegativeParticipationAmounts` | Fuzz/edge | Rejected |

## 4. Legacy RewardPool migration

| Test | Purpose | Expected result |
|---|---|---|
| `TestMigrationNonZeroRewardPoolUnclassifiedFailsClosed` | Non-zero old pool, no classification | Migration fails; original untouched |
| `TestMigrationClassifiesLegacyRewardPool` | Explicit classification | Old pool moved to legacy; participation pool zero |
| `TestLegacyRewardPoolNotParticipation` | Invariant | Legacy not counted as released |
| `TestLegacyRewardPoolNotDistributed` | Distribution | Legacy not paid as participation |
| `TestSupplyViewLegacyRewardPoolSeparate` | Query view | Separate fields |
| `TestMigrationV2ToV3WithLegacyPool` | Migration | Deterministic v3 |
| `TestMigrationV1ToV3` | Migration chain | 1→2→3 works |
| `TestMigrationV3ByteIdentical` | Already v3 | Unchanged |
| `TestMigrationRejectsMalformedRewardPool` | Bad amount | Rejected |
| `TestMigrationRejectsPendingSchedulePlanWithoutPolicy` | Pending plan | Rejected unless approved |
| `FuzzLegacyRewardPoolMigration` | Random pool values | No misclassification |

## 5. Sequencing with dual-funding schema migration

| Phase | Work | Gate |
|---|---|---|
| 0 | Decide D12 schedule/authority and dual-funding implementation order | Founder approval; no code |
| 1 | Refactor migration to a version chain (1→2→3, later 3→4) | Migration tests; current state byte-identical |
| 2 | Add D12 fields and zero-release default; legacy pool classification | D12 invariants; fail-closed tests |
| 3 | Add schedule plan/timelock/pause transactions | Authority/replay/timelock tests |
| 4 | Add deterministic release hook and accounting | Release/cap/idempotency tests |
| 5 | Add dual-funding fields (if approved) as a separate migration | Dual-funding tests; no cross-contamination |
| 6 | External audit, testnet rehearsal, activation decision | Audit and founder GO; no automatic Mainnet |

## 6. Failure-mode tests

- Empty/invalid schedule hash.
- Start epoch after end epoch.
- Epoch length zero.
- Per-epoch cap zero or greater than total cap.
- Total cap greater than 6.5B or less than released.
- Paused at activation.
- Unpause before timelock.
- Cancel after activation.
- Duplicate activation.
- Unknown binary schedule hash.
- Migration with non-zero unclassified `RewardPool`.
- Migration with pending plan.
- Migration with malformed amounts.
- State reload after release.
- Backup/output conflict.
- Invariant failure during migration.

## 7. Limitations

- No Go tests were run; Go was unavailable.
- No tests are implemented.
- No numeric values or authority identities are approved.
- This is an internal review, not an external audit.
