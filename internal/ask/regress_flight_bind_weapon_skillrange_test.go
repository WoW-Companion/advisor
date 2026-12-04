package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type skillRangeRow struct {
	SpellID    int32  `parquet:"spell_id"`
	Name       string `parquet:"name"`
	Skill      string `parquet:"skill_line_name"`
	LearnSkill int32  `parquet:"learn_skill"`
	Source     string `parquet:"learn_skill_source"`
	Yellow     int32  `parquet:"yellow_skill"`
	Grey       int32  `parquet:"grey_skill"`
	Creates    int32  `parquet:"creates_item_id"`
}

type skillRangeItem struct {
	ID   int32  `parquet:"id"`
	Name string `parquet:"name"`
}

// TestSkillColorFactsSkillRangeWordings: a skill range, a skill up range, the skill levels of a recipe's skill-ups and the skill at which to stop making a recipe are colour questions for the recipe named.
func TestSkillColorFactsSkillRangeWordings(t *testing.T) {
	ds := store.New(store.ReaderSource{"recipes": table(t, []skillRangeRow{
		{1, "Smelt Bronze", "Mining", 15, "estimate", 65, 115, 2841}, {2, "Runecloth Bag", "Tailoring", 215, "recipe_item", 230, 260, 14046},
		{3, "Copper Dagger", "Blacksmithing", 25, "estimate", 65, 105, 7166}, {4, "Smelt Tin", "Mining", 25, "estimate", 50, 75, 3576},
	}), "items": table(t, []skillRangeItem{{2841, "Bronze Bar"}, {3576, "Tin Bar"}})})
	for _, tc := range []struct{ q, want string }{
		{"What skill range gives skill-ups for Bronze Bar?", "Smelt Bronze (Mining): orange about 15 to 64, yellow 65 to 89, green 90 to 114, grey from 115"},
		{"What's the skill up range for Runecloth Bag?", "Runecloth Bag (Tailoring): orange 215 to 229, yellow 230 to 244, green 245 to 259, grey from 260"},
		{"Between which skill levels should I make Copper Dagger?", "Copper Dagger (Blacksmithing): orange about 25 to 64"},
		{"At which skill do I stop making Smelt Tin?", "Smelt Tin (Mining): orange about 25 to 49, yellow 50 to 61, green 62 to 74, grey from 75"},
	} {
		if got := SkillColorFacts(ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("SkillColorFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
	// a skill range with no recipe in it is no recipe question
	for _, q := range []string{"What skill range does Journeyman mining cover?", "What are the skill levels of the ranks?"} {
		if got := SkillColorFacts(ds, q); got != "" {
			t.Errorf("SkillColorFacts(%q) = %q, want none", q, got)
		}
	}
}

// TestWeaponFactsMasterListMarksOtherClassSkills: the Weapon Masters of a city, asked with no skill named, are listed with each skill the character's class cannot learn marked; a question about another class marks none.
func TestWeaponFactsMasterListMarksOtherClassSkills(t *testing.T) {
	c := weaponPriest()
	c.SkillsCaptured, c.Skills = false, nil
	got := WeaponFacts(c, weaponDS(t), "Which weapon master do I visit in Undercity?")
	if !strings.Contains(got, "Archibald in Undercity, War Quarter: Daggers (10s), Polearms (10s) [the class cannot learn it]") {
		t.Errorf("a priest's list of the Undercity master does not mark the skill it cannot learn:\n%s", got)
	}
	if strings.Contains(got, "a master teaches no skill the class cannot learn") {
		t.Errorf("the list claims a master teaches no skill the class cannot learn:\n%s", got)
	}
	got = WeaponFacts(c, weaponDS(t), "Which weapon master in Undercity do rogues visit?")
	if !strings.Contains(got, "Polearms (10s)") || strings.Contains(got, "Polearms (10s) [the class cannot learn it]") {
		t.Errorf("a question about another class marked that class's skills:\n%s", got)
	}
}

// TestWeaponFactsHaveToTrainAStartSkill: asked whether a skill has to be trained, a start skill no master teaches is said to be no skill to train.
func TestWeaponFactsHaveToTrainAStartSkill(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"weapon_skills":  parquetOf(t, []startSkillRow{{5, 228, "Wands", true, true, 1}, {5, 136, "Staves", true, false, 1}}),
		"weapon_masters": parquetOf(t, []masterRow{{NPC: 1, Name: "Hanashi", Faction: "Horde", City: "Orgrimmar", Place: "Valley of Honor", X: 50, Y: 50, Skills: []int32{136}, Cost: []int32{1000}, MinLevel: []int16{1}}}),
	})
	c := character.Character{Class: "PRIEST", Faction: "Horde"}
	if got := WeaponFacts(c, ds, "Does a priest have to train wands?"); !strings.Contains(got, "Wands: the class starts knowing it and no Weapon Master teaches it") {
		t.Errorf("a have-to-train question lost the start skill line:\n%s", got)
	}
}

// TestLimitFactsFlightBindSkillRiseWordings: the bind of the hearthstone asked as "my bind" or "bound to an inn", a flight asked as "fly me", and a weapon skill's rise asked as "level my axes skill" get their lines.
func TestLimitFactsFlightBindSkillRiseWordings(t *testing.T) {
	for _, tc := range []struct{ q, mark string }{
		{"What happens to my bind when I use a new inn?", "Hearthstone:"},
		{"Can I be bound to two inns at once?", "Hearthstone:"},
		{"Do I lose my bind if I log out?", "Hearthstone:"},
		{"Can bats fly me from Undercity to Silverpine?", "Flight paths:"},
		{"How do I level my axes skill fast?", "Weapon skill levels:"},
		{"How do I increase my skill with swords?", "Weapon skill levels:"},
		{"How do I raise my skill for maces as a priest?", "Weapon skill levels:"},
		{"Do skill points for weapons increase when I fight bigger mobs?", "Weapon skill levels:"},
	} {
		if f := LimitFacts(tc.q); !strings.Contains(f, tc.mark) {
			t.Errorf("LimitFacts(%q) lacks %q:\n%s", tc.q, tc.mark, f)
		}
	}
	// near wordings that ask something else add no such line
	for _, tc := range []struct{ q, mark string }{
		{"What is the bind on pickup rule for this item?", "Hearthstone:"},
		{"How do I level my mining skill?", "Weapon skill levels:"},
		{"Can the bat pet fly?", "Flight paths:"},
	} {
		if f := LimitFacts(tc.q); strings.Contains(f, tc.mark) {
			t.Errorf("LimitFacts(%q) wrongly has %q:\n%s", tc.q, tc.mark, f)
		}
	}
}

// TestConsumableEffectGuideIsNoHerbQuestion: the potions an herb goes into are a recipe question, no guide page for what a potion gives; a potion asked for its effect keeps it.
func TestConsumableEffectGuideIsNoHerbQuestion(t *testing.T) {
	if consumableEffectGuide("Which potions use Briarthorn?") {
		t.Error("an herb's potions were taken for a question of what a potion gives")
	}
	if !consumableEffectGuide("Which potions are best for a mage raid?") {
		t.Error("a potion asked for its worth lost its guide page")
	}
}
