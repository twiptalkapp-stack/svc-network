package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/node/internal/governance"
)

const (
	GovStatusVoting   = "voting"
	GovStatusPassed   = "passed"
	GovStatusRejected = "rejected"
	GovStatusVetoed   = "vetoed"
	GovStatusExecuted = "executed"

	govTextPayloadKind = "text"
)

// GovernanceAuthorization binds an enabled governance configuration to a
// founder decision and the exact parameter set that decision approved. The
// production build carries no approved decision IDs, so enabled governance is
// rejected until a future change records an approved authorization.
type GovernanceAuthorization struct {
	DecisionID   string `json:"decision_id"`
	ParamsSHA256 string `json:"params_sha256"`
}

type GovernanceProposal struct {
	ID                uint64            `json:"id"`
	Kind              string            `json:"kind"`
	Title             string            `json:"title"`
	Summary           string            `json:"summary"`
	PayloadKind       string            `json:"payload_kind"`
	PayloadHash       string            `json:"payload_hash"`
	Proposer          string            `json:"proposer"`
	Deposit           string            `json:"deposit"`
	SubmitHeight      uint64            `json:"submit_height"`
	VotingStartHeight uint64            `json:"voting_start_height"`
	VotingEndHeight   uint64            `json:"voting_end_height"`
	TimelockEndHeight uint64            `json:"timelock_end_height,omitempty"`
	ExecutionHeight   uint64            `json:"execution_height,omitempty"`
	Status            string            `json:"status"`
	SnapshotTotal     string            `json:"snapshot_total"`
	Snapshot          map[string]string `json:"snapshot"`
	YesPower          string            `json:"yes_power"`
	NoPower           string            `json:"no_power"`
	AbstainPower      string            `json:"abstain_power"`
	VetoPower         string            `json:"veto_power"`
}

type GovernanceVote struct {
	Voter  string `json:"voter"`
	Option string `json:"option"`
	Power  string `json:"power"`
	Height uint64 `json:"height"`
}

// GovernanceState is the deterministic on-chain governance state. It is only
// created when genesis carries an approved authorization and every D10/D12
// parameter explicitly. Production genesis validation rejects that condition.
type GovernanceState struct {
	Params          governance.Params                     `json:"params"`
	Authorization   GovernanceAuthorization               `json:"authorization"`
	TreasuryAddress string                                `json:"treasury_address"`
	NextProposalID  uint64                                `json:"next_proposal_id"`
	Proposals       map[uint64]*GovernanceProposal        `json:"proposals"`
	Votes           map[uint64]map[string]*GovernanceVote `json:"votes"`
	Escrow          map[uint64]string                     `json:"escrow"`
	Executed        map[uint64]bool                       `json:"executed"`
}

// ApprovedGovernanceDecisions is intentionally empty. An enabled governance
// configuration is fail-closed until a reviewed change records the founder's
// approved D10/D12 decision and parameter hash here.
var ApprovedGovernanceDecisions = map[string]bool{}

func moduleAddress(label string) string {
	sum := sha256.Sum256([]byte(label))
	return "svc" + hex.EncodeToString(sum[:20])
}

// GovernanceEscrowAddress is the deterministic module account that holds open
// proposal deposits. It is a normal liquid account so supply accounting stays
// unchanged.
func GovernanceEscrowAddress() string { return moduleAddress("svc-governance-escrow") }

// GovernanceBurnAddress is a deterministic address with no known key. Deposits
// sent here are effectively burned while preserving the fixed-supply ledger
// invariant.
func GovernanceBurnAddress() string { return moduleAddress("svc-governance-burn") }

