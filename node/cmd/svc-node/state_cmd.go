package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func cmdState(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: svc-node state verify|migrate|rollback")
	}
	switch args[0] {
	case "verify":
		return cmdStateVerify(args[1:])
	case "migrate":
		return cmdStateMigrate(args[1:])
	case "rollback":
		return cmdStateRollback(args[1:])
	default:
		return fmt.Errorf("usage: svc-node state verify|migrate|rollback")
	}
}

func cmdStateVerify(args []string) error {
	fs := newFlagSet("state verify")
	file := fs.String("file", "", "persisted app state file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("--file is required")
	}
	b, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return fmt.Errorf("decode state: %w", err)
	}
	st, sourceVersion, err := ledger.VerifyStateBytes(b)
	if err != nil {
		return fmt.Errorf("state is not valid at schema_version %d: %w", probe.SchemaVersion, err)
	}
	return printJSON(map[string]any{
		"ok": true, "file": *file, "schema_version": st.SchemaVersion,
		"source_schema_version": sourceVersion, "migratable": sourceVersion != st.SchemaVersion,
		"height": st.Height, "chain_id": st.ChainID, "app_hash": st.HashHex(),
	})
}

func cmdStateMigrate(args []string) error {
	fs := newFlagSet("state migrate")
	file := fs.String("file", "", "persisted app state file (required)")
	out := fs.String("out", "", "output path (default: migrate in place with a backup)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("--file is required")
	}
	res, err := ledger.MigrateStateFile(*file, *out)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{
		"ok": true, "from_version": res.FromVersion, "to_version": res.ToVersion,
		"backup": res.Backup, "output": res.Output, "sha256": res.SHA256,
	})
}

func cmdStateRollback(args []string) error {
	fs := newFlagSet("state rollback")
	backup := fs.String("backup", "", "pre-upgrade state backup (required)")
	out := fs.String("out", "", "new output path; the live state is never overwritten (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *backup == "" || *out == "" {
		return fmt.Errorf("--backup and --out are required")
	}
	res, err := ledger.RestoreStateFile(*backup, *out)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{
		"ok": true, "backup": res.Backup, "output": res.Output,
		"schema_version": res.SchemaVersion, "sha256": res.SHA256,
	})
}
