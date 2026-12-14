// Package launch verifies a local launch bundle and prepares a node home
// without any hosted control plane. It deliberately refuses mainnet
// preparation: mainnet activation requires founder authorization, a verified
// manifest and production custody decisions that do not exist yet.
package launch

import (
	"archive/zip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/privval"
	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
	"github.com/twiptalkapp-stack/svc-network/node/internal/mainnet"
	"github.com/twiptalkapp-stack/svc-network/node/internal/securefile"
)

const BundleSchemaVersion = 1

type Bundle struct {
	SchemaVersion     int             `json:"schema_version"`
	Profile           string          `json:"profile"`
	ChainID           string          `json:"chain_id"`
	NetworkID         string          `json:"network_id"`
	GenesisFile       string          `json:"genesis_file"`
	GenesisSHA256     string          `json:"genesis_sha256"`
	NodeBinary        string          `json:"node_binary"`
	NodeBinarySHA256  string          `json:"node_binary_sha256"`
	CometBinary       string          `json:"comet_binary"`
	CometBinarySHA256 string          `json:"comet_binary_sha256"`
	MinValidators     int             `json:"min_validators"`
	Bootstrap         BootstrapPolicy `json:"bootstrap"`
	Peers             []string        `json:"peers,omitempty"`
	Signature         *Signature      `json:"signature,omitempty"`
	Signatures        []Signature     `json:"signatures,omitempty"`
}

type BootstrapPolicy struct {
	AllowSingleValidator bool   `json:"allow_single_validator"`
	Note                 string `json:"note,omitempty"`
}

type Signature struct {
	KeyID     string `json:"key_id"`
	PublicKey string `json:"public_key"`
	Signature string `json:"signature"`
}

type Verified struct {
	Bundle           *Bundle
	Dir              string
	Digest           string
	Trusted          bool
	Signers          []string
	GenesisChainID   string
	GenesisNetworkID string
}

type State struct {
	SchemaVersion   int    `json:"schema_version"`
	Role            string `json:"role"`
	ChainID         string `json:"chain_id"`
	NetworkID       string `json:"network_id"`
	GenesisSHA256   string `json:"genesis_sha256"`
	BundleDigest    string `json:"bundle_digest"`
	MinValidators   int    `json:"min_validators"`
	BootstrapAck    bool   `json:"bootstrap_ack"`
	NodeID          string `json:"node_id"`
	ValidatorPubKey string `json:"validator_pubkey"`
	P2PEndpoint     string `json:"p2p_endpoint"`
	Moniker         string `json:"moniker"`
	CreatedAt       string `json:"created_at"`
}

type Handoff struct {
	SchemaVersion   int    `json:"schema_version"`
	Role            string `json:"role"`
	ChainID         string `json:"chain_id"`
	NetworkID       string `json:"network_id"`
	GenesisSHA256   string `json:"genesis_sha256"`
	NodeID          string `json:"node_id"`
	P2PEndpoint     string `json:"p2p_endpoint"`
	ValidatorPubKey string `json:"validator_pubkey"`
	Moniker         string `json:"moniker"`
	CreatedAt       string `json:"created_at"`
}

type PrepareOptions struct {
	BundleDir             string
	Home                  string
	Moniker               string
	Role                  string
	AdvertiseHost         string
	RPCHost               string
	P2PHost               string
	RPCPort               int
	P2PPort               int
	ABCIPort              int
	ReuseHome             bool
	AckStartWithoutQuorum bool
	Seeds                 []string
	HandoffOut            string
}

type Status struct {
	Home            string `json:"home"`
	Role            string `json:"role"`
	ChainID         string `json:"chain_id"`
	NetworkID       string `json:"network_id"`
	GenesisSHA256   string `json:"genesis_sha256"`
	BundleDigest    string `json:"bundle_digest"`
	MinValidators   int    `json:"min_validators"`
	BootstrapAck    bool   `json:"bootstrap_ack"`
	NodeID          string `json:"node_id"`
	ValidatorPubKey string `json:"validator_pubkey"`
	P2PEndpoint     string `json:"p2p_endpoint"`
	Height          int64  `json:"height"`
	QuorumReady     bool   `json:"quorum_ready"`
}

