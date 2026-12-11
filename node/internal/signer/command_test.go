package signer

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestCommandSignerHelper is re-executed as the helper binary by the test
// below. It keeps the private key in a separate process, which is the shape a
// vendor HSM/TPM/KMS wrapper has.
func TestCommandSignerHelper(t *testing.T) {
	if os.Getenv("GO_WANT_COMMAND_SIGNER") != "1" {
		return
	}
	seed, err := base64.StdEncoding.DecodeString(os.Getenv("SIGNER_SEED"))
	if err != nil || len(seed) != ed25519.SeedSize {
		os.Exit(2)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	statePath := os.Getenv("SIGNER_STATE")
	var req wireRequest
	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		os.Exit(3)
	}
	var wm Watermark
	if raw, err := os.ReadFile(statePath); err == nil {
		_ = json.Unmarshal(raw, &wm)
	}
	resp := wireResponse{Watermark: wm}
	switch req.Op {
	case "watermark":
	case "sign":
		raw, err := base64.StdEncoding.DecodeString(req.SignBytes)
		if err != nil {
			resp.Error = "bad sign_bytes"
			break
		}
		if compareHRS(req.Height, req.Round, req.Step, wm.Height, wm.Round, wm.Step) < 0 {
			resp.Error = "request regressed below the device watermark"
			break
		}
		sig := ed25519.Sign(priv, raw)
		resp.Signature = base64.StdEncoding.EncodeToString(sig)
		wm = Watermark{Height: req.Height, Round: req.Round, Step: req.Step}
		resp.Watermark = wm
		rawWM, _ := json.Marshal(wm)
		_ = os.WriteFile(statePath, rawWM, 0o600)
	default:
		resp.Error = "unknown op"
	}
	_ = json.NewEncoder(os.Stdout).Encode(resp)
	os.Exit(0)
}

func TestCommandSignerSignsAndReportsWatermark(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(t.TempDir(), "device-watermark.json")
	s, err := NewCommandSigner(os.Args[0], []string{"-test.run=TestCommandSignerHelper"}, pub, "hsm", 10*time.Second, []string{
		"GO_WANT_COMMAND_SIGNER=1",
		"SIGNER_SEED=" + base64.StdEncoding.EncodeToString(priv.Seed()),
		"SIGNER_STATE=" + state,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := Request{ChainID: "svc-test-1", Height: 3, Round: 1, Step: StepPrecommit, SignBytes: []byte("block")}
	sig, err := s.SignRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, req.SignBytes, sig) {
		t.Fatal("command signature does not verify")
	}
	wm, err := s.Watermark()
	if err != nil {
		t.Fatal(err)
	}
	if wm != (Watermark{Height: 3, Round: 1, Step: StepPrecommit}) {
		t.Fatalf("unexpected watermark: %+v", wm)
	}
}

func TestCommandSignerRejectsRelativePath(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := NewCommandSigner("relative/helper", nil, pub, "hsm", time.Second, nil); err == nil {
		t.Fatal("relative command path was accepted")
	}
}
