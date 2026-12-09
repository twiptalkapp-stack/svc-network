package governance

import (
	"math"
	"math/big"
	"testing"
)

func depositProposal() Proposal {
	return Proposal{
		ID: 1, Kind: KindText, Title: "Test proposal", Summary: "A test.",
		Proposer: "svc0000000000000000000000000000000000000000",
		Deposit:  "1000", SubmitHeight: 10, Status: StatusDeposit,
	}
}

func TestProposalLifecycle(t *testing.T) {
	p := depositProposal()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	v, err := p.BeginVoting(validParams(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != StatusVoting || v.VotingStartHeight != 20 || v.VotingEndHeight != 120 {
		t.Fatalf("unexpected voting proposal: %+v", v)
	}
	tally, err := TallyVotes([]Vote{{Voter: "a", Option: OptionYes, Power: "600"}}, big.NewInt(1000))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Finalize(validParams(), tally, 119); err == nil {
		t.Fatal("finalized before voting end")
	}
	passed, err := v.Finalize(validParams(), tally, 120)
	if err != nil {
		t.Fatal(err)
	}
	if passed.Status != StatusPassed || passed.ExecutionHeight != 130 {
		t.Fatalf("unexpected passed proposal: %+v", passed)
	}
	if _, err := passed.Execute(129); err == nil {
		t.Fatal("executed before timelock")
	}
	executed, err := passed.Execute(130)
	if err != nil {
		t.Fatal(err)
	}
	if executed.Status != StatusExecuted {
		t.Fatalf("unexpected executed proposal: %+v", executed)
	}
}

func TestProposalVetoAndReject(t *testing.T) {
	p, err := depositProposal().BeginVoting(validParams(), 20)
	if err != nil {
		t.Fatal(err)
	}
	veto, _ := TallyVotes([]Vote{{Voter: "a", Option: OptionNoWithVeto, Power: "600"}}, big.NewInt(1000))
	got, err := p.Finalize(validParams(), veto, 120)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusVetoed || got.ExecutionHeight != 0 {
		t.Fatalf("unexpected veto proposal: %+v", got)
	}
	reject, _ := TallyVotes([]Vote{{Voter: "a", Option: OptionNo, Power: "600"}}, big.NewInt(1000))
	got, err = p.Finalize(validParams(), reject, 120)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusRejected {
		t.Fatalf("unexpected rejected proposal: %+v", got)
	}
}

func TestProposalRequiresEnabledGovernance(t *testing.T) {
	p := depositProposal()
	if _, err := p.BeginVoting(Disabled(), 20); err != ErrDisabled {
		t.Fatalf("disabled begin error = %v", err)
	}
	v, err := p.BeginVoting(validParams(), 20)
	if err != nil {
		t.Fatal(err)
	}
	tally, _ := TallyVotes([]Vote{{Voter: "a", Option: OptionYes, Power: "600"}}, big.NewInt(1000))
	if _, err := v.Finalize(Disabled(), tally, 120); err != ErrDisabled {
		t.Fatalf("disabled finalize error = %v", err)
	}
}

func TestProposalDepositAndStatusValidation(t *testing.T) {
	p := depositProposal()
	p.Deposit = "999"
	if _, err := p.BeginVoting(validParams(), 20); err == nil {
		t.Fatal("below-minimum deposit was accepted")
	}
	p = depositProposal()
	p.Status = StatusVoting
	if err := p.Validate(); err == nil {
		t.Fatal("voting proposal without heights was accepted")
	}
	p = depositProposal()
	p.Kind = "treasury_spend"
	if err := p.Validate(); err == nil {
		t.Fatal("treasury spend kind was accepted")
	}
	p = depositProposal()
	p.Title = ""
	if err := p.Validate(); err == nil {
		t.Fatal("empty title was accepted")
	}
	p = depositProposal()
	p.Deposit = "-1"
	if err := p.Validate(); err == nil {
		t.Fatal("negative deposit was accepted")
	}
}

func TestProposalHeightOverflow(t *testing.T) {
	p := depositProposal()
	params := validParams()
	params.VotingPeriodBlocks = 10
	if _, err := p.BeginVoting(params, math.MaxUint64-5); err == nil {
		t.Fatal("voting height overflow was accepted")
	}
	v, err := p.BeginVoting(params, 20)
	if err != nil {
		t.Fatal(err)
	}
	tally, _ := TallyVotes([]Vote{{Voter: "a", Option: OptionYes, Power: "600"}}, big.NewInt(1000))
	if _, err := v.Finalize(params, tally, math.MaxUint64-5); err == nil {
		t.Fatal("timelock height overflow was accepted")
	}
}
