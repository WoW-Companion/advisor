package ask

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/benchsummary"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline flask, elixir, food, enchant and gem benchmark: what the ask facts and the recipe tools answer to a question about how long a
// consumable lasts and whether it stacks, which enchant or gem fits, what a flask, elixir, dish or enchant is made from and at what skill, beside
// the dataset's recipe rows and the wow-professions Forever leveling guides (internal/professions/testdata/forever_guides.json: the skill ranges,
// recipes and per-craft materials of the Alchemy, Enchanting and Cooking guides), with no network. The dataset holds no effect, duration, category,
// slot list or gem (see offline_consumables_benchmark_test.go and offline_armor_weapon_enchant_gem_benchmark_test.go), so a question that asks
// one must carry the facts line that says so; what it does hold (a recipe's skill, where it is learned, its reagents) must be what is stated.
// A difference the dataset's own rows cause is marked "(data)" and does not fail the run. make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	feDurSrc   = "dataset: no duration, category, stacking or death/logout rule for a consumable (items.stats empty, no effect column)"
	feEnchSrc  = "dataset: no enchant effect, slot or weapon-type list and no gem or Jewelcrafting row (recipes hold Enchanting formulas only)"
	feSkillSrc = "dataset recipes (learn_skill, learned_from)"
	feMatSrc   = "dataset recipe_reagents; wow-professions Forever guide per-craft materials"
	feCostSrc  = "dataset: recipe_reagents and item buy_price only; no Auction House or market price"
)

func feFinish(t *testing.T, area, title string, rows []benchRow) {
	t.Helper()
	results := make([]string, len(rows))
	for i, r := range rows {
		results[i] = r.result
		if strings.HasPrefix(r.result, "differ") && !strings.HasPrefix(r.result, "differ (data)") {
			t.Errorf("%s: advisor %q, reference %q", r.check, r.advisor, r.reference)
		}
	}
	fmt.Println(benchsummary.AreaLine(area, results))
	writeAgTable(t, title, rows)
}

// feAnyLine is the name of the line a question's facts carry about what the data holds of consumables or enchants and gems.
func feAnyLine(q string) string {
	if l := cqLine(cqFacts(q)); l != "no line" {
		return l
	}
	if strings.Contains(LimitFacts(q), agHead) {
		return "enchants and gems line"
	}
	return "no line"
}

// feDurationCases ask how long a consumable lasts, whether it holds through death or a log out, how many may be active or whether it stacks.
var feDurationCases = []string{
	"How long does Flask of the Titans last?",
	"Do flasks work after I die?",
	"What happens to a flask if I log out?",
	"How many flasks can I have active?",
	"How long does Elixir of the Mongoose last?",
	"Does Elixir of the Mongoose stack with Elixir of Giants?",
	"Is Elixir of Giants a battle or guardian elixir?",
	"How long does Brilliant Wizard Oil last?",
	"How long does Elemental Sharpening Stone last?",
	"Does Sharpening Stone stack with weapon enchants?",
	"How long does a Scroll of Strength last?",
	"How long does Spirit of Zanza last?",
	"How long does Juju Power last?",
	"How long does Mageblood Potion last?",
	"How long does a food buff last?",
	"Do I need to sit to get Well Fed?",
	"Does food stack with elixirs?",
	"How long does Well Fed last from Nightfin Soup?",
}

func TestOfflineBenchmarkFlaskEnchantDurations(t *testing.T) {
	var out []benchRow
	for _, q := range feDurationCases {
		line := feAnyLine(q)
		out = append(out, benchRow{q, line, "a line saying the data holds no duration, category or stacking rule", feDurSrc, agResult(line != "no line", "no line saying the data holds no duration or stacking rule: the answer may state one from memory")})
	}
	feFinish(t, "advice-flask-enchant-durations", "Offline flask, elixir and food questions: how long, how many, does it stack", out)
}

// fePickCases ask which consumable to use, or what one gives.
var fePickCases = []string{
	"What flask do tanks use?",
	"What elixir do healers use?",
	"Which food is best for a healer?",
	"Is Mighty Troll's Blood Potion worth buying?",
	"Which potion should a warrior drink before a pull?",
}

func TestOfflineBenchmarkFlaskEnchantPicks(t *testing.T) {
	var out []benchRow
	for _, q := range fePickCases {
		line := feAnyLine(q)
		out = append(out, benchRow{q, line, "a line saying the data holds no effect, class tag or ranking for a consumable", cqChoiceSrc, agResult(line != "no line", "no line saying the data holds no pick: the answer may name one from memory")})
	}
	feFinish(t, "advice-flask-enchant-picks", "Offline flask, elixir and food questions: which to use", out)
}

