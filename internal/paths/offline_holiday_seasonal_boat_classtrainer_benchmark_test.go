package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline holiday event, seasonal vendor, boat and zeppelin route, and class trainer recheck: what the advisor puts in front of the model when a player asks when a holiday event runs and what it gives, where
// its vendor stands, which port a boat or zeppelin joins and which side may ride it, where a class trainer stands and at what level a class learns an ability, beside the dataset's rows and the game's values
// from the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite (no browser was used). The dataset holds no event table, no event vendor or reward, no boat, zeppelin or tram row and no class trainer
// NPC, so a question it cannot answer must carry the line that says so and let the model read a guide page; the dates of an event, the ports of a route and the capitals with a class trainer are the advisor's own
// tables, and class_spells holds the level of each ability and rank. A value the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, a wrong line or no guide lookup
// before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	hbEventSrc  = "game holiday calendar (Blizzard news and the Forever event guides: usual dates, which the game moves by a few days some years); dataset: no event table, date, vendor or reward row"
	hbRewardSrc = "game: the Forever event guides' reward lists; dataset items (an event item's row names no event), vendor_sources and loot_sources (no event vendor, reward or currency)"
	hbVendorSrc = "game: the Forever event guides' vendor pages by city; dataset npcs (a creature's name, level and zone; no event vendor row), vendor_sources"
	hbBoatSrc   = "game: Warcraft Wiki and Wowhead Classic boat, zeppelin and tram routes (Horde: Orgrimmar, Undercity, Grom'gol and the Silvermoon orb; Alliance: Menethil Harbor, Auberdine, Theramore Isle, Rut'theran Village, Valaar's Berth and the Deeprun Tram; both: Ratchet and Booty Bay); dataset: no transport row"
	hbTrainSrc  = "game: Warcraft Wiki Classic class trainer lists by capital; dataset trainers (profession trainers only), weapon_masters: no class trainer row"
	hbLevelSrc  = "dataset class_spells (name, rank, level) and the Warcraft Wiki class ability lists; the dataset does not say whether a trainer teaches a rank"
	hbQuietSrc  = "no such question: the line must not be added"

	hbHol   = "Holiday and world events:"
	hbWin   = "Holiday event windows"
	hbMiss  = "Not in the data:"
	hbList  = "Transport routes (the advisor's own hand-written list"
	hbTrain = "Class trainer location:"
	hbSpell = "Class spell levels (class_spells"

	hbNoEvent   = "the dataset holds no event table, no event date, no event vendor and no event reward"
	hbNoBoat    = "the dataset holds no boat, zeppelin or tram row and no side that may ride one"
	hbNoTrainer = "the dataset holds no class trainer NPC or position"
)

// hbFacts is every facts line the advisor adds for a holiday, boat or zeppelin, class trainer or class ability question, in the order the ask path adds them, for a level 60 character of the side and class
// the case gives as "Side/CLASS" (no class: a mage).
func hbFacts(q, who string) string {
	side, class := "Alliance", "MAGE"
	if i := strings.Index(who, "/"); i >= 0 {
		side, class = who[:i], who[i+1:]
	}
	ds := ptxStore()
	c := character.Character{Name: "Hbtest", Faction: side, Class: class, Level: ip(60)}
	parts := []string{ask.LimitFacts(q), ask.EventWindowFacts(q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q), ask.TravelRouteFacts(c, nil, ds, q), ask.TransportListFacts(q),
		ask.TrainerWhereFacts(c, q), ask.SpellFacts(c, ds, q)}
	if cl := ask.Classify(q, ds, &c); cl.Topic == ask.TopicClass {
		parts = append(parts, ask.ClassFacts(c, ds, cl.Subject))
	}
	var out []string
	for _, f := range parts {
		if f != "" {
			out = append(out, f)
		}
	}
	return strings.Join(out, "\n")
}

// hbCase is an egCase for a character of a side and a class.
func hbCase(q, who, game, src string, guide int, before bool, want ...string) egCase {
	return egCase{q: q, class: who, want: want, guide: guide, game: game, src: src, before: before}
}

func hbRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, hbFacts, area, title, cases)
}

// TestOfflineBenchmarkSeasonDates: when a holiday event runs and how long it lasts: the advisor's own table gives the usual window of the event named, or of every event when none is, and the line says the
// data holds no date.
func TestOfflineBenchmarkSeasonDates(t *testing.T) {
	d := func(q, game string, before bool, want ...string) egCase {
		c := hbCase(q, "Alliance/MAGE", game, hbEventSrc, 1, before, append(append([]string{}, want...), hbHol)...)
		c.data = hbNoEvent
		return c
	}
	hbRun(t, "holiday-dates", "Offline holiday events: when an event runs", []egCase{
		d("When does the Feast of Winter Veil start?", "Winter Veil runs from December 16 to January 2", true, "Feast of Winter Veil December 16 to January 2"),
		d("When does Brewfest begin?", "Brewfest runs from September 20 to October 6", true, "Brewfest September 20 to October 6"),
		d("How long does the Midsummer Fire Festival last?", "Midsummer runs from June 21 to July 5", true, "Midsummer Fire Festival June 21 to July 5"),
		d("When is Hallow’s End?", "Hallow's End runs from October 18 to November 1", true, "Hallow's End October 18 to November 1"),
		d("When is Noble Garden?", "Noblegarden runs in the first half of April", true, "Noblegarden April 1 to April 14"),
		d("When does Love is in the Air start?", "Love is in the Air runs from February 6 to February 20", true, "Love is in the Air February 6 to February 20"),
		d("When is Children's Week?", "Children's Week runs from May 1 to May 7", true, "Children's Week May 1 to May 7"),
		d("When is the Lunar Festival?", "the Lunar Festival runs from the end of January to early February", true, "Lunar Festival January 21 to February 4"),
		d("Is there a Christmas event in the game?", "Christmas is the Feast of Winter Veil", true, "Feast of Winter Veil December 16 to January 2"),
		d("Which holidays are there and when do they run?", "the advisor's table lists nine events", true, "Children's Week May 1 to May 7", "Harvest Festival September 22 to September 29"),
		d("When is the Darkmoon Faire?", "the Faire comes monthly: the table holds no window for it, so a guide is read", false),
		d("What day is the Stranglethorn Fishing Extravaganza?", "a weekly contest: the table holds no window for it, so a guide is read", false),
	})
}

// TestOfflineBenchmarkSeasonRewards: what an event gives, and the names a player knows its quests, items and givers by.
func TestOfflineBenchmarkSeasonRewards(t *testing.T) {
	r := func(q, game string, before bool) egCase {
		c := hbCase(q, "Alliance/MAGE", game, hbRewardSrc, 1, before, hbHol)
		c.data = hbNoEvent
		return c
	}
	hbRun(t, "holiday-rewards", "Offline holiday events: what an event gives", []egCase{
		r("What rewards can I get from Winter Veil?", "the guides list the Winter Veil gifts, toys and pets", false),
		r("What do I get from trick or treating at Hallow's End?", "the guides list the candy and mask rewards", false),
		r("What does Greatfather Winter give me?", "the guides list the Winter Veil gift", true),
		r("Where do I get a Gaily Wrapped Present?", "the guides give the Winter Veil gift source", true),
		r("What is the Halloween event called?", "Hallow's End", true),
		r("When is the Valentine's Day event?", "Love is in the Air", true),
		r("Where do I turn in Lunar Festival coins?", "the guides name the Lunar Festival elders", false),
		r("What does Children's Week reward?", "the guides list the Children's Week rewards", false),
		r("What is the Dark Iron Brewfest vendor selling?", "the guides list the Brewfest goods", false),
		r("Who is Coren Direbrew?", "the Brewfest boss", true),
	})
}

