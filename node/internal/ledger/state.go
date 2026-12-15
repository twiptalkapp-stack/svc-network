package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/node/internal/governance"
)

const (
	// SchemaVersion is the current persisted-state schema. Version 2 added
	// unbonding creation heights, which evidence slashing needs.
	SchemaVersion         = 2
	PreviousSchemaVersion = 1
	Denom                 = "asvc"
	Decimals              = 8

	// Approved founder economics, expressed in base units (10^8 per SVC).
	MaxSupply          = "1000000000000000000" // 10,000,000,000 SVC
	TreasuryTotal      = "50000000000000000"   // 500,000,000 SVC
	FounderTotal       = "250000000000000000"  // 2,500,000,000 SVC
	FoundersTotal      = "50000000000000000"   // 500,000,000 SVC
	ParticipationTotal = "650000000000000000"  // 6,500,000,000 SVC

	FounderTranches  = 48
	FoundersTranches = 24
	// Devnet-only month length. Production must use calendar months or an
	// on-chain epoch rule; this is recorded in the decision register.
	MonthSeconds = 30 * 24 * 60 * 60

	KindLiquid  = "liquid"
	KindVesting = "vesting"
	KindLocked  = "locked"
)

// ProfileDevnet is the local-only profile. ProfileMainnet is the fail-closed
// public profile: it requires explicit mainnet identities, a fee policy and a
// separately verified signer/custody path.
const (
	ProfileDevnet  = "devnet"
	ProfileMainnet = "mainnet"
)

type GenesisAllocation struct {
	ID              string `json:"id"`
	Address         string `json:"address"`
	Total           string `json:"total"`
	Kind            string `json:"kind"`
	Tranches        uint64 `json:"tranches,omitempty"`
	IntervalSeconds int64  `json:"interval_seconds,omitempty"`
	StartTime       int64  `json:"start_time,omitempty"`
}

// GovernanceGenesis is the genesis gate for governance. Enabling it requires
// an explicit D10/D12 parameter set, a valid treasury address and a founder
// authorization whose canonical approval hash binds both. The production build
// approves no decisions, so enabled governance stays rejected.
type GovernanceGenesis struct {
	Enabled         bool                     `json:"enabled"`
	Params          *governance.Params       `json:"params,omitempty"`
	Authorization   *GovernanceAuthorization `json:"authorization,omitempty"`
	TreasuryAddress string                   `json:"treasury_address,omitempty"`
}

// ValidateGovernanceGenesis is fail-closed in production: no authorization
// decision is approved by this build.
func ValidateGovernanceGenesis(g *GovernanceGenesis) error {
	return validateGovernanceGenesisWithApprovals(g, approvedGovernanceDecisions())
}

// GenesisState is the app_state section of the SVC genesis document.
type GenesisState struct {
	SchemaVersion int                 `json:"schema_version"`
	Profile       string              `json:"profile"`
	ChainID       string              `json:"chain_id"`
	NetworkID     string              `json:"network_id"`
	Denom         string              `json:"denom"`
	Decimals      int                 `json:"decimals"`
	MaxSupply     string              `json:"max_supply"`
	GenesisTime   int64               `json:"genesis_time_unix"`
	Allocations   []GenesisAllocation `json:"allocations"`
	Staking       *StakingGenesis     `json:"staking,omitempty"`
	FeePolicy     *FeePolicy          `json:"fee_policy,omitempty"`
	Governance    *GovernanceGenesis  `json:"governance,omitempty"`
}

type Account struct {
	Liquid string `json:"liquid"`
	Nonce  uint64 `json:"nonce"`
}

type Allocation struct {
	ID              string `json:"id"`
	Address         string `json:"address"`
	Total           string `json:"total"`
	Claimed         string `json:"claimed"`
	Kind            string `json:"kind"`
	Tranches        uint64 `json:"tranches,omitempty"`
	IntervalSeconds int64  `json:"interval_seconds,omitempty"`
	StartTime       int64  `json:"start_time,omitempty"`
}

