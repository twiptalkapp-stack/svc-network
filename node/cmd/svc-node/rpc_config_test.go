package main

import "testing"

func checkByName(checks []doctorCheck, name string) (doctorCheck, bool) {
	for _, c := range checks {
		if c.Name == name {
			return c, true
		}
	}
	return doctorCheck{}, false
}

func TestTomlLookupScopesBySectionAndKey(t *testing.T) {
	doc := `# leading comment
[rpc]
laddr = "tcp://127.0.0.1:26657"   # trailing comment
cors_allowed_origins = [
  "https://one.example",
  "*",
]
unsafe=false

[p2p]
laddr = "tcp://0.0.0.0:26656"
addr_book_strict = true
`
	cases := []struct {
		section, key, want string
		ok                 bool
	}{
		{"rpc", "laddr", `"tcp://127.0.0.1:26657"`, true},
		{"p2p", "laddr", `"tcp://0.0.0.0:26656"`, true},
		{"rpc", "unsafe", "false", true},
		{"p2p", "addr_book_strict", "true", true},
		{"rpc", "addr_book_strict", "", false},
		{"proxy_app", "laddr", "", false},
	}
	for _, c := range cases {
		got, ok := tomlLookup(doc, c.section, c.key)
		if ok != c.ok {
			t.Fatalf("%s.%s: found=%v want %v", c.section, c.key, ok, c.ok)
		}
		if ok && got != c.want {
			t.Fatalf("%s.%s: got %q want %q", c.section, c.key, got, c.want)
		}
	}

	cors, ok := tomlLookup(doc, "rpc", "cors_allowed_origins")
	if !ok || !corsAllowsAnyOrigin(cors) {
		t.Fatalf("multiline cors list was not read as allowing any origin: %q", cors)
	}
}

func TestStripTomlCommentKeepsHashInsideString(t *testing.T) {
	if got := stripTomlComment(`laddr = "tcp://127.0.0.1:26657" # note`); got != `laddr = "tcp://127.0.0.1:26657" ` {
		t.Fatalf("trailing comment not stripped: %q", got)
	}
	if got := stripTomlComment(`memo = "a#b"`); got != `memo = "a#b"` {
		t.Fatalf("hash inside a string was cut: %q", got)
	}
}

func TestCorsAllowsAnyOrigin(t *testing.T) {
	cases := map[string]bool{
		"[]":                         false,
		`[""]`:                       true,
		`["*"]`:                      true,
		`["*", "https://a.example"]`: true,
		`["https://a.example"]`:      false,
		`[ "https://a.example", ]`:   false,
	}
	for value, want := range cases {
		if got := corsAllowsAnyOrigin(value); got != want {
			t.Fatalf("%s: got %v want %v", value, got, want)
		}
	}
}

func TestRpcLaddrIsLoopback(t *testing.T) {
	cases := map[string]bool{
		`"tcp://127.0.0.1:26657"`:    true,
		`"tcp://127.1.2.3:26657"`:    true,
		`"tcp://localhost:26657"`:    true,
		`"tcp://[::1]:26657"`:        true,
		`"unix:///run/svc/rpc.sock"`: true,
		`"tcp://0.0.0.0:26657"`:      false,
		`"tcp://[::]:26657"`:         false,
		`"tcp://10.0.0.5:26657"`:     false,
		`""`:                         false,
		`garbage`:                    false,
	}
	for laddr, want := range cases {
		if got := rpcLaddrIsLoopback(laddr); got != want {
			t.Fatalf("%s: got %v want %v", laddr, got, want)
		}
	}
}

