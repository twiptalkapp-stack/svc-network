// Package dashboard turns the service status contract into plain-language
// labels and button states. It contains no Windows API calls so it can be
// unit-tested on any platform.
package dashboard

import (
	"fmt"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

// Settings is the subset of service settings the dashboard renders.
type Settings struct {
	Profile          string
	DevnetHome       string
	TestnetRoot      string
	Configured       bool
	ConfigErr        string
	ProvisionAllowed bool
}

// Model is the latest data received from the service.
type Model struct {
	Status      *status.Snapshot
	Settings    Settings
	Logs        []string
	Diagnostics string
	Error       string
}

// View is the text the native window displays.
type View struct {
	ServiceLine     string
	NodeLine        string
	ProfileLine     string
	ChainLine       string
	HeightLine      string
	SyncLine        string
	PeersLine       string
	BlockTimeLine   string
	ValidatorLine   string
	SigningLine     string
	VaultLine       string
	DiskLine        string
	AutoStartLine   string
	MainnetLine     string
	ErrorLine       string
	StartReason     string
	CanStart        bool
	CanStop         bool
	CanConfigure    bool
	CanProvision    bool
	StatusSummary   string
	LogText         string
	DiagnosticsText string
}

// Build renders a model. Unknown values are shown as unknown, never guessed.
func Build(m Model) View {
	v := View{
		ServiceLine:     "Service: not reachable",
		NodeLine:        "Node: unknown",
		ProfileLine:     "Profile: unknown",
		ChainLine:       "Chain: unknown",
		HeightLine:      "Height: unknown",
		SyncLine:        "Sync: unknown",
		PeersLine:       "Peers: unknown",
		BlockTimeLine:   "Latest block time: unknown",
		ValidatorLine:   "Validator: unknown",
		SigningLine:     "Signing: unknown",
		VaultLine:       "Vault: not managed by this dashboard",
		DiskLine:        "Disk: unknown",
		AutoStartLine:   "Auto-start: off (consent not granted)",
		MainnetLine:     "Main network: unavailable - fail-closed",
		ErrorLine:       "",
		StartReason:     "The background service is not reachable.",
		StatusSummary:   "Service unreachable",
		LogText:         "No log lines loaded.",
		DiagnosticsText: "",
	}
	if m.Error != "" {
		v.ErrorLine = "Last error: " + m.Error
	}
	if len(m.Logs) > 0 {
		v.LogText = strings.Join(m.Logs, "\n")
	}
	if m.Diagnostics != "" {
		v.DiagnosticsText = m.Diagnostics
	}
	s := m.Status
	if s == nil {
		v.ProfileLine = "Profile: " + profileLabel(m.Settings.Profile)
		if m.Settings.ConfigErr != "" {
			v.ErrorLine = "Configuration error: " + m.Settings.ConfigErr
		}
		return v
	}

	v.ServiceLine = fmt.Sprintf("Service: %s (version %s, pid %d)", s.Service.State, s.Service.Version, s.Service.PID)
	v.NodeLine = nodeLine(s)
	v.ProfileLine = "Profile: " + profileLabel(s.Profile)
	v.ChainLine = "Chain: " + unknownIfEmpty(s.Network.ChainID)
	v.HeightLine = "Height: " + heightText(s.Chain.Height)
	v.SyncLine = "Sync: " + syncText(s.Chain.CatchingUp, s.Chain.RPCReachable)
	v.PeersLine = "Peers: " + peersText(s.Chain.PeerCount, s.Chain.RPCReachable)
	v.BlockTimeLine = "Latest block time: " + unknownIfEmpty(ptrString(s.Chain.LatestBlockTime))
	v.ValidatorLine = "Validator: " + unknownIfEmpty(ptrString(s.Validator.Address))
	v.SigningLine = signingText(s.Validator)
	v.VaultLine = "Vault: " + vaultText(s.Vault)
	v.DiskLine = "Disk: " + diskText(s.Disk)
	v.AutoStartLine = "Auto-start: " + autoStartText(s.AutoStart)
	v.MainnetLine = "Main network: unavailable - " + s.Mainnet.Reason
	if s.LastError != nil {
		v.ErrorLine = "Last error: " + s.LastError.Message
	} else if s.Node.Reason != "" {
		v.ErrorLine = "Node detail: " + s.Node.Reason
	}
	if s.Chain.RPCError != "" {
		v.ErrorLine = strings.TrimSpace(v.ErrorLine + " RPC: " + s.Chain.RPCError)
	}

	v.CanStart, v.CanStop, v.CanConfigure, v.StartReason = controls(s, m.Settings)
	v.CanProvision = canProvision(s, m.Settings)
	v.StatusSummary = nodeSummary(s)
	if len(m.Logs) > 0 {
		v.LogText = strings.Join(m.Logs, "\n")
	}
	if m.Diagnostics != "" {
		v.DiagnosticsText = m.Diagnostics
	}
	return v
}

func profileLabel(profile string) string {
	switch profile {
	case "devnet":
		return "Local test network (devnet)"
	case "testnet":
		return "Test network (testnet)"
	case "mainnet":
		return "Main network - unavailable"
	default:
		return "Not configured"
	}
}

func nodeLine(s *status.Snapshot) string {
	switch s.Node.State {
	case status.NodeRunning:
		managed := "supervised by this service"
		if !s.Node.Managed {
			managed = "managed by the external supervisor"
		}
		return fmt.Sprintf("Node: running (pid %d, %s)", s.Node.PID, managed)
	case status.NodeStopped:
		return "Node: stopped"
	case status.NodeNotConfigured:
		return "Node: not configured"
	case status.NodeNotInitialized:
		return "Node: data folder is not initialized"
	case status.NodeStarting:
		return "Node: starting"
	case status.NodeStopping:
		return "Node: stopping"
	default:
		return "Node: unknown"
	}
}

func nodeSummary(s *status.Snapshot) string {
	switch s.Node.State {
	case status.NodeRunning:
		return fmt.Sprintf("RUNNING (pid %d)", s.Node.PID)
	case status.NodeStopped:
		return "STOPPED"
	case status.NodeNotConfigured:
		return "SETUP REQUIRED"
	case status.NodeNotInitialized:
		return "DATA FOLDER NOT INITIALIZED"
	default:
		return "UNKNOWN"
	}
}

func controls(s *status.Snapshot, cfg Settings) (canStart, canStop, canConfigure bool, reason string) {
	if s.Profile == "mainnet" || s.Mainnet.Available {
		return false, false, false, "Mainnet is unavailable and cannot be started from this dashboard."
	}
	if !cfg.Configured {
		return false, false, true, "Choose a profile and apply the selection. The data folder and binary paths are administrator-controlled."
	}
	switch s.Node.State {
	case status.NodeRunning:
		return false, true, false, "The node is running. Stop it before changing profile or data folder."
	case status.NodeStopped:
		return true, false, true, ""
	case status.NodeUnknown:
		return false, false, false, "The node state is unknown. Refresh and check the service and node logs before starting."
	case status.NodeNotInitialized:
		if cfg.ProvisionAllowed && s.Profile == "devnet" {
			return false, false, true, "This data folder is not initialized. Press Initialize local devnet to create a disposable devnet with locally generated keys."
		}
		return false, false, true, "This data folder is not an initialized SVC devnet node. The dashboard does not create keys or genesis; initialize it with the SVC Setup installer or the advanced CLI."
	case status.NodeNotConfigured:
		return false, false, true, "Choose a profile and apply the selection. The data folder and binary paths are administrator-controlled."
	default:
		return false, false, false, "Wait for the node state to settle, then refresh."
	}
}

func canProvision(s *status.Snapshot, cfg Settings) bool {
	if s == nil || !cfg.ProvisionAllowed {
		return false
	}
	if s.Profile != "devnet" || s.Mainnet.Available {
		return false
	}
	return s.Node.State == status.NodeNotInitialized
}

func heightText(h *int64) string {
	if h == nil {
		return "unknown (RPC unreachable)"
	}
	return fmt.Sprintf("%d", *h)
}

func syncText(catching *bool, reachable bool) string {
	if !reachable || catching == nil {
		return "unknown (RPC unreachable)"
	}
	if *catching {
		return "catching up"
	}
	return "in sync (catching_up=false)"
}

func peersText(peers *int, reachable bool) string {
	if !reachable || peers == nil {
		return "unknown (RPC unreachable)"
	}
	return fmt.Sprintf("%d", *peers)
}

func signingText(v status.Validator) string {
	state := v.SigningState
	if state == "" {
		state = status.SigningUnknown
	}
	reason := strings.TrimSpace(v.SigningReason)
	if reason == "" {
		return "Signing: " + state
	}
	return "Signing: " + state + " - " + reason
}

func vaultText(v status.Vault) string {
	switch v.State {
	case status.VaultNotManaged:
		return "not managed by the dashboard (keys stay with the node)"
	default:
		return "unknown"
	}
}

func diskText(d status.Disk) string {
	if d.FreeBytes == nil || d.TotalBytes == nil {
		if d.Error != "" {
			return "unknown (" + d.Error + ")"
		}
		return "unknown"
	}
	return fmt.Sprintf("%s free of %s at %s", formatBytes(*d.FreeBytes), formatBytes(*d.TotalBytes), d.Path)
}

func autoStartText(a status.AutoStart) string {
	if a.Reason != "" {
		return a.Reason
	}
	if a.Enabled {
		return "enabled with recorded consent"
	}
	return "off"
}

func formatBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func unknownIfEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "unknown"
	}
	return s
}

func ptrString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
