package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline dungeon wing, boss order, dungeon quest count, class trainer and weapon skill trainer recheck: what the advisor puts in front of the model when a player asks which wing of a dungeon to run first, in
// what order its bosses come and which one is last, how many quests a dungeon has and where they start, where a class trainer stands for the dungeon's city, and where each weapon skill is trained by faction,
// beside the dataset's rows (instances, instance_bosses, instance_quests, quests_observed, weapon_skills, weapon_masters) read at run time and the game's own lists in the guides the earlier benchmarks cite
// (the Warcraft Wiki dungeon, class trainer and Weapon Master pages, Wowhead Classic's boss lists, the Forever leveling guides; no browser was used). The advisor's answer for a dungeon is the dungeon plan's text (its
// "All bosses" line is the dataset's order); for a question it is the facts lines the ask path adds. The dataset holds no wing, quarter or part, no route and no flag for a rare or optional boss, and ties quests to
// a dungeon's heading for some dungeons only, so a question about them carries the line that says so and lets the model read a guide page. A difference the dataset's own rows cause is marked "(data)": it is a
// data finding, not the advisor's to fix. A row marked "before" gave the model no line, or no guide to read, before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	dwOrderSrc   = "dataset instance_bosses (name, order_index, difficulty_id: the client's encounter list; no wing, route or rare flag); game: each dungeon's boss list in kill order (Warcraft Wiki, Wowhead Classic dungeon pages)"
	dwWingSrc    = "dataset instance_bosses (no wing, quarter or part column; every boss is one ordered list per map); game: the wings of Scarlet Monastery, Dire Maul, Maraudon, Blackrock Spire and Stratholme (Warcraft Wiki, Forever leveling guides)"
	dwCountSrc   = "dataset instance_quests (map_id, quest_id, reason \"category\": the heading a quest sits under, for some dungeons only); game: each dungeon's quest list (Warcraft Wiki, Wowhead Classic, Forever leveling guides)"
	dwStartSrc   = "dataset quests_observed (giver_npc_id on a few rows, no NPC position or zone), instance_quests; game: where each dungeon quest starts and ends (Warcraft Wiki, Forever leveling guides)"
	dwWeaponSrc  = "dataset weapon_skills (learnable by class), weapon_masters (name, city, place, faction, cost and level by skill); game: Weapon Masters of each capital train weapon skills, never the class trainer (Warcraft Wiki, Weapon Master; Wowhead Classic NPC pages)"
	dwTrainerSrc = "the advisor's class trainer city list (levelup.ClassCities); the dataset's trainers table holds profession trainers only; game: the capitals with a trainer for each class (Warcraft Wiki, Class trainer; Forever leveling guides)"
	dwQuietSrc   = "no such question: the line must not be added"

	dwOrderLine = "Dungeon boss order and wings:"
	dwCountLine = "Dungeon quest count:"
)

