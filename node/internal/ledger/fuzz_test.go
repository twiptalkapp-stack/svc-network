package ledger

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func FuzzDecodeSignedTx(f *testing.F) {
	priv := stakingTestKey(1)
	pub := priv.Public().(ed25519.PublicKey)
	tx := &Tx{
		Type: TxTransfer, ChainID: "svc-local-fuzz-1",
		Sender: AddressFromPublicKey(pub), PubKey: base64.StdEncoding.EncodeToString(pub),
		To:     AddressFromPublicKey(stakingTestKey(2).Public().(ed25519.PublicKey)),
		Amount: "1", Fee: "0",
	}
	signed, err := SignTx(tx, priv)
	if err != nil {
		f.Fatal(err)
	}
	valid, err := EncodeSignedTx(signed)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(valid)
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"type":"transfer"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		tx, err := DecodeSignedTx(data)
		if err != nil {
			return
		}
		if tx == nil {
			t.Fatal("DecodeSignedTx returned nil without an error")
		}
		// The canonical signing encoder must never panic on decoded input.
		_, _ = SigningBytes(&tx.Tx)
	})
}

func fuzzSeedState(f *testing.F) []byte {
	key := func(seed byte) ed25519.PrivateKey {
		var b [ed25519.SeedSize]byte
		for i := range b {
			b[i] = seed
		}
		return ed25519.NewKeyFromSeed(b[:])
	}
	g := &GenesisState{
		SchemaVersion: SchemaVersion,
		Profile:       ProfileDevnet,
		ChainID:       "svc-local-fuzz-state-1",
		NetworkID:     "svc-local-fuzz-state-1",
		Denom:         Denom,
		Decimals:      Decimals,
		MaxSupply:     MaxSupply,
		GenesisTime:   1_700_000_000,
	}
	for _, a := range []struct {
		id    string
		priv  ed25519.PrivateKey
		total string
		kind  string
		tr    uint64
	}{
		{"treasury", key(1), TreasuryTotal, KindLiquid, 0},
		{"founder", key(2), FounderTotal, KindVesting, FounderTranches},
		{"founders", key(3), FoundersTotal, KindVesting, FoundersTranches},
		{"participation", key(4), ParticipationTotal, KindLocked, 0},
	} {
		ga := GenesisAllocation{ID: a.id, Address: AddressFromPublicKey(a.priv.Public().(ed25519.PublicKey)), Total: a.total, Kind: a.kind, Tranches: a.tr}
		if a.kind == KindVesting {
			ga.StartTime = g.GenesisTime
			ga.IntervalSeconds = MonthSeconds
		}
		g.Allocations = append(g.Allocations, ga)
	}
	st, err := NewState(g)
	if err != nil {
		f.Fatal(err)
	}
	b, err := st.CanonicalJSON()
	if err != nil {
		f.Fatal(err)
	}
	return b
}

func FuzzDecodeState(f *testing.F) {
	f.Add(fuzzSeedState(f))
	f.Add([]byte(`{"schema_version":2}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		st, err := decodeState(data)
		if err != nil {
			return
		}
		if st == nil {
			t.Fatal("decodeState returned nil without an error")
		}
	})
}

func FuzzMigrateStateBytes(f *testing.F) {
	f.Add([]byte(`{"schema_version":1}`))
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _ = MigrateStateBytes(data)
	})
}

func FuzzValidateStakingParams(f *testing.F) {
	p := testParams()
	raw, err := json.Marshal(p)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(raw)
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var p StakingParams
		if err := json.Unmarshal(data, &p); err != nil {
			return
		}
		_ = ValidateStakingParams(&p)
	})
}

func FuzzVestedAmount(f *testing.F) {
	f.Add("250000000000000000", uint64(48), uint64(1))
	f.Add("50000000000000000", uint64(24), uint64(24))
	f.Add("0", uint64(0), uint64(0))
	f.Fuzz(func(t *testing.T, total string, n, elapsed uint64) {
		if len(total) > 40 || n > 10_000 {
			return
		}
		if _, err := parseAmount(total); err != nil {
			return
		}
		parts := TrancheAmounts(total, n)
		if n > 0 && uint64(len(parts)) != n {
			t.Fatalf("TrancheAmounts returned %d parts, want %d", len(parts), n)
		}
		_ = VestedAmount(total, n, elapsed)
	})
}
