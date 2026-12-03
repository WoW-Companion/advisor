package paths_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/brief"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline zone level, faction suitability, experience per level, rested XP, durability and repair, Auction House and mail benchmark: what the advisor puts in front of the model when a
// player asks what level a zone is for and which side may level there, how much experience a level needs, how rested XP builds and what it gives, how an item is repaired and what durability
// does, and what the Auction House and the post charge and allow, beside the dataset's rows and the game's own rules (the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite),
// with no network. The dataset holds a dungeon's or raid's level range and entrance zone (instances: the client's tuning, else a curated typical range) and each creature's level and zone, and
// no zone level range, zone side, experience table, rested XP rule, durability or repair row and no Auction House or mail rule: a case it cannot answer checks that the advisor says so, names no
// figure from memory and lets the model read a guide page (ask.GuideLookup). The character's own XP bar and rested XP come from its capture (the Progress line). A row marked "before" gave the
// model nothing, the wrong line or no guide to read before the fix. A difference the dataset's own gap causes is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	zrZoneSrc   = "dataset: no zone level range or bracket (ui_maps has no level column); creatures (npcs) hold a level and a zone; game: each zone has a level range (Forever guides' leveling pages, Warcraft Wiki zone pages)"
	zrSideSrc   = "dataset: no zone side, contested or hostile flag (ui_maps has no faction column); game: a zone belongs to a side, is contested or is neutral (Forever guides, Warcraft Wiki zone pages)"
	zrDungSrc   = "dataset instances (min_level, max_level, entrance_zone_name; level_source curated)"
	zrXPSrc     = "dataset: no experience table (no XP per level, total or per kill); the capture holds the character's own XP bar; game: the XP a level needs rises with the level (Warcraft Wiki, Experience point)"
	zrRestedSrc = "dataset: no rested XP rule; the capture holds the character's rested XP in points; game: rested XP builds while logged out, faster in an inn or a city, and doubles kill XP until spent (Warcraft Wiki, Rest)"
	zrRepairSrc = "dataset: no durability, repair price or repair vendor row (items hold no durability column); the capture holds the durability of worn items; game: a repair costs gold by item level and quality and is done at a vendor who repairs (Warcraft Wiki, Durability)"
	zrAuctSrc   = "dataset: no Auction House price, deposit, cut, duration, listing limit or faction rule (items hold binding and quality only); game: the house takes a deposit and a cut, runs listings for set hours (Warcraft Wiki, Auction House)"
	zrMailSrc   = "dataset: no mail rule (items per mail, postage, cash on delivery, how long a mail is kept); game: the post carries items and gold between a player's characters and friends (Warcraft Wiki, Mail)"
	zrQuietSrc  = "no such question: the line must not be added"
)

const (
	zrZoneLine   = "Zone levels:"
	zrSideLine   = "Zone territory:"
	zrXPLine     = "Experience per level:"
	zrRestedLine = "Rested XP:"
	zrRepairLine = "Repair and durability:"
	zrGoldLine   = "Gold and fees:"
	zrDeathLine  = "Death and resurrection:"
	zrAuctLine   = "Auction House:"
	zrMailLine   = "Mail:"
)

type zrCase struct {
	q         string
	char      *character.Character // when set, the facts are the brief of this capture, not the limit facts
	inst      string               // the dungeon or raid the question names: its facts are the dataset's row
	want, not []string             // markers the facts must carry, and must not
	guide     bool                 // a guide page may be read for the question
	game, src string
	data      string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one or the guide lookup was off
}

// zrFacts is every line the advisor adds for the question that this benchmark is about: the limit facts, the capture's brief where the case holds one and the instance facts where it names one.
func zrFacts(t *testing.T, tc zrCase) string {
	t.Helper()
	if tc.char != nil {
		return brief.Character(*tc.char, character.Client{}, time.Unix(1_700_000_000, 0)) + "\n" + ask.LimitFacts(tc.q)
	}
	facts := ask.LimitFacts(tc.q)
	if tc.inst != "" {
		cl, txt, p := ieGround(t, ieChar(60), tc.q)
		if p == nil || cl.Subject != tc.inst {
			t.Errorf("%q: the instance facts name %q (%v), want %q", tc.q, cl.Subject, p != nil, tc.inst)
		}
		facts += "\n" + txt
	}
	return facts
}

// zrRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func zrRun(t *testing.T, area, title string, cases []zrCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := zrFacts(t, tc)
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

// TestOfflineBenchmarkZoneLevelRanges: what level a zone is for, in the words a player uses: the data holds no zone range, so the advisor says so, names no range of its own and lets the model read a guide page.
func TestOfflineBenchmarkZoneLevelRanges(t *testing.T) {
	const noRange = "dataset has no zone level range"
	zrRun(t, "zone-level-ranges", "Offline zone levels: the data holds no zone range, so the advisor says so and offers the guides", []zrCase{
		{q: "What level range is Elwynn Forest?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Elwynn Forest is for levels 1 to 10", src: zrZoneSrc},
		{q: "What level is Westfall for?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Westfall is for levels 10 to 20", src: zrZoneSrc},
		{q: "What levels is the Barrens good for?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "the Barrens is for levels 10 to 25", src: zrZoneSrc},
		{q: "What is the level bracket for Duskwood?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Duskwood is for levels 18 to 30", src: zrZoneSrc},
		{q: "Is Stranglethorn Vale too high for a level 30?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Stranglethorn Vale is for levels 30 to 45", src: zrZoneSrc},
		{q: "What zones are level 40 to 50?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Tanaris, the Hinterlands and Feralas are for the 40s", src: zrZoneSrc},
		{q: "Is Tanaris a good zone for level 45?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Tanaris is for levels 40 to 50", src: zrZoneSrc},
		{q: "What level should I be for Desolace?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Desolace is for levels 30 to 40", src: zrZoneSrc},
		{q: "What level do monsters in Hillsbrad Foothills have?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Hillsbrad Foothills is for levels 20 to 30", src: zrZoneSrc},
		{q: "Which zone should a level 20 Horde go to?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "Ashenvale or the Barrens for a level 20 Horde", src: zrZoneSrc},
		{q: "What is the highest level zone in Eastern Kingdoms?", want: []string{zrZoneLine}, guide: true, data: noRange, game: "the Eastern Plaguelands is for levels 53 to 60", src: zrZoneSrc},
		{q: "How do I get to Westfall from Stormwind?", not: []string{zrZoneLine}, game: "a route question is no zone level question", src: zrQuietSrc},
		{q: "What quests are there in Elwynn Forest?", not: []string{zrZoneLine}, game: "a quest list is no zone level question", src: zrQuietSrc},
	})
}

// TestOfflineBenchmarkZoneSideSuitability: which side holds a zone, and whether a side may quest or level there: the data holds no zone side, so the advisor says so, calls no zone Horde, Alliance or contested from memory and lets the model read a guide page.
func TestOfflineBenchmarkZoneSideSuitability(t *testing.T) {
	const noSide = "dataset has no zone side or contested flag"
	zrRun(t, "zone-side-suitability", "Offline zone side: the data holds none, so the advisor says so and offers the guides", []zrCase{
		{q: "Is Redridge Mountains Alliance or Horde?", want: []string{zrSideLine}, guide: true, game: "Redridge Mountains is an Alliance zone", src: zrSideSrc, before: true},
		{q: "Can a Horde quest in Ashenvale at 25?", want: []string{zrSideLine}, guide: true, game: "Ashenvale is contested, with Horde quests at Splintertree Post and Zoram'gar", src: zrSideSrc, before: true},
		{q: "Can the Alliance level in Silithus?", want: []string{zrSideLine}, guide: true, game: "Silithus is contested with quests for both sides", src: zrSideSrc, before: true},
		{q: "Is it safe for Alliance to go to Hillsbrad?", want: []string{zrSideLine}, guide: true, game: "Hillsbrad Foothills is contested with a town of each side", src: zrSideSrc, before: true},
		{q: "Should a Horde player quest in Redridge?", want: []string{zrSideLine}, guide: true, game: "an Alliance zone: Horde players are attacked by its guards", src: zrSideSrc, before: true},
		{q: "Is Duskwood a Horde zone?", want: []string{zrSideLine}, guide: true, game: "Duskwood is an Alliance-leaning zone", src: zrSideSrc, before: true},
		{q: "Is Stranglethorn Vale contested?", want: []string{zrSideLine}, guide: true, game: "Stranglethorn Vale is contested", src: zrSideSrc, before: true},
		{q: "Which zone has quests for the Alliance at level 12?", not: []string{zrSideLine}, guide: true, game: "a level question holds no zone side: it gets the zone level line", src: zrQuietSrc},
		{q: "Should I pick Alliance or Horde?", not: []string{zrSideLine}, game: "a faction choice names no zone", src: zrQuietSrc},
	})
}

// TestOfflineBenchmarkZoneEntranceLevels: the level range and entrance zone of a dungeon or raid is the dataset's own row: the advisor quotes it unchanged.
func TestOfflineBenchmarkZoneEntranceLevels(t *testing.T) {
	zrRun(t, "zone-dungeon-levels", "Offline zone levels: a dungeon's level range and entrance zone are the dataset's row", []zrCase{
		{q: "What level range is the Deadmines for?", inst: "Deadmines", want: []string{"Deadmines (about levels 15–25; entrance in Westfall"}, game: "dataset instances: min 15, max 25, Westfall", src: zrDungSrc},
		{q: "What level should I be for Wailing Caverns?", inst: "Wailing Caverns", want: []string{"Wailing Caverns (about levels 15–25; entrance in The Barrens"}, game: "dataset instances: min 15, max 25, The Barrens", src: zrDungSrc},
		{q: "What level is Maraudon?", inst: "Maraudon", want: []string{"Maraudon (about levels 40–52; entrance in Desolace"}, game: "dataset instances: min 40, max 52, Desolace", src: zrDungSrc},
	})
}

// TestOfflineBenchmarkExperiencePerLevel: how much experience a level needs, a total, a kill or the time a level takes, in the words a player uses: the data holds no experience table, so the advisor says so, quotes the character's own XP bar when it has one and gives no figure of its own.
func TestOfflineBenchmarkExperiencePerLevel(t *testing.T) {
	const noXP = "dataset has no experience table"
	zrRun(t, "xp-per-level", "Offline experience per level: the data holds no table, so the advisor says so and offers the guides", []zrCase{
		{q: "How much XP do I need for level 20?", want: []string{zrXPLine}, guide: true, data: noXP, game: "the XP bar for level 19 to 20 is a set number of points", src: zrXPSrc, before: true},
		{q: "How much experience to reach level 60?", want: []string{zrXPLine}, guide: true, data: noXP, game: "the total from 1 to 60 is a set number of points", src: zrXPSrc, before: true},
		{q: "What is the XP needed per level?", want: []string{zrXPLine}, guide: true, game: "the XP a level needs rises with the level", src: zrXPSrc, before: true},
		{q: "How much XP does it take to go from 59 to 60?", want: []string{zrXPLine}, guide: true, data: noXP, game: "level 59 to 60 is the largest bar of the 1 to 60 climb", src: zrXPSrc, before: true},
		{q: "How many XP points are required for level 10?", want: []string{zrXPLine}, guide: true, data: noXP, game: "the points a level needs rise with the level", src: zrXPSrc, before: true},
		{q: "Is the experience for level 40 higher than level 30?", want: []string{zrXPLine}, guide: true, game: "yes: the XP a level needs rises with the level", src: zrXPSrc, before: true},
		{q: "How much total XP to hit level 60?", want: []string{zrXPLine}, guide: true, data: noXP, game: "a set total of points from level 1", src: zrXPSrc, before: true},
		{q: "What is the XP bar for level 25?", want: []string{zrXPLine}, guide: true, data: noXP, game: "the bar for level 25 is a set number of points", src: zrXPSrc, before: true},
		{q: "How long does it take to level from 1 to 60?", want: []string{zrXPLine}, guide: true, data: noXP, game: "the time depends on the route and the player; no rule", src: zrXPSrc, before: true},
		{q: "How much XP per kill at level 30?", want: []string{zrXPLine}, guide: true, data: noXP, game: "a kill gives XP by the creature's level against the player's", src: zrXPSrc, before: true},
		{q: "How much XP does this quest give?", not: []string{zrXPLine}, guide: true, game: "a quest's XP is the quest line's, not the level table's: it gets the quest XP line, and a guide page may be read for it", src: zrQuietSrc},
		{q: "Which quests should I do for XP?", not: []string{zrXPLine}, game: "a quest choice names no XP table", src: zrQuietSrc},
		{q: "How much XP is my next level?", char: zrCapture(1200, 8000, 3000), want: []string{"XP 1200/8000"}, not: []string{"XP not captured"}, guide: true, game: "the capture holds the bar: 1200 of 8000", src: zrXPSrc, before: true},
		{q: "How much XP do I need for the next level?", char: zrNoXPCapture(), want: []string{"XP not captured"}, guide: true, game: "the capture holds no XP bar: the advisor says so", src: zrXPSrc, before: true},
	})
}

// zrCapture is a level 30 priest with an XP bar and rested XP in points.
func zrCapture(xp, xpMax, rested int) *character.Character {
	c := ieChar(30)
	c.Name, c.Class = "Xptest", "PRIEST"
	c.XP, c.XPMax, c.RestedXP = &xp, &xpMax, &rested
	return &c
}

// zrNoXPCapture is a level 30 priest whose capture holds no XP bar and no rested XP.
func zrNoXPCapture() *character.Character {
	c := ieChar(30)
	c.Name, c.Class = "Xptest", "PRIEST"
	return &c
}

// TestOfflineBenchmarkRestedXPRules: how rested XP builds, what it gives, its cap and where it builds, in the words a player uses: the data holds no rule, so the advisor says so, quotes the character's own rested XP in points and lets the model read a guide page.
func TestOfflineBenchmarkRestedXPRules(t *testing.T) {
	const noRule = "dataset has no rested XP rule"
	zrRun(t, "rested-xp-rules", "Offline rested XP: the data holds no rule, so the advisor says so and offers the guides", []zrCase{
		{q: "How do I get rested XP?", want: []string{zrRestedLine}, guide: true, data: noRule, game: "rested XP builds while the character is logged out, fastest in an inn or a capital city", src: zrRestedSrc, before: true},
		{q: "How much rested XP do I get per hour at an inn?", want: []string{zrRestedLine}, guide: true, data: noRule, game: "a rate per hour: higher in an inn than in the wild", src: zrRestedSrc, before: true},
		{q: "What is the rested XP bonus?", want: []string{zrRestedLine}, guide: true, data: noRule, game: "kill XP is doubled while rested XP lasts", src: zrRestedSrc, before: true},
		{q: "How many hours until I am fully rested?", want: []string{zrRestedLine}, guide: true, data: noRule, game: "the pool fills at a set rate to its cap", src: zrRestedSrc, before: true},
		{q: "Do I earn rested XP while logged out in a city?", want: []string{zrRestedLine}, guide: true, game: "yes: a city or an inn builds it faster", src: zrRestedSrc, before: true},
		{q: "Does rested XP apply to quests?", want: []string{zrRestedLine}, guide: true, game: "the bonus applies to kill XP only", src: zrRestedSrc, before: true},
		{q: "Does rested XP apply to gathering?", want: []string{zrRestedLine}, guide: true, game: "the bonus applies to kill XP only", src: zrRestedSrc, before: true},
		{q: "How much rested XP can I accumulate?", want: []string{zrRestedLine}, guide: true, data: noRule, game: "the pool has a cap of a set number of levels' worth", src: zrRestedSrc, before: true},
		{q: "Does rested XP build outside an inn?", want: []string{zrRestedLine}, guide: true, game: "yes, at a slower rate", src: zrRestedSrc, before: true},
		{q: "How much rested XP do I have?", char: zrCapture(1200, 8000, 3000), want: []string{"rested 3000 XP", zrRestedLine}, not: []string{"rested XP not captured"}, guide: true, game: "the capture holds 3000 points of rested XP, in points not a percentage", src: zrRestedSrc, before: true},
		{q: "How much rested XP do I have?", char: zrNoXPCapture(), want: []string{"rested XP not captured", zrRestedLine}, guide: true, game: "the capture holds no rested XP: the advisor says so", src: zrRestedSrc, before: true},
		{q: "Should I rest at the inn before the dungeon?", not: []string{zrRestedLine}, game: "no XP question", src: zrQuietSrc},
	})
}

// TestOfflineBenchmarkDurabilityRepair: what a repair costs and how it is done, where, what a broken item does and what durability is lost by dying: the data holds no durability or repair row, so the advisor says so, gives no figure and lets the model read a guide page.
func TestOfflineBenchmarkDurabilityRepair(t *testing.T) {
	const noRepair = "dataset has no durability or repair row"
	zrRun(t, "durability-repair", "Offline durability and repair: the data holds none, so the advisor says so and offers the guides", []zrCase{
		{q: "How much does it cost to repair my gear?", want: []string{zrGoldLine}, guide: true, data: noRepair, game: "a repair costs gold by the item's level and quality", src: zrRepairSrc, before: true},
		{q: "What is the repair cost at level 60?", want: []string{zrGoldLine}, guide: true, data: noRepair, game: "a full set at 60 costs gold by the item levels", src: zrRepairSrc, before: true},
		{q: "How much does repairing a full set cost?", want: []string{zrGoldLine}, guide: true, data: noRepair, game: "the sum of each item's repair price", src: zrRepairSrc, before: true},
		{q: "Does repair cost go down with reputation?", want: []string{zrGoldLine}, guide: true, game: "a standing with the vendor's faction lowers the price", src: zrRepairSrc, before: true},
		{q: "How do I repair armor?", want: []string{zrRepairLine}, guide: true, game: "talk to a vendor who repairs and choose repair", src: zrRepairSrc, before: true},
		{q: "Where can I repair my gear?", want: []string{zrRepairLine}, guide: true, game: "armorers, weaponsmiths and most town vendors repair", src: zrRepairSrc, before: true},
		{q: "Does a broken weapon still work?", want: []string{zrRepairLine}, guide: true, game: "a broken item gives no stats until repaired", src: zrRepairSrc, before: true},
		{q: "Can I repair at any vendor?", want: []string{zrRepairLine}, guide: true, game: "only a vendor whose window shows a repair button", src: zrRepairSrc, before: true},
		{q: "What happens when durability reaches zero?", want: []string{zrRepairLine}, guide: true, game: "the item breaks and gives no stats until repaired", src: zrRepairSrc, before: true},
		{q: "Is repair free in a city?", want: []string{zrRepairLine}, guide: true, game: "no: a repair costs gold anywhere", src: zrRepairSrc, before: true},
		{q: "How much durability do I lose when I die?", want: []string{zrDeathLine}, not: []string{zrRepairLine}, guide: true, data: noRepair, game: "a death costs a share of every worn item's durability", src: zrRepairSrc},
		{q: "How much durability is lost on death?", want: []string{zrDeathLine}, not: []string{zrRepairLine}, guide: true, data: noRepair, game: "a death costs a share of every worn item's durability", src: zrRepairSrc},
		{q: "Which armor type is best for a priest?", not: []string{zrRepairLine, zrGoldLine}, game: "an armor choice names no repair", src: zrQuietSrc},
	})
}

// TestOfflineBenchmarkAuctionHouseRules: what the Auction House charges and allows, in the words a player uses: the data holds no rule, so the advisor says so, names no price, fee or hours and lets the model read a guide page.
func TestOfflineBenchmarkAuctionHouseRules(t *testing.T) {
	const noRule = "dataset has no Auction House rule"
	zrRun(t, "auction-house-rules", "Offline Auction House: the data holds no rule, so the advisor says so and offers the guides", []zrCase{
		{q: "How much is the Auction House cut?", want: []string{zrAuctLine}, guide: true, data: noRule, game: "the house takes a cut of the sale price", src: zrAuctSrc, before: true},
		{q: "What is the Auction House deposit?", want: []string{zrAuctLine}, guide: true, data: noRule, game: "a deposit by the item's vendor price and the listing time", src: zrAuctSrc, before: true},
		{q: "How long can an auction run?", want: []string{zrAuctLine}, guide: true, data: noRule, game: "a listing runs 12, 24 or 48 hours", src: zrAuctSrc, before: true},
		{q: "What are the auction durations?", want: []string{zrAuctLine}, guide: true, data: noRule, game: "a listing runs 12, 24 or 48 hours", src: zrAuctSrc, before: true},
		{q: "How many auctions can I post at once?", want: []string{zrAuctLine}, guide: true, data: noRule, game: "a cap on the listings a character holds", src: zrAuctSrc, before: true},
		{q: "How much does the AH take?", want: []string{zrAuctLine}, guide: true, data: noRule, game: "a cut of the sale and a deposit", src: zrAuctSrc, before: true},
		{q: "Is the deposit refunded if the auction expires?", want: []string{zrAuctLine}, guide: true, game: "the deposit is returned when the item sells and lost when it expires", src: zrAuctSrc, before: true},
		{q: "What is the buyout fee?", want: []string{zrAuctLine}, guide: true, data: noRule, game: "a buyout ends the auction at the seller's price, with the same cut", src: zrAuctSrc, before: true},
		{q: "How do I bid on an auction?", want: []string{zrAuctLine}, guide: true, game: "open the house, pick a listing and bid or buy it out", src: zrAuctSrc, before: true},
		{q: "Can the Horde and Alliance share the auction house?", want: []string{zrAuctLine}, guide: true, game: "the neutral houses are shared; a capital's house is its side's", src: zrAuctSrc, before: true},
		{q: "Can I buy from the AH at Booty Bay?", want: []string{zrAuctLine}, guide: true, game: "Booty Bay's house is neutral and open to both sides, with a higher cut", src: zrAuctSrc, before: true},
		{q: "Can I sell bind on pickup items on the auction house?", want: []string{zrAuctLine}, guide: true, game: "a soulbound item cannot be listed", src: zrAuctSrc, before: true},
		{q: "Is the Auction House worth using for Linen Cloth?", want: []string{zrAuctLine}, guide: true, game: "the price is the market's; the data holds none", src: zrAuctSrc, before: true},
		{q: "What is the vendor price of Linen Cloth?", not: []string{zrAuctLine}, game: "a vendor price is the item row's", src: zrQuietSrc},
	})
}

// TestOfflineBenchmarkMailRules: what the post charges, carries and keeps: the data holds no mail rule, so the advisor says so, names no figure and lets the model read a guide page.
func TestOfflineBenchmarkMailRules(t *testing.T) {
	const noRule = "dataset has no mail rule"
	zrRun(t, "mail-rules", "Offline mail: the data holds no rule, so the advisor says so and offers the guides", []zrCase{
		{q: "Can I mail an item to another character?", want: []string{zrMailLine}, guide: true, game: "yes: a mail carries items between a player's characters", src: zrMailSrc, before: true},
		{q: "How long does mail stay in the mailbox?", want: []string{zrMailLine}, guide: true, data: noRule, game: "a mail is kept for a set number of days", src: zrMailSrc, before: true},
		{q: "How many items can be attached to a mail?", want: []string{zrMailLine}, guide: true, data: noRule, game: "a mail holds a set number of attachments", src: zrMailSrc, before: true},
		{q: "What is cash on delivery?", want: []string{zrMailLine}, guide: true, game: "the receiver pays the sender's price to take the items", src: zrMailSrc, before: true},
		{q: "Can I mail a soulbound item?", want: []string{zrMailLine}, guide: true, game: "a soulbound item cannot be mailed", src: zrMailSrc, before: true},
		{q: "Does postage cost gold?", want: []string{zrMailLine}, guide: true, data: noRule, game: "a mail with no attachment costs a small postage", src: zrMailSrc, before: true},
		{q: "Is mail armor good for a hunter?", not: []string{zrMailLine}, game: "mail is an armor type, no post", src: zrQuietSrc},
	})
}

// TestOfflineBenchmarkSetsUpDataset: the snapshot the instance cases read holds the three dungeons the benchmark names, with the level range and entrance zone it quotes.
func TestOfflineBenchmarkSetsUpDataset(t *testing.T) {
	for _, tc := range []struct {
		name     string
		lo, hi   int64
		entrance string
	}{{"Deadmines", 15, 25, "Westfall"}, {"Wailing Caverns", 15, 25, "The Barrens"}, {"Maraudon", 40, 52, "Desolace"}} {
		rows, err := gateStore().Filter("instances", store.Range{Column: "name", Min: tc.name, Max: tc.name})
		if err != nil || len(rows) != 1 {
			t.Fatalf("%s: %d rows (%v)", tc.name, len(rows), err)
		}
		r := rows[0]
		if num(r["min_level"]) != tc.lo || num(r["max_level"]) != tc.hi || text(r["entrance_zone_name"]) != tc.entrance {
			t.Errorf("%s: dataset row is %v-%v in %v, benchmark quotes %d-%d in %s", tc.name, r["min_level"], r["max_level"], r["entrance_zone_name"], tc.lo, tc.hi, tc.entrance)
		}
	}
}
