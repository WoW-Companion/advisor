package route

import (
	"slices"
	"strings"
	"testing"
)

// stlPlan is a plan shaped like a level 34 rogue's Stranglethorn run: a north camp, hills, two troll camps
// and Booty Bay in the south with the boat exit. Steps are listed in a crossing order (north, south, north).
func stlPlan() Plan {
	const m = 1434
	st := func(n int, kind string, q int, label string, x, y float64, place string, needs ...int) Stop {
		if needs == nil {
			needs = []int{}
		}
		return Stop{N: n, Kind: kind, QuestID: q, Quest: "Quest " + string(rune('0'+q%10)), Label: label, Map: m, X: x, Y: y, Place: place, Needs: needs}
	}
	p := Plan{Character: "Hero", Zone: "Stranglethorn Vale", Start: &Point{Map: m, X: 40, Y: 12}, Exit: &Exit{Label: "Boat to Ratchet", Map: m, X: 27, Y: 78, Via: "boat"}}
	p.Steps = []Stop{
		st(1, KindPickup, 1, "Pick up Tiger Mastery from Ajeck Rouack", 40, 10, "Nesingwary's Expedition"),
		st(2, KindPickup, 2, "Pick up Raptor Mastery from Ajeck Rouack", 40, 10, "Nesingwary's Expedition"),
		st(3, KindObjective, 1, "Kill 10 Tigers", 43, 13, "Nesingwary's Expedition", 1),
		st(4, KindObjective, 2, "Kill 10 Raptors", 41, 14, "Nesingwary's Expedition", 2),
		st(5, KindPickup, 3, "Pick up Hill Trouble from Hillsbrad Scout", 30, 38, "Mistvale Valley"),
		st(6, KindObjective, 3, "Kill 8 Hill Bears", 32, 41, "Mistvale Valley", 5),
		st(7, KindObjective, 4, "Kill 8 Hill Cats", 29, 40, "Mistvale Valley"),
		st(8, KindObjective, 5, "Collect 6 Troll Totems", 36, 60, "Bloodsail Camp"),
		st(9, KindObjective, 6, "Kill 6 Trolls", 38, 62, "Bloodsail Camp"),
		st(10, KindPickup, 7, "Pick up Booty Run from Baron Revilgaz", 27, 77, "Booty Bay"),
		st(11, KindTurnIn, 8, "Turn in Cannons to Baron Revilgaz", 27, 77, "Booty Bay", 8),
		st(12, KindTurnIn, 9, "Turn in Parley to Baron Revilgaz", 27, 77, "Booty Bay"),
		st(13, KindTurnIn, 1, "Turn in Tiger Mastery to Ajeck Rouack", 40, 10, "Nesingwary's Expedition", 3),
		st(14, KindTurnIn, 2, "Turn in Raptor Mastery to Ajeck Rouack", 40, 10, "Nesingwary's Expedition", 4),
		st(15, KindErrand, 0, "Repair at Booty Bay", 28, 76, "Booty Bay"),
	}
	p.Steps[14].Errand = "repair"
	return p
}

func TestAreasForAStranglethornShapedZone(t *testing.T) {
	p := stlPlan()
	buildAreas(&p)
	if len(p.Areas) != 4 {
		t.Fatalf("want 4 areas, got %d: %+v", len(p.Areas), p.Areas)
	}
	var names []string
	for i, a := range p.Areas {
		names = append(names, a.Name)
		if a.ID != string(rune('A'+i)) {
			t.Errorf("area %d is lettered %q", i, a.ID)
		}
	}
	want := []string{"Nesingwary's Expedition", "Mistvale Valley", "Bloodsail Camp", "Booty Bay"}
	if !slices.Equal(names, want) {
		t.Errorf("names %v, want %v", names, want)
	}
	last := p.Areas[len(p.Areas)-1]
	if !last.Exit || last.Name != "Booty Bay" {
		t.Errorf("the exit area is not last: %+v", last)
	}
	// No backtracking: the y of each area centre only grows (the run goes north to south).
	for i := 1; i < len(p.Areas); i++ {
		if p.Areas[i].Y < p.Areas[i-1].Y {
			t.Errorf("area %s doubles back", p.Areas[i].ID)
		}
	}
	for _, s := range p.Steps {
		if s.Area == "" {
			t.Errorf("step %d has no area", s.N)
		}
	}
}

