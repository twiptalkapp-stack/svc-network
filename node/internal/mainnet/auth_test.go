package mainnet

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"testing"
)

func TestAuthorizationStatementMatchesSignedMessage(t *testing.T) {
	m := testManifest()
	digest, statement, err := AuthorizationStatement(m)
	if err != nil {
		t.Fatal(err)
	}
	wantDigest, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if digest != wantDigest {
		t.Fatalf("statement digest %q != manifest digest %q", digest, wantDigest)
	}
	if !bytes.Equal(statement, AuthorizationMessage(wantDigest)) {
		t.Fatalf("statement is not the verification message: %q", statement)
	}
	if got := string(statement); got != "svc-mainnet-authorization-v1\n"+wantDigest {
		t.Fatalf("statement has extra bytes: %q", got)
	}
}

func TestAuthorizationStatementIsStableAndIgnoresAttachedAuthorization(t *testing.T) {
	m := testManifest()
	_, first, err := AuthorizationStatement(m)
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := AuthorizationStatement(m)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("statement is not stable across calls")
	}

	signed := testManifest()
	signed.Authorization = &Authorization{
		DecisionID: signed.Activation.DecisionID,
		Signatures: []Signature{{KeyID: "founder-1", Signature: testPubKey(0x11)}},
	}
	_, withAuthorization, err := AuthorizationStatement(signed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, withAuthorization) {
		t.Fatal("attached authorization changed the statement")
	}

	changed := testManifest()
	changed.Activation.Notes = "different approval notes"
	_, mutated, err := AuthorizationStatement(changed)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, mutated) {
		t.Fatal("manifest change did not change the statement")
	}
}

func TestAuthorizationStatementFailsClosed(t *testing.T) {
	if _, _, err := AuthorizationStatement(nil); err == nil {
		t.Fatal("nil manifest produced a statement")
	}
	if _, _, err := AuthorizationStatement(Template()); err == nil {
		t.Fatal("placeholder template produced a statement")
	}
}

func founderKey(i int) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte(fmt.Sprintf("report-founder-%d", i)))
	return ed25519.NewKeyFromSeed(seed[:])
}

func reportTrustSet(n int, threshold int) (*TrustSet, []ed25519.PrivateKey) {
	trust := &TrustSet{Threshold: threshold}
	keys := make([]ed25519.PrivateKey, n)
	for i := 0; i < n; i++ {
		keys[i] = founderKey(i)
		pub := keys[i].Public().(ed25519.PublicKey)
		trust.Keys = append(trust.Keys, TrustedKey{ID: fmt.Sprintf("f%d", i), PublicKey: base64.StdEncoding.EncodeToString(pub)})
	}
	return trust, keys
}

func signReport(m *Manifest, keyID string, key ed25519.PrivateKey) Signature {
	digest, err := Digest(m)
	if err != nil {
		panic(err)
	}
	return Signature{KeyID: keyID, Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, AuthorizationMessage(digest)))}
}

func TestVerifyAuthorizationReportListsSigners(t *testing.T) {
	m := testManifest()
	trust, keys := reportTrustSet(3, 2)
	m.Authorization = &Authorization{
		DecisionID: m.Activation.DecisionID,
		Signatures: []Signature{
			signReport(m, "f0", keys[0]),
			signReport(m, "f1", keys[1]),
			signReport(m, "stranger", founderKey(9)),
			{KeyID: "f2", Signature: base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))},
		},
	}

	report, err := VerifyAuthorizationReport(m, trust)
	if err != nil {
		t.Fatal(err)
	}
	if report.Threshold != 2 || report.ValidKeys != 2 {
		t.Fatalf("report counts: %+v", report)
	}
	if fmt.Sprint(report.VerifiedKeyIDs) != "[f0 f1]" {
		t.Fatalf("verified key ids: %v", report.VerifiedKeyIDs)
	}
	if fmt.Sprint(report.UnknownKeyIDs) != "[stranger]" {
		t.Fatalf("unknown key ids: %v", report.UnknownKeyIDs)
	}
	if fmt.Sprint(report.InvalidSignatureIDs) != "[f2]" {
		t.Fatalf("invalid signature ids: %v", report.InvalidSignatureIDs)
	}
	wantDigest, err := Digest(m)
	if err != nil {
		t.Fatal(err)
	}
	if report.Digest != wantDigest || report.DecisionID != m.Activation.DecisionID {
		t.Fatalf("report identity: %+v", report)
	}
}

func TestVerifyAuthorizationReportReturnsEvidenceBelowThreshold(t *testing.T) {
	m := testManifest()
	trust, keys := reportTrustSet(3, 2)
	m.Authorization = &Authorization{DecisionID: m.Activation.DecisionID, Signatures: []Signature{signReport(m, "f0", keys[0])}}

	report, err := VerifyAuthorizationReport(m, trust)
	if err == nil {
		t.Fatal("one signature satisfied a threshold of two")
	}
	if report == nil || report.ValidKeys != 1 || fmt.Sprint(report.VerifiedKeyIDs) != "[f0]" {
		t.Fatalf("report did not record the shortfall: %+v", report)
	}
}

func TestVerifyAuthorizationReportRejectsMissingEnvelope(t *testing.T) {
	trust, _ := reportTrustSet(1, 1)
	report, err := VerifyAuthorizationReport(testManifest(), trust)
	if err == nil {
		t.Fatal("manifest without an authorization envelope passed")
	}
	if report != nil {
		t.Fatalf("report produced without an envelope: %+v", report)
	}
}
