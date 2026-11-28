package route

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// guideWorld is profWorld with a guide whose first Tailoring step teaches "Bolt of Guide" (spell 700) at a trainer.
func guideWorld(t *testing.T) (character.Character, Options, func(character.Character) []Errand) {
	ix, c, opt := profWorld()
	tables := profTables(t, []pfReagent{{500, 7, 1}})
	tables["profession_routes"] = pfTable(t, []pfStep{{"Tailoring", 1, 0, "craft", 1, 40, 700, "Bolt of Guide", 10, "[]", "trainer"}})
	opt.Data = store.New(tables)
	c.Professions = []character.Skill{skillOf("Tailoring", 20, 225)}
	c.KnownSpells = map[int64]bool{1: true}
	return c, opt, func(c character.Character) []Errand { return profErrands(BuildWith(c, ix, opt)) }
}

func staleSnapshot() *character.Observed {
	return &character.Observed{Trainers: []character.SeenTrainer{{Name: "Tess", T: 100,
		Offers: []character.SeenOffer{{Name: "Bolt of Guide", Spell: 700, State: "available"}}}}}
}

func TestLearnedRecipeBeatsStaleTrainerSnapshot(t *testing.T) {
	c, _, build := guideWorld(t)
	c.Seen = staleSnapshot()
	if es := build(c); len(es) != 1 {
		t.Fatalf("an unlearned recipe gets one errand: %+v", es)
	}
	for name, e := range map[string]character.SeenRecipe{
		"by spell id": {Name: "Other name", ID: 700},
		"by name":     {Name: "bolt of guide"},
	} {
		c.Recipes = map[string]character.SeenRecipes{"tailoring": {SeenAt: 200, Entries: []character.SeenRecipe{e}}}
		if es := build(c); len(es) != 0 {
			t.Errorf("%s: a learned recipe still has an errand: %+v", name, es)
		}
	}
	c.Recipes = nil
	c.Seen.Trainers[0].Offers[0].State = "used"
	if es := build(c); len(es) != 0 {
		t.Errorf("a used service still has an errand: %+v", es)
	}
}

func TestRankAlreadyTrainedGivesNoErrand(t *testing.T) {
	ix, c, opt := profWorld()
	opt.Data = profData(t)
	c.Professions = []character.Skill{skillOf("Tailoring", 150, 150)}
	if es := profErrands(BuildWith(c, ix, opt)); len(es) != 1 {
		t.Fatalf("rank due: %+v", es)
	}
	c.Professions = []character.Skill{skillOf("Tailoring", 150, 225)}
	if es := profErrands(BuildWith(c, ix, opt)); len(es) != 0 {
		t.Fatalf("a trained rank is sent again: %+v", es)
	}
}

func classTrains(p Plan) (here, later []Stop) {
	for _, s := range p.Steps {
		if s.Errand == ErrandTrain {
			here = append(here, s)
		}
	}
	for _, s := range p.Later {
		if s.Errand == ErrandTrain {
			later = append(later, s)
		}
	}
	return here, later
}

func TestClassTrainingByCity(t *testing.T) {
	for _, tc := range []struct {
		zone       string
		here       int
		laterLabel string
	}{
		{"Thunder Bluff", 0, "Rogue training: Orgrimmar or Undercity, 3 new ranks"},
		{"Orgrimmar", 1, ""},
		{"Undercity", 1, ""},
	} {
		ix, c, opt := profWorld()
		c.Location.Zone = tc.zone
		opt.Trainable = func(character.Character) int { return 3 }
		here, later := classTrains(BuildWith(c, ix, opt))
		if len(here) != tc.here || len(here)+len(later) != 1 {
			t.Errorf("%s: here %+v later %+v", tc.zone, here, later)
			continue
		}
		if tc.laterLabel != "" && later[0].Label != tc.laterLabel {
			t.Errorf("%s: later %q", tc.zone, later[0].Label)
		}
		if tc.laterLabel == "" && strings.Contains(here[0].Label, "no map spot") {
			t.Errorf("%s: %q", tc.zone, here[0].Label)
		}
	}
}