// TestOfflineBenchmarkSeasonVendors: where an event's vendor stands in a city: the data holds no event vendor, so the line says so, a guide page may be read, and the event named is no place the data lacks.
func TestOfflineBenchmarkSeasonVendors(t *testing.T) {
	v := func(q, who, game string, before bool) egCase {
		c := hbCase(q, who, game, hbVendorSrc, 1, before, hbHol)
		c.not = []string{hbMiss}
		c.data = hbNoEvent
		return c
	}
	hbRun(t, "holiday-vendors", "Offline seasonal vendors: where an event vendor stands", []egCase{
		v("Where is the Winter Veil vendor in Ironforge?", "Alliance/MAGE", "the guides give the Ironforge Winter Veil vendor", true),
		v("Where is the Hallow's End candy vendor in Stormwind?", "Alliance/MAGE", "the guides give the Stormwind Hallow's End vendor", true),
		v("Where is the Brewfest vendor in Orgrimmar?", "Horde/MAGE", "the guides give the Orgrimmar Brewfest vendor", true),
		v("Where is the Lunar Festival elder in Orgrimmar?", "Horde/MAGE", "the guides give the Orgrimmar Lunar Festival elder", true),
		v("Where can I buy Midsummer festival clothing?", "Horde/MAGE", "the guides give the Midsummer vendors", false),
		v("Who sells Love is in the Air items in Stormwind?", "Alliance/MAGE", "the guides give the Stormwind Love is in the Air vendor", false),
		v("Where is the candy bucket in Stormwind?", "Alliance/MAGE", "the guides give the Stormwind candy bucket", true),
		v("Where do I find Greatfather Winter?", "Alliance/MAGE", "the guides give where Greatfather Winter stands", true),
		v("Where do I buy Noble Garden eggs?", "Alliance/MAGE", "the guides give the Noblegarden egg vendor", true),
	})
}

// TestOfflineBenchmarkSeasonBoats: which port a boat, zeppelin, orb or tram joins and which side rides it: the advisor's own list is the only source, and a ride it does not list is said to be none.
func TestOfflineBenchmarkSeasonBoats(t *testing.T) {
	b := func(q, who, game string, before bool, want ...string) egCase {
		c := hbCase(q, who, game, hbBoatSrc, 0, before, append([]string{hbList}, want...)...)
		c.not = []string{hbMiss}
		c.data = hbNoBoat
		return c
	}
	hbRun(t, "boat-routes", "Offline boats and zeppelins: which port joins which, and which side rides", []egCase{
		b("Which boat goes from Auberdine to Teldrassil?", "Alliance/MAGE", "Auberdine to Rut'theran Village, Alliance", false, "Boat from Auberdine to Rut'theran Village (and back; Alliance only)"),
		b("Can Horde take the boat from Menethil Harbor?", "Horde/MAGE", "the Menethil Harbor boats are the Alliance's", false, "Boat from Menethil Harbor to Auberdine (and back; Alliance only)"),
		b("Where does the zeppelin from Orgrimmar go?", "Horde/MAGE", "Undercity and Grom'gol, Horde", false, "Zeppelin from Undercity to Orgrimmar (and back; Horde only)", "Zeppelin from Orgrimmar to Grom'gol (and back; Horde only)"),
		b("Is there a zeppelin from Orgrimmar to Thunder Bluff?", "Horde/MAGE", "none: Thunder Bluff has an elevator and no zeppelin", false, "from this list only"),
		b("Can Alliance ride the zeppelin to Grom'gol?", "Alliance/MAGE", "no: the Grom'gol zeppelins are the Horde's", false, "Zeppelin from Undercity to Grom'gol (and back; Horde only)"),
		b("Which port does the boat from Ratchet go to?", "Horde/MAGE", "Booty Bay, both sides", true, "Boat from Ratchet to Booty Bay (and back; both sides)"),
		b("Where do I catch the ship to Theramore?", "Alliance/MAGE", "Menethil Harbor, Alliance", true, "Boat from Menethil Harbor to Theramore Isle (and back; Alliance only)"),
		b("Can I sail from Menethil Harbor to Auberdine?", "Alliance/MAGE", "yes: the Menethil Harbor to Auberdine boat", true, "Boat from Menethil Harbor to Auberdine (and back; Alliance only)"),
		b("Which port is Grom'gol connected to?", "Horde/MAGE", "Undercity and Orgrimmar by zeppelin", true, "Zeppelin from Orgrimmar to Grom'gol (and back; Horde only)"),
		b("Is there an orb from Undercity to Silvermoon?", "Horde/MAGE", "the Orb of Translocation, Horde", true, "Orb of Translocation from Undercity to Silvermoon City (and back; Horde only)"),
		b("Where is the Deeprun Tram?", "Alliance/MAGE", "between Ironforge and Stormwind", true, "Deeprun Tram from Ironforge to Stormwind (and back; Alliance only)"),
		b("Is there a boat from Stormwind to Auberdine?", "Alliance/MAGE", "none in the Classic and Burning Crusade routes", false, "from this list only"),
		b("Which boat takes me from Auberdine to Azuremyst Isle?", "Alliance/MAGE", "Valaar's Berth, Alliance", false, "Boat from Auberdine to Valaar's Berth (and back; Alliance only)"),
		b("How do I cross from the Eastern Kingdoms to Kalimdor?", "Horde/MAGE", "the Undercity zeppelin to Orgrimmar", false, "Zeppelin from Undercity to Orgrimmar (and back; Horde only)"),
		b("Which side can use the Booty Bay boat?", "Horde/MAGE", "both sides", false, "Boat from Ratchet to Booty Bay (and back; both sides)"),
	})
}

