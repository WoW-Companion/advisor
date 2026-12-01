package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline recipe output, rank and learn-from benchmark: what the advisor answers to a question about what a recipe makes, which
// skill and profession rank it needs, what a recipe item (a Recipe:, Pattern:, Plans:, Formula: or Schematic: item) teaches, and where
// a recipe is learned (a trainer, a vendor, a drop or a quest), beside the dataset's rows, with no network. testdata/recipelearn_snapshot
// (build.sh) holds the real rows: every recipe with its trainers, recipe items, the profession ranks (profession_notes) and the guide
// trainers (profession_tiers), the items recipes make and teach, and who sells or drops the recipe items. The wow-professions Forever
// guides list the same recipes and skill levels, which the recipe rows already match (their page text is read live, not offline). The
// dataset names no vendor for a recipe item (its npcs table holds no row for any of the 154 vendor rows) and no zone for a creature that
// drops one, and its trainers table names only some of the trainers a recipe lists, so a recipe whose place the rows cannot name is
// answered "names no place", and a difference the rows themselves cause is marked "(data)". make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	rmDir      = "../../testdata/recipelearn_snapshot"
	rmMakesSrc = "dataset recipes (creates_item_id) and items (name)"
	rmItemSrc  = "dataset recipe_items (item_id, teaches_spell_id), items (name) and recipes (name)"
	rmSkillSrc = "dataset trainer_spells and recipe_items (required_skill), recipes (learn_skill, learn_skill_source); profession_notes ranks (skill_min, skill_cap, min_level)"
	rmFromSrc  = "dataset recipes (learned_from), trainer_spells, trainers, vendor_sources, loot_sources, npcs"
)

var (
	rmOnce  sync.Once
	rmCache store.DataStore
)

func rmStore() store.DataStore {
	rmOnce.Do(func() { rmCache = store.NewDir(rmDir) })
	return rmCache
}

func rmRows(t *testing.T, table, col string, v any) []store.Row {
	t.Helper()
	rows, err := rmStore().Filter(table, store.Range{Column: col, Min: v, Max: v})
	if err != nil {
		t.Fatalf("%s %s=%v: %v", table, col, v, err)
	}
	return rows
}

// rmRecipe is the recipe row of a name no other recipe shares.
func rmRecipe(t *testing.T, name string) store.Row {
	t.Helper()
	rows := rmRows(t, "recipes", "name", name)
	if len(rows) != 1 {
		t.Fatalf("recipe %q: %d rows in the snapshot, want 1", name, len(rows))
	}
	return rows[0]
}

func rmChar(faction string, level int, skills ...tsSkill) character.Character {
	return tsChar(faction, level, skills...)
}

// rmNeed is the skill the rows give a recipe: a trainer's required skill first, else its recipe item's, else its own learn_skill (the dataset's
// estimate when learn_skill_source says so); 0 for none (the client minimum of 1 is no number).
func rmNeed(t *testing.T, rec store.Row) (need int64, estimate bool) {
	t.Helper()
	spell := num(rec["spell_id"])
	for _, table := range []string{"trainer_spells", "recipe_items"} {
		col := map[string]string{"trainer_spells": "spell_id", "recipe_items": "teaches_spell_id"}[table]
		for _, r := range rmRows(t, table, col, spell) {
			if n := num(r["required_skill"]); n > 1 && (need == 0 || n < need) {
				need = n
			}
		}
		if need > 0 {
			return need, false
		}
	}
	if n := num(rec["learn_skill"]); n > 1 {
		return n, text(rec["learn_skill_source"]) == "estimate"
	}
	return 0, false
}

// rmRank is the rank a skill needs by profession_notes: the rank whose range holds the skill above its floor, with its floor and level.
func rmRank(t *testing.T, skill int64) (name string, floor, level int64) {
	t.Helper()
	for _, r := range rmRows(t, "profession_notes", "section", "ranks") {
		lo, hi := num(r["skill_min"]), num(r["skill_cap"])
		if lo > 1 && lo < skill && skill <= hi {
			return text(r["subject"]), lo, num(r["min_level"])
		}
	}
	return "", 0, 0
}

// ---- what a recipe makes ----