type State struct {
	SchemaVersion int                    `json:"schema_version"`
	Profile       string                 `json:"profile"`
	ChainID       string                 `json:"chain_id"`
	NetworkID     string                 `json:"network_id"`
	Denom         string                 `json:"denom"`
	Decimals      int                    `json:"decimals"`
	MaxSupply     string                 `json:"max_supply"`
	Height        int64                  `json:"height"`
	LastBlockTime int64                  `json:"last_block_time_unix"`
	TxCount       uint64                 `json:"tx_count"`
	TotalClaimed  string                 `json:"total_claimed"`
	Accounts      map[string]*Account    `json:"accounts"`
	Allocations   map[string]*Allocation `json:"allocations"`
	Staking       *StakingState          `json:"staking,omitempty"`
	FeePolicy     *FeePolicy             `json:"fee_policy,omitempty"`
	Governance    *GovernanceState       `json:"governance,omitempty"`
}

func ValidateGenesis(g *GenesisState) error {
	return validateGenesisWithApprovals(g, approvedGovernanceDecisions())
}

func validateGenesisWithApprovals(g *GenesisState, approved map[string]GovernanceApproval) error {
	if g.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported app_state schema_version %d", g.SchemaVersion)
	}
	if err := ValidateProfileIdentity(g.Profile, g.ChainID, g.NetworkID); err != nil {
		return err
	}
	if g.Profile == ProfileMainnet && g.FeePolicy == nil {
		return fmt.Errorf("mainnet genesis requires an explicit fee_policy")
	}
	if err := g.FeePolicy.Validate(); err != nil {
		return fmt.Errorf("invalid fee_policy: %w", err)
	}
	return validateGenesisEconomicsWithApprovals(g, approved)
}

// ValidateGenesisEconomics checks the approved supply and allocation rules
// without asserting a network profile. Devnet genesis uses it through
// ValidateGenesis; the mainnet manifest validator uses it to reuse exactly the
// same economics without relaxing the devnet-only startup path.
func ValidateGenesisEconomics(g *GenesisState) error {
	return validateGenesisEconomicsWithApprovals(g, approvedGovernanceDecisions())
}

func validateGenesisEconomicsWithApprovals(g *GenesisState, approved map[string]GovernanceApproval) error {
	if g.Denom != Denom || g.Decimals != Decimals {
		return fmt.Errorf("denom must be %s with %d decimals", Denom, Decimals)
	}
	if g.MaxSupply != MaxSupply {
		return fmt.Errorf("max_supply must be %s base units (10,000,000,000 SVC)", MaxSupply)
	}
	if g.GenesisTime <= 0 {
		return fmt.Errorf("genesis_time_unix is required")
	}
	if err := g.FeePolicy.Validate(); err != nil {
		return fmt.Errorf("invalid fee_policy: %w", err)
	}
	if err := validateGovernanceGenesisWithApprovals(g.Governance, approved); err != nil {
		return err
	}
	if g.Governance != nil && g.Governance.Enabled {
		if g.Staking == nil || !g.Staking.Params.Enabled {
			return fmt.Errorf("enabled governance requires enabled staking for its voting-power snapshot")
		}
	}
	if err := ValidateAllocationSet(g.Allocations, g.GenesisTime, MonthSeconds); err != nil {
		return err
	}
	if g.Staking != nil {
		if err := ValidateStakingGenesis(g.Staking, g.Allocations); err != nil {
			return fmt.Errorf("invalid staking genesis: %w", err)
		}
	}
	return nil
}

