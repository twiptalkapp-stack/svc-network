package launch

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// ReleaseTrustSet is the founder-approved release-signing root. The keys and
// threshold are governance decisions, not defaults. A mainnet bundle is
// accepted only when its signature chains to this set; the public key carried
// inside the bundle is never trusted by itself.
type ReleaseTrustSet struct {
	SchemaVersion int          `json:"schema_version"`
	Threshold     int          `json:"threshold"`
	Keys          []ReleaseKey `json:"keys"`
}

type ReleaseKey struct {
	ID        string `json:"id"`
	PublicKey string `json:"public_key"`
}

func LoadReleaseTrust(path string) (*ReleaseTrustSet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return DecodeReleaseTrust(f)
}

func DecodeReleaseTrust(r io.Reader) (*ReleaseTrustSet, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var t ReleaseTrustSet
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("decode release trust set: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing data after release trust set")
	}
	if t.SchemaVersion != 1 {
		return nil, fmt.Errorf("unsupported release trust schema_version %d", t.SchemaVersion)
	}
	if t.Threshold < 1 {
		return nil, fmt.Errorf("release trust threshold must be at least 1")
	}
	if t.Threshold > len(t.Keys) {
		return nil, fmt.Errorf("release trust threshold %d exceeds the %d configured keys", t.Threshold, len(t.Keys))
	}
	if len(t.Keys) == 0 || len(t.Keys) > 32 {
		return nil, fmt.Errorf("release trust set must contain between 1 and 32 keys")
	}
	seen := map[string]bool{}
	seenPub := map[string]string{}
	for _, k := range t.Keys {
		if err := releasePlaceholder("release key id", k.ID); err != nil {
			return nil, err
		}
		if seen[k.ID] {
			return nil, fmt.Errorf("duplicate release key id %q", k.ID)
		}
		seen[k.ID] = true
		raw, err := base64.StdEncoding.DecodeString(k.PublicKey)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("release key %s is not a base64 ed25519 public key", k.ID)
		}
		if prev, ok := seenPub[string(raw)]; ok {
			return nil, fmt.Errorf("release keys %q and %q share one public key", prev, k.ID)
		}
		seenPub[string(raw)] = k.ID
	}
	return &t, nil
}

func releasePlaceholder(field, value string) error {
	v := strings.TrimSpace(value)
	if v == "" {
		return fmt.Errorf("%s is required", field)
	}
	lower := strings.ToLower(v)
	for _, tok := range []string{"required", "placeholder", "changeme", "change_me", "tbd", "todo", "xxx", "replace_me"} {
		if strings.Contains(lower, tok) {
			return fmt.Errorf("%s still contains the placeholder %q", field, tok)
		}
	}
	if strings.ContainsAny(v, "<>") {
		return fmt.Errorf("%s still contains a template marker", field)
	}
	return nil
}

// Verify checks that the bundle signatures are produced by the configured
// threshold of trusted release keys. It returns the distinct key IDs that
// signed, in trust-set order.
func (t *ReleaseTrustSet) Verify(b *Bundle) ([]string, error) {
	if t == nil {
		return nil, fmt.Errorf("release trust set is required")
	}
	if b == nil {
		return nil, fmt.Errorf("launch bundle is nil")
	}
	sigs := append([]Signature(nil), b.Signatures...)
	if b.Signature != nil {
		sigs = append(sigs, *b.Signature)
	}
	if len(sigs) == 0 {
		return nil, fmt.Errorf("mainnet launch bundle must be signed")
	}
	trusted := map[string]ed25519.PublicKey{}
	order := make([]string, 0, len(t.Keys))
	for _, k := range t.Keys {
		raw, _ := base64.StdEncoding.DecodeString(k.PublicKey)
		trusted[k.ID] = ed25519.PublicKey(raw)
		order = append(order, k.ID)
	}
	raw, err := b.canonical()
	if err != nil {
		return nil, err
	}
	valid := map[string]bool{}
	countedKeys := map[string]bool{}
	for _, s := range sigs {
		pub, ok := trusted[s.KeyID]
		if !ok {
			continue
		}
		key := string(pub)
		if countedKeys[key] {
			continue
		}
		sig, err := base64.StdEncoding.DecodeString(s.Signature)
		if err != nil || len(sig) != ed25519.SignatureSize {
			return nil, fmt.Errorf("launch bundle signature for key %q is not base64 ed25519", s.KeyID)
		}
		if s.PublicKey != "" {
			declared, err := base64.StdEncoding.DecodeString(s.PublicKey)
			if err != nil || !ed25519.PublicKey(declared).Equal(pub) {
				return nil, fmt.Errorf("launch bundle public key does not match trusted key %q", s.KeyID)
			}
		}
		if !ed25519.Verify(pub, raw, sig) {
			return nil, fmt.Errorf("launch bundle signature verification failed for key %q", s.KeyID)
		}
		countedKeys[key] = true
		valid[s.KeyID] = true
	}
	var signers []string
	for _, id := range order {
		if valid[id] {
			signers = append(signers, id)
		}
	}
	if len(countedKeys) < t.Threshold {
		return nil, fmt.Errorf("launch bundle has %d valid distinct trusted key(s), threshold is %d", len(countedKeys), t.Threshold)
	}
	return signers, nil
}
