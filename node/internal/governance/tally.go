package governance

import (
	"fmt"
	"math/big"
	"strings"
)

// Option is a governance vote option.
type Option string

const (
	OptionYes        Option = "yes"
	OptionNo         Option = "no"
	OptionAbstain    Option = "abstain"
	OptionNoWithVeto Option = "no_with_veto"
)

func (o Option) Valid() bool {
	switch o {
	case OptionYes, OptionNo, OptionAbstain, OptionNoWithVeto:
		return true
	default:
		return false
	}
}

// Vote is one voter's ballot. Power is a decimal integer string in base units.
type Vote struct {
	Voter  string `json:"voter"`
	Option Option `json:"option"`
	Power  string `json:"power"`
}

// Tally is an immutable snapshot of voting power. Total is the eligible voting
// power at the snapshot height, not the sum of cast votes.
type Tally struct {
	Yes     *big.Int
	No      *big.Int
	Abstain *big.Int
	Veto    *big.Int
	Cast    *big.Int
	Total   *big.Int
}

// Outcome is the result of evaluating a tally.
type Outcome string

const (
	OutcomePassed   Outcome = "passed"
	OutcomeRejected Outcome = "rejected"
	OutcomeVetoed   Outcome = "vetoed"
	OutcomeNoQuorum Outcome = "no_quorum"
)

// NewTally returns a zero tally with the supplied eligible total.
func NewTally(total *big.Int) Tally {
	t := Tally{
		Yes: new(big.Int), No: new(big.Int), Abstain: new(big.Int),
		Veto: new(big.Int), Cast: new(big.Int), Total: new(big.Int),
	}
	if total != nil {
		t.Total.Set(total)
	}
	return t
}

// TallyVotes validates ballots and sums them. It rejects duplicate voters,
// invalid options, empty voters and non-positive power.
func TallyVotes(votes []Vote, total *big.Int) (Tally, error) {
	if total == nil || total.Sign() <= 0 {
		return Tally{}, fmt.Errorf("total voting power must be positive")
	}
	t := NewTally(total)
	seen := make(map[string]bool, len(votes))
	for i, v := range votes {
		if strings.TrimSpace(v.Voter) == "" || len(v.Voter) > 128 {
			return Tally{}, fmt.Errorf("vote %d: voter is invalid", i)
		}
		if seen[v.Voter] {
			return Tally{}, fmt.Errorf("vote %d: duplicate voter %q", i, v.Voter)
		}
		seen[v.Voter] = true
		if !v.Option.Valid() {
			return Tally{}, fmt.Errorf("vote %d: invalid option %q", i, v.Option)
		}
		power, err := parseDecimal(v.Power, false)
		if err != nil {
			return Tally{}, fmt.Errorf("vote %d: power: %w", i, err)
		}
		switch v.Option {
		case OptionYes:
			t.Yes.Add(t.Yes, power)
		case OptionNo:
			t.No.Add(t.No, power)
		case OptionAbstain:
			t.Abstain.Add(t.Abstain, power)
		case OptionNoWithVeto:
			t.Veto.Add(t.Veto, power)
		}
		t.Cast.Add(t.Cast, power)
	}
	if t.Cast.Cmp(t.Total) > 0 {
		return Tally{}, fmt.Errorf("cast voting power %s exceeds eligible total %s", t.Cast, t.Total)
	}
	return t, nil
}

// Evaluate applies explicit params to a tally. Abstain counts toward quorum but
// is excluded from the approval denominator. This convention is a proposal and
// must be confirmed under D10 before activation.
func (t Tally) Evaluate(p Params) (Outcome, error) {
	if !p.Enabled {
		return "", ErrDisabled
	}
	if err := p.Validate(); err != nil {
		return "", err
	}
	if t.Total == nil || t.Total.Sign() <= 0 {
		return "", fmt.Errorf("total voting power must be positive")
	}
	if t.Cast.Cmp(t.Total) > 0 {
		return "", fmt.Errorf("cast voting power %s exceeds eligible total %s", t.Cast, t.Total)
	}
	if t.Cast.Sign() == 0 {
		return OutcomeNoQuorum, nil
	}
	if !atLeastBps(t.Cast, t.Total, p.QuorumBps) {
		return OutcomeNoQuorum, nil
	}
	if t.Veto.Sign() > 0 && atLeastBps(t.Veto, t.Cast, p.VetoThresholdBps) {
		return OutcomeVetoed, nil
	}
	approvalDenom := new(big.Int).Add(t.Yes, t.No)
	approvalDenom.Add(approvalDenom, t.Veto)
	if approvalDenom.Sign() == 0 {
		return OutcomeRejected, nil
	}
	if atLeastBps(t.Yes, approvalDenom, p.PassThresholdBps) {
		return OutcomePassed, nil
	}
	return OutcomeRejected, nil
}

func atLeastBps(numerator, denominator *big.Int, bps uint32) bool {
	if denominator == nil || denominator.Sign() <= 0 {
		return false
	}
	lhs := new(big.Int).Mul(numerator, big.NewInt(10000))
	rhs := new(big.Int).Mul(denominator, new(big.Int).SetUint64(uint64(bps)))
	return lhs.Cmp(rhs) >= 0
}
