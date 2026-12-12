package service

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

// Options wires the controller to the environment. Tests replace Runner, RPC,
// Clock, DiskFree and StartType with fakes.
type Options struct {
	Version      string
	Paths        settings.Paths
	SettingsPath string
	ConsentPath  string
	LogsDir      string
	Runner       Runner
	RPC          RPC
	Clock        func() time.Time
	DiskFree     func(string) (uint64, uint64, error)
	StartType    func() string
}

// Controller owns settings, the selected manager and the public snapshot.
type Controller struct {
	mu           sync.Mutex
	opts         Options
	cfg          settings.Settings
	configured   bool
	configErr    string
	manager      Manager
	consent      *consent.Store
	startedAt    time.Time
	lastErr      *status.Error
	provisioning bool
}

func NewController(opts Options) *Controller {
	if opts.Runner == nil {
		opts.Runner = ExecRunner{}
	}
	if opts.RPC == nil {
		opts.RPC = &HTTPRPC{}
	}
	if opts.Clock == nil {
		opts.Clock = time.Now
	}
	if opts.DiskFree == nil {
		opts.DiskFree = diskFree
	}
	if opts.StartType == nil {
		opts.StartType = serviceStartType
	}
	c := &Controller{
		opts:      opts,
		consent:   &consent.Store{Path: opts.ConsentPath, Now: opts.Clock},
		startedAt: opts.Clock().UTC(),
	}
	defaults := settings.Defaults(opts.Paths)
	cfg, exists, err := settings.Load(opts.SettingsPath, defaults)
	switch {
	case err != nil:
		c.cfg = defaults
		c.configErr = err.Error()
	case !exists:
		c.cfg = defaults
	default:
		if err := cfg.Validate(opts.Paths); err != nil {
			c.cfg = defaults
			c.configErr = err.Error()
		} else {
			c.cfg = cfg
			c.configured = true
			c.manager = c.buildManager(cfg)
		}
	}
	return c
}

func (c *Controller) buildManager(cfg settings.Settings) Manager {
	switch cfg.Profile {
	case settings.ProfileDevnet:
		return NewDevnetManager(cfg, c.opts.Paths, c.opts.Runner, c.opts.RPC, c.opts.LogsDir)
	case settings.ProfileTestnet:
		return NewTestnetManager(cfg, c.opts.Runner, c.opts.RPC)
	default:
		return nil
	}
}

// SettingsView is the safe settings representation returned to the dashboard.
type SettingsView struct {
	Settings   settings.Settings `json:"settings"`
	Configured bool              `json:"configured"`
	ConfigErr  string            `json:"config_error,omitempty"`
	Paths      settings.Paths    `json:"paths"`
}

func (c *Controller) Settings() SettingsView {
	c.mu.Lock()
	defer c.mu.Unlock()
	return SettingsView{Settings: c.cfg, Configured: c.configured, ConfigErr: c.configErr, Paths: c.opts.Paths}
}

// SetSelection changes only the profile and devnet home. It refuses while a
// node is running and never accepts binary paths from the dashboard.
func (c *Controller) SetSelection(ctx context.Context, profile, devnetHome string) (SettingsView, error) {
	c.mu.Lock()
	if c.manager != nil {
		rt := c.manager.Runtime(ctx)
		switch rt.State {
		case status.NodeRunning:
			c.mu.Unlock()
			return SettingsView{}, opErr(protocol.CodeAlreadyRunning, "stop the node before changing the profile or data folder")
		case status.NodeStopped, status.NodeNotInitialized, status.NodeNotConfigured:
		default:
			c.mu.Unlock()
			return SettingsView{}, opErr(protocol.CodeInternal, "cannot confirm the node is stopped (%s: %s); refusing to change the profile or data folder", rt.State, rt.Reason)
		}
	}
	cfg := c.cfg
	if err := cfg.SetUserSelection(profile, devnetHome, c.opts.Paths); err != nil {
		c.mu.Unlock()
		return SettingsView{}, opErr(protocol.CodeInvalidRequest, "%v", err)
	}
	if err := settings.Save(c.opts.SettingsPath, cfg); err != nil {
		c.mu.Unlock()
		return SettingsView{}, opErr(protocol.CodeInternal, "cannot save settings: %v", err)
	}
	// Runtime confirmed the old manager has no running node, so there is no
	// process to stop before replacing it.
	c.cfg = cfg
	c.configured = true
	c.configErr = ""
	c.manager = c.buildManager(cfg)
	view := SettingsView{Settings: c.cfg, Configured: c.configured, Paths: c.opts.Paths}
	c.mu.Unlock()
	return view, nil
}

