package ledger

import (
	"crypto/ed25519"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/governance"
)

const testGovernanceDecision = "TEST-D10-D12"

func testGovernanceParams(outcome governance.DepositOutcome) governance.Params {
	return governance.Params{
		Enabled: true, Denom: Denom, MinDeposit: "1000000000",
		VotingPeriodBlocks: 5, TimelockBlocks: 3,
		QuorumBps: 3340, PassThresholdBps: 5000, VetoThresholdBps: 3340,
		MaxOpenProposals: 5, DepositOutcome: outcome,
	}
}

type governanceFixture struct {
	state     *State
	genesis   *GenesisState
	treasury  ed25519.PrivateKey
	voter     ed25519.PrivateKey
	approvals map[string]GovernanceApproval
}

func testGovernanceApprovals(t *testing.T, params governance.Params, treasury string) map[string]GovernanceApproval {
	t.Helper()
	approval, err := newGovernanceApproval(testGovernanceDecision, params, treasury)
	if err != nil {
		t.Fatalf("build approval: %v", err)
	}
	return map[string]GovernanceApproval{testGovernanceDecision: approval}
}

func (f *governanceFixture) checkCommittedInvariants(t *testing.T) {
	t.Helper()
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err != nil {
		t.Fatalf("invariants: %v", err)
	}
}

func newGovernanceFixture(t *testing.T, outcome governance.DepositOutcome) *governanceFixture {
	t.Helper()
	base := newStakingFixture(t, 1, testParams())
	params := testGovernanceParams(outcome)
	treasuryAddr := ""
	for _, a := range base.genesis.Allocations {
		if a.ID == "treasury" {
			treasuryAddr = a.Address
		}
	}
	if treasuryAddr == "" {
		t.Fatal("treasury allocation missing")
	}
	approvals := testGovernanceApprovals(t, params, treasuryAddr)
	approval := approvals[testGovernanceDecision]
	base.genesis.Governance = &GovernanceGenesis{
		Enabled: true, Params: &params,
		Authorization:   &GovernanceAuthorization{DecisionID: testGovernanceDecision, ApprovalSHA256: approval.ApprovalSHA256},
		TreasuryAddress: treasuryAddr,
	}
	st, err := newStateWithApprovals(base.genesis, approvals)
	if err != nil {
		t.Fatalf("governance state: %v", err)
	}
	voter := stakingTestKey(77)
	return &governanceFixture{state: st, genesis: base.genesis, treasury: base.treasury, voter: voter, approvals: approvals}
}

func (f *governanceFixture) fundVoter(t *testing.T, amount string) string {
	t.Helper()
	st := f.state
	treasuryPub := f.treasury.Public().(ed25519.PublicKey)
	voterPub := f.voter.Public().(ed25519.PublicKey)
	tx := newTx(st, treasuryPub, TxTransfer, AddressFromPublicKey(voterPub), amount, st.Nonce(AddressFromPublicKey(treasuryPub)))
	signed := sign(t, f.treasury, tx)
	res, err := st.Execute(signed, st.LastBlockTime)
	if err != nil || res.Code != CodeOK {
		t.Fatalf("fund voter: code=%d err=%v log=%s", res.Code, err, res.Log)
	}
	return AddressFromPublicKey(voterPub)
}

func (f *governanceFixture) submit(t *testing.T, proposer ed25519.PrivateKey, deposit string) uint64 {
	t.Helper()
	st := f.state
	pub := proposer.Public().(ed25519.PublicKey)
	tx := newTx(st, pub, TxGovSubmitProposal, "", deposit, st.Nonce(AddressFromPublicKey(pub)))
	tx.Title = "test proposal"
	tx.Summary = "governance integration test"
	tx.PayloadKind = govTextPayloadKind
	tx.PayloadHash = strings.Repeat("ab", 32)
	signed := sign(t, proposer, tx)
	res, err := st.Execute(signed, st.LastBlockTime)
	if err != nil || res.Code != CodeOK {
		t.Fatalf("submit: code=%d err=%v log=%s", res.Code, err, res.Log)
	}
	return uint64(len(st.Governance.Proposals))
}

