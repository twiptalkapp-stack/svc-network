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
	return s.priv.Public().(ed25519.PublicKey), nil
}

func (s *FileSigner) Sign(msg []byte) ([]byte, error) {
	return ed25519.Sign(s.priv, msg), nil
}

func (s *FileSigner) Mode() string { return "file-dev-only" }