type BackupResult struct {
	Path            string `json:"path"`
	SHA256          string `json:"sha256"`
	Files           int    `json:"files"`
	ExcludedSecrets int    `json:"excluded_secrets"`
}

func LoadBundle(dir string) (*Bundle, error) {
	f, err := os.Open(filepath.Join(dir, "launch-bundle.json"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var b Bundle
	if err := dec.Decode(&b); err != nil {
		return nil, fmt.Errorf("decode launch bundle: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing data after launch bundle")
	}
	return &b, nil
}

func (b *Bundle) canonical() ([]byte, error) {
	copy := *b
	copy.Signature = nil
	copy.Signatures = nil
	return json.Marshal(copy)
}

func (b *Bundle) Digest() (string, error) {
	raw, err := b.canonical()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func VerifyBundle(dir string) (*Verified, error) {
	return verifyBundle(dir, nil)
}

// VerifyBundleWithTrust verifies a bundle against a founder-approved release
// trust set. Mainnet bundles are rejected without one; the public key embedded
// in the bundle is not trusted by itself.
func VerifyBundleWithTrust(dir string, trust *ReleaseTrustSet) (*Verified, error) {
	return verifyBundle(dir, trust)
}

func verifyBundle(dir string, trust *ReleaseTrustSet) (*Verified, error) {
	b, err := LoadBundle(dir)
	if err != nil {
		return nil, err
	}
	if b.SchemaVersion != BundleSchemaVersion {
		return nil, fmt.Errorf("unsupported launch bundle schema_version %d", b.SchemaVersion)
	}
	if b.Profile != "local-sim" && b.Profile != "mainnet" {
		return nil, fmt.Errorf("launch bundle profile must be local-sim or mainnet, got %q", b.Profile)
	}
	if strings.TrimSpace(b.ChainID) == "" || strings.TrimSpace(b.NetworkID) == "" {
		return nil, fmt.Errorf("launch bundle chain_id and network_id are required")
	}
	if b.Profile == "local-sim" {
		if !strings.HasPrefix(b.ChainID, "svc-local-") || !strings.HasPrefix(b.NetworkID, "svc-local-") {
			return nil, fmt.Errorf("local-sim chain_id and network_id must start with svc-local-")
		}
	}
	if b.MinValidators <= 0 {
		return nil, fmt.Errorf("launch bundle min_validators must be positive")
	}
	var manifest *mainnet.Manifest
	if b.Profile == "mainnet" {
		mpath := filepath.Join(dir, "mainnet-manifest.json")
		f, err := os.Open(mpath)
		if err != nil {
			return nil, fmt.Errorf("mainnet bundle requires mainnet-manifest.json: %w", err)
		}
		manifest, err = mainnet.Decode(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		if err := mainnet.Validate(manifest); err != nil {
			return nil, fmt.Errorf("mainnet manifest: %w", err)
		}
		if manifest.ChainID != b.ChainID || manifest.NetworkID != b.NetworkID {
			return nil, fmt.Errorf("launch bundle chain identity does not match mainnet manifest")
		}
		if b.Signature == nil && len(b.Signatures) == 0 {
			return nil, fmt.Errorf("mainnet launch bundle must be signed")
		}
		if trust == nil {
			return nil, fmt.Errorf("mainnet launch bundle requires a founder release trust set; use VerifyBundleWithTrust")
		}
	}
	genesisPath, err := bundleFile(dir, b.GenesisFile, "genesis")
	if err != nil {
		return nil, err
	}
	if err := verifyFile(genesisPath, b.GenesisSHA256, "genesis"); err != nil {
		return nil, err
	}
	doc, err := genesis.Load(genesisPath)
	if err != nil {
		return nil, fmt.Errorf("load genesis: %w", err)
	}
	gs, err := checkGenesisIdentity(b, doc)
	if err != nil {
		return nil, err
	}
	if manifest != nil {
		if err := mainnet.ValidateGenesisDoc(manifest, doc); err != nil {
			return nil, fmt.Errorf("genesis does not match mainnet manifest: %w", err)
		}
	}
	if b.NodeBinary != "" {
		nodePath, err := bundleFile(dir, b.NodeBinary, "node binary")
		if err != nil {
			return nil, err
		}
		if err := verifyFile(nodePath, b.NodeBinarySHA256, "node binary"); err != nil {
			return nil, err
		}
	}
	if b.CometBinary != "" {
		cometPath, err := bundleFile(dir, b.CometBinary, "comet binary")
		if err != nil {
			return nil, err
		}
		if err := verifyFile(cometPath, b.CometBinarySHA256, "comet binary"); err != nil {
			return nil, err
		}
	}
	for _, peer := range b.Peers {
		if err := validatePeer(peer); err != nil {
			return nil, err
		}
	}
	var signers []string
	trusted := false
	if b.Profile == "mainnet" {
		signers, err = trust.Verify(b)
		if err != nil {
			return nil, err
		}
		trusted = true
	} else if b.Signature != nil || len(b.Signatures) > 0 {
		if err := verifySignature(b); err != nil {
			return nil, err
		}
	}
	digest, err := b.Digest()
	if err != nil {
		return nil, err
	}
	return &Verified{
		Bundle: b, Dir: dir, Digest: digest, Trusted: trusted, Signers: signers,
		GenesisChainID: doc.ChainID, GenesisNetworkID: gs.NetworkID,
	}, nil
}

// checkGenesisIdentity binds the genesis file to the bundle identity. Without
// it a bundle could carry a genesis from another network and still verify,
// because only the file hash was compared. Mainnet bundles are additionally
// checked against the manifest by the caller.
func checkGenesisIdentity(b *Bundle, doc *cmttypes.GenesisDoc) (*ledger.GenesisState, error) {
	if doc.ChainID != b.ChainID {
		return nil, fmt.Errorf("genesis chain_id %q does not match launch bundle chain_id %q", doc.ChainID, b.ChainID)
	}
	gs, err := genesis.AppState(doc)
	if err != nil {
		return nil, fmt.Errorf("genesis app_state: %w", err)
	}
	if gs.NetworkID != b.NetworkID {
		return nil, fmt.Errorf("genesis network_id %q does not match launch bundle network_id %q", gs.NetworkID, b.NetworkID)
	}
	if b.Profile != "mainnet" && gs.Profile == ledger.ProfileMainnet {
		return nil, fmt.Errorf("launch bundle profile %q must not carry a mainnet genesis", b.Profile)
	}
	return gs, nil
}

func verifyFile(path, want, label string) error {
	if want == "" {
		return fmt.Errorf("%s sha256 is required", label)
	}
	got, err := FileSHA256(path)
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("%s sha256 mismatch: got %s want %s", label, got, want)
	}
	return nil
}

// bundleFile resolves a bundle-relative file name and rejects absolute,
// parent-traversal and symlink-escape paths. A name inside the bundle must not
// be able to reference a file outside it.
func bundleFile(dir, name, label string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("%s file name is required", label)
	}
	if filepath.IsAbs(name) || filepath.VolumeName(name) != "" ||
		strings.HasPrefix(name, "/") || strings.HasPrefix(name, "\\") {
		return "", fmt.Errorf("%s path must be relative to the bundle", label)
	}
	clean := filepath.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("%s path escapes the bundle", label)
	}
	full := filepath.Join(dir, clean)
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("%s: bundle directory: %w", label, err)
	}
	realFull, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", fmt.Errorf("%s: %w", label, err)
	}
	rel, err := filepath.Rel(realDir, realFull)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%s path escapes the bundle", label)
	}
	return full, nil
}

