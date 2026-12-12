package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
)

type scriptRunner struct {
	calls []string
}

func (r *scriptRunner) Start(context.Context, LaunchSpec) (Process, error) {
	return nil, fmt.Errorf("not used")
}

func (r *scriptRunner) Run(_ context.Context, spec LaunchSpec) (CommandResult, error) {
	r.calls = append(r.calls, strings.Join(spec.Args, " "))
	if len(spec.Args) == 0 {
		return CommandResult{}, fmt.Errorf("no args")
	}
	switch spec.Args[0] {
	case "keys":
		id := strings.TrimSuffix(filepath.Base(spec.Args[len(spec.Args)-1]), ".json")
		return CommandResult{Stdout: fmt.Sprintf(`{"address":"SVC%s","path":"x","type":"local"}`, strings.ToUpper(id))}, nil
	case "init":
		return CommandResult{Stdout: `{"chain_id":"svc-local-test-1"}`}, nil
	case "identity":
		return CommandResult{Stdout: `{"chain_id":"svc-local-test-1","network_id":"svc-local-test-1","moniker":"svc-gui","node_id":"abc123","validator_address":"SVCVAL","validator_pubkey":"cHVi"}`}, nil
	case "genesis":
		if len(spec.Args) > 1 && spec.Args[1] == "build" {
			return CommandResult{Stdout: `{"chain_id":"svc-local-test-1","network_id":"svc-local-test-1","sha256":"deadbeef","file":"g","allocations":[{"id":"treasury"},{"id":"founder"},{"id":"founders"},{"id":"participation"}]}`}, nil
		}
		return CommandResult{Stdout: `{"valid":true,"chain_id":"svc-local-test-1","network_id":"svc-local-test-1","sha256":"deadbeef","max_supply":"1000000000000000000"}`}, nil
	default:
		return CommandResult{ExitCode: 2, Stderr: "unexpected " + spec.Args[0]}, nil
	}
}

func testProvisioner(t *testing.T) (Provisioner, string, string, *scriptRunner) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "svc-node")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(dir, "home")
	r := &scriptRunner{}
	return Provisioner{Runner: r, Clock: time.Now}, bin, home, r
}

func TestProvisionDevnetCreatesGenesisAndNoKeyMaterial(t *testing.T) {
	p, bin, home, r := testProvisioner(t)
	sum, err := p.Provision(context.Background(), bin, home, "svc-local-test-1", "svc-gui", 26657, 26656, 26658)
	if err != nil {
		t.Fatal(err)
	}
	if sum.ValidatorAddress != "SVCVAL" || sum.GenesisSHA256 != "deadbeef" || sum.KeysCreated != 4 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
	if len(sum.Allocations) != 4 {
		t.Fatalf("allocations: %+v", sum.Allocations)
	}
	raw, _ := json.Marshal(sum)
	for _, bad := range []string{"PRIVATE", "private_key", "secret", "mnemonic"} {
		if strings.Contains(strings.ToLower(string(raw)), strings.ToLower(bad)) {
			t.Fatalf("summary leaked %q: %s", bad, raw)
		}
	}
	joined := strings.Join(r.calls, "\n")
	for _, want := range []string{"--rpc-port 26657", "--p2p-port 26656", "--abci-port 26658", "--validator svc-gui:cHVi:10"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in calls:\n%s", want, joined)
		}
	}
}

func TestProvisionDevnetRefusesNonEmptyHome(t *testing.T) {
	p, bin, home, _ := testProvisioner(t)
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "keep"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := p.Provision(context.Background(), bin, home, "svc-local-test-1", "svc-gui", 26657, 26656, 26658)
	if err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Fatalf("expected refusal, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(home, "keep")); statErr != nil {
		t.Fatalf("existing file was removed: %v", statErr)
	}
}

func TestProvisionDevnetRejectsPublicChainID(t *testing.T) {
	p, bin, home, _ := testProvisioner(t)
	for _, id := range []string{"svc-mainnet-1", "cosmoshub-4", "svc-local-"} {
		_, err := p.Provision(context.Background(), bin, home, id, "svc-gui", 26657, 26656, 26658)
		if err == nil {
			t.Fatalf("chain id %q should be rejected", id)
		}
	}
}

func TestProvisionDevnetRefusesRelativeHome(t *testing.T) {
	p, bin, _, _ := testProvisioner(t)
	if _, err := p.Provision(context.Background(), bin, "relative/home", "svc-local-test-1", "svc-gui", 1, 2, 3); err == nil {
		t.Fatal("relative home should be rejected")
	}
}

func TestRotateLogsKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	for i := 0; i < 5; i++ {
		path := filepath.Join(dir, fmt.Sprintf("node-%d.log", i))
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		ts := now.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(path, ts, ts); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "other.log"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	removed, err := rotateLogs(dir, 2)
	if err != nil || removed != 3 {
		t.Fatalf("removed=%d err=%v", removed, err)
	}
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	got := strings.Join(names, ",")
	for _, want := range []string{"node-3.log", "node-4.log", "other.log"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, gone := range []string{"node-0.log", "node-1.log", "node-2.log"} {
		if strings.Contains(got, gone) {
			t.Fatalf("%s should have been removed: %s", gone, got)
		}
	}
}

func TestRestartDelayIsBounded(t *testing.T) {
	if restartDelay(1) != 2*time.Second || restartDelay(2) != 4*time.Second {
		t.Fatal("unexpected backoff start")
	}
	if restartDelay(100) > 60*time.Second {
		t.Fatal("backoff exceeded cap")
	}
}

func TestProvisionDevnetWithRealNodeBinary(t *testing.T) {
	bin := os.Getenv("SVC_TEST_NODE_BINARY")
	if bin == "" {
		t.Skip("set SVC_TEST_NODE_BINARY to run the real svc-node provisioning path")
	}
	home := filepath.Join(t.TempDir(), "devnet")
	p := Provisioner{Runner: ExecRunner{}, Clock: time.Now}
	sum, err := p.Provision(context.Background(), bin, home, "svc-local-gui-test-1", "svc-gui", 28657, 28656, 28658)
	if err != nil {
		t.Fatal(err)
	}
	if sum.ValidatorAddress == "" || sum.NodeID == "" || len(sum.GenesisSHA256) != 64 {
		t.Fatalf("incomplete summary: %+v", sum)
	}
	if sum.KeysCreated != 4 || len(sum.Allocations) != 4 {
		t.Fatalf("expected four allocation pools, got %+v", sum)
	}
	raw, err := os.ReadFile(filepath.Join(home, "config", "genesis.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "private_key") || strings.Contains(strings.ToLower(string(raw)), "mnemonic") {
		t.Fatal("genesis contains key material")
	}
	if info, err := os.Stat(filepath.Join(home, "allocations", "treasury.json")); err != nil {
		t.Fatal(err)
	} else if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("allocation key mode is too open: %o", info.Mode().Perm())
	}
}

func TestProvisionAllowedDefaultsOff(t *testing.T) {
	if settings.Defaults(settings.Paths{}).ProvisionAllowed {
		t.Fatal("devnet provisioning must be opt-in from the installer")
	}
}