func (f *governanceFixture) vote(t *testing.T, voter ed25519.PrivateKey, id uint64, option string) *Result {
	t.Helper()
	st := f.state
	pub := voter.Public().(ed25519.PublicKey)
	tx := newTx(st, pub, TxGovVote, "", "0", st.Nonce(AddressFromPublicKey(pub)))
	tx.ProposalID = id
	tx.Option = option
	signed := sign(t, voter, tx)
	res, err := st.Execute(signed, st.LastBlockTime)
	if err != nil {
		t.Fatalf("vote: %v", err)
	}
	return res
}

func TestGovernanceRejectsEscrowSlashDestination(t *testing.T) {
	p := testParams()
	for _, dest := range []string{
		SlashDestinationTreasury + GovernanceEscrowAddress(),
		SlashDestinationTreasury + GovernanceBurnAddress(),
	} {
		p.SlashDestination = dest
		if err := ValidateStakingParams(&p); err == nil {
			t.Fatalf("slash destination %q was accepted", dest)
		}
	}
	p.SlashDestination = SlashDestinationTreasury + AddressFromPublicKey(stakingTestKey(1).Public().(ed25519.PublicKey))
	if err := ValidateStakingParams(&p); err != nil {
		t.Fatalf("valid treasury slash destination was rejected: %v", err)
	}
}

func TestGovernanceGenesisRequiresApprovedAuthorization(t *testing.T) {
	params := testGovernanceParams(governance.DepositRefund)
	treasury := AddressFromPublicKey(stakingTestKey(1).Public().(ed25519.PublicKey))
	approvals := testGovernanceApprovals(t, params, treasury)
	approval := approvals[testGovernanceDecision]
	g := &GovernanceGenesis{
		Enabled: true, Params: &params,
		Authorization:   &GovernanceAuthorization{DecisionID: testGovernanceDecision, ApprovalSHA256: approval.ApprovalSHA256},
		TreasuryAddress: treasury,
	}
	if err := ValidateGovernanceGenesis(g); err == nil || !strings.Contains(err.Error(), "not approved by this build") {
		t.Fatalf("production validation accepted an unapproved decision: %v", err)
	}
	if err := validateGovernanceGenesisWithApprovals(g, approvals); err != nil {
		t.Fatalf("approved decision rejected: %v", err)
	}

	bad := *g
	badParams := params
	badParams.QuorumBps = 1
	bad.Params = &badParams
	if err := validateGovernanceGenesisWithApprovals(&bad, approvals); err == nil || !strings.Contains(err.Error(), "approved parameter hash") {
		t.Fatalf("mismatched governance parameters accepted: %v", err)
	}

	bad = *g
	bad.TreasuryAddress = AddressFromPublicKey(stakingTestKey(2).Public().(ed25519.PublicKey))
	if err := validateGovernanceGenesisWithApprovals(&bad, approvals); err == nil || !strings.Contains(err.Error(), "approved treasury address") {
		t.Fatalf("treasury substitution accepted: %v", err)
	}

	bad = *g
	bad.Authorization = &GovernanceAuthorization{DecisionID: testGovernanceDecision, ApprovalSHA256: strings.Repeat("00", 32)}
	if err := validateGovernanceGenesisWithApprovals(&bad, approvals); err == nil || !strings.Contains(err.Error(), "authorization approval hash") {
		t.Fatalf("self-supplied approval hash accepted: %v", err)
	}

	bad = *g
	bad.TreasuryAddress = "not-an-address"
	if err := validateGovernanceGenesisWithApprovals(&bad, approvals); err == nil {
		t.Fatal("invalid treasury address accepted")
	}

	disabled := &GovernanceGenesis{Enabled: false, Params: &params}
	if err := ValidateGovernanceGenesis(disabled); err == nil {
		t.Fatal("disabled governance with parameters accepted")
	}
}

