package vesting

import (
	"testing"
	"time"
)

func mustUTC(t *testing.T, s string) int64 {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Unix()
}

func TestFixed30DaySchedule(t *testing.T) {
	start := mustUTC(t, "2024-01-01T00:00:00Z")
	got, err := Schedule(Fixed30Day, start, 48)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 48 {
		t.Fatalf("tranches = %d", len(got))
	}
	for i, tr := range got {
		want := start + int64(i+1)*30*24*60*60
		if tr.Index != i+1 || tr.UnlockTime != want {
			t.Fatalf("tranche %d = %+v, want %d", i+1, tr, want)
		}
	}
	if got[len(got)-1].UnlockTime != start+48*30*24*60*60 {
		t.Fatalf("last unlock = %d", got[len(got)-1].UnlockTime)
	}
}

func TestCalendarMonthUTCClampsToShortMonths(t *testing.T) {
	start := mustUTC(t, "2024-01-31T12:34:56Z")
	got, err := Schedule(CalendarMonthUTC, start, 4)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"2024-02-29T12:34:56Z",
		"2024-03-31T12:34:56Z",
		"2024-04-30T12:34:56Z",
		"2024-05-31T12:34:56Z",
	}
	for i, tr := range got {
		if gotTime := time.Unix(tr.UnlockTime, 0).UTC().Format(time.RFC3339); gotTime != want[i] {
			t.Fatalf("tranche %d = %s, want %s", i+1, gotTime, want[i])
		}
	}
}

func TestCalendarMonthUTCLeapAndNonLeapFebruary(t *testing.T) {
	for _, tc := range []struct{ start, want string }{
		{"2023-01-31T00:00:00Z", "2023-02-28T00:00:00Z"},
		{"2024-01-31T00:00:00Z", "2024-02-29T00:00:00Z"},
		{"2024-02-29T06:00:00Z", "2024-03-29T06:00:00Z"},
	} {
		got, err := Schedule(CalendarMonthUTC, mustUTC(t, tc.start), 1)
		if err != nil {
			t.Fatal(err)
		}
		if gotTime := time.Unix(got[0].UnlockTime, 0).UTC().Format(time.RFC3339); gotTime != tc.want {
			t.Fatalf("start %s -> %s, want %s", tc.start, gotTime, tc.want)
		}
	}
}

func TestCalendarMonthUTCCrossesYearBoundary(t *testing.T) {
	got, err := Schedule(CalendarMonthUTC, mustUTC(t, "2024-11-30T23:59:59Z"), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"2024-12-30T23:59:59Z", "2025-01-30T23:59:59Z", "2025-02-28T23:59:59Z"}
	for i, tr := range got {
		if gotTime := time.Unix(tr.UnlockTime, 0).UTC().Format(time.RFC3339); gotTime != want[i] {
			t.Fatalf("tranche %d = %s, want %s", i+1, gotTime, want[i])
		}
	}
}

func TestScheduleRejectsInvalidInput(t *testing.T) {
	if _, err := Schedule(Fixed30Day, 0, 1); err == nil {
		t.Fatal("zero start accepted")
	}
	if _, err := Schedule(Fixed30Day, 1, 0); err == nil {
		t.Fatal("zero tranches accepted")
	}
	if _, err := Schedule("quarterly", 1, 1); err == nil {
		t.Fatal("unknown rule accepted")
	}
}

func TestCompareDoesNotSelectARule(t *testing.T) {
	start := mustUTC(t, "2024-01-01T00:00:00Z")
	cmp, err := Compare(start, 48)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Tranches != 48 || cmp.Start != start {
		t.Fatalf("comparison = %+v", cmp)
	}
	if cmp.Fixed30DayEnd != start+48*30*24*60*60 {
		t.Fatalf("fixed end = %d", cmp.Fixed30DayEnd)
	}
	if got := time.Unix(cmp.CalendarMonthUTCEnd, 0).UTC().Format("2006-01-02"); got != "2028-01-01" {
		t.Fatalf("calendar end = %s", got)
	}
	if cmp.DifferenceSeconds <= 0 {
		t.Fatalf("expected the fixed-30-day rule to end earlier for this start, difference = %d", cmp.DifferenceSeconds)
	}
}
