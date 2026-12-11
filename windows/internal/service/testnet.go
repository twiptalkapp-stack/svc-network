package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

// TestnetManager delegates to the existing Rust supervisor CLI. The service
// does not own the process in this mode; it reports the supervisor's pidfile
// state and never invents a running state.
type TestnetManager struct {
	cfg    settings.Settings
	runner Runner
	rpc    RPC
}

func NewTestnetManager(cfg settings.Settings, runner Runner, rpc RPC) *TestnetManager {
	return &TestnetManager{cfg: cfg, runner: runner, rpc: rpc}
}

func (m *TestnetManager) args(rest ...string) []string {
	base := []string{"--profile", settings.ProfileTestnet, "--root", m.cfg.TestnetRoot}
	return append(base, rest...)
}

func (m *TestnetManager) run(ctx context.Context, timeout time.Duration, rest ...string) (CommandResult, error) {
	if err := resolveBinary(m.cfg.SupervisorBinary, "supervisor binary"); err != nil {
		return CommandResult{}, err
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return m.runner.Run(callCtx, LaunchSpec{
		Path: m.cfg.SupervisorBinary,
		Args: m.args(rest...),
	})
}

func (m *TestnetManager) Start(ctx context.Context) error {
	res, err := m.run(ctx, 15*time.Second, "start")
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		return opErr(protocol.CodeInternal, "supervisor start failed: %s", lastNonEmpty(redactOutput(res.Stderr), redactOutput(res.Stdout)))
	}
	return nil
}

func (m *TestnetManager) Stop(ctx context.Context) error {
	res, err := m.run(ctx, 15*time.Second, "stop")
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		return opErr(protocol.CodeInternal, "supervisor stop failed: %s", lastNonEmpty(redactOutput(res.Stderr), redactOutput(res.Stdout)))
	}
	return nil
}

type testnetStatusJSON struct {
	Network string `json:"network"`
	State   string `json:"state"`
	PID     *int   `json:"pid"`
	ChainID string `json:"chain_id"`
	Started string `json:"started"`
	Log     string `json:"log"`
}

func (m *TestnetManager) Runtime(ctx context.Context) Runtime {
	rt := Runtime{State: status.NodeUnknown, Managed: false, RPCEndpoint: m.cfg.RPCEndpoint}
	res, err := m.run(ctx, 10*time.Second, "status", "--json")
	if err != nil {
		rt.Reason = err.Error()
		return rt
	}
	if res.ExitCode != 0 {
		rt.Reason = "supervisor status failed: " + lastNonEmpty(redactOutput(res.Stderr), redactOutput(res.Stdout))
		return rt
	}
	var st testnetStatusJSON
	if err := json.Unmarshal([]byte(res.Stdout), &st); err != nil {
		rt.Reason = "supervisor status output is not valid JSON"
		return rt
	}
	rt.ChainID = st.ChainID
	rt.LogPath = st.Log
	switch st.State {
	case "running":
		if st.PID == nil || *st.PID <= 0 {
			rt.State = status.NodeUnknown
			rt.Reason = "supervisor reports running without a pid"
			return rt
		}
		rt.State = status.NodeRunning
		rt.PID = *st.PID
		rt.StartedAt = st.Started
	case "stopped":
		rt.State = status.NodeStopped
		rt.Reason = "node is stopped according to the supervisor pidfile"
	default:
		rt.State = status.NodeUnknown
		rt.Reason = fmt.Sprintf("supervisor reported state %q", st.State)
		return rt
	}
	if rt.State != status.NodeRunning {
		return rt
	}
	if m.cfg.RPCEndpoint == "" {
		rt.RPCError = "RPC endpoint is not configured for the testnet profile"
		return rt
	}
	callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	data, err := m.rpc.Status(callCtx, m.cfg.RPCEndpoint)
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

func (m *TestnetManager) Logs(ctx context.Context, tail int) (LogResult, error) {
	if tail <= 0 {
		tail = 50
	}
	res, err := m.run(ctx, 15*time.Second, "logs", "--tail", fmt.Sprintf("%d", tail))
	if err != nil {
		return LogResult{Error: err.Error()}, nil
	}
	out := res.Stdout
	if res.ExitCode != 0 {
		out = lastNonEmpty(res.Stderr, res.Stdout)
	}
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	lines = redactLines(lines)
	return LogResult{Lines: lines, Truncated: false}, nil
}

func (m *TestnetManager) Diagnostics(ctx context.Context) (DiagnosticResult, error) {
	res, err := m.run(ctx, 20*time.Second, "doctor")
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

func (m *TestnetManager) Close(ctx context.Context) {
	// The Rust supervisor owns the detached node. Stop it on service shutdown
	// so a stopped service does not leave an unsupervised node behind.
	_ = m.Stop(ctx)
}

func lastNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return truncateText(strings.TrimSpace(v), 8<<10)
		}
	}
	return "no output"
}
