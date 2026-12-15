package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"path/filepath"
	"testing"

	abcitypes "github.com/cometbft/cometbft/abci/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func queryGenesis(t *testing.T) ([]byte, map[string]ed25519.PrivateKey) {
	t.Helper()
	privs := map[string]ed25519.PrivateKey{
		"treasury":      appTestKey(1),
		"founder":       appTestKey(2),
		"founders":      appTestKey(3),
		"participation": appTestKey(4),
	}
	g := ledger.GenesisState{
		SchemaVersion: ledger.SchemaVersion,
		Profile:       ledger.ProfileDevnet,
		ChainID:       "svc-local-query-test-1",
		NetworkID:     "svc-local-query-test-1",
		Denom:         ledger.Denom,
		Decimals:      ledger.Decimals,
		MaxSupply:     ledger.MaxSupply,
		GenesisTime:   1_700_000_000,
	}
	specs := []struct {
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
	for _, s := range specs {
		a := ledger.GenesisAllocation{
			ID: s.id, Address: ledger.AddressFromPublicKey(privs[s.id].Public().(ed25519.PublicKey)),
			Total: s.total, Kind: s.kind, Tranches: s.tranches,
		}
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
	return b, privs
}

func newQueryApp(t *testing.T, appState []byte) *App {
	t.Helper()
	a, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.InitChain(context.Background(), initChainRequest(t, "svc-local-query-test-1", appState)); err != nil {
		t.Fatal(err)
	}
	return a
}

func queryMap(t *testing.T, a *App, path string, data []byte) map[string]any {
	t.Helper()
	res, err := a.Query(context.Background(), &abcitypes.RequestQuery{Path: path, Data: data})
	if err != nil {
		t.Fatalf("query %s: %v", path, err)
	}
	if res.Code != 0 {
		t.Fatalf("query %s code %d: %s", path, res.Code, res.Log)
	}
	var m map[string]any
	if err := json.Unmarshal(res.Value, &m); err != nil {
		t.Fatalf("query %s value: %v", path, err)
	}
	return m
}

func queryCode(t *testing.T, a *App, path string, data []byte) uint32 {
	t.Helper()
	res, err := a.Query(context.Background(), &abcitypes.RequestQuery{Path: path, Data: data})
	if err != nil {
		t.Fatalf("query %s: %v", path, err)
	}
	return res.Code
}

func mustString(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	v, ok := m[key].(string)
	if !ok {
		t.Fatalf("%s is %T, want string (%v)", key, m[key], m[key])
	}
	return v
}

func mustNumber(t *testing.T, m map[string]any, key string) float64 {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("%s is %T, want number (%v)", key, m[key], m[key])
	}
	return v
}

