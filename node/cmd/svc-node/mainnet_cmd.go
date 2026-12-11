package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/mainnet"
)

func cmdMainnet(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: svc-node mainnet template|digest|verify|verify-authorization")
	}
	switch args[0] {
	case "template":
		b, err := json.MarshalIndent(mainnet.Template(), "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(b))
		return nil
	case "digest":
		return cmdMainnetDigest(args[1:])
	case "verify":
		return cmdMainnetVerify(args[1:])
	case "verify-authorization":
		return cmdMainnetVerifyAuthorization(args[1:])
	default:
		return fmt.Errorf("usage: svc-node mainnet template|digest|verify|verify-authorization")
	}
}

func loadManifest(path string) (*mainnet.Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return mainnet.Decode(f)
}

func cmdMainnetDigest(args []string) error {
	fs := newFlagSet("mainnet digest")
	path := fs.String("manifest", "", "mainnet manifest file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return fmt.Errorf("--manifest is required")
	}
	m, err := loadManifest(*path)
	if err != nil {
		return err
	}
	if err := mainnet.Validate(m); err != nil {
		return err
	}
	digest, err := mainnet.Digest(m)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"ok": true, "digest": digest, "chain_id": m.ChainID})
}

func cmdMainnetVerify(args []string) error {
	fs := newFlagSet("mainnet verify")
	path := fs.String("manifest", "", "mainnet manifest file (required)")
	trustPath := fs.String("trust", "", "founder trust set file (optional)")
	nowText := fs.String("now", "", "verification clock in RFC3339 (default: current time)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return fmt.Errorf("--manifest is required")
	}
	m, err := loadManifest(*path)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if *nowText != "" {
		now, err = time.Parse(time.RFC3339, *nowText)
		if err != nil {
			return fmt.Errorf("--now must be RFC3339: %w", err)
		}
	}
	authorizationVerified := false
	if *trustPath != "" {
		trust, err := mainnet.LoadTrustSet(*trustPath)
		if err != nil {
			return err
		}
		if err := mainnet.VerifyAuthorization(m, trust); err != nil {
			return err
		}
		authorizationVerified = true
	}
	report, err := mainnet.AssessWithAuthorization(m, now, authorizationVerified)
	if err != nil {
		return err
	}
	if err := printJSON(report); err != nil {
		return err
	}
	if !report.OK {
		return fmt.Errorf("manifest is structurally valid but not activatable: %d blocker(s)", len(report.Blockers))
	}
	return nil
}

func cmdMainnetVerifyAuthorization(args []string) error {
	fs := newFlagSet("mainnet verify-authorization")
	path := fs.String("manifest", "", "mainnet manifest file (required)")
	trustPath := fs.String("trust", "", "founder trust set file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *path == "" || *trustPath == "" {
		return fmt.Errorf("--manifest and --trust are required")
	}
	m, err := loadManifest(*path)
	if err != nil {
		return err
	}
	trust, err := mainnet.LoadTrustSet(*trustPath)
	if err != nil {
		return err
	}
	if err := mainnet.VerifyAuthorization(m, trust); err != nil {
		return err
	}
	digest, err := mainnet.Digest(m)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"ok": true, "digest": digest, "threshold": trust.Threshold, "decision_id": m.Activation.DecisionID})
}
