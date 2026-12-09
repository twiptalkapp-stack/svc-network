package checkpoint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hash(ch byte) string { return strings.Repeat(string(ch), 64) }

func validCheckpoint() Checkpoint {
	return Checkpoint{
		SchemaVersion: SchemaVersion, ChainID: "svc-local-checkpoint-test-1", Height: 42,
		BlockHash: hash('A'), AppHash: hash('B'), ValidatorSetHash: hash('C'),
		Timestamp:     "2026-12-09T07:00:00.123456789Z",
		GenesisSHA256: hash('D'), SourceRPC: "http://127.0.0.1:26657",
		CreatedAt: "2026-12-09T07:00:01Z",
	}
}

func observedFrom(c Checkpoint) Observed {
	return Observed{
		ChainID: c.ChainID, Height: c.Height, BlockHash: c.BlockHash,
		AppHash: c.AppHash, ValidatorSetHash: c.ValidatorSetHash,
		Timestamp: c.Timestamp, GenesisSHA256: c.GenesisSHA256,
	}
}

func TestCheckpointVerify(t *testing.T) {
	c := validCheckpoint()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := c.Verify(observedFrom(c)); err != nil {
		t.Fatal(err)
	}
	// Hashes compare case-insensitively because RPC responses may differ in case.
	o := observedFrom(c)
	o.BlockHash = strings.ToLower(o.BlockHash)
	if err := c.Verify(o); err != nil {
		t.Fatalf("case-insensitive hash comparison failed: %v", err)
	}
}

func TestCheckpointVerifyMismatches(t *testing.T) {
	c := validCheckpoint()
	for name, mutate := range map[string]func(*Observed){
		"chain":     func(o *Observed) { o.ChainID = "svc-local-other-1" },
		"height":    func(o *Observed) { o.Height++ },
		"block":     func(o *Observed) { o.BlockHash = hash('E') },
		"app":       func(o *Observed) { o.AppHash = hash('E') },
		"validator": func(o *Observed) { o.ValidatorSetHash = hash('E') },
		"genesis":   func(o *Observed) { o.GenesisSHA256 = hash('E') },
		"time":      func(o *Observed) { o.Timestamp = "2026-12-09T07:00:01Z" },
	} {
		o := observedFrom(c)
		mutate(&o)
		if err := c.Verify(o); err == nil {
			t.Fatalf("%s mismatch was accepted", name)
		}
	}
}

func TestCheckpointValidation(t *testing.T) {
	for name, mutate := range map[string]func(*Checkpoint){
		"schema":   func(c *Checkpoint) { c.SchemaVersion = 2 },
		"chain":    func(c *Checkpoint) { c.ChainID = "" },
		"height":   func(c *Checkpoint) { c.Height = 0 },
		"block":    func(c *Checkpoint) { c.BlockHash = "xyz" },
		"app":      func(c *Checkpoint) { c.AppHash = hash('G') },
		"time":     func(c *Checkpoint) { c.Timestamp = "not-a-time" },
		"created":  func(c *Checkpoint) { c.CreatedAt = "not-a-time" },
		"source":   func(c *Checkpoint) { c.SourceRPC = "" },
		"genesis":  func(c *Checkpoint) { c.GenesisSHA256 = "" },
		"space_in": func(c *Checkpoint) { c.ChainID = "svc local" },
	} {
		c := validCheckpoint()
		mutate(&c)
		if err := c.Validate(); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}

func TestCheckpointHashStableAndSensitive(t *testing.T) {
	c := validCheckpoint()
	h1, err := c.Hash()
	if err != nil {
		t.Fatal(err)
	}
	h2, err := c.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 || len(h1) != 64 {
		t.Fatalf("hash is not stable: %s %s", h1, h2)
	}
	c.Height++
	h3, err := c.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if h3 == h1 {
		t.Fatal("hash did not change when a field changed")
	}
}

func TestCheckpointLoadStrictAndSaveNew(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "checkpoint.json")
	c := validCheckpoint()
	if err := SaveNew(path, c); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BlockHash != c.BlockHash {
		t.Fatal("loaded checkpoint changed")
	}
	if err := SaveNew(path, c); err == nil {
		t.Fatal("checkpoint overwrite was allowed")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(raw, []byte(" trailing")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("trailing data was accepted")
	}
}
