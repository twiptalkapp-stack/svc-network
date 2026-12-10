package ledger

import (
	"testing"
)

// These tests exercise the adversarial path the earlier implementation missed:
// a validator that equivocates and then undelegates before evidence is
// processed. Evidence slashing must follow the stake into the unbonding queue
// for entries that were still bonded at the infraction height.

func TestUnbondingStakeIsSlashedForEvidence(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	f.state.Height = 1
	mustApply(t, f.state, f.treasury, &Tx{Type: TxUndelegate, Validator: id, Amount: testSelfBond})

	v := f.state.Staking.Validators[id]
	if v.Status != StatusInactive {
		t.Fatalf("expected inactive validator after full self unbond, got %s", v.Status)
	}
	if len(f.state.Staking.Unbonding) != 1 {
		t.Fatalf("expected one unbonding entry, got %d", len(f.state.Staking.Unbonding))
	}
	entry := f.state.Staking.Unbonding[0]
	if entry.CreationHeight != 1 {
		t.Fatalf("creation height %d, want 1", entry.CreationHeight)
	}

	events := f.state.ProcessMisbehavior([]Evidence{{
		Type: "duplicate_vote", Height: 1, Time: f.state.LastBlockTime, ConsensusAddress: id,
	}}, 2, f.state.LastBlockTime+1)
	if len(events) != 1 || events[0].Type != "slash" {
		t.Fatalf("expected one slash event, got %+v", events)
	}
	wantSlash := mulBps(testSelfBond, 500)
	if f.state.Staking.TotalSlashed != wantSlash {
		t.Fatalf("slashed %s, want %s", f.state.Staking.TotalSlashed, wantSlash)
	}
	if f.state.Staking.Burned != wantSlash {
		t.Fatalf("burned %s, want %s", f.state.Staking.Burned, wantSlash)
	}
	if v.Status != StatusTombstoned {
		t.Fatalf("status %s, want tombstoned", v.Status)
	}
	if got := f.state.Staking.Unbonding[0].Amount; got != subAmountUnsafe(testSelfBond, wantSlash) {
		t.Fatalf("unbonding amount %s, want %s", got, subAmountUnsafe(testSelfBond, wantSlash))
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}

	// Maturity must pay the post-slash amount, not the original stake.
	completion := f.state.Staking.Unbonding[0].CompletionTime
	f.state.MatureUnbonding(completion)
	if len(f.state.Staking.Unbonding) != 0 {
		t.Fatal("unbonding entry was not matured")
	}
	// The treasury operator already holds the remaining liquid allocation, so
	// compare the matured credit indirectly through supply accounting.
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestUnbondingCreatedBeforeInfractionIsNotSlashed(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	f.state.Height = 1
	// Keep the validator bonded above min_self_bond while moving part of the
	// stake into unbonding before the infraction height.
	mustApply(t, f.state, f.treasury, &Tx{Type: TxUndelegate, Validator: id, Amount: "5000000000"})
	if len(f.state.Staking.Unbonding) != 1 {
		t.Fatal("expected one unbonding entry")
	}
	before := f.state.Staking.Unbonding[0].Amount

	events := f.state.ProcessMisbehavior([]Evidence{{
		Type: "duplicate_vote", Height: 2, Time: f.state.LastBlockTime, ConsensusAddress: id,
	}}, 3, f.state.LastBlockTime+1)
	if len(events) != 1 || events[0].Type != "slash" {
		t.Fatalf("expected a slash event, got %+v", events)
	}
	if got := f.state.Staking.Unbonding[0].Amount; got != before {
		t.Fatalf("unbonding stake created before the infraction was slashed: %s -> %s", before, got)
	}
	if f.state.Staking.TotalSlashed != mulBps("5000000000", 500) {
		t.Fatalf("bonded slash %s, want %s", f.state.Staking.TotalSlashed, mulBps("5000000000", 500))
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestExpiredEvidenceIsRejectedAndNotRecorded(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	ev := Evidence{Type: "duplicate_vote", Height: 1, Time: f.state.LastBlockTime, ConsensusAddress: id}
	// testParams sets a 50 second window; process the same evidence 51 seconds
	// after the infraction.
	events := f.state.ProcessMisbehavior([]Evidence{ev}, 2, f.state.LastBlockTime+51)
	if len(events) != 1 || events[0].Type != "evidence_rejected" {
		t.Fatalf("expected evidence_rejected, got %+v", events)
	}
	if len(f.state.Staking.Evidence) != 0 {
		t.Fatal("rejected evidence must not be recorded as processed")
	}
	if f.state.Staking.Validators[id].Status != StatusBonded {
		t.Fatal("expired evidence changed the validator status")
	}
	if f.state.Staking.TotalSlashed != "0" {
		t.Fatal("expired evidence slashed stake")
	}
}

func TestFutureEvidenceIsRejected(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	events := f.state.ProcessMisbehavior([]Evidence{{
		Type: "duplicate_vote", Height: 99, Time: f.state.LastBlockTime, ConsensusAddress: id,
	}}, 2, f.state.LastBlockTime+1)
	if len(events) != 1 || events[0].Type != "evidence_rejected" {
		t.Fatalf("expected evidence_rejected, got %+v", events)
	}
	if f.state.Staking.Validators[id].Status != StatusBonded {
		t.Fatal("future evidence changed the validator status")
	}
}

func TestEvidenceForUnknownValidatorIsRejectedAndNotRecorded(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	events := f.state.ProcessMisbehavior([]Evidence{{
		Type: "duplicate_vote", Height: 1, Time: f.state.LastBlockTime, ConsensusAddress: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	}}, 2, f.state.LastBlockTime+1)
	if len(events) != 1 || events[0].Type != "evidence_rejected" {
		t.Fatalf("expected evidence_rejected, got %+v", events)
	}
	if len(f.state.Staking.Evidence) != 0 {
		t.Fatal("evidence for an unknown validator must not be recorded")
	}
}

func TestEvidenceWindowMustFitInsideUnbonding(t *testing.T) {
	p := testParams()
	p.EvidenceMaxAgeSeconds = 0
	if err := ValidateStakingParams(&p); err == nil {
		t.Fatal("zero evidence window was accepted")
	}
	p = testParams()
	p.UnbondingSeconds = 10
	p.EvidenceMaxAgeSeconds = 50
	if err := ValidateStakingParams(&p); err == nil {
		t.Fatal("evidence window larger than the unbonding period was accepted")
	}
}

func TestReDelegateReactivatesInactiveValidator(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	f.state.Height = 1
	mustApply(t, f.state, f.treasury, &Tx{Type: TxUndelegate, Validator: id, Amount: testSelfBond})
	if f.state.Staking.Validators[id].Status != StatusInactive {
		t.Fatal("validator should be inactive after full self unbond")
	}
	// The operator can restore the approved minimum self bond and rejoin.
	mustApply(t, f.state, f.treasury, &Tx{Type: TxDelegate, Validator: id, Amount: "100000000"})
	v := f.state.Staking.Validators[id]
	if v.Status != StatusBonded {
		t.Fatalf("status %s, want bonded", v.Status)
	}
	if !f.state.Staking.PendingUpdate {
		t.Fatal("reactivation did not request a validator update")
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckInvariantsRejectsUnbondingForUnknownValidator(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	f.state.Height = 1
	mustApply(t, f.state, f.treasury, &Tx{Type: TxUndelegate, Validator: f.validatorIDs[0], Amount: "1000000000"})
	f.state.Staking.Unbonding[0].Validator = "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
	if err := f.state.CheckInvariants(); err == nil {
		t.Fatal("invariant check accepted unbonding for an unknown validator")
	}
}

func TestCheckInvariantsRejectsActivePowerOutsideSet(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	f.state.Staking.ActivePower[f.validatorIDs[0]+"0"] = 1
	if err := f.state.CheckInvariants(); err == nil {
		t.Fatal("invariant check accepted active power outside the active set")
	}
}

func TestTombstonedValidatorCannotReturnToActiveSet(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	f.state.ProcessMisbehavior([]Evidence{{
		Type: "duplicate_vote", Height: 1, Time: f.state.LastBlockTime, ConsensusAddress: id,
	}}, 2, f.state.LastBlockTime+1)
	updates := f.state.Staking.EndBlock(2)
	for _, u := range updates {
		if u.Power != 0 {
			t.Fatalf("tombstoned validator received power %d", u.Power)
		}
	}
	if _, ok := f.state.Staking.ActivePower[id]; ok {
		t.Fatal("tombstoned validator is in active power")
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}