// dwFacts is every facts line the advisor adds for the question: the ones of cqFacts, the named trainers and the class trainer cities.
func dwFacts(q, side, class string, level int) string {
	c := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &level}
	parts := []string{cqFacts(q, side, class, level, nil)}
	for _, f := range []string{ask.NamedTrainerFacts(cqStore(), q), ask.TrainerWhereFacts(c, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// dwArea is the area name of one half of a split test; dwHalf the half of the cases: a test of ten questions is two, to keep each under the CPU cap.
func dwArea(area string, part int) string { return area + []string{"-a", "-b"}[part] }

func dwHalf(part int, cases []dwCase) []dwCase {
	if part == 0 {
		return cases[:(len(cases)+1)/2]
	}
	return cases[(len(cases)+1)/2:]
}

// dwCase is one question: the markers its facts must carry and must not, whether a guide page may be read, the game's value and the dataset's.
type dwCase struct {
	q, side, class string
	level          int // 0 is 40
	want, not      []string
	guide          bool
	ref, src       string
	data           string // the dataset's gap leaves the game's value unanswered: a data finding
	before         bool
}

func dwRun(t *testing.T, area, title string, cases []dwCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		if lv == 0 {
			lv = 40
		}
		facts := dwFacts(tc.q, tc.side, tc.class, lv)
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
		if bad == "" && ask.GuideLookup(tc.q) != tc.guide {
			bad = fmt.Sprintf("guide lookup is %v, want %v", !tc.guide, tc.guide)
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- boss order: the dungeon plan's "All bosses" line ----

// dwBosses is the dungeon plan's "All bosses" line, as a list.
func dwBosses(t *testing.T, name string) []string {
	t.Helper()
	c := character.Character{Faction: "Alliance", Class: "WARRIOR"}
	p, togo, err := dungeons.Named(c, qbStore(), nil, name)
	if err != nil || p == nil {
		t.Fatalf("%s: %v", name, err)
	}
	for _, l := range strings.Split(dungeons.RenderNamed(c, *p, togo), "\n") {
		if _, list, ok := strings.Cut(l, "All bosses: "); ok {
			return strings.Split(list, ", ")
		}
	}
	return nil
}

// dwOrder is a dungeon's boss list as the game's guides give it: the first and the last boss, how many there are, and pairs of bosses with the first of each killed before the second.
type dwOrder struct {
	dungeon, first, last string
	count                int
	pairs                [][2]string
	ref                  string
}

// dwSpelling are the names a guide spells that the list of the dungeon must hold: the client's list spells Gelihast "Geilhast".
var dwSpelling = map[string][]string{"Blackfathom Deeps": {"Gelihast"}}

func dwIndex(list []string, name string) int {
	for i, b := range list {
		if b == name {
			return i
		}
	}
	return -1
}

// dwOrderRun checks the dungeon plan's list for each dungeon against the guide's: the list is the dataset's order, so a difference is the dataset's.
func dwOrderRun(t *testing.T, area, title string, cases []dwOrder) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		list := dwBosses(t, tc.dungeon)
		var diffs []string
		if len(list) == 0 {
			diffs = append(diffs, "the plan lists no bosses")
		} else {
			if tc.first != "" && list[0] != tc.first { // a first boss the guides do not agree on is left unchecked
				diffs = append(diffs, "the list starts with "+list[0])
			}
			if list[len(list)-1] != tc.last {
				diffs = append(diffs, "the list ends with "+list[len(list)-1])
			}
			if tc.count > 0 && len(list) != tc.count {
				diffs = append(diffs, fmt.Sprintf("the list has %d names", len(list)))
			}
			for _, h := range dwSpelling[tc.dungeon] {
				if dwIndex(list, h) < 0 {
					diffs = append(diffs, "the list lacks "+h)
				}
			}
			for _, p := range tc.pairs {
				if i, j := dwIndex(list, p[0]), dwIndex(list, p[1]); i < 0 || j < 0 || i > j {
					diffs = append(diffs, p[1]+" listed before "+p[0])
				}
			}
		}
		got := "no list"
		if len(list) > 0 {
			got = fmt.Sprintf("%d: first %s, last %s", len(list), list[0], list[len(list)-1])
		}
		bad := ""
		if len(diffs) > 0 {
			bad = strings.Join(diffs, "; ") + " (data)" // the plan prints the dataset's list as it is
		}
		out = append(out, prRow(tc.dungeon+": the boss list", got, tc.ref, dwOrderSrc, false, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkDungeonBossOrderA: the boss list of the low dungeons is the dataset's order; beside the guides' lists the final boss, the first and the count are the game's, bar the rows noted.
func TestOfflineBenchmarkDungeonBossOrderA(t *testing.T) {
	dwOrderRun(t, "advice-dungeon-boss-order-a", "Offline dungeon boss order: the early dungeons", []dwOrder{
		{"Ragefire Chasm", "Oggleflint", "Bazzalan", 4, nil, "Oggleflint, Taragaman the Hungerer, Jergosh the Invoker, Bazzalan"},
		{"Shadowfang Keep", "Rethilgore", "Archmage Arugal", 8, nil, "Rethilgore to Archmage Arugal: eight bosses, Arugal last"},
		{"Stormwind Stockade", "Targorr the Dread", "Bazil Thredd", 5, nil, "Targorr, Kam Deepfury, Hamhock, Dextren Ward, Bazil Thredd"},
		{"Gnomeregan", "Grubbis", "Mekgineer Thermaplugg", 5, nil, "Grubbis, Viscous Fallout, Electrocutioner 6000, Crowd Pummeler 9-60, Mekgineer Thermaplugg"},
		{"Wailing Caverns", "", "Mutanus the Devourer", 8, [][2]string{{"Verdan the Everliving", "Mutanus the Devourer"}}, "eight bosses; Mutanus the Devourer last, after Verdan the Everliving"},
		{"Deadmines", "Rhahk'Zor", "Edwin VanCleef", 7, [][2]string{{"Mr. Smite", "Captain Greenskin"}}, "Rhahk'Zor, Sneed's Shredder, Gilnid, Mr. Smite, Captain Greenskin, Cookie, Edwin VanCleef; Miner Johnson is a rare, no boss"},
		{"Blackfathom Deeps", "Ghamoo-ra", "Aku'mai", 7, nil, "Ghamoo-ra, Lady Sarevess, Gelihast, Lorgus Jett, Old Serra'kis, Twilight Lord Kelris, Aku'mai"},
	})
}

// TestOfflineBenchmarkDungeonBossOrderB: the boss list of the middle dungeons.
func TestOfflineBenchmarkDungeonBossOrderB(t *testing.T) {
	dwOrderRun(t, "advice-dungeon-boss-order-b", "Offline dungeon boss order: the middle dungeons", []dwOrder{
		{"Razorfen Kraul", "Roogug", "Charlga Razorflank", 6, nil, "Roogug to Charlga Razorflank: six bosses"},
		{"Scarlet Monastery", "Interrogator Vishas", "High Inquisitor Whitemane", 7, [][2]string{{"Bloodmage Thalnos", "Houndmaster Loksey"}, {"Arcanist Doan", "Herod"}, {"Herod", "High Inquisitor Fairbanks"}},
			"Graveyard (Vishas, Thalnos), Library (Loksey, Doan), Armory (Herod), Cathedral (Fairbanks, Whitemane)"},
		{"Razorfen Downs", "", "Amnennar the Coldbringer", 0, nil, "Tuten'kash first, Amnennar the Coldbringer last"},
		{"Uldaman", "Revelosh", "Archaedas", 8, nil, "Revelosh, the Lost Dwarves, Ironaya, Obsidian Sentinel, Ancient Stone Keeper, Galgann Firehammer, Grimlok, Archaedas"},
		{"Zul'Farrak", "", "Chief Ukorz Sandscalp", 8, nil, "eight bosses; Chief Ukorz Sandscalp last"},
		{"Maraudon", "Noxxion", "Princess Theradras", 8, nil, "Noxxion first, Princess Theradras last: eight bosses"},
		{"Sunken Temple", "Atal'alarion", "Shade of Eranikus", 8, nil, "Atal'alarion first, the Shade of Eranikus last"},
	})
}

// TestOfflineBenchmarkDungeonBossOrderC: the boss list of the level 60 dungeons.
func TestOfflineBenchmarkDungeonBossOrderC(t *testing.T) {
	dwOrderRun(t, "advice-dungeon-boss-order-c", "Offline dungeon boss order: the level 60 dungeons", []dwOrder{
		{"Blackrock Depths", "", "Emperor Dagran Thaurissan", 0, nil, "High Interrogator Gerstahn first, Emperor Dagran Thaurissan last"},
		{"Blackrock Spire", "", "General Drakkisath", 0, nil, "Lower Spire to Overlord Wyrmthalak, then Upper Spire to General Drakkisath; Lord Valthalak is a summoned bonus boss after him"},
		{"Scholomance", "", "Darkmaster Gandling", 0, nil, "Darkmaster Gandling last"},
		{"Stratholme", "", "Baron Rivendare", 0, nil, "Baron Rivendare is the last boss; Stonespine and the others after him are rare spawns"},
		{"Dire Maul", "", "King Gordok", 0, nil, "the three wings end with Alzzin the Wildshaper, Prince Tortheldrin and King Gordok; Lord Hel'nurath and Tsu'zee are rares"},
	})
}

// ---- boss order and wing questions ----

// TestOfflineBenchmarkDungeonWingQuestions: which wing, part or side of a dungeon to run first is no row of the dataset (one ordered list per map): the question carries the line that says so, names no wing from memory
// and lets the model read a guide page.
func TestOfflineBenchmarkDungeonWingQuestionsA(t *testing.T) { dungeonWingQuestions(t, 0) }
func TestOfflineBenchmarkDungeonWingQuestionsB(t *testing.T) { dungeonWingQuestions(t, 1) }

func dungeonWingQuestions(t *testing.T, part int) {
	w := func(q, ref string) dwCase {
		return dwCase{q: q, side: "Alliance", class: "WARRIOR", want: []string{dwOrderLine, "no wing, quarter or part"}, guide: true, ref: ref, src: dwWingSrc, before: true,
			data: "the dataset holds no wing, part or route for any dungeon"}
	}
	dwRun(t, dwArea("advice-dungeon-wings", part), "Offline dungeon wings: which to run first", dwHalf(part, []dwCase{
		w("Which wing of Scarlet Monastery should I do first?", "four wings: the Graveyard, Library, Armory and Cathedral, usually run in that order"),
		w("Which Dire Maul wing should I run first?", "three wings: East, West and North"),
		w("Which Maraudon wing is best for a level 45?", "three parts: the Orange, Purple and Wicked Grotto"),
		w("Which Blackrock Spire part do I do first?", "Lower Blackrock Spire, then Upper"),
		w("Should I do the Library or the Armory first in Scarlet Monastery?", "the Library wing comes before the Armory in the usual route (Graveyard, Library, Armory, Cathedral)"),
		w("Do I do the Stratholme living side or the undead side first?", "two sides, the living (Scarlet) and the undead, with a way in to each"),
	}))
}

// TestOfflineBenchmarkDungeonBossOrderQuestions: which boss comes first or last, in what order they come and how many there are, is the dataset's list: the question carries the line that it is the client's order, no
// route, and that a list can end with rare spawns, and lets the model read a guide page.
func TestOfflineBenchmarkDungeonBossOrderQuestionsA(t *testing.T) { dungeonBossOrderQuestions(t, 0) }
func TestOfflineBenchmarkDungeonBossOrderQuestionsB(t *testing.T) { dungeonBossOrderQuestions(t, 1) }

func dungeonBossOrderQuestions(t *testing.T, part int) {
	o := func(q, ref string) dwCase {
		return dwCase{q: q, side: "Alliance", class: "WARRIOR", want: []string{dwOrderLine, "not a route"}, guide: true, ref: ref, src: dwOrderSrc, before: true}
	}
	dwRun(t, dwArea("advice-dungeon-boss-order-questions", part), "Offline dungeon boss order: the questions", dwHalf(part, []dwCase{
		o("What order do the bosses come in Scarlet Monastery?", "Vishas and Thalnos, Loksey and Doan, Herod, Fairbanks and Whitemane"),
		o("What is the boss order in Deadmines?", "Rhahk'Zor, Sneed, Gilnid, Smite, Greenskin, Cookie, VanCleef"),
		o("Who is the last boss of Stratholme?", "Baron Rivendare"),
		o("Which Scholomance boss comes first?", "the guides start with Kirtonos the Herald or Jandice Barov, by route"),
		o("How many bosses are in Gnomeregan?", "five"),
		o("Which is the final boss of Blackrock Spire?", "General Drakkisath"),
		o("What is the first boss in Molten Core?", "Lucifron"),
		o("In Deadmines do I kill Mr. Smite before Captain Greenskin?", "Mr. Smite first, then the ship"),
		{q: "What does Wing Clip do?", side: "Alliance", class: "HUNTER", not: []string{dwOrderLine}, ref: "a hunter spell, no wing of a dungeon", src: dwQuietSrc},
		{q: "Which boss drops the best sword in Scarlet Monastery?", side: "Alliance", class: "WARRIOR", not: []string{dwOrderLine}, guide: true, ref: "a drop question: the boss loot line's, no order line", src: dwQuietSrc},
	}))
}

// ---- dungeon quests: the count and where they start ----

// dwQuestRows is how many distinct quests the dataset's instance_quests rows tie to the named dungeon, read at run time.
func dwQuestRows(t *testing.T, name string) int {
	t.Helper()
	row := rowByName(t, qbStore(), "instances", name)
	id := num(row["map_id"])
	rows, err := qbStore().Filter("instance_quests", store.Range{Column: "map_id", Min: id, Max: id})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
	for _, r := range rows {
		seen[num(r["quest_id"])] = true
	}
	return len(seen)
}

// TestOfflineBenchmarkDungeonQuestCounts: how many quests a dungeon has is no figure of the dataset: its instance_quests rows are the least the dungeon has, and a dungeon with no row has quests all the same. The line
// gives the rows' count for the dungeon named, calls it the least and not the total, and lets the model read a guide page; a dungeon with no row is a data finding.
func TestOfflineBenchmarkDungeonQuestCountsA(t *testing.T) { dungeonQuestCounts(t, 0) }
func TestOfflineBenchmarkDungeonQuestCountsB(t *testing.T) { dungeonQuestCounts(t, 1) }

func dungeonQuestCounts(t *testing.T, part int) {
	var cases []dwCase
	for _, d := range []struct{ q, name, game string }{
		{"How many quests does Wailing Caverns have?", "Wailing Caverns", "Wailing Caverns has quests for both sides: the rows are the least"},
		{"How many quests are there in Gnomeregan?", "Gnomeregan", "Gnomeregan has quests for both sides: the rows are the least"},
		{"How many quests can I get in Scarlet Monastery?", "Scarlet Monastery", "Scarlet Monastery has quests for both sides: the rows are the least"},
		{"How many quests are in Razorfen Downs?", "Razorfen Downs", "Razorfen Downs has quests: the rows are the least"},
		{"How many quests are there in the Deadmines?", "Deadmines", "the Deadmines has dungeon quests for both sides; the dataset files none under its heading"},
		{"How many quests does the Stockade have?", "Stormwind Stockade", "the Stockade has dungeon quests; the dataset files none under its heading"},
		{"How many quests are there in Maraudon?", "Maraudon", "Maraudon has dungeon quests for both sides; the dataset files none under its heading"},
		{"How many quests does Blackrock Depths have?", "Blackrock Depths", "Blackrock Depths has many quests for both sides; the dataset files none under its heading"},
	} {
		n := dwQuestRows(t, d.name)
		want := []string{dwCountLine, fmt.Sprintf("What the data holds for %s: %d quest(s) filed under its heading", d.name, n)}
		c := dwCase{q: d.q, side: "Alliance", class: "WARRIOR", want: want, guide: true, ref: fmt.Sprintf("dataset instance_quests for %s: %d; %s", d.name, n, d.game), src: dwCountSrc, before: true}
		if n == 0 {
			c.want = []string{dwCountLine, fmt.Sprintf("What the data holds for %s: no quest filed under its heading", d.name)}
			c.data = "the dataset files no quest under " + d.name + "'s heading, and the game has some"
		}
		cases = append(cases, c)
	}
	cases = append(cases, dwCase{q: "How many dungeon quests are there?", side: "Alliance", class: "WARRIOR", want: []string{dwCountLine, "the least the dungeon has"}, guide: true,
		ref: "every Classic dungeon has quests; the dataset's rows cover some dungeons only", src: dwCountSrc, before: true})
	cases = append(cases, dwCase{q: "How many quests do I have in my log?", side: "Alliance", class: "WARRIOR", not: []string{dwCountLine}, ref: "the character's own quest log, no dungeon", src: dwQuietSrc})
	dwRun(t, dwArea("advice-dungeon-quest-counts", part), "Offline dungeon quests: how many", dwHalf(part, cases))
}

// TestOfflineBenchmarkDungeonQuestStarts: where a dungeon's quests start is the guides': the dataset holds a giver id on a few quests and no NPC position or zone, and the advisor says so.
func TestOfflineBenchmarkDungeonQuestStarts(t *testing.T) {
	st := func(q, ref string) dwCase {
		return dwCase{q: q, side: "Alliance", class: "WARRIOR", want: []string{"Dungeon quests:", "Say so"}, guide: true, ref: ref, src: dwStartSrc, before: q == "What quests can I get in Blackfathom Deeps?",
			data: "the dataset holds no starting NPC or zone for the dungeon's quests"}
	}
	dwRun(t, "advice-dungeon-quest-starts", "Offline dungeon quests: where they start", []dwCase{
		st("Where do the Scarlet Monastery quests start?", "each quest has a giver in a town the guides name, for both sides"),
		st("What quests can I get in Blackfathom Deeps?", "each quest has a giver and a town the guides name"),
		st("Where do I get quests for Zul'Farrak?", "each quest has a giver and a town the guides name"),
		st("Which Wailing Caverns quests start inside the dungeon?", "the guides say which Wailing Caverns quests start outside and which inside"),
	})
}

// ---- class trainers for a dungeon's city ----

// TestOfflineBenchmarkDungeonCityClassTrainers: the class trainer of a player in a dungeon's entry city is the advisor's own city list for the class, both sides, and names no NPC or position (the dataset's trainers
// table holds profession trainers only); beside the game's trainer cities each class's list is the game's.
func TestOfflineBenchmarkDungeonCityClassTrainersA(t *testing.T) { dungeonCityClassTrainers(t, 0) }
func TestOfflineBenchmarkDungeonCityClassTrainersB(t *testing.T) { dungeonCityClassTrainers(t, 1) }

func dungeonCityClassTrainers(t *testing.T, part int) {
	tr := func(q, side, class, list, ref string) dwCase {
		return dwCase{q: q, side: side, class: class, want: []string{"Class trainer location:", list}, ref: ref, src: dwTrainerSrc}
	}
	dwRun(t, dwArea("advice-dungeon-class-trainers", part), "Offline class trainers by dungeon city", dwHalf(part, []dwCase{
		tr("Where do I train my warlock spells before Ragefire Chasm?", "Horde", "WARLOCK", "a warlock trainer stands in (Horde: Undercity, Orgrimmar; Alliance: Stormwind City, Ironforge)", "Orgrimmar (Ragefire Chasm's city) has a warlock trainer; so do Undercity, Stormwind and Ironforge"),
		tr("Is there a mage trainer near the Stockade?", "Alliance", "MAGE", "a mage trainer stands in (Horde: Undercity, Orgrimmar; Alliance: Stormwind City, Ironforge)", "Stormwind (the Stockade's city) has a mage trainer in the Mage Quarter"),
		tr("Where is the rogue trainer in Orgrimmar?", "Horde", "ROGUE", "a rogue trainer stands in (Horde: Undercity, Orgrimmar; Alliance: Stormwind City, Ironforge, Darnassus)", "Orgrimmar has a rogue trainer, in the Valley of Shadows"),
		tr("Is there a druid trainer in Stormwind?", "Alliance", "DRUID", "a druid trainer stands in (Horde: Thunder Bluff; Alliance: Darnassus)", "Stormwind has no druid trainer: Darnassus has"),
		tr("Where can I find a hunter trainer in Stormwind?", "Alliance", "HUNTER", "a hunter trainer stands in (Horde: Orgrimmar, Thunder Bluff; Alliance: Ironforge, Darnassus)", "Stormwind has no hunter trainer: Ironforge and Darnassus have"),
		tr("Where is the priest trainer near Shadowfang Keep?", "Horde", "PRIEST", "a priest trainer stands in (Horde: Undercity, Orgrimmar, Thunder Bluff; Alliance: Stormwind City, Ironforge, Darnassus)", "Undercity (the road to Shadowfang Keep) has a priest trainer"),
		tr("Where is the paladin trainer in Ironforge?", "Alliance", "PALADIN", "a paladin trainer stands in (Horde: Silvermoon City; Alliance: Stormwind City, Ironforge)", "Ironforge has a paladin trainer, in the Hall of Arms"),
	}))
}

// ---- weapon skill trainers by faction and weapon type ----

// TestOfflineBenchmarkWeaponTrainersAlliance: the Alliance's Weapon Masters by weapon type: Woo Ping in Stormwind, Buliwyf Stonehand in Ironforge, Ilyenia Moonfire in Darnassus; the price and level come from the rows.
func TestOfflineBenchmarkWeaponTrainersAllianceA(t *testing.T) { weaponTrainersAlliance(t, 0) }
func TestOfflineBenchmarkWeaponTrainersAllianceB(t *testing.T) { weaponTrainersAlliance(t, 1) }

func weaponTrainersAlliance(t *testing.T, part int) {
	wt := func(q, class, want, ref string, not ...string) dwCase {
		return dwCase{q: q, side: "Alliance", class: class, want: []string{want}, not: not, guide: true, ref: ref, src: dwWeaponSrc}
	}
	dwRun(t, dwArea("advice-weapon-trainers-alliance", part), "Offline weapon skill trainers: the Alliance", dwHalf(part, []dwCase{
		{q: "Where do I train two-handed swords?", side: "Alliance", class: "WARRIOR", want: []string{"Woo Ping in Stormwind City for 10s"}, not: []string{"Archibald"}, ref: "Woo Ping, Stormwind", src: dwWeaponSrc},
		wt("Where does a rogue learn bows?", "ROGUE", "Ilyenia Moonfire in Darnassus for 10s", "Ilyenia Moonfire, Darnassus", "Woo Ping"),
		wt("Where does a paladin learn polearms?", "PALADIN", "Woo Ping in Stormwind City for 1g (level 20)", "Woo Ping teaches Polearms from level 20 for 1 gold", "Archibald"),
		wt("Where does a priest learn staves?", "PRIEST", "Ilyenia Moonfire in Darnassus for 10s; Woo Ping in Stormwind City for 10s", "Ilyenia Moonfire and Woo Ping teach Staves"),
		wt("Where does a hunter learn guns?", "HUNTER", "Buliwyf Stonehand in Ironforge for 10s", "Buliwyf Stonehand, Ironforge", "Ansekhwa"),
		wt("Where does a warrior learn thrown weapons?", "WARRIOR", "Ilyenia Moonfire in Darnassus for 10s", "Ilyenia Moonfire, Darnassus"),
		wt("Where does a rogue learn crossbows?", "ROGUE", "Woo Ping in Stormwind City for 10s", "Woo Ping, Stormwind"),
		wt("Where does a paladin learn two-handed maces?", "PALADIN", "Buliwyf Stonehand in Ironforge for 10s", "Buliwyf Stonehand, Ironforge"),
		{q: "Where does a warrior learn fist weapons?", side: "Alliance", class: "WARRIOR", want: []string{"Buliwyf Stonehand in Ironforge for 10s", "Ilyenia Moonfire in Darnassus for 10s"}, guide: true, ref: "Buliwyf Stonehand and Ilyenia Moonfire teach Fist Weapons", src: dwWeaponSrc},
	}))
}

// TestOfflineBenchmarkWeaponTrainersHorde: the Horde's Weapon Masters by weapon type: Hanashi and Sayoc in Orgrimmar, Ansekhwa in Thunder Bluff, Archibald in Undercity.
func TestOfflineBenchmarkWeaponTrainersHordeA(t *testing.T) { weaponTrainersHorde(t, 0) }
func TestOfflineBenchmarkWeaponTrainersHordeB(t *testing.T) { weaponTrainersHorde(t, 1) }

func weaponTrainersHorde(t *testing.T, part int) {
	wt := func(q, class, want, ref string, not ...string) dwCase {
		return dwCase{q: q, side: "Horde", class: class, want: []string{want}, not: not, guide: true, ref: ref, src: dwWeaponSrc}
	}
	dwRun(t, dwArea("advice-weapon-trainers-horde", part), "Offline weapon skill trainers: the Horde", dwHalf(part, []dwCase{
		{q: "Where do I train two-handed swords?", side: "Horde", class: "WARRIOR", want: []string{"Archibald in Undercity, War Quarter for 10s"}, not: []string{"Woo Ping"}, ref: "Archibald, Undercity", src: dwWeaponSrc},
		wt("Where does a hunter learn guns?", "HUNTER", "Ansekhwa in Thunder Bluff, Lower Rise for 10s", "Ansekhwa, Thunder Bluff", "Buliwyf"),
		wt("Where does a rogue learn crossbows?", "ROGUE", "Archibald in Undercity, War Quarter for 10s", "Archibald, Undercity"),
		wt("Where does a shaman learn one-handed maces?", "SHAMAN", "Ansekhwa in Thunder Bluff, Lower Rise for 10s", "Ansekhwa, Thunder Bluff"),
		wt("Where does a warrior learn fist weapons?", "WARRIOR", "Sayoc in Orgrimmar, Valley of Honor for 10s", "Sayoc, Orgrimmar"),
		wt("Where does a mage learn staves?", "MAGE", "Hanashi in Orgrimmar, Valley of Honor for 10s; Ansekhwa in Thunder Bluff, Lower Rise for 10s", "Hanashi and Ansekhwa teach Staves"),
		wt("Where does a warrior learn polearms?", "WARRIOR", "Archibald in Undercity, War Quarter for 1g (level 20)", "Archibald teaches Polearms from level 20 for 1 gold"),
		{q: "Where is the weapon master in Orgrimmar?", side: "Horde", class: "WARRIOR", want: []string{"Hanashi in Orgrimmar, Valley of Honor:", "Sayoc in Orgrimmar, Valley of Honor:"}, ref: "Hanashi and Sayoc stand in the Valley of Honor", src: dwWeaponSrc},
		{q: "Where is the weapon master in Stormwind?", side: "Horde", class: "WARRIOR", want: []string{"lists no Weapon Master of the character's faction in Stormwind;"}, ref: "the Alliance's Woo Ping stands in Stormwind; a Horde player is sent to the Horde cities", src: dwWeaponSrc},
	}))
}
