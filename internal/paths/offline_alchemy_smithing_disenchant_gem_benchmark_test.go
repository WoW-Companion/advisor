package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline alchemy, blacksmithing, disenchant and jewelcrafting benchmark: what the advisor puts before the model when a player asks at what skill an Alchemy potion or elixir or a
// Blacksmithing weapon or armor recipe is learned, where it is learned (a trainer, or a recipe item), what colour it is at a skill (the orange, yellow, green and grey ranges), what it is made
// from, what disenchanting an item gives, and what Jewelcrafting can cut, beside the dataset's rows (recipes, recipe_items, recipe_reagents, trainers, trainer_spells, items,
// disenchant_yields, profession_routes), with no network and no browser. The reference of each case is worked out here from the rows, never through the advisor, and holds no figure from memory.
// The wow-professions.com Forever guide holds the same recipes as route steps (profession_routes) and holds no Jewelcrafting page; a case on a Jewelcrafting gem cut checks that the advisor says
// the data holds none and names no cut, and the difference is the dataset's, marked "(data)". A row marked "before" gave the model a wrong line, a partial one or none before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	asSkillSrc  = "dataset recipes (learn_skill, learn_skill_source), trainer_spells and recipe_items (required_skill); profession_notes ranks (skill_min, skill_cap, min_level)"
	asSourceSrc = "dataset recipes (learned_from), trainer_spells, trainers, recipe_items, items (the recipe item's name), vendor_sources, loot_sources, npcs"
	asColourSrc = "dataset recipes (learn_skill, yellow_skill, grey_skill); game rule: green from halfway between yellow and grey"
	asMatSrc    = "dataset recipe_reagents (reagent_item_id, count), items (name)"
	asRouteSrc  = "dataset profession_routes (the wow-professions.com Forever guide: skill_from, skill_to, recipe_name, crafts, notes)"
	asDESrc     = "dataset disenchant_yields (item_class, quality, min/max_item_level, material_item_id, chance, min/max_count), items; game: only uncommon or better armor and weapons disenchant"
	asJewelSrc  = "the dataset's recipes hold no Jewelcrafting skill line and profession_routes holds no Jewelcrafting page (curated routes: Alchemy, Blacksmithing, Cooking, Enchanting, Engineering, ...)"
)

// asRecipe is the one recipe of a name, from the recipe-learn snapshot, with the skill line the case expects.
func asRecipe(t *testing.T, name, prof string) store.Row {
	t.Helper()
	rec := rmRecipe(t, name)
	if text(rec["skill_line_name"]) != prof {
		t.Fatalf("recipe %q is %s in the snapshot, want %s", name, text(rec["skill_line_name"]), prof)
	}
	return rec
}

// asRecipeItem is the name of the recipe item (Recipe:, Plans:, Formula:) that teaches the recipe, "" when none.
func asRecipeItem(t *testing.T, rec store.Row) string {
	t.Helper()
	for _, ri := range rmRows(t, "recipe_items", "teaches_spell_id", num(rec["spell_id"])) {
		for _, it := range rmRows(t, "items", "id", num(ri["item_id"])) {
			if n := text(it["name"]); n != "" {
				return n
			}
		}
	}
	return ""
}

// asCase is one question about a recipe: the recipe and the character it is asked for.
type asCase struct {
	q, recipe, prof string
	typed           string // the name the player types for the recipe, when it is not the recipe's name in the rows
	skill           int    // the character's skill in the profession (0 for none)
	before          bool
}

// find is the tool's answer for the name the player types.
func (c asCase) find(level int) (learn.Result, error) {
	name := c.typed
	if name == "" {
		name = c.recipe
	}
	return learn.Find(rmChar("Horde", level), rmStore(), nil, name)
}

// ---- the skill a recipe is learned at ----

