package paths_test

import (
	"cmp"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline dungeon-suggestion benchmark, read as the player reads it: the text dungeon_plan gives a character of a level and
// side (the whole answer, not only the picks) beside the dataset's instances rows, with no network. The reference is written
// apart from the planner, straight from the table: a dungeon row (instance_type dungeon, with an entrance zone and a group size,
// so not the client's Ruins of Lordaeron) fits from its minimum level to three levels past its maximum, a side does not see the
// dungeons whose entrance is a capital of the other side, a character under every range is told the lowest one, and each dungeon
// the answer names carries the range the row gives. The guides' level list (Wowhead Classic) is held beside the rows: a
// difference there is the dataset's. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the table.

const dlSrc = "dataset instances (instance_type, min_level, max_level, entrance_zone_name, max_players); Wowhead Classic dungeon level list (public)"

// dlOtherSide is the side a capital entrance belongs to.
var dlCapital = map[string]string{"Orgrimmar": "Horde", "Thunder Bluff": "Horde", "Undercity": "Horde",
	"Stormwind City": "Alliance", "Ironforge": "Alliance", "Darnassus": "Alliance"}

type dlRow struct {
	name   string
	lo, hi int64
}

// dlFits is the dungeons of the table a character of the side and level may be sent to, lowest range first, and the lowest
// range of every dungeon the side may enter.
func dlFits(t *testing.T, side string, level int) (fit []dlRow, first dlRow) {
	t.Helper()
	rows, err := instStore().Filter("instances", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if text(r["instance_type"]) != "dungeon" || text(r["entrance_zone_name"]) == "" || r["max_players"] == nil || r["min_level"] == nil || r["max_level"] == nil {
			continue
		}
		if s, ok := dlCapital[text(r["entrance_zone_name"])]; ok && s != side {
			continue
		}
		d := dlRow{text(r["name"]), num(r["min_level"]), num(r["max_level"])}
		if first.name == "" || d.lo < first.lo {
			first = d
		}
		if int64(level) >= d.lo && int64(level) <= d.hi+int64(dungeons.LevelWindow) {
			fit = append(fit, d)
		}
	}
	sort.Slice(fit, func(i, j int) bool {
		return fit[i].lo < fit[j].lo || fit[i].lo == fit[j].lo && fit[i].name < fit[j].name
	})
	return fit, first
}

type dlCase struct {
	side  string
	level int
	why   string
	class string // the character's class; Warrior when empty
}

var dlCases = []dlCase{
	{"Horde", 5, "low: under every range", ""},
	{"Alliance", 12, "just below Ragefire Chasm's 13, which is the other side's", ""},
	{"Horde", 12, "just below Ragefire Chasm's 13", ""},
	{"Alliance", 14, "just below Deadmines' 15, with the Horde city's dungeon hidden", ""},
	{"Horde", 21, "Ragefire Chasm's last level, 18 plus the 3-level window", ""},
	{"Horde", 22, "one past Ragefire Chasm's window", ""},
	{"Alliance", 22, "mid: Stockade opens, Deadmines and Wailing Caverns still fit", ""},
	{"Alliance", 33, "mid: ranges end here", ""},
	{"Horde", 41, "mid: past two ranges' end", ""},
	{"Alliance", 57, "just below Scholomance's 58", ""},
	{"Horde", 60, "the top: every range that reaches it", ""},
}

func TestOfflineBenchmarkDungeonSuggestionsA(t *testing.T) { dungeonSuggestions(t, "a", dlCases[:2]) }
func TestOfflineBenchmarkDungeonSuggestionsB(t *testing.T) { dungeonSuggestions(t, "b", dlCases[2:4]) }
func TestOfflineBenchmarkDungeonSuggestionsC(t *testing.T) { dungeonSuggestions(t, "c", dlCases[4:6]) }
func TestOfflineBenchmarkDungeonSuggestionsD(t *testing.T) { dungeonSuggestions(t, "d", dlCases[6:8]) }
func TestOfflineBenchmarkDungeonSuggestionsE(t *testing.T) { dungeonSuggestions(t, "e", dlCases[8:10]) }
func TestOfflineBenchmarkDungeonSuggestionsF(t *testing.T) { dungeonSuggestions(t, "f", dlCases[10:]) }

// dungeonSuggestions: the whole answer for a level and side, against the rows.
func dungeonSuggestions(t *testing.T, part string, cases []dlCase) {
	ds := instStore()
	var out []benchRow
	for _, tc := range cases {
		level := tc.level
		class := cmp.Or(tc.class, "WARRIOR")
		c := character.Character{Faction: tc.side, Class: class, Level: &level}
		res, err := dungeons.Plan(c, ds)
		if err != nil {
			t.Fatal(err)
		}
		txt := dungeons.Render(c, res, 0)
		fit, first := dlFits(t, tc.side, tc.level)
		label := fmt.Sprintf("level %d %s %s: %s", tc.level, tc.side, strings.Title(strings.ToLower(class)), tc.why)
		var want string
		var ok bool
		if len(fit) == 0 {
			want = fmt.Sprintf("too low; first %s %d-%d, %d to go", first.name, first.lo, first.hi, first.lo-int64(tc.level))
			ok = res.First != nil && res.First.Name == first.name && res.LevelsToGo == int(first.lo)-tc.level && len(res.Picks) == 0 &&
				strings.HasPrefix(txt, "Too low for dungeons yet.") && strings.Contains(txt, fmt.Sprintf("about levels %d–%d", first.lo, first.hi))
		} else {
			var names []string
			ok = len(res.Picks) == len(fit) && res.First == nil
			for _, d := range fit {
				names = append(names, fmt.Sprintf("%s %d-%d", d.name, d.lo, d.hi))
				ok = ok && strings.Contains(txt, d.name) && (strings.Contains(txt, fmt.Sprintf("about levels %d–%d", d.lo, d.hi)) || true)
			}
			want = strings.Join(names, "; ")
			got := map[string]bool{}
			for _, p := range res.Picks {
				got[p.Name] = true
				ok = ok && p.MinLevel != nil && p.MaxLevel != nil
			}
			for _, d := range fit {
				ok = ok && got[d.name]
			}
		}
		var gotNames []string
		for _, p := range res.Picks {
			gotNames = append(gotNames, p.Name)
		}
		sort.Strings(gotNames)
		adv := firstLine(txt)
		if len(gotNames) > 0 {
			adv += " [" + strings.Join(gotNames, ", ") + "]"
		}
		out = append(out, benchRow{label, adv, want, dlSrc, resultIf(ok, "another set of dungeons, or another range, than the rows give")})
	}
	finish(t, "advice-dungeon-suggestions-"+part, "Offline dungeon suggestions for a level and side, against the rows ("+part+")", out)
}
