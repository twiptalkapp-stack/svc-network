// Package winsec contains small, testable Windows security helpers.
package winsec

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf16"
)

// VirtualServiceSID derives the SID of a service virtual account
// (NT SERVICE\<name>). Windows derives it from SHA-1 of the uppercase service
// name encoded as UTF-16LE, split into five little-endian 32-bit words.
//
// The algorithm is stable and documented by Microsoft. Deriving it locally
// avoids resolving a virtual account through the network or a localized
// account name, which is important for a deterministic installer.
func VirtualServiceSID(serviceName string) string {
	upper := strings.ToUpper(strings.TrimSpace(serviceName))
	units := utf16.Encode([]rune(upper))
	buf := make([]byte, len(units)*2)
	for i, u := range units {
		binary.LittleEndian.PutUint16(buf[i*2:], u)
	}
	sum := sha1.Sum(buf)
	parts := make([]string, 5)
	for i := 0; i < 5; i++ {
		parts[i] = fmt.Sprintf("%d", binary.LittleEndian.Uint32(sum[i*4:i*4+4]))
	}
	return "S-1-5-80-" + strings.Join(parts, "-")
}

// ServiceDataACL returns icacls grant arguments for the service data root:
// full control for SYSTEM and Administrators, full control for the dedicated
// virtual service account, and nothing for other users.
func ServiceDataACL(serviceName string) []string {
	sid := VirtualServiceSID(serviceName)
	return []string{
		"/inheritance:r",
		"/grant:r",
		"*S-1-5-18:(OI)(CI)F",     // NT AUTHORITY\SYSTEM
		"*S-1-5-32-544:(OI)(CI)F", // BUILTIN\Administrators
		"*" + sid + ":(OI)(CI)F",  // NT SERVICE\<name>
	}
}
