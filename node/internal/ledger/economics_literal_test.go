package ledger

import (
	"math/big"
	"testing"
)

// These literals are the founder-approved economics. They are intentionally not
// derived from the package constants so a wrong constant cannot make the test
// pass by construction.
func TestFounderApprovedEconomicsLiteralValues(t *testing.T) {
	const baseUnitsPerSVC = int64(100_000_000)
	cases := []struct {
		name     string
		got      string
		wantBase string
		wantSVC  int64
	}{
		{"maximum supply", MaxSupply, "1000000000000000000", 10_000_000_000},
		{"treasury", TreasuryTotal, "50000000000000000", 500_000_000},
		{"founder", FounderTotal, "250000000000000000", 2_500_000_000},
		{"other founders", FoundersTotal, "50000000000000000", 500_000_000},
		{"participation", ParticipationTotal, "650000000000000000", 6_500_000_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.wantBase {
				t.Fatalf("%s is %s base units, want %s", tc.name, tc.got, tc.wantBase)
			}
			svc := new(big.Int).Quo(mustAmount(tc.got), big.NewInt(baseUnitsPerSVC))
			if !svc.IsInt64() || svc.Int64() != tc.wantSVC {
				t.Fatalf("%s is %s base units, want %d SVC", tc.name, tc.got, tc.wantSVC)
			}
		})
	}
	if Decimals != 8 {
		t.Fatalf("decimals = %d, want 8", Decimals)
	}
	if Denom != "asvc" {
		t.Fatalf("denom = %q, want asvc", Denom)
	}
	if FounderTranches != 48 {
		t.Fatalf("founder tranches = %d, want 48", FounderTranches)
	}
	if FoundersTranches != 24 {
		t.Fatalf("other founder tranches = %d, want 24", FoundersTranches)
	}
	if MonthSeconds != 30*24*60*60 {
		t.Fatalf("month seconds = %d, want %d", MonthSeconds, 30*24*60*60)
	}
}

func TestApprovedAllocationSumIsExactMaxSupply(t *testing.T) {
	sum := addAmount(addAmount(TreasuryTotal, FounderTotal), addAmount(FoundersTotal, ParticipationTotal))
	if sum != "1000000000000000000" {
		t.Fatalf("allocation sum %s is not the approved 10,000,000,000 SVC", sum)
	}
}

func TestApprovedTrancheSchedulesSumExactly(t *testing.T) {
	for _, tc := range []struct {
		name  string
		total string
		n     uint64
	}{
		{"founder", FounderTotal, FounderTranches},
		{"other founders", FoundersTotal, FoundersTranches},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parts := TrancheAmounts(tc.total, tc.n)
			if uint64(len(parts)) != tc.n {
				t.Fatalf("tranches %d, want %d", len(parts), tc.n)
			}
			sum := "0"
			for _, p := range parts {
				sum = addAmount(sum, p)
			}
			if sum != tc.total {
				t.Fatalf("tranche sum %s, want %s", sum, tc.total)
			}
			if got := VestedAmount(tc.total, tc.n, tc.n); got != tc.total {
				t.Fatalf("full vest %s, want %s", got, tc.total)
			}
			if got := VestedAmount(tc.total, tc.n, 0); got != "0" {
				t.Fatalf("zero vest %s, want 0", got)
			}
		})
	}
}
