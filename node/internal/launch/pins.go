package launch

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// ParsePinnedHex validates a founder-published SHA-256 value. The value is
// compared case-insensitively, so an upper-case publication is accepted. An
// empty value means the caller did not pin anything.
func ParsePinnedHex(flag, value string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) != 64 {
		return "", fmt.Errorf("%s must be 64 hex characters, got %d", flag, len(trimmed))
	}
	if _, err := hex.DecodeString(trimmed); err != nil {
		return "", fmt.Errorf("%s must be 64 hex characters: %w", flag, err)
	}
	return trimmed, nil
}

// CheckPin compares a published value with the value computed from the artefact.
// A mismatch prints both so the operator can tell a substituted bundle from a
// wrong publication without rerunning anything.
func CheckPin(flag, want, got string) error {
	if want == "" {
		return nil
	}
	if !strings.EqualFold(want, got) {
		return fmt.Errorf("%s mismatch: published %s, computed %s", flag, want, got)
	}
	return nil
}
