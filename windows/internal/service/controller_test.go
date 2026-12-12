package service

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

type testEnv struct {
	paths        settings.Paths
	settingsPath string
	consentPath  string
	logsDir      string
	home         string
	bin          string
}

func setupDevnet(t *testing.T) testEnv {
	t.Helper()
	base := filepath.Join(t.TempDir(), "Validator")
	paths := settings.Paths{Base: base, ExeDir: filepath.Join(base, "bin")}
	if err := os.MkdirAll(paths.ExeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(base, "nodes", "devnet")
	if err := os.MkdirAll(filepath.Join(home, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	meta := map[string]any{
		"profile":    "devnet",
		"chain_id":   "svc-local-test",
		"network_id": "svc-local-test",
		"rpc_port":   26657,
	}
	b, _ := json.Marshal(meta)
	if err := os.WriteFile(filepath.Join(home, "config", "svc-node.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(paths.ExeDir, "svc-node.exe")
	if err := os.WriteFile(bin, []byte("fake binary"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := settings.Defaults(paths)
	cfg.Profile = settings.ProfileDevnet
	cfg.DevnetHome = home
	cfg.NodeBinary = bin
	settingsPath := filepath.Join(base, "service.json")
	if err := settings.Save(settingsPath, cfg); err != nil {
		t.Fatal(err)
	}
	return testEnv{
		paths:        paths,
		settingsPath: settingsPath,
		consentPath:  filepath.Join(base, "auto-start-consent.json"),
		logsDir:      filepath.Join(base, "logs"),
		home:         home,
		bin:          bin,
	}
}

func newTestController(t *testing.T, env testEnv, runner Runner, rpc RPC, startType string) *Controller {
	t.Helper()
	if runner == nil {
		runner = &fakeRunner{}
	}
	if rpc == nil {
		rpc = &fakeRPC{data: ChainData{
			ChainID:          "svc-local-test",
			Height:           ptrInt64(42),
			CatchingUp:       ptrBool(false),
			PeerCount:        ptrInt(3),
			LatestBlockTime:  ptrString("2026-01-02T03:04:00Z"),
			ValidatorAddress: ptrString("ABCDEF"),
		}}
	}
	if startType == "" {
		startType = "manual"
	}
	return NewController(Options{
		Version:      "test",
		Paths:        env.paths,
		SettingsPath: env.settingsPath,
		ConsentPath:  env.consentPath,
		LogsDir:      env.logsDir,
		Runner:       runner,
		RPC:          rpc,
		Clock:        fixedClock,
		DiskFree:     func(string) (uint64, uint64, error) { return 100, 200, nil },
		StartType:    func() string { return startType },
	})
}

func TestControllerProvisionDevnetRespectsInstallerGate(t *testing.T) {
	base := filepath.Join(t.TempDir(), "Validator")
	paths := settings.Paths{Base: base, ExeDir: filepath.Join(base, "bin")}
	if err := os.MkdirAll(paths.ExeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(base, "nodes", "devnet")
	bin := filepath.Join(paths.ExeDir, "svc-node.exe")
	if err := os.WriteFile(bin, []byte("fake binary"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := settings.Defaults(paths)
	cfg.DevnetHome = home
	cfg.NodeBinary = bin
	cfg.ProvisionAllowed = false
	settingsPath := filepath.Join(base, "service.json")
	if err := settings.Save(settingsPath, cfg); err != nil {
		t.Fatal(err)
	}
	env := testEnv{paths: paths, settingsPath: settingsPath, consentPath: filepath.Join(base, "c.json"), logsDir: filepath.Join(base, "logs"), home: home, bin: bin}
	c := newTestController(t, env, &scriptRunner{}, nil, "")
	if _, err := c.ProvisionDevnet(context.Background(), "svc-local-test-1", "svc-gui"); err == nil {
		t.Fatal("provisioning must be refused when the installer did not enable it")
	}

	cfg.ProvisionAllowed = true
	if err := settings.Save(settingsPath, cfg); err != nil {
		t.Fatal(err)
	}
	c = newTestController(t, env, &scriptRunner{}, nil, "")
	sum, err := c.ProvisionDevnet(context.Background(), "svc-local-test-1", "svc-gui")
	if err != nil {
		t.Fatal(err)
	}
	if sum.ChainID != "svc-local-test-1" || sum.ValidatorAddress != "SVCVAL" {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}

func TestControllerProvisionDevnetRejectsMainnet(t *testing.T) {
	env := setupDevnet(t)
	c := newTestController(t, env, &scriptRunner{}, nil, "")
	if _, err := c.ProvisionDevnet(context.Background(), "svc-mainnet-1", "svc-gui"); err == nil {
		t.Fatal("mainnet provisioning must be refused")
	}
}

func TestControllerSnapshotStopped(t *testing.T) {
	env := setupDevnet(t)
	c := newTestController(t, env, nil, nil, "")
	s := c.Snapshot(context.Background())
	if err := status.Validate(s); err != nil {
		t.Fatal(err)
	}
	if s.Node.State != status.NodeStopped {
		t.Fatalf("node state = %q", s.Node.State)
	}
	if s.Network.ChainID != "svc-local-test" {
		t.Fatalf("chain id = %q", s.Network.ChainID)
	}
	if s.Mainnet.Available {
		t.Fatal("mainnet must be unavailable")
	}
	if s.Vault.State != status.VaultNotManaged {
		t.Fatalf("vault state = %q", s.Vault.State)
	}
	if s.Disk.FreeBytes == nil || *s.Disk.FreeBytes != 100 {
		t.Fatalf("disk not reported: %+v", s.Disk)
	}
	if s.AutoStart.ConsentRecorded || s.AutoStart.Enabled {
		t.Fatal("auto-start must be off by default")
	}
}

func TestControllerStartStop(t *testing.T) {
	env := setupDevnet(t)
	runner := &fakeRunner{}
	c := newTestController(t, env, runner, nil, "")
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := c.Snapshot(context.Background())
	if err := status.Validate(s); err != nil {
		t.Fatal(err)
	}
	if s.Node.State != status.NodeRunning || s.Node.PID != 1234 {
		t.Fatalf("unexpected node: %+v", s.Node)
	}
	if !s.Chain.RPCReachable || s.Chain.Height == nil || *s.Chain.Height != 42 {
		t.Fatalf("unexpected chain: %+v", s.Chain)
	}
	if s.Chain.PeerCount == nil || *s.Chain.PeerCount != 3 {
		t.Fatalf("peers = %+v", s.Chain.PeerCount)
	}
	if s.Validator.Address == nil || *s.Validator.Address != "ABCDEF" {
		t.Fatalf("validator = %+v", s.Validator)
	}
	specs := runner.startedSpecs()
	if len(specs) != 1 {
		t.Fatalf("expected one launch, got %d", len(specs))
	}
	if specs[0].Path != env.bin {
		t.Fatalf("launched %q, want %q", specs[0].Path, env.bin)
	}
	wantArgs := []string{"start", "--home", env.home}
	if strings.Join(specs[0].Args, "\x00") != strings.Join(wantArgs, "\x00") {
		t.Fatalf("args = %v, want %v", specs[0].Args, wantArgs)
	}

	if err := c.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	s = c.Snapshot(context.Background())
	if s.Node.State != status.NodeStopped || s.Node.PID != 0 {
		t.Fatalf("unexpected stopped node: %+v", s.Node)
	}
}

func TestControllerStartAlreadyRunning(t *testing.T) {
	env := setupDevnet(t)
	c := newTestController(t, env, nil, nil, "")
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	err := c.Start(context.Background())
	var oe *OpError
	if !errors.As(err, &oe) || oe.Code != protocol.CodeAlreadyRunning {
		t.Fatalf("expected already_running, got %v", err)
	}
}

func TestControllerNotInitialized(t *testing.T) {
	env := setupDevnet(t)
	if err := os.Remove(filepath.Join(env.home, "config", "svc-node.json")); err != nil {
		t.Fatal(err)
	}
	c := newTestController(t, env, nil, nil, "")
	err := c.Start(context.Background())
	var oe *OpError
	if !errors.As(err, &oe) || oe.Code != protocol.CodeNotInitialized {
		t.Fatalf("expected not_initialized, got %v", err)
	}
	if !strings.Contains(err.Error(), "does not create keys or genesis") {
		t.Fatalf("missing safety explanation: %v", err)
	}
}

func TestControllerMissingBinary(t *testing.T) {
	env := setupDevnet(t)
	if err := os.Remove(env.bin); err != nil {
		t.Fatal(err)
	}
	c := newTestController(t, env, nil, nil, "")
	err := c.Start(context.Background())
	var oe *OpError
	if !errors.As(err, &oe) || oe.Code != protocol.CodeBinaryMissing {
		t.Fatalf("expected binary_missing, got %v", err)
	}
}

func TestControllerMainnetBlocked(t *testing.T) {
	env := setupDevnet(t)
	cfg := settings.Defaults(env.paths)
	cfg.Profile = settings.ProfileMainnet
	cfg.DevnetHome = env.home
	cfg.NodeBinary = env.bin
	if err := settings.Save(env.settingsPath, cfg); err != nil {
		t.Fatal(err)
	}
	c := newTestController(t, env, nil, nil, "")
	if err := c.Start(context.Background()); err == nil {
		t.Fatal("mainnet start must fail")
	}
	if _, err := c.SetSelection(context.Background(), settings.ProfileMainnet, env.home); err == nil {
		t.Fatal("mainnet selection must fail")
	}
}

func TestNotConfiguredSnapshotIsValid(t *testing.T) {
	env := setupDevnet(t)
	if err := os.Remove(env.settingsPath); err != nil {
		t.Fatal(err)
	}
	c := newTestController(t, env, nil, nil, "manual")
	s := c.Snapshot(context.Background())
	if s.Node.State != status.NodeNotConfigured {
		t.Fatalf("node state = %q, want %q", s.Node.State, status.NodeNotConfigured)
	}
	if s.LastError != nil {
		t.Fatalf("not-configured status must not report an invariant failure: %+v", s.LastError)
	}
	if err := status.Validate(s); err != nil {
		t.Fatal(err)
	}
}

func TestControllerReportsUninitializedHome(t *testing.T) {
	env := setupDevnet(t)
	if err := os.Remove(filepath.Join(env.home, "config", "svc-node.json")); err != nil {
		t.Fatal(err)
	}
	c := newTestController(t, env, nil, nil, "manual")
	s := c.Snapshot(context.Background())
	if s.Node.State != status.NodeNotInitialized {
		t.Fatalf("node state = %q, want %q", s.Node.State, status.NodeNotInitialized)
	}
	if !strings.Contains(s.Node.Reason, "does not create keys or genesis") {
		t.Fatalf("missing safety reason: %s", s.Node.Reason)
	}
	if err := c.Start(context.Background()); err == nil {
		t.Fatal("start must fail for an uninitialized home")
	}
}

func TestSetSelectionRefusesUnknownNodeState(t *testing.T) {
	env := setupDevnet(t)
	cfg, _, err := settings.Load(env.settingsPath, settings.Defaults(env.paths))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Profile = settings.ProfileTestnet
	cfg.TestnetRoot = filepath.Join(env.paths.Base, "testnet")
	cfg.SupervisorBinary = filepath.Join(env.paths.ExeDir, "svc-validator.exe")
	if err := os.WriteFile(cfg.SupervisorBinary, []byte("fake"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(env.settingsPath, cfg); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{runFn: func(context.Context, LaunchSpec) (CommandResult, error) {
		return CommandResult{ExitCode: 1, Stderr: "supervisor status failed"}, nil
	}}
	c := newTestController(t, env, runner, nil, "manual")
	if _, err := c.SetSelection(context.Background(), settings.ProfileDevnet, env.home); err == nil {
		t.Fatal("profile change must be refused when the node state cannot be confirmed")
	}
}

func TestControllerConsent(t *testing.T) {
	env := setupDevnet(t)
	c := newTestController(t, env, nil, nil, "manual")
	if _, err := c.SetConsent(true, consent.TextVersion, consent.Text); err != nil {
		t.Fatal(err)
	}
	s := c.Snapshot(context.Background())
	if !s.AutoStart.ConsentRecorded {
		t.Fatal("consent was not recorded")
	}
	if s.AutoStart.Enabled {
		t.Fatal("auto-start must not be enabled until the service startup type is Automatic")
	}
	if !strings.Contains(s.AutoStart.Reason, "administrator") {
		t.Fatalf("missing administrator explanation: %s", s.AutoStart.Reason)
	}
	if _, err := c.SetConsent(false, "", ""); err != nil {
		t.Fatal(err)
	}
	s = c.Snapshot(context.Background())
	if s.AutoStart.ConsentRecorded {
		t.Fatal("consent was not revoked")
	}
}

func TestControllerSnapshotHasNoSecrets(t *testing.T) {
	env := setupDevnet(t)
	c := newTestController(t, env, nil, nil, "")
	s := c.Snapshot(context.Background())
	b, err := status.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if status.ContainsSecretMarker(b) {
		t.Fatalf("snapshot contains secret marker: %s", b)
	}
}

func TestControllerTestnetDelegates(t *testing.T) {
	base := filepath.Join(t.TempDir(), "Validator")
	paths := settings.Paths{Base: base, ExeDir: filepath.Join(base, "bin")}
	if err := os.MkdirAll(paths.ExeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	supervisor := filepath.Join(paths.ExeDir, "svc-validator.exe")
	if err := os.WriteFile(supervisor, []byte("fake"), 0o700); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "testnet")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := settings.Defaults(paths)
	cfg.Profile = settings.ProfileTestnet
	cfg.SupervisorBinary = supervisor
	cfg.TestnetRoot = root
	cfg.RPCEndpoint = "http://127.0.0.1:26657"
	settingsPath := filepath.Join(base, "service.json")
	if err := settings.Save(settingsPath, cfg); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{}
	runner.runFn = func(ctx context.Context, spec LaunchSpec) (CommandResult, error) {
		joined := strings.Join(spec.Args, " ")
		switch {
		case strings.Contains(joined, "status"):
			return CommandResult{ExitCode: 0, Stdout: `{"network":"testnet","state":"running","pid":77,"chain_id":"svc-testnet","started":"2026-01-02T03:04:05Z","log":"C:\\logs\\node.log"}`}, nil
		case strings.Contains(joined, "start"):
			return CommandResult{ExitCode: 0, Stdout: "started"}, nil
		case strings.Contains(joined, "stop"):
			return CommandResult{ExitCode: 0, Stdout: "stopped"}, nil
		default:
			return CommandResult{ExitCode: 0, Stdout: "ok"}, nil
		}
	}
	c := NewController(Options{
		Version:      "test",
		Paths:        paths,
		SettingsPath: settingsPath,
		ConsentPath:  filepath.Join(base, "consent.json"),
		LogsDir:      filepath.Join(base, "logs"),
		Runner:       runner,
		RPC:          &fakeRPC{data: ChainData{ChainID: "svc-testnet", Height: ptrInt64(7)}},
		Clock:        fixedClock,
		DiskFree:     func(string) (uint64, uint64, error) { return 1, 2, nil },
		StartType:    func() string { return "manual" },
	})
	s := c.Snapshot(context.Background())
	if s.Node.State != status.NodeRunning || s.Node.PID != 77 || s.Node.Managed {
		t.Fatalf("unexpected testnet node: %+v", s.Node)
	}
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	specs := runner.startedSpecs()
	found := false
	for _, spec := range specs {
		if strings.Contains(strings.Join(spec.Args, " "), "--profile testnet") {
			found = true
		}
	}
	if !found {
		t.Fatalf("testnet supervisor was not called with the profile: %+v", specs)
	}
}
