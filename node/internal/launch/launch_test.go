package launch

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func testAllocation(t *testing.T, id, kind, total string, tranches uint64) ledger.GenesisAllocation {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return ledger.GenesisAllocation{
		ID: id, Address: ledger.AddressFromPublicKey(priv.Public().(ed25519.PublicKey)),
		Total: total, Kind: kind, Tranches: tranches,
	}
}

func makeBundle(t *testing.T, homeDir, chainID string) (string, *home.Info) {
	t.Helper()
	info, err := home.Init(home.InitOptions{
		Home: homeDir, Moniker: "bootstrap", ChainID: chainID, NetworkID: chainID,
		RPCHost: "127.0.0.1", P2PHost: "127.0.0.1", RPCPort: 28657, P2PPort: 28656, ABCIPort: 28658,
	})
	if err != nil {
		t.Fatal(err)
	}
	keyRaw, err := os.ReadFile(home.New(homeDir).ValidatorKeyFile())
	if err != nil {
		t.Fatal(err)
	}
	var key struct {
		PubKey struct {
			Value string `json:"value"`
		} `json:"pub_key"`
	}
	if err := json.Unmarshal(keyRaw, &key); err != nil {
		t.Fatal(err)
	}
	if key.PubKey.Value == "" {
		t.Fatal("validator public key missing")
	}
	doc, err := genesis.Build(genesis.Options{
		ChainID: chainID, NetworkID: chainID,
		GenesisTime: time.Unix(1_800_000_000, 0).UTC(),
		Validators:  []genesis.Validator{{Name: "bootstrap", PubKeyB64: key.PubKey.Value, Power: 10}},
		Allocations: []ledger.GenesisAllocation{
			testAllocation(t, "treasury", ledger.KindLiquid, ledger.TreasuryTotal, 0),
			testAllocation(t, "founder", ledger.KindVesting, ledger.FounderTotal, ledger.FounderTranches),
			testAllocation(t, "founders", ledger.KindVesting, ledger.FoundersTotal, ledger.FoundersTranches),
			testAllocation(t, "participation", ledger.KindLocked, ledger.ParticipationTotal, 0),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	genesisPath := filepath.Join(t.TempDir(), "genesis.json")
	if err := doc.SaveAs(genesisPath); err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	for _, name := range []string{"svc-node", "cometbft"} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("test-"+name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bundleDir := t.TempDir()
	if _, err := CreateBundle(CreateOptions{
		OutDir: bundleDir, ChainID: chainID, NetworkID: chainID,
		GenesisPath: genesisPath, NodeBinary: filepath.Join(binDir, "svc-node"),
		CometBinary: filepath.Join(binDir, "cometbft"), MinValidators: 4,
		AllowSingle: true, Note: "test bootstrap",
	}); err != nil {
		t.Fatal(err)
	}
	return bundleDir, info
}

func TestBundleVerifyAndTamperRejection(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-launch-test-1")
	v, err := VerifyBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	if v.Bundle.Profile != "local-sim" || v.Digest == "" || v.Bundle.MinValidators != 4 {
		t.Fatalf("unexpected verified bundle: %+v", v)
	}
	if err := os.WriteFile(filepath.Join(bundleDir, "genesis.json"), []byte(`{"tampered":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(bundleDir); err == nil || !strings.Contains(err.Error(), "genesis sha256 mismatch") {
		t.Fatalf("tampered genesis was accepted: %v", err)
	}
}

func TestPrepareReuseHomeHandoffAndBackup(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, info := makeBundle(t, homeDir, "svc-local-launch-test-2")
	handoffPath := filepath.Join(t.TempDir(), "handoff.json")
	st, err := Prepare(PrepareOptions{
		BundleDir: bundleDir, Home: homeDir, Moniker: "bootstrap", Role: "bootstrap",
		AdvertiseHost: "127.0.0.1", P2PPort: info.P2PPort, ReuseHome: true,
		AckStartWithoutQuorum: true, HandoffOut: handoffPath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.NodeID == "" || st.ValidatorPubKey == "" || st.MinValidators != 4 || !st.BootstrapAck {
		t.Fatalf("unexpected state: %+v", st)
	}
	handoff, err := os.ReadFile(handoffPath)
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(string(handoff))
	for _, forbidden := range []string{"priv_key", "private_key", "node_key", "secret"} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("handoff leaks %q: %s", forbidden, handoff)
		}
	}
	status, err := GetStatus(homeDir)
	if err != nil {
		t.Fatal(err)
	}
	if status.QuorumReady || status.Height != 0 {
		t.Fatalf("fresh home should not be quorum-ready: %+v", status)
	}
	backup := filepath.Join(t.TempDir(), "backup.zip")
	res, err := Backup(homeDir, backup, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Files == 0 || res.ExcludedSecrets < 2 {
		t.Fatalf("backup did not exclude keys: %+v", res)
	}
	raw, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "priv_validator_key") || strings.Contains(string(raw), "node_key") {
		t.Fatal("backup includes private key names")
	}
	secretBackup := filepath.Join(t.TempDir(), "backup-secrets.zip")
	if _, err := Backup(homeDir, secretBackup, true); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		for _, path := range []string{backup, secretBackup} {
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if perm := info.Mode().Perm(); perm != 0o600 {
				t.Fatalf("backup %s mode %o, want 600", path, perm)
			}
		}
	}
}

func TestPrepareRequiresQuorumAck(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, info := makeBundle(t, homeDir, "svc-local-launch-test-3")
	if _, err := Prepare(PrepareOptions{
		BundleDir: bundleDir, Home: homeDir, Role: "bootstrap", P2PPort: info.P2PPort, ReuseHome: true,
	}); err == nil || !strings.Contains(err.Error(), "ack-start-without-quorum") {
		t.Fatalf("missing quorum acknowledgement was accepted: %v", err)
	}
}

func TestBundleSignature(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-launch-test-4")
	b, err := LoadBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := b.canonical()
	if err != nil {
		t.Fatal(err)
	}
	b.Signature = &Signature{
		KeyID: "test", PublicKey: base64.StdEncoding.EncodeToString(pub),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, raw)),
	}
	out, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundleDir, "launch-bundle.json"), out, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(bundleDir); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	b.Signature.Signature = base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	out, _ = json.MarshalIndent(b, "", "  ")
	if err := os.WriteFile(filepath.Join(bundleDir, "launch-bundle.json"), out, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(bundleDir); err == nil || !strings.Contains(err.Error(), "signature") {
		t.Fatalf("invalid signature accepted: %v", err)
	}
}

func TestCreateBundleRejectsMainnetIdentity(t *testing.T) {
	_, err := CreateBundle(CreateOptions{
		OutDir: t.TempDir(), ChainID: "svc-mainnet-1", NetworkID: "svc-mainnet-1",
		GenesisPath: "/nonexistent", NodeBinary: "/nonexistent", CometBinary: "/nonexistent", MinValidators: 4,
	})
	if err == nil || !strings.Contains(err.Error(), "local-sim only") {
		t.Fatalf("mainnet bundle create was accepted: %v", err)
	}
}

func TestMainnetTemplateFailsClosed(t *testing.T) {
	dir := t.TempDir()
	tmpl := mainnetTemplate(t)
	raw, err := json.MarshalIndent(tmpl, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mainnet-manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "genesis.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	gh, _ := FileSHA256(filepath.Join(dir, "genesis.json"))
	b := &Bundle{
		SchemaVersion: BundleSchemaVersion, Profile: "mainnet",
		ChainID: "svc-mainnet-1", NetworkID: "svc-mainnet-1",
		GenesisFile: "genesis.json", GenesisSHA256: gh, MinValidators: 4,
	}
	raw, _ = json.MarshalIndent(b, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "launch-bundle.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(dir); err == nil {
		t.Fatal("mainnet template bundle was accepted")
	}
}

func mainnetTemplate(t *testing.T) any {
	t.Helper()
	raw, err := json.Marshal(mainnetTemplateValue())
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func mainnetTemplateValue() any {
	return map[string]any{
		"schema_version": 1, "profile": "mainnet",
		"chain_id": "REQUIRED_CHAIN_ID", "network_id": "REQUIRED_NETWORK_ID",
		"genesis_time": "REQUIRED_GENESIS_TIME", "denom": "asvc", "decimals": 8,
		"max_supply":  ledger.MaxSupply,
		"allocations": []any{}, "staking": nil, "validators": []any{},
		"seeds": []string{}, "persistent_peers": []string{},
		"governance": map[string]string{"decision_id": "REQUIRED", "authority": "REQUIRED", "model": "REQUIRED"},
		"activation": map[string]string{"decision_id": "REQUIRED", "approved_at": "REQUIRED", "notes": "REQUIRED"},
	}
}

func TestBundleRejectsEscapingFilePaths(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-launch-escape-1")
	orig, err := LoadBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	writeBundle := func(b *Bundle) {
		t.Helper()
		raw, err := json.MarshalIndent(b, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bundleDir, "launch-bundle.json"), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"../outside.json", "/etc/passwd", "sub/../../outside.json"} {
		b := *orig
		b.GenesisFile = name
		writeBundle(&b)
		if _, err := VerifyBundle(bundleDir); err == nil || !strings.Contains(err.Error(), "path") {
			t.Fatalf("genesis path %q was not rejected: %v", name, err)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(bundleDir, "escape.json")); err != nil {
		t.Fatal(err)
	}
	sum, err := FileSHA256(outside)
	if err != nil {
		t.Fatal(err)
	}
	b := *orig
	b.GenesisFile = "escape.json"
	b.GenesisSHA256 = sum
	writeBundle(&b)
	if _, err := VerifyBundle(bundleDir); err == nil || !strings.Contains(err.Error(), "escapes the bundle") {
		t.Fatalf("symlink escape was not rejected: %v", err)
	}
}

func TestReleaseTrustThreshold(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-launch-trust-1")
	b, err := LoadBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := b.canonical()
	if err != nil {
		t.Fatal(err)
	}
	type key struct {
		id   string
		pub  ed25519.PublicKey
		priv ed25519.PrivateKey
	}
	var keys []key
	for i := 0; i < 2; i++ {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key{id: fmt.Sprintf("founder-%d", i+1), pub: pub, priv: priv})
	}
	trust := &ReleaseTrustSet{SchemaVersion: 1, Threshold: 2}
	for _, k := range keys {
		trust.Keys = append(trust.Keys, ReleaseKey{ID: k.id, PublicKey: base64.StdEncoding.EncodeToString(k.pub)})
	}
	for _, k := range keys {
		b.Signatures = append(b.Signatures, Signature{
			KeyID: k.id, PublicKey: base64.StdEncoding.EncodeToString(k.pub),
			Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(k.priv, raw)),
		})
	}
	signers, err := trust.Verify(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(signers) != 2 {
		t.Fatalf("expected two signers, got %v", signers)
	}

	b.Signatures = b.Signatures[:1]
	if _, err := trust.Verify(b); err == nil || !strings.Contains(err.Error(), "threshold") {
		t.Fatalf("below-threshold release accepted: %v", err)
	}

	// A duplicate signature from one trusted key counts once.
	b.Signatures = append(b.Signatures, b.Signatures[0])
	if _, err := trust.Verify(b); err == nil || !strings.Contains(err.Error(), "threshold") {
		t.Fatalf("duplicate signer satisfied a two-key threshold: %v", err)
	}

	b.Signatures = nil
	b.Signature = &Signature{
		KeyID: "outsider", PublicKey: base64.StdEncoding.EncodeToString(keys[0].pub),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(keys[0].priv, raw)),
	}
	if _, err := trust.Verify(b); err == nil || !strings.Contains(err.Error(), "threshold") {
		t.Fatalf("untrusted signer accepted: %v", err)
	}
}

func TestReleaseTrustRejectsDuplicatePublicKeys(t *testing.T) {
	canonical := base64.StdEncoding.EncodeToString(make([]byte, ed25519.PublicKeySize))
	nonCanonical := canonical[:len(canonical)-2] + "B="
	for _, tc := range []struct {
		name   string
		second string
	}{
		{"canonical", canonical},
		{"non-canonical base64", nonCanonical},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"schema_version":1,"threshold":2,"keys":[{"id":"a","public_key":%q},{"id":"b","public_key":%q}]}`, canonical, tc.second)
			if _, err := DecodeReleaseTrust(strings.NewReader(raw)); err == nil || !strings.Contains(err.Error(), "share one public key") {
				t.Fatalf("duplicate release public key was accepted: %v", err)
			}
		})
	}
}

func TestReleaseTrustVerifyCountsDistinctPublicKeys(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-launch-trust-dup-1")
	b, err := LoadBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := b.canonical()
	if err != nil {
		t.Fatal(err)
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub := priv.Public().(ed25519.PublicKey)
	encoded := base64.StdEncoding.EncodeToString(pub)
	trust := &ReleaseTrustSet{SchemaVersion: 1, Threshold: 2, Keys: []ReleaseKey{
		{ID: "a", PublicKey: encoded},
		{ID: "b", PublicKey: encoded},
	}}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, raw))
	b.Signatures = []Signature{
		{KeyID: "a", PublicKey: encoded, Signature: sig},
		{KeyID: "b", PublicKey: encoded, Signature: sig},
	}
	b.Signature = nil
	if _, err := trust.Verify(b); err == nil || !strings.Contains(err.Error(), "distinct trusted key") {
		t.Fatalf("one key under two IDs satisfied a two-key threshold: %v", err)
	}
}

func TestReleaseTrustRejectsPlaceholders(t *testing.T) {
	for _, raw := range []string{
		`{"schema_version":1,"threshold":1,"keys":[{"id":"REQUIRED_KEY","public_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}]}`,
		`{"schema_version":1,"threshold":1,"keys":[]}`,
		`{"schema_version":1,"threshold":2,"keys":[{"id":"k1","public_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}]}`,
		`{"schema_version":1,"threshold":2,"keys":[{"id":"k1","public_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="},{"id":"k2","public_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}]}`,
	} {
		if _, err := DecodeReleaseTrust(strings.NewReader(raw)); err == nil {
			t.Fatalf("invalid trust set accepted: %s", raw)
		}
	}
}

func TestMainnetBundleRequiresTrust(t *testing.T) {
	dir := t.TempDir()
	raw, err := json.MarshalIndent(mainnetTemplate(t), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mainnet-manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "genesis.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	gh, _ := FileSHA256(filepath.Join(dir, "genesis.json"))
	b := &Bundle{
		SchemaVersion: BundleSchemaVersion, Profile: "mainnet",
		ChainID: "svc-mainnet-1", NetworkID: "svc-mainnet-1",
		GenesisFile: "genesis.json", GenesisSHA256: gh, MinValidators: 4,
		Signature: &Signature{KeyID: "founder-1", Signature: base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))},
	}
	raw, _ = json.MarshalIndent(b, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "launch-bundle.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(dir); err == nil {
		t.Fatal("mainnet bundle without trust was accepted")
	}
}

