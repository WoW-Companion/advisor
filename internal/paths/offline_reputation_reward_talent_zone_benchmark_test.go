package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline reputation, faction reward, talent point, talent tier, leveling spec and leveling zone recheck: what the advisor puts in front of the model when a player asks where a standing starts and how
// many points it holds, how a reputation is raised, which faction sells a reward and at what standing, how many talent points a level has, what opens a talent tier, which spec a class levels in and what level
// a zone is for, beside the dataset's rows and the game's rules and the Forever guides they come from (no browser was used). The dataset holds no faction, no reputation points, no standing a vendor or an item asks
// for (items, vendor_sources and quests carry none), no per-level talent count, no tier or row on a talent node and no level range for a zone (ui_maps has a name, a type and a parent), so a question the data
// cannot answer must carry the line that says so and let the model read a guide page; a value the game has and the dataset lacks is marked "(data)". The standing ladder, the talent point and tier rules and the
// leveling specs are the advisor's own tables. A row marked "before" gave the model no line, a wrong line or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rfLadderSrc = "game reputation thresholds (Warcraft Wiki Reputation: Hated -42000, Hostile -6000, Unfriendly -3000, Neutral 0, Friendly 3000, Honored 9000, Revered 21000, Exalted 42000, full at 43000); dataset: no faction or standing table"
	rfGainSrc   = "dataset: no faction, no points per kill, quest or turn-in and no grind route (items, quests_observed, loot_sources carry no reputation); game: the Forever reputation guides"
	rfVendSrc   = "dataset vendor_sources (an npc, an item and a price; no standing, no faction); game: the Forever reputation guides and each faction's vendor page"
	rfPointSrc  = "game rule: one talent point per level from level 10 (level L has L-9, 51 at level 60); dataset: no per-level count (talent_builds and talent_nodes hold a build's points and a tree's nodes)"
	rfTierSrc   = "game rule: a talent tree has 7 tiers and tier n needs 5(n-1) points spent in that tree; dataset talent_nodes (prerequisite_node_ids, max_rank; no tier, row or points-required column)"
	rfSpecSrc   = "the Forever leveling guides' opening spec of each class (advisor talents table); dataset talent_builds holds the builds, no spec ranking"
	rfZoneSrc   = "dataset ui_maps (name, type, parent; no level column), npcs (a creature's level and zone), quests_observed (a quest's level); game: the Forever leveling guides' zone brackets by side"
	rfQuietSrc  = "no such question: the line must not be added"

	rfLadderMark = "Reputation standings (the game's thresholds"
	rfRepMark    = "Reputation: the game data holds no faction reputation"
	rfZoneMark   = "Zone levels:"
	rfRouteMark  = "Leveling route:"

	rfNoRep  = "the dataset holds no faction, no reputation points and no standing a vendor or an item asks for"
	rfNoZone = "the dataset holds no level range for a zone"
)

// rfFacts is every facts line the advisor adds for a reputation, talent or leveling zone question, for a level 45 Horde warrior with no reputation captured, in the order the ask path adds them.
func rfFacts(q, class string) string {
	c := character.Character{Name: "Rftest", Faction: "Horde", Class: "WARRIOR", Level: ip(45)}
	if class != "" {
		c.Class = class
	}
	var parts []string
	for _, f := range []string{ask.StandingFacts(c, q), ask.LimitFacts(q), ask.GuideGapFacts(q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func rfRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, rfFacts, area, title, cases)
}

// TestOfflineBenchmarkRepStandingLadder: where a standing starts, how many points it holds, what lies beyond either end and the cap: the ladder line carries the game's thresholds.
func TestOfflineBenchmarkRepStandingLadder(t *testing.T) {
	l := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{rfLadderMark}, want...), game: game, src: rfLadderSrc, before: before}
	}
	rfRun(t, "repzone-ladder", "Offline reputation ladder: thresholds and points per standing", []egCase{
		l("How much reputation do I need to reach Honored?", "Honored starts at 9000", false, "Honored 9000"),
		l("How much rep do I need to go from Neutral to Friendly?", "Friendly starts at 3000, Neutral at 0", false, "Neutral 0", "Friendly 3000"),
		l("What are the reputation ranks in order?", "Hated, Hostile, Unfriendly, Neutral, Friendly, Honored, Revered, Exalted", false, "Hated -42000", "Exalted 42000"),
		l("How many points is Exalted?", "Exalted starts at 42000 and the bar is full at 43000", false, "Exalted 42000", "full at 43000"),
		l("How much reputation from Hated to Neutral?", "Hated starts at -42000, Neutral at 0", false, "Hated -42000", "Neutral 0"),
		l("How many reputation points between Friendly and Honored?", "Friendly 3000 to Honored 9000: 6000 points", false, "Friendly 6000"),
		l("How much reputation to go from Honored to Exalted?", "Honored 9000 to Exalted 42000", false, "Honored 9000", "Exalted 42000"),
		l("What is the highest reputation standing?", "Exalted, full at 43000", true, "Exalted 42000"),
		l("What is the lowest reputation standing?", "Hated, from -42000", true, "Hated -42000"),
		l("What comes after Revered?", "Exalted comes after Revered, at 42000", true, "Revered 21000", "Exalted 42000"),
		l("Is Exalted the max reputation?", "Exalted is the highest standing, full at 43000", true, "full at 43000"),
		l("What reputation level is below Neutral?", "Unfriendly is below Neutral, from -3000", false, "Unfriendly -3000"),
	})
}