func TestGovernanceRequiresEnabledStaking(t *testing.T) {
	base := newStakingFixture(t, 1, testParams())
	params := testGovernanceParams(governance.DepositRefund)
	treasury := base.genesis.Allocations[0].Address
	approvals := testGovernanceApprovals(t, params, treasury)
	base.genesis.Staking = nil
	base.genesis.Governance = &GovernanceGenesis{
		Enabled: true, Params: &params,
		Authorization:   &GovernanceAuthorization{DecisionID: testGovernanceDecision, ApprovalSHA256: approvals[testGovernanceDecision].ApprovalSHA256},
		TreasuryAddress: treasury,
	}
	if _, err := newStateWithApprovals(base.genesis, approvals); err == nil {
		t.Fatal("governance without staking was accepted")
	}
}

func TestGovernanceProposalLifecycle(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	st := f.state
	st.Height = 10
	deposit := "1000000000"
	proposer := f.fundVoter(t, "5000000000")
	before := st.Liquid(proposer)
	if before != "5000000000" {
		t.Fatalf("voter liquid = %s", before)
	}

	id := f.submit(t, f.voter, deposit)
	if st.Liquid(proposer) != "4000000000" {
		t.Fatalf("deposit was not debited: %s", st.Liquid(proposer))
	}
	if st.Liquid(GovernanceEscrowAddress()) != deposit {
		t.Fatalf("escrow account = %s", st.Liquid(GovernanceEscrowAddress()))
	}
	p := st.Governance.Proposals[id]
	end := p.VotingEndHeight
	if p.Status != GovStatusVoting || end != 15 {
		t.Fatalf("proposal = %+v", p)
	}
	if p.Snapshot[proposer] != "" {
		t.Fatal("unbonded proposer must not have voting power")
	}
	treasuryAddr := AddressFromPublicKey(f.treasury.Public().(ed25519.PublicKey))
	if p.Snapshot[treasuryAddr] == "" {
		t.Fatal("validator operator is missing from the snapshot")
	}

	st.Height = 11
	res := f.vote(t, f.treasury, id, "yes")
	if res.Code != CodeOK {
		t.Fatalf("vote code = %d log = %s", res.Code, res.Log)
	}
	if res := f.vote(t, f.treasury, id, "no"); res.Code != CodeNotAllowed {
		t.Fatalf("double vote code = %d", res.Code)
	}
	if res := f.vote(t, f.voter, id, "yes"); res.Code != CodeNotAllowed {
		t.Fatalf("non-snapshot voter code = %d", res.Code)
	}

	if _, err := st.EndBlockGovernance(int64(end)); err != nil {
		t.Fatal(err)
	}
	if p.Status != GovStatusVoting {
		t.Fatalf("proposal finalized before the voting window closed: %s", p.Status)
	}
	if _, err := st.EndBlockGovernance(int64(end) + 1); err != nil {
		t.Fatal(err)
	}
	if p.Status != GovStatusPassed || p.TimelockEndHeight != end+1+3 {
		t.Fatalf("proposal after finalize = %+v", p)
	}
	if _, err := st.EndBlockGovernance(int64(p.TimelockEndHeight) - 1); err != nil {
		t.Fatal(err)
	}
	if p.Status != GovStatusPassed {
		t.Fatalf("proposal executed before the timelock: %s", p.Status)
	}
	if _, err := st.EndBlockGovernance(int64(p.TimelockEndHeight)); err != nil {
		t.Fatal(err)
	}
	if p.Status != GovStatusExecuted || p.ExecutionHeight != p.TimelockEndHeight || !st.Governance.Executed[id] {
		t.Fatalf("proposal after execution = %+v executed=%v", p, st.Governance.Executed[id])
	}
	if st.Liquid(proposer) != before {
		t.Fatalf("deposit was not refunded: %s", st.Liquid(proposer))
	}
	if st.Liquid(GovernanceEscrowAddress()) != "0" {
		t.Fatalf("escrow not cleared: %s", st.Liquid(GovernanceEscrowAddress()))
	}
	if err := st.checkCommittedInvariantsWithApprovals(f.approvals); err != nil {
		t.Fatalf("invariants: %v", err)
	}
	if _, err := st.EndBlockGovernance(int64(p.ExecutionHeight) + 5); err != nil {
		t.Fatal(err)
	}
	if p.Status != GovStatusExecuted {
		t.Fatal("executed proposal changed status on a later block")
	}
}

func TestGovernanceEscrowOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		outcome governance.DepositOutcome
		check   func(t *testing.T, f *governanceFixture, proposer, treasury string, deposit string)
	}{
		{"refund", governance.DepositRefund, func(t *testing.T, f *governanceFixture, proposer, treasury, deposit string) {
			if got := f.state.Liquid(proposer); got != "5000000000" {
				t.Fatalf("refund balance = %s", got)
			}
		}},
		{"burn", governance.DepositBurn, func(t *testing.T, f *governanceFixture, proposer, treasury, deposit string) {
			if got := f.state.Liquid(proposer); got != "4000000000" {
				t.Fatalf("proposer balance = %s", got)
			}
			if got := f.state.Liquid(GovernanceBurnAddress()); got != deposit {
				t.Fatalf("burn address = %s", got)
			}
		}},
		{"treasury", governance.DepositTreasury, func(t *testing.T, f *governanceFixture, proposer, treasury, deposit string) {
			if got := f.state.Liquid(proposer); got != "4000000000" {
				t.Fatalf("proposer balance = %s", got)
			}
			if got := f.state.Liquid(treasury); got == "0" {
				t.Fatal("treasury did not receive the deposit")
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newGovernanceFixture(t, tc.outcome)
			st := f.state
			st.Height = 10
			proposer := f.fundVoter(t, "5000000000")
			id := f.submit(t, f.voter, "1000000000")
			st.Height = 11
			if res := f.vote(t, f.treasury, id, "no"); res.Code != CodeOK {
				t.Fatalf("vote code = %d log = %s", res.Code, res.Log)
			}
			end := st.Governance.Proposals[id].VotingEndHeight
			if _, err := st.EndBlockGovernance(int64(end) + 1); err != nil {
				t.Fatal(err)
			}
			if st.Governance.Proposals[id].Status != GovStatusRejected {
				t.Fatalf("status = %s", st.Governance.Proposals[id].Status)
			}
			if st.Liquid(GovernanceEscrowAddress()) != "0" {
				t.Fatalf("escrow not cleared: %s", st.Liquid(GovernanceEscrowAddress()))
			}
			treasury := AddressFromPublicKey(f.treasury.Public().(ed25519.PublicKey))
			tc.check(t, f, proposer, treasury, "1000000000")
			if err := st.checkCommittedInvariantsWithApprovals(f.approvals); err != nil {
				t.Fatalf("invariants: %v", err)
			}
		})
	}
}

func TestGovernanceSnapshotBlocksFlashStake(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	st := f.state
	st.Height = 10
	f.fundVoter(t, "5000000000")
	id := f.submit(t, f.voter, "1000000000")

	voterAddr := AddressFromPublicKey(f.voter.Public().(ed25519.PublicKey))
	validator := ""
	for _, v := range st.Staking.Validators {
		validator = v.ConsensusAddress
	}
	tx := newTx(st, f.voter.Public().(ed25519.PublicKey), TxDelegate, "", "1000000000", st.Nonce(voterAddr))
	tx.Validator = validator
	if res, err := st.Execute(sign(t, f.voter, tx), st.LastBlockTime); err != nil || res.Code != CodeOK {
		t.Fatalf("delegate: code=%d err=%v log=%s", res.Code, err, res.Log)
	}
	st.Height = 11
	if res := f.vote(t, f.voter, id, "yes"); res.Code != CodeNotAllowed {
		t.Fatalf("flash-staked voter code = %d, want %d", res.Code, CodeNotAllowed)
	}
}

