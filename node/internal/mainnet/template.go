package mainnet

import (
	"strconv"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

// Template returns a conspicuous placeholder manifest. It intentionally fails
// Validate until every founder decision is filled in.
func Template() *Manifest {
	validators := make([]Validator, 0, 6)
	for i := 1; i <= 6; i++ {
		validators = append(validators, Validator{
			Name:            "REQUIRED_VALIDATOR_NAME_" + strconv.Itoa(i),
			Operator:        "REQUIRED_VALIDATOR_OPERATOR_ADDRESS_" + strconv.Itoa(i),
			ConsensusPubKey: "REQUIRED_BASE64_ED25519_CONSENSUS_PUBKEY_" + strconv.Itoa(i),
			Signer: Signer{
				Mode:     "REQUIRED_hsm_or_remote",
				Endpoint: "REQUIRED_SIGNER_ENDPOINT_" + strconv.Itoa(i),
			},
		})
	}
	consensus := DefaultConsensusParams()
	return &Manifest{
		SchemaVersion: SchemaVersion,
		Profile:       "mainnet",
		ChainID:       "REQUIRED_MAINNET_CHAIN_ID",
		NetworkID:     "REQUIRED_MAINNET_NETWORK_ID",
		GenesisTime:   "REQUIRED_RFC3339_GENESIS_TIME",
		Denom:         ledger.Denom,
		Decimals:      ledger.Decimals,
		MaxSupply:     ledger.MaxSupply,
		Allocations: []ledger.GenesisAllocation{
			{ID: "treasury", Address: "REQUIRED_TREASURY_ADDRESS", Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
			{ID: "founder", Address: "REQUIRED_FOUNDER_ADDRESS", Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches},
			{ID: "founders", Address: "REQUIRED_FOUNDERS_ADDRESS", Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches},
			{ID: "participation", Address: "REQUIRED_PARTICIPATION_ADDRESS", Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
		},
		Staking: &ledger.StakingGenesis{
			Params: ledger.StakingParams{
				Enabled:               true,
				MinSelfBond:           "REQUIRED_MIN_SELF_BOND",
				MinDelegation:         "REQUIRED_MIN_DELEGATION",
				MaxValidators:         0,
				MinCommissionBps:      0,
				MaxCommissionBps:      0,
				EpochBlocks:           0,
				UnbondingSeconds:      0,
				PowerScale:            "REQUIRED_POWER_SCALE",
				SlashDoubleSignBps:    0,
				SlashDowntimeBps:      0,
				JailSeconds:           0,
				DowntimeWindowBlocks:  0,
				MaxDowntimeBlocks:     0,
				SlashDestination:      "REQUIRED_burn_or_treasury_address",
				EvidenceMaxAgeSeconds: 0,
			},
		},
		Validators:      validators,
		Seeds:           []string{"REQUIRED_SEED_NODE_ID@REQUIRED_SEED_HOST:26656"},
		PersistentPeers: []string{},
		FeePolicy:       &ledger.FeePolicy{MinFee: "REQUIRED_MIN_FEE", Destination: ledger.FeeDestinationTreasury},
		ConsensusParams: &consensus,
		Governance: Governance{
			DecisionID: "REQUIRED_GOVERNANCE_DECISION_ID",
			Authority:  "REQUIRED_GOVERNANCE_AUTHORITY",
			Model:      "REQUIRED_GOVERNANCE_MODEL",
		},
		Activation: Activation{
			DecisionID: "REQUIRED_ACTIVATION_DECISION_ID",
			ApprovedAt: "REQUIRED_RFC3339_APPROVED_AT",
			Notes:      "REQUIRED_ACTIVATION_NOTES",
		},
	}
}

func itoa(i int) string {
	return string(rune('0' + i))
}