func verifySignature(b *Bundle) error {
	sigs := b.Signatures
	if b.Signature != nil {
		sigs = append(append([]Signature(nil), sigs...), *b.Signature)
	}
	if len(sigs) == 0 {
		return fmt.Errorf("launch bundle signature is missing")
	}
	raw, err := b.canonical()
	if err != nil {
		return err
	}
	for _, s := range sigs {
		pub, err := base64.StdEncoding.DecodeString(s.PublicKey)
		if err != nil || len(pub) != ed25519.PublicKeySize {
			return fmt.Errorf("launch bundle signature public key is not base64 ed25519")
		}
		sig, err := base64.StdEncoding.DecodeString(s.Signature)
		if err != nil || len(sig) != ed25519.SignatureSize {
			return fmt.Errorf("launch bundle signature is not base64 ed25519")
		}
		if !ed25519.Verify(pub, raw, sig) {
			return fmt.Errorf("launch bundle signature verification failed")
		}
	}
	return nil
}

func validatePeer(p string) error {
	at := strings.LastIndex(p, "@")
	if at <= 0 || at == len(p)-1 {
		return fmt.Errorf("peer %q must be nodeid@host:port", p)
	}
	id := p[:at]
	if len(id) != 40 {
		return fmt.Errorf("peer %q node ID must be 40 hex characters", p)
	}
	if _, err := hex.DecodeString(id); err != nil {
		return fmt.Errorf("peer %q node ID is not hex", p)
	}
	host, port, err := net.SplitHostPort(p[at+1:])
	if err != nil || host == "" || port == "" {
		return fmt.Errorf("peer %q has an invalid host:port", p)
	}
	if n, err := strconv.Atoi(port); err != nil || n <= 0 || n > 65535 {
		return fmt.Errorf("peer %q has an invalid port", p)
	}
	return nil
}

