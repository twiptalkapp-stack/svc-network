// Package securefile applies and verifies owner-only access on state files.
//
// On Unix that means POSIX mode 0600. On Windows POSIX modes are not enforced,
// so an explicit protected DACL grants the current user full control and no
// one else, and verification reads that DACL back.
package securefile
