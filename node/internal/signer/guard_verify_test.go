package signer

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type badSigner struct {
	pub ed25519.PublicKey
}

func newBadSigner(seed byte) *badSigner {
	s := newTestSigner(seed)
	return &badSigner{pub: s.priv.Public().(ed25519.PublicKey)}
}

func (b *badSigner) PublicKey() (ed25519.PublicKey, error) { return b.pub, nil }
func (b *badSigner) Sign([]byte) ([]byte, error)           { return make([]byte, ed25519.SignatureSize), nil }
func (b *badSigner) Mode() string                          { return "bad-test" }

func TestFileSignerCloseZeroesKeyAndRejectsUse(t *testing.T) {
	dir := t.TempDir()
	s := newTestSigner(13)
	pub := s.priv.Public().(ed25519.PublicKey)
	doc := map[string]any{
		"address":  upperHexSHA256Prefix(pub),
		"pub_key":  map[string]string{"type": "tendermint/PubKeyEd25519", "value": base64.StdEncoding.EncodeToString(pub)},
		"priv_key": map[string]string{"type": "tendermint/PrivKeyEd25519", "value": base64.StdEncoding.EncodeToString(s.priv)},
	}
	path := filepath.Join(dir, "priv_validator_key.json")
	if err := os.WriteFile(path, mustJSON(t, doc), 0o600); err != nil {
		t.Fatal(err)
	}
	fs, err := NewFileSigner(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.PublicKey(); err != nil {
		t.Fatal(err)
	}
	if err := fs.Close(); err != nil {
		t.Fatal(err)
	}
	if len(fs.priv) != 0 {
		t.Fatal("file signer private key was not cleared")
	}
	if _, err := fs.Sign([]byte("hello")); err == nil {
		t.Fatal("closed file signer still signed")
	}
}

func TestGuardRejectsSignatureThatDoesNotVerify(t *testing.T) {
	path := filepath.Join(t.TempDir(), "signer-state.json")
	g, err := NewGuard(newBadSigner(9), path, "svc-local-signer-test-1")
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	_, err = g.SignConsensus(Request{
		ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a"),
	})
	if !errors.Is(err, ErrState) || !strings.Contains(err.Error(), "does not verify") {
		t.Fatalf("invalid signer signature was accepted: %v", err)
	}
	st, err := ReadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Signature != "" {
		t.Fatalf("invalid signature was persisted: %q", st.Signature)
	}
}

func TestGuardRejectsStoredSignatureThatDoesNotVerify(t *testing.T) {
	g, _, path := newTestGuard(t)
	req := Request{ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a")}
	if _, err := g.SignConsensus(req); err != nil {
		t.Fatal(err)
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(path)
	if err != nil {
		t.Fatal(err)
	}
	st.Signature = base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	if err := os.WriteFile(path, mustJSON(t, st), 0o600); err != nil {
		t.Fatal(err)
	}
	g2, err := NewGuard(newTestSigner(7), path, g.ChainID())
	if err != nil {
		t.Fatal(err)
	}
	defer g2.Close()
	if _, err := g2.SignConsensus(req); !errors.Is(err, ErrState) || !strings.Contains(err.Error(), "does not verify") {
		t.Fatalf("stored invalid signature was accepted: %v", err)
	}
}
