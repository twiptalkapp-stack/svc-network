package ledger

import (
	"encoding/json"
	"os"
	"path/filepath"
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
