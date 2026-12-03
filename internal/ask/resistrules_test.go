package ask

import "testing"

func TestResistanceQuestionKinds(t *testing.T) {
	for _, tc := range []struct {
		q                      string
		rule, need, buff, pots bool
	}{
		{"What is the resistance cap at level 60?", true, false, false, false},
		{"How does resistance reduce damage?", true, false, false, false},
		{"What resistances do I need for Naxxramas?", false, true, false, false},
		{"Do I need resistance for Blackwing Lair?", false, true, false, false},
		{"How much resistance does the Frost Resistance Totem give?", false, false, true, false},
		{"What does the Frost Resistance Totem do?", false, false, true, false},
		{"What level is Frost Resistance Aura?", false, false, false, false},
		{"Where do I get a Greater Shadow Protection Potion?", false, false, false, true},
		{"Is a stun resistance enchant any good?", false, false, false, false},
		{"Do Night Elves have nature resistance?", false, false, false, false},
	} {
		if got := resistRuleAsked(tc.q); got != tc.rule {
			t.Errorf("%q: rule %v, want %v", tc.q, got, tc.rule)
		}
		if got := resistNeedAsk.MatchString(tc.q) && ResistanceGearAsked(tc.q); got != tc.need {
			t.Errorf("%q: need %v, want %v", tc.q, got, tc.need)
		}
		if got := resistBuffAsk.MatchString(tc.q) && !resistSpellLevelAsk.MatchString(tc.q); got != tc.buff {
			t.Errorf("%q: buff %v, want %v", tc.q, got, tc.buff)
		}
		if got := resistPotionAsk.MatchString(tc.q); got != tc.pots {
			t.Errorf("%q: potion %v, want %v", tc.q, got, tc.pots)
		}
	}
}
