package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
)

// ProvisionSummary is the public result of initializing a disposable devnet.
// It contains addresses and hashes only, never key material.
type ProvisionSummary struct {
	ChainID          string   `json:"chain_id"`
	NetworkID        string   `json:"network_id"`
	Moniker          string   `json:"moniker"`
	NodeID           string   `json:"node_id"`
	ValidatorAddress string   `json:"validator_address"`
	GenesisSHA256    string   `json:"genesis_sha256"`
	MaxSupply        string   `json:"max_supply,omitempty"`
	Allocations      []string `json:"allocations"`
	KeysCreated      int      `json:"keys_created"`
}

// Provisioner initializes one devnet node home with locally generated keys.
// It never reads or returns private key material. Keys stay in the node home,
// which the installer restricts to Administrators and the service account.
type Provisioner struct {
	Runner Runner
	Clock  func() time.Time
}

type keyFileOutput struct {
	Address string `json:"address"`
	Path    string `json:"path"`
	Type    string `json:"type"`
}

type identityOutput struct {
	ChainID          string `json:"chain_id"`
	NetworkID        string `json:"network_id"`
	Moniker          string `json:"moniker"`
	NodeID           string `json:"node_id"`
	ValidatorAddress string `json:"validator_address"`
	ValidatorPubKey  string `json:"validator_pubkey"`
}

type genesisOutput struct {
	ChainID     string `json:"chain_id"`
	NetworkID   string `json:"network_id"`
	SHA256      string `json:"sha256"`
	File        string `json:"file"`
	Allocations []struct {
		ID      string `json:"id"`
		Address string `json:"address"`
		Total   string `json:"total"`
	} `json:"allocations"`
}

type verifyOutput struct {
	Valid     bool   `json:"valid"`
	ChainID   string `json:"chain_id"`
	NetworkID string `json:"network_id"`
	SHA256    string `json:"sha256"`
	MaxSupply string `json:"max_supply"`
}