// ValidateAllocationSet checks the approved supply, allocation identifiers,
// kinds, tranche counts and addresses. requireInterval pins the vesting
// interval when non-zero; zero requires a positive interval and leaves the
// production month rule to an explicit decision.
func ValidateAllocationSet(allocs []GenesisAllocation, genesisTime, requireInterval int64) error {
	if genesisTime <= 0 {
		return fmt.Errorf("genesis_time_unix is required")
	}
	want := map[string]struct {
		total    string
		kind     string
		tranches uint64
	}{
		"treasury":      {TreasuryTotal, KindLiquid, 0},
		"founder":       {FounderTotal, KindVesting, FounderTranches},
		"founders":      {FoundersTotal, KindVesting, FoundersTranches},
		"participation": {ParticipationTotal, KindLocked, 0},
	}
	seen := map[string]bool{}
	seenAddr := map[string]bool{}
	sum := "0"
	for _, a := range allocs {
		w, ok := want[a.ID]
		if !ok {
			return fmt.Errorf("unexpected allocation id %q", a.ID)
		}
		if seen[a.ID] {
			return fmt.Errorf("duplicate allocation id %q", a.ID)
		}
		seen[a.ID] = true
		if a.Total != w.total {
			return fmt.Errorf("allocation %s total must be %s base units, found %s", a.ID, w.total, a.Total)
		}
		if a.Kind != w.kind {
			return fmt.Errorf("allocation %s kind must be %s", a.ID, w.kind)
		}
		if a.Tranches != w.tranches {
			return fmt.Errorf("allocation %s tranches must be %d", a.ID, w.tranches)
		}
		if a.Kind == KindVesting {
			if requireInterval > 0 {
				if a.IntervalSeconds != requireInterval {
					return fmt.Errorf("allocation %s interval_seconds must be %d, found %d", a.ID, requireInterval, a.IntervalSeconds)
				}
			} else if a.IntervalSeconds <= 0 {
				return fmt.Errorf("allocation %s interval_seconds must be positive", a.ID)
			}
			if a.StartTime != genesisTime {
				return fmt.Errorf("allocation %s start_time must equal genesis_time_unix", a.ID)
			}
		}
		if !ValidAddress(a.Address) {
			return fmt.Errorf("allocation %s address %q is not a valid SVC address", a.ID, a.Address)
		}
		if a.Address == GovernanceEscrowAddress() {
			return fmt.Errorf("allocation %s must not use the governance escrow address", a.ID)
		}
		if seenAddr[a.Address] {
			return fmt.Errorf("allocation %s reuses address %s", a.ID, a.Address)
		}
		seenAddr[a.Address] = true
		if _, err := parseAmount(a.Total); err != nil {
			return fmt.Errorf("allocation %s: %w", a.ID, err)
		}
		sum = addAmount(sum, a.Total)
	}
	for id := range want {
		if !seen[id] {
			return fmt.Errorf("missing allocation %q", id)
		}
	}
	if sum != MaxSupply {
		return fmt.Errorf("allocations sum to %s, expected max supply %s", sum, MaxSupply)
	}
	return nil
}

func ValidateStakingGenesis(sg *StakingGenesis, allocations []GenesisAllocation) error {
	if sg == nil {
		return nil
	}
	if err := ValidateStakingParams(&sg.Params); err != nil {
		return err
	}
	if !sg.Params.Enabled {
		if len(sg.Validators) != 0 {
			return fmt.Errorf("staking validators are present but staking is disabled")
		}
		return nil
	}
	if len(sg.Validators) == 0 {
		return fmt.Errorf("staking is enabled but no genesis validators are configured")
	}
	if len(sg.Validators) > sg.Params.MaxValidators {
		return fmt.Errorf("staking genesis has %d validators, more than max_validators %d", len(sg.Validators), sg.Params.MaxValidators)
	}
	liquid := map[string]string{}
	for _, a := range allocations {
		if a.Kind == KindLiquid {
			liquid[a.Address] = a.Total
		}
	}
	spend := map[string]*big.Int{}
	seenPub := map[string]bool{}
	seenConsensus := map[string]bool{}
	var totalPower int64
	for i, v := range sg.Validators {
		if !ValidAddress(v.Operator) {
			return fmt.Errorf("staking validator %d operator %q is not a valid SVC address", i, v.Operator)
		}
		if _, ok := liquid[v.Operator]; !ok {
			return fmt.Errorf("staking validator %d operator %s has no liquid genesis allocation to fund its self bond", i, v.Operator)
		}
		if strings.TrimSpace(v.Moniker) == "" || len(v.Moniker) > 64 {
			return fmt.Errorf("staking validator %d moniker must be 1-64 characters", i)
		}
		if v.CommissionBps < sg.Params.MinCommissionBps || v.CommissionBps > sg.Params.MaxCommissionBps {
			return fmt.Errorf("staking validator %d commission %d bps is outside [%d,%d]", i, v.CommissionBps, sg.Params.MinCommissionBps, sg.Params.MaxCommissionBps)
		}
		if _, err := parseAmount(v.SelfBond); err != nil || isZeroAmount(v.SelfBond) {
			return fmt.Errorf("staking validator %d self bond must be a positive base-unit amount", i)
		}
		if cmpAmount(v.SelfBond, sg.Params.MinSelfBond) < 0 {
			return fmt.Errorf("staking validator %d self bond is below min_self_bond", i)
		}
		cons, err := ConsensusAddressFromB64(v.ConsensusPubKey)
		if err != nil {
			return fmt.Errorf("staking validator %d: %w", i, err)
		}
		if seenPub[v.ConsensusPubKey] || seenConsensus[cons] {
			return fmt.Errorf("staking validator %d reuses a consensus public key", i)
		}
		seenPub[v.ConsensusPubKey] = true
		seenConsensus[cons] = true
		if spend[v.Operator] == nil {
			spend[v.Operator] = new(big.Int)
		}
		spend[v.Operator].Add(spend[v.Operator], mustAmount(v.SelfBond))
		for j, d := range v.Delegations {
			if !ValidAddress(d.Delegator) {
				return fmt.Errorf("staking validator %d delegation %d has an invalid delegator", i, j)
			}
			if _, ok := liquid[d.Delegator]; !ok {
				return fmt.Errorf("staking validator %d delegation %d delegator %s has no liquid genesis allocation", i, j, d.Delegator)
			}
			if _, err := parseAmount(d.Amount); err != nil || isZeroAmount(d.Amount) {
				return fmt.Errorf("staking validator %d delegation %d amount must be positive", i, j)
			}
			if cmpAmount(d.Amount, sg.Params.MinDelegation) < 0 {
				return fmt.Errorf("staking validator %d delegation %d is below min_delegation", i, j)
			}
			if spend[d.Delegator] == nil {
				spend[d.Delegator] = new(big.Int)
			}
			spend[d.Delegator].Add(spend[d.Delegator], mustAmount(d.Amount))
		}
		power, err := PowerForBonded(sg.Params, GenesisValidatorBonded(&v))
		if err != nil {
			return fmt.Errorf("staking validator %d power: %w", i, err)
		}
		if power <= 0 {
			return fmt.Errorf("staking validator %d has zero consensus power", i)
		}
		if power > MaxTotalVotingPower-totalPower {
			return fmt.Errorf("staking genesis total voting power exceeds the consensus limit %d", MaxTotalVotingPower)
		}
		totalPower += power
	}
	for addr, used := range spend {
		if used.Cmp(mustAmount(liquid[addr])) > 0 {
			return fmt.Errorf("staking genesis spends %s from %s but only %s is liquid", used.String(), addr, liquid[addr])
		}
	}
	return nil
}

