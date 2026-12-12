package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

// Staking is parameter-gated. Every economic and consensus value below must be
// supplied explicitly by the operator in genesis. There are no defaults: a
// partially configured or zero-value parameter set is rejected, and staking is
// disabled unless Params.Enabled is true. This keeps unresolved founder
// decisions (D2-D5) out of the code path until they are approved.
const (
	StatusBonded     = "bonded"
	StatusJailed     = "jailed"
	StatusTombstoned = "tombstoned"
	StatusInactive   = "inactive"

	SlashReasonDoubleSign = "double_sign"
	SlashReasonDowntime   = "downtime"

	EvidenceDuplicateVote = "duplicate_vote"

	SlashDestinationBurn     = "burn"
	SlashDestinationTreasury = "treasury:"
)

// MaxTotalVotingPower is CometBFT v0.38's consensus limit on the sum of
// validator voting power (types.MaxTotalVotingPower = math.MaxInt64 / 8). It is
// a consensus-engine resource limit, not a validator-count ceiling.
const MaxTotalVotingPower int64 = math.MaxInt64 / 8

// maxStakingDurationSeconds bounds operator-supplied durations so that
// blockTime+duration cannot overflow int64. The bound is far beyond any
// realistic unbonding or jail period.
const maxStakingDurationSeconds int64 = math.MaxInt64 / 2

func addSeconds(base, delta int64) int64 {
	if delta <= 0 {
		return base
	}
	if base > math.MaxInt64-delta {
		return math.MaxInt64
	}
	return base + delta
}

type StakingParams struct {
	Enabled bool `json:"enabled"`

	MinSelfBond   string `json:"min_self_bond,omitempty"`
	MinDelegation string `json:"min_delegation,omitempty"`
	MaxValidators int    `json:"max_validators,omitempty"`

	MinCommissionBps uint32 `json:"min_commission_bps,omitempty"`
	MaxCommissionBps uint32 `json:"max_commission_bps,omitempty"`

	EpochBlocks      int64  `json:"epoch_blocks,omitempty"`
	UnbondingSeconds int64  `json:"unbonding_seconds,omitempty"`
	PowerScale       string `json:"power_scale,omitempty"`

	SlashDoubleSignBps   uint32 `json:"slash_double_sign_bps,omitempty"`
	SlashDowntimeBps     uint32 `json:"slash_downtime_bps,omitempty"`
	JailSeconds          int64  `json:"jail_seconds,omitempty"`
	DowntimeWindowBlocks int64  `json:"downtime_window_blocks,omitempty"`
	MaxDowntimeBlocks    int64  `json:"max_downtime_blocks,omitempty"`
	SlashDestination     string `json:"slash_destination,omitempty"`

	// EvidenceMaxAgeSeconds bounds how old double-sign evidence may be when it
	// is processed. It must not exceed UnbondingSeconds, otherwise stake could
	// finish unbonding before admissible evidence arrives.
	EvidenceMaxAgeSeconds int64 `json:"evidence_max_age_seconds,omitempty"`
}

func (p StakingParams) IsZero() bool {
	return !p.Enabled &&
		p.MinSelfBond == "" && p.MinDelegation == "" && p.MaxValidators == 0 &&
		p.MinCommissionBps == 0 && p.MaxCommissionBps == 0 &&
		p.EpochBlocks == 0 && p.UnbondingSeconds == 0 && p.PowerScale == "" &&
		p.SlashDoubleSignBps == 0 && p.SlashDowntimeBps == 0 &&
		p.JailSeconds == 0 && p.DowntimeWindowBlocks == 0 && p.MaxDowntimeBlocks == 0 &&
		p.SlashDestination == "" && p.EvidenceMaxAgeSeconds == 0
}

func ValidateStakingParams(p *StakingParams) error {
	if p == nil {
		return nil
	}
	if !p.Enabled {
		if !p.IsZero() {
			return fmt.Errorf("staking parameters are present but enabled is false; remove them or enable staking explicitly")
		}
		return nil
	}
	if _, err := parseAmount(p.MinSelfBond); err != nil || isZeroAmount(p.MinSelfBond) {
		return fmt.Errorf("staking min_self_bond must be a positive base-unit amount")
	}
	if _, err := parseAmount(p.MinDelegation); err != nil || isZeroAmount(p.MinDelegation) {
		return fmt.Errorf("staking min_delegation must be a positive base-unit amount")
	}
	if p.MaxValidators <= 0 {
		return fmt.Errorf("staking max_validators must be positive")
	}
	if p.MaxCommissionBps > 10000 {
		return fmt.Errorf("staking max_commission_bps must be at most 10000")
	}
	if p.MinCommissionBps > p.MaxCommissionBps {
		return fmt.Errorf("staking min_commission_bps must not exceed max_commission_bps")
	}
	if p.EpochBlocks <= 0 {
		return fmt.Errorf("staking epoch_blocks must be positive")
	}
	if p.UnbondingSeconds <= 0 {
		return fmt.Errorf("staking unbonding_seconds must be positive")
	}
	if p.UnbondingSeconds > maxStakingDurationSeconds {
		return fmt.Errorf("staking unbonding_seconds must not exceed %d seconds", maxStakingDurationSeconds)
	}
	if _, err := parseAmount(p.PowerScale); err != nil || isZeroAmount(p.PowerScale) {
		return fmt.Errorf("staking power_scale must be a positive base-unit amount")
	}
	if p.SlashDoubleSignBps > 10000 || p.SlashDowntimeBps > 10000 {
		return fmt.Errorf("slashing fractions must be at most 10000 bps")
	}
	if p.JailSeconds < 0 {
		return fmt.Errorf("staking jail_seconds must not be negative")
	}
	if p.JailSeconds > maxStakingDurationSeconds {
		return fmt.Errorf("staking jail_seconds must not exceed %d seconds", maxStakingDurationSeconds)
	}
	if p.DowntimeWindowBlocks <= 0 {
		return fmt.Errorf("staking downtime_window_blocks must be positive")
	}
	if p.MaxDowntimeBlocks <= 0 || p.MaxDowntimeBlocks >= p.DowntimeWindowBlocks {
		return fmt.Errorf("staking max_downtime_blocks must be positive and less than downtime_window_blocks")
	}
	if p.SlashDoubleSignBps > 0 || p.SlashDowntimeBps > 0 {
		if err := validateSlashDestination(p.SlashDestination); err != nil {
			return err
		}
	}
	if p.EvidenceMaxAgeSeconds <= 0 {
		return fmt.Errorf("staking evidence_max_age_seconds must be positive when staking is enabled")
	}
	if p.UnbondingSeconds < p.EvidenceMaxAgeSeconds {
		return fmt.Errorf("staking unbonding_seconds (%d) must be at least evidence_max_age_seconds (%d) so pending unbonding remains slashable for the whole evidence window", p.UnbondingSeconds, p.EvidenceMaxAgeSeconds)
	}
	return nil
}

