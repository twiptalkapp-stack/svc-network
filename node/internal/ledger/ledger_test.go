package ledger

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func testKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func testGenesis(t *testing.T) (*GenesisState, map[string]ed25519.PrivateKey) {
	t.Helper()
	privs := map[string]ed25519.PrivateKey{}
	g := &GenesisState{
		SchemaVersion: SchemaVersion,
		Profile:       ProfileDevnet,
		ChainID:       "svc-local-test-1",
		NetworkID:     "svc-local-test-1",
		Denom:         Denom,
		Decimals:      Decimals,
		MaxSupply:     MaxSupply,
		GenesisTime:   1_700_000_000,
	}
	specs := []struct {
		id      string
		total   string
		kind    string
		tranche uint64
	}{
		{"treasury", TreasuryTotal, KindLiquid, 0},
		{"founder", FounderTotal, KindVesting, FounderTranches},
		{"founders", FoundersTotal, KindVesting, FoundersTranches},
		{"participation", ParticipationTotal, KindLocked, 0},
	}
	for _, s := range specs {
		pub, priv := testKey(t)
		privs[s.id] = priv
		a := GenesisAllocation{ID: s.id, Address: AddressFromPublicKey(pub), Total: s.total, Kind: s.kind, Tranches: s.tranche}
		if s.kind == KindVesting {
			a.StartTime = g.GenesisTime
			a.IntervalSeconds = MonthSeconds
		}
		g.Allocations = append(g.Allocations, a)
	}
	return g, privs
}

func mustState(t *testing.T) (*State, map[string]ed25519.PrivateKey) {
	t.Helper()
	g, privs := testGenesis(t)
	st, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	return st, privs
}

func sign(t *testing.T, priv ed25519.PrivateKey, tx *Tx) *SignedTx {
	t.Helper()
	stx, err := SignTx(tx, priv)
	if err != nil {
		t.Fatal(err)
	}
	return stx
}

func newTx(st *State, pub ed25519.PublicKey, typ, to, amount string, nonce uint64) *Tx {
	return &Tx{
		Type: typ, ChainID: st.ChainID, Sender: AddressFromPublicKey(pub),
		PubKey: base64.StdEncoding.EncodeToString(pub), Nonce: nonce,
		To: to, Amount: amount, Fee: "0",
	}
}

func TestSupplyArithmeticAndTranches(t *testing.T) {
	if addAmount(addAmount(TreasuryTotal, FounderTotal), addAmount(FoundersTotal, ParticipationTotal)) != MaxSupply {
		t.Fatal("approved allocations must sum exactly to max supply")
	}
	tr := TrancheAmounts(FounderTotal, FounderTranches)
	if len(tr) != FounderTranches {
		t.Fatalf("want %d tranches", FounderTranches)
	}
	sum := "0"
	for _, v := range tr {
		sum = addAmount(sum, v)
	}
	if sum != FounderTotal {
		t.Fatalf("tranche sum %s != total %s", sum, FounderTotal)
	}
	if tr[0] != "5208333333333333" {
		t.Fatalf("unexpected tranche size %s", tr[0])
	}
	if tr[len(tr)-1] != "5208333333333349" {
		t.Fatalf("last tranche must absorb the remainder, got %s", tr[len(tr)-1])
	}
	if VestedAmount(FounderTotal, FounderTranches, 0) != "0" {
		t.Fatal("nothing vests at genesis")
	}
	if VestedAmount(FounderTotal, FounderTranches, FounderTranches) != FounderTotal {
		t.Fatal("full amount vests after all tranches")
	}
}

func TestGenesisRejectsUnapprovedSupply(t *testing.T) {
	g, _ := testGenesis(t)
	g.Allocations[0].Total = "1"
	if err := ValidateGenesis(g); err == nil {
		t.Fatal("expected rejection of a modified treasury total")
	}
	g, _ = testGenesis(t)
	g.Profile = "mainnet"
	if err := ValidateGenesis(g); err == nil {
		t.Fatal("expected rejection of a non-devnet profile")
	}
	g, _ = testGenesis(t)
	g.ChainID = "svc-mainnet-1"
	if err := ValidateGenesis(g); err == nil {
		t.Fatal("expected rejection of a non-local chain id")
	}
	g, _ = testGenesis(t)
	g.Allocations = g.Allocations[:3]
	if err := ValidateGenesis(g); err == nil {
		t.Fatal("expected rejection of a missing allocation")
	}
}