func NewState(g *GenesisState) (*State, error) {
	return newStateWithApprovals(g, approvedGovernanceDecisions())
}

func newStateWithApprovals(g *GenesisState, approved map[string]GovernanceApproval) (*State, error) {
	if err := validateGenesisWithApprovals(g, approved); err != nil {
		return nil, err
	}
	st := &State{
		SchemaVersion: SchemaVersion,
		Profile:       g.Profile,
		ChainID:       g.ChainID,
		NetworkID:     g.NetworkID,
		Denom:         g.Denom,
		Decimals:      g.Decimals,
		MaxSupply:     g.MaxSupply,
		LastBlockTime: g.GenesisTime,
		TotalClaimed:  "0",
		Accounts:      map[string]*Account{},
		Allocations:   map[string]*Allocation{},
		FeePolicy:     g.FeePolicy,
	}
	for _, a := range g.Allocations {
		alloc := &Allocation{
			ID:              a.ID,
			Address:         a.Address,
			Total:           a.Total,
			Claimed:         "0",
			Kind:            a.Kind,
			Tranches:        a.Tranches,
			IntervalSeconds: a.IntervalSeconds,
			StartTime:       a.StartTime,
		}
		st.Allocations[a.ID] = alloc
		liquid := "0"
		if a.Kind == KindLiquid {
			liquid = a.Total
		}
		st.Accounts[a.Address] = &Account{Liquid: liquid, Nonce: 0}
	}
	if g.Staking != nil && g.Staking.Params.Enabled {
		if err := st.initStaking(g.Staking); err != nil {
			return nil, err
		}
	}
	if g.Governance != nil && g.Governance.Enabled {
		st.Governance = newGovernanceState(g.Governance)
		st.ensureAccount(GovernanceEscrowAddress())
		st.ensureAccount(GovernanceBurnAddress())
	}
	if err := st.checkCommittedInvariantsWithApprovals(approved); err != nil {
		return nil, fmt.Errorf("genesis invariant check: %w", err)
	}
	return st, nil
}

