package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline quest level, elite and group, escort, dungeon quest, quest gold and experience, and faction quest recheck: what the advisor puts in front of the model when a player asks the level
// a quest is offered at or suggested for, whether a quest is elite or needs a group, whether it is an escort, which quests start or end inside a dungeon, what a quest pays in gold and experience,
// and which quests only one faction, race or class may take, beside the dataset's rows (quests_observed: title, level, faction, category, tag; instance_quests: map_id, quest_id) read at run time and
// the game's rules from the Forever guides and the Warcraft Wiki pages the earlier quest benchmarks cite (no browser was used). The dataset holds one level per quest (the level players report, no
// minimum to accept it), a "group" or "dungeon" tag some players gave, the faction of the players who reported a quest, and a dungeon's quest list by the heading a quest sits under; it holds no
// elite flag, no group size, no escort flag, no start or turn-in place, no gold or XP and no race or class mask, so a question that needs one carries the line that says so and a guide page may be read.
// A row marked "before" gave the model a wrong line, an extra line or none before the fix. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	qlLevelSrc  = "dataset quests_observed.level (the level players report; quests.level and min_level empty); game: a quest's level is its suggested level, and the level needed to accept it is lower (Warcraft Wiki, Quest level)"
	qlGroupSrc  = "dataset quests_observed.tag (\"group\" or \"dungeon\", some quests only; suggested_group null on every row); game: the (Group n) and (Elite) tags of the quest log (Warcraft Wiki, Quests)"
	qlEscortSrc = "dataset has no escort flag, NPC or route (quests_observed tag is group or dungeon only); Warcraft Wiki, Escort quests and Forever quest guides"
	qlDungSrc   = "dataset instance_quests (map_id, quest_id, reason \"category\": the heading a quest sits under) and quests_observed.tag \"dungeon\"; game: where a dungeon quest starts and ends (Forever dungeon guides)"
	qlGoldSrc   = "dataset quests and quests_observed: no gold, silver, copper or XP column; game: the quest reward and experience of the quest log (Warcraft Wiki, Experience points; Forever leveling guides)"
	qlSideSrc   = "dataset quests_observed.faction (the faction of the players who reported the quest; no race or class mask); game: Horde and Alliance quests, racial and class quests (Warcraft Wiki, Quests)"
	qlNoMixSrc  = "no such question: the other topic's line must not be added"

	qlGroupLine   = "Elite and group quests:"
	qlMinLine     = "Quest minimum level:"
	qlEscortLine  = "Escort quests:"
	qlDungeonLine = "Dungeon quests:"
	qlXPLine      = "Quest XP rewards:"
	qlRewardLine  = "Quest rewards:"
	qlRaceLine    = "Race, class and faction limits on quests:"
	qlItemLine    = "Quests that start from an item:"
	qlRareLine    = "Rare spawns and named elites:"
	qlTagLine     = "Tagging and loot rights:"
)

// qlCase is an ncCase with the quest of quests_observed it names (read at run time: its row is the source value) and the tag the case expects it to carry.
type qlCase struct {
	ncCase
	quest int64
	tag   string
}

// qlRowText is a quest's row as the named quest facts print it.
func qlRowText(t *testing.T, id int64) string {
	t.Helper()
	r := qbQuest(t, id)
	side, tag := text(r["faction"]), text(r["tag"])
	if side == "" {
		side = "no faction given"
	}
	if tag == "" {
		tag = "no tag"
	}
	return fmt.Sprintf("%s: faction %s, heading %q, level %d, tag %s", text(r["title"]), side, text(r["category"]), num(r["level"]), tag)
}

// qlRun runs the cases; a case that names a quest has its row as the reference and fails when the row's tag is not the one the case was written for.
func qlRun(t *testing.T, area, title string, cases []qlCase) {
	t.Helper()
	var list []ncCase
	for _, c := range cases {
		nc := c.ncCase
		if c.quest != 0 {
			r := qbQuest(t, c.quest)
			nc.ref += " (dataset: " + qlRowText(t, c.quest) + ")"
			if text(r["tag"]) != c.tag {
				t.Fatalf("quest %d: the snapshot holds tag %q, the case names %q", c.quest, text(r["tag"]), c.tag)
			}
		}
		list = append(list, nc)
	}
	ncRun(t, area, title, list)
}

