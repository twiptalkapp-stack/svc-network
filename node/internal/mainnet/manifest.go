// Package mainnet validates a future SVC mainnet manifest. It never produces a
// live genesis, chain ID or activation. Every production value is a founder
// decision, and a template full of placeholders fails validation by design.
package mainnet

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/url"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

const SchemaVersion = 1

type Manifest struct {
	SchemaVersion   int                        `json:"schema_version"`
	Profile         string                     `json:"profile"`
	ChainID         string                     `json:"chain_id"`
	NetworkID       string                     `json:"network_id"`
	GenesisTime     string                     `json:"genesis_time"`
	Denom           string                     `json:"denom"`
	Decimals        int                        `json:"decimals"`
	MaxSupply       string                     `json:"max_supply"`
	Allocations     []ledger.GenesisAllocation `json:"allocations"`
	Staking         *ledger.StakingGenesis     `json:"staking"`
	FeePolicy       *ledger.FeePolicy          `json:"fee_policy"`
	ConsensusParams *ConsensusParams           `json:"consensus_params,omitempty"`
	Validators      []Validator                `json:"validators"`
	Seeds           []string                   `json:"seeds"`
	PersistentPeers []string                   `json:"persistent_peers"`
	Governance      Governance                 `json:"governance"`
	Activation      Activation                 `json:"activation"`
	Authorization   *Authorization             `json:"authorization,omitempty"`
}

type Validator struct {
	Name            string `json:"name"`
	Operator        string `json:"operator"`
	ConsensusPubKey string `json:"consensus_pubkey"`
	Signer          Signer `json:"signer"`
}

type Signer struct {
	Mode              string `json:"mode"`
	Endpoint          string `json:"endpoint"`
	ExternalWatermark bool   `json:"external_watermark"`
	Command           string `json:"command,omitempty"`
}

type Governance struct {
	DecisionID string `json:"decision_id"`
	Authority  string `json:"authority"`
	Model      string `json:"model"`
}

type Activation struct {
	DecisionID string `json:"decision_id"`
	ApprovedAt string `json:"approved_at"`
	Notes      string `json:"notes"`
}

type Authorization struct {
	DecisionID string      `json:"decision_id"`
	Signatures []Signature `json:"signatures"`
}

type Signature struct {
	KeyID     string `json:"key_id"`
	Signature string `json:"signature"`
}

// Report is non-secret evidence from a manifest assessment.
type Report struct {
	OK                    bool     `json:"ok"`
	Digest                string   `json:"digest"`
	ChainID               string   `json:"chain_id"`
	NetworkID             string   `json:"network_id"`
	GenesisTime           string   `json:"genesis_time"`
	ValidatorCount        int      `json:"validator_count"`
	StakingEnabled        bool     `json:"staking_enabled"`
	AllocationSum         string   `json:"allocation_sum"`
	AuthorizationVerified bool     `json:"authorization_verified"`
	Blockers              []string `json:"blockers"`
}

func Decode(r io.Reader) (*Manifest, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("decode mainnet manifest: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing data after mainnet manifest")
	}
	return &m, nil
}

var placeholderTokens = []string{"required", "placeholder", "changeme", "change_me", "tbd", "todo", "xxx", "replace_me"}

func placeholder(field, value string) error {
	v := strings.TrimSpace(value)
	if v == "" {
		return fmt.Errorf("%s is required", field)
	}
	lower := strings.ToLower(v)
	for _, tok := range placeholderTokens {
		if strings.Contains(lower, tok) {
			return fmt.Errorf("%s still contains the placeholder %q", field, tok)
		}
	}
	if strings.ContainsAny(v, "<>") {
		return fmt.Errorf("%s still contains a template marker", field)
	}
	return nil
}