func TestTransferLifecycle(t *testing.T) {
	st, privs := mustState(t)
	treasuryPub := mustPub(t, privs["treasury"])
	alicePub, _ := testKey(t)
	alice := AddressFromPublicKey(alicePub)

	tx := sign(t, privs["treasury"], newTx(st, treasuryPub, TxTransfer, alice, "100000000", 0))
	if res := st.CheckTx(tx, st.LastBlockTime); res.Code != CodeOK {
		t.Fatalf("check failed: %d %s", res.Code, res.Log)
	}
	res, err := st.Execute(tx, st.LastBlockTime)
	if err != nil || res.Code != CodeOK {
		t.Fatalf("execute failed: %v %d %s", err, res.Code, res.Log)
	}
	if st.Liquid(alice) != "100000000" {
		t.Fatalf("alice balance %s", st.Liquid(alice))
	}
	want, _ := subAmount(TreasuryTotal, "100000000")
	if st.Liquid(AddressFromPublicKey(treasuryPub)) != want {
		t.Fatal("treasury debit mismatch")
	}

	// Replay of the same nonce must fail.
	replay := sign(t, privs["treasury"], newTx(st, treasuryPub, TxTransfer, alice, "1", 0))
	if res := st.CheckTx(replay, st.LastBlockTime); res.Code != CodeNonce {
		t.Fatalf("replay accepted: %d %s", res.Code, res.Log)
	}
	// Wrong chain id must fail.
	wrong := newTx(st, treasuryPub, TxTransfer, alice, "1", 1)
	wrong.ChainID = "svc-local-other-1"
	if res := st.CheckTx(sign(t, privs["treasury"], wrong), st.LastBlockTime); res.Code != CodeChainID {
		t.Fatalf("wrong chain accepted: %d", res.Code)
	}
	// Overspend must fail.
	over := sign(t, privs["treasury"], newTx(st, treasuryPub, TxTransfer, alice, MaxSupply, 1))
	if res := st.CheckTx(over, st.LastBlockTime); res.Code != CodeFunds {
		t.Fatalf("overspend accepted: %d", res.Code)
	}
	// Tampered signature must fail.
	good := sign(t, privs["treasury"], newTx(st, treasuryPub, TxTransfer, alice, "1", 1))
	rawSig, _ := base64.StdEncoding.DecodeString(good.Signature)
	rawSig[0] ^= 0xff
	good.Signature = base64.StdEncoding.EncodeToString(rawSig)
	if res := st.CheckTx(good, st.LastBlockTime); res.Code != CodeSignature {
		t.Fatalf("tampered signature accepted: %d", res.Code)
	}
	// Non-zero fee must fail on the zero-fee devnet.
	fee := newTx(st, treasuryPub, TxTransfer, alice, "1", 1)
	fee.Fee = "1"
	if res := st.CheckTx(sign(t, privs["treasury"], fee), st.LastBlockTime); res.Code != CodeFee {
		t.Fatalf("non-zero fee accepted: %d", res.Code)
	}
	// Key substitution (sender != pubkey address) must fail.
	sub := newTx(st, alicePub, TxTransfer, alice, "1", 0)
	sub.Sender = AddressFromPublicKey(treasuryPub)
	if res := st.CheckTx(sign(t, privs["treasury"], sub), st.LastBlockTime); res.Code != CodeSignature {
		t.Fatalf("key substitution accepted: %d", res.Code)
	}
}

func mustPub(t *testing.T, priv ed25519.PrivateKey) ed25519.PublicKey {
	t.Helper()
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok {
		t.Fatal("bad key")
	}
	return pub
}

