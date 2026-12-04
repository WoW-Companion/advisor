package paths_test

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/parquet-go/parquet-go"

	"github.com/WoW-Companion/advisor/internal/advice"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/digest"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/levelup"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/route"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline race start, hand-off and NOW/NEXT benchmark: the plan the advisor builds for a new character of each
// playable race, levels 1 to 20, beside the guides, with no network. A plan here is what the advisor's own code says
// about the character: where its race starts (the side, the continent and the landmass its tables give the starting
// area and zone), whether the guide's hand-off zone is joined to the start zone by the travel graph in the way the
// guides name (on foot, or by boat from Rut'theran Village), which capital trains the class, and the NEXT list the
// digest builds at a level (its first line is NOW, the lines after it NEXT). The reference is the game's start of
// each race and the leveling route of the Forever guides (a start zone for levels 1 to 9, the hand-off zone from 10),
// with the Warcraft Wiki zone and class trainer pages; the dataset holds no race table, no start link and no zone
// level range, so a value only the guides give is a data finding. The quests are the real rows of
// testdata/places_snapshot quests_observed (level, faction, the zone heading players saw): at a level the log holds
// every observed quest of the zone the guide names, and the digest must keep the ones in its level window, repeat
// none, put the first of them first and list the rest nearest in level. A zone the observed rows hold no quest of
// leaves the NEXT list empty: a data finding. A difference the dataset's own gap causes is marked "(data)".
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

// rsRace is one playable race's start and its first hand-off in the guides.
type rsRace struct {
	race, faction, class   string // the capture's race token, faction and the class played
	area, zone             string // the starting area (a subzone, in the quest log headings) and its zone
	continent, landmass    string
	hand, mode             string // the hand-off zone from level 10, and how a guide gets there (walk or boat)
	city                   string // the capital that trains the class at the start
	areaBefore, zoneBefore bool   // the row differed before the tables named the start
}

var rsRaces = []rsRace{
	{race: "Human", faction: "Alliance", class: "PALADIN", area: "Northshire Valley", zone: "Elwynn Forest", continent: "Eastern Kingdoms", landmass: "Eastern Kingdoms", hand: "Westfall", mode: "walk", city: "Stormwind City"},
	{race: "Dwarf", faction: "Alliance", class: "HUNTER", area: "Coldridge Valley", zone: "Dun Morogh", continent: "Eastern Kingdoms", landmass: "Eastern Kingdoms", hand: "Loch Modan", mode: "walk", city: "Ironforge"},
	{race: "Gnome", faction: "Alliance", class: "MAGE", area: "Coldridge Valley", zone: "Dun Morogh", continent: "Eastern Kingdoms", landmass: "Eastern Kingdoms", hand: "Loch Modan", mode: "walk", city: "Ironforge"},
	{race: "NightElf", faction: "Alliance", class: "DRUID", area: "Shadowglen", zone: "Teldrassil", continent: "Kalimdor", landmass: "Kalimdor", hand: "Darkshore", mode: "boat", city: "Darnassus"},
	{race: "Draenei", faction: "Alliance", class: "MAGE", area: "Ammen Vale", zone: "Azuremyst Isle", continent: "Kalimdor", landmass: "Azuremyst Isle", hand: "Bloodmyst Isle", mode: "walk", city: "The Exodar", areaBefore: true, zoneBefore: true},
	{race: "Draenei", faction: "Alliance", class: "SHAMAN", area: "Ammen Vale", zone: "Azuremyst Isle", continent: "Kalimdor", landmass: "Azuremyst Isle", hand: "Bloodmyst Isle", mode: "walk", city: "The Exodar", areaBefore: true, zoneBefore: true},
	{race: "Orc", faction: "Horde", class: "WARLOCK", area: "Valley of Trials", zone: "Durotar", continent: "Kalimdor", landmass: "Kalimdor", hand: "The Barrens", mode: "walk", city: "Orgrimmar"},
	{race: "Troll", faction: "Horde", class: "HUNTER", area: "Echo Isles", zone: "Durotar", continent: "Kalimdor", landmass: "Kalimdor", hand: "The Barrens", mode: "walk", city: "Orgrimmar", areaBefore: true},
	{race: "Tauren", faction: "Horde", class: "WARRIOR", area: "Camp Narache", zone: "Mulgore", continent: "Kalimdor", landmass: "Kalimdor", hand: "The Barrens", mode: "walk", city: "Thunder Bluff"},
	{race: "Scourge", faction: "Horde", class: "PRIEST", area: "Deathknell", zone: "Tirisfal Glades", continent: "Eastern Kingdoms", landmass: "Eastern Kingdoms", hand: "Silverpine Forest", mode: "walk", city: "Undercity"},
	{race: "BloodElf", faction: "Horde", class: "MAGE", area: "Sunstrider Isle", zone: "Eversong Woods", continent: "Eastern Kingdoms", landmass: "Eastern Kingdoms", hand: "Ghostlands", mode: "walk", city: "Silvermoon City", areaBefore: true, zoneBefore: true},
	{race: "BloodElf", faction: "Horde", class: "PALADIN", area: "Sunstrider Isle", zone: "Eversong Woods", continent: "Eastern Kingdoms", landmass: "Eastern Kingdoms", hand: "Ghostlands", mode: "walk", city: "Silvermoon City", areaBefore: true, zoneBefore: true},
}

