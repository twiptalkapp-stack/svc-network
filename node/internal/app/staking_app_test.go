package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"testing"

	abcitypes "github.com/cometbft/cometbft/abci/types"
	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func appTestKey(seed byte) ed25519.PrivateKey {
	b := make([]byte, ed25519.SeedSize)
	for i := range b {
		b[i] = seed
	}
	return ed25519.NewKeyFromSeed(b)
}

func stakingAppGenesis(t *testing.T) ([]byte, string, []byte, ed25519.PrivateKey) {
	t.Helper()
	treasury := appTestKey(1)
	founder := appTestKey(2)
	founders := appTestKey(3)
	participation := appTestKey(4)
	consensus := appTestKey(20)
	consPub := consensus.Public().(ed25519.PublicKey)
	consB64 := base64.StdEncoding.EncodeToString(consPub)
	consID, err := ledger.ConsensusAddressFromB64(consB64)
	if err != nil {
		t.Fatal(err)
	}
	g := ledger.GenesisState{
		SchemaVersion: ledger.SchemaVersion,
		Profile:       ledger.ProfileDevnet,
		ChainID:       "svc-local-app-staking-1",
		NetworkID:     "svc-local-app-staking-1",
		Denom:         ledger.Denom,
		Decimals:      ledger.Decimals,
		MaxSupply:     ledger.MaxSupply,
		GenesisTime:   1_700_000_000,
	}
	allocs := []struct {
		id    string
		priv  ed25519.PrivateKey
		total string
		kind  string
		tr    uint64
	}{
		{"treasury", treasury, ledger.TreasuryTotal, ledger.KindLiquid, 0},
		{"founder", founder, ledger.FounderTotal, ledger.KindVesting, ledger.FounderTranches},
		{"founders", founders, ledger.FoundersTotal, ledger.KindVesting, ledger.FoundersTranches},
		{"participation", participation, ledger.ParticipationTotal, ledger.KindLocked, 0},
	}
	for _, a := range allocs {
		ga := ledger.GenesisAllocation{
			ID: a.id, Address: ledger.AddressFromPublicKey(a.priv.Public().(ed25519.PublicKey)),
			Total: a.total, Kind: a.kind, Tranches: a.tr,
		}
		if a.kind == ledger.KindVesting {
			ga.StartTime = g.GenesisTime
			ga.IntervalSeconds = ledger.MonthSeconds
		}
		g.Allocations = append(g.Allocations, ga)
	}
	g.Staking = &ledger.StakingGenesis{
		Params: ledger.StakingParams{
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
		},
		Validators: []ledger.GenesisValidator{{
			Operator:        ledger.AddressFromPublicKey(treasury.Public().(ed25519.PublicKey)),
			ConsensusPubKey: consB64,
			Moniker:         "genesis",
			CommissionBps:   500,
			SelfBond:        "10000000000",
		}},
	}
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return b, consID, cmted25519.PubKey(consPub).Address(), treasury
}

func initStakingApp(t *testing.T) (*App, string, []byte, ed25519.PrivateKey) {
	t.Helper()
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, consID, consAddr, treasury := stakingAppGenesis(t)
	if _, err := a.InitChain(context.Background(), &abcitypes.RequestInitChain{
		ChainId: "svc-local-app-staking-1", AppStateBytes: appState,
	}); err != nil {
		t.Fatal(err)
	}
	return a, consID, consAddr, treasury
}

func signedVote(addr []byte, power int64, signed bool) abcitypes.CommitInfo {
	flag := cmtproto.BlockIDFlagAbsent
	if signed {
		flag = cmtproto.BlockIDFlagCommit
	}
	return abcitypes.CommitInfo{Votes: []abcitypes.VoteInfo{{
		Validator:   abcitypes.Validator{Address: addr, Power: power},
		BlockIdFlag: flag,
	}}}
}

func TestFinalizeBlockMisbehaviorTombstonesAndReturnsPowerZero(t *testing.T) {
	a, consID, consAddr, _ := initStakingApp(t)
	ctx := context.Background()
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 1, Time: timeAt(1_700_000_005), DecidedLastCommit: signedVote(consAddr, 100, true),
	}); err != nil {
		t.Fatal(err)
	}
	fin, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 2, Time: timeAt(1_700_000_006),
		Misbehavior: []abcitypes.Misbehavior{{
			Type:      abcitypes.MisbehaviorType_DUPLICATE_VOTE,
			Validator: abcitypes.Validator{Address: consAddr, Power: 100},
			Height:    1,
			Time:      timeAt(1_700_000_005),
		}},
		DecidedLastCommit: signedVote(consAddr, 100, true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fin.ValidatorUpdates) != 1 || fin.ValidatorUpdates[0].Power != 0 {
		t.Fatalf("expected one power-0 update, got %+v", fin.ValidatorUpdates)
	}
	q, err := a.Query(ctx, &abcitypes.RequestQuery{Path: "/staking/validator", Data: []byte(consID)})
	if err != nil || q.Code != 0 {
		t.Fatalf("query: %v %d %s", err, q.Code, q.Log)
	}
	var v map[string]any
	if err := json.Unmarshal(q.Value, &v); err != nil {
		t.Fatal(err)
	}
	if v["status"] != ledger.StatusTombstoned {
		t.Fatalf("status %v", v["status"])
	}
}

