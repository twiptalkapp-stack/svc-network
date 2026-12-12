package lightclient

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/checkpoint"
)

func TestPolicyValidate(t *testing.T) {
	valid := Policy{
		ChainID:          "svc-local-test-1",
		TrustingPeriod:   24 * time.Hour,
		TrustNumerator:   1,
		TrustDenominator: 3,
		CheckpointSHA256: strings.Repeat("ab", 32),
		MaxClockDrift:    10 * time.Second,
		MaxHeaders:       100,
		CheckpointMaxAge: 7 * 24 * time.Hour,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid policy rejected: %v", err)
	}

	cases := []struct {
		name string
		edit func(*Policy)
	}{
		{"mainnet chain", func(p *Policy) { p.ChainID = "svc-mainnet-1" }},
		{"public chain", func(p *Policy) { p.ChainID = "svc-testnet-1" }},
		{"empty chain", func(p *Policy) { p.ChainID = "" }},
		{"zero period", func(p *Policy) { p.TrustingPeriod = 0 }},
		{"negative period", func(p *Policy) { p.TrustingPeriod = -time.Hour }},
		{"zero trust numerator", func(p *Policy) { p.TrustNumerator = 0 }},
		{"zero trust denominator", func(p *Policy) { p.TrustDenominator = 0 }},
		{"trust numerator equals denominator", func(p *Policy) { p.TrustNumerator = 3 }},
		{"trust numerator above denominator", func(p *Policy) { p.TrustNumerator = 4 }},
		{"trust level below one third", func(p *Policy) { p.TrustNumerator, p.TrustDenominator = 1, 4 }},
		{"short pin", func(p *Policy) { p.CheckpointSHA256 = "abcd" }},
		{"non-hex pin", func(p *Policy) { p.CheckpointSHA256 = strings.Repeat("zz", 32) }},
		{"negative drift", func(p *Policy) { p.MaxClockDrift = -time.Second }},
		{"zero headers", func(p *Policy) { p.MaxHeaders = 0 }},
		{"zero max age", func(p *Policy) { p.CheckpointMaxAge = 0 }},
		{"negative max age", func(p *Policy) { p.CheckpointMaxAge = -time.Hour }},
		{"negative publisher threshold", func(p *Policy) { p.PublisherThreshold = -1 }},
		{"publishers without threshold", func(p *Policy) { p.TrustedPublishers = map[string]string{"a": "b"} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := valid
			tc.edit(&p)
			if err := p.Validate(); err == nil {
				t.Fatalf("policy %+v should be rejected", p)
			}
		})
	}
}

