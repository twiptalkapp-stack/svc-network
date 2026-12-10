//go:build windows

package securefile

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func currentUserSID() (*windows.SID, error) {
	tu, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("securefile: read current user: %w", err)
	}
	return tu.User.Sid, nil
}

func ownerOnlyACL(sid *windows.SID) (*windows.ACL, error) {
	var pinner runtime.Pinner
	pinner.Pin(sid)
	defer pinner.Unpin()
	return windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{{
		AccessPermissions: windows.GENERIC_ALL,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_USER,
			TrusteeValue: windows.TrusteeValueFromSID(sid),
		},
	}}, nil)
}

// Restrict replaces the DACL on path with a protected entry that grants the
// current user full control and nobody else.
func Restrict(path string) error {
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	acl, err := ownerOnlyACL(sid)
	if err != nil {
		return fmt.Errorf("securefile: build ACL for %s: %w", path, err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, acl, nil); err != nil {
		return fmt.Errorf("securefile: set ACL on %s: %w", path, err)
	}
	return nil
}

// VerifyRestricted fails unless path has a protected DACL with exactly one
// allow entry, for the current user. Ownership is not checked because an
// elevated Windows process legitimately creates files owned by the
// Administrators group.
func VerifyRestricted(path string) error {
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("securefile: read security descriptor for %s: %w", path, err)
	}
	if sd == nil {
		return fmt.Errorf("securefile: %s has no security descriptor", path)
	}
	control, _, err := sd.Control()
	if err != nil {
		return fmt.Errorf("securefile: read control bits of %s: %w", path, err)
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		return fmt.Errorf("securefile: %s inherits access from its parent directory", path)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("securefile: read DACL of %s: %w", path, err)
	}
	if dacl == nil || dacl.AceCount != 1 {
		return fmt.Errorf("securefile: %s does not have exactly one access entry", path)
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(dacl, 0, &ace); err != nil {
		return fmt.Errorf("securefile: read access entry of %s: %w", path, err)
	}
	if ace == nil || ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
		return fmt.Errorf("securefile: %s has a non-allow access entry", path)
	}
	aceSID := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
	if !aceSID.Equals(sid) {
		return fmt.Errorf("securefile: %s grants access to a user other than the owner", path)
	}
	return nil
}
