package main

import (
	"fmt"

	"github.com/twiptalkapp-stack/svc-network/node/internal/governance"
)

// cmdGovernance validates governance configuration only. It never activates
// governance, creates a proposal or changes ledger state.
func cmdGovernance(args []string) error {
	if len(args) == 0 || args[0] != "validate" {
		return fmt.Errorf("usage: svc-node governance validate --file FILE")
	}
	fs := newFlagSet("governance validate")
	file := fs.String("file", "", "governance configuration file (required)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("--file is required")
	}
	p, err := governance.LoadFile(*file)
	if err != nil {
		_ = printJSON(map[string]any{"valid": false, "error": err.Error()})
		return err
	}
	return printJSON(map[string]any{
		"valid": true, "enabled": p.Enabled,
		"denom": p.Denom, "min_deposit": p.MinDeposit,
		"voting_period_blocks": p.VotingPeriodBlocks,
		"timelock_blocks":      p.TimelockBlocks,
		"quorum_bps":           p.QuorumBps,
		"pass_threshold_bps":   p.PassThresholdBps,
		"veto_threshold_bps":   p.VetoThresholdBps,
		"max_open_proposals":   p.MaxOpenProposals,
	})
}
