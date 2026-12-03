package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline kill XP, gray level, mob difficulty colour, quest XP, level difference and XP-to-next-level benchmark: what the advisor puts in front of the model when a player asks at what level creatures
// stop giving XP, what colour a creature or quest of a level is for a character, what a kill is worth, what out-levelling a quest does to its XP, and how much XP the next level needs, beside the
// dataset's rows (npcs and quests_observed hold a creature's and a quest's level) and the game's values (the Warcraft Wiki's Mob difficulty colors and Experience point pages; the Forever leveling guides
// the earlier benchmarks cite: no page was read for this run), with no network. The dataset holds no gray level, no difficulty colour, no kill XP, no XP by level difference, no quest XP and no experience
// table: the colour and the gray level are the game's rule, worked out by the advisor for the character's level or the level the question names; a figure the rule cannot give (a kill's points, a level's
// bar) the advisor says the data lacks, states no number for and lets the model read a guide page (ask.GuideLookup); a game value the dataset lacks is marked "(data)". A row marked "before" gave the model
// no line, a wrong one, or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	xkGraySrc   = "dataset npcs (creature level), quests_observed (quest level): no gray level column; game: Warcraft Wiki, Mob difficulty colors (gray level by character level: none below 5, level - 5 - level/10 to 39, level - 1 - level/5 from 40 to 59, level - 9 at 60)"
	xkColourSrc = "dataset npcs (creature level), quests_observed (quest level): no difficulty colour; game: Warcraft Wiki, Mob difficulty colors (red 5 or more above, orange 3 to 4 above, yellow within 2, green down to the gray level, gray below)"
	xkKillSrc   = "dataset npcs (creature level): no kill XP, no XP by level difference; game: Warcraft Wiki, Experience point (a kill's XP rises with the creature's level, none at the gray level, an elite doubles it)"
	xkQuestSrc  = "dataset quests_observed (quest level): no quest XP, quests has no XP column; game: Warcraft Wiki, Experience point (quest XP is full up to 5 levels above the quest, then 80, 60, 40, 20 and 10 percent)"
	xkBarSrc    = "dataset: no experience table; the capture holds the character's own XP bar; game: the XP a level needs rises with the level (Warcraft Wiki, Experience point)"
	xkQuietSrc  = "no such question: the gray level and colour line must not be added"

	xkHead  = "Gray level, mob colours and kill XP:"
	xkQuest = "Quest XP by level difference:"
	xkBar   = "Experience per level:"
)

// xkFacts is every facts line the advisor adds for a question of these kinds for a character of the level, in the order the ask path adds them.
func xkFacts(q string, level int) string {
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: "WARRIOR", Level: &level}
	return cqFacts(q, "Horde", "WARRIOR", level, nil) + "\n" + ask.CreatureFacts(rdStore(), q) + "\n" + ask.XPFacts(c, q)
}

type xkCase struct {
	q         string
	level     int      // the character's level; 0 is 60
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker or had a wrong one
}

