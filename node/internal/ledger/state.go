package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	SchemaVersion = 1
	Denom         = "asvc"
	Decimals      = 8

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

// ProfileDevnet is the only profile this prototype will initialise. Testnet and
// mainnet genesis remain blocked on founder decisions.
const ProfileDevnet = "devnet"

type GenesisAllocation struct {
	ID              string `json:"id"`
	Address         string `json:"address"`
	Total           string `json:"total"`
	Kind            string `json:"kind"`
	Tranches        uint64 `json:"tranches,omitempty"`
	IntervalSeconds int64  `json:"interval_seconds,omitempty"`
	StartTime       int64  `json:"start_time,omitempty"`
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
}

func ValidateGenesis(g *GenesisState) error {
	if g.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported app_state schema_version %d", g.SchemaVersion)
	}
	if g.Profile != ProfileDevnet {
		return fmt.Errorf("app_state profile %q is not supported: this build can only initialise the local devnet profile; testnet and mainnet genesis require founder approval", g.Profile)
	}
	if !strings.HasPrefix(g.ChainID, "svc-local-") {
		return fmt.Errorf("devnet chain_id %q must start with svc-local-", g.ChainID)
	}
	if g.NetworkID == "" {
		return fmt.Errorf("network_id is required")
	}
	if !strings.HasPrefix(g.NetworkID, "svc-local-") {
		return fmt.Errorf("devnet network_id %q must start with svc-local-", g.NetworkID)
	}
	if g.Denom != Denom || g.Decimals != Decimals {
		return fmt.Errorf("denom must be %s with %d decimals", Denom, Decimals)
	}
	if g.MaxSupply != MaxSupply {
		return fmt.Errorf("max_supply must be %s base units (10,000,000,000 SVC)", MaxSupply)
	}
	if g.GenesisTime <= 0 {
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
	for _, a := range g.Allocations {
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
			if a.IntervalSeconds != MonthSeconds {
				return fmt.Errorf("allocation %s interval_seconds must be %d for the devnet policy", a.ID, MonthSeconds)
			}
			if a.StartTime != g.GenesisTime {
				return fmt.Errorf("allocation %s start_time must equal genesis_time_unix", a.ID)
			}
		}
		if !ValidAddress(a.Address) {
			return fmt.Errorf("allocation %s address %q is not a valid SVC address", a.ID, a.Address)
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

func NewState(g *GenesisState) (*State, error) {
	if err := ValidateGenesis(g); err != nil {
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
	return st, nil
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
	return map[string]string{
		"denom":             s.Denom,
		"max_supply":        s.MaxSupply,
		"total_supply":      s.MaxSupply,
		"circulating":       circulating,
		"vesting_unclaimed": vesting,
		"locked":            locked,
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
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	if d, err := os.Open(filepath.Dir(path)); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

func LoadState(path string) (*State, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s State
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, err
	}
	if s.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("state schema_version %d is not supported", s.SchemaVersion)
	}
	if s.Accounts == nil || s.Allocations == nil {
		return nil, fmt.Errorf("state is missing accounts or allocations")
	}
	return &s, nil
}
