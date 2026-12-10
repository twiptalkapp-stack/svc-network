// Package home manages an SVC node home directory and its CometBFT config.
package home

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	cmtconfig "github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/privval"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

const MetaSchemaVersion = 1

type Meta struct {
	SchemaVersion int    `json:"schema_version"`
	Profile       string `json:"profile"`
	ChainID       string `json:"chain_id"`
	NetworkID     string `json:"network_id"`
	Moniker       string `json:"moniker"`
	RPCPort       int    `json:"rpc_port"`
	P2PPort       int    `json:"p2p_port"`
	ABCIPort      int    `json:"abci_port"`
	CreatedAt     string `json:"created_at"`
}

type Paths struct {
	Home string
}

func New(h string) Paths { return Paths{Home: h} }

func (p Paths) ConfigDir() string   { return filepath.Join(p.Home, "config") }
func (p Paths) DataDir() string     { return filepath.Join(p.Home, "data") }
func (p Paths) ConfigFile() string  { return filepath.Join(p.ConfigDir(), "config.toml") }
func (p Paths) GenesisFile() string { return filepath.Join(p.ConfigDir(), "genesis.json") }
func (p Paths) MetaFile() string    { return filepath.Join(p.ConfigDir(), "svc-node.json") }
func (p Paths) NodeKeyFile() string { return filepath.Join(p.ConfigDir(), "node_key.json") }
func (p Paths) ValidatorKeyFile() string {
	return filepath.Join(p.ConfigDir(), "priv_validator_key.json")
}
func (p Paths) ValidatorKeyVaultFile() string {
	return p.ValidatorKeyFile() + ".enc"
}
func (p Paths) ValidatorStateFile() string {
	return filepath.Join(p.DataDir(), "priv_validator_state.json")
}
func (p Paths) AppStateFile() string { return filepath.Join(p.DataDir(), "svc-app-state.json") }
func (p Paths) LogFile() string      { return filepath.Join(p.Home, "svc-node.log") }

type InitOptions struct {
	Home            string
	Moniker         string
	ChainID         string
	NetworkID       string
	RPCHost         string
	P2PHost         string
	RPCPort         int
	P2PPort         int
	ABCIPort        int
	PersistentPeers []string
	Seeds           []string
	TimeoutCommit   time.Duration
}

type Info struct {
	NodeID           string `json:"node_id"`
	ValidatorAddress string `json:"validator_address"`
	ValidatorPubKey  string `json:"validator_pubkey"`
	Moniker          string `json:"moniker"`
	Home             string `json:"home"`
	RPCPort          int    `json:"rpc_port"`
	P2PPort          int    `json:"p2p_port"`
	ABCIPort         int    `json:"abci_port"`
}

