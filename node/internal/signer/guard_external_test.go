package signer

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type memoryExternalSigner struct {
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
	wm   Watermark
}

func (s *memoryExternalSigner) PublicKey() (ed25519.PublicKey, error) { return s.pub, nil }
func (s *memoryExternalSigner) Mode() string                          { return "hsm" }
func (s *memoryExternalSigner) Sign([]byte) ([]byte, error) {
	return nil, fmt.Errorf("legacy Sign must not be used for an external signer")
}
func (s *memoryExternalSigner) Watermark() (Watermark, error) { return s.wm, nil }
func (s *memoryExternalSigner) SignRequest(req Request) ([]byte, error) {
	if compareHRS(req.Height, req.Round, req.Step, s.wm.Height, s.wm.Round, s.wm.Step) < 0 {
		return nil, ErrRegression
	}
	sig := ed25519.Sign(s.priv, req.SignBytes)
	s.wm = Watermark{Height: req.Height, Round: req.Round, Step: req.Step}
	return sig, nil
}

func TestGuardUsesExternalWatermarkAndDetectsRollback(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ext := &memoryExternalSigner{priv: priv, pub: pub}
	statePath := filepath.Join(t.TempDir(), "signer-state.json")
	chain := "svc-test-external-1"

	g, err := NewGuard(ext, statePath, chain)
	if err != nil {
		t.Fatal(err)
	}
	for h := int64(1); h <= 2; h++ {
		if _, err := g.SignConsensus(Request{ChainID: chain, Height: h, Step: StepPrevote, SignBytes: []byte(fmt.Sprintf("block-%d", h))}); err != nil {
			t.Fatalf("height %d: %v", h, err)
		}
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}

	g2, err := NewGuard(ext, statePath, chain)
	if err != nil {
		t.Fatalf("matching external watermark rejected: %v", err)
	}
	_ = g2.Close()

	// Simulate restoring an older local snapshot while the device stays at
	// height 2. The guard must refuse to start.
	if err := os.Remove(statePath); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGuard(ext, statePath, chain); err == nil {
		t.Fatal("guard accepted a rolled-back local state against a higher device watermark")
	}

	// Simulate a rolled-back device with a higher local state.
	ext.wm = Watermark{}
	g3, err := NewGuard(ext, statePath, chain)
	if err != nil {
		t.Fatalf("fresh local and device state should match: %v", err)
	}
	_ = g3.Close()
}

func TestGuardResumesUnsignedReservationWithExternalBehind(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ext := &memoryExternalSigner{priv: priv, pub: pub}
	statePath := filepath.Join(t.TempDir(), "signer-state.json")
	chain := "svc-test-reservation-1"
	g, err := NewGuard(ext, statePath, chain)
	if err != nil {
		t.Fatal(err)
	}
	first := Request{ChainID: chain, Height: 1, Step: StepPrevote, SignBytes: []byte("block-1")}
	if _, err := g.SignConsensus(first); err != nil {
		t.Fatal(err)
	}
	// Simulate a crash after the reservation for height 2 was durable but before
	// the device signed. The local state is reserved at 2; the device is at 1.
	second := Request{ChainID: chain, Height: 2, Step: StepPrevote, SignBytes: []byte("block-2")}
	hash := sha256.Sum256(second.SignBytes)
	reserved := State{
		SchemaVersion: stateSchemaVersion, ChainID: chain,
		PublicKey: base64.StdEncoding.EncodeToString(pub),
		Height:    2, Step: StepPrevote, PayloadHash: hex.EncodeToString(hash[:]), Reserved: true,
	}
	if err := g.persist(reserved); err != nil {
		t.Fatal(err)
	}
	g.state = reserved
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	g2, err := NewGuard(ext, statePath, chain)
	if err != nil {
		t.Fatalf("unsigned reservation with device behind was rejected: %v", err)
	}
	defer g2.Close()
	if _, err := g2.SignConsensus(second); err != nil {
		t.Fatalf("resume unsigned reservation: %v", err)
	}
	wm, err := ext.Watermark()
	if err != nil {
		t.Fatal(err)
	}
	if wm != (Watermark{Height: 2, Step: StepPrevote}) {
		t.Fatalf("device watermark = %+v, want height 2 prevote", wm)
	}
}
