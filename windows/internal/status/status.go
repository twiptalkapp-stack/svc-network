// Package status defines the versioned, truthful status contract that the
// dashboard renders. Unknown values are represented as null plus a reason;
// the service must never invent a height, peer count or running state.
package status

import (
	"encoding/json"
	"fmt"
	"strings"
)

// SchemaV1 is the only status schema this build emits.
const SchemaV1 = "status/v1"

// Node states.
const (
	NodeStopped        = "stopped"
	NodeStarting       = "starting"
	NodeRunning        = "running"
	NodeStopping       = "stopping"
	NodeUnknown        = "unknown"
	NodeNotConfigured  = "not_configured"
	NodeNotInitialized = "not_initialized"
)

// Service states.
const (
	ServiceRunning = "running"
	ServiceUnknown = "unknown"
)

// Vault states. "unlocked" is deliberately not produced by this milestone:
// the dashboard never reads key material and cannot prove vault state.
const (
	VaultNotManaged = "not_managed"
	VaultUnknown    = "unknown"
)

// Signing states.
const (
	SigningUnknown = "unknown"
)

// Snapshot is the complete status document. It contains only public data:
// there is no field for a private key, passphrase, seed or genesis secret.
type Snapshot struct {
	Schema      string    `json:"schema"`
	GeneratedAt string    `json:"generated_at"`
	Service     Service   `json:"service"`
	Profile     string    `json:"profile"`
	Network     Network   `json:"network"`
	Node        Node      `json:"node"`
	Chain       Chain     `json:"chain"`
	Validator   Validator `json:"validator"`
	Vault       Vault     `json:"vault"`
	Disk        Disk      `json:"disk"`
	Mainnet     Mainnet   `json:"mainnet"`
	AutoStart   AutoStart `json:"auto_start"`
	LastError   *Error    `json:"last_error,omitempty"`
	Limitations []string  `json:"limitations"`
}

// Service describes the background service itself.
type Service struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	State     string `json:"state"`
	PID       int    `json:"pid,omitempty"`
	StartedAt string `json:"started_at,omitempty"`
}

// Network describes the selected profile and its public identity.
type Network struct {
	Profile     string `json:"profile"`
	ChainID     string `json:"chain_id,omitempty"`
	NetworkID   string `json:"network_id,omitempty"`
	RPCEndpoint string `json:"rpc_endpoint,omitempty"`
}

// Node describes the supervised node process.
type Node struct {
	State         string `json:"state"`
	PID           int    `json:"pid,omitempty"`
	Managed       bool   `json:"managed"`
	StartedAt     string `json:"started_at,omitempty"`
	ExitCode      *int   `json:"exit_code,omitempty"`
	LogPath       string `json:"log_path,omitempty"`
	Reason        string `json:"reason,omitempty"`
	Restarts      int    `json:"restarts,omitempty"`
	NextRestartAt string `json:"next_restart_at,omitempty"`
}

// Chain describes consensus-visible values. Every numeric field is null when
// RPC is unreachable; it is never filled with a placeholder.
type Chain struct {
	RPCReachable    bool    `json:"rpc_reachable"`
	RPCError        string  `json:"rpc_error,omitempty"`
	Height          *int64  `json:"height"`
	CatchingUp      *bool   `json:"catching_up"`
	PeerCount       *int    `json:"peer_count"`
	LatestBlockTime *string `json:"latest_block_time"`
}

// Validator contains only public identity. Signing state is not inferred.
type Validator struct {
	Address       *string `json:"address"`
	SigningState  string  `json:"signing_state"`
	SigningReason string  `json:"signing_reason,omitempty"`
}

// Vault reports custody without touching key material.
type Vault struct {
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}

// Disk reports free space on the data volume.
type Disk struct {
	Path       string  `json:"path,omitempty"`
	FreeBytes  *uint64 `json:"free_bytes"`
	TotalBytes *uint64 `json:"total_bytes"`
	Error      string  `json:"error,omitempty"`
}

// Mainnet is always unavailable in this milestone.
type Mainnet struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
}

// AutoStart records explicit consent and the observed service startup type.
type AutoStart struct {
	ConsentRecorded    bool   `json:"consent_recorded"`
	ConsentAt          string `json:"consent_at,omitempty"`
	ConsentTextVersion string `json:"consent_text_version,omitempty"`
	ServiceStartType   string `json:"service_start_type"`
	Enabled            bool   `json:"enabled"`
	Reason             string `json:"reason,omitempty"`
}

// Error is a safe, structured failure.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Validate enforces the truthfulness invariants of the contract. It is used
// before every response and by tests.
func Validate(s Snapshot) error {
	if s.Schema != SchemaV1 {
		return fmt.Errorf("status: unsupported schema %q", s.Schema)
	}
	if s.Service.State != ServiceRunning && s.Service.State != ServiceUnknown {
		return fmt.Errorf("status: invalid service state %q", s.Service.State)
	}
	switch s.Profile {
	case "", "devnet", "testnet":
	default:
		return fmt.Errorf("status: profile %q is not available in this milestone", s.Profile)
	}
	switch s.Node.State {
	case NodeStopped, NodeStarting, NodeRunning, NodeStopping, NodeUnknown, NodeNotConfigured, NodeNotInitialized:
	default:
		return fmt.Errorf("status: invalid node state %q", s.Node.State)
	}
	if s.Node.State == NodeRunning && s.Node.PID <= 0 {
		return fmt.Errorf("status: running node must have a pid")
	}
	if s.Node.State == NodeStopped && s.Node.PID != 0 {
		return fmt.Errorf("status: stopped node must not have a pid")
	}
	if s.Node.Managed && s.Node.State == NodeRunning && s.Node.PID <= 0 {
		return fmt.Errorf("status: managed running node must have a pid")
	}
	if !s.Chain.RPCReachable {
		if s.Chain.Height != nil || s.Chain.CatchingUp != nil || s.Chain.PeerCount != nil || s.Chain.LatestBlockTime != nil {
			return fmt.Errorf("status: chain values must be null when RPC is unreachable")
		}
		if s.Validator.Address != nil {
			return fmt.Errorf("status: validator address must be null when RPC is unreachable")
		}
	}
	if s.Vault.State == "unlocked" {
		return fmt.Errorf("status: this milestone must not claim an unlocked vault")
	}
	if s.Mainnet.Available {
		return fmt.Errorf("status: mainnet must remain unavailable")
	}
	if s.AutoStart.Enabled && !s.AutoStart.ConsentRecorded {
		return fmt.Errorf("status: auto-start cannot be enabled without recorded consent")
	}
	if s.Validator.SigningState != SigningUnknown {
		return fmt.Errorf("status: signing state must be %q in this milestone", SigningUnknown)
	}
	if s.Node.Restarts < 0 {
		return fmt.Errorf("status: restart count cannot be negative")
	}
	if s.Node.State == NodeRunning && s.Node.NextRestartAt != "" {
		return fmt.Errorf("status: a running node cannot have a scheduled restart")
	}
	return nil
}

// Marshal validates and encodes a snapshot.
func Marshal(s Snapshot) ([]byte, error) {
	if err := Validate(s); err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

// ContainsSecretMarker reports whether encoded JSON looks like it contains
// private key material. It is a defence-in-depth check for tests and for the
// response path, not a substitute for never reading keys.
func ContainsSecretMarker(b []byte) bool {
	lower := strings.ToLower(string(b))
	for _, marker := range []string{
		"priv_validator_key",
		"private_key",
		"priv_key",
		"passphrase",
		"mnemonic",
		"node_key",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