func (c *Controller) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.cfg.Profile == settings.ProfileMainnet {
		c.mu.Unlock()
		return opErr(protocol.CodeMainnetLocked, "mainnet is fail-closed")
	}
	if c.configErr != "" {
		msg := c.configErr
		c.mu.Unlock()
		return opErr(protocol.CodeNotConfigured, "%s", msg)
	}
	if !c.configured {
		c.mu.Unlock()
		return opErr(protocol.CodeNotConfigured, "service settings are not configured; choose a profile and data folder first")
	}
	if c.manager == nil {
		c.mu.Unlock()
		return opErr(protocol.CodeNotConfigured, "no node manager is available for profile %q", c.cfg.Profile)
	}
	mgr := c.manager
	c.mu.Unlock()

	err := mgr.Start(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.lastErr = toStatusError(err)
		return err
	}
	c.lastErr = nil
	return nil
}

func (c *Controller) Stop(ctx context.Context) error {
	c.mu.Lock()
	mgr := c.manager
	c.mu.Unlock()
	if mgr == nil {
		return opErr(protocol.CodeNotConfigured, "no node manager is available")
	}
	err := mgr.Stop(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.lastErr = toStatusError(err)
		return err
	}
	c.lastErr = nil
	return nil
}

// ProvisionDevnet initializes a disposable devnet home on explicit request.
// It refuses an existing home, a running node and a build where provisioning
// is not enabled by the installer. It never returns key material.
func (c *Controller) ProvisionDevnet(ctx context.Context, chainID, moniker string) (ProvisionSummary, error) {
	c.mu.Lock()
	if c.cfg.Profile == settings.ProfileMainnet {
		c.mu.Unlock()
		return ProvisionSummary{}, opErr(protocol.CodeMainnetLocked, "mainnet is fail-closed")
	}
	if !c.configured || c.configErr != "" {
		msg := firstNonEmpty(c.configErr, "service settings are not configured")
		c.mu.Unlock()
		return ProvisionSummary{}, opErr(protocol.CodeNotConfigured, "%s", msg)
	}
	if !c.cfg.ProvisionAllowed {
		c.mu.Unlock()
		return ProvisionSummary{}, opErr(protocol.CodeInvalidRequest, "devnet initialization is not enabled by the installer")
	}
	if c.provisioning {
		c.mu.Unlock()
		return ProvisionSummary{}, opErr(protocol.CodeAlreadyRunning, "a devnet initialization is already in progress")
	}
	if c.manager != nil {
		rt := c.manager.Runtime(ctx)
		if rt.State == status.NodeRunning {
			c.mu.Unlock()
			return ProvisionSummary{}, opErr(protocol.CodeAlreadyRunning, "stop the node before initializing the data folder")
		}
	}
	cfg := c.cfg
	c.provisioning = true
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		c.provisioning = false
		c.mu.Unlock()
	}()

	p := Provisioner{Runner: c.opts.Runner, Clock: c.opts.Clock}
	summary, err := p.Provision(ctx, cfg.NodeBinary, cfg.DevnetHome, chainID, moniker,
		cfg.DevnetRPCPort, cfg.DevnetP2PPort, cfg.DevnetABCIPort)

	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.lastErr = toStatusError(err)
		return ProvisionSummary{}, err
	}
	c.lastErr = nil
	c.manager = c.buildManager(c.cfg)
	return summary, nil
}

