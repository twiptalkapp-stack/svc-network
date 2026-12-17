package genesis

import (
	"encoding/json"
	"testing"
	"time"
)

// The SVC app state is a proof-of-stake ledger. A genesis document without any
// PoW field must be valid, and PoW-only fields must not silently enter the
// strict app-state schema.
func TestGenesisAppStateDoesNotUsePoWFields(t *testing.T) {
	doc, err := Build(Options{
		ChainID:     "svc-local-no-pow-1",
		NetworkID:   "svc-local-no-pow-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{validatorForTest(t, "v1")},
		Allocations: allocationsForTest(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AppState(doc); err != nil {
		t.Fatalf("valid non-PoW genesis was rejected: %v", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(doc.AppState, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"difficulty", "target", "nonce", "work_score"} {
		mutated := make(map[string]json.RawMessage, len(fields)+1)
		for k, v := range fields {
			mutated[k] = v
		}
		mutated[field] = json.RawMessage("1")
		raw, err := json.Marshal(mutated)
		if err != nil {
			t.Fatal(err)
		}
		withPoW := *doc
		withPoW.AppState = raw
		if _, err := AppState(&withPoW); err == nil {
			t.Fatalf("PoW field %q was accepted in app_state", field)
		}
	}
}
