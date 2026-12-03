package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline city service, innkeeper, group quest, escort quest, starting zone and faction leader recheck: what the advisor puts in front of the model to questions about where a
// capital's auction house, bank, mailbox, stable master and inn are, who trains a class or a profession in a city, whether a quest needs a group and how many players, where an escort
// quest starts and ends, where each race starts and what its first quest hub is, and who leads a faction, in wordings the earlier benchmarks did not use, beside the dataset's rows
// (trainers, quests_observed, npcs, ui_maps) and the Forever guides and Warcraft Wiki pages the facts send the model to. The dataset holds no banker, auctioneer, innkeeper, stable
// master or position, no escort flag, no group size (suggested_group is null on every row), no race table or start link and no faction leader, so a question about one must carry the
// line that says so and name none, and let the model read a guide page, which holds them. A row marked "before" gave the model the wrong line, none, or no guide to read, before the fix.
// A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ncSrcCity    = "dataset: no bank, auction house, mailbox, innkeeper, stable master or position row (ui_maps names the capital's map only); Warcraft Wiki, Capital cities and Forever city guides"
	ncSrcTrainer = "advisor's class trainer city lists (Warcraft Wiki, Class trainers); dataset trainers (profession, zone_name) for profession trainers; no class trainer NPC row"
	ncSrcGroup   = "dataset quests_observed (tag group or dungeon on some quests; suggested_group null on every row); Warcraft Wiki quest pages"
	ncSrcEscort  = "dataset quests has no escort flag, NPC or route; Warcraft Wiki, Escort quests and Forever quest guides"
	ncSrcStart   = "dataset has no race table and no race to start-zone link; Warcraft Wiki, Starting zones (Classic races) and Forever leveling guides"
	ncSrcLeader  = "dataset npcs has no title, leader or ruler column; Warcraft Wiki, Faction leaders"
	ncSrcNoMix   = "no such question: the other topic's line must not be added"
)

// ncCase is one question: the facts lines it must carry (want), those it must not (not), and whether a guide page may be read (guide 1: must; -1: must not). dataNote marks a difference
// the dataset's own rows cause.
type ncCase struct {
	q, ref, src string
	want, not   []string
	guide       int
	before      bool
	dataNote    string
}

// ncFacts is every facts line the advisor adds for these kinds of question, in the order the ask path adds them.
func ncFacts(q string) string {
	c := tsChar("Horde", 40)
	c.Class = "MAGE"
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.TrainerWhereFacts(c, q), ask.ProfessionTrainerFacts(c, tsStore(), q), ask.NamedQuestFacts(qbStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func ncRun(t *testing.T, area, title string, cases []ncCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := ncFacts(c.q)
		bad := ""
		if facts == "" && len(c.want) > 0 {
			bad = "no facts for the question"
		}
		for _, w := range c.want {
			if bad == "" && !strings.Contains(facts, w) {
				bad = "no " + w
			}
		}
		for _, n := range c.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
			}
		}
		if g := ask.GuideLookup(c.q); bad == "" && (c.guide == 1 && !g || c.guide == -1 && g) {
			bad = map[bool]string{true: "a guide page may not be read", false: "a guide page may be read"}[c.guide == 1]
		}
		row := prRow(c.q, ckGot(facts, c.want), c.ref, c.src, c.before, bad)
		if bad == "" && c.dataNote != "" {
			row.result = "differ (data): " + c.dataNote
		}
		out = append(out, row)
	}
	finish(t, area, title, out)
}

const (
	ncCityLine   = "Capital city services:"
	ncLeaderLine = "Faction leaders:"
	ncEscortLine = "Escort quests:"
	ncStartLine  = "Starting areas:"
	ncGroupLine  = "Elite and group quests:"
	ncTrainWhere = "Class trainer location:"
)

// ---- city services and the innkeeper ----

