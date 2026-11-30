package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
)

func placeIndex() *questie.Index {
	return &questie.Index{Npcs: map[int]questie.Entity{1: {Name: "Elder Mira"}},
		Areas: map[int]questie.Area{1: {UIMap: 2548, Zone: "Riverglades"}}}
}

func TestPlaceNames(t *testing.T) {
	for q, want := range map[string]string{
		"What zone is the Riverglades zone? Is it a new dungeon?": "Riverglades",
		"how do I get to Krol'dok Stronghold":                     "Krol'dok Stronghold",
		"Where is the Mouth of Fire":                              "Mouth of Fire",
		"what is the best gear for my level":                      "",
	} {
		got := strings.Join(placeNames(q), "|")
		if !strings.Contains(got, want) || (want == "" && got != "") {
			t.Errorf("%q: %q", q, got)
		}
	}
}

func TestUnknownPlaceTriggersTheLookupOffer(t *testing.T) {
	qx := placeIndex()
	if f := PlaceMissFacts(nil, qx, "What zone is Nowhere Reach?"); !strings.Contains(f, "Nowhere Reach") || !strings.Contains(f, "guides") {
		t.Errorf("miss facts %q", f)
	}
	for _, q := range []string{"What zone is Riverglades?", "Where is Elder Mira", "How do I get to Elder Mira"} {
		if f := PlaceMissFacts(nil, qx, q); f != "" {
			t.Errorf("%q is held but got %q", q, f)
		}
	}
}

func TestNameLocationFillsAZoneNewToTheData(t *testing.T) {
	m := 2548
	c := character.Character{Location: &character.Location{MapID: &m}}
	got := nameLocation(c, placeIndex())
	if got.Location.Zone != "Riverglades" || c.Location.Zone != "" {
		t.Errorf("zone %q, original %q", got.Location.Zone, c.Location.Zone)
	}
}
