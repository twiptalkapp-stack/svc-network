package main

import (
	"context"
	"fmt"
	"time"

	lightprovider "github.com/cometbft/cometbft/light/provider/http"

	"github.com/twiptalkapp-stack/svc-network/node/internal/checkpoint"
	"github.com/twiptalkapp-stack/svc-network/node/internal/lightclient"
)

func cmdLight(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("light needs a subcommand: verify")
	}
	switch args[0] {
	case "verify":
		return cmdLightVerify(args[1:])
	default:
		return fmt.Errorf("unknown light subcommand %q", args[0])
	}
}

func cmdLightVerify(args []string) error {
	fs := newFlagSet("light verify")
	checkpointFile := fs.String("checkpoint", "", "checkpoint file (required)")
	pinnedSHA := fs.String("checkpoint-sha256", "", "pinned checkpoint file SHA-256, distributed out of band (required)")
	rpcURL := fs.String("rpc", "", "RPC endpoint (required)")
	trustingPeriod := fs.Duration("trusting-period", 0, "weak-subjectivity trusting period, e.g. 24h (required; no default)")
	trustNumerator := fs.Int64("trust-numerator", 0, "light-client trust threshold numerator, e.g. 1 (required; no default)")
	trustDenominator := fs.Int64("trust-denominator", 0, "light-client trust threshold denominator, e.g. 3 (required; no default)")
	targetHeight := fs.Int64("target-height", 0, "target height (default: latest)")
	fullChain := fs.Bool("full-chain", false, "verify every header instead of one non-adjacent jump")
	maxHeaders := fs.Int("max-headers", 1000, "maximum headers to fetch in full-chain mode")
	maxClockDrift := fs.Duration("max-clock-drift", 10*time.Second, "allowed future clock drift")
	genesisFile := fs.String("genesis", "", "optional genesis file to pin against the checkpoint")
	timeout := fs.Duration("timeout", 60*time.Second, "overall verification timeout")
	asJSON := fs.Bool("json", false, "print machine-readable JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *checkpointFile == "" || *pinnedSHA == "" || *rpcURL == "" {
		return fmt.Errorf("--checkpoint, --checkpoint-sha256 and --rpc are required")
	}
	if *trustingPeriod <= 0 {
		return fmt.Errorf("--trusting-period is required and must be greater than zero; SVC has no approved default")
	}
	if *trustNumerator <= 0 || *trustDenominator <= 0 {
		return fmt.Errorf("--trust-numerator and --trust-denominator are required and must be positive; SVC has no approved trust level")
	}

	cp, err := checkpoint.Load(*checkpointFile)
	if err != nil {
		return fmt.Errorf("checkpoint: %w", err)
	}
	if err := lightclient.VerifyCheckpointPin(&cp, *checkpointFile, *pinnedSHA); err != nil {
		return err
	}
	if *genesisFile != "" {
		if err := lightclient.VerifyGenesisPin(&cp, *genesisFile); err != nil {
			return err
		}
	}

	provider, err := lightprovider.New(cp.ChainID, *rpcURL)
	if err != nil {
		return fmt.Errorf("rpc provider: %w", err)
	}
	policy := lightclient.Policy{
		ChainID:          cp.ChainID,
		TrustingPeriod:   *trustingPeriod,
		TrustNumerator:   *trustNumerator,
		TrustDenominator: *trustDenominator,
		CheckpointSHA256: *pinnedSHA,
		MaxClockDrift:    *maxClockDrift,
		MaxHeaders:       *maxHeaders,
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	result, err := lightclient.Verify(ctx, provider, cp, policy, lightclient.Options{
		TargetHeight: *targetHeight,
		FullChain:    *fullChain,
	}, time.Now().UTC())
	if err != nil {
		return err
	}

	if *asJSON {
		return printJSON(result)
	}
	fmt.Println("light verification: PASS")
	fmt.Printf("chain_id: %s\n", result.ChainID)
	fmt.Printf("mode: %s\n", result.Mode)
	fmt.Printf("checkpoint: height=%d sha256=%s\n", result.TrustedHeight, result.CheckpointSHA256)
	fmt.Printf("target: height=%d block_hash=%s app_hash=%s\n", result.TargetHeight, result.TargetBlockHash, result.TargetAppHash)
	fmt.Printf("headers_verified: %d\n", result.HeadersVerified)
	fmt.Printf("trusting_period: %s trust_level: %s max_clock_drift: %s\n", result.TrustingPeriod, result.TrustLevel, result.MaxClockDrift)
	fmt.Printf("verified_at: %s\n", result.VerifiedAt)
	return nil
}
