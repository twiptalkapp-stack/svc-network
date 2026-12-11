package genesis

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"testing"
	"time"
)

// deterministicValidator returns a distinct validator with the same power so a
// large set can be built without generating keys from an external source.
func deterministicValidator(i int) Validator {
	var seed [ed25519.SeedSize]byte
	seed[0] = 0xA5
	binary.BigEndian.PutUint64(seed[len(seed)-8:], uint64(i)+1)
	priv := ed25519.NewKeyFromSeed(seed[:])
	pub := priv.Public().(ed25519.PublicKey)
	return Validator{
		Name:      fmt.Sprintf("v%d", i),
		PubKeyB64: base64.StdEncoding.EncodeToString(pub),
		Power:     1,
	}
}

// There is no fixed validator-count ceiling in genesis construction. The only
// hard limits are the consensus engine's total voting power limit and the
// resources of the machine building the document.
func TestBuildAcceptsLargeValidatorSetsWithoutFixedCeiling(t *testing.T) {
	for _, n := range []int{1, 101, 128, 256, 512, 1024} {
		n := n
		t.Run(fmt.Sprintf("%d_validators", n), func(t *testing.T) {
			validators := make([]Validator, n)
			for i := range validators {
				validators[i] = deterministicValidator(i)
			}
			doc, err := Build(Options{
				ChainID:     "svc-local-large-set-1",
				NetworkID:   "svc-local-large-set-1",
				GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
				Validators:  validators,
				Allocations: allocationsForTest(t),
			})
			if err != nil {
				t.Fatalf("%d validators rejected: %v", n, err)
			}
			if len(doc.Validators) != n {
				t.Fatalf("genesis has %d validators, want %d", len(doc.Validators), n)
			}
			if err := Validate(doc); err != nil {
				t.Fatalf("%d-validator genesis failed validation: %v", n, err)
			}
		})
	}
}

func TestBuildRejectsEmptyValidatorSet(t *testing.T) {
	_, err := Build(Options{
		ChainID:     "svc-local-empty-set-1",
		NetworkID:   "svc-local-empty-set-1",
		GenesisTime: time.Unix(1_700_000_000, 0).UTC(),
		Allocations: allocationsForTest(t),
	})
	if err == nil {
		t.Fatal("genesis with no validators was accepted")
	}
}