const (
	rsSrcStart = "game: each race begins in its own starting area, on its own side (Warcraft Wiki, Starting zones); dataset: no race table and no race to start-zone link; the advisor's own zone tables answer"
	rsSrcHand  = "Forever leveling guides' route (the start zone to level 10, then the next zone; Warcraft Wiki zone pages for the borders and the boat); dataset: no zone level range or border"
	rsSrcClass = "Warcraft Wiki, class trainer lists (the capital of each race holds its classes' trainers); dataset: no class trainers"
	rsSrcNext  = "dataset quests_observed (level, faction, zone heading; Everloot); the advisor's level window is 5 below to 3 above (docs/advice.md); Forever leveling guides name the zone for the level"
)

var (
	rsOnce  sync.Once
	rsCache store.DataStore
	rsObs   map[string][]store.Row // the observed quests by zone heading
)

// rsStore is the places snapshot, read once for the package, and its observed quests by heading.
func rsStore() store.DataStore {
	rsOnce.Do(func() {
		rsCache = store.NewDir(qbPlacesDir)
		rsObs = map[string][]store.Row{}
		rows, err := rsCache.Filter("quests_observed", store.Range{Column: "level", Min: int64(1), Max: int64(80)})
		if err != nil {
			panic(err)
		}
		for _, r := range rows {
			rsObs[text(r["category"])] = append(rsObs[text(r["category"])], r)
		}
	})
	return rsCache
}

func (r rsRace) name() string {
	return r.race + " " + strings.ToLower(r.class[:1]) + strings.ToLower(r.class[1:])
}

func (r rsRace) char(zone string, level int) character.Character {
	return character.Character{Name: "Hero", Race: r.race, Faction: r.faction, Class: r.class, Level: &level, Location: &character.Location{Zone: zone}}
}

func rsSide(faction string) string { return strings.ToLower(faction) }

func rsAnswer(v string) string {
	if v == "" {
		return "none"
	}
	return v
}

// rsCheck is one table row: the check names the race and the value asked, got is the advisor's answer, want the guide's.
func rsCheck(r rsRace, what, got, want, src string, before bool, bad string) benchRow {
	check := r.name() + ": " + what
	if before {
		check += " (before: differ)"
	}
	return benchRow{check, rsAnswer(got), want, src, resultIf(bad == "", bad)}
}

func rsEq(got, want string) string {
	if got == want {
		return ""
	}
	return fmt.Sprintf("%s, want %s", rsAnswer(got), want)
}