// Validate rejects a manifest that is not complete, internally consistent, or
// compatible with the approved economics. It does not decide any production
// value.
func Validate(m *Manifest) error {
	if m == nil {
		return fmt.Errorf("mainnet manifest is nil")
	}
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported manifest schema_version %d", m.SchemaVersion)
	}
	if m.Profile != "mainnet" {
		return fmt.Errorf("manifest profile must be \"mainnet\", got %q", m.Profile)
	}
	if err := placeholder("chain_id", m.ChainID); err != nil {
		return err
	}
	if strings.HasPrefix(m.ChainID, "svc-local-") || strings.Contains(strings.ToLower(m.ChainID), "testnet") {
		return fmt.Errorf("chain_id %q looks like a devnet or testnet identity", m.ChainID)
	}
	if err := placeholder("network_id", m.NetworkID); err != nil {
		return err
	}
	if strings.HasPrefix(m.NetworkID, "svc-local-") || strings.Contains(strings.ToLower(m.NetworkID), "testnet") {
		return fmt.Errorf("network_id %q looks like a devnet or testnet identity", m.NetworkID)
	}
	genesisTime, err := time.Parse(time.RFC3339, m.GenesisTime)
	if err != nil {
		return fmt.Errorf("genesis_time must be RFC3339: %w", err)
	}
	if genesisTime.Unix() <= 0 {
		return fmt.Errorf("genesis_time must be after the Unix epoch")
	}
	if m.Denom != ledger.Denom || m.Decimals != ledger.Decimals {
		return fmt.Errorf("denom must be %s with %d decimals", ledger.Denom, ledger.Decimals)
	}
	if m.MaxSupply != ledger.MaxSupply {
		return fmt.Errorf("max_supply must be %s base units (10,000,000,000 SVC)", ledger.MaxSupply)
	}
	if err := ledger.ValidateAllocationSet(m.Allocations, genesisTime.Unix(), 0); err != nil {
		return fmt.Errorf("invalid allocations: %w", err)
	}
	if err := validateVestingCadence(m.Allocations); err != nil {
		return err
	}
	if m.Staking == nil {
		return fmt.Errorf("staking genesis is required for a mainnet candidate; PoS parameters are a founder decision")
	}
	if err := ledger.ValidateStakingGenesis(m.Staking, m.Allocations); err != nil {
		return fmt.Errorf("invalid staking genesis: %w", err)
	}
	if m.FeePolicy == nil {
		return fmt.Errorf("fee_policy is required for a mainnet candidate")
	}
	if err := m.FeePolicy.Validate(); err != nil {
		return fmt.Errorf("invalid fee_policy: %w", err)
	}
	if err := EffectiveConsensusParams(m).Validate(); err != nil {
		return fmt.Errorf("invalid consensus_params: %w", err)
	}
	if err := validateValidators(m); err != nil {
		return err
	}
	if err := validatePeers(m); err != nil {
		return err
	}
	if err := placeholder("governance.decision_id", m.Governance.DecisionID); err != nil {
		return err
	}
	if err := placeholder("governance.authority", m.Governance.Authority); err != nil {
		return err
	}
	if err := placeholder("governance.model", m.Governance.Model); err != nil {
		return err
	}
	if err := placeholder("activation.decision_id", m.Activation.DecisionID); err != nil {
		return err
	}
	if err := placeholder("activation.notes", m.Activation.Notes); err != nil {
		return err
	}
	approvedAt, err := time.Parse(time.RFC3339, m.Activation.ApprovedAt)
	if err != nil {
		return fmt.Errorf("activation.approved_at must be RFC3339: %w", err)
	}
	if approvedAt.Unix() <= 0 {
		return fmt.Errorf("activation.approved_at must be after the Unix epoch")
	}
	if approvedAt.After(genesisTime) {
		return fmt.Errorf("activation.approved_at %s must not be after genesis_time %s", m.Activation.ApprovedAt, m.GenesisTime)
	}
	if m.Authorization != nil {
		if err := placeholder("authorization.decision_id", m.Authorization.DecisionID); err != nil {
			return err
		}
		if m.Authorization.DecisionID != m.Activation.DecisionID {
			return fmt.Errorf("authorization.decision_id does not match activation.decision_id")
		}
	}
	return nil
}