func TestVestingClaims(t *testing.T) {
	st, privs := mustState(t)
	founderPub := mustPub(t, privs["founder"])
	founder := AddressFromPublicKey(founderPub)

	if Claimable(st.Allocations["founder"], st.LastBlockTime) != "0" {
		t.Fatal("no vesting at genesis")
	}
	oneMonth := st.LastBlockTime + MonthSeconds
	want := VestedAmount(FounderTotal, FounderTranches, 1)
	if got := Claimable(st.Allocations["founder"], oneMonth); got != want {
		t.Fatalf("claimable %s want %s", got, want)
	}
	tooMuch := sign(t, privs["founder"], newTx(st, founderPub, TxClaim, founder, FounderTotal, 0))
	if res := st.CheckTx(tooMuch, oneMonth); res.Code != CodeNotAllowed {
		t.Fatalf("over-claim accepted: %d", res.Code)
	}
	ok := sign(t, privs["founder"], newTx(st, founderPub, TxClaim, founder, want, 0))
	res, err := st.Execute(ok, oneMonth)
	if err != nil || res.Code != CodeOK {
		t.Fatalf("claim failed: %v %d %s", err, res.Code, res.Log)
	}
	if st.Liquid(founder) != want {
		t.Fatalf("founder liquid %s want %s", st.Liquid(founder), want)
	}
	if Claimable(st.Allocations["founder"], oneMonth) != "0" {
		t.Fatal("claim must reduce claimable to zero")
	}
	// Participation pool is locked: no vesting claim, no spendable balance.
	participationPub := mustPub(t, privs["participation"])
	locked := sign(t, privs["participation"], newTx(st, participationPub, TxClaim, AddressFromPublicKey(participationPub), "1", 0))
	if res := st.CheckTx(locked, oneMonth); res.Code != CodeNotAllowed {
		t.Fatalf("locked pool claim accepted: %d", res.Code)
	}
	spend := sign(t, privs["participation"], newTx(st, participationPub, TxTransfer, founder, "1", 0))
	if res := st.CheckTx(spend, oneMonth); res.Code != CodeFunds {
		t.Fatalf("locked pool spend accepted: %d", res.Code)
	}
	// After 48 tranches the rest of the allocation is claimable.
	end := st.LastBlockTime + int64(FounderTranches)*MonthSeconds + 10
	remaining, err := subAmount(FounderTotal, want)
	if err != nil {
		t.Fatal(err)
	}
	if got := Claimable(st.Allocations["founder"], end); got != remaining {
		t.Fatalf("final claimable %s want %s", got, remaining)
	}
}

func TestDeterministicStateHash(t *testing.T) {
	g, privs := testGenesis(t)
	st1, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	st2, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	pub := mustPub(t, privs["treasury"])
	to := AddressFromPublicKey(mustPub(t, privs["founder"]))
	tx := sign(t, privs["treasury"], newTx(st1, pub, TxTransfer, to, "42", 0))
	if _, err := st1.Execute(tx, st1.LastBlockTime); err != nil {
		t.Fatal(err)
	}
	if _, err := st2.Execute(tx, st2.LastBlockTime); err != nil {
		t.Fatal(err)
	}
	st1.Height, st2.Height = 7, 7
	if st1.HashHex() != st2.HashHex() {
		t.Fatal("state hash is not deterministic")
	}
	if st1.HashHex() == "" {
		t.Fatal("empty hash")
	}
}

func TestStatePersistence(t *testing.T) {
	st, privs := mustState(t)
	pub := mustPub(t, privs["treasury"])
	to := AddressFromPublicKey(mustPub(t, privs["founder"]))
	tx := sign(t, privs["treasury"], newTx(st, pub, TxTransfer, to, "77", 0))
	if _, err := st.Execute(tx, st.LastBlockTime); err != nil {
		t.Fatal(err)
	}
	st.Height = 3
	path := t.TempDir() + "/state.json"
	if err := st.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.HashHex() != st.HashHex() {
		t.Fatal("round-trip changed the state hash")
	}
}

func TestRejectsDuplicateAllocationAddress(t *testing.T) {
	g, _ := testGenesis(t)
	g.Allocations[1].Address = g.Allocations[0].Address
	if err := ValidateGenesis(g); err == nil {
		t.Fatal("expected duplicate allocation address rejection")
	}
}

func TestRejectsNonLocalNetworkID(t *testing.T) {
	g, _ := testGenesis(t)
	g.NetworkID = "svc-testnet-1"
	if err := ValidateGenesis(g); err == nil {
		t.Fatal("expected non-local network_id rejection")
	}
}

func TestClaimVestingBoundaries(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["founder"].Public().(ed25519.PublicKey)
	addr := AddressFromPublicKey(pub)

	one := VestedAmount(FounderTotal, FounderTranches, 1)
	cases := []struct {
		name   string
		at     int64
		amount string
		want   uint32
	}{
		{"before first tranche", st.LastBlockTime + MonthSeconds - 1, "1", CodeNotAllowed},
		{"exactly one tranche", st.LastBlockTime + MonthSeconds, one, CodeOK},
		{"one unit over", st.LastBlockTime + MonthSeconds, addAmount(one, "1"), CodeNotAllowed},
	}
	for _, tc := range cases {
		tx := sign(t, privs["founder"], newTx(st, pub, TxClaim, addr, tc.amount, 0))
		if res := st.CheckTx(tx, tc.at); res.Code != tc.want {
			t.Fatalf("%s: code %d, want %d (%s)", tc.name, res.Code, tc.want, res.Log)
		}
	}
}

