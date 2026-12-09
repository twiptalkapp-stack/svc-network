package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

type keyCustodyCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok, warn, error
	Detail string `json:"detail"`
}

const validatorKeyPassEnv = "SVC_VALIDATOR_KEY_PASSPHRASE"

// cmdValidatorKey reports custody state and provides explicit encrypt/decrypt
// steps for an operator-assisted encrypted-at-rest key. It never prints or
// accepts a passphrase or private key on the command line.
func cmdValidatorKey(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: svc-node validator-key status|encrypt|decrypt")
	}
	switch args[0] {
	case "status":
		return cmdValidatorKeyStatus(args[1:])
	case "encrypt":
		return cmdValidatorKeyEncrypt(args[1:])
	case "decrypt":
		return cmdValidatorKeyDecrypt(args[1:])
	default:
		return fmt.Errorf("usage: svc-node validator-key status|encrypt|decrypt")
	}
}

func validatorKeyPassphrase() ([]byte, error) {
	pass := []byte(os.Getenv(validatorKeyPassEnv))
	if len(pass) < 12 {
		return nil, fmt.Errorf("%s must be set to at least 12 bytes", validatorKeyPassEnv)
	}
	return pass, nil
}

func cmdValidatorKeyEncrypt(args []string) error {
	fs := newFlagSet("validator-key encrypt")
	homeDir := fs.String("home", "", "node home directory (required)")
	out := fs.String("out", "", "vault path (default: HOME/config/priv_validator_key.json.enc)")
	remove := fs.Bool("remove-plaintext", false, "remove the plaintext key after the vault verifies")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	paths := home.New(*homeDir)
	vaultPath := *out
	if vaultPath == "" {
		vaultPath = paths.ValidatorKeyVaultFile()
	}
	pass, err := validatorKeyPassphrase()
	if err != nil {
		return err
	}
	defer zeroBytes(pass)
	if err := keys.EncryptFile(paths.ValidatorKeyFile(), vaultPath, pass); err != nil {
		return err
	}
	removed := false
	if *remove {
		if err := os.Remove(paths.ValidatorKeyFile()); err != nil {
			return fmt.Errorf("vault written but plaintext removal failed: %w", err)
		}
		removed = true
	}
	return printJSON(map[string]any{
		"ok": true, "vault": vaultPath, "plaintext_removed": removed,
		"key_at_rest": keyAtRest(paths),
	})
}

func cmdValidatorKeyDecrypt(args []string) error {
	fs := newFlagSet("validator-key decrypt")
	in := fs.String("in", "", "vault path (required)")
	out := fs.String("out", "", "decrypted key path (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" || *out == "" {
		return fmt.Errorf("--in and --out are required")
	}
	pass, err := validatorKeyPassphrase()
	if err != nil {
		return err
	}
	defer zeroBytes(pass)
	if err := keys.DecryptFile(*in, *out, pass); err != nil {
		return err
	}
	return printJSON(map[string]any{"ok": true, "out": *out, "mode": "0600"})
}

func cmdValidatorKeyStatus(args []string) error {
	fs := newFlagSet("validator-key status")
	homeDir := fs.String("home", "", "node home directory (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	meta, err := home.LoadMeta(*homeDir)
	if err != nil {
		return err
	}
	paths := home.New(*homeDir)
	keyDoc, keyEncrypted, err := loadValidatorKeyPublic(paths)
	if err != nil {
		return err
	}
	pub := keyDoc.PubKey.Value
	addr, err := ledger.ConsensusAddressFromB64(pub)
	if err != nil {
		return err
	}
	nodeID, err := home.NodeID(*homeDir)
	if err != nil {
		return err
	}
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
			if f.name == "validator_key" {
				if _, vaultErr := os.Stat(paths.ValidatorKeyVaultFile()); vaultErr == nil {
					add(f.name, "ok", "encrypted at rest; decrypt before start")
					continue
				}
			}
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

	if keyEncrypted {
		add("validator_key_json", "warn", "plaintext absent; decrypted in memory for public fields")
	}
	if !strings.Contains(strings.ToLower(keyDoc.PubKey.Type), "ed25519") {
		add("validator_key_type", "error", fmt.Sprintf("unexpected key type %q", keyDoc.PubKey.Type))
	} else {
		add("validator_key_type", "ok", keyDoc.PubKey.Type)
	}
	if keyDoc.PubKey.Value != pub {
		add("validator_key_pubkey", "error", "public key does not match node identity")
	} else {
		add("validator_key_pubkey", "ok", "matches node identity")
	}
	if !strings.EqualFold(keyDoc.Address, addr) {
		add("validator_key_address", "error", "key address does not match the public key")
	} else {
		add("validator_key_address", "ok", addr)
	}
	if info, err := os.Lstat(paths.ValidatorKeyVaultFile()); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			add("validator_key_vault", "error", "vault path is not a regular file")
		} else if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			add("validator_key_vault", "error", fmt.Sprintf("mode %04o is readable by group/others", info.Mode().Perm()))
		} else {
			add("validator_key_vault", "ok", fmt.Sprintf("mode %04o", info.Mode().Perm()))
		}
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
		"key_at_rest": keyAtRest(paths), "hsm": false,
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

// keyAtRest reports custody state from file presence only. It never reads key
// material.
func keyAtRest(paths home.Paths) string {
	_, plainErr := os.Stat(paths.ValidatorKeyFile())
	_, vaultErr := os.Stat(paths.ValidatorKeyVaultFile())
	switch {
	case plainErr == nil && vaultErr == nil:
		return "plaintext-and-vault"
	case plainErr == nil:
		return "plaintext-json"
	case vaultErr == nil:
		return "encrypted-vault"
	default:
		return "missing"
	}
}

func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

type validatorKeyPublicDoc struct {
	Address string `json:"address"`
	PubKey  struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	} `json:"pub_key"`
}

// loadValidatorKeyPublic reads only the public fields. When the key is
// encrypted at rest, it decrypts in memory and zeroes both the passphrase and
// plaintext before returning.
func loadValidatorKeyPublic(paths home.Paths) (validatorKeyPublicDoc, bool, error) {
	var doc validatorKeyPublicDoc
	parse := func(b []byte) error {
		if err := json.Unmarshal(b, &doc); err != nil {
			return fmt.Errorf("parse validator key public fields: %w", err)
		}
		if doc.PubKey.Value == "" || doc.Address == "" {
			return fmt.Errorf("validator key public fields are missing")
		}
		return nil
	}
	if b, err := os.ReadFile(paths.ValidatorKeyFile()); err == nil {
		defer zeroBytes(b)
		return doc, false, parse(b)
	}
	if _, err := os.Stat(paths.ValidatorKeyVaultFile()); err != nil {
		return doc, false, fmt.Errorf("validator key is unavailable")
	}
	pass, err := validatorKeyPassphrase()
	if err != nil {
		return doc, true, fmt.Errorf("validator key is encrypted at rest; set %s to inspect public fields", validatorKeyPassEnv)
	}
	b, err := keys.OpenVault(paths.ValidatorKeyVaultFile(), pass)
	zeroBytes(pass)
	if err != nil {
		return doc, true, err
	}
	defer zeroBytes(b)
	return doc, true, parse(b)
}
