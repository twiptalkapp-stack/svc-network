// Package consent records explicit, versioned user consent for service
// auto-start. Auto-start is off by default and can never be inferred from a
// missing or malformed file.
package consent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TextVersion identifies the consent wording. Changing the wording requires a
// new version so old consent cannot be reused silently.
const TextVersion = "auto-start-consent-v1"

// Text is the exact wording the user must accept.
const Text = "I consent to the SVC Validator background service being configured to start automatically when Windows starts. The node will not start by itself; I will still press Start. I can revoke this consent at any time in the dashboard."

// Record is the persisted consent decision.
type Record struct {
	SchemaVersion int    `json:"schema_version"`
	Enabled       bool   `json:"enabled"`
	TextVersion   string `json:"text_version,omitempty"`
	TextSHA256    string `json:"text_sha256,omitempty"`
	ConsentedAt   string `json:"consented_at,omitempty"`
	RevokedAt     string `json:"revoked_at,omitempty"`
}

// Store persists one consent record.
type Store struct {
	Path string
	Now  func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// Load reads the record. A missing file is not an error and means "not
// granted". A malformed or mismatched record is returned with an error and
// must be treated as not granted.
func (s *Store) Load() (Record, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return Record{SchemaVersion: 1}, nil
	}
	if err != nil {
		return Record{}, err
	}
	var rec Record
	if err := json.Unmarshal(b, &rec); err != nil {
		return Record{}, fmt.Errorf("consent: invalid record: %w", err)
	}
	if rec.SchemaVersion != 1 {
		return Record{}, fmt.Errorf("consent: unsupported schema %d", rec.SchemaVersion)
	}
	if rec.Enabled {
		if rec.TextVersion != TextVersion {
			return Record{}, fmt.Errorf("consent: unknown consent text version %q", rec.TextVersion)
		}
		if rec.TextSHA256 != textHash() {
			return Record{}, errors.New("consent: consent text hash does not match")
		}
	}
	return rec, nil
}

// Granted reports whether a valid, explicit consent record exists.
func (s *Store) Granted() bool {
	rec, err := s.Load()
	return err == nil && rec.Enabled
}

// Grant records consent. The caller must pass the exact current wording and
// version; this prevents a UI bug or a stale dialog from granting consent.
func (s *Store) Grant(textVersion, text string) (Record, error) {
	if textVersion != TextVersion {
		return Record{}, fmt.Errorf("consent: unsupported text version %q", textVersion)
	}
	if strings.TrimSpace(text) != Text {
		return Record{}, errors.New("consent: consent text was not accepted verbatim")
	}
	rec := Record{
		SchemaVersion: 1,
		Enabled:       true,
		TextVersion:   TextVersion,
		TextSHA256:    textHash(),
		ConsentedAt:   s.now().Format(time.RFC3339),
	}
	if err := s.save(rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// Revoke disables consent. Revocation always succeeds, even if the previous
// record was malformed, because turning a feature off must never be blocked.
func (s *Store) Revoke() (Record, error) {
	rec := Record{
		SchemaVersion: 1,
		Enabled:       false,
		TextVersion:   TextVersion,
		RevokedAt:     s.now().Format(time.RFC3339),
	}
	if err := s.save(rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (s *Store) save(rec Record) error {
	if s.Path == "" {
		return errors.New("consent: no path configured")
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}

func textHash() string {
	sum := sha256.Sum256([]byte(Text))
	return hex.EncodeToString(sum[:])
}
