package launch

import (
	"strings"
	"testing"
)

func TestParsePinnedHexAcceptsBothCases(t *testing.T) {
	lower := strings.Repeat("ab", 32)
	upper := strings.ToUpper(lower)
	for _, in := range []string{lower, upper, "  " + lower + "  "} {
		got, err := ParsePinnedHex("--expect-digest", in)
		if err != nil {
			t.Fatalf("ParsePinnedHex(%q): %v", in, err)
		}
		if got != lower {
			t.Fatalf("ParsePinnedHex(%q) = %q, want %q", in, got, lower)
		}
	}
}

func TestParsePinnedHexRejectsMalformedValues(t *testing.T) {
	cases := map[string]string{
		"short":       strings.Repeat("a", 63),
		"long":        strings.Repeat("a", 65),
		"non-hex":     strings.Repeat("z", 64),
		"placeholder": "REQUIRED_GENESIS_SHA256",
	}
	for name, in := range cases {
		if _, err := ParsePinnedHex("--expect-digest", in); err == nil {
			t.Fatalf("%s: expected an error for %q", name, in)
		}
	}
}

func TestParsePinnedHexTreatsAnAbsentPinAsUnset(t *testing.T) {
	for _, in := range []string{"", "   "} {
		got, err := ParsePinnedHex("--expect-digest", in)
		if err != nil || got != "" {
			t.Fatalf("ParsePinnedHex(%q) = %q, %v; want an empty pin", in, got, err)
		}
	}
}

func TestCheckPinFailsClosedOnMismatch(t *testing.T) {
	want := strings.Repeat("ab", 32)
	got := strings.Repeat("cd", 32)
	if err := CheckPin("--expect-digest", want, want); err != nil {
		t.Fatalf("equal pins must pass: %v", err)
	}
	if err := CheckPin("--expect-digest", strings.ToUpper(want), want); err != nil {
		t.Fatalf("pins compare case-insensitively: %v", err)
	}
	err := CheckPin("--expect-digest", want, got)
	if err == nil {
		t.Fatal("a mismatch must fail")
	}
	if !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), got) {
		t.Fatalf("the failure must print both values: %v", err)
	}
	if err := CheckPin("--expect-digest", "", got); err != nil {
		t.Fatalf("an absent pin must not fail: %v", err)
	}
}
