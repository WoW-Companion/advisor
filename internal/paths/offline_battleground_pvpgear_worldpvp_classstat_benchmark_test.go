package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/stats"
)

// The offline battleground level, PvP rank gear, world PvP and class stat priority recheck: what the advisor puts in front of the model when a player asks the level a battleground opens at and the bracket
// a level falls in, what a PvP rank piece needs and who may wear it, which objectives a zone's world PvP fights over, and which stats a class and spec favors on leveling gear, beside the dataset's rows (ui_maps names the
// three battlegrounds' maps and their parent zones; items hold the rank pieces' required level, item level, class mask and binding; no row holds a battleground level, bracket or team size, an honor cost,
// a rank requirement, a vendor of a rank piece or a world PvP objective) and the game's public rules the earlier PvP benchmarks cite (Warsong Gulch from level 10, Arathi Basin from 20 and Alterac Valley from 51, in
// brackets of ten levels; teams of 10, 15 and 40). The Forever guides the dataset records (profession_routes) hold no battleground, rank gear or world PvP page: the guide the advisor reads is a live one, so a row
// checks that the advisor offers the guide lookup and states no figure of its own. A difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the model no facts or a wrong answer
// before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	bwxBGSrc     = "dataset ui_maps (the maps of the three battlegrounds and their parent zones), instances (dungeon and raid only: no battleground row); game: Warcraft Wiki battlegrounds (Warsong Gulch 10+, Arathi Basin 20+, Alterac Valley 51+, brackets of ten levels, teams of 10, 15 and 40); Forever guides: read live"
	bwxRankSrc   = "dataset items (name, required_level, item_level, binding, allowable_class_mask: no honor cost, rank or vendor row); game: Warcraft Wiki PvP ranks and the rank gear sold by a faction's quartermasters; Forever gear guides: read live"
	bwxWorldSrc  = "dataset ui_maps (zone names and parents only: no world PvP objective, tower, village or buff row); game: Warcraft Wiki world PvP (Eastern Plaguelands towers, Silithus, Tarren Mill and Southshore, Hellfire, Zangarmarsh, Terokkar, Halaa); Forever guides: read live"
	bwxStatSrc   = "game stat convention (public Classic leveling guides: the primary stat of each spec, then the next); the dataset has no stat priority table; Forever leveling and gear guides: read live"
	bwxSuffixSrc = "dataset random_suffixes (the suffix names and their stats); game: the Classic suffix convention for a class's stat order"
	bwxQuietSrc  = "no PvP question: a place, a quest or an item that shares a word"
)

// bwxCase is a question, the facts markers it must and must not carry, and the guide lookup it must be offered (when set).
type bwxCase struct {
	q, side, class string
	level          int
	want, not      []string
	guide          bool   // the model is offered a guide page for it
	ref, src       string // the reference value and its source
	data           string // set when the dataset's own gap leaves the value unanswered: the row is a data finding
	before         bool
}

