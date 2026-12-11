package genesis

import (
	"crypto/ed25519"
	"math/big"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func sumAmountsForTest(t *testing.T, a, b string) string {
	t.Helper()
	x, ok := new(big.Int).SetString(a, 10)
	if !ok {
		t.Fatalf("invalid amount %q", a)
	}
	y, ok := new(big.Int).SetString(b, 10)
	if !ok {
		t.Fatalf("invalid amount %q", b)
	}
	return new(big.Int).Add(x, y).String()
}

func approvedAllocations(t *testing.T) []ledger.GenesisAllocation {
	t.Helper()
	key := func(seed byte) ed25519.PublicKey {
		b := make([]byte, ed25519.SeedSize)
		for i := range b {
			b[i] = seed
		}
		return ed25519.NewKeyFromSeed(b).Public().(ed25519.PublicKey)
	}
	return []ledger.GenesisAllocation{
		{ID: "treasury", Address: ledger.AddressFromPublicKey(key(1)), Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
		{ID: "founder", Address: ledger.AddressFromPublicKey(key(2)), Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches},
		{ID: "founders", Address: ledger.AddressFromPublicKey(key(3)), Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches},
		{ID: "participation", Address: ledger.AddressFromPublicKey(key(4)), Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
	}
}

func TestApprovedAllocationDesignIsRegressionLocked(t *testing.T) {
	const genesisTime = int64(1_700_000_000)
	doc, err := Build(Options{
		ChainID:     "svc-local-approved-design-1",
		NetworkID:   "svc-local-approved-design-1",
		GenesisTime: time.Unix(genesisTime, 0).UTC(),
		Validators:  []Validator{validatorForTest(t, "v1")},
		Allocations: approvedAllocations(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(doc); err != nil {
		t.Fatal(err)
	}
	gs, err := AppState(doc)
	if err != nil {
		t.Fatal(err)
	}
	if gs.Denom != ledger.Denom || gs.Decimals != ledger.Decimals {
		t.Fatalf("denom/decimals %s/%d", gs.Denom, gs.Decimals)
	}
	if gs.MaxSupply != ledger.MaxSupply {
		t.Fatalf("max supply %s", gs.MaxSupply)
	}
	want := []struct {
		id       string
		total    string
		kind     string
		tranches uint64
	}{
		{"treasury", ledger.TreasuryTotal, ledger.KindLiquid, 0},
		{"founder", ledger.FounderTotal, ledger.KindVesting, ledger.FounderTranches},
		{"founders", ledger.FoundersTotal, ledger.KindVesting, ledger.FoundersTranches},
		{"participation", ledger.ParticipationTotal, ledger.KindLocked, 0},
	}
	if len(gs.Allocations) != len(want) {
		t.Fatalf("allocations %d, want %d", len(gs.Allocations), len(want))
	}
	for i, w := range want {
		a := gs.Allocations[i]
		if a.ID != w.id || a.Total != w.total || a.Kind != w.kind || a.Tranches != w.tranches {
			t.Fatalf("allocation %d = %+v, want id=%s total=%s kind=%s tranches=%d", i, a, w.id, w.total, w.kind, w.tranches)
		}
		if w.kind == ledger.KindVesting {
			if a.StartTime != genesisTime {
				t.Fatalf("%s start_time %d, want %d", a.ID, a.StartTime, genesisTime)
			}
			if a.IntervalSeconds != ledger.MonthSeconds {
				t.Fatalf("%s interval %d, want %d", a.ID, a.IntervalSeconds, ledger.MonthSeconds)
			}
		}
	}

	st, err := ledger.NewState(gs)
	if err != nil {
		t.Fatal(err)
	}
	supply := st.SupplyView()
	wantSupply := map[string]string{
		"max_supply":        ledger.MaxSupply,
		"total_supply":      ledger.MaxSupply,
		"circulating":       ledger.TreasuryTotal,
		"vesting_unclaimed": sumAmountsForTest(t, ledger.FounderTotal, ledger.FoundersTotal),
		"locked":            ledger.ParticipationTotal,
		"bonded":            "0",
		"unbonding":         "0",
		"reward_pool":       "0",
		"burned":            "0",
		"total_claimed":     "0",
	}
	for key, wantValue := range wantSupply {
		if got := supply[key]; got != wantValue {
			t.Fatalf("supply %s = %s, want %s", key, got, wantValue)
		}
	}

	if got := ledger.Claimable(st.Allocations["founder"], genesisTime); got != "0" {
		t.Fatalf("founder claimable at genesis %s", got)
	}
	if got := ledger.Claimable(st.Allocations["founders"], genesisTime); got != "0" {
		t.Fatalf("founders claimable at genesis %s", got)
	}
	if got := ledger.Claimable(st.Allocations["founder"], genesisTime+ledger.MonthSeconds-1); got != "0" {
		t.Fatalf("founder claimable one second early %s", got)
	}
	one := ledger.VestedAmount(ledger.FounderTotal, ledger.FounderTranches, 1)
	if got := ledger.Claimable(st.Allocations["founder"], genesisTime+ledger.MonthSeconds); got != one {
		t.Fatalf("founder one tranche %s, want %s", got, one)
	}
	if got := ledger.Claimable(st.Allocations["founder"], genesisTime+int64(ledger.FounderTranches)*ledger.MonthSeconds); got != ledger.FounderTotal {
		t.Fatalf("founder full vest %s", got)
	}
	if got := ledger.Claimable(st.Allocations["founders"], genesisTime+int64(ledger.FoundersTranches)*ledger.MonthSeconds); got != ledger.FoundersTotal {
		t.Fatalf("founders full vest %s", got)
	}
}

func TestApprovedAllocationMutationsAreRejected(t *testing.T) {
	base := func(t *testing.T) *ledger.GenesisState {
		t.Helper()
		return &ledger.GenesisState{
			SchemaVersion: ledger.SchemaVersion,
			Profile:       ledger.ProfileDevnet,
			ChainID:       "svc-local-approved-design-2",
			NetworkID:     "svc-local-approved-design-2",
			Denom:         ledger.Denom,
			Decimals:      ledger.Decimals,
			MaxSupply:     ledger.MaxSupply,
			GenesisTime:   1_700_000_000,
			Allocations:   approvedAllocations(t),
		}
	}
	// Build() fills the vesting schedule; mirror that here for direct validation.
	seed := base(t)
	for i := range seed.Allocations {
		if seed.Allocations[i].Kind == ledger.KindVesting {
			seed.Allocations[i].StartTime = seed.GenesisTime
			seed.Allocations[i].IntervalSeconds = ledger.MonthSeconds
		}
	}
	if err := ledger.ValidateGenesis(seed); err != nil {
		t.Fatalf("baseline is invalid: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*ledger.GenesisState)
	}{
		{"max supply", func(g *ledger.GenesisState) { g.MaxSupply = "1" }},
		{"decimals", func(g *ledger.GenesisState) { g.Decimals = 9 }},
		{"denom", func(g *ledger.GenesisState) { g.Denom = "svc" }},
		{"profile", func(g *ledger.GenesisState) { g.Profile = "mainnet" }},
		{"chain id", func(g *ledger.GenesisState) { g.ChainID = "svc-testnet-1" }},
		{"network id", func(g *ledger.GenesisState) { g.NetworkID = "svc-testnet-1" }},
		{"genesis time", func(g *ledger.GenesisState) { g.GenesisTime = 0 }},
		{"treasury total", func(g *ledger.GenesisState) { g.Allocations[0].Total = "1" }},
		{"founder total", func(g *ledger.GenesisState) { g.Allocations[1].Total = "1" }},
		{"founders total", func(g *ledger.GenesisState) { g.Allocations[2].Total = "1" }},
		{"participation total", func(g *ledger.GenesisState) { g.Allocations[3].Total = "1" }},
		{"treasury kind", func(g *ledger.GenesisState) { g.Allocations[0].Kind = ledger.KindVesting }},
		{"founder kind", func(g *ledger.GenesisState) { g.Allocations[1].Kind = ledger.KindLiquid }},
		{"participation kind", func(g *ledger.GenesisState) { g.Allocations[3].Kind = ledger.KindVesting }},
		{"founder tranches", func(g *ledger.GenesisState) { g.Allocations[1].Tranches = 47 }},
		{"founders tranches", func(g *ledger.GenesisState) { g.Allocations[2].Tranches = 25 }},
		{"founder interval", func(g *ledger.GenesisState) { g.Allocations[1].IntervalSeconds = ledger.MonthSeconds - 1 }},
		{"founders interval", func(g *ledger.GenesisState) { g.Allocations[2].IntervalSeconds = ledger.MonthSeconds + 1 }},
		{"founder start", func(g *ledger.GenesisState) { g.Allocations[1].StartTime++ }},
		{"founders start", func(g *ledger.GenesisState) { g.Allocations[2].StartTime++ }},
		{"duplicate id", func(g *ledger.GenesisState) { g.Allocations[2].ID = "founder" }},
		{"unknown id", func(g *ledger.GenesisState) { g.Allocations[2].ID = "unknown" }},
		{"duplicate address", func(g *ledger.GenesisState) { g.Allocations[2].Address = g.Allocations[1].Address }},
		{"missing allocation", func(g *ledger.GenesisState) { g.Allocations = g.Allocations[:3] }},
		{"extra allocation", func(g *ledger.GenesisState) {
			extra := g.Allocations[0]
			extra.ID = "extra"
			g.Allocations = append(g.Allocations, extra)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := base(t)
			for i := range g.Allocations {
				if g.Allocations[i].Kind == ledger.KindVesting {
					g.Allocations[i].StartTime = g.GenesisTime
					g.Allocations[i].IntervalSeconds = ledger.MonthSeconds
				}
			}
			tc.mutate(g)
			if err := ledger.ValidateGenesis(g); err == nil {
				t.Fatal("mutated genesis was accepted")
			}
		})
	}
}
