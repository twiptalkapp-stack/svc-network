package ledger

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/securefile"
)

const (
	testSelfBond  = "10000000000" // 100 SVC
	testPowerUnit = "100000000"   // 1 SVC
)

func stakingTestKey(seed byte) ed25519.PrivateKey {
	b := make([]byte, ed25519.SeedSize)
	for i := range b {
		b[i] = seed
	}
	return ed25519.NewKeyFromSeed(b)
}

func stakingTestKeyN(i int) ed25519.PrivateKey {
	var b [ed25519.SeedSize]byte
	b[0] = 0x44
	binary.BigEndian.PutUint64(b[len(b)-8:], uint64(i)+1)
	return ed25519.NewKeyFromSeed(b[:])
}

func testParams() StakingParams {
	return StakingParams{
		Enabled:               true,
		MinSelfBond:           "100000000",
		MinDelegation:         "10000000",
		MaxValidators:         2,
		MinCommissionBps:      100,
		MaxCommissionBps:      2000,
		EpochBlocks:           1,
		UnbondingSeconds:      100,
		PowerScale:            testPowerUnit,
		SlashDoubleSignBps:    500,
		SlashDowntimeBps:      1,
		JailSeconds:           50,
		DowntimeWindowBlocks:  10,
		MaxDowntimeBlocks:     2,
		SlashDestination:      SlashDestinationBurn,
		EvidenceMaxAgeSeconds: 50,
	}
}

type stakingFixture struct {
	state        *State
	genesis      *GenesisState
	treasury     ed25519.PrivateKey
	founderAddr  string
	validatorIDs []string
}

func newStakingFixture(t *testing.T, validators int, params StakingParams) *stakingFixture {
	t.Helper()
	treasury := stakingTestKey(1)
	founder := stakingTestKey(2)
	founders := stakingTestKey(3)
	participation := stakingTestKey(4)
	g := &GenesisState{
		SchemaVersion: SchemaVersion,
		Profile:       ProfileDevnet,
		ChainID:       "svc-local-staking-test-1",
		NetworkID:     "svc-local-staking-test-1",
		Denom:         Denom,
		Decimals:      Decimals,
		MaxSupply:     MaxSupply,
		GenesisTime:   1_700_000_000,
	}
	allocs := []struct {
		id    string
		pub   ed25519.PublicKey
		total string
		kind  string
		tr    uint64
	}{
		{"treasury", treasury.Public().(ed25519.PublicKey), TreasuryTotal, KindLiquid, 0},
		{"founder", founder.Public().(ed25519.PublicKey), FounderTotal, KindVesting, FounderTranches},
		{"founders", founders.Public().(ed25519.PublicKey), FoundersTotal, KindVesting, FoundersTranches},
		{"participation", participation.Public().(ed25519.PublicKey), ParticipationTotal, KindLocked, 0},
	}
	for _, a := range allocs {
		ga := GenesisAllocation{ID: a.id, Address: AddressFromPublicKey(a.pub), Total: a.total, Kind: a.kind, Tranches: a.tr}
		if a.kind == KindVesting {
			ga.StartTime = g.GenesisTime
			ga.IntervalSeconds = MonthSeconds
		}
		g.Allocations = append(g.Allocations, ga)
	}
	sg := &StakingGenesis{Params: params}
	for i := 0; i < validators; i++ {
		pub := stakingTestKeyN(20 + i).Public().(ed25519.PublicKey)
		sg.Validators = append(sg.Validators, GenesisValidator{
			Operator:        AddressFromPublicKey(treasury.Public().(ed25519.PublicKey)),
			ConsensusPubKey: base64.StdEncoding.EncodeToString(pub),
			Moniker:         "validator-" + string(rune('a'+i)),
			CommissionBps:   500,
			SelfBond:        testSelfBond,
		})
	}
	g.Staking = sg
	st, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(sg.Validators))
	for _, v := range sg.Validators {
		id, _ := ConsensusAddressFromB64(v.ConsensusPubKey)
		ids = append(ids, id)
	}
	return &stakingFixture{state: st, genesis: g, treasury: treasury, founderAddr: AddressFromPublicKey(founder.Public().(ed25519.PublicKey)), validatorIDs: ids}
}

