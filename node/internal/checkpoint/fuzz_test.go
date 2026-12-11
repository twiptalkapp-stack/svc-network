package checkpoint

import (
	"encoding/json"
	"testing"
)

func FuzzCheckpointValidate(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"schema_version":1}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var c Checkpoint
		if err := json.Unmarshal(data, &c); err != nil {
			return
		}
		_ = c.Validate()
		_, _ = c.Hash()
	})
}