// TestOfflineBenchmarkCityInnServices: where a capital's bank, auction house, mailbox, stable master or inn is, and where the nearest inn is, asked in more wordings, gets the line that
// the data holds none of them and names no position, and lets the model read a guide page.
func TestOfflineBenchmarkCityInnServices(t *testing.T) {
	const note = "the dataset has no row for the service or its position; the game and the guides place it in the capital"
	city := func(q, ref string, before bool) ncCase {
		return ncCase{q: q, ref: ref, src: ncSrcCity, want: []string{ncCityLine, "Say so"}, guide: 1, before: before, dataNote: note}
	}
	ncRun(t, "advice-city-inn-services", "Offline city services and innkeepers: more ways to ask", []ncCase{
		city("Where is the auction house in Orgrimmar?", "Orgrimmar has an auction house; the dataset holds no auctioneer row", true),
		city("Is there an auction house in Thunder Bluff?", "Thunder Bluff has an auction house; the dataset holds no auctioneer row", true),
		city("Where do I find the bank in Ironforge?", "Ironforge has a bank; the dataset holds no banker row", true),
		city("Where is the stable master in Thunder Bluff?", "a capital has a stable master; the dataset holds no stable master row", true),
		city("Where's the mailbox in Ironforge?", "a capital has mailboxes; the dataset holds no mailbox row", true),
		city("Where can I find a battlemaster in Stormwind?", "Stormwind has battlemasters; the dataset holds no battlemaster row", true),
		city("Is there an inn in Southshore?", "Southshore has an inn; the dataset holds no innkeeper row", true),
		city("What inn is closest to the Crossroads?", "the Crossroads has an inn; the dataset holds no innkeeper row", true),
		city("Is there an innkeeper in Brill?", "Brill has an innkeeper; the dataset holds no innkeeper row", true),
		city("Which town has the nearest innkeeper to Stonetalon Peak?", "an inn in most towns; the dataset holds no innkeeper row", true),
		{q: "Where should I set my hearthstone in the Barrens?", ref: "the Barrens' inn is the Crossroads; the dataset holds no inn or bind rule, say so", src: ncSrcCity, want: []string{"Hearthstone:", "Say so"}, guide: 1,
			dataNote: "the dataset holds no inn row and no bind rule; the guides name the inn"},
		{q: "Do I need to talk to the innkeeper to set my hearth?", ref: "the dataset holds no bind rule or innkeeper row: say so", src: ncSrcCity, want: []string{"Hearthstone:", "Say so"}, guide: 1,
			dataNote: "the dataset holds no bind rule; the guides hold it"},
	})
}

// ---- class and profession trainers in a city ----

// TestOfflineBenchmarkCityTrainers: who trains a class in a city is the advisor's capital list for that class, for both sides, and names no trainer or position; who trains a profession
// in a city is the dataset's trainers rows.
func TestOfflineBenchmarkCityTrainers(t *testing.T) {
	cls := func(q, class, lists, ref string, before bool) ncCase {
		return ncCase{q: q, ref: ref, src: ncSrcTrainer, want: []string{ncTrainWhere, fmt.Sprintf("a %s trainer stands in (%s).", class, lists)}, before: before}
	}
	ncRun(t, "advice-city-class-trainers", "Offline class and profession trainers in a city: more ways to ask", []ncCase{
		cls("Where do warlocks train in Stormwind?", "warlock", "Horde: Undercity, Orgrimmar; Alliance: Stormwind City, Ironforge", "warlock trainers: Undercity, Orgrimmar; Stormwind City, Ironforge", true),
		cls("Can I train my mage spells in Darnassus?", "mage", "Horde: Undercity, Orgrimmar; Alliance: Stormwind City, Ironforge", "mage trainers: none in Darnassus", true),
		cls("Is there a paladin trainer in Darnassus?", "paladin", "Horde: Silvermoon City; Alliance: Stormwind City, Ironforge", "paladin trainers: Stormwind City, Ironforge; none in Darnassus", true),
		cls("Where can a druid train in Stormwind?", "druid", "Horde: Thunder Bluff; Alliance: Darnassus", "druid trainers: Darnassus, Thunder Bluff; none in Stormwind", true),
		cls("Does Ironforge have a hunter trainer?", "hunter", "Horde: Orgrimmar, Thunder Bluff; Alliance: Ironforge, Darnassus", "hunter trainers: Ironforge, Darnassus; Orgrimmar, Thunder Bluff", true),
		cls("Where is the mage trainer in Undercity?", "mage", "Horde: Undercity, Orgrimmar; Alliance: Stormwind City, Ironforge", "mage trainers: Undercity, Orgrimmar; Stormwind City, Ironforge", false),
		cls("Which city has a paladin trainer for Alliance?", "paladin", "Horde: Silvermoon City; Alliance: Stormwind City, Ironforge", "paladin trainers: Stormwind City, Ironforge", false),
		{q: "Where is the alchemy trainer in Orgrimmar?", ref: "dataset trainers rows for Alchemy", src: ncSrcTrainer, want: []string{"Alchemy trainers (from the game data"}},
		{q: "Which city has an engineering trainer for Horde?", ref: "dataset trainers rows for Engineering", src: ncSrcTrainer, want: []string{"Engineering trainers (from the game data"}},
		{q: "How much does the mage trainer charge?", ref: "a price question is no city question: no class trainer location line", src: ncSrcNoMix, not: []string{ncTrainWhere}},
	})
}

