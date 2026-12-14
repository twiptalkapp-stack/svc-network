package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
)

// stubChain serves just enough JSON-RPC for the tx command: node status with a
// configurable chain ID, an account query and a broadcast that always succeeds.
func stubChain(t *testing.T, network string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var broadcasts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var result any
		switch req.Method {
		case "status":
			result = map[string]any{"node_info": map[string]any{"network": network}}
		case "abci_query":
			value := base64.StdEncoding.EncodeToString([]byte(`{"nonce":0}`))
			result = map[string]any{"response": map[string]any{"code": 0, "value": value, "height": "1"}}
		case "broadcast_tx_commit":
			broadcasts.Add(1)
			result = map[string]any{
				"check_tx":  map[string]any{"code": 0},
				"tx_result": map[string]any{"code": 0},
				"hash":      "00",
				"height":    "1",
			}
		default:
			http.Error(w, "unexpected method "+req.Method, http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	t.Cleanup(srv.Close)
	return srv, &broadcasts
}

func writeTxKey(t *testing.T) string {
	t.Helper()
	kf, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "key.json")
	if err := keys.SaveNew(path, kf); err != nil {
		t.Fatal(err)
	}
	return path
}

const (
	aliceAddress = "svc0123456789abcdef0123456789abcdef01234567"
	bobAddress   = "svc1111111111111111111111111111111111111111"
)

// captureStderr swaps os.Stderr for a pipe while fn runs.
func captureStderr(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	defer func() { os.Stderr = old }()
	done := make(chan string, 1)
	go func() {
		var sb strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			sb.Write(buf[:n])
			if err != nil {
				break
			}
		}
		done <- sb.String()
	}()
	runErr := fn()
	w.Close()
	return <-done, runErr
}

func TestTxRejectsNonCanonicalRecipient(t *testing.T) {
	for _, to := range []string{
		"svc0123",
		"svc0123456789ABCDEF0123456789abcdef01234567",
		"svx0123456789abcdef0123456789abcdef01234567",
	} {
		srv, broadcasts := stubChain(t, "svc-local-devnet-1")
		err := cmdTxSubmit("transfer", []string{
			"--key", writeTxKey(t), "--chain-id", "svc-local-devnet-1",
			"--to", to, "--amount", "1", "--rpc", srv.URL,
		})
		if err == nil || !strings.Contains(err.Error(), "canonical SVC address") {
			t.Fatalf("recipient %q accepted: %v", to, err)
		}
		if broadcasts.Load() != 0 {
			t.Fatalf("recipient %q was signed and broadcast", to)
		}
	}
}

func TestTxRefusesMismatchedExpectTo(t *testing.T) {
	srv, broadcasts := stubChain(t, "svc-local-devnet-1")
	err := cmdTxSubmit("transfer", []string{
		"--key", writeTxKey(t), "--chain-id", "svc-local-devnet-1",
		"--to", aliceAddress, "--expect-to", bobAddress, "--amount", "1", "--rpc", srv.URL,
	})
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("mismatched --expect-to accepted: %v", err)
	}
	if !strings.Contains(err.Error(), "fingerprint") {
		t.Fatalf("the refusal does not show the fingerprints: %v", err)
	}
	if broadcasts.Load() != 0 {
		t.Fatalf("a mismatched recipient was signed and broadcast")
	}
}

func TestTxAcceptsMatchingExpectTo(t *testing.T) {
	srv, broadcasts := stubChain(t, "svc-local-devnet-1")
	if err := cmdTxSubmit("transfer", []string{
		"--key", writeTxKey(t), "--chain-id", "svc-local-devnet-1",
		"--to", aliceAddress, "--expect-to", aliceAddress, "--amount", "1", "--rpc", srv.URL,
	}); err != nil {
		t.Fatalf("matching --expect-to rejected: %v", err)
	}
	if broadcasts.Load() != 1 {
		t.Fatalf("broadcasts = %d, want 1", broadcasts.Load())
	}
}

func TestTxPrintsTheDestinationBeforeSigning(t *testing.T) {
	srv, _ := stubChain(t, "svc-local-devnet-1")
	stderr, err := captureStderr(t, func() error {
		return cmdTxSubmit("transfer", []string{
			"--key", writeTxKey(t), "--chain-id", "svc-local-devnet-1",
			"--to", aliceAddress, "--amount", "1", "--rpc", srv.URL,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{aliceAddress, "fingerprint", "chain-id svc-local-devnet-1", "does not encode the network"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr is missing %q: %q", want, stderr)
		}
	}
}

func TestTxRefusesChainIDMismatch(t *testing.T) {
	srv, broadcasts := stubChain(t, "svc-local-other-1")
	err := cmdTxSubmit("transfer", []string{
		"--key", writeTxKey(t), "--chain-id", "svc-local-devnet-1",
		"--to", "svc0123456789abcdef0123456789abcdef01234567", "--amount", "1",
		"--rpc", srv.URL,
	})
	if err == nil || !strings.Contains(err.Error(), "does not match endpoint chain") {
		t.Fatalf("mismatched chain id accepted: %v", err)
	}
	if broadcasts.Load() != 0 {
		t.Fatalf("broadcast happened despite chain mismatch")
	}
}

func TestTxConfirmsChainIDBeforeBroadcast(t *testing.T) {
	srv, broadcasts := stubChain(t, "svc-local-devnet-1")
	if err := cmdTxSubmit("transfer", []string{
		"--key", writeTxKey(t), "--chain-id", "svc-local-devnet-1",
		"--to", "svc0123456789abcdef0123456789abcdef01234567", "--amount", "1",
		"--rpc", srv.URL,
	}); err != nil {
		t.Fatalf("matching chain id rejected: %v", err)
	}
	if broadcasts.Load() != 1 {
		t.Fatalf("broadcasts = %d, want 1", broadcasts.Load())
	}
}

func TestTxOfflineDryRunNeedsNoEndpoint(t *testing.T) {
	// Nothing listens on this port; an offline dry run must not contact it.
	if err := cmdTxSubmit("transfer", []string{
		"--key", writeTxKey(t), "--chain-id", "svc-mainnet-1",
		"--to", "svc0123456789abcdef0123456789abcdef01234567", "--amount", "1",
		"--nonce", "5", "--dry-run", "--rpc", "http://127.0.0.1:1",
	}); err != nil {
		t.Fatalf("offline dry run failed: %v", err)
	}
}

func TestTxReportsChainIDInOutput(t *testing.T) {
	srv, _ := stubChain(t, "svc-local-devnet-1")
	out, err := captureStdout(t, func() error {
		return cmdTxSubmit("transfer", []string{
			"--key", writeTxKey(t), "--chain-id", "svc-local-devnet-1",
			"--to", "svc0123456789abcdef0123456789abcdef01234567", "--amount", "1",
			"--nonce", "1", "--dry-run", "--rpc", srv.URL,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v: %s", err, out)
	}
	if got["chain_id"] != "svc-local-devnet-1" {
		t.Fatalf("chain_id = %v", got["chain_id"])
	}
}
