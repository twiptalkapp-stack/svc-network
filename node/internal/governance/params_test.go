package governance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validParams() Params {
	return Params{
		Enabled: true, Denom: "asvc", MinDeposit: "1000",
		VotingPeriodBlocks: 100, TimelockBlocks: 10,
		QuorumBps: 3340, PassThresholdBps: 5000, VetoThresholdBps: 3340,
		MaxOpenProposals: 10, DepositOutcome: DepositRefund,
	}
}

func TestDisabledParamsCarryNoValues(t *testing.T) {
	if err := Disabled().Validate(); err != nil {
		t.Fatalf("disabled params rejected: %v", err)
	}
	if err := (Params{}).Validate(); err != nil {
		t.Fatalf("zero params rejected: %v", err)
	}
	for name, p := range map[string]Params{
		"denom":           {Denom: "asvc"},
		"min_deposit":     {MinDeposit: "1"},
		"voting":          {VotingPeriodBlocks: 1},
		"timelock":        {TimelockBlocks: 1},
		"quorum":          {QuorumBps: 1},
		"pass":            {PassThresholdBps: 1},
		"veto":            {VetoThresholdBps: 1},
		"max_proposals":   {MaxOpenProposals: 1},
		"deposit_outcome": {DepositOutcome: DepositRefund},
	} {
		if err := p.Validate(); err == nil {
			t.Fatalf("disabled params with %s were accepted", name)
		}
	}
}

func TestEnabledParamsRequireEveryField(t *testing.T) {
	if err := validParams().Validate(); err != nil {
		t.Fatalf("valid params rejected: %v", err)
	}
	for name, mutate := range map[string]func(*Params){
		"denom":           func(p *Params) { p.Denom = "" },
		"min_deposit":     func(p *Params) { p.MinDeposit = "" },
		"voting":          func(p *Params) { p.VotingPeriodBlocks = 0 },
		"timelock":        func(p *Params) { p.TimelockBlocks = 0 },
		"quorum":          func(p *Params) { p.QuorumBps = 0 },
		"pass":            func(p *Params) { p.PassThresholdBps = 0 },
		"veto":            func(p *Params) { p.VetoThresholdBps = 0 },
		"max_proposals":   func(p *Params) { p.MaxOpenProposals = 0 },
		"deposit_outcome": func(p *Params) { p.DepositOutcome = "" },
	} {
		p := validParams()
		mutate(&p)
		if err := p.Validate(); err == nil {
			t.Fatalf("enabled params with missing %s were accepted", name)
		}
	}
}

func TestParamBounds(t *testing.T) {
	for name, mutate := range map[string]func(*Params){
		"quorum_high":   func(p *Params) { p.QuorumBps = 10001 },
		"pass_high":     func(p *Params) { p.PassThresholdBps = 10001 },
		"veto_high":     func(p *Params) { p.VetoThresholdBps = 10001 },
		"bad_deposit":   func(p *Params) { p.MinDeposit = "-1" },
		"zero_deposit":  func(p *Params) { p.MinDeposit = "0" },
		"huge_deposit":  func(p *Params) { p.MinDeposit = strings.Repeat("9", 41) },
		"bad_denom":     func(p *Params) { p.Denom = "a b" },
		"long_denom":    func(p *Params) { p.Denom = strings.Repeat("a", 17) },
		"timelock_zero": func(p *Params) { p.TimelockBlocks = 0 },
		"deposit_bad":   func(p *Params) { p.DepositOutcome = "hold" },
	} {
		p := validParams()
		mutate(&p)
		if err := p.Validate(); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}

func TestLoadFileStrict(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if _, err := LoadFile(write("disabled.json", `{"enabled":false}`)); err != nil {
		t.Fatalf("disabled template rejected: %v", err)
	}
	if _, err := LoadFile(write("unknown.json", `{"enabled":false,"quorum_bps":1}`)); err == nil {
		t.Fatal("disabled config with hidden values was accepted")
	}
	if _, err := LoadFile(write("unknownfield.json", `{"enabled":false,"x":1}`)); err == nil {
		t.Fatal("unknown field was accepted")
	}
	if _, err := LoadFile(write("trailing.json", `{"enabled":false} extra`)); err == nil {
		t.Fatal("trailing data was accepted")
	}
	if _, err := LoadFile(write("enabled.json", `{"enabled":true}`)); err == nil {
		t.Fatal("enabled config with missing parameters was accepted")
	}
}

func TestNoParameterDefaults(t *testing.T) {
	if Disabled().Enabled || Disabled().Denom != "" || Disabled().MinDeposit != "" ||
		Disabled().VotingPeriodBlocks != 0 || Disabled().TimelockBlocks != 0 ||
		Disabled().QuorumBps != 0 || Disabled().PassThresholdBps != 0 ||
		Disabled().VetoThresholdBps != 0 || Disabled().MaxOpenProposals != 0 ||
		Disabled().DepositOutcome != "" {
		t.Fatal("Disabled() supplied a parameter default")
	}
}
