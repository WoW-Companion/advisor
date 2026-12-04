package talents

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline first-ten-points benchmark: for every class, the points the advisor lists first for a character who has not spent one, with no spec named, set beside the first ten points
// of the class's leveling spec in a checked build (the curated nodes and order of the snapshot, expanded to one point each in the per-point schema, point i at level 9+i). It checks that the
// default spec of each class resolves to the build's spec and that the points come in the build's order with the levels they are due. The published dataset holds no checked build
// (see the class leveling benchmark in internal/paths), so the order here is the fixture's, not a guide's. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

// levelingFixture is the spec each class levels in, by the dataset's name for its tree.
var levelingFixture = [][2]string{
	{"Warrior", "Arms"}, {"Paladin", "Retribution"}, {"Hunter", "Beast Mastery"}, {"Rogue", "Combat"}, {"Priest", "Shadow Magic"},
	{"Shaman", "Enhancement"}, {"Mage", "Frost"}, {"Warlock", "Affliction"}, {"Druid", "Feral Combat"},
}

// TestOfflineBenchmarkFirstTenPointsPerClass: a level 19 character of each class with no points spent is told the first ten points of the class's leveling spec, in order.
func TestOfflineBenchmarkFirstTenPointsPerClass(t *testing.T) {
	ds, built := checkedStore(t, levelingFixture)
	var out []benchRow
	for _, k := range levelingFixture {
		pts := built[k[1]]
		if len(pts) < 10 {
			t.Fatalf("%s %s has %d points", k[0], k[1], len(pts))
		}
		level := 19
		c := character.Character{Class: classToken(k[0]), Level: &level}
		p := Plan(c, ds, Options{Limit: 10})
		var got, want []string
		for _, pt := range p.Next {
			got = append(got, fmt.Sprintf("%s %d (level %d)", pt.Name, pt.Rank, pt.Level))
		}
		for _, pt := range pts[:10] {
			want = append(want, pt.String())
		}
		res := "match"
		if p.Spec != k[1] || !p.SpecDefault || strings.Join(got, "; ") != strings.Join(want, "; ") {
			res = "differ"
		}
		out = append(out, benchRow{fmt.Sprintf("%s level 19, nothing spent: first 10 points (%s)", k[0], p.Spec), strings.Join(got, "; "), strings.Join(want, "; "), fixtureLabel, res})
	}
	finishBench(t, "talents-first-ten", "Offline class leveling: the first ten talent points of each class's leveling spec", out)
}

// TestOfflineBenchmarkKeyTalentLevelPerClass: the level a build's third distinct talent first comes due is the level of its first point, and a character a level below it is not offered it.
func TestOfflineBenchmarkKeyTalentLevelPerClass(t *testing.T) {
	ds, built := checkedStore(t, levelingFixture)
	var out []benchRow
	for _, k := range levelingFixture {
		pts := built[k[1]]
		seen := map[int64]bool{}
		var key point
		for _, pt := range pts {
			if !seen[pt.node] {
				seen[pt.node] = true
				if len(seen) == 3 {
					key = pt
					break
				}
			}
		}
		if key.node == 0 {
			t.Fatalf("%s %s has fewer than three talents", k[0], k[1])
		}
		offered := func(level int) bool {
			c := character.Character{Class: classToken(k[0]), Level: &level}
			for _, pt := range Plan(c, ds, Options{Limit: 60}).Next {
				if pt.NodeID == key.node {
					return true
				}
			}
			return false
		}
		res := "match"
		if !offered(key.level) || offered(key.level-1) {
			res = "differ"
		}
		out = append(out, benchRow{fmt.Sprintf("%s %s: level its third talent, %s, first comes due", k[0], k[1], key.name), fmt.Sprintf("offered at level %d: %v; at level %d: %v", key.level, offered(key.level), key.level-1, offered(key.level-1)),
			fmt.Sprintf("first point at level %d", key.level), fixtureLabel, res})
	}
	finishBench(t, "talents-key-level", "Offline class leveling: the level a key talent first comes due", out)
}
