package lightclient

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/checkpoint"
)

func trustPolicyFor(t *testing.T, cp checkpoint.Checkpoint, threshold int) (Policy, map[string]string, []ed25519.PrivateKey) {
	t.Helper()
	trusted := map[string]string{}
	privs := make([]ed25519.PrivateKey, threshold)
	for i := 0; i < threshold; i++ {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		privs[i] = priv
		trusted["publisher-"+string(rune('a'+i))] = base64.StdEncoding.EncodeToString(pub)
	}
	pol := Policy{
		ChainID:            cp.ChainID,
		TrustingPeriod:     24 * time.Hour,
		TrustNumerator:     1,
		TrustDenominator:   3,
		CheckpointSHA256:   strings.Repeat("ab", 32),
		MaxClockDrift:      10 * time.Second,
		MaxHeaders:         100,
		CheckpointMaxAge:   7 * 24 * time.Hour,
		TrustedPublishers:  trusted,
		PublisherThreshold: threshold,
	}
	return pol, trusted, privs
}

func TestVerifyRejectsStaleCheckpointBeforeFetching(t *testing.T) {
	cp := testCheckpoint(t)
	pol, _, _ := trustPolicyFor(t, cp, 1)
	created, _ := time.Parse(time.RFC3339, cp.CreatedAt)
	_, err := Verify(context.Background(), stubProvider{chainID: pol.ChainID, err: errors.New("must not fetch")}, cp, pol, Options{}, created.Add(8*24*time.Hour))
	if err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale checkpoint was not rejected: %v", err)
	}
}

func TestVerifyRejectsFutureCheckpointBeforeFetching(t *testing.T) {
	cp := testCheckpoint(t)
	pol, _, _ := trustPolicyFor(t, cp, 1)
	created, _ := time.Parse(time.RFC3339, cp.CreatedAt)
	_, err := Verify(context.Background(), stubProvider{chainID: pol.ChainID, err: errors.New("must not fetch")}, cp, pol, Options{}, created.Add(-time.Hour))
	if err == nil || !strings.Contains(err.Error(), "future") {
		t.Fatalf("future checkpoint was not rejected: %v", err)
	}
}

func TestVerifyRejectsInvalidPublisherSignatureBeforeFetching(t *testing.T) {
	cp := testCheckpoint(t)
	pol, trusted, _ := trustPolicyFor(t, cp, 1)
	_ = trusted
	bad := []checkpoint.PublisherSignature{{KeyID: "publisher-a", Signature: base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))}}
	created, _ := time.Parse(time.RFC3339, cp.CreatedAt)
	_, err := Verify(context.Background(), stubProvider{chainID: pol.ChainID, err: errors.New("must not fetch")}, cp, pol, Options{CheckpointSignatures: bad}, created.Add(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "does not verify") {
		t.Fatalf("invalid signature was not rejected: %v", err)
	}
}

func TestVerifyAcceptsValidPublisherSignature(t *testing.T) {
	cp := testCheckpoint(t)
	pol, _, privs := trustPolicyFor(t, cp, 1)
	sig, err := checkpoint.SignCheckpoint(cp, "publisher-a", privs[0])
	if err != nil {
		t.Fatal(err)
	}
	created, _ := time.Parse(time.RFC3339, cp.CreatedAt)
	_, err = Verify(context.Background(), stubProvider{chainID: pol.ChainID, err: errors.New("must not fetch")}, cp, pol, Options{CheckpointSignatures: []checkpoint.PublisherSignature{sig}}, created.Add(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "must not fetch") {
		t.Fatalf("valid signature did not reach the provider: %v", err)
	}
}

func TestVerifyRejectsSignaturesWithoutPublisherThreshold(t *testing.T) {
	cp := testCheckpoint(t)
	pol, _, privs := trustPolicyFor(t, cp, 1)
	sig, err := checkpoint.SignCheckpoint(cp, "publisher-a", privs[0])
	if err != nil {
		t.Fatal(err)
	}
	pol.PublisherThreshold = 0
	pol.TrustedPublishers = nil
	created, _ := time.Parse(time.RFC3339, cp.CreatedAt)
	_, err = Verify(context.Background(), stubProvider{chainID: pol.ChainID, err: errors.New("must not fetch")}, cp, pol, Options{CheckpointSignatures: []checkpoint.PublisherSignature{sig}}, created.Add(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "publisher_threshold is zero") {
		t.Fatalf("signatures were accepted without a publisher threshold: %v", err)
	}
}
