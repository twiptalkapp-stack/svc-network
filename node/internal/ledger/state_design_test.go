package ledger

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tamperedState(t *testing.T, mutate func(map[string]any)) string {
	t.Helper()
	st, _ := mustState(t)
	path := filepath.Join(t.TempDir(), "state.json")
	if err := st.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	mutate(doc)
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func allocationDoc(t *testing.T, doc map[string]any, id string) map[string]any {
	t.Helper()
	allocs, ok := doc["allocations"].(map[string]any)
	if !ok {
		t.Fatalf("allocations is %T", doc["allocations"])
	}
	a, ok := allocs[id].(map[string]any)
	if !ok {
		t.Fatalf("allocation %s is %T", id, allocs[id])
	}
	return a
}

func TestLoadStateRejectsTamperedApprovedDesign(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"swap equal-sum pool totals", func(doc map[string]any) {
			allocationDoc(t, doc, "founder")["total"] = FoundersTotal
			allocationDoc(t, doc, "founders")["total"] = FounderTotal
		}},
		{"change treasury total", func(doc map[string]any) {
			allocationDoc(t, doc, "treasury")["total"] = "1"
		}},
		{"change founder kind", func(doc map[string]any) {
			allocationDoc(t, doc, "founder")["kind"] = KindLiquid
		}},
		{"change founder tranches", func(doc map[string]any) {
			allocationDoc(t, doc, "founder")["tranches"] = float64(47)
		}},
		{"change founder interval", func(doc map[string]any) {
			allocationDoc(t, doc, "founder")["interval_seconds"] = float64(MonthSeconds - 1)
		}},
		{"move founder start after last block", func(doc map[string]any) {
			last := doc["last_block_time_unix"].(float64)
			allocationDoc(t, doc, "founder")["start_time"] = last + float64(MonthSeconds)
		}},
		{"split vesting start times", func(doc map[string]any) {
			start := allocationDoc(t, doc, "founder")["start_time"].(float64)
			allocationDoc(t, doc, "founders")["start_time"] = start + 1
		}},
		{"change total_claimed", func(doc map[string]any) {
			doc["total_claimed"] = "1"
		}},
		{"claim without total_claimed", func(doc map[string]any) {
			allocationDoc(t, doc, "founder")["claimed"] = FounderTotal
		}},
		{"rename allocation map key", func(doc map[string]any) {
			allocs := doc["allocations"].(map[string]any)
			allocs["founderx"] = allocs["founder"]
			delete(allocs, "founder")
		}},
		{"remove allocation", func(doc map[string]any) {
			allocs := doc["allocations"].(map[string]any)
			delete(allocs, "participation")
		}},
		{"add allocation", func(doc map[string]any) {
			allocs := doc["allocations"].(map[string]any)
			extra := map[string]any{}
			for k, v := range allocationDoc(t, doc, "treasury") {
				extra[k] = v
			}
			extra["id"] = "extra"
			allocs["extra"] = extra
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := tamperedState(t, tc.mutate)
			if _, err := LoadState(path); err == nil {
				t.Fatal("tampered state was accepted")
			}
		})
	}
}

// D12 approves a protocol-enforced participation release schedule as policy but
// no numeric values, so zero release is the default. The allocation is locked
// and carries no schedule. A state file edited after commit must not be able to
// turn it into a vesting allocation, give it tranches, or move its total into
// the treasury while keeping the sum at the cap. Each case asserts the exact
// refusal, so an unrelated check cannot stand in for the D12 rule, and the
// message must not change between runs: a map range would let it vary.
func TestLoadStateRejectsParticipationReclassification(t *testing.T) {
	tests := []struct {
		name   string
		want   string
		mutate func(map[string]any)
	}{
		{"becomes a vesting allocation", "allocation participation kind must be locked",
			func(doc map[string]any) {
				founder := allocationDoc(t, doc, "founder")
				a := allocationDoc(t, doc, "participation")
				a["kind"] = KindVesting
				a["tranches"] = founder["tranches"]
				a["interval_seconds"] = founder["interval_seconds"]
				a["start_time"] = founder["start_time"]
			}},
		{"carries tranches while locked", "allocation participation tranches must be 0",
			func(doc map[string]any) {
				allocationDoc(t, doc, "participation")["tranches"] = float64(1)
			}},
		{"swaps its total with the treasury", "allocation participation total must be " + ParticipationTotal,
			func(doc map[string]any) {
				allocationDoc(t, doc, "participation")["total"] = TreasuryTotal
				allocationDoc(t, doc, "treasury")["total"] = ParticipationTotal
			}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := tamperedState(t, tc.mutate)
			// Two allocations are wrong in the last case. Loading it repeatedly
			// must report the same one every time.
			for i := 0; i < 20; i++ {
				_, err := LoadState(path)
				if err == nil {
					t.Fatal("tampered state was accepted")
				}
				if !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("run %d refused with %q, want %q", i, err, tc.want)
				}
			}
		})
	}
}
