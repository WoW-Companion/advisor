package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline engineering gadget and explosive, bag and armor kit, cloth and leather material and tailoring, leatherworking and engineering recipe benchmark: what the advisor puts before the model when a player asks what an
// explosive, a gadget, a bag or an armor kit is made from and at what skill it is learned, when it turns yellow, green and grey, which cloth, thread or leather a recipe takes and where that comes from, what a kit costs, and whether a
// recipe needs a specialization, beside the dataset's rows (testdata/tradeskills_snapshot: recipes, recipe_reagents, items, vendor_sources, loot_sources) and the Forever guide steps (profession_routes), with no network. The facts are the
// ones the ask path adds for these questions (ask.LimitFacts, KitBagFacts, GatherFacts, SkillColorFacts, MaterialUseFacts) and the way paths.For words a material. The dataset holds no specialization, no drop row for Runecloth or Ruined
// Leather Scraps, no vendor name for thread or blasting powder and no armor a kit adds, so a case on one of those checks that the advisor says the data holds none and lets a guide page be read: the difference is the dataset's, marked
// "(data)". A row marked "before" gave the model a wrong line, an extra one, no line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ezRecipeSrc = "dataset recipes (skill_line_name, learn_skill, learn_skill_source), recipe_reagents (reagent_item_id, count), items (name); game: the Engineering, Tailoring and Leatherworking recipe lists (Warcraft Wiki), the Forever guides' crafts"
	ezNodeSrc   = "dataset gathering_nodes (Copper Vein, Iron Deposit and the other nodes) hold ores, herbs and veins only; game: Big Iron Bomb, Handful of Copper Bolts or a Herb Bag are things an engineer or tailor makes, not nodes (Warcraft Wiki, Engineering)"
	ezSpecSrc   = "dataset holds no specialization, branch or trainer row (docs/schema.md lists none); game: Mooncloth, Gnomish and Goblin engineering and Dragonscale, Elemental and Tribal leatherworking are specializations (Warcraft Wiki, Profession specializations)"
	ezKitSrc    = "dataset items (class 0 subclass 6: required_level, item_level, sell_price, buy_price), vendor_sources; game: an armor kit is bought from a vendor or made by a leatherworker (Warcraft Wiki, Armor kit)"
	ezMatSrc    = "dataset loot_sources, vendor_sources, items (no creature list for cloth, no vendor name for thread); game: cloth drops from humanoids, leather is skinned, thread and powder are sold by vendors (Warcraft Wiki, Cloth, Leather, Thread)"
	ezRouteSrc  = "dataset profession_routes (the Forever guides' steps: skill_from, recipe_name), recipes (learn_skill); game: a recipe cannot be crafted below the skill it is learned at"
	ezQuietSrc  = "no such question: the line must not be added"

	ezNode = "Gathering nodes ("
	ezFish = "Fishing:"
	ezSpec = "Profession specializations:"
	ezKit  = "Armor kits, quivers and ammo pouches named"
)

var (
	ezOnce  sync.Once
	ezCache store.DataStore
)

