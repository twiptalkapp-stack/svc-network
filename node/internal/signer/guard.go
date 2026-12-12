package signer

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/twiptalkapp-stack/svc-network/node/internal/securefile"
)

const stateSchemaVersion = 1

// State is the persisted signing watermark. It contains no private key
// material. Signature is the signature of the payload identified by
// PayloadHash, kept so a retried request after a crash returns the same bytes
// without asking the key again.
type State struct {
	SchemaVersion int    `json:"schema_version"`
	ChainID       string `json:"chain_id"`
	PublicKey     string `json:"public_key"`
	Height        int64  `json:"height"`
	Round         int32  `json:"round"`
	Step          Step   `json:"step"`
	PayloadHash   string `json:"payload_hash,omitempty"`
	Signature     string `json:"signature,omitempty"`
	Reserved      bool   `json:"reserved"`
}

// Guard serializes signing requests and persists the watermark before a
// signature is released.
type Guard struct {
	mu        sync.Mutex
	signer    Signer
	statePath string
	chainID   string
	pub       ed25519.PublicKey
	state     State

	lock     *os.File
	lockPath string
	closed   bool
}

// NewGuard loads an existing watermark or creates one. It fails closed when
// the state file is unreadable, malformed, names another chain, or was written
// for another public key.
func NewGuard(s Signer, statePath, chainID string) (*Guard, error) {
	if s == nil {
		return nil, fmt.Errorf("%w: signer is nil", ErrState)
	}
	if statePath == "" {
		return nil, fmt.Errorf("%w: state path is required", ErrState)
	}
	if chainID == "" {
		return nil, fmt.Errorf("%w: chain ID is required", ErrState)
	}
	pub, err := s.PublicKey()
	if err != nil {
		return nil, err
	}
	if len(pub) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: signer returned an invalid public key", ErrState)
	}
	if err := os.MkdirAll(filepath.Dir(statePath), 0o700); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrState, err)
	}
	lockPath := statePath + ".lock"
	lock, err := acquireStateLock(lockPath)
	if err != nil {
		return nil, err
	}
	g := &Guard{signer: s, statePath: statePath, chainID: chainID, pub: pub, lock: lock, lockPath: lockPath}
	if err := g.loadOrCreate(); err != nil {
		_ = g.Close()
		return nil, err
	}
	if rs, ok := s.(RequestSigner); ok {
		wm, err := rs.Watermark()
		if err != nil {
			_ = g.Close()
			return nil, fmt.Errorf("%w: read external signer watermark: %v", ErrState, err)
		}
		c := compareHRS(wm.Height, wm.Round, wm.Step, g.state.Height, g.state.Round, g.state.Step)
		// An unsigned reservation means the process crashed between reserving the
		// watermark and persisting the signature. The device may still be at the
		// previous watermark, so only a device that is ahead is a rollback.
		if g.state.Reserved && g.state.Signature == "" {
			if c > 0 {
				_ = g.Close()
				return nil, fmt.Errorf("%w: external signer watermark h=%d r=%d %s is ahead of unsigned reservation h=%d r=%d %s; the local state was restored from an older snapshot",
					ErrRegression, wm.Height, wm.Round, wm.Step, g.state.Height, g.state.Round, g.state.Step)
			}
		} else if c != 0 {
			_ = g.Close()
			return nil, fmt.Errorf("%w: external signer watermark h=%d r=%d %s does not match local state h=%d r=%d %s; a restored snapshot or rolled-back device must be resolved before signing",
				ErrRegression, wm.Height, wm.Round, wm.Step, g.state.Height, g.state.Round, g.state.Step)
		}
	}
	return g, nil
}

// Close releases the exclusive state-file lock and makes the guard unusable
// for signing. A stale lock file left by a crash must be removed by the
// operator only after confirming that no signer process is still running.
func (g *Guard) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil
	}
	g.closed = true
	if g.lock == nil {
		return nil
	}
	closeErr := g.lock.Close()
	g.lock = nil
	lockPath := g.lockPath
	g.lockPath = ""
	if closeErr != nil {
		return closeErr
	}
	return releaseStateLock(lockPath)
}

