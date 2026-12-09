// Package checkpoint defines a local trusted-checkpoint format for light-client
// bootstrap. A checkpoint is public data: it identifies a block by height and
// hash so a client can verify later headers from a trusted starting point.
//
// Creating or verifying a checkpoint does not make it trusted. Trust comes from
// distributing the checkpoint hash out of band and pinning it in the client.
package checkpoint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const SchemaVersion = 1

// Checkpoint is the pinned bootstrap point for a light client.
type Checkpoint struct {
	SchemaVersion    int    `json:"schema_version"`
	ChainID          string `json:"chain_id"`
	Height           uint64 `json:"height"`
	BlockHash        string `json:"block_hash"`
	AppHash          string `json:"app_hash"`
	ValidatorSetHash string `json:"validator_set_hash"`
	Timestamp        string `json:"timestamp"`
	GenesisSHA256    string `json:"genesis_sha256"`
	SourceRPC        string `json:"source_rpc"`
	CreatedAt        string `json:"created_at"`
}

// Observed is the data read from a live node for verification.
type Observed struct {
	ChainID          string
	Height           uint64
	BlockHash        string
	AppHash          string
	ValidatorSetHash string
	Timestamp        string
	GenesisSHA256    string
}

func (c Checkpoint) Validate() error {
	if c.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported checkpoint schema %d", c.SchemaVersion)
	}
	if strings.TrimSpace(c.ChainID) == "" || len(c.ChainID) > 64 || strings.ContainsAny(c.ChainID, " \t\r\n") {
		return fmt.Errorf("chain_id is invalid")
	}
	if c.Height == 0 {
		return fmt.Errorf("height must be greater than zero")
	}
	for name, h := range map[string]string{
		"block_hash": c.BlockHash, "app_hash": c.AppHash,
		"validator_set_hash": c.ValidatorSetHash, "genesis_sha256": c.GenesisSHA256,
	} {
		if !isHex64(h) {
			return fmt.Errorf("%s is not a 32-byte hex hash", name)
		}
	}
	if _, err := time.Parse(time.RFC3339Nano, c.Timestamp); err != nil {
		return fmt.Errorf("timestamp is invalid: %w", err)
	}
	if _, err := time.Parse(time.RFC3339, c.CreatedAt); err != nil {
		return fmt.Errorf("created_at is invalid: %w", err)
	}
	if strings.TrimSpace(c.SourceRPC) == "" || strings.ContainsAny(c.SourceRPC, " \t\r\n") {
		return fmt.Errorf("source_rpc is invalid")
	}
	return nil
}

// Verify compares a checkpoint with observed node data. It proves consistency,
// not trust; the caller must already trust the checkpoint hash.
func (c Checkpoint) Verify(o Observed) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if c.ChainID != o.ChainID {
		return fmt.Errorf("chain_id mismatch: checkpoint %q, observed %q", c.ChainID, o.ChainID)
	}
	if c.Height != o.Height {
		return fmt.Errorf("height mismatch: checkpoint %d, observed %d", c.Height, o.Height)
	}
	for name, pair := range map[string][2]string{
		"block_hash":         {c.BlockHash, o.BlockHash},
		"app_hash":           {c.AppHash, o.AppHash},
		"validator_set_hash": {c.ValidatorSetHash, o.ValidatorSetHash},
		"genesis_sha256":     {c.GenesisSHA256, o.GenesisSHA256},
	} {
		if !strings.EqualFold(pair[0], pair[1]) {
			return fmt.Errorf("%s mismatch: checkpoint %s, observed %s", name, pair[0], pair[1])
		}
	}
	ct, err := time.Parse(time.RFC3339Nano, c.Timestamp)
	if err != nil {
		return err
	}
	ot, err := time.Parse(time.RFC3339Nano, o.Timestamp)
	if err != nil {
		return fmt.Errorf("observed timestamp is invalid: %w", err)
	}
	if !ct.Equal(ot) {
		return fmt.Errorf("timestamp mismatch: checkpoint %s, observed %s", c.Timestamp, o.Timestamp)
	}
	return nil
}

// Hash returns the SHA-256 of the canonical compact JSON encoding. Pin this
// value out of band.
func (c Checkpoint) Hash() (string, error) {
	if err := c.Validate(); err != nil {
		return "", err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func Load(path string) (Checkpoint, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Checkpoint{}, err
	}
	var c Checkpoint
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Checkpoint{}, fmt.Errorf("decode checkpoint: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Checkpoint{}, fmt.Errorf("decode checkpoint: unexpected trailing data")
	}
	if err := c.Validate(); err != nil {
		return Checkpoint{}, err
	}
	return c, nil
}

// SaveNew writes a public checkpoint with mode 0644 and refuses to overwrite.
func SaveNew(path string, c Checkpoint) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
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

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