func (s *State) initStaking(g *StakingGenesis) error {
	st := &StakingState{
		Params:          g.Params,
		Validators:      map[string]*Validator{},
		Delegations:     map[string]*Delegation{},
		NextUnbondingID: 1,
		RewardPool:      "0",
		TotalBonded:     "0",
		TotalSlashed:    "0",
		Burned:          "0",
		ActiveSet:       []string{},
		ActivePower:     map[string]int64{},
		Removed:         map[string]int64{},
		Evidence:        map[string]bool{},
	}
	// Sort genesis validators by consensus address so genesis processing and
	// state hashing do not depend on the order of the JSON array.
	vals := append([]GenesisValidator(nil), g.Validators...)
	sort.Slice(vals, func(i, j int) bool {
		ci, _ := ConsensusAddressFromB64(vals[i].ConsensusPubKey)
		cj, _ := ConsensusAddressFromB64(vals[j].ConsensusPubKey)
		return ci < cj
	})
	for _, gv := range vals {
		cons, err := ConsensusAddressFromB64(gv.ConsensusPubKey)
		if err != nil {
			return err
		}
		op := s.ensureAccount(gv.Operator)
		if cmpAmount(op.Liquid, gv.SelfBond) < 0 {
			return fmt.Errorf("validator %s operator %s has %s liquid, needs %s", cons, gv.Operator, op.Liquid, gv.SelfBond)
		}
		op.Liquid, _ = subAmount(op.Liquid, gv.SelfBond)
		v := &Validator{
			ConsensusPubKey:  gv.ConsensusPubKey,
			ConsensusAddress: cons,
			Operator:         gv.Operator,
			Moniker:          gv.Moniker,
			CommissionBps:    gv.CommissionBps,
			SelfBond:         gv.SelfBond,
			Delegated:        "0",
			Status:           StatusBonded,
			// The first processed height starts the downtime window, so a
			// full window of W blocks can be counted before it resets.
			WindowStart: 0,
		}
		st.Validators[cons] = v
		st.addBonded(gv.SelfBond)
		for _, gd := range gv.Delegations {
			acc := s.ensureAccount(gd.Delegator)
			if cmpAmount(acc.Liquid, gd.Amount) < 0 {
				return fmt.Errorf("validator %s delegator %s has %s liquid, needs %s", cons, gd.Delegator, acc.Liquid, gd.Amount)
			}
			acc.Liquid, _ = subAmount(acc.Liquid, gd.Amount)
			if gd.Delegator == gv.Operator {
				v.SelfBond = addAmount(v.SelfBond, gd.Amount)
			} else {
				key := delegationKey(gd.Delegator, cons)
				if d := st.Delegations[key]; d != nil {
					d.Amount = addAmount(d.Amount, gd.Amount)
				} else {
					st.Delegations[key] = &Delegation{Delegator: gd.Delegator, Validator: cons, Amount: gd.Amount}
				}
				v.Delegated = addAmount(v.Delegated, gd.Amount)
			}
			st.addBonded(gd.Amount)
		}
	}
	st.ActiveSet, st.ActivePower = st.selectActiveSet()
	if len(st.ActiveSet) != len(st.Validators) {
		return fmt.Errorf("staking genesis has %d validators but only %d fit in max_validators", len(st.Validators), len(st.ActiveSet))
	}
	s.Staking = st
	return st.CheckCommittedInvariants()
}