// releaseStateLock removes the lock file only while it still names this
// process, so a lock taken by a replacement process is never deleted.
func releaseStateLock(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if strings.TrimSpace(string(b)) != strconv.Itoa(os.Getpid()) {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// acquireStateLock prevents two signer processes from sharing one watermark
// file. It fails closed on a stale lock; silently stealing the lock could allow
// two processes to sign different payloads at the same height.
func acquireStateLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return nil, fmt.Errorf("%w: signer lock %s already exists; confirm no signer process is running before removing it", ErrState, path)
		}
		return nil, fmt.Errorf("%w: create signer lock: %v", ErrState, err)
	}
	if err := securefile.Restrict(path); err != nil {
		f.Close()
		os.Remove(path)
		return nil, fmt.Errorf("%w: %v", ErrState, err)
	}
	if _, err := fmt.Fprintf(f, "%d\n", os.Getpid()); err != nil {
		f.Close()
		os.Remove(path)
		return nil, fmt.Errorf("%w: write signer lock: %v", ErrState, err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(path)
		return nil, fmt.Errorf("%w: sync signer lock: %v", ErrState, err)
	}
	return f, nil
}

func (g *Guard) loadOrCreate() error {
	info, err := os.Lstat(g.statePath)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("%w: state path is not a regular file", ErrState)
		}
		if err := securefile.Restrict(g.statePath); err != nil {
			return fmt.Errorf("%w: %v", ErrState, err)
		}
		b, err := os.ReadFile(g.statePath)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrState, err)
		}
		var st State
		if err := json.Unmarshal(b, &st); err != nil {
			return fmt.Errorf("%w: decode signing state: %v", ErrState, err)
		}
		if st.SchemaVersion != stateSchemaVersion {
			return fmt.Errorf("%w: unsupported signing state schema %d", ErrState, st.SchemaVersion)
		}
		if st.ChainID != g.chainID {
			return fmt.Errorf("%w: state is for chain %q, not %q", ErrChainMismatch, st.ChainID, g.chainID)
		}
		want := base64.StdEncoding.EncodeToString(g.pub)
		if st.PublicKey != want {
			return fmt.Errorf("%w: state belongs to another public key", ErrState)
		}
		if st.Height < 0 || st.Round < 0 || st.Step < StepNone || st.Step > StepPrecommit {
			return fmt.Errorf("%w: state watermark is out of range", ErrState)
		}
		g.state = st
		return nil
	case os.IsNotExist(err):
		g.state = State{
			SchemaVersion: stateSchemaVersion,
			ChainID:       g.chainID,
			PublicKey:     base64.StdEncoding.EncodeToString(g.pub),
		}
		return g.persist(g.state)
	default:
		return fmt.Errorf("%w: %v", ErrState, err)
	}
}

// SignConsensus signs one request. The returned signature is released only
// after the watermark is durable.
func (g *Guard) SignConsensus(req Request) ([]byte, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.closed {
		return nil, fmt.Errorf("%w: guard is closed", ErrState)
	}
	if req.ChainID != g.chainID {
		return nil, fmt.Errorf("%w: request %q, signer %q", ErrChainMismatch, req.ChainID, g.chainID)
	}
	if req.Height < 1 {
		return nil, fmt.Errorf("%w: height %d is below the first block", ErrState, req.Height)
	}
	if req.Round < 0 || req.Step < StepProposal || req.Step > StepPrecommit {
		return nil, fmt.Errorf("%w: invalid round/step", ErrState)
	}
	hash := sha256.Sum256(req.SignBytes)
	hashHex := hex.EncodeToString(hash[:])

	switch compareHRS(req.Height, req.Round, req.Step, g.state.Height, g.state.Round, g.state.Step) {
	case -1:
		return nil, fmt.Errorf("%w: request h=%d r=%d %s, persisted h=%d r=%d %s",
			ErrRegression, req.Height, req.Round, req.Step, g.state.Height, g.state.Round, g.state.Step)
	case 0:
		if g.state.PayloadHash != hashHex {
			return nil, fmt.Errorf("%w: h=%d r=%d %s", ErrEquivocation, req.Height, req.Round, req.Step)
		}
		if g.state.Signature != "" {
			sig, err := base64.StdEncoding.DecodeString(g.state.Signature)
			if err != nil {
				return nil, fmt.Errorf("%w: stored signature is corrupt", ErrState)
			}
			if !ed25519.Verify(g.pub, req.SignBytes, sig) {
				return nil, fmt.Errorf("%w: stored signature does not verify", ErrState)
			}
			return sig, nil
		}
		// A reservation exists but the signature was never persisted. Signing
		// the same payload again is safe because ed25519 is deterministic.
	default:
		// Write the reservation before calling the key so a crash cannot allow
		// a different payload at this watermark.
		next := State{
			SchemaVersion: stateSchemaVersion,
			ChainID:       g.chainID,
			PublicKey:     base64.StdEncoding.EncodeToString(g.pub),
			Height:        req.Height,
			Round:         req.Round,
			Step:          req.Step,
			PayloadHash:   hashHex,
			Reserved:      true,
		}
		if err := g.persist(next); err != nil {
			return nil, err
		}
		g.state = next
	}

	sig, err := g.sign(req)
	if err != nil {
		return nil, fmt.Errorf("signer: %w", err)
	}
	if len(sig) != ed25519.SignatureSize {
		return nil, fmt.Errorf("%w: signer returned an invalid signature", ErrState)
	}
	if !ed25519.Verify(g.pub, req.SignBytes, sig) {
		return nil, fmt.Errorf("%w: signer returned a signature that does not verify", ErrState)
	}
	next := g.state
	next.Signature = base64.StdEncoding.EncodeToString(sig)
	next.Reserved = true
	if err := g.persist(next); err != nil {
		// The signature was produced but not durably recorded. Return the error
		// so the caller does not use it; a retry of the same payload is allowed
		// and deterministic.
		return nil, err
	}
	g.state = next
	return sig, nil
}