func validateSlashDestination(dest string) error {
	if dest == SlashDestinationBurn {
		return nil
	}
	if strings.HasPrefix(dest, SlashDestinationTreasury) {
		addr := strings.TrimPrefix(dest, SlashDestinationTreasury)
		if !ValidAddress(addr) {
			return fmt.Errorf("slash_destination treasury address %q is not a valid SVC address", addr)
		}
		// Slash proceeds must not land in a module account. A credit to the
		// governance escrow would break its exact-deposit invariant and halt
		// every later block; the burn address is reserved for the "burn" mode.
		if addr == GovernanceEscrowAddress() || addr == GovernanceBurnAddress() {
			return fmt.Errorf("slash_destination treasury address must not be a module account")
		}
		return nil
	}
	return fmt.Errorf("slash_destination must be %q or %q<address>", SlashDestinationBurn, SlashDestinationTreasury)
}

type Validator struct {
	ConsensusPubKey  string `json:"consensus_pubkey"`
	ConsensusAddress string `json:"consensus_address"`
	Operator         string `json:"operator"`
	Moniker          string `json:"moniker"`
	CommissionBps    uint32 `json:"commission_bps"`

	SelfBond  string `json:"self_bond"`
	Delegated string `json:"delegated"`

	Status           string `json:"status"`
	JailUntil        int64  `json:"jail_until,omitempty"`
	MissedBlocks     int64  `json:"missed_blocks,omitempty"`
	WindowStart      int64  `json:"window_start,omitempty"`
	LastCommitHeight int64  `json:"last_commit_height,omitempty"`
	SlashCount       uint64 `json:"slash_count,omitempty"`
}

func (v *Validator) Bonded() string { return addAmount(v.SelfBond, v.Delegated) }

func (v *Validator) Active(minSelfBond string) bool {
	return v.Status == StatusBonded && cmpAmount(v.SelfBond, minSelfBond) >= 0 && !isZeroAmount(v.Bonded())
}

type Delegation struct {
	Delegator string `json:"delegator"`
	Validator string `json:"validator"`
	Amount    string `json:"amount"`
}

type UnbondingEntry struct {
	ID             uint64 `json:"id"`
	Delegator      string `json:"delegator"`
	Validator      string `json:"validator"`
	Amount         string `json:"amount"`
	CompletionTime int64  `json:"completion_time"`
	// CreationHeight records the block at which the stake left the bonded set.
	// Slashing for an infraction at height H applies only to entries created at
	// or after H, because those were still bonded at H.
	CreationHeight int64 `json:"creation_height"`
}

type StakingState struct {
	Params StakingParams `json:"params"`

	Validators  map[string]*Validator  `json:"validators"`
	Delegations map[string]*Delegation `json:"delegations"`
	Unbonding   []*UnbondingEntry      `json:"unbonding,omitempty"`

	NextUnbondingID uint64 `json:"next_unbonding_id"`
	RewardPool      string `json:"reward_pool"`
	TotalBonded     string `json:"total_bonded"`
	TotalSlashed    string `json:"total_slashed"`
	Burned          string `json:"burned"`

	ActiveSet     []string         `json:"active_set"`
	ActivePower   map[string]int64 `json:"active_power"`
	Removed       map[string]int64 `json:"removed,omitempty"`
	LastEpoch     int64            `json:"last_epoch_height"`
	PendingUpdate bool             `json:"pending_update,omitempty"`
	Evidence      map[string]bool  `json:"evidence,omitempty"`
}

type StakingGenesis struct {
	Params     StakingParams      `json:"params"`
	Validators []GenesisValidator `json:"validators"`
}

type GenesisValidator struct {
	Operator        string              `json:"operator"`
	ConsensusPubKey string              `json:"consensus_pubkey"`
	Moniker         string              `json:"moniker"`
	CommissionBps   uint32              `json:"commission_bps"`
	SelfBond        string              `json:"self_bond"`
	Delegations     []GenesisDelegation `json:"delegations,omitempty"`
}

type GenesisDelegation struct {
	Delegator string `json:"delegator"`
	Amount    string `json:"amount"`
}

type StakingValidatorUpdate struct {
	ConsensusPubKey string
	Power           int64
}

type Evidence struct {
	Type             string
	Height           int64
	Time             int64
	ConsensusAddress string
}