func TestSelfTransferPreservesSupply(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["treasury"].Public().(ed25519.PublicKey)
	addr := AddressFromPublicKey(pub)
	before := st.SupplyView()
	tx := sign(t, privs["treasury"], newTx(st, pub, TxTransfer, addr, "12345", 0))
	res, err := st.Execute(tx, st.LastBlockTime)
	if err != nil || res.Code != CodeOK {
		t.Fatalf("self transfer: %v %+v", err, res)
	}
	if st.Liquid(addr) != TreasuryTotal {
		t.Fatalf("self transfer changed balance: %s", st.Liquid(addr))
	}
	if st.Nonce(addr) != 1 {
		t.Fatalf("nonce %d", st.Nonce(addr))
	}
	after := st.SupplyView()
	for _, k := range []string{"circulating", "vesting_unclaimed", "locked", "total_supply"} {
		if after[k] != before[k] {
			t.Fatalf("%s changed: %s -> %s", k, before[k], after[k])
		}
	}
}

func TestClaimToThirdPartyCreditsRecipient(t *testing.T) {
	st, privs := mustState(t)
	founderPub := privs["founder"].Public().(ed25519.PublicKey)
	alicePub, _ := testKey(t)
	alice := AddressFromPublicKey(alicePub)
	amount := VestedAmount(FounderTotal, FounderTranches, 1)
	tx := sign(t, privs["founder"], newTx(st, founderPub, TxClaim, alice, amount, 0))
	res, err := st.Execute(tx, st.LastBlockTime+MonthSeconds)
	if err != nil || res.Code != CodeOK {
		t.Fatalf("claim to third party: %v %+v", err, res)
	}
	if st.Liquid(alice) != amount {
		t.Fatalf("recipient balance %s, want %s", st.Liquid(alice), amount)
	}
	if st.Liquid(AddressFromPublicKey(founderPub)) != "0" {
		t.Fatal("claim credited the sender instead of the named recipient")
	}
	if got := st.SupplyView(); addAmount(addAmount(got["circulating"], got["vesting_unclaimed"]), got["locked"]) != MaxSupply {
		t.Fatalf("supply invariant broken after claim: %+v", got)
	}
}

func TestDecodeRejectsTrailingData(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["treasury"].Public().(ed25519.PublicKey)
	addr := AddressFromPublicKey(pub)
	tx := sign(t, privs["treasury"], newTx(st, pub, TxTransfer, addr, "1", 0))
	raw, err := EncodeSignedTx(tx)
	if err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"{}", "]", "}", "null", " 0"} {
		withSuffix := append(append([]byte(nil), raw...), []byte(suffix)...)
		if _, err := DecodeSignedTx(withSuffix); err == nil {
			t.Fatalf("trailing data %q was accepted", suffix)
		}
	}
	withWhitespace := append(append([]byte(nil), raw...), []byte("\n\t")...)
	if _, err := DecodeSignedTx(withWhitespace); err != nil {
		t.Fatalf("trailing whitespace was rejected: %v", err)
	}
}

func TestSigningBytesRejectsNewline(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["treasury"].Public().(ed25519.PublicKey)
	tx := newTx(st, pub, TxTransfer, AddressFromPublicKey(pub), "1", 0)
	tx.Memo = "a\nb"
	if _, err := SignTx(tx, privs["treasury"]); err == nil {
		t.Fatal("newline in a signed field was accepted")
	}
}

func TestMemoAndAmountFormatLimits(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["treasury"].Public().(ed25519.PublicKey)
	addr := AddressFromPublicKey(pub)

	memoTx := newTx(st, pub, TxTransfer, addr, "1", 0)
	memoTx.Memo = strings.Repeat("x", maxMemoLen+1)
	if res := st.CheckTx(sign(t, privs["treasury"], memoTx), st.LastBlockTime); res.Code != CodeInvalidFormat {
		t.Fatalf("long memo code %d", res.Code)
	}
	for _, amount := range []string{"1.5", "-1", "1e3", "", " 1"} {
		tx := newTx(st, pub, TxTransfer, addr, amount, 0)
		if res := st.CheckTx(sign(t, privs["treasury"], tx), st.LastBlockTime); res.Code != CodeInvalidFormat {
			t.Fatalf("amount %q code %d", amount, res.Code)
		}
	}
}

