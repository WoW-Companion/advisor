package paths_test

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline disenchant, prospecting, gem cut, transmute and crafted bag benchmark: what the advisor puts before the model when a player asks what an item disenchants into and which
// Enchanting skill that takes, what prospecting an ore gives, how a gem is cut, which transmutes there are, at what skill one is learned and what it makes, and what a crafted bag is made of and
// at what skill, beside the dataset's rows, with no network. The disenchant answers are ask.DisenchantFacts over testdata/advice_snapshot (disenchant_yields: Everloot's bands per item class,
// quality and item level; items); the transmute and bag answers are ask.MaterialUseFacts over testdata/tradeskills_snapshot (recipes, recipe_reagents, items); the prospecting, gem cut and bag
// size answers are the limit facts (ask.LimitFacts) and the guide lookup (ask.GuideLookup). The dataset holds no Jewelcrafting recipe (no skill line of that name in recipes), so no prospecting
// result, gem cut or gem recipe; no crafting cooldown; no bag slot count; and no Enchanting skill for a disenchant. A case on those checks that the advisor says so, names nothing from memory and
// lets a guide page be read; a difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the model nothing or the wrong line before the fix. make offline-benchmark
// runs it; WOWC_BENCH_REPORT receives the tables.

const (
	dpDESrc     = "dataset disenchant_yields (item_class, quality, min/max_item_level, material_item_id, chance, min/max_count), items (class_id, quality, item_level, name); game: only uncommon or better armor and weapons disenchant (Warcraft Wiki, Disenchanting)"
	dpDESkill   = "the dataset has no Enchanting skill column for a disenchant band; game: the Enchanting skill a disenchant needs grows with item level (Warcraft Wiki, Disenchanting; Forever enchanting guide)"
	dpJewelSrc  = "the dataset's recipes hold no Jewelcrafting skill line (no recipe, no cut, no prospecting result), the data repo's curated professions hold none; game: Jewelcrafting prospects ore and cuts gems (Warcraft Wiki, Jewelcrafting)"
	dpTransSrc  = "dataset recipes (name, skill_line_name, learn_skill, creates_item_id), recipe_reagents, items (name); game: Alchemy transmutes (Warcraft Wiki, Transmute)"
	dpCoolSrc   = "the dataset has no cooldown column or table; game: an Alchemy transmute has a cooldown (Warcraft Wiki, Transmute)"
	dpBagSrc    = "dataset recipes (Tailoring and Leatherworking bag, quiver, pouch and satchel recipes; learn_skill), recipe_reagents, items (name)"
	dpBagSizeSr = "the dataset holds no bag slot count (items has no slots column); game: a crafted bag's slots are on its tooltip (Warcraft Wiki, Bag)"
)

// dpJewelRows is how many recipe rows the dataset holds for Jewelcrafting: the data gap the prospecting and gem cut cases rest on.
func dpJewelRows(t *testing.T) int {
	t.Helper()
	return len(tsRows(t, "recipes", "skill_line_name", "Jewelcrafting"))
}

// dpLine is the advisor's line that starts with start in the facts, or "".
func dpLine(f, start string) string {
	for _, l := range strings.Split(f, "\n") {
		if strings.HasPrefix(l, start) {
			return l
		}
	}
	return ""
}

// ---- disenchant ----

type dpDECase struct {
	q, item string
	before  bool
}

