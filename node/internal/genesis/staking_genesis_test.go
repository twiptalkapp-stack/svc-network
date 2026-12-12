package genesis

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func stakingAllocations(t *testing.T, treasury ed25519.PublicKey) []ledger.GenesisAllocation {
	t.Helper()
	mk := func(seed byte) string {
		b := make([]byte, ed25519.SeedSize)
		for i := range b {
			b[i] = seed
		}
		return ledger.AddressFromPublicKey(ed25519.NewKeyFromSeed(b).Public().(ed25519.PublicKey))
	}
	return []ledger.GenesisAllocation{
		{ID: "treasury", Address: ledger.AddressFromPublicKey(treasury), Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
		{ID: "founder", Address: mk(2), Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches},
		{ID: "founders", Address: mk(3), Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches},
		{ID: "participation", Address: mk(4), Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
	}
}

func stakingParamsForTest() ledger.StakingParams {
	return ledger.StakingParams{
		Enabled:               true,
		MinSelfBond:           "100000000",
		MinDelegation:         "10000000",
		MaxValidators:         2,
		MinCommissionBps:      100,
		MaxCommissionBps:      2000,
		EpochBlocks:           1,
		UnbondingSeconds:      100,
		PowerScale:            "100000000",
		SlashDoubleSignBps:    500,
		SlashDowntimeBps:      1,
		JailSeconds:           50,
		DowntimeWindowBlocks:  10,
		MaxDowntimeBlocks:     2,
		SlashDestination:      ledger.SlashDestinationBurn,
		EvidenceMaxAgeSeconds: 50,
	}
}

func TestBuildStakingGenesisDerivesValidators(t *testing.T) {
	treasury := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	consensus := ed25519.NewKeyFromSeed([]byte{
		9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9,
		9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9,
	}).Public().(ed25519.PublicKey)
	doc, err := Build(Options{
		ChainID:     "svc-local-staking-genesis-1",
		NetworkID:   "svc-local-staking-genesis-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Allocations: stakingAllocations(t, treasury),
		Staking: &ledger.StakingGenesis{
			Params: stakingParamsForTest(),
			Validators: []ledger.GenesisValidator{{
				Operator:        ledger.AddressFromPublicKey(treasury),
				ConsensusPubKey: base64.StdEncoding.EncodeToString(consensus),
				Moniker:         "v1",
				CommissionBps:   500,
				SelfBond:        "10000000000",
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Validators) != 1 || doc.Validators[0].Power != 100 {
		t.Fatalf("validators %+v", doc.Validators)
	}
	gs, err := AppState(doc)
	if err != nil {
		t.Fatal(err)
	}
	if gs.Staking == nil || !gs.Staking.Params.Enabled {
		t.Fatal("staking app state missing")
	}
	doc.Validators[0].Power = 99
	if err := Validate(doc); err == nil {
		t.Fatal("tampered staking validator power was accepted")
	}
}

func TestBuildStakingGenesisRejectsExplicitValidatorList(t *testing.T) {
	treasury := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	consensus := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	_, err := Build(Options{
		ChainID:     "svc-local-staking-genesis-2",
		NetworkID:   "svc-local-staking-genesis-2",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Allocations: stakingAllocations(t, treasury),
		Validators:  []Validator{{Name: "x", PubKeyB64: base64.StdEncoding.EncodeToString(consensus), Power: 1}},
		Staking: &ledger.StakingGenesis{
			Params: stakingParamsForTest(),
			Validators: []ledger.GenesisValidator{{
				Operator:        ledger.AddressFromPublicKey(treasury),
				ConsensusPubKey: base64.StdEncoding.EncodeToString(consensus),
				Moniker:         "v1",
				CommissionBps:   500,
				SelfBond:        "10000000000",
			}},
		},
	})
	if err == nil {
		t.Fatal("staking genesis with an explicit validator list was accepted")
	}
}

func TestValidateRejectsDuplicateGenesisValidator(t *testing.T) {
	treasury := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	consensus1 := ed25519.NewKeyFromSeed([]byte{
		9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9,
		9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9,
	}).Public().(ed25519.PublicKey)
	consensus2 := ed25519.NewKeyFromSeed([]byte{
		10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10,
		10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10,
	}).Public().(ed25519.PublicKey)
	operator := ledger.AddressFromPublicKey(treasury)
	doc, err := Build(Options{
		ChainID:     "svc-local-staking-genesis-dup-1",
		NetworkID:   "svc-local-staking-genesis-dup-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Allocations: stakingAllocations(t, treasury),
		Staking: &ledger.StakingGenesis{
			Params: stakingParamsForTest(),
			Validators: []ledger.GenesisValidator{
				{Operator: operator, ConsensusPubKey: base64.StdEncoding.EncodeToString(consensus1), Moniker: "v1", CommissionBps: 500, SelfBond: "5000000000"},
				{Operator: operator, ConsensusPubKey: base64.StdEncoding.EncodeToString(consensus2), Moniker: "v2", CommissionBps: 500, SelfBond: "5000000000"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc.Validators[1] = doc.Validators[0]
	if err := Validate(doc); err == nil {
		t.Fatal("duplicate genesis validator was accepted")
	}
}

func TestValidateBindsGenesisTimeAndAppStateTrailingData(t *testing.T) {
	treasury := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	consensus := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	doc, err := Build(Options{
		ChainID:     "svc-local-staking-genesis-time-1",
		NetworkID:   "svc-local-staking-genesis-time-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Allocations: stakingAllocations(t, treasury),
		Staking: &ledger.StakingGenesis{
			Params: stakingParamsForTest(),
			Validators: []ledger.GenesisValidator{{
				Operator:        ledger.AddressFromPublicKey(treasury),
				ConsensusPubKey: base64.StdEncoding.EncodeToString(consensus),
				Moniker:         "v1",
				CommissionBps:   500,
				SelfBond:        "10000000000",
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc.GenesisTime = doc.GenesisTime.Add(time.Second)
	if err := Validate(doc); err == nil {
		t.Fatal("genesis time mismatch was accepted")
	}
	doc.GenesisTime = time.Unix(1_700_000_000, 0).UTC()
	doc.AppState = append(doc.AppState, ']')
	if _, err := AppState(doc); err == nil {
		t.Fatal("trailing app_state data was accepted")
	}
}

func TestBuildStakingGenesisRejectsUnfundedOperator(t *testing.T) {
	treasury := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	consensus := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	allocs := stakingAllocations(t, treasury)
	_, err := Build(Options{
		ChainID:     "svc-local-staking-genesis-3",
		NetworkID:   "svc-local-staking-genesis-3",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Allocations: allocs,
		Staking: &ledger.StakingGenesis{
			Params: stakingParamsForTest(),
			Validators: []ledger.GenesisValidator{{
				Operator:        allocs[1].Address, // founder vesting address, not liquid
				ConsensusPubKey: base64.StdEncoding.EncodeToString(consensus),
				Moniker:         "v1",
				CommissionBps:   500,
				SelfBond:        "10000000000",
			}},
		},
	})
	if err == nil {
		t.Fatal("unfunded staking operator was accepted")
	}
}