func TestFinalizeBlockDowntimeJailsAndReturnsPowerZero(t *testing.T) {
	a, consID, consAddr, _ := initStakingApp(t)
	ctx := context.Background()
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 1, Time: timeAt(1_700_000_005), DecidedLastCommit: signedVote(consAddr, 100, true),
	}); err != nil {
		t.Fatal(err)
	}
	var last *abcitypes.ResponseFinalizeBlock
	for h := int64(2); h <= 4; h++ {
		fin, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
			Height: h, Time: timeAt(1_700_000_005 + h), DecidedLastCommit: signedVote(consAddr, 100, false),
		})
		if err != nil {
			t.Fatal(err)
		}
		last = fin
	}
	if len(last.ValidatorUpdates) != 1 || last.ValidatorUpdates[0].Power != 0 {
		t.Fatalf("expected power-0 update after downtime, got %+v", last.ValidatorUpdates)
	}
	q, err := a.Query(ctx, &abcitypes.RequestQuery{Path: "/staking/validator", Data: []byte(consID)})
	if err != nil || q.Code != 0 {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(q.Value, &v); err != nil {
		t.Fatal(err)
	}
	if v["status"] != ledger.StatusJailed {
		t.Fatalf("status %v", v["status"])
	}
}

func TestFinalizeBlockAppliesStakingTransactionAndEpochUpdate(t *testing.T) {
	a, _, consAddr, treasury := initStakingApp(t)
	ctx := context.Background()
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 1, Time: timeAt(1_700_000_005), DecidedLastCommit: signedVote(consAddr, 100, true),
	}); err != nil {
		t.Fatal(err)
	}
	second := appTestKey(21)
	secondPub := second.Public().(ed25519.PublicKey)
	secondB64 := base64.StdEncoding.EncodeToString(secondPub)
	treasuryPub := treasury.Public().(ed25519.PublicKey)
	tx := &ledger.Tx{
		Type: ledger.TxCreateValidator, ChainID: "svc-local-app-staking-1",
		Sender: ledger.AddressFromPublicKey(treasuryPub),
		PubKey: base64.StdEncoding.EncodeToString(treasuryPub),
		Amount: "20000000000", Fee: "0",
		ValidatorPubKey: secondB64, Moniker: "second", CommissionBps: 500,
	}
	if err := ledger.SignConsensusRegistration(tx, second); err != nil {
		t.Fatal(err)
	}
	signed, err := ledger.SignTx(tx, treasury)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := ledger.EncodeSignedTx(signed)
	fin, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 2, Time: timeAt(1_700_000_006), Txs: [][]byte{raw},
		DecidedLastCommit: signedVote(consAddr, 100, true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fin.TxResults) != 1 || fin.TxResults[0].Code != 0 {
		t.Fatalf("tx result %+v", fin.TxResults)
	}
	if len(fin.ValidatorUpdates) != 1 || fin.ValidatorUpdates[0].Power != 200 {
		t.Fatalf("expected one power-200 update, got %+v", fin.ValidatorUpdates)
	}
}

func TestFinalizeBlockDoesNotCountNewValidatorAsMissed(t *testing.T) {
	a, _, consAddr, treasury := initStakingApp(t)
	ctx := context.Background()
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 1, Time: timeAt(1_700_000_005), DecidedLastCommit: signedVote(consAddr, 100, true),
	}); err != nil {
		t.Fatal(err)
	}
	second := appTestKey(22)
	secondPub := second.Public().(ed25519.PublicKey)
	secondB64 := base64.StdEncoding.EncodeToString(secondPub)
	secondID, err := ledger.ConsensusAddressFromB64(secondB64)
	if err != nil {
		t.Fatal(err)
	}
	treasuryPub := treasury.Public().(ed25519.PublicKey)
	tx := &ledger.Tx{
		Type: ledger.TxCreateValidator, ChainID: "svc-local-app-staking-1",
		Sender: ledger.AddressFromPublicKey(treasuryPub),
		PubKey: base64.StdEncoding.EncodeToString(treasuryPub),
		Amount: "20000000000", Fee: "0",
		ValidatorPubKey: secondB64, Moniker: "second", CommissionBps: 500,
	}
	if err := ledger.SignConsensusRegistration(tx, second); err != nil {
		t.Fatal(err)
	}
	signed, err := ledger.SignTx(tx, treasury)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := ledger.EncodeSignedTx(signed)
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 2, Time: timeAt(1_700_000_006), Txs: [][]byte{raw},
		DecidedLastCommit: signedVote(consAddr, 100, true),
	}); err != nil {
		t.Fatal(err)
	}
	// The new validator was only added for the next height, so it is absent
	// from the previous commit and must not be counted as missing a block.
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{
		Height: 3, Time: timeAt(1_700_000_007), DecidedLastCommit: signedVote(consAddr, 100, true),
	}); err != nil {
		t.Fatal(err)
	}
	q, err := a.Query(ctx, &abcitypes.RequestQuery{Path: "/staking/validator", Data: []byte(secondID)})
	if err != nil || q.Code != 0 {
		t.Fatalf("query: %v %d %s", err, q.Code, q.Log)
	}
	var v map[string]any
	if err := json.Unmarshal(q.Value, &v); err != nil {
		t.Fatal(err)
	}
	if v["status"] != ledger.StatusBonded {
		t.Fatalf("new validator status %v", v["status"])
	}
	if missed, ok := v["missed_blocks"].(float64); !ok || missed != 0 {
		t.Fatalf("new validator accrued downtime: %v", v["missed_blocks"])
	}
}
