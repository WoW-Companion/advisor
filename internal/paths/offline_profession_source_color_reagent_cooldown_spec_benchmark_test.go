package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline profession recipe source, skill-up colour, reagent, crafting cooldown, specialization and skill-up route benchmark: what the advisor puts before the model when a player asks where a recipe is
// learned (a trainer, a vendor, a drop), what colour a recipe is at a skill and when it turns yellow, green or grey, what a craft is made from, how long a craft's cooldown is, how a profession
// specialization is chosen, and how to level a profession, beside the dataset's recipe, trainer, vendor, loot, reagent and route rows (the wow-professions Forever guide's profession_routes), with no network.
// The where-to-learn answer is the learn tool's (learn.Find over testdata/recipelearn_snapshot, the recipe rows with who sells or drops each recipe item); the colour, reagent, cooldown and specialization
// facts are the ones the ask path pre-fetches (ask.SkillColorFacts, ask.MaterialUseFacts, ask.LimitFacts), read over testdata/tradeskills_snapshot. The dataset holds no crafting cooldown, no
// specialization or specialization requirement and no vendor or drop for most recipe items (a recipe item row with no sold-by or drop-by row), so a case on those checks that the advisor says so and names
// nothing from memory; a difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the model nothing, the wrong line or a wrong limit line before the fix. make
// offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	pcSrcSrc  = "dataset recipes (learned_from, learn_skill), trainer_spells, recipe_items, vendor_sources, loot_sources, trainers/npcs (names)"
	pcColSrc  = "dataset recipes (learn_skill, yellow_skill, grey_skill); game: orange to yellow is a sure skill point, yellow usually, green seldom, grey never (Warcraft Wiki, Profession; Forever guides' skill-up notes)"
	pcReagSrc = "dataset recipes (spell_id, skill_line_name, creates_item_id), recipe_reagents (reagent_item_id, count), items (name)"
	pcCoolSrc = "the dataset has no cooldown column or table (a recipes row holds spell, skill line, name, item, learn skill, yellow and grey skill only); game: a transmute, Mooncloth and the Salt Shaker are crafts with a cooldown (Warcraft Wiki, Transmute)"
	pcSpecSrc = "game specializations (Armorsmith, Weaponsmith, Dragonscale, Elemental, Tribal, Gnomish, Goblin, Mooncloth, Potion, Elixir, Transmutation Master); the dataset has no specialization, branch, requirement or trainer table"
	pcPlanSrc = "dataset profession_routes (the wow-professions.com guide: skill_from, skill_to, recipe_name, crafts), recipes, recipe_reagents"
)

// pcSource is how the dataset's rows say a recipe is learned: "trainer" when a trainer teaches it (a trainer_spells row, or learned_from trainer), else "vendor" when a recipe item has a sold-by row, "drop" when one
// has a creature drop row, and "none" when the rows name no place.
func pcSource(t *testing.T, rec store.Row) string {
	t.Helper()
	spell := num(rec["spell_id"])
	if text(rec["learned_from"]) != "item" && (len(rmRows(t, "trainer_spells", "spell_id", spell)) > 0 || text(rec["learned_from"]) == "trainer" || text(rec["learned_from"]) == "both") {
		return "trainer"
	}
	vend, drop := false, false
	for _, ri := range rmRows(t, "recipe_items", "teaches_spell_id", spell) {
		id := num(ri["item_id"])
		vend = vend || len(rmRows(t, "vendor_sources", "item_id", id)) > 0
		for _, l := range rmRows(t, "loot_sources", "item_id", id) {
			drop = drop || text(l["source_kind"]) == "creature"
		}
	}
	switch {
	case vend:
		return "vendor"
	case drop:
		return "drop"
	}
	return "none"
}

var pcSourceWord = map[string]string{"trainer": "Learn it from", "vendor": "Buy the recipe from", "drop": "drops from", "none": "names no place that sells or drops it"}

