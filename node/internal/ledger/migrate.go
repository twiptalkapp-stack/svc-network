package ledger

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/twiptalkapp-stack/svc-network/node/internal/securefile"
)

// MigrationResult describes an explicit state-file migration. Migrations are
// forward-only and deterministic; there is no automatic downgrade.
type MigrationResult struct {
	FromVersion int    `json:"from_version"`
	ToVersion   int    `json:"to_version"`
	Backup      string `json:"backup,omitempty"`
	Output      string `json:"output"`
	SHA256      string `json:"sha256"`
}

// MigrateStateBytes upgrades a persisted state document to SchemaVersion.
// It validates the result before returning it, so a failed migration cannot
// produce a half-written or invalid state file.
//
// Version 1 -> 2: unbonding entries gain creation_height. The old format did
// not record when stake left the bonded set, so migrated entries are marked at
// height 1. That keeps them slashable for any admissible evidence. This is a
// conservative choice for an upgrade on a devnet-only chain; a production
// upgrade must migrate while staking is disabled or with an approved
// snapshot, because over-slashing old unbonding stake is not recoverable.
func MigrateStateBytes(b []byte) ([]byte, int, error) {
	return migrateStateBytesWithApprovals(b, approvedGovernanceDecisions())
}

func migrateStateBytesWithApprovals(b []byte, approved map[string]GovernanceApproval) ([]byte, int, error) {
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return nil, 0, fmt.Errorf("decode state schema_version: %w", err)
	}
	if probe.SchemaVersion == SchemaVersion {
		if _, err := decodeStateWithApprovals(b, approved); err != nil {
			return nil, 0, fmt.Errorf("current-schema state is invalid: %w", err)
		}
		return b, SchemaVersion, nil
	}
	if probe.SchemaVersion != PreviousSchemaVersion {
		return nil, 0, fmt.Errorf("state schema_version %d cannot be migrated to %d; supported source version is %d", probe.SchemaVersion, SchemaVersion, PreviousSchemaVersion)
	}

	var raw map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(b))
	if err := dec.Decode(&raw); err != nil {
		return nil, 0, fmt.Errorf("decode state: %w", err)
	}
	if err := ensureNoTrailing(dec); err != nil {
		return nil, 0, err
	}

	if sraw, ok := raw["staking"]; ok && !bytes.Equal(bytes.TrimSpace(sraw), []byte("null")) {
		var staking map[string]json.RawMessage
		if err := json.Unmarshal(sraw, &staking); err != nil {
			return nil, 0, fmt.Errorf("decode staking state: %w", err)
		}
		if uraw, ok := staking["unbonding"]; ok && !bytes.Equal(bytes.TrimSpace(uraw), []byte("null")) {
			var entries []map[string]json.RawMessage
			if err := json.Unmarshal(uraw, &entries); err != nil {
				return nil, 0, fmt.Errorf("decode unbonding entries: %w", err)
			}
			for _, e := range entries {
				var height int64
				if v, ok := e["creation_height"]; ok {
					if err := json.Unmarshal(v, &height); err != nil {
						return nil, 0, fmt.Errorf("decode unbonding creation_height: %w", err)
					}
				}
				if height <= 0 {
					e["creation_height"] = json.RawMessage("1")
				}
			}
			next, err := json.Marshal(entries)
			if err != nil {
				return nil, 0, err
			}
			staking["unbonding"] = next
		}
		next, err := json.Marshal(staking)
		if err != nil {
			return nil, 0, err
		}
		raw["staking"] = next
	}
	raw["schema_version"] = json.RawMessage(strconv.Itoa(SchemaVersion))

	// Decode the migrated document into the typed state, then re-encode it with
	// the canonical encoder. This rejects unknown fields and runs invariants.
	migrated, err := json.Marshal(raw)
	if err != nil {
		return nil, 0, err
	}
	var st State
	dec = json.NewDecoder(bytes.NewReader(migrated))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&st); err != nil {
		return nil, 0, fmt.Errorf("decode migrated state: %w", err)
	}
	if err := ensureNoTrailing(dec); err != nil {
		return nil, 0, err
	}
	st.SchemaVersion = SchemaVersion
	if err := st.checkCommittedInvariantsWithApprovals(approved); err != nil {
		return nil, 0, fmt.Errorf("migrated state failed invariant check: %w", err)
	}
	out, err := st.CanonicalJSON()
	if err != nil {
		return nil, 0, err
	}
	if _, err := decodeStateWithApprovals(out, approved); err != nil {
		return nil, 0, fmt.Errorf("migrated state failed approval gate: %w", err)
	}
	return out, SchemaVersion, nil
}