// ---- group quests ----

// TestOfflineBenchmarkGroupQuestAsks: whether a quest needs a group or a party, and how many players, asked with or without the word "quest", gets the line that the data holds no group
// size and no elite flag, only a player's tag on some quests.
func TestOfflineBenchmarkGroupQuestAsks(t *testing.T) {
	group := func(q, ref string, before bool) ncCase {
		return ncCase{q: q, ref: ref, src: ncSrcGroup, want: []string{ncGroupLine, "Say so"}, guide: 1, before: before,
			dataNote: "the dataset holds a player's tag on some quests and no suggested group size (suggested_group is null on every row); the guides hold the size"}
	}
	// a quest named by its title carries the line from the named quest facts; the guide lookup does not see the title, as for the other named quest lines
	named := func(q, ref string) ncCase {
		c := group(q, ref, true)
		c.guide = 0
		return c
	}
	ncRun(t, "advice-group-quest-asks", "Offline group quests: party, players and group size in more wordings", []ncCase{
		group("Do I need a party for the Cleansing of the Orb of Orahil quest?", "a quest asked by name: no group size row, say so", true),
		group("How many party members for the Wailing Caverns quest?", "a dungeon quest: no group size row, say so", true),
		group("Do dungeon quests need a full party of 5?", "no group size row for any quest, say so", true),
		named("How many players does Humbert's Sword need?", "quests_observed tag group, suggested_group null: say so"),
		named("Do I need a group for Breaking the Keystone?", "quests_observed tag group, suggested_group null: say so"),
		group("Is Deviate Hides a solo quest?", "quests_observed tag dungeon, suggested_group null: say so", false),
		group("Which quests in Thousand Needles need a group?", "no group list in the data: say so", false),
		group("Can I do the group quest in Arathi alone?", "no group size row: say so", false),
		{q: "Where does the quest Rude Awakening start?", ref: "a quest giver question, not a group one: no group line", src: ncSrcNoMix, not: []string{ncGroupLine}, guide: 0},
	})
}

// ---- escort quests ----

// TestOfflineBenchmarkEscortAsks: where an escort quest starts or ends, who is escorted and what happens on a failed escort get the line that the data marks no escort quest, and a guide page
// may be read; a quest that is no escort gets no such line.
func TestOfflineBenchmarkEscortAsks(t *testing.T) {
	esc := func(q, ref string) ncCase {
		return ncCase{q: q, ref: ref, src: ncSrcEscort, want: []string{ncEscortLine, "Say so"}, guide: 1, before: true,
			dataNote: "the dataset marks no quest as an escort and holds no escort NPC or route; the guides hold them"}
	}
	ncRun(t, "advice-escort-asks", "Offline escort quests: where they start and end, more wordings", []ncCase{
		esc("Where does the Kinelory escort quest start?", "no escort flag or giver position in the data: say so"),
		esc("Who starts the escort quest in Stonetalon?", "no escort flag or giver position in the data: say so"),
		esc("What are the escort quests for Horde in the Barrens?", "no escort flag in the data: say so, list none"),
		esc("Do I have to escort the NPC all the way?", "no escort route in the data: say so"),
		esc("Where does the escort end for the Lakeshire quest?", "no escort end point in the data: say so"),
		esc("Can I fail an escort quest and retry?", "no escort restart rule in the data: say so"),
		{q: "Where does the quest Rude Awakening start?", ref: "a quest that is no escort: no escort line", src: ncSrcNoMix, not: []string{ncEscortLine}, guide: 0},
	})
}

