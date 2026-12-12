// Package lightclient verifies a chain of CometBFT headers from a pinned
// checkpoint. It proves consistency with that checkpoint; it does not create
// trust. Trust comes from distributing the checkpoint hash out of band.
//
// Weak-subjectivity parameters are caller-supplied. SVC has no
// founder-approved trusting period or trust policy yet, so this package
// invents no defaults and accepts only private/disposable svc-local-* chains.
package lightclient

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	cmtmath "github.com/cometbft/cometbft/libs/math"
	"github.com/cometbft/cometbft/light"
	lightprovider "github.com/cometbft/cometbft/light/provider"
	"github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/checkpoint"
)

const (
	ModeAdjacent    = "adjacent"
	ModeNonAdjacent = "non-adjacent"
	ModeFullChain   = "full-chain"
)

// Policy is the explicit trust configuration for one verification run.
type Policy struct {
	ChainID            string
	TrustingPeriod     time.Duration
	TrustNumerator     int64
	TrustDenominator   int64
	CheckpointSHA256   string
	MaxClockDrift      time.Duration
	MaxHeaders         int
	CheckpointMaxAge   time.Duration
	TrustedPublishers  map[string]string // key ID -> base64 ed25519 public key
	PublisherThreshold int
}

func (p Policy) Validate() error {
	if err := LocalChainID(p.ChainID); err != nil {
		return err
	}
	if p.TrustingPeriod <= 0 {
		return fmt.Errorf("trusting_period must be greater than zero")
	}
	if p.TrustNumerator <= 0 || p.TrustDenominator <= 0 {
		return fmt.Errorf("trust_numerator and trust_denominator must be positive")
	}
	if p.TrustNumerator >= p.TrustDenominator {
		return fmt.Errorf("trust_numerator must be less than trust_denominator")
	}
	if p.TrustNumerator > math.MaxInt64/3 || p.TrustNumerator*3 < p.TrustDenominator {
		return fmt.Errorf("trust level %d/%d is weaker than the 1/3 light-client safety floor", p.TrustNumerator, p.TrustDenominator)
	}
	if !isHex64(p.CheckpointSHA256) {
		return fmt.Errorf("checkpoint_sha256 is not a 32-byte hex hash")
	}
	if p.MaxClockDrift < 0 {
		return fmt.Errorf("max_clock_drift must not be negative")
	}
	if p.MaxHeaders < 1 {
		return fmt.Errorf("max_headers must be at least 1")
	}
	if p.CheckpointMaxAge <= 0 {
		return fmt.Errorf("checkpoint_max_age must be greater than zero; SVC has no approved freshness default")
	}
	if p.PublisherThreshold < 0 {
		return fmt.Errorf("publisher_threshold must not be negative")
	}
	if p.PublisherThreshold > 0 {
		tp := checkpoint.TrustPolicy{MaxAge: p.CheckpointMaxAge, TrustedPublishers: p.TrustedPublishers, PublisherThreshold: p.PublisherThreshold}
		if err := tp.Validate(); err != nil {
			return fmt.Errorf("publisher trust policy: %w", err)
		}
	} else if len(p.TrustedPublishers) != 0 {
		return fmt.Errorf("trusted_publishers is set but publisher_threshold is zero")
	}
	return nil
}

// LocalChainID enforces the private/disposable chain profile. Public testnet
// and mainnet activation are founder decisions and are not supported here.
func LocalChainID(chainID string) error {
	if strings.Contains(strings.ToLower(chainID), "mainnet") {
		return fmt.Errorf("refusing a mainnet chain_id %q", chainID)
	}
	if !strings.HasPrefix(chainID, "svc-local-") {
		return fmt.Errorf("chain_id %q is not a private/disposable svc-local-* chain", chainID)
	}
	return nil
}

// Options selects the verification target, traversal strategy and detached
// publisher signatures for the checkpoint.
type Options struct {
	TargetHeight         int64
	FullChain            bool
	CheckpointSignatures []checkpoint.PublisherSignature
}

// Result is the machine-readable outcome of a successful verification.
type Result struct {
	ChainID                string `json:"chain_id"`
	Mode                   string `json:"mode"`
	CheckpointSHA256       string `json:"checkpoint_sha256"`
	TrustedHeight          int64  `json:"trusted_height"`
	TargetHeight           int64  `json:"target_height"`
	TargetBlockHash        string `json:"target_block_hash"`
	TargetAppHash          string `json:"target_app_hash"`
	TargetValidatorSetHash string `json:"target_validator_set_hash"`
	HeadersVerified        int    `json:"headers_verified"`
	TrustingPeriod         string `json:"trusting_period"`
	TrustLevel             string `json:"trust_level"`
	MaxClockDrift          string `json:"max_clock_drift"`
	CheckpointMaxAge       string `json:"checkpoint_max_age"`
	PublisherThreshold     int    `json:"publisher_threshold"`
	VerifiedAt             string `json:"verified_at"`
}

