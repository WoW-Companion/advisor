package route

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
)

// travelWorld has a flight master in Arathi Highlands and Badlands (Gorrik) and a character in Orgrimmar who has opened
// only the Arathi one.
func travelWorld(faction string, known ...int64) (*questie.Index, character.Character) {
	ix := &questie.Index{Quests: map[int]*questie.Quest{}, Npcs: map[int]questie.Entity{}, Objects: map[int]questie.Entity{},
		Areas: map[int]questie.Area{1: {UIMap: 1, Zone: "Arathi Highlands", Sub: "Hammerfall"}, 2: {UIMap: 2, Zone: "Badlands", Sub: "Kargath"},
			3: {UIMap: 3, Zone: "Hillsbrad Foothills", Sub: "Tarren Mill"}}}
	ix.Npcs[10] = questie.Entity{Name: "Urda", Flags: questie.FlagFlightMaster, Spawns: []questie.Spawn{{Area: 1, X: 10, Y: 10}}}
	ix.Npcs[11] = questie.Entity{Name: "Gorrik", Flags: questie.FlagFlightMaster, Spawns: []questie.Spawn{{Area: 2, X: 10, Y: 10}}}
	ix.Npcs[12] = questie.Entity{Name: "Innkeeper Shay", Flags: questie.FlagInnkeeper, Spawns: []questie.Spawn{{Area: 3, X: 60, Y: 20}}}
	lvl := 33
	c := character.Character{Name: "Hero", Faction: faction, Class: "ROGUE", Level: &lvl, Location: &character.Location{Zone: "Orgrimmar"}, Seen: &character.Observed{}}
	for _, n := range known {
		m, name := 1, "Urda"
		if n == 11 {
			m, name = 2, "Gorrik"
		}
		c.Seen.Flights = append(c.Seen.Flights, character.SeenFlight{NPC: n, Name: name, Map: m, T: 1})
	}
	return ix, c
}

func modes(r TravelRoute) string {
	var m []string
	for _, l := range r.Legs {
		m = append(m, l.Mode+":"+l.To)
	}
	return strings.Join(m, ",")
}

func TestTravelOrgrimmarToBadlandsUsesTheKnownArathiPoint(t *testing.T) {
	ix, c := travelWorld("Horde", 10)
	r := Travel(c, ix, Options{}, "", "Badlands")
	if !r.Found || modes(r) != "zeppelin:Undercity,fly:Arathi Highlands,walk:Badlands" {
		t.Fatalf("%+v", r)
	}
	walk := r.Legs[2]
	got := ""
	for _, z := range walk.Zones {
		got += z.Zone + "=" + z.Territory + " "
	}
	if got != "Wetlands=hostile Loch Modan=hostile Badlands=contested " {
		t.Errorf("zones %q", got)
	}
	if len(r.Learn) != 1 || !strings.Contains(r.Learn[0], "Gorrik") {
		t.Errorf("learn %v", r.Learn)
	}
	if r.Faster == nil || r.Faster.Minutes >= r.Minutes || !strings.Contains(r.Faster.Learn, "Gorrik") {
		t.Errorf("faster %+v", r.Faster)
	}
	txt := r.Text()
	for _, w := range []string{"Zeppelin from Orgrimmar to Undercity", "Wetlands is enemy territory", "Loch Modan is enemy territory", "Learn on arrival"} {
		if !strings.Contains(txt, w) {
			t.Errorf("text lacks %q:\n%s", w, txt)
		}
	}
}

func TestTravelKnownBadlandsPointIsDirect(t *testing.T) {
	ix, c := travelWorld("Horde", 10, 11)
	r := Travel(c, ix, Options{}, "Orgrimmar", "Gorrik")
	if modes(r) != "zeppelin:Undercity,fly:Badlands" || len(r.Learn) != 0 || r.Faster != nil {
		t.Fatalf("%s %+v", modes(r), r)
	}
}

func TestTravelAllianceGetsNoHordeZeppelins(t *testing.T) {
	ix, c := travelWorld("Alliance", 10)
	c.Location.Zone = "Undercity"
	r := Travel(c, ix, Options{}, "", "Stranglethorn Vale")
	for _, l := range r.Legs {
		if l.Mode == "zeppelin" {
			t.Errorf("zeppelin for an Alliance character: %+v", r.Legs)
		}
	}
}

func TestTravelUsesTheReadyHearthstoneWhenFaster(t *testing.T) {
	ix, c := travelWorld("Horde", 10)
	c.Hearth = "Tarren Mill"
	zero, yes := 0, true
	c.HearthHave, c.HearthReadyIn = &yes, &zero
	r := Travel(c, ix, Options{}, "", "Badlands")
	if len(r.Legs) == 0 || r.Legs[0].Mode != ModeHearth {
		t.Fatalf("%s", modes(r))
	}
	cold := 600
	c.HearthReadyIn = &cold
	if r = Travel(c, ix, Options{}, "", "Badlands"); r.Legs[0].Mode == ModeHearth {
		t.Errorf("hearthstone on cooldown used: %s", modes(r))
	}
}

// walkGeo lays Stranglethorn Vale, Duskwood and Redridge Mountains out in a row going north.
func walkGeo() *Geo {
	g := &Geo{Bounds: map[int]Bound{
		1: {Map: 1, Name: "Stranglethorn Vale", MinX: 0, MaxX: 1000, MinY: 0, MaxY: 1000},
		2: {Map: 2, Name: "Duskwood", MinX: 1000, MaxX: 2000, MinY: 0, MaxY: 1000},
		3: {Map: 3, Name: "Redridge Mountains", MinX: 2000, MaxX: 3000, MinY: 0, MaxY: 1000},
	}, Overrides: []Override{}}
	g.finish()
	return g
}

func TestTravelWalkStepsAreTheLegSteps(t *testing.T) {
	ix, c := travelWorld("Alliance")
	c.Location = &character.Location{Zone: "Stranglethorn Vale"}
	r := Travel(c, ix, Options{Geo: walkGeo()}, "", "Redridge Mountains")
	if !r.Found || len(r.Legs) == 0 || r.Legs[len(r.Legs)-1].Mode != ModeWalk {
		t.Fatalf("%+v", r)
	}
	want := r.Legs[len(r.Legs)-1].Steps
	if len(want) != 3 {
		t.Fatalf("steps %q", want)
	}
	if got := r.WalkSteps(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("walk steps %q, want %q", got, want)
	}
}

func TestTravelWalkStepsEmptyWithoutBoundsOrWalking(t *testing.T) {
	ix, c := travelWorld("Horde", 10)
	if s := Travel(c, ix, Options{}, "", "Badlands").WalkSteps(); s != nil {
		t.Errorf("no map bounds: %q", s)
	}
	if s := (TravelRoute{Legs: []TravelLeg{{Mode: ModeFly, Text: "Fly"}}}).WalkSteps(); s != nil {
		t.Errorf("flight only: %q", s)
	}
}