func ConsensusAddress(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return strings.ToUpper(hex.EncodeToString(h[:20]))
}

func ConsensusAddressFromB64(s string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return "", fmt.Errorf("consensus pubkey is not a base64 ed25519 public key")
	}
	return ConsensusAddress(ed25519.PublicKey(raw)), nil
}

func delegationKey(delegator, validator string) string { return delegator + "|" + validator }

func mulBps(amount string, bps uint32) string {
	if bps == 0 || isZeroAmount(amount) {
		return "0"
	}
	v := mustAmount(amount)
	v.Mul(v, new(big.Int).SetUint64(uint64(bps)))
	v.Quo(v, big.NewInt(10000))
	return formatAmount(v)
}

func (s *StakingState) Enabled() bool { return s != nil && s.Params.Enabled }

func (s *StakingState) validatorPower(v *Validator) int64 {
	if v == nil || isZeroAmount(v.Bonded()) {
		return 0
	}
	scale := mustAmount(s.Params.PowerScale)
	q := new(big.Int).Quo(mustAmount(v.Bonded()), scale)
	if q.Sign() == 0 {
		return 1
	}
	if !q.IsInt64() || q.Int64() > math.MaxInt64 {
		return math.MaxInt64
	}
	return q.Int64()
}

func (s *StakingState) selectActiveSet() ([]string, map[string]int64) {
	type candidate struct {
		id     string
		bonded *big.Int
		power  int64
	}
	var candidates []candidate
	for id, v := range s.Validators {
		if !v.Active(s.Params.MinSelfBond) {
			continue
		}
		power := s.validatorPower(v)
		if power <= 0 {
			continue
		}
		candidates = append(candidates, candidate{id: id, bonded: mustAmount(v.Bonded()), power: power})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if c := candidates[i].bonded.Cmp(candidates[j].bonded); c != 0 {
			return c > 0
		}
		return candidates[i].id < candidates[j].id
	})
	if len(candidates) > s.Params.MaxValidators {
		candidates = candidates[:s.Params.MaxValidators]
	}
	ids := make([]string, 0, len(candidates))
	powers := make(map[string]int64, len(candidates))
	for _, c := range candidates {
		ids = append(ids, c.id)
		powers[c.id] = c.power
	}
	return ids, powers
}

func (s *StakingState) EndBlock(height int64) []StakingValidatorUpdate {
	if !s.Enabled() || height <= 1 {
		return nil
	}
	if height%s.Params.EpochBlocks != 0 && !s.PendingUpdate {
		return nil
	}
	if s.Removed == nil {
		s.Removed = map[string]int64{}
	}
	desired, powers := s.selectActiveSet()
	updates := make([]StakingValidatorUpdate, 0)
	for id := range s.Removed {
		if _, active := powers[id]; active {
			continue
		}
		if v := s.Validators[id]; v != nil {
			updates = append(updates, StakingValidatorUpdate{ConsensusPubKey: v.ConsensusPubKey, Power: 0})
		}
	}
	for id := range s.ActivePower {
		if _, ok := powers[id]; !ok {
			if v := s.Validators[id]; v != nil {
				updates = append(updates, StakingValidatorUpdate{ConsensusPubKey: v.ConsensusPubKey, Power: 0})
			}
		}
	}
	for _, id := range desired {
		if s.ActivePower[id] != powers[id] {
			v := s.Validators[id]
			updates = append(updates, StakingValidatorUpdate{ConsensusPubKey: v.ConsensusPubKey, Power: powers[id]})
		}
	}
	sort.Slice(updates, func(i, j int) bool { return updates[i].ConsensusPubKey < updates[j].ConsensusPubKey })
	s.ActiveSet = desired
	s.ActivePower = powers
	s.Removed = map[string]int64{}
	s.LastEpoch = height
	s.PendingUpdate = false
	return updates
}

func (s *StakingState) Validator(id string) *Validator { return s.Validators[id] }

func (s *StakingState) delegationTotal(validatorID string) string {
	total := "0"
	keys := make([]string, 0, len(s.Delegations))
	for k := range s.Delegations {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		d := s.Delegations[k]
		if d.Validator == validatorID {
			total = addAmount(total, d.Amount)
		}
	}
	return total
}

func (s *StakingState) unbondingTotal() string {
	total := "0"
	for _, u := range s.Unbonding {
		total = addAmount(total, u.Amount)
	}
	return total
}

func (s *StakingState) addBonded(amount string) { s.TotalBonded = addAmount(s.TotalBonded, amount) }
func (s *StakingState) subBonded(amount string) error {
	next, err := subAmount(s.TotalBonded, amount)
	if err != nil {
		return err
	}
	s.TotalBonded = next
	return nil
}

