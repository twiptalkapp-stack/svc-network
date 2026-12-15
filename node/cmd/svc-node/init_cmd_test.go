package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func TestGenesisVerifyRejectsDuplicateConsensusKey(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.StdEncoding.EncodeToString(pub)
	addresses := make([]string, 0, 4)
	for i := 0; i < 4; i++ {
		key, _, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		addresses = append(addresses, ledger.AddressFromPublicKey(key))
	}
	doc, err := genesis.Build(genesis.Options{
		ChainID:     "svc-local-verify-dup-1",
		NetworkID:   "svc-local-verify-dup-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators: []genesis.Validator{
			{Name: "v1", PubKeyB64: b64, Power: 10},
			{Name: "v2", PubKeyB64: base64.StdEncoding.EncodeToString(mustKey(t)), Power: 10},
		},
		Allocations: []ledger.GenesisAllocation{
			{ID: "treasury", Address: addresses[0], Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
			{ID: "founder", Address: addresses[1], Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches},
			{ID: "founders", Address: addresses[2], Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches},
			{ID: "participation", Address: addresses[3], Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	dup := *doc
	dup.Validators = append([]cmttypes.GenesisValidator{}, doc.Validators...)
	dup.Validators[1] = dup.Validators[0]
	path := t.TempDir() + "/genesis.json"
	if err := dup.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	if err := cmdGenesis([]string{"verify", "--file", path}); err == nil {
		t.Fatal("genesis verify accepted a document with one consensus key twice")
	} else if !strings.Contains(err.Error(), "duplicated") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGenesisVerifyRejectsNonPositiveValidatorPower(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString(mustKey(t))
	addresses := make([]string, 0, 4)
	for i := 0; i < 4; i++ {
		addresses = append(addresses, ledger.AddressFromPublicKey(mustKey(t)))
	}
	doc, err := genesis.Build(genesis.Options{
		ChainID:     "svc-local-verify-power-1",
		NetworkID:   "svc-local-verify-power-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Validators: []genesis.Validator{
			{Name: "v1", PubKeyB64: b64, Power: 10},
			{Name: "v2", PubKeyB64: base64.StdEncoding.EncodeToString(mustKey(t)), Power: 10},
		},
		Allocations: []ledger.GenesisAllocation{
			{ID: "treasury", Address: addresses[0], Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
			{ID: "founder", Address: addresses[1], Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches},
			{ID: "founders", Address: addresses[2], Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches},
			{ID: "participation", Address: addresses[3], Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A negative power lowers the running total, so the second validator can sit
	// above the consensus maximum without tripping the overflow check alone.
	doc.Validators[0].Power = -1000
	doc.Validators[1].Power = cmttypes.MaxTotalVotingPower + 500
	path := t.TempDir() + "/genesis.json"
	if err := doc.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	if err := cmdGenesis([]string{"verify", "--file", path}); err == nil {
		t.Fatal("genesis verify accepted a validator with non-positive voting power")
	} else if !strings.Contains(err.Error(), "non-positive voting power") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func mustKey(t *testing.T) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub
}

func TestParseValidatorSpec(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.StdEncoding.EncodeToString(pub)

	v, err := parseValidatorSpec("v0:" + b64)
	if err != nil {
		t.Fatal(err)
	}
	if v.Name != "v0" || v.Power != 10 || v.PubKeyB64 != b64 {
		t.Fatalf("parsed %+v", v)
	}
	v, err = parseValidatorSpec("v1:" + b64 + ":25")
	if err != nil {
		t.Fatal(err)
	}
	if v.Power != 25 {
		t.Fatalf("power %d", v.Power)
	}
	for _, bad := range []string{
		"", "v0", "v0:notbase64", "v0:" + b64 + ":0",
		"v0:" + b64 + ":-1", "v0:" + b64 + ":x", ": " + b64,
	} {
		if _, err := parseValidatorSpec(bad); err == nil {
			t.Fatalf("accepted invalid spec %q", bad)
		}
	}
}

func TestAllocationAddress(t *testing.T) {
	addr := "svc" + strings.Repeat("a", 40)
	got, err := allocationAddress("treasury", "", addr)
	if err != nil || got != addr {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := allocationAddress("treasury", "", "not-an-address"); err == nil {
		t.Fatal("invalid address accepted")
	}
	if _, err := allocationAddress("treasury", "key.json", addr); err == nil {
		t.Fatal("key file and address were both accepted")
	}
	if _, err := allocationAddress("treasury", "", ""); err == nil {
		t.Fatal("missing key and address were accepted")
	}
}
