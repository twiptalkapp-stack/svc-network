package signer

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/securefile"
)

type testSigner struct {
	priv ed25519.PrivateKey
	mode string
}

func newTestSigner(seed byte) *testSigner {
	b := make([]byte, ed25519.SeedSize)
	for i := range b {
		b[i] = seed
	}
	return &testSigner{priv: ed25519.NewKeyFromSeed(b), mode: "test"}
}

func (s *testSigner) PublicKey() (ed25519.PublicKey, error) {
	return s.priv.Public().(ed25519.PublicKey), nil
}

func (s *testSigner) Sign(msg []byte) ([]byte, error) { return ed25519.Sign(s.priv, msg), nil }
func (s *testSigner) Mode() string                    { return s.mode }

func newTestGuard(t *testing.T) (*Guard, *testSigner, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "signer-state.json")
	s := newTestSigner(7)
	g, err := NewGuard(s, path, "svc-local-signer-test-1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := g.Close(); err != nil {
			t.Errorf("close guard: %v", err)
		}
	})
	return g, s, path
}

func TestGuardSignsAndPersistsWatermark(t *testing.T) {
	g, s, path := newTestGuard(t)
	sig, err := g.SignConsensus(Request{ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a")})
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := s.PublicKey()
	if !ed25519.Verify(pub, []byte("payload-a"), sig) {
		t.Fatal("signature does not verify")
	}
	st, err := ReadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Height != 1 || st.Step != StepPrevote || st.Signature == "" || !st.Reserved {
		t.Fatalf("watermark not persisted: %+v", st)
	}
	if runtime.GOOS == "windows" {
		if err := securefile.VerifyRestricted(path); err != nil {
			t.Fatal(err)
		}
	} else {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("state mode %04o, want 0600", info.Mode().Perm())
		}
	}
}

func TestGuardSameRequestIsIdempotent(t *testing.T) {
	g, _, _ := newTestGuard(t)
	req := Request{ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a")}
	a, err := g.SignConsensus(req)
	if err != nil {
		t.Fatal(err)
	}
	b, err := g.SignConsensus(req)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatal("retry produced a different signature")
	}
}

func TestGuardRejectsDifferentPayloadAtSameWatermark(t *testing.T) {
	g, _, _ := newTestGuard(t)
	if _, err := g.SignConsensus(Request{ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a")}); err != nil {
		t.Fatal(err)
	}
	_, err := g.SignConsensus(Request{ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-b")})
	if !errors.Is(err, ErrEquivocation) {
		t.Fatalf("expected equivocation error, got %v", err)
	}
}

func TestGuardRejectsRegression(t *testing.T) {
	g, _, _ := newTestGuard(t)
	if _, err := g.SignConsensus(Request{ChainID: g.ChainID(), Height: 5, Round: 1, Step: StepPrecommit, SignBytes: []byte("payload-a")}); err != nil {
		t.Fatal(err)
	}
	cases := []Request{
		{Height: 4, Round: 1, Step: StepPrecommit, SignBytes: []byte("payload-b")},
		{Height: 5, Round: 0, Step: StepPrecommit, SignBytes: []byte("payload-b")},
		{Height: 5, Round: 1, Step: StepPrevote, SignBytes: []byte("payload-b")},
	}
	for _, c := range cases {
		c.ChainID = g.ChainID()
		if _, err := g.SignConsensus(c); !errors.Is(err, ErrRegression) {
			t.Fatalf("expected regression for %+v, got %v", c, err)
		}
	}
}

func TestGuardRecoversReservationAfterCrash(t *testing.T) {
	g, _, path := newTestGuard(t)
	req := Request{ChainID: g.ChainID(), Height: 2, Round: 0, Step: StepPrecommit, SignBytes: []byte("payload-a")}
	first, err := g.SignConsensus(req)
	if err != nil {
		t.Fatal(err)
	}

	// Simulate a crash after the reservation was written but before the
	// signature was persisted.
	st, err := ReadState(path)
	if err != nil {
		t.Fatal(err)
	}
	st.Signature = ""
	if err := os.WriteFile(path, mustJSON(t, st), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	g2, err := NewGuard(newTestSigner(7), path, g.ChainID())
	if err != nil {
		t.Fatal(err)
	}
	defer g2.Close()
	retry, err := g2.SignConsensus(req)
	if err != nil {
		t.Fatal(err)
	}
	if string(retry) != string(first) {
		t.Fatal("recovered signature differs")
	}
	// A different payload at the reserved watermark must still be refused.
	other := req
	other.SignBytes = []byte("payload-b")
	if _, err := g2.SignConsensus(other); !errors.Is(err, ErrEquivocation) {
		t.Fatalf("expected equivocation after recovery, got %v", err)
	}
}

func TestGuardRejectsCorruptState(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "signer-state.json")
	if err := os.WriteFile(path, []byte("{not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGuard(newTestSigner(7), path, "svc-local-signer-test-1"); !errors.Is(err, ErrState) {
		t.Fatalf("expected state error, got %v", err)
	}
}

func TestGuardRejectsChainAndKeyMismatch(t *testing.T) {
	g, _, path := newTestGuard(t)
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGuard(newTestSigner(7), path, "svc-local-other-chain"); !errors.Is(err, ErrChainMismatch) {
		t.Fatalf("expected chain mismatch, got %v", err)
	}
	if _, err := NewGuard(newTestSigner(8), path, g.ChainID()); !errors.Is(err, ErrState) {
		t.Fatalf("expected key mismatch, got %v", err)
	}
}

func TestGuardRejectsRequestChainMismatch(t *testing.T) {
	g, _, _ := newTestGuard(t)
	_, err := g.SignConsensus(Request{ChainID: "svc-local-other", Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("x")})
	if !errors.Is(err, ErrChainMismatch) {
		t.Fatalf("expected chain mismatch, got %v", err)
	}
}

func TestGuardRejectsSecondProcessOnSameState(t *testing.T) {
	g, _, path := newTestGuard(t)
	if _, err := NewGuard(newTestSigner(7), path, g.ChainID()); !errors.Is(err, ErrState) {
		t.Fatalf("expected a held-lock error, got %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	g2, err := NewGuard(newTestSigner(7), path, g.ChainID())
	if err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
	defer g2.Close()
}

func TestGuardStaleLockFailsClosed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "signer-state.json")
	if err := os.WriteFile(path+".lock", []byte("12345\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGuard(newTestSigner(7), path, "svc-local-signer-test-1"); !errors.Is(err, ErrState) {
		t.Fatalf("expected stale-lock failure, got %v", err)
	}
	if err := os.Remove(path + ".lock"); err != nil {
		t.Fatal(err)
	}
	g, err := NewGuard(newTestSigner(7), path, "svc-local-signer-test-1")
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
}

func TestGuardCloseReleasesLockAndRefusesFurtherSigning(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "signer-state.json")
	lockPath := path + ".lock"
	g, err := NewGuard(newTestSigner(7), path, "svc-local-signer-test-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("lock file was not created: %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Fatalf("lock file still exists after Close: %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("second Close returned %v", err)
	}
	req := Request{ChainID: "svc-local-signer-test-1", Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a")}
	if _, err := g.SignConsensus(req); !errors.Is(err, ErrState) {
		t.Fatalf("signing after Close returned %v, want ErrState", err)
	}
	g2, err := NewGuard(newTestSigner(7), path, "svc-local-signer-test-1")
	if err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
	if err := g2.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestGuardStateAndLockFilesArePrivate(t *testing.T) {
	g, _, path := newTestGuard(t)
	if _, err := g.SignConsensus(Request{ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a")}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{path, path + ".lock"} {
		if err := securefile.VerifyRestricted(p); err != nil {
			t.Fatalf("%s: %v", filepath.Base(p), err)
		}
	}
}

func TestReleaseStateLockKeepsForeignLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "signer-state.json.lock")
	if err := os.WriteFile(path, []byte("12345\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := releaseStateLock(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("foreign lock was removed: %v", err)
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := releaseStateLock(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("own lock was not removed: %v", err)
	}
}

func TestGuardConcurrentSameWatermarkSignsOnce(t *testing.T) {
	g, s, _ := newTestGuard(t)
	defer g.Close()
	reqA := Request{ChainID: g.ChainID(), Height: 7, Round: 0, Step: StepPrecommit, SignBytes: []byte("payload-a")}
	reqB := reqA
	reqB.SignBytes = []byte("payload-b")

	type result struct {
		sig []byte
		err error
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for _, req := range []Request{reqA, reqB} {
		req := req
		wg.Add(1)
		go func() {
			defer wg.Done()
			sig, err := g.SignConsensus(req)
			results <- result{sig: sig, err: err}
		}()
	}
	wg.Wait()
	close(results)

	var signed int
	var equivocations int
	var sig []byte
	for r := range results {
		switch {
		case r.err == nil:
			signed++
			sig = r.sig
		case errors.Is(r.err, ErrEquivocation):
			equivocations++
		default:
			t.Fatalf("unexpected concurrent result: %v", r.err)
		}
	}
	if signed != 1 || equivocations != 1 {
		t.Fatalf("signed=%d equivocations=%d, want 1 and 1", signed, equivocations)
	}
	pub, _ := s.PublicKey()
	if !ed25519.Verify(pub, []byte("payload-a"), sig) && !ed25519.Verify(pub, []byte("payload-b"), sig) {
		t.Fatal("returned signature does not match either payload")
	}
}

func TestGuardRejectsInvalidRequests(t *testing.T) {
	g, _, _ := newTestGuard(t)
	defer g.Close()
	cases := []Request{
		{Height: 0, Round: 0, Step: StepPrevote},
		{Height: 1, Round: -1, Step: StepPrevote},
		{Height: 1, Round: 0, Step: StepNone},
		{Height: 1, Round: 0, Step: Step(99)},
	}
	for _, req := range cases {
		req.ChainID = g.ChainID()
		req.SignBytes = []byte("payload")
		if _, err := g.SignConsensus(req); !errors.Is(err, ErrState) {
			t.Fatalf("request %+v: expected state error, got %v", req, err)
		}
	}
}

func TestGuardRejectsCorruptStoredSignature(t *testing.T) {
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
	st.Signature = "not-base64!"
	if err := os.WriteFile(path, mustJSON(t, st), 0o600); err != nil {
		t.Fatal(err)
	}
	g2, err := NewGuard(newTestSigner(7), path, g.ChainID())
	if err != nil {
		t.Fatal(err)
	}
	defer g2.Close()
	if _, err := g2.SignConsensus(req); !errors.Is(err, ErrState) {
		t.Fatalf("corrupt stored signature was accepted: %v", err)
	}
}

func TestGuardRejectsSymlinkedState(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is not available to unprivileged Windows test users")
	}
	g, _, realPath := newTestGuard(t)
	if _, err := g.SignConsensus(Request{ChainID: g.ChainID(), Height: 1, Round: 0, Step: StepPrevote, SignBytes: []byte("payload-a")}); err != nil {
		t.Fatal(err)
	}
	if err := g.Close(); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(filepath.Dir(realPath), "signer-state-link.json")
	if err := os.Symlink(realPath, linkPath); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := NewGuard(newTestSigner(7), linkPath, "svc-local-signer-test-1"); !errors.Is(err, ErrState) {
		t.Fatalf("symlinked state was accepted: %v", err)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestFileSignerSignsAndRejectsLoosePermissions(t *testing.T) {
	dir := t.TempDir()
	s := newTestSigner(11)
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
	sig, err := fs.Sign([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, []byte("hello"), sig) {
		t.Fatal("file signer signature does not verify")
	}
	if fs.Mode() != "file-dev-only" {
		t.Fatalf("unexpected mode %q", fs.Mode())
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := NewFileSigner(path); err == nil {
			t.Fatal("file signer accepted a group-readable key")
		}
	}
}

func upperHexSHA256Prefix(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return strings.ToUpper(hex.EncodeToString(h[:20]))
}