// Verify fetches the trusted block named by cp, proves it matches cp, then
// verifies a target header. Adjacent targets use VerifyAdjacent; a full-chain
// request verifies every header; otherwise VerifyNonAdjacent is used.
func Verify(ctx context.Context, p lightprovider.Provider, cp checkpoint.Checkpoint, pol Policy, opts Options, now time.Time) (Result, error) {
	if err := pol.Validate(); err != nil {
		return Result{}, err
	}
	if err := cp.Validate(); err != nil {
		return Result{}, fmt.Errorf("checkpoint: %w", err)
	}
	if cp.ChainID != pol.ChainID {
		return Result{}, fmt.Errorf("checkpoint chain_id %q does not match policy %q", cp.ChainID, pol.ChainID)
	}
	trust := checkpoint.TrustPolicy{MaxAge: pol.CheckpointMaxAge, TrustedPublishers: pol.TrustedPublishers, PublisherThreshold: pol.PublisherThreshold}
	if err := trust.VerifyFreshness(cp, now); err != nil {
		return Result{}, err
	}
	if pol.PublisherThreshold > 0 {
		if err := trust.VerifySignatures(cp, opts.CheckpointSignatures); err != nil {
			return Result{}, err
		}
	} else if len(opts.CheckpointSignatures) != 0 {
		return Result{}, fmt.Errorf("checkpoint signatures supplied but publisher_threshold is zero")
	}
	if p.ChainID() != pol.ChainID {
		return Result{}, fmt.Errorf("provider chain_id %q does not match policy %q", p.ChainID(), pol.ChainID)
	}

	trusted, err := p.LightBlock(ctx, int64(cp.Height))
	if err != nil {
		return Result{}, fmt.Errorf("fetch trusted light block %d: %w", cp.Height, err)
	}
	if err := verifyAnchor(cp, trusted); err != nil {
		return Result{}, err
	}
	if light.HeaderExpired(trusted.SignedHeader, pol.TrustingPeriod, now) {
		return Result{}, fmt.Errorf("checkpoint at height %d expired at %s (trusting period %s)",
			cp.Height, trusted.Time.Add(pol.TrustingPeriod).UTC().Format(time.RFC3339), pol.TrustingPeriod)
	}

	target, err := fetchTarget(ctx, p, opts.TargetHeight, int64(cp.Height))
	if err != nil {
		return Result{}, err
	}
	if err := target.ValidateBasic(pol.ChainID); err != nil {
		return Result{}, fmt.Errorf("target light block: %w", err)
	}

	mode := ModeNonAdjacent
	verified := 1
	switch {
	case target.Height == trusted.Height+1:
		mode = ModeAdjacent
		if err := light.VerifyAdjacent(trusted.SignedHeader, target.SignedHeader, target.ValidatorSet, pol.TrustingPeriod, now, pol.MaxClockDrift); err != nil {
			return Result{}, fmt.Errorf("adjacent verification: %w", err)
		}
	case opts.FullChain:
		mode = ModeFullChain
		verified, err = verifyFullChain(ctx, p, trusted, target.Height, pol, now)
		if err != nil {
			return Result{}, err
		}
	default:
		if err := light.VerifyNonAdjacent(trusted.SignedHeader, trusted.ValidatorSet, target.SignedHeader, target.ValidatorSet, pol.TrustingPeriod, now, pol.MaxClockDrift, cmtmath.Fraction{Numerator: uint64(pol.TrustNumerator), Denominator: uint64(pol.TrustDenominator)}); err != nil {
			return Result{}, fmt.Errorf("non-adjacent verification: %w", err)
		}
	}

	return Result{
		ChainID:                pol.ChainID,
		Mode:                   mode,
		CheckpointSHA256:       strings.ToLower(pol.CheckpointSHA256),
		TrustedHeight:          trusted.Height,
		TargetHeight:           target.Height,
		TargetBlockHash:        fmt.Sprintf("%X", target.SignedHeader.Hash()),
		TargetAppHash:          fmt.Sprintf("%X", target.SignedHeader.AppHash),
		TargetValidatorSetHash: fmt.Sprintf("%X", target.ValidatorSet.Hash()),
		HeadersVerified:        verified,
		TrustingPeriod:         pol.TrustingPeriod.String(),
		TrustLevel:             fmt.Sprintf("%d/%d", pol.TrustNumerator, pol.TrustDenominator),
		MaxClockDrift:          pol.MaxClockDrift.String(),
		CheckpointMaxAge:       pol.CheckpointMaxAge.String(),
		PublisherThreshold:     pol.PublisherThreshold,
		VerifiedAt:             now.UTC().Format(time.RFC3339),
	}, nil
}

