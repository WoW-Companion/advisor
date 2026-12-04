package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline level 20-60 benchmark: what the advisor puts in front of the model when a player asks which zone to level in at a level, where one zone hands off to the next, in what order a zone's quests are
// done, when to run a leveling dungeon and which one, how to get between zones (flight paths, boats, zeppelins, the Dark Portal) and what to prepare at level 60 (riding, attunements and keys, resistance gear,
// consumables), for both sides, beside the dataset's rows (instances, quest_lines, ui_maps) and the Forever leveling guides, with no network and no browser. The dataset holds no zone level range, no leveling
// route or zone order, no quest prerequisite, no flight path, no transport row, no riding skill, no attunement and no resistance or consumable effect, so a question about one must carry the line that says so, give no
// figure, and offer the guide; a dungeon question is answered from the instances rows. The guides were not read for this benchmark (no browser): where they hold the answer the reference says "the guide gives it".
// A row marked "before" gave the model the wrong line, an extra line or none before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	zpZoneSrc  = "dataset ui_maps (no level column), quests_observed (level, side), npcs (level, zone): no zone level range; the Forever leveling guides give the bracket of each zone"
	zpHandSrc  = "dataset: no leveling route or zone order for a side (docs/schema.md lists none); the Forever leveling guides (Icy Veins, Wowhead) give each zone's hand-off"
	zpOrderSrc = "dataset quest_lines (three lines in all: To Have Loved and Lost, Toxic Soil, PvP Season Journey), no prerequisite or follow-up column; the guides give a zone's quest order"
	zpDungSrc  = "dataset instances (min_level, max_level, entrance_zone_name, max_players; a dungeon fits from its minimum to three levels past its maximum); Wowhead Classic dungeon level list"
	zpTravSrc  = "game transport network (Warcraft Wiki: Zeppelin, Boat, Flight master pages) beside the advisor's hand-written transport table; dataset: no boat, zeppelin or flight row"
	zpFlySrc   = "dataset: no flight path, flight master or flight node row (docs/schema.md lists none); the guides list the nodes and the order to learn them"
	zpRideSrc  = "dataset: no riding skill, riding trainer, cost or mount vendor row; items hold a mount's required level and binding; the guides: riding and mounts"
	zpKeySrc   = "dataset instances (level range, group size, entrance zone); no key, attunement or entry quest row; the guides: attunement and key quests"
	zpResSrc   = "dataset items (stat types 51-56 resistances); no resistance target, boss resistance or set marked for resistance; the guides: resistance gear and fight targets"
	zpConsSrc  = "dataset items (required level, binding, vendor price); no consumable effect or raid consumable list; the guides: consumables for raiding"
	zpPrepSrc  = "dataset: no level-cap checklist (no riding, attunement, resistance, consumable, gold target or profession advice row); the guides give the level 60 checklist"
	zpNoneSrc  = "not a zone, hand-off or level-cap preparation question: the line must not appear"
)

const (
	zpZone   = "Zone levels:"
	zpRoute  = "Leveling route:"
	zpPrereq = "Quest prerequisites, follow-ups and breadcrumbs:"
	zpFly    = "Flight paths:"
	zpRide   = "Riding and mounts:"
	zpKey    = "Dungeon keys and attunements:"
	zpBoss   = "Boss abilities and strategy:"
	zpResist = "Resistance gear"
	zpCons   = "Consumables ("
	zpRaid   = "Raid consumables:"
	zpTrans  = "Transport routes ("
	zpPrep   = "Level 60 preparation:"
	zpCity   = "Capital city services:"
	zpQuest  = "quest prerequisites"
)

// zpCase is one question: the lines its facts must carry and must not, the words the carried lines must hold, whether a guide lookup is offered, and whether it gave the model the wrong line before the fix.
type zpCase struct {
	q      string
	side   string // the character's side; Horde when empty
	level  int    // the character's level; 45 when 0
	want   []string
	not    []string
	has    []string
	guide  bool
	before bool
	ref    string
}

