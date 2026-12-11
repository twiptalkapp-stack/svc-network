package keys

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
)

// LoadConsensus loads a CometBFT priv_validator_key.json without exposing the
// private key. It is used only to prove possession of a consensus key during
// validator registration.
func LoadConsensus(path string) (ed25519.PrivateKey, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("consensus key path %s is a symlink; use a regular file", path)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("consensus key path %s is not a regular file", path)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("consensus key file %s is readable by group or others (mode %04o); run: chmod 600 %s", path, info.Mode().Perm(), path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Address string `json:"address"`
		PubKey  struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"pub_key"`
		PrivKey struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"priv_key"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("decode consensus key file: %w", err)
	}
	if !strings.HasSuffix(doc.PrivKey.Type, "PrivKeyEd25519") {
		return nil, fmt.Errorf("unsupported consensus private key type %q", doc.PrivKey.Type)
	}
	raw, err := base64.StdEncoding.DecodeString(doc.PrivKey.Value)
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid consensus private key encoding")
	}
	priv := ed25519.NewKeyFromSeed(raw[:ed25519.SeedSize])
	if !bytes.Equal(priv, raw) {
		return nil, fmt.Errorf("consensus private key is internally inconsistent")
	}
	pub := priv.Public().(ed25519.PublicKey)
	if doc.PubKey.Value != "" {
		want, err := base64.StdEncoding.DecodeString(doc.PubKey.Value)
		if err != nil || len(want) != ed25519.PublicKeySize || !ed25519.PublicKey(want).Equal(pub) {
			return nil, fmt.Errorf("consensus public key does not match the private key")
		}
	}
	if doc.Address != "" {
		sum := sha256.Sum256(pub)
		want := strings.ToUpper(hex.EncodeToString(sum[:20]))
		if !strings.EqualFold(doc.Address, want) {
			return nil, fmt.Errorf("consensus key address does not match the public key")
		}
	}
	return priv, nil
}