// pcCut is s on one line, cut to n bytes.
func pcCut(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " / ")
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

type pcSourceCase struct {
	q, recipe, prof string
}

// pcSourceRun checks where the learn tool says each recipe is learned against the rows: the kind of place (trainer, vendor, drop), the first place named, and for a trainer the profession the trainer teaches.
func pcSourceRun(t *testing.T, area, title string, cases []pcSourceCase) {
	t.Helper()
	ds := consVendors{rmStore()}
	var out []benchRow
	for _, tc := range cases {
		var rec store.Row
		for _, r := range rmRows(t, "recipes", "name", tc.recipe) {
			if text(r["skill_line_name"]) == tc.prof {
				rec = r
			}
		}
		if rec == nil {
			t.Fatalf("%s: no %s recipe row", tc.recipe, tc.prof)
		}
		want := pcSource(t, rec)
		res, err := learn.Find(tsChar("Horde", 60), ds, nil, tc.recipe)
		first := strings.SplitN(res.Text, "\n", 2)[0]
		ok := err == nil && res.Recipe == tc.recipe
		switch want {
		case "trainer":
			ok = ok && (strings.HasPrefix(first, "Learn it from") || strings.HasPrefix(first, "Ask a "+tc.prof+" trainer")) && !strings.Contains(first, "recipe item")
		case "none":
			ok = ok && strings.Contains(res.Text, pcSourceWord[want]) && !strings.Contains(first, "Buy the recipe") && !strings.Contains(first, "drops from")
		default:
			ok = ok && strings.Contains(first, pcSourceWord[want])
		}
		bad := ""
		if !ok {
			bad = "the place the recipe is learned at is not the rows': " + want
		} else if want == "none" {
			bad = "(data) the dataset has no vendor, drop or quest row for the recipe item: the advisor says no place is known"
		}
		ref := fmt.Sprintf("%s %d (%s), learned_from %s: %s", tc.prof, num(rec["learn_skill"]), text(rec["learn_skill_source"]), text(rec["learned_from"]), want)
		out = append(out, prRow(tc.q, pcCut(first, 100), ref, pcSrcSrc, false, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkProfessionSourceTrainer(t *testing.T) {
	pcSourceRun(t, "profession-source-trainer", "Offline recipe source: recipes a trainer teaches", []pcSourceCase{
		{"Where do I learn Woolen Tourniquet?", "Woolen Tourniquet", "First Aid"},
		{"Who teaches Magenta Dye?", "Magenta Dye", "Alchemy"},
		{"Where can I train Gold Power Core?", "Gold Power Core", "Engineering"},
		{"Where do I get the Camp Tent recipe?", "Camp Tent", "Leatherworking"},
		{"Who teaches Elixir of Minor Fortitude?", "Elixir of Minor Fortitude", "Alchemy"},
		{"Where do I learn Smelt Elementium?", "Smelt Elementium", "Mining"},
	})
}

func TestOfflineBenchmarkProfessionSourceVendorDrop(t *testing.T) {
	pcSourceRun(t, "profession-source-vendor-drop", "Offline recipe source: recipes a vendor sells, a creature drops, or the rows place nowhere", []pcSourceCase{
		{"Where do I buy the Loch Frenzy Delight recipe?", "Loch Frenzy Delight", "Cooking"},
		{"Where is the Pink Mageweave Shirt pattern sold?", "Pink Mageweave Shirt", "Tailoring"},
		{"Who sells the recipe for Transmute: Arcanite?", "Transmute: Arcanite", "Alchemy"},
		{"What drops the Root Tea recipe?", "Root Tea", "Cooking"},
		{"Where do I get the Steel Spear plans?", "Steel Spear", "Blacksmithing"},
		{"Where does the Superior Poultice manual drop?", "Superior Poultice", "First Aid"},
		{"Where do I find the Plated Armorfish recipe?", "Plated Armorfish", "Cooking"},
		{"Where do I get the Mooncloth pattern?", "Mooncloth", "Tailoring"},
		{"Where do I learn Thorium Belt?", "Thorium Belt", "Blacksmithing"},
		{"Where do I get the Flask of the Titans recipe?", "Flask of the Titans", "Alchemy"},
	})
}

// ---- skill-up colours ----

// pcColourWant is the colour bands the recipe row gives, written as the advisor writes them, and the colour at a skill (-1 for none given). A row whose yellow skill is not below its grey skill has no
// yellow or green band: the advisor says the row may be incomplete and names no yellow or green band, and the row is a data finding (its thresholds are the dataset's, not the game's).
func pcColourWant(rec store.Row, skill int) (bands, at string, data bool) {
	learnAt, yellow, grey := num(rec["learn_skill"]), num(rec["yellow_skill"]), num(rec["grey_skill"])
	green := (yellow + grey) / 2
	about := ""
	if text(rec["learn_skill_source"]) == "estimate" {
		about = "about "
	}
	switch {
	case yellow >= grey:
		bands, data = fmt.Sprintf("the row gives yellow at %d and grey at %d, which leaves no yellow or green band", yellow, grey), true
	case learnAt >= yellow:
		bands = fmt.Sprintf("no orange band (the row's learn skill %s%d is not below its yellow skill), yellow %d to %d, green %d to %d, grey from %d", about, learnAt, yellow, green-1, green, grey-1, grey)
	default:
		bands = fmt.Sprintf("orange %s%d to %d, yellow %d to %d, green %d to %d, grey from %d", about, learnAt, yellow-1, yellow, green-1, green, grey-1, grey)
	}
	if skill >= 0 && !data {
		s := int64(skill)
		colour := "orange"
		switch {
		case s >= grey:
			colour = "grey (no skill-up)"
		case s >= green:
			colour = "green"
		case s >= yellow:
			colour = "yellow"
		}
		at = fmt.Sprintf("At skill %d it is %s.", skill, colour)
	}
	return bands, at, data
}

type pcColourCase struct {
	q, recipe, prof string
	skill           int
	before          bool
}

func pcColourRun(t *testing.T, area, title string, cases []pcColourCase) {
	t.Helper()
	ds := tsStore()
	var out []benchRow
	for _, tc := range cases {
		var rec store.Row
		for _, r := range tsRows(t, "recipes", "name", tc.recipe) {
			if text(r["skill_line_name"]) == tc.prof {
				rec = r
			}
		}
		if rec == nil {
			t.Fatalf("%s: no %s recipe row", tc.recipe, tc.prof)
		}
		bands, at, data := pcColourWant(rec, tc.skill)
		f := ask.SkillColorFacts(ds, tc.q)
		line := ""
		for _, l := range strings.Split(f, "\n") {
			if strings.HasPrefix(l, "- "+tc.recipe+" (") {
				line = l
			}
		}
		bad := ""
		if !strings.Contains(f, "Recipe colours") || !strings.Contains(line, bands) || at != "" && !strings.Contains(line, at) {
			bad = "the colour bands or the colour at the skill are not the recipe row's"
		} else if data {
			bad = "(data) the recipe row gives a yellow skill that is not below its grey skill: the advisor words the row as it is"
		}
		out = append(out, prRow(tc.q, pcCut(line, 200), bands+" "+at, pcColSrc, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkProfessionColourBands(t *testing.T) {
	pcColourRun(t, "profession-colour-bands", "Offline skill-up colours: when a recipe turns yellow, green and grey", []pcColourCase{
		{"When does Heavy Linen Bandage turn grey?", "Heavy Linen Bandage", "First Aid", -1, false},
		{"At what skill does Elixir of Defense turn yellow?", "Elixir of Defense", "Alchemy", -1, false},
		{"When does Elixir of Fortitude go from orange to yellow?", "Elixir of Fortitude", "Alchemy", -1, false},
		{"At what skill is Thorium Belt grey?", "Thorium Belt", "Blacksmithing", -1, false},
		{"At what skill does Smelt Thorium stop giving skill points?", "Smelt Thorium", "Mining", -1, false},
		{"When does Transmute: Arcanite turn green?", "Transmute: Arcanite", "Alchemy", -1, false},
	})
}

func TestOfflineBenchmarkProfessionColourAtSkill(t *testing.T) {
	pcColourRun(t, "profession-colour-at-skill", "Offline skill-up colours: the colour of a recipe at a skill", []pcColourCase{
		{"What colour is Runecloth Bag at skill 260?", "Runecloth Bag", "Tailoring", 260, false},
		{"Which color is Thorium Belt at 250 blacksmithing?", "Thorium Belt", "Blacksmithing", 250, false},
		{"What colour is Thorium Belt at skill 230?", "Thorium Belt", "Blacksmithing", 230, false},
		{"What difficulty is Mageweave Bag at skill 200?", "Mageweave Bag", "Tailoring", 200, true},
		{"What is the difficulty of Mooncloth at skill 260?", "Mooncloth", "Tailoring", 260, true},
		{"Is Elixir of Fortitude orange at 150?", "Elixir of Fortitude", "Alchemy", 150, false},
		{"What colour is Gyrofreeze Ice Reflector at skill 280?", "Gyrofreeze Ice Reflector", "Engineering", 280, false},
	})
}

func TestOfflineBenchmarkProfessionColourNotOverMatched(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, q := range []string{"What dungeon difficulty is Scholomance?", "What is the difficulty of the Mooncloth quest chain in Felwood?", "Which quests turn green at my level?"} {
		f := ask.SkillColorFacts(ds, q)
		bad := ""
		if strings.Contains(f, "Recipe colours") {
			bad = "the recipe colour rule was added to a question about a dungeon or a quest"
		}
		out = append(out, prRow(q, pcCut(firstLine(f), 80), "a dungeon or quest difficulty is no recipe colour question", pcColSrc, false, bad))
	}
	finish(t, "profession-colour-scope", "Offline skill-up colours: a dungeon or quest difficulty gets no recipe colour rule", out)
}

// ---- reagents ----

// pcMaterials are the "N Name" parts of a recipe's materials, read from the recipe_reagents rows.
func pcMaterials(t *testing.T, rec store.Row) []string {
	t.Helper()
	var parts []string
	for _, m := range tsRows(t, "recipe_reagents", "spell_id", num(rec["spell_id"])) {
		it := itemsRowOf2(t, num(m["reagent_item_id"]))
		parts = append(parts, fmt.Sprintf("%d %s", max(num(m["count"]), 1), text(it["name"])))
	}
	return parts
}

type pcReagentCase struct {
	q, recipe, prof string
	before          bool
}

func pcReagentRun(t *testing.T, area, title string, cases []pcReagentCase) {
	t.Helper()
	ds := tsStore()
	var out []benchRow
	for _, tc := range cases {
		var rec store.Row
		for _, r := range tsRows(t, "recipes", "name", tc.recipe) {
			if text(r["skill_line_name"]) == tc.prof {
				rec = r
			}
		}
		if rec == nil {
			t.Fatalf("%s: no %s recipe row", tc.recipe, tc.prof)
		}
		mats := pcMaterials(t, rec)
		f := ask.MaterialUseFacts(ds, tc.q)
		limit := ask.LimitFacts(tc.q)
		got := ""
		for _, l := range strings.Split(f, "\n") {
			if strings.HasPrefix(l, "- "+tc.recipe+":") {
				got = l
			}
		}
		bad := ""
		for _, m := range mats {
			if !strings.Contains(got, m) {
				bad = "the facts lack " + m
				break
			}
		}
		switch {
		case len(mats) == 0:
			bad = "the recipe row lists no materials"
		case bad == "" && (strings.Contains(limit, "Class reagents") || strings.Contains(limit, "Bag and bank size")):
			bad = "a class reagent or bag size line says the data holds nothing for a profession craft"
		}
		out = append(out, prRow(tc.q, pcCut(got, 200), strings.Join(mats, ", "), pcReagSrc, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkProfessionReagentsNamedByItem(t *testing.T) {
	pcReagentRun(t, "profession-reagents-item", "Offline reagent lists: a craft named by the item it makes", []pcReagentCase{
		{"What do I need to craft a Mageweave Bag?", "Mageweave Bag", "Tailoring", false},
		{"What does Flask of Petrification need?", "Flask of Petrification", "Alchemy", false},
		{"Is Wizardweave Robe made from Mageweave?", "Wizardweave Robe", "Tailoring", false},
		{"What are the ingredients for Elixir of Agility?", "Elixir of Agility", "Alchemy", false},
	})
}

func TestOfflineBenchmarkProfessionReagentsAskedByNewWords(t *testing.T) {
	pcReagentRun(t, "profession-reagents-words", "Offline reagent lists: reagents, ingredients, mats and made-of questions", []pcReagentCase{
		{"What reagents does Mooncloth need?", "Mooncloth", "Tailoring", true},
		{"What ingredients go into a Gnomish Mind Control Cap?", "Gnomish Mind Control Cap", "Engineering", true},
		{"What materials does Elixir of Fortitude take?", "Elixir of Fortitude", "Alchemy", true},
		{"Which mats for Thorium Belt?", "Thorium Belt", "Blacksmithing", true},
	})
}

func TestOfflineBenchmarkProfessionReagentsMadeOfAndCounts(t *testing.T) {
	pcReagentRun(t, "profession-reagents-madeof", "Offline reagent lists: made of, and how many of a material", []pcReagentCase{
		{"What is Gyrofreeze Ice Reflector made of?", "Gyrofreeze Ice Reflector", "Engineering", true},
		{"How many Rune Thread for Runecloth Bag?", "Runecloth Bag", "Tailoring", true},
	})
}

func TestOfflineBenchmarkProfessionReagentsNamedByRecipe(t *testing.T) {
	pcReagentRun(t, "profession-reagents-recipe", "Offline reagent lists: a craft named by a recipe no item bears", []pcReagentCase{
		{"What are the reagents for Transmute: Arcanite?", "Transmute: Arcanite", "Alchemy", true},
		{"What do I need for Smelt Thorium?", "Smelt Thorium", "Mining", true},
		{"What materials does Transmute: Iron to Gold take?", "Transmute: Iron to Gold", "Alchemy", true},
	})
}

// TestOfflineBenchmarkProfessionReagentsClassStayClass: a class spell's reagent question keeps the class reagent line, and a bag's size question keeps the bag line.
func TestOfflineBenchmarkProfessionReagentsClassStayClass(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, head string }{
		{"What are the reagents for Rebirth?", "Class reagents"},
		{"What reagents does a warlock need?", "Class reagents"},
		{"How big is a Runecloth Bag?", "Bag and bank size"},
	} {
		bad := ""
		if !strings.Contains(ask.LimitFacts(tc.q), tc.head) {
			bad = "the " + tc.head + " line the data gap needs is missing"
		}
		out = append(out, prRow(tc.q, pcCut(firstLine(ask.LimitFacts(tc.q)), 80), "the data holds no class spell reagent or bag size: the line says so", pcReagSrc, false, bad))
	}
	finish(t, "profession-reagents-scope", "Offline reagent lists: a class reagent or a bag size question keeps its data-gap line", out)
}

// ---- crafting cooldowns ----

// pcCooldownColumns is true when a recipes row carries a column that names a cooldown: the data gap the cooldown cases rest on.
func pcCooldownColumns(rec store.Row) bool {
	for k := range rec {
		if strings.Contains(strings.ToLower(k), "cool") || strings.Contains(strings.ToLower(k), "cd") {
			return true
		}
	}
	return false
}

func TestOfflineBenchmarkProfessionCooldowns(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, recipe string }{
		{"When can I use Transmute: Earth to Water again?", "Transmute: Earth to Water"},
		{"How often can I transmute Arcanite?", "Transmute: Arcanite"},
		{"Is there a cooldown on Mooncloth?", "Mooncloth"},
		{"Do I have to wait to craft Mooncloth again?", "Mooncloth"},
		{"How long until Refined Deeprock Salt is ready?", "Refined Deeprock Salt"},
		{"Does Transmute: Mithril to Truesilver have a cooldown?", "Transmute: Mithril to Truesilver"},
		{"What is the cooldown for Transmute: Elemental Fire?", "Transmute: Elemental Fire"},
		{"How long is the Salt Shaker cooldown?", "Salt Shaker"},
	} {
		recs := tsRows(t, "recipes", "name", tc.recipe)
		f := ask.LimitFacts(tc.q)
		bad := ""
		switch {
		case len(recs) == 0:
			bad = "(data) the recipe is not in the dataset, let alone a cooldown for it"
		case pcCooldownColumns(recs[0]):
			bad = "the recipe row holds a cooldown the advisor does not use"
		case !vtSays(f, "Crafting cooldowns:"):
			bad = "no line saying the data holds no crafting cooldown"
		case !ask.GuideLookup(tc.q):
			bad = "no guide page may be read for the length of a craft's cooldown"
		default:
			bad = "(data) the recipe row has no cooldown column: the advisor says so and names no length"
		}
		out = append(out, prRow(tc.q, pcCut(firstLine(f), 100), "the craft has a cooldown in the game; the dataset holds none; a guide page may be read", pcCoolSrc, tc.recipe != "Refined Deeprock Salt", bad))
	}
	finish(t, "profession-cooldowns", "Offline crafting cooldowns: the data holds none, so the advisor says so", out)
}

func TestOfflineBenchmarkProfessionCooldownsNotOverMatched(t *testing.T) {
	var out []benchRow
	for _, q := range []string{"How long is the Shield Wall cooldown?", "Where do I learn Mooncloth?", "What is the best way to level alchemy?"} {
		bad := ""
		if strings.Contains(ask.LimitFacts(q), "Crafting cooldowns:") {
			bad = "the crafting cooldown line was added to a question that is not about one"
		}
		out = append(out, prRow(q, pcCut(firstLine(ask.LimitFacts(q)), 80), "not a crafting cooldown question", pcCoolSrc, false, bad))
	}
	finish(t, "profession-cooldowns-scope", "Offline crafting cooldowns: other questions get no such line", out)
}

// ---- specializations ----

func TestOfflineBenchmarkProfessionSpecializations(t *testing.T) {
	// the dataset's rows that name a specialization: none (the guide's tier and route rows hold trainers and recipes by profession only)
	named := 0
	for _, r := range tsRows(t, "profession_notes", "section", "ranks") {
		if strings.Contains(strings.ToLower(text(r["subject"])+text(r["note"])), "special") {
			named++
		}
	}
	var out []benchRow
	for _, tc := range []struct{ q string }{
		{"Which engineering specialization should I pick?"},
		{"Do I need Artisan to specialize?"},
		{"Who trains Mooncloth Tailoring?"},
		{"Can a leatherworker be both Tribal and Dragonscale?"},
		{"Can I learn Armorsmith and Weaponsmith both?"},
		{"How much skill do I need to become a Dragonscale Leatherworker?"},
		{"What is Master Axesmith?"},
		{"Can I unlearn Gnomish engineering?"},
		{"What does the Alchemy specialization Master of Elixirs do?"},
		{"How do I learn Transmutation Master?"},
	} {
		f := ask.LimitFacts(tc.q)
		bad := ""
		if !vtSays(f, "Profession specializations:") {
			bad = "no line saying the data holds no specialization"
		} else if !ask.GuideLookup(tc.q) {
			bad = "no guide page may be read for how a specialization is chosen"
		} else if named == 0 {
			bad = "(data) the dataset holds no specialization, requirement or trainer row: the advisor says so and names none"
		}
		out = append(out, prRow(tc.q, pcCut(firstLine(f), 100), fmt.Sprintf("a specialization has a skill and a quest requirement in the game; %d dataset rows name one; a guide page may be read", named), pcSpecSrc, true, bad))
	}
	finish(t, "profession-specializations", "Offline specializations: the data holds none, so the advisor says so", out)
}

func TestOfflineBenchmarkProfessionSpecializationsNotOverMatched(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, want string }{
		{"What is the Engineering Specialization racial?", "Racial traits:"},
		{"What is the best way to level alchemy?", ""},
		{"Where do I learn blacksmithing?", ""},
	} {
		f := ask.LimitFacts(tc.q)
		bad := ""
		if strings.Contains(f, "Profession specializations:") {
			bad = "the specialization line was added to a question that is not about one"
		} else if tc.want != "" && !strings.Contains(f, tc.want) {
			bad = "the gnome racial lost its racial line"
		}
		out = append(out, prRow(tc.q, pcCut(firstLine(f), 80), "not a profession specialization choice", pcSpecSrc, false, bad))
	}
	finish(t, "profession-specializations-scope", "Offline specializations: a racial or a plain recipe question gets no specialization line", out)
}

// ---- skill-up routes ----

func TestOfflineBenchmarkProfessionSkillUpRoutes(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct {
		q, prof   string
		rank, max int
		before    bool
	}{
		{"Fastest way to 225 tailoring?", "Tailoring", 200, 225, true},
		{"What should I craft to get from 100 to 150 blacksmithing?", "Blacksmithing", 100, 150, false},
		{"I'm stuck at 150 alchemy, what next?", "Alchemy", 150, 225, true},
		{"Quickest way to level alchemy from 150 to 200?", "Alchemy", 150, 225, false},
		{"What do I make at skill 175 in alchemy?", "Alchemy", 175, 225, false},
	} {
		c := tsChar("Horde", 40, tsSkill{tc.prof, tc.rank, tc.max})
		asked := ask.ProfessionAsked(c, tc.q)
		var step store.Row
		for _, r := range tsRows(t, "profession_routes", "profession", tc.prof) {
			if r["alternative_of"] == nil && num(r["skill_from"]) <= int64(tc.rank) && int64(tc.rank) < num(r["skill_to"]) {
				step = r
			}
		}
		bad := ""
		got := "no route asked for"
		if step == nil {
			bad = "(data) no guide route step covers the skill"
		} else {
			facts := professions.RouteFacts(c, ds, nil, tc.prof)
			want := fmt.Sprintf("x %s", text(step["recipe_name"]))
			got = tsGate(facts)
			if i := strings.Index(facts, "Now:"); i >= 0 {
				got = firstLine(facts[i:])
			}
			if asked != tc.prof {
				bad = "the question is not read as a levelling question, so the route steps are not put before the model"
			} else if !strings.Contains(facts, want) {
				bad = "the route step's recipe is not the guide's"
			}
		}
		ref := "profession_routes step covering the skill"
		if step != nil {
			ref = fmt.Sprintf("guide step %d to %d: %s", num(step["skill_from"]), num(step["skill_to"]), text(step["recipe_name"]))
		}
		out = append(out, prRow(tc.q, pcCut(got, 140), ref, pcPlanSrc, tc.before, bad))
	}
	finish(t, "profession-skillup-routes", "Offline skill-up routes: the way a player asks to level a profession, and the guide's step", out)
}
