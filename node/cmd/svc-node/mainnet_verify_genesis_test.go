package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/mainnet"
)

func buildCandidateGenesis(t *testing.T) (manifestPath, genesisPath, sha, digest string) {
	t.Helper()
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	manifestPath = filepath.Join(home.New(dir).ConfigDir(), "mainnet-manifest.json")
	genesisPath = filepath.Join(t.TempDir(), "genesis.json")
	if err := cmdMainnetBuildGenesis([]string{"--manifest", manifestPath, "--out", genesisPath, "--manifest-digest", digest}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(genesisPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return manifestPath, genesisPath, hex.EncodeToString(sum[:]), digest
}

func runVerifyGenesis(t *testing.T, args ...string) (map[string]any, error) {
	t.Helper()
	out, err := captureStdout(t, func() error { return cmdMainnetVerifyGenesis(args) })
	var got map[string]any
	if out != "" {
		if jsonErr := json.Unmarshal([]byte(out), &got); jsonErr != nil {
			t.Fatalf("verify-genesis output is not JSON: %v\n%s", jsonErr, out)
		}
	}
	return got, err
}

func TestMainnetVerifyGenesisPinsPublishedHash(t *testing.T) {
	manifestPath, genesisPath, sha, _ := buildCandidateGenesis(t)

	got, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath, "--expect-sha256", sha)
	if err != nil {
		t.Fatal(err)
	}
	if got["genesis_sha256"] != sha {
		t.Fatalf("genesis_sha256 %v != %s", got["genesis_sha256"], sha)
	}
	if got["genesis_sha256_verified"] != true {
		t.Fatalf("pinned hash was not recorded as verified: %v", got)
	}

	// The flag is optional and keeps the previous behaviour when omitted.
	plain, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := plain["genesis_sha256_verified"]; ok {
		t.Fatalf("unpinned verification claimed a verified hash: %v", plain)
	}
}

func TestMainnetVerifyGenesisRejectsWrongHash(t *testing.T) {
	manifestPath, genesisPath, sha, _ := buildCandidateGenesis(t)
	wrong := strings.Repeat("0", 64)
	if wrong == sha {
		t.Fatal("test hash collided")
	}
	_, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath, "--expect-sha256", wrong)
	if err == nil || !strings.Contains(err.Error(), "does not match the published") {
		t.Fatalf("wrong genesis hash was accepted: %v", err)
	}
}

func TestMainnetVerifyGenesisRejectsMalformedHash(t *testing.T) {
	manifestPath, genesisPath, _, _ := buildCandidateGenesis(t)
	for _, bad := range []string{"abc", strings.Repeat("z", 64), strings.Repeat("a", 63)} {
		if _, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath, "--expect-sha256", bad); err == nil {
			t.Fatalf("malformed --expect-sha256 %q was accepted", bad)
		}
	}
}

func TestMainnetVerifyGenesisPinsPublishedManifestDigest(t *testing.T) {
	manifestPath, genesisPath, sha, digest := buildCandidateGenesis(t)

	got, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath,
		"--expect-digest", digest, "--expect-sha256", sha)
	if err != nil {
		t.Fatal(err)
	}
	if got["manifest_digest"] != digest {
		t.Fatalf("manifest_digest %v != %s", got["manifest_digest"], digest)
	}
	if got["manifest_digest_verified"] != true {
		t.Fatalf("pinned manifest digest was not recorded as verified: %v", got)
	}
	if got["genesis_sha256_verified"] != true {
		t.Fatalf("pinned genesis hash was not recorded as verified: %v", got)
	}

	plain, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := plain["manifest_digest_verified"]; ok {
		t.Fatalf("unpinned verification claimed a verified manifest digest: %v", plain)
	}
}

func TestMainnetVerifyGenesisRejectsWrongManifestDigest(t *testing.T) {
	manifestPath, genesisPath, _, digest := buildCandidateGenesis(t)
	wrong := strings.Repeat("0", 64)
	if wrong == digest {
		t.Fatal("test digest collided")
	}
	_, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath, "--expect-digest", wrong)
	if err == nil || !strings.Contains(err.Error(), "manifest digest") || !strings.Contains(err.Error(), "does not match the published") {
		t.Fatalf("wrong manifest digest was accepted: %v", err)
	}
}

func TestMainnetVerifyGenesisRejectsMalformedManifestDigest(t *testing.T) {
	manifestPath, genesisPath, _, _ := buildCandidateGenesis(t)
	for _, bad := range []string{"abc", strings.Repeat("z", 64), strings.Repeat("a", 63)} {
		if _, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath, "--expect-digest", bad); err == nil {
			t.Fatalf("malformed --expect-digest %q was accepted", bad)
		}
	}
}

func TestMainnetVerifyGenesisAcceptsUppercasePins(t *testing.T) {
	manifestPath, genesisPath, sha, digest := buildCandidateGenesis(t)

	got, err := runVerifyGenesis(t, "--manifest", manifestPath, "--genesis", genesisPath,
		"--expect-digest", strings.ToUpper(digest), "--expect-sha256", strings.ToUpper(sha))
	if err != nil {
		t.Fatal(err)
	}
	if got["manifest_digest_verified"] != true || got["genesis_sha256_verified"] != true {
		t.Fatalf("uppercase pins were not accepted: %v", got)
	}
}
