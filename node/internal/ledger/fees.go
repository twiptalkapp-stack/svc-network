package ledger

import (
	"fmt"
	"strings"
)

// FeeDestinationTreasury credits the flat transaction fee to the treasury
// allocation address. It preserves the fixed supply; burning is deliberately
// not supported in this build because it changes the monetary policy.
const FeeDestinationTreasury = "treasury"

// FeePolicy is the explicit transaction fee schedule in genesis. MinFee is a
// flat base-unit amount per transaction. The amount is an economic input; the
// code only enforces it.
type FeePolicy struct {
	MinFee      string `json:"min_fee"`
	Destination string `json:"destination"`
}

func (p *FeePolicy) Validate() error {
	if p == nil {
		return nil
	}
	if _, err := parseAmount(p.MinFee); err != nil {
		return fmt.Errorf("min_fee: %w", err)
	}
	if isZeroAmount(p.MinFee) {
		return fmt.Errorf("min_fee must be positive")
	}
	if p.Destination != FeeDestinationTreasury {
		return fmt.Errorf("destination %q is not supported; use %q", p.Destination, FeeDestinationTreasury)
	}
	return nil
}

// RequiredFee returns the minimum fee for a transaction, or "0" for a network
// without a fee policy.
func (s *State) RequiredFee() string {
	if s.FeePolicy == nil {
		return "0"
	}
	return s.FeePolicy.MinFee
}

func (s *State) TreasuryAddress() string {
	if s.Allocations == nil {
		return ""
	}
	if a := s.Allocations["treasury"]; a != nil {
		return a.Address
	}
	return ""
}

// ValidateProfileIdentity binds a profile to its chain and network IDs. Mainnet
// must not reuse local, devnet or testnet identities. It does not choose the
// production chain ID.
func ValidateProfileIdentity(profile, chainID, networkID string) error {
	chainID = strings.TrimSpace(chainID)
	networkID = strings.TrimSpace(networkID)
	switch profile {
	case ProfileDevnet:
		if !strings.HasPrefix(chainID, "svc-local-") {
			return fmt.Errorf("devnet chain_id %q must start with svc-local-", chainID)
		}
		if !strings.HasPrefix(networkID, "svc-local-") {
			return fmt.Errorf("devnet network_id %q must start with svc-local-", networkID)
		}
		return nil
	case ProfileMainnet:
		if chainID == "" {
			return fmt.Errorf("mainnet chain_id is required")
		}
		if networkID == "" {
			return fmt.Errorf("mainnet network_id is required")
		}
		for _, v := range []struct {
			name  string
			value string
		}{{"chain_id", chainID}, {"network_id", networkID}} {
			lower := strings.ToLower(v.value)
			if strings.HasPrefix(lower, "svc-local-") || strings.Contains(lower, "devnet") || strings.Contains(lower, "testnet") {
				return fmt.Errorf("mainnet %s %q looks like a local, devnet or testnet identity", v.name, v.value)
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported network profile %q", profile)
	}
}
