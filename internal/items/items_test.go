package items

import "testing"

func TestUnobtainable(t *testing.T) {
	for _, tc := range []struct {
		name  string
		label string // "" for an obtainable item
	}{
		{"DNT HEAD", "DNT"},
		{"  dnt Sword", "DNT"},
		{"Deprecated Battle Chain Pauldrons", "Deprecated"},
		{"deprecated Thing", "Deprecated"},
		{"[PH] Mace", "[PH]"},
		{"PH Cloak", "PH "},
		{"OLD Dagger", "OLD"},
		{"zzOld Shield", "zz"},
		{"ZZ Boots", "ZZ"},
		{"Test Ring", "Test "},
		{"TEST-Helm", "TEST"},
		{"QA Staff", "QA "},
		{"PVP TEST Alliance Ear", "PVP TEST"},
		{"PVP TEST Horde Ear", "PVP TEST"},
		{"Monster - Sword, Axe", "Monster -"},
		{"Unused Wand", "Unused"},
		{"Sword (DNT)", "(DNT)"},
		{"Sword [DNT]", "[DNT]"},
		{"Blade of DEPRECATED", "DEPRECATED"},
		{"A Placeholder Item", "PLACEHOLDER"},
		{"Cloaked Hood TEST", "Test word"},
		{"Ring of Righteous Flame (TEST)", "Test word"},
		{"Fast Test Thrown", "Test word"},
		{"5% Test Speed Boots", "Test word"},
		{"Twain TEST Cloak", "Test word"},
		{"Torka's Egg Cracker [UNUSED]", "UNUSED word"},
		{"Blessed Qiraji Naturalist Staff UNUSED", "UNUSED word"},
		{"Ahn'Qiraj Wand [PH]", "PH word"},
		{"Nax PH Crit Plate Shoulders", "PH word"},
		{"Large Moneybag (old)", "(old)"},
		{"(OLD)Heavy Throwing Axe", "(old)"},
		// Real items the words merely appear in.
		{"High Test Eternium Fishing Line", ""},
		{"Grasp of the Old God", ""},
		{"Ratty Old Belt", ""},
		{"Protester's Cloak", ""},
		{"Phase Blade", ""},
		{"Attested Ring", ""},
		{"Old Blanchy's Blanket", ""},
		{"Old Towsel", ""},
		{"PVP Trinket", ""},
		{"Testament of Light", ""},
		{"Test of Endurance", ""},
		{"Phoenix Feather", ""},
		{"Dntfoo", ""},
		{"Zzzyxas' Insignia", ""},
		{"Unusual Gem", ""},
		{"Qaldor's Blade", ""},
		{"Thunderfury, Blessed Blade of the Windseeker", ""},
		{"", ""},
	} {
		if got := Match(tc.name); got != tc.label {
			t.Errorf("Match(%q) = %q, want %q", tc.name, got, tc.label)
		}
		if Unobtainable(tc.name) != (tc.label != "") {
			t.Errorf("Unobtainable(%q) disagrees with Match", tc.name)
		}
	}
}
