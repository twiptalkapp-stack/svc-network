package governance

import (
	"fmt"
	"math"
	"strings"
)

// Kind is the proposal category. Treasury spend and minting are intentionally
// absent until monetary policy is approved.
type Kind string

const (
	KindText            Kind = "text"
	KindParameterChange Kind = "parameter_change"
	KindSoftwareUpgrade Kind = "software_upgrade"
)

func (k Kind) Valid() bool {
	switch k {
	case KindText, KindParameterChange, KindSoftwareUpgrade:
		return true
	default:
		return false
	}
}

// Status is the proposal lifecycle state.
type Status string

const (
	StatusDeposit  Status = "deposit"
	StatusVoting   Status = "voting"
	StatusPassed   Status = "passed"
	StatusRejected Status = "rejected"
	StatusVetoed   Status = "vetoed"
	StatusExecuted Status = "executed"
)

// Proposal is the governance proposal state machine. It stores no votes; a
// caller supplies a tally snapshot at finalization.
type Proposal struct {
	ID                uint64 `json:"id"`
	Kind              Kind   `json:"kind"`
	Title             string `json:"title"`
	Summary           string `json:"summary"`
	Proposer          string `json:"proposer"`
	Deposit           string `json:"deposit"`
	SubmitHeight      uint64 `json:"submit_height"`
	VotingStartHeight uint64 `json:"voting_start_height"`
	VotingEndHeight   uint64 `json:"voting_end_height"`
	ExecutionHeight   uint64 `json:"execution_height"`
	Status            Status `json:"status"`
}

// Validate checks structural invariants only. It does not activate anything.
func (p Proposal) Validate() error {
	if p.ID == 0 {
		return fmt.Errorf("proposal id must be greater than zero")
	}
	if !p.Kind.Valid() {
		return fmt.Errorf("invalid proposal kind %q", p.Kind)
	}
	if strings.TrimSpace(p.Title) == "" || len(p.Title) > 200 {
		return fmt.Errorf("title must be 1..200 bytes")
	}
	if len(p.Summary) > 10000 {
		return fmt.Errorf("summary is too long")
	}
	if strings.TrimSpace(p.Proposer) == "" || len(p.Proposer) > 128 {
		return fmt.Errorf("proposer is invalid")
	}
	deposit, err := parseDecimal(p.Deposit, true)
	if err != nil {
		return fmt.Errorf("deposit: %w", err)
	}
	if p.SubmitHeight == 0 {
		return fmt.Errorf("submit_height must be greater than zero")
	}
	switch p.Status {
	case StatusDeposit:
		if p.VotingStartHeight != 0 || p.VotingEndHeight != 0 || p.ExecutionHeight != 0 {
			return fmt.Errorf("deposit proposal must not have voting or execution heights")
		}
	case StatusVoting:
		if p.VotingStartHeight == 0 || p.VotingEndHeight <= p.VotingStartHeight || p.ExecutionHeight != 0 {
			return fmt.Errorf("voting proposal has invalid heights")
		}
	case StatusPassed:
		if p.VotingStartHeight == 0 || p.VotingEndHeight <= p.VotingStartHeight || p.ExecutionHeight == 0 {
			return fmt.Errorf("passed proposal has invalid heights")
		}
	case StatusRejected, StatusVetoed:
		if p.VotingStartHeight == 0 || p.VotingEndHeight <= p.VotingStartHeight || p.ExecutionHeight != 0 {
			return fmt.Errorf("finished proposal has invalid heights")
		}
	case StatusExecuted:
		if p.VotingStartHeight == 0 || p.VotingEndHeight <= p.VotingStartHeight || p.ExecutionHeight == 0 {
			return fmt.Errorf("executed proposal has invalid heights")
		}
	default:
		return fmt.Errorf("invalid proposal status %q", p.Status)
	}
	if (p.Status == StatusVoting || p.Status == StatusPassed || p.Status == StatusExecuted) && deposit.Sign() == 0 {
		return fmt.Errorf("voting proposal must have a positive deposit")
	}
	return nil
}

// BeginVoting moves a deposit proposal into its voting window. It requires an
// enabled, fully specified governance configuration.
func (p Proposal) BeginVoting(params Params, height uint64) (Proposal, error) {
	if err := p.Validate(); err != nil {
		return Proposal{}, err
	}
	if !params.Enabled {
		return Proposal{}, ErrDisabled
	}
	if err := params.Validate(); err != nil {
		return Proposal{}, err
	}
	if p.Status != StatusDeposit {
		return Proposal{}, fmt.Errorf("proposal %d is %s, not deposit", p.ID, p.Status)
	}
	deposit, _ := parseDecimal(p.Deposit, true)
	minDeposit, _ := parseDecimal(params.MinDeposit, false)
	if deposit.Cmp(minDeposit) < 0 {
		return Proposal{}, fmt.Errorf("deposit %s is below minimum %s", p.Deposit, params.MinDeposit)
	}
	if height == 0 {
		return Proposal{}, fmt.Errorf("height must be greater than zero")
	}
	end, err := addHeight(height, params.VotingPeriodBlocks)
	if err != nil {
		return Proposal{}, err
	}
	p.Status = StatusVoting
	p.VotingStartHeight = height
	p.VotingEndHeight = end
	return p, nil
}

// Finalize closes voting and records the outcome. It never executes a proposal.
func (p Proposal) Finalize(params Params, tally Tally, height uint64) (Proposal, error) {
	if err := p.Validate(); err != nil {
		return Proposal{}, err
	}
	if !params.Enabled {
		return Proposal{}, ErrDisabled
	}
	if err := params.Validate(); err != nil {
		return Proposal{}, err
	}
	if p.Status != StatusVoting {
		return Proposal{}, fmt.Errorf("proposal %d is %s, not voting", p.ID, p.Status)
	}
	if height < p.VotingEndHeight {
		return Proposal{}, fmt.Errorf("voting ends at height %d, current height is %d", p.VotingEndHeight, height)
	}
	outcome, err := tally.Evaluate(params)
	if err != nil {
		return Proposal{}, err
	}
	switch outcome {
	case OutcomePassed:
		exec, err := addHeight(height, params.TimelockBlocks)
		if err != nil {
			return Proposal{}, err
		}
		p.Status = StatusPassed
		p.ExecutionHeight = exec
	case OutcomeVetoed:
		p.Status = StatusVetoed
		p.ExecutionHeight = 0
	default:
		p.Status = StatusRejected
		p.ExecutionHeight = 0
	}
	return p, nil
}

// Execute marks a passed proposal executed after its timelock. It does not
// apply parameter changes; that requires a separate, audited execution path.
func (p Proposal) Execute(height uint64) (Proposal, error) {
	if err := p.Validate(); err != nil {
		return Proposal{}, err
	}
	if p.Status != StatusPassed {
		return Proposal{}, fmt.Errorf("proposal %d is %s, not passed", p.ID, p.Status)
	}
	if height < p.ExecutionHeight {
		return Proposal{}, fmt.Errorf("timelock ends at height %d, current height is %d", p.ExecutionHeight, height)
	}
	p.Status = StatusExecuted
	return p, nil
}

func addHeight(a, b uint64) (uint64, error) {
	if b > math.MaxUint64-a {
		return 0, fmt.Errorf("height overflow")
	}
	return a + b, nil
}