// TestOfflineBenchmarkRaceStartZones: where each race begins: the side, the continent and the landmass the advisor's tables give its starting area and zone, and how the zone stands to the character's side.
func TestOfflineBenchmarkRaceStartZones(t *testing.T) {
	var out []benchRow
	for _, r := range rsRaces {
		c := r.char(r.zone, 1)
		side := rsSide(r.faction)
		out = append(out,
			rsCheck(r, "starting area "+r.area+" is on its side", gather.SideOfZone(r.area), side, rsSrcStart, r.areaBefore, rsEq(gather.SideOfZone(r.area), side)),
			rsCheck(r, "start zone "+r.zone+" is on its side", gather.SideOfZone(r.zone), side, rsSrcStart, r.zoneBefore, rsEq(gather.SideOfZone(r.zone), side)),
			rsCheck(r, "start zone continent", learn.ContinentOf(r.zone), r.continent, rsSrcStart, false, rsEq(learn.ContinentOf(r.zone), r.continent)),
			rsCheck(r, "starting area continent", learn.ContinentOf(r.area), r.continent, rsSrcStart, r.areaBefore, rsEq(learn.ContinentOf(r.area), r.continent)),
			rsCheck(r, "start zone landmass", learn.Landmass(r.zone), r.landmass, rsSrcStart, false, rsEq(learn.Landmass(r.zone), r.landmass)),
			rsCheck(r, "starting area landmass", learn.Landmass(r.area), r.landmass, rsSrcStart, r.areaBefore, rsEq(learn.Landmass(r.area), r.landmass)),
			rsCheck(r, "start zone for the character's side", route.ZoneTerritory(c, r.zone), "friendly", rsSrcStart, false, rsEq(route.ZoneTerritory(c, r.zone), "friendly")),
		)
	}
	finish(t, "race-start-zones", "Offline race starts: the starting area and zone of each playable race", out)
}

// TestOfflineBenchmarkRaceHandOffs: the hand-off from the start zone: the guide's next zone is not hostile to the side, and the travel graph joins the two in one leg of the way the guides name.
func TestOfflineBenchmarkRaceHandOffs(t *testing.T) {
	qx := &questie.Index{}
	var out []benchRow
	for _, r := range rsRaces {
		c := r.char(r.zone, 10)
		terr := route.ZoneTerritory(c, r.hand)
		res := route.Travel(c, qx, route.Options{}, r.zone, r.hand)
		mode, to := "", ""
		if len(res.Legs) > 0 {
			mode, to = res.Legs[0].Mode, res.Legs[0].To
		}
		bad := ""
		switch {
		case !res.Found:
			bad = "no route"
		case len(res.Legs) != 1:
			bad = fmt.Sprintf("%d legs, want 1", len(res.Legs))
		case mode != r.mode || !strings.EqualFold(to, r.hand):
			bad = fmt.Sprintf("%s to %s, want %s to %s", mode, to, r.mode, r.hand)
		}
		got := fmt.Sprintf("%d leg(s), %s to %s", len(res.Legs), mode, to)
		out = append(out,
			rsCheck(r, "hand-off zone "+r.hand+" is not hostile", terr, "friendly or contested", rsSrcHand, false, func() string {
				if terr == "friendly" || terr == "contested" {
					return ""
				}
				return rsAnswer(terr)
			}()),
			rsCheck(r, "hand-off "+r.zone+" to "+r.hand+" by "+r.mode, got, "one leg, "+r.mode+" to "+r.hand, rsSrcHand, false, bad),
		)
	}
	finish(t, "race-hand-offs", "Offline race hand-offs: the guide's next zone for each playable race", out)
}

