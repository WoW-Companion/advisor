package ask

import (
	"strings"
	"testing"
)

func TestCombatRatingLine(t *testing.T) {
	for _, q := range []string{"What is the melee hit cap?", "how much hit do I need", "Should a rogue stack hit or crit?", "is hit better than crit for a mage", "What defense makes a tank uncrittable?",
		"How much defense do I need to be crit immune?", "Is resilience worth it in PvP?", "what is the expertise cap", "what stat should a fury warrior prioritise?", "stat priority for a holy priest"} {
		got := LimitFacts(q)
		if !strings.Contains(got, "Combat ratings and caps:") || !strings.Contains(got, "Say so") {
			t.Errorf("LimitFacts(%q) lacks the combat rating line", q)
		}
		if strings.Contains(got, "Stack size:") {
			t.Errorf("LimitFacts(%q): a stat to stack is no item stack", q)
		}
		if !GuideLookup(q) {
			t.Errorf("GuideLookup(%q) = false: a guide holds the cap", q)
		}
	}
	for _, q := range []string{"what do I get when I hit 40", "how many potions stack", "where do I train weapon skills", "what does the Arcane Resilience talent do", "does Heroic Strike hit harder with a slow weapon",
		"what is the best defense against fire", "which quests can I do at level 20"} {
		if got := LimitFacts(q); strings.Contains(got, "Combat ratings and caps:") {
			t.Errorf("LimitFacts(%q) wrongly has the combat rating line", q)
		}
	}
}

func TestWeaponSkillCapIsNoProfessionRank(t *testing.T) {
	for _, q := range []string{"what is the weapon skill cap at level 40", "how high can my defense skill go at level 50", "what is the max weapon skill for a level 20"} {
		if c := Classify(q, nil, nil); c.Topic == TopicProfession {
			t.Errorf("%q: topic %q subject %q: a weapon skill's cap is no profession rank", q, c.Topic, c.Subject)
		}
		if got := LimitFacts(q); !strings.Contains(got, "Weapon skill levels:") || !GuideLookup(q) {
			t.Errorf("%q: no weapon skill line or no guide lookup", q)
		}
	}
}
