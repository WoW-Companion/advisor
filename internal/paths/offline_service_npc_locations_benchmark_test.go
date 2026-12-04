package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline service NPC location recheck: where a player finds the innkeeper, the flight master, the stable master, the battlemaster and the nearest repair vendor, asked on arrival in a town, beside
// the dataset (npcs hold a name, a zone and no service flag; no row says who is an innkeeper, a flight master, a stable master, a battlemaster or a repairer) and the game and its guides (Warcraft Wiki
// pages for each service and the Forever town and leveling guides, which place them). What the advisor puts before the model is checked two ways: the facts lines the question gets (they must say the
// dataset holds none, name no NPC from memory and send the model to find_vendor, which reads the player's QuestieDB service flags), and what find_vendor returns for the kind of service in the zone,
// on a small index that stands for a QuestieDB (every NPC in it is a synthetic fixture, named for its service). A difference the dataset's own gap causes is marked "(data)": it is a data finding, not
// the advisor's to fix. A row marked "before" gave the model no way to find the NPC, or the wrong list, before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	snSrcInn    = "dataset: no innkeeper or inn row (npcs hold name and zone, no service flag); game: Warcraft Wiki, Innkeeper; Forever town guides name each town's inn"
	snSrcFlight = "dataset: no flight master, flight path or node row; game: Warcraft Wiki, Flight master and Flight paths; Forever leveling guides name the flight master of each town"
	snSrcStable = "dataset: no stable master row; game: Warcraft Wiki, Stable master; Forever hunter and town guides"
	snSrcBattle = "dataset: no battlemaster row or battleground queue rule; game: Warcraft Wiki, Battlemaster and Battleground; Forever PvP guides"
	snSrcRepair = "dataset: no repair flag, durability or repair vendor row; game: Warcraft Wiki, Repair; every armorer and weaponsmith and many vendors repair"
	snDataNote  = "the dataset has no row for the service NPC or its flag; the player's QuestieDB and the guides hold it"
)

// the questie flag bits of the five services, as the index holds them (a native value is translated into these when the index is built).
const (
	snInnkeeper    = questie.FlagInnkeeper
	snFlightMaster = questie.FlagFlightMaster
	snRepair       = questie.FlagRepair
	snBattlemaster = questie.FlagBattlemaster
	snStablemaster = questie.FlagStablemaster
)