// TestOfflineBenchmarkRaceClassCities: the capital the advisor sends a new character to train its class: the race's own capital, not another side of the sea.
func TestOfflineBenchmarkRaceClassCities(t *testing.T) {
	qx := &questie.Index{}
	var out []benchRow
	for _, r := range rsRaces {
		c := r.char(r.zone, 6)
		pl, ok := levelup.TrainAt(c, qx)
		got := ""
		if ok {
			got = pl.City
		}
		bad := rsEq(got, r.city)
		if bad == "" && pl.Cross != "" {
			bad = "a crossing first: " + pl.Cross
		}
		if bad != "" && !slices.Contains(levelup.ClassCities(r.faction, r.class), r.city) {
			// the advisor's list of capitals with a trainer of the class is the Wowhead Classic list: it names no trainer of the class in the race's own capital
			bad += " (data)"
		}
		out = append(out, rsCheck(r, "class trainer city from "+r.zone, got, r.city, rsSrcClass, false, bad))
	}
	finish(t, "race-class-cities", "Offline race class trainers: the capital that trains each race's class from its start zone", out)
}

// rsPlan is the digest's NEXT list of a character at a level in a zone whose log holds the zone's observed quests.
func rsPlan(r rsRace, zone string, level int, quests []store.Row) []digest.Line {
	c := r.char(zone, level)
	for _, q := range quests {
		c.Quests = append(c.Quests, character.Quest{QuestID: int(num(q["quest_id"])), Title: text(q["title"]), Zone: text(q["category"])})
	}
	d := digest.Build(c, rsStore(), digest.Options{Now: time.Unix(1_700_000_000, 0)})
	for _, s := range d.Sections {
		if s.ID == digest.NextQuests {
			return s.Lines
		}
	}
	return nil
}

// rsZoneAt is the guide's zone for a level: the start zone below 10, the hand-off zone from 10.
func rsZoneAt(r rsRace, level int) (zone string, headings []string) {
	if level < 10 {
		return r.zone, []string{r.area, r.zone}
	}
	return r.hand, []string{r.hand}
}

// rsQuests are the observed quests of the headings, in id order.
func rsQuests(headings []string) []store.Row {
	rsStore()
	var out []store.Row
	for _, h := range headings {
		out = append(out, rsObs[h]...)
	}
	slices.SortStableFunc(out, func(a, b store.Row) int { return int(num(a["quest_id"]) - num(b["quest_id"])) })
	return out
}

