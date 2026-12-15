// Package home manages an SVC node home directory and its CometBFT config.
package home

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	cmtconfig "github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/privval"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

const MetaSchemaVersion = 1

// MinMainnetCommitTimeout is the mainnet commit-timeout floor. Init enforces it
// when the home is created and CheckMainnetConsensusConfig enforces it again at
// start, because config.toml can be edited or restored from a backup after init.
const MinMainnetCommitTimeout = time.Second

// The mainnet mempool ceilings are the values Init writes. ADV-003 records that
// request containment rests on the mempool limits and the genesis block cap, so a
// config that raises them is refused at start; lowering them stays allowed.
const (
	MaxMainnetMempoolTxs   = 1000
	MaxMainnetMempoolBytes = 8 << 20
)

type Meta struct {
	SchemaVersion int    `json:"schema_version"`
	Profile       string `json:"profile"`
	ChainID       string `json:"chain_id"`
	NetworkID     string `json:"network_id"`
	Moniker       string `json:"moniker"`
	RemoteSigner  string `json:"remote_signer,omitempty"`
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
	Profile         string
	Moniker         string
	ChainID         string
	NetworkID       string
	RemoteSigner    string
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
	Profile          string `json:"profile"`
	ValidatorAddress string `json:"validator_address"`
	ValidatorPubKey  string `json:"validator_pubkey"`
	RemoteSigner     string `json:"remote_signer,omitempty"`
	Moniker          string `json:"moniker"`
	Home             string `json:"home"`
	RPCPort          int    `json:"rpc_port"`
	P2PPort          int    `json:"p2p_port"`
	ABCIPort         int    `json:"abci_port"`
}

// ValidateRemoteSigner checks the CometBFT priv_validator_laddr form. It does
// not prove that a signer is reachable or that it is not a local process.
func ValidateRemoteSigner(addr string) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return fmt.Errorf("remote signer address is empty")
	}
	u, err := url.Parse(addr)
	if err != nil {
		return fmt.Errorf("remote signer address: %w", err)
	}
	switch u.Scheme {
	case "tcp":
		if u.Host == "" {
			return fmt.Errorf("remote signer tcp address has no host:port")
		}
		if _, _, err := net.SplitHostPort(u.Host); err != nil {
			return fmt.Errorf("remote signer tcp address must be host:port: %w", err)
		}
	case "unix":
		if u.Path == "" {
			return fmt.Errorf("remote signer unix address has no socket path")
		}
	default:
		return fmt.Errorf("remote signer address must use tcp:// or unix://, got %q", u.Scheme)
	}
	return nil
}

