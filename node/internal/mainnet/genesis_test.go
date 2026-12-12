package mainnet

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func testMainnetManifest(t *testing.T) *Manifest {
	t.Helper()
	treasuryKey := ed25519.NewKeyFromSeed(bytesOf(1, 32))
	treasury := ledger.AddressFromPublicKey(treasuryKey.Public().(ed25519.PublicKey))
	consensusKey := ed25519.NewKeyFromSeed(bytesOf(2, 32))
	consensusPub := base64.StdEncoding.EncodeToString(consensusKey.Public().(ed25519.PublicKey))
	addr := func(n byte) string {
		return ledger.AddressFromPublicKey(ed25519.NewKeyFromSeed(bytesOf(n, 32)).Public().(ed25519.PublicKey))
	}
	params := ledger.StakingParams{
		Enabled:               true,
		MinSelfBond:           "100000000",
		MinDelegation:         "10000000",
		MaxValidators:         1,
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
	return &Manifest{
		SchemaVersion: SchemaVersion,
		Profile:       "mainnet",
		ChainID:       "svc-mainnet-candidate-1",
		NetworkID:     "svc-mainnet-candidate",
		GenesisTime:   "2030-01-01T00:00:00Z",
		Denom:         ledger.Denom,
		Decimals:      ledger.Decimals,
		MaxSupply:     ledger.MaxSupply,
		Allocations: []ledger.GenesisAllocation{
			{ID: "treasury", Address: treasury, Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
			{ID: "founder", Address: addr(3), Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches, IntervalSeconds: ledger.MonthSeconds, StartTime: 1893456000},
			{ID: "founders", Address: addr(4), Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches, IntervalSeconds: ledger.MonthSeconds, StartTime: 1893456000},
			{ID: "participation", Address: addr(5), Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
		},
		Staking: &ledger.StakingGenesis{
			Params: params,
			Validators: []ledger.GenesisValidator{{
				Operator:        treasury,
				ConsensusPubKey: consensusPub,
				Moniker:         "validator-1",
				CommissionBps:   500,
				SelfBond:        "100000000",
			}},
		},
		Validators: []Validator{{
			Name:            "validator-1",
			Operator:        treasury,
			ConsensusPubKey: consensusPub,
			Signer:          Signer{Mode: "remote", Endpoint: "https://signer.example.com", ExternalWatermark: true},
		}},
		Seeds:      []string{"0123456789abcdef0123456789abcdef01234567@seed1.example.com:26656"},
		FeePolicy:  &ledger.FeePolicy{MinFee: "1000", Destination: ledger.FeeDestinationTreasury},
		Governance: Governance{DecisionID: "D-GOV-001", Authority: "founder council", Model: "approved multi-sig"},
		Activation: Activation{DecisionID: "D-ACT-001", ApprovedAt: "2029-12-01T00:00:00Z", Notes: "candidate rehearsal"},
	}
}

func bytesOf(v byte, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = v
	}
	return b
}

func genesisAppState(raw []byte) (*ledger.GenesisState, error) {
	var gs ledger.GenesisState
	if err := json.Unmarshal(raw, &gs); err != nil {
		return nil, err
	}
	return &gs, nil
}

func TestValidateRequiresFeePolicy(t *testing.T) {
	m := testMainnetManifest(t)
	m.FeePolicy = nil
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "fee_policy") {
		t.Fatalf("missing fee policy: %v", err)
	}
}

func TestValidateRejectsUnsafeConsensusParams(t *testing.T) {
	m := testMainnetManifest(t)
	p := DefaultConsensusParams()
	p.BlockMaxBytes = 1024
	m.ConsensusParams = &p
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "consensus_params") {
		t.Fatalf("unsafe consensus params: %v", err)
	}
}

func TestValidateRejectsDisabledStaking(t *testing.T) {
	m := testMainnetManifest(t)
	m.Staking = &ledger.StakingGenesis{Params: ledger.StakingParams{Enabled: false}}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "enabled staking") {
		t.Fatalf("disabled staking: %v", err)
	}
	if _, err := BuildGenesis(m); err == nil || !strings.Contains(err.Error(), "enabled staking") {
		t.Fatalf("disabled staking build: %v", err)
	}
}

