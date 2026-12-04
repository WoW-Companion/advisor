package paths_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/parquet-go/parquet-go"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline dungeon entrance trust benchmark: a dungeon whose dataset row only guesses its entrance zone (entrance_zone_source observed, no
// coordinates) is never worded as being in that zone; the question goes to the web search gap-filler. A row with coordinates or a client source
// gives its zone and coordinates and stays answered by the facts. Synthetic rows: no network.

const etSrc = "synthetic instances rows (entrance_zone_name, entrance_zone_source, entrance_x, entrance_y); game: the Drowned City entrance is underwater at the Vile Reef off western Stranglethorn Vale"

type etRow struct {
	MapID   int32    `parquet:"map_id"`
	Name    string   `parquet:"name"`
	Type    string   `parquet:"instance_type"`
	Players *int16   `parquet:"max_players,optional"`
	Zone    string   `parquet:"entrance_zone_name"`
	Source  string   `parquet:"entrance_zone_source"`
	X       *float64 `parquet:"entrance_x,optional"`
	Y       *float64 `parquet:"entrance_y,optional"`
}

func etStore(t *testing.T, rows []etRow) store.DataStore {
	t.Helper()
	var buf bytes.Buffer
	if err := parquet.Write(&buf, rows); err != nil {
		t.Fatal(err)
	}
	return store.New(store.ReaderSource{"instances": store.SizedReaderAt{ReaderAt: bytes.NewReader(buf.Bytes()), Size: int64(buf.Len())}})
}

// TestOfflineBenchmarkDungeonEntranceTrust: the Operator's question about the Drowned City, with its row unverified, with no row, and the same asked of a verified row.
func TestOfflineBenchmarkDungeonEntranceTrust(t *testing.T) {
	five, x, y := int16(5), 41.5, 62.25
	ds := etStore(t, []etRow{
		{1, "The Drowned City", "dungeon", &five, "Durotar", "observed", nil, nil},
		{2, "Vile Reef Hold", "dungeon", &five, "Stranglethorn Vale", "client", &x, &y},
	})
	c := ieChar(60)
	var out []benchRow
	for _, tc := range []struct {
		q, name string
		search  bool
	}{
		{"Where is the new dungeon, the Drowned City?", "The Drowned City", true},
		{"How do I get to the Drowned City?", "The Drowned City", true},
		{"Where is the Vile Reef Hold dungeon?", "Vile Reef Hold", false},
		{"Where is the Sunken Palace dungeon?", "", true}, // no row at all
	} {
		facts := ""
		if tc.name != "" {
			if p, togo, err := dungeons.Named(c, ds, nil, tc.name); err == nil && p != nil {
				facts = dungeons.RenderNamed(c, *p, togo)
			}
		}
		bad := ""
		switch {
		case ask.WebGap(tc.q, facts) != tc.search:
			bad = "the search gap-filler was not used as the trust level needs"
		case tc.search && (strings.Contains(facts, "entrance in Durotar") || strings.Contains(facts, "is in Durotar")):
			bad = "an unverified zone was stated as fact"
		case !tc.search && (!strings.Contains(facts, "Entrance position (game world x, y): 41.5, 62.2") || strings.Contains(facts, "not verified")):
			bad = "a verified entrance gave no zone and coordinates"
		}
		out = append(out, prRow(tc.q, "web search: "+map[bool]string{true: "yes", false: "no"}[ask.WebGap(tc.q, facts)], "unverified or missing entrance: search, no Durotar claim; verified: zone and coordinates", etSrc, true, bad))
	}
	finish(t, "advice-dungeon-entrance-trust", "Offline dungeon entrance trust: an unverified or missing entrance goes to search", out)
}
