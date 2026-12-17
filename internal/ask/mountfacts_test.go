package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

func TestMountGoalFactsNameTheTrainer(t *testing.T) {
	lvl, gold := 32, 917059
	c := character.Character{Level: &lvl, Money: &gold, Class: "ROGUE", Race: "Skyborne", Faction: "Horde", SkillsCaptured: true}
	for _, q := range []string{"How close am I to my mount?", "When do I get a mount?", "how much is riding?", "where do I learn to ride?"} {
		if got := MountGoalFacts(c, q); !strings.Contains(got, "Genn Fairweather") || !strings.Contains(got, "Zephras Isle") {
			t.Errorf("%q: %q", q, got)
		}
	}
	if got := MountGoalFacts(c, "what is the best axe"); got != "" {
		t.Errorf("unrelated question: %q", got)
	}
}
