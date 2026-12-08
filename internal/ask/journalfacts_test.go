package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/dungeonjournal"
)

func TestJournalDungeonFacts(t *testing.T) {
	cc := khLoaded(t)
	q := "What drops from the bosses in Test Chasm for me?"
	if got := journalDungeonFacts(cc, q); got != "" {
		t.Errorf("without the addon: %q", got)
	}
	cc.dj = &dungeonjournal.Index{Dungeons: []dungeonjournal.Dungeon{{Name: "Test Chasm", Bosses: []dungeonjournal.Boss{
		{Name: "Boss Alpha", Loot: []dungeonjournal.Loot{{ItemID: 1, Name: "Chasm Blade", Classes: []string{"WARRIOR"}}, {ItemID: 2, Name: "Chasm Wand", Classes: []string{"MAGE"}}}},
		{Name: "Boss Beta"},
	}}}}
	got := journalDungeonFacts(cc, q)
	for _, want := range []string{"1. Boss Alpha: Chasm Blade", "2. Boss Beta", "from your DungeonJournal addon", "not general knowledge"} {
		if !strings.Contains(got, want) {
			t.Errorf("facts missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Chasm Wand") {
		t.Error("a mage's wand was listed for a warrior")
	}
	if got := journalDungeonFacts(cc, "How do I get to Orgrimmar?"); got != "" {
		t.Errorf("a question that names no dungeon got %q", got)
	}
}