// validateApprovedAllocations rejects a persisted state whose allocation
// design differs from the approved founder economics. Genesis validation
// already enforces this, but a state file could be edited or corrupted after
// commit; supply conservation alone would not catch a same-sum swap between
// pools or a changed vesting schedule.
func (s *State) validateApprovedAllocations() error {
	want := map[string]struct {
		total    string
		kind     string
		tranches uint64
	}{
		"treasury":      {TreasuryTotal, KindLiquid, 0},
		"founder":       {FounderTotal, KindVesting, FounderTranches},
		"founders":      {FoundersTotal, KindVesting, FoundersTranches},
		"participation": {ParticipationTotal, KindLocked, 0},
	}
	if len(s.Allocations) != len(want) {
		return fmt.Errorf("state has %d allocations, expected %d", len(s.Allocations), len(want))
	}
	var vestingStart int64
	vestingSeen := 0
	totalClaimed := "0"
	seenAddr := map[string]bool{}
	// Sorted, so a state with more than one bad allocation is always refused
	// with the same message; a map range would vary the reported reason by run.
	ids := make([]string, 0, len(s.Allocations))
	for id := range s.Allocations {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		a := s.Allocations[id]
		if a == nil {
			return fmt.Errorf("allocation %q is nil", id)
		}
		if a.ID != id {
			return fmt.Errorf("allocation map key %q does not match id %q", id, a.ID)
		}
		w, ok := want[id]
		if !ok {
			return fmt.Errorf("unexpected allocation id %q", id)
		}
		if !ValidAddress(a.Address) {
			return fmt.Errorf("allocation %s address %q is not a valid SVC address", id, a.Address)
		}
		if a.Address == GovernanceEscrowAddress() {
			return fmt.Errorf("allocation %s must not use the governance escrow address", id)
		}
		if seenAddr[a.Address] {
			return fmt.Errorf("allocation %s reuses address %s", id, a.Address)
		}
		seenAddr[a.Address] = true
		if a.Total != w.total {
			return fmt.Errorf("allocation %s total must be %s, found %s", id, w.total, a.Total)
		}
		if a.Kind != w.kind {
			return fmt.Errorf("allocation %s kind must be %s, found %s", id, w.kind, a.Kind)
		}
		if a.Tranches != w.tranches {
			return fmt.Errorf("allocation %s tranches must be %d, found %d", id, w.tranches, a.Tranches)
		}
		if a.Kind == KindVesting {
			if a.IntervalSeconds != MonthSeconds {
				return fmt.Errorf("allocation %s interval_seconds must be %d, found %d", id, MonthSeconds, a.IntervalSeconds)
			}
			if a.StartTime <= 0 {
				return fmt.Errorf("allocation %s start_time must be positive", id)
			}
			if a.StartTime > s.LastBlockTime {
				return fmt.Errorf("allocation %s start_time %d is after the last block time %d", id, a.StartTime, s.LastBlockTime)
			}
			if vestingSeen == 0 {
				vestingStart = a.StartTime
			} else if a.StartTime != vestingStart {
				return fmt.Errorf("vesting allocations must share one start_time")
			}
			vestingSeen++
		}
		if _, err := parseAmount(a.Total); err != nil {
			return fmt.Errorf("allocation %s total: %w", id, err)
		}
		if _, err := parseAmount(a.Claimed); err != nil {
			return fmt.Errorf("allocation %s claimed: %w", id, err)
		}
		if cmpAmount(a.Claimed, a.Total) > 0 {
			return fmt.Errorf("allocation %s claimed %s exceeds total %s", id, a.Claimed, a.Total)
		}
		totalClaimed = addAmount(totalClaimed, a.Claimed)
	}
	if totalClaimed != s.TotalClaimed {
		return fmt.Errorf("total_claimed %s does not match allocation claims %s", s.TotalClaimed, totalClaimed)
	}
	return nil
}

func (s *State) Liquid(address string) string {
	if a, ok := s.Accounts[address]; ok {
		return a.Liquid
	}
	return "0"
}

func (s *State) Nonce(address string) uint64 {
	if a, ok := s.Accounts[address]; ok {
		return a.Nonce
	}
	return 0
}

func (s *State) ensureAccount(address string) *Account {
	if a, ok := s.Accounts[address]; ok {
		return a
	}
	a := &Account{Liquid: "0"}
	s.Accounts[address] = a
	return a
}

// ElapsedTranches counts whole monthly tranches that have elapsed at blockTime.
func ElapsedTranches(a *Allocation, blockTime int64) uint64 {
	if a.Kind != KindVesting || a.IntervalSeconds <= 0 || a.Tranches == 0 {
		return 0
	}
	if blockTime <= a.StartTime {
		return 0
	}
	n := uint64((blockTime - a.StartTime) / a.IntervalSeconds)
	if n > a.Tranches {
		n = a.Tranches
	}
	return n
}

func Claimable(a *Allocation, blockTime int64) string {
	if a.Kind != KindVesting {
		return "0"
	}
	vested := VestedAmount(a.Total, a.Tranches, ElapsedTranches(a, blockTime))
	out, err := subAmount(vested, a.Claimed)
	if err != nil {
		return "0"
	}
	return out
}

