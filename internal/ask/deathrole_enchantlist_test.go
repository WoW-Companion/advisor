package ask

import (
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

func TestEnchantSlotListPhrasings(t *testing.T) {
	for _, tc := range []struct {
		q, want string
		skill   int
	}{
		{"Which bracer enchants can I make with 75 Enchanting?", "Bracer", 75},
		{"What chest enchants does an enchanter learn before skill 100?", "Chest", 100},
		{"Which weapon enchants are available at skill 90?", "Weapon", 90},
		{"What boot enchants can I make at 130 Enchanting?", "Boots", 130},
		{"What enchants should I use on my bracers while leveling?", "Bracer", 0},
		{"What enchants can I make at 100 Enchanting?", "*", 100},
		{"What slots can be enchanted?", "slots", 0},
		{"Can I enchant rings?", "Ring", 0},
		{"Which enchants can I do at skill 60 on a cloak?", "Cloak", 60},
		{"What enchants does Enchanting have?", "", 0},
		{"How do I level up my Enchanting?", "", 0},
		{"Can I disenchant a green bracer?", "", 0},
		{"What enchant is best for my level 30 weapon?", "Weapon", 0},
		{"Where do I buy a mace?", "", 0},
	} {
		if got := enchantSlotList(tc.q); got != tc.want {
			t.Errorf("enchantSlotList(%q) = %q, want %q", tc.q, got, tc.want)
		}
		if got := askedSkill(tc.q); got != tc.skill {
			t.Errorf("askedSkill(%q) = %d, want %d", tc.q, got, tc.skill)
		}
	}
}

// a resurrection sickness or a spirit healer's resurrection is no question of which class resurrects or of the level of a resurrection spell.
func TestResurrectionSicknessIsNoResurrectionSpell(t *testing.T) {
	for _, q := range []string{
		"How long does resurrection sickness last?",
		"Do I get resurrection sickness if I run back to my body?",
		"What happens to my gear when the spirit healer resurrects me?",
		"How much does res sickness reduce my stats?",
	} {
		if resurrectWhoAsk.MatchString(notResurrectionSpell(q)) {
			t.Errorf("%q reads as a question of which class resurrects", q)
		}
		if len(spellsNamed(map[string][]string{"Resurrection": {"priest"}}, notResurrectionSpell(q))) > 0 {
			t.Errorf("%q names the Resurrection spell", q)
		}
	}
	for _, q := range []string{"Can another player resurrect me instead of the spirit healer?", "Which classes can resurrect a dead party member?"} {
		if !resurrectWhoAsk.MatchString(notResurrectionSpell(q)) {
			t.Errorf("%q no longer reads as a question of which class resurrects", q)
		}
	}
}

func TestDeathQuestionIsNoLeashOrTravelRoute(t *testing.T) {
	lv := 30
	c := character.Character{Faction: "Horde", Class: "WARRIOR", Level: &lv}
	for _, q := range []string{"Is it better to run back to my corpse or use the spirit healer?", "How far from my body can I be to resurrect?"} {
		if leashAsk.MatchString(q) && !leashNot.MatchString(q) {
			t.Errorf("%q reads as a leash question", q)
		}
		if _, ok := travelRoute(c, nil, nil, q); ok {
			t.Errorf("%q reads as a travel route question", q)
		}
	}
	if !leashAsk.MatchString("How far will the boss chase me before it resets?") || leashNot.MatchString("How far will the boss chase me before it resets?") {
		t.Error("a boss that resets is a leash question")
	}
}

func TestPortNamedByItsFirstWord(t *testing.T) {
	for name, want := range map[string]bool{"Theramore": true, "Theramore Isle": true, "Menethil": true, "Grom'gol": true, "Booty Bay": true, "Orgrimmar": true, "Elwynn Forest": false, "Isle": false, "": false} {
		if got := portNamed(name); got != want {
			t.Errorf("portNamed(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestGroupRolePhrasings(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"Who should tank Deadmines?", "class roles"},
		{"Who can heal Scarlet Monastery?", "class roles"},
		{"Which specs can tank in a leveling dungeon?", "role not spec"},
		{"Which spec should I level in as a healer?", "leveling spec"},
		{"Is it fine to have two healers in a 5-man dungeon?", "group roles"},
		{"Can I bring a second tank to Wailing Caverns?", "group roles"},
		{"Where can I buy a healing potion?", ""},
	} {
		got := ""
		switch {
		case whoRoleAsk.MatchString(tc.q):
			got = "class roles"
		case specRoleCan.MatchString(tc.q):
			got = "role not spec"
		case talentSpecAsk.MatchString(tc.q):
			got = "leveling spec"
		case rolesAsk.MatchString(tc.q):
			got = "group roles"
		}
		if got != tc.want {
			t.Errorf("%q: %q, want %q", tc.q, got, tc.want)
		}
	}
	for _, q := range []string{"Which classes can tank?", "Which classes can heal a dungeon?"} {
		if !classRoleAsk.MatchString(q) || raceWordRE.MatchString(q) {
			t.Errorf("%q must be a role question with no race", q)
		}
	}
	if q := "Which races can be a priest and heal?"; !raceWordRE.MatchString(q) {
		t.Errorf("%q names a race", q)
	}
}
