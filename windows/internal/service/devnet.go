package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

type devnetMeta struct {
	Profile   string `json:"profile"`
	ChainID   string `json:"chain_id"`
	NetworkID string `json:"network_id"`
	RPCPort   int    `json:"rpc_port"`
}

// DevnetManager supervises a devnet node process that this service started.
type DevnetManager struct {
	mu        sync.Mutex
	cfg       settings.Settings
	paths     settings.Paths
	runner    Runner
	rpc       RPC
	logsDir   string
	proc      Process
	done      chan struct{}
	pid       int
	startedAt time.Time
	exitCode  *int
	lastErr   string
	logPath   string
	meta      devnetMeta
	endpoint  string
	stopping  bool

	autoRestart  bool
	maxRestarts  int
	restarts     int
	restartTimer *time.Timer
	nextRestart  time.Time
	restarting   bool
}

func NewDevnetManager(cfg settings.Settings, paths settings.Paths, runner Runner, rpc RPC, logsDir string) *DevnetManager {
	m := &DevnetManager{
		cfg: cfg, paths: paths, runner: runner, rpc: rpc, logsDir: logsDir,
		autoRestart: cfg.AutoRestart, maxRestarts: cfg.MaxRestarts,
	}
	if meta, err := loadDevnetMeta(cfg.DevnetHome); err == nil {
		m.meta = meta
		m.endpoint = deriveEndpoint(cfg, meta)
	}
	return m
}

// restartDelay is the bounded exponential backoff between automatic restarts.
func restartDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	d := 2 * time.Second << uint(attempt-1)
	if d > 60*time.Second {
		d = 60 * time.Second
	}
	return d
}

func loadDevnetMeta(home string) (devnetMeta, error) {
	if !filepath.IsAbs(home) {
		return devnetMeta{}, errors.New("node home must be absolute")
	}
	b, err := os.ReadFile(filepath.Join(home, "config", "svc-node.json"))
	if err != nil {
		return devnetMeta{}, fmt.Errorf("node home is not initialized: %w", err)
	}
	var m devnetMeta
	if err := json.Unmarshal(b, &m); err != nil {
		return devnetMeta{}, fmt.Errorf("node metadata is invalid: %w", err)
	}
	if m.Profile != settings.ProfileDevnet {
		return devnetMeta{}, fmt.Errorf("node profile %q is not devnet", m.Profile)
	}
	if !strings.HasPrefix(m.ChainID, "svc-local-") {
		return devnetMeta{}, errors.New("node chain id is not a disposable svc-local-* chain")
	}
	if m.RPCPort <= 0 || m.RPCPort > 65535 {
		return devnetMeta{}, errors.New("node rpc_port is invalid")
	}
	return m, nil
}

func deriveEndpoint(cfg settings.Settings, meta devnetMeta) string {
	if cfg.RPCEndpoint != "" {
		return cfg.RPCEndpoint
	}
	if meta.RPCPort > 0 {
		return fmt.Sprintf("http://127.0.0.1:%d", meta.RPCPort)
	}
	return ""
}

func resolveBinary(path, what string) error {
	if strings.TrimSpace(path) == "" {
		return opErr(protocol.CodeBinaryMissing, "%s path is not configured", what)
	}
	info, err := os.Stat(path)
	if err != nil {
		return opErr(protocol.CodeBinaryMissing, "%s not found at %s", what, path)
	}
	if info.IsDir() {
		return opErr(protocol.CodeBinaryMissing, "%s path is a directory: %s", what, path)
	}
	return nil
}

func (m *DevnetManager) runningLocked() bool {
	if m.proc == nil || m.done == nil {
		return false
	}
	select {
	case <-m.done:
		return false
	default:
		return true
	}
}

func (m *DevnetManager) Start(ctx context.Context) error {
	return m.start(ctx, false)
}