func TestLocalChainID(t *testing.T) {
	for _, ok := range []string{"svc-local-devnet-1", "svc-local-light-test"} {
		if err := LocalChainID(ok); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "svc-testnet-1", "svc-mainnet-1", "cosmoshub-4"} {
		if err := LocalChainID(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func testCheckpoint(t *testing.T) checkpoint.Checkpoint {
	t.Helper()
	ts := time.Date(2026, 12, 9, 12, 0, 0, 123, time.UTC)
	cp := checkpoint.Checkpoint{
		SchemaVersion:    checkpoint.SchemaVersion,
		ChainID:          "svc-local-test-1",
		Height:           42,
		BlockHash:        strings.Repeat("11", 32),
		AppHash:          strings.Repeat("22", 32),
		ValidatorSetHash: strings.Repeat("33", 32),
		Timestamp:        ts.Format(time.RFC3339Nano),
		GenesisSHA256:    strings.Repeat("44", 32),
		SourceRPC:        "http://127.0.0.1:26657",
		CreatedAt:        "2026-12-09T12:00:01Z",
	}
	if err := cp.Validate(); err != nil {
		t.Fatalf("test checkpoint invalid: %v", err)
	}
	return cp
}

func TestCompareAnchor(t *testing.T) {
	cp := testCheckpoint(t)
	ts, _ := time.Parse(time.RFC3339Nano, cp.Timestamp)
	block := mustHex(cp.BlockHash)
	app := mustHex(cp.AppHash)
	vals := mustHex(cp.ValidatorSetHash)

	if err := compareAnchor(cp, int64(cp.Height), block, app, vals, ts); err != nil {
		t.Fatalf("matching anchor rejected: %v", err)
	}

	cases := []struct {
		name string
		edit func() (int64, []byte, []byte, []byte, time.Time)
		want string
	}{
		{"height", func() (int64, []byte, []byte, []byte, time.Time) {
			return 43, block, app, vals, ts
		}, "height"},
		{"block hash", func() (int64, []byte, []byte, []byte, time.Time) {
			return int64(cp.Height), mustHex(strings.Repeat("55", 32)), app, vals, ts
		}, "block_hash"},
		{"app hash", func() (int64, []byte, []byte, []byte, time.Time) {
			return int64(cp.Height), block, mustHex(strings.Repeat("55", 32)), vals, ts
		}, "app_hash"},
		{"validator set hash", func() (int64, []byte, []byte, []byte, time.Time) {
			return int64(cp.Height), block, app, mustHex(strings.Repeat("55", 32)), ts
		}, "validator_set_hash"},
		{"timestamp", func() (int64, []byte, []byte, []byte, time.Time) {
			return int64(cp.Height), block, app, vals, ts.Add(time.Second)
		}, "timestamp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, b, a, v, when := tc.edit()
			err := compareAnchor(cp, h, b, a, v, when)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestFileSHA256AndPins(t *testing.T) {
	dir := t.TempDir()
	cpPath := filepath.Join(dir, "checkpoint.json")
	if err := os.WriteFile(cpPath, []byte(`{"schema_version":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cp := testCheckpoint(t)
	sum, err := FileSHA256(cpPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyCheckpointPin(&cp, cpPath, sum); err != nil {
		t.Fatalf("matching pin rejected: %v", err)
	}
	if err := VerifyCheckpointPin(&cp, cpPath, strings.Repeat("00", 32)); err == nil {
		t.Fatal("mismatched pin accepted")
	}
	if err := VerifyCheckpointPin(nil, cpPath, sum); err == nil {
		t.Fatal("nil checkpoint accepted")
	}

	genesisPath := filepath.Join(dir, "genesis.json")
	if err := os.WriteFile(genesisPath, []byte("genesis"), 0o600); err != nil {
		t.Fatal(err)
	}
	genesisSum, err := FileSHA256(genesisPath)
	if err != nil {
		t.Fatal(err)
	}
	cp.GenesisSHA256 = genesisSum
	if err := VerifyGenesisPin(&cp, genesisPath); err != nil {
		t.Fatalf("matching genesis rejected: %v", err)
	}
	if err := VerifyGenesisPin(&cp, cpPath); err == nil {
		t.Fatal("mismatched genesis accepted")
	}
}

func TestHexHelpers(t *testing.T) {
	if !isHex64(strings.Repeat("aB", 32)) {
		t.Fatal("valid hex rejected")
	}
	for _, bad := range []string{"", "abcd", strings.Repeat("zz", 32), strings.Repeat("aa", 31)} {
		if isHex64(bad) {
			t.Fatalf("%q accepted as 32-byte hex", bad)
		}
	}
	if !constantTimeHexEqual(strings.Repeat("AB", 32), strings.Repeat("ab", 32)) {
		t.Fatal("case-insensitive hex compare failed")
	}
	if constantTimeHexEqual("zz", "zz") {
		t.Fatal("invalid hex compared equal")
	}
}

func mustHex(s string) []byte {
	b := make([]byte, len(s)/2)
	for i := 0; i < len(b); i++ {
		var v byte
		for j := 0; j < 2; j++ {
			c := s[i*2+j]
			switch {
			case c >= '0' && c <= '9':
				v = v<<4 | (c - '0')
			case c >= 'a' && c <= 'f':
				v = v<<4 | (c - 'a' + 10)
			case c >= 'A' && c <= 'F':
				v = v<<4 | (c - 'A' + 10)
			default:
				panic("bad hex")
			}
		}
		b[i] = v
	}
	return b
}