// TestOfflineBenchmarkSeasonTrainerCities: which capital holds a class trainer, for each side: the advisor's own list is the only source, and the line says the data holds no trainer NPC or position.
func TestOfflineBenchmarkSeasonTrainerCities(t *testing.T) {
	c := func(q, who, game string, before bool, want ...string) egCase {
		e := hbCase(q, who, game, hbTrainSrc, 0, before, append([]string{hbTrain}, want...)...)
		e.data = hbNoTrainer
		return e
	}
	hbRun(t, "class-trainer-cities", "Offline class trainers: which capital holds a trainer", []egCase{
		c("Where is the mage trainer in Stormwind?", "Alliance/MAGE", "Stormwind City and Ironforge", false, "Alliance: Stormwind City, Ironforge"),
		c("Where can a hunter train in Orgrimmar?", "Horde/HUNTER", "Orgrimmar and Thunder Bluff", false, "Horde: Orgrimmar, Thunder Bluff"),
		c("Is there a paladin trainer in Orgrimmar?", "Horde/PALADIN", "no: Silvermoon City holds the Horde paladin trainer", false, "Horde: Silvermoon City"),
		c("Where is the druid trainer in Thunder Bluff?", "Horde/DRUID", "Thunder Bluff", false, "Horde: Thunder Bluff"),
		c("Where is the mage trainer in Undercity?", "Horde/MAGE", "Undercity and Orgrimmar", false, "Horde: Undercity, Orgrimmar"),
		c("Where is the warrior trainer in Ironforge?", "Alliance/WARRIOR", "Stormwind City, Ironforge and Darnassus", false, "Alliance: Stormwind City, Ironforge, Darnassus"),
		c("Where can an Alliance shaman train?", "Alliance/SHAMAN", "Ironforge", false, "Alliance: Ironforge"),
		c("Which city has a warlock trainer?", "Horde/WARLOCK", "Undercity and Orgrimmar", false, "Horde: Undercity, Orgrimmar"),
		c("Where do Horde rogues train?", "Horde/ROGUE", "Undercity and Orgrimmar", false, "Horde: Undercity, Orgrimmar"),
		c("Where do I train priest spells in Darnassus?", "Alliance/PRIEST", "Darnassus holds a priest trainer", false, "Alliance: Stormwind City, Ironforge, Darnassus"),
		c("Is there a hunter trainer in Stormwind?", "Alliance/HUNTER", "no: Ironforge and Darnassus", false, "Alliance: Ironforge, Darnassus"),
		c("Where do I go to train my class abilities?", "Alliance/MAGE", "the class trainer capitals", false, "Alliance: Stormwind City, Ironforge"),
		func() egCase {
			e := c("Where is the paladin trainer in Silvermoon City?", "Horde/PALADIN", "yes: Silvermoon City holds the Horde paladin trainer, a capital the advisor's list names", true, "Horde: Silvermoon City")
			e.not = []string{hbMiss}
			return e
		}(),
	})
}

