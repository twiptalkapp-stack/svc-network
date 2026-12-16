package branding

import (
	"bytes"
	"strings"
	"testing"
)

func TestTaglineIsExact(t *testing.T) {
	const want = "INDEPENDENT. PERMISSIONLESS. VERIFIABLE."
	if Tagline != want {
		t.Fatalf("tagline = %q, want %q", Tagline, want)
	}
}

func TestBannerIsPlainWhenColorDisabled(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("TERM", "xterm-256color")

	var buf bytes.Buffer
	Banner(&buf)

	want := "SVC\nINDEPENDENT. PERMISSIONLESS. VERIFIABLE.\n\n"
	if got := buf.String(); got != want {
		t.Fatalf("banner = %q, want %q", got, want)
	}
}

func TestBannerHasNoANSIForNonFileWriter(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")

	var buf bytes.Buffer
	Banner(&buf)

	if strings.Contains(buf.String(), "\x1b[") {
		t.Fatalf("banner contains ANSI escapes for a non-terminal writer: %q", buf.String())
	}
}
