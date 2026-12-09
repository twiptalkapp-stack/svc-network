package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

type doctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok, warn, error
	Detail string `json:"detail"`
}

func cmdDoctor(args []string) error {
	fs := newFlagSet("doctor")
	homeDir := fs.String("home", "", "node home directory (required)")
	rpcURL := fs.String("rpc", "", "RPC endpoint (default: loopback port from node metadata)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	checks := make([]doctorCheck, 0, 16)
	add := func(name, status, detail string) {
		checks = append(checks, doctorCheck{Name: name, Status: status, Detail: detail})
	}
	fail := func(format string, a ...any) error {
		msg := fmt.Sprintf(format, a...)
		add("fatal", "error", msg)
		_ = printJSON(map[string]any{"ok": false, "home": *homeDir, "checks": checks})
		return fmt.Errorf("%s", msg)
	}

	meta, err := home.LoadMeta(*homeDir)
	if err != nil {
		return fail("node home is not initialised: %v", err)
	}
	add("home", "ok", *homeDir)
	add("chain_id", "ok", meta.ChainID)
	add("network_id", "ok", meta.NetworkID)
	if !strings.HasPrefix(meta.ChainID, "svc-local-") {
		add("chain_id_boundary", "error", "chain_id is not a private/disposable svc-local-* chain")
	} else {
		add("chain_id_boundary", "ok", "private/disposable local chain")
	}
	if meta.Profile != "devnet" {
		add("profile", "error", fmt.Sprintf("profile %q is not devnet", meta.Profile))
	} else {
		add("profile", "ok", "devnet")
	}

	paths := home.New(*homeDir)
	doc, err := genesis.Load(paths.GenesisFile())
	if err != nil {
		add("genesis", "error", err.Error())
	} else if err := genesis.Validate(doc); err != nil {
		add("genesis", "error", err.Error())
	} else if sum, err := genesis.FileSHA256(paths.GenesisFile()); err != nil {
		add("genesis", "error", err.Error())
	} else {
		add("genesis", "ok", "sha256="+sum)
		if doc.ChainID != meta.ChainID {
			add("genesis_chain_id", "error", fmt.Sprintf("genesis chain_id %s != home chain_id %s", doc.ChainID, meta.ChainID))
		} else {
			add("genesis_chain_id", "ok", doc.ChainID)
		}
		if gs, err := genesis.AppState(doc); err == nil && gs.NetworkID != meta.NetworkID {
			add("genesis_network_id", "error", fmt.Sprintf("genesis network_id %s != home network_id %s", gs.NetworkID, meta.NetworkID))
		} else if err == nil {
			add("genesis_network_id", "ok", gs.NetworkID)
		}
	}

	// Key material must not be group/other-readable on Unix. Windows relies on
	// directory ACLs.
	for _, f := range []struct{ name, path string }{
		{"node_key", paths.NodeKeyFile()},
		{"validator_state", paths.ValidatorStateFile()},
	} {
		checkKeyMode(add, f.name, f.path, "error")
	}
	switch keyAtRest(paths) {
	case "missing":
		add("validator_key", "error", "plaintext key and encrypted vault are both missing")
	case "encrypted-vault":
		add("validator_key", "warn", "encrypted at rest; run validator-key decrypt before start")
	case "plaintext-and-vault":
		add("validator_key", "warn", "plaintext key and encrypted vault both present")
		checkKeyMode(add, "validator_key", paths.ValidatorKeyFile(), "error")
	default:
		checkKeyMode(add, "validator_key", paths.ValidatorKeyFile(), "error")
	}
	if _, err := os.Stat(paths.ValidatorKeyVaultFile()); err == nil {
		checkKeyMode(add, "validator_key_vault", paths.ValidatorKeyVaultFile(), "error")
	}
	if info, err := os.Stat(*homeDir); err == nil && runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		add("home_permissions", "warn", fmt.Sprintf("home mode %04o is readable by group/others", info.Mode().Perm()))
	} else {
		add("home_permissions", "ok", "home is private")
	}
	if b, err := os.ReadFile(paths.ConfigFile()); err == nil {
		cfg := string(b)
		if strings.Contains(cfg, "unsafe = true") {
			add("rpc_unsafe", "error", "RPC unsafe mode is enabled")
		} else {
			add("rpc_unsafe", "ok", "RPC unsafe mode is off")
		}
		if strings.Contains(cfg, `cors_allowed_origins = [""]`) || strings.Contains(cfg, "cors_allowed_origins = [\"*\"]") {
			add("rpc_cors", "error", "RPC CORS allows any origin")
		} else {
			add("rpc_cors", "ok", "RPC CORS is empty")
		}
		if strings.Contains(cfg, "addr_book_strict = false") && strings.Contains(cfg, "allow_duplicate_ip = true") {
			add("devnet_p2p", "warn", "addr_book_strict=false and allow_duplicate_ip=true are devnet-only; do not use on a public network")
		}
	} else {
		add("config", "error", err.Error())
	}

	// Optional live checks. A stopped node is not a doctor failure, but it is
	// reported clearly so an operator does not mistake it for a healthy chain.
	url := *rpcURL
	if url == "" {
		url = fmt.Sprintf("tcp://127.0.0.1:%d", meta.RPCPort)
	}
	client := newRPC(url)
	if st, err := client.status(); err != nil {
		add("rpc", "warn", fmt.Sprintf("not reachable at %s: %v", url, err))
	} else {
		add("rpc", "ok", url)
		nodeInfo, _ := st["node_info"].(map[string]any)
		syncInfo, _ := st["sync_info"].(map[string]any)
		valInfo, _ := st["validator_info"].(map[string]any)
		if net, ok := nodeInfo["network"].(string); ok {
			if net != meta.ChainID {
				add("rpc_network", "error", fmt.Sprintf("RPC reports network %q, home is %q", net, meta.ChainID))
			} else {
				add("rpc_network", "ok", net)
			}
		}
		if h, ok := syncInfo["latest_block_height"].(string); ok {
			add("height", "ok", h)
		}
		if catching, ok := syncInfo["catching_up"].(bool); ok && catching {
			add("sync", "warn", "node reports catching_up=true")
		} else if ok {
			add("sync", "ok", "catching_up=false")
		}
		if addr, ok := valInfo["address"].(string); ok {
			add("validator_address", "ok", strings.ToUpper(addr))
		}
		if ni, err := client.netInfo(); err == nil {
			if n, ok := ni["n_peers"].(string); ok {
				status := "ok"
				if n == "0" {
					status = "warn"
				}
				add("peers", status, n)
			}
		}
		if pub, err := home.ValidatorPubKeyB64(*homeDir); err == nil {
			if id, err := ledger.ConsensusAddressFromB64(pub); err == nil {
				add("local_validator_address", "ok", id)
			}
		}
	}

	ok := true
	errors := 0
	warnings := 0
	for _, c := range checks {
		switch c.Status {
		case "error":
			ok = false
			errors++
		case "warn":
			warnings++
		}
	}
	if err := printJSON(map[string]any{
		"ok": ok, "home": *homeDir, "chain_id": meta.ChainID,
		"network_id": meta.NetworkID, "rpc": url,
		"errors": errors, "warnings": warnings, "checks": checks,
	}); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("doctor found %d error(s)", errors)
	}
	return nil
}

func checkKeyMode(add func(string, string, string), name, path, badStatus string) {
	info, err := os.Stat(path)
	if err != nil {
		add(name, badStatus, err.Error())
		return
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		add(name, badStatus, fmt.Sprintf("mode %04o is readable by group/others", info.Mode().Perm()))
		return
	}
	add(name, "ok", fmt.Sprintf("mode %04o", info.Mode().Perm()))
}
