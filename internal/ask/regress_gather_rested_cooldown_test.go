package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

// TestWordingRegressions: the questions that got no line or a wrong one before: rested XP asked as "fully rest", an XP or an ore name taken for a place the data lacks, a herb the data holds no row for
// answered with the other herbs, a craft cooldown asked of Arcanite alone, and the armor of every class asked at once.
func TestWordingRegressions(t *testing.T) {
	lv := 20
	c := character.Character{Faction: "Horde", Class: "MAGE", Level: &lv}
	ds := gatherStore(t)
	tests := []struct {
		name, q string
		facts   func(q string) string
		want    string
		not     string
	}{
		{"rested fully rest", "How long to fully rest at level 30?", LimitFacts, "Rested XP:", ""},
		{"rested up fully", "How long until I have rested up completely?", LimitFacts, "Rested XP:", ""},
		{"xp is no place", "Is rested XP better in an inn or a city?", func(q string) string { return PlaceMissFacts(ds, nil, q) }, "", "Not in the data"},
		{"ore name is no place", "Where is the best place to mine Mithril at 175 skill?", func(q string) string { return PlaceMissFacts(ds, nil, q) }, "", "Not in the data"},
		{"vein name is no place", "Which zone has Silver Vein for a skill of 80?", func(q string) string { return PlaceMissFacts(ds, nil, q) }, "", "Not in the data"},
		{"unlisted herb says so first", "What herb skill for Grave Moss?", func(q string) string { return GatherFacts(ds, q) }, "grave moss: the node table and the wow-professions guide route hold no row for it", ""},
		{"arcanite twice", "Can I craft Arcanite twice in a row?", LimitFacts, "Crafting cooldowns:", ""},
		{"every class plate", "Which classes get plate?", func(q string) string { return ProficiencyFacts(c, ds, q) }, "- Paladin:", ""},
	}
	for _, tt := range tests {
		got := tt.facts(tt.q)
		if tt.want != "" && !strings.Contains(got, tt.want) {
			t.Errorf("%s: %q: facts lack %q:\n%s", tt.name, tt.q, tt.want, got)
		}
		if tt.not != "" && strings.Contains(got, tt.not) {
			t.Errorf("%s: %q: facts wrongly have %q:\n%s", tt.name, tt.q, tt.not, got)
		}
	}
}