// bwxFacts is every facts line the advisor adds for the question: the mixed lines of the travel and limit facts, and the item tooltip and fit lines.
func bwxFacts(tc bwxCase) string {
	lv := tc.level
	if lv == 0 {
		lv = 60
	}
	parts := []string{ptxFacts(tc.q, tc.side, tc.class, lv, nil), ask.ItemTooltipFacts(ptxStore(), tc.q), ask.ItemFitFacts(ptxStore(), tc.q)}
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

func bwxRun(t *testing.T, area, title string, cases []bwxCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := bwxFacts(tc)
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
		if bad == "" && tc.guide && !ask.GuideLookup(tc.q) {
			bad = "no guide page is offered"
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		ref := tc.ref
		if tc.guide {
			ref += "; a guide page is offered"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

const (
	bwxBG   = "Battlegrounds: the game data holds no battleground row"
	bwxNoLv = "give no level or bracket from memory"
	bwxHon  = "Honor and PvP ranks: the game data holds no honor points, rank, rank requirement or title"
	bwxWpvp = "World PvP objectives: the game data holds no world PvP objective"
)

// ---- battleground unlock level and bracket ----

// TestOfflineBenchmarkBattlegroundUnlockLevels: the level a battleground opens at, the bracket a level falls in and the size of a team: the data holds none, so the advisor says so with no figure and offers a guide page; a battleground's own map is no
// place the data lacks.
var bwxUnlockCases = []bwxCase{
	{q: "What is the minimum level for Alterac Valley?", side: "Horde", class: "HUNTER", want: []string{bwxBG, bwxNoLv}, not: []string{"Not in the data"}, guide: true, ref: "Alterac Valley opens at level 51 (data: none)", src: bwxBGSrc, data: "no battleground level row in the dataset"},
	{q: "What bracket is a level 33 in for Arathi Basin?", side: "Alliance", class: "MAGE", want: []string{bwxBG, bwxNoLv}, not: []string{"Not in the data"}, guide: true, ref: "Arathi Basin bracket 30 to 39 (data: none)", src: bwxBGSrc, data: "no battleground bracket row in the dataset"},
	{q: "Can a level 9 character queue for Warsong Gulch?", side: "Horde", class: "ROGUE", want: []string{bwxBG, bwxNoLv}, guide: true, ref: "no: Warsong Gulch opens at level 10 (data: none)", src: bwxBGSrc, data: "no battleground level row in the dataset"},
	{q: "Where is the Arathi Basin battlemaster?", side: "Alliance", class: "PALADIN", want: []string{bwxBG, "battlemaster"}, not: []string{"Not in the data"}, guide: true, ref: "ui_maps names Arathi Basin: it is no place the data lacks; a battlemaster's position is the player's QuestieDB's", src: bwxBGSrc},
	{q: "Where is the entrance to Alterac Valley?", side: "Horde", class: "WARRIOR", want: []string{bwxBG}, not: []string{"Not in the data"}, guide: true, ref: "ui_maps names Alterac Valley under its parent zone; no entrance position", src: bwxBGSrc},
	{q: "Which battlegrounds can a level 25 do?", side: "Alliance", class: "PRIEST", level: 25, want: []string{bwxBG, bwxNoLv}, guide: true, ref: "Warsong Gulch and Arathi Basin (data: none)", src: bwxBGSrc, data: "no battleground level row in the dataset"},
	{q: "How many players does Warsong Gulch need to start?", side: "Horde", class: "SHAMAN", want: []string{bwxBG}, guide: true, ref: "10 a side (data: none)", src: bwxBGSrc, data: "no battleground team size row in the dataset"},
	{q: "Is Alterac Valley 40 versus 40?", side: "Horde", class: "WARLOCK", want: []string{bwxBG}, guide: true, ref: "40 a side (data: none)", src: bwxBGSrc, data: "no battleground team size row in the dataset"},
	{q: "What level bracket is Warsong Gulch for a level 19?", side: "Alliance", class: "DRUID", level: 19, want: []string{bwxBG, bwxNoLv}, guide: true, ref: "bracket 10 to 19 (data: none)", src: bwxBGSrc, data: "no battleground bracket row in the dataset"},
	{q: "Do I need to be level 60 for Alterac Valley?", side: "Alliance", class: "ROGUE", want: []string{bwxBG, bwxNoLv}, guide: true, ref: "no: from level 51 (data: none)", src: bwxBGSrc, data: "no battleground level row in the dataset"},
	{q: "What does the battleground vendor in Orgrimmar sell?", side: "Horde", class: "WARRIOR", want: []string{bwxBG}, guide: true, ref: "the marks and rank vendors; no battleground vendor row (data: none)", src: bwxBGSrc, data: "no battleground vendor row in the dataset"},
	{q: "Where is Tarren Mill?", side: "Horde", class: "MAGE", not: []string{bwxBG, bwxHon, bwxWpvp}, ref: "a town, no battleground, rank or objective question", src: bwxQuietSrc},
}

func TestOfflineBenchmarkBattlegroundUnlockLevelsA(t *testing.T) {
	bwxRun(t, "battleground-unlock-levels-a", "Offline battlegrounds: unlock level, bracket, team size and entrance", bwxUnlockCases[:len(bwxUnlockCases)/2])
}
func TestOfflineBenchmarkBattlegroundUnlockLevelsB(t *testing.T) {
	bwxRun(t, "battleground-unlock-levels-b", "Offline battlegrounds: unlock level, bracket, team size and entrance", bwxUnlockCases[len(bwxUnlockCases)/2:])
}

// ---- PvP rank gear ----

// TestOfflineBenchmarkPvPRankGearLevels: a rank piece named in plain words gets its level, binding and faction as one linked does; a name two rows hold at two levels gives both.
var bwxGearLevelCases = []bwxCase{
	{q: "What level is Legionnaire's Mail Cinch?", side: "Horde", class: "SHAMAN", want: []string{"Legionnaire's Mail Cinch: item level 60; requires level 55", "only shamans can use it", "Bind on Pickup", "Horde-only gear"}, ref: "Legionnaire's Mail Cinch: required level 55, item level 60, Shaman, Bind on Pickup", src: bwxRankSrc, before: true},
	{q: "What is the item level of Legionnaire's Mail Cinch?", side: "Horde", class: "HUNTER", want: []string{"Legionnaire's Mail Cinch: item level 60"}, ref: "item level 60", src: bwxRankSrc, before: true},
	{q: "What level do I need for the Sergeant Major's Plate Wristguards?", side: "Alliance", class: "WARRIOR", want: []string{"requires level 58", "another item row of this name that needs level 45 (item level 50)", "Alliance-only gear"}, ref: "two rows of the name: level 58 (item level 63) and level 45 (item level 50)", src: bwxRankSrc, before: true, data: "the dataset holds two rows of this name at two levels"},
	{q: "What level is First Sergeant's Silk Cuffs?", side: "Alliance", class: "PRIEST", want: []string{"First Sergeant's Silk Cuffs: item level", "another item row of this name that needs level"}, ref: "two rows of the name: level 58 (item level 63) and level 45 (item level 50)", src: bwxRankSrc, before: true, data: "the dataset holds two rows of this name at two levels"},
	{q: "What does the [Knight-Lieutenant's Chain Boots] need?", side: "Alliance", class: "HUNTER", want: []string{"Knight-Lieutenant's Chain Boots: item level 63; requires level 58", "only hunters can use it", "Alliance-only gear"}, not: []string{"another item row of this name"}, ref: "Knight-Lieutenant's Chain Boots: required level 58, item level 63, Hunter", src: bwxRankSrc, before: true},
	{q: "Is [Legionnaire's Mail Cinch] soulbound?", side: "Horde", class: "SHAMAN", want: []string{"Legionnaire's Mail Cinch: item level 60", "Bind on Pickup"}, not: []string{"Mail: the game data holds no mail rules"}, ref: "Bind on Pickup; no post question: Mail is the armor type", src: bwxRankSrc, before: true},
	{q: "Can a mage wear the Knight-Lieutenant's Chain Boots?", side: "Alliance", class: "MAGE", want: []string{"Knight-Lieutenant's Chain Boots: an item whose row limits it to hunters", "Alliance-only gear"}, ref: "Classes: Hunter (mask 4); Alliance rank piece", src: bwxRankSrc, before: true},
	{q: "Which class can use the Blood Guard's Mail Walkers?", side: "Horde", class: "HUNTER", want: []string{"Blood Guard's Mail Walkers: an item whose row limits it to shamans", "Horde-only gear"}, ref: "Classes: Shaman (mask 64); Horde rank piece", src: bwxRankSrc, before: true},
	{q: "Can an Alliance hunter wear Blood Guard's Mail Grips?", side: "Alliance", class: "HUNTER", want: []string{"Blood Guard's Mail Grips: an item whose row limits it to shamans", "Horde-only gear"}, ref: "a Horde rank piece, Shaman only: an Alliance hunter cannot", src: bwxRankSrc, before: true},
	{q: "Can a rogue wear Legionnaire's Mail Cinch?", side: "Horde", class: "ROGUE", want: []string{"Legionnaire's Mail Cinch: an item whose row limits it to shamans"}, ref: "Classes: Shaman (mask 64)", src: bwxRankSrc},
}

func TestOfflineBenchmarkPvPRankGearLevelsA(t *testing.T) {
	bwxRun(t, "pvp-rank-gear-levels-a", "Offline PvP rank gear: the level, binding and faction of a piece", bwxGearLevelCases[:len(bwxGearLevelCases)/2])
}
func TestOfflineBenchmarkPvPRankGearLevelsB(t *testing.T) {
	bwxRun(t, "pvp-rank-gear-levels-b", "Offline PvP rank gear: the level, binding and faction of a piece", bwxGearLevelCases[len(bwxGearLevelCases)/2:])
}

// TestOfflineBenchmarkPvPRankGearSources: which PvP gear a question names without a rank or the word honor, and where a rank piece is bought: the advisor says the data holds no rank or vendor and offers a guide page.
var bwxGearSourceCases = []bwxCase{
	{q: "Which PvP pieces can a priest wear?", side: "Alliance", class: "PRIEST", want: []string{bwxHon}, guide: true, ref: "cloth rank pieces such as First Sergeant's Silk Cuffs (data: no rank row)", src: bwxRankSrc, before: true},
	{q: "Which armor can a level 55 hunter get from PvP?", side: "Horde", class: "HUNTER", level: 55, want: []string{bwxHon}, guide: true, ref: "mail rank pieces from the faction's quartermaster (data: no rank row)", src: bwxRankSrc, before: true},
	{q: "What do I get for killing players in Hillsbrad Foothills?", side: "Alliance", class: "MAGE", want: []string{bwxHon}, guide: true, ref: "honor for an honorable kill (data: none)", src: bwxRankSrc, before: true},
	{q: "Where can I buy the Knight-Captain's Chain Girdle?", side: "Alliance", class: "HUNTER", want: []string{bwxHon, "Knight-Captain's Chain Girdle: item level 60; requires level 55"}, guide: true, ref: "the Alliance quartermaster, for honor (data: no vendor row for the piece)", src: bwxRankSrc, before: true, data: "the dataset lists no vendor or loot row for the rank piece"},
	{q: "Where is the honor quartermaster in Orgrimmar?", side: "Horde", class: "WARRIOR", want: []string{bwxHon}, guide: true, ref: "Horde quartermasters in Orgrimmar's Valley of Honor (data: no vendor row)", src: bwxRankSrc, data: "the dataset lists no honor vendor or its position"},
	{q: "Which PvP gear can I buy at level 40?", side: "Alliance", class: "ROGUE", level: 40, want: []string{bwxHon}, guide: true, ref: "rank 1 and 2 pieces (data: no rank row)", src: bwxRankSrc, data: "the dataset lists no rank requirement for a piece"},
	{q: "Is there any PvP gear below level 45?", side: "Horde", class: "HUNTER", level: 40, want: []string{bwxHon}, guide: true, ref: "the rank pieces start at level 45 in the dataset (rank: none)", src: bwxRankSrc},
	{q: "Do I need a rank to wear a Legionnaire's piece?", side: "Horde", class: "ROGUE", want: []string{bwxHon}, guide: true, ref: "a rank piece is bought at its rank (data: none)", src: bwxRankSrc, data: "the dataset lists no rank requirement for a piece"},
	{q: "How do I earn honor at level 30?", side: "Alliance", class: "ROGUE", level: 30, want: []string{bwxHon}, guide: true, ref: "honorable kills and battleground wins (data: none)", src: bwxRankSrc, data: "the dataset holds no honor row"},
	{q: "Which sergeant quest is in Redridge?", side: "Alliance", class: "ROGUE", not: []string{bwxHon}, ref: "an NPC's name is no rank question", src: bwxQuietSrc},
}

func TestOfflineBenchmarkPvPRankGearSourcesA(t *testing.T) {
	bwxRun(t, "pvp-rank-gear-sources-a", "Offline PvP rank gear: which pieces, which rank and which vendor", bwxGearSourceCases[:len(bwxGearSourceCases)/2])
}
func TestOfflineBenchmarkPvPRankGearSourcesB(t *testing.T) {
	bwxRun(t, "pvp-rank-gear-sources-b", "Offline PvP rank gear: which pieces, which rank and which vendor", bwxGearSourceCases[len(bwxGearSourceCases)/2:])
}

// ---- world PvP ----

// TestOfflineBenchmarkWorldPvPObjectives: a zone's world PvP objective, what holding one gives and where the sides fight in the open world get the line that the data holds none and a guide page.
const bwxWorldData = "no world PvP objective row in the dataset"

var bwxWorldCases = []bwxCase{
	{q: "What does holding Silithus give?", side: "Horde", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "Silithus: the Southwind Village and Silithyst, which pays a buff and reputation (data: none)", src: bwxWorldSrc, before: true, data: bwxWorldData},
	{q: "Where do the Horde and Alliance fight over towers?", side: "Horde", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "the Eastern Plaguelands towers (data: none)", src: bwxWorldSrc, before: true, data: bwxWorldData},
	{q: "Where can I fight the other faction in the open world at level 40?", side: "Horde", class: "MAGE", level: 40, want: []string{bwxWpvp}, guide: true, ref: "Tarren Mill and Southshore, Stranglethorn Vale, the Eastern Plaguelands (data: none)", src: bwxWorldSrc, before: true, data: bwxWorldData},
	{q: "How do I capture the Eastern Plaguelands towers?", side: "Alliance", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "the Plaguewood, Northpass, Eastwall, Crown Guard and Pestilent towers (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "What buff does the Plaguewood tower give?", side: "Horde", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "a faction buff for holding towers (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "What is the Silithyst for?", side: "Horde", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "turned in for the Silithus buff and reputation (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "What is the Southshore versus Tarren Mill battle?", side: "Alliance", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "the open fight between the two towns in Hillsbrad Foothills (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "Which zones have world PvP objectives?", side: "Alliance", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "Eastern Plaguelands, Silithus, Hillsbrad Foothills (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "What are the Hellfire Peninsula objectives?", side: "Alliance", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "the Hellfire Fortifications towers (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "What is Halaa?", side: "Horde", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "the Nagrand town the sides fight for (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "Is Stranglethorn Vale a PvP zone with an objective?", side: "Horde", class: "MAGE", want: []string{bwxWpvp}, guide: true, ref: "open-world fights over the Stranglethorn events (data: none)", src: bwxWorldSrc, data: bwxWorldData},
	{q: "Where do I find Plaguebloom in the Eastern Plaguelands?", side: "Horde", class: "MAGE", not: []string{bwxWpvp}, ref: "an herb's zone is no objective question", src: bwxQuietSrc},
	{q: "What quests are there in Silithus for a level 55?", side: "Alliance", class: "MAGE", level: 55, not: []string{bwxWpvp}, ref: "a quest list is no objective question", src: bwxQuietSrc},
}

func TestOfflineBenchmarkWorldPvPObjectivesA(t *testing.T) {
	bwxRun(t, "world-pvp-objectives-a", "Offline world PvP: objectives by zone, what they give and where to fight", bwxWorldCases[:len(bwxWorldCases)/2])
}
func TestOfflineBenchmarkWorldPvPObjectivesB(t *testing.T) {
	bwxRun(t, "world-pvp-objectives-b", "Offline world PvP: objectives by zone, what they give and where to fight", bwxWorldCases[len(bwxWorldCases)/2:])
}

// ---- class stat priority ----

// TestOfflineBenchmarkClassStatPriorityRecheck: the stats the stat check puts first for a spec and a class with no spec chosen, beside the guides' primary stat of each, for the specs and roles the earlier stat benchmarks leave out.
func TestOfflineBenchmarkClassStatPriorityRecheck(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		class, spec, role string
		order             []string // the stats the guides put first, in order
		not               string   // a stat the class barely uses, kept out of the first three
	}{
		{"MAGE", "Fire", "damage", []string{"intellect", "stamina"}, "strength"},
		{"ROGUE", "Subtlety", "damage", []string{"agility", "strength"}, "spirit"},
		{"HUNTER", "Survival", "damage", []string{"agility", "stamina"}, "spirit"},
		{"WARRIOR", "", "damage", []string{"strength", "agility"}, "spirit"},
		{"WARRIOR", "", "tank", []string{"stamina"}, "spirit"},
		{"PALADIN", "", "damage", []string{"strength"}, "spirit"},
		{"PALADIN", "", "healer", []string{"intellect"}, "strength"},
		{"PALADIN", "", "tank", []string{"stamina"}, "spirit"},
		{"HUNTER", "", "damage", []string{"agility"}, "strength"},
		{"ROGUE", "", "damage", []string{"agility", "strength"}, "spirit"},
		{"PRIEST", "", "healer", []string{"intellect", "spirit"}, "strength"},
		{"PRIEST", "", "damage", []string{"intellect"}, "agility"},
		{"SHAMAN", "", "damage", []string{"strength", "agility"}, "spirit"},
		{"SHAMAN", "", "healer", []string{"intellect"}, "agility"},
		{"MAGE", "", "damage", []string{"intellect"}, "strength"},
		{"WARLOCK", "", "damage", []string{"intellect", "stamina"}, "agility"},
		{"DRUID", "", "healer", []string{"intellect", "spirit"}, "strength"},
		{"DRUID", "", "tank", []string{"stamina", "agility"}, "intellect"},
	} {
		r := stats.Check(rpChar(tc.class, tc.spec, tc.role, 30, nil), nil, "")
		bad := ""
		n := min(len(tc.order), len(r.Priority))
		if len(r.Priority) < len(tc.order) || strings.Join(r.Priority[:n], ",") != strings.Join(tc.order, ",") {
			bad = "another stat order than the guides'"
		}
		for i, s := range r.Priority {
			if bad == "" && s == tc.not && i < 3 {
				bad = tc.not + " is in the first three"
			}
		}
		lead := ""
		if len(r.Insights) > 0 {
			lead = r.Insights[0]
		}
		label := strings.ToLower(tc.class)
		if tc.spec != "" {
			label = strings.ToLower(tc.spec) + " " + label
		} else {
			label = tc.role + " " + label + " with no spec chosen"
		}
		if bad == "" && !strings.Contains(lead, stats.Name(tc.order[0])+" first") {
			bad = "the lead line does not name " + tc.order[0] + " first"
		}
		out = append(out, prRow(fmt.Sprintf("Which stats should a level 30 %s favor on leveling gear?", label), strings.Join(r.Priority, " > ")+" | "+lead, strings.Join(tc.order, " > ")+" first", bwxStatSrc, false, bad))
	}
	// the stat preference moves the other weights and never passes the primary stat
	for _, tc := range []struct{ class, spec, role, pref, lead string }{
		{"WARRIOR", "Fury", "damage", "survival", "strength"}, {"WARRIOR", "Fury", "damage", "damage", "strength"},
		{"MAGE", "Frost", "damage", "survival", "intellect"}, {"PRIEST", "Holy", "healer", "survival", "intellect"},
	} {
		c := rpChar(tc.class, tc.spec, tc.role, 30, nil)
		c.Profile.StatPref = tc.pref
		r := stats.Check(c, nil, "")
		bad := ""
		if len(r.Priority) == 0 || r.Priority[0] != tc.lead {
			bad = "the preference moved the primary stat"
		}
		out = append(out, prRow(fmt.Sprintf("With %q chosen, which stat first for a %s %s?", tc.pref, strings.ToLower(tc.spec), strings.ToLower(tc.class)), strings.Join(r.Priority, " > "), tc.lead+" stays first", bwxStatSrc, false, bad))
	}
	finish(t, "class-stat-priority-recheck", "Offline class stat priority: the specs and roles left out, and the preference", out)
}

// TestOfflineBenchmarkStatQuestionRouting: a question of which item suffix to look for, or which stat to stack, is a stat question: the advisor reads the saved play style and gives the suffixes that carry the build's stats.
func TestOfflineBenchmarkStatQuestionRouting(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q, class, spec, role string
		suffix               string // the suffix the stat check names first
		routed               bool
		ref                  string
		before               bool
	}{
		{"Should a mage pick of the Eagle or of the Owl gear?", "MAGE", "Fire", "damage", "of the Eagle", true, "Eagle (Stamina + Intellect) for the Intellect build", true},
		{"Which suffix should a rogue look for, Tiger or Monkey?", "ROGUE", "Combat", "damage", "of the Tiger", true, "Tiger (Strength + Agility) first for Agility and Strength", true},
		{"What suffixes should a hunter look for?", "HUNTER", "Marksmanship", "damage", "of the Monkey", true, "Monkey (Agility + Stamina) for the Agility build", true},
		{"Which random suffix is best for a holy priest?", "PRIEST", "Holy", "healer", "of the Owl", true, "Owl (Intellect + Spirit) for a healer", true},
		{"What is the stat priority for a retribution paladin?", "PALADIN", "Retribution", "damage", "of the Bear", true, "Strength first; Bear (Strength + Stamina)", false},
		{"Where is the Valley of Strength?", "WARRIOR", "Fury", "damage", "", false, "a place of Orgrimmar, no stat question", true},
		{"Where do I find the spirit healer after I die?", "MAGE", "Fire", "damage", "", false, "an NPC of the graveyard, no stat question", true},
		{"What does the Spirit of Redemption do?", "PRIEST", "Holy", "healer", "", false, "a priest spell, no stat question", true},
	} {
		got := ask.StatQuestion(ask.Question{Text: tc.q})
		r := stats.Check(rpChar(tc.class, tc.spec, tc.role, 30, nil), nil, "")
		first := ""
		if len(r.Suffixes) > 0 {
			first = r.Suffixes[0]
		}
		bad := ""
		switch {
		case got != tc.routed:
			bad = fmt.Sprintf("routed to the stat check: %v", got)
		case tc.routed && first != tc.suffix:
			bad = "the first suffix is " + first
		}
		out = append(out, prRow(tc.q, fmt.Sprintf("stat check %v; suffixes %s", got, strings.Join(r.Suffixes, ", ")), tc.ref, bwxSuffixSrc, tc.before, bad))
	}
	finish(t, "stat-question-routing", "Offline class stat priority: suffix questions go to the stat check", out)
}