// asSkillRows checks the skill and rank the tool gives for each recipe: the rows' skill ("about" for the data's own estimate), the rank that skill belongs to and the level it is trained from.
func asSkillRows(t *testing.T, area, title string, cases []asCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		rec := asRecipe(t, c.recipe, c.prof)
		need, est := rmNeed(t, rec)
		res, err := c.find(60)
		want := fmt.Sprintf("It needs %s%s %d.", map[bool]string{true: "about ", false: ""}[est], c.prof, need)
		bad := ""
		switch {
		case err != nil:
			bad = "no recipe found: " + err.Error()
		case int64(res.Gate.Skill) != need || !strings.Contains(res.Text, want):
			bad = "another skill than the rows give"
		}
		rank, floor, lvl := rmRank(t, need)
		if rank != "" {
			line := fmt.Sprintf("Skill above %d needs the %s rank, trained from character level %d.", floor, rank, lvl)
			want += " " + line
			if bad == "" && !strings.Contains(res.Text, line) {
				bad = "another rank or level than the rows give"
			}
		}
		out = append(out, prRow(c.q, firstLineMatching(res.Text, "It needs"), want, asSkillSrc, c.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkAlchemySmithingSkillAlchemy(t *testing.T) {
	asSkillRows(t, "alchemysmithing-skill-alchemy", "Offline Alchemy potion and elixir recipes: the skill and rank", []asCase{
		{q: "What alchemy skill do I need for Elixir of Agility?", recipe: "Elixir of Agility", prof: "Alchemy"},
		{q: "At what skill can I learn Greater Mana Potion?", recipe: "Greater Mana Potion", prof: "Alchemy"},
		{q: "What skill does Elixir of the Mongoose need?", recipe: "Elixir of the Mongoose", prof: "Alchemy"},
		{q: "How high must alchemy be for Mighty Rage Potion?", recipe: "Mighty Rage Potion", prof: "Alchemy"},
		{q: "What alchemy for Superior Mana Potion?", recipe: "Superior Mana Potion", prof: "Alchemy"},
		{q: "What skill is the Flask of the Titans learned at?", recipe: "Flask of the Titans", prof: "Alchemy"},
		{q: "At what alchemy skill do I learn Minor Mana Potion?", recipe: "Minor Mana Potion", prof: "Alchemy"},
		{q: "What skill do I need for Elixir of Giants?", recipe: "Elixir of Greater Strength", typed: "Elixir of Giants", prof: "Alchemy", before: true},
	})
}

func TestOfflineBenchmarkAlchemySmithingSkillSmithing(t *testing.T) {
	asSkillRows(t, "alchemysmithing-skill-smithing", "Offline Blacksmithing weapon and armor recipes: the skill and rank", []asCase{
		{q: "What blacksmithing skill do I need for Thorium Armor?", recipe: "Thorium Armor", prof: "Blacksmithing"},
		{q: "At what skill can I learn Truesilver Gauntlets?", recipe: "Truesilver Gauntlets", prof: "Blacksmithing"},
		{q: "What skill does Arcanite Reaper need?", recipe: "Arcanite Reaper", prof: "Blacksmithing"},
		{q: "How much blacksmithing for Heavy Mithril Axe?", recipe: "Heavy Mithril Axe", prof: "Blacksmithing"},
		{q: "What skill is Dark Iron Plate learned at?", recipe: "Dark Iron Plate", prof: "Blacksmithing"},
		{q: "What blacksmithing for Copper Shortsword?", recipe: "Copper Shortsword", prof: "Blacksmithing"},
		{q: "At what skill do I learn Imperial Plate Chest?", recipe: "Imperial Plate Chest", prof: "Blacksmithing"},
	})
}

// ---- where a recipe is learned ----

// asSourceRows checks the answer to "where do I learn it": a recipe a trainer teaches names the trainers the rows give for the side, or says to ask a trainer; a recipe a recipe item teaches names that item
// and no trainer; the dataset's vendors and creatures it names no place for are said to be unnamed.
func asSourceRows(t *testing.T, area, title string, cases []asCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		rec := asRecipe(t, c.recipe, c.prof)
		res, err := c.find(60)
		from := text(rec["learned_from"])
		item := asRecipeItem(t, rec)
		names, _ := rmNamedTrainers(t, rec)
		bad, ref := "", ""
		switch {
		case err != nil:
			bad = "no recipe found: " + err.Error()
		case from == "trainer":
			ref = "learned from a trainer: " + strings.Join(names, ", ")
			for _, w := range res.Ways {
				if w.Kind != learn.Trainer || !containsStr(names, w.Name) || rmZoneSide[w.Zone] == "Alliance" {
					bad = "a place the rows do not give, or one of the other side"
				}
			}
			if bad == "" && len(res.Ways) == 0 && !strings.HasPrefix(res.Text, "Ask a") {
				bad = "it names no trainer and does not say to ask one"
			}
			if bad == "" && strings.Contains(res.Text, "recipe item") {
				bad = "sends the player to a recipe item for a trainer recipe"
			}
		case from == "item":
			ref = "learned from the recipe item " + item
			if !strings.Contains(res.Text, "It is learned from the recipe item "+item) {
				bad = "does not name the recipe item the rows give"
			}
			if bad == "" && strings.Contains(res.Text, "trainer") {
				bad = "sends the player to a trainer for a recipe-item recipe"
			}
			if bad == "" && len(res.Ways) == 0 && !strings.Contains(res.Text, "names no place that sells or drops it") {
				bad = "names no place and does not say the data names none"
			}
		default: // both: a trainer teaches it, and so does a recipe item: the trainer answers a player who is looking for a place
			ref = "learned from a trainer (" + strings.Join(names, ", ") + ") and also from the recipe item " + item
			for _, w := range res.Ways {
				if w.Kind != learn.Trainer || !containsStr(names, w.Name) {
					bad = "a place the rows do not give"
				}
			}
			if bad == "" && len(res.Ways) == 0 {
				bad = "names no trainer for a recipe a trainer teaches"
			}
		}
		out = append(out, prRow(c.q, firstLine(res.Text), ref, asSourceSrc, c.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkAlchemySmithingSourceAlchemy(t *testing.T) {
	asSourceRows(t, "alchemysmithing-source-alchemy", "Offline Alchemy potion and elixir recipes: where each is learned", []asCase{
		{q: "Where do I learn Elixir of Agility?", recipe: "Elixir of Agility", prof: "Alchemy"},
		{q: "Is Greater Mana Potion taught by a trainer?", recipe: "Greater Mana Potion", prof: "Alchemy"},
		{q: "Where does the Elixir of the Mongoose recipe come from?", recipe: "Elixir of the Mongoose", prof: "Alchemy"},
		{q: "Who sells the Mighty Rage Potion recipe?", recipe: "Mighty Rage Potion", prof: "Alchemy"},
		{q: "Is Elixir of Minor Fortitude from a trainer or a recipe?", recipe: "Elixir of Minor Fortitude", prof: "Alchemy"},
		{q: "Where do I learn Elixir of Greater Agility?", recipe: "Elixir of Greater Agility", prof: "Alchemy"},
		{q: "Where do I get the Elixir of Giants recipe?", recipe: "Elixir of Greater Strength", typed: "Elixir of Giants", prof: "Alchemy", before: true},
	})
}

func TestOfflineBenchmarkAlchemySmithingSourceSmithing(t *testing.T) {
	asSourceRows(t, "alchemysmithing-source-smithing", "Offline Blacksmithing weapon and armor recipes: where each is learned", []asCase{
		{q: "Where do I learn Mithril Coif?", recipe: "Mithril Coif", prof: "Blacksmithing"},
		{q: "Which trainer teaches Heavy Mithril Axe?", recipe: "Heavy Mithril Axe", prof: "Blacksmithing"},
		{q: "Is Copper Shortsword a trainer recipe?", recipe: "Copper Shortsword", prof: "Blacksmithing"},
		{q: "Where do I get the Thorium Armor plans?", recipe: "Thorium Armor", prof: "Blacksmithing"},
		{q: "Is Dark Iron Plate from a trainer or a drop?", recipe: "Dark Iron Plate", prof: "Blacksmithing"},
		{q: "Where can I get the Arcanite Reaper plans?", recipe: "Arcanite Reaper", prof: "Blacksmithing"},
	})
}

// ---- the orange, yellow, green and grey ranges ----

// asColourWant is the colour line the rows give a recipe: orange from the learn skill to just below yellow, yellow from its yellow skill, green from halfway to grey, grey from its grey skill; "about" before the
// orange band when the learn skill is the data's own estimate.
func asColourWant(rec store.Row, est bool) string {
	l, y, g := num(rec["learn_skill"]), num(rec["yellow_skill"]), num(rec["grey_skill"])
	green := (y + g) / 2
	about := map[bool]string{true: "about ", false: ""}[est]
	orange := fmt.Sprintf("orange %s%d to %d", about, l, y-1)
	if l >= y {
		orange = fmt.Sprintf("no orange band (the row's learn skill %d is not below its yellow skill)", l)
	}
	return fmt.Sprintf("%s, yellow %d to %d, green %d to %d, grey from %d", orange, y, green-1, green, g-1, g)
}

// asColourAt is the colour at a skill by the same rule.
func asColourAt(rec store.Row, skill int64) string {
	y, g := num(rec["yellow_skill"]), num(rec["grey_skill"])
	switch {
	case skill < y:
		return "orange"
	case skill < (y+g)/2:
		return "yellow"
	case skill < g:
		return "green"
	}
	return "grey"
}

func asColourRows(t *testing.T, area, title string, cases []asCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		rec := asRecipe(t, c.recipe, c.prof)
		_, est := rmNeed(t, rec)
		est = est || text(rec["learn_skill_source"]) == "estimate"
		facts := ask.SkillColorFacts(rmStore(), c.q)
		line := firstLineMatching(facts, "- "+c.recipe+" ("+c.prof+"):")
		want := asColourWant(rec, est)
		bad := ""
		switch {
		case line == "":
			bad = "no colour line for the recipe the question names"
		case !strings.Contains(line, want):
			bad = "another range than the rows give"
		}
		if c.skill > 0 {
			at := fmt.Sprintf("At skill %d it is %s", c.skill, asColourAt(rec, int64(c.skill)))
			want += ". " + at
			if bad == "" && !strings.Contains(line, at) {
				bad = "another colour at the skill than the rows give"
			}
		}
		out = append(out, prRow(c.q, line, want, asColourSrc, c.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkAlchemySmithingColour(t *testing.T) {
	asColourRows(t, "alchemysmithing-colour", "Offline recipe colours: the orange, yellow, green and grey ranges of a potion, an elixir, a weapon and an armor", []asCase{
		{q: "When does Elixir of the Mongoose turn yellow?", recipe: "Elixir of the Mongoose", prof: "Alchemy"},
		{q: "What are the orange and yellow ranges for Greater Mana Potion?", recipe: "Greater Mana Potion", prof: "Alchemy"},
		{q: "At 300 alchemy is Flask of the Titans orange?", recipe: "Flask of the Titans", prof: "Alchemy", skill: 300},
		{q: "At 250 alchemy is Elixir of Greater Agility still orange?", recipe: "Elixir of Greater Agility", prof: "Alchemy", skill: 250},
		{q: "At what skill does Thorium Armor stop being orange?", recipe: "Thorium Armor", prof: "Blacksmithing"},
		{q: "When does Arcanite Reaper turn green?", recipe: "Arcanite Reaper", prof: "Blacksmithing"},
		{q: "At 250 blacksmithing is Truesilver Gauntlets still orange?", recipe: "Truesilver Gauntlets", prof: "Blacksmithing", skill: 250},
		{q: "What colour is Heavy Mithril Axe at 200 blacksmithing?", recipe: "Heavy Mithril Axe", prof: "Blacksmithing", skill: 200},
	})
}

// ---- what a recipe is made from ----

// asMatWant is each reagent of a recipe as the advisor writes it, "2 Dense Grinding Stone": the count and the item's name from the rows.
func asMatWant(t *testing.T, rec store.Row) []string {
	t.Helper()
	var want []string
	for _, r := range rmRows(t, "recipe_reagents", "spell_id", num(rec["spell_id"])) {
		name := fmt.Sprintf("item %d", num(r["reagent_item_id"]))
		for _, it := range rmRows(t, "items", "id", num(r["reagent_item_id"])) {
			if n := text(it["name"]); n != "" {
				name = n
			}
		}
		want = append(want, fmt.Sprintf("%d %s", num(r["count"]), name))
	}
	sort.Strings(want)
	return want
}

func asMatRows(t *testing.T, area, title string, cases []asCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		rec := asRecipe(t, c.recipe, c.prof)
		want := asMatWant(t, rec)
		facts := ask.MaterialUseFacts(rmStore(), c.q)
		line := firstLineMatching(facts, "it is made by "+c.prof+" recipe "+c.recipe+" ")
		bad := ""
		switch {
		case len(want) == 0:
			bad = "the test recipe has no reagent rows"
		case line == "":
			bad = "no line for the recipe the question names"
		default:
			for _, w := range want {
				if !strings.Contains(line, w) {
					bad = "the line lacks " + w
					break
				}
			}
		}
		out = append(out, prRow(c.q, line, strings.Join(want, ", "), asMatSrc, c.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkAlchemySmithingMaterialsAlchemy(t *testing.T) {
	asMatRows(t, "alchemysmithing-materials-alchemy", "Offline Alchemy recipe materials: every reagent and its count", []asCase{
		{q: "What do I need to craft Elixir of the Mongoose?", recipe: "Elixir of the Mongoose", prof: "Alchemy"},
		{q: "What are the ingredients for Greater Mana Potion?", recipe: "Greater Mana Potion", prof: "Alchemy"},
	})
}

func TestOfflineBenchmarkAlchemySmithingMaterialsFlask(t *testing.T) {
	asMatRows(t, "alchemysmithing-materials-flask", "Offline Alchemy flask materials: every reagent and its count", []asCase{
		{q: "What mats does Flask of the Titans take?", recipe: "Flask of the Titans", prof: "Alchemy"},
	})
}

func TestOfflineBenchmarkAlchemySmithingMaterialsSmithing(t *testing.T) {
	asMatRows(t, "alchemysmithing-materials-smithing", "Offline Blacksmithing recipe materials: every reagent and its count", []asCase{
		{q: "What does Thorium Armor need?", recipe: "Thorium Armor", prof: "Blacksmithing"},
		{q: "What do I need to make Arcanite Reaper?", recipe: "Arcanite Reaper", prof: "Blacksmithing"},
	})
}

func TestOfflineBenchmarkAlchemySmithingMaterialsBars(t *testing.T) {
	asMatRows(t, "alchemysmithing-materials-bars", "Offline Blacksmithing recipe materials: how many bars", []asCase{
		{q: "How many bars for Heavy Mithril Axe?", recipe: "Heavy Mithril Axe", prof: "Blacksmithing"},
		{q: "How many Thorium Bars for Thorium Armor?", recipe: "Thorium Armor", prof: "Blacksmithing"},
	})
}

// ---- the guide's skill-up steps ----

func TestOfflineBenchmarkAlchemySmithingGuideSteps(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, prof string
		skill   int
	}{
		{"What should I craft to level alchemy at 100?", "Alchemy", 100},
		{"What do I make at blacksmithing 150?", "Blacksmithing", 150},
		{"What do I craft at enchanting 40?", "Enchanting", 40},
	} {
		want, ref := plOrder(t, c.prof, c.skill)
		cases = append(cases, ckCase{q: c.q, ref: ref, src: asRouteSrc, facts: plPlanFacts(c.prof, c.skill), want: want})
	}
	ckRun(t, "alchemysmithing-guide-steps", "Offline guide steps: the recipes to craft at a skill", cases)
}

// ---- disenchanting ----

// asDEFacts is the disenchant facts of a question over the advice snapshot.
func asDEFacts(q string) string { return ask.DisenchantFacts(bdAdvice(), q) }

func TestOfflineBenchmarkAlchemySmithingDisenchantItems(t *testing.T) {
	ds := bdAdvice()
	var out []benchRow
	for _, c := range []struct{ q, item string }{
		{"What does [Woolen Boots] disenchant into?", "Woolen Boots"},
		{"What do I get from disenchanting [Astral Knot Robe]?", "Astral Knot Robe"},
		{"What does [Big Voodoo Robe] break down into?", "Big Voodoo Robe"},
		{"If I disenchant [Black Whelp Tunic] what do I get?", "Black Whelp Tunic"},
	} {
		row := rowByName(t, ds, "items", c.item)
		want := deExpected(t, ds, row)
		line := dpLine(asDEFacts(c.q), "- "+c.item+":")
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
		out = append(out, prRow(c.q, line, fmt.Sprintf("item level %d: %s", num(row["item_level"]), strings.Join(want, ", ")), asDESrc, false, bad))
	}
	finish(t, "alchemysmithing-disenchant-items", "Offline disenchanting: what an item gives, by the band of its item level", out)
}

func TestOfflineBenchmarkAlchemySmithingDisenchantRules(t *testing.T) {
	ds := bdAdvice()
	var cases []ckCase
	// an item no rated band covers: the advisor says it is not known and names no material
	for _, c := range []struct{ q, item string }{
		{"What does [Heavy Mithril Breastplate] disenchant into?", "Heavy Mithril Breastplate"},
	} {
		row := rowByName(t, ds, "items", c.item)
		cases = append(cases, ckCase{q: c.q, ref: fmt.Sprintf("%s item level %d: no band in the rows", c.item, num(row["item_level"])), src: asDESrc, facts: asDEFacts,
			want: []string{"- " + c.item + ": can be disenchanted", "the dataset has no rated band for it, so what it gives is not known"}, dataNote: "the dataset's disenchant bands stop at item level 45 for armor"})
	}
	// an uncommon weapon above item level 15 has no rated band either
	cases = append(cases, ckCase{q: "What does [Greater Magic Wand] disenchant into?", ref: "Greater Magic Wand item level 23: no weapon band above item level 15 in the rows", src: asDESrc, facts: asDEFacts,
		want: []string{"- Greater Magic Wand: can be disenchanted", "the dataset has no rated band for it, so what it gives is not known"}, dataNote: "the dataset's uncommon weapon band stops at item level 15"})
	// quality and level with no item: the band's materials, or none
	cases = append(cases,
		ckCase{q: "What does a green armor of item level 33 disenchant into?", ref: "uncommon armor item level 31 to 35 band", src: asDESrc, facts: asDEFacts,
			want: []string{"- uncommon armor of item level 33: disenchanting gives"}},
		ckCase{q: "What does a blue weapon of item level 60 disenchant into?", ref: "no rare weapon band in the rows", src: asDESrc, facts: asDEFacts,
			want: []string{"- rare weapon of item level 60: the dataset has no rated band for it"}, dataNote: "the dataset holds no rare or epic disenchant band"},
		ckCase{q: "Can I disenchant [Thick Cloth Vest]?", ref: "Thick Cloth Vest is common (white) quality: not disenchantable", src: asDESrc, facts: asDEFacts,
			want: []string{"- Thick Cloth Vest: cannot be disenchanted"}},
		ckCase{q: "What enchanting skill do I need to disenchant a green sword?", ref: "no skill column in the rows", src: asDESrc, facts: asDEFacts,
			want: []string{"the data holds no Enchanting skill needed"}, dataNote: "the dataset holds no Enchanting skill for a disenchant"},
	)
	ckRun(t, "alchemysmithing-disenchant-rules", "Offline disenchanting: bands, quality limits and the skill a disenchant needs", cases)
}

// asDEMaterial is the bands that give a disenchant material, as the rows hold them.
func TestOfflineBenchmarkAlchemySmithingDisenchantMaterial(t *testing.T) {
	ds := bdAdvice()
	bands, err := ds.Filter("disenchant_yields", store.Range{Column: "band_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	var cases []ckCase
	for _, c := range []struct {
		q, mat string
		before bool
	}{
		{"Where does Strange Dust come from?", "Strange Dust", false},
		{"Which items give Soul Dust?", "Soul Dust", true},
		{"How do I get Lesser Magic Essence?", "Lesser Magic Essence", false},
	} {
		var want []string
		for _, b := range bands {
			if text(b["state"]) == "none" {
				continue
			}
			if m, err := ds.Get("items", num(b["material_item_id"])); err == nil && text(m["name"]) == c.mat {
				want = append(want, fmt.Sprintf("%s %s item level %d to %d", text(b["quality"]), text(b["item_class"]), num(b["min_item_level"]), num(b["max_item_level"])))
			}
		}
		if len(want) == 0 {
			t.Fatalf("no band gives %s", c.mat)
		}
		cases = append(cases, ckCase{q: c.q, ref: c.mat + ": " + strings.Join(want, "; "), src: asDESrc, facts: asDEFacts, before: c.before, want: append([]string{"- " + c.mat + ": a disenchant material, given by disenchanting"}, want...)})
	}
	ckRun(t, "alchemysmithing-disenchant-material", "Offline disenchanting: which items give a dust or an essence", cases)
}

// TestOfflineBenchmarkAlchemySmithingDisenchantSkillUp: the guide's Enchanting steps note that disenchanting also gives skill points until about 60, and the advisor repeats it to a player who asks.
func TestOfflineBenchmarkAlchemySmithingDisenchantSkillUp(t *testing.T) {
	note := ""
	for _, r := range tsRows(t, "profession_routes", "profession", "Enchanting") {
		if n := text(r["notes"]); strings.Contains(n, "disenchanting also gives skill points") {
			note = n
		}
	}
	if note == "" {
		t.Fatal("profession_routes: no Enchanting note about disenchanting skill points")
	}
	var cases []ckCase
	for _, c := range []struct {
		q      string
		skill  int
		before bool
	}{
		{"Does disenchanting raise my enchanting skill?", 10, false},
		{"Can I level enchanting by disenchanting items?", 50, true},
	} {
		skill := c.skill
		cases = append(cases, ckCase{q: c.q, ref: "guide note: " + note, src: asRouteSrc, before: c.before,
			facts: func(q string) string {
				return strings.Join([]string{ask.ProfessionPlanFacts(plChar("Enchanting", skill), tsStore(), q), ask.DisenchantFacts(tsStore(), q)}, "\n")
			},
			want: []string{"disenchanting also gives skill points until about 60"}})
	}
	ckRun(t, "alchemysmithing-disenchant-skillup", "Offline disenchanting: skill points the guide says a disenchant gives", cases)
}

// ---- jewelcrafting ----

func TestOfflineBenchmarkAlchemySmithingJewelcraftingCuts(t *testing.T) {
	asJewelRows(t, "a", []string{
		"Which gems can jewelcrafting cut at skill 150?",
		"At what skill does Jewelcrafting learn the Bronze Setting?",
		"Where do I learn the jewelcrafting gem cuts?",
	})
}

func TestOfflineBenchmarkAlchemySmithingJewelcraftingMore(t *testing.T) {
	asJewelRows(t, "b", []string{
		"How much jewelcrafting does cutting an Aquamarine take?",
		"What does prospecting Tin Ore give?",
		"Which jewelcrafting recipes are orange at 100?",
	})
}

// asJewelRows checks that the advisor says the data holds no Jewelcrafting, and names no cut, skill, result or trainer.
func asJewelRows(t *testing.T, part string, qs []string) {
	t.Helper()
	if n := len(rmRows(t, "recipes", "skill_line_name", "Jewelcrafting")); n != 0 {
		t.Fatalf("the snapshot holds %d Jewelcrafting recipes: the cases below assume none", n)
	}
	if n := len(tsRows(t, "profession_routes", "profession", "Jewelcrafting")); n != 0 {
		t.Fatalf("the snapshot holds %d Jewelcrafting route steps: the cases below assume none", n)
	}
	facts := func(q string) string {
		ds, c := rmStore(), plChar("Alchemy", 100)
		var parts []string
		for _, f := range []string{ask.LimitFacts(q), ask.GuideGapFacts(q), ask.ProfessionTrainerFacts(c, ds, q)} {
			if f != "" {
				parts = append(parts, f)
			}
		}
		return strings.Join(parts, "\n")
	}
	var cases []ckCase
	for _, q := range qs {
		cases = append(cases, ckCase{q: q, ref: "no Jewelcrafting recipe, route or trainer in the rows", src: asJewelSrc, facts: facts,
			want: []string{"the game data holds no Jewelcrafting skill line", "name no prospecting result, gem cut, cut skill or Jewelcrafting trainer from memory"}, dataNote: "the dataset holds no Jewelcrafting recipe, so no gem cut, skill or source"})
	}
	ckRun(t, "alchemysmithing-jewelcrafting-"+part, "Offline Jewelcrafting gem cuts: what the data holds ("+part+")", cases)
}
