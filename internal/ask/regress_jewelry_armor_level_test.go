package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// jewelryArmorStore holds a hunter's and a rogue's spells at level 40, so a question that names a level and gets a spell list can be told from one that does not.
func jewelryArmorStore(t *testing.T) store.DataStore {
	return store.New(store.ReaderSource{
		"class_spells": table(t, []spellRowKH{{3, 13165, "Aspect of the Hawk", i32(1), 40, nil}, {4, 1786, "Stealth", i32(3), 40, nil}}),
	})
}

// TestRingNeckTrinketArmorQuestionsGetNoSpellList: a ring, neck or trinket to get or an armor type unlocked at a level is no question for the spells a class learns there; the best-of questions for a jewelry
// slot get the no-best-in-slot line, and "which armor should I switch to" gets the class's armor rules.
func TestRingNeckTrinketArmorQuestionsGetNoSpellList(t *testing.T) {
	ds := jewelryArmorStore(t)
	for _, tc := range []struct{ class, q string }{
		{"ROGUE", "What ring should a rogue get at level 40?"},
		{"ROGUE", "What neck do I get at level 40?"},
		{"ROGUE", "Which trinket do I get at level 40?"},
		{"HUNTER", "Do hunters get mail at level 40?"},
		{"HUNTER", "What armor do I get at level 40 as a hunter?"},
		{"HUNTER", "What new armor type unlocks at level 40?"},
	} {
		if got := SpellFacts(character.Character{Class: tc.class}, ds, tc.q); strings.Contains(got, "Learned at level") {
			t.Errorf("SpellFacts(%q) lists the spells of the level:\n%s", tc.q, got)
		}
	}
	for _, tc := range []struct{ class, q string }{{"HUNTER", "What do I get at level 40?"}, {"ROGUE", "What new abilities do I learn at level 40?"}} {
		if got := SpellFacts(character.Character{Class: tc.class}, ds, tc.q); !strings.Contains(got, "Learned at level 40") {
			t.Errorf("SpellFacts(%q) lacks the spells of the level:\n%s", tc.q, got)
		}
	}
	for _, q := range []string{"What ring should a rogue get at level 40?", "Which trinket is good for a priest in Stratholme?", "What neck should a priest wear at 45?", "Is there a good trinket for a mage under level 40?",
		"Where do I get a good neck piece for a priest?", "Best trinket for a rogue at level 50?"} {
		if !strings.Contains(LimitFacts(q), "Best in slot gear:") {
			t.Errorf("LimitFacts(%q) lacks the best-in-slot line", q)
		}
	}
	for _, q := range []string{"How many trinket slots do I have?", "Can I wear two rings?", "What slot is a necklace?", "Which ring slot is the ring in?", "What ring should I enchant?", "Do I need a good ring slot gem?"} {
		if strings.Contains(LimitFacts(q), "Best in slot gear:") {
			t.Errorf("LimitFacts(%q) names the best-in-slot line for no best-of question", q)
		}
	}
	for _, tc := range []struct{ class, q, want string }{
		{"HUNTER", "Which armor should I switch to when I hit 40 as a hunter?", "Armor: leather until level 40, then mail."},
		{"WARRIOR", "What new armor type unlocks at level 40?", "Armor: mail until level 40, then plate."},
	} {
		if got := ProficiencyFacts(character.Character{Class: tc.class}, ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("ProficiencyFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
	if got := ProficiencyFacts(character.Character{Class: "HUNTER"}, ds, "Which armor drops in Scarlet Monastery?"); got != "" {
		t.Errorf("ProficiencyFacts for a reward question = %q, want none", got)
	}
}
