package dashboard

import (
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

func TestNilStatusShowsUnreachable(t *testing.T) {
	v := Build(Model{})
	if !strings.Contains(v.ServiceLine, "not reachable") {
		t.Fatalf("unexpected service line: %s", v.ServiceLine)
	}
	if v.CanStart || v.CanStop {
		t.Fatal("controls must be disabled when the service is unreachable")
	}
}

func TestRunningNodeStopsOnly(t *testing.T) {
	h := int64(42)
	catching := false
	peers := 2
	addr := "ABC"
	s := &status.Snapshot{
		Profile:   "devnet",
		Node:      status.Node{State: status.NodeRunning, PID: 99, Managed: true},
		Chain:     status.Chain{RPCReachable: true, Height: &h, CatchingUp: &catching, PeerCount: &peers},
		Validator: status.Validator{Address: &addr, SigningState: status.SigningUnknown},
		Mainnet:   status.Mainnet{Available: false},
		AutoStart: status.AutoStart{},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "devnet"}})
	if v.CanStart || !v.CanStop {
		t.Fatalf("unexpected controls: start=%v stop=%v", v.CanStart, v.CanStop)
	}
	if !strings.Contains(v.HeightLine, "42") {
		t.Fatalf("height not rendered: %s", v.HeightLine)
	}
}

func TestRPCUnreachableNeverFabricatesValues(t *testing.T) {
	s := &status.Snapshot{
		Profile:   "devnet",
		Node:      status.Node{State: status.NodeRunning, PID: 1, Managed: true},
		Chain:     status.Chain{RPCReachable: false, RPCError: "connection refused"},
		Validator: status.Validator{SigningState: status.SigningUnknown},
		Mainnet:   status.Mainnet{Available: false},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "devnet"}})
	if !strings.Contains(v.HeightLine, "unknown") || strings.Contains(v.HeightLine, "0") {
		t.Fatalf("height was fabricated: %s", v.HeightLine)
	}
	if !strings.Contains(v.PeersLine, "unknown") {
		t.Fatalf("peers were fabricated: %s", v.PeersLine)
	}
}

func TestSigningStateIsNeverInferred(t *testing.T) {
	s := &status.Snapshot{
		Profile:   "devnet",
		Node:      status.Node{State: status.NodeRunning, PID: 1, Managed: true},
		Chain:     status.Chain{RPCReachable: true},
		Validator: status.Validator{SigningState: status.SigningUnknown, SigningReason: "not exposed by RPC"},
		Mainnet:   status.Mainnet{Available: false},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "devnet"}})
	if !strings.Contains(v.SigningLine, "unknown") {
		t.Fatalf("signing state was fabricated: %s", v.SigningLine)
	}
}

func TestNotInitializedOffersProvisioningWhenInstallerEnabledIt(t *testing.T) {
	s := &status.Snapshot{
		Profile:   "devnet",
		Node:      status.Node{State: status.NodeNotInitialized},
		Chain:     status.Chain{},
		Validator: status.Validator{SigningState: status.SigningUnknown},
		Mainnet:   status.Mainnet{Available: false},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "devnet", ProvisionAllowed: true}})
	if !v.CanProvision {
		t.Fatal("provisioning should be offered when the installer enabled it")
	}
	if !strings.Contains(v.StartReason, "Initialize local devnet") {
		t.Fatalf("missing provisioning hint: %s", v.StartReason)
	}
	if v.CanStart {
		t.Fatal("start must stay disabled until initialization completes")
	}

	disabled := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "devnet"}})
	if disabled.CanProvision {
		t.Fatal("provisioning must stay disabled when the installer did not enable it")
	}
	if !strings.Contains(disabled.StartReason, "advanced CLI") {
		t.Fatalf("missing CLI hint: %s", disabled.StartReason)
	}
}

func TestNotInitializedExplainsNoKeyGeneration(t *testing.T) {
	s := &status.Snapshot{
		Profile:   "devnet",
		Node:      status.Node{State: status.NodeNotInitialized, Reason: "not initialized"},
		Chain:     status.Chain{},
		Validator: status.Validator{SigningState: status.SigningUnknown},
		Mainnet:   status.Mainnet{Available: false},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "devnet"}})
	if v.CanStart {
		t.Fatal("start must be disabled for an uninitialized data folder")
	}
	if !strings.Contains(v.StartReason, "does not create keys or genesis") {
		t.Fatalf("missing safety explanation: %s", v.StartReason)
	}
}

func TestMainnetUnavailable(t *testing.T) {
	s := &status.Snapshot{
		Profile:   "mainnet",
		Node:      status.Node{State: status.NodeStopped},
		Chain:     status.Chain{},
		Validator: status.Validator{SigningState: status.SigningUnknown},
		Mainnet:   status.Mainnet{Available: false, Reason: "fail-closed"},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "mainnet"}})
	if v.CanStart {
		t.Fatal("mainnet must not be startable")
	}
	if !strings.Contains(v.MainnetLine, "unavailable") {
		t.Fatalf("mainnet line: %s", v.MainnetLine)
	}
}

func TestUnknownNodeCannotStart(t *testing.T) {
	s := &status.Snapshot{
		Profile:   "testnet",
		Node:      status.Node{State: status.NodeUnknown, Reason: "supervisor status failed"},
		Chain:     status.Chain{},
		Validator: status.Validator{SigningState: status.SigningUnknown},
		Mainnet:   status.Mainnet{Available: false},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "testnet"}})
	if v.CanStart || v.CanConfigure {
		t.Fatal("start and profile changes must be disabled when node state is unknown")
	}
}

func TestStoppedConfiguredCanStart(t *testing.T) {
	s := &status.Snapshot{
		Profile:   "devnet",
		Node:      status.Node{State: status.NodeStopped},
		Chain:     status.Chain{},
		Validator: status.Validator{SigningState: status.SigningUnknown},
		Mainnet:   status.Mainnet{Available: false},
	}
	v := Build(Model{Status: s, Settings: Settings{Configured: true, Profile: "devnet"}})
	if !v.CanStart || v.CanStop {
		t.Fatalf("unexpected controls: start=%v stop=%v", v.CanStart, v.CanStop)
	}
}

func TestLoadedLogsSurviveServiceDisappearance(t *testing.T) {
	v := Build(Model{
		Logs:        []string{"first line", "second line"},
		Diagnostics: "doctor output",
	})
	if !strings.Contains(v.LogText, "first line") || !strings.Contains(v.LogText, "second line") {
		t.Fatalf("logs were dropped when status was unavailable: %q", v.LogText)
	}
	if v.DiagnosticsText != "doctor output" {
		t.Fatalf("diagnostics were dropped when status was unavailable: %q", v.DiagnosticsText)
	}
	if v.CanStart || v.CanStop || v.CanConfigure {
		t.Fatal("controls must stay disabled while the service is unreachable")
	}
}
