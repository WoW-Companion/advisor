package paths_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline instance entrance, entry requirement, battleground bracket and honor rank benchmark: what the advisor puts before the model when a player asks where a dungeon or raid is entered, what it
// takes to get in (an attunement, a key, a quest, the door a key opens), at what level a battleground opens and which bracket a level is in, and what a PvP rank is, needs or gives, beside the dataset's
// rows and the game, with no network. It adds to the instance entry, PvP and chain-attunement benchmarks: the questions asked as "how do I get to", "what opens the door", "what are the entry requirements",
// "what do I need to do before I can raid", a name with a possessive ("Gnomeregan's entrance"), a battleground by its short name (AV, AB), a bracket by its levels, and a PvP rank by its number or its
// faction's title with no word "honor" or "PvP" in it. The entrance zone is read from testdata/places_snapshot (instances: entrance_zone_name). The dataset holds no attunement, key-to-door, battleground,
// bracket, honor, rank or title row, so a case on those checks that the advisor says so and names none from memory; a difference the dataset's gap causes is marked "(data)". A row marked "before" gave the
// model no instance facts or no line saying the data holds nothing before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ekEntranceSrc = "dataset instances (name, entrance_zone_name); game: Warcraft Wiki, Classic dungeon and raid pages (the zone of each entrance; Molten Core, Blackwing Lair and Blackrock Depths are reached through Blackrock Mountain, on the edge of Searing Gorge and Burning Steppes)"
	ekKeySrc      = "dataset items (class_id 13 keys; no row links a key to a door), instances (no key or attunement column), instance_quests; game: Warcraft Wiki, Classic key items and raid attunements"
	ekBGSrc       = "dataset instances (types dungeon and raid only: no battleground row); game: Warcraft Wiki, Classic battlegrounds (Warsong Gulch from level 10, Arathi Basin from level 20, Alterac Valley from level 51; brackets of ten levels, 10-19 up to 50-59, then 60)"
	ekRankSrc     = "dataset has no honor, rank or title row; game: Warcraft Wiki, PvP ranks (Alliance Private to Grand Marshal, Horde Scout to High Warlord: fourteen ranks each)"
)

// ekEntrance are the dungeons and raids of Classic and the zones the game enters each from (the Blackrock Mountain instances are reached from either of its two zones).
var ekEntrance = map[string][]string{
	"Wailing Caverns": {"The Barrens"}, "Blackfathom Deeps": {"Ashenvale"}, "Razorfen Kraul": {"The Barrens"}, "Razorfen Downs": {"The Barrens"}, "Deadmines": {"Westfall"},
	"Shadowfang Keep": {"Silverpine Forest"}, "Gnomeregan": {"Dun Morogh"}, "Uldaman": {"Badlands"}, "Zul'Farrak": {"Tanaris"}, "Maraudon": {"Desolace"}, "Sunken Temple": {"Swamp of Sorrows"},
	"Scarlet Monastery": {"Tirisfal Glades"}, "Scholomance": {"Western Plaguelands"}, "Stratholme": {"Eastern Plaguelands"}, "Dire Maul": {"Feralas"}, "Ragefire Chasm": {"Orgrimmar"},
	"Stormwind Stockade": {"Stormwind City"}, "Blackrock Depths": {"Searing Gorge", "Burning Steppes"}, "Blackrock Spire": {"Burning Steppes", "Searing Gorge"},
	"Molten Core": {"Searing Gorge", "Burning Steppes"}, "Blackwing Lair": {"Burning Steppes", "Searing Gorge"}, "Onyxia's Lair": {"Dustwallow Marsh"}, "Zul'Gurub": {"Stranglethorn Vale"},
	"Ruins of Ahn'Qiraj": {"Silithus"}, "Ahn'Qiraj Temple": {"Silithus"}, "Naxxramas": {"Eastern Plaguelands"},
}

type ekCase struct {
	q, subject string
	before     bool // the question got no instance facts or no limit line before the fix
}

var entranceRe = regexp.MustCompile(`entrance in ([^;)]+)`)

// badIf is the reason a row differs, or empty when it matches.
func badIf(ok bool, bad string) string {
	if ok {
		return ""
	}
	return bad
}

// ekEntranceRows is the table of the questions that ask where an instance is entered: the advisor must reach the instance and word the zone the dataset holds, which the game's zone must agree with.
func ekEntranceRows(t *testing.T, cases []ekCase) []benchRow {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		cl, txt, p := ieGround(t, ieChar(60), tc.q)
		zone := ""
		if m := entranceRe.FindStringSubmatch(txt); m != nil {
			zone = m[1]
		}
		game := ekEntrance[tc.subject]
		bad := "no instance facts, or no entrance zone in them"
		if ieShape(cl, tc.subject) && p != nil && zone != "" {
			bad = fmt.Sprintf("the zone %q is not the game's %v (data)", zone, game)
			for _, g := range game {
				if g == zone {
					bad = ""
				}
			}
		}
		out = append(out, prRow(tc.q, ieDesc(cl)+"; entrance in "+zone, "game: entered from "+strings.Join(game, " or "), ekEntranceSrc, tc.before, bad))
	}
	return out
}

