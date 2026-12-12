package mainnet

import (
	"fmt"
	"reflect"
	"time"

	cmttypes "github.com/cometbft/cometbft/types"
)

// ConsensusParams is the genesis-bound subset of CometBFT consensus
// parameters. Timeouts are node-local configuration and are not part of the
// consensus params; they are intentionally not claimed as bound here.
type ConsensusParams struct {
	BlockMaxBytes                 int64    `json:"block_max_bytes"`
	BlockMaxGas                   int64    `json:"block_max_gas"`
	EvidenceMaxAgeNumBlocks       int64    `json:"evidence_max_age_num_blocks"`
	EvidenceMaxAgeDurationSeconds int64    `json:"evidence_max_age_duration_seconds"`
	EvidenceMaxBytes              int64    `json:"evidence_max_bytes"`
	ValidatorPubKeyTypes          []string `json:"validator_pubkey_types"`
	VoteExtensionsEnableHeight    int64    `json:"vote_extensions_enable_height"`
}

// DefaultConsensusParams uses the CometBFT v0.38 defaults, which are the
// documented, widely exercised values. They are technical defaults, not
// economic policy, and can be overridden explicitly in the manifest.
func DefaultConsensusParams() ConsensusParams {
	return ConsensusParams{
		BlockMaxBytes:                 22020096,
		BlockMaxGas:                   -1,
		EvidenceMaxAgeNumBlocks:       100000,
		EvidenceMaxAgeDurationSeconds: int64((48 * time.Hour) / time.Second),
		EvidenceMaxBytes:              1048576,
		ValidatorPubKeyTypes:          []string{cmttypes.ABCIPubKeyTypeEd25519},
		VoteExtensionsEnableHeight:    0,
	}
}

func (p ConsensusParams) Validate() error {
	if p.BlockMaxBytes < 1<<20 || p.BlockMaxBytes > 32<<20 {
		return fmt.Errorf("block_max_bytes must be between 1 MiB and 32 MiB")
	}
	if p.BlockMaxGas != -1 && p.BlockMaxGas <= 0 {
		return fmt.Errorf("block_max_gas must be -1 or positive")
	}
	if p.EvidenceMaxAgeNumBlocks <= 0 || p.EvidenceMaxAgeNumBlocks > 10_000_000 {
		return fmt.Errorf("evidence_max_age_num_blocks must be positive and at most 10000000")
	}
	if p.EvidenceMaxAgeDurationSeconds < int64(time.Hour/time.Second) || p.EvidenceMaxAgeDurationSeconds > int64((7*24*time.Hour)/time.Second) {
		return fmt.Errorf("evidence_max_age_duration_seconds must be between 1h and 7d")
	}
	if p.EvidenceMaxBytes < 1 || p.EvidenceMaxBytes > 4<<20 {
		return fmt.Errorf("evidence_max_bytes must be between 1 and 4 MiB")
	}
	if !reflect.DeepEqual(p.ValidatorPubKeyTypes, []string{cmttypes.ABCIPubKeyTypeEd25519}) {
		return fmt.Errorf("validator_pubkey_types must be exactly [%q]", cmttypes.ABCIPubKeyTypeEd25519)
	}
	if p.VoteExtensionsEnableHeight != 0 {
		return fmt.Errorf("vote_extensions_enable_height must be 0 for this release")
	}
	return nil
}

func (p ConsensusParams) ToCometBFT() *cmttypes.ConsensusParams {
	return &cmttypes.ConsensusParams{
		Block: cmttypes.BlockParams{
			MaxBytes: p.BlockMaxBytes,
			MaxGas:   p.BlockMaxGas,
		},
		Evidence: cmttypes.EvidenceParams{
			MaxAgeNumBlocks: p.EvidenceMaxAgeNumBlocks,
			MaxAgeDuration:  time.Duration(p.EvidenceMaxAgeDurationSeconds) * time.Second,
			MaxBytes:        p.EvidenceMaxBytes,
		},
		Validator: cmttypes.ValidatorParams{PubKeyTypes: append([]string(nil), p.ValidatorPubKeyTypes...)},
		Version:   cmttypes.DefaultVersionParams(),
		ABCI:      cmttypes.ABCIParams{VoteExtensionsEnableHeight: p.VoteExtensionsEnableHeight},
	}
}

func EffectiveConsensusParams(m *Manifest) ConsensusParams {
	if m != nil && m.ConsensusParams != nil {
		return *m.ConsensusParams
	}
	return DefaultConsensusParams()
}