// dpDEItem checks what the advisor says of one disenchantable item named in the question: every material and chance of the item's band, as deExpected reads them from the rows.
func dpDEItem(t *testing.T, area, title string, cases []dpDECase) {
	t.Helper()
	ds := bdAdvice()
	var out []benchRow
	for _, tc := range cases {
		row := rowByName(t, ds, "items", tc.item)
		want := deExpected(t, ds, row)
		line := dpLine(ask.DisenchantFacts(ds, tc.q), "- "+tc.item+":")
		bad := ""
		switch {
		case len(want) == 0:
			bad = "the test item has no rated band"
		case !strings.Contains(line, "can be disenchanted"):
			bad = "no line for the item the question names"
		default:
			for _, w := range want {
				if !strings.Contains(line, w) {
					bad = "the line lacks " + w
					break
				}
			}
		}
		ref := fmt.Sprintf("%s item level %d: %s", map[int64]string{2: "weapon", 4: "armor"}[num(row["class_id"])], num(row["item_level"]), strings.Join(want, ", "))
		out = append(out, prRow(tc.q, pcCut(line, 170), ref, dpDESrc, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkDisenchantNamedLinked(t *testing.T) {
	dpDEItem(t, "disenchant-named-linked", "Offline disenchanting: an item linked in the question", []dpDECase{
		{"What does [Green Silk Armor] disenchant into?", "Green Silk Armor", false},
		{"What does [Copper Shortsword] break down into?", "Copper Shortsword", false},
		{"Can I disenchant [Dusky Leather Armor]?", "Dusky Leather Armor", false},
	})
}

func TestOfflineBenchmarkDisenchantNamedPlain(t *testing.T) {
	dpDEItem(t, "disenchant-named-plain", "Offline disenchanting: an item named without a link", []dpDECase{
		{"What does Green Silk Armor disenchant into?", "Green Silk Armor", false},
		{"Can I disenchant Dusky Leather Armor?", "Dusky Leather Armor", false},
		{"What do I get from disenchanting a Murloc Scale Breastplate?", "Murloc Scale Breastplate", false},
		{"Is Copper Battle Axe worth disenchanting?", "Copper Battle Axe", false},
	})
}

// dpMaterialBands are the rated bands (class, quality, item level, chance) the dataset gives a material, read straight from disenchant_yields.
func dpMaterialBands(t *testing.T, ds store.DataStore, material string) (out []string) {
	t.Helper()
	bands, err := ds.Filter("disenchant_yields", store.Range{Column: "band_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bands {
		it, err := ds.Get("items", num(b["material_item_id"]))
		if err != nil || text(it["name"]) != material || text(b["state"]) == "none" {
			continue
		}
		out = append(out, fmt.Sprintf("%s %s item level %d to %d (%.0f%%", text(b["quality"]), text(b["item_class"]), num(b["min_item_level"]), num(b["max_item_level"]), bdF64(b["chance"])*100))
	}
	return out
}

func TestOfflineBenchmarkDisenchantByMaterial(t *testing.T) {
	ds := bdAdvice()
	var out []benchRow
	for _, tc := range []struct{ q, material string }{
		{"What does Strange Dust come from when I disenchant?", "Strange Dust"},
		{"Which items disenchant into Soul Dust?", "Soul Dust"},
		{"What is the chance of Vision Dust from disenchanting?", "Vision Dust"},
	} {
		want := dpMaterialBands(t, ds, tc.material)
		f := ask.DisenchantFacts(ds, tc.q)
		line := dpLine(f, "- "+tc.material+":")
		bad := ""
		if len(want) == 0 {
			bad = "the test material has no rated band"
		} else if line == "" {
			bad = "no line listing the bands that give the material"
		}
		for _, w := range want {
			if bad == "" && !strings.Contains(line, w) {
				bad = "the line lacks the band " + w
			}
		}
		out = append(out, prRow(tc.q, pcCut(line, 170), strings.Join(want, "; "), dpDESrc, true, bad))
	}
	finish(t, "disenchant-by-material", "Offline disenchanting: which items give a disenchant material", out)
}

func TestOfflineBenchmarkDisenchantByLevelAndQuality(t *testing.T) {
	ds := bdAdvice()
	var out []benchRow
	for _, tc := range []struct {
		q, quality, class string
		level             int64
	}{
		{"What does a green armor of item level 33 disenchant into?", "uncommon", "armor", 33},
		{"What do I get from disenchanting an uncommon sword of item level 12?", "uncommon", "weapon", 12},
		{"What does an ilvl 38 green chest disenchant into?", "uncommon", "armor", 38},
	} {
		bands, _ := ds.Filter("disenchant_yields", store.Range{Column: "band_id", Min: int64(0)})
		var want []string
		for _, b := range bands {
			if text(b["quality"]) == tc.quality && text(b["item_class"]) == tc.class && tc.level >= num(b["min_item_level"]) && tc.level <= num(b["max_item_level"]) {
				name := fmt.Sprintf("item %d", num(b["material_item_id"]))
				if it, err := ds.Get("items", num(b["material_item_id"])); err == nil && text(it["name"]) != "" {
					name = text(it["name"])
				}
				want = append(want, fmt.Sprintf("%s %.0f%%", name, bdF64(b["chance"])*100))
			}
		}
		f := ask.DisenchantFacts(ds, tc.q)
		line := dpLine(f, fmt.Sprintf("- %s %s of item level %d:", tc.quality, tc.class, tc.level))
		bad := ""
		if len(want) == 0 {
			bad = "the test band has no rows"
		} else if line == "" {
			bad = "no line for the quality, class and item level the question gives"
		}
		for _, w := range want {
			if bad == "" && !strings.Contains(line, w) {
				bad = "the line lacks " + w
			}
		}
		out = append(out, prRow(tc.q, pcCut(line, 170), fmt.Sprintf("%s %s, item level %d: %s", tc.quality, tc.class, tc.level, strings.Join(want, ", ")), dpDESrc, true, bad))
	}
	finish(t, "disenchant-level-quality", "Offline disenchanting: a quality and item level given without an item", out)
}

func TestOfflineBenchmarkDisenchantRules(t *testing.T) {
	ds := bdAdvice()
	var out []benchRow
	for _, tc := range []struct {
		q, want, why string
		data         bool
	}{
		{"Can I disenchant a white item?", "only uncommon or better armor and weapons can be disenchanted", "common quality cannot be disenchanted", false},
		{"Can I disenchant [Linen Cloth]?", "cannot be disenchanted", "a trade good (class 7) cannot be disenchanted", false},
		{"What does a rare item of level 55 disenchant into?", "uncommon armor (item level 5 to 45)", "the dataset's bands cover uncommon only: no rare band to state", true},
	} {
		f := ask.DisenchantFacts(ds, tc.q)
		bad := ""
		switch {
		case !strings.Contains(f, tc.want):
			bad = "the rule or band coverage is not stated"
		case tc.data:
			bad = "(data) the dataset holds no rare or epic disenchant band: the advisor says what it covers and names no material"
		}
		out = append(out, prRow(tc.q, pcCut(f, 120), tc.why, dpDESrc, false, bad))
	}
	finish(t, "disenchant-rules", "Offline disenchanting: what can be disenchanted and what the bands cover", out)
}

func TestOfflineBenchmarkDisenchantSkillNeeded(t *testing.T) {
	ds := bdAdvice()
	var out []benchRow
	for _, q := range []string{
		"What Enchanting skill do I need to disenchant a green item?",
		"At what enchanting level can I disenchant a level 40 green?",
		"Do I need Enchanting to disenchant a blue piece of armor?",
	} {
		f := ask.DisenchantFacts(ds, q)
		bad := ""
		switch {
		case !strings.Contains(f, "the data holds no Enchanting skill needed"):
			bad = "no line saying the data holds no Enchanting skill for a disenchant"
		case !ask.GuideLookup(q):
			bad = "no guide page may be read for the Enchanting skill a disenchant needs"
		default:
			bad = "(data) the dataset holds no Enchanting skill for a disenchant band: the advisor says so and names none"
		}
		out = append(out, prRow(q, pcCut(f, 60), "the skill is not in the dataset; a guide page may be read", dpDESkill, true, bad))
	}
	finish(t, "disenchant-skill", "Offline disenchanting: the Enchanting skill a disenchant needs", out)
}

// ---- prospecting and gem cutting ----

func TestOfflineBenchmarkProspectingAndGems(t *testing.T) {
	jewel := dpJewelRows(t)
	var out []benchRow
	for _, q := range []string{
		"What does prospecting Mithril Ore give?",
		"How do I prospect Thorium Ore?",
		"Can I prospect Copper Ore?",
		"What skill do I need to prospect Tin Ore?",
		"Which gems come from prospecting Tin Ore?",
		"Who teaches jewelcrafting?",
		"How do I level jewelcrafting?",
		"What do I need to cut a Star Ruby?",
		"What skill do I need to cut an Aquamarine?",
		"What gems can I cut as a jeweler?",
		"Which gem cut is best for a mage?",
	} {
		f := ask.LimitFacts(q)
		line := ""
		for _, l := range strings.Split(f, "\n") {
			if strings.HasPrefix(l, "Jewelcrafting and prospecting:") {
				line = l
			}
		}
		bad := ""
		switch {
		case jewel > 0:
			bad = "the dataset holds Jewelcrafting recipes the advisor does not use"
		case line == "":
			bad = "no line saying the data holds no Jewelcrafting recipe, prospecting result or gem cut"
		case !ask.GuideLookup(q):
			bad = "no guide page may be read for what the data does not hold"
		default:
			bad = "(data) the dataset holds no Jewelcrafting recipe, prospecting result or gem cut: the advisor says so and names none"
		}
		out = append(out, prRow(q, pcCut(line, 120), fmt.Sprintf("%d Jewelcrafting recipe rows; a guide page may be read", jewel), dpJewelSrc, true, bad))
	}
	finish(t, "prospecting-gems", "Offline prospecting and gem cutting: the data holds no Jewelcrafting, so the advisor says so", out)
}

func TestOfflineBenchmarkProspectingNotOverMatched(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"What does Mithril Ore smelt into?",
		"Where do I mine Thorium Ore?",
		"What does Enchant Bracer - Minor Stamina need?",
		"Is the prospector's quest worth it?",
	} {
		f := ask.LimitFacts(q)
		bad := ""
		if strings.Contains(f, "Jewelcrafting and prospecting:") {
			bad = "the Jewelcrafting line was added to a question that is not about prospecting, gem cutting or Jewelcrafting"
		}
		out = append(out, prRow(q, pcCut(firstLine(f), 80), "not a prospecting or gem cut question", dpJewelSrc, false, bad))
	}
	finish(t, "prospecting-scope", "Offline prospecting and gem cutting: other ore and enchanting questions get no such line", out)
}

// ---- transmutes ----

// dpRecipe is the one recipe row of the profession with the name.
func dpRecipe(t *testing.T, name, prof string) store.Row {
	t.Helper()
	for _, r := range tsRows(t, "recipes", "name", name) {
		if text(r["skill_line_name"]) == prof {
			return r
		}
	}
	t.Fatalf("%s: no %s recipe row", name, prof)
	return nil
}

type dpRecipeCase struct {
	q, recipe, prof string
	before          bool
}

// dpRecipeRun checks the line the advisor gives for a recipe (named by its recipe name or the item it makes): the skill it is learned at and every material, from the recipe row.
func dpRecipeRun(t *testing.T, area, title, src string, cases []dpRecipeCase) {
	t.Helper()
	ds := tsStore()
	var out []benchRow
	for _, tc := range cases {
		rec := dpRecipe(t, tc.recipe, tc.prof)
		mats := pcMaterials(t, rec)
		f := ask.MaterialUseFacts(ds, tc.q)
		line := ""
		for _, l := range strings.Split(f, "\n") {
			if strings.HasPrefix(l, "- "+tc.recipe+":") || strings.Contains(l, " recipe "+tc.recipe+" (skill") {
				line = l
			}
		}
		skill := fmt.Sprintf("skill %d", num(rec["learn_skill"]))
		bad := ""
		switch {
		case line == "":
			bad = "no line for the recipe the question names"
		case !strings.Contains(line, skill):
			bad = "the line lacks the recipe's skill " + skill
		default:
			for _, m := range mats {
				if !strings.Contains(line, m) {
					bad = "the line lacks " + m
					break
				}
			}
		}
		out = append(out, prRow(tc.q, pcCut(line, 180), fmt.Sprintf("%s %s, %s", tc.prof, skill, strings.Join(mats, ", ")), src, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkTransmuteRecipes(t *testing.T) {
	dpRecipeRun(t, "transmute-recipes", "Offline transmutes: the recipe, its skill and what it takes", dpTransSrc, []dpRecipeCase{
		{"What alchemy skill does Transmute: Air to Fire need?", "Transmute: Air to Fire", "Alchemy", false},
		{"What does Transmute: Iron to Gold make?", "Transmute: Iron to Gold", "Alchemy", false},
		{"What do I need for Transmute: Elemental Fire?", "Transmute: Elemental Fire", "Alchemy", false},
		{"At what skill can I learn Transmute: Mithril to Truesilver?", "Transmute: Mithril to Truesilver", "Alchemy", true},
		{"How much alchemy do I need to transmute Arcanite?", "Transmute: Arcanite", "Alchemy", true},
		{"Can I transmute Iron to Gold?", "Transmute: Iron to Gold", "Alchemy", true},
		{"What alchemy level is needed to transmute Earth to Water?", "Transmute: Earth to Water", "Alchemy", true},
		{"How do I make an Arcanite Bar?", "Transmute: Arcanite", "Alchemy", true},
	})
}

// dpListWant is the "Name (skill N)" entries of the profession's recipes whose name matches re (and not not), read from the rows.
func dpListWant(t *testing.T, prof string, re, not *regexp.Regexp) []string {
	t.Helper()
	var out []string
	for _, r := range tsRows(t, "recipes", "skill_line_name", prof) {
		n := text(r["name"])
		if re.MatchString(n) && (not == nil || !not.MatchString(n)) {
			out = append(out, fmt.Sprintf("%s (skill %d)", n, num(r["learn_skill"])))
		}
	}
	sort.Strings(out)
	return out
}

func TestOfflineBenchmarkTransmuteList(t *testing.T) {
	ds := tsStore()
	want := dpListWant(t, "Alchemy", regexp.MustCompile(`^Transmute: `), nil)
	var out []benchRow
	for _, q := range []string{
		"What transmutes does alchemy have?",
		"Which transmutes can I learn at 275 alchemy?",
		"List the alchemy transmutes and their skill",
	} {
		f := ask.MaterialUseFacts(ds, q)
		bad := ""
		if len(want) == 0 {
			bad = "the dataset has no transmute"
		} else if !strings.Contains(f, "Alchemy transmutes") {
			bad = "no list of the transmutes the recipe rows hold"
		}
		for _, w := range want {
			if bad == "" && !strings.Contains(f, w) {
				bad = "the list lacks " + w
			}
		}
		out = append(out, prRow(q, pcCut(dpLine(f, "- Alchemy transmutes"), 170), fmt.Sprintf("%d Alchemy recipes named Transmute: %s", len(want), pcCut(strings.Join(want, ", "), 90)), dpTransSrc, true, bad))
	}
	finish(t, "transmute-list", "Offline transmutes: which transmutes there are and at what skill", out)
}

func TestOfflineBenchmarkTransmuteCooldown(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, recipe string }{
		{"How long is the cooldown on Transmute: Arcanite?", "Transmute: Arcanite"},
		{"Does Transmute: Iron to Gold have a cooldown?", "Transmute: Iron to Gold"},
		{"How often can I transmute Elemental Fire?", "Transmute: Elemental Fire"},
	} {
		f := ask.LimitFacts(tc.q)
		rec := dpRecipe(t, tc.recipe, "Alchemy")
		bad := ""
		switch {
		case pcCooldownColumns(rec):
			bad = "the recipe row holds a cooldown the advisor does not use"
		case !vtSays(f, "Crafting cooldowns:"):
			bad = "no line saying the data holds no crafting cooldown"
		case !ask.GuideLookup(tc.q):
			bad = "no guide page may be read for the length of a transmute's cooldown"
		default:
			bad = "(data) the recipe row has no cooldown column: the advisor says so and names no length"
		}
		out = append(out, prRow(tc.q, pcCut(firstLine(f), 100), "the transmute has a cooldown in the game; the dataset holds none; a guide page may be read", dpCoolSrc, false, bad))
	}
	finish(t, "transmute-cooldown", "Offline transmutes: the cooldown, which the data does not hold", out)
}

// ---- crafted bags ----

func TestOfflineBenchmarkBagRecipes(t *testing.T) {
	dpRecipeRun(t, "bag-recipes", "Offline crafted bags: the recipe, its skill and its materials", dpBagSrc, []dpRecipeCase{
		{"What do I need to make a Mooncloth Bag?", "Mooncloth Bag", "Tailoring", false},
		{"What skill do I need for a Mageweave Bag?", "Mageweave Bag", "Tailoring", false},
		{"What does a Kodo Hide Bag need?", "Kodo Hide Bag", "Leatherworking", false},
		{"What do I need to make Heavy Quiver?", "Heavy Quiver", "Leatherworking", false},
		{"What is a Soul Pouch made of?", "Soul Pouch", "Tailoring", false},
		{"What do I need to make a Felcloth Bag?", "Felcloth Bag", "Tailoring", false},
		{"How many Mooncloth do I need for a Mooncloth Bag?", "Mooncloth Bag", "Tailoring", false},
		{"At what skill can I make a Runecloth Bag?", "Runecloth Bag", "Tailoring", true},
		{"What tailoring skill is needed for Enchanted Mageweave Pouch?", "Enchanted Mageweave Pouch", "Tailoring", false},
		{"At what skill does leatherworking make the Thick Leather Ammo Pouch?", "Thick Leather Ammo Pouch", "Leatherworking", true},
		{"How high does my tailoring need to be for Core Felcloth Bag?", "Core Felcloth Bag", "Tailoring", false},
	})
}

var (
	dpBagName = regexp.MustCompile(`(?i)\b(?:bag|quiver|pouch|satchel)\b`)
	dpBagNot  = regexp.MustCompile(`(?i)bomb`)
)

func TestOfflineBenchmarkBagList(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct{ q, prof string }{
		{"Which bags can tailoring make?", "Tailoring"},
		{"What is the biggest bag a tailor can make?", "Tailoring"},
		{"Which leatherworking bags and quivers can I make?", "Leatherworking"},
		{"What bags can a leatherworker craft?", "Leatherworking"},
	} {
		want := dpListWant(t, tc.prof, dpBagName, dpBagNot)
		f := ask.MaterialUseFacts(ds, tc.q)
		bad := ""
		if len(want) == 0 {
			bad = "the dataset has no bag recipe"
		} else if !strings.Contains(f, tc.prof+" bags") {
			bad = "no list of the bag recipes the rows hold"
		}
		for _, w := range want {
			if bad == "" && !strings.Contains(f, w) {
				bad = "the list lacks " + w
			}
		}
		out = append(out, prRow(tc.q, pcCut(dpLine(f, "- "+tc.prof+" bags"), 170), fmt.Sprintf("%d %s recipes for a bag, quiver, pouch or satchel: %s", len(want), tc.prof, pcCut(strings.Join(want, ", "), 90)), dpBagSrc, true, bad))
	}
	finish(t, "bag-list", "Offline crafted bags: which bags a profession makes and at what skill", out)
}

func TestOfflineBenchmarkBagSlots(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"How many slots does a Mooncloth Bag have?",
		"How many slots does a Kodo Hide Bag have?",
		"Is a Bottomless Bag bigger than a Runecloth Bag?",
		"What is the biggest bag a tailor can make?",
	} {
		f := ask.LimitFacts(q)
		bad := ""
		switch {
		case !vtSays(f, "Bag and bank size:"):
			bad = "no line saying the data holds no bag slot count"
		case !ask.GuideLookup(q):
			bad = "no guide page may be read for a bag's slots"
		default:
			bad = "(data) the dataset holds no bag slot count: the advisor says so and names none"
		}
		out = append(out, prRow(q, pcCut(firstLine(f), 100), "a bag's slots are in the game; the dataset holds none; a guide page may be read", dpBagSizeSr, false, bad))
	}
	finish(t, "bag-slots", "Offline crafted bags: the slot count, which the data does not hold", out)
}

// TestOfflineBenchmarkBagRecipeRowsDuplicated: the dataset lists Bottomless Bag twice with different materials (a data finding); the advisor must give each row's materials, not hide one.
func TestOfflineBenchmarkBagRecipeRowsDuplicated(t *testing.T) {
	ds := tsStore()
	q := "What does Bottomless Bag need?"
	var rows []store.Row
	for _, r := range tsRows(t, "recipes", "name", "Bottomless Bag") {
		if text(r["skill_line_name"]) == "Tailoring" {
			rows = append(rows, r)
		}
	}
	if len(rows) == 0 {
		t.Fatal("no Bottomless Bag recipe row")
	}
	f := ask.MaterialUseFacts(ds, q)
	var out []benchRow
	bad := ""
	var refs []string
	for _, r := range rows {
		mats := pcMaterials(t, r)
		refs = append(refs, fmt.Sprintf("skill %d: %s", num(r["learn_skill"]), strings.Join(mats, ", ")))
		found := false
		for _, l := range strings.Split(f, "\n") {
			ok := strings.HasPrefix(l, "- Bottomless Bag:")
			for _, m := range mats {
				ok = ok && strings.Contains(l, m)
			}
			found = found || ok
		}
		if !found && bad == "" {
			bad = "a recipe row's materials are not given: " + strings.Join(mats, ", ")
		}
	}
	if bad == "" && len(rows) > 1 {
		bad = fmt.Sprintf("(data) the recipes table holds %d Tailoring rows named Bottomless Bag with different materials: the advisor gives each and says there are %d", len(rows), len(rows))
	}
	out = append(out, prRow(q, pcCut(strings.ReplaceAll(f, "\n", " / "), 220), strings.Join(refs, " | "), dpBagSrc, true, bad))
	finish(t, "bag-duplicate", "Offline crafted bags: a recipe the dataset lists twice", out)
}
