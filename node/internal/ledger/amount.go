package ledger

import (
	"fmt"
	"math/big"
)

// Amounts are unsigned decimal integer strings in base units (1 SVC = 10^8 asvc).
// Strings are used in JSON and in the state so that no floating point value can
// ever enter the ledger.

func parseAmount(s string) (*big.Int, error) {
	if s == "" {
		return nil, fmt.Errorf("amount is empty")
	}
	if len(s) > 40 {
		return nil, fmt.Errorf("amount is too large")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return nil, fmt.Errorf("amount %q is not a decimal integer", s)
		}
	}
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, fmt.Errorf("amount %q cannot be parsed", s)
	}
	return v, nil
}

func mustAmount(s string) *big.Int {
	v, err := parseAmount(s)
	if err != nil {
		panic(err)
	}
	return v
}

func formatAmount(v *big.Int) string {
	if v.Sign() < 0 {
		panic("negative amount")
	}
	return v.String()
}

func addAmount(a, b string) string {
	return formatAmount(new(big.Int).Add(mustAmount(a), mustAmount(b)))
}

func subAmount(a, b string) (string, error) {
	r := new(big.Int).Sub(mustAmount(a), mustAmount(b))
	if r.Sign() < 0 {
		return "", fmt.Errorf("insufficient balance: %s < %s", a, b)
	}
	return formatAmount(r), nil
}

func cmpAmount(a, b string) int {
	return mustAmount(a).Cmp(mustAmount(b))
}

func isZeroAmount(a string) bool {
	return mustAmount(a).Sign() == 0
}

// TrancheAmounts splits total into n tranches. Every tranche except the last is
// floor(total/n); the final tranche absorbs the remainder so the sum is exact.
func TrancheAmounts(total string, n uint64) []string {
	if n == 0 {
		return nil
	}
	t := mustAmount(total)
	q := new(big.Int).Quo(t, new(big.Int).SetUint64(n))
	out := make([]string, n)
	sum := new(big.Int)
	for i := uint64(0); i < n-1; i++ {
		out[i] = q.String()
		sum.Add(sum, q)
	}
	out[n-1] = new(big.Int).Sub(t, sum).String()
	return out
}

// VestedAmount returns the cumulative vested amount after n elapsed tranches.
func VestedAmount(total string, tranches uint64, elapsed uint64) string {
	if elapsed >= tranches {
		return total
	}
	q := new(big.Int).Quo(mustAmount(total), new(big.Int).SetUint64(tranches))
	return formatAmount(new(big.Int).Mul(q, new(big.Int).SetUint64(elapsed)))
}