func TestRpcConfigChecksAcceptGeneratedDefaults(t *testing.T) {
	cfg := `[rpc]
laddr = "tcp://127.0.0.1:26657"
cors_allowed_origins = []
unsafe = false

[p2p]
laddr = "tcp://0.0.0.0:26656"
addr_book_strict = true
allow_duplicate_ip = false
`
	checks := rpcConfigChecks(cfg)
	for _, name := range []string{"rpc_unsafe", "rpc_cors", "rpc_bind"} {
		c, ok := checkByName(checks, name)
		if !ok {
			t.Fatalf("missing check %s", name)
		}
		if c.Status != "ok" {
			t.Fatalf("%s: status %s (%s)", name, c.Status, c.Detail)
		}
	}
	if _, ok := checkByName(checks, "devnet_p2p"); ok {
		t.Fatal("strict p2p config must not raise the devnet warning")
	}
}

// A setting must not escape the check because of spacing, quoting or a list
// with more than one element. Each of these variants passed the previous
// whole-file substring search.
func TestRpcConfigChecksRejectFormattingVariants(t *testing.T) {
	cases := []struct {
		name string
		cfg  string
		want string
	}{
		{"unsafe without spaces", "[rpc]\nunsafe=true\n", "rpc_unsafe"},
		{"unsafe with comment", "[rpc]\nunsafe = true # temporary\n", "rpc_unsafe"},
		{"unsafe quoted", "[rpc]\nunsafe = \"true\"\n", "rpc_unsafe"},
		{"cors star with origin", "[rpc]\ncors_allowed_origins = [\"*\", \"https://a.example\"]\n", "rpc_cors"},
		{"cors empty string", "[rpc]\ncors_allowed_origins = [\"\"]\n", "rpc_cors"},
		{"cors multiline star", "[rpc]\ncors_allowed_origins = [\n  \"https://a.example\",\n  \"*\",\n]\n", "rpc_cors"},
		{"cors spaces around star", "[rpc]\ncors_allowed_origins = [ \"*\" ]\n", "rpc_cors"},
		{"rpc on all interfaces", "[rpc]\nladdr = \"tcp://0.0.0.0:26657\"\n", "rpc_bind"},
		{"rpc on wildcard v6", "[rpc]\nladdr = \"tcp://[::]:26657\"\n", "rpc_bind"},
	}
	for _, c := range cases {
		checks := rpcConfigChecks(c.cfg)
		got, ok := checkByName(checks, c.want)
		if !ok {
			t.Fatalf("%s: missing %s", c.name, c.want)
		}
		if c.want == "rpc_bind" && got.Status != "warn" {
			t.Fatalf("%s: status %s want warn", c.name, got.Status)
		}
		if c.want != "rpc_bind" && got.Status != "error" {
			t.Fatalf("%s: status %s want error", c.name, got.Status)
		}
	}
}

func TestRpcConfigChecksIgnoreOtherSections(t *testing.T) {
	cfg := `[instrumentation]
unsafe = true

[consensus]
unsafe = true
`
	checks := rpcConfigChecks(cfg)
	c, _ := checkByName(checks, "rpc_unsafe")
	if c.Status != "ok" {
		t.Fatalf("a key outside [rpc] must not be read as the RPC setting: %s", c.Detail)
	}
}

func TestRpcConfigChecksFlagDevnetPeerSettings(t *testing.T) {
	cfg := `[p2p]
addr_book_strict = false
allow_duplicate_ip = true
`
	checks := rpcConfigChecks(cfg)
	c, ok := checkByName(checks, "devnet_p2p")
	if !ok || c.Status != "warn" {
		t.Fatalf("devnet p2p settings not flagged: %+v", checks)
	}

	// Strict settings, and a missing addr_book_strict (which CometBFT defaults
	// to true), must stay quiet.
	for _, quiet := range []string{
		"[p2p]\naddr_book_strict = true\nallow_duplicate_ip = true\n",
		"[p2p]\nallow_duplicate_ip = true\n",
	} {
		if _, ok := checkByName(rpcConfigChecks(quiet), "devnet_p2p"); ok {
			t.Fatalf("unexpected devnet warning for %q", quiet)
		}
	}
}