// ezStore reads the trade skill snapshot first, then the others the ask path's tables come from.
func ezStore() store.DataStore {
	ezOnce.Do(func() {
		ezCache = store.New(ptxMix{store.DirSource(tsDir), store.DirSource("../../testdata/recipelearn_snapshot"), store.DirSource("../../testdata/consumables_snapshot"), store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/advice_snapshot")})
	})
	return ezCache
}

// ezFactsOf is the facts lines the advisor adds for the question from the functions named, in the order the ask path adds them: only the ones a case can differ in are asked, which keeps each test within its time.
func ezFactsOf(q string, fns ...func(store.DataStore, string) string) string {
	ds := ezStore()
	var parts []string
	for _, fn := range fns {
		if f := fn(ds, q); f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func ezLimit(_ store.DataStore, q string) string { return ask.LimitFacts(q) }

func ezRun(t *testing.T, area, title string, cases []mxCase, fns ...func(store.DataStore, string) string) {
	t.Helper()
	mxRunWith(t, func(q string) string { return ezFactsOf(q, fns...) }, area, title, cases)
}

type ezRecipeCase struct {
	q, recipe, prof string
	before          bool
}

// ezRecipeRun: the recipe line the advisor gives names the learn skill of the recipe row (and says when the data estimates it) and each material of recipe_reagents with its count.
func ezRecipeRun(t *testing.T, area, title string, cases []ezRecipeCase) {
	t.Helper()
	ds := ezStore()
	var out []benchRow
	for _, tc := range cases {
		var rec store.Row
		for _, r := range tsRows(t, "recipes", "name", tc.recipe) {
			if text(r["skill_line_name"]) == tc.prof && (rec == nil || num(r["spell_id"]) < num(rec["spell_id"])) {
				rec = r
			}
		}
		if rec == nil {
			t.Fatalf("%s: no %s recipe row", tc.recipe, tc.prof)
		}
		skill := ""
		if s := num(rec["learn_skill"]); s > 1 {
			skill = fmt.Sprintf(" (skill %d", s)
			if text(rec["learn_skill_source"]) == "estimate" {
				skill += ", the data's own estimate"
			}
			skill += ")"
		}
		want := "recipe " + tc.recipe + skill
		mats := ccMaterials(t, ds, num(rec["spell_id"]))
		f := ezFactsOf(tc.q, ask.MaterialUseFacts)
		line := ""
		for _, l := range strings.Split(f, "\n") {
			if strings.Contains(l, "made by "+tc.prof+" recipe "+tc.recipe) || strings.Contains(l, tc.recipe+": "+tc.prof+" recipe") {
				line = l
			}
		}
		bad := ""
		switch {
		case line == "":
			bad = "no line for the recipe"
		case !strings.Contains(line, want):
			bad = "the learn skill is not the recipe row's"
		default:
			for _, m := range mats {
				if !strings.Contains(line, m) {
					bad = "the material " + m + " is missing"
					break
				}
			}
		}
		out = append(out, prRow(tc.q, pcCut(line, 200), want+" from "+strings.Join(mats, ", "), ezRecipeSrc, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkEngineeringExplosiveRecipesA(t *testing.T) {
	ezRecipeRun(t, "engineering-explosive-recipes-a", "Offline engineering explosives: the materials and the skill each is learned at (part 1)", []ezRecipeCase{
		{"What do I need to craft Coarse Dynamite?", "Coarse Dynamite", "Engineering", false},
		{"What do I need to make Goblin Sapper Charge?", "Goblin Sapper Charge", "Engineering", false},
		{"How do I make Thorium Grenade?", "Thorium Grenade", "Engineering", false},
		{"How many Mithril Bars for a Mithril Frag Bomb?", "Mithril Frag Bomb", "Engineering", false},
	})
}

func TestOfflineBenchmarkEngineeringExplosiveRecipesB(t *testing.T) {
	ezRecipeRun(t, "engineering-explosive-recipes-b", "Offline engineering explosives: the materials and the skill each is learned at (part 2)", []ezRecipeCase{
		{"What are the materials for Explosive Sheep?", "Explosive Sheep", "Engineering", false},
		{"What do I need for Satchel of Iron Bombs?", "Satchel of Iron Bombs", "Engineering", false},
		{"What is Large Copper Bomb made from?", "Large Copper Bomb", "Engineering", false},
		{"What do I need to make Dense Blasting Powder?", "Dense Blasting Powder", "Engineering", false},
	})
}

func TestOfflineBenchmarkEngineeringGadgetRecipesA(t *testing.T) {
	ezRecipeRun(t, "engineering-gadget-recipes-a", "Offline engineering gadgets: the materials and the skill each is learned at (part 1)", []ezRecipeCase{
		{"What engineering skill do I need for Goblin Rocket Boots?", "Goblin Rocket Boots", "Engineering", false},
		{"How do I make the Gnomish Net-o-Matic Projector?", "Gnomish Net-o-Matic Projector", "Engineering", false},
		{"How do I make an Arcanite Dragonling?", "Arcanite Dragonling", "Engineering", false},
	})
}

func TestOfflineBenchmarkEngineeringGadgetRecipesB(t *testing.T) {
	ezRecipeRun(t, "engineering-gadget-recipes-b", "Offline engineering gadgets: the materials and the skill each is learned at (part 2)", []ezRecipeCase{
		{"What materials does Target Dummy need?", "Target Dummy", "Engineering", false},
		{"How do I make Goblin Land Mine?", "Goblin Land Mine", "Engineering", false},
		{"Can I make Gnomish Death Ray without a specialization?", "Gnomish Death Ray", "Engineering", false},
	})
}

func TestOfflineBenchmarkBagArmorKitClothRecipesA(t *testing.T) {
	ezRecipeRun(t, "bag-armorkit-cloth-recipes-a", "Offline bags, armor kits and cloth: the materials and the skill each is learned at (part 1)", []ezRecipeCase{
		{"What do I need for a Heavy Armor Kit?", "Heavy Armor Kit", "Leatherworking", false},
		{"What is the Thick Armor Kit made from?", "Thick Armor Kit", "Leatherworking", false},
		{"How many Rugged Armor Kits from 20 Rugged Leather?", "Rugged Armor Kit", "Leatherworking", true},
		{"What do I need for Mageweave Bag?", "Mageweave Bag", "Tailoring", false},
	})
}

func TestOfflineBenchmarkBagArmorKitClothRecipesB(t *testing.T) {
	ezRecipeRun(t, "bag-armorkit-cloth-recipes-b", "Offline bags, armor kits and cloth: the materials and the skill each is learned at (part 2)", []ezRecipeCase{
		{"What thread for a Mageweave Bag?", "Mageweave Bag", "Tailoring", true},
		{"What is Mooncloth Bag made from?", "Mooncloth Bag", "Tailoring", false},
		{"How much Silk Cloth for a Small Silk Pack?", "Small Silk Pack", "Tailoring", false},
		{"How many Linen Bags from 12 Linen Cloth?", "Linen Bag", "Tailoring", true},
	})
}

func TestOfflineBenchmarkBagArmorKitClothRecipesC(t *testing.T) {
	ezRecipeRun(t, "bag-armorkit-cloth-recipes-c", "Offline bags, armor kits and cloth: the materials and the skill each is learned at (part 3)", []ezRecipeCase{
		{"How do I make Bolt of Runecloth?", "Bolt of Runecloth", "Tailoring", false},
		{"How many Wool Cloth for Bolt of Woolen Cloth?", "Bolt of Woolen Cloth", "Tailoring", false},
		{"What do I need to make Soul Pouch?", "Soul Pouch", "Tailoring", false},
	})
}

func TestOfflineBenchmarkCraftedGearSkillColours(t *testing.T) {
	pcColourRun(t, "crafted-gear-skill-colours", "Offline skill-up colours of an explosive, a bag and an armor kit, in other words", []pcColourCase{
		{"When does Thick Armor Kit turn yellow?", "Thick Armor Kit", "Leatherworking", -1, false},
		{"At what skill does Runecloth Bag turn grey?", "Runecloth Bag", "Tailoring", -1, false},
		{"What colour is Heavy Armor Kit at skill 150?", "Heavy Armor Kit", "Leatherworking", 150, false},
		{"Is Goblin Sapper Charge orange at 170 engineering?", "Goblin Sapper Charge", "Engineering", 170, false},
		{"When does Coarse Dynamite stop giving skill points?", "Coarse Dynamite", "Engineering", -1, false},
		{"What is the trivial skill of Rugged Armor Kit?", "Rugged Armor Kit", "Leatherworking", -1, true},
		{"Is Mageweave Bag worth crafting for skill at 230?", "Mageweave Bag", "Tailoring", 230, true},
		{"Is Thorium Grenade yellow at skill 285?", "Thorium Grenade", "Engineering", 285, false},
	})
}

func TestOfflineBenchmarkCraftedItemNotANode(t *testing.T) {
	ezRun(t, "crafted-item-not-a-node", "Offline crafted gadgets: an ore, herb or fish word in the name is no node or fishing question", []mxCase{
		{q: "Where do I learn Big Iron Bomb?", not: []string{ezNode}, guide: 1, game: "Big Iron Bomb is an engineering recipe, not an Iron Deposit", src: ezNodeSrc, before: true},
		{q: "Where do I learn Satchel of Copper Bombs?", not: []string{ezNode}, guide: 1, game: "a satchel of bombs is an engineering recipe, not a Copper Vein", src: ezNodeSrc, before: true},
		{q: "Where do I buy Handful of Copper Bolts?", not: []string{ezNode}, game: "the bolts are made by an engineer, not mined", src: ezNodeSrc, before: true},
		{q: "Where do I learn Thorium Widget?", not: []string{ezNode}, guide: 1, game: "the widget is an engineering part, not a Thorium Vein", src: ezNodeSrc, before: true},
		{q: "Where do I learn Iron Grenade?", not: []string{ezNode}, guide: 1, game: "Iron Grenade is an engineering recipe", src: ezNodeSrc, before: true},
		{q: "What do I need to make Cenarion Herb Bag?", not: []string{ezNode}, game: "a Herb Bag is a tailoring recipe, no herb node", src: ezNodeSrc, before: true},
		{q: "What skill do I need for Goblin Mining Helmet?", not: []string{ezNode}, game: "a mining helmet is an engineering recipe, no mining question", src: ezNodeSrc, before: true},
		{q: "What do I need to make Aquadynamic Fish Attractor?", not: []string{ezFish}, game: "the attractor is an engineering recipe, no fishing question", src: ezNodeSrc, before: true},
		// the ore named for what to mine stays a node question
		{q: "Where can I mine Iron to make a Big Iron Bomb?", want: []string{ezNode, "Iron Deposit: needs Mining 125"}, game: "Iron is mined from an Iron Deposit at Mining 125", src: ezNodeSrc},
		{q: "Where do I find Copper Vein?", want: []string{ezNode, "Copper Vein: needs Mining 1"}, game: "Copper Vein needs Mining 1", src: ezNodeSrc},
	}, ask.GatherFacts)
}

func TestOfflineBenchmarkCraftSpecializationWithNoBranchNamed(t *testing.T) {
	d := "the dataset holds no specialization row"
	ezRun(t, "craft-specialization-no-branch", "Offline specializations: asked beside a recipe, a bag or a gadget with no branch named", []mxCase{
		{q: "Is Mooncloth Bag a specialization recipe?", want: []string{ezSpec}, guide: 1, game: "a profession specialization is not in the dataset", src: ezSpecSrc, data: d, before: true},
		{q: "Can I make Gnomish Death Ray without a specialization?", want: []string{ezSpec}, guide: 1, game: "the gnomish devices need Gnomish Engineering", src: ezSpecSrc, data: d, before: true},
		{q: "Does Soul Pouch need a specialization?", want: []string{ezSpec}, guide: 1, game: "the Soul Pouch needs no specialization", src: ezSpecSrc, data: d, before: true},
		{q: "Do I need a specialization for Wolfshead Helm?", want: []string{ezSpec}, guide: 1, game: "Wolfshead Helm is a Tribal Leatherworking pattern", src: ezSpecSrc, data: d, before: true},
		{q: "Which recipes need a specialization?", want: []string{ezSpec}, guide: 1, game: "some recipes need a specialization", src: ezSpecSrc, data: d, before: true},
		{q: "Do I need Goblin or Gnomish engineering for Mithril Frag Bomb?", want: []string{ezSpec}, guide: 1, game: "the Mithril Frag Bomb is no branch's recipe", src: ezSpecSrc, data: d},
		{q: "Is Wolfshead Helm a tribal leatherworking pattern?", want: []string{ezSpec}, guide: 1, game: "Wolfshead Helm is a Tribal Leatherworking pattern", src: ezSpecSrc, data: d},
		// a talent tree is no profession specialization
		{q: "Which talent specialization is best for a warrior?", not: []string{ezSpec}, game: "a talent tree", src: ezQuietSrc},
	}, ezLimit)
}

func TestOfflineBenchmarkArmorKitLevelAndPrice(t *testing.T) {
	d := "the dataset holds no armor a kit adds"
	ezRun(t, "armor-kit-level-and-price", "Offline armor kits: the level a kit is used at and what a vendor charges for it", []mxCase{
		{q: "What level can I use a Rugged Armor Kit?", want: []string{ezKit, "Rugged Armor Kit (armor kit): item level 50; requires level 40"}, guide: 1, game: "the Rugged Armor Kit needs level 40", src: ezKitSrc},
		{q: "What is the lowest level for a Thick Armor Kit?", want: []string{ezKit, "requires level 30"}, game: "the Thick Armor Kit needs level 30", src: ezKitSrc},
		{q: "How much is a Medium Armor Kit?", want: []string{ezKit, "Medium Armor Kit (armor kit)", "sells to a vendor for 2s each (200 copper)"}, game: "a vendor sells it, its row holds the price", src: ezKitSrc, before: true},
		{q: "What does a Rugged Armor Kit cost from the vendor?", want: []string{ezKit, "a vendor that sells it charges 40s (4000 copper)"}, game: "the vendor's price is in the row", src: ezKitSrc, before: true},
		{q: "How much armor does a Rugged Armor Kit give?", want: []string{"Armor kits: the game data holds each kit"}, guide: 1, game: "the kit's armor is not in the dataset", src: ezKitSrc, data: d},
		{q: "Can I apply an armor kit to a cloak?", want: []string{"Armor kits: the game data holds each kit"}, guide: 1, game: "a kit fits some slots", src: ezKitSrc, data: d},
		// how a kit is made is the recipe's question, and a price of a material is no kit price
		{q: "How much Rugged Leather for a Rugged Armor Kit?", not: []string{ezKit}, want: []string{"made by Leatherworking recipe Rugged Armor Kit (skill 205"}, game: "the recipe's materials, no kit tooltip", src: ezKitSrc},
	}, ezLimit, ask.KitBagFacts, ask.MaterialUseFacts)
}

func TestOfflineBenchmarkClothLeatherThreadSources(t *testing.T) {
	d := "the dataset names no creature that drops cloth or leather and no vendor that sells thread or powder"
	ezRun(t, "cloth-leather-thread-sources", "Offline cloth, leather and thread: where they come from is a guide page's answer", []mxCase{
		{q: "Where do I farm Wool Cloth?", guide: 1, game: "Wool Cloth drops from humanoids", src: ezMatSrc, data: d},
		{q: "Where does Linen Cloth come from?", guide: 1, game: "Linen Cloth drops from low level humanoids", src: ezMatSrc, data: d},
		{q: "Where can I farm Runecloth?", guide: 1, game: "Runecloth drops from level 50 to 60 humanoids", src: ezMatSrc, data: d},
		{q: "Which mobs drop Wool Cloth?", guide: 1, game: "Wool Cloth drops from humanoids", src: ezMatSrc, data: d, before: true},
		{q: "What drops Mageweave Cloth?", guide: 1, game: "Mageweave Cloth drops from level 30 to 45 humanoids", src: ezMatSrc, data: d, before: true},
		{q: "Which creature drops Medium Leather?", guide: 1, game: "leather is skinned from beasts", src: ezMatSrc, data: d, before: true},
		{q: "Where do I buy Coarse Thread?", guide: 1, game: "thread is sold by tailoring and leatherworking supply vendors", src: ezMatSrc, data: d, before: true},
		{q: "Where do I buy Heavy Blasting Powder?", guide: 1, game: "blasting powder is made by an engineer", src: ezMatSrc, data: d, before: true},
		{q: "Where can I buy Rune Thread?", guide: 1, game: "Rune Thread is sold by a vendor", src: ezMatSrc, data: d, before: true},
		{q: "Where do I get Ruined Leather Scraps?", guide: 1, game: "scraps are a skinning drop", src: ezMatSrc, data: d},
		// a gold or a deposit question is no material question
		{q: "Where do I buy a mount in Orgrimmar?", not: []string{"leather", "thread"}, game: "no craft material is named", src: ezQuietSrc},
	}, ezLimit)
}

// ezWay is the line paths.For gives for the item, from the dataset's rows.
func ezWay(t *testing.T, name string) string {
	t.Helper()
	ds := ezStore()
	hits, _, err := names.Find(ds, names.Items, name, 1)
	if err != nil || len(hits) == 0 {
		t.Fatalf("item %q: not in the snapshot (%v)", name, err)
	}
	c := mbChar(60, "Horde", map[string]int{"Tailoring": 100, "Leatherworking": 100, "Engineering": 100})
	return paths.For(c, ds, hits[0].ID, paths.Options{}).Text()
}

func TestOfflineBenchmarkLeatherMaterialWays(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q, item, want, not string
		before             bool
		data               string
	}{
		{"Where does Thick Leather come from?", "Thick Leather", "skinned from creatures as well as made by a profession", "not dropped or sold", true, ""},
		{"Where does Heavy Leather come from?", "Heavy Leather", "Leatherworking is 100; it needs 125", "not dropped or sold", false, ""},
		{"Where do I get Wool Cloth?", "Wool Cloth", "it is a random drop", "not dropped or sold", false, ""},
		{"Where do I get Runecloth?", "Runecloth", "lists no source for this item", "not dropped or sold", false, "the dataset holds no drop row for Runecloth"},
		{"Where do I get Ruined Leather Scraps?", "Ruined Leather Scraps", "lists no source for this item", "not dropped or sold", false, "the dataset holds no drop row for Ruined Leather Scraps"},
		{"Where do I buy Coarse Thread?", "Coarse Thread", "vendors sell it, but the game data you have names none of them", "not dropped or sold", false, "the dataset names no vendor for Coarse Thread"},
	} {
		got := ezWay(t, tc.item)
		bad := ""
		switch {
		case !strings.Contains(got, tc.want):
			bad = "no " + tc.want
		case strings.Contains(got, tc.not):
			bad = "wrongly says " + tc.not
		case tc.data != "":
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, pcCut(got, 200), tc.want, ezMatSrc, tc.before, bad))
	}
	finish(t, "leather-material-ways", "Offline cloth and leather materials: how the advisor words where one comes from", out)
}

// TestOfflineBenchmarkCraftRouteStepsAgreeWithRecipes: a Forever guide step crafts a recipe from a skill at or above the skill the recipe is learned at.
func TestOfflineBenchmarkCraftRouteStepsAgreeWithRecipes(t *testing.T) {
	ds := ezStore()
	steps, err := ds.Filter("profession_routes", store.Range{Column: "skill_from"})
	if err != nil {
		t.Fatal(err)
	}
	recipes, err := ds.Filter("recipes", store.Range{Column: "spell_id"})
	if err != nil {
		t.Fatal(err)
	}
	learn := map[string]store.Row{}
	for _, r := range recipes {
		k := text(r["skill_line_name"]) + "|" + text(r["name"])
		if old, ok := learn[k]; !ok || num(r["spell_id"]) < num(old["spell_id"]) {
			learn[k] = r
		}
	}
	var out []benchRow
	for _, prof := range []string{"Engineering", "Tailoring", "Leatherworking"} {
		checked, bad, first := 0, 0, ""
		for _, s := range steps {
			if text(s["profession"]) != prof {
				continue
			}
			r, ok := learn[prof+"|"+text(s["recipe_name"])]
			if !ok {
				continue
			}
			checked++
			if num(s["skill_from"]) < num(r["learn_skill"]) {
				bad++
				if first == "" {
					first = fmt.Sprintf("%s: the guide crafts it from skill %d, the recipe row learns it at %d (%s)", text(s["recipe_name"]), num(s["skill_from"]), num(r["learn_skill"]), text(r["learn_skill_source"]))
				}
			}
		}
		verdict := ""
		if bad > 0 {
			verdict = first + " (data)"
		}
		out = append(out, prRow(fmt.Sprintf("%s guide steps against recipe learn skills (%d steps matched to a recipe)", prof, checked), fmt.Sprintf("%d step(s) start below the recipe's learn skill", bad), "no step starts below the skill its recipe is learned at", ezRouteSrc, false, verdict))
	}
	finish(t, "craft-route-steps-agree", "Offline guide steps: each crafted recipe is started at or above the skill it is learned at", out)
}
