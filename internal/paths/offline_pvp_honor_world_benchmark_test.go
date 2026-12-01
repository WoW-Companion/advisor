package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline PvP-gear, honor-reputation, battleground and world-boss benchmark: what the advisor puts in front of the model when a player asks where a rank piece, an insignia or
// a battleground mount comes from, what a battleground faction's reputation gives, how honor is earned and lost, which battleground to queue, and where a world boss spawns and what
// it drops, beside the dataset and the game, with no network. It adds to the PvP benchmark (battleground entry levels, rations, honor vendors, rank gear by faction): the questions
// that name a rank piece by its rank ("Warlord's Plate Headpiece"), an insignia or PvP trinket, honor farming and decay, the battleground reputations and their reward items, and the
// six Classic world bosses. The dataset holds no battleground, honor, rank or reputation row, and a world boss only as a raid encounter (instance_bosses names it; the
// instance has no entrance, zone or level and no creature is linked, so no spawn, respawn or loot), so each case checks that the advisor says so and states none. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	phBossSrc  = "dataset instances and instance_bosses (the six are raid encounters of The Tainted Scar, Storm Cliffs and Nightmare Grove, with no entrance, zone, level, creature or loot row); game: Warcraft Wiki, World bosses (Azuregos in Azshara, Lord Kazzak in the Blasted Lands, Emeriss in Duskwood, Lethon in the Hinterlands, Taerar in Ashenvale, Ysondre in Feralas; level 60 elites)"
	phRepSrc   = "dataset has no faction or reputation row; game: Warcraft Wiki battleground reputations (Stormpike Guard and Frostwolf Clan: Alterac Valley; Silverwing Sentinels and Warsong Outriders: Warsong Gulch; League of Arathor and The Defilers: Arathi Basin)"
	phRankSrc  = "dataset items (name, required_level, binding; no honor cost, rank or vendor row); game: Warcraft Wiki PvP ranks, the rank gear sold by the faction's quartermasters for honor"
	phHonorSrc = "dataset has no honor, honor decay, honorable kill or rank row; game: Warcraft Wiki Honor (honor is earned from honorable kills and battleground objectives, and the rank decays when it is not kept up)"
	phBGSrc    = "dataset instances (types dungeon and raid only: no battleground row); game: Warcraft Wiki battlegrounds"
	phQuietSrc = "no PvP, honor, reputation or world-boss question: the game's herbs, zones and items that share a word"
)

// phCase is a question and the game fact the dataset cannot give.
type phCase struct{ q, game string }

