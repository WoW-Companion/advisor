package paths_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline tailoring and leatherworking pattern, cooking recipe source, mining and herbalism node zone, and class-limited item recheck: what the advisor puts in front of the model when a player asks where a
// pattern or a recipe is bought or learned and at what skill, where the ores and herbs of a skill are found, and which class may use an item, beside the dataset's rows (recipes, recipe_items, trainer_spells,
// profession_routes, gathering_nodes, items: no browser was used) and the Forever wow-professions and leveling guides the dataset's profession_routes records (vendor names and towns, the zones of each skill band). The
// dataset holds no position for the vendors of a pattern or recipe (its vendor rows name an NPC for few of them) but its guide routes name the vendor and the town of many; it holds eight gathering nodes and the
// guide's zones for the rest; an item row holds a class limit (allowable_class_mask) and no race limit or faction flag. A difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the
// model no facts, a wrong answer or less than the dataset holds before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	pnPatternSrc = "dataset recipes (learn_skill), recipe_items (required_skill), vendor_sources, npcs; profession_routes learned_by (the Forever wow-professions guide: vendor and town)"
	pnCookSrc    = "dataset recipes (learn_skill, learned_from), recipe_items, trainer_spells; profession_routes learned_by (the Forever wow-professions Cooking guide: vendor and town)"
	pnSkillBand  = "dataset profession_routes gather steps (the Forever wow-professions Mining and Herbalism guides: skill_from, skill_to, where, materials)"
	pnNodeSrc    = "dataset gathering_nodes (name, skill_required, zone_name); profession_routes gather steps (the guides' zones and bands)"
	pnClassSrc   = "dataset items (allowable_class_mask: warrior 1, paladin 2, hunter 4, rogue 8, priest 16, shaman 64, mage 128, warlock 256, druid 1024); game: Warcraft Wiki item pages (Classes)"
	pnSideSrc    = "dataset items, recipe_items, recipes: no race or faction column (an item row has allowable_class_mask only); npcs (faction of a vendor); the Forever guides name a vendor's town"
)

var (
	pnOnce  sync.Once
	pnCache store.DataStore
)

// pnStore serves the recipe-learning snapshot's tables (recipes with their trainers and recipe items) first and the trade skills snapshot's (the guide routes and the gathering nodes) for the rest.
func pnStore() store.DataStore {
	pnOnce.Do(func() {
		pnCache = store.New(qbMix{first: store.DirSource(rmDir), then: store.DirSource(tsDir)})
	})
	return pnCache
}

type pnCase struct {
	q, side, kind, recipe string
	want, not             []string
	ref, src              string
	data                  string // set when the dataset's own gap leaves the value unanswered: the row is a data finding
	before                bool
}

// pnFacts is what the advisor gives for the question: the where-to-learn answer for a recipe (the tool the model calls), the gathering facts, the item class limit lines or the limit lines.
func pnFacts(tc pnCase) string {
	c := character.Character{Name: "Pntest", Faction: tc.side, Class: "MAGE", Level: ip(45)}
	switch tc.kind {
	case "learn":
		res, err := learn.Find(c, pnStore(), nil, tc.recipe)
		if err != nil {
			return "error: " + err.Error()
		}
		return res.Text
	case "gather":
		return ask.GatherFacts(pnStore(), tc.q)
	case "fit":
		return ask.ItemFitFacts(usabStore(), tc.q)
	}
	return ask.LimitFacts(tc.q)
}

