package dungeons

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type entRow struct {
	MapID   int32    `parquet:"map_id"`
	Name    string   `parquet:"name"`
	Type    string   `parquet:"instance_type"`
	Players *int16   `parquet:"max_players,optional"`
	Zone    string   `parquet:"entrance_zone_name"`
	Source  string   `parquet:"entrance_zone_source"`
	X       *float64 `parquet:"entrance_x,optional"`
	Y       *float64 `parquet:"entrance_y,optional"`
}

func entStore(t *testing.T) store.DataStore {
	x, y := 41.5, 62.25
	return store.New(store.ReaderSource{"instances": table(t, []entRow{
		{1, "Sunk Vault", "dungeon", i16(5), "Durotar", "observed", nil, nil},
		{2, "Reef Hold", "dungeon", i16(5), "Stranglethorn Vale", "client", &x, &y},
		{3, "Guess Hold", "dungeon", i16(5), "Durotar", "observed-unverified", &x, &y},
	})})
}

func entText(t *testing.T, name string) string {
	t.Helper()
	p, togo, err := Named(character.Character{Name: "T", Class: "WARRIOR"}, entStore(t), nil, name)
	if err != nil || p == nil {
		t.Fatalf("%s: %v %v", name, p, err)
	}
	return RenderNamed(character.Character{Name: "T", Class: "WARRIOR"}, *p, togo)
}

func TestObservedEntranceIsNotStatedAsFact(t *testing.T) {
	got := entText(t, "Sunk Vault")
	if strings.Contains(got, "entrance in Durotar") || !strings.Contains(got, UnverifiedEntrance) || !strings.Contains(got, "guesses Durotar, not confirmed") {
		t.Errorf("unverified row:\n%s", got)
	}
}

func TestClientEntranceHasZoneAndCoordinates(t *testing.T) {
	for _, n := range []string{"Reef Hold", "Guess Hold"} { // coordinates verify an observed zone too
		if got := entText(t, n); !strings.Contains(got, "entrance in ") || !strings.Contains(got, "41.5, 62.2") || strings.Contains(got, UnverifiedEntrance) {
			t.Errorf("%s:\n%s", n, got)
		}
	}
}

func TestMissingDungeonRowIsNoPick(t *testing.T) {
	if p, _, _ := Named(character.Character{Name: "T"}, entStore(t), nil, "Drowned City"); p != nil {
		t.Errorf("a dungeon the data lacks gave %+v", p)
	}
}