// phFacts is every facts line the advisor adds to the prompt for a PvP, honor or world-boss question: the limit lines and the standing line (a character with no capture).
func phFacts(q string) string {
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.StandingFacts(tsChar("Horde", 60), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func phLine(f, marker string) string {
	for _, l := range strings.Split(f, "\n") {
		if strings.HasPrefix(l, marker) {
			return l
		}
	}
	return ""
}

func phShort(s string) string {
	if s == "" {
		return "no PvP facts"
	}
	if r := []rune(s); len(r) > 90 {
		return string(r[:90]) + "..."
	}
	return s
}

// phRun is the table of one group of cases: each question must get the line that starts with marker, which holds no figure.
func phRun(t *testing.T, area, title, marker, src string, cases []phCase) {
	var out []benchRow
	for _, tc := range cases {
		line := phLine(phFacts(tc.q), marker)
		ok := line != "" && strings.Contains(line, "Say so") && !pvDigit.MatchString(line)
		out = append(out, benchRow{"\"" + tc.q + "\"", phShort(line), "no row for it: say so, name none; game: " + tc.game, src, resultIf(ok, "no statement that the data holds none, or a figure in it")})
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkPvPWorldBosses(t *testing.T) {
	phRun(t, "advice-pvp-world-bosses", "Offline PvP: world bosses", "World bosses:", phBossSrc, []phCase{
		{"Where does Azuregos spawn?", "Azshara"}, {"What does Lord Kazzak drop?", "a world boss loot table"}, {"Where is Emeriss?", "Duskwood"},
		{"What level are the Dragons of Nightmare?", "level 60 elites"}, {"How many people do I need for Azuregos?", "a raid group"}, {"Which world bosses are there in classic?", "six: Azuregos, Kazzak and four dragons"},
		{"When does Lord Kazzak respawn?", "a long respawn timer"}, {"Where do I find Taerar?", "Ashenvale"}, {"What is Lethon's loot?", "a world boss loot table"},
		{"Where does Ysondre spawn?", "Feralas"}, {"Which world boss is in the Blasted Lands?", "Lord Kazzak"},
	})
}

func TestOfflineBenchmarkPvPFactionReputation(t *testing.T) {
	phRun(t, "advice-pvp-battleground-reputation", "Offline PvP: battleground reputations and their rewards", "Reputation:", phRepSrc, []phCase{
		{"How do I get exalted with Stormpike Guard?", "Alterac Valley quests and kills"}, {"What does the Frostwolf Clan reputation give?", "Alterac Valley rewards for the Horde"},
		{"How do I gain reputation with the Defilers?", "Arathi Basin"}, {"What rewards does League of Arathor exalted give?", "Arathi Basin rewards"},
		{"How do I get honored with Warsong Outriders?", "Warsong Gulch"}, {"Where do I buy the Silverwing Sentinels tabard?", "a reputation vendor"},
		{"How do I get Battle Tabard of the Defilers?", "a Defilers reputation reward"}, {"How do I get the Stormpike Battle Charger?", "the Exalted Stormpike Guard mount"},
		{"How do I get the Horn of the Frostwolf Howler?", "the Exalted Frostwolf Clan mount"},
	})
}

func TestOfflineBenchmarkPvPRankPieceSources(t *testing.T) {
	phRun(t, "advice-pvp-rank-pieces", "Offline PvP: where rank gear, insignia and PvP trinkets come from", "Honor and PvP ranks:", phRankSrc, []phCase{
		{"Where do I get the Warlord's Plate Headpiece?", "the Horde quartermaster, for honor"}, {"Where do I get Champion's Chain Helm?", "the Horde quartermaster, for honor"},
		{"How do I get the Marshal's Plate Helm?", "the Alliance quartermaster, for honor"}, {"Where do I buy the Lieutenant Commander's Plate Helm?", "the Alliance quartermaster, for honor"},
		{"What does the PvP trinket do?", "the Insignia of the Alliance or the Horde"}, {"Where do I get the Insignia of the Alliance?", "a rank vendor"},
		{"What is the best PvP weapon for a rogue?", "a rank weapon"}, {"Can I wear the Knight-Lieutenant's Dragonhide Footwraps as a druid?", "an Alliance rank piece"},
	})
}

func TestOfflineBenchmarkPvPHonorMechanics(t *testing.T) {
	phRun(t, "advice-pvp-honor-mechanics", "Offline PvP: earning, losing and spending honor", "Honor and PvP ranks:", phHonorSrc, []phCase{
		{"How do I farm honor fast?", "honorable kills and battleground wins"}, {"Do I lose honor if I do not play for a week?", "the weekly decay"},
		{"How many honorable kills do I need for the next rank?", "rank points by honor earned in the week"}, {"What is the rank 14 PvP reward?", "the top rank's gear and title"},
		{"How many honor points is a Sergeant?", "the rank's weekly honor"}, {"What do Marks of Honor buy?", "battleground rewards at the faction vendor"},
	})
}

func TestOfflineBenchmarkPvPBattlegroundQueue(t *testing.T) {
	phRun(t, "advice-pvp-battleground-queue", "Offline PvP: which battleground to join, queues and objectives", "Battlegrounds:", phBGSrc, []phCase{
		{"Which battleground should I do at level 35?", "Warsong Gulch and Arathi Basin"}, {"How long is the queue for Warsong Gulch?", "no fixed queue time"},
		{"What is the best Alterac Valley strategy?", "the Alterac Valley objectives"}, {"How many players are in an Alterac Valley raid?", "40 a side"},
		{"How do I join Arathi Basin as a level 25 hunter?", "from level 20"}, {"How do I turn in Warsong Gulch marks?", "the faction's battleground vendor"},
	})
}

// TestOfflineBenchmarkPvPWorldBossQuiet: a question that only shares a word with a world boss or a PvP topic gets none of its lines.
func TestOfflineBenchmarkPvPWorldBossQuiet(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, marker string }{
		{"Where do I find Nightmare Vine?", "World bosses:"}, {"Where do I farm Black Dragonscale?", "World bosses:"}, {"Where is Azshara?", "World bosses:"},
		{"How do I get to the Hinterlands?", "World bosses:"}, {"What does a Lord Aurius Rivendare drop in Stratholme?", "World bosses:"},
		{"Which champion's weapon should my paladin use?", "Honor and PvP ranks:"}, {"Where do I farm Dragonscale Leggings?", "Honor and PvP ranks:"},
	} {
		f := phFacts(tc.q)
		out = append(out, benchRow{"\"" + tc.q + "\"", phShort(phLine(f, tc.marker)), "no " + strings.TrimSuffix(tc.marker, ":") + " line: the question is about something else", phQuietSrc, resultIf(phLine(f, tc.marker) == "", fmt.Sprintf("the %s line was added", strings.TrimSuffix(tc.marker, ":")))})
	}
	finish(t, "advice-pvp-world-quiet", "Offline PvP: questions that only share a word", out)
}