func mustApply(t *testing.T, st *State, priv ed25519.PrivateKey, tx *Tx) *Result {
	t.Helper()
	pub := priv.Public().(ed25519.PublicKey)
	tx.Sender = AddressFromPublicKey(pub)
	tx.PubKey = base64.StdEncoding.EncodeToString(pub)
	tx.ChainID = st.ChainID
	tx.Nonce = st.Nonce(tx.Sender)
	if tx.Fee == "" {
		tx.Fee = "0"
	}
	signed, err := SignTx(tx, priv)
	if err != nil {
		t.Fatal(err)
	}
	res, err := st.Execute(signed, st.LastBlockTime+1)
	if err != nil {
		t.Fatal(err)
	}
	if res.Code != CodeOK {
		t.Fatalf("tx %s rejected: code %d: %s", tx.Type, res.Code, res.Log)
	}
	return res
}

func mustCheck(t *testing.T, st *State, priv ed25519.PrivateKey, tx *Tx) *Result {
	t.Helper()
	pub := priv.Public().(ed25519.PublicKey)
	tx.Sender = AddressFromPublicKey(pub)
	tx.PubKey = base64.StdEncoding.EncodeToString(pub)
	tx.ChainID = st.ChainID
	tx.Nonce = st.Nonce(tx.Sender)
	if tx.Fee == "" {
		tx.Fee = "0"
	}
	signed, err := SignTx(tx, priv)
	if err != nil {
		t.Fatal(err)
	}
	return st.CheckTx(signed, st.LastBlockTime+1)
}

func mustApplyCreate(t *testing.T, st *State, operator ed25519.PrivateKey, consensus ed25519.PrivateKey, tx *Tx) *Result {
	t.Helper()
	pub := operator.Public().(ed25519.PublicKey)
	tx.Sender = AddressFromPublicKey(pub)
	tx.PubKey = base64.StdEncoding.EncodeToString(pub)
	tx.ChainID = st.ChainID
	tx.Nonce = st.Nonce(tx.Sender)
	if tx.Fee == "" {
		tx.Fee = "0"
	}
	if err := SignConsensusRegistration(tx, consensus); err != nil {
		t.Fatal(err)
	}
	return mustApply(t, st, operator, tx)
}

func TestStakingParamsRejectDefaultsAndPartialConfig(t *testing.T) {
	disabledPartial := StakingParams{MinSelfBond: "1"}
	if err := ValidateStakingParams(&disabledPartial); err == nil {
		t.Fatal("partial disabled config was accepted")
	}
	enabledMissing := StakingParams{Enabled: true}
	if err := ValidateStakingParams(&enabledMissing); err == nil {
		t.Fatal("enabled config with no values was accepted")
	}
	p := testParams()
	p.MaxCommissionBps = 50
	p.MinCommissionBps = 100
	if err := ValidateStakingParams(&p); err == nil {
		t.Fatal("inverted commission bounds were accepted")
	}
	p = testParams()
	p.SlashDestination = "somewhere"
	if err := ValidateStakingParams(&p); err == nil {
		t.Fatal("invalid slash destination was accepted")
	}
	p = testParams()
	p.MaxDowntimeBlocks = 11
	if err := ValidateStakingParams(&p); err == nil {
		t.Fatal("downtime threshold above window was accepted")
	}
}

