package mainnet

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func testAddr(n byte) string {
	b := make([]byte, 20)
	for i := range b {
		b[i] = n
	}
	return "svc" + hex.EncodeToString(b)
}

func testPubKey(n byte) string {
	b := make([]byte, 32)
	for i := range b {
		b[i] = n
	}
	return base64.StdEncoding.EncodeToString(b)
}

func testManifest() *Manifest {
	validators := []Validator{{
		Name:            "validator-1",
		Operator:        testAddr(1),
		ConsensusPubKey: testPubKey(0x40),
		Signer:          Signer{Mode: "remote", Endpoint: "https://signer-1.example.com", ExternalWatermark: true},
	}}
	return &Manifest{
		SchemaVersion: SchemaVersion,
		Profile:       "mainnet",
		ChainID:       "svc-mainnet-candidate-1",
		NetworkID:     "svc-mainnet-candidate",
		GenesisTime:   "2030-01-01T00:00:00Z",
		Denom:         ledger.Denom,
		Decimals:      ledger.Decimals,
		MaxSupply:     ledger.MaxSupply,
		Allocations: []ledger.GenesisAllocation{
			{ID: "treasury", Address: testAddr(1), Total: ledger.TreasuryTotal, Kind: ledger.KindLiquid},
			{ID: "founder", Address: testAddr(2), Total: ledger.FounderTotal, Kind: ledger.KindVesting, Tranches: ledger.FounderTranches, IntervalSeconds: ledger.MonthSeconds, StartTime: 1893456000},
			{ID: "founders", Address: testAddr(3), Total: ledger.FoundersTotal, Kind: ledger.KindVesting, Tranches: ledger.FoundersTranches, IntervalSeconds: ledger.MonthSeconds, StartTime: 1893456000},
			{ID: "participation", Address: testAddr(4), Total: ledger.ParticipationTotal, Kind: ledger.KindLocked},
		},
		Staking: &ledger.StakingGenesis{
			Params: ledger.StakingParams{
				Enabled:               true,
				MinSelfBond:           "100000000",
				MinDelegation:         "10000000",
				MaxValidators:         1,
				MinCommissionBps:      100,
				MaxCommissionBps:      2000,
				EpochBlocks:           1,
				UnbondingSeconds:      100,
				PowerScale:            "100000000",
				SlashDoubleSignBps:    500,
				SlashDowntimeBps:      1,
				JailSeconds:           50,
				DowntimeWindowBlocks:  10,
				MaxDowntimeBlocks:     2,
				SlashDestination:      ledger.SlashDestinationBurn,
				EvidenceMaxAgeSeconds: 50,
			},
			Validators: []ledger.GenesisValidator{{
				Operator:        testAddr(1),
				ConsensusPubKey: testPubKey(0x40),
				Moniker:         "validator-1",
				CommissionBps:   500,
				SelfBond:        "100000000",
			}},
		},
		Validators: validators,
		FeePolicy:  &ledger.FeePolicy{MinFee: "1000", Destination: ledger.FeeDestinationTreasury},
		Seeds: []string{
			"0123456789abcdef0123456789abcdef01234567@seed1.example.com:26656",
			"89abcdef0123456789abcdef0123456789abcdef@seed2.example.com:26656",
		},
		Governance: Governance{DecisionID: "D-GOV-001", Authority: "founder council", Model: "approved multi-sig"},
		Activation: Activation{DecisionID: "D-ACT-001", ApprovedAt: "2029-12-01T00:00:00Z", Notes: "founder approval for candidate rehearsal"},
	}
}

func TestTemplateFailsClosed(t *testing.T) {
	if err := Validate(Template()); err == nil {
		t.Fatal("placeholder template passed validation")
	}
}

func TestValidateAcceptsCompleteCandidate(t *testing.T) {
	m := testManifest()
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
}

func TestValidateGenesisDocRejectsAllocationDrift(t *testing.T) {
	m := testManifest()
	gs := ledger.GenesisState{
		SchemaVersion: ledger.SchemaVersion,
		Profile:       "mainnet",
		ChainID:       m.ChainID,
		NetworkID:     m.NetworkID,
		Denom:         m.Denom,
		Decimals:      m.Decimals,
		MaxSupply:     m.MaxSupply,
		GenesisTime:   1893456000,
		Allocations:   append([]ledger.GenesisAllocation(nil), m.Allocations...),
		Staking:       m.Staking,
	}
	gs.Allocations[1].Address = testAddr(9)
	app, err := json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	doc := &cmttypes.GenesisDoc{
		ChainID:       m.ChainID,
		GenesisTime:   time.Unix(1893456000, 0).UTC(),
		InitialHeight: 1,
		AppState:      app,
	}
	if err := ValidateGenesisDoc(m, doc); err == nil || !strings.Contains(err.Error(), "allocations") {
		t.Fatalf("allocation drift accepted: %v", err)
	}
}

