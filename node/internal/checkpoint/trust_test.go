package checkpoint

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func trustKeys(t *testing.T, n int) ([]ed25519.PrivateKey, map[string]string) {
	t.Helper()
	privs := make([]ed25519.PrivateKey, n)
	trusted := map[string]string{}
	for i := 0; i < n; i++ {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		privs[i] = priv
		trusted["publisher-"+string(rune('a'+i))] = base64.StdEncoding.EncodeToString(pub)
	}
	return privs, trusted
}

func TestTrustPolicyValidate(t *testing.T) {
	_, trusted := trustKeys(t, 2)
	valid := TrustPolicy{MaxAge: 7 * 24 * time.Hour, TrustedPublishers: trusted, PublisherThreshold: 2}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid policy rejected: %v", err)
	}
	for name, mutate := range map[string]func(*TrustPolicy){
		"zero age":        func(p *TrustPolicy) { p.MaxAge = 0 },
		"negative age":    func(p *TrustPolicy) { p.MaxAge = -time.Hour },
		"zero threshold":  func(p *TrustPolicy) { p.PublisherThreshold = 0 },
		"threshold above": func(p *TrustPolicy) { p.PublisherThreshold = 3 },
		"bad key":         func(p *TrustPolicy) { p.TrustedPublishers["publisher-a"] = "not-base64" },
		"short key": func(p *TrustPolicy) {
			p.TrustedPublishers["publisher-a"] = base64.StdEncoding.EncodeToString([]byte("short"))
		},
		"empty id": func(p *TrustPolicy) { p.TrustedPublishers[""] = p.TrustedPublishers["publisher-a"] },
		"duplicate public key": func(p *TrustPolicy) {
			p.TrustedPublishers["publisher-b"] = p.TrustedPublishers["publisher-a"]
		},
	} {
		p := valid
		p.TrustedPublishers = map[string]string{}
		for k, v := range trusted {
			p.TrustedPublishers[k] = v
		}
		mutate(&p)
		if err := p.Validate(); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}

func TestTrustPolicyRejectsOneKeyUnderTwoPublisherIDs(t *testing.T) {
	_, trusted := trustKeys(t, 1)
	trusted["publisher-b"] = trusted["publisher-a"]
	p := TrustPolicy{MaxAge: 7 * 24 * time.Hour, TrustedPublishers: trusted, PublisherThreshold: 2}
	if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "share the same public key") {
		t.Fatalf("one key under two publisher IDs satisfied a threshold of 2: %v", err)
	}
}

func TestTrustPolicyFreshness(t *testing.T) {
	c := validCheckpoint()
	created, _ := time.Parse(time.RFC3339, c.CreatedAt)
	p := TrustPolicy{MaxAge: 7 * 24 * time.Hour, TrustedPublishers: map[string]string{"a": base64.StdEncoding.EncodeToString(make([]byte, 32))}, PublisherThreshold: 1}
	if err := p.VerifyFreshness(c, created.Add(time.Hour)); err != nil {
		t.Fatalf("fresh checkpoint rejected: %v", err)
	}
	if err := p.VerifyFreshness(c, created.Add(8*24*time.Hour)); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale checkpoint accepted: %v", err)
	}
	if err := p.VerifyFreshness(c, created.Add(-time.Hour)); err == nil || !strings.Contains(err.Error(), "future") {
		t.Fatalf("future checkpoint accepted: %v", err)
	}
	if err := (TrustPolicy{}).VerifyFreshness(c, created); err == nil {
		t.Fatal("zero max age accepted")
	}
}

func TestSignCheckpointRejectsBadPrivateKey(t *testing.T) {
	if _, err := SignCheckpoint(validCheckpoint(), "pub", ed25519.PrivateKey([]byte("short"))); err == nil {
		t.Fatal("short private key accepted")
	}
}

func TestTrustPolicySignatures(t *testing.T) {
	c := validCheckpoint()
	privs, trusted := trustKeys(t, 2)
	p := TrustPolicy{MaxAge: 7 * 24 * time.Hour, TrustedPublishers: trusted, PublisherThreshold: 2}
	sigs := make([]PublisherSignature, 0, 2)
	for i, priv := range privs {
		sig, err := SignCheckpoint(c, "publisher-"+string(rune('a'+i)), priv)
		if err != nil {
			t.Fatal(err)
		}
		sigs = append(sigs, sig)
	}
	if err := p.VerifySignatures(c, sigs); err != nil {
		t.Fatalf("valid signatures rejected: %v", err)
	}
	if err := p.VerifySignatures(c, sigs[:1]); err == nil {
		t.Fatal("insufficient signatures accepted")
	}
	if err := p.VerifySignatures(c, append(sigs, sigs[0])); err == nil {
		t.Fatal("duplicate publisher accepted")
	}
	bad := append([]PublisherSignature(nil), sigs...)
	bad[0].Signature = base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	if err := p.VerifySignatures(c, bad); err == nil {
		t.Fatal("invalid signature accepted")
	}
	unknown := append([]PublisherSignature(nil), sigs...)
	unknown[0].KeyID = "unknown"
	if err := p.VerifySignatures(c, unknown); err == nil {
		t.Fatal("untrusted publisher accepted")
	}
	tampered := c
	tampered.Height++
	if err := p.VerifySignatures(tampered, sigs); err == nil {
		t.Fatal("signature over a different checkpoint accepted")
	}
}
