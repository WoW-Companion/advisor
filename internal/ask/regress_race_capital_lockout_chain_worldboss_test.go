package ask

import (
	"strings"
	"testing"
)

// A question which capital a race or side uses, or how many capitals there are, gets the faction capitals line and a guide page; a capital asked for its trainers, a way to it or its services keeps the other lines.
func TestFactionCapitalLine(t *testing.T) {
	for _, q := range []string{"What is the Forsaken capital?", "Which city is the Alliance capital?", "Which are the three Horde capitals?", "Is Thunder Bluff a Horde capital?", "How many capital cities are there in classic?", "What city does an undead character belong to?"} {
		if got := LimitFacts(q); !strings.Contains(got, "Faction capitals:") {
			t.Errorf("LimitFacts(%q) has no faction capitals line: %q", q, got)
		}
		if !GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is false, want true: a race's capital is a guide page's", q)
		}
	}
	for _, q := range []string{"Which capital has a Herbalism trainer?", "Which capital is nearest the Barrens?", "How do I get to Orgrimmar?", "Which capital has an auction house?"} {
		if got := LimitFacts(q); strings.Contains(got, "Faction capitals:") {
			t.Errorf("LimitFacts(%q) has a faction capitals line: %q", q, got)
		}
	}
}

// The race and class access line lets the model read a guide page, as the racial and language lines do; a race's ability asked without the word racial gets the racial line.
func TestRaceAccessGuideAndAbilityWording(t *testing.T) {
	for _, q := range []string{"Can a Tauren be a paladin?", "Can undead be a hunter?", "Can Horde enter Stormwind?"} {
		if !GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is false, want true: which race plays a class is a guide page's", q)
		}
	}
	for _, q := range []string{"Which race can breathe underwater?", "Which race can survive longer swimming?"} {
		if got := LimitFacts(q); !strings.Contains(got, "Racial traits:") {
			t.Errorf("LimitFacts(%q) has no racial line: %q", q, got)
		}
	}
}

// A race named as the player writes it (capitalised, plural, Forsaken) and the raid ID are no place the data lacks; the world bosses the dataset holds as encounters are no creature it lacks either.
func TestRaceNamesAndWorldBossesAreNoMissedPlace(t *testing.T) {
	for _, q := range []string{"Where do Dwarves start?", "Which town is the Forsaken start near?", "How long is the raid ID?"} {
		for _, n := range placeNames(q) {
			if !advisorKnown(q, n) && !placeStop[strings.ToLower(n)] {
				t.Errorf("placeNames(%q) names %q, which is no place", q, n)
			}
		}
	}
	for _, tc := range []struct{ q, name string }{{"Where is Azuregos?", "Azuregos"}, {"Where do I find Lethon?", "Lethon"}, {"Is Lord Kazzak a raid boss or a world boss?", "Lord Kazzak"}} {
		if !advisorKnown(tc.q, tc.name) {
			t.Errorf("advisorKnown(%q, %q) is false, want true: a world boss is the world boss line's", tc.q, tc.name)
		}
	}
	if advisorKnown("Where is Azuregos?", "Orgrimmar Skybreaker") {
		t.Error("advisorKnown accepts a name that is no world boss")
	}
}

// The green dragons are the world bosses of Nightmare Grove, and a stay-locked raid is a lockout question; a whelp is no world boss.
func TestGreenDragonsAndStayLocked(t *testing.T) {
	for _, q := range []string{"What do the green dragons drop?", "Which zones do the four green dragons spawn in?"} {
		if !worldBossAsk.MatchString(q) || !GuideLookup(q) {
			t.Errorf("%q is not a world boss question with a guide page", q)
		}
	}
	if worldBossAsk.MatchString("What does a green dragon whelp drop?") {
		t.Error("a green dragon whelp is a world boss question")
	}
	for _, q := range []string{"How many days does Zul'Gurub stay locked?", "How long does Onyxia's Lair stay locked after a kill?"} {
		if got := LimitFacts(q); !strings.Contains(got, "Raid lockouts and resets:") {
			t.Errorf("LimitFacts(%q) has no lockout line: %q", q, got)
		}
	}
	if got := LimitFacts("How long does the chest stay locked?"); strings.Contains(got, "Raid lockouts and resets:") {
		t.Errorf("a locked chest got a lockout line: %q", got)
	}
}

// A quest to finish before another, asked with the quest's whole title, and the quests required before one, are prerequisite questions.
func TestQuestPrerequisiteWordings(t *testing.T) {
	for _, q := range []string{"Do I need to finish Rise of the Silithid before Scepter of the Shifting Sands?", "What quests are required before Eye of Shadow?"} {
		if got := LimitFacts(q); !strings.Contains(got, "Quest prerequisites, follow-ups and breadcrumbs:") {
			t.Errorf("LimitFacts(%q) has no prerequisite line: %q", q, got)
		}
	}
}
