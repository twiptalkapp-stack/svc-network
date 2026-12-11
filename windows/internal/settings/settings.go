// Package settings loads the administrator-controlled service settings.
//
// The dashboard may change the selected profile and the devnet data folder
// through the service, but it may never change binary paths. Binaries are
// resolved from the installation directory or from this file, which is
// writable only by the service account and Administrators.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const SchemaVersion = 1

// Profiles selectable in this milestone. Mainnet is deliberately absent from
// the accepted set and is always rejected.
const (
	ProfileDevnet  = "devnet"
	ProfileTestnet = "testnet"
	ProfileMainnet = "mainnet"
)

// Settings is the persisted service configuration. It contains paths and
// profile selection only: no keys, passphrases, genesis data or network
// parameters.
type Settings struct {
	SchemaVersion    int    `json:"schema_version"`
	Profile          string `json:"profile"`
	DevnetHome       string `json:"devnet_home"`
	NodeBinary       string `json:"node_binary"`
	SupervisorBinary string `json:"supervisor_binary"`
	TestnetRoot      string `json:"testnet_root"`
	RPCEndpoint      string `json:"rpc_endpoint,omitempty"`

	// ProvisionAllowed lets the dashboard ask the service to initialize a new
	// disposable devnet home. Only the installer writes it; IPC never can.
	ProvisionAllowed bool `json:"provision_allowed"`
	DevnetRPCPort    int  `json:"devnet_rpc_port,omitempty"`
	DevnetP2PPort    int  `json:"devnet_p2p_port,omitempty"`
	DevnetABCIPort   int  `json:"devnet_abci_port,omitempty"`

	// AutoRestart restarts a crashed devnet node with bounded backoff. A node
	// the user stopped is never restarted.
	AutoRestart  bool `json:"auto_restart"`
	MaxRestarts  int  `json:"max_restarts,omitempty"`
	LogRetention int  `json:"log_retention,omitempty"`
}

// Paths describes the fixed installation locations.
type Paths struct {
	Base   string // %ProgramData%\SVC\Validator
	ExeDir string // directory containing the service executable
}

// Defaults returns a safe default configuration. It is not "configured" until
// the user or installer writes it, but the paths are valid.
func Defaults(p Paths) Settings {
	return Settings{
		SchemaVersion:    SchemaVersion,
		Profile:          ProfileDevnet,
		DevnetHome:       filepath.Join(p.Base, "nodes", "devnet"),
		NodeBinary:       filepath.Join(p.ExeDir, "svc-node.exe"),
		SupervisorBinary: filepath.Join(p.ExeDir, "svc-validator.exe"),
		TestnetRoot:      filepath.Join(filepath.Dir(p.Base), "svc-validator"),
		DevnetRPCPort:    27657,
		DevnetP2PPort:    27656,
		DevnetABCIPort:   27658,
		AutoRestart:      true,
		MaxRestarts:      5,
		LogRetention:     20,
	}
}

// Load reads settings. The bool reports whether the file exists. A missing
// file returns defaults and no error.
func Load(path string, defaults Settings) (Settings, bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaults, false, nil
	}
	if err != nil {
		return Settings{}, false, err
	}
	s := defaults
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Settings{}, true, fmt.Errorf("settings: invalid JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Settings{}, true, errors.New("settings: trailing data after JSON document")
	}
	return s, true, nil
}

