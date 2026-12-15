package main

import (
	"strings"
	"testing"
)

func TestParseVerifyFlagsAcceptsPins(t *testing.T) {
	pin := strings.Repeat("ab", 32)
	o, err := parseVerifyFlags([]string{
		"--bundle", "/tmp/bundle",
		"--expect-digest", strings.ToUpper(pin),
		"--expect-genesis-sha256", pin,
	})
	if err != nil {
		t.Fatalf("parseVerifyFlags: %v", err)
	}
	if o.bundle != "/tmp/bundle" {
		t.Fatalf("bundle = %q", o.bundle)
	}
	if o.expectDigest != strings.ToUpper(pin) || o.expectGenesis != pin {
		t.Fatalf("pins were not captured: %+v", o)
	}
}

func TestParseVerifyFlagsRejectsMalformedPins(t *testing.T) {
	cases := map[string][]string{
		"short digest":      {"--expect-digest", strings.Repeat("a", 63)},
		"non-hex digest":    {"--expect-digest", strings.Repeat("z", 64)},
		"short genesis":     {"--expect-genesis-sha256", "abc"},
		"placeholder value": {"--expect-digest", "REQUIRED_GENESIS_SHA256"},
		"unknown flag":      {"--expect-digestt", strings.Repeat("a", 64)},
	}
	for name, args := range cases {
		if _, err := parseVerifyFlags(args); err == nil {
			t.Fatalf("%s: expected an error for %v", name, args)
		}
	}
}

func TestParseVerifyFlagsWithoutPinsIsAllowed(t *testing.T) {
	o, err := parseVerifyFlags([]string{"--bundle", "/tmp/bundle"})
	if err != nil {
		t.Fatalf("parseVerifyFlags: %v", err)
	}
	if o.expectDigest != "" || o.expectGenesis != "" {
		t.Fatalf("absent pins must stay empty: %+v", o)
	}
}