// rmMakesWant is what the answer must say a recipe makes, by the rows, and whether the rows leave the item unnamed ("(data)").
func rmMakesWant(t *testing.T, rec store.Row) (want, dataGap string) {
	t.Helper()
	id := num(rec["creates_item_id"])
	if id == 0 {
		return "The game data lists no item this recipe makes.", ""
	}
	for _, it := range rmRows(t, "items", "id", id) {
		if n := text(it["name"]); n != "" {
			return "It makes " + n + ".", ""
		}
	}
	return fmt.Sprintf("It makes item %d, which the game data does not name.", id), fmt.Sprintf("(data) the recipe row lists item %d but the dataset's items hold no row for it", id)
}

var rmMakesCases = []string{
	"Smelt Steel", "Smelt Elementium", "Transmute: Iron to Gold", "Transmute: Fire to Earth", "Firework Cluster Launcher", "Greater Mana Potion",
	"Rough Copper Bomb", "Heavy Mithril Pants", "Smelt Heavy Thorium", "Transmute: Mithril to Truesilver", "Enchant Gloves - Minor Haste",
	"Enchant Cloak - Defense", "Hardened Frostguard", "Justice Legplates",
}

func TestOfflineBenchmarkRecipeMakes(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, name := range rmMakesCases {
		rec := rmRecipe(t, name)
		want, gap := rmMakesWant(t, rec)
		res, err := learn.Find(rmChar("Horde", 60), ds, nil, name)
		ok := err == nil && res.Recipe == name && strings.Contains(res.Text, want)
		result := resultIf(ok, "the answer does not say what the recipe makes")
		if gap != "" {
			result = "differ: " + gap
		}
		out = append(out, benchRow{fmt.Sprintf("%s (%s): what it makes", name, text(rec["skill_line_name"])), rmLastLine(res.Text), want, rmMakesSrc, result})
	}
	finish(t, "advice-recipe-makes", "Offline recipe output: what a recipe makes", out)
}

// TestOfflineBenchmarkRecipeMakesByItem: the item a recipe makes finds the recipe that makes it ("Arcanite Bar" is Transmute: Arcanite).
func TestOfflineBenchmarkRecipeMakesByItem(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, tc := range []struct{ item, recipe string }{
		{"Arcanite Bar", "Transmute: Arcanite"}, {"Gold Bar", "Transmute: Iron to Gold"}, {"Steel Bar", "Smelt Steel"}, {"Essence of Earth", "Transmute: Fire to Earth"},
	} {
		items := rmRows(t, "items", "name", tc.item)
		var by []string
		for _, it := range items {
			for _, r := range rmRows(t, "recipes", "creates_item_id", num(it["id"])) {
				by = append(by, text(r["name"]))
			}
		}
		res, err := learn.Find(rmChar("Horde", 60), ds, nil, tc.item)
		ok := err == nil && len(by) > 0 && containsStr(by, res.Recipe) && res.Recipe == tc.recipe && res.Makes == tc.item
		out = append(out, benchRow{fmt.Sprintf("where to learn the recipe that makes %s", tc.item), res.Recipe + " makes " + res.Makes, strings.Join(by, " or "), rmMakesSrc, resultIf(ok, "another recipe, or an item it does not make")})
	}
	finish(t, "advice-recipe-makes-by-item", "Offline recipe output: the recipe that makes an item", out)
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func rmLastLine(s string) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	return l[len(l)-1]
}

// ---- the recipe a recipe item teaches ----

