package ledger

import "testing"

func digestFixture() []GenesisAllocation {
	return []GenesisAllocation{
		{ID: "treasury", Address: "svc21fe31dfa154a261626bf854046fd2271b7bed4b", Total: TreasuryTotal, Kind: KindLiquid},
		{ID: "founder", Address: "svc3f7c7a5b8b1b0b7d1b0b7d1b0b7d1b0b7d1b0b7d", Total: FounderTotal, Kind: KindVesting, Tranches: FounderTranches},
	}
}

func TestAllocationSetDigestIsOrderIndependent(t *testing.T) {
	a := digestFixture()
	b := []GenesisAllocation{a[1], a[0]}
	if AllocationSetDigest(a) != AllocationSetDigest(b) {
		t.Fatal("allocation digest depends on slice order")
	}
	if len(AllocationSetDigest(a)) != 64 {
		t.Fatalf("allocation digest is not a hex sha256: %q", AllocationSetDigest(a))
	}
}

func TestAllocationSetDigestTracksAddressChanges(t *testing.T) {
	a := digestFixture()
	b := digestFixture()
	b[0].Address = "svc0000000000000000000000000000000000000000"
	if AllocationSetDigest(a) == AllocationSetDigest(b) {
		t.Fatal("allocation digest ignored an address change")
	}
}
