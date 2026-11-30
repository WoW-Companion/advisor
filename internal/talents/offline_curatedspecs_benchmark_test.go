package talents

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline talent-answer benchmark against the dataset's curated builds, with no network. testdata/advice_snapshot holds the
// published talent_builds, talent_nodes and talent_priorities rows. Three parts:
//
//   - a mid-build character of seven classes and specs, set beside the curated rows of their spec: every row is marked
//     "curated (unverified)" with no level, so the advisor must say it has no checked build, name no talent of the unverified
//     rows as a pick, and keep the spec the player named;
//   - the spec each class is leveled in when the player has named none, beside the spec the Icy Veins WoW Forever leveling
//     guides open with for the class;
//   - the curated rows themselves, read against talent_nodes: a point never goes past a talent's maximum rank, a talent's
//     prerequisite is full before its first point, and the talents of a build sit in one tree. A difference there is the
//     dataset's, marked "(data)".
//
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	csSource    = "dataset talent_builds (curated (unverified), no level), talent_priorities (no rows); Icy Veins WoW Forever leveling guides are the chosen reference and have not been read yet (docs/talents.md)"
	csGuideSpec = "Icy Veins WoW Forever leveling guides (the spec each class page opens with); dataset talent_builds spec names"
	csNodeSrc   = "dataset talent_builds, talent_nodes (max_rank, prerequisite_node_ids, tree_id)"
)

// csCase is a character of a class and spec who has spent n of the build's points (in the curated order) at a level.
var csCases = []struct {
	class, spec string
	level, n    int
}{
	{"Warrior", "Arms", 14, 3}, {"Hunter", "Beast Mastery", 25, 8}, {"Paladin", "Retribution", 30, 12}, {"Shaman", "Elemental", 20, 5},
	{"Warlock", "Affliction", 33, 14}, {"Druid", "Balance", 18, 4}, {"Rogue", "Subtlety", 38, 20},
}

// curatedPoints is a spec's curated rows expanded to one point each, in order: the node and its rank after the point.
func curatedPoints(t *testing.T, ds store.DataStore, class, spec string) []point {
	t.Helper()
	names := nodeNames(t, ds)
	var out []point
	ranks := map[int64]int{}
	for _, r := range bandRows(t, ds, class, spec) {
		for k := int64(0); k < num(r["points"]); k++ {
			id := num(r["node_id"])
			ranks[id]++
			out = append(out, point{id, names[id], ranks[id], 0})
		}
	}
	return out
}

func TestOfflineBenchmarkCuratedBuildAnswersA(t *testing.T) { curatedAnswers(t, "a", csCases[:4]) }
func TestOfflineBenchmarkCuratedBuildAnswersB(t *testing.T) { curatedAnswers(t, "b", csCases[4:]) }

// curatedAnswers: the answer for a character part way through a curated build.
func curatedAnswers(t *testing.T, part string, cases []struct {
	class, spec string
	level, n    int
}) {
	ds := snapshot()
	var out []benchRow
	for _, tc := range cases {
		pts := curatedPoints(t, ds, tc.class, tc.spec)
		if len(pts) < tc.n {
			t.Fatalf("%s %s has %d points", tc.class, tc.spec, len(pts))
		}
		c := takenOf(tc.class, tc.spec, tc.level, pts, tc.n)
		p := Plan(c, ds, Options{Spec: tc.spec, Limit: 3})
		txt := Render(p)
		unverified := 0
		for _, r := range bandRows(t, ds, tc.class, tc.spec) {
			if r["level"] == nil && strings.Contains(strings.ToLower(text(r["source"])), "unverified") {
				unverified++
			}
		}
		var bad []string
		if !p.NoBuild || len(p.Next) != 0 {
			bad = append(bad, fmt.Sprintf("names %d talents from a build the dataset marks unverified", len(p.Next)))
		}
		if p.Spec != tc.spec {
			bad = append(bad, "answers for "+p.Spec+" not "+tc.spec)
		}
		want := noBuildPre + tc.spec + noBuildPost
		if !strings.Contains(txt, want) {
			bad = append(bad, fmt.Sprintf("does not say %q", want))
		}
		for _, pt := range pts {
			if strings.Contains(txt, pt.name) {
				bad = append(bad, "names "+pt.name)
				break
			}
		}
		if len(p.OffBuild) != 0 {
			bad = append(bad, "judges points taken as off-build")
		}
		out = append(out, benchRow{fmt.Sprintf("%s %s at level %d, %d points taken: next talents", tc.class, tc.spec, tc.level, tc.n),
			firstLine(txt), fmt.Sprintf("%d curated rows, all unverified and without a level: no checked build, no pick", unverified), csSource,
			resultIf(len(bad) == 0 && unverified > 0, strings.Join(bad, "; "))})
	}
	finishBench(t, "talents-curated-answers-"+part, "Offline talent answers against the curated builds ("+part+")", out)
}