func TestStakingGenesisValidation(t *testing.T) {
	params := testParams()
	treasury := AddressFromPublicKey(stakingTestKey(1).Public().(ed25519.PublicKey))
	founder := AddressFromPublicKey(stakingTestKey(2).Public().(ed25519.PublicKey))
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	allocs := []GenesisAllocation{
		{ID: "treasury", Address: treasury, Total: TreasuryTotal, Kind: KindLiquid},
		{ID: "founder", Address: founder, Total: FounderTotal, Kind: KindVesting, Tranches: FounderTranches},
	}
	cases := []struct {
		name string
		sg   *StakingGenesis
	}{
		{"operator without liquid allocation", &StakingGenesis{Params: params, Validators: []GenesisValidator{{
			Operator: founder, ConsensusPubKey: base64.StdEncoding.EncodeToString(pub), Moniker: "v", CommissionBps: 500, SelfBond: testSelfBond,
		}}}},
		{"self bond below minimum", &StakingGenesis{Params: params, Validators: []GenesisValidator{{
			Operator: treasury, ConsensusPubKey: base64.StdEncoding.EncodeToString(pub), Moniker: "v", CommissionBps: 500, SelfBond: "1",
		}}}},
		{"commission out of bounds", &StakingGenesis{Params: params, Validators: []GenesisValidator{{
			Operator: treasury, ConsensusPubKey: base64.StdEncoding.EncodeToString(pub), Moniker: "v", CommissionBps: 9000, SelfBond: testSelfBond,
		}}}},
		{"self bond exceeds liquid allocation", &StakingGenesis{Params: params, Validators: []GenesisValidator{{
			Operator: treasury, ConsensusPubKey: base64.StdEncoding.EncodeToString(pub), Moniker: "v", CommissionBps: 500, SelfBond: "999999999999999999999",
		}}}},
		{"disabled with validators", &StakingGenesis{Params: StakingParams{}, Validators: []GenesisValidator{{
			Operator: treasury, ConsensusPubKey: base64.StdEncoding.EncodeToString(pub), Moniker: "v", CommissionBps: 500, SelfBond: testSelfBond,
		}}}},
	}
	for _, tc := range cases {
		if err := ValidateStakingGenesis(tc.sg, allocs); err == nil {
			t.Fatalf("%s: expected rejection", tc.name)
		}
	}
	ok := &StakingGenesis{Params: params, Validators: []GenesisValidator{{
		Operator: treasury, ConsensusPubKey: base64.StdEncoding.EncodeToString(pub), Moniker: "v", CommissionBps: 500, SelfBond: testSelfBond,
	}}}
	if err := ValidateStakingGenesis(ok, allocs); err != nil {
		t.Fatalf("valid staking genesis rejected: %v", err)
	}
}

