package checkpoint

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// A checkpoint identifies a signed CometBFT block by height, block hash,
// validator-set hash and app hash. PoW-only fields are not part of the schema
// and must be rejected by the strict loader.
func TestCheckpointSchemaDoesNotUsePoWFields(t *testing.T) {
	c := validCheckpoint()
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"difficulty", "target", "nonce", "work_score"} {
		mutated := make(map[string]json.RawMessage, len(fields)+1)
		for k, v := range fields {
			mutated[k] = v
		}
		mutated[field] = json.RawMessage("1")
		raw, err := json.Marshal(mutated)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "checkpoint.json")
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatalf("PoW field %q was accepted in a checkpoint", field)
		}
	}
}
