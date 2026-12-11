package genesis

import (
	"testing"

	cmttypes "github.com/cometbft/cometbft/types"
)

func FuzzAppState(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"schema_version":2,"profile":"devnet"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		doc := &cmttypes.GenesisDoc{AppState: data}
		gs, err := AppState(doc)
		if err != nil {
			return
		}
		if gs == nil {
			t.Fatal("AppState returned nil without an error")
		}
	})
}
