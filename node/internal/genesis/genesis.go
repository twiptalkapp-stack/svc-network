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
	if len(opts.Validators) == 0 || len(opts.Validators) > 100 {
		return nil, fmt.Errorf("need between 1 and 100 validators, got %d", len(opts.Validators))
	}
	vals := make([]cmttypes.GenesisValidator, 0, len(opts.Validators))
	seenKeys := map[string]bool{}
	for _, v := range opts.Validators {
		if seenKeys[v.PubKeyB64] {
			return nil, fmt.Errorf("validator %s reuses a public key", v.Name)
		}
		seenKeys[v.PubKeyB64] = true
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
	}
	for i := range gs.Allocations {
		if gs.Allocations[i].Kind == ledger.KindVesting {
			gs.Allocations[i].StartTime = gs.GenesisTime
			gs.Allocations[i].IntervalSeconds = ledger.MonthSeconds
		}
	}
	if err := ledger.ValidateGenesis(&gs); err != nil {
		return nil, fmt.Errorf("invalid allocations: %w", err)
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
	return &gs, nil
}

func Validate(doc *cmttypes.GenesisDoc) error {
	if doc == nil {
		return fmt.Errorf("genesis document is nil")
	}
	if len(doc.Validators) == 0 {
		return fmt.Errorf("genesis has no validators")
	}
	gs, err := AppState(doc)
	if err != nil {
		return err
	}
	if gs.ChainID != doc.ChainID {
		return fmt.Errorf("app_state chain_id %q does not match genesis chain_id %q", gs.ChainID, doc.ChainID)
	}
	if err := ledger.ValidateGenesis(gs); err != nil {
		return err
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