// TestOfflineBenchmarkQuestLevelAsks: the level a quest is taken at and the level it is suggested for are two things; the data holds the second only, so a question that asks for the first
// gets the line that says so and is not given the item-start line, a question about a named quest's level is answered from its row.
func TestOfflineBenchmarkQuestLevelAsks(t *testing.T) {
	min := func(q, ref string, before bool) qlCase {
		return qlCase{ncCase: ncCase{q: q, ref: ref, src: qlLevelSrc, want: []string{qlMinLine, "Say so"}, not: []string{qlItemLine}, before: before,
			dataNote: "the dataset holds the level players report for a quest and no level needed to accept it; the guides hold the zone and quest levels"}}
	}
	qlRun(t, "advice-questlevel-asks", "Offline quest level: the level to accept a quest and the level it is for", []qlCase{
		min("At what level can I start the quest Stonetalon Standstill?", "no minimum level in the data: say so, and no item starts it", true),
		min("Why does the quest log say level 30 when I can only accept it at 25?", "the quest level is the suggested level, a quest can be taken below it: say so", true),
		min("Is the suggested level of a quest the same as its required level?", "the data holds the reported level only", false),
		min("What level do I need to take a quest listed as level 20?", "no minimum level in the data: say so", false),
		min("How low a level can I be to accept the quest Humbert's Sword?", "no minimum level in the data: say so", false),
		{ncCase: ncCase{q: "What level is the quest Tharil'zun?", ref: "the level the dataset holds is given by the quest facts: no limit line", src: qlLevelSrc, not: []string{qlMinLine}}, quest: 19, tag: "group"},
		{ncCase: ncCase{q: "Is Solomon's Law a level 23 quest?", ref: "the level the dataset holds is given by the quest facts: no limit line", src: qlLevelSrc, not: []string{qlMinLine}}, quest: 91},
	})
}

// qlLevelCases are quests whose level the advisor's quest facts give, beside the dataset's row.
var qlLevelCases = []struct {
	q  string
	id int64
}{
	{"What level is the quest Humbert's Sword?", 547},
	{"What is the quest level of A Rogue's Deal?", 8},
	{"Is Jitters' Growling Gut too high a level for a level 15?", 5},
	{"What is the suggested level of Indurium?", 1108},
	{"What level is The Green Hills of Stranglethorn?", 338},
	{"What level is the quest Deviate Hides?", 1486},
}

// TestOfflineBenchmarkQuestLevelValues: the level the quest facts give for a named quest is the dataset's reported level, and its name, faction and tag are the row's.
func TestOfflineBenchmarkQuestLevelValues(t *testing.T) {
	var out []benchRow
	for _, tc := range qlLevelCases {
		row := qbQuest(t, tc.id)
		f := quests.FactsOf(qbStore(), nil, tc.id)
		got, bad := "no quest facts", "the advisor's quest facts are missing"
		if f != nil {
			got = fmt.Sprintf("%s: level %d, faction %s, tag %q", f.Name, f.Level, f.Faction, f.Tag)
			bad = ""
			if f.Name != text(row["title"]) || f.Level != int(num(row["level"])) || !strings.EqualFold(f.Faction, text(row["faction"])) || f.Tag != text(row["tag"]) {
				bad = "the quest facts are not the dataset row"
			}
		}
		out = append(out, prRow(tc.q, got, fmt.Sprintf("dataset: %s: level %d, faction %s, tag %q", text(row["title"]), num(row["level"]), text(row["faction"]), text(row["tag"])), qlLevelSrc, false, bad))
	}
	finish(t, "advice-questlevel-values", "Offline quest level: the level of a named quest", out)
}

// TestOfflineBenchmarkQuestEliteGroupAsks: elite and group quests asked with the quest log's tags and in more wordings get the line that the data holds no elite flag and no group size.
func TestOfflineBenchmarkQuestEliteGroupAsks(t *testing.T) {
	grp := func(q, ref string, before bool) qlCase {
		return qlCase{ncCase: ncCase{q: q, ref: ref, src: qlGroupSrc, want: []string{qlGroupLine, "Say so"}, not: []string{qlRareLine, qlTagLine}, guide: 1, before: before,
			dataNote: "the dataset holds a player's tag on some quests and no suggested group size or elite flag; the guides hold the size"}}
	}
	named := func(q, ref string, id int64, tag string) qlCase {
		c := grp(q, ref, false)
		c.guide, c.quest, c.tag = 0, id, tag
		return c
	}
	qlRun(t, "advice-questelite-asks", "Offline elite and group quests: the quest log's tags and more wordings", []qlCase{
		grp("What does the Elite tag next to a quest mean?", "an elite quest is meant for a party; no flag in the data: say so", true),
		grp("What does the (Group 3) tag on a quest mean?", "a group quest is meant for a party of the size in the tag; no size in the data: say so", true),
		grp("Which quests are marked elite in Stranglethorn Vale?", "no elite flag in the data: say so, list none", false),
		grp("Do I need a party for the elite quests in Arathi Highlands?", "no elite flag or group size in the data: say so", false),
		grp("Which quests in Duskwood are group quests?", "only a player's tag on some quests: say so", false),
		grp("Is the quest Stolen Silver doable solo?", "no group size in the data: say so, do not call an untagged quest solo", false),
		named("Is Deviate Hides an elite quest?", "quests_observed tag dungeon, no elite flag: say so", 1486, "dungeon"),
		named("How many people do I need for the quest Humbert's Sword?", "quests_observed tag group, suggested_group null: say so", 547, "group"),
		named("What is the suggested group size for The Green Hills of Stranglethorn?", "no tag and no group size: say so, do not call it solo", 338, ""),
		named("Can I solo Tharil'zun at level 25?", "quests_observed tag group, suggested_group null: say so", 19, "group"),
	})
}

