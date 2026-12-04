package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

type routeNoteRow struct {
	Profession string `parquet:"profession"`
	Notes      string `parquet:"notes"`
}

// A question about which items give a disenchant material, in any of the words players use, is a disenchant question; a question about skill points from disenchanting carries the guide's note.
func TestDisenchantPhrasings(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"profession_routes": table(t, []routeNoteRow{{"Enchanting", "disenchanting also gives skill points until about 60"}, {"Alchemy", "disenchanting is no alchemy step"}}),
	})
	for _, tc := range []struct {
		q    string
		want string
	}{
		{"Which items give Soul Dust?", "Disenchanting"},
		{"what gives Large Radiant Shards", "Disenchanting"},
		{"Can I level enchanting by disenchanting items?", "disenchanting also gives skill points until about 60"},
		{"Does disenchanting raise my enchanting skill?", "disenchanting also gives skill points until about 60"},
	} {
		if got := DisenchantFacts(ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("%q: facts lack %q:\n%s", tc.q, tc.want, got)
		}
	}
	if got := DisenchantFacts(ds, "What enchanting skill do I need to disenchant a green sword?"); strings.Contains(got, "Skill from disenchanting") {
		t.Errorf("a question about the skill a disenchant needs gets the skill-up note:\n%s", got)
	}
}
