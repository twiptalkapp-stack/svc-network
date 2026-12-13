package lightclient

import (
	"testing"
	"time"
)

func FuzzPolicyValidate(f *testing.F) {
	f.Add("svc-local-fuzz-1", int64(3600), int64(1), int64(3), "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", int64(0), 100, int64(168*3600))
	f.Add("", int64(0), int64(0), int64(0), "", int64(0), 0, int64(0))
	f.Fuzz(func(t *testing.T, chain string, periodSeconds, numerator, denominator int64, pin string, driftSeconds int64, maxHeaders int, maxAgeSeconds int64) {
		p := Policy{
			ChainID:          chain,
			TrustingPeriod:   time.Duration(periodSeconds) * time.Second,
			TrustNumerator:   numerator,
			TrustDenominator: denominator,
			CheckpointSHA256: pin,
			MaxClockDrift:    time.Duration(driftSeconds) * time.Second,
			MaxHeaders:       maxHeaders,
			CheckpointMaxAge: time.Duration(maxAgeSeconds) * time.Second,
		}
		_ = p.Validate()
	})
}