// TestOfflineBenchmarkInstanceEntranceZone: where a dungeon or raid is entered, asked in the words a player uses (where is, which zone, how do I get to, the entrance, the door, a possessive name).
func TestOfflineBenchmarkInstanceEntranceZone(t *testing.T) {
	out := ekEntranceRows(t, []ekCase{
		{"where is the entrance to Wailing Caverns?", "Wailing Caverns", false},
		{"which zone is Blackfathom Deeps in?", "Blackfathom Deeps", false},
		{"where do I go to enter Razorfen Kraul?", "Razorfen Kraul", false},
		{"how do I find the Deadmines entrance?", "Deadmines", false},
		{"where is the Scarlet Monastery entrance?", "Scarlet Monastery", false},
		{"where's the Uldaman entrance?", "Uldaman", false},
		{"where is the Zul'Farrak entrance?", "Zul'Farrak", false},
		{"where is Gnomeregan's entrance?", "Gnomeregan", true},
		{"where is Shadowfang Keep?", "Shadowfang Keep", false},
		{"where is Ragefire Chasm?", "Ragefire Chasm", false},
		{"how do I get to Wailing Caverns?", "Wailing Caverns", true},
		{"how do I get to Blackrock Depths?", "Blackrock Depths", true},
		{"how do I get to Zul'Gurub?", "Zul'Gurub", true},
		{"how do I get to Onyxia's Lair?", "Onyxia's Lair", true},
		{"where do I enter the Temple of Ahn'Qiraj?", "Ahn'Qiraj Temple", false},
		{"where is the Ruins of Ahn'Qiraj?", "Ruins of Ahn'Qiraj", false},
		{"where's the door to Molten Core?", "Molten Core", false},
		{"where is the entrance to Naxxramas?", "Naxxramas", false},
	})
	// getting to a level or a city is no dungeon entrance
	c := ieChar(30)
	for _, q := range []string{"how do I get to level 40 in Scarlet Monastery?", "how do I get to Ironforge?"} {
		cl := ask.Classify(q, gateStore(), &c)
		_, txt, _ := ieGround(t, c, q)
		out = append(out, prRow(q, ieDesc(cl)+"; instance entrance facts: "+fmt.Sprint(txt != ""), "a level or a city is no dungeon entrance: no instance entrance line", ekEntranceSrc, false, badIf(txt == "", "an entrance line was given")))
	}
	finish(t, "advice-instance-entrance-zone", "Offline instance entrance: the zone a dungeon or raid is entered from", out)
}

var ekKeyCases = []struct {
	q, game string
	before  bool
}{
	{"what opens the Scholomance door?", "the Skeleton Key, or a rogue's lockpicking", true},
	{"what opens the door to Dire Maul?", "the Crescent Key opens a gate; each wing's door asks its own key", true},
	{"how do I open the gates of Ahn'Qiraj?", "a server-wide event opens the gates (the Scepter of the Shifting Sands quest chain)", true},
	{"which key opens the Scarlet Monastery?", "no key to enter; the Scarlet Key opens an inner door", false},
	{"what do I need to enter Molten Core?", "the Molten Core attunement (Attunement to the Core)", false},
	{"what are the entry requirements for Blackwing Lair?", "the Blackhand's Command attunement chain", true},
	{"what is needed to enter Zul'Gurub?", "no attunement: only the level", true},
	{"requirements for Blackrock Depths?", "no key to enter; the Shadowforge Key opens an inner door", true},
	{"what is the entry requirement for Naxxramas?", "Argent Dawn reputation and the level", true},
	{"what are the requirements for Zul'Gurub?", "no attunement", true},
	{"what do I need to do before I can raid Naxxramas?", "Argent Dawn reputation", true},
	{"do I need a quest to enter the Temple of Ahn'Qiraj?", "the gates open by a server-wide event", true},
	{"what do I need to get into Onyxia's Lair?", "the Drakefire Amulet attunement", false},
	{"how do I get attuned for Molten Core?", "the Molten Core attunement", false},
	{"how long does the Onyxia attunement take?", "the Drakefire Amulet quest chain", false},
	{"how to get into Scholomance as a rogue?", "the Skeleton Key, or 150 lockpicking", false},
}

