package professions

import (
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type lockRouteRow struct {
	Step     int16   `parquet:"step"`
	From     int16   `parquet:"skill_from"`
	To       int16   `parquet:"skill_to"`
	Faction  string  `parquet:"faction"`
	ZoneName string  `parquet:"zone_name"`
	Subzone  *string `parquet:"subzone,optional"`
	Place    string  `parquet:"place_name"`
	Object   string  `parquet:"object_name"`
	AltOf    *int16  `parquet:"alternative_of,optional"`
	Notes    *string `parquet:"notes,optional"`
}

type lockReqRow struct {
	Kind     string `parquet:"kind"`
	ID       int32  `parquet:"id"`
	Name     string `parquet:"name"`
	LockID   int32  `parquet:"lock_id"`
	Required int16  `parquet:"required_skill"`
}

// lockFixture is built once: the route rows follow the dataset's Lockpicking route, the rule row its cap rule.
var lockFixture struct {
	once       sync.Once
	full, olds store.DataStore
}

func lockData(t *testing.T) (full, old store.DataStore) {
	t.Helper()
	lockFixture.once.Do(func() {
		three := int16(3)
		rule := pNote{"rules", "lockpicking", nil, nil, nil, nil, "Lockpicking has no recipes, ranks or trainer tiers: its cap is five times the character level, up to 300."}
		notes := table(t, append(rankTiers(), rule))
		lockFixture.full = store.New(store.ReaderSource{
			"profession_notes": notes,
			"lockpicking_routes": table(t, []lockRouteRow{
				{1, 1, 100, "horde", "The Barrens", str("Ratchet"), "the ship near Ratchet", "Buccaneer's Strongbox", nil, str("Inside the ship; the boxes respawn within seconds.")},
				{2, 1, 100, "alliance", "Redridge Mountains", str("Lake Everstill"), "north of Lake Everstill", "Practice Lockbox", nil, str("Many boxes that respawn quickly.")},
				{3, 100, 150, "both", "Ashenvale", str("Zoram Strand"), "Zoram Strand", "Waterlogged Footlocker", nil, str("The ones on land along the shore.")},
				{4, 110, 150, "both", "Ashenvale", str("Zoram Strand"), "Zoram Strand", "Waterlogged Footlocker", &three, str("The ones in the water, openable from 110.")},
				{5, 150, 175, "both", "Badlands", str("Angor Fortress"), "Angor Fortress", "Battered Footlocker", nil, nil},
			}),
			"lock_requirements": table(t, []lockReqRow{
				{"item", 5, "Battered Junkbox", 1, 1},
				{"item", 6, "Worn Junkbox", 24, 70},
				{"item", 7, "Heavy Junkbox", 31, 250},
				{"item", 8, "Rogue's Diary", 40, 5000},
			}),
		})
		// an older dataset: the tiers and nothing about Lockpicking
		lockFixture.olds = store.New(store.ReaderSource{"profession_notes": table(t, rankTiers())})
	})
	return lockFixture.full, lockFixture.olds
}

func lockRogue(faction string, level, skill int, bags ...character.ItemStack) character.Character {
	max := min(5*level, 300)
	return character.Character{Name: "Rg", Class: "ROGUE", Faction: faction, Level: &level, Bags: bags,
		Professions: []character.Skill{{Name: "Lockpicking", Rank: &skill, Max: &max}}}
}

func lockFacts(c character.Character, ds store.DataStore) string {
	return RenderPath(ComputePath(c, ds, "Lockpicking", 0, 1))
}

func hasAll(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}

func hasNone(t *testing.T, got string, not ...string) {
	t.Helper()
	for _, n := range not {
		if strings.Contains(got, n) {
			t.Errorf("unexpected %q in:\n%s", n, got)
		}
	}
}

func TestLockpickingHordeRogueAt91(t *testing.T) {
	full, _ := lockData(t)
	got := lockFacts(lockRogue("Horde", 40, 91), full)
	hasAll(t, got, "cap is 200", "Buccaneer's Strongbox", "the ship near Ratchet in The Barrens", "Next step (skill 100 to 150)", "Waterlogged Footlocker at Zoram Strand in Ashenvale", "openable from 110")
	hasNone(t, got, "Journeyman", "Artisan", "Expert", "rank cap", "Train the next", "capital city", "Practice Lockbox", "estimated")
}

func TestLockpickingAllianceRogueGetsItsStep(t *testing.T) {
	full, _ := lockData(t)
	got := lockFacts(lockRogue("Alliance", 40, 91), full)
	hasAll(t, got, "Practice Lockbox", "north of Lake Everstill in Redridge Mountains", "Zoram Strand")
	hasNone(t, got, "Buccaneer's Strongbox", "Ratchet")
}

func TestLockpickingAtLevelCap(t *testing.T) {
	full, _ := lockData(t)
	got := lockFacts(lockRogue("Horde", 18, 90), full)
	hasAll(t, got, "cap is 90", "rises 5 with each character level", "not a missing rank", "starts at skill 100", "character level 20 unlocks it")
	hasNone(t, got, "Journeyman", "trainer to visit")
}

func TestLockpickingLockboxesInBags(t *testing.T) {
	full, _ := lockData(t)
	bags := []character.ItemStack{{ItemID: 5, Count: 2, Name: "Battered Junkbox"}, {ItemID: 6, Count: 1, Name: "Worn Junkbox"}, {ItemID: 7, Name: "Heavy Junkbox", Count: 1}}
	got := lockFacts(lockRogue("Horde", 40, 91, bags...), full)
	hasAll(t, got, "you can open now", "2 × Battered Junkbox (needs 1; grey at your skill", "Worn Junkbox (needs 70; orange", "need more skill first: Heavy Junkbox (needs 250, you are 159 short; it is a skill-up source once you reach 250)")
}

func TestLockpickingWithoutTheTables(t *testing.T) {
	_, old := lockData(t)
	bags := []character.ItemStack{{ItemID: 9, Count: 1, Name: "Mysterious Lockbox"}}
	got := lockFacts(lockRogue("Horde", 40, 91, bags...), old)
	hasAll(t, got, "its cap is 5 × your character level, up to 300", "your Lockpicking cap is 200", "No Lockpicking route data is loaded", "Mysterious Lockbox")
	hasNone(t, got, "estimated", "Journeyman", "Artisan", "Train now", "Buccaneer")
}

func TestLockpickingIsNotARankedProfession(t *testing.T) {
	full, old := lockData(t)
	c := lockRogue("Horde", 40, 91)
	for _, ds := range []store.DataStore{full, old} {
		if pa := ComputePath(c, ds, "Lockpicking", 0, 1); len(pa.Bands) != 0 || pa.Tier != "" || pa.Target != 200 {
			t.Errorf("a ranked path for Lockpicking: %+v", pa)
		}
		if hs := RouteHints(c, ds); len(hs) > 0 && (hs[0].TrainTier != "" || hs[0].Next != nil) {
			t.Errorf("a train or craft hint for Lockpicking: %+v", hs[0])
		}
	}
	if h := RouteHints(c, full); len(h) != 1 || h[0].Lock == nil || h[0].Lock.Object != "Buccaneer's Strongbox" {
		t.Errorf("hints = %+v, want the Ratchet step", h)
	}
	if _, ranked := LevelBound(full, "Tailoring"); ranked {
		t.Error("Tailoring is not level-bound")
	}
}

func TestLockColour(t *testing.T) {
	for _, tc := range []struct {
		skill, need int
		want        string
	}{{70, 70, "orange"}, {94, 70, "orange"}, {95, 70, "yellow"}, {120, 70, "green"}, {145, 70, "grey"}, {260, 250, "orange"}, {300, 250, "green"}} {
		if got := LockColour(tc.skill, tc.need); got != tc.want {
			t.Errorf("LockColour(%d, %d) = %s, want %s", tc.skill, tc.need, got, tc.want)
		}
	}
}
