package gear

import "testing"

// TestBestByItemTieGoesToTheFirstSlot: an item that fits two empty slots with the same gain is named for the slot that sorts first on every run, whatever order the map of slots is read in.
func TestBestByItemTieGoesToTheFirstSlot(t *testing.T) {
	r := Result{Slots: map[string][]Candidate{
		"offhand":  {{Item: Item{ID: 864}, Slot: "offhand", Delta: 5, Empty: true}},
		"mainhand": {{Item: Item{ID: 864}, Slot: "mainhand", Delta: 5, Empty: true}},
		"finger2":  {{Item: Item{ID: 7}, Slot: "finger2", Delta: 3}},
		"finger1":  {{Item: Item{ID: 7}, Slot: "finger1", Delta: 3}},
		"trinket1": {{Item: Item{ID: 9}, Slot: "trinket1", Delta: 1}},
		"trinket2": {{Item: Item{ID: 9}, Slot: "trinket2", Delta: 2}},
	}}
	for i := 0; i < 50; i++ {
		got := r.BestByItem()
		if got[864].Slot != "mainhand" || got[7].Slot != "finger1" || got[9].Slot != "trinket2" {
			t.Fatalf("run %d: slots %q %q %q, want mainhand finger1 trinket2", i, got[864].Slot, got[7].Slot, got[9].Slot)
		}
	}
}
