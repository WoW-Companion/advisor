package route

import (
	"strings"
	"testing"
)

// testGeo is three zones: D, R to its east (touching) and N north of R. x grows north, y grows west.
func testGeo() *Geo {
	g := &Geo{Bounds: map[int]Bound{
		1: {Map: 1, Name: "Dee", MinX: 0, MaxX: 1000, MinY: 0, MaxY: 1000},
		2: {Map: 2, Name: "Arr", MinX: 0, MaxX: 1000, MinY: -1000, MaxY: 0},
		3: {Map: 3, Name: "Enn", MinX: 1000, MaxX: 2000, MinY: -1000, MaxY: 0},
	}, Overrides: []Override{}}
	g.finish()
	return g
}

func TestCrossingTouchingAndOverlapping(t *testing.T) {
	g := testGeo()
	ax, ay, bx, by, ok := g.crossing(1, 2)
	if !ok || ax != 100 || ay != 50 || bx != 0 || by != 50 {
		t.Errorf("touching: %v %v %v %v %v", ax, ay, bx, by, ok)
	}
	g.Bounds[2] = Bound{Map: 2, Name: "Arr", MinX: 0, MaxX: 1000, MinY: -600, MaxY: 200} // overlaps D by 200 yards in y
	ax, ay, bx, by, ok = g.crossing(1, 2)
	if !ok || ax != 90 || ay != 50 || bx != 12.5 || by != 50 { // overlap y 0..200: middle 100 yards west of the east edge
		t.Errorf("overlapping: %v %v %v %v %v", ax, ay, bx, by, ok)
	}
}

func TestCrossingAcrossAGapStaysOnBothMaps(t *testing.T) {
	g := testGeo()
	g.Bounds[2] = Bound{Map: 2, Name: "Arr", MinX: 0, MaxX: 1000, MinY: -1400, MaxY: -200} // 200 yards of gap east of Dee
	ax, ay, bx, by, ok := g.crossing(1, 2)
	if !ok || ax != 100 || ay != 50 || bx != 0 || by != 50 { // each point on its own map's edge, not at the gap's middle
		t.Errorf("east gap: %v %v %v %v %v", ax, ay, bx, by, ok)
	}
	g.Bounds[2] = Bound{Map: 2, Name: "Arr", MinX: 1200, MaxX: 2200, MinY: 0, MaxY: 1000} // 200 yards of gap north of Dee
	ax, ay, bx, by, ok = g.crossing(1, 2)
	if !ok || ax != 50 || ay != 0 || bx != 50 || by != 100 {
		t.Errorf("north gap: %v %v %v %v %v", ax, ay, bx, by, ok)
	}
	if got := g.directions([]string{"Dee", "Arr"}, nil, nil); len(got) != 2 || got[0] != "north through Dee to about (50, 0)" || got[1] != "into Arr, entering at about (50, 100)" {
		t.Errorf("directions %q", got)
	}
}

func TestDirectionsThreeZones(t *testing.T) {
	g := testGeo()
	got := g.directions([]string{"Dee", "Arr", "Enn"}, nil, nil)
	want := []string{
		"east through Dee to about (100, 50)",
		"north-east through Arr to about (50, 0)",
		"into Enn, entering at about (50, 100)",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q", got)
	}
	got = g.directions([]string{"Dee", "Arr"}, &[2]float64{10, 50}, &[2]float64{30, 50})
	if len(got) != 2 || got[0] != "east through Dee to about (100, 50)" || got[1] != "east through Arr to about (30, 50)" {
		t.Errorf("with ends: %q", got)
	}
}

func TestDirectionsLandmark(t *testing.T) {
	g := testGeo()
	g.marks = map[int][]landmark{1: {{"Nearby Hamlet", 95, 45}, {"Far Keep", 10, 10}}}
	got := g.directions([]string{"Dee", "Arr"}, nil, nil)
	if !strings.Contains(got[0], ", past Nearby Hamlet") || strings.Contains(got[0], "Far Keep") {
		t.Errorf("near landmark: %q", got[0])
	}
	g.marks = map[int][]landmark{1: {{"Far Keep", 10, 10}}}
	if got = g.directions([]string{"Dee", "Arr"}, nil, nil); strings.Contains(got[0], "past") {
		t.Errorf("far landmark named: %q", got[0])
	}
}

func TestDirectionsMissingBoundsKeepsPlainText(t *testing.T) {
	g := testGeo()
	if g.directions([]string{"Dee", "Nowhere"}, nil, nil) != nil {
		t.Error("a zone without a bounds row got directions")
	}
	legs := []leg{{from: "Dee", to: "Nowhere", e: edge{kind: edgeWalk}}}
	if text, _ := legsText(legs, nil, nil, nil, g); text != "Walk or ride to Nowhere" {
		t.Errorf("text %q", text)
	}
	legs = []leg{{from: "Dee", to: "Arr", e: edge{kind: edgeWalk}}}
	if text, _ := legsText(legs, nil, nil, nil, g); !strings.HasPrefix(text, "East through Dee") {
		t.Errorf("with bounds %q", text)
	}
}

func TestCrossingOverrideWins(t *testing.T) {
	g := testGeo()
	g.Overrides = []Override{{A: 2, B: 1, AX: 5, AY: 6, BX: 7, BY: 8}}
	ax, ay, bx, by, ok := g.crossing(1, 2)
	if !ok || ax != 7 || ay != 8 || bx != 5 || by != 6 {
		t.Errorf("override: %v %v %v %v %v", ax, ay, bx, by, ok)
	}
}