func TestGovernanceRejectsUnapprovedStateOnLoad(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	f.state.Height = 10
	f.fundVoter(t, "5000000000")
	f.submit(t, f.voter, "1000000000")
	b, err := f.state.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeState(b); err == nil {
		t.Fatal("state with unapproved governance loaded in production mode")
	}
	restored, err := decodeStateWithApprovals(b, f.approvals)
	if err != nil {
		t.Fatalf("approved state did not load: %v", err)
	}
	if restored.Governance == nil || !restored.GovernanceEnabled() {
		t.Fatal("governance state was lost on load")
	}
	if restored.HashHex() != f.state.HashHex() {
		t.Fatal("governance state hash changed on load")
	}

	badParams := mutateGovernanceStateJSON(t, b, func(gov map[string]any) {
		gov["params"].(map[string]any)["quorum_bps"] = float64(1)
	})
	if _, err := decodeStateWithApprovals(badParams, f.approvals); err == nil {
		t.Fatal("state with substituted governance parameters loaded")
	}

	badTreasury := mutateGovernanceStateJSON(t, b, func(gov map[string]any) {
		gov["treasury_address"] = AddressFromPublicKey(stakingTestKey(2).Public().(ed25519.PublicKey))
	})
	if _, err := decodeStateWithApprovals(badTreasury, f.approvals); err == nil {
		t.Fatal("state with a substituted treasury address loaded")
	}
}

