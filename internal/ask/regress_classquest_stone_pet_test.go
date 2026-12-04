package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type cqObsRow struct {
	QuestID  int64  `parquet:"quest_id"`
	Title    string `parquet:"title"`
	Level    int32  `parquet:"level"`
	Faction  string `parquet:"faction,optional"`
	Category string `parquet:"category,optional"`
	Tag      string `parquet:"tag,optional"`
}

// classQuestStore holds the warlock rows the way the dataset does (a class heading, a title, a level, a side), one dungeon-tagged row, a zone quest and the class spells the questions below ask for.
func classQuestStore(t *testing.T) store.DataStore {
	return store.New(store.ReaderSource{
		"quests_observed": table(t, []cqObsRow{
			{1507, "Devourer of Souls", 20, "horde", "Warlock", ""}, {1513, "The Binding", 20, "horde", "Warlock", ""},
			{1511, "Ken'zigla's Draught", 20, "horde", "Warlock", ""}, {1740, "The Orb of Soran'ruk", 25, "horde", "Warlock", "dungeon"},
			{1801, "Tome of the Cabal", 30, "horde", "Warlock", ""}, {1810, "Tome of the Cabal", 30, "horde", "Warlock", ""},
			{2001, "Raging Boars", 5, "horde", "The Barrens", ""},
		}),
		"class_spells": table(t, []spellRowKH{
			{9, 6201, "Create Healthstone", i32(1), 10, nil}, {9, 6202, "Create Healthstone", i32(2), 22, nil}, {9, 693, "Create Soulstone", i32(1), 18, nil},
			{3, 1515, "Tame Beast", nil, 10, nil}, {9, 697, "Summon Voidwalker", nil, 10, nil},
		}),
	})
}

// TestClassQuestRowsStonesAndFirstPet: the warlock's reported class quests are named by title, level and side and tie to no spell; a class with no row is said to have none; a stone or a first pet asked
// for by level gets the level of the spell that makes it.
func TestClassQuestRowsStonesAndFirstPet(t *testing.T) {
	ds := classQuestStore(t)
	lock := character.Character{Class: "WARLOCK"}
	for _, tc := range []struct {
		c     character.Character
		q     string
		wants []string
	}{
		{lock, "Which warlock quests are at level 20?", []string{"Horde, level 20: Devourer of Souls, Ken'zigla's Draught, The Binding", "Tome of the Cabal", "highest level reported is 30"}},
		{lock, "What level is Devourer of Souls?", []string{"heading \"Warlock\"", "Horde, level 20"}},
		{character.Character{Class: "MAGE"}, "What is The Binding quest?", []string{"Ken'zigla's Draught"}},
		{character.Character{Class: "SHAMAN"}, "Which levels do shamans do the elemental totem quests?", []string{"heading \"Shaman\"): none"}},
		{character.Character{Class: "PALADIN"}, "What quests do paladins get at level 20?", []string{"heading \"Paladin\"): none"}},
		{character.Character{Class: "WARLOCK"}, "What level are the warlock demon quests?", []string{"heading \"Warlock\"", "Horde, level 20: Devourer of Souls"}},
	} {
		got := ClassQuestRowFacts(tc.c, ds, tc.q)
		for _, w := range tc.wants {
			if !strings.Contains(got, w) {
				t.Errorf("ClassQuestRowFacts(%q) lacks %q:\n%s", tc.q, w, got)
			}
		}
	}
	if got := ClassQuestRowFacts(lock, ds, "Which warlock quests are at level 20?"); strings.Count(got, "Tome of the Cabal") != 1 {
		t.Errorf("a title two rows share is named once: %s", got)
	}
	for _, q := range []string{"Which quests are in The Barrens?", "Where do I get raging boars?", "How do I get to Orgrimmar?"} {
		if got := ClassQuestRowFacts(lock, ds, q); got != "" {
			t.Errorf("ClassQuestRowFacts(%q) = %q, want none", q, got)
		}
	}
	for _, tc := range []struct{ c, q, want string }{
		{"WARLOCK", "At what level do I get a soulstone?", "Create Soulstone (warlock): Rank 1 level 18"},
		{"WARLOCK", "How do I make a Healthstone?", "Create Healthstone (warlock): Rank 1 level 10; Rank 2 level 22"},
		{"WARLOCK", "What level do I get my first Healthstone?", "Create Healthstone (warlock)"},
		{"HUNTER", "What level do I need to be to get my first hunter pet?", "Tame Beast (hunter): level 10"},
		{"HUNTER", "When do hunters get their pet?", "Tame Beast (hunter): level 10"},
	} {
		if got := SpellFacts(character.Character{Class: tc.c}, ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("SpellFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
	for _, tc := range []struct{ c, q string }{{"MAGE", "At what level do I get a healthstone?"}, {"WARLOCK", "What is the level of a Greater Healthstone?"}} {
		if got := SpellFacts(character.Character{Class: tc.c}, ds, tc.q); strings.Contains(got, "Create Healthstone") {
			t.Errorf("SpellFacts(%q) names the Create spell:\n%s", tc.q, got)
		}
	}
	if !classQuestAsk.MatchString("What quests do paladins get at level 20?") || classQuestAsk.MatchString("What quests do I do in Westfall at level 20?") {
		t.Error("classQuestAsk reads \"what quests do paladins get\" and no zone question")
	}
}
