package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPRPCStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "status":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"node_info":{"network":"svc-local-test"},"sync_info":{"latest_block_height":"42","catching_up":false,"latest_block_time":"2026-01-02T03:04:05Z"},"validator_info":{"address":"ABC123"}}}`))
		case "net_info":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"n_peers":"4"}}`))
		default:
			http.Error(w, "unknown", http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	rpc := &HTTPRPC{Client: srv.Client()}
	data, err := rpc.Status(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if data.ChainID != "svc-local-test" {
		t.Fatalf("chain id = %q", data.ChainID)
	}
	if data.Height == nil || *data.Height != 42 {
		t.Fatalf("height = %+v", data.Height)
	}
	if data.CatchingUp == nil || *data.CatchingUp {
		t.Fatalf("catching up = %+v", data.CatchingUp)
	}
	if data.PeerCount == nil || *data.PeerCount != 4 {
		t.Fatalf("peers = %+v", data.PeerCount)
	}
	if data.ValidatorAddress == nil || *data.ValidatorAddress != "ABC123" {
		t.Fatalf("validator = %+v", data.ValidatorAddress)
	}
}

func TestHTTPRPCRejectsNonLoopback(t *testing.T) {
	rpc := &HTTPRPC{}
	if _, err := rpc.Status(context.Background(), "http://example.com:26657"); err == nil {
		t.Fatal("expected non-loopback endpoint to be rejected")
	}
}

func TestHTTPRPCErrorEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"method not found"}}`))
	}))
	defer srv.Close()
	rpc := &HTTPRPC{Client: srv.Client()}
	if _, err := rpc.Status(context.Background(), srv.URL); err == nil {
		t.Fatal("expected RPC error")
	}
}

func TestNormalizeRPC(t *testing.T) {
	cases := map[string]string{
		"tcp://127.0.0.1:26657":   "http://127.0.0.1:26657",
		"127.0.0.1:26657":         "http://127.0.0.1:26657",
		"http://127.0.0.1:26657/": "http://127.0.0.1:26657",
	}
	for input, want := range cases {
		if got := normalizeRPC(input); got != want {
			t.Errorf("normalizeRPC(%q) = %q, want %q", input, got, want)
		}
	}
}