const (
	minVestingMonthSeconds = 28 * 24 * 60 * 60
	maxVestingMonthSeconds = 31 * 24 * 60 * 60
)

// validateVestingCadence rejects intervals that cannot represent the approved
// monthly tranche schedule. The exact month length remains a founder decision;
// the devnet uses 30 days and Assess reports any other value as an advisory.
func validateVestingCadence(allocs []ledger.GenesisAllocation) error {
	for _, a := range allocs {
		if a.Kind != ledger.KindVesting {
			continue
		}
		if a.IntervalSeconds < minVestingMonthSeconds || a.IntervalSeconds > maxVestingMonthSeconds {
			return fmt.Errorf("allocation %s vesting interval %d seconds is outside the 28-31 day monthly cadence; the exact production month rule is a founder decision", a.ID, a.IntervalSeconds)
		}
	}
	return nil
}

func validateValidators(m *Manifest) error {
	if len(m.Validators) == 0 {
		return fmt.Errorf("at least one validator is required")
	}
	seenKey := map[string]bool{}
	seenOperator := map[string]bool{}
	for i, v := range m.Validators {
		prefix := fmt.Sprintf("validators[%d]", i)
		if err := placeholder(prefix+".name", v.Name); err != nil {
			return err
		}
		if err := placeholder(prefix+".operator", v.Operator); err != nil {
			return err
		}
		if !ledger.ValidAddress(v.Operator) {
			return fmt.Errorf("%s.operator %q is not a valid SVC address", prefix, v.Operator)
		}
		if seenOperator[v.Operator] {
			return fmt.Errorf("%s reuses operator %s", prefix, v.Operator)
		}
		seenOperator[v.Operator] = true
		cons, err := ledger.ConsensusAddressFromB64(v.ConsensusPubKey)
		if err != nil {
			return fmt.Errorf("%s.consensus_pubkey is not a base64 ed25519 public key", prefix)
		}
		if seenKey[cons] {
			return fmt.Errorf("%s reuses a consensus public key", prefix)
		}
		seenKey[cons] = true
		switch v.Signer.Mode {
		case "hsm", "remote", "tpm", "kms":
		default:
			return fmt.Errorf("%s.signer.mode must be hsm, remote, tpm or kms; the file signer is dev-only", prefix)
		}
		if !v.Signer.ExternalWatermark {
			return fmt.Errorf("%s.signer.external_watermark must be true; a signer without an independent watermark cannot detect a restored snapshot", prefix)
		}
		if err := placeholder(prefix+".signer.endpoint", v.Signer.Endpoint); err != nil {
			return err
		}
		if v.Signer.Mode == "remote" {
			u, err := url.Parse(v.Signer.Endpoint)
			if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
				return fmt.Errorf("%s.signer.endpoint must be a bare https URL without credentials", prefix)
			}
			if ip := net.ParseIP(u.Hostname()); ip != nil && (ip.IsLoopback() || ip.IsUnspecified()) {
				return fmt.Errorf("%s.signer.endpoint must not be loopback or unspecified", prefix)
			}
			if strings.EqualFold(u.Hostname(), "localhost") {
				return fmt.Errorf("%s.signer.endpoint must not be localhost", prefix)
			}
		}
		if v.Signer.Command != "" {
			if err := placeholder(prefix+".signer.command", v.Signer.Command); err != nil {
				return err
			}
			if !filepath.IsAbs(v.Signer.Command) {
				return fmt.Errorf("%s.signer.command must be an absolute path", prefix)
			}
		}
	}
	if m.Staking.Params.Enabled {
		if len(m.Staking.Validators) != len(m.Validators) {
			return fmt.Errorf("staking genesis has %d validators but the manifest lists %d", len(m.Staking.Validators), len(m.Validators))
		}
		stakingKeys := map[string]ledger.GenesisValidator{}
		for _, sv := range m.Staking.Validators {
			cons, err := ledger.ConsensusAddressFromB64(sv.ConsensusPubKey)
			if err != nil {
				return fmt.Errorf("staking validator %s: %w", sv.Moniker, err)
			}
			if _, ok := stakingKeys[cons]; ok {
				return fmt.Errorf("staking validator %s reuses a consensus public key", sv.Moniker)
			}
			stakingKeys[cons] = sv
		}
		for _, v := range m.Validators {
			cons, _ := ledger.ConsensusAddressFromB64(v.ConsensusPubKey)
			sv, ok := stakingKeys[cons]
			if !ok {
				return fmt.Errorf("staking validator %s is missing from the manifest validator list", v.Name)
			}
			if sv.Operator != v.Operator {
				return fmt.Errorf("validator %s operator %s does not match staking genesis operator %s", v.Name, v.Operator, sv.Operator)
			}
		}
	}
	return nil
}

