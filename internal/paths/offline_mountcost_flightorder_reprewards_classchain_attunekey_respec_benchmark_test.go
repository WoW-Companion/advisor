package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline mount and riding, flight path, reputation, class quest, attunement and key, and talent respec recheck: what the advisor puts in front of the model when a player asks, in words the earlier
// benchmarks did not use, when a mount and its riding skill can be bought and what they cost, in which order the flight points of a leveling route are opened, which standing a faction's reward asks,
// how a class's own quest chain (the warlock's and the paladin's mounts, the hunter's first pet, the druid's forms) runs, what a dungeon or a raid asks to be entered (a key, an attunement quest chain, a
// level) and what a talent reset costs, beside the dataset's rows and the Forever guides' recorded values. The dataset holds a mount only as an item row (required level, binding, sell price), no riding skill,
// trainer or cost, no flight master or node, no faction, standing or reward, no class quest line, no key or attunement link and no respec fee; the guides name the riding trainers, the Apprentice (level 40)
// and Journeyman (level 60) skills, the quest chains and the keys. No browser was used, so a guide value is checked only as "the advisor states what the dataset holds, says what it lacks, names no value
// from memory and offers the guide lookup"; a row whose value the dataset lacks is a data finding, marked "(data)". The one table the advisor does carry, the reputation ladder, is checked against the game's
// own thresholds (Neutral 0, Friendly 3000, Honored 9000, Revered 21000, Exalted 42000, the bar full at 43000: Warcraft Wiki, Reputation). A row marked "before" gave the model no line, a wrong line or
// no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	mrcRideSrc   = "dataset items (a mount's required_level and binding only); no riding skill, trainer, cost or speed row; game: Apprentice Riding at level 40 and Journeyman Riding at level 60 from the riding trainer of the race (Warcraft Wiki, Riding; the Forever mount guides)"
	mrcFlightSrc = "dataset: no flight master or flight node row (the advisor's hand-written list gives the direct flights to each class trainer city); game: the Forever leveling guides give the flight points to open by zone"
	mrcRepSrc    = "dataset: no faction, standing, reputation reward or rival row; game: Warcraft Wiki, Reputation (standings and their points) and the faction pages (what each standing unlocks); the Forever guides"
	mrcClassSrc  = "dataset quests_observed (a few class quests by title and level), no class quest line, prerequisite, giver or reward; game: Warcraft Wiki class quests; the Forever warlock, paladin, hunter and druid guides"
	mrcKeySrc    = "dataset instances (entrance zone, level range, group size), items (a key's name, binding and required level); no key, attunement or entry quest link; game: Warcraft Wiki, Attunement and Key pages; the Forever dungeon and raid guides"
	mrcRespecSrc = "dataset: no talent respec fee row; game: the class trainer resets talents for a fee that rises with each reset and falls back after a time (Warcraft Wiki, Talent; the Forever class guides)"

	mrcRide     = "Riding and mounts:"
	mrcFlight   = "Flight paths:"
	mrcTravel   = "Travel times:"
	mrcRep      = "Reputation:"
	mrcLadder   = "Reputation standings"
	mrcClassQ   = "Class quest chains:"
	mrcKey      = "Dungeon keys and attunements:"
	mrcGold     = "Gold targets:"
	mrcFees     = "Gold and fees:"
	mrcTrainer  = "Class trainer location:"
	mrcHeroic   = "Heroic dungeon access:"
	mrcMountUse = "Where a mount can be used:"

	mrcNoRide   = "the dataset holds no riding skill, trainer, cost or speed"
	mrcNoFlight = "the dataset holds no flight master or node"
	mrcNoRep    = "the dataset holds no faction, standing or reputation reward"
	mrcNoClassQ = "the dataset holds no class quest line, giver or reward"
	mrcNoKey    = "the dataset holds no key or attunement link"
	mrcNoRespec = "the dataset holds no talent respec fee"
)

// mrcCase is one question put by a character of a side, class and level: the markers its facts must carry and must not, whether a guide page may be read, and the dataset and game values it is compared with.
type mrcCase struct {
	q, side, class string
	level          int
	want, not      []string
	guide          bool
	ref, src       string
	data           string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker, had a wrong one or the guide lookup was off
}

// mrcFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, for the character that puts it.
func mrcFacts(c mrcCase) string {
	ds := pcbStore()
	side, class, lv := c.side, c.class, c.level
	if side == "" {
		side = "Horde"
	}
	if class == "" {
		class = "MAGE"
	}
	if lv == 0 {
		lv = 40
	}
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	var parts []string
	for _, f := range []string{ask.LimitFacts(c.q), ask.ItemTooltipFacts(ds, c.q), ask.StandingFacts(ch, c.q), ask.NamedQuestFacts(ds, c.q), ask.GuideGapFacts(c.q), ask.PlaceMissFacts(ds, nil, c.q),
		ask.TravelRouteFacts(ch, nil, ds, c.q), ask.TransportListFacts(c.q), ask.TrainerWhereFacts(ch, c.q), ask.SpellFacts(ch, ds, c.q), ask.SummonStoneFacts(ds, c.q), ask.HearthstoneFacts(ch, c.q, 0)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// mrcRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func mrcRun(t *testing.T, area, title string, cases []mrcCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := mrcFacts(tc)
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
		if g := pcbGuide(tc.q); bad == "" && tc.guide != g {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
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

func mrcR(q, game string, mark ...string) mrcCase {
	return mrcCase{q: q, want: append([]string{mrcRide}, mark...), guide: true, ref: game, src: mrcRideSrc, data: mrcNoRide}
}

// mrcRBefore is a riding question that got no riding line before the fix.
func mrcRBefore(q, game string) mrcCase {
	c := mrcR(q, game)
	c.before = true
	return c
}

// TestOfflineBenchmarkMountRidingCostWordings: when a mount and the riding skill can be bought and what they cost, asked by race, level, gold and the trainer.
func TestOfflineBenchmarkMountRidingCostWordings(t *testing.T) {
	mrcRun(t, "mountriding-wordings", "Offline mounts and riding: the skill, the trainer, the price and the first mount by race and level", []mrcCase{
		mrcR("Where does a dwarf go to learn to ride a ram?", "the Forever mount guides name the ram breeder in Dun Morogh"),
		mrcR("How much gold do I need to save before level 40 for riding and a mount?", "Apprentice Riding at level 40 and the mount are bought from the race's trainer", mrcGold),
		mrcR("Can a tauren buy a kodo before level 40?", "the kodo is sold from level 40 with Apprentice Riding"),
		mrcR("Do undead need reputation for a skeletal horse?", "no reputation is asked for a racial mount of the original game"),
		mrcR("Which trainer gives a night elf the second riding skill at 60?", "Journeyman Riding at level 60 from the riding trainer of the race"),
		mrcR("Is Apprentice Riding the same price for every race?", "the riding skill costs the same for every race; the mount is the race's"),
		mrcR("What does Journeyman Riding cost at the trainer?", "Journeyman Riding at level 60"),
		mrcR("When am I allowed to get my first mount?", "level 40, Apprentice Riding"),
		mrcR("Is it worth buying a mount at 40 or do I save the gold for 60?", "a level 40 mount and Apprentice Riding"),
		mrcR("Which riding trainer teaches a gnome the mechanostrider skill?", "the Forever mount guides name the mechanostrider breeder in Dun Morogh"),
		mrcRBefore("What do trolls ride and where do I buy it?", "the troll raptor, sold by the raptor trainer of the race"),
		{q: "In which places can't I get on my mount?", want: []string{mrcMountUse}, guide: true, ref: "game: no mounting indoors or inside a dungeon", src: mrcRideSrc, data: "the dataset holds no mount use rule", before: true},
	})
}

// TestOfflineBenchmarkFlightOrderWordings: the flight points of a leveling route, asked as the order to open them, the fare and the link between two cities.
func TestOfflineBenchmarkFlightOrderWordings(t *testing.T) {
	f := func(q, side, game string) mrcCase {
		return mrcCase{q: q, side: side, want: []string{mrcFlight}, guide: true, ref: game, src: mrcFlightSrc, data: mrcNoFlight}
	}
	fb := func(q, side, game string) mrcCase { // no flight line before the fix
		c := f(q, side, game)
		c.before = true
		return c
	}
	mrcRun(t, "flightorder-wordings", "Offline flight paths: the order to open the points, the fare and the link between cities", []mrcCase{
		f("Which flight points should I open first on the way to Stranglethorn?", "Alliance", "the Forever Alliance leveling guide opens Stormwind, Sentinel Hill, Darkshire and Booty Bay in turn"),
		f("In what order should I unlock the Eastern Kingdoms flight points?", "Alliance", "the Forever guides give the order by zone"),
		f("Where is the nearest flight master to Booty Bay?", "Horde", "the Forever guides place the flight masters"),
		f("Do I need to speak to the wind rider master at the Crossroads before I can fly there?", "Horde", "a flight point is opened by talking to its master"),
		f("What does a flight from Ironforge to Menethil cost?", "Alliance", "the fare is the flight master's, by distance"),
		fb("How can I get from Undercity to Thunder Bluff by flight?", "Horde", "the two stand on different continents: a zeppelin crosses first, then the Horde guides give the flights"),
		f("Is there a quest to discover a flight node?", "Alliance", "a node is opened by talking to the master"),
		f("Which wind rider routes can I take from Orgrimmar at level 20?", "Horde", "the Forever Horde guides list the flights from Orgrimmar"),
		fb("Can I fly straight from Darnassus to Stormwind?", "Alliance", "no flight links Kalimdor and the Eastern Kingdoms; the boat does"),
		fb("Do I need to run to Thelsamar before I can fly there?", "Alliance", "a flight point is opened by visiting its master"),
		fb("Should I discover Splintertree Post on my way to Ashenvale?", "Horde", "the Forever Horde guide opens Splintertree Post for Ashenvale"),
		f("Which flight points do I pick up while questing through Ashenvale?", "Horde", "the Forever Ashenvale guide lists its flight points"),
		{q: "How long is the gryphon ride from Stormwind to Ironforge?", side: "Alliance", want: []string{mrcTravel}, guide: true, ref: "game: no flight time in the data", src: mrcFlightSrc, data: "the dataset holds no flight time"},
	})
}

// TestOfflineBenchmarkReputationRewardWordings: the standing a faction's reward asks and the points between standings, asked of named factions and rewards.
func TestOfflineBenchmarkReputationRewardWordings(t *testing.T) {
	r := func(q, game string) mrcCase {
		return mrcCase{q: q, want: []string{mrcRep}, guide: true, ref: game, src: mrcRepSrc, data: mrcNoRep}
	}
	// ladder is a question the advisor's own ladder table answers whole, so a guide page is read only where the question asks for a count of kills or quests beside it.
	ladder := func(q, game string, guide bool) mrcCase {
		return mrcCase{q: q, want: []string{mrcRep, mrcLadder, "Honored 9000", "Revered 21000", "Exalted 42000"}, guide: guide, ref: game, src: mrcRepSrc}
	}
	lb := func(q, game string, guide bool) mrcCase { // no ladder line before the fix
		c := ladder(q, game, guide)
		c.before = true
		return c
	}
	mrcRun(t, "reputationreward-wordings", "Offline reputation: the standing a reward asks and the points between standings", []mrcCase{
		r("Which standing with the Argent Dawn do I need for the Commission?", "the Forever Argent Dawn guide names the standing of the Commission"),
		r("What can I buy from Thorium Brotherhood at Revered?", "the Forever Thorium Brotherhood guide lists the Revered goods"),
		r("Does killing Scarlet Crusade mobs raise my Argent Dawn reputation?", "the Forever Argent Dawn guide names the kills that count"),
		r("How do I get Exalted with Darnassus as a night elf?", "the Forever guides name the quests and the turn-ins"),
		r("Which reputation do I need for the Frostwolf Howler?", "the Frostwolf Howler asks Exalted with the Frostwolf Clan"),
		r("Will turning in the Timbermaw furbolg quests make Everlook hate me?", "the Forever Timbermaw guide names the rivals"),
		r("Do I need Honored with Cenarion Circle to buy the druid's Hive'Ashi gear?", "the Forever Cenarion Circle guide lists the rewards by standing"),
		ladder("How many points do I need to go from Neutral to Honored?", "Neutral to Honored is 9000 points", false),
		ladder("How many reputation points is the whole climb from Friendly to Exalted?", "Friendly 3000 to Exalted 42000: 39000 points", true),
		lb("What are the standings called, from lowest to highest?", "Hated, Hostile, Unfriendly, Neutral, Friendly, Honored, Revered, Exalted", false),
	})
}

// TestOfflineBenchmarkClassQuestChainWordings: a class's own quest chain, asked by the reward, the level and the first step.
func TestOfflineBenchmarkClassQuestChainWordings(t *testing.T) {
	c := func(q, class, game string) mrcCase {
		return mrcCase{q: q, class: class, want: []string{mrcClassQ}, guide: true, ref: game, src: mrcClassSrc, data: mrcNoClassQ}
	}
	cb := func(q, class, game string) mrcCase { // no class quest line before the fix
		x := c(q, class, game)
		x.before = true
		return x
	}
	mrcRun(t, "classchain-wordings", "Offline class quests: the chains of the warlock, paladin, hunter, druid, rogue, shaman and warrior", []mrcCase{
		c("What are the steps of the warlock quest for the Felsteed?", "WARLOCK", "the Forever warlock guide gives the level 40 mount chain"),
		c("How do I start the paladin quest for the first mount at level 40?", "PALADIN", "the Forever paladin guide gives the level 40 mount chain"),
		cb("What quest do I do to tame my first pet as a hunter?", "HUNTER", "the Forever hunter guide gives the level 10 taming quest"),
		cb("How do I get my pet as a hunter at level 10?", "HUNTER", "the Forever hunter guide gives the level 10 taming quest"),
		c("What does the druid have to do to learn Bear Form at 10?", "DRUID", "the Forever druid guide gives the Bear Form quest"),
		c("Where does the rogue quest for poisons begin at 20?", "ROGUE", "the Forever rogue guide gives the poisons quest"),
		c("Which level do shamans have the quests for their first totems?", "SHAMAN", "the Forever shaman guide gives the totem quests by level"),
		c("How do I get the warrior Berserker Stance quest started?", "WARRIOR", "the Forever warrior guide gives the Berserker Stance quest"),
		c("What does a warlock do to get the Dreadsteed at 60?", "WARLOCK", "the Forever warlock guide gives the level 60 mount chain"),
		c("Is the paladin Charger quest the same for every race?", "PALADIN", "the Forever paladin guide gives the level 60 mount chain"),
		c("What do I need before the warlock's first demon quest at 10?", "WARLOCK", "the Forever warlock guide gives the Voidwalker quest at level 10"),
		c("What level is the priest's class quest chain at?", "PRIEST", "the Forever priest guide gives the class quests by level"),
	})
}

// TestOfflineBenchmarkAttunementKeyWordings: what a dungeon or a raid asks to be entered, asked by name, by key and by quest chain.
func TestOfflineBenchmarkAttunementKeyWordings(t *testing.T) {
	k := func(q, game string) mrcCase {
		return mrcCase{q: q, want: []string{mrcKey}, guide: true, ref: game, src: mrcKeySrc, data: mrcNoKey}
	}
	kb := func(q, game string) mrcCase { // no key and attunement line before the fix
		c := k(q, game)
		c.before = true
		return c
	}
	mrcRun(t, "attunekey-wordings", "Offline attunements and keys: what a dungeon or a raid asks to be entered", []mrcCase{
		k("What do I need to do before I can enter Molten Core?", "the Forever guides give the Molten Core attunement"),
		k("How do I get attuned for Onyxia's Lair?", "the Forever guides give the Onyxia attunement chain"),
		k("Which key opens the prison doors in Blackrock Depths?", "the Forever guides give the Shadowforge Key"),
		k("Who gives the quest for the Scarlet Key?", "the Forever guides give the Scarlet Monastery key quest"),
		kb("Is there a quest to get into Blackwing Lair?", "the Forever guides give the Blackwing Lair attunement"),
		kb("What is needed to walk into Naxxramas?", "the Forever guides give the Naxxramas entry requirement"),
		k("Can I enter Dire Maul without a key?", "the Forever guides give the Dire Maul entry"),
		k("How do I get the Shadowforge Key for the Blackrock Depths gate?", "the Forever guides give the Shadowforge Key"),
		k("Where do I get the Key to the City for Blackrock Depths?", "the Forever guides give the Key to the City"),
		k("Do I have to be attuned to run Stratholme?", "the Forever guides give the Scarlet Key and the Baron Run"),
		kb("Which raids make me do a quest chain before I can zone in?", "the Forever guides list the attunements of the raids"),
		kb("How do I get in Ahn'Qiraj?", "the Forever guides give the gate quest chain of Ahn'Qiraj"),
		kb("Am I able to enter Zul'Farrak at 44 without any quest?", "the Forever guides: Zul'Farrak asks no key and no attunement"),
		k("Is the Onyxia attunement quest horde or alliance?", "the Forever guides give both sides' Onyxia chains"),
	})
}

// TestOfflineBenchmarkTalentRespecWordings: what a talent reset costs and who does it, asked by number of resets, level and trainer.
func TestOfflineBenchmarkTalentRespecWordings(t *testing.T) {
	g := func(q, game string) mrcCase {
		return mrcCase{q: q, want: []string{mrcFees, "no talent respec cost"}, guide: true, ref: game, src: mrcRespecSrc, data: mrcNoRespec}
	}
	gb := func(q, game string) mrcCase { // no gold and fees line before the fix
		c := g(q, game)
		c.before = true
		return c
	}
	mrcRun(t, "talentrespec-wordings", "Offline talent respec: the fee, the climb with each reset and who resets", []mrcCase{
		g("How much does it cost to reset my talents the first time?", "the class trainer charges a fee for a reset that depends on the resets already made"),
		g("What does a fifth respec cost?", "the fee depends on the resets already made"),
		{q: "Who do I talk to to unlearn my talents?", want: []string{mrcTrainer}, guide: false, ref: "the class trainer resets talents", src: mrcRespecSrc},
		gb("Can I change spec without paying anything?", "the class trainer resets talents for a fee"),
		gb("Is it free to reset talents until level 20?", "the fee is the class trainer's, by the resets already made (Warcraft Wiki, Talent)"),
		gb("How often can I change my talents?", "the class trainer resets talents for a fee that depends on the resets already made"),
		g("Do I lose gold when I refund my talent points?", "the class trainer resets talents for a fee"),
		g("Does the respec price drop back down after a month without one?", "the fee depends on the resets already made and the time since the last one"),
		g("What is the cheapest moment to respec?", "the fee depends on the resets already made"),
		g("What do I pay at the trainer to wipe my talents at 60?", "a fee at the class trainer"),
	})
}

// TestOfflineBenchmarkClassQuestRewardLevels: the level a class quest's reward is learned at, asked of the spell by name: the line the advisor gives against the game's own level (class_spells holds each
// reward as a spell row; the quest that gives it is no row).
func TestOfflineBenchmarkClassQuestRewardLevels(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		class, spell string
		level        int
		quest        string
		ranked       bool
	}{
		{"HUNTER", "Tame Beast", 10, "the hunter's taming quest", false},
		{"WARLOCK", "Summon Voidwalker", 10, "the warlock's Voidwalker quest", false},
		{"WARLOCK", "Summon Succubus", 20, "the warlock's Succubus quest", false},
		{"WARLOCK", "Summon Felhunter", 30, "the warlock's Felhunter quest", false},
		{"DRUID", "Bear Form", 10, "the druid's Bear Form quest", false},
		{"DRUID", "Aquatic Form", 16, "the druid's Aquatic Form quest", false},
		{"DRUID", "Cat Form", 20, "the druid's Cat Form quest", false},
		{"DRUID", "Travel Form", 30, "the druid's Travel Form quest", false},
		{"WARRIOR", "Defensive Stance", 10, "the warrior's Defensive Stance quest", false},
		{"WARRIOR", "Berserker Stance", 30, "the warrior's Berserker Stance quest", false},
		{"PALADIN", "Redemption", 12, "the paladin's Redemption quest", true},
	} {
		q := fmt.Sprintf("At what level does a %s learn %s?", strings.ToLower(tc.class), tc.spell)
		facts := mrcFacts(mrcCase{q: q, class: tc.class, level: 60})
		want := fmt.Sprintf("- %s (%s): level %d", tc.spell, strings.ToLower(tc.class), tc.level)
		if tc.ranked { // a spell of several ranks lists each rank, the first at the level asked
			want = fmt.Sprintf("- %s (%s): Rank 1 level %d", tc.spell, strings.ToLower(tc.class), tc.level)
		}
		bad := ""
		if !strings.Contains(facts, want) {
			bad = "no line " + want
		} else if !strings.Contains(facts, mrcClassQ) && !strings.Contains(facts, "class quest") {
			bad = "the line does not say the quest is no row"
		}
		out = append(out, prRow(q, mrcAround(facts, want), fmt.Sprintf("dataset class_spells: %s at level %d; game: %s gives it at level %d", tc.spell, tc.level, tc.quest, tc.level), mrcClassSrc, false, bad))
	}
	finish(t, "classquest-rewardlevels", "Offline class quest rewards: the level each is learned at", out)
}

// TestOfflineBenchmarkClassMountQuestLevels: the class mounts, which class_spells holds no row for: the warlock's Felsteed (level 40) and Dreadsteed (level 60), the paladin's Warhorse (level 40) and Charger
// (level 60): the advisor says the dataset holds none and names no level, and offers the guide lookup.
func TestOfflineBenchmarkClassMountQuestLevels(t *testing.T) {
	m := func(q, class, game string) mrcCase {
		return mrcCase{q: q, class: class, want: []string{mrcClassQ, mrcRide}, guide: true, ref: game, src: mrcClassSrc, data: "class_spells holds no mount spell row"}
	}
	mrcRun(t, "classmount-levels", "Offline class mounts: the warlock and paladin mount quests by level", []mrcCase{
		m("At what level does a warlock get the Felsteed?", "WARLOCK", "game: Summon Felsteed, level 40 (the Forever warlock guide)"),
		m("At what level does a warlock get the Dreadsteed?", "WARLOCK", "game: Summon Dreadsteed, level 60 (the Forever warlock guide)"),
		m("At what level does a paladin get the Warhorse?", "PALADIN", "game: Summon Warhorse, level 40 (the Forever paladin guide)"),
		m("At what level does a paladin get the Charger?", "PALADIN", "game: Summon Charger, level 60 (the Forever paladin guide)"),
	})
}

// TestOfflineBenchmarkMountItemLevels: the required level of a mount the dataset holds as an item row, against the game's own (a racial mount at level 40, an epic or rare mount at level 60).
func TestOfflineBenchmarkMountItemLevels(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		item  string
		level int
	}{
		{"Brown Horse Bridle", 40}, {"Gray Ram", 40}, {"Horn of the Timber Wolf", 40}, {"Red Skeletal Horse", 40},
		{"Reins of the Winterspring Frostsaber", 60}, {"Deathcharger's Reins", 60}, {"Swift Razzashi Raptor", 60}, {"Whistle of the Ivory Raptor", 60},
	} {
		q := fmt.Sprintf("What level is the %s?", tc.item)
		facts := ask.ItemTooltipFacts(mzStore(), q)
		want := fmt.Sprintf("- %s: item level %d; requires level %d; Bind on Pickup", tc.item, tc.level, tc.level)
		bad := ""
		if !strings.Contains(facts, want) {
			bad = "no line " + want
		}
		out = append(out, prRow(q, firstLineMatching(facts, tc.item), fmt.Sprintf("dataset items: %s requires level %d; game: the Forever mount guides give level %d", tc.item, tc.level, tc.level), mrcRideSrc, false, bad))
	}
	finish(t, "mountitem-levels", "Offline mount items: the required level of each mount", out)
}

// TestOfflineBenchmarkReputationLadderValues: every standing's first point and the points inside it, from the table the advisor carries, against the game's own thresholds.
func TestOfflineBenchmarkReputationLadderValues(t *testing.T) {
	ladder := character.StandingLadder()
	var out []benchRow
	for _, tc := range []struct {
		name         string
		start, spans int
	}{
		{"Hated", -42000, 36000}, {"Hostile", -6000, 3000}, {"Unfriendly", -3000, 3000}, {"Neutral", 0, 3000},
		{"Friendly", 3000, 6000}, {"Honored", 9000, 12000}, {"Revered", 21000, 21000}, {"Exalted", 42000, 1000},
	} {
		start, span := fmt.Sprintf("%s %d", tc.name, tc.start), fmt.Sprintf("%s %d", tc.name, tc.spans)
		bad := ""
		if !strings.Contains(ladder, start+",") && !strings.Contains(ladder, start+";") {
			bad = "no start " + start
		} else if !strings.Contains(ladder, span+",") && !strings.Contains(ladder, span+".") {
			bad = "no span " + span
		}
		out = append(out, prRow(fmt.Sprintf("How many reputation points does %s hold, and where does it start?", tc.name), mrcAround(ladder, start), fmt.Sprintf("game: %s starts at %d and holds %d points (Warcraft Wiki, Reputation)", tc.name, tc.start, tc.spans), mrcRepSrc, false, bad))
	}
	finish(t, "reputation-ladder", "Offline reputation ladder: the first point and the size of each standing", out)
}

// mrcAround is the text around a marker of the facts, or the first line when the facts lack it.
func mrcAround(facts, marker string) string {
	if strings.Contains(facts, marker) {
		return ptxAround(facts, marker)
	}
	return firstLine(strings.TrimSpace(facts))
}