func TestAreaTasksMergeTheSameNPCAndGroupHunts(t *testing.T) {
	p := stlPlan()
	buildAreas(&p)
	a := p.Areas[0]
	var labels []string
	for _, tk := range a.Tasks {
		labels = append(labels, tk.Label)
	}
	got := strings.Join(labels, " | ")
	if !strings.Contains(got, "(Ajeck Rouack)") {
		t.Errorf("tasks %s", got)
	}
	turnins, hunts := 0, 0
	for _, tk := range a.Tasks {
		switch tk.Kind {
		case KindTurnIn:
			turnins++
			if tk.N != 2 {
				t.Errorf("the two turn-ins at one NPC are not merged: %+v", tk)
			}
		case "hunt":
			hunts++
			if tk.N != 2 || tk.Radius <= 0 {
				t.Errorf("hunt %+v", tk)
			}
		}
	}
	if turnins != 1 || hunts != 1 {
		t.Errorf("want one merged turn-in and one hunt, got %d and %d: %s", turnins, hunts, got)
	}
	// The repair errand is a task of Booty Bay.
	last := p.Areas[3]
	found := false
	for _, tk := range last.Tasks {
		found = found || tk.Kind == "errand"
	}
	if !found {
		t.Errorf("Booty Bay tasks %+v", last.Tasks)
	}
}

func TestAreaOrderRespectsADependencyAcrossAreas(t *testing.T) {
	p := stlPlan()
	// The Hill Trouble turn-in is in the south, and a hill objective needs it: Booty Bay would come first
	// from a start in the south, but the dependency keeps the hills before Booty Bay.
	p.Start = &Point{Map: 1434, X: 27, Y: 70}
	p.Steps[5].Needs = []int{5}
	p.Steps = append(p.Steps, Stop{N: 16, Kind: KindTurnIn, QuestID: 3, Quest: "Quest 3", Label: "Turn in Hill Trouble to Hillsbrad Scout", Map: 1434, X: 30, Y: 38, Place: "Mistvale Valley", Needs: []int{6}})
	buildAreas(&p)
	pos := map[int]int{}
	for i, a := range p.Areas {
		for _, n := range a.Steps {
			pos[n] = i
		}
	}
	for _, s := range p.Steps {
		for _, n := range s.Needs {
			if pos[n] > pos[s.N] {
				t.Errorf("step %d (area %d) comes before its need %d (area %d)", s.N, pos[s.N], n, pos[n])
			}
		}
	}
	if !p.Areas[len(p.Areas)-1].Exit {
		t.Error("the exit area is not last")
	}
}

func TestAreaDependencyThatOrderCannotMeetMovesTheTask(t *testing.T) {
	p := stlPlan()
	// The exit area must be last, so a Booty Bay prerequisite of a north step moves that step south.
	p.Steps[2].Needs = []int{1, 10}
	buildAreas(&p)
	if p.Steps[2].Area != p.Steps[9].Area {
		t.Errorf("step 3 is in %s, its need (step 10) in %s", p.Steps[2].Area, p.Steps[9].Area)
	}
}

func TestAreasKeepStepsAndWriteTheTable(t *testing.T) {
	p := stlPlan()
	buildAreas(&p)
	if len(p.Steps) != 15 || p.Steps[0].N != 1 {
		t.Fatalf("steps changed: %d", len(p.Steps))
	}
	lua := Envelope{Generated: 1, Plans: []Plan{p}}.Lua()
	for _, w := range []string{`schema = "1.9"`, `area = "D"`, `areas = {`, `{ id = "D", name = "Booty Bay"`, `exit = true`, `kind = "hunt"`} {
		if !strings.Contains(lua, w) {
			t.Errorf("Plan.lua lacks %q", w)
		}
	}
	// An older addon reads only the keys it knows: every step line still has them.
	for _, s := range strings.Split(lua, "\n") {
		if strings.Contains(s, "kind = \"pickup\"") && !strings.Contains(s, "label = ") {
			t.Errorf("step line lost a key: %s", s)
		}
	}
	if got := NextArea(p); got != "Next: Nesingwary's Expedition, 3 tasks" && !strings.HasPrefix(got, "Next: Nesingwary's Expedition, ") {
		t.Errorf("next = %q", got)
	}
	if r := Render(p, 5); !strings.HasPrefix(r, "Next: Nesingwary's Expedition") {
		t.Errorf("Render: %q", r)
	}
}
