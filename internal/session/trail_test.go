package session

import (
	"math"
	"testing"
	"time"

	"github.com/WoW-Companion/advisor/internal/route"
)

// ringTrails walks the left column, the top and bottom rows and the right column of map m: a U with unwalked
// ground inside it.
func ringTrails(m, extra int) *route.Trails {
	t := &route.Trails{}
	for i := 0; i < 100; i++ {
		t.Add(m, 5, i)
		t.Add(m, i, 95)
		t.Add(m, i, 2)
		t.Add(m, 95, i)
	}
	for i := 0; i < extra; i++ {
		t.Add(m, 10+i%80, 10+i/80)
	}
	return t
}

func straightSecs(in In, a, b route.Point) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y) * MapYards / 100 * PathFactor / in.speed()
}

func TestWalkSecsGoesRoundUnwalkedGround(t *testing.T) {
	in := fixture()
	a, b := route.Point{Map: 1, X: 5, Y: 50}, route.Point{Map: 1, X: 95, Y: 50}
	before := in.WalkSecs(a, b)
	in.Route.UseTrails(ringTrails(1, 0), nil)
	after := in.WalkSecs(a, b)
	if after <= before {
		t.Fatalf("walk %.0fs over the trails is not longer than %.0fs straight", after, before)
	}
	want := in.Route.WalkPct(1, a.X, a.Y, b.X, b.Y) * MapYards / 100 * PathFactor / in.speed()
	if after != want {
		t.Fatalf("walk %.1fs differs from the plan's leg %.1fs", after, want)
	}
	t.Logf("NOW/NEXT walk %.0fs straight, %.0fs over the trail", before, after)
}

func TestWalkSecsUnchangedWithoutUsableTrails(t *testing.T) {
	a, b := route.Point{Map: 1, X: 5, Y: 50}, route.Point{Map: 1, X: 95, Y: 50}
	sparse := &route.Trails{}
	for i := 0; i < route.MinTrailCells-1; i++ {
		sparse.Add(1, i%100, i/100)
	}
	other := ringTrails(2, 0) // plenty of cells, on another map
	for name, tr := range map[string]*route.Trails{"no plan trails": nil, "empty": {}, "under the threshold": sparse, "other map": other} {
		in := fixture()
		in.Route.UseTrails(tr, nil)
		if got, want := in.WalkSecs(a, b), straightSecs(in, a, b); got != want {
			t.Errorf("%s: walk %v, want the straight %v", name, got, want)
		}
	}
	in := fixture() // a plan that never had a walker
	if got, want := in.WalkSecs(a, b), straightSecs(in, a, b); got != want {
		t.Errorf("no walker: walk %v, want %v", got, want)
	}
	in.Route.UseTrails(ringTrails(1, 0), nil)
	if got := in.WalkSecs(a, route.Point{Map: 2, X: 95, Y: 50}); got != 0 {
		t.Errorf("across maps = %v, want 0", got)
	}
}

func TestPlanUnchangedUnderThreshold(t *testing.T) {
	plain := Plan(fixture(), 60)
	in := fixture()
	sparse := &route.Trails{}
	for i := 0; i < route.MinTrailCells-1; i++ {
		sparse.Add(1, i%100, i/100)
	}
	in.Route.UseTrails(sparse, nil)
	got := Plan(in, 60)
	if got.Seconds != plain.Seconds || len(got.Steps) != len(plain.Steps) {
		t.Fatalf("under the threshold the plan changed: %v vs %v", got.Seconds, plain.Seconds)
	}
}

func TestTrailWalkTimesStayInBudget(t *testing.T) {
	in := fixture()
	in.Route.UseTrails(ringTrails(1, 200), nil)
	start := time.Now()
	Plan(in, 60)
	Plan(in, 60) // the second plan reuses the cached walks
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("two plans over a trail took %v", d)
	}
}
