// Package keys generates and loads SVC devnet account keys.
//
// Private keys are written only to the path the operator names, with mode 0600
// inside a 0700 directory, and are never printed by any command.
package keys

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

const KeyType = "svc-ed25519-v1"

type KeyFile struct {
	Type       string `json:"type"`
	Address    string `json:"address"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"`
}

func Generate() (*KeyFile, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &KeyFile{
		Type:       KeyType,
		Address:    Address(pub),
		PublicKey:  base64.StdEncoding.EncodeToString(pub),
		PrivateKey: base64.StdEncoding.EncodeToString(priv),
	}, nil
}

func Address(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return "svc" + hex.EncodeToString(h[:20])
}

// SaveNew refuses to overwrite an existing key file.
func SaveNew(path string, kf *KeyFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(kf, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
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

func Load(path string) (*KeyFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	// Windows does not expose POSIX permission bits; keys there rely on
	// directory ACLs, and the supervisor refuses a shared profile root.
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("key file %s is readable by group or others (mode %04o); run: chmod 600 %s", path, info.Mode().Perm(), path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var kf KeyFile
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&kf); err != nil {
		return nil, fmt.Errorf("decode key file: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("decode key file: unexpected trailing data")
	}
	if kf.Type != KeyType {
		return nil, fmt.Errorf("unsupported key type %q", kf.Type)
	}
	pub, err := kf.Public()
	if err != nil {
		return nil, err
	}
	if Address(pub) != kf.Address {
		return nil, fmt.Errorf("key file address does not match its public key")
	}
	if _, err := kf.Private(); err != nil {
		return nil, err
	}
	return &kf, nil
}

func (k *KeyFile) Public() (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(k.PublicKey)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid public key encoding")
	}
	return ed25519.PublicKey(b), nil
}

func (k *KeyFile) Private() (ed25519.PrivateKey, error) {
	b, err := base64.StdEncoding.DecodeString(k.PrivateKey)
	if err != nil || len(b) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key encoding")
	}
	return ed25519.PrivateKey(b), nil
}