// qlStepCases are quests of quests_observed whose elite mark in the advisor's what's-next list is read against the row's tag, for a character of the level shown.
var qlStepCases = []struct {
	q      qdQuest
	player int
}{
	{qdQuest{1486, "Deviate Hides", 17}, 17},
	{qdQuest{23, "Ursangous's Paw", 24}, 24},
	{qdQuest{24, "Shadumbra's Head", 27}, 27},
	{qdQuest{387, "Quell the Uprising", 0}, 24},
}

// TestOfflineBenchmarkQuestEliteSteps: the advisor marks a quest elite exactly when a player tagged it group or dungeon, and gives the row's level.
func TestOfflineBenchmarkQuestEliteSteps(t *testing.T) {
	var out []benchRow
	for _, tc := range qlStepCases {
		row := qbQuest(t, tc.q.id)
		tc.q.level = int(num(row["level"])) // the quest's level is the row's: the case names the title only
		if text(row["title"]) != tc.q.title {
			t.Fatalf("quest %d: the snapshot holds %q, the case names %q", tc.q.id, text(row["title"]), tc.q.title)
		}
		tag := text(row["tag"])
		want := tag == "group" || tag == "dungeon"
		s, ok := qdStep(t, tc.player, tc.q.id, false)
		res := resultIf(ok && s.Elite == want && s.Level == tc.q.level, "the elite mark or the level is not the dataset's")
		out = append(out, benchRow{fmt.Sprintf("%q: elite mark and level for a level %d character", tc.q.title, tc.player), fmt.Sprintf("elite %v, level %d, %q", s.Elite, s.Level, s.Reason),
			fmt.Sprintf("dataset tag %q, level %d: elite %v", tag, tc.q.level, want), qlGroupSrc, res})
	}
	finish(t, "advice-questelite-steps", "Offline elite and group quests: the what's-next mark of more quests", out)
}

// TestOfflineBenchmarkQuestEscortAsks: escort quests asked in more wordings get the line that the data marks none, and a quest that carries a group tag is no escort.
func TestOfflineBenchmarkQuestEscortAsks(t *testing.T) {
	esc := func(q, ref string, before bool) qlCase {
		return qlCase{ncCase: ncCase{q: q, ref: ref, src: qlEscortSrc, want: []string{qlEscortLine, "Say so"}, guide: 1, before: before,
			dataNote: "the dataset marks no quest as an escort and holds no escort NPC or route; the guides hold them"}}
	}
	qlRun(t, "advice-questescort-asks", "Offline escort quests: more wordings", []qlCase{
		esc("Which quests in Ashenvale are escort quests?", "no escort flag in the data: say so, list none", false),
		esc("Is Tharil'zun an escort quest?", "no escort flag in the data (the row's tag is group): say so", false),
		esc("What happens if the NPC dies during an escort quest?", "no escort restart rule in the data: say so", false),
		esc("Who do I escort in Stonetalon Mountains?", "no escort NPC in the data: say so", false),
		esc("Where does the escort quest in Redridge Mountains end?", "no escort end point in the data: say so", false),
		esc("How do I start the escort for Gizmo?", "no escort start in the data: say so", false),
		{ncCase: ncCase{q: "Is Humbert's Sword an escort or a group quest?", ref: "the row's tag is group; the data marks no escort", src: qlEscortSrc, want: []string{qlEscortLine, qlGroupLine}, guide: 1}, quest: 547, tag: "group"},
		{ncCase: ncCase{q: "What level is the quest Tharil'zun?", ref: "a level question is no escort question: no escort line", src: qlNoMixSrc, not: []string{qlEscortLine}}, quest: 19, tag: "group"},
	})
}

