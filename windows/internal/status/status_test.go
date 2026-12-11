package status

import (
	"strings"
	"testing"
)

func validSnapshot() Snapshot {
	h := int64(42)
	catching := false
	peers := 3
	addr := "ABC123"
	return Snapshot{
		Schema:      SchemaV1,
		GeneratedAt: "2026-01-01T00:00:00Z",
		Service:     Service{Name: "SvcValidator", Version: "0.1.0", State: ServiceRunning, PID: 10},
		Profile:     "devnet",
		Network:     Network{Profile: "devnet", ChainID: "svc-local-test"},
		Node:        Node{State: NodeRunning, PID: 20, Managed: true},
		Chain:       Chain{RPCReachable: true, Height: &h, CatchingUp: &catching, PeerCount: &peers},
		Validator:   Validator{Address: &addr, SigningState: SigningUnknown},
		Vault:       Vault{State: VaultNotManaged},
		Mainnet:     Mainnet{Available: false, Reason: "fail-closed"},
		AutoStart:   AutoStart{ServiceStartType: "manual"},
	}
}

func TestValidateAcceptsTruthfulSnapshot(t *testing.T) {
	if err := Validate(validSnapshot()); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsRunningWithoutPID(t *testing.T) {
	s := validSnapshot()
	s.Node.PID = 0
	if err := Validate(s); err == nil {
		t.Fatal("expected running node without pid to fail")
	}
}

func TestValidateRejectsChainDataWhenRPCUnreachable(t *testing.T) {
	s := validSnapshot()
	h := int64(1)
	s.Chain.RPCReachable = false
	s.Chain.Height = &h
	if err := Validate(s); err == nil {
		t.Fatal("expected chain data without RPC to fail")
	}
}

func TestValidateRejectsMainnetAvailable(t *testing.T) {
	s := validSnapshot()
	s.Mainnet.Available = true
	if err := Validate(s); err == nil {
		t.Fatal("expected mainnet available to fail")
	}
}

func TestValidateRejectsMainnetProfile(t *testing.T) {
	s := validSnapshot()
	s.Profile = "mainnet"
	if err := Validate(s); err == nil {
		t.Fatal("expected mainnet profile to fail")
	}
}

func TestValidateRejectsAutoStartWithoutConsent(t *testing.T) {
	s := validSnapshot()
	s.AutoStart.Enabled = true
	if err := Validate(s); err == nil {
		t.Fatal("expected auto-start without consent to fail")
	}
}

func TestValidateRejectsClaimedUnlockedVault(t *testing.T) {
	s := validSnapshot()
	s.Vault.State = "unlocked"
	if err := Validate(s); err == nil {
		t.Fatal("expected unlocked vault claim to fail")
	}
}

func TestMarshalContainsNoSecretMarkers(t *testing.T) {
	b, err := Marshal(validSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if ContainsSecretMarker(b) {
		t.Fatalf("snapshot contains a secret marker: %s", b)
	}
	if strings.Contains(string(b), "priv_validator_key") {
		t.Fatal("snapshot contains a private key marker")
	}
}
