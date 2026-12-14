package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
	"github.com/twiptalkapp-stack/svc-network/node/internal/wallet"
)

// Public keys from RFC 8032 test vectors. No private key or seed is generated.
var testPublicKeys = []string{
	"11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo=",
	"PUAXw+hDiVqStwqnTRt+vJyYLM8uxJaMwM1V8Sr0Zgw=",
	"/FHNjmIYoaONpH7QAjDwWAgW7RO6MwOsXeuRFUiQgCU=",
	"J4EX/BRMcjQPZ9DyMW6Dhs7/vyskKMnFH+98WX8dQm4=",
}

func captureRun(t *testing.T, args ...string) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := run(args)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), runErr
}

func publicKey(i int) string {
	return testPublicKeys[i]
}

func TestDeriveCommand(t *testing.T) {
	out, err := captureRun(t, "derive", "--public-key", publicKey(0))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Address            string `json:"address"`
		PublicKey          string `json:"public_key"`
		Fingerprint        string `json:"fingerprint"`
		NetworkBanner      string `json:"network_banner"`
		NetworkIndependent bool   `json:"network_independent"`
		Note               string `json:"note"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("derive output is not JSON: %v\n%s", err, out)
	}
	if !strings.HasPrefix(got.Address, "svc") || !wallet.ValidAddress(got.Address) {
		t.Fatalf("derive address is not canonical: %q", got.Address)
	}
	if got.PublicKey != publicKey(0) {
		t.Fatalf("derive did not echo the public key: %q", got.PublicKey)
	}
	if !got.NetworkIndependent || !strings.Contains(got.Note, "address derivation only") {
		t.Fatalf("derive output lacks the non-production note: %+v", got)
	}
	wantFingerprint, err := wallet.Fingerprint(got.Address)
	if err != nil {
		t.Fatal(err)
	}
	if got.Fingerprint != wantFingerprint {
		t.Fatalf("derive fingerprint %q != %q", got.Fingerprint, wantFingerprint)
	}
	if !strings.Contains(got.NetworkBanner, "network-independent") {
		t.Fatalf("derive network banner does not state network independence: %q", got.NetworkBanner)
	}
}

func TestValidateAddressCommand(t *testing.T) {
	address, err := wallet.DeriveAddress(publicKey(1))
	if err != nil {
		t.Fatal(err)
	}
	out, err := captureRun(t, "validate-address", "--address", address)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Address string `json:"address"`
		Valid   bool   `json:"valid"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("validate-address output is not JSON: %v\n%s", err, out)
	}
	if !got.Valid || got.Address != address {
		t.Fatalf("validate-address output: %+v", got)
	}
	if _, err := captureRun(t, "validate-address", "--address", "svcnothex"); err == nil {
		t.Fatal("invalid address was accepted")
	}
}

func TestAllocationPreflightCommand(t *testing.T) {
	out, err := captureRun(t,
		"allocation-preflight",
		"--treasury-public-key", publicKey(0),
		"--founder-public-key", publicKey(1),
		"--founders-public-key", publicKey(2),
		"--participation-public-key", publicKey(3),
	)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Status      string `json:"status"`
		DryRun      bool   `json:"dry_run"`
		Sum         string `json:"sum"`
		Validation  string `json:"validation_note"`
		Allocations []struct {
			ID      string `json:"id"`
			Address string `json:"address"`
		} `json:"allocations"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("allocation-preflight output is not JSON: %v\n%s", err, out)
	}
	if got.Status != "ok" || !got.DryRun || got.Sum != "1000000000000000000" {
		t.Fatalf("allocation-preflight summary: %+v", got)
	}
	if !strings.Contains(got.Validation, "no genesis file") {
		t.Fatalf("allocation-preflight note: %q", got.Validation)
	}
	seen := map[string]bool{}
	for _, alloc := range got.Allocations {
		if seen[alloc.ID] {
			t.Fatalf("duplicate allocation id %q", alloc.ID)
		}
		seen[alloc.ID] = true
		if !wallet.ValidAddress(alloc.Address) {
			t.Fatalf("allocation %s has invalid address %q", alloc.ID, alloc.Address)
		}
	}
	for _, id := range []string{"treasury", "founder", "founders", "participation"} {
		if !seen[id] {
			t.Fatalf("allocation-preflight omitted %s", id)
		}
	}
}

func TestAllocationPreflightRequiresAllKeys(t *testing.T) {
	if _, err := captureRun(t, "allocation-preflight", "--treasury-public-key", publicKey(0)); err == nil {
		t.Fatal("missing allocation public keys were accepted")
	}
}

func TestValidateAddressExpectsFullAddress(t *testing.T) {
	address, err := wallet.DeriveAddress(publicKey(2))
	if err != nil {
		t.Fatal(err)
	}
	out, err := captureRun(t, "validate-address", "--address", address, "--expect", address)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Fingerprint     string `json:"fingerprint"`
		MatchesExpected bool   `json:"matches_expected"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("validate-address output is not JSON: %v\n%s", err, out)
	}
	if !got.MatchesExpected || got.Fingerprint == "" {
		t.Fatalf("validate-address did not confirm the expected address: %+v", got)
	}

	other, err := wallet.DeriveAddress(publicKey(3))
	if err != nil {
		t.Fatal(err)
	}
	_, err = captureRun(t, "validate-address", "--address", address, "--expect", other)
	if err == nil {
		t.Fatal("validate-address accepted a mismatched expected address")
	}
	if !strings.Contains(err.Error(), "address mismatch") {
		t.Fatalf("mismatch error is unclear: %v", err)
	}
}