// TestOfflineBenchmarkRecipeItemNames: the exact name of a recipe item is the recipe it teaches, whatever that recipe is called ("Recipe: Elixir
// of Giants" teaches Elixir of Greater Strength), and a Cooking or First Aid recipe item named in a question gets that recipe's skill.
func TestOfflineBenchmarkRecipeItemNames(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, item := range []string{
		"Recipe: Transmute Arcanite", "Recipe: Elixir of Giants", "Recipe: Elixir of Ogre's Strength", "Formula: Imbue Cloak - Protection", "Recipe: Transmute Iron to Gold",
		"Plans: Stronger-hold Gauntlets", "Recipe: Elixir of Superior Defense", "Recipe: Transmute Mithril to Truesilver", "Schematic: Cluster Launcher", "Pattern: Tuxedo Pants",
	} {
		var want []string
		for _, it := range rmRows(t, "items", "name", item) {
			for _, ri := range rmRows(t, "recipe_items", "item_id", num(it["id"])) {
				for _, r := range rmRows(t, "recipes", "spell_id", num(ri["teaches_spell_id"])) {
					want = append(want, text(r["name"]))
				}
			}
		}
		res, err := learn.Find(rmChar("Horde", 60), ds, nil, item)
		ok := err == nil && len(want) > 0 && containsStr(want, res.Recipe)
		got := res.Recipe
		if err != nil {
			got = err.Error()
		}
		out = append(out, benchRow{fmt.Sprintf("%s: the recipe it teaches", item), got, strings.Join(want, " or "), rmItemSrc, resultIf(ok, "no recipe found, or another recipe than the item teaches")})
	}
	for _, tc := range []struct{ q, item string }{
		{"what cooking skill do I need for [Recipe: Mithril Head Trout]?", "Recipe: Mithril Head Trout"},
		{"what cooking skill do I need to learn from [Carrie's Cookbook]?", "Carrie's Cookbook"},
	} {
		var recipes []string
		var want []string
		for _, it := range rmRows(t, "items", "name", tc.item) {
			for _, ri := range rmRows(t, "recipe_items", "item_id", num(it["id"])) {
				for _, r := range rmRows(t, "recipes", "spell_id", num(ri["teaches_spell_id"])) {
					need, _ := rmNeed(t, r)
					recipes = append(recipes, text(r["name"]))
					want = append(want, fmt.Sprintf("%s: Cooking %d", text(r["name"]), need))
				}
			}
		}
		facts := ask.RecipeSkillFacts(ds, tc.q)
		ok := len(want) > 0 && !strings.Contains(facts, "no Cooking or First Aid recipe row")
		for i, r := range recipes {
			ok = ok && strings.Contains(facts, "- "+r+" (Cooking)") && strings.Contains(facts, fmt.Sprintf("It needs Cooking %s", strings.Split(want[i], "Cooking ")[1]))
		}
		out = append(out, benchRow{fmt.Sprintf("%s: the skill of the recipe it teaches", tc.item), strings.ReplaceAll(facts, "\n", " "), strings.Join(want, "; "), rmItemSrc, resultIf(ok, "says the data holds no recipe, or none of the recipes the item teaches")})
	}
	finish(t, "advice-recipe-item-names", "Offline recipe items: the recipe an item teaches", out)
}

// ---- the skill and the rank a recipe needs ----

type rmSkillCase struct {
	recipe string
	level  int // the character's level
	skill  int // the character's skill in the profession (0 for none)
}

var rmSkillCases = []rmSkillCase{
	{"Coarse Blasting Powder", 5, 0}, {"Blue Overalls", 12, 0}, {"Barbaric Shoulders", 12, 0}, {"Black Silk Pack", 25, 0}, {"Brightcloth Gloves", 25, 0},
	{"Blue Rocket Cluster", 40, 0}, {"Arcane Bomb", 30, 0}, {"Arcane Bomb", 30, 300}, {"Arcanite Champion", 60, 0}, {"Blight", 40, 0},
	{"Enchant Bracer - Inferior Stamina", 10, 0}, {"Thorium Grenade", 20, 0},
}

func TestOfflineBenchmarkRecipeRankA(t *testing.T) { rmRankCases(t, "a", rmSkillCases[:6]) }
func TestOfflineBenchmarkRecipeRankB(t *testing.T) { rmRankCases(t, "b", rmSkillCases[6:]) }