func signedAppTx(t *testing.T, chainID string, priv ed25519.PrivateKey, typ, to, amount string, nonce uint64) []byte {
	t.Helper()
	pub := priv.Public().(ed25519.PublicKey)
	tx := &ledger.Tx{
		Type: typ, ChainID: chainID, Sender: ledger.AddressFromPublicKey(pub),
		PubKey: base64.StdEncoding.EncodeToString(pub), Nonce: nonce,
		To: to, Amount: amount, Fee: "0",
	}
	signed, err := ledger.SignTx(tx, priv)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := ledger.EncodeSignedTx(signed)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func finalizeApp(t *testing.T, a *App, height, at int64, txs ...[]byte) {
	t.Helper()
	fin, err := a.FinalizeBlock(context.Background(), &abcitypes.RequestFinalizeBlock{
		Height: height, Time: timeAt(at), Txs: txs,
	})
	if err != nil {
		t.Fatalf("finalize height %d: %v", height, err)
	}
	if len(fin.TxResults) != len(txs) {
		t.Fatalf("height %d returned %d results for %d txs", height, len(fin.TxResults), len(txs))
	}
	for i, res := range fin.TxResults {
		if res.Code != 0 {
			t.Fatalf("height %d tx %d code %d: %s", height, i, res.Code, res.Log)
		}
	}
	if _, err := a.Commit(context.Background(), &abcitypes.RequestCommit{}); err != nil {
		t.Fatalf("commit height %d: %v", height, err)
	}
}

func addAmountForTest(t *testing.T, a, b string) string {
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

func TestQuerySurfacesBalanceAccountAllocationSupplyNetworkAndValidators(t *testing.T) {
	appState, privs := queryGenesis(t)
	a := newQueryApp(t, appState)
	treasury := ledger.AddressFromPublicKey(privs["treasury"].Public().(ed25519.PublicKey))

	bal := queryMap(t, a, "/balance", []byte(treasury))
	if got := mustString(t, bal, "liquid"); got != ledger.TreasuryTotal {
		t.Fatalf("treasury liquid %s, want %s", got, ledger.TreasuryTotal)
	}
	if got := mustString(t, bal, "denom"); got != ledger.Denom {
		t.Fatalf("denom %s", got)
	}

	acc := queryMap(t, a, "/account", []byte(treasury))
	if got := mustNumber(t, acc, "nonce"); got != 0 {
		t.Fatalf("treasury nonce %v", got)
	}

	alloc := queryMap(t, a, "/allocation", []byte("founder"))
	inner, ok := alloc["allocation"].(map[string]any)
	if !ok {
		t.Fatalf("allocation object %T", alloc["allocation"])
	}
	if got := mustString(t, inner, "id"); got != "founder" {
		t.Fatalf("allocation id %s", got)
	}
	if got := mustString(t, inner, "total"); got != ledger.FounderTotal {
		t.Fatalf("founder total %s", got)
	}
	if got := mustString(t, inner, "kind"); got != ledger.KindVesting {
		t.Fatalf("founder kind %s", got)
	}
	if got := mustString(t, inner, "claimed"); got != "0" {
		t.Fatalf("founder claimed %s", got)
	}
	if got := mustNumber(t, inner, "tranches"); got != float64(ledger.FounderTranches) {
		t.Fatalf("founder tranches %v", got)
	}
	if got := mustString(t, alloc, "claimable"); got != "0" {
		t.Fatalf("founder claimable at genesis %s", got)
	}

	supply := queryMap(t, a, "/supply", nil)
	wantSupply := map[string]string{
		"max_supply":        ledger.MaxSupply,
		"total_supply":      ledger.MaxSupply,
		"circulating":       ledger.TreasuryTotal,
		"vesting_unclaimed": addAmountForTest(t, ledger.FounderTotal, ledger.FoundersTotal),
		"locked":            ledger.ParticipationTotal,
		"bonded":            "0",
		"unbonding":         "0",
		"reward_pool":       "0",
		"burned":            "0",
		"total_claimed":     "0",
	}
	for key, want := range wantSupply {
		if got := mustString(t, supply, key); got != want {
			t.Fatalf("supply %s = %s, want %s", key, got, want)
		}
	}

	net := queryMap(t, a, "/network", nil)
	if got := mustString(t, net, "profile"); got != ledger.ProfileDevnet {
		t.Fatalf("profile %s", got)
	}
	if got := mustString(t, net, "chain_id"); got != "svc-local-query-test-1" {
		t.Fatalf("chain_id %s", got)
	}
	if got := mustString(t, net, "network_id"); got != "svc-local-query-test-1" {
		t.Fatalf("network_id %s", got)
	}
	if got := mustNumber(t, net, "height"); got != 0 {
		t.Fatalf("height %v", got)
	}
	if got := mustNumber(t, net, "tx_count"); got != 0 {
		t.Fatalf("tx_count %v", got)
	}
	if got := mustString(t, net, "app_hash"); got != a.state.HashHex() {
		t.Fatalf("app_hash %s, want %s", got, a.state.HashHex())
	}

	vals := queryMap(t, a, "/staking", nil)
	if enabled, ok := vals["enabled"].(bool); !ok || enabled {
		t.Fatalf("staking view %v", vals)
	}
	params := queryMap(t, a, "/staking/params", nil)
	if enabled, ok := params["enabled"].(bool); !ok || enabled {
		t.Fatalf("staking params %v", params)
	}

	if code := queryCode(t, a, "/allocation", []byte("missing")); code == 0 {
		t.Fatal("unknown allocation returned success")
	}
	if code := queryCode(t, a, "/does-not-exist", nil); code == 0 {
		t.Fatal("unknown query path returned success")
	}
}

func TestQueryReflectsTransferAndVestingClaim(t *testing.T) {
	appState, privs := queryGenesis(t)
	a := newQueryApp(t, appState)
	treasury := ledger.AddressFromPublicKey(privs["treasury"].Public().(ed25519.PublicKey))
	founder := ledger.AddressFromPublicKey(privs["founder"].Public().(ed25519.PublicKey))
	alice := ledger.AddressFromPublicKey(appTestKey(30).Public().(ed25519.PublicKey))

	transfer := signedAppTx(t, "svc-local-query-test-1", privs["treasury"], ledger.TxTransfer, alice, "1000000000", 0)
	finalizeApp(t, a, 1, 1_700_000_001, transfer)

	if got := mustString(t, queryMap(t, a, "/balance", []byte(alice)), "liquid"); got != "1000000000" {
		t.Fatalf("alice liquid %s", got)
	}
	if got := mustNumber(t, queryMap(t, a, "/account", []byte(treasury)), "nonce"); got != 1 {
		t.Fatalf("treasury nonce %v", got)
	}
	supply := queryMap(t, a, "/supply", nil)
	if got := mustString(t, supply, "circulating"); got != ledger.TreasuryTotal {
		t.Fatalf("circulating after transfer %s", got)
	}
	if got := mustString(t, supply, "total_supply"); got != ledger.MaxSupply {
		t.Fatalf("total supply after transfer %s", got)
	}

	claimAmount := ledger.VestedAmount(ledger.FounderTotal, ledger.FounderTranches, 1)
	claimAt := int64(1_700_000_000) + ledger.MonthSeconds
	claim := signedAppTx(t, "svc-local-query-test-1", privs["founder"], ledger.TxClaim, founder, claimAmount, 0)
	finalizeApp(t, a, 2, claimAt, claim)

	alloc := queryMap(t, a, "/allocation", []byte("founder"))
	inner := alloc["allocation"].(map[string]any)
	if got := mustString(t, inner, "claimed"); got != claimAmount {
		t.Fatalf("founder claimed %s, want %s", got, claimAmount)
	}
	if got := mustString(t, alloc, "claimable"); got != "0" {
		t.Fatalf("founder claimable after claim %s", got)
	}
	if got := mustString(t, queryMap(t, a, "/balance", []byte(founder)), "liquid"); got != claimAmount {
		t.Fatalf("founder liquid %s, want %s", got, claimAmount)
	}
	if got := mustNumber(t, queryMap(t, a, "/account", []byte(founder)), "nonce"); got != 1 {
		t.Fatalf("founder nonce %v", got)
	}
	supply = queryMap(t, a, "/supply", nil)
	wantCirculating := addAmountForTest(t, ledger.TreasuryTotal, claimAmount)
	if got := mustString(t, supply, "circulating"); got != wantCirculating {
		t.Fatalf("circulating after claim %s, want %s", got, wantCirculating)
	}
	if got := mustString(t, supply, "total_claimed"); got != claimAmount {
		t.Fatalf("total_claimed %s", got)
	}
	if got := mustString(t, supply, "locked"); got != ledger.ParticipationTotal {
		t.Fatalf("locked changed to %s", got)
	}
	if got := mustString(t, supply, "total_supply"); got != ledger.MaxSupply {
		t.Fatalf("total supply after claim %s", got)
	}
	if got := mustString(t, queryMap(t, a, "/network", nil), "app_hash"); got != a.state.HashHex() {
		t.Fatalf("network app_hash %s, want %s", got, a.state.HashHex())
	}

	// A replayed claim must fail on the nonce, not mutate state.
	replay := signedAppTx(t, "svc-local-query-test-1", privs["founder"], ledger.TxClaim, founder, "1", 0)
	tx, err := ledger.DecodeSignedTx(replay)
	if err != nil {
		t.Fatal(err)
	}
	if res := a.state.CheckTx(tx, a.state.LastBlockTime); res.Code != ledger.CodeNonce {
		t.Fatalf("replayed claim code %d: %s", res.Code, res.Log)
	}
	// An over-claim is rejected by the vesting constraint.
	over := signedAppTx(t, "svc-local-query-test-1", privs["founder"], ledger.TxClaim, founder, ledger.FounderTotal, 1)
	tx, err = ledger.DecodeSignedTx(over)
	if err != nil {
		t.Fatal(err)
	}
	if res := a.state.CheckTx(tx, a.state.LastBlockTime); res.Code != ledger.CodeNotAllowed {
		t.Fatalf("over-claim code %d: %s", res.Code, res.Log)
	}
	// Wrong chain ID is rejected before signature state is touched.
	wrong := signedAppTx(t, "svc-local-other-1", privs["founder"], ledger.TxClaim, founder, "1", 1)
	tx, err = ledger.DecodeSignedTx(wrong)
	if err != nil {
		t.Fatal(err)
	}
	if res := a.state.CheckTx(tx, a.state.LastBlockTime); res.Code != ledger.CodeChainID {
		t.Fatalf("wrong chain code %d: %s", res.Code, res.Log)
	}
	// A tampered signature is rejected.
	tampered := signedAppTx(t, "svc-local-query-test-1", privs["founder"], ledger.TxClaim, founder, "1", 1)
	var stx ledger.SignedTx
	if err := json.Unmarshal(tampered, &stx); err != nil {
		t.Fatal(err)
	}
	sig, _ := base64.StdEncoding.DecodeString(stx.Signature)
	sig[0] ^= 0xff
	stx.Signature = base64.StdEncoding.EncodeToString(sig)
	raw, _ := json.Marshal(stx)
	tx, err = ledger.DecodeSignedTx(raw)
	if err != nil {
		t.Fatal(err)
	}
	if res := a.state.CheckTx(tx, a.state.LastBlockTime); res.Code != ledger.CodeSignature {
		t.Fatalf("tampered signature code %d: %s", res.Code, res.Log)
	}
	// Founder cannot transfer more than the claimed liquid balance.
	overTransfer := signedAppTx(t, "svc-local-query-test-1", privs["founder"], ledger.TxTransfer, alice, ledger.FounderTotal, 1)
	tx, err = ledger.DecodeSignedTx(overTransfer)
	if err != nil {
		t.Fatal(err)
	}
	if res := a.state.CheckTx(tx, a.state.LastBlockTime); res.Code != ledger.CodeFunds {
		t.Fatalf("over-transfer code %d: %s", res.Code, res.Log)
	}
}

func TestEveryQueryAnswerNamesTheChain(t *testing.T) {
	genesisBytes, privs := queryGenesis(t)
	a := newQueryApp(t, genesisBytes)
	treasury := ledger.AddressFromPublicKey(privs["treasury"].Public().(ed25519.PublicKey))
	for _, q := range []struct {
		path string
		data []byte
	}{
		{"/balance", []byte(treasury)},
		{"/account", []byte(treasury)},
		{"/allocation", []byte("founder")},
		{"/supply", nil},
		{"/network", nil},
		{"/staking", nil},
		{"/staking/params", nil},
	} {
		body := queryMap(t, a, q.path, q.data)
		if got := mustString(t, body, "chain_id"); got != a.state.ChainID {
			t.Fatalf("%s chain_id %q, want %q", q.path, got, a.state.ChainID)
		}
		if got := mustString(t, body, "network_id"); got != a.state.NetworkID {
			t.Fatalf("%s network_id %q, want %q", q.path, got, a.state.NetworkID)
		}
	}
}

func TestQueryIdentityDisagreementIsRefused(t *testing.T) {
	genesisBytes, _ := queryGenesis(t)
	st := newQueryApp(t, genesisBytes).state

	agree := map[string]string{"chain_id": st.ChainID, "network_id": st.NetworkID}
	body, err := withChainIdentity(st, agree)
	if err != nil {
		t.Fatalf("an agreeing payload was refused: %v", err)
	}
	if m := body.(map[string]any); m["chain_id"] != st.ChainID {
		t.Fatalf("identity not carried through: %v", m)
	}

	for _, payload := range []map[string]any{
		{"chain_id": "svc-local-someone-else"},
		{"network_id": "svc-testnet-someone-else"},
		{"chain_id": 7},
	} {
		if _, err := withChainIdentity(st, payload); err == nil {
			t.Fatalf("a disagreeing payload %v was accepted", payload)
		}
	}

	// A typed map is merged, not nested, so the identity sits beside the fields.
	merged, err := withChainIdentity(st, st.SupplyView())
	if err != nil {
		t.Fatalf("supply view refused: %v", err)
	}
	m := merged.(map[string]any)
	if m["max_supply"] != ledger.MaxSupply {
		t.Fatalf("typed map was not merged: %v", m)
	}
	if m["chain_id"] != st.ChainID {
		t.Fatalf("identity missing from the merged map: %v", m)
	}
}