// zpFacts is every line of the facts the advisor adds for these kinds of question, in the order the ask path adds them.
func zpFacts(c zpCase) string {
	side, level := c.side, c.level
	if side == "" {
		side = "Horde"
	}
	if level == 0 {
		level = 45
	}
	ch := tsChar(side, level)
	ds := tsStore()
	var parts []string
	for _, f := range []string{ask.LimitFacts(c.q), ask.TransportListFacts(c.q), ask.ResistanceGearFacts(ch, ds, c.q), ask.ConsumableFacts(ds, c.q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// zpPart is the i-th of n roughly equal slices of the cases: a test holds a few questions so each stays within the per-test cap.
func zpPart(cases []zpCase, i, n int) []zpCase {
	size := (len(cases) + n - 1) / n
	lo := min(i*size, len(cases))
	return cases[lo:min(lo+size, len(cases))]
}

// zpRun checks every case: the marked lines, the figure-free no-data lines, the words they must hold, the lines they must not carry and the guide lookup.
func zpRun(t *testing.T, area, title, src string, cases []zpCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := zpFacts(c)
		bad := ""
		for _, w := range c.want {
			line := zdLine(facts, w)
			switch {
			case line == "":
				bad = "no " + strings.TrimRight(w, ":( ") + " line"
			case w != zpTrans && w != zpPrep && !strings.Contains(line, "Say so"):
				bad = "the " + strings.TrimRight(w, ":( ") + " line does not tell the model to say the data holds none"
			case (w == zpZone || w == zpRoute) && evDigit.MatchString(strings.ReplaceAll(line, "ui_maps", "")):
				bad = "the " + strings.TrimRight(w, ":( ") + " line states a figure"
			}
			if bad != "" {
				break
			}
		}
		for _, n := range c.not {
			if bad == "" && zdLine(facts, n) != "" {
				bad = "wrongly has the " + strings.TrimRight(n, ":( ") + " line"
			}
		}
		for _, h := range c.has {
			if bad == "" && !strings.Contains(facts, h) {
				bad = "the facts do not hold " + fmt.Sprintf("%q", h)
			}
		}
		if bad == "" && c.guide && !ask.GuideLookup(c.q) {
			bad = "no guide lookup is offered"
		}
		got := "no zone, hand-off, route or preparation line"
		if len(c.want) > 0 {
			var parts []string
			for _, w := range c.want {
				if l := zdLine(facts, w); l != "" {
					if len(l) > 70 {
						l = l[:70] + "…"
					}
					parts = append(parts, l)
				}
			}
			got = strings.Join(parts, " ; ")
		} else if len(c.not) > 0 {
			for _, n := range c.not {
				if l := zdLine(facts, n); l != "" {
					got = "carries " + strings.TrimRight(n, ":( ") + " line"
				}
			}
		}
		ref := c.ref
		if ref == "" {
			ref = "the data holds none: the line says so; a guide lookup is offered"
		}
		out = append(out, prRow(fmt.Sprintf("[%s L%d] %s", cmpSide(c.side), cmpLevel(c.level), c.q), got, ref, src, c.before, bad))
	}
	finish(t, area, title, out)
}

func cmpSide(s string) string {
	if s == "" {
		return "Horde"
	}
	return s
}

func cmpLevel(l int) int {
	if l == 0 {
		return 45
	}
	return l
}

// ---- which zone at a level ----

var zpZoneForLevelCases = []zpCase{
	{q: "What zone should I level in at level 20?", side: "Alliance", level: 20, want: []string{zpZone}, guide: true},
	{q: "best zone for level 30 as Horde", level: 30, want: []string{zpZone}, guide: true},
	{q: "where do I level from 40 to 50 as Alliance?", side: "Alliance", level: 40, want: []string{zpZone}, guide: true},
	{q: "Where do I level from 50 to 60?", level: 50, want: []string{zpZone}, guide: true},
	{q: "Where should I quest at level 55?", side: "Alliance", level: 55, want: []string{zpZone}, guide: true},
	{q: "Best questing zone 45-50?", level: 45, want: []string{zpZone}, guide: true, before: true},
	{q: "I'm level 38, should I go to Tanaris or Feralas?", level: 38, want: []string{zpZone}, guide: true, before: true},
	{q: "Is Winterspring worth it at 55?", level: 55, want: []string{zpZone}, guide: true, before: true},
	{q: "Which zone is better at 35, Stranglethorn Vale or Arathi Highlands?", level: 35, want: []string{zpZone}, guide: true},
}

func TestOfflineBenchmarkZone2060ZoneForLevelA(t *testing.T) {
	zpRun(t, "advice-zone-2060-level-a", "Offline level 20-60: which zone suits a level", zpZoneSrc, zpPart(zpZoneForLevelCases, 0, 3))
}
func TestOfflineBenchmarkZone2060ZoneForLevelB(t *testing.T) {
	zpRun(t, "advice-zone-2060-level-b", "Offline level 20-60: which zone suits a level", zpZoneSrc, zpPart(zpZoneForLevelCases, 1, 3))
}
func TestOfflineBenchmarkZone2060ZoneForLevelC(t *testing.T) {
	zpRun(t, "advice-zone-2060-level-c", "Offline level 20-60: which zone suits a level", zpZoneSrc, zpPart(zpZoneForLevelCases, 2, 3))
}

// ---- zone-to-zone hand-offs ----

var zpHandoffAsksCases = []zpCase{
	{q: "What zone comes after Ashenvale for Horde?", level: 28, want: []string{zpZone, zpRoute}, guide: true},
	{q: "Where do I go after Duskwood?", side: "Alliance", level: 30, want: []string{zpZone, zpRoute}, guide: true},
	{q: "What is the next zone after Stranglethorn Vale for Alliance?", side: "Alliance", level: 45, want: []string{zpZone, zpRoute}, guide: true},
	{q: "What do Alliance do after Darkshore?", side: "Alliance", level: 22, want: []string{zpZone, zpRoute}, guide: true},
	{q: "I'm done with Hillsbrad Foothills, where next?", side: "Alliance", level: 30, want: []string{zpZone, zpRoute}, guide: true, before: true},
	{q: "After Redridge, which zone next?", side: "Alliance", level: 25, want: []string{zpZone, zpRoute}, guide: true, before: true},
	{q: "Which zone follows Stonetalon Mountains?", level: 24, want: []string{zpZone, zpRoute}, guide: true, before: true},
	{q: "Which zone is the hand-off from Redridge Mountains?", side: "Alliance", level: 25, want: []string{zpZone, zpRoute}, guide: true, before: true},
	{q: "Is it time to leave the Barrens at level 25?", level: 25, want: []string{zpZone, zpRoute}, guide: true, before: true},
	{q: "When should I start Silithus?", level: 55, want: []string{zpZone, zpRoute}, guide: true, before: true},
}

func TestOfflineBenchmarkZone2060HandoffAsksA(t *testing.T) {
	zpRun(t, "advice-zone-2060-handoff-a", "Offline level 20-60: where one zone hands off to the next", zpHandSrc, zpPart(zpHandoffAsksCases, 0, 3))
}
func TestOfflineBenchmarkZone2060HandoffAsksB(t *testing.T) {
	zpRun(t, "advice-zone-2060-handoff-b", "Offline level 20-60: where one zone hands off to the next", zpHandSrc, zpPart(zpHandoffAsksCases, 1, 3))
}
func TestOfflineBenchmarkZone2060HandoffAsksC(t *testing.T) {
	zpRun(t, "advice-zone-2060-handoff-c", "Offline level 20-60: where one zone hands off to the next", zpHandSrc, zpPart(zpHandoffAsksCases, 2, 3))
}

// ---- the order of a zone's quests ----

func TestOfflineBenchmarkZone2060QuestOrder(t *testing.T) {
	zpRun(t, "advice-zone-2060-questorder", "Offline level 20-60: the order of a zone's quests", zpOrderSrc, []zpCase{
		{q: "What order should I do the quests in Ashenvale?", level: 22, want: []string{zpPrereq}, guide: true},
		{q: "What order should I do quests in Stranglethorn Vale?", side: "Alliance", level: 35, want: []string{zpPrereq}, guide: true},
		{q: "In what order should I do the quests in Hillsbrad Foothills?", side: "Alliance", level: 27, want: []string{zpPrereq}, guide: true},
	})
	ds := instStore()
	rows, err := ds.Filter("quest_lines", store.Range{Column: "line_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	lines := map[int64]bool{}
	for _, r := range rows {
		lines[num(r["line_id"])] = true
	}
	line := zdLine(ask.LimitFacts("What order should I do the quests in Ashenvale?"), zpPrereq)
	ok := len(lines) == 3 && strings.Contains(line, "three lines only")
	finish(t, "advice-zone-2060-questlines", "Offline level 20-60: the quest-line claim against the table", []benchRow{
		{`[quest_lines] "its quest_lines hold the order of three lines only"`, fmt.Sprintf("%d distinct lines in the snapshot's table", len(lines)), "three lines", zpOrderSrc, resultIf(ok, "the line's claim does not match the table")},
	})
}

// ---- dungeon timing ----

type zpDungeon struct {
	side, name string
	level      int
	ask        string
}

var zpDungeons = []zpDungeon{
	{"Horde", "Scarlet Monastery", 30, "When should I run Scarlet Monastery?"},
	{"Alliance", "Wailing Caverns", 45, "What level should I run Wailing Caverns?"},
	{"Horde", "Zul'Farrak", 40, "When do I do Zul'Farrak?"},
	{"Alliance", "Uldaman", 38, "Is Uldaman a good dungeon at level 38?"},
	{"Horde", "Stratholme", 45, "At what level should I run Stratholme?"},
	{"Alliance", "Blackrock Depths", 50, "How many players do I need for Blackrock Depths?"},
	{"Horde", "Gnomeregan", 30, "Should I run Gnomeregan at 30?"},
	{"Alliance", "Maraudon", 41, "Is Maraudon worth it for leveling at 41?"},
	{"Horde", "Razorfen Downs", 36, "Which level is Razorfen Downs for?"},
	{"Alliance", "Sunken Temple", 54, "When can I start the Sunken Temple?"},
}

// zpDungeonRow is the instances row of a dungeon by its name.
func zpDungeonRow(t *testing.T, name string) store.Row {
	t.Helper()
	rows, err := instStore().Filter("instances", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if text(r["name"]) == name && text(r["instance_type"]) == "dungeon" && r["min_level"] != nil {
			return r
		}
	}
	t.Fatalf("no dungeon %q in the instances rows", name)
	return nil
}

func zpDungeonRows(t *testing.T, cases []zpDungeon) {
	t.Helper()
	ds := instStore()
	var out []benchRow
	for _, tc := range cases {
		r := zpDungeonRow(t, tc.name)
		lo, hi := num(r["min_level"]), num(r["max_level"])
		party := dungeons.PartySize(tc.name, false, int(num(r["max_players"])))
		lv := tc.level
		c := character.Character{Faction: tc.side, Class: "WARRIOR", Level: &lv}
		want := fmt.Sprintf("%s (about levels %d–%d; entrance in %s; %d players)", tc.name, lo, hi, text(r["entrance_zone_name"]), party)
		when := "inside its range: no opening or tops-out line"
		switch {
		case int64(tc.level) < lo:
			when = fmt.Sprintf("opens around %d", lo)
		case int64(tc.level) > hi+dungeons.LevelWindow:
			when = fmt.Sprintf("tops out around %d", hi)
		}
		got := "no dungeon found"
		bad := ""
		if m := dungeons.Mentioned(ds, nil, tc.ask); m != tc.name {
			bad = fmt.Sprintf("the question names %q, not the dungeon", m)
		}
		if p, togo, err := dungeons.Named(c, ds, nil, tc.name); err != nil || p == nil {
			bad = fmt.Sprintf("no answer for the dungeon: %v", err)
		} else {
			txt := dungeons.RenderNamed(c, *p, togo)
			got = firstLine(strings.TrimSpace(txt))
			if i := strings.Index(txt, tc.name+" (about"); i >= 0 {
				got = firstLine(txt[i:])
			}
			opens, tops := fmt.Sprintf("opens around %d", lo), fmt.Sprintf("tops out around %d", hi)
			switch {
			case !strings.Contains(txt, want):
				bad = "the dungeon's line does not read " + fmt.Sprintf("%q", want)
			case strings.HasPrefix(when, "opens") && !strings.Contains(txt, opens):
				bad = "no " + opens
			case strings.HasPrefix(when, "tops") && !strings.Contains(txt, tops):
				bad = "no " + tops
			case strings.HasPrefix(when, "inside") && (strings.Contains(txt, "it opens around") || strings.Contains(txt, "it tops out around")):
				bad = "an opening or tops-out line for a dungeon the level fits"
			}
		}
		out = append(out, prRow(fmt.Sprintf("[%s L%d] %s", tc.side, tc.level, tc.ask), got, fmt.Sprintf("%s; %s", want, when), zpDungSrc, false, bad))
	}
	area := "advice-zone-2060-dungeon-" + strings.ToLower(strings.Fields(cases[0].name)[0])
	finish(t, area, "Offline level 20-60: when to run a leveling dungeon, which one and its group", out)
}

func TestOfflineBenchmarkZone2060DungeonNamedA(t *testing.T) { zpDungeonRows(t, zpDungeons[:3]) }
func TestOfflineBenchmarkZone2060DungeonNamedB(t *testing.T) { zpDungeonRows(t, zpDungeons[3:5]) }
func TestOfflineBenchmarkZone2060DungeonNamedC(t *testing.T) { zpDungeonRows(t, zpDungeons[5:8]) }
func TestOfflineBenchmarkZone2060DungeonNamedD(t *testing.T) { zpDungeonRows(t, zpDungeons[8:]) }

// zpPlanCases are the levels and sides the dungeon list is asked for.
var zpPlanCases = []struct {
	side  string
	level int
	ask   string
}{
	{"Alliance", 24, "Which dungeons should I run at level 24?"},
	{"Horde", 38, "What dungeon should I run at level 38?"},
	{"Alliance", 50, "Which dungeon is best for leveling at 50?"},
	{"Horde", 59, "What dungeons are open at level 59?"},
}

func TestOfflineBenchmarkZone2060DungeonListA(t *testing.T) { zpDungeonList(t, "a", zpPlanCases[:2]) }
func TestOfflineBenchmarkZone2060DungeonListB(t *testing.T) { zpDungeonList(t, "b", zpPlanCases[2:]) }

func zpDungeonList(t *testing.T, part string, cases []struct {
	side  string
	level int
	ask   string
}) {
	t.Helper()
	ds := instStore()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		c := character.Character{Faction: tc.side, Class: "WARRIOR", Level: &lv}
		res, err := dungeons.Plan(c, ds)
		if err != nil {
			t.Fatal(err)
		}
		fit, _ := dlFits(t, tc.side, tc.level)
		var want, got []string
		for _, d := range fit {
			want = append(want, d.name)
		}
		for _, p := range res.Picks {
			got = append(got, p.Name)
		}
		same := len(want) == len(got)
		for _, w := range want {
			same = same && strings.Contains(strings.Join(got, "|"), w)
		}
		out = append(out, prRow(fmt.Sprintf("[%s L%d] %s", tc.side, tc.level, tc.ask), strings.Join(got, ", "), strings.Join(want, ", "), zpDungSrc, false, map[bool]string{true: "", false: "the dungeons listed are not the rows that fit the level and side"}[same]))
	}
	finish(t, "advice-zone-2060-dungeon-list-"+part, "Offline level 20-60: which dungeons fit a level and side", out)
}

// ---- travel between zones ----

// zpQx is a Questie index with no data: the travel graph's zones and transports need none.
func zpQx() *questie.Index {
	return &questie.Index{Quests: map[int]*questie.Quest{}, Npcs: map[int]questie.Entity{}, Objects: map[int]questie.Entity{}, Areas: map[int]questie.Area{}}
}

type zpTrip struct {
	side, q     string
	must, never []string
	ref         string
}

func TestOfflineBenchmarkZone2060TravelRoutes(t *testing.T) {
	cases := []zpTrip{
		{"Horde", "How do I get from Orgrimmar to Undercity?", []string{"Zeppelin from Orgrimmar to Undercity"}, []string{"Boat"}, "Zeppelin Orgrimmar - Undercity"},
		{"Horde", "How do I get from Orgrimmar to Stranglethorn Vale?", []string{"Zeppelin from Orgrimmar to Grom'gol"}, []string{"Boat"}, "Zeppelin Orgrimmar - Grom'gol"},
		{"Horde", "How do I get from Ashenvale to Stranglethorn Vale?", []string{"Boat from Ratchet to Booty Bay"}, []string{"Zeppelin"}, "walk to Ratchet, boat to Booty Bay"},
		{"Alliance", "How do I get from Stormwind City to Darnassus?", []string{"Boat from Menethil Harbor to Auberdine", "Boat from Auberdine to Rut'theran Village"}, []string{"Zeppelin"}, "Tram and Menethil Harbor, boat to Auberdine, boat to Rut'theran Village"},
		{"Alliance", "How do I get from Darkshore to Wetlands?", []string{"Boat from Auberdine to Menethil Harbor"}, []string{"Zeppelin", "Ratchet"}, "Boat Auberdine - Menethil Harbor"},
		{"Alliance", "How do I get from Ironforge to Dustwallow Marsh?", []string{"Boat from Menethil Harbor to Theramore Isle"}, []string{"Zeppelin"}, "Boat Menethil Harbor - Theramore Isle"},
		{"Horde", "How do I get from Darkshore to Wetlands?", []string{"Zeppelin from Orgrimmar to Undercity"}, []string{"Menethil Harbor to Auberdine", "Auberdine to Menethil Harbor"}, "no Alliance boat for the Horde"},
		{"Alliance", "How do I get from Orgrimmar to Stranglethorn Vale?", []string{"Boat from Ratchet to Booty Bay"}, []string{"Zeppelin"}, "no Horde zeppelin for the Alliance"},
	}
	ds := tsStore()
	var out []benchRow
	for _, tc := range cases {
		c := tsChar(tc.side, 40)
		facts := ask.TravelRouteFacts(c, zpQx(), ds, tc.q)
		bad := ""
		for _, m := range tc.must {
			if bad == "" && !strings.Contains(facts, m) {
				bad = "the route does not hold " + fmt.Sprintf("%q", m)
			}
		}
		for _, n := range tc.never {
			if bad == "" && strings.Contains(facts, n) {
				bad = "the route holds " + fmt.Sprintf("%q", n)
			}
		}
		got := "no route"
		for _, l := range strings.Split(facts, "\n") {
			if strings.HasPrefix(l, "Route from") {
				got = l
			}
		}
		out = append(out, prRow(fmt.Sprintf("[%s] %s", tc.side, tc.q), got, tc.ref, zpTravSrc, false, bad))
	}
	finish(t, "advice-zone-2060-travel", "Offline level 20-60: boats and zeppelins between zones, by side", out)
}

var zpTravelAsksCases = []zpCase{
	{q: "Which flight path should I get first in Ashenvale?", level: 22, want: []string{zpFly}, guide: true},
	{q: "Which flight paths should I unlock before 60?", level: 50, want: []string{zpFly}, guide: true},
	{q: "Is there a boat from Menethil Harbor to Auberdine?", side: "Alliance", level: 25, want: []string{zpTrans}, has: []string{"Boat from Menethil Harbor to Auberdine (and back; Alliance only)"}, ref: "game: Warcraft Wiki boat routes; the transport list names the boat and its side"},
	{q: "Where does the zeppelin to Grom'gol leave from?", level: 35, want: []string{zpTrans}, has: []string{"Zeppelin from Undercity to Grom'gol (and back; Horde only)"}, ref: "game: Warcraft Wiki zeppelin routes; the transport list names the zeppelin and its side"},
	{q: "Where is the Dark Portal?", level: 58, want: []string{zpTrans}, not: []string{zpCity}, has: []string{"Dark Portal: "}, before: true, ref: "game: the Blasted Lands and Hellfire Peninsula; no capital's portal line"},
	{q: "How do I get to Outland?", level: 58, want: []string{zpTrans}, has: []string{"Dark Portal: "}, before: true, ref: "game: through the Dark Portal in the Blasted Lands; the transport list names it"},
	{q: "How do I get to Kalimdor as Alliance?", side: "Alliance", level: 25, want: []string{zpTrans}, has: []string{"Boat from Menethil Harbor to Auberdine"}, before: true, ref: "game: the boat from Menethil Harbor to Auberdine"},
}

func TestOfflineBenchmarkZone2060TravelAsksA(t *testing.T) {
	zpRun(t, "advice-zone-2060-travelasks-a", "Offline level 20-60: flight paths, boats, zeppelins and the Dark Portal in words", zpFlySrc, zpPart(zpTravelAsksCases, 0, 2))
}
func TestOfflineBenchmarkZone2060TravelAsksB(t *testing.T) {
	zpRun(t, "advice-zone-2060-travelasks-b", "Offline level 20-60: flight paths, boats, zeppelins and the Dark Portal in words", zpFlySrc, zpPart(zpTravelAsksCases, 1, 2))
}

// ---- level 60 preparation ----

var zpLevelCapRidingKeysCases = []zpCase{
	{q: "When can I learn riding?", level: 40, want: []string{zpRide}, guide: true},
	{q: "How much does the level 60 mount cost?", level: 58, want: []string{zpRide}, guide: true},
	{q: "Do I need an attunement for Molten Core?", level: 60, want: []string{zpKey}, guide: true},
	{q: "How do I get attuned to Onyxia's Lair?", level: 60, want: []string{zpKey}, guide: true},
	{q: "Do I need a key for Blackrock Depths?", level: 52, want: []string{zpKey}, guide: true},
	{q: "How do I get the Scholomance key?", level: 58, want: []string{zpKey}, guide: true},
}

func TestOfflineBenchmarkZone2060LevelCapRidingKeysA(t *testing.T) {
	zpRun(t, "advice-zone-2060-levelcap-riding-a", "Offline level 20-60: riding, attunements and keys at the level cap", zpRideSrc+"; "+zpKeySrc, zpPart(zpLevelCapRidingKeysCases, 0, 2))
}
func TestOfflineBenchmarkZone2060LevelCapRidingKeysB(t *testing.T) {
	zpRun(t, "advice-zone-2060-levelcap-riding-b", "Offline level 20-60: riding, attunements and keys at the level cap", zpRideSrc+"; "+zpKeySrc, zpPart(zpLevelCapRidingKeysCases, 1, 2))
}

var zpLevelCapResistConsumablesCases = []zpCase{
	{q: "What resistance gear for Molten Core?", level: 60, want: []string{zpResist}, guide: true},
	{q: "How much fire resistance for Ragnaros?", level: 60, want: []string{zpResist, zpBoss}, guide: true},
	{q: "What flasks do I need at level 60?", level: 60, want: []string{zpCons}, before: true},
	{q: "Which flask should I use for raiding?", level: 60, want: []string{zpCons, zpRaid}, guide: true},
	{q: "What food should I eat at 60?", level: 60, want: []string{zpCons}},
}

func TestOfflineBenchmarkZone2060LevelCapResistConsumablesA(t *testing.T) {
	zpRun(t, "advice-zone-2060-levelcap-resist-a", "Offline level 20-60: resistance gear and consumables at the level cap", zpResSrc+"; "+zpConsSrc, zpPart(zpLevelCapResistConsumablesCases, 0, 2))
}
func TestOfflineBenchmarkZone2060LevelCapResistConsumablesB(t *testing.T) {
	zpRun(t, "advice-zone-2060-levelcap-resist-b", "Offline level 20-60: resistance gear and consumables at the level cap", zpResSrc+"; "+zpConsSrc, zpPart(zpLevelCapResistConsumablesCases, 1, 2))
}

var zpLevelCapPrepCases = []zpCase{
	{q: "What should I do before level 60?", level: 55, want: []string{zpPrep}, guide: true, before: true},
	{q: "What do I need to get ready for level 60?", level: 58, want: []string{zpPrep}, guide: true, before: true},
	{q: "How do I prepare for Molten Core?", level: 60, want: []string{zpPrep}, guide: true, before: true},
	{q: "What is the first thing to do when I hit 60?", level: 59, want: []string{zpPrep}, guide: true, before: true},
	{q: "What do I need to do at 60 before raiding?", level: 60, want: []string{zpPrep}, not: []string{zpPrereq}, guide: true, before: true},
}

func TestOfflineBenchmarkZone2060LevelCapPrepA(t *testing.T) {
	zpRun(t, "advice-zone-2060-levelcap-prep-a", "Offline level 20-60: what to prepare at level 60", zpPrepSrc, zpPart(zpLevelCapPrepCases, 0, 2))
}
func TestOfflineBenchmarkZone2060LevelCapPrepB(t *testing.T) {
	zpRun(t, "advice-zone-2060-levelcap-prep-b", "Offline level 20-60: what to prepare at level 60", zpPrepSrc, zpPart(zpLevelCapPrepCases, 1, 2))
}

var zpNotAskedCases = []zpCase{
	{q: "What should I do first in Ashenvale?", level: 22, not: []string{zpZone, zpRoute, zpPrep}, ref: "a question about a quest order in a place, no zone-level or preparation question"},
	{q: "How do I prepare for a dungeon?", level: 30, not: []string{zpZone, zpRoute, zpPrep}, ref: "no level cap named"},
	{q: "When can I go to Orgrimmar?", level: 30, not: []string{zpZone, zpRoute, zpPrep}, ref: "a city, no zone to start"},
	{q: "Where do I train riding at 60?", level: 60, not: []string{zpPrep}, want: []string{zpRide}, guide: true, ref: "riding is the riding line's, not a checklist"},
	{q: "What do I need to do before turning in this quest?", level: 30, not: []string{zpPrep}, ref: "a quest's prerequisite, no level-cap question"},
}

func TestOfflineBenchmarkZone2060NotAskedA(t *testing.T) {
	zpRun(t, "advice-zone-2060-notasked-a", "Offline level 20-60: questions that are no zone, hand-off or preparation question", zpNoneSrc, zpPart(zpNotAskedCases, 0, 2))
}
func TestOfflineBenchmarkZone2060NotAskedB(t *testing.T) {
	zpRun(t, "advice-zone-2060-notasked-b", "Offline level 20-60: questions that are no zone, hand-off or preparation question", zpNoneSrc, zpPart(zpNotAskedCases, 1, 2))
}
