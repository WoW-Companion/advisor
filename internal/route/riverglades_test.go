package route

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
)

func TestHordeRouteFromUndercityReachesRiverglades(t *testing.T) {
	ix := &questie.Index{Quests: map[int]*questie.Quest{}, Npcs: map[int]questie.Entity{}, Objects: map[int]questie.Entity{},
		Areas: map[int]questie.Area{1: {UIMap: 2548, Zone: "Riverglades"}, 2: {UIMap: 1, Zone: "Undercity"}}}
	lvl := 40
	c := character.Character{Name: "Hero", Faction: "Horde", Class: "ROGUE", Level: &lvl, Location: &character.Location{Zone: "Undercity"}, Seen: &character.Observed{}}
	r := Travel(c, ix, Options{}, "", "Riverglades")
	if !r.Found || len(r.Legs) == 0 || r.Legs[len(r.Legs)-1].To != "Riverglades" {
		t.Fatalf("%+v", r)
	}
	if strings.Contains(r.Text(), "does not join") {
		t.Errorf("text %s", r.Text())
	}
}

func TestRivergladesBorders(t *testing.T) {
	g := newGraph(character.Character{})
	for _, z := range []string{"redridge mountains", "badlands", "burning steppes", "swamp of sorrows"} {
		if _, _, ok := g.route("riverglades", z, nil); !ok {
			t.Errorf("no route to %s", z)
		}
	}
	legs, _, ok := g.route("tanaris", "riverglades", nil)
	if !ok || len(legs) != 1 || legs[0].e.via != "boat" {
		t.Errorf("boat %+v", legs)
	}
}