// rsNowNext checks the digest's NEXT list at one level for every race.
func rsNowNext(t *testing.T, level int) {
	var out []benchRow
	for _, r := range rsRaces {
		{
			zone, heads := rsZoneAt(r, level)
			quests := rsQuests(heads)
			label := fmt.Sprintf("level %d in %s", level, zone)
			if len(quests) == 0 {
				for _, w := range []string{"NOW", "NEXT order"} {
					out = append(out, rsCheck(r, label+": "+w, "no quest in the log", "a quest of the zone for the level", rsSrcNext, false, "the dataset holds no observed quest under "+strings.Join(heads, " or ")+" (data)"))
				}
				continue
			}
			lines := rsPlan(r, zone, level, quests)
			var quest []digest.Line
			for _, l := range lines {
				if l.Quest != 0 {
					quest = append(quest, l)
				}
			}
			// the quests of the log that the level's window keeps: 5 below to 3 above
			var kept int
			for _, q := range quests {
				if l := int(num(q["level"])); l >= level-5 && l <= level+3 {
					kept++
				}
			}
			now := ""
			nowBad := ""
			switch {
			case kept == 0:
				now = "empty"
				nowBad = fmt.Sprintf("none of the %d observed quests of the zone is within levels %d to %d (data)", len(quests), level-5, level+3)
			case len(quest) == 0:
				now = "empty"
				nowBad = fmt.Sprintf("NOW is empty with %d quests in the window", kept)
			default:
				now = fmt.Sprintf("%s (%s, level %d)", quest[0].Title, quest[0].Zone, quest[0].Level)
				if !slices.Contains(heads, quest[0].Zone) {
					nowBad = "NOW is in " + quest[0].Zone
				}
			}
			out = append(out, rsCheck(r, label+": NOW", now, "a quest in "+strings.Join(heads, " or "), rsSrcNext, false, nowBad))
			if kept == 0 {
				out = append(out, rsCheck(r, label+": NEXT order", "empty", "the window's quests, nearest level first", rsSrcNext, false, nowBad))
				continue
			}
			// NEXT: no quest twice, NOW not repeated, each inside the window and the zone, nearest in level first
			seen := map[int]bool{}
			bad := ""
			prev := -1
			for i, l := range quest {
				d := l.Level - level
				if d < 0 {
					d = -d
				}
				switch {
				case seen[l.Quest]:
					bad = fmt.Sprintf("quest %d is listed twice", l.Quest)
				case l.Level > level+3 || l.Level < level-5:
					bad = fmt.Sprintf("%q is level %d at level %d", l.Title, l.Level, level)
				case !slices.Contains(heads, l.Zone):
					bad = fmt.Sprintf("%q is in %s", l.Title, l.Zone)
				case d < prev:
					bad = fmt.Sprintf("line %d (level %d) follows a quest further in level", i+1, l.Level)
				}
				seen[l.Quest] = true
				prev = d
				if bad != "" {
					break
				}
			}
			if bad == "" && len(quest) != min(kept, digest.MaxQuests) {
				bad = fmt.Sprintf("%d lines, want %d", len(quest), min(kept, digest.MaxQuests))
			}
			var shown []string
			for _, l := range quest {
				shown = append(shown, fmt.Sprintf("%d", l.Level))
			}
			out = append(out, rsCheck(r, label+": NEXT order", fmt.Sprintf("%d lines, levels %s", len(quest), strings.Join(shown, " ")), "the window's quests, nearest level first, none twice", rsSrcNext, false, bad))
		}
	}
	finish(t, fmt.Sprintf("race-now-next-%d", level), fmt.Sprintf("Offline race NOW and NEXT at level %d: the digest's list for each race", level), out)
}

// TestOfflineBenchmarkRaceNowNext: NOW and NEXT at levels 2, 8, 12 and 18 (a test each, to stay in the time a test may take): the first line sits in the zone the guide names,
// no quest is listed twice, none is above the level's window or in another zone, and the lines go nearest in level first.
func TestOfflineBenchmarkRaceNowNext2(t *testing.T)  { rsNowNext(t, 2) }
func TestOfflineBenchmarkRaceNowNext8(t *testing.T)  { rsNowNext(t, 8) }
func TestOfflineBenchmarkRaceNowNext12(t *testing.T) { rsNowNext(t, 12) }
func TestOfflineBenchmarkRaceNowNext18(t *testing.T) { rsNowNext(t, 18) }

// rsQuestRow is a row of the quests table the pick-up check reads: an observed quest, with the race mask its observed side gives.
type rsQuestRow struct {
	ID       int64   `parquet:"id"`
	Name     string  `parquet:"name"`
	Level    *int32  `parquet:"level,optional"`
	Zone     *string `parquet:"zone_name,optional"`
	RaceMask int64   `parquet:"allowable_race_mask"`
}

// rsSource serves a quests table built from the observed quests and every other table from the places snapshot.
type rsSource struct {
	quests store.SizedReaderAt
	dir    store.DirSource
}

func (s rsSource) Open(table string) (io.ReaderAt, int64, error) {
	if table == "quests" {
		return s.quests, s.quests.Size, nil
	}
	return s.dir.Open(table)
}

var (
	rsPickOnce  sync.Once
	rsPickCache store.DataStore
	rsSideOf    = map[int64]string{} // an observed quest's side: horde, alliance or "" for both
)