func TestValidateGenesisDocRejectsTrailingAppState(t *testing.T) {
	m := testManifest()
	gs := ledger.GenesisState{
		SchemaVersion: ledger.SchemaVersion,
		Profile:       "mainnet",
		ChainID:       m.ChainID,
		NetworkID:     m.NetworkID,
		Denom:         m.Denom,
		Decimals:      m.Decimals,
		MaxSupply:     m.MaxSupply,
		GenesisTime:   1893456000,
		Staking:       m.Staking,
	}
	app, err := json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	app = append(app, []byte(`{}`)...)
	doc := &cmttypes.GenesisDoc{
		ChainID:       m.ChainID,
		GenesisTime:   time.Unix(1893456000, 0).UTC(),
		InitialHeight: 1,
		AppState:      app,
	}
	if err := ValidateGenesisDoc(m, doc); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("trailing genesis app_state data was accepted: %v", err)
	}
}

func TestValidateRejectsPlaceholders(t *testing.T) {
	m := testManifest()
	m.ChainID = "REQUIRED_MAINNET_CHAIN_ID"
	if err := Validate(m); err == nil {
		t.Fatal("placeholder chain ID was accepted")
	}
	m = testManifest()
	m.Validators[0].Signer.Endpoint = "REQUIRED_SIGNER_ENDPOINT"
	if err := Validate(m); err == nil {
		t.Fatal("placeholder signer endpoint was accepted")
	}
	m = testManifest()
	m.Activation.Notes = "TBD"
	if err := Validate(m); err == nil {
		t.Fatal("placeholder activation note was accepted")
	}
}

func TestValidateRejectsDevnetIdentity(t *testing.T) {
	for _, id := range []string{"svc-local-mainnet-1", "svc-testnet-1"} {
		m := testManifest()
		m.ChainID = id
		if err := Validate(m); err == nil {
			t.Fatalf("chain ID %q was accepted", id)
		}
	}
}

func TestValidateRejectsApprovalAfterGenesis(t *testing.T) {
	m := testManifest()
	m.Activation.ApprovedAt = "2030-01-02T00:00:00Z"
	if err := Validate(m); err == nil {
		t.Fatal("approval dated after genesis was accepted")
	}
}

func TestAssessFlagsApprovalInTheFuture(t *testing.T) {
	m := testManifest()
	r, err := Assess(m, time.Date(2029, 6, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(r.Blockers, "\n"), "approved_at is in the future") {
		t.Fatalf("future approval was not reported: %v", r.Blockers)
	}
}

func TestValidateRejectsDevnetLikeIdentity(t *testing.T) {
	for _, id := range []string{"svc-local-mainnet", "SVC-LOCAL-MAINNET", "svc-devnet-1", "svc-testnet-network"} {
		m := testManifest()
		m.NetworkID = id
		if err := Validate(m); err == nil {
			t.Fatalf("network ID %q was accepted", id)
		}
		m = testManifest()
		m.ChainID = id
		if err := Validate(m); err == nil {
			t.Fatalf("chain ID %q was accepted", id)
		}
	}
}

func TestValidateRejectsNonBuildableVestingInterval(t *testing.T) {
	m := testManifest()
	m.Allocations[1].IntervalSeconds = int64(31 * 24 * 60 * 60)
	m.Allocations[2].IntervalSeconds = int64(31 * 24 * 60 * 60)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "30-day") {
		t.Fatalf("non-buildable production interval was accepted: %v", err)
	}
}

func TestValidateRejectsNonMonthlyVestingInterval(t *testing.T) {
	for _, interval := range []int64{1, 24 * 60 * 60, 27 * 24 * 60 * 60, 28 * 24 * 60 * 60, 31 * 24 * 60 * 60, 32 * 24 * 60 * 60} {
		m := testManifest()
		m.Allocations[1].IntervalSeconds = interval
		m.Allocations[2].IntervalSeconds = interval
		if err := Validate(m); err == nil {
			t.Fatalf("non-buildable vesting interval %d seconds was accepted", interval)
		}
	}
	m := testManifest()
	m.Allocations[1].IntervalSeconds = ledger.MonthSeconds
	m.Allocations[2].IntervalSeconds = ledger.MonthSeconds
	if err := Validate(m); err != nil {
		t.Fatalf("30-day vesting interval was rejected: %v", err)
	}
}