func Init(opts InitOptions) (*Info, error) {
	profile := opts.Profile
	if profile == "" {
		profile = ledger.ProfileDevnet
	}
	if err := ledger.ValidateProfileIdentity(profile, opts.ChainID, opts.NetworkID); err != nil {
		return nil, err
	}
	if profile == ledger.ProfileMainnet {
		if strings.TrimSpace(opts.RemoteSigner) == "" {
			return nil, fmt.Errorf("mainnet profile requires --remote-signer; a local file signer is not accepted")
		}
		if err := ValidateRemoteSigner(opts.RemoteSigner); err != nil {
			return nil, err
		}
		if isLoopbackHost(opts.P2PHost) {
			return nil, fmt.Errorf("mainnet profile requires a non-loopback --p2p-host")
		}
		if opts.TimeoutCommit <= 0 {
			opts.TimeoutCommit = MinMainnetCommitTimeout
		}
		if opts.TimeoutCommit < MinMainnetCommitTimeout {
			return nil, fmt.Errorf("mainnet commit timeout must be at least %s", MinMainnetCommitTimeout)
		}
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
	var pv *privval.FilePV
	if profile == ledger.ProfileDevnet {
		pv = privval.LoadOrGenFilePV(p.ValidatorKeyFile(), p.ValidatorStateFile())
	}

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
	if profile == ledger.ProfileMainnet {
		cfg.P2P.AllowDuplicateIP = false
		cfg.P2P.AddrBookStrict = true
		cfg.BaseConfig.PrivValidatorListenAddr = opts.RemoteSigner
	} else {
		// Multiple nodes on one host share 127.0.0.1. This is safe only for a
		// local devnet and is recorded as a devnet-only setting.
		cfg.P2P.AllowDuplicateIP = true
		cfg.P2P.AddrBookStrict = false
	}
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
		Profile:       profile,
		ChainID:       opts.ChainID,
		NetworkID:     opts.NetworkID,
		Moniker:       opts.Moniker,
		RemoteSigner:  opts.RemoteSigner,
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
	info := &Info{
		NodeID:       string(nodeKey.ID()),
		Profile:      profile,
		RemoteSigner: opts.RemoteSigner,
		Moniker:      opts.Moniker,
		Home:         opts.Home,
		RPCPort:      opts.RPCPort,
		P2PPort:      opts.P2PPort,
		ABCIPort:     opts.ABCIPort,
	}
	if pv != nil {
		pub := pv.Key.PubKey.(ed25519.PubKey)
		info.ValidatorAddress = fmt.Sprintf("%X", pub.Address())
		info.ValidatorPubKey = fmt.Sprintf("%X", pub.Bytes())
	}
	return info, nil
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" || h == "localhost" || h == "localhost.localdomain" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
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
	if m.Profile == "" {
		// Homes created before the profile field existed are devnet homes.
		// A remote signer on an unprofiled home is ambiguous and must not be
		// silently downgraded to devnet.
		if strings.TrimSpace(m.RemoteSigner) != "" {
			return nil, fmt.Errorf("node home has a remote signer but no profile; re-initialise it explicitly")
		}
		m.Profile = ledger.ProfileDevnet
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

// CheckMainnetConsensusConfig refuses a mainnet home whose config.toml would run
// CometBFT below the commit-timeout floor. Init sets the floor once; a hand
// edit, a restored backup or a copied template can lower it afterwards.
func CheckMainnetConsensusConfig(p Paths) error {
	b, err := os.ReadFile(p.ConfigFile())
	if err != nil {
		return fmt.Errorf("read config.toml: %w", err)
	}
	section := ""
	raw := ""
	found := 0
	for _, line := range strings.Split(string(b), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			section = strings.Trim(trimmed, "[]")
			continue
		}
		if section != "consensus" || !strings.HasPrefix(trimmed, "timeout_commit") {
			continue
		}
		value, ok := tomlStringValue(trimmed)
		if !ok {
			return fmt.Errorf("config.toml consensus.timeout_commit is not a quoted duration")
		}
		raw = value
		found++
	}
	if found != 1 {
		return fmt.Errorf("config.toml must contain exactly one consensus.timeout_commit, found %d", found)
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fmt.Errorf("config.toml consensus.timeout_commit %q: %w", raw, err)
	}
	if d < MinMainnetCommitTimeout {
		return fmt.Errorf("mainnet consensus.timeout_commit %s is below the %s floor", d, MinMainnetCommitTimeout)
	}
	return nil
}

// CheckMainnetMempoolLimits refuses a mainnet home whose config.toml weakens the
// mempool containment limits. The application does no per-peer accounting
// (ADV-003), so these limits and the genesis block cap are the only request-side
// bounds; a hand edit, a restored backup or a copied template can raise them
// after init.
func CheckMainnetMempoolLimits(p Paths) error {
	b, err := os.ReadFile(p.ConfigFile())
	if err != nil {
		return fmt.Errorf("read config.toml: %w", err)
	}
	values, err := mempoolTable(string(b))
	if err != nil {
		return err
	}
	size, err := mempoolInt(values, "size")
	if err != nil {
		return err
	}
	if size < 1 || size > MaxMainnetMempoolTxs {
		return fmt.Errorf("mainnet mempool.size %d is outside 1..%d", size, MaxMainnetMempoolTxs)
	}
	maxTxsBytes, err := mempoolInt(values, "max_txs_bytes")
	if err != nil {
		return err
	}
	if maxTxsBytes < 1 || maxTxsBytes > MaxMainnetMempoolBytes {
		return fmt.Errorf("mainnet mempool.max_txs_bytes %d is outside 1..%d", maxTxsBytes, MaxMainnetMempoolBytes)
	}
	maxTxBytes, err := mempoolInt(values, "max_tx_bytes")
	if err != nil {
		return err
	}
	if maxTxBytes < 1 || maxTxBytes > ledger.MaxTxBytes {
		return fmt.Errorf("mainnet mempool.max_tx_bytes %d is outside 1..%d", maxTxBytes, ledger.MaxTxBytes)
	}
	if maxTxBytes > maxTxsBytes {
		return fmt.Errorf("mainnet mempool.max_tx_bytes %d exceeds mempool.max_txs_bytes %d", maxTxBytes, maxTxsBytes)
	}
	return nil
}

// mempoolTable reads the [mempool] table. It refuses a repeated table or key
// instead of choosing one, because CometBFT's decoder and this check must agree
// on which value is in force.
func mempoolTable(config string) (map[string]string, error) {
	values := map[string]string{}
	section := ""
	tables := 0
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(stripInlineComment(line))
		if trimmed == "" {
			continue
		}
		if name, ok := tableHeader(trimmed); ok {
			section = name
			if section == "mempool" {
				tables++
				if tables > 1 {
					return nil, fmt.Errorf("config.toml defines [mempool] more than once")
				}
			}
			continue
		}
		if section != "mempool" {
			continue
		}
		key, raw, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if _, dup := values[key]; dup {
			return nil, fmt.Errorf("config.toml mempool.%s appears more than once", key)
		}
		values[key] = strings.TrimSpace(raw)
	}
	return values, nil
}

// tableHeader recognises `[name]` and `[ "name" ]`. An array of tables
// (`[[name]]`) and an array value (`[1, 2]`) are not table headers.
func tableHeader(line string) (string, bool) {
	if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
		return "", false
	}
	inner := strings.TrimSpace(line[1 : len(line)-1])
	if inner == "" || strings.ContainsAny(inner, "[]") {
		return "", false
	}
	return strings.Trim(inner, `"'`), true
}

// stripInlineComment removes a trailing `#` comment. Every value this check
// reads is a bare integer, so a `#` is never part of the value.
func stripInlineComment(raw string) string {
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		return raw[:i]
	}
	return raw
}

func mempoolInt(values map[string]string, key string) (int64, error) {
	raw, ok := values[key]
	if !ok {
		return 0, fmt.Errorf("config.toml mempool.%s is missing; a CometBFT default is not a containment limit", key)
	}
	if strings.HasPrefix(raw, `"`) || strings.HasPrefix(raw, "'") {
		return 0, fmt.Errorf("config.toml mempool.%s %q is a quoted string, not an integer", key, raw)
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(raw, "_", ""), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("config.toml mempool.%s %q is not an integer", key, raw)
	}
	return n, nil
}

func tomlStringValue(line string) (string, bool) {
	_, value, ok := strings.Cut(line, "=")
	if !ok {
		return "", false
	}
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, `"`) {
		return "", false
	}
	end := strings.Index(value[1:], `"`)
	if end < 0 {
		return "", false
	}
	return value[1 : 1+end], true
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