func (s *State) SupplyView() map[string]string {
	circulating := "0"
	for _, acc := range s.Accounts {
		circulating = addAmount(circulating, acc.Liquid)
	}
	vesting := "0"
	locked := "0"
	for _, a := range s.Allocations {
		switch a.Kind {
		case KindVesting:
			rem, err := subAmount(a.Total, a.Claimed)
			if err == nil {
				vesting = addAmount(vesting, rem)
			}
		case KindLocked:
			locked = addAmount(locked, a.Total)
		}
	}
	bonded, unbonding, rewardPool, burned := "0", "0", "0", "0"
	if s.Staking != nil {
		bonded = s.Staking.TotalBonded
		unbonding = s.Staking.unbondingTotal()
		rewardPool = s.Staking.RewardPool
		burned = s.Staking.Burned
	}
	totalSupply, err := subAmount(s.MaxSupply, burned)
	if err != nil {
		totalSupply = s.MaxSupply
	}
	return map[string]string{
		"denom":             s.Denom,
		"max_supply":        s.MaxSupply,
		"total_supply":      totalSupply,
		"circulating":       circulating,
		"vesting_unclaimed": vesting,
		"locked":            locked,
		"bonded":            bonded,
		"unbonding":         unbonding,
		"reward_pool":       rewardPool,
		"burned":            burned,
		"total_claimed":     s.TotalClaimed,
	}
}

// CanonicalJSON is deterministic because encoding/json sorts map keys.
func (s *State) CanonicalJSON() ([]byte, error) {
	return json.Marshal(s)
}

func (s *State) Hash() ([]byte, error) {
	b, err := s.CanonicalJSON()
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	return sum[:], nil
}

func (s *State) HashHex() string {
	h, err := s.Hash()
	if err != nil {
		return ""
	}
	return hex.EncodeToString(h)
}

func (s *State) Save(path string) error {
	b, err := s.CanonicalJSON()
	if err != nil {
		return err
	}
	return writeNewOrAtomic(path, b)
}

// decodeState strictly decodes a current-schema state document, rejects
// trailing data and unknown fields, normalises optional maps and runs the
// invariant check.
func decodeState(b []byte) (*State, error) {
	return decodeStateWithApprovals(b, approvedGovernanceDecisions())
}

func decodeStateWithApprovals(b []byte, approved map[string]GovernanceApproval) (*State, error) {
	var s State
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, err
	}
	if err := ensureNoTrailing(dec); err != nil {
		return nil, err
	}
	if s.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("state schema_version %d is not supported", s.SchemaVersion)
	}
	if s.Accounts == nil || s.Allocations == nil {
		return nil, fmt.Errorf("state is missing accounts or allocations")
	}
	if s.Governance != nil && s.Governance.Params.Enabled {
		approval, err := lookupGovernanceApproval(approved, s.Governance.Authorization.DecisionID)
		if err != nil {
			return nil, fmt.Errorf("governance is enabled without an approved authorization: %w", err)
		}
		if err := verifyGovernanceApproval(s.Governance.Authorization.DecisionID, approval, s.Governance.Params, s.Governance.TreasuryAddress, s.Governance.Authorization.ApprovalSHA256); err != nil {
			return nil, fmt.Errorf("governance is enabled without an approved authorization: %w", err)
		}
		if s.Governance.Proposals == nil {
			s.Governance.Proposals = map[uint64]*GovernanceProposal{}
		}
		if s.Governance.Votes == nil {
			s.Governance.Votes = map[uint64]map[string]*GovernanceVote{}
		}
		if s.Governance.Escrow == nil {
			s.Governance.Escrow = map[uint64]string{}
		}
		if s.Governance.Executed == nil {
			s.Governance.Executed = map[uint64]bool{}
		}
		for id, votes := range s.Governance.Votes {
			if votes == nil {
				s.Governance.Votes[id] = map[string]*GovernanceVote{}
			}
		}
	}
	if s.Staking != nil {
		if s.Staking.Validators == nil {
			s.Staking.Validators = map[string]*Validator{}
		}
		if s.Staking.Delegations == nil {
			s.Staking.Delegations = map[string]*Delegation{}
		}
		if s.Staking.ActivePower == nil {
			s.Staking.ActivePower = map[string]int64{}
		}
		if s.Staking.Removed == nil {
			s.Staking.Removed = map[string]int64{}
		}
		if s.Staking.Evidence == nil {
			s.Staking.Evidence = map[string]bool{}
		}
	}
	if err := s.checkCommittedInvariantsWithApprovals(approved); err != nil {
		return nil, fmt.Errorf("state invariant check: %w", err)
	}
	return &s, nil
}

func LoadState(path string) (*State, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return decodeState(b)
}