// applySlash reduces the validator's bonded stake and every unbonding entry
// that was still bonded at infractionHeight. The stake removed from the bonded
// set and the stake removed from pending unbonding are accounted separately:
// only the bonded part reduces total_bonded. Without the unbonding part a
// validator could equivocate and then undelegate before evidence is processed,
// keeping the slashed stake.
func (s *StakingState) applySlash(v *Validator, bps uint32, infractionHeight int64, accounts map[string]*Account) string {
	if v == nil || bps == 0 {
		return "0"
	}
	oldBonded := v.Bonded()
	v.SelfBond = subAmountUnsafe(v.SelfBond, mulBps(v.SelfBond, bps))

	keys := make([]string, 0)
	for k, d := range s.Delegations {
		if d.Validator == v.ConsensusAddress {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		d := s.Delegations[k]
		d.Amount = subAmountUnsafe(d.Amount, mulBps(d.Amount, bps))
		if isZeroAmount(d.Amount) {
			delete(s.Delegations, k)
		}
	}
	v.Delegated = s.delegationTotal(v.ConsensusAddress)

	newBonded := v.Bonded()
	bondedSlashed, err := subAmount(oldBonded, newBonded)
	if err != nil {
		bondedSlashed = "0"
	}

	unbondingSlashed := "0"
	if len(s.Unbonding) > 0 {
		remaining := make([]*UnbondingEntry, 0, len(s.Unbonding))
		for _, u := range s.Unbonding {
			if u.Validator == v.ConsensusAddress && u.CreationHeight >= infractionHeight {
				cut := mulBps(u.Amount, bps)
				if !isZeroAmount(cut) {
					u.Amount = subAmountUnsafe(u.Amount, cut)
					unbondingSlashed = addAmount(unbondingSlashed, cut)
				}
				if isZeroAmount(u.Amount) {
					continue
				}
			}
			remaining = append(remaining, u)
		}
		s.Unbonding = remaining
	}

	slashed := addAmount(bondedSlashed, unbondingSlashed)
	if isZeroAmount(slashed) {
		return "0"
	}
	s.TotalSlashed = addAmount(s.TotalSlashed, slashed)
	if !isZeroAmount(bondedSlashed) {
		// TotalBonded already equals the sum of validator bonds, so a failure
		// here means the state was inconsistent; the clamped helper keeps the
		// invariant check, not this path, responsible for reporting it.
		_ = s.subBonded(bondedSlashed)
	}
	switch {
	case s.Params.SlashDestination == SlashDestinationBurn:
		s.Burned = addAmount(s.Burned, slashed)
	case strings.HasPrefix(s.Params.SlashDestination, SlashDestinationTreasury):
		addr := strings.TrimPrefix(s.Params.SlashDestination, SlashDestinationTreasury)
		acc := accounts[addr]
		if acc == nil {
			acc = &Account{Liquid: "0"}
			accounts[addr] = acc
		}
		acc.Liquid = addAmount(acc.Liquid, slashed)
	}
	v.SlashCount++
	if v.Status == StatusBonded && cmpAmount(v.SelfBond, s.Params.MinSelfBond) < 0 {
		v.Status = StatusInactive
	}
	return slashed
}

// subAmountUnsafe subtracts b where b is already known to be <= a. It keeps the
// staking module free of error plumbing for rounding-bounded values.
func subAmountUnsafe(a, b string) string {
	r := new(big.Int).Sub(mustAmount(a), mustAmount(b))
	if r.Sign() < 0 {
		return "0"
	}
	return formatAmount(r)
}

func (s *StakingState) removeActive(id string) {
	if s.Removed == nil {
		s.Removed = map[string]int64{}
	}
	if p, ok := s.ActivePower[id]; ok {
		s.Removed[id] = p
	}
	delete(s.ActivePower, id)
	out := s.ActiveSet[:0]
	for _, existing := range s.ActiveSet {
		if existing != id {
			out = append(out, existing)
		}
	}
	s.ActiveSet = out
}

func (s *StakingState) SlashDoubleSign(id string, infractionHeight int64, accounts map[string]*Account) string {
	v := s.Validators[id]
	if v == nil || v.Status == StatusTombstoned {
		return "0"
	}
	slashed := s.applySlash(v, s.Params.SlashDoubleSignBps, infractionHeight, accounts)
	v.Status = StatusTombstoned
	v.JailUntil = math.MaxInt64
	v.MissedBlocks = 0
	s.removeActive(id)
	s.PendingUpdate = true
	return slashed
}

func (s *StakingState) SlashDowntime(id string, infractionHeight int64, blockTime int64, accounts map[string]*Account) string {
	v := s.Validators[id]
	if v == nil || v.Status != StatusBonded {
		return "0"
	}
	slashed := s.applySlash(v, s.Params.SlashDowntimeBps, infractionHeight, accounts)
	v.Status = StatusJailed
	v.JailUntil = addSeconds(blockTime, s.Params.JailSeconds)
	v.MissedBlocks = 0
	s.removeActive(id)
	s.PendingUpdate = true
	return slashed
}

// ProcessDowntime counts missed blocks from the previous commit. The
// participation map contains an entry only for validators that were in that
// commit's validator set; a validator absent from the map (for example one
// added at the previous epoch) had no opportunity to sign and is not counted.
func (s *StakingState) ProcessDowntime(height int64, participation map[string]bool, blockTime int64, accounts map[string]*Account) []Event {
	if !s.Enabled() || height <= 1 {
		return nil
	}
	ids := make([]string, 0, len(s.ActivePower))
	for id := range s.ActivePower {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var events []Event
	for _, id := range ids {
		v := s.Validators[id]
		if v == nil || v.Status != StatusBonded {
			continue
		}
		signed, present := participation[id]
		if !present {
			continue
		}
		if v.WindowStart == 0 {
			v.WindowStart = height
		}
		if height-v.WindowStart >= s.Params.DowntimeWindowBlocks {
			v.WindowStart = height
			v.MissedBlocks = 0
		}
		if signed {
			continue
		}
		v.MissedBlocks++
		if v.MissedBlocks > s.Params.MaxDowntimeBlocks {
			slashed := s.SlashDowntime(id, height, blockTime, accounts)
			events = append(events, Event{Type: "slash", Attributes: [][2]string{
				{"validator", id}, {"reason", SlashReasonDowntime}, {"amount", slashed},
			}})
		}
	}
	return events
}

// ProcessMisbehavior applies double-sign evidence. Evidence is rejected unless
// it names a registered validator, is not from the future, and is no older than
// the configured evidence window. A rejected item is not recorded as processed,
// so a valid item with the same key can still be applied later. Evidence is
// recorded only after every check passes.
func (s *StakingState) ProcessMisbehavior(evidence []Evidence, currentHeight int64, blockTime int64, accounts map[string]*Account) []Event {
	if !s.Enabled() {
		return nil
	}
	sort.Slice(evidence, func(i, j int) bool {
		if evidence[i].Height != evidence[j].Height {
			return evidence[i].Height < evidence[j].Height
		}
		if evidence[i].ConsensusAddress != evidence[j].ConsensusAddress {
			return evidence[i].ConsensusAddress < evidence[j].ConsensusAddress
		}
		return evidence[i].Type < evidence[j].Type
	})
	if s.Evidence == nil {
		s.Evidence = map[string]bool{}
	}
	var events []Event
	for _, e := range evidence {
		if e.Type != EvidenceDuplicateVote {
			events = append(events, Event{Type: "evidence_ignored", Attributes: [][2]string{
				{"type", e.Type}, {"reason", "unsupported_evidence_type"},
			}})
			continue
		}
		key := fmt.Sprintf("%s|%d|%s", e.Type, e.Height, e.ConsensusAddress)
		if s.Evidence[key] {
			continue
		}
		reason := ""
		switch {
		case e.Height <= 0 || e.Height > currentHeight:
			reason = "evidence_height_out_of_range"
		case e.Time <= 0:
			reason = "evidence_time_missing"
		case e.Time > blockTime:
			reason = "evidence_time_in_future"
		case blockTime-e.Time > s.Params.EvidenceMaxAgeSeconds:
			reason = "evidence_expired"
		case s.Validators[e.ConsensusAddress] == nil:
			reason = "unknown_validator"
		}
		if reason != "" {
			events = append(events, Event{Type: "evidence_rejected", Attributes: [][2]string{
				{"validator", e.ConsensusAddress}, {"height", fmt.Sprintf("%d", e.Height)}, {"reason", reason},
			}})
			continue
		}
		s.Evidence[key] = true
		if s.Validators[e.ConsensusAddress].Status == StatusTombstoned {
			continue
		}
		slashed := s.SlashDoubleSign(e.ConsensusAddress, e.Height, accounts)
		events = append(events, Event{Type: "slash", Attributes: [][2]string{
			{"validator", e.ConsensusAddress}, {"reason", SlashReasonDoubleSign}, {"amount", slashed}, {"height", fmt.Sprintf("%d", e.Height)},
		}})
	}
	return events
}

func (s *StakingState) DistributeRewards(accounts map[string]*Account) []Event {
	if !s.Enabled() || isZeroAmount(s.RewardPool) {
		return nil
	}
	activeTotal := "0"
	for _, id := range s.ActiveSet {
		if v := s.Validators[id]; v != nil {
			activeTotal = addAmount(activeTotal, v.Bonded())
		}
	}
	if isZeroAmount(activeTotal) {
		return nil
	}
	var events []Event
	distributed := "0"
	for _, id := range s.ActiveSet {
		v := s.Validators[id]
		if v == nil {
			continue
		}
		share := new(big.Int).Mul(mustAmount(s.RewardPool), mustAmount(v.Bonded()))
		share.Quo(share, mustAmount(activeTotal))
		if share.Sign() == 0 {
			continue
		}
		total := formatAmount(share)
		commission := mulBps(total, v.CommissionBps)
		remainder := subAmountUnsafe(total, commission)

		operatorCredit := commission
		selfReward := new(big.Int).Mul(mustAmount(remainder), mustAmount(v.SelfBond))
		selfReward.Quo(selfReward, mustAmount(v.Bonded()))
		operatorCredit = addAmount(operatorCredit, formatAmount(selfReward))
		paid := addAmount(commission, formatAmount(selfReward))

		keys := make([]string, 0)
		for k, d := range s.Delegations {
			if d.Validator == id {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			d := s.Delegations[k]
			reward := new(big.Int).Mul(mustAmount(remainder), mustAmount(d.Amount))
			reward.Quo(reward, mustAmount(v.Bonded()))
			if reward.Sign() == 0 {
				continue
			}
			amt := formatAmount(reward)
			acc := accounts[d.Delegator]
			if acc == nil {
				acc = &Account{Liquid: "0"}
				accounts[d.Delegator] = acc
			}
			acc.Liquid = addAmount(acc.Liquid, amt)
			paid = addAmount(paid, amt)
		}
		if !isZeroAmount(operatorCredit) {
			acc := accounts[v.Operator]
			if acc == nil {
				acc = &Account{Liquid: "0"}
				accounts[v.Operator] = acc
			}
			acc.Liquid = addAmount(acc.Liquid, operatorCredit)
		}
		distributed = addAmount(distributed, paid)
		events = append(events, Event{Type: "reward", Attributes: [][2]string{
			{"validator", id}, {"amount", paid}, {"commission", commission},
		}})
	}
	if cmpAmount(distributed, s.RewardPool) > 0 {
		distributed = s.RewardPool
	}
	s.RewardPool, _ = subAmount(s.RewardPool, distributed)
	return events
}

func (s *StakingState) validateAmounts() error {
	check := func(name, value string) error {
		if _, err := parseAmount(value); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	for _, f := range []struct{ name, value string }{
		{"reward_pool", s.RewardPool},
		{"total_bonded", s.TotalBonded},
		{"total_slashed", s.TotalSlashed},
		{"burned", s.Burned},
	} {
		if err := check(f.name, f.value); err != nil {
			return err
		}
	}
	for id, v := range s.Validators {
		if v == nil {
			return fmt.Errorf("validator %s is nil", id)
		}
		if err := check("validator "+id+" self_bond", v.SelfBond); err != nil {
			return err
		}
		if err := check("validator "+id+" delegated", v.Delegated); err != nil {
			return err
		}
	}
	for k, d := range s.Delegations {
		if d == nil {
			return fmt.Errorf("delegation %q is nil", k)
		}
		if err := check("delegation "+k+" amount", d.Amount); err != nil {
			return err
		}
	}
	for _, u := range s.Unbonding {
		if u == nil {
			return fmt.Errorf("unbonding entry is nil")
		}
		if err := check(fmt.Sprintf("unbonding %d amount", u.ID), u.Amount); err != nil {
			return err
		}
	}
	return nil
}

func (s *StakingState) CheckInvariants() error {
	if err := s.validateAmounts(); err != nil {
		return err
	}
	if err := ValidateStakingParams(&s.Params); err != nil {
		return err
	}
	if !s.Enabled() {
		return nil
	}
	total := "0"
	for id, v := range s.Validators {
		if v.ConsensusAddress != id {
			return fmt.Errorf("validator map key %s does not match consensus address %s", id, v.ConsensusAddress)
		}
		cons, err := ConsensusAddressFromB64(v.ConsensusPubKey)
		if err != nil || cons != id {
			return fmt.Errorf("validator %s has an invalid consensus public key", id)
		}
		if _, err := parseAmount(v.SelfBond); err != nil {
			return fmt.Errorf("validator %s self bond: %w", id, err)
		}
		if _, err := parseAmount(v.Delegated); err != nil {
			return fmt.Errorf("validator %s delegated: %w", id, err)
		}
		if v.Delegated != s.delegationTotal(id) {
			return fmt.Errorf("validator %s delegated total %s does not match delegations %s", id, v.Delegated, s.delegationTotal(id))
		}
		switch v.Status {
		case StatusBonded, StatusJailed, StatusTombstoned, StatusInactive:
		default:
			return fmt.Errorf("validator %s has unknown status %q", id, v.Status)
		}
		if v.Status == StatusTombstoned && s.ActivePower[id] != 0 {
			return fmt.Errorf("tombstoned validator %s is still in the active set", id)
		}
		if v.Status == StatusBonded && cmpAmount(v.SelfBond, s.Params.MinSelfBond) < 0 {
			return fmt.Errorf("bonded validator %s is below min self bond", id)
		}
		if v.MissedBlocks < 0 || v.WindowStart < 0 {
			return fmt.Errorf("validator %s has invalid downtime counters", id)
		}
		if v.Status == StatusBonded && v.MissedBlocks > s.Params.MaxDowntimeBlocks {
			return fmt.Errorf("bonded validator %s exceeds the downtime threshold", id)
		}
		total = addAmount(total, v.Bonded())
	}
	if total != s.TotalBonded {
		return fmt.Errorf("total_bonded %s does not match validator sum %s", s.TotalBonded, total)
	}
	for k, d := range s.Delegations {
		parts := strings.SplitN(k, "|", 2)
		if len(parts) != 2 || d.Delegator != parts[0] || d.Validator != parts[1] {
			return fmt.Errorf("delegation key %q does not match its record", k)
		}
		if _, err := parseAmount(d.Amount); err != nil || isZeroAmount(d.Amount) {
			return fmt.Errorf("delegation %q has an invalid amount", k)
		}
		if _, ok := s.Validators[d.Validator]; !ok {
			return fmt.Errorf("delegation %q points at an unknown validator", k)
		}
	}
	seenIDs := map[uint64]bool{}
	for _, u := range s.Unbonding {
		if seenIDs[u.ID] {
			return fmt.Errorf("duplicate unbonding id %d", u.ID)
		}
		seenIDs[u.ID] = true
		if _, err := parseAmount(u.Amount); err != nil || isZeroAmount(u.Amount) {
			return fmt.Errorf("unbonding %d has an invalid amount", u.ID)
		}
		if u.CompletionTime <= 0 {
			return fmt.Errorf("unbonding %d has no completion time", u.ID)
		}
		if u.CreationHeight <= 0 {
			return fmt.Errorf("unbonding %d has no creation height", u.ID)
		}
		if s.Validators[u.Validator] == nil {
			return fmt.Errorf("unbonding %d points at an unknown validator %s", u.ID, u.Validator)
		}
		if !ValidAddress(u.Delegator) {
			return fmt.Errorf("unbonding %d has an invalid delegator", u.ID)
		}
	}
	if s.NextUnbondingID == 0 && len(s.Unbonding) > 0 {
		return fmt.Errorf("next_unbonding_id is zero but unbonding entries exist")
	}
	for _, u := range s.Unbonding {
		if u.ID >= s.NextUnbondingID {
			return fmt.Errorf("unbonding id %d is not below next_unbonding_id %d", u.ID, s.NextUnbondingID)
		}
	}
	if len(s.ActiveSet) != len(s.ActivePower) {
		return fmt.Errorf("active set has %d entries but active power has %d", len(s.ActiveSet), len(s.ActivePower))
	}
	if len(s.ActiveSet) > s.Params.MaxValidators {
		return fmt.Errorf("active set has %d entries, more than max_validators %d", len(s.ActiveSet), s.Params.MaxValidators)
	}
	seenActive := map[string]bool{}
	for _, id := range s.ActiveSet {
		if seenActive[id] {
			return fmt.Errorf("duplicate active validator %s", id)
		}
		seenActive[id] = true
		v := s.Validators[id]
		if v == nil {
			return fmt.Errorf("active validator %s is not registered", id)
		}
		if !v.Active(s.Params.MinSelfBond) {
			return fmt.Errorf("active validator %s is not in the bonded state", id)
		}
		if s.ActivePower[id] <= 0 {
			return fmt.Errorf("active validator %s has non-positive power", id)
		}
	}
	for id := range s.ActivePower {
		if !seenActive[id] {
			return fmt.Errorf("active power contains %s which is not in the active set", id)
		}
	}
	var totalPower int64
	for _, power := range s.ActivePower {
		if power > MaxTotalVotingPower-totalPower {
			return fmt.Errorf("total active voting power exceeds the consensus limit %d", MaxTotalVotingPower)
		}
		totalPower += power
	}
	for id := range s.Removed {
		if s.Validators[id] == nil {
			return fmt.Errorf("removed map contains unknown validator %s", id)
		}
	}
	for id, v := range s.Validators {
		if v.Status == StatusJailed && v.JailUntil <= 0 {
			return fmt.Errorf("jailed validator %s has no jail expiry", id)
		}
		if v.Status == StatusTombstoned && v.JailUntil != math.MaxInt64 {
			return fmt.Errorf("tombstoned validator %s does not have a permanent jail", id)
		}
	}
	return nil
}

// CheckCommittedInvariants adds the checks that are only guaranteed at a block
// boundary, after EndBlock has recomputed voting power from stake. A delegation
// can increase stake without an immediate power update, so a mid-block state may
// legitimately carry power below the stake-derived value; power above it would
// mean the validator set overstates stake and must be rejected.
func (s *StakingState) CheckCommittedInvariants() error {
	if err := s.CheckInvariants(); err != nil {
		return err
	}
	if !s.Enabled() {
		return nil
	}
	for id, power := range s.ActivePower {
		v := s.Validators[id]
		if v == nil {
			return fmt.Errorf("active power contains unknown validator %s", id)
		}
		if maxPower := s.validatorPower(v); power > maxPower {
			return fmt.Errorf("active power %d for %s exceeds the stake-derived power %d", power, id, maxPower)
		}
	}
	return nil
}

func (s *StakingState) ValidatorView(id string) (map[string]any, bool) {
	v := s.Validators[id]
	if v == nil {
		return nil, false
	}
	return map[string]any{
		"consensus_address": v.ConsensusAddress,
		"consensus_pubkey":  v.ConsensusPubKey,
		"operator":          v.Operator,
		"moniker":           v.Moniker,
		"commission_bps":    v.CommissionBps,
		"self_bond":         v.SelfBond,
		"delegated":         v.Delegated,
		"bonded":            v.Bonded(),
		"status":            v.Status,
		"jail_until":        v.JailUntil,
		"missed_blocks":     v.MissedBlocks,
		"window_start":      v.WindowStart,
		"slash_count":       v.SlashCount,
		"power":             s.ActivePower[id],
		"active":            s.ActivePower[id] > 0,
	}, true
}

func (s *State) StakingEnabled() bool { return s.Staking != nil && s.Staking.Params.Enabled }

func (s *State) MatureUnbonding(blockTime int64) []Event {
	if !s.StakingEnabled() {
		return nil
	}
	st := s.Staking
	remaining := make([]*UnbondingEntry, 0, len(st.Unbonding))
	var events []Event
	for _, u := range st.Unbonding {
		if u.CompletionTime > blockTime {
			remaining = append(remaining, u)
			continue
		}
		acc := s.ensureAccount(u.Delegator)
		acc.Liquid = addAmount(acc.Liquid, u.Amount)
		events = append(events, Event{Type: "unbond_complete", Attributes: [][2]string{
			{"delegator", u.Delegator}, {"validator", u.Validator}, {"amount", u.Amount},
		}})
	}
	st.Unbonding = remaining
	return events
}

func (s *State) EndBlockStaking(height int64, blockTime int64) ([]StakingValidatorUpdate, []Event) {
	if !s.StakingEnabled() {
		return nil, nil
	}
	var events []Event
	events = append(events, s.MatureUnbonding(blockTime)...)
	if height%s.Staking.Params.EpochBlocks == 0 {
		events = append(events, s.Staking.DistributeRewards(s.Accounts)...)
	}
	updates := s.Staking.EndBlock(height)
	return updates, events
}

func (s *State) ProcessDowntime(height int64, signed map[string]bool, blockTime int64) []Event {
	if !s.StakingEnabled() {
		return nil
	}
	return s.Staking.ProcessDowntime(height, signed, blockTime, s.Accounts)
}

func (s *State) ProcessMisbehavior(evidence []Evidence, height int64, blockTime int64) []Event {
	if !s.StakingEnabled() {
		return nil
	}
	return s.Staking.ProcessMisbehavior(evidence, height, blockTime, s.Accounts)
}

func (s *State) validateAmountFields() error {
	check := func(name, value string) error {
		if _, err := parseAmount(value); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	for _, f := range []struct{ name, value string }{
		{"max_supply", s.MaxSupply},
		{"total_claimed", s.TotalClaimed},
	} {
		if err := check(f.name, f.value); err != nil {
			return err
		}
	}
	for addr, acc := range s.Accounts {
		if acc == nil {
			return fmt.Errorf("account %s is nil", addr)
		}
		if err := check("account "+addr+" liquid", acc.Liquid); err != nil {
			return err
		}
	}
	for id, a := range s.Allocations {
		if a == nil {
			return fmt.Errorf("allocation %s is nil", id)
		}
		if err := check("allocation "+id+" total", a.Total); err != nil {
			return err
		}
		if err := check("allocation "+id+" claimed", a.Claimed); err != nil {
			return err
		}
	}
	return nil
}

func (s *State) CheckInvariants() error {
	return s.checkInvariantsWithApprovals(approvedGovernanceDecisions())
}

func (s *State) checkInvariantsWithApprovals(approved map[string]GovernanceApproval) error {
	if s.SchemaVersion != SchemaVersion {
		return fmt.Errorf("state schema_version %d is not supported", s.SchemaVersion)
	}
	if s.Profile != ProfileDevnet {
		return fmt.Errorf("state profile %q is not the devnet profile", s.Profile)
	}
	if !strings.HasPrefix(s.ChainID, "svc-local-") {
		return fmt.Errorf("state chain_id %q is not a local devnet chain", s.ChainID)
	}
	if !strings.HasPrefix(s.NetworkID, "svc-local-") {
		return fmt.Errorf("state network_id %q is not a local devnet network", s.NetworkID)
	}
	if s.Denom != Denom || s.Decimals != Decimals {
		return fmt.Errorf("state denom/decimals are not %s/%d", Denom, Decimals)
	}
	if s.MaxSupply != MaxSupply {
		return fmt.Errorf("state max_supply is not %s", MaxSupply)
	}
	if err := s.validateAmountFields(); err != nil {
		return err
	}
	if err := s.validateApprovedAllocations(); err != nil {
		return err
	}
	if s.Staking != nil {
		if err := s.Staking.CheckInvariants(); err != nil {
			return err
		}
	}
	if s.Governance != nil {
		if err := s.Governance.CheckInvariantsWithApprovals(s, approved); err != nil {
			return err
		}
	}
	liquid := "0"
	for _, acc := range s.Accounts {
		liquid = addAmount(liquid, acc.Liquid)
	}
	vesting := "0"
	locked := "0"
	for _, a := range s.Allocations {
		switch a.Kind {
		case KindVesting:
			rem, err := subAmount(a.Total, a.Claimed)
			if err != nil {
				return fmt.Errorf("allocation %s claimed more than its total", a.ID)
			}
			vesting = addAmount(vesting, rem)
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
	accounted := "0"
	for _, v := range []string{liquid, vesting, locked, bonded, unbonding, rewardPool, burned} {
		accounted = addAmount(accounted, v)
	}
	if accounted != MaxSupply {
		return fmt.Errorf("supply conservation failed: accounted %s, max supply %s", accounted, MaxSupply)
	}
	return nil
}

// CheckCommittedInvariants is the fail-closed check for a state that is about
// to be persisted or was just loaded. It adds the block-boundary voting-power
// bound to the structural and supply checks.
func (s *State) CheckCommittedInvariants() error {
	return s.checkCommittedInvariantsWithApprovals(approvedGovernanceDecisions())
}

func (s *State) checkCommittedInvariantsWithApprovals(approved map[string]GovernanceApproval) error {
	if err := s.checkInvariantsWithApprovals(approved); err != nil {
		return err
	}
	if s.Staking != nil {
		return s.Staking.CheckCommittedInvariants()
	}
	return nil
}

func (s *State) StakingView() map[string]any {
	if s.Staking == nil {
		return map[string]any{"enabled": false}
	}
	st := s.Staking
	validators := make([]map[string]any, 0, len(st.Validators))
	ids := make([]string, 0, len(st.Validators))
	for id := range st.Validators {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		v, _ := st.ValidatorView(id)
		validators = append(validators, v)
	}
	return map[string]any{
		"enabled":        st.Params.Enabled,
		"params":         st.Params,
		"validators":     validators,
		"active_set":     st.ActiveSet,
		"active_power":   st.ActivePower,
		"total_bonded":   st.TotalBonded,
		"total_slashed":  st.TotalSlashed,
		"burned":         st.Burned,
		"reward_pool":    st.RewardPool,
		"unbonding":      st.Unbonding,
		"next_unbonding": st.NextUnbondingID,
		"last_epoch":     st.LastEpoch,
	}
}

func PowerForBonded(params StakingParams, bonded string) (int64, error) {
	if _, err := parseAmount(bonded); err != nil {
		return 0, err
	}
	if isZeroAmount(bonded) {
		return 0, nil
	}
	scale, err := parseAmount(params.PowerScale)
	if err != nil || scale.Sign() == 0 {
		return 0, fmt.Errorf("invalid power_scale")
	}
	q := new(big.Int).Quo(mustAmount(bonded), scale)
	if q.Sign() == 0 {
		return 1, nil
	}
	if !q.IsInt64() {
		return math.MaxInt64, nil
	}
	return q.Int64(), nil
}

func GenesisValidatorBonded(v *GenesisValidator) string {
	total := v.SelfBond
	for _, d := range v.Delegations {
		total = addAmount(total, d.Amount)
	}
	return total
}

// GenesisConsensusPowers returns the consensus address to voting power map
// implied by the staking genesis. It returns nil when staking is disabled.
func GenesisConsensusPowers(gs *GenesisState) (map[string]int64, error) {
	if gs == nil || gs.Staking == nil || !gs.Staking.Params.Enabled {
		return nil, nil
	}
	powers := make(map[string]int64, len(gs.Staking.Validators))
	for i := range gs.Staking.Validators {
		sv := &gs.Staking.Validators[i]
		addr, err := ConsensusAddressFromB64(sv.ConsensusPubKey)
		if err != nil {
			return nil, err
		}
		power, err := PowerForBonded(gs.Staking.Params, GenesisValidatorBonded(sv))
		if err != nil {
			return nil, err
		}
		if _, exists := powers[addr]; exists {
			return nil, fmt.Errorf("staking genesis has duplicate consensus address %s", addr)
		}
		powers[addr] = power
	}
	return powers, nil
}