func (c *Controller) Logs(ctx context.Context, tail int) (LogResult, error) {
	c.mu.Lock()
	mgr := c.manager
	c.mu.Unlock()
	if mgr == nil {
		return LogResult{}, opErr(protocol.CodeNotConfigured, "no node manager is available")
	}
	if tail <= 0 || tail > 500 {
		tail = 100
	}
	return mgr.Logs(ctx, tail)
}

func (c *Controller) Diagnostics(ctx context.Context) (DiagnosticResult, error) {
	c.mu.Lock()
	mgr := c.manager
	c.mu.Unlock()
	if mgr == nil {
		return DiagnosticResult{OK: false, ExitCode: -1, Error: "no node manager is available"}, nil
	}
	return mgr.Diagnostics(ctx)
}

func (c *Controller) Consent() (consent.Record, error) {
	return c.consent.Load()
}

func (c *Controller) SetConsent(enabled bool, textVersion, text string) (consent.Record, error) {
	if enabled {
		return c.consent.Grant(textVersion, text)
	}
	return c.consent.Revoke()
}

// Snapshot builds and validates the status document.
func (c *Controller) Snapshot(ctx context.Context) status.Snapshot {
	c.mu.Lock()
	cfg := c.cfg
	configured := c.configured
	configErr := c.configErr
	mgr := c.manager
	startedAt := c.startedAt
	lastErr := c.lastErr
	c.mu.Unlock()

	now := c.opts.Clock().UTC()
	activeProfile := cfg.Profile
	if !configured {
		activeProfile = ""
	}
	s := status.Snapshot{
		Schema:      status.SchemaV1,
		GeneratedAt: now.Format(time.RFC3339),
		Service: status.Service{
			Name:      "SvcValidator",
			Version:   c.opts.Version,
			State:     status.ServiceRunning,
			PID:       os.Getpid(),
			StartedAt: startedAt.Format(time.RFC3339),
		},
		Profile: activeProfile,
		Network: status.Network{Profile: activeProfile},
		Validator: status.Validator{
			SigningState: status.SigningUnknown,
		},
		Vault: status.Vault{
			State:  status.VaultNotManaged,
			Reason: "Validator keys are owned by the node process. The service never reads them and cannot report vault lock state.",
		},
		Mainnet: status.Mainnet{
			Available: false,
			Reason:    "Mainnet is fail-closed: verified official parameters, explicit approval and the existing SVC_MAINNET_ACK gate are required. The dashboard cannot enable it.",
		},
		LastError:   lastErr,
		Limitations: limitations(),
	}

	if !configured || mgr == nil {
		s.Node = status.Node{
			State:  status.NodeNotConfigured,
			Reason: firstNonEmpty(configErr, "service settings are not configured; choose a profile and data folder first"),
		}
	} else {
		rt := mgr.Runtime(ctx)
		s.Node = status.Node{
			State:         rt.State,
			PID:           rt.PID,
			Managed:       rt.Managed,
			StartedAt:     rt.StartedAt,
			ExitCode:      rt.ExitCode,
			LogPath:       rt.LogPath,
			Reason:        rt.Reason,
			Restarts:      rt.Restarts,
			NextRestartAt: rt.NextRestartAt,
		}
		s.Network.ChainID = rt.ChainID
		s.Network.NetworkID = rt.NetworkID
		s.Network.RPCEndpoint = rt.RPCEndpoint
		s.Chain = status.Chain{
			RPCReachable:    rt.RPCReachable,
			RPCError:        rt.RPCError,
			Height:          rt.Height,
			CatchingUp:      rt.CatchingUp,
			PeerCount:       rt.PeerCount,
			LatestBlockTime: rt.LatestBlockTime,
		}
		s.Validator = status.Validator{
			Address:       rt.ValidatorAddress,
			SigningState:  status.SigningUnknown,
			SigningReason: "The RPC status endpoint does not expose signing state; this milestone does not infer it.",
		}
	}

	dataPath := cfg.DevnetHome
	if cfg.Profile == settings.ProfileTestnet {
		dataPath = cfg.TestnetRoot
	}
	free, total, err := c.opts.DiskFree(dataPath)
	s.Disk = status.Disk{Path: dataPath}
	if err != nil {
		s.Disk.Error = err.Error()
	} else {
		s.Disk.FreeBytes = &free
		s.Disk.TotalBytes = &total
	}

	rec, cerr := c.consent.Load()
	startType := c.opts.StartType()
	s.AutoStart = status.AutoStart{
		ServiceStartType:   startType,
		ConsentRecorded:    cerr == nil && rec.Enabled,
		ConsentAt:          rec.ConsentedAt,
		ConsentTextVersion: rec.TextVersion,
	}
	switch {
	case cerr != nil:
		s.AutoStart.Reason = "Consent record is unreadable: " + cerr.Error()
	case !rec.Enabled:
		s.AutoStart.Reason = "Consent has not been granted; auto-start is off."
	case startType != "auto":
		s.AutoStart.Reason = "Consent is recorded, but the Windows service startup type is not Automatic. An administrator must apply it."
	default:
		s.AutoStart.Enabled = true
		s.AutoStart.Reason = "Enabled with recorded consent."
	}

	if err := status.Validate(s); err != nil {
		return fallbackSnapshot(s, err)
	}
	return s
}

