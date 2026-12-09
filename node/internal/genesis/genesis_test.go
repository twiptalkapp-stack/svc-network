package genesis

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func allocationsForTest(t *testing.T) []ledger.GenesisAllocation {
	t.Helper()
	specs := []struct {
		id      string
		total   string
		kind    string
		tranche uint64
	}{
		{"treasury", ledger.TreasuryTotal, ledger.KindLiquid, 0},
		{"founder", ledger.FounderTotal, ledger.KindVesting, ledger.FounderTranches},
		{"founders", ledger.FoundersTotal, ledger.KindVesting, ledger.FoundersTranches},
		{"participation", ledger.ParticipationTotal, ledger.KindLocked, 0},
	}
	out := make([]ledger.GenesisAllocation, 0, len(specs))
	for _, s := range specs {
		pub, _, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, ledger.GenesisAllocation{
			ID: s.id, Address: ledger.AddressFromPublicKey(pub), Total: s.total, Kind: s.kind, Tranches: s.tranche,
		})
	}
	return out
}

func validatorForTest(t *testing.T, name string) Validator {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return Validator{Name: name, PubKeyB64: base64.StdEncoding.EncodeToString(pub), Power: 10}
}

func TestBuildAndValidateDevnetGenesis(t *testing.T) {
	doc, err := Build(Options{
		ChainID:     "svc-local-unit-1",
		NetworkID:   "svc-local-unit-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{validatorForTest(t, "v1"), validatorForTest(t, "v2")},
		Allocations: allocationsForTest(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Validators) != 2 {
		t.Fatalf("validators %d", len(doc.Validators))
	}
	gs, err := AppState(doc)
	if err != nil {
		t.Fatal(err)
	}
	if gs.Profile != ledger.ProfileDevnet || gs.MaxSupply != ledger.MaxSupply {
		t.Fatal("unexpected app state")
	}
	path := t.TempDir() + "/genesis.json"
	if err := doc.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(loaded); err != nil {
		t.Fatal(err)
	}
	sum, err := FileSHA256(path)
	if err != nil || len(sum) != 64 {
		t.Fatalf("sha256 %q %v", sum, err)
	}
}

func TestBuildRejectsNonLocalChainID(t *testing.T) {
	for _, id := range []string{"svc-mainnet-1", "svc-testnet-1", "testnet"} {
		_, err := Build(Options{
			ChainID: id, NetworkID: id, GenesisTime: time.Unix(1_700_000_000, 0),
			Validators: []Validator{validatorForTest(t, "v1")}, Allocations: allocationsForTest(t),
		})
		if err == nil {
			t.Fatalf("chain id %q must be rejected", id)
		}
	}
}

func TestBuildRejectsDuplicateValidatorKey(t *testing.T) {
	v := validatorForTest(t, "v1")
	_, err := Build(Options{
		ChainID: "svc-local-dup-1", NetworkID: "svc-local-dup-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{v, v},
		Allocations: allocationsForTest(t),
	})
	if err == nil {
		t.Fatal("duplicate validator public key was accepted")
	}
}
