package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type routeStepRow struct {
	Profession    string   `parquet:"profession"`
	Kind          string   `parquet:"kind"`
	AlternativeOf *int32   `parquet:"alternative_of,optional"`
	SkillFrom     int32    `parquet:"skill_from"`
	SkillTo       int32    `parquet:"skill_to"`
	Notes         string   `parquet:"notes"`
	Where         []string `parquet:"where,list"`
	Materials     []string `parquet:"materials,list"`
}

type mapRow struct {
	Name string `parquet:"name"`
}

// regressStore holds the nodes and route steps the herb zone lines read, the mage portal spells and a map named "The Barrens", built once for the tests below.
func regressStore(t *testing.T) store.DataStore {
	t.Helper()
	return store.New(store.ReaderSource{
		"gathering_nodes": table(t, []nodeRow{{2, "Peacebloom", "Herbalism", i16(1), "Durotar"}, {4, "Briarthorn", "Herbalism", i16(70), "The Barrens"}}),
		"profession_routes": table(t, []routeStepRow{
			{"Herbalism", "gather", nil, 115, 170, "Kingsblood needs skill 125", []string{"Hillsbrad Foothills", "Arathi Highlands"}, []string{"1", "2", "Bruiseweed", "Kingsblood", "0", "0"}},
			{"Herbalism", "gather", nil, 270, 300, "", []string{"Felwood"}, []string{"3", "Gromsblood", "0"}},
		}),
		"class_spells": table(t, []spellRowKH{{8, 1, "Teleport: Ironforge", nil, 20, nil}, {8, 2, "Portal: Ironforge", nil, 40, nil}}),
		"ui_maps":      table(t, []mapRow{{"The Barrens"}}),
	})
}

// TestSpecializationWordingRegressions: the questions that got no specialization line before: a leatherworking branch or Tribal asked beside a trainer, the engineering specialization asked by its skill, as "the
// specialization" or as "specialise", and a Gnomish choice named by "took"; the gnome racial and the devices named Goblin are none.
func TestSpecializationWordingRegressions(t *testing.T) {
	for _, q := range []string{
		"Which leatherworking branch makes Wolfshead Helm?",
		"Which leatherworking trainer teaches Tribal?",
		"Engineering skill 200 specialization requirement",
		"At what engineering skill does the specialization open?",
		"Where do I go to specialise in engineering?",
		"Can I make Goblin Land Mine if I took Gnomish?",
	} {
		if got := LimitFacts(q); !strings.Contains(got, "Profession specializations:") {
			t.Errorf("%q: no specialization line:\n%s", q, got)
		}
	}
	for _, q := range []string{"What does the gnome engineering specialization racial do?", "Can I learn Gnomish?", "Where do I buy the Goblin Land Mine?"} {
		if got := LimitFacts(q); strings.Contains(got, "Profession specializations:") {
			t.Errorf("%q: wrongly has the specialization line", q)
		}
	}
}

// TestHerbZoneRegressions: the herbs of a zone, a herb "found" or "growing" somewhere, a herb asked with "is it in", the herbs a skill reaches, and "the Barrens" taken for a place the data lacks.
func TestHerbZoneRegressions(t *testing.T) {
	ds := regressStore(t)
	for _, tt := range []struct{ q, want string }{
		{"What herbs grow in Hillsbrad Foothills?", "In Hillsbrad Foothills the wow-professions guide gathers at Herbalism 115 to 170: Bruiseweed, Kingsblood"},
		{"Which herb is found in Felwood?", "In Felwood the wow-professions guide gathers at Herbalism 270 to 300: Gromsblood"},
		{"Is Arthas' Tears in Western Plaguelands?", "arthas' tears: the node table and the wow-professions guide route hold no row for it"},
		{"Which herbs can I pick at herbalism 120?", "At Herbalism 120 the wow-professions guide gathers in Hillsbrad Foothills, Arathi Highlands (its step for Herbalism 115 to 170: Bruiseweed, Kingsblood"},
	} {
		if got := GatherFacts(ds, tt.q); !strings.Contains(got, tt.want) {
			t.Errorf("%q: facts lack %q:\n%s", tt.q, tt.want, got)
		}
		if !GuideLookup(tt.q) {
			t.Errorf("%q: no guide lookup", tt.q)
		}
	}
	if !placeKnown(ds, nil, "Barrens") {
		t.Error("Barrens: not known, though the map holds The Barrens")
	}
}

// TestPortalAndBindWordingRegressions: a port asked with the word "port", and a bind asked with no word of the hearthstone, get their lines.
func TestPortalAndBindWordingRegressions(t *testing.T) {
	ds := regressStore(t)
	lv := 40
	mage := character.Character{Faction: "Alliance", Class: "MAGE", Level: &lv}
	for _, q := range []string{"Which mage can port me to Ironforge?", "can i port to ironforge at 20"} {
		if got := PortalFacts(mage, ds, q); !strings.Contains(got, "Ironforge: Teleport level 20, Portal level 40 (Alliance city)") {
			t.Errorf("%q: no mage portal line:\n%s", q, got)
		}
	}
	for _, q := range []string{"Where should I bind in the Barrens?", "Is there a free way back to my bind spot?", "Where is my home town bound?"} {
		if got := LimitFacts(q); !strings.Contains(got, "Hearthstone: the game data holds no row") {
			t.Errorf("%q: no hearthstone line:\n%s", q, got)
		}
	}
}
