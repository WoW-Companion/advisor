package ask

import (
	"strings"
	"testing"
)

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

func TestAppendRouteList(t *testing.T) {
	steps := []string{"north through A to about (43, 4), past X", "north-east through B to about (50, 0)", "into C, entering at about (50, 100)"}
	got := appendRouteList("Head north.\n", steps)
	want := "Head north.\n\nRoute:\n1. " + steps[0] + "\n2. " + steps[1] + "\n3. " + steps[2]
	if got != want {
		t.Errorf("got %q", got)
	}
	// A reply that dropped the middle zones still ends with every line.
	if got := appendRouteList("Go from A to C.", steps); !strings.HasSuffix(got, want[strings.Index(want, "\n\nRoute:"):]) {
		t.Errorf("list missing: %q", got)
	}
	// No steps (flight only, or no map bounds): the answer is as it was.
	if got := appendRouteList("Fly.", nil); got != "Fly." {
		t.Errorf("got %q", got)
	}
}
