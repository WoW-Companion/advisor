package mount

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

func hero(level int, class string, copper int) character.Character {
	return character.Character{Key: "R:Zehen", Realm: "R", Level: &level, Class: class, Race: "Skyborne", Faction: "Horde", Money: &copper, SkillsCaptured: true,
		Skills: []character.Skill{{Name: "Lockpicking"}}}
}

func TestLine(t *testing.T) {
	honored := 6
	hon := hero(32, "ROGUE", 917059)
	hon.Money = ptr(1000000)
	hon.Reputations = []character.Reputation{{Name: "Skyborne", Standing: &honored}}
	noSkills := hero(32, "ROGUE", 917059)
	noSkills.SkillsCaptured, noSkills.Skills = false, nil
	riding := hero(40, "ROGUE", 1000000)
	riding.Skills = append(riding.Skills, character.Skill{Name: "Riding"})
	alt := hero(32, "ROGUE", 917059)
	alt.Money = ptr(917059)
	for _, tc := range []struct {
		name string
		c    character.Character
		want string // substring; "" means no line at all
	}{
		{"short at 32", hero(32, "ROGUE", 917059), "Mount at 40: 91g 70s of 100g, 8g 30s to go (90g at Honored with Zephras Isle)"},
		{"honored has it", hon, "Mount at 40: you have the 90g (Honored discount). Keep it for level 40"},
		{"40 and short", hero(40, "ROGUE", 917059), "Mount: 8g 30s short of 100g"},
		{"level 25", hero(25, "ROGUE", 917059), ""},
		{"no skills section", noSkills, ""},
		{"riding learned", riding, ""},
		{"paladin", hero(36, "PALADIN", 0), ""},
		{"warlock", hero(36, "WARLOCK", 0), ""},
		{"ready at 40", hero(40, "ROGUE", 1000000), ""},
	} {
		if got := Of(tc.c, nil).Line(); (tc.want == "" && got != "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
	other := hero(50, "MAGE", 1400000)
	other.Key = "R:Alt"
	if got := Of(alt, []character.Character{other, alt}).Line(); !strings.Contains(got, ", your alts hold 140g") {
		t.Errorf("alts: %q", got)
	}
}

func TestClassQuestAtForty(t *testing.T) {
	if got := Of(hero(40, "PALADIN", 0), nil).ClassLine(); !strings.Contains(got, "paladin class quest") {
		t.Errorf("paladin at 40: %q", got)
	}
	if got := Of(hero(36, "WARLOCK", 0), nil).ClassLine(); got != "" {
		t.Errorf("warlock at 36: %q", got)
	}
}

func TestDipsIntoMountMoney(t *testing.T) {
	if !Dips(hero(37, "ROGUE", 1100000), 300000) {
		t.Error("30g from 110g at 37 should dip")
	}
	if Dips(hero(37, "ROGUE", 1400000), 300000) || Dips(hero(33, "ROGUE", 1100000), 300000) {
		t.Error("110g left, or under level 35, should not dip")
	}
}

func TestAnswerNamesTheTrainer(t *testing.T) {
	got := Of(hero(32, "ROGUE", 917059), nil).Answer("")
	for _, w := range []string{"Genn Fairweather", "Zephras Isle", "8g 30s short", "1,000g"} {
		if !strings.Contains(got, w) {
			t.Errorf("answer misses %q: %s", w, got)
		}
	}
	d := hero(32, "ROGUE", 917059)
	d.Race = "Draenei"
	if got := Of(d, nil).Answer(""); !strings.Contains(got, "ask in The Exodar") {
		t.Errorf("race with no row: %s", got)
	}
}

func ptr(i int) *int { return &i }
