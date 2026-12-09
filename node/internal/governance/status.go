package governance

// Status is a read-only description of the governance surface in this build.
// It carries no parameter values and does not imply activation.
type IntegrationStatus struct {
	Enabled          bool     `json:"enabled"`
	LedgerIntegrated bool     `json:"ledger_integrated"`
	Activation       string   `json:"activation"`
	BlockedOn        []string `json:"blocked_on"`
	TransactionTypes []string `json:"transaction_types"`
	Note             string   `json:"note"`
}

// CurrentStatus reports that governance is disabled and not ledger-integrated.
func CurrentStatus() IntegrationStatus {
	return IntegrationStatus{
		Enabled:          false,
		LedgerIntegrated: false,
		Activation:       "blocked",
		BlockedOn: []string{
			"D10 proposal, tally, timelock and treasury parameters",
			"D12 governance and economic policy",
		},
		TransactionTypes: []string{},
		Note:             "validate only: no proposal, vote, deposit, tally-in-state or execution path exists",
	}
}
