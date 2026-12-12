package service

import (
	"errors"
	"fmt"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
)

// RequireAutoStartConsent is the single gate for changing the Windows service
// startup type. A missing, malformed or revoked consent record is a refusal.
func RequireAutoStartConsent(rec consent.Record, err error) error {
	if err != nil {
		return fmt.Errorf("cannot read consent record: %w", err)
	}
	if !rec.Enabled {
		return errors.New("explicit auto-start consent has not been granted in the dashboard")
	}
	if rec.TextVersion != consent.TextVersion {
		return fmt.Errorf("consent text version %q is not current", rec.TextVersion)
	}
	return nil
}