// TestOfflineBenchmarkRepRaiseHow: how a reputation is raised and which mobs, quests or turn-ins give it: the data holds none, so the line says so and a guide page may be read.
func TestOfflineBenchmarkRepRaiseHow(t *testing.T) {
	g := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{rfRepMark, "never name a standing an item needs, a number of points a quest or kill gives, or a grind route from memory"}, guide: 1, game: game, src: rfGainSrc, data: rfNoRep, before: before}
	}
	rfRun(t, "repzone-gain", "Offline reputation gain: how to raise a reputation", []egCase{
		g("How do I raise Timbermaw Hold reputation?", "the guides name the Timbermaw mobs and the quests that raise it", true),
		g("How do I gain Argent Dawn reputation fast?", "the guides name the Argent Dawn dungeon, scourge stone and turn-in routes", true),
		g("How can I get Cenarion Circle rep?", "the guides name the Cenarion Circle quests and dungeon routes", true),
		g("How do I farm Bloodsail Buccaneers reputation?", "the guides name the Bloodsail routes", false),
		g("Which mobs give Steamwheedle Cartel reputation?", "the guides name the Steamwheedle goblin and pirate mobs", true),
		g("How do I get reputation with the Frostwolf Clan?", "the guides name the Alterac Valley routes", true),
		g("How do I get exalted with Orgrimmar?", "the guides name the city faction's quests and kills", true),
		g("How do I reach Honored with the Hydraxian Waterlords?", "the guides name the Molten Core routes", true),
		g("How do I turn in Runecloth for reputation?", "the guides name the turn-in NPCs of each city", true),
		g("How much reputation do kills in Blackrock Depths give?", "the guides give the points per kill", true),
		g("How long to get Exalted with Argent Dawn?", "the guides give the points and routes", true),
		g("How do I gain Darkmoon Faire reputation?", "the guides name the Darkmoon Faire routes", false),
	})
}

// TestOfflineBenchmarkRepFactionVendorRewards: which faction sells a reward and at what standing: the data holds no faction and no standing a vendor asks for, so the line says so and a guide page may be read.
func TestOfflineBenchmarkRepFactionVendorRewards(t *testing.T) {
	r := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{}, want...), guide: 1, game: game, src: rfVendSrc, data: rfNoRep, before: before}
	}
	rep := rfRepMark
	rfRun(t, "repzone-rewards", "Offline faction rewards: which faction sells what, at what standing", []egCase{
		r("What standing do I need to buy Thorium Brotherhood plans?", "the guides give the standing of each plan", true, rep),
		r("What does the Argent Dawn quartermaster sell at Revered?", "the guides list the Revered goods", false, rep),
		r("What can I buy from Cenarion Circle at Friendly?", "the guides list the Friendly goods", false, rep),
		r("What does Timbermaw Hold sell at Honored?", "the guides list the Honored goods", false, rep),
		r("Which faction sells the Frostwolf Howler?", "the Frostwolf Clan sells it at Exalted, per the guides", false, rep),
		r("What do I get from Honored with Zandalar Tribe?", "the guides list the Honored rewards", true, rep),
		r("What does the Cenarion Circle tabard give?", "the guides say what the tabard does for reputation", true, rep),
		r("Which faction sells Zandalar enchants?", "the Zandalar Tribe sells the enchants, per the guides", false, "Dataset gap"),
		r("Which faction sells the Molten Core attunement?", "no faction sells an attunement: a quest chain gives it, per the guides", false, "Dungeon keys and attunements:"),
		r("Which faction has a Honored reward for the Steamwheedle Cartel?", "the guides list the Steamwheedle rewards", false, rep),
		r("Which reputation gives a mount?", "the guides list the faction mounts", false, rep),
	})
}