func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type CreateOptions struct {
	OutDir        string
	ChainID       string
	NetworkID     string
	GenesisPath   string
	NodeBinary    string
	CometBinary   string
	MinValidators int
	Peers         []string
	AllowSingle   bool
	Note          string
}

func CreateBundle(opts CreateOptions) (*Bundle, error) {
	if !strings.HasPrefix(opts.ChainID, "svc-local-") || !strings.HasPrefix(opts.NetworkID, "svc-local-") {
		return nil, fmt.Errorf("bundle create is local-sim only; mainnet bundles require founder authorization")
	}
	if opts.MinValidators <= 0 {
		return nil, fmt.Errorf("min_validators must be positive")
	}
	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return nil, err
	}
	if err := copyFile(opts.GenesisPath, filepath.Join(opts.OutDir, "genesis.json")); err != nil {
		return nil, err
	}
	if err := copyFile(opts.NodeBinary, filepath.Join(opts.OutDir, "svc-node")); err != nil {
		return nil, err
	}
	if err := copyFile(opts.CometBinary, filepath.Join(opts.OutDir, "cometbft")); err != nil {
		return nil, err
	}
	gh, err := FileSHA256(filepath.Join(opts.OutDir, "genesis.json"))
	if err != nil {
		return nil, err
	}
	nh, err := FileSHA256(filepath.Join(opts.OutDir, "svc-node"))
	if err != nil {
		return nil, err
	}
	ch, err := FileSHA256(filepath.Join(opts.OutDir, "cometbft"))
	if err != nil {
		return nil, err
	}
	b := &Bundle{
		SchemaVersion: BundleSchemaVersion, Profile: "local-sim",
		ChainID: opts.ChainID, NetworkID: opts.NetworkID,
		GenesisFile: "genesis.json", GenesisSHA256: gh,
		NodeBinary: "svc-node", NodeBinarySHA256: nh,
		CometBinary: "cometbft", CometBinarySHA256: ch,
		MinValidators: opts.MinValidators,
		Bootstrap:     BootstrapPolicy{AllowSingleValidator: opts.AllowSingle, Note: opts.Note},
		Peers:         opts.Peers,
	}
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(opts.OutDir, "launch-bundle.json"), append(raw, '\n'), 0o644); err != nil {
		return nil, err
	}
	return b, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func Prepare(opts PrepareOptions) (*State, error) {
	v, err := VerifyBundle(opts.BundleDir)
	if err != nil {
		return nil, err
	}
	b := v.Bundle
	if b.Profile != "local-sim" {
		return nil, fmt.Errorf("mainnet preparation is disabled until founder activation authorization; only bundle verification is available")
	}
	if opts.Role != "bootstrap" && opts.Role != "join" {
		return nil, fmt.Errorf("role must be bootstrap or join")
	}
	if b.MinValidators > 1 && !opts.AckStartWithoutQuorum {
		return nil, fmt.Errorf("bundle requires at least %d validators; pass --ack-start-without-quorum for a bootstrap node that will wait for quorum", b.MinValidators)
	}
	if opts.Home == "" {
		return nil, fmt.Errorf("home is required")
	}
	if opts.AdvertiseHost == "" {
		opts.AdvertiseHost = "127.0.0.1"
	}
	if opts.AdvertiseHost == "0.0.0.0" {
		return nil, fmt.Errorf("advertise host must be a reachable address, not 0.0.0.0")
	}
	if opts.ReuseHome {
		if err := checkHome(opts.Home, b); err != nil {
			return nil, err
		}
		if opts.P2PPort == 0 {
			meta, _ := readMeta(opts.Home)
			if meta != nil {
				opts.P2PPort = meta.P2PPort
			}
		}
	} else {
		if opts.RPCPort <= 0 || opts.P2PPort <= 0 || opts.ABCIPort <= 0 {
			return nil, fmt.Errorf("rpc-port, p2p-port and abci-port are required when creating a home")
		}
		if _, err := home.Init(home.InitOptions{
			Home: opts.Home, Moniker: opts.Moniker, ChainID: b.ChainID, NetworkID: b.NetworkID,
			RPCHost: opts.RPCHost, P2PHost: opts.P2PHost,
			RPCPort: opts.RPCPort, P2PPort: opts.P2PPort, ABCIPort: opts.ABCIPort,
		}); err != nil {
			return nil, err
		}
	}
	p := home.New(opts.Home)
	if err := os.MkdirAll(p.ConfigDir(), 0o700); err != nil {
		return nil, err
	}
	genesisPath, err := bundleFile(opts.BundleDir, b.GenesisFile, "genesis")
	if err != nil {
		return nil, err
	}
	genesisRaw, err := os.ReadFile(genesisPath)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(p.GenesisFile(), genesisRaw, 0o644); err != nil {
		return nil, fmt.Errorf("install genesis: %w", err)
	}
	seeds := opts.Seeds
	if len(seeds) == 0 {
		seeds = b.Peers
	}
	if err := home.SetPeers(opts.Home, nil, seeds); err != nil {
		return nil, err
	}
	nodeID, validatorPub, err := readIdentity(p)
	if err != nil {
		return nil, err
	}
	st := &State{
		SchemaVersion: 1, Role: opts.Role, ChainID: b.ChainID, NetworkID: b.NetworkID,
		GenesisSHA256: b.GenesisSHA256, BundleDigest: v.Digest, MinValidators: b.MinValidators,
		BootstrapAck: opts.AckStartWithoutQuorum, NodeID: nodeID, ValidatorPubKey: validatorPub,
		P2PEndpoint: fmt.Sprintf("%s@%s:%d", nodeID, opts.AdvertiseHost, opts.P2PPort),
		Moniker:     opts.Moniker, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(opts.Home, "launch-state.json"), append(raw, '\n'), 0o644); err != nil {
		return nil, err
	}
	if opts.HandoffOut != "" {
		if err := WriteHandoff(opts.Home, opts.HandoffOut); err != nil {
			return nil, err
		}
	}
	return st, nil
}

