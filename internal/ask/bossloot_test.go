package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

func TestBossLootFacts(t *testing.T) {
	ds := store.NewDir("../../testdata/places_snapshot")
	for _, tc := range []struct{ q, want string }{
		{"What does Ragnaros drop?", "- Ragnaros: an encounter of Molten Core (raid); the data links it to no creature"},
		{"What does Edwin VanCleef drop?", "- Edwin VanCleef: an encounter of Deadmines (dungeon)"},
		{"What drops from Garr in Molten Core?", "- Garr: an encounter of Molten Core (raid)"},
		{"Which raid has the best loot for a warrior?", "links no dungeon or raid boss to a creature"},
	} {
		if got := BossLootFacts(ds, tc.q); !strings.Contains(got, tc.want) || !strings.Contains(got, "name no boss drop") {
			t.Errorf("BossLootFacts(%q) = %q, want %q", tc.q, got, tc.want)
		}
	}
	// the instance's own name is no boss, and a question that is not about loot or names no boss or raid gets nothing
	for _, q := range []string{"How do I beat Ragnaros?", "What does the Defias Pillager drop?", "What level is the Molten Core?", "Which quest should I do next?", "what does a Molten Core attunement need?"} {
		if got := BossLootFacts(ds, q); got != "" {
			t.Errorf("BossLootFacts(%q) = %q, want none", q, got)
		}
	}
	if got := BossLootFacts(nil, "What does Ragnaros drop?"); got != "" {
		t.Errorf("BossLootFacts(nil store) = %q, want none", got)
	}
}
