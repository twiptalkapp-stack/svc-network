// Package governance contains parameter-gated governance validation, tally and
// lifecycle logic. It is deliberately not wired into the ledger, consensus or
// transaction set yet. Governance is disabled by default and carries no
// parameter values until D10/D12 are approved.
package governance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
)

// ErrDisabled is returned by operations that require active governance.
var ErrDisabled = errors.New("governance is disabled; D10/D12 parameters are not approved")

// DepositOutcome is the explicit rule for a proposal deposit when a proposal
// reaches a terminal state. It has no default and is a founder decision.
type DepositOutcome string

const (
	DepositRefund   DepositOutcome = "refund"
	DepositBurn     DepositOutcome = "burn"
	DepositTreasury DepositOutcome = "treasury"
)

func (d DepositOutcome) Valid() bool {
	switch d {
	case DepositRefund, DepositBurn, DepositTreasury:
		return true
	default:
		return false
	}
}

// Params is the complete governance configuration. There are no defaults. A
// disabled configuration must be empty; an enabled configuration must set every
// field explicitly.
type Params struct {
	Enabled            bool           `json:"enabled"`
	Denom              string         `json:"denom"`
	MinDeposit         string         `json:"min_deposit"`
	VotingPeriodBlocks uint64         `json:"voting_period_blocks"`
	TimelockBlocks     uint64         `json:"timelock_blocks"`
	QuorumBps          uint32         `json:"quorum_bps"`
	PassThresholdBps   uint32         `json:"pass_threshold_bps"`
	VetoThresholdBps   uint32         `json:"veto_threshold_bps"`
	MaxOpenProposals   uint32         `json:"max_open_proposals"`
	DepositOutcome     DepositOutcome `json:"deposit_outcome"`
}

// Disabled returns the only safe configuration this build ships.
func Disabled() Params { return Params{Enabled: false} }

// Validate enforces fail-closed configuration. It never supplies a default.
func (p Params) Validate() error {
	if !p.Enabled {
		if p.Denom != "" || p.MinDeposit != "" || p.VotingPeriodBlocks != 0 ||
			p.TimelockBlocks != 0 || p.QuorumBps != 0 || p.PassThresholdBps != 0 ||
			p.VetoThresholdBps != 0 || p.MaxOpenProposals != 0 || p.DepositOutcome != "" {
			return fmt.Errorf("disabled governance must not carry any parameter values")
		}
		return nil
	}
	if strings.TrimSpace(p.Denom) == "" {
		return fmt.Errorf("denom is required")
	}
	if len(p.Denom) > 16 || strings.ContainsAny(p.Denom, " \t\r\n") {
		return fmt.Errorf("denom %q is invalid", p.Denom)
	}
	if _, err := parseDecimal(p.MinDeposit, false); err != nil {
		return fmt.Errorf("min_deposit: %w", err)
	}
	if p.VotingPeriodBlocks == 0 {
		return fmt.Errorf("voting_period_blocks must be greater than zero")
	}
	if p.TimelockBlocks == 0 {
		return fmt.Errorf("timelock_blocks must be greater than zero; instant execution is not allowed")
	}
	if p.QuorumBps == 0 || p.QuorumBps > 10000 {
		return fmt.Errorf("quorum_bps must be in 1..10000")
	}
	if p.PassThresholdBps == 0 || p.PassThresholdBps > 10000 {
		return fmt.Errorf("pass_threshold_bps must be in 1..10000")
	}
	if p.VetoThresholdBps == 0 || p.VetoThresholdBps > 10000 {
		return fmt.Errorf("veto_threshold_bps must be in 1..10000")
	}
	if p.MaxOpenProposals == 0 {
		return fmt.Errorf("max_open_proposals must be greater than zero")
	}
	if !p.DepositOutcome.Valid() {
		return fmt.Errorf("deposit_outcome must be refund, burn or treasury")
	}
	return nil
}

// LoadFile reads a strict JSON governance configuration and validates it.
func LoadFile(path string) (Params, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Params{}, err
	}
	var p Params
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return Params{}, fmt.Errorf("decode governance config: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Params{}, fmt.Errorf("decode governance config: unexpected trailing data")
	}
	if err := p.Validate(); err != nil {
		return Params{}, err
	}
	return p, nil
}

func parseDecimal(s string, allowZero bool) (*big.Int, error) {
	if s == "" {
		return nil, fmt.Errorf("value is empty")
	}
	if len(s) > 40 {
		return nil, fmt.Errorf("value is too large")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return nil, fmt.Errorf("value %q is not a decimal integer", s)
		}
	}
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, fmt.Errorf("value %q cannot be parsed", s)
	}
	if !allowZero && v.Sign() == 0 {
		return nil, fmt.Errorf("value must be greater than zero")
	}
	return v, nil
}
