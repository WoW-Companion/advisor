package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

func TestTierSentence(t *testing.T) {
	l := []tierRow{{name: "A", level: 1}, {name: "B", level: 12}, {name: "C", level: 35}}
	for _, tc := range []struct {
		level int
		want  string
	}{
		{0, "name no tier"},
		{5, "highest potion tier the character may use is A (level 1); the next, B, needs level 12"},
		{30, "is B (level 12); the next, C, needs level 35"},
		{60, "is C (level 35); no higher tier is in the data"},
	} {
		if got := tierSentence(l, tc.level, "potion"); !strings.Contains(got, tc.want) {
			t.Errorf("level %d: %q lacks %q", tc.level, got, tc.want)
		}
	}
	if got := tierSentence(l[1:], 3, "potion"); !strings.Contains(got, "no potion tier is open yet") {
		t.Errorf("below the lowest tier: %q", got)
	}
}

func TestTierLevel(t *testing.T) {
	lv := 40
	c := character.Character{Level: &lv}
	for _, tc := range []struct {
		text string
		c    character.Character
		want int
	}{
		{"which potion at level 30?", c, 30},
		{"which potion should I use?", c, 40},
		{"which potion should I use?", character.Character{}, 0},
	} {
		if got := tierLevel(tc.c, tc.text); got != tc.want {
			t.Errorf("%q: level %d, want %d", tc.text, got, tc.want)
		}
	}
}

func TestConsumableTierFactsSkipsOtherQuestions(t *testing.T) {
	lv := 40
	c := character.Character{Class: "MAGE", Level: &lv}
	ds := store.NewDir("../../testdata/consumables_snapshot")
	for _, q := range []string{
		"What level does a Major Healing Potion need?",           // a named potion's level: the consumable line answers it
		"Do health potions and mana potions share a cooldown?",   // the potion line
		"Which food gives the most stamina?",                     // a buff food: the dish line
		"Which fire protection potion is best for Magmadar?",     // a protection potion
		"What food should I feed my wolf pet?",                   // the pet's diet
		"Which flask should I use at level 60?",                  // no potion tier
		"What is the best Cooking recipe for water at level 40?", // a recipe
	} {
		if got := ConsumableTierFacts(c, ds, q); got != "" {
			t.Errorf("%q: got a tier line %q", q, got[:60])
		}
	}
	if got := ConsumableTierFacts(c, ds, "Which healing potion should I use at level 30?"); !strings.Contains(got, "Greater Healing Potion (level 21)") {
		t.Errorf("healing potion at level 30: %q", got)
	}
	if got := ConsumableTierFacts(c, nil, "Which healing potion should I use at level 30?"); got != "" {
		t.Errorf("no dataset: %q", got)
	}
}

func TestBandageLadderEstimatedLearnSkill(t *testing.T) {
	rows := []store.Row{
		{"name": "Mageweave Bandage", "learn_skill": int64(210), "yellow_skill": int64(210), "grey_skill": int64(270)},
		{"name": "Heavy Mageweave Bandage", "learn_skill": int64(200), "learn_skill_source": "estimate", "yellow_skill": int64(240), "grey_skill": int64(300)},
		{"name": "Linen Bandage", "learn_skill": int64(1), "learn_skill_source": "estimate", "yellow_skill": int64(30), "grey_skill": int64(60)},
	}
	got := bandageLadder(rows, "which bandage should I make at first aid 230")
	for _, want := range []string{"the highest is Mageweave Bandage", "Not counted as open: Heavy Mageweave Bandage (estimated at 200, yellow 240)", "Linen Bandage, Mageweave Bandage"} {
		if !strings.Contains(got, want) {
			t.Errorf("at 230: %q lacks %q", got, want)
		}
	}
	if got := bandageLadder(rows, "which bandage should I make at first aid 245"); !strings.Contains(got, "the highest is Heavy Mageweave Bandage") || strings.Contains(got, "Not counted") {
		t.Errorf("at 245 (yellow reached): %q", got)
	}
}

func TestBandageAndBagAndResistanceWordings(t *testing.T) {
	if !bandageSkillAsk.MatchString("What bandage should I be making at first aid 275?") || !recipeAsk.MatchString("What bandage should I be making at first aid 275?") {
		t.Error("making a bandage at a skill is a bandage-for-skill question")
	}
	for _, q := range []string{"Which bags can a vendor sell me?", "Where do I buy a Small Brown Pouch?", "Where can I buy a bigger bag?"} {
		if !strings.Contains(LimitFacts(q), "Bag and bank size:") {
			t.Errorf("%q: no bag size line", q)
		}
	}
	if !resistGearWord.MatchString("Is fire resistance worth wearing in Blackrock Depths?") {
		t.Error("wearing resistance is a gear question")
	}
}
