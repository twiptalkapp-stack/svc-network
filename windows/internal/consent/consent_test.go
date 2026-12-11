package consent

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	return &Store{
		Path: filepath.Join(t.TempDir(), "consent.json"),
		Now:  func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) },
	}
}

func TestMissingRecordIsNotGranted(t *testing.T) {
	s := newStore(t)
	rec, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if rec.Enabled || s.Granted() {
		t.Fatal("missing record must not grant consent")
	}
}

func TestGrantRequiresExactTextAndVersion(t *testing.T) {
	s := newStore(t)
	if _, err := s.Grant("wrong", Text); err == nil {
		t.Fatal("expected wrong version to fail")
	}
	if _, err := s.Grant(TextVersion, "I agree to something else"); err == nil {
		t.Fatal("expected wrong text to fail")
	}
	if s.Granted() {
		t.Fatal("failed grant must not persist consent")
	}
}

func TestGrantAndPersist(t *testing.T) {
	s := newStore(t)
	rec, err := s.Grant(TextVersion, Text)
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Enabled || rec.ConsentedAt == "" {
		t.Fatalf("unexpected record: %+v", rec)
	}
	if !s.Granted() {
		t.Fatal("consent should be granted")
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("consent file is too permissive: %o", info.Mode().Perm())
	}
}

func TestTamperedRecordIsNotGranted(t *testing.T) {
	s := newStore(t)
	if _, err := s.Grant(TextVersion, Text); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(b), `"enabled": true`, `"enabled": true`, 1)
	tampered = strings.Replace(tampered, `"text_sha256": "`, `"text_sha256": "00`, 1)
	if err := os.WriteFile(s.Path, []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); err == nil {
		t.Fatal("expected tampered record to fail validation")
	}
	if s.Granted() {
		t.Fatal("tampered record must not grant consent")
	}
}

func TestRevoke(t *testing.T) {
	s := newStore(t)
	if _, err := s.Grant(TextVersion, Text); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Revoke(); err != nil {
		t.Fatal(err)
	}
	if s.Granted() {
		t.Fatal("revoked consent must not be granted")
	}
}
