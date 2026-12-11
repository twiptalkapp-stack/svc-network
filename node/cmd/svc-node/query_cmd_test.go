package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

type abciQueryCall struct {
	Path string
	Data string
}

func newQueryTestServer(t *testing.T) (*httptest.Server, func() []abciQueryCall) {
	t.Helper()
	var mu sync.Mutex
	var calls []abciQueryCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method %s, want POST", r.Method)
			http.Error(w, "bad method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Method string `json:"method"`
			Params struct {
				Path string `json:"path"`
				Data string `json:"data"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if req.Method != "abci_query" {
			t.Errorf("method %q, want abci_query", req.Method)
			http.Error(w, "bad method", http.StatusBadRequest)
			return
		}
		raw, err := hex.DecodeString(req.Params.Data)
		if err != nil {
			t.Errorf("decode query data: %v", err)
			http.Error(w, "bad data", http.StatusBadRequest)
			return
		}
		mu.Lock()
		calls = append(calls, abciQueryCall{Path: req.Params.Path, Data: string(raw)})
		mu.Unlock()
		value := base64.StdEncoding.EncodeToString([]byte(`{"ok":true}`))
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"response": map[string]any{"code": 0, "value": value, "height": "7"},
			},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, func() []abciQueryCall {
		mu.Lock()
		defer mu.Unlock()
		return append([]abciQueryCall(nil), calls...)
	}
}

func captureQueryStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	fnErr := fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	return string(b), fnErr
}

func TestQueryCommandMapsSubcommands(t *testing.T) {
	addr := "svc" + strings.Repeat("a", 40)
	validator := strings.Repeat("A", 40)
	cases := []struct {
		name string
		args func(rpc string) []string
		path string
		data string
	}{
		{"balance", func(rpc string) []string { return []string{"balance", "--rpc", rpc, "--address", addr} }, "/balance", addr},
		{"account", func(rpc string) []string { return []string{"account", "--rpc", rpc, "--address", addr} }, "/account", addr},
		{"allocation", func(rpc string) []string { return []string{"allocation", "--rpc", rpc, "--id", "treasury"} }, "/allocation", "treasury"},
		{"supply", func(rpc string) []string { return []string{"supply", "--rpc", rpc} }, "/supply", ""},
		{"network", func(rpc string) []string { return []string{"network", "--rpc", rpc} }, "/network", ""},
		{"validators", func(rpc string) []string { return []string{"validators", "--rpc", rpc} }, "/staking", ""},
		{"validator", func(rpc string) []string { return []string{"validator", "--rpc", rpc, "--validator", validator} }, "/staking/validator", validator},
		{"delegations", func(rpc string) []string { return []string{"delegations", "--rpc", rpc, "--address", addr} }, "/staking/delegations", addr},
		{"unbonding", func(rpc string) []string { return []string{"unbonding", "--rpc", rpc} }, "/staking/unbonding", ""},
		{"staking-params", func(rpc string) []string { return []string{"staking-params", "--rpc", rpc} }, "/staking/params", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, calls := newQueryTestServer(t)
			out, err := captureQueryStdout(t, func() error { return cmdQuery(tc.args(srv.URL)) })
			if err != nil {
				t.Fatalf("query %s: %v", tc.name, err)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("query output is not JSON: %v\n%s", err, out)
			}
			if got["ok"] != true {
				t.Fatalf("query output %v", got)
			}
			seen := calls()
			if len(seen) != 1 {
				t.Fatalf("got %d RPC calls, want 1", len(seen))
			}
			if seen[0].Path != tc.path || seen[0].Data != tc.data {
				t.Fatalf("query %s sent path=%q data=%q, want path=%q data=%q",
					tc.name, seen[0].Path, seen[0].Data, tc.path, tc.data)
			}
		})
	}
}

func TestQueryCommandRequiresSubcommandArguments(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"balance"},
		{"account"},
		{"allocation"},
		{"validator"},
		{"unknown"},
	} {
		if err := cmdQuery(args); err == nil {
			t.Fatalf("query %v was accepted", args)
		}
	}
}