// rmRankCases: the skill a recipe needs is the rows', "about" for the dataset's own estimate; the rank that skill belongs to and the level it is
// trained from are profession_notes'; a character below that level who has not reached the skill is told "not yet", one who has is not; a skill the
// first rank reaches (75 or less) names no rank.
func rmRankCases(t *testing.T, part string, cases []rmSkillCase) {
	ds := rmStore()
	var out []benchRow
	for _, tc := range cases {
		rec := rmRecipe(t, tc.recipe)
		prof := text(rec["skill_line_name"])
		need, est := rmNeed(t, rec)
		var skills []tsSkill
		if tc.skill > 0 {
			skills = append(skills, tsSkill{prof, tc.skill, 300})
		}
		res, err := learn.Find(rmChar("Horde", tc.level, skills...), ds, nil, tc.recipe)
		want := fmt.Sprintf("It needs %s%s %d.", map[bool]string{true: "about ", false: ""}[est], prof, need)
		rank, floor, level := rmRank(t, need)
		ok := err == nil && int64(res.Gate.Skill) == need && strings.Contains(res.Text, want)
		if rank == "" {
			want += " no rank"
			ok = ok && res.Gate.Rank == "" && !strings.Contains(res.Text, "needs the")
		} else {
			line := fmt.Sprintf("Skill above %d needs the %s rank, trained from character level %d.", floor, rank, level)
			want += " " + line
			ok = ok && strings.Contains(res.Text, line) && res.Gate.Rank == rank && int64(res.Gate.Level) == level
			notYet := int64(tc.level) < level && int64(tc.skill) < need
			want += map[bool]string{true: " You are level " + fmt.Sprint(tc.level) + ", so not yet.", false: ""}[notYet]
			ok = ok && strings.Contains(res.Text, "so not yet.") == notYet
		}
		check := fmt.Sprintf("%s (%s, skill %d): rank and level, level %d skill %d", tc.recipe, prof, need, tc.level, tc.skill)
		out = append(out, benchRow{check, strings.ReplaceAll(res.Text, "\n", " "), want, rmSkillSrc, resultIf(ok, "another skill, rank or level than the rows give")})
	}
	finish(t, "advice-recipe-rank-"+part, "Offline recipe rank: skill, rank and level ("+part+")", out)
}

// ---- where a recipe is learned ----

// rmNamedTrainers are the named trainers the rows give a recipe: those trainer_spells lists for it, else every named trainer of its profession.
func rmNamedTrainers(t *testing.T, rec store.Row) (names []string, byProfession bool) {
	t.Helper()
	spell := num(rec["spell_id"])
	for _, ts := range rmRows(t, "trainer_spells", "spell_id", spell) {
		for _, tr := range rmRows(t, "trainers", "npc_id", num(ts["npc_id"])) {
			if n := text(tr["name"]); n != "" {
				names = append(names, n)
			}
		}
	}
	if len(rmRows(t, "trainer_spells", "spell_id", spell)) > 0 {
		return names, false
	}
	for _, tr := range rmRows(t, "trainers", "profession", text(rec["skill_line_name"])) {
		if n := text(tr["name"]); n != "" {
			names = append(names, n)
		}
	}
	return names, true
}

// rmZoneSide names the side a capital or starting zone belongs to, "" for any other.
var rmZoneSide = map[string]string{
	"Orgrimmar": "Horde", "Undercity": "Horde", "Thunder Bluff": "Horde", "Durotar": "Horde", "Tirisfal Glades": "Horde", "Mulgore": "Horde",
	"Stormwind City": "Alliance", "Ironforge": "Alliance", "Darnassus": "Alliance", "Elwynn Forest": "Alliance", "Dun Morogh": "Alliance", "Teldrassil": "Alliance",
}

// rmDataVendors counts the recipe item's vendor rows and how many name a creature the npcs table holds.
func rmDataVendors(t *testing.T, rec store.Row) (rows, named int) {
	t.Helper()
	for _, ri := range rmRows(t, "recipe_items", "teaches_spell_id", num(rec["spell_id"])) {
		for _, v := range rmRows(t, "vendor_sources", "item_id", num(ri["item_id"])) {
			rows++
			if n, err := rmStore().Get("npcs", num(v["npc_id"])); err == nil && text(n["name"]) != "" {
				named++
			}
		}
	}
	return
}

// rmDataDrops are the creatures of the loot rows of the recipe item that the npcs table names.
func rmDataDrops(t *testing.T, rec store.Row) (rows int, named []string) {
	t.Helper()
	for _, ri := range rmRows(t, "recipe_items", "teaches_spell_id", num(rec["spell_id"])) {
		for _, l := range rmRows(t, "loot_sources", "item_id", num(ri["item_id"])) {
			if k := strings.ToLower(text(l["source_kind"])); !strings.Contains(k, "creature") {
				continue
			}
			rows++
			if n, err := rmStore().Get("npcs", num(l["source_id"])); err == nil && text(n["name"]) != "" {
				named = append(named, text(n["name"]))
			}
		}
	}
	return
}

type rmFromCase struct {
	recipe, side string
}

