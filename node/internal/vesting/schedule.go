// Package vesting computes tranche unlock schedules for the two candidate
// month rules. It does not select a rule, change consensus, or alter the
// existing fixed-30-day devnet schedule.
package vesting

import (
	"fmt"
	"time"
)

// MonthRule identifies a candidate monthly tranche schedule.
type MonthRule string

const (
	// Fixed30Day uses exactly 30*24*60*60 seconds per tranche.
	Fixed30Day MonthRule = "fixed-30-day"
	// CalendarMonthUTC keeps the start day and UTC time each month and clamps
	// to the last day of shorter months.
	CalendarMonthUTC MonthRule = "calendar-month-utc"
)

const fixedMonthSeconds = 30 * 24 * 60 * 60

// Tranche is one unlock point. UnlockTime is Unix seconds in UTC.
type Tranche struct {
	Index      int   `json:"index"`
	UnlockTime int64 `json:"unlock_time_unix"`
}

// Schedule computes the unlock points for a rule. Index 1 is the first
// tranche; there is no cliff at index 0.
func Schedule(rule MonthRule, start int64, tranches int) ([]Tranche, error) {
	if start <= 0 {
		return nil, fmt.Errorf("start must be after the Unix epoch")
	}
	if tranches <= 0 {
		return nil, fmt.Errorf("tranches must be greater than zero")
	}
	out := make([]Tranche, 0, tranches)
	switch rule {
	case Fixed30Day:
		for i := 1; i <= tranches; i++ {
			out = append(out, Tranche{Index: i, UnlockTime: start + int64(i)*fixedMonthSeconds})
		}
	case CalendarMonthUTC:
		startTime := time.Unix(start, 0).UTC()
		year, month, day := startTime.Date()
		hour, minute, second := startTime.Clock()
		for i := 1; i <= tranches; i++ {
			offset := int(month) - 1 + i
			y := year + offset/12
			m := time.Month(offset%12 + 1)
			d := day
			if last := daysInMonth(y, m); d > last {
				d = last
			}
			out = append(out, Tranche{Index: i, UnlockTime: time.Date(y, m, d, hour, minute, second, 0, time.UTC).Unix()})
		}
	default:
		return nil, fmt.Errorf("unknown month rule %q", rule)
	}
	return out, nil
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// Comparison records the end of the same tranche count under both rules.
type Comparison struct {
	Start               int64 `json:"start_unix"`
	Tranches            int   `json:"tranches"`
	Fixed30DayEnd       int64 `json:"fixed_30_day_end_unix"`
	CalendarMonthUTCEnd int64 `json:"calendar_month_utc_end_unix"`
	DifferenceSeconds   int64 `json:"difference_seconds"`
}

// Compare computes both schedules and their end-time difference. It is a
// decision-support helper only.
func Compare(start int64, tranches int) (Comparison, error) {
	fixed, err := Schedule(Fixed30Day, start, tranches)
	if err != nil {
		return Comparison{}, err
	}
	calendar, err := Schedule(CalendarMonthUTC, start, tranches)
	if err != nil {
		return Comparison{}, err
	}
	fixedEnd := fixed[len(fixed)-1].UnlockTime
	calendarEnd := calendar[len(calendar)-1].UnlockTime
	return Comparison{
		Start: start, Tranches: tranches,
		Fixed30DayEnd: fixedEnd, CalendarMonthUTCEnd: calendarEnd,
		DifferenceSeconds: calendarEnd - fixedEnd,
	}, nil
}
