package wallet

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

// Public keys from RFC 8032 test vectors. No private key or seed is generated
// by these tests; address derivation is public-key-only.
var rfcPublicKeys = []string{
	"11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo=",
	"PUAXw+hDiVqStwqnTRt+vJyYLM8uxJaMwM1V8Sr0Zgw=",
	"/FHNjmIYoaONpH7QAjDwWAgW7RO6MwOsXeuRFUiQgCU=",
	"J4EX/BRMcjQPZ9DyMW6Dhs7/vyskKMnFH+98WX8dQm4=",
}

func testPublicKey(i int) ed25519.PublicKey {
	b, err := base64.StdEncoding.DecodeString(rfcPublicKeys[i])
	if err != nil {
		panic(err)
	}
	return ed25519.PublicKey(b)
}

func TestDeriveAddressMatchesAllDerivations(t *testing.T) {
	pub := testPublicKey(0)
	encoded := base64.StdEncoding.EncodeToString(pub)
	got, err := DeriveAddress(encoded)
	if err != nil {
		t.Fatal(err)
	}
	want := Address(pub)
	if got != want {
		t.Fatalf("DeriveAddress = %s, want %s", got, want)
	}
	if got := keys.Address(pub); got != want {
		t.Fatalf("keys.Address = %s, want %s", got, want)
	}
	if got := ledger.AddressFromPublicKey(pub); got != want {
		t.Fatalf("ledger.AddressFromPublicKey = %s, want %s", got, want)
	}
	if err := ValidateAddress(want); err != nil {
		t.Fatalf("canonical address rejected: %v", err)
	}
	if !ValidAddress(want) {
		t.Fatalf("ValidAddress rejected canonical address %s", want)
	}
}

func TestParsePublicKeyRejectsMalformed(t *testing.T) {
	short := base64.StdEncoding.EncodeToString(make([]byte, ed25519.PublicKeySize-1))
	long := base64.StdEncoding.EncodeToString(make([]byte, ed25519.PublicKeySize+1))
	for _, input := range []string{"", "not base64!", short, long} {
		if _, err := ParsePublicKey(input); err == nil {
			t.Fatalf("ParsePublicKey accepted %q", input)
		}
	}
}

func TestValidateAddressRejectsMalformed(t *testing.T) {
	valid := Address(testPublicKey(2))
	if err := ValidateAddress(valid); err != nil {
		t.Fatalf("valid address rejected: %v", err)
	}
	bad := []string{
		"",
		"svc",
		"svc" + strings.Repeat("0", 39),
		"svc" + strings.Repeat("0", 41),
		"SVC" + strings.Repeat("0", 40),
		"svc" + strings.Repeat("A", 40),
		"svc" + strings.Repeat("g", 40),
		"svc" + strings.Repeat("0", 39) + "-",
	}
	for _, input := range bad {
		if err := ValidateAddress(input); err == nil {
			t.Fatalf("ValidateAddress accepted %q", input)
		}
		if ValidAddress(input) {
			t.Fatalf("ValidAddress accepted %q", input)
		}
	}
}

func TestAddressValidationAgreesWithLedger(t *testing.T) {
	valid := Address(testPublicKey(3))
	inputs := []string{
		valid,
		"",
		"svc",
		"svc" + strings.Repeat("0", 39),
		"svc" + strings.Repeat("0", 41),
		"SVC" + strings.Repeat("0", 40),
		"svc" + strings.Repeat("A", 40),
		"svc" + strings.Repeat("g", 40),
	}
	for _, input := range inputs {
		if got, want := ValidAddress(input), ledger.ValidAddress(input); got != want {
			t.Fatalf("address validation disagreement for %q: wallet=%v ledger=%v", input, got, want)
		}
	}
}

func TestFourAllocationAddressesPassLedgerValidation(t *testing.T) {
	type spec struct {
		id       string
		total    string
		kind     string
		tranches uint64
	}
	specs := []spec{
		{"treasury", ledger.TreasuryTotal, ledger.KindLiquid, 0},
		{"founder", ledger.FounderTotal, ledger.KindVesting, ledger.FounderTranches},
		{"founders", ledger.FoundersTotal, ledger.KindVesting, ledger.FoundersTranches},
		{"participation", ledger.ParticipationTotal, ledger.KindLocked, 0},
	}
	allocs := make([]ledger.GenesisAllocation, 0, len(specs))
	seen := map[string]bool{}
	for i, s := range specs {
		address := Address(testPublicKey(i))
		if !ValidAddress(address) {
			t.Fatalf("%s address is not canonical: %s", s.id, address)
		}
		if seen[address] {
			t.Fatalf("duplicate allocation address %s", address)
		}
		seen[address] = true
		alloc := ledger.GenesisAllocation{
			ID: s.id, Address: address, Total: s.total, Kind: s.kind, Tranches: s.tranches,
		}
		if s.kind == ledger.KindVesting {
			alloc.IntervalSeconds = ledger.MonthSeconds
			alloc.StartTime = 1
		}
		allocs = append(allocs, alloc)
	}
	if err := ledger.ValidateAllocationSet(allocs, 1, ledger.MonthSeconds); err != nil {
		t.Fatalf("four allocation addresses failed ledger validation: %v", err)
	}

	duplicate := append([]ledger.GenesisAllocation(nil), allocs...)
	duplicate[1].Address = duplicate[0].Address
	if err := ledger.ValidateAllocationSet(duplicate, 1, ledger.MonthSeconds); err == nil {
		t.Fatal("duplicate allocation address was accepted")
	}

	escrow := append([]ledger.GenesisAllocation(nil), allocs...)
	escrow[1].Address = ledger.GovernanceEscrowAddress()
	if err := ledger.ValidateAllocationSet(escrow, 1, ledger.MonthSeconds); err == nil {
		t.Fatal("governance escrow allocation address was accepted")
	}
}