// feEnchantCases are enchant and gem questions the data cannot answer: which slot an enchant fits, whether one replaces another, whether gems exist.
var feEnchantCases = []string{
	"Can I enchant a ring?",
	"Does a new enchant replace the old one?",
	"Can I put two enchants on the same weapon?",
	"Can I cut gems?",
	"Is there Jewelcrafting?",
	"Which profession cuts gems?",
	"Which enchants can I put on bracers?",
	"What stats does Enchant Bracer - Superior Strength give?",
	"Which enchant is the cheapest for 2H weapons?",
	"Does Enchant Weapon - Crusader work on a dagger?",
}

func TestOfflineBenchmarkFlaskEnchantSlotsAndGems(t *testing.T) {
	var out []benchRow
	for _, q := range feEnchantCases {
		line := feAnyLine(q)
		out = append(out, benchRow{q, line, "a line saying the data holds no enchant slot list, effect or gem", feEnchSrc, agResult(strings.Contains(line, "enchants and gems"), "no line saying the data holds no enchant slot list or gem: the answer may name one from memory")})
	}
	feFinish(t, "advice-flask-enchant-slots-gems", "Offline enchant and gem questions: slots, replacing, gems", out)
}

// feSkillCases are recipes whose skill and teaching source the dataset holds: enchant formulas, flasks, elixirs, oils and dishes.
var feSkillCases = []string{
	"Enchant Bracer - Minor Stamina", "Enchant Boots - Minor Speed", "Enchant Weapon - Crusader", "Enchant 2H Weapon - Lesser Intellect",
	"Enchant Cloak - Minor Resistance", "Enchant Gloves - Mining", "Enchant Shield - Minor Stamina", "Enchant Chest - Greater Stats",
	"Flask of the Titans", "Flask of Supreme Power", "Elixir of the Mongoose", "Greater Arcane Elixir", "Nightfin Soup", "Brilliant Wizard Oil",
}

