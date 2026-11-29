package ask

import "testing"

func TestTravelEnds(t *testing.T) {
	for _, tc := range []struct{ q, from, to string }{
		{"How do I go from Orgrimmar to Badlands?", "Orgrimmar", "Badlands"},
		{"how do i get to Gorrik in the Badlands", "", "Gorrik in the Badlands"},
		{"What's the fastest way to Ironforge with my hearthstone down?", "", "Ironforge"},
		{"how can I get from Undercity to Booty Bay", "Undercity", "Booty Bay"},
	} {
		if !travelRouteAsk.MatchString(tc.q) {
			t.Errorf("%q is not a travel question", tc.q)
		}
		if f, to := travelEnds(tc.q); f != tc.from || to != tc.to {
			t.Errorf("%q: from %q to %q", tc.q, f, to)
		}
	}
	if travelRouteAsk.MatchString("How do I get better at lockpicking?") {
		t.Error("lockpicking matched")
	}
}