func readMeta(path string) (*home.Meta, error) {
	raw, err := os.ReadFile(home.New(path).MetaFile())
	if err != nil {
		return nil, err
	}
	var meta home.Meta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

func checkHome(path string, b *Bundle) error {
	meta, err := readMeta(path)
	if err != nil {
		return fmt.Errorf("reuse-home requires an initialised home: %w", err)
	}
	if meta.ChainID != b.ChainID || meta.NetworkID != b.NetworkID {
		return fmt.Errorf("home chain identity %s/%s does not match bundle %s/%s", meta.ChainID, meta.NetworkID, b.ChainID, b.NetworkID)
	}
	return nil
}

func readIdentity(p home.Paths) (string, string, error) {
	nk, err := p2p.LoadNodeKey(p.NodeKeyFile())
	if err != nil {
		return "", "", err
	}
	pv := privval.LoadFilePV(p.ValidatorKeyFile(), p.ValidatorStateFile())
	return string(nk.ID()), fmt.Sprintf("%X", pv.Key.PubKey.Bytes()), nil
}

func ReadState(homePath string) (*State, error) {
	raw, err := os.ReadFile(filepath.Join(homePath, "launch-state.json"))
	if err != nil {
		return nil, err
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func WriteHandoff(homePath, out string) error {
	st, err := ReadState(homePath)
	if err != nil {
		return err
	}
	h := Handoff{
		SchemaVersion: 1, Role: st.Role, ChainID: st.ChainID, NetworkID: st.NetworkID,
		GenesisSHA256: st.GenesisSHA256, NodeID: st.NodeID, P2PEndpoint: st.P2PEndpoint,
		ValidatorPubKey: st.ValidatorPubKey, Moniker: st.Moniker, CreatedAt: st.CreatedAt,
	}
	raw, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, append(raw, '\n'), 0o644)
}

func GetStatus(homePath string) (*Status, error) {
	st, err := ReadState(homePath)
	if err != nil {
		return nil, err
	}
	out := &Status{
		Home: homePath, Role: st.Role, ChainID: st.ChainID, NetworkID: st.NetworkID,
		GenesisSHA256: st.GenesisSHA256, BundleDigest: st.BundleDigest,
		MinValidators: st.MinValidators, BootstrapAck: st.BootstrapAck,
		NodeID: st.NodeID, ValidatorPubKey: st.ValidatorPubKey, P2PEndpoint: st.P2PEndpoint,
	}
	raw, err := os.ReadFile(home.New(homePath).AppStateFile())
	if err == nil {
		var app struct {
			Height int64 `json:"height"`
		}
		if json.Unmarshal(raw, &app) == nil {
			out.Height = app.Height
		}
	}
	out.QuorumReady = out.Height > 0
	return out, nil
}

func Backup(homePath, out string, includeSecrets bool) (*BackupResult, error) {
	if out == "" {
		return nil, fmt.Errorf("backup output is required")
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	if err := securefile.Restrict(out); err != nil {
		f.Close()
		return nil, err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	var files []string
	excluded := 0
	root := filepath.Clean(homePath)
	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			excluded++
			return nil
		}
		if !info.Mode().IsRegular() {
			excluded++
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if !includeSecrets && isSecret(rel) {
			excluded++
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		if _, err := w.Write(raw); err != nil {
			return err
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		zw.Close()
		return nil, err
	}
	sort.Strings(files)
	var manifest strings.Builder
	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			zw.Close()
			return nil, err
		}
		sum := sha256.Sum256(raw)
		fmt.Fprintf(&manifest, "%x  %s\n", sum[:], filepath.ToSlash(rel))
	}
	w, err := zw.Create("MANIFEST.sha256")
	if err != nil {
		zw.Close()
		return nil, err
	}
	if _, err := w.Write([]byte(manifest.String())); err != nil {
		zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	sum, err := FileSHA256(out)
	if err != nil {
		return nil, err
	}
	return &BackupResult{Path: out, SHA256: sum, Files: len(files) + 1, ExcludedSecrets: excluded}, nil
}

func isSecret(rel string) bool {
	base := filepath.Base(rel)
	switch base {
	case "priv_validator_key.json", "node_key.json", "priv_validator_state.json":
		return true
	}
	return strings.HasSuffix(base, ".enc")
}
