package governance

import "testing"

func TestCurrentStatusIsDisabledAndNotIntegrated(t *testing.T) {
	s := CurrentStatus()
	if s.Enabled {
		t.Fatal("governance status reports enabled")
	}
	if s.LedgerIntegrated {
		t.Fatal("governance status reports ledger integration")
	}
	if s.Activation != "blocked" {
		t.Fatalf("activation = %q", s.Activation)
	}
	if len(s.BlockedOn) == 0 {
		t.Fatal("status does not name blocking decisions")
	}
	if s.TransactionTypes == nil || len(s.TransactionTypes) != 0 {
		t.Fatalf("transaction types = %#v, want empty non-nil slice", s.TransactionTypes)
	}
}
