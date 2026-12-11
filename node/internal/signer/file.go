package signer

import (
	"crypto/ed25519"
	"fmt"

	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
)

// FileSigner reads a CometBFT priv_validator_key.json from local disk. It is a
// devnet convenience only: the key is plaintext in process memory and the host
// is trusted. A production signer must implement Signer over an HSM, KMS or an
// independently operated remote signer.
type FileSigner struct {
	priv ed25519.PrivateKey
	path string
}

func NewFileSigner(path string) (*FileSigner, error) {
	priv, err := keys.LoadConsensus(path)
	if err != nil {
		return nil, fmt.Errorf("load consensus key: %w", err)
	}
	return &FileSigner{priv: priv, path: path}, nil
}

func (s *FileSigner) PublicKey() (ed25519.PublicKey, error) {
	if len(s.priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("file signer is closed")
	}
	return s.priv.Public().(ed25519.PublicKey), nil
}

func (s *FileSigner) Sign(msg []byte) ([]byte, error) {
	if len(s.priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("file signer is closed")
	}
	return ed25519.Sign(s.priv, msg), nil
}

func (s *FileSigner) Mode() string { return "file-dev-only" }

// Close zeroes the in-memory private key. This is best-effort only: Go may
// retain copies, so it does not replace an HSM or an isolated signer host.
func (s *FileSigner) Close() error {
	for i := range s.priv {
		s.priv[i] = 0
	}
	s.priv = nil
	return nil
}
