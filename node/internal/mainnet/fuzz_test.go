package mainnet

import (
	"bytes"
	"testing"
)

func FuzzDecodeManifest(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"schema_version":1,"profile":"mainnet"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		m, err := Decode(bytes.NewReader(data))
		if err != nil {
			return
		}
		if m == nil {
			t.Fatal("Decode returned nil without an error")
		}
		_, _ = Digest(m)
		_ = Validate(m)
	})
}

func FuzzDecodeTrustSet(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"threshold":1,"keys":[]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		ts, err := DecodeTrustSet(bytes.NewReader(data))
		if err != nil {
			return
		}
		if ts == nil {
			t.Fatal("DecodeTrustSet returned nil without an error")
		}
	})
}