func fallbackSnapshot(s status.Snapshot, err error) status.Snapshot {
	s.Chain = status.Chain{RPCReachable: false, RPCError: "status invariant failed"}
	s.Validator = status.Validator{Address: nil, SigningState: status.SigningUnknown}
	s.Node.State = status.NodeUnknown
	s.Node.PID = 0
	s.LastError = &status.Error{Code: protocol.CodeInternal, Message: "status invariant failed: " + err.Error()}
	if err := status.Validate(s); err != nil {
		return status.Snapshot{
			Schema:      status.SchemaV1,
			GeneratedAt: s.GeneratedAt,
			Service:     s.Service,
			Profile:     "",
			Node:        status.Node{State: status.NodeUnknown, Reason: "status unavailable"},
			Chain:       status.Chain{RPCReachable: false, RPCError: "status unavailable"},
			Validator:   status.Validator{SigningState: status.SigningUnknown},
			Vault:       status.Vault{State: status.VaultUnknown},
			Mainnet:     status.Mainnet{Available: false, Reason: "unavailable"},
			AutoStart:   status.AutoStart{ServiceStartType: "unknown"},
			LastError:   &status.Error{Code: protocol.CodeInternal, Message: "status unavailable"},
			Limitations: s.Limitations,
		}
	}
	return s
}

func (c *Controller) Close(ctx context.Context) {
	c.mu.Lock()
	mgr := c.manager
	c.mu.Unlock()
	if mgr != nil {
		mgr.Close(ctx)
	}
}

func toStatusError(err error) *status.Error {
	var oe *OpError
	if ok := asOpError(err, &oe); ok {
		return &status.Error{Code: oe.Code, Message: oe.Message}
	}
	return &status.Error{Code: protocol.CodeInternal, Message: err.Error()}
}

func asOpError(err error, target **OpError) bool {
	for err != nil {
		if e, ok := err.(*OpError); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func limitations() []string {
	return []string{
		"No MSI/MSIX installer or Authenticode signing is included; the service is installed by an administrator in this milestone.",
		"Key generation, genesis generation, vault unlock and validator signing are not exposed to the dashboard. The service never reads validator keys.",
		"Signing state is reported as unknown because the RPC status endpoint does not expose it.",
		"Auto-start consent is recorded, but applying the Windows service startup type still requires an administrator to run the service binary with --enable-autostart.",
		"Testnet mode delegates to the existing Rust supervisor and needs administrator-granted access to that separate root; devnet is the default path.",
		"Status responses containing a secret-like marker are blocked entirely, so a benign node error that names a key file can hide status until the error clears.",
		"Windows runtime validation has not been performed for this change; only Linux unit tests and Windows cross-compilation are available here.",
		"Mainnet remains fail-closed and cannot be selected or started.",
	}
}

var _ = fmt.Sprintf
