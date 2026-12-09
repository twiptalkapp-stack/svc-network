package wallet

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
)

const (
	testChain = "svc-local-wallet-test-1"
	testPass  = "correct horse battery staple"
)

func TestCanonicalAddress(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	addr := Address(pub)
	if !ValidAddress(addr) {
		t.Fatalf("address %q is not canonical", addr)
	}
	if len(addr) != 43 || !strings.HasPrefix(addr, "svc") {
		t.Fatalf("unexpected address shape %q", addr)
	}
	if got := keys.Address(pub); got != addr {
		t.Fatalf("wallet and node address derivation disagree: %s != %s", addr, got)
	}
}

func TestCreateDecryptAndNetworkBinding(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	if err := k.ValidatePublic(); err != nil {
		t.Fatal(err)
	}
	priv, err := k.Decrypt([]byte(testPass), NetworkTestnet, testChain)
	if err != nil {
		t.Fatal(err)
	}
	pub := priv.Public().(ed25519.PublicKey)
	if Address(pub) != k.Address {
		t.Fatal("decrypted key does not match address")
	}
	if _, err := k.Decrypt([]byte("wrong passphrase"), NetworkTestnet, testChain); err == nil {
		t.Fatal("wrong passphrase was accepted")
	}
	if _, err := k.Decrypt([]byte(testPass), NetworkTestnet, "svc-local-other-1"); err == nil {
		t.Fatal("wrong chain binding was accepted")
	}
	if _, err := k.Decrypt([]byte(testPass), NetworkMainnet, testChain); err == nil {
		t.Fatal("wrong network binding was accepted")
	}
	if _, err := Create(NetworkMainnet, testChain, []byte(testPass)); err == nil {
		t.Fatal("mainnet wallet creation was accepted")
	}
	if _, err := Create(NetworkTestnet, "svc-testnet-1", []byte(testPass)); err == nil {
		t.Fatal("public testnet chain ID was accepted")
	}
	if _, err := Create(NetworkTestnet, "svc-local-mainnet-lookalike-1", []byte(testPass)); err == nil {
		t.Fatal("mainnet-lookalike chain ID was accepted")
	}
}

func TestTamperDetection(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	// Tampering with a public field breaks AAD authentication.
	bad := *k
	bad.ChainID = "svc-local-tampered-1"
	if _, err := bad.Decrypt([]byte(testPass), "", ""); err == nil {
		t.Fatal("tampered chain_id was accepted")
	}
	// Tampering with the ciphertext fails GCM authentication.
	bad2 := *k
	ct, _ := base64.StdEncoding.DecodeString(bad2.Crypto.Ciphertext)
	ct[0] ^= 0xff
	bad2.Crypto.Ciphertext = base64.StdEncoding.EncodeToString(ct)
	if _, err := bad2.Decrypt([]byte(testPass), "", ""); err == nil {
		t.Fatal("tampered ciphertext was accepted")
	}
	// A mismatched address is rejected before decryption.
	bad3 := *k
	bad3.Address = "svc" + strings.Repeat("0", 40)
	if err := bad3.ValidatePublic(); err == nil {
		t.Fatal("mismatched address was accepted")
	}
}

func TestSaveLoadPermissionsAndNoOverwrite(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := SaveNew(path, k); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("keystore mode %04o, want 0600", info.Mode().Perm())
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Address != k.Address {
		t.Fatal("loaded address changed")
	}
	if err := SaveNew(path, k); err == nil {
		t.Fatal("overwriting an existing keystore was allowed")
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("group-readable keystore was accepted")
		}
	}
}

func TestImportLegacyKeyFile(t *testing.T) {
	legacy, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}
	priv, err := legacy.Private()
	if err != nil {
		t.Fatal(err)
	}
	k, err := FromPrivateKey(priv, NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	if k.Address != legacy.Address {
		t.Fatalf("imported address %s != legacy %s", k.Address, legacy.Address)
	}
	got, err := k.Decrypt([]byte(testPass), NetworkTestnet, testChain)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(priv) {
		t.Fatal("imported private key differs")
	}
}

func TestBackupRestore(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "wallet.json")
	dst := filepath.Join(dir, "backup.json")
	if err := SaveNew(src, k); err != nil {
		t.Fatal(err)
	}
	if err := CopyEncrypted(src, dst); err != nil {
		t.Fatal(err)
	}
	restored, err := Load(dst)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Address != k.Address {
		t.Fatal("backup changed the address")
	}
	if _, err := restored.Decrypt([]byte(testPass), NetworkTestnet, testChain); err != nil {
		t.Fatal(err)
	}
	if err := CopyEncrypted(src, dst); err == nil {
		t.Fatal("backup overwrote an existing file")
	}
}

