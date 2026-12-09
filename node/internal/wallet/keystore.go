// Package wallet implements the canonical SVC account address lifecycle:
// local ed25519 key generation, address derivation, encrypted-at-rest
// keystores, import/export of public data, backup/restore and network binding.
//
// It never contacts a network, never prints private key material, and never
// creates mainnet wallets in this build. The canonical address is
// "svc" + lowercase hex of SHA-256(ed25519 public key)[:20], matching the
// ledger and node key tooling.
package wallet

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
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
	"strings"
	"time"

	"golang.org/x/crypto/scrypt"
)

const (
	KeystoreType    = "svc-wallet-keystore"
	KeystoreVersion = 1
	AddressPrefix   = "svc"
	AddressHexLen   = 40

	NetworkTestnet = "testnet"
	NetworkMainnet = "mainnet"

	scryptN      = 32768
	scryptR      = 8
	scryptP      = 1
	scryptKeyLen = 32
	saltLen      = 16
	nonceLen     = 12
	minPassLen   = 8
)

// ErrMainnetDisabled is returned for any attempt to create or import a
// mainnet wallet. Mainnet remains fail-closed until founder authorization.
var ErrMainnetDisabled = fmt.Errorf("mainnet wallets are disabled: mainnet is not active and requires explicit founder authorization")

// Network identifies the intended network for a keystore. Addresses are
// protocol-level and network-independent; the keystore binding prevents
// accidental use of a key on the wrong network.
type Network string

func ParseNetwork(s string) (Network, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case NetworkTestnet:
		return NetworkTestnet, nil
	case NetworkMainnet:
		return NetworkMainnet, ErrMainnetDisabled
	default:
		return "", fmt.Errorf("unknown network %q (supported: testnet)", s)
	}
}

// ValidateChainIDForNetwork enforces the private/disposable testnet boundary.
// Public testnet and mainnet chain IDs are not accepted by this build.
func ValidateChainIDForNetwork(n Network, chainID string) error {
	if n == NetworkMainnet {
		return ErrMainnetDisabled
	}
	if strings.TrimSpace(chainID) == "" {
		return fmt.Errorf("chain_id is required")
	}
	if strings.Contains(strings.ToLower(chainID), "mainnet") {
		return fmt.Errorf("chain_id %q contains mainnet; refusing to create a testnet wallet bound to a mainnet identity", chainID)
	}
	if !strings.HasPrefix(chainID, "svc-local-") {
		return fmt.Errorf("chain_id %q is not a private/disposable testnet chain; this build accepts only svc-local-* until public testnet parameters are approved", chainID)
	}
	return nil
}

// PublicInfo is safe to display, log and export. It contains no private key.
type PublicInfo struct {
	Type      string `json:"type"`
	Version   int    `json:"version"`
	Network   string `json:"network"`
	ChainID   string `json:"chain_id"`
	Address   string `json:"address"`
	PublicKey string `json:"public_key"`
	CreatedAt string `json:"created_at"`
}

type KDFParams struct {
	N    int    `json:"n"`
	R    int    `json:"r"`
	P    int    `json:"p"`
	Salt string `json:"salt"`
}

type Crypto struct {
	Cipher     string    `json:"cipher"`
	KDF        string    `json:"kdf"`
	KDFParams  KDFParams `json:"kdf_params"`
	Nonce      string    `json:"nonce"`
	Ciphertext string    `json:"ciphertext"`
}

// Keystore is the encrypted on-disk format. The private key is only present as
// AES-256-GCM ciphertext; all public fields are authenticated as AAD.
type Keystore struct {
	Type      string `json:"type"`
	Version   int    `json:"version"`
	Network   string `json:"network"`
	ChainID   string `json:"chain_id"`
	Address   string `json:"address"`
	PublicKey string `json:"public_key"`
	CreatedAt string `json:"created_at"`
	Crypto    Crypto `json:"crypto"`
}

// Address derives the canonical SVC address from an ed25519 public key.
func Address(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return AddressPrefix + hex.EncodeToString(h[:20])
}

