package service

import (
	"errors"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
)

func TestRequireAutoStartConsent(t *testing.T) {
	if err := RequireAutoStartConsent(consent.Record{Enabled: true, TextVersion: consent.TextVersion}, nil); err != nil {
		t.Fatalf("valid consent was rejected: %v", err)
	}
	if err := RequireAutoStartConsent(consent.Record{}, nil); err == nil {
		t.Fatal("missing consent was accepted")
	}
	if err := RequireAutoStartConsent(consent.Record{Enabled: true, TextVersion: "old"}, nil); err == nil {
		t.Fatal("stale consent text was accepted")
	}
	if err := RequireAutoStartConsent(consent.Record{}, errors.New("malformed")); err == nil {
		t.Fatal("unreadable consent was accepted")
	}
}
