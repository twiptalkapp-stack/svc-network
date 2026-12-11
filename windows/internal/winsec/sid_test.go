package winsec

import "testing"

func TestVirtualServiceSIDTrustedInstaller(t *testing.T) {
	const want = "S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464"
	if got := VirtualServiceSID("TrustedInstaller"); got != want {
		t.Fatalf("VirtualServiceSID(TrustedInstaller) = %q, want %q", got, want)
	}
}

func TestVirtualServiceSIDCaseInsensitive(t *testing.T) {
	a := VirtualServiceSID("SvcValidator")
	b := VirtualServiceSID("SVCVALIDATOR")
	if a != b {
		t.Fatalf("SID is case sensitive: %q != %q", a, b)
	}
}

func TestServiceDataACLHasNoWorldAccess(t *testing.T) {
	args := ServiceDataACL("SvcValidator")
	for _, arg := range args {
		if arg == "*S-1-1-0:(OI)(CI)F" || arg == "*S-1-5-11:(OI)(CI)F" {
			t.Fatalf("ACL grants broad access: %v", args)
		}
	}
	if len(args) < 4 {
		t.Fatalf("ACL arguments look incomplete: %v", args)
	}
}