func validatePeers(m *Manifest) error {
	total := 0
	for _, group := range []struct {
		name   string
		values []string
	}{{"seeds", m.Seeds}, {"persistent_peers", m.PersistentPeers}} {
		for i, p := range group.values {
			if err := validatePeer(p); err != nil {
				return fmt.Errorf("%s[%d]: %w", group.name, i, err)
			}
			total++
		}
	}
	if total == 0 && len(m.Validators) > 1 {
		return fmt.Errorf("seeds or persistent_peers are required when more than one validator is listed")
	}
	return nil
}

func validatePeer(p string) error {
	at := strings.LastIndex(p, "@")
	if at <= 0 || at == len(p)-1 {
		return fmt.Errorf("peer %q must be nodeid@host:port", p)
	}
	id := p[:at]
	if len(id) != 40 {
		return fmt.Errorf("peer node ID must be 40 hex characters")
	}
	if _, err := hex.DecodeString(id); err != nil {
		return fmt.Errorf("peer node ID is not hex")
	}
	host, portText, err := net.SplitHostPort(p[at+1:])
	if err != nil {
		return fmt.Errorf("peer address: %w", err)
	}
	if strings.TrimSpace(host) == "" {
		return fmt.Errorf("peer host is empty")
	}
	if isLoopbackOrUnspecified(host) {
		return fmt.Errorf("peer %q is a loopback or unspecified address", host)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("peer port %q is invalid", portText)
	}
	return nil
}

