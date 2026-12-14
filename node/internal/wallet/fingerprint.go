package wallet

import (
	"crypto/sha256"
	"encoding/hex"
)

// fingerprintDomain separates the display fingerprint from every other hash in
// the protocol, so the fingerprint can never be confused with address material.
const fingerprintDomain = "svc-address-fingerprint-v1|"

// Fingerprint returns a short display fingerprint for a canonical address.
//
// It is a second, domain-separated hash of the address string. It is a display
// aid only: it is never part of the address, never parsed by validation, never
// signed and never used on-chain. A wrong address has a different fingerprint
// with high probability, which lets two people compare the full address out of
// band.
func Fingerprint(address string) (string, error) {
	if err := ValidateAddress(address); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(fingerprintDomain + address))
	h := hex.EncodeToString(sum[:4])
	return h[:4] + "-" + h[4:], nil
}
