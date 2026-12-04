package ask

import "testing"

func TestProfGoldFacts(t *testing.T) {
	for q, want := range map[string]bool{
		"When should I stop leveling mining and just sell the ore for gold?": true,
		"Is it worth leveling tailoring to 300 for gold?":                    true,
		"Should I level blacksmithing or sell my bars?":                      true,
		"Which profession is best to level for gold?":                        true,
		"How do I level mining from 1 to 75?":                                false,
		"How much gold does the mining trainer charge?":                      false,
		"Where do I sell my gray items?":                                     false,
	} {
		if got := len(profGoldFacts(q)) == 1; got != want {
			t.Errorf("profGoldFacts(%q) = %v, want %v", q, got, want)
		}
	}
}

func TestClassProfessionAsk(t *testing.T) {
	for q, want := range map[string]bool{
		"Which professions should a mage take?":      true,
		"What are the best professions for a rogue?": true,
		"Where is the mage trainer?":                 false,
	} {
		if got := classProfessionAsk.MatchString(q) && len(talentClassesIn(q)) == 1; got != want {
			t.Errorf("class profession ask %q = %v, want %v", q, got, want)
		}
	}
}