func rewriteGenesis(t *testing.T, bundleDir string, mutate func(doc *cmttypes.GenesisDoc, app map[string]any)) {
	t.Helper()
	gp := filepath.Join(bundleDir, "genesis.json")
	doc, err := genesis.Load(gp)
	if err != nil {
		t.Fatal(err)
	}
	var app map[string]any
	if err := json.Unmarshal(doc.AppState, &app); err != nil {
		t.Fatal(err)
	}
	mutate(doc, app)
	raw, err := json.Marshal(app)
	if err != nil {
		t.Fatal(err)
	}
	doc.AppState = raw
	if err := doc.SaveAs(gp); err != nil {
		t.Fatal(err)
	}
	sum, err := FileSHA256(gp)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	b.GenesisSHA256 = sum
	out, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundleDir, "launch-bundle.json"), append(out, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBundleRejectsGenesisFromAnotherNetwork(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-genesis-identity-1")
	rewriteGenesis(t, bundleDir, func(doc *cmttypes.GenesisDoc, app map[string]any) {
		doc.ChainID = "svc-mainnet-1"
		app["chain_id"] = "svc-mainnet-1"
		app["network_id"] = "svc-mainnet-1"
		app["profile"] = "mainnet"
	})
	_, err := VerifyBundle(bundleDir)
	if err == nil || !strings.Contains(err.Error(), "does not match launch bundle chain_id") {
		t.Fatalf("bundle carrying a mainnet genesis was accepted: %v", err)
	}
}

func TestBundleRejectsGenesisNetworkIDMismatch(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-genesis-identity-2")
	rewriteGenesis(t, bundleDir, func(doc *cmttypes.GenesisDoc, app map[string]any) {
		app["network_id"] = "svc-local-other-network-9"
	})
	_, err := VerifyBundle(bundleDir)
	if err == nil || !strings.Contains(err.Error(), "does not match launch bundle network_id") {
		t.Fatalf("bundle with a mismatched genesis network_id was accepted: %v", err)
	}
}

func TestBundleRejectsMainnetGenesisProfile(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-genesis-identity-3")
	rewriteGenesis(t, bundleDir, func(doc *cmttypes.GenesisDoc, app map[string]any) {
		app["profile"] = "mainnet"
	})
	_, err := VerifyBundle(bundleDir)
	if err == nil || !strings.Contains(err.Error(), "must not carry a mainnet genesis") {
		t.Fatalf("local-sim bundle carrying a mainnet-profile genesis was accepted: %v", err)
	}
}

func TestBundleRejectsUnloadableGenesis(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-genesis-identity-4")
	gp := filepath.Join(bundleDir, "genesis.json")
	if err := os.WriteFile(gp, []byte(`{"chain_id":"svc-local-genesis-identity-4"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	sum, err := FileSHA256(gp)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	b.GenesisSHA256 = sum
	out, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundleDir, "launch-bundle.json"), append(out, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(bundleDir); err == nil || !strings.Contains(err.Error(), "genesis app_state") {
		t.Fatalf("bundle with an unloadable genesis was accepted: %v", err)
	}
}

func TestVerifyReportsGenesisIdentity(t *testing.T) {
	homeDir := filepath.Join(t.TempDir(), "node")
	bundleDir, _ := makeBundle(t, homeDir, "svc-local-genesis-identity-5")
	v, err := VerifyBundle(bundleDir)
	if err != nil {
		t.Fatal(err)
	}
	if v.GenesisChainID != v.Bundle.ChainID || v.GenesisNetworkID != v.Bundle.NetworkID {
		t.Fatalf("verified bundle reported genesis identity %s/%s for bundle %s/%s",
			v.GenesisChainID, v.GenesisNetworkID, v.Bundle.ChainID, v.Bundle.NetworkID)
	}
}

func TestShippedLaunchBundleTemplateStaysAPlaceholder(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "config", "mainnet-launch-bundle.template.json"))
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var b Bundle
	if err := dec.Decode(&b); err != nil {
		t.Fatalf("shipped launch bundle template is not a valid bundle document: %v", err)
	}
	placeholders := map[string]string{
		"chain_id":            b.ChainID,
		"network_id":          b.NetworkID,
		"genesis_sha256":      b.GenesisSHA256,
		"node_binary_sha256":  b.NodeBinarySHA256,
		"comet_binary_sha256": b.CometBinarySHA256,
		"bootstrap.note":      b.Bootstrap.Note,
	}
	if b.Signature != nil {
		placeholders["signature.key_id"] = b.Signature.KeyID
		placeholders["signature.public_key"] = b.Signature.PublicKey
		placeholders["signature.signature"] = b.Signature.Signature
	}
	for name, value := range placeholders {
		if !strings.HasPrefix(value, "REQUIRED") {
			t.Errorf("shipped template %s must stay a REQUIRED placeholder, got %q", name, value)
		}
	}
	if b.Profile != "mainnet" {
		t.Errorf("shipped template profile must be mainnet, got %q", b.Profile)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "launch-bundle.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(dir); err == nil {
		t.Fatal("shipped launch bundle template verified as a real bundle")
	}
}
