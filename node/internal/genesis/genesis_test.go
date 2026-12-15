package genesis

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	cmttypes "github.com/cometbft/cometbft/types"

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

func TestValidateRejectsDuplicateValidatorKey(t *testing.T) {
	doc, err := Build(Options{
		ChainID:     "svc-local-dup-validate-1",
		NetworkID:   "svc-local-dup-validate-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{validatorForTest(t, "v1"), validatorForTest(t, "v2")},
		Allocations: allocationsForTest(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(doc); err != nil {
		t.Fatalf("clean genesis rejected: %v", err)
	}

	dup := *doc
	dup.Validators = append([]cmttypes.GenesisValidator{}, doc.Validators...)
	dup.Validators[1] = dup.Validators[0]
	dup.Validators[1].Name = "copy"
	err = Validate(&dup)
	if err == nil {
		t.Fatal("a genesis with one consensus key twice was accepted")
	}
	if !strings.Contains(err.Error(), "duplicated") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRejectsTotalVotingPowerOverflow(t *testing.T) {
	doc, err := Build(Options{
		ChainID:     "svc-local-power-1",
		NetworkID:   "svc-local-power-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{validatorForTest(t, "v1"), validatorForTest(t, "v2")},
		Allocations: allocationsForTest(t),
	})
	if err != nil {
		t.Fatal(err)
	}

	atLimit := *doc
	atLimit.Validators = append([]cmttypes.GenesisValidator{}, doc.Validators[:1]...)
	atLimit.Validators[0].Power = cmttypes.MaxTotalVotingPower
	if err := Validate(&atLimit); err != nil {
		t.Fatalf("a single validator at the limit was rejected: %v", err)
	}

	over := *doc
	over.Validators = append([]cmttypes.GenesisValidator{}, doc.Validators...)
	over.Validators[0].Power = cmttypes.MaxTotalVotingPower
	over.Validators[1].Power = 1
	err = Validate(&over)
	if err == nil {
		t.Fatal("total voting power above the consensus maximum was accepted")
	}
	if !strings.Contains(err.Error(), "voting power") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRejectsNonPositiveValidatorPower(t *testing.T) {
	doc, err := Build(Options{
		ChainID:     "svc-local-nonpositive-1",
		NetworkID:   "svc-local-nonpositive-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{validatorForTest(t, "v1"), validatorForTest(t, "v2")},
		Allocations: allocationsForTest(t),
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, power := range []int64{0, -1, -cmttypes.MaxTotalVotingPower} {
		bad := *doc
		bad.Validators = append([]cmttypes.GenesisValidator{}, doc.Validators...)
		bad.Validators[0].Power = power
		err := Validate(&bad)
		if err == nil {
			t.Fatalf("validator power %d was accepted", power)
		}
		if !strings.Contains(err.Error(), "non-positive voting power") {
			t.Fatalf("power %d: unexpected error: %v", power, err)
		}
	}
}

// A negative entry lowers the running total, so the overflow check alone lets a
// later validator exceed the consensus maximum. The preflight must refuse the
// document instead of accepting a set CometBFT cannot build at startup.
func TestValidateNegativePowerCannotMaskVotingPowerOverflow(t *testing.T) {
	doc, err := Build(Options{
		ChainID:     "svc-local-negative-mask-1",
		NetworkID:   "svc-local-negative-mask-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{validatorForTest(t, "v1"), validatorForTest(t, "v2")},
		Allocations: allocationsForTest(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	gs, err := AppState(doc)
	if err != nil {
		t.Fatal(err)
	}
	if gs.Staking != nil && gs.Staking.Params.Enabled {
		t.Skip("staking genesis pins the powers, so the arithmetic case is unreachable here")
	}

	doc.Validators[0].Power = -1000
	doc.Validators[1].Power = cmttypes.MaxTotalVotingPower + 500
	err = Validate(doc)
	if err == nil {
		t.Fatal("a negative power masked a total above the consensus maximum")
	}
	if !strings.Contains(err.Error(), "non-positive voting power") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildRejectsTotalVotingPowerOverflow(t *testing.T) {
	v1 := validatorForTest(t, "v1")
	v1.Power = cmttypes.MaxTotalVotingPower
	v2 := validatorForTest(t, "v2")
	v2.Power = 1
	_, err := Build(Options{
		ChainID:     "svc-local-power-build-1",
		NetworkID:   "svc-local-power-build-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators:  []Validator{v1, v2},
		Allocations: allocationsForTest(t),
	})
	if err == nil {
		t.Fatal("build accepted total voting power above the consensus maximum")
	}
}
