package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
	"github.com/twiptalkapp-stack/svc-network/node/internal/mainnet"
)

var mainnetSubcommands = []string{
	"template", "digest", "verify", "authorization-statement",
	"verify-authorization", "build-genesis", "verify-genesis",
}

func mainnetUsage() error {
	return fmt.Errorf("usage: svc-node mainnet %s", strings.Join(mainnetSubcommands, "|"))
}

func cmdMainnet(args []string) error {
	if len(args) == 0 {
		return mainnetUsage()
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
	case "build-genesis":
		return cmdMainnetBuildGenesis(args[1:])
	case "verify-genesis":
		return cmdMainnetVerifyGenesis(args[1:])
	case "verify-authorization":
		return cmdMainnetVerifyAuthorization(args[1:])
	case "authorization-statement":
		return cmdMainnetAuthorizationStatement(args[1:])
	default:
		return fmt.Errorf("unknown mainnet subcommand %q; usage: svc-node mainnet %s", args[0], strings.Join(mainnetSubcommands, "|"))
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

// cmdMainnetAuthorizationStatement prints the exact bytes a founder signs for
// this manifest. It is read-only: it creates no signature and no authorization.
func cmdMainnetAuthorizationStatement(args []string) error {
	fs := newFlagSet("mainnet authorization-statement")
	path := fs.String("manifest", "", "mainnet manifest file (required)")
	out := fs.String("out", "", "write the exact statement bytes to this file (optional)")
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
	digest, statement, err := mainnet.AuthorizationStatement(m)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(statement)
	result := map[string]any{
		"ok":                true,
		"chain_id":          m.ChainID,
		"digest":            digest,
		"statement":         string(statement),
		"statement_sha256":  hex.EncodeToString(sum[:]),
		"statement_bytes":   len(statement),
		"note":              "sign these exact bytes; do not add a trailing newline, whitespace or re-encoding",
		"signature_created": false,
	}
	if *out != "" {
		f, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return fmt.Errorf("refusing to overwrite %s: %w", *out, err)
		}
		if _, err := f.Write(statement); err != nil {
			f.Close()
			os.Remove(*out)
			return err
		}
		if err := f.Sync(); err != nil {
			f.Close()
			os.Remove(*out)
			return err
		}
		if err := f.Close(); err != nil {
			os.Remove(*out)
			return err
		}
		result["written"] = *out
	}
	return printJSON(result)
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

func cmdMainnetBuildGenesis(args []string) error {
	fs := newFlagSet("mainnet build-genesis")
	manifestPath := fs.String("manifest", "", "mainnet manifest file (required)")
	out := fs.String("out", "", "output genesis file (required)")
	force := fs.Bool("force", false, "overwrite an existing output file")
	manifestDigest := fs.String("manifest-digest", "", "founder-published SHA-256 of the mainnet manifest (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *manifestPath == "" || *out == "" {
		return fmt.Errorf("--manifest and --out are required")
	}
	if !*force {
		if _, err := os.Stat(*out); err == nil {
			return fmt.Errorf("output %s already exists; use --force to replace it", *out)
		}
	}
	m, err := loadManifest(*manifestPath)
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
	if strings.TrimSpace(*manifestDigest) == "" || !strings.EqualFold(strings.TrimSpace(*manifestDigest), digest) {
		return fmt.Errorf("mainnet manifest digest %s does not match the required --manifest-digest", digest)
	}
	sum, err := mainnet.WriteGenesis(m, *out)
	if err != nil {
		return err
	}
	cp := mainnet.EffectiveConsensusParams(m)
	return printJSON(map[string]any{
		"ok": true, "profile": ledger.ProfileMainnet, "chain_id": m.ChainID,
		"network_id": m.NetworkID, "genesis_sha256": sum, "file": *out,
		"validators": len(m.Validators), "fee_policy": m.FeePolicy,
		"consensus_params": cp,
	})
}

func cmdMainnetVerifyGenesis(args []string) error {
	fs := newFlagSet("mainnet verify-genesis")
	manifestPath := fs.String("manifest", "", "mainnet manifest file (required)")
	genesisPath := fs.String("genesis", "", "candidate genesis.json (required)")
	expectSHA := fs.String("expect-sha256", "", "published genesis SHA-256; a mismatch fails closed (optional)")
	expectDigest := fs.String("expect-digest", "", "published manifest digest; a mismatch fails closed (optional)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *manifestPath == "" || *genesisPath == "" {
		return fmt.Errorf("--manifest and --genesis are required")
	}
	expected, err := parsePinnedHash("--expect-sha256", *expectSHA)
	if err != nil {
		return err
	}
	expectedDigestValue, err := parsePinnedHash("--expect-digest", *expectDigest)
	if err != nil {
		return err
	}
	m, err := loadManifest(*manifestPath)
	if err != nil {
		return err
	}
	doc, err := genesis.Load(*genesisPath)
	if err != nil {
		return err
	}
	if err := mainnet.ValidateGenesisDoc(m, doc); err != nil {
		return err
	}
	digest, err := mainnet.Digest(m)
	if err != nil {
		return err
	}
	sha, err := genesis.FileSHA256(*genesisPath)
	if err != nil {
		return err
	}
	if expected != "" && expected != strings.ToLower(sha) {
		return fmt.Errorf("genesis sha256 %s does not match the published %s", sha, expected)
	}
	if expectedDigestValue != "" && expectedDigestValue != strings.ToLower(digest) {
		return fmt.Errorf("manifest digest %s does not match the published %s", digest, expectedDigestValue)
	}
	result := map[string]any{
		"ok": true, "chain_id": m.ChainID, "manifest_digest": digest,
		"genesis_sha256": sha, "validators": len(doc.Validators),
	}
	if expected != "" {
		result["genesis_sha256_verified"] = true
	}
	if expectedDigestValue != "" {
		result["manifest_digest_verified"] = true
	}
	return printJSON(result)
}

func parsePinnedHash(flag, value string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) != 64 {
		return "", fmt.Errorf("%s must be 64 hex characters", flag)
	}
	if _, err := hex.DecodeString(trimmed); err != nil {
		return "", fmt.Errorf("%s must be 64 hex characters: %w", flag, err)
	}
	return trimmed, nil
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
	report, verifyErr := mainnet.VerifyAuthorizationReport(m, trust)
	if report == nil {
		return verifyErr
	}
	if err := printJSON(map[string]any{
		"ok":                        verifyErr == nil,
		"digest":                    report.Digest,
		"threshold":                 report.Threshold,
		"decision_id":               report.DecisionID,
		"valid_keys":                report.ValidKeys,
		"verified_key_ids":          report.VerifiedKeyIDs,
		"unknown_key_ids":           report.UnknownKeyIDs,
		"invalid_signature_key_ids": report.InvalidSignatureIDs,
	}); err != nil {
		return err
	}
	return verifyErr
}
