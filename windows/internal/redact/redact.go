// Package redact removes secrets from log lines and diagnostics output before
// they cross the IPC boundary or reach the dashboard. It is a safety net, not
// a licence to log secrets in the first place.
package redact

import (
	"regexp"
	"strings"
)

var patterns = []struct {
	re   *regexp.Regexp
	repl string
}{
	// Environment assignments that carry secrets.
	{
		re:   regexp.MustCompile(`(?i)\b(SVC_VALIDATOR_KEY_PASSPHRASE|SVC_KEY_PASSPHRASE|SVC_VAULT_PASSPHRASE|SVC_MAINNET_ACK)\s*=\s*("[^"]*"|'[^']*'|\S+)`),
		repl: `${1}=<redacted>`,
	},
	// JSON fields that carry secrets.
	{
		re:   regexp.MustCompile(`(?i)"(passphrase|private_key|priv_key|secret|seed|mnemonic|node_key|validator_key)"\s*:\s*"(?:[^"\\]|\\.)*"`),
		repl: `"${1}":"<redacted>"`,
	},
	// key=value or key: value forms, quoted or bare.
	{
		re:   regexp.MustCompile(`(?i)\b(passphrase|private[ _-]?key|secret|seed|mnemonic)\b\s*[:=]\s*("[^"]*"|'[^']*'|\S+)`),
		repl: `${1}=<redacted>`,
	},
	// Long bare hex/base64 blobs directly following a private-key label.
	{
		re:   regexp.MustCompile(`(?i)(priv_validator_key|private[ _-]?key|secret)\s*[:=]?\s*[A-Za-z0-9+/]{64,}={0,2}`),
		repl: `${1}=<redacted>`,
	},
	// PEM private-key headers. The body is redacted by Lines.
	{
		re:   regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
		repl: `-----BEGIN PRIVATE KEY-----<redacted>`,
	},
}

// Line redacts one log line.
func Line(s string) string {
	for _, p := range patterns {
		s = p.re.ReplaceAllString(s, p.repl)
	}
	return s
}

// Lines redacts a slice in place and returns it.
func Lines(lines []string) []string {
	inPEM := false
	for i, line := range lines {
		upper := strings.ToUpper(line)
		if !inPEM && strings.Contains(upper, "-----BEGIN") && strings.Contains(upper, "PRIVATE KEY") {
			inPEM = true
			lines[i] = "-----BEGIN PRIVATE KEY-----<redacted>"
			continue
		}
		if inPEM {
			if strings.Contains(upper, "-----END") && strings.Contains(upper, "PRIVATE KEY") {
				inPEM = false
				lines[i] = "-----END PRIVATE KEY-----<redacted>"
				continue
			}
			lines[i] = "<redacted>"
			continue
		}
		lines[i] = Line(line)
	}
	return lines
}