func TestNoPrivateKeyInSerializedKeystore(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	priv, err := k.Decrypt([]byte(testPass), NetworkTestnet, testChain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(k)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), base64.StdEncoding.EncodeToString(priv)) {
		t.Fatal("serialized keystore contains the private key")
	}
	if strings.Contains(string(b), "private_key") {
		t.Fatal("serialized keystore exposes a private_key field")
	}
	info, _ := json.Marshal(k.PublicInfo())
	if strings.Contains(string(info), base64.StdEncoding.EncodeToString(priv)) {
		t.Fatal("public info contains the private key")
	}
}

func TestKeystoreRejectsWeakScryptAndBadVersion(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	bad := *k
	bad.Version = 99
	if err := bad.ValidatePublic(); err == nil {
		t.Fatal("unsupported version was accepted")
	}
	weak := *k
	weak.Crypto.KDFParams.N = 1024
	if err := weak.ValidatePublic(); err == nil {
		t.Fatal("weak scrypt parameters were accepted")
	}
}

func TestStatusStates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wallet.json")
	if st := Inspect(path, NetworkTestnet, testChain); st.State != StateEmpty {
		t.Fatalf("missing file state %s", st.State)
	}
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveNew(path, k); err != nil {
		t.Fatal(err)
	}
	if st := Inspect(path, NetworkTestnet, testChain); st.State != StateLocked {
		t.Fatalf("valid file state %s", st.State)
	}
	if st := Inspect(path, NetworkTestnet, "svc-local-other-1"); st.State != StateWrongNetwork {
		t.Fatalf("wrong chain state %s", st.State)
	}
	if st := Unlock(path, []byte("wrong passphrase"), NetworkTestnet, testChain); st.State != StateLocked {
		t.Fatalf("wrong passphrase state %s", st.State)
	}
	if st := Unlock(path, []byte(testPass), NetworkTestnet, testChain); st.State != StateReady {
		t.Fatalf("unlock state %s", st.State)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if st := Inspect(path, NetworkTestnet, testChain); st.State != StateCorrupt {
		t.Fatalf("corrupt file state %s", st.State)
	}
}

func TestRejectsNonCanonicalScryptParams(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		mut  func(*Keystore)
	}{
		{"n", func(k *Keystore) { k.Crypto.KDFParams.N = 65536 }},
		{"r", func(k *Keystore) { k.Crypto.KDFParams.R = 9 }},
		{"p", func(k *Keystore) { k.Crypto.KDFParams.P = 2 }},
	} {
		bad := *k
		tc.mut(&bad)
		if err := bad.ValidatePublic(); err == nil {
			t.Fatalf("%s: non-canonical scrypt parameters were accepted", tc.name)
		}
	}
}

func TestRejectsUppercaseNetwork(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	bad := *k
	bad.Network = "Testnet"
	if err := bad.ValidatePublic(); err == nil {
		t.Fatal("uppercase network was accepted")
	}
}

func TestShortPassphraseRejected(t *testing.T) {
	if _, err := Create(NetworkTestnet, testChain, []byte("short")); err == nil {
		t.Fatal("short passphrase was accepted")
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FromPrivateKey(priv, NetworkTestnet, testChain, []byte("short")); err == nil {
		t.Fatal("short import passphrase was accepted")
	}
	if _, err := FromPrivateKey(ed25519.PrivateKey([]byte("short")), NetworkTestnet, testChain, []byte(testPass)); err == nil {
		t.Fatal("malformed private key was accepted")
	}
}

func TestAddressValidationIsStrict(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	addr := Address(pub)
	if !ValidAddress(addr) {
		t.Fatal("canonical address was rejected")
	}
	if ValidAddress(strings.ToUpper(addr)) {
		t.Fatal("uppercase address was accepted")
	}
	if ValidAddress(addr + "0") {
		t.Fatal("overlong address was accepted")
	}
	if ValidAddress("svc" + strings.Repeat("g", 40)) {
		t.Fatal("non-hex address was accepted")
	}
}

func TestLoadRejectsUnknownFieldAndTrailingData(t *testing.T) {
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := SaveNew(path, k); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["unexpected"] = true
	b, _ := json.Marshal(m)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("unknown field was accepted")
	}
	if err := os.WriteFile(path, append(raw, []byte(" trailing")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("trailing data was accepted")
	}
}

func TestCopyEncryptedRejectsCorruptSource(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "bad.json")
	dst := filepath.Join(dir, "copy.json")
	if err := os.WriteFile(src, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CopyEncrypted(src, dst); err == nil {
		t.Fatal("corrupt source was copied")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("destination was created for a corrupt source")
	}
}

func TestUnlockRejectsWrongBinding(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wallet.json")
	k, err := Create(NetworkTestnet, testChain, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveNew(path, k); err != nil {
		t.Fatal(err)
	}
	if st := Unlock(path, []byte(testPass), NetworkTestnet, "svc-local-other-1"); st.State != StateWrongNetwork {
		t.Fatalf("wrong chain unlock state %s", st.State)
	}
	if st := Unlock(path, []byte(testPass), NetworkMainnet, testChain); st.State != StateWrongNetwork {
		t.Fatalf("wrong network unlock state %s", st.State)
	}
}