// Provision validates the request, refuses to touch an existing home and runs
// the node CLI with direct argument passing (never a shell).
func (p Provisioner) Provision(ctx context.Context, nodeBinary, home, chainID, moniker string, rpcPort, p2pPort, abciPort int) (ProvisionSummary, error) {
	if p.Runner == nil {
		p.Runner = ExecRunner{}
	}
	if p.Clock == nil {
		p.Clock = time.Now
	}
	if strings.TrimSpace(nodeBinary) == "" {
		return ProvisionSummary{}, opErr(protocol.CodeBinaryMissing, "node binary path is not configured")
	}
	if err := resolveBinary(nodeBinary, "node binary"); err != nil {
		return ProvisionSummary{}, err
	}
	if !filepath.IsAbs(home) {
		return ProvisionSummary{}, opErr(protocol.CodeInvalidRequest, "devnet home must be an absolute path")
	}
	if !validDevnetChainID(chainID) {
		return ProvisionSummary{}, opErr(protocol.CodeInvalidRequest, "chain id must be svc-local-<name> using lowercase letters, digits, dot, dash or underscore (mainnet and public networks are not available)")
	}
	if moniker == "" {
		moniker = "svc-gui"
	}
	if len(moniker) > 64 || strings.ContainsAny(moniker, "\r\n") {
		return ProvisionSummary{}, opErr(protocol.CodeInvalidRequest, "moniker is invalid")
	}
	if err := ensureEmptyOrAbsent(home); err != nil {
		return ProvisionSummary{}, err
	}
	if rpcPort < 1 || p2pPort < 1 || abciPort < 1 {
		return ProvisionSummary{}, opErr(protocol.CodeInvalidRequest, "devnet ports are not configured")
	}

	createdHome := false
	if _, err := os.Stat(home); errors.Is(err, os.ErrNotExist) {
		createdHome = true
	}
	if err := os.MkdirAll(filepath.Join(home, "allocations"), 0o700); err != nil {
		return ProvisionSummary{}, opErr(protocol.CodeInternal, "cannot create devnet home: %v", err)
	}
	cleanup := func() {
		if createdHome {
			_ = os.RemoveAll(home)
		}
	}

	callCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	addresses := map[string]string{}
	keysCreated := 0
	for _, id := range []string{"treasury", "founder", "founders", "participation"} {
		path := filepath.Join(home, "allocations", id+".json")
		var key keyFileOutput
		if err := p.runJSON(callCtx, nodeBinary, home, []string{"keys", "generate", "--out", path}, &key); err != nil {
			cleanup()
			return ProvisionSummary{}, opErr(protocol.CodeInternal, "cannot generate the %s devnet allocation key: %v", id, err)
		}
		if key.Address == "" {
			cleanup()
			return ProvisionSummary{}, opErr(protocol.CodeInternal, "the %s devnet allocation key returned no address", id)
		}
		addresses[id] = key.Address
		keysCreated++
	}

	initArgs := []string{
		"init", "--home", home, "--moniker", moniker,
		"--chain-id", chainID, "--network-id", chainID,
		"--rpc-host", "127.0.0.1", "--p2p-host", "127.0.0.1",
		"--rpc-port", fmt.Sprint(rpcPort), "--p2p-port", fmt.Sprint(p2pPort), "--abci-port", fmt.Sprint(abciPort),
	}
	var initOut map[string]any
	if err := p.runJSON(callCtx, nodeBinary, home, initArgs, &initOut); err != nil {
		cleanup()
		return ProvisionSummary{}, opErr(protocol.CodeInternal, "cannot initialize the devnet node: %v", err)
	}

	var identity identityOutput
	if err := p.runJSON(callCtx, nodeBinary, home, []string{"identity", "--home", home}, &identity); err != nil {
		cleanup()
		return ProvisionSummary{}, opErr(protocol.CodeInternal, "cannot read the public validator identity: %v", err)
	}
	if identity.ValidatorPubKey == "" || identity.ValidatorAddress == "" {
		cleanup()
		return ProvisionSummary{}, opErr(protocol.CodeInternal, "the node identity is incomplete")
	}

	genesisPath := filepath.Join(home, "config", "genesis.json")
	buildArgs := []string{
		"genesis", "build",
		"--chain-id", chainID, "--network-id", chainID,
		"--out", genesisPath,
		"--treasury-address", addresses["treasury"],
		"--founder-address", addresses["founder"],
		"--founders-address", addresses["founders"],
		"--participation-address", addresses["participation"],
		"--validator", moniker + ":" + identity.ValidatorPubKey + ":10",
	}
	var genesis genesisOutput
	if err := p.runJSON(callCtx, nodeBinary, home, buildArgs, &genesis); err != nil {
		cleanup()
		return ProvisionSummary{}, opErr(protocol.CodeInternal, "cannot build the devnet genesis: %v", err)
	}

	var verify verifyOutput
	if err := p.runJSON(callCtx, nodeBinary, home, []string{"genesis", "verify", "--file", genesisPath}, &verify); err != nil {
		cleanup()
		return ProvisionSummary{}, opErr(protocol.CodeInternal, "the generated genesis did not verify: %v", err)
	}
	if !verify.Valid {
		cleanup()
		return ProvisionSummary{}, opErr(protocol.CodeInternal, "the generated genesis reported invalid")
	}

	ids := make([]string, 0, len(genesis.Allocations))
	for _, a := range genesis.Allocations {
		ids = append(ids, a.ID)
	}
	summary := ProvisionSummary{
		ChainID:          chainID,
		NetworkID:        identity.NetworkID,
		Moniker:          moniker,
		NodeID:           identity.NodeID,
		ValidatorAddress: identity.ValidatorAddress,
		GenesisSHA256:    verify.SHA256,
		MaxSupply:        verify.MaxSupply,
		Allocations:      ids,
		KeysCreated:      keysCreated,
	}
	if summary.GenesisSHA256 == "" {
		summary.GenesisSHA256 = genesis.SHA256
	}
	if err := os.Chmod(genesisPath, 0o600); err != nil {
		// Windows does not use POSIX modes; the ACL was set by the installer.
		_ = err
	}
	return summary, nil
}

func (p Provisioner) runJSON(ctx context.Context, path, dir string, args []string, out any) error {
	res, err := p.Runner.Run(ctx, LaunchSpec{Path: path, Args: args, Dir: dir})
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(res.Stdout)
		}
		detail = truncateText(redactOutput(detail), 800)
		if detail == "" {
			detail = fmt.Sprintf("exit code %d", res.ExitCode)
		}
		return fmt.Errorf("%s", detail)
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(res.Stdout)), out); err != nil {
		return fmt.Errorf("command output was not valid JSON: %w", err)
	}
	return nil
}

func validDevnetChainID(id string) bool {
	const prefix = "svc-local-"
	if !strings.HasPrefix(id, prefix) || len(id) > 64 {
		return false
	}
	name := id[len(prefix):]
	if name == "" || strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			continue
		}
		return false
	}
	return true
}

// ensureEmptyOrAbsent refuses to write into an existing home. That protects a
// node that already has keys, genesis or state from accidental overwrite.
func ensureEmptyOrAbsent(home string) error {
	entries, err := os.ReadDir(home)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return opErr(protocol.CodeInternal, "cannot inspect the devnet home: %v", err)
	}
	if len(entries) != 0 {
		return opErr(protocol.CodeAlreadyInitialized, "the devnet home is not empty; refusing to overwrite existing keys or state")
	}
	return nil
}