func TestBuildGenesisDeterministicAndBound(t *testing.T) {
	m := testMainnetManifest(t)
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	doc, err := BuildGenesis(m)
	if err != nil {
		t.Fatal(err)
	}
	if doc.ChainID != m.ChainID || len(doc.Validators) != 1 {
		t.Fatalf("unexpected genesis: chain=%s validators=%d", doc.ChainID, len(doc.Validators))
	}
	if doc.ConsensusParams == nil || doc.ConsensusParams.Block.MaxBytes != DefaultConsensusParams().BlockMaxBytes {
		t.Fatalf("consensus params not bound: %+v", doc.ConsensusParams)
	}
	gs, err := genesisAppState(doc.AppState)
	if err != nil {
		t.Fatal(err)
	}
	if gs.Profile != ledger.ProfileMainnet || gs.FeePolicy == nil || gs.FeePolicy.MinFee != "1000" {
		t.Fatalf("mainnet app state not bound: %+v", gs)
	}
	if err := ValidateGenesisDoc(m, doc); err != nil {
		t.Fatal(err)
	}
	second, err := BuildGenesis(m)
	if err != nil {
		t.Fatal(err)
	}
	firstJSON, _ := json.Marshal(doc)
	secondJSON, _ := json.Marshal(second)
	if string(firstJSON) != string(secondJSON) {
		t.Fatal("genesis build is not deterministic")
	}
}

func TestWriteGenesisWritesSHA256Sidecar(t *testing.T) {
	m := testMainnetManifest(t)
	path := filepath.Join(t.TempDir(), "genesis.json")
	sum, err := WriteGenesis(m, path)
	if err != nil {
		t.Fatal(err)
	}
	sidecar, err := os.ReadFile(path + ".sha256")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(sidecar)) != sum {
		t.Fatalf("sidecar %q does not match %s", sidecar, sum)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestValidateGenesisDocRejectsInitialHeightDrift(t *testing.T) {
	m := testMainnetManifest(t)
	doc, err := BuildGenesis(m)
	if err != nil {
		t.Fatal(err)
	}
	doc.InitialHeight = 2
	if err := ValidateGenesisDoc(m, doc); err == nil || !strings.Contains(err.Error(), "initial_height") {
		t.Fatalf("initial height drift accepted: %v", err)
	}
}

func TestValidateGenesisDocRejectsNonEmptyAppHash(t *testing.T) {
	m := testMainnetManifest(t)
	doc, err := BuildGenesis(m)
	if err != nil {
		t.Fatal(err)
	}
	doc.AppHash = []byte{1}
	if err := ValidateGenesisDoc(m, doc); err == nil || !strings.Contains(err.Error(), "app_hash") {
		t.Fatalf("non-empty app hash accepted: %v", err)
	}
}

func TestValidateGenesisDocRejectsConsensusParamDrift(t *testing.T) {
	m := testMainnetManifest(t)
	doc, err := BuildGenesis(m)
	if err != nil {
		t.Fatal(err)
	}
	doc.ConsensusParams.Block.MaxBytes++
	if err := ValidateGenesisDoc(m, doc); err == nil || !strings.Contains(err.Error(), "consensus_params") {
		t.Fatalf("consensus drift accepted: %v", err)
	}
}

func TestValidateGenesisDocRejectsFeePolicyDrift(t *testing.T) {
	m := testMainnetManifest(t)
	doc, err := BuildGenesis(m)
	if err != nil {
		t.Fatal(err)
	}
	gs, err := genesisAppState(doc.AppState)
	if err != nil {
		t.Fatal(err)
	}
	gs.FeePolicy.MinFee = "2000"
	raw, _ := json.Marshal(gs)
	doc.AppState = raw
	if err := ValidateGenesisDoc(m, doc); err == nil || !strings.Contains(err.Error(), "fee_policy") {
		t.Fatalf("fee drift accepted: %v", err)
	}
}

func TestDigestBindsEffectiveConsensusParams(t *testing.T) {
	m := testMainnetManifest(t)
	explicit, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	m.ConsensusParams = nil
	implicit, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if explicit != implicit {
		t.Fatalf("nil consensus params digest %s differs from explicit defaults %s", implicit, explicit)
	}
}

func TestConsensusParamsRejectsUnsafeValues(t *testing.T) {
	for name, p := range map[string]ConsensusParams{
		"small block":   {BlockMaxBytes: 1024, BlockMaxGas: -1, EvidenceMaxAgeNumBlocks: 1, EvidenceMaxAgeDurationSeconds: 3600, EvidenceMaxBytes: 1, ValidatorPubKeyTypes: []string{"ed25519"}},
		"zero evidence": DefaultConsensusParams(),
	} {
		if name == "zero evidence" {
			p.EvidenceMaxAgeNumBlocks = 0
		}
		if err := p.Validate(); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}
