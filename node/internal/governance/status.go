package governance

// Status is a read-only description of the governance surface in this build.
// It carries no parameter values and does not imply activation.
type IntegrationStatus struct {
	Enabled          bool     `json:"enabled"`
	LedgerIntegrated bool     `json:"ledger_integrated"`
	LedgerGate       string   `json:"ledger_gate"`
	Activation       string   `json:"activation"`
	BlockedOn        []string `json:"blocked_on"`
	TransactionTypes []string `json:"transaction_types"`
	Note             string   `json:"note"`
}

// CurrentStatus reports that governance is disabled, has a fail-closed ledger
// gate, and has no state, tally or execution path.
func CurrentStatus() IntegrationStatus {
	return IntegrationStatus{
		Enabled:          false,
		LedgerIntegrated: false,
		LedgerGate:       "disabled-reject",
		Activation:       "blocked",
		BlockedOn: []string{
			"D10 proposal, tally, timelock and treasury parameters",
			"D12 governance and economic policy",
			"ledger state, deposit escrow, snapshot and execution path",
		},
		TransactionTypes: []string{"gov_submit_proposal", "gov_vote"},
		Note:             "governance transactions are rejected before nonce or state changes; no proposal, vote, deposit, tally-in-state or execution path exists",
	}
}
