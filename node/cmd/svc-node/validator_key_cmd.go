package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

type keyCustodyCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok, warn, error
	Detail string `json:"detail"`
}

// cmdValidatorKey reports public validator identity and key-file custody
// controls. It never reads or prints the private key field.
func cmdValidatorKey(args []string) error {
	if len(args) == 0 || args[0] != "status" {
		return fmt.Errorf("usage: svc-node validator-key status --home HOME")
	}
	fs := newFlagSet("validator-key status")
	homeDir := fs.String("home", "", "node home directory (required)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	meta, err := home.LoadMeta(*homeDir)
	if err != nil {
		return err
	}
	pub, err := home.ValidatorPubKeyB64(*homeDir)
	if err != nil {
		return err
	}
	addr, err := ledger.ConsensusAddressFromB64(pub)
	if err != nil {
		return err
	}
	nodeID, err := home.NodeID(*homeDir)
	if err != nil {
		return err
	}
	paths := home.New(*homeDir)
	checks := make([]keyCustodyCheck, 0, 12)
	add := func(name, status, detail string) {
		checks = append(checks, keyCustodyCheck{Name: name, Status: status, Detail: detail})
	}

	for _, f := range []struct{ name, path string }{
		{"validator_key", paths.ValidatorKeyFile()},
		{"validator_state", paths.ValidatorStateFile()},
		{"node_key", paths.NodeKeyFile()},
	} {
		info, err := os.Lstat(f.path)
		if err != nil {
			add(f.name, "error", err.Error())
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			add(f.name, "error", "key path is a symlink; use a regular file")
			continue
		}
		if !info.Mode().IsRegular() {
			add(f.name, "error", "key path is not a regular file")
			continue
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			add(f.name, "error", fmt.Sprintf("mode %04o is readable by group/others", info.Mode().Perm()))
			continue
		}
		add(f.name, "ok", fmt.Sprintf("mode %04o", info.Mode().Perm()))
	}
	for _, d := range []struct{ name, path string }{
		{"home", *homeDir},
		{"config_dir", paths.ConfigDir()},
		{"data_dir", paths.DataDir()},
	} {
		info, err := os.Stat(d.path)
		if err != nil {
			add(d.name, "error", err.Error())
			continue
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			add(d.name, "warn", fmt.Sprintf("mode %04o is readable by group/others", info.Mode().Perm()))
			continue
		}
		add(d.name, "ok", fmt.Sprintf("mode %04o", info.Mode().Perm()))
	}

	// Inspect only the public fields of priv_validator_key.json. The private
	// key field is never unmarshalled into a printable structure.
	if b, err := os.ReadFile(paths.ValidatorKeyFile()); err == nil {
		var doc struct {
			Address string `json:"address"`
			PubKey  struct {
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"pub_key"`
		}
		if err := json.Unmarshal(b, &doc); err != nil {
			add("validator_key_json", "error", "cannot parse public fields")
		} else {
			if !strings.Contains(strings.ToLower(doc.PubKey.Type), "ed25519") {
				add("validator_key_type", "error", fmt.Sprintf("unexpected key type %q", doc.PubKey.Type))
			} else {
				add("validator_key_type", "ok", doc.PubKey.Type)
			}
			if doc.PubKey.Value != pub {
				add("validator_key_pubkey", "error", "public key does not match node identity")
			} else {
				add("validator_key_pubkey", "ok", "matches node identity")
			}
			if !strings.EqualFold(doc.Address, addr) {
				add("validator_key_address", "error", "key address does not match the public key")
			} else {
				add("validator_key_address", "ok", addr)
			}
		}
	} else {
		add("validator_key_json", "error", err.Error())
	}

	signerMode := "unknown"
	remoteSigner := false
	if b, err := os.ReadFile(paths.ConfigFile()); err == nil {
		signerMode, remoteSigner = signerModeFromConfig(b)
		if remoteSigner {
			add("validator_mode", "warn", "priv_validator_laddr is set; a remote signer is configured and this local key may be a fallback")
		} else {
			add("validator_mode", "warn", "local file signer; no HSM or remote signer is configured")
		}
	} else {
		add("config", "error", err.Error())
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
		"node_id": nodeID, "validator_address": addr, "validator_pubkey": pub,
		"signer_mode": signerMode, "remote_signer_configured": remoteSigner,
		"key_at_rest": "plaintext-json", "hsm": false,
		"errors": errors, "warnings": warnings, "checks": checks,
	}); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("validator key custody found %d error(s)", errors)
	}
	return nil
}

// signerModeFromConfig reports whether CometBFT is configured to dial a remote
// signer through priv_validator_laddr. The local key remains plaintext JSON in
// both modes; a remote signer does not imply HSM backing.
func signerModeFromConfig(cfg []byte) (string, bool) {
	for _, line := range strings.Split(string(cfg), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "#") || !strings.HasPrefix(t, "priv_validator_laddr") {
			continue
		}
		parts := strings.SplitN(t, "=", 2)
		if len(parts) == 2 && strings.Trim(strings.TrimSpace(parts[1]), `"`) != "" {
			return "remote-socket", true
		}
	}
	return "local-file", false
}