func fetchTarget(ctx context.Context, p lightprovider.Provider, requested, trustedHeight int64) (*types.LightBlock, error) {
	if requested != 0 && requested <= trustedHeight {
		return nil, fmt.Errorf("target height %d must be greater than checkpoint height %d", requested, trustedHeight)
	}
	target, err := p.LightBlock(ctx, requested)
	if err != nil {
		return nil, fmt.Errorf("fetch target light block: %w", err)
	}
	if target.Height <= trustedHeight {
		return nil, fmt.Errorf("target height %d must be greater than checkpoint height %d", target.Height, trustedHeight)
	}
	return target, nil
}

func verifyFullChain(ctx context.Context, p lightprovider.Provider, trusted *types.LightBlock, targetHeight int64, pol Policy, now time.Time) (int, error) {
	prev := trusted
	count := 0
	for h := trusted.Height + 1; h <= targetHeight; h++ {
		if count >= pol.MaxHeaders {
			return 0, fmt.Errorf("full-chain verification needs more than max_headers=%d headers", pol.MaxHeaders)
		}
		lb, err := p.LightBlock(ctx, h)
		if err != nil {
			return 0, fmt.Errorf("fetch light block %d: %w", h, err)
		}
		if err := lb.ValidateBasic(pol.ChainID); err != nil {
			return 0, fmt.Errorf("light block %d: %w", h, err)
		}
		if err := light.VerifyAdjacent(prev.SignedHeader, lb.SignedHeader, lb.ValidatorSet, pol.TrustingPeriod, now, pol.MaxClockDrift); err != nil {
			return 0, fmt.Errorf("verify header %d: %w", h, err)
		}
		prev = lb
		count++
	}
	return count, nil
}

func verifyAnchor(cp checkpoint.Checkpoint, lb *types.LightBlock) error {
	if lb == nil || lb.SignedHeader == nil || lb.ValidatorSet == nil {
		return fmt.Errorf("trusted light block is incomplete")
	}
	if err := lb.ValidateBasic(cp.ChainID); err != nil {
		return fmt.Errorf("trusted light block: %w", err)
	}
	return compareAnchor(cp, lb.Height, lb.SignedHeader.Hash(), lb.SignedHeader.AppHash, lb.ValidatorSet.Hash(), lb.SignedHeader.Time)
}

func compareAnchor(cp checkpoint.Checkpoint, height int64, blockHash, appHash, valSetHash []byte, ts time.Time) error {
	if height != int64(cp.Height) {
		return fmt.Errorf("trusted height %d does not match checkpoint height %d", height, cp.Height)
	}
	if !equalHex(cp.BlockHash, blockHash) {
		return fmt.Errorf("checkpoint block_hash does not match the trusted header")
	}
	if !equalHex(cp.AppHash, appHash) {
		return fmt.Errorf("checkpoint app_hash does not match the trusted header")
	}
	if !equalHex(cp.ValidatorSetHash, valSetHash) {
		return fmt.Errorf("checkpoint validator_set_hash does not match the trusted validator set")
	}
	expected, err := time.Parse(time.RFC3339Nano, cp.Timestamp)
	if err != nil {
		return fmt.Errorf("checkpoint timestamp: %w", err)
	}
	if !expected.Equal(ts) {
		return fmt.Errorf("checkpoint timestamp does not match the trusted header")
	}
	return nil
}

// VerifyCheckpointPin checks that the checkpoint file matches the pinned hash.
func VerifyCheckpointPin(cp *checkpoint.Checkpoint, path, pinned string) error {
	if cp == nil {
		return fmt.Errorf("checkpoint is nil")
	}
	got, err := FileSHA256(path)
	if err != nil {
		return err
	}
	if !constantTimeHexEqual(got, pinned) {
		return fmt.Errorf("checkpoint file sha256 %s does not match pinned %s", got, strings.ToLower(pinned))
	}
	return nil
}

// VerifyGenesisPin checks that a genesis file matches the checkpoint's
// recorded genesis hash. Call it when the genesis file is available locally.
func VerifyGenesisPin(cp *checkpoint.Checkpoint, path string) error {
	if cp == nil {
		return fmt.Errorf("checkpoint is nil")
	}
	got, err := FileSHA256(path)
	if err != nil {
		return err
	}
	if !constantTimeHexEqual(got, cp.GenesisSHA256) {
		return fmt.Errorf("genesis file sha256 %s does not match checkpoint genesis_sha256 %s", got, strings.ToLower(cp.GenesisSHA256))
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

func constantTimeHexEqual(a, b string) bool {
	ab, err := hex.DecodeString(strings.TrimSpace(a))
	if err != nil {
		return false
	}
	bb, err := hex.DecodeString(strings.TrimSpace(b))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(ab, bb) == 1
}

func equalHex(h string, b []byte) bool {
	raw, err := hex.DecodeString(strings.TrimSpace(h))
	if err != nil {
		return false
	}
	return bytes.Equal(raw, b)
}

func isHex64(s string) bool {
	b, err := hex.DecodeString(strings.TrimSpace(s))
	return err == nil && len(b) == 32
}
