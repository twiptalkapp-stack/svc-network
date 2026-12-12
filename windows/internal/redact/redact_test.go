package redact

import (
	"strings"
	"testing"
)

func TestRedactsEnvironmentSecrets(t *testing.T) {
	in := "SVC_VALIDATOR_KEY_PASSPHRASE=hunter2 starting node"
	out := Line(in)
	if strings.Contains(out, "hunter2") {
		t.Fatalf("passphrase leaked: %s", out)
	}
	if !strings.Contains(out, "<redacted>") {
		t.Fatalf("expected redaction marker: %s", out)
	}
}

func TestRedactsJSONSecrets(t *testing.T) {
	in := `{"priv_key":"AAAA","passphrase":"hunter2","height":42}`
	out := Line(in)
	if strings.Contains(out, "AAAA") || strings.Contains(out, "hunter2") {
		t.Fatalf("secret leaked: %s", out)
	}
	if !strings.Contains(out, `"height":42`) {
		t.Fatalf("benign field was removed: %s", out)
	}
}

func TestRedactsKeyValueSecrets(t *testing.T) {
	in := "private_key = abcdef123456 and seed: 'word word'"
	out := Line(in)
	if strings.Contains(out, "abcdef123456") || strings.Contains(out, "word word") {
		t.Fatalf("secret leaked: %s", out)
	}
}

func TestRedactsLongHexAfterPrivateKeyLabel(t *testing.T) {
	secret := strings.Repeat("ab", 40)
	out := Line("private key " + secret)
	if strings.Contains(out, secret) {
		t.Fatalf("long key leaked: %s", out)
	}
}

func TestPreservesBenignLogLine(t *testing.T) {
	in := "I[2026-01-01] committed block height=12345 hash=ABCDEF"
	if got := Line(in); got != in {
		t.Fatalf("benign line changed: %q -> %q", in, got)
	}
}

func TestLinesRedactsEachLine(t *testing.T) {
	lines := Lines([]string{"passphrase=one", "height=2"})
	if strings.Contains(lines[0], "one") {
		t.Fatalf("first line leaked: %s", lines[0])
	}
	if lines[1] != "height=2" {
		t.Fatalf("benign line changed: %s", lines[1])
	}
}

func TestLinesRedactsPEMPrivateKeyBlock(t *testing.T) {
	lines := Lines([]string{
		"before",
		"-----BEGIN PRIVATE KEY-----",
		"QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVo=",
		"-----END PRIVATE KEY-----",
		"after",
	})
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVo=") {
		t.Fatalf("PEM body leaked: %s", joined)
	}
	if lines[0] != "before" || lines[len(lines)-1] != "after" {
		t.Fatalf("benign lines changed: %#v", lines)
	}
}
