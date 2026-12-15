package ledger

import (
	"crypto/ed25519"
	"testing"
)

// D12 approves a protocol-enforced participation release schedule as policy but
// no numeric values, so zero release is the default. Nothing in this build
// vests, claims or transfers the participation allocation: it is a locked
// allocation, not a vesting one. This test pins that state so that adding a
// release path without the approved schedule and its hash fails here.
func TestParticipationAllocationHasNoReleasePath(t *testing.T) {
	st, privs := mustState(t)
	participationPub := privs["participation"].Public().(ed25519.PublicKey)
	participation := AddressFromPublicKey(participationPub)

	if a := st.vestingAllocationByAddress(participation); a != nil {
		t.Fatalf("participation address is a vesting allocation %q; it must stay locked", a.ID)
	}
	var locked *Allocation
	for _, a := range st.Allocations {
		if a.Address == participation {
			locked = a
		}
	}
	if locked == nil {
		t.Fatal("participation allocation is missing from state")
	}
	if locked.Kind != KindLocked {
		t.Fatalf("participation allocation kind is %q, want %q", locked.Kind, KindLocked)
	}
	if locked.Total != ParticipationTotal {
		t.Fatalf("participation total is %s, want %s", locked.Total, ParticipationTotal)
	}
	if locked.Tranches != 0 || locked.IntervalSeconds != 0 || locked.StartTime != 0 {
		t.Fatalf("participation allocation carries a schedule: tranches=%d interval=%d start=%d",
			locked.Tranches, locked.IntervalSeconds, locked.StartTime)
	}

	// Claimable stays zero at every block time, including far past the founder
	// vesting schedule and past any plausible activation date.
	for _, at := range []int64{
		0,
		st.LastBlockTime,
		st.LastBlockTime + MonthSeconds,
		st.LastBlockTime + 12*MonthSeconds,
		st.LastBlockTime + 1000*MonthSeconds,
		7258118400, // 2200-01-01T00:00:00Z
	} {
		if got := Claimable(locked, at); got != "0" {
			t.Fatalf("participation allocation is claimable at %d: %s", at, got)
		}
	}

	// Every transaction type fails from the participation address: it has no
	// liquid balance and no vesting schedule, so nothing can be moved out.
	before := st.SupplyView()["locked"]
	for _, typ := range []string{
		TxTransfer, TxClaim, TxCreateValidator, TxDelegate, TxUndelegate,
		TxUnjail, TxFundRewards, TxGovSubmitProposal, TxGovVote,
	} {
		at := st.LastBlockTime + MonthSeconds
		tx := newTx(st, participationPub, typ, participation, "1", 0)
		res := st.CheckTx(sign(t, privs["participation"], tx), at)
		if res.Code == CodeOK {
			t.Fatalf("%s from the participation address was accepted", typ)
		}
		res, err := st.Execute(sign(t, privs["participation"], tx), at)
		if err != nil {
			t.Fatalf("%s: %v", typ, err)
		}
		if res.Code == CodeOK {
			t.Fatalf("%s executed from the participation address", typ)
		}
	}

	if got := st.Liquid(participation); got != "0" {
		t.Fatalf("participation address gained liquid balance: %s", got)
	}
	if got := st.SupplyView()["locked"]; got != before {
		t.Fatalf("locked supply changed from %s to %s", before, got)
	}
	if got := st.SupplyView()["locked"]; got != ParticipationTotal {
		t.Fatalf("locked supply is %s, want %s", got, ParticipationTotal)
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatalf("state invariants broke after the rejected transactions: %v", err)
	}
}
