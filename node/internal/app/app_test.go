package app

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"testing"

	abcitypes "github.com/cometbft/cometbft/abci/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func genesisForTest(t *testing.T) ([]byte, ed25519.PrivateKey) {
	t.Helper()
	privs := map[string]ed25519.PrivateKey{}
	g := ledger.GenesisState{
		SchemaVersion: ledger.SchemaVersion,
		Profile:       ledger.ProfileDevnet,
		ChainID:       "svc-local-app-test-1",
		NetworkID:     "svc-local-app-test-1",
		Denom:         ledger.Denom,
		Decimals:      ledger.Decimals,
		MaxSupply:     ledger.MaxSupply,
		GenesisTime:   1_700_000_000,
	}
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
	for _, s := range specs {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		privs[s.id] = priv
		a := ledger.GenesisAllocation{ID: s.id, Address: ledger.AddressFromPublicKey(pub), Total: s.total, Kind: s.kind, Tranches: s.tranche}
		if s.kind == ledger.KindVesting {
			a.StartTime = g.GenesisTime
			a.IntervalSeconds = ledger.MonthSeconds
		}
		g.Allocations = append(g.Allocations, a)
	}
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return b, privs["treasury"]
}

func TestInitFinalizeCommitAndReload(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	a, err := New(statePath)
	if err != nil {
		t.Fatal(err)
	}
	appState, treasuryPriv := genesisForTest(t)
	ctx := context.Background()
	if _, err := a.InitChain(ctx, &abcitypes.RequestInitChain{ChainId: "svc-local-app-test-1", AppStateBytes: appState}); err != nil {
		t.Fatal(err)
	}
	pub := treasuryPriv.Public().(ed25519.PublicKey)
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	otherPub := otherPriv.Public().(ed25519.PublicKey)
	tx := &ledger.Tx{
		Type: ledger.TxTransfer, ChainID: "svc-local-app-test-1",
		Sender: ledger.AddressFromPublicKey(pub), PubKey: base64.StdEncoding.EncodeToString(pub),
		Nonce: 0, To: ledger.AddressFromPublicKey(otherPub), Amount: "12345", Fee: "0",
	}
	signed, err := ledger.SignTx(tx, treasuryPriv)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := ledger.EncodeSignedTx(signed)
	check, err := a.CheckTx(ctx, &abcitypes.RequestCheckTx{Tx: raw})
	if err != nil || check.Code != 0 {
		t.Fatalf("check tx: %v %d %s", err, check.Code, check.Log)
	}
	fin, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{Height: 1, Time: timeAt(1_700_000_005), Txs: [][]byte{raw}})
	if err != nil {
		t.Fatal(err)
	}
	if len(fin.TxResults) != 1 || fin.TxResults[0].Code != 0 {
		t.Fatalf("tx result: %+v", fin.TxResults)
	}
	if _, err := a.Commit(ctx, &abcitypes.RequestCommit{}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := New(statePath)
	if err != nil {
		t.Fatal(err)
	}
	info, err := reloaded.Info(ctx, &abcitypes.RequestInfo{})
	if err != nil {
		t.Fatal(err)
	}
	if info.LastBlockHeight != 1 {
		t.Fatalf("reloaded height %d", info.LastBlockHeight)
	}
	q, err := reloaded.Query(ctx, &abcitypes.RequestQuery{Path: "/balance", Data: []byte(ledger.AddressFromPublicKey(otherPub))})
	if err != nil || q.Code != 0 {
		t.Fatalf("query: %v %d", err, q.Code)
	}
	var bal map[string]any
	if err := json.Unmarshal(q.Value, &bal); err != nil {
		t.Fatal(err)
	}
	if bal["liquid"] != "12345" {
		t.Fatalf("balance %v", bal["liquid"])
	}
}

func TestInitChainRejectsWrongChainID(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _ := genesisForTest(t)
	if _, err := a.InitChain(context.Background(), &abcitypes.RequestInitChain{ChainId: "svc-local-other-1", AppStateBytes: appState}); err == nil {
		t.Fatal("expected chain id mismatch rejection")
	}
}

func TestFinalizeBlockRejectsReplayedHeight(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _ := genesisForTest(t)
	ctx := context.Background()
	if _, err := a.InitChain(ctx, &abcitypes.RequestInitChain{ChainId: "svc-local-app-test-1", AppStateBytes: appState}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{Height: 1, Time: timeAt(1_700_000_005)}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{Height: 1, Time: timeAt(1_700_000_006)}); err == nil {
		t.Fatal("replayed block height was accepted")
	}
	if _, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{Height: 0, Time: timeAt(1_700_000_007)}); err == nil {
		t.Fatal("block height behind the committed height was accepted")
	}
}

func TestOversizedTransactionIsRejected(t *testing.T) {
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	appState, _ := genesisForTest(t)
	ctx := context.Background()
	if _, err := a.InitChain(ctx, &abcitypes.RequestInitChain{ChainId: "svc-local-app-test-1", AppStateBytes: appState}); err != nil {
		t.Fatal(err)
	}
	big := make([]byte, ledger.MaxTxBytes+1)
	check, err := a.CheckTx(ctx, &abcitypes.RequestCheckTx{Tx: big})
	if err != nil {
		t.Fatal(err)
	}
	if check.Code != ledger.CodeInvalidFormat {
		t.Fatalf("oversized tx check code %d, want %d", check.Code, ledger.CodeInvalidFormat)
	}
	fin, err := a.FinalizeBlock(ctx, &abcitypes.RequestFinalizeBlock{Height: 1, Time: timeAt(1_700_000_005), Txs: [][]byte{big}})
	if err != nil {
		t.Fatal(err)
	}
	if len(fin.TxResults) != 1 || fin.TxResults[0].Code != ledger.CodeInvalidFormat {
		t.Fatalf("oversized tx result: %+v", fin.TxResults)
	}
}