func TestValidateRejectsFileSigner(t *testing.T) {
	m := testManifest()
	m.Validators[0].Signer.Mode = "file"
	if err := Validate(m); err == nil {
		t.Fatal("file signer was accepted for mainnet")
	}
}

func TestValidateRejectsDuplicateKeysAndOperators(t *testing.T) {
	m := testManifest()
	m.Staking.Params.MaxValidators = 2
	m.Validators = append(m.Validators, Validator{
		Name:            "validator-2",
		Operator:        testAddr(2),
		ConsensusPubKey: testPubKey(0x40),
		Signer:          Signer{Mode: "remote", Endpoint: "https://signer-2.example.com", ExternalWatermark: true},
	})
	m.Staking.Validators = append(m.Staking.Validators, ledger.GenesisValidator{
		Operator: testAddr(2), ConsensusPubKey: testPubKey(0x40), Moniker: "validator-2", CommissionBps: 500, SelfBond: "100000000",
	})
	// Call the inner validator directly: testAddr(2) has no liquid genesis
	// allocation, so the public Validate path would stop at self-bond funding
	// before reaching the duplicate-key gate.
	if err := validateValidators(m); err == nil || !strings.Contains(err.Error(), "validators[1] reuses a consensus public key") {
		t.Fatalf("duplicate consensus key was accepted: %v", err)
	}
	m = testManifest()
	m.Staking.Params.MaxValidators = 2
	m.Validators = append(m.Validators, Validator{
		Name:            "validator-2",
		Operator:        testAddr(1),
		ConsensusPubKey: testPubKey(0x41),
		Signer:          Signer{Mode: "remote", Endpoint: "https://signer-2.example.com", ExternalWatermark: true},
	})
	m.Staking.Validators = append(m.Staking.Validators, ledger.GenesisValidator{
		Operator: testAddr(1), ConsensusPubKey: testPubKey(0x41), Moniker: "validator-2", CommissionBps: 500, SelfBond: "100000000",
	})
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "reuses operator") {
		t.Fatalf("duplicate operator was accepted: %v", err)
	}
}

func TestValidateRejectsNonCanonicalDuplicateConsensusKey(t *testing.T) {
	m := testManifest()
	m.Staking.Params.MaxValidators = 2
	canonical := base64.StdEncoding.EncodeToString(make([]byte, ed25519.PublicKeySize))
	nonCanonical := canonical[:len(canonical)-2] + "B="
	m.Validators[0].ConsensusPubKey = canonical
	m.Staking.Validators[0].ConsensusPubKey = canonical
	m.Validators = append(m.Validators, Validator{
		Name:            "validator-2",
		Operator:        testAddr(1),
		ConsensusPubKey: nonCanonical,
		Signer:          Signer{Mode: "remote", Endpoint: "https://signer-2.example.com", ExternalWatermark: true},
	})
	m.Staking.Validators = append(m.Staking.Validators, ledger.GenesisValidator{
		Operator: testAddr(1), ConsensusPubKey: nonCanonical, Moniker: "validator-2", CommissionBps: 500, SelfBond: "100000000",
	})
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "reuses a consensus public key") {
		t.Fatalf("non-canonical duplicate consensus key was accepted: %v", err)
	}
}

func TestValidateGenesisValidatorsRejectsDuplicateAddress(t *testing.T) {
	m := testManifest()
	m.Staking = &ledger.StakingGenesis{
		Params: ledger.StakingParams{Enabled: true, PowerScale: "1"},
		Validators: []ledger.GenesisValidator{
			{Operator: testAddr(0x10), ConsensusPubKey: testPubKey(0x40), Moniker: "v1", SelfBond: "1"},
			{Operator: testAddr(0x11), ConsensusPubKey: testPubKey(0x41), Moniker: "v2", SelfBond: "1"},
		},
	}
	cons, err := ledger.ConsensusAddressFromB64(testPubKey(0x40))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(cons)
	if err != nil {
		t.Fatal(err)
	}
	doc := &cmttypes.GenesisDoc{Validators: []cmttypes.GenesisValidator{
		{Address: raw, Power: 1},
		{Address: raw, Power: 1},
	}}
	if err := validateGenesisValidators(m, doc); err == nil || !strings.Contains(err.Error(), "duplicated") {
		t.Fatalf("duplicate genesis validator address was accepted: %v", err)
	}
}

