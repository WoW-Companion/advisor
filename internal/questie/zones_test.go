package questie

import (
	"os"
	"path/filepath"
	"testing"
)

// foreverZones writes synthetic files shaped like Forever's zone enum, area table and subzone parents.
func foreverZones(t *testing.T) *Index {
	t.Helper()
	game := install(t, header, fixtureRows())
	db := filepath.Join(game, "Interface", "AddOns", "QuestieDB")
	enum := filepath.Join(db, "src", "corrections", "enum")
	if err := os.MkdirAll(enum, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(enum, "zones.lua"):                                            "ZoneEnum = {\n    RIVERGLADES = 7701,\n    RIVERGLADES_THE_QUIET_SEA = 7702,\n    RIVERGLADES_FARHOLD_KEEP = 7703,\n}\n",
		filepath.Join(db, "support", "Forever", "Zones", "areaIdToUiMapId.lua"):     "ZoneDB.private.areaIdToUiMapId = [[return {\n    [901] = 7001, -- Testisle\n    [7701] = 2548,\n    [7702] = 2548,\n}]]\n",
		filepath.Join(db, "support", "Forever", "Zones", "subZoneToParentZone.lua"): "return {\n    [7702] = 7701,\n    [7703] = 7701,\n}\n",
	}
	for p, s := range files {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ix, st := OpenGame(game)
	if ix == nil {
		t.Fatalf("not readable: %+v", st)
	}
	return ix
}

func TestForeverZoneNamesMapToTheirUIMap(t *testing.T) {
	ix := foreverZones(t)
	if a := ix.Areas[7701]; a.UIMap != 2548 || a.Zone != "Riverglades" || a.Sub != "" {
		t.Errorf("zone area %+v", a)
	}
	if a := ix.Areas[901]; a.Zone != "Testisle" {
		t.Errorf("the area table's own name changed: %+v", a)
	}
}

func TestForeverSubzoneResolvesToItsParent(t *testing.T) {
	ix := foreverZones(t)
	for _, id := range []int{7702, 7703} {
		a := ix.Areas[id]
		if a.Zone != "Riverglades" || a.UIMap != 2548 || a.Sub == "" {
			t.Errorf("subzone %d: %+v", id, a)
		}
	}
	if a := ix.Areas[7702]; a.Sub != "The Quiet Sea" {
		t.Errorf("sub name %q", a.Sub)
	}
}

func TestKnowsPlace(t *testing.T) {
	ix := foreverZones(t)
	for n, want := range map[string]bool{"riverglades": true, "Testisle": true, "Elder Mira": true, "Nowhere Reach": false, "": false} {
		if got := ix.KnowsPlace(n); got != want {
			t.Errorf("KnowsPlace(%q) = %v", n, got)
		}
	}
	if (*Index)(nil).KnowsPlace("x") {
		t.Error("nil index knows a place")
	}
}

func TestZoneForMapNamesMap2548(t *testing.T) {
	ix := foreverZones(t)
	if z, s := ix.ZoneForMap(2548); z != "Riverglades" || s != "" {
		t.Errorf("zone %q sub %q", z, s)
	}
	if z, _ := ix.ZoneForMap(1); z != "" {
		t.Errorf("unknown map named %q", z)
	}
}