// GovernanceParamsHash is the canonical SHA-256 of the explicit parameter set.
func GovernanceParamsHash(p governance.Params) (string, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func validateGovernanceGenesisWithApprovals(g *GovernanceGenesis, approved map[string]bool) error {
	if g == nil {
		return nil
	}
	if !g.Enabled {
		if g.Params != nil || g.Authorization != nil || g.TreasuryAddress != "" {
			return fmt.Errorf("disabled governance must not carry params, authorization or treasury_address")
		}
		return nil
	}
	if g.Params == nil {
		return fmt.Errorf("governance.enabled=true is not supported: governance.params is required")
	}
	if err := g.Params.Validate(); err != nil {
		return fmt.Errorf("governance.enabled=true is not supported: %w", err)
	}
	if !g.Params.Enabled {
		return fmt.Errorf("governance.enabled=true is not supported: governance.params.enabled must be true")
	}
	if g.Authorization == nil {
		return fmt.Errorf("governance.enabled=true is not supported: governance.authorization is required")
	}
	if strings.TrimSpace(g.Authorization.DecisionID) == "" {
		return fmt.Errorf("governance.enabled=true is not supported: authorization.decision_id is required")
	}
	if approved == nil || !approved[g.Authorization.DecisionID] {
		return fmt.Errorf("governance.enabled=true is not supported: authorization decision %q is not approved by this build", g.Authorization.DecisionID)
	}
	want, err := GovernanceParamsHash(*g.Params)
	if err != nil {
		return fmt.Errorf("governance.enabled=true is not supported: %w", err)
	}
	if !strings.EqualFold(g.Authorization.ParamsSHA256, want) {
		return fmt.Errorf("governance.enabled=true is not supported: authorization.params_sha256 does not match the supplied parameters")
	}
	if !ValidAddress(g.TreasuryAddress) {
		return fmt.Errorf("governance.enabled=true is not supported: treasury_address is not a valid SVC address")
	}
	return nil
}

func newGovernanceState(g *GovernanceGenesis) *GovernanceState {
	return &GovernanceState{
		Params:          *g.Params,
		Authorization:   *g.Authorization,
		TreasuryAddress: g.TreasuryAddress,
		NextProposalID:  1,
		Proposals:       map[uint64]*GovernanceProposal{},
		Votes:           map[uint64]map[string]*GovernanceVote{},
		Escrow:          map[uint64]string{},
		Executed:        map[uint64]bool{},
	}
}

func (s *State) GovernanceEnabled() bool {
	return s.Governance != nil && s.Governance.Params.Enabled
}

func (g *GovernanceState) CheckInvariants(s *State) error {
	if g == nil {
		return nil
	}
	if err := g.Params.Validate(); err != nil {
		return fmt.Errorf("governance params: %w", err)
	}
	if !g.Params.Enabled {
		if len(g.Proposals) != 0 || len(g.Votes) != 0 || len(g.Escrow) != 0 || len(g.Executed) != 0 {
			return fmt.Errorf("disabled governance state must be empty")
		}
		if g.Authorization.DecisionID != "" || g.Authorization.ParamsSHA256 != "" || g.TreasuryAddress != "" {
			return fmt.Errorf("disabled governance state must not carry authorization or treasury")
		}
		return nil
	}
	if !s.StakingEnabled() {
		return fmt.Errorf("governance requires enabled staking")
	}
	if strings.TrimSpace(g.Authorization.DecisionID) == "" {
		return fmt.Errorf("governance authorization decision is missing")
	}
	want, err := GovernanceParamsHash(g.Params)
	if err != nil {
		return err
	}
	if !strings.EqualFold(g.Authorization.ParamsSHA256, want) {
		return fmt.Errorf("governance authorization parameter hash does not match state params")
	}
	if !ValidAddress(g.TreasuryAddress) {
		return fmt.Errorf("governance treasury address is invalid")
	}
	if g.NextProposalID == 0 {
		return fmt.Errorf("governance next_proposal_id must be greater than zero")
	}
	maxID := uint64(0)
	for id, p := range g.Proposals {
		if p == nil {
			return fmt.Errorf("proposal %d is nil", id)
		}
		if p.ID != id {
			return fmt.Errorf("proposal map key %d does not match id %d", id, p.ID)
		}
		if id >= g.NextProposalID {
			return fmt.Errorf("proposal id %d is not below next_proposal_id %d", id, g.NextProposalID)
		}
		if id > maxID {
			maxID = id
		}
		if err := p.checkInvariants(g, s); err != nil {
			return err
		}
	}
	if g.NextProposalID <= maxID {
		return fmt.Errorf("next_proposal_id %d is not above the highest proposal id %d", g.NextProposalID, maxID)
	}
	for id, votes := range g.Votes {
		p := g.Proposals[id]
		if p == nil {
			return fmt.Errorf("votes exist for unknown proposal %d", id)
		}
		for voter, v := range votes {
			if v == nil {
				return fmt.Errorf("proposal %d vote by %s is nil", id, voter)
			}
			if v.Voter != voter {
				return fmt.Errorf("proposal %d vote key %s does not match voter %s", id, voter, v.Voter)
			}
			if !governance.Option(v.Option).Valid() {
				return fmt.Errorf("proposal %d vote by %s has invalid option %q", id, voter, v.Option)
			}
			if power, ok := p.Snapshot[voter]; !ok || power != v.Power {
				return fmt.Errorf("proposal %d vote by %s does not match the snapshot power", id, voter)
			}
		}
	}
	escrowTotal := "0"
	for id, amount := range g.Escrow {
		p := g.Proposals[id]
		if p == nil {
			return fmt.Errorf("escrow exists for unknown proposal %d", id)
		}
		if _, err := parseAmount(amount); err != nil || isZeroAmount(amount) {
			return fmt.Errorf("proposal %d escrow amount is invalid", id)
		}
		if amount != p.Deposit {
			return fmt.Errorf("proposal %d escrow %s does not match deposit %s", id, amount, p.Deposit)
		}
		if p.Status != GovStatusVoting && p.Status != GovStatusPassed {
			return fmt.Errorf("proposal %d escrow exists in status %s", id, p.Status)
		}
		escrowTotal = addAmount(escrowTotal, amount)
	}
	if got := s.Liquid(GovernanceEscrowAddress()); got != escrowTotal {
		return fmt.Errorf("governance escrow account holds %s but open deposits total %s", got, escrowTotal)
	}
	for id, p := range g.Proposals {
		if _, ok := g.Escrow[id]; ok {
			continue
		}
		if p.Status == GovStatusVoting || p.Status == GovStatusPassed {
			return fmt.Errorf("proposal %d in status %s has no escrow", id, p.Status)
		}
	}
	for id, executed := range g.Executed {
		p := g.Proposals[id]
		if !executed || p == nil || p.Status != GovStatusExecuted {
			return fmt.Errorf("executed map contains proposal %d without executed status", id)
		}
	}
	for id, p := range g.Proposals {
		if p.Status == GovStatusExecuted && !g.Executed[id] {
			return fmt.Errorf("executed proposal %d is missing from the executed map", id)
		}
	}
	return nil
}

func (p *GovernanceProposal) checkInvariants(g *GovernanceState, s *State) error {
	switch p.Status {
	case GovStatusVoting, GovStatusPassed, GovStatusRejected, GovStatusVetoed, GovStatusExecuted:
	default:
		return fmt.Errorf("proposal %d has invalid status %q", p.ID, p.Status)
	}
	if p.Kind != govTextPayloadKind || p.PayloadKind != govTextPayloadKind {
		return fmt.Errorf("proposal %d is not a text proposal; this build executes no parameter changes", p.ID)
	}
	if strings.TrimSpace(p.Title) == "" || len(p.Title) > 200 {
		return fmt.Errorf("proposal %d title is invalid", p.ID)
	}
	if len(p.Summary) > 10000 {
		return fmt.Errorf("proposal %d summary is too long", p.ID)
	}
	if !isHex64String(p.PayloadHash) {
		return fmt.Errorf("proposal %d payload_hash is invalid", p.ID)
	}
	if !ValidAddress(p.Proposer) {
		return fmt.Errorf("proposal %d proposer is invalid", p.ID)
	}
	if _, err := parseAmount(p.Deposit); err != nil || isZeroAmount(p.Deposit) {
		return fmt.Errorf("proposal %d deposit is invalid", p.ID)
	}
	if cmpAmount(p.Deposit, g.Params.MinDeposit) < 0 {
		return fmt.Errorf("proposal %d deposit is below min_deposit", p.ID)
	}
	if p.SubmitHeight == 0 || p.VotingStartHeight == 0 || p.VotingEndHeight < p.VotingStartHeight {
		return fmt.Errorf("proposal %d heights are invalid", p.ID)
	}
	if p.SnapshotTotal == "" {
		return fmt.Errorf("proposal %d snapshot total is empty", p.ID)
	}
	sum := "0"
	for voter, power := range p.Snapshot {
		if !ValidAddress(voter) {
			return fmt.Errorf("proposal %d snapshot has an invalid voter %q", p.ID, voter)
		}
		if _, err := parseAmount(power); err != nil || isZeroAmount(power) {
			return fmt.Errorf("proposal %d snapshot power for %s is invalid", p.ID, voter)
		}
		sum = addAmount(sum, power)
	}
	if sum != p.SnapshotTotal {
		return fmt.Errorf("proposal %d snapshot powers sum to %s, want %s", p.ID, sum, p.SnapshotTotal)
	}
	for name, value := range map[string]string{
		"yes_power": p.YesPower, "no_power": p.NoPower,
		"abstain_power": p.AbstainPower, "veto_power": p.VetoPower,
	} {
		if _, err := parseAmount(value); err != nil {
			return fmt.Errorf("proposal %d %s is invalid: %w", p.ID, name, err)
		}
	}
	voteSum := addAmount(addAmount(p.YesPower, p.NoPower), addAmount(p.AbstainPower, p.VetoPower))
	if cmpAmount(voteSum, p.SnapshotTotal) > 0 {
		return fmt.Errorf("proposal %d votes exceed the snapshot total", p.ID)
	}
	if p.Status == GovStatusPassed || p.Status == GovStatusExecuted {
		if p.TimelockEndHeight <= p.VotingEndHeight {
			return fmt.Errorf("proposal %d timelock ends at %d, not after voting end %d", p.ID, p.TimelockEndHeight, p.VotingEndHeight)
		}
	} else if p.TimelockEndHeight != 0 {
		return fmt.Errorf("proposal %d in status %s has a timelock end", p.ID, p.Status)
	}
	if p.Status == GovStatusExecuted {
		if p.ExecutionHeight == 0 || p.ExecutionHeight < p.TimelockEndHeight {
			return fmt.Errorf("proposal %d executed before its timelock ended", p.ID)
		}
	} else if p.ExecutionHeight != 0 {
		return fmt.Errorf("proposal %d in status %s has an execution height", p.ID, p.Status)
	}
	return nil
}

// governanceSnapshot records bonded stake by voting address at proposal
// creation. Live stake is never used for tally, which blocks flash-stake voting.
func (s *State) governanceSnapshot() (map[string]string, string, error) {
	if !s.StakingEnabled() {
		return nil, "", fmt.Errorf("governance requires enabled staking")
	}
	power := map[string]string{}
	add := func(addr, amount string) {
		if !ValidAddress(addr) || isZeroAmount(amount) {
			return
		}
		if cur, ok := power[addr]; ok {
			power[addr] = addAmount(cur, amount)
		} else {
			power[addr] = amount
		}
	}
	for _, v := range s.Staking.Validators {
		if v.Status == StatusTombstoned || v.Status == StatusInactive {
			continue
		}
		add(v.Operator, v.SelfBond)
	}
	for _, d := range s.Staking.Delegations {
		v := s.Staking.Validators[d.Validator]
		if v == nil || v.Status == StatusTombstoned || v.Status == StatusInactive {
			continue
		}
		add(d.Delegator, d.Amount)
	}
	total := "0"
	for _, p := range power {
		total = addAmount(total, p)
	}
	if isZeroAmount(total) {
		return nil, "", fmt.Errorf("governance snapshot has no bonded voting power")
	}
	return power, total, nil
}

func (s *State) validateGovernance(tx *SignedTx) *Result {
	g := s.Governance
	switch tx.Type {
	case TxGovSubmitProposal:
		if strings.TrimSpace(tx.Title) == "" || len(tx.Title) > 200 {
			return fail(CodeInvalidFormat, "proposal title must be 1..200 bytes")
		}
		if len(tx.Summary) > 10000 {
			return fail(CodeInvalidFormat, "proposal summary is too long")
		}
		if tx.PayloadKind != govTextPayloadKind {
			return fail(CodeNotAllowed, "only text proposals are supported in this build; parameter-change execution needs an approved allowlist")
		}
		if !isHex64String(tx.PayloadHash) {
			return fail(CodeInvalidFormat, "payload_hash must be a 32-byte hex hash")
		}
		if cmpAmount(tx.Amount, g.Params.MinDeposit) < 0 {
			return fail(CodeNotAllowed, "deposit %s is below the approved min_deposit %s", tx.Amount, g.Params.MinDeposit)
		}
		if cmpAmount(s.Liquid(tx.Sender), tx.Amount) < 0 {
			return fail(CodeFunds, "insufficient liquid balance for the proposal deposit")
		}
		open := 0
		for _, p := range g.Proposals {
			if p.Status == GovStatusVoting {
				open++
			}
		}
		if uint32(open) >= g.Params.MaxOpenProposals {
			return fail(CodeNotAllowed, "open proposal limit %d reached", g.Params.MaxOpenProposals)
		}
		if _, _, err := s.governanceSnapshot(); err != nil {
			return fail(CodeNotAllowed, "%v", err)
		}
	case TxGovVote:
		p := g.Proposals[tx.ProposalID]
		if p == nil {
			return fail(CodeNotAllowed, "proposal %d does not exist", tx.ProposalID)
		}
		if p.Status != GovStatusVoting {
			return fail(CodeNotAllowed, "proposal %d is %s, not voting", tx.ProposalID, p.Status)
		}
		if uint64(s.Height) > p.VotingEndHeight {
			return fail(CodeNotAllowed, "proposal %d voting ended at height %d", tx.ProposalID, p.VotingEndHeight)
		}
		if !governance.Option(tx.Option).Valid() {
			return fail(CodeInvalidFormat, "invalid vote option %q", tx.Option)
		}
		power := p.Snapshot[tx.Sender]
		if power == "" || isZeroAmount(power) {
			return fail(CodeNotAllowed, "sender has no voting power in proposal %d's snapshot", tx.ProposalID)
		}
		if _, ok := g.Votes[tx.ProposalID][tx.Sender]; ok {
			return fail(CodeNotAllowed, "sender has already voted on proposal %d", tx.ProposalID)
		}
	}
	return OK()
}

func (s *State) executeGovernance(tx *SignedTx, from *Account) (*Result, error) {
	g := s.Governance
	switch tx.Type {
	case TxGovSubmitProposal:
		snapshot, total, err := s.governanceSnapshot()
		if err != nil {
			return nil, err
		}
		next, err := subAmount(from.Liquid, tx.Amount)
		if err != nil {
			return nil, err
		}
		start := uint64(s.Height) + 1
		if g.Params.VotingPeriodBlocks == 0 {
			return nil, fmt.Errorf("voting period must be greater than zero")
		}
		if g.Params.VotingPeriodBlocks-1 > math.MaxUint64-start {
			return nil, fmt.Errorf("voting period overflows the block height")
		}
		end := start + g.Params.VotingPeriodBlocks - 1
		from.Liquid = next
		escrow := s.ensureAccount(GovernanceEscrowAddress())
		escrow.Liquid = addAmount(escrow.Liquid, tx.Amount)
		id := g.NextProposalID
		if id == math.MaxUint64 {
			return nil, fmt.Errorf("proposal id overflow")
		}
		g.NextProposalID = id + 1
		p := &GovernanceProposal{
			ID: id, Kind: govTextPayloadKind, Title: tx.Title, Summary: tx.Summary,
			PayloadKind: tx.PayloadKind, PayloadHash: strings.ToLower(tx.PayloadHash),
			Proposer: tx.Sender, Deposit: tx.Amount, SubmitHeight: uint64(s.Height),
			VotingStartHeight: start, VotingEndHeight: end, Status: GovStatusVoting,
			SnapshotTotal: total, Snapshot: snapshot,
			YesPower: "0", NoPower: "0", AbstainPower: "0", VetoPower: "0",
		}
		g.Proposals[id] = p
		g.Votes[id] = map[string]*GovernanceVote{}
		g.Escrow[id] = tx.Amount
		return &Result{Code: CodeOK, Events: []Event{{Type: "gov_proposal_submitted", Attributes: [][2]string{
			{"proposal_id", fmt.Sprintf("%d", id)}, {"proposer", tx.Sender},
			{"deposit", tx.Amount}, {"voting_end_height", fmt.Sprintf("%d", end)},
		}}}}, nil
	case TxGovVote:
		p := g.Proposals[tx.ProposalID]
		power := p.Snapshot[tx.Sender]
		v := &GovernanceVote{Voter: tx.Sender, Option: tx.Option, Power: power, Height: uint64(s.Height)}
		g.Votes[tx.ProposalID][tx.Sender] = v
		switch governance.Option(tx.Option) {
		case governance.OptionYes:
			p.YesPower = addAmount(p.YesPower, power)
		case governance.OptionNo:
			p.NoPower = addAmount(p.NoPower, power)
		case governance.OptionAbstain:
			p.AbstainPower = addAmount(p.AbstainPower, power)
		case governance.OptionNoWithVeto:
			p.VetoPower = addAmount(p.VetoPower, power)
		}
		return &Result{Code: CodeOK, Events: []Event{{Type: "gov_vote", Attributes: [][2]string{
			{"proposal_id", fmt.Sprintf("%d", tx.ProposalID)}, {"voter", tx.Sender},
			{"option", tx.Option}, {"power", power},
		}}}}, nil
	}
	return fail(CodeUnknownType, "unsupported governance transaction type"), nil
}

// EndBlockGovernance finalizes expired proposals and executes passed text
// proposals after their timelock. It is deterministic and returns an error
// instead of writing a partial or inconsistent state.
func (s *State) EndBlockGovernance(height int64) ([]Event, error) {
	if !s.GovernanceEnabled() {
		return nil, nil
	}
	g := s.Governance
	ids := make([]uint64, 0, len(g.Proposals))
	for id := range g.Proposals {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	var events []Event
	for _, id := range ids {
		p := g.Proposals[id]
		if p.Status != GovStatusVoting || uint64(height) <= p.VotingEndHeight {
			continue
		}
		outcome, err := s.finalizeGovernanceProposal(p, uint64(height))
		if err != nil {
			return nil, err
		}
		events = append(events, Event{Type: "gov_proposal_finalized", Attributes: [][2]string{
			{"proposal_id", fmt.Sprintf("%d", id)}, {"outcome", string(outcome)},
		}})
	}
	for _, id := range ids {
		p := g.Proposals[id]
		if p.Status != GovStatusPassed || uint64(height) < p.TimelockEndHeight || g.Executed[id] {
			continue
		}
		if err := s.settleGovernanceDeposit(p); err != nil {
			return nil, err
		}
		p.Status = GovStatusExecuted
		p.ExecutionHeight = uint64(height)
		g.Executed[id] = true
		events = append(events, Event{Type: "gov_proposal_executed", Attributes: [][2]string{
			{"proposal_id", fmt.Sprintf("%d", id)}, {"execution_height", fmt.Sprintf("%d", height)},
		}})
	}
	return events, nil
}

func (s *State) finalizeGovernanceProposal(p *GovernanceProposal, height uint64) (governance.Outcome, error) {
	g := s.Governance
	votes := make([]governance.Vote, 0, len(g.Votes[p.ID]))
	for _, v := range g.Votes[p.ID] {
		votes = append(votes, governance.Vote{Voter: v.Voter, Option: governance.Option(v.Option), Power: v.Power})
	}
	sort.Slice(votes, func(i, j int) bool { return votes[i].Voter < votes[j].Voter })
	tally, err := governance.TallyVotes(votes, mustAmount(p.SnapshotTotal))
	if err != nil {
		return "", err
	}
	outcome, err := tally.Evaluate(g.Params)
	if err != nil {
		return "", err
	}
	switch outcome {
	case governance.OutcomePassed:
		if g.Params.TimelockBlocks > math.MaxUint64-height {
			return "", fmt.Errorf("timelock overflows the block height")
		}
		p.Status = GovStatusPassed
		p.TimelockEndHeight = height + g.Params.TimelockBlocks
	case governance.OutcomeVetoed:
		p.Status = GovStatusVetoed
		if err := s.settleGovernanceDeposit(p); err != nil {
			return "", err
		}
	case governance.OutcomeRejected, governance.OutcomeNoQuorum:
		p.Status = GovStatusRejected
		if err := s.settleGovernanceDeposit(p); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unexpected governance outcome %q", outcome)
	}
	return outcome, nil
}

func (s *State) settleGovernanceDeposit(p *GovernanceProposal) error {
	g := s.Governance
	amount, ok := g.Escrow[p.ID]
	if !ok {
		return nil
	}
	var dest string
	switch g.Params.DepositOutcome {
	case governance.DepositRefund:
		dest = p.Proposer
	case governance.DepositBurn:
		dest = GovernanceBurnAddress()
	case governance.DepositTreasury:
		dest = g.TreasuryAddress
	default:
		return fmt.Errorf("unsupported deposit outcome %q", g.Params.DepositOutcome)
	}
	escrow := s.ensureAccount(GovernanceEscrowAddress())
	next, err := subAmount(escrow.Liquid, amount)
	if err != nil {
		return fmt.Errorf("governance escrow underflow: %w", err)
	}
	escrow.Liquid = next
	acc := s.ensureAccount(dest)
	acc.Liquid = addAmount(acc.Liquid, amount)
	delete(g.Escrow, p.ID)
	return nil
}

func isHex64String(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
