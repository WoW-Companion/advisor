package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type skillUpRecipeRow struct {
	Name       string `parquet:"name"`
	Skill      string `parquet:"skill_line_name"`
	LearnSkill int32  `parquet:"learn_skill"`
	Source     string `parquet:"learn_skill_source"`
	Yellow     int32  `parquet:"yellow_skill"`
	Grey       int32  `parquet:"grey_skill"`
}

// "get first aid to 150", "from cooking 100 to 150" and "get to level 20" name a skill or a level, no place: no travel route is built for them, and a real destination still gets one.
func TestSkillNumberIsNoTravelDestination(t *testing.T) {
	c := character.Character{Faction: "Horde", Class: "MAGE"}
	for _, q := range []string{
		"How do I get first aid to 150?", "What is the fastest way to get cooking to 225?", "How do I get from cooking 100 to 150?", "How do I level first aid from 1 to 300?",
		"How do I get to level 20 fast?", "How can I get my fishing skill to 300?", "How do I get to skill 225 in cooking?",
	} {
		if _, ok := travelRoute(c, nil, nil, q); ok {
			t.Errorf("%q: a skill or level was taken for a place", q)
		}
	}
	for _, q := range []string{"How do I get to Orgrimmar?", "What is the fastest way to get to Thunder Bluff from Undercity?"} {
		if _, ok := travelRoute(c, nil, nil, q); !ok {
			t.Errorf("%q: a real destination lost its route", q)
		}
	}
}

// A bandage asked for by the First Aid skill alone ("which bandage is best at first aid 200") has none of the make, skill or learn words, and still gets the ladder and the highest open bandage.
func TestBandageLadderWithoutMakeWords(t *testing.T) {
	ds := store.New(store.ReaderSource{"recipes": table(t, []skillUpRecipeRow{
		{"Linen Bandage", "First Aid", 1, "estimate", 30, 60}, {"Silk Bandage", "First Aid", 150, "trainer", 150, 210}, {"Heavy Silk Bandage", "First Aid", 180, "recipe_item", 180, 240},
		{"Mageweave Bandage", "First Aid", 210, "recipe_item", 210, 270},
	})})
	for _, tc := range []struct{ q, want string }{
		{"Which bandage is best at first aid 200?", "the highest is Heavy Silk Bandage"},
		{"Which bandage do I use at 150 first aid?", "the highest is Silk Bandage"},
		{"What is the best bandage at first aid 100?", "learned at or below that skill are: Linen Bandage"},
	} {
		if got := RecipeSkillFacts(ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("RecipeSkillFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
}

// "What should I cook at cooking 150?" asks the cooking route as "what should I make at this skill" does; a dish asked for no skill is no leveling question.
func TestCookAtSkillIsALevelingQuestion(t *testing.T) {
	r, m := 60, 75
	c := character.Character{Professions: []character.Skill{{Name: "Cooking", Rank: &r, Max: &m}}}
	if got := professionAsked(c, "What should I cook at cooking 150?"); got != "Cooking" {
		t.Errorf("professionAsked = %q, want Cooking", got)
	}
	if got := professionAsked(c, "What should I cook for dinner tonight?"); got != "" {
		t.Errorf("a dinner question was taken for leveling %q", got)
	}
}

// The fisherman is the Fishing profession in a rank question, as the cook is Cooking's.
func TestFishermanNamesFishing(t *testing.T) {
	for _, q := range []string{"What do I need to become an Expert fisherman?", "How does an angler reach Artisan?"} {
		got := professionsNamed(" " + spokenForm(q))
		if len(got) != 1 || got[0] != "Fishing" {
			t.Errorf("professionsNamed(%q) = %v, want [Fishing]", q, got)
		}
	}
}
