package ledger

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
)

func feeTestState(t *testing.T) (*State, map[string]ed25519.PrivateKey, int64) {
	t.Helper()
	g, privs := testGenesis(t)
	g.Profile = ProfileMainnet
	g.ChainID = "svc-mainnet-fee-test-1"
	g.NetworkID = "svc-mainnet-fee-test"
	g.FeePolicy = &FeePolicy{MinFee: "1000", Destination: FeeDestinationTreasury}
	st, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	return st, privs, g.GenesisTime
}

func TestMainnetGenesisRequiresFeePolicy(t *testing.T) {
	g, _ := testGenesis(t)
	g.Profile = ProfileMainnet
	g.ChainID = "svc-mainnet-fee-test-1"
	g.NetworkID = "svc-mainnet-fee-test"
	if err := ValidateGenesis(g); err == nil || !contains(err.Error(), "fee_policy") {
		t.Fatalf("mainnet genesis without fee policy was accepted: %v", err)
	}
}

func TestFeePolicyValidation(t *testing.T) {
	for _, p := range []*FeePolicy{
		{MinFee: "0", Destination: FeeDestinationTreasury},
		{MinFee: "1", Destination: "burn"},
		{MinFee: "not-a-number", Destination: FeeDestinationTreasury},
	} {
		if err := p.Validate(); err == nil {
			t.Fatalf("invalid fee policy was accepted: %+v", p)
		}
	}
}

