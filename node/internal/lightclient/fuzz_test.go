package lightclient

import (
	"testing"
	"time"
)

func FuzzPolicyValidate(f *testing.F) {
	f.Add("svc-local-fuzz-1", int64(3600), int64(1), int64(3), "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", int64(0), 100)
	f.Add("", int64(0), int64(0), int64(0), "", int64(0), 0)
	f.Fuzz(func(t *testing.T, chain string, periodSeconds, numerator, denominator int64, pin string, driftSeconds int64, maxHeaders int) {
		p := Policy{
			ChainID:          chain,
			TrustingPeriod:   time.Duration(periodSeconds) * time.Second,
			TrustNumerator:   numerator,
			TrustDenominator: denominator,
			CheckpointSHA256: pin,
			MaxClockDrift:    time.Duration(driftSeconds) * time.Second,
			MaxHeaders:       maxHeaders,
		}
		_ = p.Validate()
	})
}