// Validate enforces path and profile rules. It rejects mainnet explicitly so
// a tampered settings file cannot activate it.
func (s Settings) Validate(p Paths) error {
	if s.SchemaVersion != SchemaVersion {
		return fmt.Errorf("settings: unsupported schema %d", s.SchemaVersion)
	}
	switch s.Profile {
	case ProfileDevnet, ProfileTestnet:
	case ProfileMainnet:
		return errors.New("settings: mainnet is fail-closed and cannot be selected")
	default:
		return fmt.Errorf("settings: unknown profile %q", s.Profile)
	}
	if err := requireAbs("devnet_home", s.DevnetHome); err != nil {
		return err
	}
	if !within(filepath.Join(p.Base, "nodes"), s.DevnetHome) {
		return fmt.Errorf("settings: devnet_home must stay inside %s", filepath.Join(p.Base, "nodes"))
	}
	if s.NodeBinary != "" {
		if err := requireAbs("node_binary", s.NodeBinary); err != nil {
			return err
		}
	}
	if s.SupervisorBinary != "" {
		if err := requireAbs("supervisor_binary", s.SupervisorBinary); err != nil {
			return err
		}
	}
	if s.TestnetRoot != "" {
		if err := requireAbs("testnet_root", s.TestnetRoot); err != nil {
			return err
		}
	}
	switch s.Profile {
	case ProfileDevnet:
		if strings.TrimSpace(s.NodeBinary) == "" {
			return errors.New("settings: node_binary is required for devnet")
		}
	case ProfileTestnet:
		if strings.TrimSpace(s.TestnetRoot) == "" {
			return errors.New("settings: testnet_root is required for testnet")
		}
		if strings.TrimSpace(s.SupervisorBinary) == "" {
			return errors.New("settings: supervisor_binary is required for testnet")
		}
	}
	if s.RPCEndpoint != "" && !IsLoopbackEndpoint(s.RPCEndpoint) {
		return errors.New("settings: rpc_endpoint must be a loopback address")
	}
	for name, port := range map[string]int{
		"devnet_rpc_port":  s.DevnetRPCPort,
		"devnet_p2p_port":  s.DevnetP2PPort,
		"devnet_abci_port": s.DevnetABCIPort,
	} {
		if port < 1 || port > 65535 {
			return fmt.Errorf("settings: %s must be between 1 and 65535", name)
		}
	}
	if s.DevnetRPCPort == s.DevnetP2PPort || s.DevnetRPCPort == s.DevnetABCIPort || s.DevnetP2PPort == s.DevnetABCIPort {
		return errors.New("settings: devnet ports must be distinct")
	}
	if s.MaxRestarts < 0 {
		return errors.New("settings: max_restarts cannot be negative")
	}
	if s.LogRetention < 1 {
		return errors.New("settings: log_retention must be at least 1")
	}
	return nil
}

// SetUserSelection applies the only two fields the dashboard may change.
func (s *Settings) SetUserSelection(profile, devnetHome string, p Paths) error {
	switch profile {
	case ProfileDevnet, ProfileTestnet:
	case ProfileMainnet:
		return errors.New("mainnet is unavailable")
	default:
		return fmt.Errorf("unknown profile %q", profile)
	}
	if devnetHome != "" {
		if err := requireAbs("devnet_home", devnetHome); err != nil {
			return err
		}
		if !within(filepath.Join(p.Base, "nodes"), devnetHome) {
			return fmt.Errorf("devnet_home must stay inside %s", filepath.Join(p.Base, "nodes"))
		}
		s.DevnetHome = filepath.Clean(devnetHome)
	}
	s.Profile = profile
	return s.Validate(p)
}

// Save writes settings atomically with owner-only permissions where the
// platform supports it. The parent directory ACL is set by the installer.
func Save(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// IsLoopbackEndpoint accepts only http(s) or tcp loopback endpoints. The
// dashboard never talks to a remote RPC endpoint.
func IsLoopbackEndpoint(raw string) bool {
	v := strings.TrimSpace(strings.ToLower(raw))
	for _, prefix := range []string{"http://", "https://", "tcp://"} {
		v = strings.TrimPrefix(v, prefix)
	}
	if v == "" || strings.ContainsAny(v, "/?#@") {
		return false
	}
	host := v
	if i := strings.LastIndex(v, ":"); i > 0 {
		host = v[:i]
	}
	host = strings.Trim(host, "[]")
	switch host {
	case "127.0.0.1", "localhost", "::1":
		return true
	default:
		return false
	}
}

func requireAbs(name, p string) error {
	if strings.TrimSpace(p) == "" {
		return fmt.Errorf("settings: %s is empty", name)
	}
	if !filepath.IsAbs(p) {
		return fmt.Errorf("settings: %s must be an absolute path", name)
	}
	if filepath.Clean(p) != p {
		return fmt.Errorf("settings: %s is not clean", name)
	}
	return nil
}

func within(base, candidate string) bool {
	base = filepath.Clean(base)
	candidate = filepath.Clean(candidate)
	if candidate == base {
		return true
	}
	return strings.HasPrefix(candidate, base+string(os.PathSeparator))
}