// TestOfflineBenchmarkQuestDungeonAsks: where a dungeon's quests start and end, asked with the dungeon named by its title or by kind, gets the line that the data ties a quest to a dungeon by its
// heading only and holds no start or turn-in place, and a guide page may be read.
func TestOfflineBenchmarkQuestDungeonAsks(t *testing.T) {
	dun := func(q, ref string, before bool) qlCase {
		return qlCase{ncCase: ncCase{q: q, ref: ref, src: qlDungSrc, want: []string{qlDungeonLine, "Say so"}, before: before,
			dataNote: "the dataset ties a quest to a dungeon by its heading and holds no start or turn-in place; the guides hold them"}}
	}
	// a dungeon named by its title is read by the named quest facts, which the guide lookup does not see, as for the other named lines
	kind := func(q, ref string, before bool) qlCase {
		c := dun(q, ref, before)
		c.guide = 1
		return c
	}
	qlRun(t, "advice-questdungeon-asks", "Offline dungeon quests: where they start and end", []qlCase{
		dun("Which quests start inside Wailing Caverns?", "instance_quests lists quests under Wailing Caverns, none marked as starting inside: say so", true),
		dun("Which quests turn in inside Scarlet Monastery?", "no turn-in place in the data: say so", true),
		dun("Are there quests in Deadmines I can pick up?", "no start place in the data: say so", true),
		dun("What quests do I get from Shadowfang Keep?", "no start place in the data: say so", true),
		dun("Do I get quests inside Blackfathom Deeps?", "no start place in the data: say so", true),
		kind("Which dungeon quests start inside the dungeon?", "no start place in the data: say so", true),
		{ncCase: ncCase{q: "Is Deviate Hides a dungeon quest?", ref: "the row's tag is dungeon; the heading is Wailing Caverns", src: qlDungSrc, want: []string{qlDungeonLine, "tag dungeon"}, guide: 1, before: true}, quest: 1486, tag: "dungeon"},
		{ncCase: ncCase{q: "Which dungeon quests can I turn in?", ref: "a question about the character's own quests: the what's-next list answers it, no limit line", src: qlNoMixSrc, not: []string{qlDungeonLine}}},
		{ncCase: ncCase{q: "What quests are in the Barrens?", ref: "a zone, no dungeon: no dungeon quest line", src: qlNoMixSrc, not: []string{qlDungeonLine}}},
	})
}

// qlPick names the quests a named dungeon's plan lists for a character of the side and level, beside the instance_quests rows for the dungeon the dataset gives.
type qlPick struct {
	dungeon string
	mapID   int64
	side    string
	level   int
}