func TestTransferRejectsMalformedRecipient(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["treasury"].Public().(ed25519.PublicKey)
	for _, to := range []string{"svcdeadbeef", "svc0123456789ABCDEF0123456789abcdef01234567", ""} {
		tx := newTx(st, pub, TxTransfer, to, "1", 0)
		res := st.CheckTx(sign(t, privs["treasury"], tx), st.LastBlockTime)
		if res.Code != CodeInvalidFormat {
			t.Fatalf("recipient %q code %d, want %d (%s)", to, res.Code, CodeInvalidFormat, res.Log)
		}
		if !strings.Contains(res.Log, "recipient") {
			t.Fatalf("recipient %q log %q does not name the recipient", to, res.Log)
		}
	}
}

func TestApprovedEconomicsConstants(t *testing.T) {
	if MaxSupply != "1000000000000000000" {
		t.Fatalf("max supply %s", MaxSupply)
	}
	if Decimals != 8 || Denom != "asvc" {
		t.Fatalf("denom %s decimals %d", Denom, Decimals)
	}
	if TreasuryTotal != "50000000000000000" || FounderTotal != "250000000000000000" ||
		FoundersTotal != "50000000000000000" || ParticipationTotal != "650000000000000000" {
		t.Fatal("approved allocation totals changed")
	}
	if addAmount(addAmount(TreasuryTotal, FounderTotal), addAmount(FoundersTotal, ParticipationTotal)) != MaxSupply {
		t.Fatal("approved allocations do not sum to the cap")
	}
	if FounderTranches != 48 || FoundersTranches != 24 {
		t.Fatalf("tranche schedule %d/%d", FounderTranches, FoundersTranches)
	}
}

func TestFoundersGrantVestsOver24Months(t *testing.T) {
	st, _ := mustState(t)
	alloc := st.Allocations["founders"]
	if got := Claimable(alloc, st.LastBlockTime); got != "0" {
		t.Fatalf("claimable at genesis %s", got)
	}
	one := VestedAmount(FoundersTotal, FoundersTranches, 1)
	if got := Claimable(alloc, st.LastBlockTime+MonthSeconds); got != one {
		t.Fatalf("one tranche %s, want %s", got, one)
	}
	if got := Claimable(alloc, st.LastBlockTime+24*MonthSeconds); got != FoundersTotal {
		t.Fatalf("full vest %s, want %s", got, FoundersTotal)
	}
	if got := Claimable(alloc, st.LastBlockTime+100*MonthSeconds); got != FoundersTotal {
		t.Fatalf("vesting exceeded total: %s", got)
	}
}

func TestNoMintTransactionType(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["treasury"].Public().(ed25519.PublicKey)
	tx := newTx(st, pub, "mint", AddressFromPublicKey(pub), "1", 0)
	if res := st.CheckTx(sign(t, privs["treasury"], tx), st.LastBlockTime); res.Code != CodeUnknownType {
		t.Fatalf("mint type code %d", res.Code)
	}
}

func TestTotalSupplyStaysAtCapAcrossOperations(t *testing.T) {
	st, privs := mustState(t)
	treasuryPub := privs["treasury"].Public().(ed25519.PublicKey)
	founderPub := privs["founder"].Public().(ed25519.PublicKey)
	founderAddr := AddressFromPublicKey(founderPub)
	alicePub, _ := testKey(t)
	alice := AddressFromPublicKey(alicePub)

	check := func() {
		s := st.SupplyView()
		if s["total_supply"] != MaxSupply {
			t.Fatalf("total supply %s", s["total_supply"])
		}
		if addAmount(addAmount(s["circulating"], s["vesting_unclaimed"]), s["locked"]) != MaxSupply {
			t.Fatalf("supply categories drift: %+v", s)
		}
	}
	check()
	for i := 0; i < 20; i++ {
		tx := sign(t, privs["treasury"], newTx(st, treasuryPub, TxTransfer, alice, "1000000", uint64(i)))
		res, err := st.Execute(tx, st.LastBlockTime)
		if err != nil || res.Code != CodeOK {
			t.Fatalf("transfer %d: %v %+v", i, err, res)
		}
		check()
	}
	for m := uint64(1); m <= 5; m++ {
		at := st.LastBlockTime + int64(m)*MonthSeconds
		amount := Claimable(st.Allocations["founder"], at)
		tx := sign(t, privs["founder"], newTx(st, founderPub, TxClaim, founderAddr, amount, m-1))
		res, err := st.Execute(tx, at)
		if err != nil || res.Code != CodeOK {
			t.Fatalf("claim %d: %v %+v", m, err, res)
		}
		check()
	}
	if st.TotalClaimed != VestedAmount(FounderTotal, FounderTranches, 5) {
		t.Fatalf("total claimed %s", st.TotalClaimed)
	}
}
