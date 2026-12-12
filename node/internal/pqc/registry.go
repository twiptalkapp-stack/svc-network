// Package pqc records post-quantum algorithm metadata and encoding limits. It
// is deliberately not wired into consensus, transactions, addresses or keys.
// No post-quantum scheme is approved for SVC mainnet by this build.
package pqc

import (
	"fmt"
	"sort"
)

// Algorithm is a stable identifier used by future transaction and key
// envelopes. Identifiers are never inferred from key length.
type Algorithm string

const (
	MLKEM768   Algorithm = "ml-kem-768"
	MLKEM1024  Algorithm = "ml-kem-1024"
	MLDSA44    Algorithm = "ml-dsa-44"
	MLDSA65    Algorithm = "ml-dsa-65"
	MLDSA87    Algorithm = "ml-dsa-87"
	SLHDSA128s Algorithm = "slh-dsa-sha2-128s"
	SLHDSA128f Algorithm = "slh-dsa-sha2-128f"
)

// Kind separates key encapsulation from digital signatures.
type Kind string

const (
	KindKEM       Kind = "kem"
	KindSignature Kind = "signature"
)

// Spec is the fixed encoding profile from the cited standard. Byte lengths are
// consensus-relevant if a scheme is ever activated.
type Spec struct {
	Algorithm         Algorithm `json:"algorithm"`
	Kind              Kind      `json:"kind"`
	Standard          string    `json:"standard"`
	NISTCategory      int       `json:"nist_category"`
	PublicKeyBytes    int       `json:"public_key_bytes"`
	PrivateKeyBytes   int       `json:"private_key_bytes"`
	SignatureBytes    int       `json:"signature_bytes,omitempty"`
	CiphertextBytes   int       `json:"ciphertext_bytes,omitempty"`
	SharedSecretBytes int       `json:"shared_secret_bytes,omitempty"`
}

var registry = map[Algorithm]Spec{
	MLKEM768: {
		Algorithm: MLKEM768, Kind: KindKEM, Standard: "FIPS 203", NISTCategory: 3,
		PublicKeyBytes: 1184, PrivateKeyBytes: 2400, CiphertextBytes: 1088, SharedSecretBytes: 32,
	},
	MLKEM1024: {
		Algorithm: MLKEM1024, Kind: KindKEM, Standard: "FIPS 203", NISTCategory: 5,
		PublicKeyBytes: 1568, PrivateKeyBytes: 3168, CiphertextBytes: 1568, SharedSecretBytes: 32,
	},
	MLDSA44: {
		Algorithm: MLDSA44, Kind: KindSignature, Standard: "FIPS 204", NISTCategory: 2,
		PublicKeyBytes: 1312, PrivateKeyBytes: 2560, SignatureBytes: 2420,
	},
	MLDSA65: {
		Algorithm: MLDSA65, Kind: KindSignature, Standard: "FIPS 204", NISTCategory: 3,
		PublicKeyBytes: 1952, PrivateKeyBytes: 4032, SignatureBytes: 3309,
	},
	MLDSA87: {
		Algorithm: MLDSA87, Kind: KindSignature, Standard: "FIPS 204", NISTCategory: 5,
		PublicKeyBytes: 2592, PrivateKeyBytes: 4896, SignatureBytes: 4627,
	},
	SLHDSA128s: {
		Algorithm: SLHDSA128s, Kind: KindSignature, Standard: "FIPS 205", NISTCategory: 1,
		PublicKeyBytes: 32, PrivateKeyBytes: 64, SignatureBytes: 7856,
	},
	SLHDSA128f: {
		Algorithm: SLHDSA128f, Kind: KindSignature, Standard: "FIPS 205", NISTCategory: 1,
		PublicKeyBytes: 32, PrivateKeyBytes: 64, SignatureBytes: 17088,
	},
}

// Lookup returns the fixed profile. Unknown identifiers are rejected; the
// caller must not guess an algorithm from a key or signature length.
func Lookup(a Algorithm) (Spec, error) {
	spec, ok := registry[a]
	if !ok {
		return Spec{}, fmt.Errorf("unknown post-quantum algorithm %q", a)
	}
	return spec, nil
}

// Algorithms returns the registry identifiers in stable order.
func Algorithms() []Algorithm {
	out := make([]Algorithm, 0, len(registry))
	for a := range registry {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func validate(a Algorithm, kind Kind, what string, got int) error {
	spec, err := Lookup(a)
	if err != nil {
		return err
	}
	if spec.Kind != kind {
		return fmt.Errorf("algorithm %q is a %s, not a %s", a, spec.Kind, kind)
	}
	want := spec.PublicKeyBytes
	switch what {
	case "signature":
		want = spec.SignatureBytes
	case "ciphertext":
		want = spec.CiphertextBytes
	}
	if got != want {
		return fmt.Errorf("%s %s length = %d, want %d", a, what, got, want)
	}
	return nil
}

// ValidatePublicKey checks the exact encoded public-key length.
func ValidatePublicKey(a Algorithm, key []byte) error {
	return validate(a, mustKind(a), "public key", len(key))
}

// ValidateSignature checks the exact encoded signature length for a signature
// scheme. KEM identifiers are rejected.
func ValidateSignature(a Algorithm, sig []byte) error {
	return validate(a, KindSignature, "signature", len(sig))
}

// ValidateCiphertext checks the exact ML-KEM ciphertext length.
func ValidateCiphertext(a Algorithm, ct []byte) error {
	return validate(a, KindKEM, "ciphertext", len(ct))
}

func mustKind(a Algorithm) Kind {
	spec, err := Lookup(a)
	if err != nil {
		return ""
	}
	return spec.Kind
}
