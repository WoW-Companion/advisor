package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

func TestProfessionTrainerNamesTheCapitalAsked(t *testing.T) {
	ds := store.NewDir("../../testdata/places_snapshot")
	for _, tc := range []struct{ q, side, want string }{
		{"Where is the engineering trainer in Darnassus?", "Alliance", "In Darnassus the dataset places no Engineering trainer"},
		{"Is there a leatherworking trainer in Thunder Bluff?", "Horde", "Tarn in Thunder Bluff"},
		{"Does Stormwind have a cooking trainer?", "Alliance", "In Stormwind City the trainers table places a Cooking trainer NPC with no name or position"},
		{"Where is the alchemy trainer in Orgrimmar?", "Horde", "In Orgrimmar the dataset places Journeyman: Yelmak"},
	} {
		c := character.Character{Faction: tc.side}
		if got := ProfessionTrainerFacts(c, ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("ProfessionTrainerFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
	if got := ProfessionTrainerFacts(character.Character{Faction: "Horde"}, ds, "Does my trainer have a good price for alchemy?"); strings.Contains(got, "In ") && strings.Contains(got, "places no") {
		t.Errorf("a question that names no capital got a capital line:\n%s", got)
	}
}

func TestNamedQuestFactsGroupTagsByTitleAndHeading(t *testing.T) {
	ds := store.NewDir("../../testdata/places_snapshot")
	for _, tc := range []struct{ q, want string }{
		{"Is Panther Mastery a group quest?", `Panther Mastery: level 40, faction horde, heading "Stranglethorn Vale", tag group`},
		{"How many players do I need for Tharil'zun?", `Tharil'zun: level 25, faction alliance, heading "Redridge Mountains", tag group`},
		{"Which quests in Redridge Mountains need a group?", "Shadow Magic (level 23, group tag, alliance); Tharil'zun (level 25, group tag, alliance)"},
		{"How many players do I need for the Scarlet Monastery quests?", "A dungeon takes a party of 5 players"},
	} {
		if got := NamedQuestFacts(ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("NamedQuestFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
		if !GuideLookup(tc.q) && !NamedQuestGroupGuide(ds, tc.q) {
			t.Errorf("no guide page may be read for %q", tc.q)
		}
	}
	if got := NamedQuestFacts(ds, "What is the best mage spell?"); strings.Contains(got, "Elite and group quests") {
		t.Errorf("a question that is no group question got the group line: %s", got)
	}
}

func TestXPFactsColourAndGapOfTheCharacter(t *testing.T) {
	level := func(n int) character.Character { return character.Character{Level: &n} }
	for _, tc := range []struct {
		q     string
		level int
		want  string
	}{
		{"Which colour is a level 36 quest for a level 33 player?", 45, "A level 36 creature or quest is orange for a level 33 character"},
		{"Quest in my log is level 22, what colour is it?", 18, "A level 22 creature or quest is orange for a level 18 character"},
		{"Is a level 41 quest yellow at level 47?", 45, "A level 41 creature or quest is green for a level 47 character"},
		{"Quest XP penalty if I'm 7 levels above the quest?", 38, "A level 31 quest gives a level 38 character 60% of its XP"},
		{"What percent XP do I get from a quest 9 levels below me?", 38, "A level 29 quest gives a level 38 character 20% of its XP"},
		{"What is a quest 7 levels above me worth?", 38, "A level 45 quest gives a level 38 character 100% of its XP"},
	} {
		if got := XPFacts(level(tc.level), tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("XPFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
}