func TestValidateAddressRejectsNonCanonicalExpect(t *testing.T) {
	address, err := wallet.DeriveAddress(publicKey(0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun(t, "validate-address", "--address", address, "--expect", "svcnothex"); err == nil {
		t.Fatal("validate-address accepted a non-canonical expected address")
	}
}

func TestAllocationPreflightFingerprints(t *testing.T) {
	out, err := captureRun(t,
		"allocation-preflight",
		"--treasury-public-key", publicKey(0),
		"--founder-public-key", publicKey(1),
		"--founders-public-key", publicKey(2),
		"--participation-public-key", publicKey(3),
	)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		NetworkBanner string `json:"network_banner"`
		Allocations   []struct {
			ID          string `json:"id"`
			Address     string `json:"address"`
			Fingerprint string `json:"fingerprint"`
		} `json:"allocations"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("allocation-preflight output is not JSON: %v\n%s", err, out)
	}
	if !strings.Contains(got.NetworkBanner, "network-independent") {
		t.Fatalf("allocation-preflight network banner is unclear: %q", got.NetworkBanner)
	}
	if len(got.Allocations) != 4 {
		t.Fatalf("allocation-preflight returned %d allocations", len(got.Allocations))
	}
	for _, alloc := range got.Allocations {
		want, err := wallet.Fingerprint(alloc.Address)
		if err != nil {
			t.Fatal(err)
		}
		if alloc.Fingerprint != want {
			t.Fatalf("allocation %s fingerprint %q != %q", alloc.ID, alloc.Fingerprint, want)
		}
	}
}

func TestAllocationPreflightExpectMismatchFailsClosed(t *testing.T) {
	wrong, err := wallet.DeriveAddress(publicKey(0))
	if err != nil {
		t.Fatal(err)
	}
	_, err = captureRun(t,
		"allocation-preflight",
		"--treasury-public-key", publicKey(1),
		"--founder-public-key", publicKey(1),
		"--founders-public-key", publicKey(2),
		"--participation-public-key", publicKey(3),
		"--expect-treasury-address", wrong,
	)
	if err == nil {
		t.Fatal("allocation-preflight accepted a mismatched expected treasury address")
	}
	if !strings.Contains(err.Error(), "treasury address mismatch") {
		t.Fatalf("mismatch error is unclear: %v", err)
	}
}

func TestNetworkBannerStatesBoundAndUnboundNetworks(t *testing.T) {
	unbound := networkBanner("", "")
	if !strings.Contains(unbound, "network-independent") {
		t.Fatalf("unbound banner is unclear: %q", unbound)
	}
	bound := networkBanner("testnet", "svc-local-1")
	if !strings.Contains(bound, "testnet") || !strings.Contains(bound, "svc-local-1") {
		t.Fatalf("bound banner omits network or chain ID: %q", bound)
	}
}

func writePreflightGenesis(t *testing.T, addresses map[string]string) string {
	t.Helper()
	allocs := []ledger.GenesisAllocation{
		{ID: "treasury", Address: addresses["treasury"], Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
		{ID: "founder", Address: addresses["founder"], Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches},
		{ID: "founders", Address: addresses["founders"], Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches},
		{ID: "participation", Address: addresses["participation"], Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
	}
	validatorKey := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	doc, err := genesis.Build(genesis.Options{
		ChainID:     "svc-local-preflight",
		NetworkID:   "svc-local-preflight",
		GenesisTime: time.Unix(1700000000, 0).UTC(),
		Validators:  []genesis.Validator{{Name: "v1", PubKeyB64: validatorKey, Power: 10}},
		Allocations: allocs,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "genesis.json")
	if err := doc.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func derivedAddresses(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for i, id := range []string{"treasury", "founder", "founders", "participation"} {
		address, err := wallet.DeriveAddress(publicKey(i))
		if err != nil {
			t.Fatal(err)
		}
		out[id] = address
	}
	return out
}

func TestAllocationPreflightBindsGenesisAllowlist(t *testing.T) {
	path := writePreflightGenesis(t, derivedAddresses(t))
	out, err := captureRun(t,
		"allocation-preflight",
		"--treasury-public-key", publicKey(0),
		"--founder-public-key", publicKey(1),
		"--founders-public-key", publicKey(2),
		"--participation-public-key", publicKey(3),
		"--genesis", path,
	)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		AllocationDigest string `json:"allocation_digest"`
		GenesisBinding   struct {
			ChainID            string `json:"chain_id"`
			NetworkID          string `json:"network_id"`
			SHA256             string `json:"sha256"`
			MatchedAllocations int    `json:"matched_allocations"`
		} `json:"genesis_binding"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("allocation-preflight output is not JSON: %v\n%s", err, out)
	}
	if got.GenesisBinding.MatchedAllocations != 4 {
		t.Fatalf("genesis binding did not match four allocations: %+v", got.GenesisBinding)
	}
	if got.GenesisBinding.ChainID != "svc-local-preflight" || got.GenesisBinding.NetworkID != "svc-local-preflight" {
		t.Fatalf("genesis binding identity: %+v", got.GenesisBinding)
	}
	if len(got.GenesisBinding.SHA256) != 64 {
		t.Fatalf("genesis binding sha256: %q", got.GenesisBinding.SHA256)
	}
	if len(got.AllocationDigest) != 64 {
		t.Fatalf("allocation digest: %q", got.AllocationDigest)
	}
}

func TestAllocationPreflightRejectsGenesisAddressMismatch(t *testing.T) {
	addresses := derivedAddresses(t)
	addresses["treasury"], addresses["founder"] = addresses["founder"], addresses["treasury"]
	path := writePreflightGenesis(t, addresses)
	_, err := captureRun(t,
		"allocation-preflight",
		"--treasury-public-key", publicKey(0),
		"--founder-public-key", publicKey(1),
		"--founders-public-key", publicKey(2),
		"--participation-public-key", publicKey(3),
		"--genesis", path,
	)
	if err == nil {
		t.Fatal("allocation-preflight accepted a genesis allowlist with swapped addresses")
	}
	if !strings.Contains(err.Error(), "genesis binding: treasury address mismatch") {
		t.Fatalf("genesis mismatch error is unclear: %v", err)
	}
	if !strings.Contains(err.Error(), "fingerprint") {
		t.Fatalf("genesis mismatch error omits the fingerprint: %v", err)
	}
}

func TestAllocationPreflightRejectsPartialGenesisBinding(t *testing.T) {
	addresses := derivedAddresses(t)
	path := writePreflightGenesis(t, addresses)
	allocs := []ledger.GenesisAllocation{
		{ID: "treasury", Address: addresses["treasury"], Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
		{ID: "founder", Address: addresses["founder"], Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches},
	}
	_, err := bindAllocationGenesis(path, allocs)
	if err == nil {
		t.Fatal("genesis binding accepted a preflight that derives fewer allocations than the genesis funds")
	}
	if !strings.Contains(err.Error(), "the preflight derives 2") {
		t.Fatalf("partial binding error is unclear: %v", err)
	}
}
