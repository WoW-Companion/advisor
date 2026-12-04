package ask

import (
	"strings"
	"testing"
)

func TestLimitFactsExplorationXPRespecAndWorldDropWordings(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"How much XP do I get from exploring Elwynn Forest?", "Zone exploration XP:"},
		{"Does discovering zones give experience?", "Zone exploration XP:"},
		{"Do I get XP for finding new locations?", "Zone exploration XP:"},
		{"How much XP is it to uncover the whole map of Duskwood?", "Zone exploration XP:"},
		{"Is exploring worth it for leveling XP?", "Zone exploration XP:"},
		{"How much experience does a new area discovery give at level 30?", "Zone exploration XP:"},
		{"How much gold for the sixth talent reset?", "Gold and fees:"},
		{"What does a spec reset cost after five resets?", "Gold and fees:"},
		{"What gear drops in the world at level 30?", "Drop chances and world drops:"},
		{"Any good blue drops from regular mobs in Hillsbrad?", "Drop chances and world drops:"},
	} {
		if got := LimitFacts(tc.q); !strings.Contains(got, tc.want) || !strings.Contains(got, "Say so") {
			t.Errorf("LimitFacts(%q) = %q, want %q", tc.q, got, tc.want)
		}
	}
	// the discovery line answers a discovery question once: the experience-per-level line is no second line for it
	if got := LimitFacts("How much experience does a new area discovery give at level 30?"); strings.Contains(got, "Experience per level:") {
		t.Errorf("a discovery question also got the experience-per-level line: %q", got)
	}
	for _, q := range []string{"How much XP do I need for level 30?", "Which dungeon should I explore at level 40?", "How do I discover new recipes?", "What is the best way to explore Tanaris?", "How do I reset my UI?"} {
		got := LimitFacts(q)
		for _, topic := range []string{"Zone exploration XP:", "Drop chances and world drops:"} {
			if strings.Contains(got, topic) {
				t.Errorf("LimitFacts(%q) = %q, want no %s", q, got, topic)
			}
		}
	}
}

func TestMasterAskWeaponSkillTrainingWordings(t *testing.T) {
	for _, q := range []string{"Is weapon skill training free?", "Does weapon skill training cost anything?", "Where is the weapon skill trainer in Orgrimmar?", "Is it free to learn a weapon skill?"} {
		if !masterAsk.MatchString(q) {
			t.Errorf("masterAsk does not match %q", q)
		}
	}
	for _, q := range []string{"Is Elixir of Giant Growth free to learn?", "What is the best weapon skill for a rogue?"} {
		if masterAsk.MatchString(q) {
			t.Errorf("masterAsk matches %q", q)
		}
	}
}
