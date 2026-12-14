package home

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestInitRejectsNonLocalNetworkID(t *testing.T) {
	for _, id := range []string{"svc-mainnet-1", "svc-testnet-1", "mainnet", ""} {
		_, err := Init(InitOptions{
			Home: t.TempDir(), Moniker: "bad", ChainID: "svc-local-home-test-1",
			NetworkID: id, RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658,
		})
		if err == nil {
			t.Fatalf("network ID %q was accepted", id)
		}
	}
}

func TestInitMainnetRequiresRemoteSigner(t *testing.T) {
	_, err := Init(InitOptions{
		Home: t.TempDir(), Profile: "mainnet", Moniker: "mainnet-node",
		ChainID: "svc-mainnet-candidate-1", NetworkID: "svc-mainnet-candidate",
		P2PHost: "203.0.113.10", RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658,
	})
	if err == nil || !strings.Contains(err.Error(), "remote-signer") {
		t.Fatalf("mainnet without remote signer: %v", err)
	}
}

func TestInitMainnetRequiresPublicP2PHost(t *testing.T) {
	_, err := Init(InitOptions{
		Home: t.TempDir(), Profile: "mainnet", Moniker: "mainnet-node",
		ChainID: "svc-mainnet-candidate-1", NetworkID: "svc-mainnet-candidate",
		RemoteSigner: "tcp://127.0.0.1:26659", P2PHost: "127.0.0.1",
		RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658,
	})
	if err == nil || !strings.Contains(err.Error(), "non-loopback") {
		t.Fatalf("loopback mainnet p2p host: %v", err)
	}
}

func TestInitMainnetRejectsMalformedRemoteSigner(t *testing.T) {
	for _, signer := range []string{"127.0.0.1:26659", "http://127.0.0.1:26659", "tcp://", "tcp://127.0.0.1"} {
		dir := t.TempDir() + "/mainnet"
		_, err := Init(InitOptions{
			Home: dir, Profile: "mainnet", Moniker: "mainnet-node",
			ChainID: "svc-mainnet-candidate-1", NetworkID: "svc-mainnet-candidate",
			RemoteSigner: signer, P2PHost: "203.0.113.10",
			RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658,
		})
		if err == nil {
			t.Fatalf("malformed remote signer %q was accepted", signer)
		}
	}
}

