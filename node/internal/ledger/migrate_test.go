package ledger

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func v1StateJSON(t *testing.T) []byte {
	t.Helper()
	f := newStakingFixture(t, 1, testParams())
	f.state.Height = 1
	mustApply(t, f.state, f.treasury, &Tx{Type: TxUndelegate, Validator: f.validatorIDs[0], Amount: "1000000000"})
	// Persist a block-boundary state: EndBlock recomputes voting power from the
	// reduced stake before the state file is written.
	f.state.Height = 2
	f.state.EndBlockStaking(2, f.state.LastBlockTime+1)
	b, err := f.state.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	raw["schema_version"] = json.RawMessage("1")
	var staking map[string]json.RawMessage
	if err := json.Unmarshal(raw["staking"], &staking); err != nil {
		t.Fatal(err)
	}
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(staking["unbonding"], &entries); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		delete(e, "creation_height")
	}
	entriesJSON, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	staking["unbonding"] = entriesJSON
	stakingJSON, err := json.Marshal(staking)
	if err != nil {
		t.Fatal(err)
	}
	raw["staking"] = stakingJSON
	out, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMigrateV1StateAddsCreationHeight(t *testing.T) {
	v1 := v1StateJSON(t)
	out, version, err := MigrateStateBytes(v1)
	if err != nil {
		t.Fatal(err)
	}
	if version != SchemaVersion {
		t.Fatalf("version %d, want %d", version, SchemaVersion)
	}
	var st State
	if err := json.Unmarshal(out, &st); err != nil {
		t.Fatal(err)
	}
	if st.SchemaVersion != SchemaVersion {
		t.Fatalf("schema %d, want %d", st.SchemaVersion, SchemaVersion)
	}
	if len(st.Staking.Unbonding) != 1 {
		t.Fatalf("unbonding entries %d, want 1", len(st.Staking.Unbonding))
	}
	if st.Staking.Unbonding[0].CreationHeight != 1 {
		t.Fatalf("creation height %d, want 1", st.Staking.Unbonding[0].CreationHeight)
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateAllocationSetIntervalPolicy(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	allocs := append([]GenesisAllocation(nil), f.genesis.Allocations...)
	for i := range allocs {
		if allocs[i].Kind == KindVesting {
			allocs[i].IntervalSeconds = 31 * 24 * 60 * 60
		}
	}
	if err := ValidateAllocationSet(allocs, f.genesis.GenesisTime, MonthSeconds); err == nil {
		t.Fatal("devnet validation accepted a non-devnet interval")
	}
	if err := ValidateAllocationSet(allocs, f.genesis.GenesisTime, 0); err != nil {
		t.Fatalf("mainnet-style validation rejected a positive interval: %v", err)
	}
	for i := range allocs {
		if allocs[i].Kind == KindVesting {
			allocs[i].IntervalSeconds = 0
		}
	}
	if err := ValidateAllocationSet(allocs, f.genesis.GenesisTime, 0); err == nil {
		t.Fatal("zero vesting interval was accepted")
	}
}

func TestLoadStateRejectsTrailingData(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	b, err := f.state.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, append(b, []byte("{}")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadState(path); err == nil {
		t.Fatal("state with trailing data was accepted")
	}
}

func TestMigrateRejectsCorruptCurrentState(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	b, err := f.state.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := MigrateStateBytes(append(b, []byte("{}")...)); err == nil {
		t.Fatal("current-schema state with trailing data was accepted")
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	raw["max_supply"] = json.RawMessage(`"1"`)
	bad, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := MigrateStateBytes(bad); err == nil {
		t.Fatal("current-schema state with a broken invariant was accepted")
	}
}

func TestVerifyStateBytesAcceptsV1InMemory(t *testing.T) {
	v1 := v1StateJSON(t)
	st, source, err := VerifyStateBytes(v1)
	if err != nil {
		t.Fatal(err)
	}
	if source != PreviousSchemaVersion {
		t.Fatalf("source version %d, want %d", source, PreviousSchemaVersion)
	}
	if st.SchemaVersion != SchemaVersion {
		t.Fatalf("migrated version %d, want %d", st.SchemaVersion, SchemaVersion)
	}
	if len(st.Staking.Unbonding) != 1 || st.Staking.Unbonding[0].CreationHeight != 1 {
		t.Fatalf("unexpected migrated unbonding: %+v", st.Staking.Unbonding)
	}
}

func TestMigrateCurrentStateIsByteIdentical(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	b, err := f.state.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := MigrateStateBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(b) {
		t.Fatal("current-version state was rewritten")
	}
}

func TestMigrateRejectsUnknownVersion(t *testing.T) {
	f := newStakingFixture(t, 1, testParams())
	b, _ := f.state.CanonicalJSON()
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)
	raw["schema_version"] = json.RawMessage("99")
	bad, _ := json.Marshal(raw)
	if _, _, err := MigrateStateBytes(bad); err == nil {
		t.Fatal("unknown schema version was accepted")
	}
}

func TestMigrateRejectsInvalidState(t *testing.T) {
	v1 := v1StateJSON(t)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(v1, &raw); err != nil {
		t.Fatal(err)
	}
	var staking map[string]json.RawMessage
	if err := json.Unmarshal(raw["staking"], &staking); err != nil {
		t.Fatal(err)
	}
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(staking["unbonding"], &entries); err != nil {
		t.Fatal(err)
	}
	entries[0]["amount"] = json.RawMessage(`"not-an-amount"`)
	entriesJSON, _ := json.Marshal(entries)
	staking["unbonding"] = entriesJSON
	stakingJSON, _ := json.Marshal(staking)
	raw["staking"] = stakingJSON
	bad, _ := json.Marshal(raw)
	if _, _, err := MigrateStateBytes(bad); err == nil {
		t.Fatal("invalid state migrated successfully")
	}
}

func TestMigrateStateFileCreatesBackupAndPreservesOriginal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	v1 := v1StateJSON(t)
	if err := os.WriteFile(path, v1, 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := MigrateStateFile(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Backup == "" {
		t.Fatal("no backup recorded")
	}
	backup, err := os.ReadFile(res.Backup)
	if err != nil {
		t.Fatal(err)
	}
	if string(backup) != string(v1) {
		t.Fatal("backup does not match the original state")
	}
	st, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.SchemaVersion != SchemaVersion || st.Staking.Unbonding[0].CreationHeight != 1 {
		t.Fatalf("migrated state is wrong: %+v", st.Staking.Unbonding[0])
	}
	if _, err := MigrateStateFile(path, ""); err == nil {
		t.Fatal("second in-place migration was accepted")
	}
}

func TestMigrateStateFileRefusesExistingOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	out := filepath.Join(dir, "migrated.json")
	if err := os.WriteFile(path, v1StateJSON(t), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateStateFile(path, out); err == nil {
		t.Fatal("existing output file was overwritten")
	}
	got, err := os.ReadFile(out)
	if err != nil || string(got) != "keep" {
		t.Fatalf("output file changed: %q %v", got, err)
	}
}

func TestRestoreValidatesAndCopiesV1Backup(t *testing.T) {
	dir := t.TempDir()
	backup := filepath.Join(dir, "state.json.v1.bak")
	original := v1StateJSON(t)
	if err := os.WriteFile(backup, original, 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "restored.json")
	res, err := RestoreStateFile(backup, out)
	if err != nil {
		t.Fatal(err)
	}
	if res.SchemaVersion != PreviousSchemaVersion {
		t.Fatalf("schema %d, want %d", res.SchemaVersion, PreviousSchemaVersion)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatal("restore changed the backup bytes")
	}
	assertRestoredFileSecure(t, out)
}

func TestRestoreRefusesExistingOutput(t *testing.T) {
	dir := t.TempDir()
	backup := filepath.Join(dir, "state.json.v1.bak")
	if err := os.WriteFile(backup, v1StateJSON(t), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "restored.json")
	if err := os.WriteFile(out, []byte("live"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreStateFile(backup, out); err == nil {
		t.Fatal("existing output was overwritten")
	}
}

func TestRestoreRejectsCorruptBackup(t *testing.T) {
	dir := t.TempDir()
	backup := filepath.Join(dir, "state.json.v1.bak")
	if err := os.WriteFile(backup, []byte(`{"schema_version":1,"accounts":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreStateFile(backup, filepath.Join(dir, "out.json")); err == nil {
		t.Fatal("corrupt backup was accepted")
	}
}

func TestRestoreRejectsSamePath(t *testing.T) {
	dir := t.TempDir()
	backup := filepath.Join(dir, "state.json.v1.bak")
	if err := os.WriteFile(backup, v1StateJSON(t), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreStateFile(backup, backup); err == nil {
		t.Fatal("in-place restore was accepted")
	}
}
