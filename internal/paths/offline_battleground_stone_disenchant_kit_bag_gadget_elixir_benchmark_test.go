package paths_test

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline battleground, meeting stone, disenchant, armor kit, crafted bag, engineering gadget and alchemy elixir recheck: what the advisor puts in front of the model when a player asks, in words the earlier
// benchmarks did not use, which level a battleground opens at and where to queue for it, where a dungeon's meeting stone stands and who can summon with it, what Enchanting skill and item level a disenchant takes,
// what a leatherworker's armor kit, a tailor's bag, an engineer's gadget and an alchemist's elixir asks (skill, materials, trainer), beside the dataset's rows and the wow-professions Forever guides' recorded
// route steps (profession_routes: the recipe a step crafts, how it is learned and the rank note "needs Expert, level 20"). The dataset holds no battleground level, bracket or battlemaster row, no summoning stone row,
// no Enchanting skill for a disenchant, no armor a kit adds, no bag slot count and no required level on an engineering gadget's item row; a row for such a value is a data finding, marked "(data)". No browser was
// used, so a game value the dataset lacks is checked only as "the advisor says what the dataset holds, says what it lacks, names no value from memory and offers the guide lookup". A row marked "before" gave the
// model no line, a wrong line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	bszBGSrc     = "dataset ui_maps (names the battleground maps; no level, bracket, team size, queue or battlemaster row); the player's QuestieDB flags the battlemasters (find_vendor, kind battlemaster); game: each battleground's entry level, bracket and queue NPC are on the Forever battleground guides"
	bszStoneSrc  = "dataset instances (entrance_zone_name, min_level, max_level; no summoning stone row or position), class_spells (Ritual of Summoning); game: the Forever dungeon guides and the warlock guide"
	bszDESrc     = "dataset disenchant_yields (item_class, quality, item level band, material, chance, count; no Enchanting skill column), items (item_level, required_level, quality); game: the Forever Enchanting guide gives the skill a disenchant asks"
	bszKitSrc    = "dataset recipes (skill_line_name, learn_skill, learn_skill_source), recipe_reagents, items (required_level, item_level, buy_price; no armor a kit adds); game: the Forever Leatherworking guide"
	bszBagSrc    = "dataset recipes (Tailoring bag rows: learn_skill, learned_from), recipe_reagents, items (class 1 bags; no slot count); game: the Forever Tailoring guide"
	bszGadgetSrc = "dataset recipes (Engineering rows: learn_skill, learn_skill_source), recipe_reagents, items (item_level; required_level 0 on the gadgets); game: the Forever Engineering guide"
	bszElixirSrc = "dataset recipes (Alchemy rows: learn_skill, learned_from), recipe_reagents, items (required_level, buy_price; no effect); game: the Forever Alchemy guide"
	bszLearnSrc  = "dataset recipes (learn_skill, learn_skill_source, learned_from), trainer_spells (npc_id, cost_copper, required_skill), trainers, recipe_items; game: the Forever profession guides list the same recipes"
	bszRouteSrc  = "dataset profession_routes (recipe_name, skill_from, learned_from, notes \"needs <rank>, level <n>\": the wow-professions Forever guide's recorded step) beside recipes (learn_skill)"

	bszBG    = "Battlegrounds: the game data holds no battleground row"
	bszStone = "Summoning stones (also called meeting stones): the game data holds no summoning stone row"
	bszDE    = "Disenchanting (from the item rows and the disenchant bands"
	bszCraft = "Crafting uses (what each material named is a reagent of"
)

var (
	bszOnce  sync.Once
	bszCache store.DataStore
)

// bszStore reads each table from the first snapshot that has it: the recipe, trainer and item tables of the recipe-learn snapshot, the disenchant bands and the guide routes of the advice snapshot, the instances of
// the places snapshot, the class spells of the usability snapshot.
func bszStore() store.DataStore {
	bszOnce.Do(func() {
		var srcs ptxMix
		for _, d := range []string{"recipelearn_snapshot", "advice_snapshot", "places_snapshot", "usability_snapshot", "consumables_snapshot", "gating_snapshot", "world_snapshot", "items_snapshot"} {
			srcs = append(srcs, store.DirSource("../../testdata/"+d))
		}
		bszCache = store.New(srcs)
	})
	return bszCache
}