func TestValidateRejectsLoopbackPeer(t *testing.T) {
	m := testManifest()
	m.Seeds = []string{"0123456789abcdef0123456789abcdef01234567@127.0.0.1:26656"}
	if err := Validate(m); err == nil {
		t.Fatal("loopback seed was accepted for mainnet")
	}
}

func TestValidateRejectsAllLoopbackAndUnspecifiedPeerForms(t *testing.T) {
	bad := []string{
		"0123456789abcdef0123456789abcdef01234567@127.0.0.1:26656",
		"0123456789abcdef0123456789abcdef01234567@127.0.0.2:26656",
		"0123456789abcdef0123456789abcdef01234567@localhost:26656",
		"0123456789abcdef0123456789abcdef01234567@LocalHost:26656",
		"0123456789abcdef0123456789abcdef01234567@[::1]:26656",
		"0123456789abcdef0123456789abcdef01234567@[::]:26656",
		"0123456789abcdef0123456789abcdef01234567@[::ffff:127.0.0.1]:26656",
		"0123456789abcdef0123456789abcdef01234567@0.0.0.0:26656",
	}
	for _, peer := range bad {
		m := testManifest()
		m.Seeds = []string{peer}
		if err := Validate(m); err == nil {
			t.Fatalf("loopback or unspecified peer %q was accepted", peer)
		}
	}
	for _, peer := range []string{
		"0123456789abcdef0123456789abcdef01234567@192.0.2.1:26656",
		"0123456789abcdef0123456789abcdef01234567@seed.example.com:26656",
	} {
		m := testManifest()
		m.Seeds = []string{peer}
		if err := Validate(m); err != nil {
			t.Fatalf("public peer %q was rejected: %v", peer, err)
		}
	}
}

func TestValidateRejectsModifiedEconomics(t *testing.T) {
	m := testManifest()
	m.Allocations[0].Total = "1"
	if err := Validate(m); err == nil {
		t.Fatal("modified treasury total was accepted")
	}
	m = testManifest()
	m.Allocations[1].Tranches = 12
	if err := Validate(m); err == nil {
		t.Fatal("modified founder tranche count was accepted")
	}
	m = testManifest()
	m.Allocations[1].IntervalSeconds = 0
	if err := Validate(m); err == nil {
		t.Fatal("zero vesting interval was accepted")
	}
}

func TestValidateRequiresStakingGenesis(t *testing.T) {
	m := testManifest()
	m.Staking = nil
	if err := Validate(m); err == nil {
		t.Fatal("missing staking genesis was accepted")
	}
}

func TestAssessRecordsExternalGates(t *testing.T) {
	m := testManifest()
	r, err := Assess(m, time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if r.OK {
		t.Fatal("candidate with no authorization or physical test was reported OK")
	}
	joined := strings.Join(r.Blockers, "\n")
	for _, want := range []string{"fewer than four validators", "no signed founder authorization", "independent security review"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing blocker %q in %v", want, r.Blockers)
		}
	}
	if r.AllocationSum != ledger.MaxSupply {
		t.Fatalf("allocation sum %s, want %s", r.AllocationSum, ledger.MaxSupply)
	}
}

func TestAssessWithVerifiedAuthorizationDropsUnverifiedBlocker(t *testing.T) {
	m := testManifest()
	m.Authorization = &Authorization{DecisionID: m.Activation.DecisionID}
	r, err := AssessWithAuthorization(m, time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC), true)
	if err != nil {
		t.Fatal(err)
	}
	if !r.AuthorizationVerified {
		t.Fatal("report did not record verified authorization")
	}
	joined := strings.Join(r.Blockers, "\n")
	if strings.Contains(joined, "were not verified") {
		t.Fatalf("verified authorization was still reported as unverified: %v", r.Blockers)
	}
	if r.OK {
		t.Fatal("external gates must still keep the manifest non-activatable")
	}
}

func TestDigestIsDeterministicAndIgnoresAuthorization(t *testing.T) {
	m := testManifest()
	a, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("digest is not deterministic")
	}
	m.Authorization = &Authorization{DecisionID: m.Activation.DecisionID}
	c, _ := Digest(m)
	if a != c {
		t.Fatal("authorization changed the manifest digest")
	}
	m.ChainID = "svc-mainnet-candidate-2"
	d, _ := Digest(m)
	if a == d {
		t.Fatal("digest did not change with the manifest")
	}
}