func isLoopbackOrUnspecified(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" || h == "localhost.localdomain" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

// ValidateGenesisDoc binds a candidate genesis document to an approved
// manifest. It checks the same approved economics as Validate and then requires
// the genesis app_state, allocation set, staking state and validator set to
// match the manifest exactly. It does not enable mainnet startup.
func ValidateGenesisDoc(m *Manifest, doc *cmttypes.GenesisDoc) error {
	if err := Validate(m); err != nil {
		return err
	}
	if doc == nil {
		return fmt.Errorf("genesis document is nil")
	}
	if doc.InitialHeight != 1 {
		return fmt.Errorf("genesis initial_height must be 1, found %d", doc.InitialHeight)
	}
	if doc.ChainID != m.ChainID {
		return fmt.Errorf("genesis chain_id %q does not match manifest chain_id %q", doc.ChainID, m.ChainID)
	}
	genesisTime, err := time.Parse(time.RFC3339, m.GenesisTime)
	if err != nil {
		return fmt.Errorf("manifest genesis_time: %w", err)
	}
	if doc.GenesisTime.Unix() != genesisTime.Unix() {
		return fmt.Errorf("genesis time %s does not match manifest genesis_time %s", doc.GenesisTime.UTC().Format(time.RFC3339), m.GenesisTime)
	}
	dec := json.NewDecoder(bytes.NewReader(doc.AppState))
	dec.DisallowUnknownFields()
	var gs ledger.GenesisState
	if err := dec.Decode(&gs); err != nil {
		return fmt.Errorf("decode genesis app_state: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("unexpected trailing data after genesis app_state")
	}
	if gs.SchemaVersion != ledger.SchemaVersion {
		return fmt.Errorf("genesis app_state schema_version %d does not match %d", gs.SchemaVersion, ledger.SchemaVersion)
	}
	if gs.Profile != "mainnet" {
		return fmt.Errorf("genesis app_state profile %q is not mainnet", gs.Profile)
	}
	if gs.ChainID != m.ChainID || gs.NetworkID != m.NetworkID {
		return fmt.Errorf("genesis chain_id/network_id do not match the manifest")
	}
	if gs.GenesisTime != genesisTime.Unix() {
		return fmt.Errorf("genesis app_state genesis_time_unix %d does not match manifest %d", gs.GenesisTime, genesisTime.Unix())
	}
	if gs.Denom != m.Denom || gs.Decimals != m.Decimals || gs.MaxSupply != m.MaxSupply {
		return fmt.Errorf("genesis denom, decimals or max_supply do not match the manifest")
	}
	if err := ledger.ValidateGenesisEconomics(&gs); err != nil {
		return fmt.Errorf("invalid genesis economics: %w", err)
	}
	if !sameAllocations(gs.Allocations, m.Allocations) {
		return fmt.Errorf("genesis allocations do not match the manifest allocations")
	}
	if !reflect.DeepEqual(gs.Staking, m.Staking) {
		return fmt.Errorf("genesis staking state does not match the manifest staking state")
	}
	if !reflect.DeepEqual(gs.FeePolicy, m.FeePolicy) {
		return fmt.Errorf("genesis fee_policy does not match the manifest fee_policy")
	}
	if !reflect.DeepEqual(doc.ConsensusParams, EffectiveConsensusParams(m).ToCometBFT()) {
		return fmt.Errorf("genesis consensus_params do not match the manifest consensus_params")
	}
	return validateGenesisValidators(m, doc)
}

func sameAllocations(a, b []ledger.GenesisAllocation) bool {
	left := append([]ledger.GenesisAllocation(nil), a...)
	right := append([]ledger.GenesisAllocation(nil), b...)
	sort.Slice(left, func(i, j int) bool { return left[i].ID < left[j].ID })
	sort.Slice(right, func(i, j int) bool { return right[i].ID < right[j].ID })
	return reflect.DeepEqual(left, right)
}

func validateGenesisValidators(m *Manifest, doc *cmttypes.GenesisDoc) error {
	if m.Staking == nil || !m.Staking.Params.Enabled {
		return fmt.Errorf("mainnet genesis requires enabled staking")
	}
	expected := map[string]int64{}
	for i := range m.Staking.Validators {
		sv := &m.Staking.Validators[i]
		power, err := ledger.PowerForBonded(m.Staking.Params, ledger.GenesisValidatorBonded(sv))
		if err != nil {
			return err
		}
		cons, err := ledger.ConsensusAddressFromB64(sv.ConsensusPubKey)
		if err != nil {
			return err
		}
		expected[cons] = power
	}
	if len(doc.Validators) != len(expected) {
		return fmt.Errorf("genesis has %d validators but staking genesis defines %d", len(doc.Validators), len(expected))
	}
	seen := map[string]bool{}
	for _, v := range doc.Validators {
		cons := fmt.Sprintf("%X", v.Address)
		want, ok := expected[cons]
		if !ok {
			return fmt.Errorf("genesis validator %s is not in the staking genesis", cons)
		}
		if seen[cons] {
			return fmt.Errorf("genesis validator %s is duplicated", cons)
		}
		seen[cons] = true
		if v.Power != want {
			return fmt.Errorf("genesis validator %s power %d does not match staking power %d", cons, v.Power, want)
		}
	}
	for cons := range expected {
		if !seen[cons] {
			return fmt.Errorf("genesis is missing staking validator %s", cons)
		}
	}
	return nil
}

// Digest returns a deterministic SHA-256 over the manifest without the
// authorization envelope. Founders sign this digest out of band.
func Digest(m *Manifest) (string, error) {
	if m == nil {
		return "", fmt.Errorf("mainnet manifest is nil")
	}
	clone := *m
	clone.Authorization = nil
	effective := EffectiveConsensusParams(m)
	clone.ConsensusParams = &effective
	b, err := json.Marshal(clone)
	if err != nil {
		return "", err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return "", err
	}
	canonical, err := json.Marshal(generic)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write([]byte("svc-mainnet-manifest-v1\n"))
	h.Write(canonical)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Assess validates the manifest and records gates that a schema cannot decide.
// Authorization signatures are treated as unverified.
func Assess(m *Manifest, now time.Time) (*Report, error) {
	return AssessWithAuthorization(m, now, false)
}

// AssessWithAuthorization is Assess with an explicit statement that the
// attached founder authorization already passed VerifyAuthorization.
func AssessWithAuthorization(m *Manifest, now time.Time, authorizationVerified bool) (*Report, error) {
	if err := Validate(m); err != nil {
		return nil, err
	}
	digest, err := Digest(m)
	if err != nil {
		return nil, err
	}
	sum := new(big.Int)
	for _, a := range m.Allocations {
		n, ok := new(big.Int).SetString(a.Total, 10)
		if !ok {
			return nil, fmt.Errorf("allocation %s total is not numeric", a.ID)
		}
		sum.Add(sum, n)
	}
	genesisTime, _ := time.Parse(time.RFC3339, m.GenesisTime)
	approvedAt, _ := time.Parse(time.RFC3339, m.Activation.ApprovedAt)
	r := &Report{
		OK: true, Digest: digest, ChainID: m.ChainID, NetworkID: m.NetworkID,
		GenesisTime: m.GenesisTime, ValidatorCount: len(m.Validators),
		StakingEnabled: m.Staking.Params.Enabled, AllocationSum: sum.String(),
		AuthorizationVerified: authorizationVerified,
	}
	if len(m.Validators) < 4 {
		r.Blockers = append(r.Blockers, "fewer than four validators cannot tolerate one faulty validator; the six-validator physical test is still required")
	}
	if len(m.Seeds) == 0 && len(m.PersistentPeers) == 0 {
		r.Blockers = append(r.Blockers, "no seeds or persistent peers are configured")
	}
	if !m.Staking.Params.Enabled {
		r.Blockers = append(r.Blockers, "staking is disabled in the genesis candidate")
	}
	if genesisTime.Before(now) {
		r.Blockers = append(r.Blockers, "genesis_time is in the past relative to the verification clock")
	}
	if approvedAt.After(now) {
		r.Blockers = append(r.Blockers, "activation.approved_at is in the future relative to the verification clock")
	}
	for _, a := range m.Allocations {
		if a.Kind == ledger.KindVesting && a.IntervalSeconds != ledger.MonthSeconds {
			r.Blockers = append(r.Blockers, fmt.Sprintf("allocation %s uses a %d second vesting interval; the production month rule is a founder decision", a.ID, a.IntervalSeconds))
		}
	}
	if m.Authorization == nil {
		r.Blockers = append(r.Blockers, "no signed founder authorization is attached; activation remains blocked")
	} else if !authorizationVerified {
		r.Blockers = append(r.Blockers, "authorization signatures were not verified; run verify-authorization with the approved trust set")
	}
	r.Blockers = append(r.Blockers, "signer modes are declarations only; HSM or remote-signer hardware must be independently verified")
	r.Blockers = append(r.Blockers, "independent security review and the physical six-validator test are external gates")
	if len(r.Blockers) > 0 {
		r.OK = false
	}
	return r, nil
}
