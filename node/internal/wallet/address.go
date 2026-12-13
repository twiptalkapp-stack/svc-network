package wallet

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strings"
)

// ParsePublicKey decodes a base64 ed25519 public key. Address derivation is
// public-key-only: callers never need to provide or export a private key.
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, fmt.Errorf("public_key is not valid base64: %w", err)
	}
	if len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public_key must be %d bytes, got %d", ed25519.PublicKeySize, len(b))
	}
	return ed25519.PublicKey(b), nil
}

// DeriveAddress derives the canonical SVC address from a base64 ed25519
// public key. The result is network-independent and is not a keystore or a
// network authorization.
func DeriveAddress(publicKeyB64 string) (string, error) {
	pub, err := ParsePublicKey(publicKeyB64)
	if err != nil {
		return "", err
	}
	return Address(pub), nil
}

// ValidateAddress returns a descriptive error when s is not a canonical SVC
// address. The format has no checksum and no network prefix; validation is
// therefore shape-only.
func ValidateAddress(s string) error {
	if len(s) != len(AddressPrefix)+AddressHexLen {
		return fmt.Errorf("address must be %d characters (%s + %d lowercase hex), got %d", len(AddressPrefix)+AddressHexLen, AddressPrefix, AddressHexLen, len(s))
	}
	if !strings.HasPrefix(s, AddressPrefix) {
		return fmt.Errorf("address must start with %q", AddressPrefix)
	}
	for i, c := range s[len(AddressPrefix):] {
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return fmt.Errorf("address character %d is not lowercase hex: %q", len(AddressPrefix)+i, c)
		}
	}
	return nil
}
