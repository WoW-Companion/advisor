package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

// A ladder question gets the ladder: the order of the standings and a standing asked beside a figure of points.
func TestStandingFactsLadderForOrderAndPointFigures(t *testing.T) {
	for _, q := range []string{"What is the order of reputation standings?", "Is Exalted 43000 points?", "In what sequence do the standings go?"} {
		if f := StandingFacts(character.Character{}, q); !strings.Contains(f, "Reputation standings (the game's thresholds") {
			t.Errorf("%q: no ladder in %q", q, f)
		}
	}
	for _, q := range []string{"What is the order of the dungeons?", "Is this 43000 points of damage?"} {
		if f := StandingFacts(character.Character{}, q); f != "" {
			t.Errorf("%q: not a reputation question: %q", q, f)
		}
	}
}

// A faction named beside a turn-in, an attack or a kill is a reputation question, and rival, side, loss and cost questions may read a guide page.
func TestReputationGuideAskCoversRivalsSidesAndTurnIns(t *testing.T) {
	for _, q := range []string{
		"What do I turn in to Thorium Brotherhood?",
		"If I help the Bloodsail Buccaneers will Booty Bay guards attack me?",
		"Does killing Booty Bay guards lower my Steamwheedle Cartel reputation?",
		"Can I be Exalted with both Stormpike Guard and Frostwolf Clan?",
		"Do Horde players get Stormpike Guard rep?",
		"Does Argent Dawn reputation work for the Horde?",
		"What happens at Hated reputation?",
		"What is the cheapest way to get rep with a faction?",
		"What does Honored with Stormwind get me?",
	} {
		if !standingWords.MatchString(q) {
			t.Errorf("%q: not a reputation question", q)
		}
		if !repGuideAsk(q) {
			t.Errorf("%q: no guide page may be read", q)
		}
	}
	for _, q := range []string{"Where is the innkeeper in Goldshire?", "Does the Horde have a mage trainer in Orgrimmar?"} {
		if repGuideAsk(q) {
			t.Errorf("%q: not a reputation question", q)
		}
	}
	if f := StandingFacts(character.Character{}, "Can a Horde player become Friendly with Stormwind?"); !strings.Contains(f, "no rivalry between factions") {
		t.Errorf("the reputation line does not say the data holds no rivalry: %q", f)
	}
}

// A question of the quests meant for a group gets the elite and group quest line, a quest named by its zone included.
func TestQuestGroupAskForAGroupInAZone(t *testing.T) {
	for _, q := range []string{"Which quest in Wetlands is for a group?", "Are there any quests for a party in Duskwood?"} {
		if !strings.Contains(LimitFacts(q), "Elite and group quests:") || !GuideLookup(q) {
			t.Errorf("%q: no elite and group quest line or no guide lookup", q)
		}
	}
	if f := LimitFacts("Is there a quest to buy a group ticket?"); strings.Contains(f, "Elite and group quests:") {
		t.Errorf("a ticket is no group quest: %q", f)
	}
}