// TestOfflineBenchmarkQuestDungeonList: the quests the dungeon plan lists are the instance_quests rows of the dungeon, of the character's side, in quest order, at most the plan's eight.
func TestOfflineBenchmarkQuestDungeonList(t *testing.T) {
	var out []benchRow
	for _, tc := range []qlPick{{"Wailing Caverns", 43, "Horde", 20}, {"Razorfen Kraul", 47, "Horde", 25}, {"Gnomeregan", 90, "Alliance", 25}, {"Scarlet Monastery", 189, "Horde", 30}, {"Uldaman", 70, "Alliance", 40}} {
		rows, err := qbStore().Filter("instance_quests", store.Range{Column: "map_id", Min: tc.mapID, Max: tc.mapID})
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for _, r := range rows {
			q := qbQuest(t, num(r["quest_id"]))
			if f := text(q["faction"]); f == "" || strings.EqualFold(f, tc.side) {
				ids = append(ids, num(r["quest_id"]))
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		if len(ids) > 8 {
			ids = ids[:8]
		}
		var want []string
		for _, id := range ids {
			want = append(want, text(qbQuest(t, id)["title"]))
		}
		p, _, err := dungeons.Named(tsChar(tc.side, tc.level), qbStore(), nil, tc.dungeon)
		var got []string
		if err == nil && p != nil {
			for _, q := range p.Pickups {
				got = append(got, q.Title)
			}
		}
		bad := ""
		if strings.Join(got, "|") != strings.Join(want, "|") {
			bad = "the dungeon's quest list is not the instance_quests rows of the side"
		}
		out = append(out, prRow(fmt.Sprintf("%s: the quests listed for a level %d %s", tc.dungeon, tc.level, tc.side), fmt.Sprintf("%d: %s", len(got), strings.Join(got, ", ")),
			fmt.Sprintf("dataset instance_quests map %d, side %s: %d: %s", tc.mapID, tc.side, len(want), strings.Join(want, ", ")), qlDungSrc, false, bad))
	}
	finish(t, "advice-questdungeon-list", "Offline dungeon quests: the list of a named dungeon", out)
}

// TestOfflineBenchmarkQuestGoldXPAsks: what a quest pays in gold and experience, asked in more wordings, gets the line that the data holds none.
func TestOfflineBenchmarkQuestGoldXPAsks(t *testing.T) {
	gold := func(q, ref string, before bool) qlCase {
		return qlCase{ncCase: ncCase{q: q, ref: ref, src: qlGoldSrc, want: []string{qlRewardLine, "Say so"}, guide: 1, before: before,
			dataNote: "the dataset holds no quest gold or reward; the guides hold the reward of a quest"}}
	}
	xp := func(q, ref string, before bool) qlCase {
		return qlCase{ncCase: ncCase{q: q, ref: ref, src: qlGoldSrc, want: []string{qlXPLine, "Say so"}, before: before,
			dataNote: "the dataset holds no quest XP; the advisor estimates it from the quest's level and says so"}}
	}
	qlRun(t, "advice-questgold-asks", "Offline quest gold and experience: more wordings", []qlCase{
		gold("How much gold does the quest Stolen Silver give?", "no gold in the data: say so", false),
		gold("Which quest gives the most gold at level 30?", "no gold in the data: say so, name none", false),
		gold("Do quests give more gold at level 60?", "no gold in the data: say so", false),
		gold("How much copper does a level 5 quest give?", "no copper in the data: say so", false),
		{ncCase: ncCase{q: "How much money does Solomon's Law pay?", ref: "no gold in the data: say so (the quest is named by its title)", src: qlGoldSrc, want: []string{qlRewardLine, "Say so"},
			dataNote: "the dataset holds no quest gold or reward; the guides hold the reward of a quest"}, quest: 91},
		xp("What is the best XP quest at level 20?", "no quest XP in the data: say so, name none", true),
		xp("How much XP does a level 25 quest give at level 25?", "no quest XP in the data: say so", false),
		xp("Do green quests give less XP?", "no quest XP in the data: say so", false),
		{ncCase: ncCase{q: "How much XP do I get from Humbert's Sword?", ref: "no quest XP in the data: say so (the quest is named by its title)", src: qlGoldSrc, want: []string{qlXPLine, "Say so"},
			dataNote: "the dataset holds no quest XP; the advisor estimates it from the quest's level and says so"}, quest: 547, tag: "group"},
	})
}

// TestOfflineBenchmarkQuestFactionAsks: which quests only one faction, race or class takes gets the line that the data holds the faction the reporters were of and no race or class mask, and a
// named quest carries its row.
func TestOfflineBenchmarkQuestFactionAsks(t *testing.T) {
	side := func(q, ref string, before bool) qlCase {
		return qlCase{ncCase: ncCase{q: q, ref: ref, src: qlSideSrc, want: []string{qlRaceLine, "Say so"}, guide: 1, before: before,
			dataNote: "the dataset holds the faction of the players who reported a quest and no race or class mask; the guides hold who may take a quest"}}
	}
	named := func(q, ref string, id int64, tag string) qlCase {
		c := side(q, ref, true) // before the fix the row carried the faction and the heading, not the level or the tag
		c.guide, c.quest, c.tag = 0, id, tag
		c.want = append(c.want, qlRowText(t, id))
		return c
	}
	qlRun(t, "advice-questfaction-asks", "Offline faction, race and class quests: more wordings", []qlCase{
		side("Which quests can only a rogue do?", "no class mask in the data: say so", true),
		side("Are there quests only orcs can do?", "no race mask in the data: say so", false),
		side("Can a Tauren take Alliance quests?", "no race mask in the data: say so", false),
		side("Which quests are only for night elves?", "no race mask in the data: say so", false),
		side("What quests are exclusive to the Alliance in the Barrens?", "the faction of the reporters only: say so", false),
		side("Which quests are Horde only in Ashenvale?", "the faction of the reporters only: say so", false),
		named("Is Jitters' Growling Gut a Horde quest?", "quests_observed faction alliance", 5, ""),
		named("Can an Alliance player do Stonetalon Standstill?", "quests_observed faction horde", 25, ""),
		named("Is Humbert's Sword available to both factions?", "quests_observed faction horde", 547, "group"),
		named("Is there a Horde version of the Alliance quest Solomon's Law?", "quests_observed faction alliance", 91, ""),
		{ncCase: ncCase{q: "Which quests should I do for XP?", ref: "no side question: no race line", src: qlNoMixSrc, not: []string{qlRaceLine}}},
	})
}