func xkRun(t *testing.T, area, title string, cases []xkCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		if lv == 0 {
			lv = 60
		}
		facts := xkFacts(tc.q, lv)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if g := ask.GuideLookup(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkGrayLevelA: the level at which a creature or quest turns gray and stops giving XP, for the level a question names and for the character's own.
func TestOfflineBenchmarkGrayLevelA(t *testing.T) {
	xkRun(t, "gray-level", "Offline gray level: when a creature or quest stops giving XP", []xkCase{
		{q: "What is the gray level at level 40?", want: []string{"for a level 40 character:", "gray level 31 and below", "level 40: 31"}, guide: 1, game: "level 40: 40 - 1 - 8 = 31", src: xkGraySrc, before: true},
		{q: "At what level do mobs turn grey for a level 30 character?", want: []string{"for a level 30 character:", "gray level 22 and below"}, guide: 1, game: "level 30: 30 - 5 - 3 = 22", src: xkGraySrc, before: true},
		{q: "What's the gray level for a level 20?", want: []string{"for a level 20 character:", "gray level 13 and below"}, guide: 1, game: "level 20: 20 - 5 - 2 = 13", src: xkGraySrc, before: true},
		{q: "At level 10, which mobs give no XP?", want: []string{"for a level 10 character:", "gray level 4 and below"}, guide: 1, game: "level 10: 10 - 5 - 1 = 4", src: xkGraySrc, before: true},
		{q: "When does a mob turn grey for a level 55?", want: []string{"for a level 55 character:", "gray level 43 and below"}, guide: 1, game: "level 55: 55 - 1 - 11 = 43", src: xkGraySrc, before: true},
	})
}

// TestOfflineBenchmarkGrayLevelB: the rest of the cases of TestOfflineBenchmarkGrayLevelA.
func TestOfflineBenchmarkGrayLevelB(t *testing.T) {
	xkRun(t, "gray-level-more", "Offline gray level: when a creature or quest stops giving XP (more)", []xkCase{
		{q: "At what level do monsters stop giving XP?", want: []string{"for a level 60 character:", "gray level 51 and below"}, guide: 1, game: "level 60: 60 - 9 = 51 (the character is level 60)", src: xkGraySrc, before: true},
		{q: "How many levels below me until a mob gives no XP?", want: []string{"gray level 51 and below", "level - 9 at level 60"}, guide: 1, game: "nine levels below at level 60, the gray level is 51", src: xkGraySrc, before: true},
		{q: "Do grey mobs give experience?", want: []string{"A gray creature gives no XP"}, guide: 1, game: "a gray creature gives no experience", src: xkKillSrc, before: true},
		{q: "Why do I get no XP for killing this mob?", level: 50, want: []string{"gray level 39 and below", "none at the gray level or below"}, guide: 1, game: "a gray creature gives no XP; at level 50 the gray level is 39", src: xkGraySrc, before: true},
		{q: "What is the gray level at level 4?", want: []string{"for a level 4 character:", "gray none"}, guide: 1, game: "no creature is gray below level 5", src: xkGraySrc, before: true},
	})
}

// TestOfflineBenchmarkMobColourA: the colour a creature or quest of a level is for a character, and what each colour means.
func TestOfflineBenchmarkMobColourA(t *testing.T) {
	xkRun(t, "mob-colour", "Offline mob difficulty colours by level", []xkCase{
		{q: "What colour is a level 45 mob for a level 40 player?", want: []string{"A level 45 creature or quest is red for a level 40 character."}, guide: 1, game: "5 levels above is red", src: xkColourSrc, before: true},
		{q: "What color is a level 43 mob to a level 40 player?", want: []string{"A level 43 creature or quest is orange for a level 40 character."}, guide: 1, game: "3 levels above is orange", src: xkColourSrc, before: true},
		{q: "What color is a level 38 monster for a level 40 character?", want: []string{"A level 38 creature or quest is yellow for a level 40 character."}, guide: 1, game: "2 levels below is yellow", src: xkColourSrc, before: true},
		{q: "What color is a level 35 mob for a level 40 player?", want: []string{"A level 35 creature or quest is green for a level 40 character."}, guide: 1, game: "5 levels below, above the gray level 31, is green", src: xkColourSrc, before: true},
		{q: "What color is a level 30 mob for a level 40 player?", want: []string{"A level 30 creature or quest is gray for a level 40 character."}, guide: 1, game: "below the gray level 31 is gray", src: xkColourSrc, before: true},
		{q: "What level is green for a level 30 character?", want: []string{"for a level 30 character:", "green levels 23 to 27", "yellow levels 28 to 32"}, guide: 1, game: "level 30: green 23 to 27, yellow 28 to 32", src: xkColourSrc, before: true},
		{q: "Will a level 24 quest be green for me at level 30?", want: []string{"A level 24 creature or quest is green for a level 30 character."}, guide: 1, game: "6 levels below, above the gray level 22, is green", src: xkColourSrc, before: true},
	})
}

// TestOfflineBenchmarkMobColourB: the rest of the cases of TestOfflineBenchmarkMobColourA.
func TestOfflineBenchmarkMobColourB(t *testing.T) {
	xkRun(t, "mob-colour-more", "Offline mob difficulty colours by level (more)", []xkCase{
		{q: "Is a level 22 quest gray for a level 30 character?", want: []string{"A level 22 creature or quest is gray for a level 30 character."}, guide: 1, game: "the gray level at 30 is 22", src: xkColourSrc, before: true},
		{q: "What does a red mob mean?", want: []string{"red from 5 levels above the character", "Red is the hardest and gray the easiest"}, guide: 1, game: "red is 5 or more levels above", src: xkColourSrc, before: true},
		{q: "What does an orange quest mean?", want: []string{"orange 3 or 4 above"}, guide: 1, game: "orange is 3 or 4 levels above", src: xkColourSrc, before: true},
		{q: "Is a skull mob safe to fight?", want: []string{"a skull in place of a level means 10 or more levels above"}, guide: 1, game: "a skull is 10 or more levels above the character", src: xkColourSrc, before: true},
		{q: "What colour is a Jubling for a level 10 player?", want: []string{"Jubling (creature 14878): level 5;", "for a level 10 character:", "green levels 5 to 7"}, guide: 1, game: "dataset npcs 14878: level 5; at level 10 green is 5 to 7, so a Jubling is green", src: xkColourSrc, before: true},
		{q: "What colour is a Jubling for a level 60 character?", want: []string{"Jubling (creature 14878): level 5;", "gray level 51 and below"}, guide: 1, game: "dataset npcs 14878: level 5; at level 60 the gray level is 51, so a Jubling is gray", src: xkColourSrc, before: true},
		{q: "What are the mob difficulty colors?", want: []string{"yellow from 2 below to 2 above", "green below that down to the gray level"}, guide: 1, game: "red, orange, yellow, green and gray by level difference", src: xkColourSrc, before: true},
	})
}

// TestOfflineBenchmarkKillXPA: what a kill gives and how the level difference changes it: the data holds no kill XP, so the advisor gives the rule and no figure.
func TestOfflineBenchmarkKillXPA(t *testing.T) {
	xkRun(t, "kill-xp", "Offline kill XP and level difference", []xkCase{
		{q: "How much XP does a kill give?", want: []string{"give no XP figure for a kill from memory", "more for a creature above the character"}, guide: 1, data: "the dataset holds no XP per creature", game: "a kill's XP depends on the creature's level against the character's", src: xkKillSrc, before: true},
		{q: "Do I get less XP for killing lower level mobs?", want: []string{"less for one below"}, not: []string{xkQuest}, guide: 1, game: "a creature below the character gives less XP", src: xkKillSrc, before: true},
		{q: "How does level difference affect experience?", want: []string{"more for a creature above the character", xkQuest}, guide: 1, game: "kill XP rises with the creature's level; quest XP falls as the character out-levels the quest", src: xkKillSrc, before: true},
		{q: "How much XP do I get for killing a mob 3 levels higher?", want: []string{"A level 63 creature or quest is orange for a level 60 character.", "more for a creature above the character"}, guide: 1, data: "the dataset holds no XP by level difference", game: "3 levels above is orange and gives more XP", src: xkKillSrc, before: true},
		{q: "What is the XP penalty for killing mobs 5 levels lower?", want: []string{"A level 55 creature or quest is green for a level 60 character.", "less for one below"}, guide: 1, data: "the dataset holds no XP by level difference", game: "5 levels below at level 60 is green and gives less XP", src: xkKillSrc, before: true},
	})
}

// TestOfflineBenchmarkKillXPB: the rest of the cases of TestOfflineBenchmarkKillXPA.
func TestOfflineBenchmarkKillXPB(t *testing.T) {
	xkRun(t, "kill-xp-more", "Offline kill XP and level difference (more)", []xkCase{
		{q: "Do elites give extra XP?", want: []string{"an elite gives double a normal creature's"}, guide: 1, game: "an elite gives double", src: xkKillSrc, before: true},
		{q: "Do mobs of level 62 give bonus XP?", want: []string{"more for a creature above the character"}, not: []string{"Rested XP:"}, guide: 1, game: "a creature above the character gives more XP; no rested rule", src: xkKillSrc, before: true},
		{q: "Is it worth killing green mobs for XP?", want: []string{"less for one below", "green below that down to the gray level"}, guide: 1, game: "a green creature gives less XP than a yellow one", src: xkKillSrc, before: true},
		{q: "What is the XP of a level 60 elite?", want: []string{"an elite gives double a normal creature's", "give no XP figure for a kill from memory"}, guide: 1, data: "the dataset holds no XP per creature", game: "the XP is a table by the creature's level", src: xkKillSrc, before: true},
	})
}

// TestOfflineBenchmarkQuestXPByLevelA: what out-levelling a quest does to its XP: full up to 5 levels above, then a falling share.
func TestOfflineBenchmarkQuestXPByLevelA(t *testing.T) {
	xkRun(t, "quest-xp-level", "Offline quest XP by level difference", []xkCase{
		{q: "Does quest XP go down if I out-level the quest?", want: []string{xkQuest, "6 levels above: 80%", "7 levels above: 60%", "8 levels above: 40%", "9 levels above: 20%", "10 levels above or more: 10%"}, guide: 1, game: "full to 5 levels above, then 80, 60, 40, 20 and 10 percent", src: xkQuestSrc, before: true},
		{q: "What is the maximum level difference for full quest XP?", want: []string{"up to 5 levels above it (up to 4 for a quest under level 10)"}, guide: 1, game: "full XP up to 5 levels above the quest", src: xkQuestSrc, before: true},
		{q: "How much XP does a level 20 quest give a level 30 player?", want: []string{"A level 20 quest gives a level 30 character 10% of its XP (the character is 10 levels above it)."}, guide: 1, data: "the dataset holds no quest XP", game: "10 levels above gives 10 percent", src: xkQuestSrc, before: true},
		{q: "How much XP does a level 25 quest give a level 30 character?", want: []string{"A level 25 quest gives a level 30 character 100% of its XP (the character is 5 levels above it)."}, guide: 1, data: "the dataset holds no quest XP", game: "5 levels above is still full XP", src: xkQuestSrc, before: true},
		{q: "How much XP does a level 22 quest give a level 29 character?", want: []string{"A level 22 quest gives a level 29 character 60% of its XP (the character is 7 levels above it)."}, guide: 1, data: "the dataset holds no quest XP", game: "7 levels above gives 60 percent", src: xkQuestSrc, before: true},
	})
}

// TestOfflineBenchmarkQuestXPByLevelB: the rest of the cases of TestOfflineBenchmarkQuestXPByLevelA.
func TestOfflineBenchmarkQuestXPByLevelB(t *testing.T) {
	xkRun(t, "quest-xp-level-more", "Offline quest XP by level difference (more)", []xkCase{
		{q: "How much XP does a level 8 quest give a level 13 player?", want: []string{"A level 8 quest gives a level 13 character 80% of its XP (the character is 5 levels above it)."}, guide: 1, data: "the dataset holds no quest XP", game: "a quest under level 10 is full only to 4 levels above", src: xkQuestSrc, before: true},
		{q: "Does a gray quest give XP?", want: []string{"a gray quest next to none", xkQuest}, guide: 1, game: "a gray quest gives next to no XP", src: xkQuestSrc, before: true},
		{q: "Does a quest above my level give more XP?", want: []string{"a quest above the character's level gives its full XP, with no bonus"}, guide: 1, game: "a quest keeps its full XP above the character's level", src: xkQuestSrc, before: true},
		{q: "What level do quests turn green at level 30?", want: []string{"green levels 23 to 27", "level 30: 22"}, guide: 1, game: "at level 30 the gray level is 22, so green is 23 to 27", src: xkColourSrc, before: true},
	})
}

// TestOfflineBenchmarkXPToNextLevel: how much XP the next level needs and how far a character is: the data holds no experience table, the capture holds the character's own bar.
func TestOfflineBenchmarkXPToNextLevel(t *testing.T) {
	xkRun(t, "xp-next-level", "Offline experience to the next level", []xkCase{
		{q: "How much XP do I need for the next level?", want: []string{xkBar, "the character's own XP bar in the Progress line"}, guide: 1, data: "the dataset holds no experience table", game: "the bar is a set number of points the capture holds", src: xkBarSrc},
		{q: "How many more kills until I level?", want: []string{xkBar}, guide: 1, data: "the dataset holds no experience table or kill XP", game: "the capture holds the bar; a kill's points depend on the creature", src: xkBarSrc, before: true},
		{q: "What percent to next level am I?", want: []string{xkBar, "the character's own XP bar in the Progress line"}, guide: 1, game: "the capture holds the XP and the bar", src: xkBarSrc, before: true},
		{q: "How close am I to leveling?", want: []string{xkBar}, guide: 1, game: "the capture holds the XP and the bar", src: xkBarSrc, before: true},
		{q: "What's my XP?", want: []string{xkBar}, guide: 1, game: "the capture holds the XP and the bar", src: xkBarSrc, before: true},
		{q: "How much XP do I need to go from 40 to 41?", want: []string{xkBar}, guide: 1, data: "the dataset holds no experience table", game: "the bar for level 40 is a set number of points", src: xkBarSrc},
		{q: "How many mobs do I need to kill to level up?", want: []string{xkBar}, guide: 1, data: "the dataset holds no experience table or kill XP", game: "the bar over a kill's points", src: xkBarSrc, before: true},
	})
}

// TestOfflineBenchmarkXPQuiet: questions with a line of their own, or none, do not get the gray level and colour line.
func TestOfflineBenchmarkXPQuiet(t *testing.T) {
	xkRun(t, "xp-quiet", "Offline gray level line: questions it must not answer", []xkCase{
		{q: "Which quests should I do for XP?", not: []string{xkHead}, game: "a quest choice, no colour rule", src: xkQuietSrc},
		{q: "When does Linen Bandage turn grey?", not: []string{xkHead}, game: "a recipe's colour: the skill colour line's", src: xkQuietSrc},
		{q: "What gray items should I sell?", not: []string{xkHead}, game: "a gray item is a poor quality item, no creature", src: xkQuietSrc},
		{q: "Does level difference change my miss chance?", not: []string{xkHead}, game: "a combat roll, the combat rating line's", src: xkQuietSrc},
		{q: "How much rested XP do I have?", not: []string{xkHead}, game: "rested XP has its own line", src: xkQuietSrc},
		{q: "What level is the quest Jitters' Growling Gut?", not: []string{xkHead}, game: "a quest's level, from quests_observed", src: xkQuietSrc},
	})
}
