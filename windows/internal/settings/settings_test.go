package settings

import (
	"path/filepath"
	"testing"
)

func testPaths(t *testing.T) Paths {
	t.Helper()
	base := filepath.Join(t.TempDir(), "Validator")
	return Paths{Base: base, ExeDir: filepath.Join(base, "bin")}
}

func TestDefaultsValidate(t *testing.T) {
	p := testPaths(t)
	s := Defaults(p)
	if err := s.Validate(p); err != nil {
		t.Fatal(err)
	}
}

func TestMainnetRejected(t *testing.T) {
	p := testPaths(t)
	s := Defaults(p)
	s.Profile = ProfileMainnet
	if err := s.Validate(p); err == nil {
		t.Fatal("expected mainnet to be rejected")
	}
}

func TestDevnetHomeMustStayUnderNodes(t *testing.T) {
	p := testPaths(t)
	s := Defaults(p)
	s.DevnetHome = filepath.Join(p.Base, "elsewhere")
	if err := s.Validate(p); err == nil {
		t.Fatal("expected devnet home outside nodes to be rejected")
	}
}

func TestProfileRequiresItsBinary(t *testing.T) {
	p := testPaths(t)
	s := Defaults(p)
	s.Profile = ProfileDevnet
	s.NodeBinary = ""
	if err := s.Validate(p); err == nil {
		t.Fatal("devnet without a node binary must be rejected")
	}

	s = Defaults(p)
	s.Profile = ProfileTestnet
	s.SupervisorBinary = ""
	if err := s.Validate(p); err == nil {
		t.Fatal("testnet without a supervisor binary must be rejected")
	}

	s = Defaults(p)
	s.Profile = ProfileTestnet
	s.TestnetRoot = ""
	if err := s.Validate(p); err == nil {
		t.Fatal("testnet without a root must be rejected")
	}
}

func TestSetUserSelectionCannotChangeBinaries(t *testing.T) {
	p := testPaths(t)
	s := Defaults(p)
	originalNode := s.NodeBinary
	originalSupervisor := s.SupervisorBinary
	home := filepath.Join(p.Base, "nodes", "other")
	if err := s.SetUserSelection(ProfileTestnet, home, p); err != nil {
		t.Fatal(err)
	}
	if s.Profile != ProfileTestnet || s.DevnetHome != home {
		t.Fatalf("selection not applied: %+v", s)
	}
	if s.NodeBinary != originalNode || s.SupervisorBinary != originalSupervisor {
		t.Fatal("user selection changed a binary path")
	}
}

func TestSetUserSelectionRejectsMainnet(t *testing.T) {
	p := testPaths(t)
	s := Defaults(p)
	if err := s.SetUserSelection(ProfileMainnet, "", p); err == nil {
		t.Fatal("expected mainnet selection to fail")
	}
}

func TestIsLoopbackEndpoint(t *testing.T) {
	cases := map[string]bool{
		"http://127.0.0.1:26657":   true,
		"tcp://127.0.0.1:26657":    true,
		"http://localhost:26657":   true,
		"http://[::1]:26657":       true,
		"http://example.com:26657": false,
		"http://10.0.0.1:26657":    false,
		"https://127.0.0.1/path":   false,
	}
	for input, want := range cases {
		if got := IsLoopbackEndpoint(input); got != want {
			t.Errorf("IsLoopbackEndpoint(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	p := testPaths(t)
	path := filepath.Join(p.Base, "service.json")
	s := Defaults(p)
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	loaded, exists, err := Load(path, Defaults(p))
	if err != nil || !exists {
		t.Fatalf("load failed: exists=%v err=%v", exists, err)
	}
	if loaded.Profile != s.Profile || loaded.DevnetHome != s.DevnetHome {
		t.Fatalf("round trip mismatch: %+v != %+v", loaded, s)
	}
}
