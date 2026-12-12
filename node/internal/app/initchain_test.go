package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	abcitypes "github.com/cometbft/cometbft/abci/types"
	cmtprotocrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func initChainRequest(t *testing.T, chainID string, appState []byte) *abcitypes.RequestInitChain {
	t.Helper()
	var gs ledger.GenesisState
	if err := json.Unmarshal(appState, &gs); err != nil {
		t.Fatal(err)
	}
	req := &abcitypes.RequestInitChain{
		ChainId:       chainID,
		InitialHeight: 1,
		AppStateBytes: appState,
		Time:          timeAt(gs.GenesisTime),
	}
	if gs.Staking != nil && gs.Staking.Params.Enabled {
		for i := range gs.Staking.Validators {
			sv := &gs.Staking.Validators[i]
			raw, err := base64.StdEncoding.DecodeString(sv.ConsensusPubKey)
			if err != nil {
				t.Fatal(err)
			}
			power, err := ledger.PowerForBonded(gs.Staking.Params, ledger.GenesisValidatorBonded(sv))
			if err != nil {
				t.Fatal(err)
			}
			req.Validators = append(req.Validators, abcitypes.ValidatorUpdate{
				PubKey: cmtprotocrypto.PublicKey{Sum: &cmtprotocrypto.PublicKey_Ed25519{Ed25519: raw}},
				Power:  power,
			})
		}
	}
	return req
}

func validatorUpdate(pub ed25519.PublicKey, power int64) abcitypes.ValidatorUpdate {
	return abcitypes.ValidatorUpdate{
		PubKey: cmtprotocrypto.PublicKey{Sum: &cmtprotocrypto.PublicKey_Ed25519{Ed25519: pub}},
		Power:  power,
	}
}

func TestInitChainAcceptsMatchingStakingValidators(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _, _, _ := stakingAppGenesis(t)
	if _, err := a.InitChain(context.Background(), initChainRequest(t, "svc-local-app-staking-1", appState)); err != nil {
		t.Fatal(err)
	}
}

func TestInitChainAcceptsMainnetProfileWithFeePolicy(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _, _, _ := stakingAppGenesis(t)
	var gs ledger.GenesisState
	if err := json.Unmarshal(raw, &gs); err != nil {
		t.Fatal(err)
	}
	gs.Profile = ledger.ProfileMainnet
	gs.ChainID = "svc-mainnet-app-test-1"
	gs.NetworkID = "svc-mainnet-app-test"
	gs.FeePolicy = &ledger.FeePolicy{MinFee: "1000", Destination: ledger.FeeDestinationTreasury}
	appState, err := json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.InitChain(context.Background(), initChainRequest(t, gs.ChainID, appState)); err != nil {
		t.Fatal(err)
	}
	if a.state == nil || a.state.Profile != ledger.ProfileMainnet || a.state.FeePolicy == nil {
		t.Fatalf("mainnet state not bound: %+v", a.state)
	}
}

func TestInitChainRejectsInitialHeightNotOne(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _ := genesisForTest(t)
	for _, height := range []int64{0, 2} {
		req := initChainRequest(t, "svc-local-app-test-1", appState)
		req.InitialHeight = height
		if _, err := a.InitChain(context.Background(), req); err == nil || !strings.Contains(err.Error(), "initial_height must be 1") {
			t.Fatalf("initial_height %d was accepted: %v", height, err)
		}
	}
}

func TestInitChainRejectsGenesisTimeMismatch(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _ := genesisForTest(t)
	req := initChainRequest(t, "svc-local-app-test-1", appState)
	req.Time = timeAt(1_700_000_001)
	if _, err := a.InitChain(context.Background(), req); err == nil {
		t.Fatal("expected genesis time mismatch rejection")
	}
}

func TestInitChainRejectsValidatorPowerMismatch(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _, _, _ := stakingAppGenesis(t)
	req := initChainRequest(t, "svc-local-app-staking-1", appState)
	if len(req.Validators) != 1 {
		t.Fatalf("expected one validator update, got %d", len(req.Validators))
	}
	req.Validators[0].Power++
	if _, err := a.InitChain(context.Background(), req); err == nil {
		t.Fatal("expected validator power mismatch rejection")
	}
}

func TestInitChainRejectsMissingValidatorUpdate(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _, _, _ := stakingAppGenesis(t)
	req := initChainRequest(t, "svc-local-app-staking-1", appState)
	req.Validators = nil
	if _, err := a.InitChain(context.Background(), req); err == nil {
		t.Fatal("expected missing validator rejection")
	}
}

func TestInitChainRejectsUnexpectedValidatorUpdate(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _, _, _ := stakingAppGenesis(t)
	req := initChainRequest(t, "svc-local-app-staking-1", appState)
	req.Validators = append(req.Validators, validatorUpdate(appTestKey(40).Public().(ed25519.PublicKey), 1))
	if _, err := a.InitChain(context.Background(), req); err == nil {
		t.Fatal("expected unexpected validator rejection")
	}
}

func TestInitChainRejectsInvalidValidatorPublicKey(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _, _, _ := stakingAppGenesis(t)
	req := initChainRequest(t, "svc-local-app-staking-1", appState)
	req.Validators[0].PubKey = cmtprotocrypto.PublicKey{}
	if _, err := a.InitChain(context.Background(), req); err == nil {
		t.Fatal("expected invalid public key rejection")
	}
}

func TestValidateInitChainValidatorsRejectsDuplicate(t *testing.T) {
	first := appTestKey(30)
	second := appTestKey(31)
	gs := &ledger.GenesisState{Staking: &ledger.StakingGenesis{
		Params: ledger.StakingParams{Enabled: true, PowerScale: "100000000"},
		Validators: []ledger.GenesisValidator{
			{ConsensusPubKey: base64.StdEncoding.EncodeToString(first.Public().(ed25519.PublicKey)), SelfBond: "100000000"},
			{ConsensusPubKey: base64.StdEncoding.EncodeToString(second.Public().(ed25519.PublicKey)), SelfBond: "100000000"},
		},
	}}
	u := validatorUpdate(first.Public().(ed25519.PublicKey), 1)
	if err := validateInitChainValidators(gs, []abcitypes.ValidatorUpdate{u, u}); err == nil {
		t.Fatal("expected duplicate validator rejection")
	}
}
