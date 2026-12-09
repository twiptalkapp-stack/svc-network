package main

import (
	"fmt"

	"github.com/twiptalkapp-stack/svc-network/node/internal/governance"
)

// cmdGovernance validates governance configuration or reports its disabled
// status. It never activates governance, creates a proposal or changes ledger
// state.
func cmdGovernance(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: svc-node governance <validate|status>")
	}
	switch args[0] {
	case "status":
		if len(args) != 1 {
			return fmt.Errorf("usage: svc-node governance status")
		}
		return printJSON(governance.CurrentStatus())
	case "validate":
		return cmdGovernanceValidate(args[1:])
	default:
		return fmt.Errorf("unknown governance subcommand %q", args[0])
	}
}

func cmdGovernanceValidate(args []string) error {
	fs := newFlagSet("governance validate")
	file := fs.String("file", "", "governance configuration file (required)")
	if err := fs.Parse(args); err != nil {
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