func mutateGovernanceStateJSON(t *testing.T, b []byte, mutate func(gov map[string]any)) []byte {
	t.Helper()
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	gov, ok := raw["governance"].(map[string]any)
	if !ok {
		t.Fatal("governance section missing")
	}
	mutate(gov)
	out, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func stateJSONAtSchemaVersion(t *testing.T, b []byte, version int) []byte {
	t.Helper()
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	raw["schema_version"] = json.RawMessage(strconv.Itoa(version))
	out, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestGovernanceMigrationBindsApproval(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	b, err := f.state.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	v1 := stateJSONAtSchemaVersion(t, b, PreviousSchemaVersion)
	if _, _, err := MigrateStateBytes(v1); err == nil {
		t.Fatal("production migration accepted enabled governance without an approval")
	}
	out, version, err := migrateStateBytesWithApprovals(v1, f.approvals)
	if err != nil {
		t.Fatalf("approved migration failed: %v", err)
	}
	if version != SchemaVersion {
		t.Fatalf("migrated version %d, want %d", version, SchemaVersion)
	}
	if _, err := decodeStateWithApprovals(out, f.approvals); err != nil {
		t.Fatalf("migrated state failed the approval gate: %v", err)
	}

	badParams := mutateGovernanceStateJSON(t, v1, func(gov map[string]any) {
		gov["params"].(map[string]any)["quorum_bps"] = float64(1)
	})
	if _, _, err := migrateStateBytesWithApprovals(badParams, f.approvals); err == nil {
		t.Fatal("migration accepted substituted governance parameters")
	}

	badTreasury := mutateGovernanceStateJSON(t, v1, func(gov map[string]any) {
		gov["treasury_address"] = AddressFromPublicKey(stakingTestKey(2).Public().(ed25519.PublicKey))
	})
	if _, _, err := migrateStateBytesWithApprovals(badTreasury, f.approvals); err == nil {
		t.Fatal("migration accepted a substituted treasury address")
	}
}

func TestGovernanceRejectsRuntimeMutation(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	f.checkCommittedInvariants(t)
	originalTreasury := f.state.Governance.TreasuryAddress

	f.state.Governance.Params.QuorumBps = 1
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil {
		t.Fatal("runtime parameter mutation was accepted")
	}
	f.state.Governance.Params = testGovernanceParams(governance.DepositRefund)

	f.state.Governance.TreasuryAddress = AddressFromPublicKey(stakingTestKey(2).Public().(ed25519.PublicKey))
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil {
		t.Fatal("runtime treasury mutation was accepted")
	}
	f.state.Governance.TreasuryAddress = originalTreasury

	f.state.Governance.Authorization.ApprovalSHA256 = strings.Repeat("00", 32)
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil {
		t.Fatal("runtime authorization mutation was accepted")
	}
}

func TestGovernanceApprovalRegistryIsImmutable(t *testing.T) {
	first := approvedGovernanceDecisions()
	if len(first) != 0 {
		t.Fatalf("production approval registry has %d entries, want 0", len(first))
	}
	params := testGovernanceParams(governance.DepositRefund)
	treasury := AddressFromPublicKey(stakingTestKey(1).Public().(ed25519.PublicKey))
	approval, err := newGovernanceApproval(testGovernanceDecision, params, treasury)
	if err != nil {
		t.Fatal(err)
	}
	first[testGovernanceDecision] = approval
	second := approvedGovernanceDecisions()
	if len(second) != 0 {
		t.Fatal("mutating a returned approval map changed the registry")
	}
	g := &GovernanceGenesis{
		Enabled: true, Params: &params,
		Authorization:   &GovernanceAuthorization{DecisionID: testGovernanceDecision, ApprovalSHA256: approval.ApprovalSHA256},
		TreasuryAddress: treasury,
	}
	if err := ValidateGovernanceGenesis(g); err == nil {
		t.Fatal("production validation accepted an approval added at runtime")
	}
}

func TestGovernanceApprovalHashBindsParamsAndTreasury(t *testing.T) {
	params := testGovernanceParams(governance.DepositRefund)
	treasuryA := AddressFromPublicKey(stakingTestKey(1).Public().(ed25519.PublicKey))
	treasuryB := AddressFromPublicKey(stakingTestKey(2).Public().(ed25519.PublicKey))
	hashA, err := GovernanceApprovalHash(testGovernanceDecision, params, treasuryA)
	if err != nil {
		t.Fatal(err)
	}
	hashB, err := GovernanceApprovalHash(testGovernanceDecision, params, treasuryB)
	if err != nil {
		t.Fatal(err)
	}
	if hashA == hashB {
		t.Fatal("approval hash does not bind the treasury address")
	}
	changed := params
	changed.QuorumBps = 1
	hashC, err := GovernanceApprovalHash(testGovernanceDecision, changed, treasuryA)
	if err != nil {
		t.Fatal(err)
	}
	if hashA == hashC {
		t.Fatal("approval hash does not bind the governance parameters")
	}
}

func TestGovernanceDeterministicAcrossNodes(t *testing.T) {
	run := func() string {
		f := newGovernanceFixture(t, governance.DepositRefund)
		st := f.state
		st.Height = 10
		f.fundVoter(t, "5000000000")
		id := f.submit(t, f.voter, "1000000000")
		st.Height = 11
		f.vote(t, f.treasury, id, "yes")
		end := st.Governance.Proposals[id].VotingEndHeight
		if _, err := st.EndBlockGovernance(int64(end) + 1); err != nil {
			t.Fatal(err)
		}
		if _, err := st.EndBlockGovernance(int64(st.Governance.Proposals[id].TimelockEndHeight)); err != nil {
			t.Fatal(err)
		}
		return st.HashHex()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("governance state hash differs across identical runs: %s != %s", a, b)
	}
}

func TestGovernanceInvariantsRejectEscrowMismatch(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	f.state.Height = 10
	f.fundVoter(t, "5000000000")
	id := f.submit(t, f.voter, "1000000000")
	f.state.Governance.Escrow[id] = "1"
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil {
		t.Fatal("escrow mismatch was accepted")
	}
}

func TestGovernanceRejectsNonTextProposal(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	st := f.state
	st.Height = 10
	f.fundVoter(t, "5000000000")
	pub := f.voter.Public().(ed25519.PublicKey)
	tx := newTx(st, pub, TxGovSubmitProposal, "", "1000000000", st.Nonce(AddressFromPublicKey(pub)))
	tx.Title = "parameter change"
	tx.PayloadKind = "parameter_change"
	tx.PayloadHash = strings.Repeat("ab", 32)
	res, err := st.Execute(sign(t, f.voter, tx), st.LastBlockTime)
	if err != nil {
		t.Fatal(err)
	}
	if res.Code != CodeNotAllowed {
		t.Fatalf("non-text proposal code = %d", res.Code)
	}
}

func TestDisabledGovernanceStateRejectsAuthorization(t *testing.T) {
	g := &GovernanceState{
		Params:        governance.Params{},
		Authorization: GovernanceAuthorization{DecisionID: "D10"},
	}
	if err := g.CheckInvariants(&State{}); err == nil {
		t.Fatal("disabled governance state with authorization was accepted")
	}
}

func TestGovernanceInvariantsRejectInvalidVotePower(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	f.state.Height = 10
	f.fundVoter(t, "5000000000")
	id := f.submit(t, f.voter, "1000000000")
	f.state.Governance.Proposals[id].YesPower = "not-an-amount"
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil {
		t.Fatal("invalid vote power was accepted")
	}
}

func TestGovernanceInvariantsRejectTimelockOnVotingProposal(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	f.state.Height = 10
	f.fundVoter(t, "5000000000")
	id := f.submit(t, f.voter, "1000000000")
	f.state.Governance.Proposals[id].TimelockEndHeight = 99
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil {
		t.Fatal("voting proposal with a timelock end was accepted")
	}
}

func TestGovernanceRejectsTransferToEscrow(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	st := f.state
	st.Height = 10
	sender := f.fundVoter(t, "5000000000")
	before := st.Liquid(GovernanceEscrowAddress())
	pub := f.voter.Public().(ed25519.PublicKey)
	tx := newTx(st, pub, TxTransfer, GovernanceEscrowAddress(), "1", st.Nonce(sender))
	signed := sign(t, f.voter, tx)

	if res := st.CheckTx(signed, st.LastBlockTime); res.Code != CodeNotAllowed {
		t.Fatalf("escrow transfer check code = %d, want %d", res.Code, CodeNotAllowed)
	}
	res, err := st.Execute(signed, st.LastBlockTime)
	if err != nil {
		t.Fatal(err)
	}
	if res.Code != CodeNotAllowed {
		t.Fatalf("escrow transfer execute code = %d, want %d", res.Code, CodeNotAllowed)
	}
	if got := st.Liquid(GovernanceEscrowAddress()); got != before {
		t.Fatalf("escrow balance changed from %s to %s", before, got)
	}
	if err := st.checkCommittedInvariantsWithApprovals(f.approvals); err != nil {
		t.Fatalf("invariants after rejected transfer: %v", err)
	}
}

func TestGovernanceRejectsClaimToEscrow(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	st := f.state
	founder := stakingTestKey(2)
	founderAddr := AddressFromPublicKey(founder.Public().(ed25519.PublicKey))
	blockTime := st.LastBlockTime + MonthSeconds
	tx := newTx(st, founder.Public().(ed25519.PublicKey), TxClaim, GovernanceEscrowAddress(), "1", st.Nonce(founderAddr))
	signed := sign(t, founder, tx)

	if res := st.CheckTx(signed, blockTime); res.Code != CodeNotAllowed {
		t.Fatalf("escrow claim check code = %d, want %d", res.Code, CodeNotAllowed)
	}
	res, err := st.Execute(signed, blockTime)
	if err != nil {
		t.Fatal(err)
	}
	if res.Code != CodeNotAllowed {
		t.Fatalf("escrow claim execute code = %d, want %d", res.Code, CodeNotAllowed)
	}
	if got := st.Liquid(GovernanceEscrowAddress()); got != "0" {
		t.Fatalf("escrow balance = %s, want 0", got)
	}
	if err := st.checkCommittedInvariantsWithApprovals(f.approvals); err != nil {
		t.Fatalf("invariants after rejected claim: %v", err)
	}
}

func TestGovernanceEscrowSurplusWouldHaltInvariants(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	st := f.state
	st.Height = 10
	f.fundVoter(t, "5000000000")
	f.submit(t, f.voter, "1000000000")
	escrow := st.ensureAccount(GovernanceEscrowAddress())
	escrow.Liquid = addAmount(escrow.Liquid, "1")
	err := st.checkCommittedInvariantsWithApprovals(f.approvals)
	if err == nil || !strings.Contains(err.Error(), "governance escrow account holds") {
		t.Fatalf("escrow surplus did not fail the invariant: %v", err)
	}
}

func TestGovernanceRejectsEscrowTreasury(t *testing.T) {
	params := testGovernanceParams(governance.DepositRefund)
	if _, err := newGovernanceApproval(testGovernanceDecision, params, GovernanceEscrowAddress()); err == nil {
		t.Fatal("approval accepted the escrow address as treasury")
	}

	paramsHash, err := GovernanceParamsHash(params)
	if err != nil {
		t.Fatal(err)
	}
	approvalHash, err := GovernanceApprovalHash(testGovernanceDecision, params, GovernanceEscrowAddress())
	if err != nil {
		t.Fatal(err)
	}
	approvals := map[string]GovernanceApproval{testGovernanceDecision: {
		DecisionID: testGovernanceDecision, ParamsSHA256: paramsHash,
		TreasuryAddress: GovernanceEscrowAddress(), ApprovalSHA256: approvalHash,
	}}
	g := &GovernanceGenesis{
		Enabled: true, Params: &params,
		Authorization:   &GovernanceAuthorization{DecisionID: testGovernanceDecision, ApprovalSHA256: approvalHash},
		TreasuryAddress: GovernanceEscrowAddress(),
	}
	if err := validateGovernanceGenesisWithApprovals(g, approvals); err == nil || !strings.Contains(err.Error(), "must not be the governance escrow address") {
		t.Fatalf("genesis accepted the escrow address as treasury: %v", err)
	}

	f := newGovernanceFixture(t, governance.DepositRefund)
	f.state.Governance.TreasuryAddress = GovernanceEscrowAddress()
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil || !strings.Contains(err.Error(), "must not be the governance escrow address") {
		t.Fatalf("invariants accepted the escrow address as treasury: %v", err)
	}
}

func TestGovernanceRejectsEscrowAllocation(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	for i := range f.genesis.Allocations {
		if f.genesis.Allocations[i].ID == "treasury" {
			f.genesis.Allocations[i].Address = GovernanceEscrowAddress()
		}
	}
	if err := ValidateAllocationSet(f.genesis.Allocations, f.genesis.GenesisTime, MonthSeconds); err == nil || !strings.Contains(err.Error(), "must not use the governance escrow address") {
		t.Fatalf("allocation set accepted the escrow address: %v", err)
	}
}

func TestGovernanceRejectsEscrowAllocationInCommittedState(t *testing.T) {
	f := newGovernanceFixture(t, governance.DepositRefund)
	f.state.Allocations["treasury"].Address = GovernanceEscrowAddress()
	if err := f.state.checkCommittedInvariantsWithApprovals(f.approvals); err == nil || !strings.Contains(err.Error(), "must not use the governance escrow address") {
		t.Fatalf("committed state accepted the escrow allocation address: %v", err)
	}
}
