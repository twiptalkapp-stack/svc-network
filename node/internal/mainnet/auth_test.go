package mainnet

import (
	"bytes"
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
