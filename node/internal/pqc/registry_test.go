package pqc

import (
	"strings"
	"testing"
)

func TestRegistryIsExplicitAndComplete(t *testing.T) {
	got := Algorithms()
	if len(got) != 7 {
		t.Fatalf("algorithms = %v", got)
	}
	for _, a := range got {
		spec, err := Lookup(a)
		if err != nil {
			t.Fatal(err)
		}
		if spec.Standard == "" || spec.NISTCategory < 1 || spec.PublicKeyBytes <= 0 || spec.PrivateKeyBytes <= 0 {
			t.Fatalf("incomplete spec for %s: %+v", a, spec)
		}
		switch spec.Kind {
		case KindKEM:
			if spec.CiphertextBytes <= 0 || spec.SharedSecretBytes <= 0 || spec.SignatureBytes != 0 {
				t.Fatalf("invalid KEM spec for %s: %+v", a, spec)
			}
		case KindSignature:
			if spec.SignatureBytes <= 0 || spec.CiphertextBytes != 0 {
				t.Fatalf("invalid signature spec for %s: %+v", a, spec)
			}
		default:
			t.Fatalf("unknown kind for %s", a)
		}
	}
}

func TestValidateEncodings(t *testing.T) {
	for _, a := range Algorithms() {
		spec, _ := Lookup(a)
		if err := ValidatePublicKey(a, make([]byte, spec.PublicKeyBytes)); err != nil {
			t.Fatalf("%s public key: %v", a, err)
		}
		if err := ValidatePublicKey(a, make([]byte, spec.PublicKeyBytes+1)); err == nil {
			t.Fatalf("%s accepted a wrong public key length", a)
		}
		if spec.Kind == KindSignature {
			if err := ValidateSignature(a, make([]byte, spec.SignatureBytes)); err != nil {
				t.Fatalf("%s signature: %v", a, err)
			}
			if err := ValidateSignature(a, make([]byte, spec.SignatureBytes-1)); err == nil {
				t.Fatalf("%s accepted a wrong signature length", a)
			}
		} else {
			if err := ValidateCiphertext(a, make([]byte, spec.CiphertextBytes)); err != nil {
				t.Fatalf("%s ciphertext: %v", a, err)
			}
			if err := ValidateCiphertext(a, make([]byte, spec.CiphertextBytes+1)); err == nil {
				t.Fatalf("%s accepted a wrong ciphertext length", a)
			}
			if err := ValidateSignature(a, make([]byte, 1)); err == nil || !strings.Contains(err.Error(), "not a signature") {
				t.Fatalf("%s accepted a signature check: %v", a, err)
			}
		}
	}
}

func TestUnknownAlgorithmRejected(t *testing.T) {
	if _, err := Lookup("rsa-2048"); err == nil {
		t.Fatal("unknown algorithm accepted")
	}
	if err := ValidatePublicKey("rsa-2048", nil); err == nil {
		t.Fatal("unknown algorithm accepted by public key validation")
	}
}