func TestInitMainnetWritesStrictConfigAndNoFileKey(t *testing.T) {
	dir := t.TempDir() + "/mainnet"
	info, err := Init(InitOptions{
		Home: dir, Profile: "mainnet", Moniker: "mainnet-node",
		ChainID: "svc-mainnet-candidate-1", NetworkID: "svc-mainnet-candidate",
		RemoteSigner: "tcp://127.0.0.1:26659", P2PHost: "203.0.113.10",
		RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658, TimeoutCommit: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Profile != "mainnet" || info.RemoteSigner != "tcp://127.0.0.1:26659" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.ValidatorPubKey != "" {
		t.Fatal("mainnet init must not create a local file validator key")
	}
	if _, err := os.Stat(New(dir).ValidatorKeyFile()); !os.IsNotExist(err) {
		t.Fatalf("mainnet validator key file exists: %v", err)
	}
	cfg, err := os.ReadFile(New(dir).ConfigFile())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"allow_duplicate_ip = false", "addr_book_strict = true", "priv_validator_laddr = \"tcp://127.0.0.1:26659\""} {
		if !strings.Contains(string(cfg), want) {
			t.Fatalf("mainnet config.toml missing %q", want)
		}
	}
	meta, err := LoadMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Profile != "mainnet" || meta.RemoteSigner == "" {
		t.Fatalf("unexpected meta: %+v", meta)
	}
}

func TestLoadMetaDefaultsLegacyDevnetProfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(New(dir).ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := `{"schema_version":1,"chain_id":"svc-local-legacy-1","network_id":"svc-local-legacy-1","moniker":"legacy","rpc_port":26657,"p2p_port":26656,"abci_port":26658,"created_at":"2026-01-01T00:00:00Z"}`
	if err := os.WriteFile(New(dir).MetaFile(), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	meta, err := LoadMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Profile != "devnet" {
		t.Fatalf("legacy profile = %q, want devnet", meta.Profile)
	}
}

func TestLoadMetaRejectsUnprofiledRemoteSigner(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(New(dir).ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	ambiguous := `{"schema_version":1,"chain_id":"svc-mainnet-candidate-1","network_id":"svc-mainnet-candidate","moniker":"ambiguous","remote_signer":"tcp://127.0.0.1:26659","rpc_port":26657,"p2p_port":26656,"abci_port":26658,"created_at":"2026-01-01T00:00:00Z"}`
	if err := os.WriteFile(New(dir).MetaFile(), []byte(ambiguous), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMeta(dir); err == nil || !strings.Contains(err.Error(), "no profile") {
		t.Fatalf("unprofiled remote-signer home: %v", err)
	}
}

func TestInitCreatesSecureHome(t *testing.T) {
	dir := t.TempDir() + "/node1"
	info, err := Init(InitOptions{
		Home: dir, Moniker: "node1", ChainID: "svc-local-home-test-1",
		NetworkID: "svc-local-home-test-1", RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658,
		TimeoutCommit: 500 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(info.NodeID) != 40 {
		t.Fatalf("node id %q", info.NodeID)
	}
	cfg, err := os.ReadFile(New(dir).ConfigFile())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"allow_duplicate_ip = true", "proxy_app = \"tcp://127.0.0.1:27658\"", "pex = true", "max_open_connections = 64", "max_tx_bytes = 65536", "max_num_inbound_peers = 16"} {
		if !strings.Contains(string(cfg), want) {
			t.Fatalf("config.toml missing %q", want)
		}
	}
	if _, err := Init(InitOptions{Home: dir, Moniker: "again", ChainID: "svc-local-home-test-1", NetworkID: "x", RPCPort: 1, P2PPort: 2, ABCIPort: 3}); err == nil {
		t.Fatal("second init must be refused")
	}
	if runtime.GOOS != "windows" {
		for _, f := range []string{New(dir).NodeKeyFile(), New(dir).ValidatorKeyFile()} {
			st, err := os.Stat(f)
			if err != nil {
				t.Fatal(err)
			}
			if st.Mode().Perm() != 0o600 {
				t.Fatalf("%s mode %04o", filepath.Base(f), st.Mode().Perm())
			}
		}
		st, _ := os.Stat(dir)
		if st.Mode().Perm() != 0o700 {
			t.Fatalf("home mode %04o", st.Mode().Perm())
		}
	}
}

func writeMainnetConfig(t *testing.T, dir, commitTimeout string) Paths {
	t.Helper()
	p := New(dir)
	if err := os.MkdirAll(p.ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	body := "[p2p]\nseeds = \"\"\n\n[consensus]\ntimeout_propose = \"1s\"\ntimeout_commit = \"" + commitTimeout + "\"\n"
	if err := os.WriteFile(p.ConfigFile(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCheckMainnetConsensusConfigRejectsShortCommitTimeout(t *testing.T) {
	p := writeMainnetConfig(t, t.TempDir(), "500ms")
	if err := CheckMainnetConsensusConfig(p); err == nil || !strings.Contains(err.Error(), "below the 1s floor") {
		t.Fatalf("short commit timeout was accepted: %v", err)
	}
}

func TestCheckMainnetConsensusConfigAcceptsFloor(t *testing.T) {
	for _, v := range []string{"1s", "2s", "1500ms"} {
		p := writeMainnetConfig(t, t.TempDir(), v)
		if err := CheckMainnetConsensusConfig(p); err != nil {
			t.Fatalf("commit timeout %s was rejected: %v", v, err)
		}
	}
}

func TestCheckMainnetConsensusConfigIgnoresOtherSections(t *testing.T) {
	dir := t.TempDir()
	p := New(dir)
	if err := os.MkdirAll(p.ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	body := "[rpc]\ntimeout_commit = \"100ms\"\n\n[consensus]\ntimeout_commit = \"1s\"\n"
	if err := os.WriteFile(p.ConfigFile(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckMainnetConsensusConfig(p); err != nil {
		t.Fatalf("a timeout_commit outside [consensus] changed the result: %v", err)
	}
}

func TestCheckMainnetConsensusConfigFailsClosedOnMissingEntry(t *testing.T) {
	dir := t.TempDir()
	p := New(dir)
	if err := os.MkdirAll(p.ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.ConfigFile(), []byte("[consensus]\ntimeout_propose = \"1s\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckMainnetConsensusConfig(p); err == nil || !strings.Contains(err.Error(), "exactly one consensus.timeout_commit") {
		t.Fatalf("missing timeout_commit was accepted: %v", err)
	}
	if err := CheckMainnetConsensusConfig(New(t.TempDir())); err == nil {
		t.Fatal("missing config.toml was accepted")
	}
}
