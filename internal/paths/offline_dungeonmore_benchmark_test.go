package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/store"
)

// More cases of the offline dungeon-suggestion benchmark (offline_dungeonlevels_benchmark_test.go): the levels, sides and classes it did not play,
// and the group size and entrance zone the answer words for every dungeon of the table. The size reference is the game's, written apart from
// the planner: every dungeon is a five-player one, but Blackrock Spire, whose lower part takes five and upper part ten. The client's
// table holds a cap of 10 for most five-player dungeons and 20 for Sunken Temple; the answer must say five, never the cap.

var dlMoreCases = []dlCase{
	{"Alliance", 8, "low: Deadmines is 7 levels away", "MAGE"},
	{"Horde", 15, "Ragefire Chasm, Deadmines and Wailing Caverns open together", "PRIEST"},
	{"Alliance", 18, "the Horde city's Ragefire Chasm is hidden; Shadowfang Keep opens", "PALADIN"},
	{"Horde", 28, "Scarlet Monastery opens; Gnomeregan and Razorfen Kraul are in range", "ROGUE"},
	{"Alliance", 38, "Scarlet Monastery's last level, Uldaman and Razorfen Downs open", "HUNTER"},
	{"Horde", 45, "Maraudon and Zul'Farrak open as Uldaman and Razorfen Downs end", "DRUID"},
	{"Alliance", 52, "Blackrock Depths and Sunken Temple open, Maraudon's last level", "WARLOCK"},
	{"Horde", 59, "Scholomance and Stratholme open beside the Blackrock dungeons", "SHAMAN"},
	{"Alliance", 1, "a new character is told to keep questing", "WARRIOR"},
	{"Horde", 40, "Maraudon opens; Scarlet Monastery is past its window", "MAGE"},
}

func TestOfflineBenchmarkDungeonSuggestionsG(t *testing.T) {
	dungeonSuggestions(t, "g", dlMoreCases[:4])
}
func TestOfflineBenchmarkDungeonSuggestionsH(t *testing.T) {
	dungeonSuggestions(t, "h", dlMoreCases[4:7])
}
func TestOfflineBenchmarkDungeonSuggestionsI(t *testing.T) {
	dungeonSuggestions(t, "i", dlMoreCases[7:])
}

// dmSize is the number of players the game's dungeon takes, in the words the answer uses for it; the table's cap is not the size.
func dmSize(name string) string {
	if name == "Blackrock Spire" {
		return "5 players in Lower Blackrock Spire, 10 in Upper"
	}
	return "5 players"
}

// dungeonGroupSize: the plan for each dungeon of the table, asked by name, says where its entrance is
// and the party it takes.
func TestOfflineBenchmarkDungeonGroupSizeA(t *testing.T) { dungeonGroupSize(t, "a", 0, 7) }
func TestOfflineBenchmarkDungeonGroupSizeB(t *testing.T) { dungeonGroupSize(t, "b", 7, 14) }
func TestOfflineBenchmarkDungeonGroupSizeC(t *testing.T) { dungeonGroupSize(t, "c", 14, 99) }

func dungeonGroupSize(t *testing.T, part string, from, to int) {
	ds := instStore()
	rows, err := ds.Filter("instances", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	var out []benchRow
	var dungeonRows []store.Row
	for _, r := range rows {
		if text(r["instance_type"]) == "dungeon" && text(r["entrance_zone_name"]) != "" && r["max_players"] != nil && r["min_level"] != nil {
			dungeonRows = append(dungeonRows, r)
		}
	}
	sort.Slice(dungeonRows, func(i, j int) bool { return num(dungeonRows[i]["map_id"]) < num(dungeonRows[j]["map_id"]) })
	for _, r := range dungeonRows[min(from, len(dungeonRows)):min(to, len(dungeonRows))] {
		name, zone, cap := text(r["name"]), text(r["entrance_zone_name"]), num(r["max_players"])
		c := character.Character{Faction: "Alliance", Class: "WARRIOR"}
		pick, _, err := dungeons.Named(c, ds, nil, name)
		if err != nil || pick == nil {
			t.Fatalf("%s: %v", name, err)
		}
		txt := dungeons.RenderNamed(c, *pick, 0)
		want := fmt.Sprintf("%s (about levels %d–%d; entrance in %s; %s)", name, num(r["min_level"]), num(r["max_level"]), zone, dmSize(name))
		got := "not listed"
		for _, line := range strings.Split(txt, "\n") {
			if i := strings.Index(line, name+" ("); i >= 0 {
				got = strings.TrimSpace(line[i:])
				break
			}
		}
		ref := want
		if cap != 5 && name != "Blackrock Spire" {
			ref += fmt.Sprintf(" (the table's cap is %d)", cap)
		}
		out = append(out, benchRow{name + ": entrance, level range and party size in the answer for the dungeon", got, ref,
			dlSrc + "; game dungeon party sizes (public)", resultIf(got == want, "another entrance, range or party size than the game's")})
	}
	finish(t, "advice-dungeon-group-size-"+part, "Offline dungeon entrance, range and party size per dungeon ("+part+")", out)
}
