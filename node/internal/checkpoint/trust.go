package checkpoint

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

// PublisherSignature is one publisher's detached signature over the checkpoint
// hash. KeyID names an out-of-band trusted publisher key.
type PublisherSignature struct {
	KeyID     string `json:"key_id"`
	Signature string `json:"signature"`
}

// SignedCheckpoint is a checkpoint plus detached publisher signatures. It is a
// distribution artifact, not a trust anchor by itself.
type SignedCheckpoint struct {
	Checkpoint Checkpoint           `json:"checkpoint"`
	Signatures []PublisherSignature `json:"signatures"`
}

// TrustPolicy is the explicit weak-subjectivity trust configuration. No field
// has a default and none is approved for mainnet by this build.
type TrustPolicy struct {
	MaxAge             time.Duration
	TrustedPublishers  map[string]string // key ID -> base64 ed25519 public key
	PublisherThreshold int
}

func (p TrustPolicy) Validate() error {
	if p.MaxAge <= 0 {
		return fmt.Errorf("max_age must be greater than zero")
	}
	if p.PublisherThreshold < 1 {
		return fmt.Errorf("publisher_threshold must be at least 1")
	}
	if len(p.TrustedPublishers) < p.PublisherThreshold {
		return fmt.Errorf("trusted_publishers has %d keys, fewer than publisher_threshold %d", len(p.TrustedPublishers), p.PublisherThreshold)
	}
	seen := map[string]string{}
	for id, key := range p.TrustedPublishers {
		if strings.TrimSpace(id) == "" || len(id) > 64 {
			return fmt.Errorf("publisher key id %q is invalid", id)
		}
		raw, err := base64.StdEncoding.DecodeString(key)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return fmt.Errorf("publisher %q key is not a base64 ed25519 public key", id)
		}
		if prev, ok := seen[string(raw)]; ok {
			return fmt.Errorf("publishers %q and %q share the same public key", prev, id)
		}
		seen[string(raw)] = id
	}
	return nil
}

// VerifyFreshness rejects a checkpoint older than MaxAge or created in the
// future. Age is measured from created_at, not the block timestamp, so an old
// block with a fresh publication is still acceptable.
func (p TrustPolicy) VerifyFreshness(c Checkpoint, now time.Time) error {
	if p.MaxAge <= 0 {
		return fmt.Errorf("max_age must be greater than zero")
	}
	if err := c.Validate(); err != nil {
		return err
	}
	created, err := time.Parse(time.RFC3339, c.CreatedAt)
	if err != nil {
		return fmt.Errorf("checkpoint created_at: %w", err)
	}
	if created.After(now) {
		return fmt.Errorf("checkpoint created_at %s is in the future relative to %s", c.CreatedAt, now.UTC().Format(time.RFC3339))
	}
	if age := now.Sub(created); age > p.MaxAge {
		return fmt.Errorf("checkpoint is stale: created_at %s is older than max_age %s", c.CreatedAt, p.MaxAge)
	}
	return nil
}

func checkpointSigningBytes(hash string) []byte {
	return []byte("SVC-CHECKPOINT/1\n" + strings.ToLower(hash))
}

// SignCheckpoint signs the canonical checkpoint hash for one publisher.
func SignCheckpoint(c Checkpoint, keyID string, priv ed25519.PrivateKey) (PublisherSignature, error) {
	hash, err := c.Hash()
	if err != nil {
		return PublisherSignature{}, err
	}
	if strings.TrimSpace(keyID) == "" {
		return PublisherSignature{}, fmt.Errorf("key_id is required")
	}
	if len(priv) != ed25519.PrivateKeySize {
		return PublisherSignature{}, fmt.Errorf("publisher private key must be an ed25519 private key")
	}
	return PublisherSignature{
		KeyID:     keyID,
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, checkpointSigningBytes(hash))),
	}, nil
}

// VerifySignatures requires at least PublisherThreshold distinct trusted
// publisher signatures over the checkpoint hash. Unknown keys, duplicate keys
// and invalid signatures are rejected rather than ignored.
func (p TrustPolicy) VerifySignatures(c Checkpoint, signatures []PublisherSignature) error {
	if err := p.Validate(); err != nil {
		return err
	}
	hash, err := c.Hash()
	if err != nil {
		return err
	}
	msg := checkpointSigningBytes(hash)
	seen := map[string]bool{}
	valid := 0
	for _, s := range signatures {
		keyText, ok := p.TrustedPublishers[s.KeyID]
		if !ok {
			return fmt.Errorf("checkpoint signature uses untrusted publisher %q", s.KeyID)
		}
		if seen[s.KeyID] {
			return fmt.Errorf("duplicate checkpoint signature from publisher %q", s.KeyID)
		}
		seen[s.KeyID] = true
		key, err := base64.StdEncoding.DecodeString(keyText)
		if err != nil || len(key) != ed25519.PublicKeySize {
			return fmt.Errorf("publisher %q key is invalid", s.KeyID)
		}
		sig, err := base64.StdEncoding.DecodeString(s.Signature)
		if err != nil || len(sig) != ed25519.SignatureSize {
			return fmt.Errorf("publisher %q signature is invalid", s.KeyID)
		}
		if !ed25519.Verify(ed25519.PublicKey(key), msg, sig) {
			return fmt.Errorf("publisher %q signature does not verify", s.KeyID)
		}
		valid++
	}
	if valid < p.PublisherThreshold {
		return fmt.Errorf("checkpoint has %d valid publisher signatures, need %d", valid, p.PublisherThreshold)
	}
	return nil
}