// VerifyStateBytes validates a persisted state document at any supported
// schema. A previous-schema document is migrated in memory so operators can
// inspect and verify a backup before running the writing migration.
func VerifyStateBytes(b []byte) (*State, int, error) {
	return verifyStateBytesWithApprovals(b, approvedGovernanceDecisions())
}

func verifyStateBytesWithApprovals(b []byte, approved map[string]GovernanceApproval) (*State, int, error) {
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return nil, 0, fmt.Errorf("decode state schema_version: %w", err)
	}
	switch probe.SchemaVersion {
	case SchemaVersion:
		st, err := decodeStateWithApprovals(b, approved)
		return st, SchemaVersion, err
	case PreviousSchemaVersion:
		migrated, _, err := migrateStateBytesWithApprovals(b, approved)
		if err != nil {
			return nil, 0, err
		}
		st, err := decodeStateWithApprovals(migrated, approved)
		return st, PreviousSchemaVersion, err
	default:
		return nil, 0, fmt.Errorf("state schema_version %d is not supported", probe.SchemaVersion)
	}
}

// MigrateStateFile migrates path and writes the result. When out is empty or
// equal to path, the original is first copied to a new .v<from>.bak file that
// is never overwritten, and the migrated state replaces the original through
// the same atomic write used by State.Save. A failed migration leaves the
// original untouched.
func MigrateStateFile(path, out string) (*MigrationResult, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	migrated, to, err := MigrateStateBytes(b)
	if err != nil {
		return nil, err
	}
	if to == 0 {
		return nil, fmt.Errorf("migration did not produce a schema version")
	}
	res := &MigrationResult{ToVersion: to, Output: out}
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return nil, err
	}
	res.FromVersion = probe.SchemaVersion
	if res.FromVersion == SchemaVersion {
		return nil, fmt.Errorf("state is already at schema_version %d; nothing to migrate", SchemaVersion)
	}

	replace := out == "" || out == path
	if out == "" {
		out = path
		res.Output = path
	}
	if replace {
		backup := fmt.Sprintf("%s.v%d.bak", path, res.FromVersion)
		if _, err := os.Stat(backup); err == nil {
			return nil, fmt.Errorf("backup %s already exists; refusing to overwrite it", backup)
		}
		if err := copyNewFile(backup, b); err != nil {
			return nil, fmt.Errorf("create backup: %w", err)
		}
		res.Backup = backup
	}
	if !replace {
		if _, err := os.Stat(out); err == nil {
			return nil, fmt.Errorf("output %s already exists; refusing to overwrite it", out)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	if err := writeNewOrAtomic(out, migrated); err != nil {
		return nil, err
	}
	sum, err := fileSHA256(out)
	if err != nil {
		return nil, err
	}
	res.SHA256 = sum
	return res, nil
}

func copyNewFile(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if err := securefile.Restrict(path); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	return f.Close()
}

func writeNewOrAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := securefile.Restrict(tmp); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	if d, err := os.Open(filepath.Dir(path)); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

func ensureNoTrailing(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("unexpected trailing data after state document")
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// RestoreResult describes a validated copy of a pre-upgrade state backup.
type RestoreResult struct {
	Backup        string `json:"backup"`
	Output        string `json:"output"`
	SchemaVersion int    `json:"schema_version"`
	SHA256        string `json:"sha256"`
}

// RestoreStateFile validates a backup and writes an unchanged copy to a new
// output path. It never overwrites a live state file: the operator must stop the
// node and swap the file. A backup at the previous schema is validated by
// running the migration in memory; a current-schema backup is validated by the
// strict decoder and invariant check.
func RestoreStateFile(backup, out string) (*RestoreResult, error) {
	if out == "" {
		return nil, fmt.Errorf("an explicit --out path is required; refusing to overwrite live state")
	}
	if filepath.Clean(backup) == filepath.Clean(out) {
		return nil, fmt.Errorf("backup and output must differ")
	}
	b, err := os.ReadFile(backup)
	if err != nil {
		return nil, err
	}
	_, sourceVersion, err := VerifyStateBytes(b)
	if err != nil {
		return nil, fmt.Errorf("backup is not valid: %w", err)
	}
	if _, err := os.Stat(out); err == nil {
		return nil, fmt.Errorf("output %s already exists; refusing to overwrite it", out)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := writeNewOrAtomic(out, b); err != nil {
		return nil, err
	}
	sum, err := fileSHA256(out)
	if err != nil {
		return nil, err
	}
	return &RestoreResult{Backup: backup, Output: out, SchemaVersion: sourceVersion, SHA256: sum}, nil
}
