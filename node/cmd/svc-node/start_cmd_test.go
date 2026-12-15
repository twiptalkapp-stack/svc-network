package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
	"github.com/twiptalkapp-stack/svc-network/node/internal/mainnet"
)

func testSeed(n byte) ed25519.PrivateKey {
	b := make([]byte, ed25519.SeedSize)
	for i := range b {
		b[i] = n
	}
	return ed25519.NewKeyFromSeed(b)
}

func testAddress(n byte) string {
	return ledger.AddressFromPublicKey(testSeed(n).Public().(ed25519.PublicKey))
}

func writeMainnetHome(t *testing.T) (string, *mainnet.Manifest) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "mainnet")
	info, err := home.Init(home.InitOptions{
		Home: dir, Profile: "mainnet", Moniker: "mainnet-test",
		ChainID: "svc-mainnet-start-test-1", NetworkID: "svc-mainnet-start-test",
		RemoteSigner: "tcp://127.0.0.1:26659", P2PHost: "203.0.113.10",
		RPCPort: 27657, P2PPort: 27656, ABCIPort: 27658,
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Profile != "mainnet" {
		t.Fatalf("profile = %s", info.Profile)
	}
	consensusPub := base64.StdEncoding.EncodeToString(testSeed(2).Public().(ed25519.PublicKey))
	treasury := testAddress(1)
	params := ledger.StakingParams{
		Enabled: true, MinSelfBond: "100000000", MinDelegation: "10000000",
		MaxValidators: 1, MinCommissionBps: 100, MaxCommissionBps: 2000,
		EpochBlocks: 1, UnbondingSeconds: 100, PowerScale: "100000000",
		SlashDoubleSignBps: 500, SlashDowntimeBps: 1, JailSeconds: 50,
		DowntimeWindowBlocks: 10, MaxDowntimeBlocks: 2,
		SlashDestination: ledger.SlashDestinationBurn, EvidenceMaxAgeSeconds: 50,
	}
	m := &mainnet.Manifest{
		SchemaVersion: mainnet.SchemaVersion,
		Profile:       "mainnet",
		ChainID:       "svc-mainnet-start-test-1",
		NetworkID:     "svc-mainnet-start-test",
		GenesisTime:   "2030-01-01T00:00:00Z",
		Denom:         ledger.Denom, Decimals: ledger.Decimals, MaxSupply: ledger.MaxSupply,
		Allocations: []ledger.GenesisAllocation{
			{ID: "treasury", Address: treasury, Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
			{ID: "founder", Address: testAddress(3), Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches, IntervalSeconds: ledger.MonthSeconds, StartTime: 1893456000},
			{ID: "founders", Address: testAddress(4), Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches, IntervalSeconds: ledger.MonthSeconds, StartTime: 1893456000},
			{ID: "participation", Address: testAddress(5), Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
		},
		Staking: &ledger.StakingGenesis{Params: params, Validators: []ledger.GenesisValidator{{
			Operator: treasury, ConsensusPubKey: consensusPub, Moniker: "validator-1",
			CommissionBps: 500, SelfBond: "100000000",
		}}},
		Validators: []mainnet.Validator{{
			Name: "validator-1", Operator: treasury, ConsensusPubKey: consensusPub,
			Signer: mainnet.Signer{Mode: "remote", Endpoint: "https://signer.example.com", ExternalWatermark: true},
		}},
		Seeds:      []string{"0123456789abcdef0123456789abcdef01234567@seed1.example.com:26656"},
		FeePolicy:  &ledger.FeePolicy{MinFee: "1000", Destination: ledger.FeeDestinationTreasury},
		Governance: mainnet.Governance{DecisionID: "D-GOV-001", Authority: "founder council", Model: "approved multi-sig"},
		Activation: mainnet.Activation{DecisionID: "D-ACT-001", ApprovedAt: "2029-12-01T00:00:00Z", Notes: "test"},
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	paths := home.New(dir)
	if err := os.WriteFile(filepath.Join(paths.ConfigDir(), "mainnet-manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := mainnet.WriteGenesis(m, paths.GenesisFile()); err != nil {
		t.Fatal(err)
	}
	return dir, m
}

func TestInitMainnetDefaultCommitTimeout(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mainnet")
	if err := cmdInit([]string{
		"--home", dir, "--profile", "mainnet",
		"--chain-id", "svc-mainnet-init-test-1", "--network-id", "svc-mainnet-init-test",
		"--remote-signer", "tcp://127.0.0.1:26659", "--p2p-host", "203.0.113.10",
		"--rpc-port", "28657", "--p2p-port", "28656", "--abci-port", "28658",
	}); err != nil {
		t.Fatal(err)
	}
	cfg, err := os.ReadFile(home.New(dir).ConfigFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), `timeout_commit = "1s"`) {
		t.Fatalf("mainnet default commit timeout is not 1s:\n%s", cfg)
	}
}

func TestLoadStartInputsMainnetSuccess(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := loadStartInputs(dir, true, digest)
	if err != nil {
		t.Fatal(err)
	}
	if inputs.meta.Profile != "mainnet" || inputs.genesisSHA == "" || inputs.doc.ChainID == "" {
		t.Fatalf("unexpected inputs: %+v", inputs)
	}
}

func TestLoadStartInputsMainnetRequiresAck(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, _ := mainnet.Digest(m)
	if _, err := loadStartInputs(dir, false, digest); err == nil || !strings.Contains(err.Error(), "ack-mainnet") {
		t.Fatalf("missing ack: %v", err)
	}
}

func TestLoadStartInputsMainnetRequiresPinnedDigest(t *testing.T) {
	dir, _ := writeMainnetHome(t)
	if _, err := loadStartInputs(dir, true, ""); err == nil || !strings.Contains(err.Error(), "manifest-digest") {
		t.Fatalf("missing digest: %v", err)
	}
	if _, err := loadStartInputs(dir, true, strings.Repeat("0", 64)); err == nil || !strings.Contains(err.Error(), "does not match pinned") {
		t.Fatalf("wrong digest: %v", err)
	}
}

func TestLoadStartInputsRejectsTamperedSidecar(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, _ := mainnet.Digest(m)
	paths := home.New(dir)
	if err := os.WriteFile(paths.GenesisFile()+".sha256", []byte("00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadStartInputs(dir, true, digest); err == nil || !strings.Contains(err.Error(), "sidecar") {
		t.Fatalf("tampered sidecar: %v", err)
	}
}

func TestLoadStartInputsRejectsLocalValidatorKey(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, _ := mainnet.Digest(m)
	paths := home.New(dir)
	if err := os.WriteFile(paths.ValidatorKeyFile(), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadStartInputs(dir, true, digest); err == nil || !strings.Contains(err.Error(), "local validator key") {
		t.Fatalf("local validator key: %v", err)
	}
}

func TestLoadStartInputsRejectsManifestIdentityMismatch(t *testing.T) {
	dir, m := writeMainnetHome(t)
	m.ChainID = "svc-mainnet-other-1"
	raw, _ := json.MarshalIndent(m, "", "  ")
	paths := home.New(dir)
	if err := os.WriteFile(filepath.Join(paths.ConfigDir(), "mainnet-manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	digest, _ := mainnet.Digest(m)
	if _, err := loadStartInputs(dir, true, digest); err == nil || !strings.Contains(err.Error(), "identity") {
		t.Fatalf("manifest identity mismatch: %v", err)
	}
}

func TestLoadStartInputsRejectsMalformedRemoteSigner(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, _ := mainnet.Digest(m)
	meta, err := home.LoadMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	meta.RemoteSigner = "http://127.0.0.1:26659"
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(home.New(dir).MetaFile(), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadStartInputs(dir, true, digest); err == nil || !strings.Contains(err.Error(), "remote signer address must use tcp:// or unix://") {
		t.Fatalf("malformed remote signer: %v", err)
	}
}

func TestMainnetBuildGenesisCommand(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, _ := mainnet.Digest(m)
	manifestPath := filepath.Join(home.New(dir).ConfigDir(), "mainnet-manifest.json")
	out := filepath.Join(t.TempDir(), "genesis.json")
	if err := cmdMainnetBuildGenesis([]string{"--manifest", manifestPath, "--out", out, "--manifest-digest", digest}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out + ".sha256"); err != nil {
		t.Fatal(err)
	}
	if err := cmdMainnetBuildGenesis([]string{"--manifest", manifestPath, "--out", out, "--manifest-digest", digest}); err == nil {
		t.Fatal("existing output was overwritten without --force")
	}
	if err := cmdMainnetBuildGenesis([]string{"--manifest", manifestPath, "--out", out, "--force", "--manifest-digest", digest}); err != nil {
		t.Fatal(err)
	}
	if err := cmdMainnetBuildGenesis([]string{"--manifest", manifestPath, "--out", filepath.Join(t.TempDir(), "other.json")}); err == nil {
		t.Fatal("build-genesis accepted a missing pinned digest")
	}
}

func TestABCIRequiresMainnetGates(t *testing.T) {
	dir, _ := writeMainnetHome(t)
	if err := cmdABCI([]string{"--home", dir}); err == nil || !strings.Contains(err.Error(), "ack-mainnet") {
		t.Fatalf("abci without ack: %v", err)
	}
	if err := cmdABCI([]string{"--home", dir, "--ack-mainnet"}); err == nil || !strings.Contains(err.Error(), "manifest-digest") {
		t.Fatalf("abci without digest: %v", err)
	}
}

func TestLoadStartInputsEnforcesSupervisorChainPin(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SVC_CHAIN_ID", "svc-testnet-1")
	if _, err := loadStartInputs(dir, true, digest); err == nil || !strings.Contains(err.Error(), "SVC_CHAIN_ID") {
		t.Fatalf("wrong SVC_CHAIN_ID was accepted: %v", err)
	}
}

func TestLoadStartInputsEnforcesSupervisorGenesisPin(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SVC_GENESIS_SHA256", strings.Repeat("0", 64))
	if _, err := loadStartInputs(dir, true, digest); err == nil || !strings.Contains(err.Error(), "SVC_GENESIS_SHA256") {
		t.Fatalf("wrong SVC_GENESIS_SHA256 was accepted: %v", err)
	}
}

func TestLoadStartInputsAcceptsMatchingSupervisorPins(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := loadStartInputs(dir, true, digest)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SVC_CHAIN_ID", inputs.meta.ChainID)
	t.Setenv("SVC_GENESIS_SHA256", strings.ToUpper(inputs.genesisSHA))
	if _, err := loadStartInputs(dir, true, digest); err != nil {
		t.Fatalf("matching pins were rejected: %v", err)
	}
}

func TestStartCheckOnlyPassesWithoutStarting(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"}); err != nil {
		t.Fatalf("check-only start failed: %v", err)
	}
	if _, err := os.Stat(home.New(dir).AppStateFile()); !os.IsNotExist(err) {
		t.Fatalf("check-only start created app state: %v", err)
	}
}

func TestStartCheckOnlyKeepsTheMainnetGates(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmdStart([]string{"--home", dir, "--manifest-digest", digest, "--check-only"}); err == nil || !strings.Contains(err.Error(), "ack-mainnet") {
		t.Fatalf("check-only start skipped the mainnet ack: %v", err)
	}
	if err := cmdStart([]string{"--home", dir, "--ack-mainnet", "--check-only"}); err == nil || !strings.Contains(err.Error(), "manifest-digest") {
		t.Fatalf("check-only start skipped the manifest digest: %v", err)
	}
	if err := cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", strings.Repeat("0", 64), "--check-only"}); err == nil || !strings.Contains(err.Error(), "does not match pinned") {
		t.Fatalf("check-only start accepted a wrong digest: %v", err)
	}
}

func TestABCICheckOnlyPassesWithoutStarting(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmdABCI([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"}); err != nil {
		t.Fatalf("check-only abci failed: %v", err)
	}
	if _, err := os.Stat(home.New(dir).AppStateFile()); !os.IsNotExist(err) {
		t.Fatalf("check-only abci created app state: %v", err)
	}
}

func writeAppState(t *testing.T, dir string, mutate func(*ledger.State)) {
	t.Helper()
	paths := home.New(dir)
	doc, err := genesis.Load(paths.GenesisFile())
	if err != nil {
		t.Fatal(err)
	}
	gs, err := genesis.AppState(doc)
	if err != nil {
		t.Fatal(err)
	}
	st, err := ledger.NewState(gs)
	if err != nil {
		t.Fatal(err)
	}
	if mutate != nil {
		mutate(st)
	}
	if err := st.Save(paths.AppStateFile()); err != nil {
		t.Fatal(err)
	}
}

func TestStartAcceptsAppStateFromTheSameChain(t *testing.T) {
	dir, m := writeMainnetHome(t)
	writeAppState(t, dir, nil)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"}); err != nil {
		t.Fatalf("matching app state rejected: %v", err)
	}
}

func TestStartRejectsForeignAppState(t *testing.T) {
	for name, mutate := range map[string]func(*ledger.State){
		"chain_id":   func(st *ledger.State) { st.ChainID = "svc-mainnet-other-1" },
		"network_id": func(st *ledger.State) { st.NetworkID = "svc-mainnet-other" },
	} {
		t.Run(name, func(t *testing.T) {
			dir, m := writeMainnetHome(t)
			writeAppState(t, dir, mutate)
			digest, err := mainnet.Digest(m)
			if err != nil {
				t.Fatal(err)
			}
			err = cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"})
			if err == nil || !strings.Contains(err.Error(), "app state belongs to") {
				t.Fatalf("foreign app state accepted: %v", err)
			}
		})
	}
}

func TestStartRejectsUnreadableAppState(t *testing.T) {
	dir, m := writeMainnetHome(t)
	if err := os.WriteFile(home.New(dir).AppStateFile(), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	err = cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"})
	if err == nil || !strings.Contains(err.Error(), "app state") {
		t.Fatalf("unreadable app state accepted: %v", err)
	}
}

func TestStartRefusesARaisedMainnetMempoolLimit(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := home.New(dir).ConfigFile()
	original, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	raised := strings.Replace(string(original), "max_txs_bytes = 8388608", "max_txs_bytes = 1073741824", 1)
	if raised == string(original) {
		t.Fatalf("config.toml has no 8 MiB mempool.max_txs_bytes to raise:\n%s", original)
	}
	if err := os.WriteFile(cfgPath, []byte(raised), 0o600); err != nil {
		t.Fatal(err)
	}
	err = cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"})
	if err == nil || !strings.Contains(err.Error(), "mempool.max_txs_bytes") {
		t.Fatalf("check-only start accepted a 1 GiB mainnet mempool: %v", err)
	}
	if err := os.WriteFile(cfgPath, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"}); err != nil {
		t.Fatalf("restored config was rejected: %v", err)
	}
}

func TestStartRefusesAMainnetCommitTimeoutBelowTheFloor(t *testing.T) {
	dir, m := writeMainnetHome(t)
	digest, err := mainnet.Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := home.New(dir).ConfigFile()
	original, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	lowered := strings.Replace(string(original), `timeout_commit = "1s"`, `timeout_commit = "500ms"`, 1)
	if lowered == string(original) {
		t.Fatalf("config.toml has no 1s commit timeout to lower:\n%s", original)
	}
	if err := os.WriteFile(cfgPath, []byte(lowered), 0o600); err != nil {
		t.Fatal(err)
	}
	err = cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"})
	if err == nil || !strings.Contains(err.Error(), "below the 1s floor") {
		t.Fatalf("check-only start accepted a 500ms mainnet commit timeout: %v", err)
	}
	if err := os.WriteFile(cfgPath, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdStart([]string{"--home", dir, "--ack-mainnet", "--manifest-digest", digest, "--check-only"}); err != nil {
		t.Fatalf("restored config was rejected: %v", err)
	}
}