// ValidAddress reports whether s is a canonical SVC address.
func ValidAddress(s string) bool {
	if len(s) != len(AddressPrefix)+AddressHexLen || !strings.HasPrefix(s, AddressPrefix) {
		return false
	}
	for _, c := range s[len(AddressPrefix):] {
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func validatePassphrase(passphrase []byte) error {
	if len(passphrase) < minPassLen {
		return fmt.Errorf("passphrase must be at least %d bytes", minPassLen)
	}
	return nil
}

func deriveKey(passphrase, salt []byte, n, r, p int) ([]byte, error) {
	return scrypt.Key(passphrase, salt, n, r, p, scryptKeyLen)
}

func aad(k *Keystore) []byte {
	return []byte(fmt.Sprintf("%s|%d|%s|%s|%s|%s", k.Type, k.Version, k.Network, k.ChainID, k.Address, k.PublicKey))
}

// Create generates a new ed25519 key locally and returns an encrypted
// keystore. The caller must persist it with SaveNew and keep the passphrase
// separate from the file.
func Create(network Network, chainID string, passphrase []byte) (*Keystore, error) {
	if network == NetworkMainnet {
		return nil, ErrMainnetDisabled
	}
	if err := ValidateChainIDForNetwork(network, chainID); err != nil {
		return nil, err
	}
	if err := validatePassphrase(passphrase); err != nil {
		return nil, err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return fromPrivateKey(pub, priv, network, chainID, passphrase, time.Now().UTC())
}

// FromPrivateKey wraps an existing ed25519 private key in a new encrypted
// keystore. It is used for importing legacy SVC key files.
func FromPrivateKey(priv ed25519.PrivateKey, network Network, chainID string, passphrase []byte) (*Keystore, error) {
	if network == NetworkMainnet {
		return nil, ErrMainnetDisabled
	}
	if err := ValidateChainIDForNetwork(network, chainID); err != nil {
		return nil, err
	}
	if err := validatePassphrase(passphrase); err != nil {
		return nil, err
	}
	if len(priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("private key must be %d bytes", ed25519.PrivateKeySize)
	}
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("private key is not ed25519")
	}
	return fromPrivateKey(pub, priv, network, chainID, passphrase, time.Now().UTC())
}

func fromPrivateKey(pub ed25519.PublicKey, priv ed25519.PrivateKey, network Network, chainID string, passphrase []byte, created time.Time) (*Keystore, error) {
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	nonce := make([]byte, nonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	key, err := deriveKey(passphrase, salt, scryptN, scryptR, scryptP)
	if err != nil {
		return nil, err
	}
	k := &Keystore{
		Type:      KeystoreType,
		Version:   KeystoreVersion,
		Network:   string(network),
		ChainID:   chainID,
		Address:   Address(pub),
		PublicKey: base64.StdEncoding.EncodeToString(pub),
		CreatedAt: created.Format(time.RFC3339),
		Crypto: Crypto{
			Cipher: "aes-256-gcm",
			KDF:    "scrypt",
			KDFParams: KDFParams{
				N: scryptN, R: scryptR, P: scryptP,
				Salt: base64.StdEncoding.EncodeToString(salt),
			},
			Nonce: base64.StdEncoding.EncodeToString(nonce),
		},
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ct := gcm.Seal(nil, nonce, priv, aad(k))
	k.Crypto.Ciphertext = base64.StdEncoding.EncodeToString(ct)
	return k, nil
}

// Decrypt verifies the public fields, network binding and passphrase, then
// returns the private key. It never logs the key.
func (k *Keystore) Decrypt(passphrase []byte, expectedNetwork Network, expectedChainID string) (ed25519.PrivateKey, error) {
	if err := k.ValidatePublic(); err != nil {
		return nil, err
	}
	if expectedNetwork != "" && k.Network != string(expectedNetwork) {
		return nil, fmt.Errorf("keystore network %q does not match requested network %q", k.Network, expectedNetwork)
	}
	if expectedChainID != "" && k.ChainID != expectedChainID {
		return nil, fmt.Errorf("keystore chain_id %q does not match requested chain_id %q", k.ChainID, expectedChainID)
	}
	if err := validatePassphrase(passphrase); err != nil {
		return nil, err
	}
	salt, err := base64.StdEncoding.DecodeString(k.Crypto.KDFParams.Salt)
	if err != nil || len(salt) != saltLen {
		return nil, fmt.Errorf("keystore salt is invalid")
	}
	nonce, err := base64.StdEncoding.DecodeString(k.Crypto.Nonce)
	if err != nil || len(nonce) != nonceLen {
		return nil, fmt.Errorf("keystore nonce is invalid")
	}
	ct, err := base64.StdEncoding.DecodeString(k.Crypto.Ciphertext)
	if err != nil || len(ct) == 0 {
		return nil, fmt.Errorf("keystore ciphertext is invalid")
	}
	key, err := deriveKey(passphrase, salt, k.Crypto.KDFParams.N, k.Crypto.KDFParams.R, k.Crypto.KDFParams.P)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, ct, aad(k))
	if err != nil {
		return nil, fmt.Errorf("cannot decrypt keystore: wrong passphrase or tampered file")
	}
	if len(plain) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("decrypted key has invalid length")
	}
	priv := ed25519.PrivateKey(plain)
	derived := ed25519.NewKeyFromSeed(priv[:ed25519.SeedSize])
	if !bytes.Equal(derived, priv) {
		return nil, fmt.Errorf("decrypted private key is internally inconsistent")
	}
	pub, err := k.Public()
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(priv.Public().(ed25519.PublicKey), pub) {
		return nil, fmt.Errorf("decrypted private key does not match the public key")
	}
	return priv, nil
}

func (k *Keystore) Public() (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(k.PublicKey)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public_key is not a base64 ed25519 public key")
	}
	return ed25519.PublicKey(b), nil
}

// ValidatePublic checks the unencrypted structure without requiring a
// passphrase. It is safe for display and backup operations.
func (k *Keystore) ValidatePublic() error {
	if k == nil {
		return fmt.Errorf("keystore is nil")
	}
	if k.Type != KeystoreType {
		return fmt.Errorf("unsupported keystore type %q", k.Type)
	}
	if k.Version != KeystoreVersion {
		return fmt.Errorf("unsupported keystore version %d", k.Version)
	}
	n, err := ParseNetwork(k.Network)
	if err != nil {
		return err
	}
	if k.Network != string(n) {
		return fmt.Errorf("keystore network %q must be lowercase %q", k.Network, n)
	}
	if err := ValidateChainIDForNetwork(n, k.ChainID); err != nil {
		return err
	}
	pub, err := k.Public()
	if err != nil {
		return err
	}
	if Address(pub) != k.Address {
		return fmt.Errorf("keystore address does not match its public key")
	}
	if !ValidAddress(k.Address) {
		return fmt.Errorf("keystore address is not canonical")
	}
	if k.Crypto.Cipher != "aes-256-gcm" || k.Crypto.KDF != "scrypt" {
		return fmt.Errorf("unsupported keystore crypto")
	}
	if k.Crypto.KDFParams.N != scryptN || k.Crypto.KDFParams.R != scryptR || k.Crypto.KDFParams.P != scryptP {
		return fmt.Errorf("unsupported scrypt parameters (n=%d r=%d p=%d)", k.Crypto.KDFParams.N, k.Crypto.KDFParams.R, k.Crypto.KDFParams.P)
	}
	if _, err := time.Parse(time.RFC3339, k.CreatedAt); err != nil {
		return fmt.Errorf("keystore created_at is invalid")
	}
	return nil
}

func (k *Keystore) PublicInfo() PublicInfo {
	return PublicInfo{
		Type: k.Type, Version: k.Version, Network: k.Network, ChainID: k.ChainID,
		Address: k.Address, PublicKey: k.PublicKey, CreatedAt: k.CreatedAt,
	}
}

// SaveNew writes the keystore with 0600 permissions and refuses to overwrite.
func SaveNew(path string, k *Keystore) error {
	if err := k.ValidatePublic(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(k, "", "  ")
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
		return err
	}
	return f.Close()
}

// Load reads and structurally validates a keystore file. It does not decrypt.
func Load(path string) (*Keystore, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("keystore %s is readable by group or others (mode %04o); run: chmod 600 %s", path, info.Mode().Perm(), path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var k Keystore
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&k); err != nil {
		return nil, fmt.Errorf("decode keystore: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("decode keystore: unexpected trailing data")
	}
	if err := k.ValidatePublic(); err != nil {
		return nil, err
	}
	return &k, nil
}

// CopyEncrypted copies a validated encrypted keystore to a new path without
// decrypting it. This is the safe backup/restore path.
func CopyEncrypted(src, dst string) error {
	if _, err := Load(src); err != nil {
		return err
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(dst)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	// Re-load the destination to ensure the copy is complete and valid.
	if _, err := Load(dst); err != nil {
		return fmt.Errorf("backup verification failed: %w", err)
	}
	return nil
}