// TestOfflineBenchmarkInstanceEntryRequirement: a question about the key, door, attunement or entry requirement of a dungeon or raid, in the player's words, gets the limit line that the data holds none
// (and, with the instance named, the instance's own "not known yet" line), and no chain, key or reputation is named from memory.
func TestOfflineBenchmarkInstanceEntryRequirement(t *testing.T) {
	var out []benchRow
	for _, tc := range ekKeyCases {
		cl, txt, _ := ieGround(t, ieChar(60), tc.q)
		f := ask.LimitFacts(tc.q)
		ok := strings.Contains(f, "Dungeon keys and attunements:") && strings.Contains(f, "Say so") && ieNamed.FindString(stated(txt)) == ""
		if cl.Subject != "" {
			ok = ok && (strings.Contains(txt, "Key or entry requirement: not known yet") || strings.Contains(txt, "Lockout and attunement: not known yet"))
		}
		out = append(out, prRow(tc.q, ieDesc(cl)+"; "+firstLine(f), "game: "+tc.game+"; dataset: no key, door or attunement row", ekKeySrc, tc.before,
			badIf(ok, "no limit line that the data holds no key or attunement, or no 'not known yet' line, or a chain was named")))
	}
	for _, g := range []struct{ what, game string }{
		{"the door a key opens", "the Skeleton Key opens the Scholomance door, the Crescent Key a Dire Maul gate, the Shadowforge Key a Blackrock Depths vault door"},
		{"the attunement chain of a raid", "Molten Core, Onyxia's Lair, Blackwing Lair and Naxxramas each have a quest chain or reputation gate"},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, ekKeySrc, "differ (data): the dataset holds no row linking a key to a door or an instance to an attunement"})
	}
	finish(t, "advice-instance-entry-requirement", "Offline instance entry: key, door, attunement and entry requirement", out)
}

var ekBGCases = []struct {
	q, game string
	before  bool
}{
	{"what level does Warsong Gulch start at?", "level 10", false},
	{"what is the level bracket for Arathi Basin?", "brackets of ten levels from 20-29", false},
	{"what are the Warsong Gulch brackets?", "10-19, 20-29, 30-39, 40-49, 50-59 and 60", false},
	{"when do I unlock Alterac Valley?", "level 51", false},
	{"what level can I join the battlegrounds?", "level 10 for Warsong Gulch, 20 for Arathi Basin, 51 for Alterac Valley", false},
	{"what is the lowest level for Arathi Basin?", "level 20", false},
	{"what bracket is a level 19 in for Warsong Gulch?", "the 10-19 bracket", false},
	{"which bracket is a level 58 in for Alterac Valley?", "the 51-59 bracket", false},
	{"what level do I need for AV?", "level 51", true},
	{"what level can I join AB?", "level 20", true},
	{"what level range does the 50-59 bracket cover?", "levels 50 to 59", true},
	{"what level range is the 40-49 Arathi Basin bracket?", "levels 40 to 49", false},
	{"how do the battleground brackets work?", "a player queues in the bracket of ten levels the level falls in", false},
	{"how do I queue for a battleground?", "talk to the battlemaster in a capital city", false},
	{"who do I talk to to join Warsong Gulch?", "the Warsong Gulch battlemaster in a capital", false},
	{"how many players are on an Arathi Basin team?", "15 players a side", false},
	{"how many players per side in Alterac Valley?", "40 players a side", false},
	{"where is the Warsong Gulch entrance?", "an instance portal in the Barrens (Horde) or Ashenvale (Alliance)", false},
}

// TestOfflineBenchmarkBattlegroundBracket: a question about the level a battleground opens at, a bracket or the way in gets the line that the data holds no battleground row, with no level, bracket or team size
// in it; the game's levels are listed as data findings.
func TestOfflineBenchmarkBattlegroundBracket(t *testing.T) {
	var out []benchRow
	for _, tc := range ekBGCases {
		f := ask.LimitFacts(tc.q)
		cl := ask.Classify(tc.q, gateStore(), nil)
		ok := strings.Contains(f, "Battlegrounds: the game data holds no battleground row") && strings.Contains(f, "Say so") && !pvDigit.MatchString(firstLine(f)) && cl.Topic != ask.TopicDungeon
		out = append(out, prRow(tc.q, firstLine(f), "game: "+tc.game+"; dataset: no battleground row", ekBGSrc, tc.before, badIf(ok, "no statement that the data holds no battleground row, a figure in it, or a dungeon plan for a battleground")))
	}
	for _, g := range []struct{ bg, level string }{{"Warsong Gulch", "10"}, {"Arathi Basin", "20"}, {"Alterac Valley", "51"}} {
		rows, _ := gateStore().Filter("instances", rangeName(g.bg))
		out = append(out, benchRow{g.bg + ": the level it opens at and its brackets", fmt.Sprintf("none named (%d instances rows)", len(rows)), "game: from level " + g.level, ekBGSrc, "differ (data): the dataset has no battleground row, so the advisor names no level"})
	}
	// a zone that shares a battleground's name is no battleground
	for _, q := range []string{"where is the Arathi Highlands flight path?", "what level is the Alterac Mountains?"} {
		none := !strings.Contains(ask.LimitFacts(q), "Battlegrounds:")
		out = append(out, prRow(q, "no battleground line: "+fmt.Sprint(none), "a zone is no battleground", ekBGSrc, false, badIf(none, "a battleground line was given for a zone")))
	}
	finish(t, "advice-battleground-bracket", "Offline battleground level and bracket: short names, bracket levels and the queue", out)
}