// bszFacts is every facts line the advisor adds for a question of the craft kinds (armor kits, bags, gadgets, elixirs), in the order the ask path adds them, for a level 40 mage.
func bszFacts(q string) string {
	ds := bszStore()
	lv := 40
	ch := character.Character{Name: "Benchtest", Faction: "Alliance", Class: "MAGE", Level: &lv}
	return bszJoin(ask.WeaponFacts(ch, ds, q), ask.ItemTooltipFacts(ds, q), ask.KitBagFacts(ds, q), ask.CraftedBagFacts(ds, q), ask.RecipeSkillFacts(ds, q), ask.SkillColorFacts(ds, q),
		ask.MaterialUseFacts(ds, q), ask.ConsumableFacts(ds, q), ask.ConsumableTierFacts(ch, ds, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q))
}

// bszLightFacts is the lines for the battleground, summoning and disenchant questions: the ones that read no item or recipe name.
func bszLightFacts(q string) string {
	ds := bszStore()
	lv := 40
	ch := character.Character{Name: "Benchtest", Faction: "Alliance", Class: "MAGE", Level: &lv}
	return bszJoin(ask.ItemTooltipFacts(ds, q), ask.DisenchantFacts(ds, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q), ask.SummonStoneFacts(ds, q), ask.SpellFacts(ch, ds, q), ask.EffectFacts(ch, ds, q))
}

