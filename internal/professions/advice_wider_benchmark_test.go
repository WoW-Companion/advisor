package professions

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

// The wider profession advice benchmark: the plans the first benchmark does not make. Poisons and Mining (its
// smelting recipes; the nodes it names are checked with the costs benchmark) are planned at skill 1, 150 and 285,
// and every profession is planned for an Alliance character from skill 75, since a faction picks the trainers and
// vendors a plan names. Each plan is read against the dataset by the same checks as the first benchmark. It runs on
// a dataset directory only (WOWC_BENCH_DATASET, see make advice-benchmark).
func TestProfessionAdviceBenchmarkWider(t *testing.T) {
	dir := os.Getenv("WOWC_BENCH_DATASET")
	if dir == "" {
		t.Skip("WOWC_BENCH_DATASET is not set: run make advice-benchmark")
	}
	ds := store.NewDir(dir)
	ref := &refData{ds: ds, recipes: map[string]map[int64]store.Row{}}
	var out []benchRow
	const datasetSrc = "dataset recipes, recipe_reagents"
	check := func(label string, b Benchmark) {
		bad := checkBands(ref, b)
		res := "match"
		if len(bad) > 0 {
			res = "differ: " + strings.Join(bad, "; ")
			t.Errorf("%s: %s", label, strings.Join(bad, "; "))
		}
		out = append(out, benchRow{label + ": plan against the dataset", fmt.Sprintf("%d bands to skill %d", len(b.Bands), b.To),
			"recipe known, not grey, learn skill, reagent counts, no rank crossed", datasetSrc, res})
	}
	for _, prof := range []string{"Poisons", "Mining"} {
		for _, from := range []int{1, 150, 285} {
			b := benchPlan(ds, BenchOptions{Profession: prof, From: from})
			check(fmt.Sprintf("%s from skill %d", prof, from), b)
			if from == 1 {
				out = append(out, sourcingRow(ref, prof, b), totalsRow(ref, prof, b))
			}
		}
	}
	for _, prof := range []string{"Alchemy", "Blacksmithing", "Cooking", "Enchanting", "Engineering", "First Aid", "Leatherworking", "Tailoring", "Poisons", "Mining"} {
		b := benchPlan(ds, BenchOptions{Profession: prof, From: 75, Faction: "alliance"})
		check(fmt.Sprintf("%s from skill 75, Alliance", prof), b)
	}
	printCounts("professions-wider", out)
	writeBenchTable(t, "Profession advice, wider cases", out)
}
