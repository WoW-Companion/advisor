package route

import (
	"fmt"
	"testing"
	"time"
)

const trailMap = 1443

// ringTrails walks the left column, the top and bottom rows and the right column of a zone map: a U with open
// ground (cost 4) inside it.
func ringTrails(m int) *Trails {
	t := &Trails{}
	for i := 0; i < trailSide; i++ {
		t.Add(m, 5, i)
		t.Add(m, i, 95)
		t.Add(m, i, 2)
		t.Add(m, 95, i)
	}
	return t
}

// areaPlan has one pick-up per point, far enough apart to be one area each, starting at (5, 10).
func areaPlan(m int, pts [][2]float64) Plan {
	p := Plan{Character: "Hero", Zone: "Desolace", Start: &Point{Map: m, X: 5, Y: 10}}
	for i, pt := range pts {
		n := i + 1
		p.Steps = append(p.Steps, Stop{N: n, Kind: KindPickup, QuestID: n, Quest: fmt.Sprintf("Quest %d", n), Label: fmt.Sprintf("Pick up Quest %d from Npc %d", n, n),
			Map: m, X: pt[0], Y: pt[1], Place: fmt.Sprintf("Place %d", n), Needs: []int{}})
	}
	return p
}

func areaOrder(p Plan) []int {
	var out []int
	for _, a := range p.Areas {
		out = append(out, int(a.X))
	}
	return out
}

func areasOver(p Plan, tr *Trails) Plan {
	saved := areaRenumber
	areaRenumber = false
	defer func() { areaRenumber = saved }()
	p.walk = newWalker(tr, nil)
	buildAreasIn(&p, false)
	return p
}

// Three areas: C west on the corridor, D in the open middle, E south-east on the far corridor. From the start the
// straight line likes the middle first; the ground the player walked goes down the west road and along the south.
var desolace = [][2]float64{{5, 85}, {50, 40}, {95, 85}}

func TestTrailWallMakesAreaOrderGoRound(t *testing.T) {
	straight := areaOrder(areasOver(areaPlan(trailMap, desolace), nil))
	walked := areaOrder(areasOver(areaPlan(trailMap, desolace), ringTrails(trailMap)))
	if fmt.Sprint(straight) == fmt.Sprint(walked) {
		t.Fatalf("the trails changed nothing: %v", walked)
	}
	if fmt.Sprint(walked) != "[5 95 50]" && fmt.Sprint(walked) != "[5 50 95]" {
		t.Fatalf("walked order = %v", walked)
	}
	p := areasOver(areaPlan(trailMap, desolace), ringTrails(trailMap))
	if p.Areas[0].Travel == "" || p.Areas[0].Eta <= 0 {
		t.Fatalf("no leg: %+v", p.Areas[0])
	}
}

func TestTrailWalkIsLongerAroundThanStraight(t *testing.T) {
	w := newWalker(ringTrails(trailMap), nil)
	got := w.pct(trailMap, 5, 50, 95, 50)   // down the corridor, along the bottom, up again
	straight := dist(5, 50, 95, 50)         // over the open middle at the same cost per cell
	open := w.pct(trailMap, 20, 20, 60, 20) // all unwalked: four times the straight line
	if open < 3.9*dist(20, 20, 60, 20) || got <= straight {
		t.Fatalf("around = %.1f straight = %.1f open = %.1f", got, straight, open)
	}
	if got >= 4*straight {
		t.Fatalf("the corridor saved nothing: %.1f", got)
	}
}

func TestSparseTrailKeepsStraightLines(t *testing.T) {
	tr := &Trails{}
	for i := 0; i < MinTrailCells-1; i++ {
		tr.Add(trailMap, i%100, i/100)
	}
	if tr.usable(trailMap) {
		t.Fatal("under the minimum is usable")
	}
	p := areaPlan(trailMap, desolace)
	if got, want := areasOver(p, tr).Areas, areasOver(p, nil).Areas; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("a sparse zone changed the areas:\n%v\n%v", got, want)
	}
	tr.Add(trailMap, 99, 99)
	if !tr.usable(trailMap) {
		t.Fatal("the minimum is not usable")
	}
}

func TestNoTrailsIsToday(t *testing.T) {
	p := areaPlan(trailMap, desolace)
	if fmt.Sprint(areasOver(p, nil).Areas) != fmt.Sprint(areasOver(p, &Trails{}).Areas) {
		t.Fatal("empty trails differ from none")
	}
	if got := ParseTrails(`WoWCompanionDB = { characters = {} }`); got != nil {
		t.Fatalf("a save without trails parsed to %v", got)
	}
	var w *walker
	if w.pct(trailMap, 1, 2, 30, 40) != dist(1, 2, 30, 40) {
		t.Fatal("nil walker is not the straight line")
	}
}

func TestParseTrails(t *testing.T) {
	text := `WoWCompanionDB = { trails = { [1443] = { v = 1, cells = { [1005] = true, [1006] = true, [99] = false, [20000] = true } } } }`
	tr := ParseTrails(text)
	if tr == nil || tr.count[1443] != 2 || !tr.cells[1443][10*100+5] || tr.cells[1443][99] {
		t.Fatalf("parsed %+v", tr)
	}
}

func TestTrailPlanBuildStaysInBudget(t *testing.T) {
	full := &Trails{}
	maps := []int{1443, 1444, 1445}
	for _, m := range maps {
		for c := 0; c < trailSide*trailSide; c++ {
			full.Add(m, c%trailSide, c/trailSide)
		}
	}
	var pts [][2]float64
	for i := 0; i < 24; i++ {
		pts = append(pts, [2]float64{float64(8 + (i*37)%85), float64(8 + (i*53)%85)})
	}
	start := time.Now()
	for _, m := range maps {
		areasOver(areaPlan(m, pts), full)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("three full-grid zones took %v", d)
	}
}
