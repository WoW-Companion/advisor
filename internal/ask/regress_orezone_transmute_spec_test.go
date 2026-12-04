package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

type mapRow struct {
	Name string `parquet:"name"`
}

// TestOreZoneTransmuteSpecRegressions: the questions that got no line or a wrong one before: a skill stated as "at 200 skill" or a bare "at 125", an ore asked by its zone or by its metal alone, a transmute's metals taken for ore
// nodes, a zone said without its "The" taken for a place the data lacks, a node named beside its zone taken for one place, a bag asked by who teaches it, a potion asked per fight and an alchemy branch asked as "Master of".
func TestOreZoneTransmuteSpecRegressions(t *testing.T) {
	ds := gatherStore(t)
	bags := craftBagDS(t)
	tests := []struct {
		name, q string
		facts   func(q string) string
		want    string
		not     string
	}{
		{"skill stated as at N skill", "Best mining zone at 200 skill?", func(q string) string { return GatherFacts(ds, q) }, "At Mining 200: can gather Tin Vein.", ""},
		{"skill stated as bare at N", "Where is the best ore at 125?", func(q string) string { return GatherFacts(ds, q) }, "At Mining 125: can gather Tin Vein.", ""},
		{"ore asked by its zone", "Which ore is in The Barrens?", func(q string) string { return GatherFacts(ds, q) }, "In The Barrens the node table lists Tin Vein (needs Mining 65)", ""},
		{"ore asked by its metal and zone", "Is there Tin in Ashenvale?", func(q string) string { return GatherFacts(ds, q) }, "In Ashenvale the node table lists Tin Vein (needs Mining 65)", ""},
		{"zone with no ore in the table", "What herb is in Durotar?", func(q string) string { return GatherFacts(ds, q) }, "In Durotar the node table lists Peacebloom (needs Herbalism 1)", ""},
		{"transmute metals are no node", "Where do I learn Transmute: Tin to Bronze?", func(q string) string { return GatherFacts(ds, q) }, "", "Tin Vein"},
		{"mining a vein is still a node", "Where do I mine tin?", func(q string) string { return GatherFacts(ds, q) }, "Tin Vein: needs Mining 65", ""},
		{"who teaches a bag", "Who teaches Test Silk Pack?", func(q string) string { return CraftedBagFacts(bags, q) }, "Test Silk Pack (bag, Tailoring): learned at skill 125", ""},
		{"potions in one fight", "How many potions can I drink in one fight?", LimitFacts, "Potions, elixirs and flasks:", ""},
		{"master of elixirs", "How do I become a Master of Elixirs?", LimitFacts, "Profession specializations:", ""},
		{"master of transmutation", "Where do I learn Master of Transmutation?", LimitFacts, "Profession specializations:", ""},
	}
	for _, tt := range tests {
		got := tt.facts(tt.q)
		if tt.want != "" && !strings.Contains(got, tt.want) {
			t.Errorf("%s: %q: facts lack %q:\n%s", tt.name, tt.q, tt.want, got)
		}
		if tt.not != "" && strings.Contains(got, tt.not) {
			t.Errorf("%s: %q: facts wrongly have %q:\n%s", tt.name, tt.q, tt.not, got)
		}
	}
}

// TestPlaceMissOreInZone: "Copper in Durotar" is an ore and its zone, and "Barrens" is The Barrens: neither is a place the data lacks.
func TestPlaceMissOreInZone(t *testing.T) {
	maps := store.New(store.ReaderSource{"ui_maps": parquetOf(t, []mapRow{{"Durotar"}, {"The Barrens"}})})
	for _, q := range []string{"Where is Copper in Durotar?", "Where is tin ore in the Barrens?", "Where is Silver Vein in The Barrens?"} {
		if got := PlaceMissFacts(maps, nil, q); got != "" {
			t.Errorf("%q: names a place the data holds, got:\n%s", q, got)
		}
	}
	if got := PlaceMissFacts(maps, nil, "Where is Copper in Nowhereland?"); !strings.Contains(got, "Nowhereland") {
		t.Errorf("a zone the data lacks must still be a miss, got %q", got)
	}
}
