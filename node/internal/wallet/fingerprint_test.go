package wallet

import (
	"regexp"
	"testing"
)

func TestFingerprintIsDeterministicAndDisplayShaped(t *testing.T) {
	address, err := DeriveAddress("11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo=")
	if err != nil {
		t.Fatal(err)
	}
	first, err := Fingerprint(address)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Fingerprint(address)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("fingerprint is not deterministic: %q != %q", first, second)
	}
	if !regexp.MustCompile(`^[0-9a-f]{4}-[0-9a-f]{4}$`).MatchString(first) {
		t.Fatalf("fingerprint %q is not a 4-4 lowercase hex display value", first)
	}
}

func TestFingerprintRejectsNonCanonicalAddresses(t *testing.T) {
	address, err := DeriveAddress("PUAXw+hDiVqStwqnTRt+vJyYLM8uxJaMwM1V8Sr0Zgw=")
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{
		"",
		"svc",
		address[:len(address)-1],
		address + "0",
		"svc" + "g" + address[4:],
		" svc" + address[4:],
	}
	for _, candidate := range cases {
		if _, err := Fingerprint(candidate); err == nil {
			t.Fatalf("fingerprint accepted a non-canonical address %q", candidate)
		}
	}
}

func TestFingerprintDistinguishesDifferentAddresses(t *testing.T) {
	keys := []string{
		"11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo=",
		"PUAXw+hDiVqStwqnTRt+vJyYLM8uxJaMwM1V8Sr0Zgw=",
		"/FHNjmIYoaONpH7QAjDwWAgW7RO6MwOsXeuRFUiQgCU=",
	}
	seen := map[string]string{}
	for _, key := range keys {
		address, err := DeriveAddress(key)
		if err != nil {
			t.Fatal(err)
		}
		fp, err := Fingerprint(address)
		if err != nil {
			t.Fatal(err)
		}
		if other, ok := seen[fp]; ok {
			t.Fatalf("fingerprint collision between %q and %q", other, address)
		}
		seen[fp] = address
		if len(address) != len(AddressPrefix)+AddressHexLen {
			t.Fatalf("fingerprint changed the address length: %q", address)
		}
	}
}