func TestCreateValidatorDelegateAndEpochSelection(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	alice := stakingTestKey(9)
	aliceAddr := AddressFromPublicKey(alice.Public().(ed25519.PublicKey))
	mustApply(t, f.state, f.treasury, &Tx{Type: TxTransfer, To: aliceAddr, Amount: "1000000000000"})

	consPub, consPriv, _ := ed25519.GenerateKey(rand.Reader)
	consB64 := base64.StdEncoding.EncodeToString(consPub)
	consID, _ := ConsensusAddressFromB64(consB64)
	mustApplyCreate(t, f.state, alice, consPriv, &Tx{
		Type: TxCreateValidator, ValidatorPubKey: consB64, Moniker: "alice-validator", CommissionBps: 100, Amount: "20000000000",
	})
	v := f.state.Staking.Validators[consID]
	if v == nil || v.SelfBond != "20000000000" {
		t.Fatalf("validator not created: %+v", v)
	}
	if f.state.Staking.ActivePower[consID] != 0 {
		t.Fatal("new validator became active before the epoch boundary")
	}
	updates, _ := f.state.EndBlockStaking(2, f.state.LastBlockTime+1)
	if len(updates) != 1 || updates[0].Power != 200 {
		t.Fatalf("expected one power-200 update, got %+v", updates)
	}
	if f.state.Staking.ActivePower[consID] != 200 {
		t.Fatalf("active power %d", f.state.Staking.ActivePower[consID])
	}
	// Delegate to the original treasury validator and verify its power changes
	// at the next epoch.
	mustApply(t, f.state, alice, &Tx{Type: TxDelegate, Validator: f.validatorIDs[0], Amount: "5000000000"})
	updates, _ = f.state.EndBlockStaking(3, f.state.LastBlockTime+1)
	if len(updates) != 1 || updates[0].Power != 150 {
		t.Fatalf("expected treasury power 150, got %+v", updates)
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestUndelegateUnbondingAndMaturity(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	alice := stakingTestKey(9)
	aliceAddr := AddressFromPublicKey(alice.Public().(ed25519.PublicKey))
	mustApply(t, f.state, f.treasury, &Tx{Type: TxTransfer, To: aliceAddr, Amount: "1000000000000"})
	mustApply(t, f.state, alice, &Tx{Type: TxDelegate, Validator: f.validatorIDs[0], Amount: "1000000000"})
	before := f.state.Liquid(aliceAddr)
	mustApply(t, f.state, alice, &Tx{Type: TxUndelegate, Validator: f.validatorIDs[0], Amount: "400000000"})
	if got := f.state.Liquid(aliceAddr); got != before {
		t.Fatalf("undelegation credited liquid early: %s -> %s", before, got)
	}
	if len(f.state.Staking.Unbonding) != 1 {
		t.Fatalf("unbonding entries: %d", len(f.state.Staking.Unbonding))
	}
	entry := f.state.Staking.Unbonding[0]
	if entry.CompletionTime != f.state.LastBlockTime+1+testParams().UnbondingSeconds {
		t.Fatalf("completion time %d", entry.CompletionTime)
	}
	f.state.MatureUnbonding(entry.CompletionTime - 1)
	if f.state.Liquid(aliceAddr) != before {
		t.Fatal("unbonding matured too early")
	}
	f.state.MatureUnbonding(entry.CompletionTime)
	if got := f.state.Liquid(aliceAddr); got != addAmount(before, "400000000") {
		t.Fatalf("matured liquid %s", got)
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestRewardsCommissionDistribution(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	alice := stakingTestKey(9)
	aliceAddr := AddressFromPublicKey(alice.Public().(ed25519.PublicKey))
	treasuryAddr := AddressFromPublicKey(f.treasury.Public().(ed25519.PublicKey))
	mustApply(t, f.state, f.treasury, &Tx{Type: TxTransfer, To: aliceAddr, Amount: "1000000000000"})
	mustApply(t, f.state, alice, &Tx{Type: TxDelegate, Validator: f.validatorIDs[0], Amount: "5000000000"})
	mustApply(t, f.state, f.treasury, &Tx{Type: TxFundRewards, Amount: "1000000000"})
	poolBefore := f.state.Staking.RewardPool
	opBefore := f.state.Liquid(treasuryAddr)
	aliceBefore := f.state.Liquid(aliceAddr)
	_, events := f.state.EndBlockStaking(2, f.state.LastBlockTime+1)
	if f.state.Staking.RewardPool == poolBefore {
		t.Fatal("reward pool was not distributed at the epoch")
	}
	if cmpAmount(f.state.Liquid(treasuryAddr), opBefore) <= 0 {
		t.Fatal("validator operator received no reward or commission")
	}
	if cmpAmount(f.state.Liquid(aliceAddr), aliceBefore) <= 0 {
		t.Fatal("delegator received no reward")
	}
	found := false
	for _, e := range events {
		if e.Type == "reward" {
			found = true
		}
	}
	if !found {
		t.Fatal("no reward event emitted")
	}
	// Rounding remains in the pool; it can never exceed the funded amount.
	if cmpAmount(f.state.Staking.RewardPool, poolBefore) > 0 {
		t.Fatal("reward pool grew during distribution")
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestDoubleSignSlashTombstoneAndReplay(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	v := f.state.Staking.Validators[id]
	bondedBefore := v.Bonded()
	ev := []Evidence{{Type: "duplicate_vote", Height: 7, Time: f.state.LastBlockTime, ConsensusAddress: id}}
	events := f.state.ProcessMisbehavior(ev, 10, f.state.LastBlockTime+1)
	if len(events) != 1 {
		t.Fatalf("expected one slash event, got %d", len(events))
	}
	if v.Status != StatusTombstoned {
		t.Fatalf("status %s", v.Status)
	}
	if f.state.Staking.ActivePower[id] != 0 {
		t.Fatal("tombstoned validator remains active")
	}
	wantSlash := mulBps(bondedBefore, 500)
	if f.state.Staking.TotalSlashed != wantSlash {
		t.Fatalf("slashed %s, want %s", f.state.Staking.TotalSlashed, wantSlash)
	}
	if f.state.Staking.Burned != wantSlash {
		t.Fatalf("burned %s, want %s", f.state.Staking.Burned, wantSlash)
	}
	// Replaying the same evidence must not slash twice.
	f.state.ProcessMisbehavior(ev, 10, f.state.LastBlockTime+2)
	if f.state.Staking.TotalSlashed != wantSlash {
		t.Fatalf("replayed evidence slashed again: %s", f.state.Staking.TotalSlashed)
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestSlashDestinationTreasury(t *testing.T) {
	p := testParams()
	f := newStakingFixture(t, 1, p)
	f.state.Staking.Params.SlashDestination = SlashDestinationTreasury + f.founderAddr
	id := f.validatorIDs[0]
	before := f.state.Liquid(f.founderAddr)
	f.state.ProcessMisbehavior([]Evidence{{Type: "duplicate_vote", Height: 3, Time: f.state.LastBlockTime, ConsensusAddress: id}}, 10, f.state.LastBlockTime+1)
	if cmpAmount(f.state.Liquid(f.founderAddr), before) <= 0 {
		t.Fatal("treasury destination was not credited")
	}
	if f.state.Staking.Burned != "0" {
		t.Fatalf("burned %s with treasury destination", f.state.Staking.Burned)
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestDowntimeJailAndUnjail(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	signed := map[string]bool{id: false}
	for i := 0; i < int(testParams().MaxDowntimeBlocks); i++ {
		f.state.ProcessDowntime(int64(2+i), signed, f.state.LastBlockTime+1)
	}
	if f.state.Staking.Validators[id].Status != StatusBonded {
		t.Fatal("validator jailed before the threshold")
	}
	f.state.ProcessDowntime(10, signed, f.state.LastBlockTime+1)
	v := f.state.Staking.Validators[id]
	if v.Status != StatusJailed {
		t.Fatalf("status %s", v.Status)
	}
	if f.state.Staking.ActivePower[id] != 0 {
		t.Fatal("jailed validator remains active")
	}
	// Unjail before the jail period expires must be rejected.
	before := mustCheck(t, f.state, f.treasury, &Tx{Type: TxUnjail, Validator: id, Amount: "0"})
	if before.Code == CodeOK {
		t.Fatal("unjail before expiry was accepted")
	}
	// Advance block time beyond the jail period and unjail.
	f.state.LastBlockTime = v.JailUntil + 1
	if res := mustCheck(t, f.state, stakingTestKey(9), &Tx{Type: TxUnjail, Validator: id, Amount: "0"}); res.Code != CodeNotAllowed {
		t.Fatalf("non-operator unjail returned code %d: %s", res.Code, res.Log)
	}
	res := mustApply(t, f.state, f.treasury, &Tx{Type: TxUnjail, Validator: id, Amount: "0"})
	if res.Code != CodeOK {
		t.Fatalf("unjail rejected: %s", res.Log)
	}
	if f.state.Staking.Validators[id].Status != StatusBonded {
		t.Fatal("validator did not return to bonded state")
	}
	updates, _ := f.state.EndBlockStaking(11, f.state.LastBlockTime+1)
	if len(updates) != 1 || updates[0].Power <= 0 {
		t.Fatalf("expected re-add update, got %+v", updates)
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestDowntimeWindowCountsNonConsecutiveMisses(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	miss := map[string]bool{id: false}
	sign := map[string]bool{id: true}
	f.state.ProcessDowntime(2, miss, f.state.LastBlockTime+1)
	f.state.ProcessDowntime(3, miss, f.state.LastBlockTime+1)
	f.state.ProcessDowntime(4, sign, f.state.LastBlockTime+1)
	if f.state.Staking.Validators[id].Status != StatusBonded {
		t.Fatal("validator jailed before the window threshold")
	}
	f.state.ProcessDowntime(5, miss, f.state.LastBlockTime+1)
	if f.state.Staking.Validators[id].Status != StatusJailed {
		t.Fatal("third miss inside the downtime window did not jail the validator")
	}
}

func TestCreateValidatorRequiresConsensusProof(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	alice := stakingTestKey(9)
	aliceAddr := AddressFromPublicKey(alice.Public().(ed25519.PublicKey))
	mustApply(t, f.state, f.treasury, &Tx{Type: TxTransfer, To: aliceAddr, Amount: "1000000000000"})
	consPub, consPriv, _ := ed25519.GenerateKey(rand.Reader)
	consB64 := base64.StdEncoding.EncodeToString(consPub)
	mk := func() *Tx {
		return &Tx{Type: TxCreateValidator, ValidatorPubKey: consB64, Moniker: "proof", CommissionBps: 500, Amount: "10000000000"}
	}
	if res := mustCheck(t, f.state, alice, mk()); res.Code != CodeSignature {
		t.Fatalf("missing consensus proof returned code %d: %s", res.Code, res.Log)
	}
	bad := mk()
	bad.ConsensusSignature = base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	if res := mustCheck(t, f.state, alice, bad); res.Code != CodeSignature {
		t.Fatalf("invalid consensus proof returned code %d: %s", res.Code, res.Log)
	}
	if res := mustApplyCreate(t, f.state, alice, consPriv, mk()); res.Code != CodeOK {
		t.Fatalf("valid consensus proof rejected: %s", res.Log)
	}
}

func TestStakingDisabledRejectsStakingTransactions(t *testing.T) {
	g := &GenesisState{
		SchemaVersion: SchemaVersion, Profile: ProfileDevnet,
		ChainID: "svc-local-no-staking-1", NetworkID: "svc-local-no-staking-1",
		Denom: Denom, Decimals: Decimals, MaxSupply: MaxSupply, GenesisTime: 1_700_000_000,
	}
	keys := []ed25519.PrivateKey{stakingTestKey(1), stakingTestKey(2), stakingTestKey(3), stakingTestKey(4)}
	specs := []struct {
		id    string
		total string
		kind  string
		tr    uint64
	}{
		{"treasury", TreasuryTotal, KindLiquid, 0},
		{"founder", FounderTotal, KindVesting, FounderTranches},
		{"founders", FoundersTotal, KindVesting, FoundersTranches},
		{"participation", ParticipationTotal, KindLocked, 0},
	}
	for i, s := range specs {
		a := GenesisAllocation{ID: s.id, Address: AddressFromPublicKey(keys[i].Public().(ed25519.PublicKey)), Total: s.total, Kind: s.kind, Tranches: s.tr}
		if s.kind == KindVesting {
			a.StartTime = g.GenesisTime
			a.IntervalSeconds = MonthSeconds
		}
		g.Allocations = append(g.Allocations, a)
	}
	st, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	res := mustCheck(t, st, keys[0], &Tx{Type: TxFundRewards, Amount: "1"})
	if res.Code != CodeNotAllowed {
		t.Fatalf("staking tx on non-staking chain returned code %d: %s", res.Code, res.Log)
	}
}

func TestStakingDeterministicHashAndPersistence(t *testing.T) {
	build := func() *State {
		f := newStakingFixture(t, 1, testParams())
		alice := stakingTestKey(9)
		mustApply(t, f.state, f.treasury, &Tx{Type: TxTransfer, To: AddressFromPublicKey(alice.Public().(ed25519.PublicKey)), Amount: "1000000000000"})
		mustApply(t, f.state, alice, &Tx{Type: TxDelegate, Validator: f.validatorIDs[0], Amount: "1000000000"})
		return f.state
	}
	a := build()
	b := build()
	ha, err := a.Hash()
	if err != nil {
		t.Fatal(err)
	}
	hb, err := b.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if string(ha) != string(hb) {
		t.Fatal("identical staking histories produced different hashes")
	}
	path := filepath.Join(t.TempDir(), "state.json")
	if err := a.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	hc, err := loaded.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if string(ha) != string(hc) {
		t.Fatal("state hash changed after persistence round trip")
	}
	if err := loaded.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestStakingSigningDomainSeparation(t *testing.T) {
	transfer := &Tx{Type: TxTransfer, ChainID: "svc-local-x", Sender: "svc0000000000000000000000000000000000000000", Amount: "1", Fee: "0"}
	b, err := SigningBytes(transfer)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), SignatureDomain+"\n") {
		t.Fatal("transfer did not use the v1 signing domain")
	}
	stake := &Tx{Type: TxDelegate, ChainID: "svc-local-x", Sender: "svc0000000000000000000000000000000000000000", Amount: "1", Fee: "0", Validator: strings.Repeat("A", 40)}
	b, err = SigningBytes(stake)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), SignatureDomainStaking+"\n") {
		t.Fatal("staking did not use the v2 signing domain")
	}
}

func TestMaxValidatorsSelectionRotatesByStake(t *testing.T) {
	params := testParams()
	params.MaxValidators = 2
	f := newStakingFixture(t, 2, params)
	alice := stakingTestKey(9)
	aliceAddr := AddressFromPublicKey(alice.Public().(ed25519.PublicKey))
	mustApply(t, f.state, f.treasury, &Tx{Type: TxTransfer, To: aliceAddr, Amount: "1000000000000"})
	consPub, consPriv, _ := ed25519.GenerateKey(rand.Reader)
	consB64 := base64.StdEncoding.EncodeToString(consPub)
	consID, _ := ConsensusAddressFromB64(consB64)
	mustApplyCreate(t, f.state, alice, consPriv, &Tx{Type: TxCreateValidator, ValidatorPubKey: consB64, Moniker: "third", CommissionBps: 500, Amount: "50000000000"})
	updates, _ := f.state.EndBlockStaking(2, f.state.LastBlockTime+1)
	if len(updates) == 0 {
		t.Fatal("expected validator set updates")
	}
	if f.state.Staking.ActivePower[consID] != 500 {
		t.Fatalf("third validator power %d", f.state.Staking.ActivePower[consID])
	}
	if len(f.state.Staking.ActiveSet) != 2 {
		t.Fatalf("active set size %d", len(f.state.Staking.ActiveSet))
	}
	// One of the original validators must have been removed with power 0.
	removed := false
	for _, u := range updates {
		if u.Power == 0 {
			removed = true
		}
	}
	if !removed {
		t.Fatalf("no power-0 removal update: %+v", updates)
	}
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestStakingSupplyConservationUnderAllOperations(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	alice := stakingTestKey(9)
	aliceAddr := AddressFromPublicKey(alice.Public().(ed25519.PublicKey))
	mustApply(t, f.state, f.treasury, &Tx{Type: TxTransfer, To: aliceAddr, Amount: "1000000000000"})
	mustApply(t, f.state, alice, &Tx{Type: TxDelegate, Validator: f.validatorIDs[0], Amount: "1000000000"})
	mustApply(t, f.state, alice, &Tx{Type: TxUndelegate, Validator: f.validatorIDs[0], Amount: "400000000"})
	mustApply(t, f.state, f.treasury, &Tx{Type: TxFundRewards, Amount: "1000000000"})
	f.state.EndBlockStaking(2, f.state.LastBlockTime+1)
	f.state.ProcessMisbehavior([]Evidence{{Type: "duplicate_vote", Height: 4, Time: f.state.LastBlockTime, ConsensusAddress: f.validatorIDs[0]}}, 10, f.state.LastBlockTime+1)
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
	supply := f.state.SupplyView()
	total := new(big.Int)
	for _, k := range []string{"circulating", "vesting_unclaimed", "locked", "bonded", "unbonding", "reward_pool", "burned"} {
		v, ok := new(big.Int).SetString(supply[k], 10)
		if !ok {
			t.Fatalf("supply field %s is not numeric: %q", k, supply[k])
		}
		total.Add(total, v)
	}
	if total.String() != MaxSupply {
		t.Fatalf("supply components sum to %s, want %s", total.String(), MaxSupply)
	}
}

func TestStakingGenesisJSONRoundTrip(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	b, err := json.Marshal(f.genesis)
	if err != nil {
		t.Fatal(err)
	}
	var decoded GenesisState
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if err := ValidateGenesis(&decoded); err != nil {
		t.Fatal(err)
	}
	st, err := NewState(&decoded)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestStakingStateFileIsPrivate(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	path := filepath.Join(t.TempDir(), "state.json")
	if err := f.state.Save(path); err != nil {
		t.Fatal(err)
	}
	if err := securefile.VerifyRestricted(path); err != nil {
		t.Fatal(err)
	}
}

func TestDowntimeMaxMustBeLessThanWindow(t *testing.T) {
	p := testParams()
	p.DowntimeWindowBlocks = 5
	p.MaxDowntimeBlocks = 5
	if err := ValidateStakingParams(&p); err == nil {
		t.Fatal("max_downtime_blocks equal to downtime_window_blocks was accepted")
	}
}

func TestDowntimeJailsAtWindowBoundary(t *testing.T) {
	p := testParams()
	p.DowntimeWindowBlocks = 3
	p.MaxDowntimeBlocks = 2
	f := newStakingFixture(t, 1, p)
	id := f.validatorIDs[0]
	miss := map[string]bool{id: false}
	for h := int64(2); h <= 3; h++ {
		f.state.ProcessDowntime(h, miss, f.state.LastBlockTime+1)
	}
	if f.state.Staking.Validators[id].Status != StatusBonded {
		t.Fatal("validator jailed before exceeding the threshold")
	}
	f.state.ProcessDowntime(4, miss, f.state.LastBlockTime+1)
	if f.state.Staking.Validators[id].Status != StatusJailed {
		t.Fatal("validator missing every block in the window was not jailed")
	}
}

func TestDowntimeIgnoresValidatorsNotInLastCommit(t *testing.T) {
	p := testParams()
	p.DowntimeWindowBlocks = 3
	p.MaxDowntimeBlocks = 2
	f := newStakingFixture(t, 1, p)
	id := f.validatorIDs[0]
	// A newly added validator is not present in the previous commit's
	// validator set. It must not accrue missed blocks until it can sign.
	for h := int64(2); h <= 10; h++ {
		f.state.ProcessDowntime(h, map[string]bool{}, f.state.LastBlockTime+1)
	}
	v := f.state.Staking.Validators[id]
	if v.Status != StatusBonded || v.MissedBlocks != 0 {
		t.Fatalf("new validator accrued downtime: status=%s missed=%d", v.Status, v.MissedBlocks)
	}
}

func TestCheckInvariantsRejectsMalformedDelegationKey(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	f.state.Staking.Delegations["malformed"] = &Delegation{Delegator: "svc0000000000000000000000000000000000000000", Validator: "A", Amount: "1"}
	if err := f.state.Staking.CheckInvariants(); err == nil {
		t.Fatal("malformed delegation key was accepted")
	}
}

func TestCheckInvariantsRejectsInvalidAmountWithoutPanic(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	f.state.Staking.TotalBonded = "not-a-number"
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("invariant check panicked on invalid amount: %v", r)
		}
	}()
	if err := f.state.Staking.CheckInvariants(); err == nil {
		t.Fatal("invalid amount was accepted")
	}
}

func TestLoadStateRejectsTamperedAmounts(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	path := filepath.Join(t.TempDir(), "state.json")
	if err := f.state.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	accounts := doc["accounts"].(map[string]any)
	for _, v := range accounts {
		v.(map[string]any)["liquid"] = "not-a-number"
		break
	}
	tampered, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadState(path); err == nil {
		t.Fatal("tampered state amount was accepted")
	}
}

func TestLoadStateRejectsMalformedDelegationKey(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	path := filepath.Join(t.TempDir(), "state.json")
	if err := f.state.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	staking := doc["staking"].(map[string]any)
	delegations := staking["delegations"].(map[string]any)
	delegations["malformed"] = map[string]any{"delegator": "svc0000000000000000000000000000000000000000", "validator": "A", "amount": "1"}
	tampered, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadState(path); err == nil {
		t.Fatal("malformed delegation key in state was accepted")
	}
}
