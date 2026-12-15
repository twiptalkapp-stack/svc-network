package main

import (
	"os"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
)

func TestDoctorReportsTheMainnetMempoolVerdict(t *testing.T) {
	dir, _ := writeMainnetHome(t)
	p := home.New(dir)
	if c := mempoolLimitCheck("mainnet", p); c.Status != "ok" {
		t.Fatalf("a valid mainnet home reported %s: %s", c.Status, c.Detail)
	}

	cfgPath := p.ConfigFile()
	original, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	raised := strings.Replace(string(original), "max_txs_bytes = 8388608", "max_txs_bytes = 1073741824", 1)
	if raised == string(original) {
		t.Fatalf("config.toml has no 8 MiB mempool.max_txs_bytes to raise")
	}
	if err := os.WriteFile(cfgPath, []byte(raised), 0o600); err != nil {
		t.Fatal(err)
	}

	c := mempoolLimitCheck("mainnet", p)
	if c.Status != "error" {
		t.Fatalf("a raised mainnet limit reported %s, want error: %s", c.Status, c.Detail)
	}
	if !strings.Contains(c.Detail, "mempool.max_txs_bytes") {
		t.Fatalf("detail does not name the key: %s", c.Detail)
	}
}

func TestDoctorWarnsOnADevnetMempoolWithoutFailingIt(t *testing.T) {
	dir := t.TempDir()
	if _, err := home.Init(home.InitOptions{
		Home: dir, Profile: "devnet", Moniker: "doctor-test",
		ChainID: "svc-local-doctor-1", NetworkID: "svc-local-doctor",
		RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658,
	}); err != nil {
		t.Fatal(err)
	}
	p := home.New(dir)
	if c := mempoolLimitCheck("devnet", p); c.Status != "ok" {
		t.Fatalf("a devnet home from init reported %s: %s", c.Status, c.Detail)
	}

	cfgPath := p.ConfigFile()
	original, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	raised := strings.Replace(string(original), "max_txs_bytes = 8388608", "max_txs_bytes = 1073741824", 1)
	if raised == string(original) {
		t.Fatalf("config.toml has no 8 MiB mempool.max_txs_bytes to raise")
	}
	if err := os.WriteFile(cfgPath, []byte(raised), 0o600); err != nil {
		t.Fatal(err)
	}
	if c := mempoolLimitCheck("devnet", p); c.Status != "warn" {
		t.Fatalf("a devnet home with a raised limit reported %s, want warn: %s", c.Status, c.Detail)
	}
}
