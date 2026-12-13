package governance

// Status is a read-only description of the governance surface in this build.
// It carries no parameter values and does not imply activation.
type IntegrationStatus struct {
	Enabled          bool     `json:"enabled"`
	LedgerIntegrated bool     `json:"ledger_integrated"`
	LedgerGate       string   `json:"ledger_gate"`
	Activation       string   `json:"activation"`
	StatePath        string   `json:"state_path"`
	BlockedOn        []string `json:"blocked_on"`
	TransactionTypes []string `json:"transaction_types"`
	Note             string   `json:"note"`
}

// CurrentStatus reports that the ledger state and transaction path exist behind
// an explicit approval gate, while production activation remains disabled.
func CurrentStatus() IntegrationStatus {
	return IntegrationStatus{
		Enabled:          false,
		LedgerIntegrated: true,
		LedgerGate:       "approval-required-reject",
		Activation:       "blocked",
		StatePath:        "implemented",
		BlockedOn: []string{
			"D10 proposal, tally, timelock, escrow and treasury parameters",
			"D12 governance and economic policy",
			"founder authorization decision and approved parameter hash",
			"independent review and private-testnet dry run with real parameters",
		},
		TransactionTypes: []string{"gov_submit_proposal", "gov_vote"},
		Note:             "ledger state, deposit escrow, bonded-stake snapshot, tally and timelock execution exist; genesis, state load, migration and invariants reject enabled governance until an immutable approval binds the exact parameters and treasury address",
	}
}
