package main

import (
	"strings"
	"testing"
)

func TestLightVerifyRequiresExplicitTrustLevel(t *testing.T) {
	err := cmdLightVerify([]string{
		"--checkpoint", "/nonexistent/checkpoint.json",
		"--checkpoint-sha256", strings.Repeat("ab", 32),
		"--rpc", "http://127.0.0.1:1",
		"--trusting-period", "24h",
	})
	if err == nil || !strings.Contains(err.Error(), "trust-numerator") {
		t.Fatalf("missing trust level was not rejected: %v", err)
	}
}

func TestParsePublisherKeys(t *testing.T) {
	got, err := parsePublisherKeys(" pub-a = AAAA , pub-b=BBBB ")
	if err != nil {
		t.Fatal(err)
	}
	if got["pub-a"] != "AAAA" || got["pub-b"] != "BBBB" {
		t.Fatalf("parsed keys = %#v", got)
	}
	if _, err := parsePublisherKeys("pub-a=AAAA,pub-a=BBBB"); err == nil {
		t.Fatal("duplicate key id accepted")
	}
	if _, err := parsePublisherKeys("pub-a"); err == nil {
		t.Fatal("malformed key accepted")
	}
	if _, err := parsePublisherKeys("=AAAA"); err == nil {
		t.Fatal("empty key id accepted")
	}
}

func TestLightVerifyRequiresExplicitCheckpointMaxAge(t *testing.T) {
	err := cmdLightVerify([]string{
		"--checkpoint", "/nonexistent/checkpoint.json",
		"--checkpoint-sha256", strings.Repeat("ab", 32),
		"--rpc", "http://127.0.0.1:1",
		"--trusting-period", "24h",
		"--trust-numerator", "1",
		"--trust-denominator", "3",
	})
	if err == nil || !strings.Contains(err.Error(), "checkpoint-max-age") {
		t.Fatalf("missing checkpoint max age was not rejected: %v", err)
	}
}
