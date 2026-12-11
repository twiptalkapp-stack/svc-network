package app

import (
	"crypto/ed25519"
	"reflect"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

// TestIndependentAppsConvergeOnSameStateHash applies the same signed blocks to
// three independent app instances. This is deterministic multi-process
// consistency evidence, not a multi-host or network test.
func TestIndependentAppsConvergeOnSameStateHash(t *testing.T) {
	appState, privs := queryGenesis(t)
	nodes := []*App{
		newQueryApp(t, appState),
		newQueryApp(t, appState),
		newQueryApp(t, appState),
	}
	founder := ledger.AddressFromPublicKey(privs["founder"].Public().(ed25519.PublicKey))
	aliceKey := appTestKey(30)
	bobKey := appTestKey(31)
	alice := ledger.AddressFromPublicKey(aliceKey.Public().(ed25519.PublicKey))
	bob := ledger.AddressFromPublicKey(bobKey.Public().(ed25519.PublicKey))

	claimAt := int64(1_700_000_000) + ledger.MonthSeconds
	blocks := []struct {
		height int64
		at     int64
		tx     []byte
	}{
		{1, 1_700_000_001, signedAppTx(t, "svc-local-query-test-1", privs["treasury"], ledger.TxTransfer, alice, "1000000000", 0)},
		{2, 1_700_000_002, signedAppTx(t, "svc-local-query-test-1", privs["treasury"], ledger.TxTransfer, bob, "2000000000", 1)},
		{3, claimAt, signedAppTx(t, "svc-local-query-test-1", privs["founder"], ledger.TxClaim, founder,
			ledger.VestedAmount(ledger.FounderTotal, ledger.FounderTranches, 1), 0)},
		{4, claimAt + 1, signedAppTx(t, "svc-local-query-test-1", aliceKey, ledger.TxTransfer, bob, "500000000", 0)},
	}

	for _, b := range blocks {
		for _, a := range nodes {
			finalizeApp(t, a, b.height, b.at, b.tx)
		}
		wantHash := nodes[0].state.HashHex()
		wantSupply := queryMap(t, nodes[0], "/supply", nil)
		for i, a := range nodes {
			if got := a.state.HashHex(); got != wantHash {
				t.Fatalf("height %d node %d hash %s, want %s", b.height, i, got, wantHash)
			}
			if got := mustString(t, queryMap(t, a, "/network", nil), "app_hash"); got != wantHash {
				t.Fatalf("height %d node %d network app_hash %s, want %s", b.height, i, got, wantHash)
			}
			if got := queryMap(t, a, "/supply", nil); !reflect.DeepEqual(got, wantSupply) {
				t.Fatalf("height %d node %d supply %v, want %v", b.height, i, got, wantSupply)
			}
		}
	}

	// A process restart must load the same state and hash.
	reloaded, err := New(nodes[0].statePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.state.HashHex(); got != nodes[0].state.HashHex() {
		t.Fatalf("reloaded hash %s, want %s", got, nodes[0].state.HashHex())
	}

	for _, a := range nodes {
		if got := mustString(t, queryMap(t, a, "/balance", []byte(alice)), "liquid"); got != "500000000" {
			t.Fatalf("alice liquid %s", got)
		}
		if got := mustString(t, queryMap(t, a, "/balance", []byte(bob)), "liquid"); got != "2500000000" {
			t.Fatalf("bob liquid %s", got)
		}
		if got := mustString(t, queryMap(t, a, "/allocation", []byte("founder")), "claimable"); got != "0" {
			t.Fatalf("founder claimable %s", got)
		}
	}
}
