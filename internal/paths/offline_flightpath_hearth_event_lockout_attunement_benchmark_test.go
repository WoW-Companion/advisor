package paths_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline flight path, hearthstone, holiday event, instance lockout and attunement benchmark: what the advisor puts in front of the model when a player asks how a flight path is discovered
// or paid for, where a flight master stands, where to bind the hearthstone and how it works, which holiday event runs and what it gives, when a raid resets and how many instances can be entered,
// and what a dungeon or raid needs before the group may go in, beside the dataset's rows and the game's own rules (the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite), with
// no network. The dataset holds no flight path, flight master, fare, hearthstone, bind, event, lockout, reset or attunement row: a case it cannot answer checks that the advisor says so, names
// nothing from memory and lets the model read a guide page (ask.GuideLookup). A row marked "before" gave the model nothing, or no guide to read, before the fix. A difference the dataset's own
// gap causes is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	fhFlightSrc = "dataset: no flight path, flight master, node link or fare table (docs/schema.md lists none; ui_maps names zones only); game: a flight path is learned by speaking to its flight master, a flight costs gold by distance, only a flight master of the player's side or a neutral one can be used (Forever guides' flight path pages)"
	fhHearthSrc = "the capture's hearth bind (GetBindLocation); dataset: no hearthstone item, bind or cooldown row; game: an innkeeper binds the hearthstone, a stone takes 10 seconds to cast and has a 1 hour cooldown, not usable in combat (Forever guides)"
	fhEventSrc  = "dataset: no event table, date, vendor or reward link (an event item's row names no event); game: the holiday calendar, event quests and rewards (Forever guides' holiday pages, Blizzard calendar)"
	fhLockSrc   = "dataset instances (group size, level, entrance; no lockout, reset or saved-instance column); game: raids reset on a fixed period by raid (1 to 7 days), dungeons have no lockout but five entries an hour (Forever guides)"
	fhAttuneSrc = "dataset instances, instance_quests, items (key rows by name, no link to a door or instance, no attunement or reputation gate); game: Molten Core, Onyxia's Lair, Blackwing Lair, Naxxramas and the Temple of Ahn'Qiraj have attunements, Zul'Gurub none (Forever guides, Warcraft Wiki)"
	fhQuietSrc  = "no such question: the line must not be added"
)

const (
	fhFlightLine = "Flight paths:"
	fhHearthLine = "Hearthstone:"
	fhEventLine  = "Holiday and world events:"
	fhLockLine   = "Raid lockouts and resets:"
	fhKeyLine    = "Dungeon keys and attunements:"
	fhNotKnown   = "Lockout and attunement: not known yet"
)