func firstLine(s string) string { return strings.SplitN(s, "\n", 2)[0] }

// csGuide is the spec each class's Icy Veins WoW Forever leveling page opens with.
var csGuide = map[string]string{
	"Warrior": "Arms", "Paladin": "Retribution", "Hunter": "Beast Mastery", "Rogue": "Combat", "Priest": "Shadow Magic",
	"Shaman": "Enhancement", "Mage": "Frost", "Warlock": "Affliction", "Druid": "Feral Combat",
}

// TestOfflineBenchmarkLevelingDefaultSpec: a character of a class with no points spent and no spec named is answered for the spec the
// guides level that class in, in the dataset's own spelling of its name.
func TestOfflineBenchmarkLevelingDefaultSpec(t *testing.T) {
	ds := snapshot()
	lvl := 22
	var classes []string
	for c := range csGuide {
		classes = append(classes, c)
	}
	sort.Strings(classes)
	var out []benchRow
	for _, class := range classes {
		p := Plan(character.Character{Class: strings.ToUpper(class), Level: &lvl}, ds, Options{})
		out = append(out, benchRow{class + ", no points and no spec named: the spec answered for", p.Spec, csGuide[class], csGuideSpec,
			resultIf(p.Spec == csGuide[class] && p.SpecDefault, "another spec than the guides' leveling spec")})
	}
	finishBench(t, "talents-default-spec", "Offline default leveling spec per class", out)
}

// TestOfflineBenchmarkCuratedRows reads the curated builds against talent_nodes and says how many specs the dataset holds a verified
// build for.
func TestOfflineBenchmarkCuratedRows(t *testing.T) {
	ds := snapshot()
	rows, err := ds.Filter("talent_nodes", store.Range{Column: "node_id", Min: 1})
	if err != nil {
		t.Fatal(err)
	}
	nodes := map[int64]store.Row{}
	for _, r := range rows {
		nodes[num(r["node_id"])] = r
	}
	builds, err := ds.Filter("talent_builds", store.Range{Column: "order", Min: 1})
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ class, spec string }
	var specs []key
	seen := map[key]bool{}
	verified := 0
	for _, r := range builds {
		k := key{text(r["class"]), text(r["spec"])}
		if !seen[k] {
			seen[k] = true
			specs = append(specs, k)
		}
		if r["level"] != nil && !strings.Contains(strings.ToLower(text(r["source"])), "unverified") {
			verified++
		}
	}
	sort.Slice(specs, func(i, j int) bool { return fmt.Sprint(specs[i]) < fmt.Sprint(specs[j]) })
	var out []benchRow
	for _, k := range specs {
		var bad []string
		ranks := map[int64]int64{}
		trees := map[int64]bool{}
		for _, r := range bandRows(t, ds, k.class, k.spec) {
			id := num(r["node_id"])
			n, ok := nodes[id]
			if !ok {
				bad = append(bad, fmt.Sprintf("node %d is not in talent_nodes", id))
				continue
			}
			trees[num(n["tree_id"])] = true
			if pre, _ := n["prerequisite_node_ids"].([]any); ranks[id] == 0 {
				for _, p := range pre {
					pid := num(p)
					if pn, ok := nodes[pid]; ok && ranks[pid] < num(pn["max_rank"]) {
						bad = append(bad, fmt.Sprintf("%s is taken before %s is full", text(n["name"]), text(pn["name"])))
					}
				}
			}
			ranks[id] += num(r["points"])
			if ranks[id] > num(n["max_rank"]) {
				bad = append(bad, fmt.Sprintf("%s goes to rank %d of %d", text(n["name"]), ranks[id], num(n["max_rank"])))
			}
		}
		if len(trees) != 1 {
			bad = append(bad, fmt.Sprintf("the build spans %d trees", len(trees)))
		}
		res := "match"
		if len(bad) > 0 {
			res = "differ (data): " + strings.Join(bad, "; ")
		}
		out = append(out, benchRow{k.class + " " + k.spec + ": the curated points are takeable", fmt.Sprintf("%d points in order", len(curatedPoints(t, ds, k.class, k.spec))),
			"max rank kept, prerequisites full first, one tree", csNodeSrc, res})
	}
	res := "match"
	if verified == 0 {
		res = fmt.Sprintf("differ (data): none of the %d specs has a verified Icy Veins leveling build; every row is curated (unverified), so the advisor names no talent", len(specs))
	}
	out = append(out, benchRow{"Every spec has a verified leveling build in the dataset", fmt.Sprintf("%d of %d specs", verified, len(specs)),
		"all specs, from the Icy Veins WoW Forever leveling guides", csSource, res})
	finishBench(t, "talents-curated-rows", "Offline curated talent rows against talent_nodes", out)
}