var rmTrainerCases = []rmFromCase{
	{"Murloc Scale Shoes", "Horde"}, {"Elixir of Minor Fortitude", "Horde"}, {"Smelt Steel", "Horde"}, {"Greater Mana Potion", "Horde"},
	{"Truesilver Gauntlets", "Horde"}, {"Simple Linen Pants", "Horde"}, {"Elixir of Minor Fortitude", "Alliance"}, {"Smelt Steel", "Alliance"},
}

// TestOfflineBenchmarkRecipeFromTrainer: a recipe a trainer teaches is learned from the named trainers the rows give it (those trainer_spells lists, else
// the profession's), for the character's side, and from none of the other side; where the rows name none for the side the answer says to ask a trainer
// and names nobody. A trainer the trainers table gives no name is a data difference.
func TestOfflineBenchmarkRecipeFromTrainer(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, tc := range rmTrainerCases {
		rec := rmRecipe(t, tc.recipe)
		names, byProf := rmNamedTrainers(t, rec)
		res, err := learn.Find(rmChar(tc.side, 60), ds, nil, tc.recipe)
		other := map[string]string{"Horde": "Alliance", "Alliance": "Horde"}[tc.side]
		ok := err == nil && text(rec["learned_from"]) != "item"
		var got []string
		for _, w := range res.Ways {
			got = append(got, w.Name+" in "+w.Zone)
			ok = ok && w.Kind == learn.Trainer && containsStr(names, w.Name) && rmZoneSide[w.Zone] != other
		}
		unnamed := 0
		for _, ts := range rmRows(t, "trainer_spells", "spell_id", num(rec["spell_id"])) {
			if rs := rmRows(t, "trainers", "npc_id", num(ts["npc_id"])); len(rs) > 0 && text(rs[0]["name"]) == "" {
				unnamed++
			}
		}
		want := "named trainers: " + strings.Join(names, ", ")
		if byProf {
			want = "no trainer_spells row for it; the profession's named trainers: " + strings.Join(names, ", ")
		}
		result := resultIf(ok, "a trainer the rows do not give, or one of the other side")
		if ok && len(res.Ways) == 0 && unnamed > 0 {
			result = fmt.Sprintf("differ: (data) trainer_spells lists %d trainer(s) for it but the trainers table holds no name for them", unnamed)
		} else if ok && len(res.Ways) == 0 {
			want += " (none for " + tc.side + ")"
		}
		if ok && len(res.Ways) == 0 && !strings.HasPrefix(res.Text, "Ask a") {
			result = "differ: it names no trainer but does not say to ask one"
		}
		out = append(out, benchRow{fmt.Sprintf("%s (%s, %s): which trainer", tc.recipe, text(rec["skill_line_name"]), tc.side), firstLine(res.Text) + " [" + strings.Join(got, "; ") + "]", want, rmFromSrc, result})
	}
	finish(t, "advice-recipe-from-trainer", "Offline recipe learned from: trainers", out)
}

var rmItemCases = []rmFromCase{
	{"Tuxedo Pants", "Horde"}, {"Slitherskin Mackerel", "Horde"}, {"Curiously Tasty Omelet", "Horde"}, {"Massive Iron Axe", "Horde"}, {"Elixir of Greater Strength", "Horde"},
	{"Mechanical Squirrel", "Alliance"}, {"Root Tea", "Horde"}, {"Enchant Cloak - Lesser Shadow Resistance", "Horde"}, {"Enchant Boots - Lesser Spirit", "Alliance"},
	{"Transmute: Arcanite", "Horde"}, {"Hammer of the Titans", "Horde"},
}

