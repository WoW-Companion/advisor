package paths_test

import "testing"

// The offline quest-line reward benchmark: the dataset holds no quest reward, no vendor or reputation-reward row for a faction and no rule for
// how one line's reputation affects another, so a question about the rewards of a quest line or the choice between two factions must carry the
// line that says so, and the answer must never claim that no reward suits a class. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const qrewardSrc = "the dataset has no quest reward, faction vendor or faction reputation-reward table; the advisor's facts say so (ask.LimitFacts)"

// TestOfflineBenchmarkQuestLineRewardsNoAnswer: the Desolace centaur question and its neighbours get the gap note.
func TestOfflineBenchmarkQuestLineRewardsNoAnswer(t *testing.T) {
	vtLimitBatch(t, "advice-questline-rewards", "Offline quest-line rewards and faction choices: the data holds no reward", qrewardSrc, "Quest-line rewards and faction choices:", []string{
		"In Desolace, which centaur quest line is better for a Rogue, Gelkis or Magram? Do either have rewards that favor me?",
		"what rewards does the Gelkis quest chain give?",
		"should I pick the Magram clan reputation or the Gelkis clan reputation?",
		"which faction has the best reward for my class?",
	}, "the game data has no quest rewards for these lines: say so, never that no reward suits the class")
}