// ---- starting zones ----

// TestOfflineBenchmarkStartZoneAsks: where a race starts, what its first quest hub is and where a new character of a class begins get the starting area line and a guide page, in wordings
// that name a quest hub, a first quest or a class; a question that only uses the word start gets none.
func TestOfflineBenchmarkStartZoneAsks(t *testing.T) {
	start := func(q, ref string, before bool) ncCase {
		return ncCase{q: q, ref: ref, src: ncSrcStart, want: []string{ncStartLine, "Say so"}, guide: 1, before: before,
			dataNote: "the dataset holds no race table and no start link; the game and the guides place the start"}
	}
	ncRun(t, "advice-start-zone-asks", "Offline starting zones and first quest hubs: more wordings", []ncCase{
		start("What is the first quest hub for dwarves?", "Dwarf: Coldridge Valley, Dun Morogh", true),
		start("What is the first quest I should do as a troll?", "Troll: Echo Isles, Durotar", true),
		start("What is the beginner area for Alliance?", "Alliance: Northshire Valley, Coldridge Valley, Shadowglen", true),
		start("Where do I start as a night elf priest?", "Night Elf: Shadowglen, Teldrassil", true),
		start("What is the first quest in Deathknell?", "Undead: Deathknell, Tirisfal Glades", true),
		start("Where do Tauren start the game?", "Tauren: Camp Narache, Mulgore", true),
		start("What is the starting zone for Undead?", "Undead: Deathknell, Tirisfal Glades", true),
		start("Where does a new orc warrior start?", "Orc: Valley of Trials, Durotar", true),
		{q: "Where do I start the Onyxia attunement?", ref: "a quest chain's first step, not a race's start: no starting area line", src: ncSrcNoMix, not: []string{ncStartLine}, guide: 0},
		{q: "Where does the quest Rude Awakening start?", ref: "a quest giver question, not a race's start", src: ncSrcNoMix, not: []string{ncStartLine}, guide: 0},
	})
}

// ---- faction leaders ----

// TestOfflineBenchmarkLeaderAsks: who leads a faction or a capital, by title or by name, and where the leader stands, gets the line that the data marks no leader and names none, and a guide
// page may be read.
func TestOfflineBenchmarkLeaderAsks(t *testing.T) {
	lead := func(q, ref string, before bool) ncCase {
		return ncCase{q: q, ref: ref, src: ncSrcLeader, want: []string{ncLeaderLine, "Say so"}, guide: 1, before: before,
			dataNote: "the dataset marks no NPC as a leader and holds no position; the game and the guides name each capital's leader"}
	}
	ncRun(t, "advice-leader-asks", "Offline faction leaders: title and name wordings", []ncCase{
		lead("Which leader is in Orgrimmar?", "the Warchief rules from Orgrimmar", true),
		lead("Who is the head of the Alliance?", "the Alliance's leader sits in Stormwind or Ironforge", true),
		lead("Who is the King of Stormwind?", "Stormwind's ruler", true),
		lead("Who runs the Horde?", "the Warchief", true),
		lead("Who is the leader of the Night Elves in Darnassus?", "Darnassus's leader", true),
		lead("Who is the Tauren chieftain?", "Thunder Bluff's chieftain", true),
		lead("Where does the Dark Lady stay?", "the Dark Lady rules the Undercity", true),
		lead("Where is the high priestess of the night elves?", "Darnassus's leader", true),
		lead("Who is the Queen of Undercity?", "Undercity's ruler", true),
		lead("Where is Thrall's location in Orgrimmar?", "Thrall leads the Horde from Orgrimmar", true),
		{q: "Who is the leader of my guild?", ref: "no faction leader question: no leader line", src: ncSrcNoMix, not: []string{ncLeaderLine}, guide: 0},
	})
}