var ekRankCases = []struct {
	q, game string
	before  bool
}{
	{"what is the honor rank for Knight?", "Alliance rank 6", false},
	{"what do I get at rank 14?", "the Grand Marshal or High Warlord title and its weapons", true},
	{"how long to reach rank 10?", "rank 10 is Lieutenant Commander (Alliance) or Champion (Horde)", true},
	{"what does the rank 3 give?", "the Sergeant title", true},
	{"what is the Horde rank 5 title?", "First Sergeant", true},
	{"what is the Alliance rank 7 title?", "Knight-Lieutenant", true},
	{"what gear does rank 8 unlock?", "the Knight-Captain's or Legionnaire's pieces", true},
	{"what is the first rank in the Alliance?", "Private", true},
	{"what is a Scout in the Horde?", "Horde rank 1", true},
	{"what do I need to reach rank 14?", "rank points earned through weeks of honor, kept up each week", true},
	{"what is rank 1 in the Horde?", "Scout", true},
	{"what is rank 13 in the Alliance?", "Field Marshal", true},
	{"how many rank points do I need?", "rank points come from a week's honor", true},
	{"which rank gives a title?", "every rank from rank 1 has a title", true},
	{"what is the Alliance rank 4 title?", "Master Sergeant", true},
	{"what does honor buy?", "rank gear, trinkets and battleground consumables from the faction's quartermasters", true},
	{"how do I become a Sergeant?", "rank 3 in either faction", true},
	{"what rewards does rank 12 give?", "the Marshal or General title and gear", true},
	{"what titles does honor give?", "the fourteen rank titles of each faction", true},
	{"what honor rank is a Sergeant?", "rank 3", false},
	{"what honor rank do I need for the Warlord's gear?", "Horde rank 13", false},
	{"how long does it take to reach Grand Marshal?", "rank 14, weeks of play", false},
	{"what rank is Field Marshal?", "Alliance rank 13", false},
	{"how do I rank up in PvP?", "honorable kills and battleground wins each week", false},
	{"what does Knight-Lieutenant give?", "the rank 7 title and gear", false},
	{"what are the honor ranks?", "fourteen ranks for each faction", false},
	{"how much honor is needed for rank 6?", "the honor of a week", false},
	{"what rank do I need to buy the Lieutenant Commander gear?", "Alliance rank 10", false},
}

// TestOfflineBenchmarkHonorRank: a question about a PvP rank, its title, its reward or what honor buys, by its number or its faction's title with no word "honor" or "PvP" in it, gets the line that the data holds
// no honor, rank or title and names no title or figure; the game's ranks are listed as data findings.
func TestOfflineBenchmarkHonorRank(t *testing.T) {
	var out []benchRow
	for _, tc := range ekRankCases {
		f := ask.LimitFacts(tc.q)
		ok := strings.Contains(f, "Honor and PvP ranks: the game data holds no honor points") && strings.Contains(f, "Say so") && !pvDigit.MatchString(firstLine(f))
		out = append(out, prRow(tc.q, firstLine(f), "game: "+tc.game+"; dataset: no honor, rank or title row", ekRankSrc, tc.before, badIf(ok, "no statement that the data holds no honor, rank or title, or a figure in it")))
	}
	for _, g := range []struct{ what, game string }{
		{"the fourteen ranks and titles of each faction", "Alliance Private to Grand Marshal, Horde Scout to High Warlord"},
		{"what a rank needs and gives", "rank points from a week's honor; a title and gear sold for honor by rank"},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, ekRankSrc, "differ (data): the dataset has no honor, rank or title row, so the advisor names none"})
	}
	// a spell's rank and a profession's rank are no PvP rank
	for _, q := range []string{"what does rank 3 of Frostbolt give?", "what do I get at rank 2 Heal?", "what rank is my herbalism?"} {
		none := !strings.Contains(ask.LimitFacts(q), "Honor and PvP ranks:")
		out = append(out, prRow(q, "no honor line: "+fmt.Sprint(none), "a spell's or a profession's rank is no PvP rank", ekRankSrc, false, badIf(none, "an honor line was given for a spell or profession rank")))
	}
	finish(t, "advice-honor-rank", "Offline honor rank: the rank by number or faction title, its reward and what honor buys", out)
}