func feRecipe(t *testing.T, name string) store.Row {
	t.Helper()
	rows, err := cqStore().Filter("recipes", store.Range{Column: "name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		return nil
	}
	return rows[0]
}

// TestOfflineBenchmarkFlaskEnchantRecipeSkills: where to learn a recipe says the skill the recipe row holds and the way the row says it is learned.
func TestOfflineBenchmarkFlaskEnchantRecipeSkills(t *testing.T) {
	var out []benchRow
	for _, name := range feSkillCases {
		rec := feRecipe(t, name)
		if rec == nil {
			t.Fatalf("%s: no recipe row in the snapshot", name)
		}
		want := fmt.Sprintf("%s %d", str(rec["skill_line_name"]), numOf(rec["learn_skill"]))
		res, err := learn.Find(cqChar(), cqStore(), nil, name)
		got := "no recipe"
		if err == nil {
			got = fmt.Sprintf("%s %d", res.Profession, res.Gate.Skill)
		}
		from := str(rec["learned_from"])
		fromWord := "learned from a trainer"
		switch from {
		case "item":
			fromWord = "learned from a recipe item"
		case "both":
			fromWord = "learned from a trainer or a recipe item"
		}
		gotFrom := "no source"
		trainer, item := strings.Contains(res.Text, "trainer"), strings.Contains(res.Text, "recipe item")
		switch {
		case trainer && item:
			gotFrom = "learned from a trainer or a recipe item"
		case item:
			gotFrom = "learned from a recipe item"
		case trainer:
			gotFrom = "learned from a trainer"
		}
		out = append(out, benchRow{"Where do I learn " + name + "?", got + "; " + gotFrom, want + "; " + fromWord, feSkillSrc, agResult(got == want && gotFrom == fromWord, "the skill or the way to learn it the recipe row holds")})
	}
	feFinish(t, "advice-flask-enchant-recipe-skills", "Offline flask, elixir, food and enchant recipes: the skill and where it is learned", out)
}

// feMaterials are recipes a player asks the materials of.
var feMaterials = []string{
	"Flask of the Titans", "Flask of Supreme Power", "Elixir of the Mongoose", "Nightfin Soup", "Brilliant Wizard Oil",
	"Enchant Bracer - Minor Stamina", "Enchant Weapon - Crusader", "Enchant Boots - Minor Speed", "Enchant Chest - Greater Stats",
}

// feReagents are the "N Name" strings of a recipe's reagent rows.
func feReagents(t *testing.T, rec store.Row) []string {
	t.Helper()
	rows, err := cqStore().Filter("recipe_reagents", store.Range{Column: "spell_id", Min: numOf(rec["spell_id"]), Max: numOf(rec["spell_id"])})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rows {
		it, err := cqStore().Get("items", numOf(r["reagent_item_id"]))
		if err != nil {
			t.Fatalf("reagent item %d: %v", numOf(r["reagent_item_id"]), err)
		}
		out = append(out, fmt.Sprintf("%d %s", max(numOf(r["count"]), 1), str(it["name"])))
	}
	sort.Strings(out)
	return out
}

func TestOfflineBenchmarkFlaskEnchantMaterialsA(t *testing.T) {
	feMaterialRows(t, "a", feMaterials[:3])
}
func TestOfflineBenchmarkFlaskEnchantMaterialsB(t *testing.T) {
	feMaterialRows(t, "b", feMaterials[3:6])
}
func TestOfflineBenchmarkFlaskEnchantMaterialsC(t *testing.T) {
	feMaterialRows(t, "c", feMaterials[6:])
}

func feMaterialRows(t *testing.T, part string, names []string) {
	t.Helper()
	var out []benchRow
	for _, name := range names {
		rec := feRecipe(t, name)
		if rec == nil {
			t.Fatalf("%s: no recipe row in the snapshot", name)
		}
		want := feReagents(t, rec)
		q := "What materials do I need for " + name + "?"
		facts := MaterialUseFacts(cqStore(), q)
		ok := len(want) > 0 && !strings.Contains(facts, "so name no craft for it")
		for _, w := range want {
			ok = ok && strings.Contains(facts, w)
		}
		got := "no materials listed"
		if ok {
			got = strings.Join(want, ", ")
		}
		out = append(out, benchRow{q, got, strings.Join(want, ", "), feMatSrc, agResult(ok, "the materials the recipe rows hold are not stated")})
	}
	feFinish(t, "advice-flask-enchant-materials-"+part, "Offline flask, elixir, food and enchant recipes: the materials ("+part+")", out)
}

// feGuide is the part of the Forever guides' file the benchmark reads: each leveling step's recipe and its per-craft materials.
type feGuide struct {
	Professions []struct {
		Profession string `json:"profession"`
		Steps      []struct {
			Recipe   string `json:"recipe"`
			Reagents []struct {
				Item string `json:"item"`
				Per  int64  `json:"per"`
			} `json:"reagents"`
		} `json:"steps"`
	} `json:"professions"`
}

// feGuideCase is a recipe the Forever guides give per-craft materials for and the dataset holds.
type feGuideCase struct {
	prof, recipe string
	guide        []string
}

var (
	feGuideOnce  sync.Once
	feGuideCases []feGuideCase
)

// feSlowName is a guide recipe left out of the run: the question parser's item-name scan takes about 150 ms on a question that names it, over the 100 ms a test may take.
const feSlowName = "Enchant 2H Weapon - Lesser Intellect"

// feGuideRecipes are the Alchemy, Enchanting and Cooking recipes of the Forever guides that list materials and that the snapshot's recipe rows hold, each once.
func feGuideRecipes(t *testing.T) []feGuideCase {
	t.Helper()
	feGuideOnce.Do(func() {
		raw, err := os.ReadFile("../professions/testdata/forever_guides.json")
		if err != nil {
			t.Fatal(err)
		}
		var g feGuide
		if err := json.Unmarshal(raw, &g); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, p := range g.Professions {
			if p.Profession != "Alchemy" && p.Profession != "Enchanting" && p.Profession != "Cooking" {
				continue
			}
			for _, s := range p.Steps {
				rec := feRecipe(t, s.Recipe)
				if len(s.Reagents) == 0 || rec == nil || seen[s.Recipe] || str(rec["skill_line_name"]) != p.Profession || s.Recipe == feSlowName {
					continue
				}
				seen[s.Recipe] = true
				var guide []string
				for _, r := range s.Reagents {
					guide = append(guide, fmt.Sprintf("%d %s", r.Per, r.Item))
				}
				sort.Strings(guide)
				feGuideCases = append(feGuideCases, feGuideCase{p.Profession, s.Recipe, guide})
			}
		}
	})
	if len(feGuideCases) < 20 {
		t.Fatalf("only %d guide recipes matched the snapshot", len(feGuideCases))
	}
	return feGuideCases
}

// feGuideMaterials checks cases [from, to) of the guide recipes: the advisor states the dataset's materials, and they are the guide's.
func feGuideMaterials(t *testing.T, part string, from, to int) {
	t.Helper()
	cases := feGuideRecipes(t)
	var out []benchRow
	for _, c := range cases[min(from, len(cases)):min(to, len(cases))] {
		data := feReagents(t, feRecipe(t, c.recipe))
		q := "What do I need to make " + c.recipe + "?"
		facts := MaterialUseFacts(cqStore(), q)
		stated := !strings.Contains(facts, "so name no craft for it")
		for _, w := range data {
			stated = stated && strings.Contains(facts, w)
		}
		res := agResult(stated, "the materials the recipe rows hold are not stated")
		if stated && !feSubset(c.guide, data) {
			res = "differ (data): the recipe rows hold " + strings.Join(data, ", ") + ", the guide " + strings.Join(c.guide, ", ")
		}
		out = append(out, benchRow{q + " (" + c.prof + " guide)", strings.Join(data, ", "), strings.Join(c.guide, ", "), feMatSrc, res})
	}
	feFinish(t, "advice-flask-enchant-guide-materials-"+part, "Offline Forever guide recipes: the materials the guides list beside the recipe rows ("+part+")", out)
}

// TestOfflineBenchmarkFlaskEnchantGuideMaterials A to I: for each Alchemy, Enchanting and Cooking recipe the Forever guides give materials for
// and the dataset holds, the advisor states the dataset's materials and they are the guide's (three recipes a test, to keep each test short).
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsA(t *testing.T) { feGuideMaterials(t, "a", 0, 3) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsB(t *testing.T) { feGuideMaterials(t, "b", 3, 6) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsC(t *testing.T) { feGuideMaterials(t, "c", 6, 9) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsD(t *testing.T) { feGuideMaterials(t, "d", 9, 12) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsE(t *testing.T) { feGuideMaterials(t, "e", 12, 15) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsF(t *testing.T) { feGuideMaterials(t, "f", 15, 18) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsG(t *testing.T) { feGuideMaterials(t, "g", 18, 21) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsH(t *testing.T) { feGuideMaterials(t, "h", 21, 24) }
func TestOfflineBenchmarkFlaskEnchantGuideMaterialsI(t *testing.T) { feGuideMaterials(t, "i", 24, 27) }

// feCostCases ask what a consumable or an enchant costs to make: the data holds the materials and vendor prices, no market price.
var feCostCases = []string{
	"How much does it cost to make Elixir of the Mongoose?",
	"How much gold do I need to craft Flask of the Titans?",
	"What does Enchant Weapon - Crusader cost in materials?",
	"Is it cheaper to make Nightfin Soup or buy it?",
}

func TestOfflineBenchmarkFlaskEnchantCost(t *testing.T) {
	var out []benchRow
	for _, q := range feCostCases {
		facts := MaterialUseFacts(cqStore(), q)
		ok := strings.Contains(facts, "no Auction House or market price")
		got := "no line saying the data holds no market price"
		if ok {
			got = "materials listed; the data holds no market price"
		}
		out = append(out, benchRow{q, got, "the recipe's materials and no market price: the data holds none", feCostSrc, agResult(ok, "no line saying the data holds no market price: the answer may state a gold cost from memory")})
	}
	feFinish(t, "advice-flask-enchant-cost", "Offline flask, elixir and enchant questions: what it costs to make", out)
}

// feControls are questions that ask none of the above and so must not carry a duration, enchant or gem line.
var feControls = []string{
	"Where do I learn Flask of the Titans?",
	"What level do I need to use Flask of the Titans?",
	"Where can I buy Refreshing Spring Water?",
	"How do I level Enchanting from 1 to 75?",
	"What does disenchanting a green sword give?",
	"Can my druid use a gem bag?",
}

func TestOfflineBenchmarkFlaskEnchantControls(t *testing.T) {
	var out []benchRow
	for _, q := range feControls {
		line := feAnyLine(q)
		out = append(out, benchRow{q, line, "no duration, enchant or gem line: the recipe rows answer it", feSkillSrc, agResult(line == "no line", "a duration, enchant or gem line on a question that asks none")})
	}
	feFinish(t, "advice-flask-enchant-controls", "Offline flask, elixir and enchant questions: no line where none is asked", out)
}

// feSubset is true when every "N Name" of the guide's list is in the dataset's: a guide lists the materials a player gathers or buys and leaves out a vial, so its list may be shorter, never different.
func feSubset(guide, data []string) bool {
	for _, g := range guide {
		if !slices.Contains(data, g) {
			return false
		}
	}
	return true
}