func pnRun(t *testing.T, area, title string, cases []pnCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := pnFacts(tc)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, tc.ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- leatherworking patterns ----

// TestOfflineBenchmarkPatternSourceLeatherworking: where a leatherworking pattern is bought and the skill it needs: the guide's vendor and town where the dataset's rows name none.
func TestOfflineBenchmarkPatternSourceLeatherworking(t *testing.T) {
	pnRun(t, "pattern-leatherworking", "Offline leatherworking pattern source and skill", []pnCase{
		{q: "Where do I buy the Wicked Leather Gauntlets pattern?", side: "Horde", kind: "learn", recipe: "Wicked Leather Gauntlets", want: []string{"Werg Thickblade in Tirisfal Glades", "Leatherworking 235"}, ref: "Werg Thickblade, Tirisfal Glades (and Leonard Porter, Western Plaguelands); skill 235", src: pnPatternSrc, before: true},
		{q: "Where is the Runic Leather Headband pattern sold?", side: "Horde", kind: "learn", recipe: "Runic Leather Headband", want: []string{"Jase Farlane in Eastern Plaguelands", "Leatherworking 265"}, ref: "Jase Farlane, Eastern Plaguelands; skill 265", src: pnPatternSrc, before: true},
		{q: "Where do I learn Barbaric Leggings?", side: "Alliance", kind: "learn", recipe: "Barbaric Leggings", want: []string{"Lardan in Astranaar", "Leatherworking 145"}, ref: "Jandia, Freewind Post; Lardan, Astranaar; skill 145", src: pnPatternSrc, before: true},
		{q: "What leatherworking skill does the Dark Leather Tunic pattern need?", side: "Horde", kind: "learn", recipe: "Dark Leather Tunic", want: []string{"Leatherworking 75"}, ref: "recipe item Pattern: Dark Leather Tunic needs skill 75", src: pnPatternSrc},
		{q: "Where do I get the Dark Leather Tunic pattern?", side: "Horde", kind: "learn", recipe: "Dark Leather Tunic", want: []string{"the game data you have names no place that sells or drops it"}, not: []string{"Ask a Leatherworking trainer", "Buy the recipe from"}, ref: "a recipe item; neither the vendor rows nor the guide's routes name a seller", src: pnPatternSrc, data: "dataset names no vendor or drop for the pattern"},
		{q: "Where do I learn the Kodo Hide Bag pattern?", side: "Alliance", kind: "learn", recipe: "Kodo Hide Bag", want: []string{"the game data you have names no place that sells or drops it"}, not: []string{"Ask a Leatherworking trainer", "Buy the recipe from"}, ref: "a recipe item needing Leatherworking 35; no seller in the vendor rows or the guide's routes", src: pnPatternSrc, data: "dataset names no vendor or drop for the pattern"},
	})
}

// ---- tailoring patterns ----

// TestOfflineBenchmarkPatternSourceTailoring: where a tailoring pattern is bought or taught, its skill and its rank.
func TestOfflineBenchmarkPatternSourceTailoring(t *testing.T) {
	pnRun(t, "pattern-tailoring", "Offline tailoring pattern source, skill and rank", []pnCase{
		{q: "Who sells the Runecloth Gloves pattern?", side: "Alliance", kind: "learn", recipe: "Runecloth Gloves", want: []string{"Qia in Winterspring", "Tailoring 230"}, ref: "Qia, Winterspring; skill 230", src: pnPatternSrc, before: true},
		{q: "Where do I learn Mageweave Bag?", side: "Alliance", kind: "learn", recipe: "Mageweave Bag", want: []string{"Georgio Bolero in Stormwind City", "Tailoring 190"}, ref: "Georgio Bolero, Expert Tailoring, Stormwind City; skill 190", src: pnPatternSrc},
		{q: "Which rank do I need for Runecloth Gloves?", side: "Horde", kind: "learn", recipe: "Runecloth Gloves", want: []string{"Skill above 225 needs the Artisan rank, trained from character level 35"}, ref: "Artisan Tailoring: skill 200 to learn, character level 35; ranks above skill 225", src: pnPatternSrc},
		{q: "What tailoring skill do I need for the Red Woolen Bag pattern?", side: "Horde", kind: "learn", recipe: "Red Woolen Bag", want: []string{"Tailoring 90"}, ref: "recipe item Pattern: Red Woolen Bag needs skill 90", src: pnPatternSrc},
		{q: "Where do I get the Brightcloth Cloak pattern?", side: "Horde", kind: "learn", recipe: "Brightcloth Cloak", want: []string{"the game data you have names no place that sells or drops it"}, not: []string{"Learn it from"}, ref: "the guide route lists it as taught by a trainer (Artisan); the dataset has it as a recipe item with no seller", src: pnPatternSrc, data: "dataset and guide disagree on the source and the dataset names no seller"},
		{q: "Where do I learn Wizardweave Turban?", side: "Horde", kind: "learn", recipe: "Wizardweave Turban", want: []string{"the game data you have names no place that sells or drops it"}, not: []string{"Learn it from"}, ref: "the guide route lists it as taught by a trainer (Artisan); the dataset has it as a recipe item with no seller", src: pnPatternSrc, data: "dataset and guide disagree on the source and the dataset names no seller"},
	})
}

// ---- cooking recipes ----

// TestOfflineBenchmarkCookingRecipeSource: where a cooking recipe is bought, for the character's side, and the skill it needs.
func TestOfflineBenchmarkCookingRecipeSource(t *testing.T) {
	pnRun(t, "cooking-recipe-source", "Offline cooking recipe source and skill", []pnCase{
		{q: "Where do I buy the Longjaw Mud Snapper recipe?", side: "Horde", kind: "learn", recipe: "Longjaw Mud Snapper", want: []string{"Harn Longcast in Mulgore", "Cooking 50"}, not: []string{"Tansy Puddlefizz"}, ref: "vendors Harn Longcast (Mulgore), Killian Sanatha (Silverpine Forest), Naal Mistrunner (Thunder Bluff); skill 50", src: pnCookSrc, before: true},
		{q: "Where do I buy the Rainbow Fin Albacore recipe?", side: "Alliance", kind: "learn", recipe: "Rainbow Fin Albacore", want: []string{"Heldan Galesong in Darkshore", "Cooking 50"}, not: []string{"Zansoa", "Shankys"}, ref: "vendors for Alliance include Heldan Galesong (Darkshore) and Catherine Leland (Stormwind City); skill 50", src: pnCookSrc, before: true},
		{q: "Where do I get the Roast Raptor recipe?", side: "Horde", kind: "learn", recipe: "Roast Raptor", want: []string{"Keena in Arathi Highlands", "Cooking 175"}, ref: "vendors Keena (Arathi Highlands), Ogg'marr (Dustwallow Marsh), Nerrist (Stranglethorn Vale); skill 175", src: pnCookSrc, before: true},
		{q: "Who sells the Nightfin Soup recipe?", side: "Alliance", kind: "learn", recipe: "Nightfin Soup", want: []string{"Gikkix in Steamwheedle Port", "Cooking 250"}, ref: "Gikkix, Steamwheedle Port; skill 250", src: pnCookSrc, before: true},
		{q: "Where do I buy the Filet of Redgill recipe?", side: "Horde", kind: "learn", recipe: "Filet of Redgill", want: []string{"Kelsey Yance in Stranglethorn Vale", "Cooking 225"}, ref: "Kelsey Yance, Stranglethorn Vale; skill 225", src: pnCookSrc, before: true},
		{q: "Where do I learn Goblin Deviled Clams?", side: "Horde", kind: "learn", recipe: "Goblin Deviled Clams", want: []string{"Cook Torka in Durotar", "Cooking 125"}, ref: "a cooking trainer recipe (the guide's Expert step), skill 125; Cook Torka, Durotar", src: pnCookSrc},
	})
}

// ---- mining and herbalism zones by skill ----

// TestOfflineBenchmarkNodeZonesBySkill: where to mine or pick at a skill: the guide's step that holds the skill gives the zones, beside the nodes the table lists.
func TestOfflineBenchmarkNodeZonesBySkill(t *testing.T) {
	pnRun(t, "node-zones-by-skill", "Offline mining and herbalism zones for a skill", []pnCase{
		{q: "Where should I mine at skill 150?", kind: "gather", want: []string{"Arathi Highlands, Thousand Needles, Desolace"}, ref: "Mining 125 to 175: Arathi Highlands, Thousand Needles, Desolace (Iron, Tin, Gold)", src: pnSkillBand, before: true},
		{q: "Where should I pick herbs at skill 180?", kind: "gather", want: []string{"Stranglethorn Vale, Arathi Highlands"}, ref: "Herbalism 170 to 205: Stranglethorn Vale, Arathi Highlands", src: pnSkillBand, before: true},
		{q: "Where should I mine when my mining is 250?", kind: "gather", want: []string{"Un'Goro Crater, Blasted Lands, Felwood"}, ref: "Mining 245 to 275: Un'Goro Crater, Blasted Lands, Felwood", src: pnSkillBand, before: true},
		{q: "Which zones should I herb in at 100 herbalism?", kind: "gather", want: []string{"Silverpine Forest, Loch Modan, Darkshore"}, ref: "Herbalism 70 to 115: Silverpine Forest, Loch Modan, Darkshore", src: pnSkillBand, before: true},
		{q: "Where do I go herbing at herbalism 240?", kind: "gather", want: []string{"The Hinterlands"}, ref: "Herbalism 230 to 270: The Hinterlands", src: pnSkillBand, before: true},
		{q: "Where do I mine at mining 300?", kind: "gather", want: []string{"Un'Goro Crater, Eastern Plaguelands, Winterspring, Burning Steppes"}, ref: "Mining 275 to 300: Un'Goro Crater, Eastern Plaguelands, Winterspring, Burning Steppes", src: pnSkillBand, before: true},
	})
}

// ---- node zones by name ----

// TestOfflineBenchmarkNodeZonesByName: where an ore or herb is found: every band of the guide route that gathers it, and the zones the node table holds.
func TestOfflineBenchmarkNodeZonesByName(t *testing.T) {
	pnRun(t, "node-zones-by-name", "Offline ore and herb zones by name", []pnCase{
		{q: "Where do I find Mithril Deposits?", kind: "gather", want: []string{"The Hinterlands, Tanaris", "then at 245 to 275 in Un'Goro Crater, Blasted Lands, Felwood", "then at 275 to 300 in Un'Goro Crater, Eastern Plaguelands, Winterspring, Burning Steppes"}, ref: "Mithril Ore: Mining 175 to 245 The Hinterlands, Tanaris; 245 to 275 Un'Goro Crater, Blasted Lands, Felwood; 275 to 300 Un'Goro Crater, Eastern Plaguelands, Winterspring, Burning Steppes", src: pnSkillBand, before: true},
		{q: "Where can I find Kingsblood?", kind: "gather", want: []string{"Hillsbrad Foothills, Stonetalon Mountains, Arathi Highlands", "then at 170 to 205 in Stranglethorn Vale, Arathi Highlands", "needs Herbalism 125"}, ref: "Kingsblood: Herbalism 115 to 170 Hillsbrad Foothills, Stonetalon Mountains, Arathi Highlands; 170 to 205 Stranglethorn Vale, Arathi Highlands; needs skill 125", src: pnSkillBand, before: true},
		{q: "Where do I find Sungrass?", kind: "gather", want: []string{"The Hinterlands", "then at 270 to 300 in Felwood"}, ref: "Sungrass: Herbalism 230 to 270 The Hinterlands; 270 to 300 Felwood", src: pnSkillBand, before: true},
		{q: "Where do I find Purple Lotus?", kind: "gather", want: []string{"Tanaris, Searing Gorge", "then at 230 to 270 in The Hinterlands"}, ref: "Purple Lotus: Herbalism 205 to 230 Tanaris, Searing Gorge; 230 to 270 The Hinterlands", src: pnSkillBand, before: true},
		{q: "Where can I find Fadeleaf?", kind: "gather", want: []string{"Stranglethorn Vale, Arathi Highlands"}, ref: "Fadeleaf: Herbalism 170 to 205 Stranglethorn Vale, Arathi Highlands", src: pnSkillBand},
		{q: "Where can I find Ghost Mushrooms?", kind: "gather", want: []string{"The Hinterlands", "needs Herbalism 245"}, ref: "Ghost Mushroom: Herbalism 230 to 270 The Hinterlands; needs skill 245", src: pnSkillBand, before: true},
		{q: "Where do I find Peacebloom in Elwynn Forest?", kind: "gather", want: []string{"Peacebloom: needs Herbalism 1; found in Durotar, Mulgore, The Barrens, Westfall, Zephras Isle"}, ref: "the guide's starting zones for Peacebloom include Elwynn Forest, Dun Morogh and Teldrassil; the node table lists Durotar, Mulgore, The Barrens, Westfall", src: pnNodeSrc, data: "node table holds no Elwynn Forest, Dun Morogh or Teldrassil report for Peacebloom"},
		{q: "Where is Copper Vein in Dun Morogh?", kind: "gather", want: []string{"Copper Vein: needs Mining 1; found in Ashenvale, Durotar"}, ref: "the guide's starting zones for Copper Ore include Dun Morogh, Elwynn Forest and Teldrassil; the node table lists Ashenvale, Durotar, Hillsbrad Foothills and more", src: pnNodeSrc, data: "node table holds no Dun Morogh, Elwynn Forest or Teldrassil report for Copper Vein"},
	})
}

// ---- class-limited items ----

// TestOfflineBenchmarkClassLimitedItems: which classes may use a linked item whose row limits it to some classes.
func TestOfflineBenchmarkClassLimitedItems(t *testing.T) {
	pnRun(t, "class-limited-items", "Offline class-limited items (linked)", []pnCase{
		{q: "Which class can use [Felcloth Bag]?", kind: "fit", want: []string{"Felcloth Bag: an item whose row limits it to warlocks"}, ref: "Felcloth Bag (Tailoring): Classes: Warlock (mask 256)", src: pnClassSrc, before: true},
		{q: "Can a mage use [Soul Pouch]?", kind: "fit", want: []string{"Soul Pouch: an item whose row limits it to warlocks"}, ref: "Soul Pouch: Classes: Warlock (mask 256)", src: pnClassSrc, before: true},
		{q: "Can a rogue wear [Wolfshead Helm]?", kind: "fit", want: []string{"Wolfshead Helm: an item whose row limits it to druids", "requires level 40"}, ref: "Wolfshead Helm: Classes: Druid, required level 40", src: pnClassSrc, before: true},
		{q: "Which classes can use [Elunite Axe]?", kind: "fit", want: []string{"Elunite Axe: an item whose row limits it to warriors"}, ref: "Elunite Axe: Classes: Warrior (mask 1)", src: pnClassSrc, before: true},
		{q: "Who can wear [Girdle of Thero-shan]?", kind: "fit", want: []string{"Girdle of Thero-shan: an item whose row limits it to rogues"}, ref: "Girdle of Thero-shan: Classes: Rogue (mask 8)", src: pnClassSrc, before: true},
		{q: "Can a warrior use [Enchanted Gold Bloodrobe]?", kind: "fit", want: []string{"Enchanted Gold Bloodrobe: an item whose row limits it to warlocks"}, ref: "Enchanted Gold Bloodrobe: Classes: Warlock (mask 256)", src: pnClassSrc, before: true},
		{q: "Can a paladin use [Arcane Orb]?", kind: "fit", want: []string{"Arcane Orb: an item held in the off hand", "its row limits it to mages"}, ref: "Arcane Orb: Classes: Mage (mask 128)", src: pnClassSrc},
		{q: "Can a mage use [Runecloth Bag]?", kind: "fit", not: []string{"Runecloth Bag"}, ref: "Runecloth Bag has no class limit (mask -1): no line names a limit", src: pnClassSrc},
	})
}

// TestOfflineBenchmarkClassLimitedItemsByName: an item named in plain words is read for its class limit too.
func TestOfflineBenchmarkClassLimitedItemsByName(t *testing.T) {
	pnRun(t, "class-limited-items-plain", "Offline class-limited items (named in plain words)", []pnCase{
		{q: "Can a mage use the Felcloth Bag?", kind: "fit", want: []string{"Felcloth Bag: an item whose row limits it to warlocks"}, ref: "Felcloth Bag: Classes: Warlock (mask 256)", src: pnClassSrc, before: true},
		{q: "Which class can use the Blade of Cunning?", kind: "fit", want: []string{"Blade of Cunning: an item whose row limits it to rogues"}, ref: "Blade of Cunning: Classes: Rogue (mask 8)", src: pnClassSrc, before: true},
		{q: "Can a priest wear the Wolfshead Helm?", kind: "fit", want: []string{"Wolfshead Helm: an item whose row limits it to druids"}, ref: "Wolfshead Helm: Classes: Druid", src: pnClassSrc, before: true},
	})
}

// ---- race and faction limits of a pattern or recipe ----

// TestOfflineBenchmarkRecipeSideLimits: a race or faction limit on a pattern or recipe: the dataset holds none, and the answer says so.
func TestOfflineBenchmarkRecipeSideLimits(t *testing.T) {
	pnRun(t, "recipe-side-limits", "Offline race and faction limits of a pattern or recipe", []pnCase{
		{q: "Can a Horde player learn the Frostsaber Boots pattern?", kind: "limit", want: []string{"no race limit and no faction flag for an item, a recipe item or a recipe"}, ref: "no race or faction column on items, recipe_items or recipes", src: pnSideSrc, before: true},
		{q: "Is the Kodo Hide Bag pattern only for Horde?", kind: "limit", want: []string{"no race limit and no faction flag for an item, a recipe item or a recipe"}, ref: "no race or faction column on items, recipe_items or recipes", src: pnSideSrc, before: true},
		{q: "Can Alliance buy the Roast Raptor recipe?", kind: "limit", want: []string{"the where-to-learn answer lists only the trainers and vendors that serve the character's side"}, ref: "vendor rows carry the NPC's faction, not the recipe's", src: pnSideSrc, before: true},
		{q: "Is the Wicked Leather Gauntlets pattern faction specific?", kind: "limit", want: []string{"Race and faction limits on a recipe or pattern"}, ref: "no race or faction column on items, recipe_items or recipes", src: pnSideSrc, before: true},
		{q: "Which pattern vendors are there for a Horde tailor in Winterspring?", kind: "limit", not: []string{"Race and faction limits on a recipe or pattern"}, ref: "a question about where, not about a limit, gets no limit line", src: pnSideSrc},
	})
}
