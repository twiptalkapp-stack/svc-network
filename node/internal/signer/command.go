package signer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// CommandSigner runs a vendor HSM, TPM or KMS helper. The helper receives one
// JSON request on stdin and returns one JSON response. It must keep the key and
// watermark inside the device boundary; this process only sees signatures and
// public watermarks.
type CommandSigner struct {
	path    string
	args    []string
	env     []string
	pub     ed25519.PublicKey
	mode    string
	timeout time.Duration
}

func NewCommandSigner(path string, args []string, pub ed25519.PublicKey, mode string, timeout time.Duration, env []string) (*CommandSigner, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("command signer path must be absolute")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("command signer: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("command signer path is not a regular file")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o022 != 0 {
		return nil, fmt.Errorf("command signer %s is writable by group or others", path)
	}
	if len(pub) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("command signer public key must be ed25519")
	}
	if strings.TrimSpace(mode) == "" {
		return nil, fmt.Errorf("command signer mode is required")
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &CommandSigner{path: path, args: append([]string(nil), args...), env: append([]string(nil), env...), pub: pub, mode: mode, timeout: timeout}, nil
}

func (s *CommandSigner) PublicKey() (ed25519.PublicKey, error) { return s.pub, nil }
func (s *CommandSigner) Mode() string                          { return s.mode }

func (s *CommandSigner) Sign(msg []byte) ([]byte, error) {
	return nil, fmt.Errorf("%w: command signer requires a consensus request", ErrState)
}

func (s *CommandSigner) SignRequest(req Request) ([]byte, error) {
	resp, err := s.run(wireRequest{
		Op: "sign", ChainID: req.ChainID, Height: req.Height, Round: req.Round, Step: req.Step,
		SignBytes: base64.StdEncoding.EncodeToString(req.SignBytes),
	})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("command signer: %s", resp.Error)
	}
	sig, err := base64.StdEncoding.DecodeString(resp.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, fmt.Errorf("command signer returned an invalid signature encoding")
	}
	if !ed25519.Verify(s.pub, req.SignBytes, sig) {
		return nil, fmt.Errorf("command signer signature does not verify")
	}
	if compareHRS(resp.Watermark.Height, resp.Watermark.Round, resp.Watermark.Step, req.Height, req.Round, req.Step) != 0 {
		return nil, fmt.Errorf("command signer watermark does not match the request")
	}
	return sig, nil
}

func (s *CommandSigner) Watermark() (Watermark, error) {
	resp, err := s.run(wireRequest{Op: "watermark"})
	if err != nil {
		return Watermark{}, err
	}
	if resp.Error != "" {
		return Watermark{}, fmt.Errorf("command signer: %s", resp.Error)
	}
	return resp.Watermark, nil
}

func (s *CommandSigner) run(req wireRequest) (wireResponse, error) {
	var out wireResponse
	raw, err := json.Marshal(req)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.path, s.args...)
	cmd.Env = append(os.Environ(), s.env...)
	cmd.Stdin = bytes.NewReader(raw)
	stdout := &limitedWriter{max: maxSignerResponse}
	stderr := &limitedWriter{max: 4096}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return out, fmt.Errorf("command signer timed out after %s", s.timeout)
		}
		if stdout.exceeded {
			return out, fmt.Errorf("command signer response exceeded %d bytes", maxSignerResponse)
		}
		return out, fmt.Errorf("command signer failed: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	dec := json.NewDecoder(bytes.NewReader(stdout.Bytes()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, fmt.Errorf("decode command signer response: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return out, fmt.Errorf("unexpected trailing data from command signer")
	}
	return out, nil
}

type limitedWriter struct {
	buf      bytes.Buffer
	max      int
	exceeded bool
}

var errResponseTooLarge = errors.New("response too large")

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.max {
		w.exceeded = true
		return 0, errResponseTooLarge
	}
	return w.buf.Write(p)
}

func (w *limitedWriter) Bytes() []byte  { return w.buf.Bytes() }
func (w *limitedWriter) String() string { return w.buf.String() }
