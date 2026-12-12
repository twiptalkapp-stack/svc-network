package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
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
	checkpointMaxAge := fs.Duration("checkpoint-max-age", 0, "maximum checkpoint age, e.g. 168h (required; no default)")
	publisherThreshold := fs.Int("publisher-threshold", 0, "minimum distinct trusted publisher signatures (0 disables the publisher check)")
	publisherKeys := fs.String("publisher-keys", "", "comma-separated publisher keys as keyid=base64-ed25519-pubkey")
	signaturesFile := fs.String("checkpoint-signatures", "", "optional JSON file containing detached publisher signatures")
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
	if *checkpointMaxAge <= 0 {
		return fmt.Errorf("--checkpoint-max-age is required and must be greater than zero; SVC has no approved freshness default")
	}
	publishers, err := parsePublisherKeys(*publisherKeys)
	if err != nil {
		return err
	}
	var signatures []checkpoint.PublisherSignature
	if *signaturesFile != "" {
		b, err := os.ReadFile(*signaturesFile)
		if err != nil {
			return fmt.Errorf("checkpoint signatures: %w", err)
		}
		var doc struct {
			Signatures []checkpoint.PublisherSignature `json:"signatures"`
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&doc); err != nil {
			return fmt.Errorf("decode checkpoint signatures: %w", err)
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return fmt.Errorf("decode checkpoint signatures: trailing data")
		}
		signatures = doc.Signatures
	}
	if *publisherThreshold > 0 && *signaturesFile == "" {
		return fmt.Errorf("--publisher-threshold requires --checkpoint-signatures")
	}
	if *signaturesFile != "" && *publisherThreshold <= 0 {
		return fmt.Errorf("--checkpoint-signatures requires --publisher-threshold")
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
		ChainID:            cp.ChainID,
		TrustingPeriod:     *trustingPeriod,
		TrustNumerator:     *trustNumerator,
		TrustDenominator:   *trustDenominator,
		CheckpointSHA256:   *pinnedSHA,
		MaxClockDrift:      *maxClockDrift,
		MaxHeaders:         *maxHeaders,
		CheckpointMaxAge:   *checkpointMaxAge,
		TrustedPublishers:  publishers,
		PublisherThreshold: *publisherThreshold,
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	result, err := lightclient.Verify(ctx, provider, cp, policy, lightclient.Options{
		TargetHeight:         *targetHeight,
		FullChain:            *fullChain,
		CheckpointSignatures: signatures,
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
	fmt.Printf("checkpoint_max_age: %s publisher_threshold: %d\n", result.CheckpointMaxAge, result.PublisherThreshold)
	fmt.Printf("verified_at: %s\n", result.VerifiedAt)
	return nil
}

func parsePublisherKeys(raw string) (map[string]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	out := map[string]string{}
	for _, item := range strings.Split(raw, ",") {
		parts := strings.SplitN(strings.TrimSpace(item), "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("publisher key %q must be keyid=base64-pubkey", item)
		}
		id, key := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		if id == "" || key == "" {
			return nil, fmt.Errorf("publisher key %q must be keyid=base64-pubkey", item)
		}
		if _, ok := out[id]; ok {
			return nil, fmt.Errorf("duplicate publisher key id %q", id)
		}
		out[id] = key
	}
	return out, nil
}