func bszJoin(facts ...string) string {
	var parts []string
	for _, f := range facts {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func bszRun(t *testing.T, area, title string, cases []mxCase) {
	t.Helper()
	mxRunWith(t, bszFacts, area, title, cases)
}

func bszRunLight(t *testing.T, area, title string, cases []mxCase) {
	t.Helper()
	mxRunWith(t, bszLightFacts, area, title, cases)
}

// TestOfflineBenchmarkBattlegroundLevelQueueWordings: the level a battleground opens at, the bracket of a level and where to queue by faction, asked in words the earlier benchmarks did not use. The dataset holds no
// battleground row, so the advisor says so, names no level, bracket or queue NPC from memory and points at the player's QuestieDB for the battlemaster and at a guide page.
func TestOfflineBenchmarkBattlegroundLevelQueueWordings(t *testing.T) {
	d := "the dataset holds no battleground entry level, bracket, team size or battlemaster row"
	vend := "call find_vendor"
	bszRunLight(t, "battleground-level-queue", "Offline battlegrounds: the opening level, the bracket and where each faction queues", []mxCase{
		{q: "What level do I need to join Warsong Gulch?", want: []string{bszBG, "give no level or bracket from memory"}, guide: 1, game: "Warsong Gulch has an entry level on the Forever battleground guide", src: bszBGSrc, data: d},
		{q: "Does Arathi Basin open at level 20?", want: []string{bszBG, "give no level or bracket from memory"}, guide: 1, game: "Arathi Basin has an entry level on the Forever battleground guide", src: bszBGSrc, data: d},
		{q: "What's the level cap per bracket for Warsong Gulch?", want: []string{bszBG, "give no level or bracket from memory"}, guide: 1, game: "each bracket spans ten levels on the Forever battleground guide", src: bszBGSrc, data: d},
		{q: "Which level range is the 50-59 Warsong Gulch bracket?", want: []string{bszBG}, guide: 1, game: "the bracket a level falls in is on the Forever battleground guide", src: bszBGSrc, data: d},
		{q: "Can a level 55 queue for Warsong Gulch with level 59s?", want: []string{bszBG}, guide: 1, game: "players of one bracket queue together (the Forever battleground guide)", src: bszBGSrc, data: d},
		{q: "What are the battleground level brackets?", want: []string{bszBG}, guide: 1, game: "the bracket table is on the Forever battleground guide", src: bszBGSrc, data: d},
		{q: "Where do I queue for Warsong Gulch as Horde?", want: []string{bszBG, vend, "battlemaster"}, guide: 1, game: "the Horde battlemaster stands in Orgrimmar; its position is the QuestieDB's, found with find_vendor", src: bszBGSrc},
		{q: "Where does Alliance queue for Warsong Gulch?", want: []string{bszBG, vend, "battlemaster"}, guide: 1, game: "the Alliance battlemaster stands in Stormwind City; its position is the QuestieDB's, found with find_vendor", src: bszBGSrc},
		{q: "Where is the Horde Alterac Valley queue master?", want: []string{bszBG, vend}, guide: 1, game: "a battlemaster's position is the QuestieDB's, found with find_vendor", src: bszBGSrc},
		{q: "Where do I queue for Alterac Valley in Dun Morogh?", want: []string{bszBG, vend}, guide: 1, game: "the Alliance battlemaster is in Ironforge; its position is the QuestieDB's", src: bszBGSrc},
		{q: "How do I queue for a battleground from a city?", want: []string{bszBG, vend}, guide: 1, game: "talk to the battlemaster of the faction's capital (the Forever battleground guide)", src: bszBGSrc},
		{q: "Is the battlemaster in the same city as the PvP vendor?", want: []string{bszBG, vend}, guide: 1, game: "the quartermasters and the battlemasters are on the Forever PvP guides", src: bszBGSrc},
		// a zone that shares a word with a battleground is no battleground question
		{q: "What level is Arathi Highlands?", not: []string{bszBG}, game: "a zone of the open world, no battleground", src: bszBGSrc},
	})
}

// bszStoneRow is a dungeon's row of instances: its entrance zone and level range as the stone line gives them.
func bszStoneRow(t *testing.T, name string) (zone string, lo, hi int64) {
	t.Helper()
	r := czInstance(t, name)
	return text(r["entrance_zone_name"]), num(r["min_level"]), num(r["max_level"])
}

// TestOfflineBenchmarkMeetingStoneDungeonWordings: where a dungeon's meeting stone stands, asked with the dungeon's own name, a short name or the stone's place; the dataset gives the entrance zone and level range
// of the instances row and no stone row.
func TestOfflineBenchmarkMeetingStoneDungeonWordings(t *testing.T) {
	var cases []mxCase
	for _, c := range []struct {
		q, dungeon string
		before     bool
	}{
		{"Where is the Deadmines meeting stone?", "Deadmines", false},
		{"Where is the Shadowfang Keep summoning stone?", "Shadowfang Keep", false},
		{"Where are the Zul'Gurub meeting stones?", "Zul'Gurub", false},
		{"Is there a meeting stone in Blackrock Depths?", "Blackrock Depths", false},
		{"Where is the meeting stone for Ragefire Chasm?", "Ragefire Chasm", false},
		{"Is the Maraudon stone inside or outside the dungeon?", "Maraudon", true},
		{"Where do I find the Uldaman stone?", "Uldaman", true},
	} {
		zone, lo, hi := bszStoneRow(t, c.dungeon)
		cases = append(cases, mxCase{q: c.q, want: []string{bszStone, fmt.Sprintf("its entrance is in %s (level %d-%d,", zone, lo, hi)}, guide: 1,
			game: fmt.Sprintf("%s: entrance in %s, level %d-%d (the instances row); the stone itself is on the Forever dungeon guide", c.dungeon, zone, lo, hi), src: bszStoneSrc, before: c.before,
			data: "the dataset holds no summoning stone row or position"})
	}
	bszRunLight(t, "meeting-stone-dungeon", "Offline meeting stones: a dungeon's entrance from the instances row, no stone row", cases)
}

// TestOfflineBenchmarkMeetingStoneSummonWordings: who can summon, what a stone needs and how the warlock's own summon differs, asked in words the earlier benchmarks did not use.
func TestOfflineBenchmarkMeetingStoneSummonWordings(t *testing.T) {
	d := "the dataset holds no stone row, rule or number of players a stone needs"
	bszRunLight(t, "meeting-stone-summon", "Offline meeting stones and summoning: who can summon, what it takes and the warlock's ritual", []mxCase{
		{q: "Who can use a summoning stone?", want: []string{bszStone, "No dungeon is named"}, guide: 1, game: "any member of the group at the stone clicks it (the Forever dungeon guides)", src: bszStoneSrc, data: d},
		{q: "How many people need to click the meeting stone to summon someone?", want: []string{bszStone}, guide: 1, game: "a number of players click the stone to summon one", src: bszStoneSrc, data: d},
		{q: "Do both factions share a summoning stone?", want: []string{bszStone}, guide: 1, game: "a stone summons one's own group", src: bszStoneSrc, data: d},
		{q: "How do I summon a friend who isn't in the dungeon yet?", want: []string{bszStone}, guide: 1, game: "the stone or a warlock's Ritual of Summoning", src: bszStoneSrc, data: d},
		{q: "Can I use the summoning stone if I haven't entered the instance?", want: []string{bszStone}, guide: 1, game: "the stone summons into the instance from its entrance", src: bszStoneSrc, data: d},
		{q: "Can a warlock summon me to the dungeon instead of the stone?", want: []string{bszStone, "Ritual of Summoning", "learnable at level 20"}, guide: 1, game: "the warlock's Ritual of Summoning is learned at level 20 and needs a soul shard", src: bszStoneSrc, before: true},
		{q: "Can a mage summon people to the instance?", want: []string{bszStone, "no stone"}, guide: 1, game: "only a warlock has a summon spell; a mage's portal goes to a city", src: bszStoneSrc, data: d},
		{q: "Which warlock spell summons me?", want: []string{bszStone, "Ritual of Summoning"}, guide: 1, game: "Ritual of Summoning", src: bszStoneSrc, before: true},
		// an item that shares the word is no stone question
		{q: "What level is the Stone Guard in Uldaman?", not: []string{bszStone}, game: "a creature of Uldaman, no summoning stone", src: bszStoneSrc},
	})
}

// bszBand is the line the advisor gives for a band of the disenchant rows: the material that comes most often, as "Vision Dust 69% of the time (1 to 2)".
func bszBand(t *testing.T, class, quality string, level int64) string {
	t.Helper()
	ds := bszStore()
	rows, err := ds.Filter("disenchant_yields", store.Range{Column: "band_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	best, bestChance := "", -1.0
	for _, r := range rows {
		if text(r["item_class"]) != class || text(r["quality"]) != quality || num(r["min_item_level"]) > level || num(r["max_item_level"]) < level || text(r["state"]) == "none" {
			continue
		}
		it, err := ds.Get("items", num(r["material_item_id"]))
		if err != nil {
			t.Fatalf("material %v: %v", r["material_item_id"], err)
		}
		if c := r["chance"].(float64); c > bestChance {
			bestChance = c
			best = fmt.Sprintf("%s %.0f%% of the time (%d to %d)", text(it["name"]), c*100, num(r["min_count"]), num(r["max_count"]))
		}
	}
	if best == "" {
		t.Fatalf("no band for %s %s item level %d", quality, class, level)
	}
	return best
}

// TestOfflineBenchmarkDisenchantSkillBandWordings: the Enchanting skill a disenchant takes and the materials of an item level and quality, asked in words the earlier benchmarks did not use. The bands are by item level
// and quality; the dataset holds no Enchanting skill, so the advisor says so and offers the guide page.
func TestOfflineBenchmarkDisenchantSkillBandWordings(t *testing.T) {
	skill := "the data holds no Enchanting skill needed"
	d := "the dataset holds no Enchanting skill for a disenchant"
	vision := bszBand(t, "armor", "uncommon", 40)
	bszRunLight(t, "disenchant-skill-band", "Offline disenchanting: the Enchanting skill, the item level bands and the quality", []mxCase{
		{q: "At what enchanting skill can I disenchant a level 30 green item?", want: []string{bszDE, skill}, guide: 1, game: "a disenchant asks an Enchanting skill by item level (the Forever Enchanting guide)", src: bszDESrc, data: d},
		{q: "How high does my enchanting need to be to disenchant blues?", want: []string{bszDE, skill}, guide: 1, game: "a disenchant asks an Enchanting skill by item level (the Forever Enchanting guide)", src: bszDESrc, data: d},
		{q: "What is the minimum enchanting skill to break down uncommon gear?", want: []string{bszDE, skill}, guide: 1, game: "a disenchant asks an Enchanting skill by item level (the Forever Enchanting guide)", src: bszDESrc, data: d, before: true},
		{q: "Can anyone disenchant or only enchanters?", want: []string{bszDE, skill}, guide: 1, game: "only an enchanter can disenchant (the Forever Enchanting guide)", src: bszDESrc, data: d, before: true},
		{q: "Can I shatter a green dagger at enchanting 20?", want: []string{bszDE, skill}, guide: 1, game: "a disenchant asks an Enchanting skill by item level (the Forever Enchanting guide)", src: bszDESrc, data: d, before: true},
		{q: "Can an enchanter with skill 50 disenchant a green item level 40?", want: []string{"- uncommon armor of item level 40: disenchanting gives", vision}, guide: 1, game: "uncommon armor of item level 40: " + vision + " (the disenchant_yields band)", src: bszDESrc, data: d},
		{q: "What does a level 35 green armor disenchant into?", want: []string{bszDE, "is the item's required level", "a band is by item level"}, not: []string{"disenchanting gives"}, guide: -1, game: "a band is by item level, not by the required level a player sees; the line asks for the item", src: bszDESrc, before: true},
		{q: "Can I disenchant a white item?", want: []string{bszDE, "only uncommon or better armor and weapons can be disenchanted"}, game: "only uncommon or better armor and weapons can be disenchanted", src: bszDESrc},
		{q: "What's the item level range that gives Strange Dust?", want: []string{bszDE, "- Strange Dust: a disenchant material, given by disenchanting"}, game: "Strange Dust comes from uncommon armor and weapons of low item level (the disenchant_yields bands)", src: bszDESrc},
	})
}

// TestOfflineBenchmarkArmorKitWordings: which kits a leatherworker makes, the skill and materials of a kit and the level to apply it, asked in words the earlier benchmarks did not use.
func TestOfflineBenchmarkArmorKitWordings(t *testing.T) {
	d := "the dataset holds no armor a kit adds"
	bszRun(t, "armorkit-wordings", "Offline armor kits: the recipes by skill, who makes them, the materials and the level", []mxCase{
		{q: "Which armor kit can I make at leatherworking 100?", want: []string{"Leatherworking armor kits:", "Medium Armor Kit (skill 75)", "Heavy Armor Kit (skill 125)"}, game: "Medium Armor Kit is learned at skill 75, Heavy Armor Kit at 125", src: bszKitSrc},
		{q: "What are the leatherworking armor kit recipes in order of skill?", want: []string{"Leatherworking armor kits:", "Medium Armor Kit (skill 75)", "Thick Armor Kit (skill 175)"}, game: "the kits ascend from Light at skill 1 to Thick at 175", src: bszKitSrc},
		{q: "How do I make armor kits as a leatherworker?", want: []string{"Leatherworking armor kits:", "Light Armor Kit (skill 1)"}, game: "a leatherworker learns each kit from the trainer or a recipe at the kit's skill", src: bszKitSrc, before: true},
		{q: "Can a tailor make an armor kit?", want: []string{"Leatherworking armor kits:"}, not: []string{"Tailoring armor kits:"}, game: "only Leatherworking makes armor kits", src: bszKitSrc, before: true},
		{q: "What armor kit should I use at level 40?", want: []string{"Armor kits: the game data holds each kit as an item", "no ranking of kits"}, guide: 1, game: "which kit to use is the Forever guides'; the rows give each kit's level and skill", src: bszKitSrc, data: d, before: true},
		{q: "Is the Rugged Armor Kit better than the Thick Armor Kit?", want: []string{"no ranking of kits"}, guide: 1, game: "a higher kit adds more armor (the Forever guides)", src: bszKitSrc, data: d},
		{q: "Which materials go into a Heavy Armor Kit?", want: []string{"Leatherworking recipe Heavy Armor Kit (skill 125) from 1 Fine Thread, 5 Heavy Leather"}, game: "Heavy Armor Kit: 5 Heavy Leather and 1 Fine Thread, skill 125", src: bszKitSrc},
		{q: "What level do I need to apply a Rugged Armor Kit?", want: []string{"Rugged Armor Kit (armor kit): item level 50; requires level 40"}, game: "Rugged Armor Kit: item level 50, required level 40 (the items row)", src: bszKitSrc},
	})
}

// TestOfflineBenchmarkBagCraftWordings: the bags a tailor makes by skill, how each is learned and what it takes, asked in words the earlier benchmarks did not use.
func TestOfflineBenchmarkBagCraftWordings(t *testing.T) {
	bszRun(t, "bagcraft-wordings", "Offline crafted bags: the tailoring bags by skill, how each is learned and the materials", []mxCase{
		{q: "Which tailoring bag do I make at skill 175?", want: []string{"Crafted bags, quivers and ammo pouches", "Black Silk Pack (bag, Tailoring): learned at skill 150"}, not: []string{"Mageweave Bag (bag, Tailoring)"}, game: "Black Silk Pack is learned at 150; the next bag, Red Mageweave, is learned above 175", src: bszBagSrc},
		{q: "What is the first bag a tailor can make?", want: []string{"Linen Bag (bag, Tailoring): learned at skill 5, a trainer teaches it"}, game: "the Linen Bag is learned at skill 5 from a trainer", src: bszBagSrc},
		{q: "How do I make the Mooncloth Bag?", want: []string{"Mooncloth Bag (bag, Tailoring): learned at skill 255, a recipe item teaches it"}, game: "the Mooncloth Bag is learned at 255 from a pattern", src: bszBagSrc},
		{q: "What skill do I need to make Soul Pouch?", want: []string{"Soul Pouch (soul bag, Tailoring): learned at skill 215, a recipe item teaches it"}, game: "the Soul Pouch is learned at 215 from a pattern", src: bszBagSrc},
		{q: "What does a Mageweave Bag need?", want: []string{"Tailoring recipe Mageweave Bag (skill 190) from 2 Silken Thread, 4 Bolt of Mageweave"}, game: "Mageweave Bag: learned at 190, made from Bolts of Mageweave and thread (the recipe_reagents rows)", src: bszBagSrc},
		{q: "How many slots is a Small Silk Pack?", want: []string{"Bag and bank size:", "give no slot count"}, guide: 1, game: "a bag's slot count is on the Forever Tailoring guide", src: bszBagSrc, data: "the dataset holds no bag slot count"},
		{q: "Can I make a bag with 16 slots?", want: []string{"Bag and bank size:", "give no slot count"}, guide: 1, game: "a bag's slot count is on the Forever Tailoring guide", src: bszBagSrc, data: "the dataset holds no bag slot count"},
		{q: "Which tailoring bag needs Mooncloth?", want: []string{"Mooncloth Bag (bag, Tailoring)"}, game: "the Mooncloth Bag takes Mooncloth", src: bszBagSrc},
	})
}

// TestOfflineBenchmarkGadgetWordings: the skill and materials of an engineer's gadget, the gadgets a skill reaches and the level to use one, asked in words the earlier benchmarks did not use.
func TestOfflineBenchmarkGadgetWordings(t *testing.T) {
	lvl := "the dataset's item row lists no required level for the gadget"
	bszRun(t, "gadget-wordings", "Offline engineering gadgets: the skill, the materials, the gadgets a skill reaches and the level to use one", []mxCase{
		{q: "What does the Discombobulator Ray require?", want: []string{"Engineering recipe Discombobulator Ray (skill 160) from 1 Bronze Tube, 1 Jade, 2 Silk Cloth, 3 Whirring Bronze Gizmo"}, game: "Discombobulator Ray: skill 160; Bronze Tube, Jade, Silk Cloth and Whirring Bronze Gizmos", src: bszGadgetSrc},
		{q: "What level for Goblin Land Mine?", want: []string{"Engineering recipe Goblin Land Mine (skill 195)"}, game: "Goblin Land Mine: skill 195", src: bszGadgetSrc},
		{q: "What engineering skill does the Goblin Rocket Helmet need?", want: []string{"Engineering recipe Goblin Rocket Helmet (skill 245, the data's own estimate)"}, game: "Goblin Rocket Helmet: skill 245; the data marks the skill an estimate", src: bszGadgetSrc},
		{q: "How do I make a Flash Bomb?", want: []string{"Engineering recipe Flash Bomb (skill 185) from 1 Blue Pearl, 1 Heavy Blasting Powder, 1 Silk Cloth"}, game: "Flash Bomb: skill 185", src: bszGadgetSrc},
		{q: "What skill and level does the Thorium Grenade need?", want: []string{"Engineering recipe Thorium Grenade (skill 260)"}, game: "Thorium Grenade: skill 260", src: bszGadgetSrc},
		{q: "What level can I use the Gnomish Net-o-Matic Projector?", want: []string{"Gnomish Net-o-Matic Projector: item level 42; no required level listed in the data"}, game: "the gadget has a level to use; the item row lists none", src: bszGadgetSrc, data: lvl, before: true},
		{q: "What level do I need to use the Gnomish Shrink Ray?", want: []string{"Gnomish Shrink Ray: item level 41; no required level listed in the data"}, game: "the gadget has a level to use; the item row lists none", src: bszGadgetSrc, data: lvl, before: true},
		{q: "What engineering gadget can I make at skill 100?", want: []string{"Engineering recipes (gadgets, devices, parts and explosives) learned at skill 100 or lower", "Flying Tiger Goggles (skill 100)"}, game: "the recipes learned at skill 100 or lower, the nearest first dropped last", src: bszGadgetSrc, before: true},
		{q: "Which gadget does engineering teach at skill 205?", want: []string{"learned at skill 205 or lower", "Gnomish Shrink Ray (skill 205)*"}, game: "Gnomish Shrink Ray is learned at about 205 (the data's estimate)", src: bszGadgetSrc, before: true},
	})
}

// TestOfflineBenchmarkElixirWordings: the skill and trainer of an alchemy elixir and the elixirs a skill reaches, asked in words the earlier benchmarks did not use.
func TestOfflineBenchmarkElixirWordings(t *testing.T) {
	bszRun(t, "elixir-wordings", "Offline alchemy elixirs: the skill each asks, the elixirs a skill reaches and a name that shares words with a demon's spell", []mxCase{
		{q: "What skill do I need for Elixir of Agility?", want: []string{"Alchemy recipe Elixir of Agility (skill 185) from 1 Goldthorn, 1 Leaded Vial, 1 Stranglekelp", "made with Alchemy at skill 185"}, game: "Elixir of Agility: skill 185", src: bszElixirSrc},
		{q: "At what skill do I learn Elixir of Fortitude?", want: []string{"Alchemy recipe Elixir of Fortitude (skill 150)", "made with Alchemy at skill 150"}, game: "Elixir of Fortitude: skill 150", src: bszElixirSrc},
		{q: "What skill level for the Elixir of Brute Force?", want: []string{"Alchemy recipe Elixir of Brute Force (skill 275)", "made with Alchemy at skill 275"}, game: "Elixir of Brute Force: skill 275", src: bszElixirSrc},
		{q: "What alchemy recipe gives Elixir of the Sages?", want: []string{"made with Alchemy at skill 270"}, game: "Elixir of the Sages: skill 270 in the rows (a second row, Elixir of Sages, holds 275)", src: bszElixirSrc, data: "the dataset holds two Sages rows at two skills"},
		{q: "Which elixirs can I make at alchemy skill 1?", want: []string{"Alchemy elixirs learned at skill 1 or lower", "Elixir of Minor Force (skill 1)*"}, game: "Elixir of Minor Force is the first elixir, at skill 1", src: bszElixirSrc, before: true},
		{q: "Which elixir do I learn at 200 alchemy?", want: []string{"Alchemy elixirs learned at skill 200 or lower", "Elixir of Greater Fortitude (skill 200)"}, game: "Elixir of Greater Fortitude is learned at 200", src: bszElixirSrc, before: true},
		{q: "What elixirs can an alchemist make at skill 75?", want: []string{"Alchemy elixirs learned at skill 75 or lower", "Lesser Mageblood Elixir (skill 75)"}, game: "elixirs up to skill 75", src: bszElixirSrc, before: true},
		{q: "How do I make Elixir of Detect Lesser Invisibility?", not: []string{"Warlock minions:"}, game: "an alchemy elixir: no question of a warlock's minions", src: bszElixirSrc, before: true},
		{q: "What does Elixir of Detect Lesser Invisibility need in alchemy skill?", not: []string{"Warlock minions:"}, game: "an alchemy elixir: no question of a warlock's minions", src: bszElixirSrc, before: true},
	})
}

// bszRecipe is the recipe row of a name in the recipe-learn snapshot.
func bszRecipe(t *testing.T, name string) store.Row {
	t.Helper()
	return rmRecipe(t, name)
}

var bszLearnTrainer = regexp.MustCompile(`(?:Learn it|Also: learn it) from .* for ([0-9gsc ]+)\.$`)

// TestOfflineBenchmarkCraftRecipeLearnRows: where to learn an armor kit, a bag, a gadget or an elixir and the skill it asks, from the where-to-learn answer, against the recipe, trainer and recipe item rows.
func TestOfflineBenchmarkCraftRecipeLearnRows(t *testing.T) {
	ds := rmStore()
	lv := 60
	c := character.Character{Faction: "Horde", Class: "MAGE", Level: &lv}
	var out []benchRow
	for _, tc := range []struct{ recipe, prof string }{
		{"Heavy Armor Kit", "Leatherworking"}, {"Thick Armor Kit", "Leatherworking"}, {"Medium Armor Kit", "Leatherworking"}, {"Rugged Armor Kit", "Leatherworking"},
		{"Mageweave Bag", "Tailoring"}, {"Small Silk Pack", "Tailoring"}, {"Runecloth Bag", "Tailoring"}, {"Soul Pouch", "Tailoring"},
		{"Iron Grenade", "Engineering"}, {"Mithril Frag Bomb", "Engineering"}, {"Goblin Land Mine", "Engineering"}, {"Flash Bomb", "Engineering"}, {"Gnomish Shrink Ray", "Engineering"},
		{"Elixir of Agility", "Alchemy"}, {"Elixir of Wisdom", "Alchemy"}, {"Elixir of Fortitude", "Alchemy"}, {"Elixir of the Mongoose", "Alchemy"}, {"Elixir of Brute Force", "Alchemy"},
	} {
		rec := bszRecipe(t, tc.recipe)
		skill, spell := num(rec["learn_skill"]), num(rec["spell_id"])
		est := text(rec["learn_skill_source"]) == "estimate"
		rows, _ := ds.Filter("trainer_spells", store.Range{Column: "spell_id", Min: spell, Max: spell})
		prices := map[string]bool{}
		var shown []string
		for _, r := range rows {
			if p := num(r["cost_copper"]); p > 0 && !prices[vendors.Money(p)] {
				prices[vendors.Money(p)] = true
				shown = append(shown, vendors.Money(p))
			}
		}
		res, err := learn.Find(c, ds, nil, tc.recipe)
		wantSkill := fmt.Sprintf("It needs %s %d", tc.prof, skill)
		if est {
			wantSkill = fmt.Sprintf("It needs about %s %d", tc.prof, skill)
		}
		bad, how := "", ""
		switch {
		case err != nil:
			bad = err.Error()
		case !strings.Contains(res.Text, wantSkill):
			bad = "no " + wantSkill
		case len(rows) > 0:
			named := 0
			for _, l := range strings.Split(res.Text, "\n") {
				if m := bszLearnTrainer.FindStringSubmatch(l); m != nil {
					named++
					if !prices[m[1]] {
						bad = "price " + m[1] + " is no row's price"
					}
				}
			}
			if named == 0 {
				bad = "the trainer rows name no NPC with a zone for this side, so the answer is the trainer line with no place (data)"
				if !strings.Contains(res.Text, "trainer in a city or starter zone") {
					bad = "no trainer line"
				}
			}
			how = "a trainer row for " + strings.Join(shown, " or ")
		case text(rec["learned_from"]) == "item" && !strings.Contains(res.Text, "recipe item"):
			bad = "no recipe item named"
			how = "learned from a recipe item"
		default:
			how = "no trainer row: " + text(rec["learned_from"])
		}
		q := fmt.Sprintf("Where do I learn %s and what skill does it need?", tc.recipe)
		if est && bad == "" {
			bad = "the recipe's learn skill is the dataset's own estimate (advisor says \"about\") (data)"
		}
		out = append(out, prRow(q, firstLine(res.Text), fmt.Sprintf("dataset recipes: %s skill %d; %s", tc.recipe, skill, how), bszLearnSrc, false, bad))
	}
	finish(t, "craft-recipe-learn", "Offline armor kit, bag, gadget and elixir recipes: where to learn and the skill, against the recipe and trainer rows", out)
}

var bszRank = regexp.MustCompile(`needs (\w+), level (\d+)`)

// TestOfflineBenchmarkCraftRecipeGuideRoute: the guide's recorded route steps for a kit, bag, gadget or elixir (how the recipe is learned and the rank it needs) against the where-to-learn answer.
func TestOfflineBenchmarkCraftRecipeGuideRoute(t *testing.T) {
	ds := rmStore()
	lv := 60
	c := character.Character{Faction: "Alliance", Class: "MAGE", Level: &lv}
	var out []benchRow
	for _, tc := range []struct{ prof, recipe string }{
		{"Leatherworking", "Thick Armor Kit"}, {"Tailoring", "Small Silk Pack"}, {"Engineering", "Flying Tiger Goggles"}, {"Engineering", "Iron Grenade"}, {"Engineering", "Explosive Sheep"},
		{"Engineering", "Mithril Tube"}, {"Engineering", "Unstable Trigger"}, {"Engineering", "Thorium Grenade"}, {"Alchemy", "Elixir of Wisdom"}, {"Alchemy", "Elixir of Minor Fortitude"},
		{"Alchemy", "Elixir of Fire Power"}, {"Alchemy", "Elixir of Greater Intellect"}, {"Alchemy", "Elixir of Greater Defense"},
	} {
		rows, err := bszStore().Filter("profession_routes", store.Range{Column: "profession", Min: tc.prof, Max: tc.prof})
		if err != nil {
			t.Fatal(err)
		}
		var step store.Row
		for _, r := range rows {
			if text(r["recipe_name"]) == tc.recipe {
				step = r
				break
			}
		}
		if step == nil {
			t.Fatalf("%s: no %s step in the guide route", tc.prof, tc.recipe)
		}
		rec := bszRecipe(t, tc.recipe)
		skill := num(rec["learn_skill"])
		res, err := learn.Find(c, ds, nil, tc.recipe)
		bad := ""
		kind, note := text(step["learned_from"]), text(step["notes"])
		rank := ""
		// The note is the rank the step's skill range needs: the recipe itself needs the rank only when its own learn skill is above the rank's floor.
		if m := bszRank.FindStringSubmatch(note); m != nil && skill > map[string]int64{"Journeyman": 75, "Expert": 150, "Artisan": 225}[m[1]] {
			rank = fmt.Sprintf("the %s rank, trained from character level %s", m[1], m[2])
		}
		switch {
		case err != nil:
			bad = err.Error()
		case rank != "" && !strings.Contains(res.Text, rank):
			bad = "no " + rank + " (the guide step's note)"
		case kind == "trainer" && strings.Contains(res.Text, "recipe item") && !strings.Contains(res.Text, "trainer"):
			bad = "the guide step is a trainer's, the answer a recipe item's"
		}
		if bad != "" {
			bad += fmt.Sprintf(": the recipe row learns it at skill %d (data)", skill)
		}
		q := fmt.Sprintf("What does the guide say about learning %s, and does the advisor agree?", tc.recipe)
		out = append(out, prRow(q, strings.ReplaceAll(res.Text, "\n", " "),
			fmt.Sprintf("guide step: %s from skill %d, learned from %s, note %q; recipe row learn_skill %d", tc.recipe, num(step["skill_from"]), kind, note, skill), bszRouteSrc, false, bad))
	}
	finish(t, "craft-recipe-guide-route", "Offline armor kit, bag, gadget and elixir recipes: the guide's route steps against the where-to-learn answer", out)
}
