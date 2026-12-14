// Package genesis builds and validates SVC devnet genesis documents.
//
// A genesis document can only be built for the local devnet profile. Testnet
// and mainnet genesis require founder approval and are not producible here.
package genesis

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

type Validator struct {
	Name      string
	PubKeyB64 string
	Power     int64
}

type Options struct {
	ChainID     string
	NetworkID   string
	GenesisTime time.Time
	Validators  []Validator
	Allocations []ledger.GenesisAllocation
	Staking     *ledger.StakingGenesis
}

func Build(opts Options) (*cmttypes.GenesisDoc, error) {
	if !strings.HasPrefix(opts.ChainID, "svc-local-") {
		return nil, fmt.Errorf("devnet chain_id %q must start with svc-local-; testnet and mainnet chain IDs require founder approval", opts.ChainID)
	}
	if opts.NetworkID == "" {
		return nil, fmt.Errorf("network_id is required")
	}
	if opts.GenesisTime.IsZero() {
		return nil, fmt.Errorf("genesis time is required")
	}
	stakingEnabled := opts.Staking != nil && opts.Staking.Params.Enabled
	if stakingEnabled && len(opts.Validators) != 0 {
		return nil, fmt.Errorf("staking genesis derives the validator set; do not also pass --validator or --validator-home")
	}
	// There is deliberately no fixed validator-count ceiling here. Admission is
	// bounded by the protocol parameters, the consensus engine's total voting
	// power limit and the host's resources, not by an arbitrary constant.
	if !stakingEnabled && len(opts.Validators) == 0 {
		return nil, fmt.Errorf("need at least one validator")
	}
	gs := ledger.GenesisState{
		SchemaVersion: ledger.SchemaVersion,
		Profile:       ledger.ProfileDevnet,
		ChainID:       opts.ChainID,
		NetworkID:     opts.NetworkID,
		Denom:         ledger.Denom,
		Decimals:      ledger.Decimals,
		MaxSupply:     ledger.MaxSupply,
		GenesisTime:   opts.GenesisTime.Unix(),
		Allocations:   opts.Allocations,
		Staking:       opts.Staking,
	}
	for i := range gs.Allocations {
		if gs.Allocations[i].Kind == ledger.KindVesting {
			gs.Allocations[i].StartTime = gs.GenesisTime
			gs.Allocations[i].IntervalSeconds = ledger.MonthSeconds
		}
	}
	if err := ledger.ValidateGenesis(&gs); err != nil {
		return nil, fmt.Errorf("invalid genesis: %w", err)
	}

	var validators []Validator
	if stakingEnabled {
		for _, sv := range gs.Staking.Validators {
			bonded := ledger.GenesisValidatorBonded(&sv)
			power, err := ledger.PowerForBonded(gs.Staking.Params, bonded)
			if err != nil {
				return nil, err
			}
			if power <= 0 {
				return nil, fmt.Errorf("staking validator %s has zero consensus power", sv.Moniker)
			}
			validators = append(validators, Validator{Name: sv.Moniker, PubKeyB64: sv.ConsensusPubKey, Power: power})
		}
	} else {
		validators = opts.Validators
	}
	if len(validators) == 0 {
		return nil, fmt.Errorf("need at least one validator")
	}
	vals := make([]cmttypes.GenesisValidator, 0, len(validators))
	for _, v := range validators {
		raw, err := base64.StdEncoding.DecodeString(v.PubKeyB64)
		if err != nil || len(raw) != cmted25519.PubKeySize {
			return nil, fmt.Errorf("validator %s has an invalid ed25519 public key", v.Name)
		}
		if v.Power <= 0 {
			return nil, fmt.Errorf("validator %s power must be positive", v.Name)
		}
		pub := cmted25519.PubKey(raw)
		vals = append(vals, cmttypes.GenesisValidator{
			Address: pub.Address(),
			PubKey:  pub,
			Power:   v.Power,
			Name:    v.Name,
		})
	}
	if err := checkValidatorSet(vals); err != nil {
		return nil, err
	}
	appState, err := json.Marshal(gs)
	if err != nil {
		return nil, err
	}
	doc := &cmttypes.GenesisDoc{
		GenesisTime:     opts.GenesisTime.UTC(),
		ChainID:         opts.ChainID,
		InitialHeight:   1,
		ConsensusParams: cmttypes.DefaultConsensusParams(),
		Validators:      vals,
		AppState:        appState,
	}
	if err := doc.ValidateAndComplete(); err != nil {
		return nil, err
	}
	return doc, nil
}

func Load(path string) (*cmttypes.GenesisDoc, error) {
	return cmttypes.GenesisDocFromFile(path)
}

func AppState(doc *cmttypes.GenesisDoc) (*ledger.GenesisState, error) {
	var gs ledger.GenesisState
	dec := json.NewDecoder(strings.NewReader(string(doc.AppState)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&gs); err != nil {
		return nil, fmt.Errorf("decode app_state: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing data after app_state")
	}
	return &gs, nil
}

func Validate(doc *cmttypes.GenesisDoc) error {
	if doc == nil {
		return fmt.Errorf("genesis document is nil")
	}
	if len(doc.Validators) == 0 {
		return fmt.Errorf("genesis has no validators")
	}
	if err := checkValidatorSet(doc.Validators); err != nil {
		return err
	}
	gs, err := AppState(doc)
	if err != nil {
		return err
	}
	if gs.ChainID != doc.ChainID {
		return fmt.Errorf("app_state chain_id %q does not match genesis chain_id %q", gs.ChainID, doc.ChainID)
	}
	if gs.GenesisTime != doc.GenesisTime.Unix() {
		return fmt.Errorf("app_state genesis_time %d does not match genesis document time %d", gs.GenesisTime, doc.GenesisTime.Unix())
	}
	if err := ledger.ValidateGenesis(gs); err != nil {
		return err
	}
	expected, err := ledger.GenesisConsensusPowers(gs)
	if err != nil {
		return err
	}
	if expected != nil {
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
	}
	return nil
}

// checkValidatorSet rejects a validator set CometBFT cannot use: a consensus
// key that appears twice, a validator that cannot vote, or a total voting power
// above the consensus maximum. CometBFT reports the overflow only when it
// builds the validator set at startup, and a duplicate key puts two entries on
// one address, so the operator-facing preflight has to catch both before keys
// and peers are set up. A non-positive power also defeats the overflow check
// itself: a negative entry lowers the running total, so a later validator can
// exceed the maximum without tripping it.
func checkValidatorSet(vals []cmttypes.GenesisValidator) error {
	seen := make(map[string]bool, len(vals))
	total := int64(0)
	for _, v := range vals {
		cons := fmt.Sprintf("%X", v.Address)
		if seen[cons] {
			return fmt.Errorf("genesis validator %s is duplicated", cons)
		}
		seen[cons] = true
		if v.Power <= 0 {
			return fmt.Errorf("genesis validator %s has non-positive voting power %d", cons, v.Power)
		}
		if v.Power > cmttypes.MaxTotalVotingPower-total {
			return fmt.Errorf("genesis total voting power exceeds the consensus maximum %d", int64(cmttypes.MaxTotalVotingPower))
		}
		total += v.Power
	}
	return nil
}

func FileSHA256(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
