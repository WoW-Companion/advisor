package ask

import (
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

func TestFormAndStoneAlias(t *testing.T) {
	for _, tc := range []struct {
		q, class, want string
		stone          bool
	}{
		{"At what level can a druid become a bear?", "", "At what level can a druid bear Form?", false},
		{"What level can I turn into a cat?", "DRUID", "What level can I cat Form?", false},
		{"When does a druid shift into a dire bear?", "", "When does a druid dire bear Form?", false},
		{"When can I turn into a cat?", "MAGE", "When can I turn into a cat?", false}, // a mage has no form
		{"Can a hunter become a cat?", "", "Can a hunter become a cat?", false},       // the question names another class
		{"When can warlocks make Healthstones?", "", "When can warlocks Create Healthstone?", true},
		{"What level can I create a Firestone?", "WARLOCK", "What level can I Create Firestone?", true},
		{"Can a mage make a Healthstone?", "MAGE", "Can a mage make a Healthstone?", true}, // a mage makes none
	} {
		c := character.Character{Class: tc.class}
		got := formSpellAlias(c, tc.q)
		if tc.stone {
			got = stoneSpellAlias(c, tc.q)
		}
		if got != tc.want {
			t.Errorf("%q (%s): %q, want %q", tc.q, tc.class, got, tc.want)
		}
	}
}

func TestPortalGroupWording(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"Which mage spell takes my group to Stormwind?", true},
		{"What spell opens a gate to Orgrimmar?", true},
		{"Which mage level gets the spell that sends the party to Undercity?", true},
		{"What opens the gate to Ahn'Qiraj?", false},
		{"Who takes the group to Blackrock Depths?", false},
	} {
		if got := portalGroupCity.MatchString(tc.q); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.q, got, tc.want)
		}
	}
}