func TestFeeEnforcedAndCreditedToTreasury(t *testing.T) {
	st, privs, blockTime := feeTestState(t)
	treasury := st.TreasuryAddress()
	alicePub, alicePriv := testKey(t)
	bobPub, _ := testKey(t)
	alice := AddressFromPublicKey(alicePub)
	bob := AddressFromPublicKey(bobPub)

	fund := newTx(st, privs["treasury"].Public().(ed25519.PublicKey), TxTransfer, alice, "1000000", 0)
	fund.Fee = "1000"
	if res, err := st.Execute(sign(t, privs["treasury"], fund), blockTime); err != nil || res.Code != CodeOK {
		t.Fatalf("funding transfer failed: %+v %v", res, err)
	}
	treasuryBefore := st.Liquid(treasury)
	if st.Liquid(alice) != "1000000" {
		t.Fatalf("alice liquid = %s", st.Liquid(alice))
	}

	pay := &Tx{
		Type: TxTransfer, ChainID: st.ChainID, Sender: alice,
		PubKey: base64.StdEncoding.EncodeToString(alicePub), Nonce: 0,
		To: bob, Amount: "1000", Fee: "999",
	}
	if res := st.CheckTx(sign(t, alicePriv, pay), blockTime); res.Code != CodeFee {
		t.Fatalf("below-minimum fee code = %d, want %d (%s)", res.Code, CodeFee, res.Log)
	}
	pay.Fee = "1000"
	if res, err := st.Execute(sign(t, alicePriv, pay), blockTime); err != nil || res.Code != CodeOK {
		t.Fatalf("fee-paying transfer failed: %+v %v", res, err)
	}
	if st.Liquid(alice) != "998000" {
		t.Fatalf("alice liquid = %s, want 998000", st.Liquid(alice))
	}
	if st.Liquid(bob) != "1000" {
		t.Fatalf("bob liquid = %s, want 1000", st.Liquid(bob))
	}
	if st.Liquid(treasury) != addAmount(treasuryBefore, "1000") {
		t.Fatalf("treasury fee credit = %s, want %s", subAmountNoErr(st.Liquid(treasury), treasuryBefore), "1000")
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestRefundFeeRestoresSenderAndTreasury(t *testing.T) {
	st, privs, blockTime := feeTestState(t)
	treasury := st.TreasuryAddress()
	alicePub, _ := testKey(t)
	alice := AddressFromPublicKey(alicePub)
	fund := newTx(st, privs["treasury"].Public().(ed25519.PublicKey), TxTransfer, alice, "100000", 0)
	fund.Fee = "1000"
	if res, err := st.Execute(sign(t, privs["treasury"], fund), blockTime); err != nil || res.Code != CodeOK {
		t.Fatalf("funding transfer failed: %+v %v", res, err)
	}
	senderBefore := st.Liquid(alice)
	treasuryBefore := st.Liquid(treasury)
	st.Accounts[alice].Liquid = subAmountNoErr(senderBefore, "1000")
	st.Accounts[treasury].Liquid = addAmount(treasuryBefore, "1000")
	st.refundFee(alice, "1000")
	if st.Liquid(alice) != senderBefore {
		t.Fatalf("sender liquid = %s, want %s", st.Liquid(alice), senderBefore)
	}
	if st.Liquid(treasury) != treasuryBefore {
		t.Fatalf("treasury liquid = %s, want %s", st.Liquid(treasury), treasuryBefore)
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestFeeCountsTowardRequiredLiquid(t *testing.T) {
	st, privs, blockTime := feeTestState(t)
	alicePub, alicePriv := testKey(t)
	bobPub, _ := testKey(t)
	alice := AddressFromPublicKey(alicePub)
	bob := AddressFromPublicKey(bobPub)
	fund := newTx(st, privs["treasury"].Public().(ed25519.PublicKey), TxTransfer, alice, "1000", 0)
	fund.Fee = "1000"
	if res, err := st.Execute(sign(t, privs["treasury"], fund), blockTime); err != nil || res.Code != CodeOK {
		t.Fatalf("funding transfer failed: %+v %v", res, err)
	}
	pay := &Tx{
		Type: TxTransfer, ChainID: st.ChainID, Sender: alice,
		PubKey: base64.StdEncoding.EncodeToString(alicePub), Nonce: 0,
		To: bob, Amount: "1000", Fee: "1000",
	}
	if res := st.CheckTx(sign(t, alicePriv, pay), blockTime); res.Code != CodeFunds {
		t.Fatalf("amount-plus-fee overspend code = %d, want %d (%s)", res.Code, CodeFunds, res.Log)
	}
}

func TestClaimFeeIsWithheldFromProceeds(t *testing.T) {
	st, privs, blockTime := feeTestState(t)
	alloc := st.Allocations["founder"]
	if alloc == nil {
		t.Fatal("founder allocation missing")
	}
	founderPub := privs["founder"].Public().(ed25519.PublicKey)
	founder := AddressFromPublicKey(founderPub)
	if st.Liquid(founder) != "0" {
		t.Fatalf("vesting account starts with liquid %s, want 0", st.Liquid(founder))
	}
	claimable := Claimable(alloc, blockTime+MonthSeconds)
	if claimable == "0" {
		t.Fatal("no claimable amount")
	}
	tx := newTx(st, founderPub, TxClaim, founder, claimable, 0)
	tx.Fee = "1000"
	treasuryBefore := st.Liquid(st.TreasuryAddress())
	if res, err := st.Execute(sign(t, privs["founder"], tx), blockTime+MonthSeconds); err != nil || res.Code != CodeOK {
		t.Fatalf("claim failed: %+v %v", res, err)
	}
	wantCredit, _ := subAmount(claimable, "1000")
	if st.Liquid(founder) != wantCredit {
		t.Fatalf("founder liquid = %s, want %s", st.Liquid(founder), wantCredit)
	}
	if st.Liquid(st.TreasuryAddress()) != addAmount(treasuryBefore, "1000") {
		t.Fatalf("treasury did not receive the claim fee")
	}
	if alloc.Claimed != claimable {
		t.Fatalf("allocation claimed = %s, want %s", alloc.Claimed, claimable)
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestClaimBelowFeeIsRejected(t *testing.T) {
	st, privs, blockTime := feeTestState(t)
	founderPub := privs["founder"].Public().(ed25519.PublicKey)
	founder := AddressFromPublicKey(founderPub)
	tx := newTx(st, founderPub, TxClaim, founder, "999", 0)
	tx.Fee = "1000"
	if res := st.CheckTx(sign(t, privs["founder"], tx), blockTime+MonthSeconds); res.Code != CodeFee {
		t.Fatalf("below-fee claim code = %d, want %d (%s)", res.Code, CodeFee, res.Log)
	}
}

func TestDelegateFeeChargedToTreasury(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	g := f.genesis
	g.Profile = ProfileMainnet
	g.ChainID = "svc-mainnet-fee-staking-1"
	g.NetworkID = "svc-mainnet-fee-staking"
	g.FeePolicy = &FeePolicy{MinFee: "1000", Destination: FeeDestinationTreasury}
	st, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	treasuryPub := f.treasury.Public().(ed25519.PublicKey)
	treasury := AddressFromPublicKey(treasuryPub)
	delegator := stakingTestKey(99)
	delegatorPub := delegator.Public().(ed25519.PublicKey)
	delegatorAddr := AddressFromPublicKey(delegatorPub)

	transfer := newTx(st, treasuryPub, TxTransfer, delegatorAddr, "100000000", 0)
	transfer.Fee = "1000"
	if res, err := st.Execute(sign(t, f.treasury, transfer), st.LastBlockTime); err != nil || res.Code != CodeOK {
		t.Fatalf("fund delegator: %+v %v", res, err)
	}
	treasuryBefore := st.Liquid(treasury)

	delegate := newTx(st, delegatorPub, TxDelegate, "", "10000000", 0)
	delegate.Validator = f.validatorIDs[0]
	delegate.Fee = "1000"
	if res, err := st.Execute(sign(t, delegator, delegate), st.LastBlockTime); err != nil || res.Code != CodeOK {
		t.Fatalf("delegate: %+v %v", res, err)
	}
	if st.Liquid(treasury) != addAmount(treasuryBefore, "1000") {
		t.Fatalf("treasury did not receive the delegate fee: %s -> %s", treasuryBefore, st.Liquid(treasury))
	}
	if st.Liquid(delegatorAddr) != "89999000" {
		t.Fatalf("delegator liquid = %s, want 89999000", st.Liquid(delegatorAddr))
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestDevnetZeroFeePolicyRejectsNonzeroFee(t *testing.T) {
	st, privs := mustState(t)
	pub := privs["treasury"].Public().(ed25519.PublicKey)
	tx := newTx(st, pub, TxTransfer, AddressFromPublicKey(pub), "1", 0)
	tx.Fee = "1"
	if res := st.CheckTx(sign(t, privs["treasury"], tx), 1_700_000_000); res.Code != CodeFee {
		t.Fatalf("devnet nonzero fee code = %d, want %d", res.Code, CodeFee)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func subAmountNoErr(a, b string) string {
	out, _ := subAmount(a, b)
	return out
}
