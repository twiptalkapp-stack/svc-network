package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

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
