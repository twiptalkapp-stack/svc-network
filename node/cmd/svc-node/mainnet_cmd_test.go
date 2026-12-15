package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/mainnet"
)

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), runErr
}

type statementOutput struct {
	OK               bool   `json:"ok"`
	ChainID          string `json:"chain_id"`
	Digest           string `json:"digest"`
	Statement        string `json:"statement"`
	StatementSHA256  string `json:"statement_sha256"`
	StatementBytes   int    `json:"statement_bytes"`
	SignatureCreated bool   `json:"signature_created"`
	Written          string `json:"written"`
}

func runStatement(t *testing.T, args ...string) (statementOutput, error) {
	t.Helper()
	out, err := captureStdout(t, func() error {
		return run(append([]string{"mainnet", "authorization-statement"}, args...))
	})
	var got statementOutput
	if out != "" {
		if jsonErr := json.Unmarshal([]byte(out), &got); jsonErr != nil {
			t.Fatalf("authorization-statement output is not JSON: %v\n%s", jsonErr, out)
		}
	}
	return got, err
}

func TestMainnetAuthorizationStatementPrintsExactBytes(t *testing.T) {
	got, err := runStatement(t, "--manifest", filepath.Join("testdata", "authorization-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.OK || got.ChainID != "svc-mainnet-candidate-1" {
		t.Fatalf("statement summary: %+v", got)
	}
	want := "svc-mainnet-authorization-v1\n" + got.Digest
	if got.Statement != want {
		t.Fatalf("statement %q != %q", got.Statement, want)
	}
	if got.StatementBytes != len(want) {
		t.Fatalf("statement_bytes %d != %d", got.StatementBytes, len(want))
	}
	sum := sha256.Sum256([]byte(want))
	if got.StatementSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("statement_sha256 %q does not match the statement", got.StatementSHA256)
	}
	if got.SignatureCreated {
		t.Fatal("authorization-statement claims to create a signature")
	}
}

func TestMainnetAuthorizationStatementWritesExactFileOnce(t *testing.T) {
	out := filepath.Join(t.TempDir(), "statement.txt")
	got, err := runStatement(t, "--manifest", filepath.Join("testdata", "authorization-manifest.json"), "--out", out)
	if err != nil {
		t.Fatal(err)
	}
	if got.Written != out {
		t.Fatalf("written path %q != %q", got.Written, out)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != got.Statement {
		t.Fatalf("file bytes %q != statement %q", raw, got.Statement)
	}
	if _, err := runStatement(t, "--manifest", filepath.Join("testdata", "authorization-manifest.json"), "--out", out); err == nil {
		t.Fatal("authorization-statement overwrote an existing statement file")
	}
}

func TestMainnetAuthorizationStatementFailsClosed(t *testing.T) {
	if _, err := runStatement(t); err == nil {
		t.Fatal("missing --manifest was accepted")
	}
	b, err := json.Marshal(mainnet.Template())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "template.json")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runStatement(t, "--manifest", path); err == nil {
		t.Fatal("placeholder template produced an authorization statement")
	}
}
