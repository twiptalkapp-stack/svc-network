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
