package talents

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline talent spec-choice benchmark, with no network, beside testdata/advice_snapshot's talent_builds: which spec the advice
// is for when the player has named none, a stored role, or a few letters of a name. The reference is written apart from the planner,
// from the dataset's spec names and the game's roles (Protection tanks; Holy, Discipline and Restoration heal; the rest deal
// damage; a druid tanks in bear form, Feral Combat) and the Icy Veins WoW Forever leveling guides' opening spec per class (csGuide). It also
// reads the curated builds of more class and spec pairs than the first benchmark (offline_curatedspecs_benchmark_test.go): the
// advisor must still say it has no checked build and name no pick. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	scRoleSrc  = "dataset talent_builds spec names; game roles of the specs (Protection tanks, Holy, Discipline and Restoration heal, a druid's Feral Combat tanks in bear form)"
	scShortSrc = "dataset talent_builds spec names (the one spec whose name a typed prefix starts)"
)

// scMoreCases are class and spec pairs the first curated-answer benchmark did not play, at levels from the first talent point to the cap.
var scMoreCases = []struct {
	class, spec string
	level, n    int
}{
	{"Warrior", "Fury", 22, 6}, {"Warrior", "Protection", 47, 9}, {"Paladin", "Holy", 28, 5}, {"Priest", "Shadow Magic", 32, 10},
	{"Mage", "Fire", 40, 7}, {"Hunter", "Survival", 44, 12}, {"Druid", "Restoration", 36, 6}, {"Shaman", "Restoration", 50, 8},
	{"Rogue", "Assassination", 35, 9}, {"Warlock", "Destruction", 27, 4},
}

func TestOfflineBenchmarkCuratedBuildAnswersMoreA(t *testing.T) {
	curatedAnswers(t, "c", scMoreCases[:5])
}
func TestOfflineBenchmarkCuratedBuildAnswersMoreB(t *testing.T) {
	curatedAnswers(t, "d", scMoreCases[5:])
}

// scRoleCase: a character of a class with a stored role and no spec named, and the specs the role may be answered with.
var scRoleCases = []struct {
	class, role string
	level       int
	want        []string // the spec names the role allows; the guides' pick when the role holds several
	why         string
}{
	{"WARRIOR", "tank", 30, []string{"Protection"}, "the one tank spec"},
	{"PALADIN", "healer", 24, []string{"Holy"}, "the one healer spec"},
	{"SHAMAN", "healer", 41, []string{"Restoration"}, "the one healer spec"},
	{"DRUID", "tank", 28, []string{"Feral Combat"}, "bear form tanks in Feral Combat"},
	{"DRUID", "damage", 20, []string{"Feral Combat"}, "two damage specs: the guides open with Feral Combat"},
	{"PRIEST", "healer", 33, []string{"Discipline", "Holy"}, "two healer specs, never Shadow"},
	{"MAGE", "damage", 15, []string{"Frost"}, "three damage specs: the guides open with Frost"},
	{"ROGUE", "damage", 52, []string{"Combat"}, "three damage specs: the guides open with Combat"},
}

func TestOfflineBenchmarkSpecForStoredRole(t *testing.T) {
	ds := snapshot()
	var out []benchRow
	for _, tc := range scRoleCases {
		lvl := tc.level
		c := character.Character{Class: tc.class, Level: &lvl, Profile: &character.Profile{Role: tc.role, Focus: "leveling"}}
		p := Plan(c, ds, Options{})
		ok := false
		for _, w := range tc.want {
			ok = ok || p.Spec == w
		}
		res := resultIf(ok, "answers for "+p.Spec+" not "+strings.Join(tc.want, " or "))
		out = append(out, benchRow{fmt.Sprintf("%s with stored role %s, no spec named: the spec answered for (%s)", strings.Title(strings.ToLower(tc.class)), tc.role, tc.why),
			p.Spec, strings.Join(tc.want, " or "), scRoleSrc, res})
	}
	finishBench(t, "talents-spec-for-role", "Offline talent spec chosen by stored role", out)
}

// scShortCases: a name typed in a few letters, and the spec of the class it names ("" when it names none or several).
var scShortCases = []struct{ class, typed, want string }{
	{"Warrior", "prot", "Protection"}, {"Priest", "shadow", "Shadow Magic"}, {"Druid", "feral", "Feral Combat"}, {"Druid", "resto", "Restoration"},
	{"Shaman", "ele", "Elemental"}, {"Paladin", "ret", "Retribution"}, {"Rogue", "sub", "Subtlety"}, {"Rogue", "assass", "Assassination"},
	{"Priest", "disc", "Discipline"}, {"Hunter", "survival", "Survival"}, {"Warlock", "demo", "Demonology"}, {"Mage", "arc", "Arcane"},
}

func TestOfflineBenchmarkSpecTypedInFewLetters(t *testing.T) {
	ds := snapshot()
	rows, err := ds.Filter("talent_builds", store.Range{Column: "order", Min: 1})
	if err != nil {
		t.Fatal(err)
	}
	specs := map[string]map[string]bool{}
	for _, r := range rows {
		if specs[text(r["class"])] == nil {
			specs[text(r["class"])] = map[string]bool{}
		}
		specs[text(r["class"])][text(r["spec"])] = true
	}
	var out []benchRow
	for _, tc := range scShortCases {
		var starts []string
		for s := range specs[tc.class] {
			if strings.HasPrefix(strings.ToLower(s), tc.typed) {
				starts = append(starts, s)
			}
		}
		sort.Strings(starts)
		lvl := 30
		p := Plan(character.Character{Class: strings.ToUpper(tc.class), Level: &lvl}, ds, Options{Spec: tc.typed})
		ref := strings.Join(starts, " or ")
		out = append(out, benchRow{fmt.Sprintf("%s asks for %q: the spec answered for", tc.class, tc.typed), p.Spec, ref + " (one spec starts with it)", scShortSrc,
			resultIf(len(starts) == 1 && starts[0] == tc.want && p.Spec == tc.want, "another spec than the one the letters start")})
	}
	finishBench(t, "talents-spec-typed", "Offline talent spec typed in a few letters", out)
}