func TestVerifyAuthorizationThreshold(t *testing.T) {
	m := testManifest()
	digest, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	msg := AuthorizationMessage(digest)
	keys := make([]ed25519.PrivateKey, 3)
	trust := &TrustSet{Threshold: 2}
	for i := range keys {
		seed := sha256.Sum256([]byte(fmt.Sprintf("founder-%d", i)))
		keys[i] = ed25519.NewKeyFromSeed(seed[:])
		pub := keys[i].Public().(ed25519.PublicKey)
		trust.Keys = append(trust.Keys, TrustedKey{ID: fmt.Sprintf("f%d", i), PublicKey: base64.StdEncoding.EncodeToString(pub)})
	}
	m.Authorization = &Authorization{DecisionID: m.Activation.DecisionID, Signatures: []Signature{
		{KeyID: "f0", Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(keys[0], msg))},
		{KeyID: "f1", Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(keys[1], msg))},
	}}
	if err := VerifyAuthorization(m, trust); err != nil {
		t.Fatal(err)
	}
	// A duplicate signature from one key does not satisfy a threshold of two.
	m.Authorization.Signatures[1] = m.Authorization.Signatures[0]
	if err := VerifyAuthorization(m, trust); err == nil {
		t.Fatal("duplicate signature satisfied the threshold")
	}
	// Tampering after signing invalidates the authorization.
	m.Authorization.Signatures[1] = Signature{KeyID: "f1", Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(keys[1], msg))}
	m.ChainID = "svc-mainnet-candidate-2"
	if err := VerifyAuthorization(m, trust); err == nil {
		t.Fatal("authorization survived a manifest change")
	}
}

func TestDecodeTrustSetRejectsDuplicatePublicKeys(t *testing.T) {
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
			raw := fmt.Sprintf(`{"threshold":2,"keys":[{"id":"a","public_key":%q},{"id":"b","public_key":%q}]}`, canonical, tc.second)
			if _, err := DecodeTrustSet(strings.NewReader(raw)); err == nil || !strings.Contains(err.Error(), "share one public key") {
				t.Fatalf("duplicate trust public key was accepted: %v", err)
			}
		})
	}
}

func TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs(t *testing.T) {
	m := testManifest()
	digest, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	msg := AuthorizationMessage(digest)
	seed := sha256.Sum256([]byte("one-founder-key"))
	priv := ed25519.NewKeyFromSeed(seed[:])
	pub := priv.Public().(ed25519.PublicKey)
	encoded := base64.StdEncoding.EncodeToString(pub)
	trust := &TrustSet{Threshold: 2, Keys: []TrustedKey{
		{ID: "f0", PublicKey: encoded},
		{ID: "f1", PublicKey: encoded},
	}}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, msg))
	m.Authorization = &Authorization{DecisionID: m.Activation.DecisionID, Signatures: []Signature{
		{KeyID: "f0", Signature: sig},
		{KeyID: "f1", Signature: sig},
	}}
	if err := VerifyAuthorization(m, trust); err == nil || !strings.Contains(err.Error(), "distinct founder keys") {
		t.Fatalf("one key under two IDs satisfied a two-key threshold: %v", err)
	}
}

func TestDecodeRejectsUnknownFieldsAndTrailingData(t *testing.T) {
	m := testManifest()
	b, _ := json.Marshal(m)
	b = append(b[:len(b)-1], []byte(`,"unexpected":true}`)...)
	if _, err := Decode(strings.NewReader(string(b))); err == nil {
		t.Fatal("unknown field was accepted")
	}
	if _, err := Decode(strings.NewReader(string(mustJSON(t, m)) + `{}`)); err == nil {
		t.Fatal("trailing data was accepted")
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestValidateRequiresExternalWatermark(t *testing.T) {
	m := testManifest()
	m.Validators[0].Signer.ExternalWatermark = false
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "external_watermark") {
		t.Fatalf("signer without external watermark accepted: %v", err)
	}
}

func TestValidateRemoteSignerPolicy(t *testing.T) {
	for _, endpoint := range []string{
		"http://signer.example.com",
		"https://127.0.0.1:8443",
		"https://localhost:8443",
		"https://user:pass@signer.example.com",
	} {
		m := testManifest()
		m.Validators[0].Signer.Endpoint = endpoint
		if err := Validate(m); err == nil {
			t.Fatalf("unsafe remote signer endpoint %q accepted", endpoint)
		}
	}
	m := testManifest()
	m.Validators[0].Signer.Mode = "hsm"
	m.Validators[0].Signer.Endpoint = "pkcs11:token=svc-1"
	if err := Validate(m); err != nil {
		t.Fatalf("valid HSM signer rejected: %v", err)
	}
	m.Validators[0].Signer.Command = "relative/helper"
	if err := Validate(m); err == nil {
		t.Fatal("relative HSM command accepted")
	}
}