// TestOfflineBenchmarkRecipeFromItem: a recipe a recipe item teaches is learned from the vendors that sell the item and the creatures that drop it, as the
// rows name them; a vendor row the npcs table holds no name for, or a drop the loot rows do not list, is named by nobody: the answer says the data names
// no place, and never sends the player to a trainer. The recipe item's vendor rows without a name are a data difference.
func TestOfflineBenchmarkRecipeFromItem(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, tc := range rmItemCases {
		rec := rmRecipe(t, tc.recipe)
		vRows, vNamed := rmDataVendors(t, rec)
		dRows, dNamed := rmDataDrops(t, rec)
		res, err := learn.Find(rmChar(tc.side, 60), ds, nil, tc.recipe)
		ok := err == nil && text(rec["learned_from"]) == "item" && !strings.Contains(res.Text, "trainer")
		var got []string
		for _, w := range res.Ways {
			got = append(got, w.Kind+" "+w.Name)
			ok = ok && (w.Kind == learn.Drop && containsStr(dNamed, w.Name))
		}
		want := fmt.Sprintf("%d vendor row(s), %d named; %d creature drop row(s), %d named (%s)", vRows, vNamed, dRows, len(dNamed), strings.Join(dNamed, ", "))
		if len(dNamed) > 0 {
			ok = ok && len(res.Ways) > 0
			want = "drops from " + strings.Join(dNamed, " or ")
		} else {
			ok = ok && len(res.Ways) == 0 && strings.Contains(res.Text, "names no place that sells or drops it")
			want = "no place named: " + want
		}
		result := resultIf(ok, "a place the rows do not name, or a trainer for a recipe item")
		if ok && vRows > vNamed {
			result = fmt.Sprintf("differ: (data) vendor_sources lists %d vendor(s) for the recipe item but the npcs table names none", vRows-vNamed)
		}
		out = append(out, benchRow{fmt.Sprintf("%s (%s, %s): where the recipe item is had", tc.recipe, text(rec["skill_line_name"]), tc.side), firstLine(res.Text) + " [" + strings.Join(got, "; ") + "]", want, rmFromSrc, result})
	}
	finish(t, "advice-recipe-from-item", "Offline recipe learned from: recipe items (vendors and drops)", out)
}

// TestOfflineBenchmarkRecipeFromQuest: no recipe item of the dataset is a quest reward (loot_sources holds no quest row for one), so the answer for a
// recipe item names no quest.
func TestOfflineBenchmarkRecipeFromQuest(t *testing.T) {
	ds := rmStore()
	quest := 0
	for _, l := range rmRows(t, "loot_sources", "source_kind", "quest") {
		if len(rmRows(t, "recipe_items", "item_id", num(l["item_id"]))) > 0 {
			quest++
		}
	}
	var out []benchRow
	for _, name := range []string{"Transmute: Arcanite", "Hammer of the Titans", "Curiously Tasty Omelet"} {
		res, err := learn.Find(rmChar("Horde", 60), ds, nil, name)
		ok := err == nil && !strings.Contains(res.Text, "quest")
		for _, w := range res.Ways {
			ok = ok && w.Kind != learn.Quest
		}
		out = append(out, benchRow{fmt.Sprintf("%s: a quest that gives the recipe", name), firstLine(res.Text), fmt.Sprintf("%d quest rows for a recipe item; no quest named", quest), rmFromSrc, resultIf(ok && quest == 0, "names a quest the rows do not list")})
	}
	finish(t, "advice-recipe-from-quest", "Offline recipe learned from: quests", out)
}

// TestOfflineBenchmarkRecipeFromCooking: the Cooking and First Aid recipe facts give the skill and rank of the recipe and what it makes, the same as the tool.
func TestOfflineBenchmarkRecipeFromCooking(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, name := range []string{"Spiced Wolf Meat", "Rockscale Cod", "Tasty Lion Steak", "Silk Bandage", "Powerful Anti-Venom"} {
		rec := rmRecipe(t, name)
		need, _ := rmNeed(t, rec)
		rank, floor, level := rmRank(t, need)
		want := fmt.Sprintf("It needs %s %d.", text(rec["skill_line_name"]), need)
		if rank != "" {
			want += fmt.Sprintf(" Skill above %d needs the %s rank, trained from character level %d.", floor, rank, level)
		}
		mk, _ := rmMakesWant(t, rec)
		want += " " + mk
		facts := ask.RecipeSkillFacts(ds, "what skill do I need to learn "+name+"?")
		line := ""
		for _, l := range strings.Split(facts, "\n") {
			if strings.HasPrefix(l, "- "+name+" (") {
				line = l
			}
		}
		out = append(out, benchRow{fmt.Sprintf("%s (%s): skill, rank and what it makes in the facts", name, text(rec["skill_line_name"])), line, want, rmSkillSrc, resultIf(strings.Contains(line, want), "the facts give another skill or rank, or do not say what it makes")})
	}
	finish(t, "advice-recipe-facts", "Offline recipe facts: Cooking and First Aid", out)
}
