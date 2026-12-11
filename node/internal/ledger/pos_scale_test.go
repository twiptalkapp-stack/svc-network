package ledger

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func deterministicStakingKey(i int) ed25519.PrivateKey {
	var seed [ed25519.SeedSize]byte
	seed[0] = 0x5A
	binary.BigEndian.PutUint64(seed[len(seed)-8:], uint64(i)+1)
	return ed25519.NewKeyFromSeed(seed[:])
}

// largeStakingState builds a staking genesis with n distinct validators funded
// from the liquid treasury allocation. It is used to exercise validator counts
// above the old arbitrary 100-validator genesis ceiling.
func largeStakingState(t *testing.T, n int, params StakingParams) *State {
	t.Helper()
	treasury := deterministicStakingKey(1)
	founder := deterministicStakingKey(2)
	founders := deterministicStakingKey(3)
	participation := deterministicStakingKey(4)
	g := &GenesisState{
		SchemaVersion: SchemaVersion,
		Profile:       ProfileDevnet,
		ChainID:       "svc-local-large-staking-1",
		NetworkID:     "svc-local-large-staking-1",
		Denom:         Denom,
		Decimals:      Decimals,
		MaxSupply:     MaxSupply,
		GenesisTime:   1_700_000_000,
	}
	for _, a := range []struct {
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
	} {
		ga := GenesisAllocation{ID: a.id, Address: AddressFromPublicKey(a.pub), Total: a.total, Kind: a.kind, Tranches: a.tr}
		if a.kind == KindVesting {
			ga.StartTime = g.GenesisTime
			ga.IntervalSeconds = MonthSeconds
		}
		g.Allocations = append(g.Allocations, ga)
	}
	sg := &StakingGenesis{Params: params}
	for i := 0; i < n; i++ {
		pub := deterministicStakingKey(1000 + i).Public().(ed25519.PublicKey)
		sg.Validators = append(sg.Validators, GenesisValidator{
			Operator:        AddressFromPublicKey(treasury.Public().(ed25519.PublicKey)),
			ConsensusPubKey: base64.StdEncoding.EncodeToString(pub),
			Moniker:         fmt.Sprintf("validator-%04d", i),
			CommissionBps:   500,
			SelfBond:        testSelfBond,
		})
	}
	g.Staking = sg
	st, err := NewState(g)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestStakingGenesisSupportsLargeValidatorPopulations(t *testing.T) {
	for _, n := range []int{128, 256} {
		n := n
		t.Run(fmt.Sprintf("%d_validators", n), func(t *testing.T) {
			p := testParams()
			p.MaxValidators = n
			st := largeStakingState(t, n, p)
			if len(st.Staking.Validators) != n {
				t.Fatalf("registered validators %d, want %d", len(st.Staking.Validators), n)
			}
			if len(st.Staking.ActiveSet) != n {
				t.Fatalf("active validators %d, want %d", len(st.Staking.ActiveSet), n)
			}
			if err := st.CheckCommittedInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestStakingParamsRejectUnsafeDurations(t *testing.T) {
	cases := []struct {
		name string
		edit func(*StakingParams)
	}{
		{"unbonding overflow", func(p *StakingParams) { p.UnbondingSeconds = maxStakingDurationSeconds + 1 }},
		{"jail overflow", func(p *StakingParams) { p.JailSeconds = maxStakingDurationSeconds + 1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := testParams()
			p.EvidenceMaxAgeSeconds = 1
			tc.edit(&p)
			if err := ValidateStakingParams(&p); err == nil {
				t.Fatal("unsafe duration was accepted")
			}
		})
	}
}

func TestAddSecondsSaturatesInsteadOfOverflowing(t *testing.T) {
	if got := addSeconds(math.MaxInt64-10, 100); got != math.MaxInt64 {
		t.Fatalf("addSeconds overflowed to %d, want %d", got, int64(math.MaxInt64))
	}
	if got := addSeconds(100, 50); got != 150 {
		t.Fatalf("addSeconds(100,50) = %d", got)
	}
}

func TestActiveSetCannotExceedMaxValidators(t *testing.T) {
	f := newStakingFixture(t, 2, testParams())
	f.state.Staking.Params.MaxValidators = 1
	if err := f.state.CheckInvariants(); err == nil {
		t.Fatal("active set larger than max_validators was accepted")
	}
}

func TestActivePowerCannotExceedConsensusLimit(t *testing.T) {
	f := newStakingFixture(t, 2, testParams())
	for _, id := range f.validatorIDs {
		f.state.Staking.ActivePower[id] = MaxTotalVotingPower
	}
	if err := f.state.CheckInvariants(); err == nil {
		t.Fatal("active power above the consensus total limit was accepted")
	}
}

func TestCommittedInvariantsRejectPowerAboveStake(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	f.state.Staking.ActivePower[id]++
	if err := f.state.CheckInvariants(); err != nil {
		t.Fatalf("structural invariants should still hold: %v", err)
	}
	if err := f.state.CheckCommittedInvariants(); err == nil {
		t.Fatal("committed invariants accepted power above the stake-derived value")
	}
}

func TestCommittedInvariantsAllowStakeGrowthBeforeEpoch(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	id := f.validatorIDs[0]
	f.state.Height = 1
	mustApply(t, f.state, f.treasury, &Tx{Type: TxDelegate, Validator: id, Amount: testSelfBond})
	if err := f.state.CheckCommittedInvariants(); err != nil {
		t.Fatalf("a delegation before the epoch should not fail committed invariants: %v", err)
	}
}