// fhFacts is every line the advisor adds for the question that this benchmark is about: the limit facts, the capture's own hearthstone and the facts of the instance the question names.
func fhFacts(t *testing.T, q, bound, inst string) string {
	t.Helper()
	c := ieChar(60)
	c.Hearth = bound
	parts := []string{ask.LimitFacts(q), ask.HearthstoneFacts(c, q, time.Now().Unix())}
	if inst != "" {
		cl, txt, p := ieGround(t, c, q)
		if p == nil || cl.Subject != inst {
			t.Errorf("%q: the instance facts name %q (%v), want %q", q, cl.Subject, p != nil, inst)
		}
		parts = append(parts, txt)
	}
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

type fhCase struct {
	q           string
	bound, inst string   // the capture's bind place; the instance the question names, for its facts
	want, not   []string // markers the facts must carry, and must not
	guide       bool     // a guide page may be read for the question
	game, src   string
	data        string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before      bool   // before the fix the facts lacked a marker or the guide lookup was off
}

// fhRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func fhRun(t *testing.T, area, title string, cases []fhCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := fhFacts(t, tc.q, tc.bound, tc.inst)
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
		ref := tc.game
		if len(tc.want) > 0 {
			ref = tc.game + "; carries: " + strings.Join(tc.want, " + ")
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

// TestOfflineBenchmarkFlightPathWordsAndFares: a flight path asked about in the words a player uses (taxi, wyvern, "where can I fly from", discovery, fare, discount, which side's master): the data
// holds no flight row, the advisor says so, names no node or fare, and lets the model read a guide page.
func TestOfflineBenchmarkFlightPathWordsAndFares(t *testing.T) {
	fhRun(t, "flightpath-words-fares", "Offline flight paths: discovery, fares, masters and the player's words", []fhCase{
		{q: "How do I discover the flight path at Menethil Harbor?", want: []string{fhFlightLine}, guide: true, game: "speak to the flight master at the harbor to learn the path", src: fhFlightSrc, before: true},
		{q: "Do I have to pay to fly from Orgrimmar to Crossroads?", want: []string{fhFlightLine}, guide: true, data: "game: a flight is paid in gold; the dataset has no fare row", game: "each flight costs gold by distance", src: fhFlightSrc, before: true},
		{q: "Where can I fly from Booty Bay?", want: []string{fhFlightLine}, guide: true, data: "game: Booty Bay's flight master links the Stranglethorn nodes; the dataset has no node or link row", game: "Booty Bay has a flight master of both sides", src: fhFlightSrc, before: true},
		{q: "Can I take a taxi between Stormwind and Darkshire?", want: []string{fhFlightLine}, guide: true, game: "Stormwind and Darkshire are on one Alliance flight network", src: fhFlightSrc, before: true},
		{q: "What is the wyvern master in Orgrimmar called?", want: []string{fhFlightLine}, guide: true, data: "game: the Orgrimmar flight master is a Wind Rider Master; the dataset has no flight master name", game: "a wind rider master", src: fhFlightSrc, before: true},
		{q: "Does a flight path discount exist with reputation?", want: []string{fhFlightLine}, guide: true, game: "a standing with the city's faction lowers prices", src: fhFlightSrc, before: true},
		{q: "Do I need to unlock flight paths before using the taxi?", want: []string{fhFlightLine}, guide: true, game: "a flight is offered only to a node the player has opened", src: fhFlightSrc, before: true},
		{q: "Is there a flight path from Darnassus to Auberdine?", want: []string{fhFlightLine}, guide: true, game: "Darnassus and Auberdine share one Alliance flight network", src: fhFlightSrc, before: true},
		{q: "Where does the bat from Undercity fly to?", want: []string{fhFlightLine}, guide: true, game: "Undercity's bat handler flies to the Horde nodes of Lordaeron", src: fhFlightSrc, before: true},
		{q: "Can the Horde fly from Orgrimmar to Ratchet?", want: []string{fhFlightLine}, guide: true, game: "no direct flight: a boat or the Barrens flights", src: fhFlightSrc, before: true},
		{q: "How do I ride the zeppelin to Undercity?", not: []string{fhFlightLine}, game: "a zeppelin is no flight path", src: fhQuietSrc},
		{q: "Which flying mount should a level 60 buy?", not: []string{fhFlightLine}, guide: true, game: "a mount is no flight path: it gets the riding line", src: fhQuietSrc},
	})
}

// TestOfflineBenchmarkHearthstoneBinding: where to bind, how to change the bind and how the stone works, in the words a player uses: the data holds no bind rule, the capture holds the character's own
// bind place, and the advisor quotes the capture and gives no cooldown or cast time of its own.
func TestOfflineBenchmarkHearthstoneBinding(t *testing.T) {
	fhRun(t, "hearthstone-binding", "Offline hearthstone: where to bind, how to change it, what the capture holds", []fhCase{
		{q: "How do I change my home location?", want: []string{fhHearthLine}, guide: true, game: "talk to an innkeeper and choose to make the inn home", src: fhHearthSrc, before: true},
		{q: "Is it worth binding in Stormwind or Ironforge?", want: []string{fhHearthLine}, guide: true, game: "bind at the inn nearest the next stops: the choice is the player's", src: fhHearthSrc, before: true},
		{q: "Which inn should I bind at for Blackrock Depths?", want: []string{fhHearthLine}, guide: true, game: "an inn near Searing Gorge such as Thorium Point", src: fhHearthSrc, before: true},
		{q: "Where should I set my hearthstone before the dungeon?", want: []string{fhHearthLine}, guide: true, game: "an inn near the dungeon", src: fhHearthSrc, before: true},
		{q: "How do I bind my hearthstone to Goldshire inn?", want: []string{fhHearthLine}, guide: true, game: "talk to the Goldshire innkeeper", src: fhHearthSrc, before: true},
		{q: "Where is my hearthstone bound?", bound: "Goldshire", want: []string{fhHearthLine, "bound to Goldshire"}, guide: true, game: "the capture's bind place, Goldshire", src: fhHearthSrc, before: true},
		{q: "My hearthstone is on cooldown, what now?", want: []string{fhHearthLine, "whether it is ready was not captured"}, guide: true, game: "the cooldown is a game rule, not in the data; the capture holds no cooldown", src: fhHearthSrc, before: true},
		{q: "Can I use my hearthstone while in combat?", want: []string{fhHearthLine}, guide: true, game: "a stone cannot be cast in combat", src: fhHearthSrc, before: true},
		{q: "I lost my hearthstone, where do I get another?", want: []string{fhHearthLine}, guide: true, game: "an innkeeper gives a new one", src: fhHearthSrc},
		{q: "What does bind on equip mean for the Stormwind vendor sword?", not: []string{fhHearthLine}, game: "an item binding, no hearthstone", src: fhQuietSrc},
	})
}

// TestOfflineBenchmarkHolidayEvents: which events run, what they give and when, in the ways a player asks: the data holds no event table, the advisor states no date, vendor or reward of its own, and
// the seasonal_events table gives the running events.
func TestOfflineBenchmarkHolidayEvents(t *testing.T) {
	fhRun(t, "holiday-events", "Offline holiday events: dates, rewards and calendar questions", []fhCase{
		{q: "What events are on today?", want: []string{fhEventLine}, guide: true, game: "the events of the calendar for today's date", src: fhEventSrc, before: true},
		{q: "Is there an event calendar?", want: []string{fhEventLine}, guide: true, game: "the holiday calendar", src: fhEventSrc, before: true},
		{q: "What are the rewards for Hallow's End?", want: []string{fhEventLine}, guide: true, data: "game: the Hallow's End treats, masks and Headless Horseman rewards; no event reward row in the dataset", game: "masks, candy and the Horseman's rewards", src: fhEventSrc, before: true},
		{q: "When does Winter Veil start?", want: []string{fhEventLine}, guide: true, data: "game: mid December to the start of January; the dataset has no event date", game: "Feast of Winter Veil, December to January", src: fhEventSrc, before: true},
		{q: "When is the Darkmoon Faire in town?", want: []string{fhEventLine}, guide: true, data: "game: monthly, the first weekend; the dataset has no Darkmoon Faire row", game: "the Darkmoon Faire comes once a month", src: fhEventSrc, before: true},
		{q: "Where do I turn in the Feast of Winter Veil gifts?", want: []string{fhEventLine}, guide: true, game: "the event's quests are turned in at its vendors and the capitals", src: fhEventSrc, before: true},
		{q: "How do I get Noblegarden eggs?", want: []string{fhEventLine}, guide: true, game: "the eggs are found around the world during Noblegarden", src: fhEventSrc, before: true},
		{q: "What does the Midsummer Fire Festival give?", want: []string{fhEventLine}, guide: true, game: "bonfire quests and tokens", src: fhEventSrc, before: true},
		{q: "How long does the Lunar Festival run and what is the reward?", want: []string{fhEventLine}, guide: true, game: "two weeks around the Lunar New Year; the Elder's reward", src: fhEventSrc, before: true},
		{q: "What does the Harvest Golem drop?", not: []string{fhEventLine}, game: "a creature sharing a word with an event", src: fhQuietSrc},
		{q: "Where do I quest in Winterspring?", not: []string{fhEventLine}, game: "a zone sharing a word with an event", src: fhQuietSrc},
	})
}

// TestOfflineBenchmarkInstanceLockouts: when a raid resets, whether a kill saves the player, and how many instances can be entered an hour, in the player's words: the data holds no lockout row, the
// advisor says so and names no reset day or period.
func TestOfflineBenchmarkInstanceLockouts(t *testing.T) {
	fhRun(t, "instance-lockouts", "Offline instance lockouts: reset days, saved raids and entries per hour", []fhCase{
		{q: "Can I do Blackwing Lair twice a week?", inst: "Blackwing Lair", want: []string{fhLockLine, fhNotKnown}, guide: true, data: "game: Blackwing Lair resets weekly; the dataset holds no reset period", game: "a weekly raid: one clear a week", src: fhLockSrc, before: true},
		{q: "How often can I run Molten Core?", inst: "Molten Core", want: []string{fhLockLine, fhNotKnown}, guide: true, data: "game: Molten Core resets weekly; the dataset holds no reset period", game: "once a week", src: fhLockSrc, before: true},
		{q: "What day does Naxxramas reset?", inst: "Naxxramas", want: []string{fhLockLine, fhNotKnown}, guide: true, data: "game: Naxxramas resets weekly; the dataset holds no reset day", game: "a weekly reset", src: fhLockSrc, before: true},
		{q: "Does Zul'Gurub reset every three days?", inst: "Zul'Gurub", want: []string{fhLockLine, fhNotKnown}, guide: true, data: "game: Zul'Gurub resets every three days; the dataset holds no reset period", game: "a three day reset", src: fhLockSrc, before: true},
		{q: "How many instances can I run per hour?", want: []string{fhLockLine}, guide: true, data: "game: five instances an hour; the dataset holds no entry limit", game: "five entries an hour", src: fhLockSrc, before: true},
		{q: "Am I saved to Molten Core after killing Ragnaros?", inst: "Molten Core", want: []string{fhLockLine}, guide: true, game: "a kill saves the player to the raid until the reset", src: fhLockSrc, before: true},
		{q: "Do I have a lockout for Onyxia?", inst: "Onyxia's Lair", want: []string{fhLockLine}, guide: true, game: "Onyxia's Lair is a raid with its own reset", src: fhLockSrc, before: true},
		{q: "Do dungeons have a lockout like raids?", want: []string{fhLockLine}, guide: true, game: "a dungeon has no lockout, only the hourly entry limit", src: fhLockSrc, before: true},
		{q: "Can I reset Scholomance for a second run?", inst: "Scholomance", want: []string{fhLockLine}, guide: true, game: "the leader resets a dungeon from the portrait menu", src: fhLockSrc, before: true},
		{q: "Can I reset my talents at the trainer?", not: []string{fhLockLine}, game: "a respec is no lockout", src: fhQuietSrc},
	})
}

// TestOfflineBenchmarkAttunementRequirements: what it takes to get into a raid or dungeon, by the words a player uses and by the names of the quest items: the data holds no attunement or entry quest
// row, the advisor says so, names no chain from memory and lets the model read a guide page; a question of the level, group size or entrance is answered by the instance's own rows.
func TestOfflineBenchmarkAttunementRequirements(t *testing.T) {
	fhRun(t, "attunement-requirements", "Offline attunements: what it takes to get in, and what the rows answer", []fhCase{
		{q: "What do I need to start Blackwing Lair?", inst: "Blackwing Lair", want: []string{fhKeyLine, fhNotKnown}, guide: true, data: "game: the Blackhand's Command quest chain; the dataset holds no attunement row", game: "the Blackwing Lair attunement quest chain", src: fhAttuneSrc, before: true},
		{q: "Do I need to be Revered with Argent Dawn for Naxxramas?", inst: "Naxxramas", want: []string{fhKeyLine, fhNotKnown}, guide: true, data: "game: an Argent Dawn standing gate; the dataset holds no reputation gate", game: "the Argent Dawn reputation gate", src: fhAttuneSrc, before: true},
		{q: "What is the Scepter of the Shifting Sands?", want: []string{fhKeyLine}, guide: true, data: "game: the Ahn'Qiraj gate quest item; the dataset holds no quest chain row for it", game: "the Temple of Ahn'Qiraj entry quest chain", src: fhAttuneSrc, before: true},
		{q: "What is the Seal of Ascension?", want: []string{fhKeyLine}, guide: true, game: "the Upper Blackrock Spire key", src: fhAttuneSrc, before: true},
		{q: "Does a level 60 rogue need the Drakefire Amulet?", want: []string{fhKeyLine}, guide: true, game: "Onyxia's Lair needs the Drakefire Amulet chain, whatever the class", src: fhAttuneSrc, before: true},
		{q: "Who gives the Molten Core attunement?", inst: "Molten Core", want: []string{fhKeyLine, fhNotKnown}, guide: true, data: "game: the Molten Core attunement quest giver in Blackrock Mountain; the dataset holds none", game: "Lothos Riftwaker, Blackrock Mountain", src: fhAttuneSrc, before: true},
		{q: "How do I enter Blackrock Depths?", inst: "Blackrock Depths", want: []string{fhKeyLine}, guide: true, game: "through the Blackrock Mountain entrance; no key is needed to go in", src: fhAttuneSrc, before: true},
		{q: "What do I need to enter Onyxia's Lair?", inst: "Onyxia's Lair", want: []string{fhKeyLine, fhNotKnown}, guide: true, data: "game: the Drakefire Amulet quest chain; the dataset holds no attunement row", game: "the Onyxia attunement quest chain", src: fhAttuneSrc, before: true},
		{q: "Do I need an attunement for Zul'Gurub?", inst: "Zul'Gurub", want: []string{fhKeyLine, fhNotKnown}, guide: true, game: "none: Zul'Gurub needs no attunement", src: fhAttuneSrc},
		{q: "How do I get attuned for Molten Core?", inst: "Molten Core", want: []string{fhKeyLine, fhNotKnown}, guide: true, game: "the Molten Core attunement quest", src: fhAttuneSrc},
		{q: "What level do I need to enter Naxxramas?", inst: "Naxxramas", want: []string{"Naxxramas (level 60"}, not: []string{fhKeyLine}, game: "level 60 (the dataset's minimum level)", src: fhAttuneSrc},
		{q: "How many people can enter Zul'Gurub?", inst: "Zul'Gurub", want: []string{"20 players"}, not: []string{fhKeyLine}, game: "20 players", src: fhAttuneSrc},
		{q: "Where is the entrance to Onyxia's Lair?", inst: "Onyxia's Lair", want: []string{"entrance in Dustwallow Marsh"}, not: []string{fhKeyLine}, game: "Dustwallow Marsh", src: fhAttuneSrc},
	})
}

// TestOfflineBenchmarkFlightHearthEventLockoutRows: the dataset holds none of the tables these answers would read, so the advisor's "the data holds none" lines stay true: a table or an instance column
// that appears is a case to look at again.
func TestOfflineBenchmarkFlightHearthEventLockoutRows(t *testing.T) {
	ds := gateStore()
	var out []benchRow
	for _, table := range []string{"flight_paths", "taxi_nodes", "flight_masters", "hearthstone", "bind_locations", "holiday_events", "raid_lockouts", "instance_resets", "attunements", "instance_requirements"} {
		_, err := ds.Filter(table, store.Range{Column: "id", Min: int64(0)})
		res := "match"
		if err == nil {
			res = "differ: the dataset now holds a " + table + " table: the lines that say it holds none need a second look"
		}
		out = append(out, benchRow{"dataset table " + table, fmt.Sprintf("error: %v", err != nil), "absent: the advisor says the data holds none", fhFlightSrc + "; " + fhLockSrc, res})
	}
	rows, err := ds.Filter("instances", store.Range{Column: "map_id", Min: int64(0), Max: int64(1 << 40)})
	var cols []string
	if err == nil && len(rows) > 0 {
		cols = evAnyLike(evColumns(ds, "instances", "map_id"), "lockout", "reset", "attun", "key", "requirement")
	}
	out = append(out, benchRow{"instances columns about a lockout, reset, attunement or key", fmt.Sprint(cols), "none: the instance rows hold level, group size and entrance only", fhAttuneSrc,
		resultIf(err == nil && len(rows) > 0 && len(cols) == 0, "no instances rows, or a column the lockout and attunement lines do not use")})
	finish(t, "flight-hearth-event-lockout-rows", "Offline flights, hearthstone, events, lockouts: the dataset rows the lines rest on", out)
}