func (g *Guard) sign(req Request) ([]byte, error) {
	rs, ok := g.signer.(RequestSigner)
	if !ok {
		return g.signer.Sign(req.SignBytes)
	}
	wm, err := rs.Watermark()
	if err != nil {
		return nil, fmt.Errorf("%w: read external signer watermark: %v", ErrState, err)
	}
	switch compareHRS(wm.Height, wm.Round, wm.Step, req.Height, req.Round, req.Step) {
	case 1:
		return nil, fmt.Errorf("%w: external signer is ahead at h=%d r=%d %s; the local state was restored from an older snapshot", ErrRegression, wm.Height, wm.Round, wm.Step)
	}
	sig, err := rs.SignRequest(req)
	if err != nil {
		return nil, err
	}
	after, err := rs.Watermark()
	if err != nil {
		return nil, fmt.Errorf("%w: read external signer watermark after signing: %v", ErrState, err)
	}
	if compareHRS(after.Height, after.Round, after.Step, req.Height, req.Round, req.Step) != 0 {
		return nil, fmt.Errorf("%w: external signer watermark h=%d r=%d %s did not advance to the request", ErrState, after.Height, after.Round, after.Step)
	}
	return sig, nil
}

func (g *Guard) State() State {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.state
}

func (g *Guard) PublicKey() ed25519.PublicKey { return g.pub }
func (g *Guard) ChainID() string              { return g.chainID }
func (g *Guard) Mode() string                 { return g.signer.Mode() }

func compareHRS(h1 int64, r1 int32, s1 Step, h2 int64, r2 int32, s2 Step) int {
	if h1 != h2 {
		if h1 < h2 {
			return -1
		}
		return 1
	}
	if r1 != r2 {
		if r1 < r2 {
			return -1
		}
		return 1
	}
	if s1 != s2 {
		if s1 < s2 {
			return -1
		}
		return 1
	}
	return 0
}

func (g *Guard) persist(st State) error {
	b, err := json.Marshal(st)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	if err := os.MkdirAll(filepath.Dir(g.statePath), 0o700); err != nil {
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	tmp := g.statePath + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	if err := securefile.Restrict(tmp); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	if err := os.Rename(tmp, g.statePath); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrState, err)
	}
	if d, err := os.Open(filepath.Dir(g.statePath)); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

// ReadState loads a signing state file without opening a key.
func ReadState(path string) (State, error) {
	var st State
	b, err := os.ReadFile(path)
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, err
	}
	if st.SchemaVersion != stateSchemaVersion {
		return st, fmt.Errorf("unsupported signing state schema %d", st.SchemaVersion)
	}
	return st, nil
}