func Init(opts InitOptions) (*Info, error) {
	if !strings.HasPrefix(opts.ChainID, "svc-local-") {
		return nil, fmt.Errorf("devnet chain_id %q must start with svc-local-", opts.ChainID)
	}
	if !strings.HasPrefix(opts.NetworkID, "svc-local-") {
		return nil, fmt.Errorf("devnet network_id %q must start with svc-local-", opts.NetworkID)
	}
	p := New(opts.Home)
	for _, d := range []string{p.ConfigDir(), p.DataDir()} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	if _, err := os.Stat(p.MetaFile()); err == nil {
		return nil, fmt.Errorf("home %s is already initialised (remove it or choose another --home)", opts.Home)
	}
	nodeKey, err := p2p.LoadOrGenNodeKey(p.NodeKeyFile())
	if err != nil {
		return nil, fmt.Errorf("node key: %w", err)
	}
	pv := privval.LoadOrGenFilePV(p.ValidatorKeyFile(), p.ValidatorStateFile())

	cfg := cmtconfig.DefaultConfig()
	cfg.SetRoot(opts.Home)
	cfg.Moniker = opts.Moniker
	cfg.ProxyApp = fmt.Sprintf("tcp://127.0.0.1:%d", opts.ABCIPort)
	rpcHost := opts.RPCHost
	if rpcHost == "" {
		rpcHost = "127.0.0.1"
	}
	p2pHost := opts.P2PHost
	if p2pHost == "" {
		p2pHost = "127.0.0.1"
	}
	cfg.RPC.ListenAddress = fmt.Sprintf("tcp://%s:%d", rpcHost, opts.RPCPort)
	cfg.RPC.CORSAllowedOrigins = []string{}
	cfg.RPC.Unsafe = false
	cfg.RPC.MaxOpenConnections = 64
	cfg.RPC.MaxSubscriptionsPerClient = 5
	cfg.Mempool.Size = 1000
	cfg.Mempool.MaxTxsBytes = 8 << 20
	cfg.Mempool.MaxTxBytes = ledger.MaxTxBytes
	cfg.P2P.ListenAddress = fmt.Sprintf("tcp://%s:%d", p2pHost, opts.P2PPort)
	cfg.P2P.PersistentPeers = strings.Join(opts.PersistentPeers, ",")
	cfg.P2P.Seeds = strings.Join(opts.Seeds, ",")
	cfg.P2P.PexReactor = true
	cfg.P2P.SeedMode = false
	// Multiple nodes on one host share 127.0.0.1. This is safe only for a local
	// devnet and is recorded as a devnet-only setting.
	cfg.P2P.AllowDuplicateIP = true
	cfg.P2P.AddrBookStrict = false
	cfg.P2P.MaxNumInboundPeers = 16
	cfg.P2P.MaxNumOutboundPeers = 8
	cfg.P2P.SendRate = 2 << 20
	cfg.P2P.RecvRate = 2 << 20
	if opts.TimeoutCommit <= 0 {
		opts.TimeoutCommit = 500 * time.Millisecond
	}
	cfg.Consensus.TimeoutCommit = opts.TimeoutCommit
	cfg.Consensus.TimeoutPropose = time.Second
	cfg.Consensus.CreateEmptyBlocks = true
	cfg.TxIndex.Indexer = "kv"
	cfg.Instrumentation.Prometheus = false
	cfg.LogLevel = "info"
	cmtconfig.WriteConfigFile(p.ConfigFile(), cfg)

	meta := Meta{
		SchemaVersion: MetaSchemaVersion,
		Profile:       "devnet",
		ChainID:       opts.ChainID,
		NetworkID:     opts.NetworkID,
		Moniker:       opts.Moniker,
		RPCPort:       opts.RPCPort,
		P2PPort:       opts.P2PPort,
		ABCIPort:      opts.ABCIPort,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	if err := writeJSON(p.MetaFile(), meta, 0o600); err != nil {
		return nil, err
	}
	if err := secureKeyFiles(p); err != nil {
		return nil, err
	}
	pub := pv.Key.PubKey.(ed25519.PubKey)
	return &Info{
		NodeID:           string(nodeKey.ID()),
		ValidatorAddress: fmt.Sprintf("%X", pub.Address()),
		ValidatorPubKey:  fmt.Sprintf("%X", pub.Bytes()),
		Moniker:          opts.Moniker,
		Home:             opts.Home,
		RPCPort:          opts.RPCPort,
		P2PPort:          opts.P2PPort,
		ABCIPort:         opts.ABCIPort,
	}, nil
}

func secureKeyFiles(p Paths) error {
	for _, f := range []string{p.NodeKeyFile(), p.ValidatorKeyFile(), p.ValidatorStateFile()} {
		if _, err := os.Stat(f); err == nil {
			if err := os.Chmod(f, 0o600); err != nil {
				return err
			}
		}
	}
	for _, d := range []string{p.Home, p.ConfigDir(), p.DataDir()} {
		if err := os.Chmod(d, 0o700); err != nil {
			return err
		}
	}
	return nil
}

func LoadMeta(h string) (*Meta, error) {
	p := New(h)
	b, err := os.ReadFile(p.MetaFile())
	if err != nil {
		return nil, fmt.Errorf("home %s is not initialised: %w", h, err)
	}
	var m Meta
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	if m.SchemaVersion != MetaSchemaVersion {
		return nil, fmt.Errorf("unsupported svc-node metadata schema %d", m.SchemaVersion)
	}
	return &m, nil
}

// ValidatorPubKeyB64 reads only the public part of priv_validator_key.json.
func ValidatorPubKeyB64(h string) (string, error) {
	p := New(h)
	b, err := os.ReadFile(p.ValidatorKeyFile())
	if err != nil {
		return "", err
	}
	var doc struct {
		Address string `json:"address"`
		PubKey  struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"pub_key"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return "", err
	}
	if doc.PubKey.Value == "" {
		return "", fmt.Errorf("validator key file has no public key")
	}
	return doc.PubKey.Value, nil
}

func NodeID(h string) (string, error) {
	nk, err := p2p.LoadNodeKey(New(h).NodeKeyFile())
	if err != nil {
		return "", err
	}
	return string(nk.ID()), nil
}

func writeJSON(path string, v any, mode os.FileMode) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), mode)
}

// SetPeers rewrites the p2p persistent_peers and seeds entries in config.toml.
// The file is generated by CometBFT, so a line-oriented edit is unambiguous.
func SetPeers(h string, persistentPeers, seeds []string) error {
	p := New(h)
	b, err := os.ReadFile(p.ConfigFile())
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	replaced := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "persistent_peers ="):
			lines[i] = fmt.Sprintf("persistent_peers = %q", strings.Join(persistentPeers, ","))
			replaced++
		case strings.HasPrefix(trimmed, "seeds ="):
			lines[i] = fmt.Sprintf("seeds = %q", strings.Join(seeds, ","))
			replaced++
		}
	}
	if replaced != 2 {
		return fmt.Errorf("expected 2 p2p entries in %s, replaced %d", p.ConfigFile(), replaced)
	}
	return os.WriteFile(p.ConfigFile(), []byte(strings.Join(lines, "\n")), 0o600)
}