// TestOfflineBenchmarkSeasonAbilityLevels: the level a class learns an ability or a rank, and the levels a class trainer has something new: class_spells gives each.
func TestOfflineBenchmarkSeasonAbilityLevels(t *testing.T) {
	l := func(q, who, game string, before bool, want ...string) egCase {
		return hbCase(q, who, game, hbLevelSrc, 0, before, append([]string{hbSpell}, want...)...)
	}
	hbRun(t, "class-ability-levels", "Offline class abilities: the level each is learned at", []egCase{
		l("At what level does a mage learn Frostbolt rank 2?", "Alliance/MAGE", "Frostbolt Rank 2 at level 8", false, "Frostbolt (mage): Rank 1 level 4; Rank 2 level 8"),
		l("What level do I learn Blink?", "Alliance/MAGE", "Blink at level 20", false, "Blink (mage): level 20"),
		l("At what level does a warrior learn Charge?", "Alliance/WARRIOR", "Charge at level 4", false, "Charge (warrior): Rank 1 level 4; Rank 2 level 26"),
		l("What level does a rogue learn Sap?", "Alliance/ROGUE", "Sap at level 10", true, "Sap (rogue): Rank 1 level 10"),
		l("What level does a druid learn Rip?", "Alliance/DRUID", "Rip at level 20", true, "Rip (druid): Rank 1 level 20"),
		l("At what level does a priest learn Mind Control?", "Alliance/PRIEST", "Mind Control at level 30", false, "Mind Control (priest): Rank 1 level 30"),
		l("When can a paladin learn Redemption?", "Alliance/PALADIN", "Redemption at level 12", false, "Redemption (paladin): Rank 1 level 12"),
		l("At what level does a hunter get Feign Death?", "Alliance/HUNTER", "Feign Death at level 30", false, "Feign Death (hunter)"),
		l("What level does a shaman get Windfury Totem?", "Horde/SHAMAN", "Windfury Totem at level 32", false, "Windfury Totem (shaman): Rank 1 level 32"),
		l("What level do I learn Summon Voidwalker?", "Alliance/WARLOCK", "Summon Voidwalker at level 10", false, "Summon Voidwalker (warlock): level 10"),
		hbCase("At what levels can I visit my class trainer to learn new spells?", "Alliance/MAGE", "a mage has something new at every even level from 4", hbLevelSrc, 0, false, "Levels a mage learns a new ability or rank", "4, 6, 8, 10, 12"),
		hbCase("What level is the mage trainer?", "Alliance/MAGE", "the data holds no trainer NPC or level", hbLevelSrc, 0, false, "Class trainer level:"),
	})
}

// TestOfflineBenchmarkSeasonControls: a question that is none of these must not get their lines.
func TestOfflineBenchmarkSeasonControls(t *testing.T) {
	no := func(q, game string, not ...string) egCase {
		return egCase{q: q, class: "Alliance/MAGE", not: not, game: game, src: hbQuietSrc}
	}
	hbRun(t, "holiday-boat-trainer-controls", "Offline holiday, boat and trainer lines: no line for other questions", []egCase{
		no("Where is the flight master in Winterspring?", "a zone, not an event", hbHol, hbWin),
		no("What does the Harvest Golem drop?", "a creature, not an event", hbHol, hbWin),
		no("How do I get to Booty Bay from Ratchet?", "a route question has the travel route, not the list", hbList),
		no("Where is the warrior trainer?", "no holiday line", hbHol, hbWin),
		no("What does the Sapphire Hive drop?", "a name that holds Sap is no spell", hbSpell),
		no("What is the best mage spec?", "no ability level asked", hbSpell, hbTrain),
	})
}
