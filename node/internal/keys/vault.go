package keys

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/crypto/scrypt"
)

const (
	VaultVersion = 1
	vaultKDF     = "scrypt"
	vaultCipher  = "aes-256-gcm"
	vaultN       = 32768
	vaultR       = 8
	vaultP       = 1
)

// Vault is an encrypted-at-rest container for a CometBFT validator key file.
// It authenticates its own metadata as additional data, so changing the KDF
// parameters, salt or nonce invalidates decryption.
type Vault struct {
	Version    int    `json:"version"`
	KDF        string `json:"kdf"`
	N          int    `json:"n"`
	R          int    `json:"r"`
	P          int    `json:"p"`
	Salt       string `json:"salt"`
	Cipher     string `json:"cipher"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

// EncryptFile encrypts plainPath into a new vaultPath. It never overwrites an
// existing vault, verifies the ciphertext by decrypting it in memory, and
// leaves plainPath untouched.
func EncryptFile(plainPath, vaultPath string, passphrase []byte) error {
	if len(passphrase) < 12 {
		return fmt.Errorf("passphrase must be at least 12 bytes")
	}
	plain, err := os.ReadFile(plainPath)
	if err != nil {
		return fmt.Errorf("read validator key: %w", err)
	}
	defer zero(plain)

	salt := make([]byte, 16)
	nonce := make([]byte, 12)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	key, err := scrypt.Key(passphrase, salt, vaultN, vaultR, vaultP, 32)
	if err != nil {
		return err
	}
	defer zero(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	v := Vault{
		Version: VaultVersion, KDF: vaultKDF, N: vaultN, R: vaultR, P: vaultP,
		Salt: base64.StdEncoding.EncodeToString(salt), Cipher: vaultCipher,
		Nonce: base64.StdEncoding.EncodeToString(nonce),
	}
	ct := gcm.Seal(nil, nonce, plain, v.aad())
	v.Ciphertext = base64.StdEncoding.EncodeToString(ct)
	doc, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	doc = append(doc, '\n')
	if err := writeNewFile(vaultPath, doc, 0o600); err != nil {
		return fmt.Errorf("write vault: %w", err)
	}
	got, err := decryptVault(doc, passphrase)
	if err != nil || !bytes.Equal(got, plain) {
		_ = os.Remove(vaultPath)
		return fmt.Errorf("vault verification failed")
	}
	zero(got)
	return nil
}

// DecryptFile decrypts vaultPath into a new outPath with mode 0600. It refuses
// to overwrite an existing file.
func DecryptFile(vaultPath, outPath string, passphrase []byte) error {
	doc, err := os.ReadFile(vaultPath)
	if err != nil {
		return fmt.Errorf("read vault: %w", err)
	}
	plain, err := decryptVault(doc, passphrase)
	if err != nil {
		return err
	}
	defer zero(plain)
	if err := writeNewFile(outPath, plain, 0o600); err != nil {
		return fmt.Errorf("write decrypted key: %w", err)
	}
	return nil
}

// OpenVault decrypts a vault into memory. The caller must zero the result.
func OpenVault(vaultPath string, passphrase []byte) ([]byte, error) {
	doc, err := os.ReadFile(vaultPath)
	if err != nil {
		return nil, fmt.Errorf("read vault: %w", err)
	}
	return decryptVault(doc, passphrase)
}

// RequirePlaintextIfVault fails when a vault exists and the plaintext key is
// absent. CometBFT would otherwise generate a new validator key silently.
func RequirePlaintextIfVault(vaultPath, plainPath string) error {
	if _, err := os.Stat(vaultPath); err != nil {
		return nil
	}
	if _, err := os.Stat(plainPath); err == nil {
		return nil
	}
	return fmt.Errorf("validator key is encrypted at rest; run validator-key decrypt before start")
}

func decryptVault(doc, passphrase []byte) ([]byte, error) {
	var v Vault
	if err := json.Unmarshal(doc, &v); err != nil {
		return nil, fmt.Errorf("parse vault: %w", err)
	}
	if v.Version != VaultVersion || v.KDF != vaultKDF || v.Cipher != vaultCipher ||
		v.N != vaultN || v.R != vaultR || v.P != vaultP {
		return nil, fmt.Errorf("unsupported vault parameters")
	}
	salt, err := base64.StdEncoding.DecodeString(v.Salt)
	if err != nil || len(salt) != 16 {
		return nil, fmt.Errorf("invalid vault salt")
	}
	nonce, err := base64.StdEncoding.DecodeString(v.Nonce)
	if err != nil || len(nonce) != 12 {
		return nil, fmt.Errorf("invalid vault nonce")
	}
	ct, err := base64.StdEncoding.DecodeString(v.Ciphertext)
	if err != nil || len(ct) < 16 {
		return nil, fmt.Errorf("invalid vault ciphertext")
	}
	key, err := scrypt.Key(passphrase, salt, v.N, v.R, v.P, 32)
	if err != nil {
		return nil, err
	}
	defer zero(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, ct, v.aad())
	if err != nil {
		return nil, fmt.Errorf("decrypt vault: wrong passphrase or corrupted file")
	}
	return plain, nil
}

func (v Vault) aad() []byte {
	return []byte(fmt.Sprintf("svc-validator-vault|%d|%s|%d|%d|%d|%s|%s|%s",
		v.Version, v.KDF, v.N, v.R, v.P, v.Salt, v.Cipher, v.Nonce))
}

func writeNewFile(path string, data []byte, mode os.FileMode) error {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to write through symlink %s", path)
		}
		return fmt.Errorf("%s already exists", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return err
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, mode); err != nil {
			os.Remove(path)
			return err
		}
	}
	return nil
}

func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
