package ask

import (
	"strings"
	"testing"
)

// TestTalentPointWordings: a question of how many points a level lets the player spend gets the talent point rule and the points of the level it names, and a question of what a tier needs does not.
func TestTalentPointWordings(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"At level 25 how many points can I spend in talents?", "A level 25 character has 16 talent points in all."},
		{"How many points can I put in talents at level 33?", "A level 33 character has 24 talent points in all."},
		{"How many talents can I pick at level 20?", "A level 20 character has 11 talent points in all."},
	} {
		if got := LimitFacts(tc.q); !strings.Contains(got, "Talent points:") || !strings.Contains(got, tc.want) {
			t.Errorf("LimitFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
	for _, q := range []string{"How many points do I need in the tree to open tier 3?", "How many unspent talent points do I have?"} {
		if got := LimitFacts(q); strings.Contains(got, "Talent points:") {
			t.Errorf("LimitFacts(%q) adds the talent point rule:\n%s", q, got)
		}
	}
}

// TestRewardChoiceWithoutTheWordReward: a question of which item to take from a quest or at its turn-in is a reward question, a question of which quest to take is not.
func TestRewardChoiceWithoutTheWordReward(t *testing.T) {
	for q, want := range map[string]bool{
		"Which item should I choose from the quest?":      true,
		"What should I pick when I turn in the quest?":    true,
		"Which choice is best at turn-in?":                true,
		"Which turn-in item is better?":                   true,
		"I can choose one item from the quest, which?":    true,
		"Which quest item is an upgrade for me?":          true,
		"Which quest should I take from the quest giver?": false,
		"Which quest log addon should I pick?":            false,
		"What quest should I do at level 20?":             false,
		"Which item should I buy from the vendor?":        false,
	} {
		if got := rewardChoiceAsk.MatchString(q) && !rewardChoiceNot.MatchString(q); got != want {
			t.Errorf("reward choice question %q = %v, want %v", q, got, want)
		}
	}
}

// TestDungeonForGearIsABossLootQuestion: a dungeon asked about beside gear, a piece or a weapon is a question of its bosses' loot; a check of the character's own gear is not.
func TestDungeonForGearIsABossLootQuestion(t *testing.T) {
	for q, want := range map[string]bool{
		"What dungeon should I run to get gear for my mage?": true,
		"Best dungeon for a rogue to get gear?":              true,
		"Which dungeon has a good weapon for a priest?":      true,
		"Is my gear good enough for Deadmines?":              false,
		"What dungeon should I run at level 30?":             false,
	} {
		if got := bossLootAsked(q) && bossLootGeneric(q); got != want {
			t.Errorf("boss loot question %q = %v, want %v", q, got, want)
		}
	}
}

// TestEliteTagInTheQuestLogIsAQuestQuestion: the (Elite) or (Group) tag of the quest log is the quest's, not a creature's.
func TestEliteTagInTheQuestLogIsAQuestQuestion(t *testing.T) {
	for _, q := range []string{"What does the (Elite) tag mean in the quest log?", "What does the Elite tag on a quest mean?"} {
		if !questGroupAsk.MatchString(q) || !rareNotCreature.MatchString(q) {
			t.Errorf("%q is not read as an elite or group quest question", q)
		}
	}
	if q := "What does the (Group 5) tag mean on a quest?"; !questGroupAsk.MatchString(q) {
		t.Errorf("%q is not read as a group quest question", q)
	}
}
