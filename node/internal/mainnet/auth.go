package mainnet

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
)

// TrustSet is the founder-approved set of authorization keys and the number of
// distinct signatures required. The keys and threshold are decisions, not
// defaults.
type TrustSet struct {
	Threshold int          `json:"threshold"`
	Keys      []TrustedKey `json:"keys"`
}

type TrustedKey struct {
	ID        string `json:"id"`
	PublicKey string `json:"public_key"`
}

func LoadTrustSet(path string) (*TrustSet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return DecodeTrustSet(f)
}

func DecodeTrustSet(r io.Reader) (*TrustSet, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var t TrustSet
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("decode trust set: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing data after trust set")
	}
	if t.Threshold < 1 {
		return nil, fmt.Errorf("trust threshold must be at least 1")
	}
	if t.Threshold > len(t.Keys) {
		return nil, fmt.Errorf("trust threshold %d exceeds the %d configured keys", t.Threshold, len(t.Keys))
	}
	seen := map[string]bool{}
	seenPub := map[string]string{}
	for _, k := range t.Keys {
		if err := placeholder("trust key id", k.ID); err != nil {
			return nil, err
		}
		if seen[k.ID] {
			return nil, fmt.Errorf("duplicate trust key id %q", k.ID)
		}
		seen[k.ID] = true
		raw, err := base64.StdEncoding.DecodeString(k.PublicKey)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("trust key %s is not a base64 ed25519 public key", k.ID)
		}
		if prev, ok := seenPub[string(raw)]; ok {
			return nil, fmt.Errorf("trust keys %q and %q share one public key", prev, k.ID)
		}
		seenPub[string(raw)] = k.ID
	}
	return &t, nil
}

// AuthorizationMessage is the exact byte string a founder signs. It binds the
// approval to the canonical manifest digest.
func AuthorizationMessage(digest string) []byte {
	return []byte("svc-mainnet-authorization-v1\n" + digest)
}

// AuthorizationStatement returns the canonical manifest digest and the exact
// bytes a founder signs. The digest excludes any attached authorization, so the
// statement can be produced before signing. Signers must sign these bytes
// verbatim: no extra newline, whitespace or re-encoding.
func AuthorizationStatement(m *Manifest) (digest string, statement []byte, err error) {
	if m == nil {
		return "", nil, fmt.Errorf("manifest is required")
	}
	if err := Validate(m); err != nil {
		return "", nil, err
	}
	digest, err = Digest(m)
	if err != nil {
		return "", nil, err
	}
	return digest, AuthorizationMessage(digest), nil
}

// AuthorizationReport is non-secret evidence about one authorization check. It
// lists which trusted keys produced a valid signature and which signature
// entries were unknown or invalid, so a ceremony can be audited without
// exposing any key material.
type AuthorizationReport struct {
	Digest              string   `json:"digest"`
	DecisionID          string   `json:"decision_id"`
	Threshold           int      `json:"threshold"`
	ValidKeys           int      `json:"valid_keys"`
	VerifiedKeyIDs      []string `json:"verified_key_ids"`
	UnknownKeyIDs       []string `json:"unknown_key_ids"`
	InvalidSignatureIDs []string `json:"invalid_signature_key_ids"`
}

// VerifyAuthorizationReport verifies the authorization and returns the audit
// report. It returns the report even when the threshold is not met, so the
// caller can record why verification failed. The error is authoritative: a
// non-nil error means the authorization is not valid.
func VerifyAuthorizationReport(m *Manifest, trust *TrustSet) (*AuthorizationReport, error) {
	if m == nil || trust == nil {
		return nil, fmt.Errorf("manifest and trust set are required")
	}
	if err := Validate(m); err != nil {
		return nil, err
	}
	if m.Authorization == nil {
		return nil, fmt.Errorf("manifest has no authorization envelope")
	}
	if m.Authorization.DecisionID != m.Activation.DecisionID {
		return nil, fmt.Errorf("authorization decision does not match activation decision")
	}
	digest, err := Digest(m)
	if err != nil {
		return nil, err
	}
	msg := AuthorizationMessage(digest)
	trusted := map[string]ed25519.PublicKey{}
	for _, k := range trust.Keys {
		raw, _ := base64.StdEncoding.DecodeString(k.PublicKey)
		trusted[k.ID] = ed25519.PublicKey(raw)
	}
	counted := map[string]bool{}
	verifiedIDs := map[string]bool{}
	unknown := map[string]bool{}
	invalid := map[string]bool{}
	for _, sig := range m.Authorization.Signatures {
		pub, ok := trusted[sig.KeyID]
		if !ok {
			unknown[sig.KeyID] = true
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(sig.Signature)
		if err != nil || len(raw) != ed25519.SignatureSize || !ed25519.Verify(pub, msg, raw) {
			invalid[sig.KeyID] = true
			continue
		}
		counted[string(pub)] = true
		verifiedIDs[sig.KeyID] = true
	}
	report := &AuthorizationReport{
		Digest:              digest,
		DecisionID:          m.Activation.DecisionID,
		Threshold:           trust.Threshold,
		ValidKeys:           len(counted),
		VerifiedKeyIDs:      sortedKeys(verifiedIDs),
		UnknownKeyIDs:       sortedKeys(unknown),
		InvalidSignatureIDs: sortedKeys(invalid),
	}
	if len(counted) < trust.Threshold {
		return report, fmt.Errorf("authorization has %d valid distinct founder keys, threshold is %d", len(counted), trust.Threshold)
	}
	return report, nil
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// VerifyAuthorization checks that the attached signatures meet the approved
// threshold. Distinct public keys count once even when a key is registered
// under multiple IDs; untrusted or malformed signatures are ignored, so a short
// result fails closed.
func VerifyAuthorization(m *Manifest, trust *TrustSet) error {
	_, err := VerifyAuthorizationReport(m, trust)
	return err
}