// snIndex stands for a player's QuestieDB: one NPC per service in each town, with a side where the town belongs to one.
func snIndex() *questie.Index {
	towns := []struct {
		ui        int
		zone, sub string
		side      string
		flags     int
	}{
		{1, "Elwynn Forest", "Goldshire", "A", snInnkeeper | snStablemaster},
		{2, "Stormwind City", "", "A", snInnkeeper | snFlightMaster | snStablemaster | snBattlemaster | snRepair},
		{3, "Orgrimmar", "", "H", snInnkeeper | snFlightMaster | snStablemaster | snBattlemaster | snRepair},
		{4, "Ironforge", "", "A", snInnkeeper | snFlightMaster | snRepair},
		{5, "Thunder Bluff", "", "H", snInnkeeper | snFlightMaster | snStablemaster | snRepair},
		{6, "Mulgore", "Bloodhoof Village", "H", snInnkeeper | snStablemaster},
		{7, "The Barrens", "The Crossroads", "H", snInnkeeper | snFlightMaster | snRepair},
		{8, "Westfall", "Sentinel Hill", "A", snInnkeeper | snFlightMaster | snRepair},
		{9, "Duskwood", "Darkshire", "A", snInnkeeper | snFlightMaster | snRepair},
		{10, "Hillsbrad Foothills", "Southshore", "A", snInnkeeper | snFlightMaster | snRepair},
		{11, "Stranglethorn Vale", "Booty Bay", "", snInnkeeper | snFlightMaster | snRepair},
		{12, "Tirisfal Glades", "Brill", "H", snInnkeeper | snRepair},
		{13, "Darkshore", "Auberdine", "A", snInnkeeper | snFlightMaster | snRepair},
		{14, "Elwynn Forest", "Northshire Valley", "A", snRepair},
	}
	ix := &questie.Index{Areas: map[int]questie.Area{}, Npcs: map[int]questie.Entity{}}
	id := 1000
	for _, tw := range towns {
		ix.Areas[tw.ui] = questie.Area{UIMap: tw.ui, Zone: tw.zone, Sub: tw.sub}
		place := cmpOr(tw.sub, tw.zone)
		for _, s := range []struct {
			flag int
			name string
		}{{snInnkeeper, "Innkeeper of " + place}, {snFlightMaster, "Flight Master of " + place}, {snStablemaster, "Stable Master of " + place}, {snBattlemaster, "Battlemaster of " + place}, {snRepair, "Armorer of " + place}} {
			if tw.flags&s.flag == 0 {
				continue
			}
			id++
			ix.Npcs[id] = questie.Entity{Name: s.name, Flags: s.flag, Faction: tw.side, Spawns: []questie.Spawn{{Area: tw.ui, X: 40 + float64(id%10), Y: 50}}}
		}
	}
	return ix
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// snCase is one question: the kind of service and place find_vendor is asked for, the NPC it must name (want, the place it stands in) or must not (not), the facts lines the question must carry,
// and the reference the game and the guides give. before marks a question the advisor answered wrongly before the fix.
type snCase struct {
	q, kind, zone, side string
	want, not           string // the place a found NPC is named for ("Goldshire"), and one that must not be found
	lines               []string
	ref, src            string
	before              bool
	data                bool // the dataset's gap is the cause: the row is a data finding
}

// snFacts is every facts line the advisor adds for the question's service kind.
func snFacts(q string) string { return ask.LimitFacts(q) }

func snRun(t *testing.T, area, title string, cases []snCase) {
	t.Helper()
	ix := snIndex()
	var out []benchRow
	for _, c := range cases {
		facts := snFacts(c.q)
		bad, got := "", ""
		if facts == "" {
			bad = "no facts for the question"
		}
		for _, w := range c.lines {
			if bad == "" && !strings.Contains(facts, w) {
				bad = "facts lack " + w
			}
		}
		if bad == "" && !strings.Contains(facts, "find_vendor") {
			bad = "facts do not send the model to find_vendor"
		}
		if g := ask.GuideLookup(c.q); bad == "" && !g {
			bad = "no guide page may be read"
		}
		if c.kind != "" {
			res := vendors.Search(nil, ix, vendors.Query{Kind: c.kind, Zone: c.zone, Faction: c.side})
			got = fmt.Sprintf("find_vendor(kind %s, zone %s): %s", c.kind, c.zone, strings.ReplaceAll(res.Text, "\n", "; "))
			if bad == "" && c.want != "" {
				named := false
				for _, f := range res.Found {
					named = named || strings.Contains(f.Name, c.want)
				}
				if !named {
					bad = "find_vendor does not name the NPC of " + c.want
				}
			}
			for _, f := range res.Found {
				if bad == "" && c.not != "" && strings.Contains(f.Name, c.not) {
					bad = "find_vendor names " + f.Name
				}
			}
		}
		if got == "" {
			got = ckGot(facts, c.lines)
		}
		row := prRow(c.q, got, c.ref, c.src, c.before, bad)
		if bad != "" && c.data {
			row.result = "differ (data): " + snDataNote
		}
		out = append(out, row)
	}
	finish(t, area, title, out)
}

// ---- innkeepers ----

// TestOfflineBenchmarkServiceInnkeepers: an innkeeper in a town is the QuestieDB's innkeeper flag, not the dataset's (no row), and a hearthstone question still gets the hearthstone line.
func TestOfflineBenchmarkServiceInnkeepers(t *testing.T) {
	inn := func(q, zone, side, want, ref string) snCase {
		return snCase{q: q, kind: "inn", zone: zone, side: side, want: want, lines: []string{"Capital city services:"}, ref: ref, src: snSrcInn, before: true}
	}
	snRun(t, "advice-service-innkeepers", "Offline innkeeper locations", []snCase{
		inn("Where is the innkeeper in Goldshire?", "Goldshire", "Alliance", "Goldshire", "Goldshire has an inn (the Lion's Pride Inn) and an innkeeper"),
		inn("Where is the innkeeper in Stormwind?", "Stormwind City", "Alliance", "Stormwind City", "Stormwind has an inn and an innkeeper in Old Town"),
		inn("Where is the innkeeper in Orgrimmar?", "Orgrimmar", "Horde", "Orgrimmar", "Orgrimmar has an inn and an innkeeper in the Valley of Strength"),
		inn("Where is the inn in Ironforge?", "Ironforge", "Alliance", "Ironforge", "Ironforge has an inn and an innkeeper"),
		inn("Where's the innkeeper in Thunder Bluff?", "Thunder Bluff", "Horde", "Thunder Bluff", "Thunder Bluff has an inn and an innkeeper"),
		inn("What inn is closest to the Crossroads?", "The Barrens", "Horde", "The Crossroads", "the Crossroads has an inn and an innkeeper"),
		inn("Is there an innkeeper in Southshore?", "Hillsbrad Foothills", "Alliance", "Southshore", "Southshore has an inn and an innkeeper"),
		inn("Where is the nearest innkeeper to Sentinel Hill?", "Westfall", "Alliance", "Sentinel Hill", "Sentinel Hill has an inn and an innkeeper"),
		{q: "Where is the innkeeper in Orgrimmar?", kind: "inn", zone: "Orgrimmar", side: "Alliance", not: "Orgrimmar", lines: []string{"Capital city services:"}, src: snSrcInn,
			ref: "an Alliance player is offered no Horde capital innkeeper from the faction filter (the game does let both sides use an inn, the data holds the NPC's side)", before: true},
		{q: "Where should I set my hearthstone in Goldshire?", lines: []string{"Hearthstone:", "find_vendor"}, ref: "the hearthstone binds at the inn; the dataset holds no inn or bind rule", src: snSrcInn, before: true},
	})
}

// ---- flight masters ----

// TestOfflineBenchmarkServiceFlightMasters: a flight master's place is the QuestieDB flag's, which find_vendor reads; which paths are learnable there and how the nodes link is no dataset row.
func TestOfflineBenchmarkServiceFlightMasters(t *testing.T) {
	fm := func(q, zone, side, want, ref string, before bool) snCase {
		return snCase{q: q, kind: "flight", zone: zone, side: side, want: want, lines: []string{"Flight paths:"}, ref: ref, src: snSrcFlight, before: before}
	}
	snRun(t, "advice-service-flight-masters", "Offline flight master locations", []snCase{
		fm("Where is the flight master in Stormwind?", "Stormwind City", "Alliance", "Stormwind City", "Stormwind City has a flight master", true),
		fm("Where is the flight master in Orgrimmar?", "Orgrimmar", "Horde", "Orgrimmar", "Orgrimmar has a flight master (wind rider)", true),
		fm("Where is the flight master in Ironforge?", "Ironforge", "Alliance", "Ironforge", "Ironforge has a flight master (gryphon)", true),
		fm("Where is the flight master in Westfall?", "Westfall", "Alliance", "Sentinel Hill", "Westfall's flight master is at Sentinel Hill", true),
		fm("Where is the nearest flight master in Duskwood?", "Duskwood", "Alliance", "Darkshire", "Duskwood's flight master is at Darkshire", true),
		fm("Which flight paths can I learn at Sentinel Hill?", "Westfall", "Alliance", "Sentinel Hill", "the flight master at Sentinel Hill teaches Sentinel Hill's path; which nodes it links to is no dataset row", true),
		fm("What flight paths can I learn in Booty Bay?", "Stranglethorn Vale", "Horde", "Booty Bay", "the flight master at Booty Bay teaches its path; the links are no dataset row", true),
		fm("Where do I get the flight path in the Crossroads?", "The Barrens", "Horde", "The Crossroads", "the Crossroads' flight master teaches the path there", true),
		{q: "Where is the flight master in Orgrimmar?", kind: "flight", zone: "Orgrimmar", side: "Alliance", not: "Orgrimmar", lines: []string{"Flight paths:"}, src: snSrcFlight,
			ref: "an Alliance player is offered no Horde flight master", before: true},
	})
}

// ---- stable masters ----

// TestOfflineBenchmarkServiceStableMasters: a stable master is a QuestieDB flag; the dataset holds no row, so the capital line must not tell the model to name none.
func TestOfflineBenchmarkServiceStableMasters(t *testing.T) {
	st := func(q, zone, side, want, ref string) snCase {
		return snCase{q: q, kind: "stable", zone: zone, side: side, want: want, lines: []string{"Capital city services:"}, ref: ref, src: snSrcStable, before: true}
	}
	snRun(t, "advice-service-stable-masters", "Offline stable master locations", []snCase{
		st("Where is the stable master in Orgrimmar?", "Orgrimmar", "Horde", "Orgrimmar", "Orgrimmar has a stable master"),
		st("Where is the stable master in Stormwind?", "Stormwind City", "Alliance", "Stormwind City", "Stormwind has a stable master"),
		st("Where do I find a stable master in Mulgore?", "Mulgore", "Horde", "Bloodhoof Village", "Bloodhoof Village has a stable master"),
		st("Where is the stable master in Elwynn Forest?", "Elwynn Forest", "Alliance", "Goldshire", "Goldshire has a stable master"),
		st("Is there a stable master in Thunder Bluff?", "Thunder Bluff", "Horde", "Thunder Bluff", "Thunder Bluff has a stable master"),
	})
}

// ---- battlemasters ----

// TestOfflineBenchmarkServiceBattlemasters: a battlemaster stands in a capital; the battleground facts name no entry level, queue rule or battlemaster from memory and send the model to find_vendor.
func TestOfflineBenchmarkServiceBattlemasters(t *testing.T) {
	bm := func(q, zone, side, want, ref string) snCase {
		return snCase{q: q, kind: "battlemaster", zone: zone, side: side, want: want, lines: []string{"Battlegrounds:"}, ref: ref, src: snSrcBattle, before: true}
	}
	snRun(t, "advice-service-battlemasters", "Offline battlemaster locations", []snCase{
		bm("Where is the battlemaster in Orgrimmar?", "Orgrimmar", "Horde", "Orgrimmar", "Orgrimmar has battlemasters for each battleground"),
		bm("Where is the Alterac Valley battlemaster for Alliance?", "Stormwind City", "Alliance", "Stormwind City", "an Alliance Alterac Valley battlemaster stands in a capital such as Stormwind"),
		bm("Where do I queue for Warsong Gulch as Horde?", "Orgrimmar", "Horde", "Orgrimmar", "the Warsong Gulch battlemaster stands in Orgrimmar for the Horde"),
		bm("Where do I sign up for Arathi Basin in Stormwind?", "Stormwind City", "Alliance", "Stormwind City", "the Arathi Basin battlemaster stands in Stormwind"),
		{q: "Where is the battlemaster in Stormwind?", kind: "battlemaster", zone: "Stormwind City", side: "Horde", not: "Stormwind", lines: []string{"Battlegrounds:"}, src: snSrcBattle,
			ref: "a Horde player is offered no Alliance battlemaster", before: true},
	})
}

// ---- repair vendors ----

// TestOfflineBenchmarkServiceRepairVendors: the nearest repair vendor in a zone is the QuestieDB's repair flag; the repair line names no vendor from memory and sends the model to find_vendor.
func TestOfflineBenchmarkServiceRepairVendors(t *testing.T) {
	rp := func(q, zone, side, want, ref string) snCase {
		return snCase{q: q, kind: "repair", zone: zone, side: side, want: want, lines: []string{"Repair and durability:"}, ref: ref, src: snSrcRepair, before: true}
	}
	snRun(t, "advice-service-repair-vendors", "Offline repair vendor locations", []snCase{
		rp("Where is the nearest repair vendor in Elwynn Forest?", "Elwynn Forest", "Alliance", "Northshire Valley", "a repair vendor stands in Northshire and Goldshire; the dataset holds no repair flag"),
		rp("Where is the nearest repair vendor in the Barrens?", "The Barrens", "Horde", "The Crossroads", "the Crossroads has a repair vendor"),
		rp("Where can I repair in Westfall as Alliance?", "Westfall", "Alliance", "Sentinel Hill", "Sentinel Hill has a repair vendor"),
		rp("Where can I repair my gear in Orgrimmar?", "Orgrimmar", "Horde", "Orgrimmar", "Orgrimmar has armorers who repair"),
		rp("Where is an armorer in Darkshore?", "Darkshore", "Alliance", "Auberdine", "Auberdine has a repair vendor"),
		rp("Who repairs in Tirisfal Glades?", "Tirisfal Glades", "Horde", "Brill", "Brill has a repair vendor"),
		{q: "Where can I repair in Westfall as Horde?", kind: "repair", zone: "Westfall", side: "Horde", not: "Sentinel Hill", lines: []string{"Repair and durability:"}, src: snSrcRepair,
			ref: "a Horde player is offered no Alliance-only repair vendor", before: true},
	})
}
