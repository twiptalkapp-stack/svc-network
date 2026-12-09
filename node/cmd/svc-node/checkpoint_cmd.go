package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/checkpoint"
	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
)

func cmdCheckpoint(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("checkpoint needs a subcommand: create, verify, inspect or hash")
	}
	switch args[0] {
	case "create":
		return cmdCheckpointCreate(args[1:])
	case "verify":
		return cmdCheckpointVerify(args[1:])
	case "inspect":
		return cmdCheckpointInspect(args[1:])
	case "hash":
		return cmdCheckpointHash(args[1:])
	default:
		return fmt.Errorf("unknown checkpoint subcommand %q", args[0])
	}
}

func localChainID(chainID string) error {
	if strings.Contains(strings.ToLower(chainID), "mainnet") {
		return fmt.Errorf("refusing a mainnet chain_id %q", chainID)
	}
	if !strings.HasPrefix(chainID, "svc-local-") {
		return fmt.Errorf("chain_id %q is not a private/disposable svc-local-* chain", chainID)
	}
	return nil
}

func cmdCheckpointCreate(args []string) error {
	fs := newFlagSet("checkpoint create")
	rpcURL := fs.String("rpc", "", "RPC endpoint (required)")
	chainID := fs.String("chain-id", "", "expected chain ID (required)")
	genesisFile := fs.String("genesis", "", "genesis file for the chain (required)")
	out := fs.String("out", "", "checkpoint output file (required)")
	height := fs.Uint64("height", 0, "block height (default: latest)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rpcURL == "" || *chainID == "" || *genesisFile == "" || *out == "" {
		return fmt.Errorf("--rpc, --chain-id, --genesis and --out are required")
	}
	if err := localChainID(*chainID); err != nil {
		return err
	}
	doc, err := genesis.Load(*genesisFile)
	if err != nil {
		return fmt.Errorf("genesis: %w", err)
	}
	if err := genesis.Validate(doc); err != nil {
		return fmt.Errorf("genesis: %w", err)
	}
	if doc.ChainID != *chainID {
		return fmt.Errorf("genesis chain_id %q does not match --chain-id %q", doc.ChainID, *chainID)
	}
	genesisSHA, err := genesis.FileSHA256(*genesisFile)
	if err != nil {
		return err
	}
	client := newRPC(*rpcURL)
	st, err := client.status()
	if err != nil {
		return err
	}
	nodeInfo, _ := st["node_info"].(map[string]any)
	if net, ok := nodeInfo["network"].(string); ok && net != *chainID {
		return fmt.Errorf("RPC network %q does not match --chain-id %q", net, *chainID)
	}
	h := *height
	if h == 0 {
		syncInfo, _ := st["sync_info"].(map[string]any)
		if raw, ok := syncInfo["latest_block_height"].(string); ok {
			h, err = strconv.ParseUint(raw, 10, 64)
			if err != nil {
				return fmt.Errorf("latest_block_height: %w", err)
			}
		}
	}
	if h == 0 {
		return fmt.Errorf("no block height available")
	}
	observed, err := observeCommit(client, h)
	if err != nil {
		return err
	}
	if observed.ChainID != *chainID {
		return fmt.Errorf("RPC block chain_id %q does not match --chain-id %q", observed.ChainID, *chainID)
	}
	observed.GenesisSHA256 = genesisSHA
	c := checkpoint.Checkpoint{
		SchemaVersion: checkpoint.SchemaVersion, ChainID: *chainID, Height: h,
		BlockHash: observed.BlockHash, AppHash: observed.AppHash,
		ValidatorSetHash: observed.ValidatorSetHash, Timestamp: observed.Timestamp,
		GenesisSHA256: genesisSHA, SourceRPC: *rpcURL,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := checkpoint.SaveNew(*out, c); err != nil {
		return err
	}
	hash, err := c.Hash()
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"ok": true, "checkpoint": c, "checkpoint_hash": hash})
}

func cmdCheckpointVerify(args []string) error {
	fs := newFlagSet("checkpoint verify")
	file := fs.String("file", "", "checkpoint file (required)")
	rpcURL := fs.String("rpc", "", "RPC endpoint (required)")
	genesisFile := fs.String("genesis", "", "genesis file for the chain (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" || *rpcURL == "" || *genesisFile == "" {
		return fmt.Errorf("--file, --rpc and --genesis are required")
	}
	c, err := checkpoint.Load(*file)
	if err != nil {
		return err
	}
	if err := localChainID(c.ChainID); err != nil {
		return err
	}
	genesisSHA, err := genesis.FileSHA256(*genesisFile)
	if err != nil {
		return err
	}
	doc, err := genesis.Load(*genesisFile)
	if err != nil {
		return err
	}
	if doc.ChainID != c.ChainID {
		return fmt.Errorf("genesis chain_id %q does not match checkpoint %q", doc.ChainID, c.ChainID)
	}
	observed, err := observeCommit(newRPC(*rpcURL), c.Height)
	if err != nil {
		return err
	}
	observed.GenesisSHA256 = genesisSHA
	if err := c.Verify(observed); err != nil {
		return err
	}
	hash, err := c.Hash()
	if err != nil {
		return err
	}
	return printJSON(map[string]any{
		"ok": true, "checkpoint_hash": hash, "height": c.Height,
		"block_hash": c.BlockHash, "genesis_verified": true, "observed": observed,
	})
}

func cmdCheckpointInspect(args []string) error {
	fs := newFlagSet("checkpoint inspect")
	file := fs.String("file", "", "checkpoint file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("--file is required")
	}
	c, err := checkpoint.Load(*file)
	if err != nil {
		return err
	}
	hash, err := c.Hash()
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"checkpoint": c, "checkpoint_hash": hash})
}

func cmdCheckpointHash(args []string) error {
	fs := newFlagSet("checkpoint hash")
	file := fs.String("file", "", "checkpoint file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("--file is required")
	}
	c, err := checkpoint.Load(*file)
	if err != nil {
		return err
	}
	hash, err := c.Hash()
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"checkpoint_hash": hash})
}

func observeCommit(client *rpcClient, height uint64) (checkpoint.Observed, error) {
	raw, err := client.commit(int64(height))
	if err != nil {
		return checkpoint.Observed{}, err
	}
	signed, _ := raw["signed_header"].(map[string]any)
	header, _ := signed["header"].(map[string]any)
	commit, _ := signed["commit"].(map[string]any)
	blockID, _ := commit["block_id"].(map[string]any)
	heightStr, _ := header["height"].(string)
	h, err := strconv.ParseUint(heightStr, 10, 64)
	if err != nil {
		return checkpoint.Observed{}, fmt.Errorf("commit height: %w", err)
	}
	o := checkpoint.Observed{
		ChainID:          stringField(header, "chain_id"),
		Height:           h,
		BlockHash:        stringField(blockID, "hash"),
		AppHash:          stringField(header, "app_hash"),
		ValidatorSetHash: stringField(header, "validators_hash"),
		Timestamp:        stringField(header, "time"),
	}
	if o.ChainID == "" || o.BlockHash == "" || o.AppHash == "" || o.ValidatorSetHash == "" || o.Timestamp == "" {
		return checkpoint.Observed{}, fmt.Errorf("commit response is missing required header fields")
	}
	return o, nil
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}