func (m *DevnetManager) start(ctx context.Context, automatic bool) error {
	m.mu.Lock()
	if !automatic {
		if m.restartTimer != nil {
			m.restartTimer.Stop()
			m.restartTimer = nil
		}
		m.restarts = 0
		m.nextRestart = time.Time{}
	}
	if m.runningLocked() {
		pid := m.pid
		m.mu.Unlock()
		return opErr(protocol.CodeAlreadyRunning, "node is already running (pid %d)", pid)
	}
	home := m.cfg.DevnetHome
	if err := m.cfg.Validate(m.paths); err != nil {
		m.mu.Unlock()
		return opErr(protocol.CodeNotConfigured, "%v", err)
	}
	meta, err := loadDevnetMeta(home)
	if err != nil {
		m.mu.Unlock()
		return opErr(protocol.CodeNotInitialized, "%v; the dashboard does not create keys or genesis", err)
	}
	if err := resolveBinary(m.cfg.NodeBinary, "node binary"); err != nil {
		m.mu.Unlock()
		return err
	}
	if err := os.MkdirAll(m.logsDir, 0o700); err != nil {
		m.mu.Unlock()
		return opErr(protocol.CodeInternal, "cannot create log directory: %v", err)
	}
	_, _ = rotateLogs(m.logsDir, m.cfg.LogRetention)
	logPath := filepath.Join(m.logsDir, "node-"+time.Now().UTC().Format("20060102T150405Z")+".log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		m.mu.Unlock()
		return opErr(protocol.CodeInternal, "cannot create log file: %v", err)
	}
	proc, err := m.runner.Start(ctx, LaunchSpec{
		Path:   m.cfg.NodeBinary,
		Args:   []string{"start", "--home", home},
		Dir:    home,
		Stdout: logFile,
		Stderr: logFile,
	})
	_ = logFile.Close()
	if err != nil {
		m.mu.Unlock()
		return opErr(protocol.CodeInternal, "cannot start node binary: %v", err)
	}
	done := make(chan struct{})
	m.proc = proc
	m.done = done
	m.pid = proc.PID()
	m.startedAt = time.Now().UTC()
	m.exitCode = nil
	m.lastErr = ""
	m.logPath = logPath
	m.meta = meta
	m.endpoint = deriveEndpoint(m.cfg, meta)
	m.stopping = false
	m.mu.Unlock()

	go func() {
		code, waitErr := proc.Wait()
		m.mu.Lock()
		m.exitCode = &code
		switch {
		case waitErr != nil:
			if !m.stopping {
				m.lastErr = "node process exited: " + waitErr.Error()
			}
		case code != 0:
			if !m.stopping {
				m.lastErr = fmt.Sprintf("node exited with code %d", code)
			}
		}
		m.proc = nil
		close(done)
		if !m.stopping {
			m.scheduleRestartLocked()
		}
		m.mu.Unlock()
	}()

	select {
	case <-done:
		lines, _, _ := tailFile(logPath, 12, 32<<10)
		msg := strings.Join(lines, " | ")
		if msg == "" {
			msg = "no log output"
		}
		return opErr(protocol.CodeInternal, "node exited during startup: %s", msg)
	case <-time.After(700 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return opErr(protocol.CodeTimeout, "startup check timed out")
	}
}

// scheduleRestartLocked schedules one bounded automatic restart. The caller
// must hold m.mu.
func (m *DevnetManager) scheduleRestartLocked() {
	if !m.autoRestart || m.stopping || m.restartTimer != nil {
		return
	}
	if m.restarts >= m.maxRestarts {
		if m.lastErr == "" {
			m.lastErr = "automatic restart limit reached; the node is stopped"
		} else if !strings.Contains(m.lastErr, "restart limit reached") {
			m.lastErr += "; automatic restart limit reached"
		}
		return
	}
	m.restarts++
	delay := restartDelay(m.restarts)
	m.nextRestart = time.Now().Add(delay)
	m.restartTimer = time.AfterFunc(delay, m.autoStart)
}

func (m *DevnetManager) autoStart() {
	m.mu.Lock()
	if m.stopping || m.runningLocked() {
		m.mu.Unlock()
		return
	}
	m.restartTimer = nil
	m.nextRestart = time.Time{}
	m.restarting = true
	m.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = m.start(ctx, true)

	m.mu.Lock()
	m.restarting = false
	m.mu.Unlock()
}

func (m *DevnetManager) Stop(ctx context.Context) error {
	m.mu.Lock()
	if m.restartTimer != nil {
		m.restartTimer.Stop()
		m.restartTimer = nil
	}
	m.nextRestart = time.Time{}
	if !m.runningLocked() {
		m.stopping = true
		m.mu.Unlock()
		return nil
	}
	proc := m.proc
	done := m.done
	pid := m.pid
	m.stopping = true
	m.mu.Unlock()

	if err := proc.Kill(); err != nil {
		// The process may have exited between the check and the kill.
		select {
		case <-done:
			return nil
		default:
			m.mu.Lock()
			m.stopping = false
			m.mu.Unlock()
			return opErr(protocol.CodeInternal, "cannot stop node (pid %d): %v", pid, err)
		}
	}
	select {
	case <-done:
		return nil
	case <-time.After(10 * time.Second):
		return opErr(protocol.CodeTimeout, "node (pid %d) did not stop within 10s", pid)
	case <-ctx.Done():
		return opErr(protocol.CodeTimeout, "stop request cancelled")
	}
}

func (m *DevnetManager) Runtime(ctx context.Context) Runtime {
	m.mu.Lock()
	running := m.runningLocked()
	rt := Runtime{
		State:       status.NodeStopped,
		PID:         m.pid,
		Managed:     true,
		LogPath:     m.logPath,
		ExitCode:    m.exitCode,
		Reason:      m.lastErr,
		ChainID:     m.meta.ChainID,
		NetworkID:   m.meta.NetworkID,
		RPCEndpoint: m.endpoint,
		Restarts:    m.restarts,
	}
	if !m.nextRestart.IsZero() {
		rt.NextRestartAt = m.nextRestart.Format(time.RFC3339)
		if rt.Reason == "" {
			rt.Reason = "automatic restart scheduled at " + rt.NextRestartAt
		}
	}
	if running {
		rt.State = status.NodeRunning
		rt.PID = m.pid
		rt.StartedAt = m.startedAt.Format(time.RFC3339)
	} else {
		rt.PID = 0
		meta, err := loadDevnetMeta(m.cfg.DevnetHome)
		if err != nil {
			rt.State = status.NodeNotInitialized
			rt.Reason = err.Error() + "; the dashboard does not create keys or genesis"
			rt.ChainID = ""
			rt.NetworkID = ""
		} else {
			if rt.ChainID == "" {
				rt.ChainID = meta.ChainID
			}
			if rt.NetworkID == "" {
				rt.NetworkID = meta.NetworkID
			}
			if rt.RPCEndpoint == "" {
				rt.RPCEndpoint = deriveEndpoint(m.cfg, meta)
			}
			switch {
			case m.stopping && rt.Reason == "":
				rt.Reason = "node stopped by the service"
			case rt.Reason == "":
				rt.Reason = "no node process is supervised by the service"
			}
		}
	}
	endpoint := m.endpoint
	m.mu.Unlock()

	if !running {
		return rt
	}
	if endpoint == "" {
		rt.RPCError = "RPC endpoint is not configured"
		return rt
	}
	callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	data, err := m.rpc.Status(callCtx, endpoint)
	if err != nil {
		rt.RPCError = err.Error()
		return rt
	}
	rt.RPCReachable = true
	if data.ChainID != "" {
		rt.ChainID = data.ChainID
	}
	rt.Height = data.Height
	rt.CatchingUp = data.CatchingUp
	rt.PeerCount = data.PeerCount
	rt.LatestBlockTime = data.LatestBlockTime
	rt.ValidatorAddress = data.ValidatorAddress
	return rt
}

func (m *DevnetManager) Logs(ctx context.Context, tail int) (LogResult, error) {
	m.mu.Lock()
	path := m.logPath
	m.mu.Unlock()
	if path == "" {
		if p, err := latestNodeLog(m.logsDir); err == nil {
			path = p
		}
	}
	if path == "" {
		return LogResult{Error: "no node log file exists yet"}, nil
	}
	lines, truncated, err := tailFile(path, tail, 256<<10)
	if err != nil {
		return LogResult{File: path, Error: err.Error()}, nil
	}
	return LogResult{File: path, Lines: lines, Truncated: truncated}, nil
}

func (m *DevnetManager) Diagnostics(ctx context.Context) (DiagnosticResult, error) {
	if err := resolveBinary(m.cfg.NodeBinary, "node binary"); err != nil {
		return DiagnosticResult{OK: false, ExitCode: -1, Error: err.Error()}, nil
	}
	callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	res, err := m.runner.Run(callCtx, LaunchSpec{
		Path: m.cfg.NodeBinary,
		Args: []string{"doctor", "--home", m.cfg.DevnetHome},
		Dir:  m.cfg.DevnetHome,
	})
	if err != nil {
		return DiagnosticResult{OK: false, ExitCode: -1, Error: err.Error()}, nil
	}
	out := res.Stdout
	if strings.TrimSpace(res.Stderr) != "" {
		if out != "" {
			out += "\n"
		}
		out += res.Stderr
	}
	return DiagnosticResult{OK: res.ExitCode == 0, ExitCode: res.ExitCode, Output: truncateText(redactOutput(out), 64<<10)}, nil
}

func (m *DevnetManager) Close(ctx context.Context) {
	_ = m.Stop(ctx)
}

func redactOutput(s string) string {
	lines := strings.Split(s, "\n")
	return strings.Join(redactLines(lines), "\n")
}
