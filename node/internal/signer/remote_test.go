package signer

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type remoteFixture struct {
	mu     sync.Mutex
	priv   ed25519.PrivateKey
	wm     Watermark
	reject bool
}

func (f *remoteFixture) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/sign", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		var req wireRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		raw, err := base64.StdEncoding.DecodeString(req.SignBytes)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sig := ed25519.Sign(f.priv, raw)
		if f.reject {
			sig[0] ^= 0xff
		}
		f.wm = Watermark{Height: req.Height, Round: req.Round, Step: req.Step}
		_ = json.NewEncoder(w).Encode(wireResponse{
			Signature: base64.StdEncoding.EncodeToString(sig), Watermark: f.wm,
		})
	})
	mux.HandleFunc("/v1/watermark", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(wireResponse{Watermark: f.wm})
	})
	return mux
}

func TestRemoteSignerSignsAndReportsWatermark(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := &remoteFixture{priv: priv}
	srv := httptest.NewTLSServer(f.handler())
	defer srv.Close()
	s, err := NewRemoteSigner(srv.URL, pub, srv.Client(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	req := Request{ChainID: "svc-test-1", Height: 4, Round: 0, Step: StepPrevote, SignBytes: []byte("block")}
	sig, err := s.SignRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, req.SignBytes, sig) {
		t.Fatal("remote signature does not verify")
	}
	wm, err := s.Watermark()
	if err != nil {
		t.Fatal(err)
	}
	if wm != (Watermark{Height: 4, Round: 0, Step: StepPrevote}) {
		t.Fatalf("unexpected watermark: %+v", wm)
	}
}

func TestRemoteSignerRejectsBadSignature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := &remoteFixture{priv: priv, reject: true}
	srv := httptest.NewTLSServer(f.handler())
	defer srv.Close()
	s, err := NewRemoteSigner(srv.URL, pub, srv.Client(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SignRequest(Request{ChainID: "svc-test-1", Height: 1, Step: StepProposal, SignBytes: []byte("x")}); err == nil {
		t.Fatal("bad remote signature was accepted")
	}
}

func TestRemoteSignerRequiresHTTPSOffLoopback(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := NewRemoteSigner("http://signer.example.com", pub, nil, time.Second); err == nil {
		t.Fatal("plaintext remote endpoint was accepted")
	}
	if _, err := NewRemoteSigner("https://user:pass@signer.example.com", pub, nil, time.Second); err == nil {
		t.Fatal("credential-bearing remote endpoint was accepted")
	}
}
