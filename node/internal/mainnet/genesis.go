package mainnet

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

// BuildGenesis deterministically builds a mainnet genesis document from a
// complete manifest. It does not choose founder values and it does not
// activate the network.
func BuildGenesis(m *Manifest) (*cmttypes.GenesisDoc, error) {
	if err := Validate(m); err != nil {
		return nil, err
	}
	genesisTime, err := time.Parse(time.RFC3339, m.GenesisTime)
	if err != nil {
		return nil, fmt.Errorf("manifest genesis_time: %w", err)
	}
	allocations := append([]ledger.GenesisAllocation(nil), m.Allocations...)
	for i := range allocations {
		if allocations[i].Kind == ledger.KindVesting {
			allocations[i].StartTime = genesisTime.Unix()
		}
	}
	gs := ledger.GenesisState{
		SchemaVersion: ledger.SchemaVersion,
		Profile:       ledger.ProfileMainnet,
		ChainID:       m.ChainID,
		NetworkID:     m.NetworkID,
		Denom:         m.Denom,
		Decimals:      m.Decimals,
		MaxSupply:     m.MaxSupply,
		GenesisTime:   genesisTime.Unix(),
		Allocations:   allocations,
		Staking:       m.Staking,
		FeePolicy:     m.FeePolicy,
	}
	if err := ledger.ValidateGenesis(&gs); err != nil {
		return nil, fmt.Errorf("invalid mainnet genesis: %w", err)
	}
	if gs.Staking == nil || !gs.Staking.Params.Enabled {
		return nil, fmt.Errorf("mainnet genesis requires enabled staking")
	}

	names := make(map[string]string, len(m.Validators))
	for _, v := range m.Validators {
		cons, err := ledger.ConsensusAddressFromB64(v.ConsensusPubKey)
		if err != nil {
			return nil, fmt.Errorf("validator %s: %w", v.Name, err)
		}
		names[cons] = v.Name
	}
	vals := make([]cmttypes.GenesisValidator, 0, len(gs.Staking.Validators))
	for i := range gs.Staking.Validators {
		sv := &gs.Staking.Validators[i]
		cons, err := ledger.ConsensusAddressFromB64(sv.ConsensusPubKey)
		if err != nil {
			return nil, err
		}
		power, err := ledger.PowerForBonded(gs.Staking.Params, ledger.GenesisValidatorBonded(sv))
		if err != nil {
			return nil, err
		}
		if power <= 0 {
			return nil, fmt.Errorf("staking validator %s has zero consensus power", sv.Moniker)
		}
		raw, err := base64.StdEncoding.DecodeString(sv.ConsensusPubKey)
		if err != nil || len(raw) != cmted25519.PubKeySize {
			return nil, fmt.Errorf("staking validator %s has an invalid ed25519 public key", sv.Moniker)
		}
		pub := cmted25519.PubKey(raw)
		vals = append(vals, cmttypes.GenesisValidator{
			Address: pub.Address(),
			PubKey:  pub,
			Power:   power,
			Name:    names[cons],
		})
	}
	sort.Slice(vals, func(i, j int) bool {
		return fmt.Sprintf("%X", vals[i].Address) < fmt.Sprintf("%X", vals[j].Address)
	})
	appState, err := json.Marshal(gs)
	if err != nil {
		return nil, err
	}
	doc := &cmttypes.GenesisDoc{
		GenesisTime:     genesisTime.UTC(),
		ChainID:         m.ChainID,
		InitialHeight:   1,
		ConsensusParams: EffectiveConsensusParams(m).ToCometBFT(),
		Validators:      vals,
		AppState:        appState,
	}
	if err := doc.ValidateAndComplete(); err != nil {
		return nil, err
	}
	if err := ValidateGenesisDoc(m, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// WriteGenesis writes the deterministic genesis and its SHA-256 sidecar.
func WriteGenesis(m *Manifest, path string) (string, error) {
	doc, err := BuildGenesis(m)
	if err != nil {
		return "", err
	}
	if err := doc.SaveAs(path); err != nil {
		return "", err
	}
	sum, err := genesis.FileSHA256(path)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path+".sha256", []byte(sum+"\n"), 0o644); err != nil {
		return "", err
	}
	return sum, nil
}