// rsPickStore is the pick-up check's dataset: the dataset's quests table holds no level and no race mask (its quests_observed table holds level, side and zone
// heading), so the benchmark gives each observed quest a quests row: its level, its heading as the zone and its side's race mask. The ids, levels, sides and
// headings are the dataset's; only the shape of the table is composed.
func rsPickStore() store.DataStore {
	rsPickOnce.Do(func() {
		rsStore()
		var rows []rsQuestRow
		for zone, qs := range rsObs {
			for _, q := range qs {
				z, l := zone, int32(num(q["level"]))
				if z == "" {
					continue
				}
				row := rsQuestRow{ID: num(q["quest_id"]), Name: text(q["title"]), Level: &l, Zone: &z}
				switch f := text(q["faction"]); f {
				case "horde":
					row.RaceMask = int64(questie.HordeMask)
				case "alliance":
					row.RaceMask = int64(questie.AllianceMask)
				}
				rsSideOf[row.ID] = text(q["faction"])
				rows = append(rows, row)
			}
		}
		var buf bytes.Buffer
		if err := parquet.Write(&buf, rows); err != nil {
			panic(err)
		}
		rsPickCache = store.New(rsSource{quests: store.SizedReaderAt{ReaderAt: bytes.NewReader(buf.Bytes()), Size: int64(buf.Len())}, dir: store.DirSource(qbPlacesDir)})
	})
	return rsPickCache
}

// TestOfflineBenchmarkRacePickUps: the quests to pick up at levels 2 to 18 for each race: each is within two levels of the character, in the zone the guide names, of the character's side and listed once, nearest level first.
func TestOfflineBenchmarkRacePickUps(t *testing.T) {
	ds := rsPickStore()
	var out []benchRow
	for _, r := range rsRaces {
		for _, level := range []int{2, 8, 12, 18} {
			zone, heads := rsZoneAt(r, level)
			c := r.char(zone, level)
			c.Location.MapName = heads[0]
			label := fmt.Sprintf("level %d in %s: pick-ups", level, zone)
			want := fmt.Sprintf("quests of %s on the %s side within levels %d to %d, once each, nearest first", strings.Join(heads, " or "), rsSide(r.faction), level-advice.AvailBelow, level+advice.AvailAbove)
			var inWindow int
			for _, h := range heads {
				for _, q := range rsObs[h] {
					if l := int(num(q["level"])); l >= level-advice.AvailBelow && l <= level+advice.AvailAbove {
						inWindow++
					}
				}
			}
			a := advice.AvailableQuests(c, ds)
			bad, prev := "", -1
			seen := map[int]bool{}
			var shown []string
			for _, s := range a.Quests {
				d := s.Level - level
				if d < 0 {
					d = -d
				}
				side := rsSideOf[int64(s.QuestID)]
				switch {
				case seen[s.QuestID]:
					bad = fmt.Sprintf("quest %d is listed twice", s.QuestID)
				case s.Level > level+advice.AvailAbove || s.Level < level-advice.AvailBelow:
					bad = fmt.Sprintf("%q is level %d at level %d", s.Name, s.Level, level)
				case side != "" && side != rsSide(r.faction):
					bad = fmt.Sprintf("%q is a %s quest", s.Name, side)
				case !slices.Contains(heads, s.Zone):
					bad = fmt.Sprintf("%q is in %s", s.Name, s.Zone)
				case d < prev:
					bad = fmt.Sprintf("%q (level %d) follows a quest further in level", s.Name, s.Level)
				}
				seen[s.QuestID], prev = true, d
				shown = append(shown, fmt.Sprint(s.Level))
				if bad != "" {
					break
				}
			}
			got := fmt.Sprintf("%d pick-ups, levels %s", len(a.Quests), strings.Join(shown, " "))
			if bad == "" && len(a.Quests) == 0 {
				bad = "no quest of the zone within the window in the dataset (data)"
				if inWindow > 0 {
					bad = fmt.Sprintf("none of %d quests in the window", inWindow)
				}
			}
			out = append(out, rsCheck(r, label, got, want, rsSrcNext, false, bad))
		}
	}
	finish(t, "race-pick-ups", "Offline race pick-ups: the quests offered at four levels for each race", out)
}
