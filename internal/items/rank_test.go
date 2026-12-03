package items

import "testing"

func TestRankFaction(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"Knight-Captain's Chain Girdle", "Alliance"}, {"Sergeant Major's Plate Wristguards", "Alliance"}, {"Grand Marshal's Longsword", "Alliance"},
		{"Blood Guard's Mail Grips", "Horde"}, {"Legionnaire's Mail Cinch", "Horde"}, {"First Sergeant's Silk Cuffs", "Horde"}, {" High Warlord's Cleaver", "Horde"},
		{"Sergeant's Cloak", ""}, {"Knightly Longsword", ""}, {"Knight's Boots", ""}, {"Champion's Legplates", ""}, {"Mantle of Honor", ""}, {"", ""},
	} {
		if got := RankFaction(tc.name); got != tc.want {
			t.Errorf("RankFaction(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
	for _, tc := range []struct {
		name, faction string
		want          bool
	}{
		{"Knight-Captain's Chain Girdle", "Horde", true}, {"Knight-Captain's Chain Girdle", "alliance", false}, {"Blood Guard's Mail Grips", "Alliance", true},
		{"Blood Guard's Mail Grips", "", false}, {"Knightly Longsword", "Horde", false},
	} {
		if got := WrongFaction(tc.name, tc.faction); got != tc.want {
			t.Errorf("WrongFaction(%q, %q) = %v, want %v", tc.name, tc.faction, got, tc.want)
		}
	}
}

func TestRankSetFaction(t *testing.T) {
	for _, tc := range []struct {
		set    string
		pieces []string
		want   string
	}{
		{"Lieutenant Commander's Aegis", []string{"Premier Luminous Breastplate"}, "Alliance"},
		{"Champion's Battlegear", []string{"Premier Mortarplate Armor"}, "Horde"},
		{"Champion's Regalia", []string{"Blood Guard's Silk Footwraps", "Champion's Silk Hood"}, "Horde"},
		{"Dreadmist Raiment", []string{"Dreadmist Robe"}, ""},
		{"Imperial Plate", []string{"Imperial Plate Belt"}, ""},
	} {
		if got := RankSetFaction(tc.set, tc.pieces); got != tc.want {
			t.Errorf("RankSetFaction(%q) = %q, want %q", tc.set, got, tc.want)
		}
	}
}