// TestOfflineBenchmarkRepZoneTalentPointsTiers: how many talent points a level has and what a tier needs, from the game's rules: the data holds neither.
func TestOfflineBenchmarkRepZoneTalentPointsTiers(t *testing.T) {
	p := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{"Talent points:"}, want...), game: game, src: rfPointSrc, before: before}
	}
	tr := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{"Talent tiers:"}, want...), not: []string{"Item set bonuses"}, game: game, src: rfTierSrc, before: before}
	}
	rfRun(t, "repzone-talents", "Offline talent points and tiers", []egCase{
		p("How many talent points do I have at level 20?", "level 20 has 11 points", false, "A level 20 character has 11 talent points in all"),
		p("How many talent points at level 55?", "level 55 has 46 points", false, "A level 55 character has 46 talent points in all"),
		p("Do I get a talent point every level?", "one point per level from level 10", false, "one talent point per level from level 10"),
		p("How many talent points do I earn from level 10 to level 60?", "51 points at level 60", false, "51 at level 60"),
		p("What level do talents unlock?", "level 10", false, "from level 10 and none before it"),
		p("How many talent points do I get per level?", "one per level from level 10", false, "one talent point per level"),
		tr("How many points do I need in a tree for tier 4 talents?", "tier 4 needs 15 points in the tree", false, "A tier 4 talent needs 15 points spent in its tree"),
		tr("How many points for the last row of talents?", "the bottom row needs 30 points in its tree", false, "the bottom talent needs 30 points in its tree"),
		tr("How many points to unlock tier six talents?", "tier 6 needs 25 points in the tree", true, "A tier 6 talent needs 25 points spent in its tree"),
		tr("Can I take a row 4 talent with 12 points in the tree?", "row 4 needs 15 points in the tree: no", false, "A tier 4 talent needs 15 points spent in its tree"),
		tr("Do I have to fill a talent row before the next opens?", "no: only the points spent in the tree count", false, "points spent in the other trees do not count"),
		tr("How many points do I need in the fifth row?", "row 5 needs 20 points in the tree", false, "A tier 5 talent needs 20 points spent in its tree"),
	})
}

// TestOfflineBenchmarkRepZoneSpecChoice: which spec a class levels in, asked as a choice between two: the line names the guides' spec.
func TestOfflineBenchmarkRepZoneSpecChoice(t *testing.T) {
	s := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{"Leveling spec:"}, want...), game: game, src: rfSpecSrc, before: before}
	}
	rfRun(t, "repzone-spec", "Offline leveling spec choice", []egCase{
		s("What spec should a rogue level as?", "the leveling guides open Rogue with Combat", false, "Rogue Combat"),
		s("What spec is best for a priest leveling?", "the leveling guides open Priest with Shadow", false, "Priest Shadow"),
		s("Is Fury or Arms better for warrior leveling?", "the leveling guides open Warrior with Arms", true, "Warrior Arms"),
		s("For leveling, is Fury or Arms better?", "the leveling guides open Warrior with Arms", true, "Warrior Arms"),
		s("Which spec levels faster, Fire or Frost?", "the leveling guides open Mage with Frost", true, "Mage Frost"),
		s("Is Enhancement good for leveling a shaman?", "the leveling guides open Shaman with Enhancement", true, "Shaman Enhancement"),
	})
}

// TestOfflineBenchmarkRepZoneLevelBySide: what level a zone is for and which zones a side levels in: the data holds no zone level range, so the line says so and a guide page may be read.
func TestOfflineBenchmarkRepZoneLevelBySide(t *testing.T) {
	z := func(q, game string, want ...string) egCase {
		return egCase{q: q, want: append([]string{rfZoneMark}, want...), guide: 1, game: game, src: rfZoneSrc, data: rfNoZone}
	}
	rfRun(t, "repzone-zones", "Offline leveling zones: level ranges by side", []egCase{
		z("What level range is Elwynn Forest?", "the guides give the Elwynn Forest bracket"),
		z("What level is Duskwood for?", "the guides give the Duskwood bracket"),
		z("What levels is Stranglethorn Vale for?", "the guides give the Stranglethorn Vale bracket"),
		z("What is the level range of the Barrens?", "the guides give the Barrens bracket"),
		z("What is the level range of Ashenvale?", "the guides give the Ashenvale bracket"),
		z("What level is Tanaris for?", "the guides give the Tanaris bracket"),
		z("Which zones should Horde level in at level 30?", "the guides list the Horde zones for the level", rfRouteMark),
		z("Where should an Alliance character level at 45?", "the guides list the Alliance zones for the level"),
		z("Where should Alliance go after Westfall?", "the guides name the next Alliance zone", rfRouteMark),
		z("What zone should an Orc quest in at level 8?", "the guides name the Orc zones for the level", rfRouteMark),
	})
}

// TestOfflineBenchmarkRepZoneControls: a question that is none of these must not get their lines.
func TestOfflineBenchmarkRepZoneControls(t *testing.T) {
	no := func(q, game string, not ...string) egCase {
		return egCase{q: q, not: not, game: game, src: rfQuietSrc}
	}
	rfRun(t, "repzone-controls", "Offline reputation, talent and zone lines: no line for other questions", []egCase{
		no("What does the Tier 2 set bonus do?", "an item set's tier is no talent tier", "Talent tiers:"),
		no("How many talent points does my hunter pet get?", "a pet's talent points are no character rule", "Talent points:"),
		no("What is the best spec for leveling mining?", "a profession is no class spec", "Leveling spec:"),
		no("How many slots does the bank have?", "a bank question: no reputation line", rfRepMark, rfLadderMark),
		no("Where can I buy Refreshing Spring Water?", "a vendor question with no faction: no reputation line", rfRepMark),
		{q: "How many points do I need to get Revered with Stormwind?", want: []string{rfLadderMark}, game: "the ladder answers the points to Revered: no grind route is asked", src: rfLadderSrc},
	})
}
