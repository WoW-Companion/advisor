package ask

import "testing"

// The wordings a recipe colour, a profession tool, a boss's loot, a repair and a weapon choice are asked in, which the facts must catch.
func TestSkillColourWordings(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"How high can I keep making Copper Bracers before they stop counting?", true},
		{"At what skill do Copper Bracers stop being worth crafting?", true},
		{"When does Smelt Iron stop being a skill-up?", true},
		{"Where do I keep making my bracers?", false},
		{"How many kills does a quest count?", false},
	} {
		if got := skillColorAsk.MatchString(tc.q); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.q, got, tc.want)
		}
	}
}

func TestSkillNumberBesideProfession(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"Is Runed Copper Rod yellow at enchanting 8?", "8"},
		{"Does Bolt of Linen Cloth still give skill at 60 tailoring?", "60"},
		{"What colour is Linen Bandage with 70 first aid?", "70"},
		{"Is Copper Bracers orange at skill 12?", "12"},
	} {
		m := skillAtNumber.FindAllStringSubmatch(tc.q, -1)
		if len(m) != 1 {
			t.Errorf("%q: %d skill numbers, want one", tc.q, len(m))
			continue
		}
		got := ""
		for _, g := range m[0][1:] {
			got += g
		}
		if got != tc.want {
			t.Errorf("%q: skill %q, want %q", tc.q, got, tc.want)
		}
	}
}

func TestToolWordings(t *testing.T) {
	for _, tc := range []struct {
		q, prof string
		want    bool
	}{
		{"What do I need before I can mine?", "Mining", true},
		{"What do I need to start skinning?", "Skinning", true},
		{"What do I need to skin beasts?", "Skinning", true},
		{"Can an enchanter use one rod for every enchant?", "Enchanting", true},
		{"How many rods does an enchanter need?", "Enchanting", true},
		{"What do I need to finish the quest at the mine?", "Mining", false},
		{"Is the mine in Dun Morogh safe?", "Mining", false},
	} {
		asked := toolAsk.MatchString(tc.q) || toolNeedAsk.MatchString(tc.q) && !toolNeedNot.MatchString(tc.q)
		named := false
		for _, p := range toolProfessions {
			if p.name == tc.prof && p.words.MatchString(tc.q) {
				named = true
			}
		}
		if got := asked && named; got != tc.want {
			t.Errorf("%q: %v, want %v", tc.q, got, tc.want)
		}
	}
}

func TestBossLootWordings(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"Does Edwin VanCleef have a dagger a rogue can use?", true},
		{"Is there a good wand from Scarlet Monastery bosses?", true},
		{"Which bow comes from a Razorfen Kraul boss?", true},
		{"What does Edwin VanCleef drop?", true},
		{"Where do I get leather in Elwynn Forest?", true}, // asked: the facts add a line only when a boss or a dungeon is named
		{"Where is the mage trainer in Stormwind?", false},
	} {
		if got := bossLootAsked(tc.q); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.q, got, tc.want)
		}
	}
	for _, q := range []string{"Is Lord Cobrahn's loot good for casters?", "Is Lord Cobrahn’s loot good for casters?"} {
		if got := bossPossessive.ReplaceAllString(q, "$1"); got != "Is Lord Cobrahn loot good for casters?" {
			t.Errorf("%q: %q keeps the possessive", q, got)
		}
	}
}

func TestRepairWordings(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"Closest place to fix my robe in Silverpine Forest?", true},
		{"Where can I get my boots mended in Darkshire?", true},
		{"Where can I get my armor fixed in Darkshire?", true},
		{"Can I fix a bug in my addon?", false},
		{"Where do I buy a robe in Stormwind?", false},
	} {
		if got := repairAsk.MatchString(tc.q); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.q, got, tc.want)
		}
	}
}

func TestWeaponChoiceWordings(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"Which melee weapon type should a fury warrior use at level 40?", true},
		{"Dagger or sword for an assassination rogue?", true},
		{"Should a hunter use a bow or a gun in leveling?", true},
		{"Is a staff or a wand better for a mage?", true},
		{"Can a priest use a mace?", false},
		{"Where do I train two-handed axes?", false},
		{"Which weapon enchant should an enhancement shaman use?", false},
		{"Best dungeon for a rogue to find a sword?", false},
		{"What weapon skill does a warrior learn first?", false},
	} {
		if got := weaponChoiceFor(tc.q); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.q, got, tc.want)
		}
	}
}
