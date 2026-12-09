package governance

import (
	"math/big"
	"testing"
)

func bigInt(s string) *big.Int {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic(s)
	}
	return v
}

func TestTallyVotesAndEvaluate(t *testing.T) {
	p := validParams()
	tally, err := TallyVotes([]Vote{
		{Voter: "a", Option: OptionYes, Power: "400"},
		{Voter: "b", Option: OptionNo, Power: "100"},
		{Voter: "c", Option: OptionAbstain, Power: "100"},
	}, bigInt("1000"))
	if err != nil {
		t.Fatal(err)
	}
	if tally.Cast.String() != "600" || tally.Yes.String() != "400" {
		t.Fatalf("unexpected tally: %+v", tally)
	}
	outcome, err := tally.Evaluate(p)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomePassed {
		t.Fatalf("outcome %s, want passed", outcome)
	}
}

func TestTallyNoQuorum(t *testing.T) {
	p := validParams()
	tally, err := TallyVotes([]Vote{{Voter: "a", Option: OptionYes, Power: "100"}}, bigInt("1000"))
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := tally.Evaluate(p)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomeNoQuorum {
		t.Fatalf("outcome %s, want no_quorum", outcome)
	}
}

func TestTallyVeto(t *testing.T) {
	p := validParams()
	tally, err := TallyVotes([]Vote{
		{Voter: "a", Option: OptionYes, Power: "300"},
		{Voter: "b", Option: OptionNoWithVeto, Power: "300"},
	}, bigInt("1000"))
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := tally.Evaluate(p)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomeVetoed {
		t.Fatalf("outcome %s, want vetoed", outcome)
	}
}

func TestTallyAbstainExcludedFromApproval(t *testing.T) {
	p := validParams()
	p.PassThresholdBps = 5001
	tally, err := TallyVotes([]Vote{
		{Voter: "a", Option: OptionYes, Power: "100"},
		{Voter: "b", Option: OptionNo, Power: "100"},
		{Voter: "c", Option: OptionAbstain, Power: "800"},
	}, bigInt("1000"))
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := tally.Evaluate(p)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomeRejected {
		t.Fatalf("outcome %s, want rejected with strict threshold", outcome)
	}
	p.PassThresholdBps = 5000
	outcome, err = tally.Evaluate(p)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomePassed {
		t.Fatalf("outcome %s, want passed at exact threshold", outcome)
	}
}

func TestTallyRejectsInvalidVotes(t *testing.T) {
	total := bigInt("1000")
	cases := map[string][]Vote{
		"duplicate": {{Voter: "a", Option: OptionYes, Power: "1"}, {Voter: "a", Option: OptionNo, Power: "1"}},
		"option":    {{Voter: "a", Option: "maybe", Power: "1"}},
		"zero":      {{Voter: "a", Option: OptionYes, Power: "0"}},
		"negative":  {{Voter: "a", Option: OptionYes, Power: "-1"}},
		"voter":     {{Voter: " ", Option: OptionYes, Power: "1"}},
		"power":     {{Voter: "a", Option: OptionYes, Power: "x"}},
	}
	for name, votes := range cases {
		if _, err := TallyVotes(votes, total); err == nil {
			t.Fatalf("%s votes were accepted", name)
		}
	}
	if _, err := TallyVotes(nil, nil); err == nil {
		t.Fatal("nil total was accepted")
	}
	if _, err := TallyVotes(nil, big.NewInt(0)); err == nil {
		t.Fatal("zero total was accepted")
	}
}

func TestEvaluateDisabled(t *testing.T) {
	if _, err := NewTally(bigInt("1")).Evaluate(Disabled()); err != ErrDisabled {
		t.Fatalf("disabled evaluate error = %v", err)
	}
}

func TestTallyRejectsCastAboveTotal(t *testing.T) {
	_, err := TallyVotes([]Vote{{Voter: "a", Option: OptionYes, Power: "1001"}}, bigInt("1000"))
	if err == nil {
		t.Fatal("cast power above eligible total was accepted")
	}
	tally, err := TallyVotes([]Vote{{Voter: "a", Option: OptionYes, Power: "1000"}}, bigInt("1000"))
	if err != nil {
		t.Fatalf("cast power equal to total rejected: %v", err)
	}
	if tally.Cast.String() != "1000" {
		t.Fatalf("cast = %s, want 1000", tally.Cast)
	}
}

func TestEvaluateRejectsInconsistentCast(t *testing.T) {
	tally := NewTally(bigInt("1000"))
	tally.Cast.SetInt64(1001)
	if _, err := tally.Evaluate(validParams()); err == nil {
		t.Fatal("evaluate accepted cast power above eligible total")
	}
}

func TestTallyLargeValues(t *testing.T) {
	p := validParams()
	tally, err := TallyVotes([]Vote{
		{Voter: "a", Option: OptionYes, Power: "600000000000000000"},
		{Voter: "b", Option: OptionNo, Power: "400000000000000000"},
	}, bigInt("1000000000000000000"))
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := tally.Evaluate(p)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomePassed {
		t.Fatalf("outcome %s, want passed", outcome)
	}
}
