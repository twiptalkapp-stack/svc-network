package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

// AllocationSetDigest returns a short, stable digest of the allocation set so
// two operators can compare one value after deriving the addresses
// independently. It covers the ID, address, total, kind and tranche count in
// sorted ID order; it does not cover the genesis time, the vesting interval or
// the start time, which are founder decisions made later.
func AllocationSetDigest(allocs []GenesisAllocation) string {
	sorted := make([]GenesisAllocation, len(allocs))
	copy(sorted, allocs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	h := sha256.New()
	fmt.Fprintf(h, "svc-allocation-set-v1\n")
	for _, a := range sorted {
		fmt.Fprintf(h, "%s|%s|%s|%s|%d\n", a.ID, a.Address, a.Total, a.Kind, a.Tranches)
	}
	return hex.EncodeToString(h.Sum(nil))
}
