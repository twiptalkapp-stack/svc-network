//go:build !windows

package securefile

import (
	"fmt"
	"os"
)

// Restrict removes every group and other access bit from path.
func Restrict(path string) error {
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("securefile: restrict %s: %w", path, err)
	}
	return nil
}

// VerifyRestricted fails unless path is a regular file readable only by its
// owner.
func VerifyRestricted(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("securefile: stat %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("securefile: %s is not a regular file", path)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		return fmt.Errorf("securefile: %s mode %04o is accessible by group or others", path, perm)
	}
	return nil
}
