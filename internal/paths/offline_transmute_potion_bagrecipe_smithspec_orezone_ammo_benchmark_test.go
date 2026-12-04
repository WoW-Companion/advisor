package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline alchemy transmute and potion cooldown, tailoring bag recipe, blacksmithing specialisation, mining node by zone and ammo and quiver recheck: what the advisor puts in front of the model when
// a player asks, in words the earlier benchmarks did not use, what skill a transmute needs and how long it waits, how often a potion can be drunk, what cloth a bag takes and who teaches it, how a smith or an
// alchemist specialises, which ore is found in a zone, and which ammo, quiver or pouch a hunter uses, beside the dataset's rows and the Forever guides' recorded values. The dataset holds the transmute, bag and
// quiver recipe rows with their learn skill and reagents, the Mining and Herbalism node rows it was built with (Copper, Tin, Silver and Iron veins), the wow-professions guide's gathering steps with their zones,
// the ammo items with their carry level, and no cooldown, no specialisation, no ammo vendor row and no bag slot count. No browser was used, so a guide value is checked as "the advisor states what the dataset
// or the guide rows hold, says what they lack, names no value from memory and offers the guide lookup"; a row whose value the data lacks is a data finding, marked "(data)". A row marked "before" gave the
// model a wrong line, no line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	tzTransmuteSrc = "dataset recipes and recipe_reagents (Alchemy transmute rows: learn skill, reagents, product); game: the Forever alchemy guide"
	tzCooldownSrc  = "dataset: no crafting or potion cooldown flag or length; game: a transmute waits a day, a potion shares a two minute cooldown (the Forever alchemy guide)"
	tzAlchSpecSrc  = "dataset: no specialisation row; game: Potion, Elixir and Transmutation Master are chosen at an alchemy trainer (the Forever alchemy guide)"
	tzBagSrc       = "dataset recipes, recipe_reagents and trainer_spells (Tailoring bag rows: learn skill, how it is learned, cloth and thread); game: the Forever tailoring guide"
	tzSmithSrc     = "dataset: no specialisation, branch or trainer row; game: Armorsmith, Weaponsmith and the Master Swordsmith, Axesmith and Hammersmith branches are chosen at a blacksmith trainer (the Forever blacksmithing guide)"
	tzOreSrc       = "dataset gathering_nodes (skill, zones) and the wow-professions guide's Mining steps with their zones; game: the Forever mining guide"
	tzAmmoSrc      = "dataset items (ammo class 6: carry level) and the quiver and ammo pouch rows; game: a bow or crossbow fires arrows, a gun bullets, and only a hunter, rogue or warrior fires ammo (the Forever hunter guide)"

	tzCooldownLine = "Crafting cooldowns: the game data holds no crafting cooldown"
	tzPotionLine   = "Potions, elixirs and flasks: the game data holds no potion cooldown"
	tzSpecLine     = "Profession specializations: the game data holds no specialization"
	tzNodeHead     = "Gathering nodes (the skill each needs and where it is found, from the game data; answer from these):"
	tzNotInData    = "Not in the data:"
	tzBagHead      = "Crafted bags, quivers and ammo pouches (from the recipe rows"
	tzUsesHead     = "Crafting uses (what each material named is a reagent of"
	tzAmmoHead     = "Ammunition (items class 6"
	tzQuiverHead   = "Quivers, ammo pouches and class bags:"
	tzSlotsLine    = "Bag and bank size: the game data holds no bag slot count"
)

// tzFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, for the character that puts it.
// A question about a recipe or an item row also runs the recipe skill, material use and item tooltip lines (about 200 ms a question, shared by every question of the earlier benchmarks); the questions about a cooldown,
// a specialisation or a node ask for none of them and run light, without those three.
func tzFacts(c mrcCase, light bool) string {
	ds := pcbStore()
	side, class, lv := c.side, c.class, c.level
	if side == "" {
		side = "Alliance"
	}
	if class == "" {
		class = "MAGE"
	}
	if lv == 0 {
		lv = 40
	}
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	q := c.q
	var parts []string
	add := func(f string) {
		if f != "" {
			parts = append(parts, f)
		}
	}
	add(ask.WeaponFacts(ch, ds, q))
	if !light {
		add(ask.ItemTooltipFacts(ds, q))
	}
	add(ask.ItemSlotFacts(ds, q))
	add(ask.KitBagFacts(ds, q))
	add(ask.CraftedBagFacts(ds, q))
	add(ask.GatherFacts(ds, q))
	if !light {
		add(ask.RecipeSkillFacts(ds, q))
	}
	add(ask.SkillColorFacts(ds, q))
	if !light {
		add(ask.MaterialUseFacts(ds, q))
	}
	for _, f := range []string{ask.LongestColourFacts(ds, q), ask.CraftSellFacts(ch, ds, q), ask.ProfessionPairingFacts(ch, ds, q), ask.ProfessionToolFacts(ds, q),
		ask.ConsumableFacts(ds, q), ask.NamedTrainerFacts(ds, q), ask.ProfessionQuestFacts(ds, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q), ask.TrainerWhereFacts(ch, q),
		ask.ProfessionTrainerFacts(ch, ds, q), ask.ProfessionRankFacts(ch, ds, q), ask.ProfessionSlotFacts(ds, q), ask.ProficiencyFacts(ch, ds, q), ask.ItemFitFacts(ds, q), ask.AmmoBagFacts(ds, q),
		ask.AmmoFacts(ch, ds, q)} {
		add(f)
	}
	return strings.Join(parts, "\n")
}

// tzRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func tzRun(t *testing.T, area, title string, light bool, cases []mrcCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := tzFacts(tc, light)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else {
				got = mrcAround(facts, w) // the last marker is the most specific
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = mrcAround(facts, n)
			}
		}
		if g := pcbGuide(tc.q); bad == "" && tc.guide != g {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkTransmuteSkill: the skill a transmute is learned at and what it makes from what, asked by the metals, by the skill and by where it is learned; a transmute's metals are no ore node.
func TestOfflineBenchmarkTransmuteSkill(t *testing.T) {
	tm := func(q, want, ref string, guide bool, not ...string) mrcCase {
		return mrcCase{q: q, want: []string{tzUsesHead, want}, not: not, guide: guide, ref: ref, src: tzTransmuteSrc}
	}
	cases := []mrcCase{
		tm("What skill do I need to transmute Iron to Gold?", "Transmute: Iron to Gold: Alchemy recipe (skill 225); it makes Gold Bar from 1 Iron Bar", "dataset recipe: Transmute: Iron to Gold, Alchemy 225, 1 Iron Bar to Gold Bar (game: the same)", false, tzNodeHead),
		tm("Can I transmute Mithril to Truesilver and at what alchemy level?", "Transmute: Mithril to Truesilver: Alchemy recipe (skill 225); it makes Truesilver Bar from 1 Mithril Bar", "dataset recipe: Transmute: Mithril to Truesilver, Alchemy 225, 1 Mithril Bar to Truesilver Bar", false, tzNodeHead),
		tm("What is the alchemy skill for transmuting arcanite?", "Transmute: Arcanite: Alchemy recipe (skill 275); it makes Arcanite Bar from 1 Arcane Crystal, 1 Thorium Bar", "dataset recipe: Transmute: Arcanite, Alchemy 275, 1 Arcane Crystal and 1 Thorium Bar (game: the same)", false),
		tm("At what skill do I get Transmute: Earth to Water?", "Transmute: Earth to Water: Alchemy recipe (skill 275); it makes Essence of Water from 1 Essence of Earth", "dataset recipe: Transmute: Earth to Water, Alchemy 275, 1 Essence of Earth", false),
		tm("Can I transmute Undeath to Water at skill 250?", "Transmute: Undeath to Water: Alchemy recipe (skill 275); it makes Essence of Water from 1 Essence of Undeath", "dataset recipe: Transmute: Undeath to Water, Alchemy 275: skill 250 is below it", false),
		tm("What do I need to transmute Arcanite?", "it makes Arcanite Bar from 1 Arcane Crystal, 1 Thorium Bar", "dataset recipe_reagents: 1 Arcane Crystal, 1 Thorium Bar (game: the same)", false),
		tm("Which alchemy transmutes need 275 skill?", "Transmute: Arcanite (skill 275)", "dataset recipes: the eight Alchemy transmutes at skill 275 and the two at 225", false),
		{q: "Where do I learn Transmute: Iron to Gold?", want: nil, not: []string{tzNodeHead, "Iron Deposit"}, guide: true, ref: "the question names a recipe whose metals are no ore node: no gathering line (the recipe's trainer or book is the guide's)", src: tzTransmuteSrc, before: true},
		{q: "Where can I learn to transmute iron into gold?", want: nil, not: []string{tzNodeHead, "Gold Ore"}, guide: true, ref: "the question names a transmute whose metals are no ore node: no gathering line", src: tzTransmuteSrc, before: true},
	}
	tzRun(t, "advice-alchemy-transmute-skill", "Offline alchemy transmutes: the learn skill and reagents of each recipe, and no ore node for a transmute's metals", false, cases)
}

// TestOfflineBenchmarkTransmutePotionCooldown: how long a transmute waits, whether transmutes share a cooldown, and how soon a potion can be drunk again: the dataset holds no cooldown, so each row is a data
// finding and the line gives no length.
func TestOfflineBenchmarkTransmutePotionCooldown(t *testing.T) {
	cd := func(q, head, game string, before bool) mrcCase {
		return mrcCase{q: q, want: []string{head}, not: []string{"1 day", "24 hours", "2 minutes", "120 seconds", "two minutes"}, guide: true, ref: "no cooldown row; game " + game, src: tzCooldownSrc, before: before,
			data: "the data holds no cooldown length; the game's is " + game}
	}
	cases := []mrcCase{
		cd("How long is the cooldown on Transmute Arcanite?", tzCooldownLine, "1 day (any transmute)", false),
		cd("Do all transmutes share a cooldown?", tzCooldownLine, "1 day, not shared by recipe (a transmute)", false),
		cd("Can I transmute twice a day?", tzCooldownLine, "1 day (a transmute)", false),
		cd("How many hours until my transmute is ready again?", tzCooldownLine, "1 day (a transmute)", false),
		cd("Does Transmutation Master reduce the transmute cooldown?", tzCooldownLine, "1 day (a transmute)", false),
		cd("When is the potion cooldown reset after using a Mana Potion in combat?", tzPotionLine, "2 minutes (potions)", false),
		cd("Can I chain drink healing potions or is there a shared potion cooldown?", tzPotionLine, "2 minutes (potions)", false),
		cd("How long is the cooldown between potions?", tzPotionLine, "2 minutes (potions)", false),
		cd("What is the cooldown on a Major Healing Potion?", tzPotionLine, "2 minutes (potions)", false),
		cd("How many potions can I drink in one fight?", tzPotionLine, "one potion each two minutes (potions)", true),
	}
	tzRun(t, "advice-transmute-potion-cooldown", "Offline transmute and potion cooldowns: no length from memory; the data lacks it", true, cases)
}

// TestOfflineBenchmarkAlchemySpecialisation: how an alchemist picks Potion, Elixir or Transmutation Master: the line says the data holds no specialisation and gives no benefit or requirement.
func TestOfflineBenchmarkAlchemySpecialisation(t *testing.T) {
	sp := func(q string, before bool) mrcCase {
		return mrcCase{q: q, want: []string{tzSpecLine}, guide: true, ref: "the dataset holds no specialisation row: say so, name no benefit or requirement, offer the guide", src: tzAlchSpecSrc, before: before}
	}
	cases := []mrcCase{
		sp("Which alchemy specialization makes transmutes better?", false),
		sp("What level for Potion Master?", false),
		sp("What are the alchemy specializations?", false),
		sp("How do I become a Master of Elixirs?", true),
		sp("Where do I learn Master of Transmutation?", true),
		sp("What do I need for the alchemy specialization quest?", false),
	}
	tzRun(t, "advice-alchemy-specialisation", "Offline alchemy specialisations: the data holds none, said without a requirement", true, cases)
}

// TestOfflineBenchmarkTailoringBagRecipe: the skill a bag is learned at, who teaches it and the cloth, thread and dye it takes, from the recipe rows.
func TestOfflineBenchmarkTailoringBagRecipe(t *testing.T) {
	bag := func(q string, guide bool, ref string, want ...string) mrcCase {
		return mrcCase{q: q, want: want, guide: guide, ref: ref, src: tzBagSrc}
	}
	cases := []mrcCase{
		bag("How do I make a Mooncloth Bag?", false, "dataset recipe: Mooncloth Bag, Tailoring 255, a recipe item; 1 Mooncloth, 1 Rune Thread, 10 Viridian Dye, 2 Magenta Dye, 4 Bolt of Runecloth, 4 Cerulean Dye",
			"Mooncloth Bag (bag, Tailoring): learned at skill 255, a recipe item teaches it", "from 1 Mooncloth, 1 Rune Thread, 10 Viridian Dye, 2 Magenta Dye, 4 Bolt of Runecloth, 4 Cerulean Dye"),
		bag("How much Runecloth do I need for a Runecloth Bag?", false, "dataset recipe: Runecloth Bag, Tailoring 215; 5 Bolt of Runecloth, 1 Rune Thread, 2 Cerulean Dye, 2 Rugged Leather, 4 Magenta Dye",
			"from 1 Rune Thread, 2 Cerulean Dye, 2 Rugged Leather, 4 Magenta Dye, 5 Bolt of Runecloth"),
		bag("What tailoring skill do I need for a Mageweave Bag?", false, "dataset recipe: Mageweave Bag, Tailoring 190, a trainer; 4 Bolt of Mageweave, 2 Silken Thread",
			"Mageweave Bag (bag, Tailoring): learned at skill 190, a trainer teaches it", "from 2 Silken Thread, 4 Bolt of Mageweave"),
		bag("How much cloth do I need for a Small Silk Pack?", false, "dataset recipe: Small Silk Pack, Tailoring 125; 3 Bolt of Silk Cloth, 2 Heavy Leather, 3 Fine Thread", "from 2 Heavy Leather, 3 Bolt of Silk Cloth, 3 Fine Thread"),
		bag("How many cloth bolts do I need for a Bottomless Bag?", true, "dataset recipe: Bottomless Bag, Tailoring 300; 8 Bolt of Runecloth, 12 Mooncloth", "Tailoring recipe (skill 300) from 12 Mooncloth", "8 Bolt of Runecloth"),
		bag("What is the recipe for the Big Bag of Enchantment?", true, "dataset recipe: Big Bag of Enchantment, Tailoring 255; 6 Bolt of Runecloth, 4 Enchanted Leather, 4 Ironweb Spider Silk, 4 Large Brilliant Shard",
			"Big Bag of Enchantment (enchanting bag, Tailoring): learned at skill 255", "from 4 Enchanted Leather, 4 Ironweb Spider Silk, 4 Large Brilliant Shard, 6 Bolt of Runecloth"),
		bag("Does the Red Mageweave Bag need skill 175 or 185?", false, "dataset recipe: Red Mageweave Bag, Tailoring about 180 (the data's own estimate): neither 175 nor 185", "skill 180, the data's own estimate"),
		bag("What is the first bag tailors can craft?", false, "dataset recipes: Linen Bag, Tailoring 5, a trainer, the first bag in skill order", "Linen Bag (bag, Tailoring): learned at skill 5, a trainer teaches it"),
		bag("What is the highest skill tailors get for bag recipes?", true, "dataset recipes: Bottomless Bag and Leather-Reinforced Runecloth Bag, Tailoring 300", "Leather-Reinforced Runecloth Bag (bag, Tailoring): learned at skill 300"),
		{q: "Who teaches Mageweave Bag?", want: []string{tzBagHead, "Mageweave Bag (bag, Tailoring): learned at skill 190, a trainer teaches it"}, ref: "dataset trainer_spells: a trainer teaches Mageweave Bag at skill 190", src: tzBagSrc, before: true},
		{q: "Can tailors make a bag bigger than 14 slots?", want: []string{tzSlotsLine}, guide: true, ref: "the dataset holds no bag slot count: say so, give none", src: tzBagSrc,
			data: "the data holds no bag slot count; the game's is 16 for the Bottomless Bag, 18 for the Core Felcloth Bag"},
	}
	tzRun(t, "advice-tailoring-bag-recipe", "Offline tailoring bags: learn skill, teacher and reagents from the recipe rows, and no slot count from memory", false, cases)
}

// TestOfflineBenchmarkBlacksmithSpecialisation: how a smith picks Armorsmith, Weaponsmith and a weapon branch: the line says the data holds no specialisation, names no requirement and offers the guide.
func TestOfflineBenchmarkBlacksmithSpecialisation(t *testing.T) {
	sp := func(q string, data string) mrcCase {
		return mrcCase{q: q, side: "Alliance", class: "WARRIOR", want: []string{tzSpecLine}, guide: true, ref: "the dataset holds no specialisation row: say so, name no skill, level or recipe list, offer the guide", src: tzSmithSrc, data: data}
	}
	need := "the data holds no specialisation requirement; the guide's Armorsmith and Weaponsmith steps hold the skill and level"
	cases := []mrcCase{
		sp("At what skill can I choose Weaponsmith?", need),
		sp("At what character level can I choose Armorsmith?", need),
		sp("Can an Armorsmith make weapons?", ""),
		sp("Can I switch from Armorsmith to Weaponsmith?", ""),
		sp("Where do I learn Master Axesmith?", ""),
		sp("Can I learn both Swordsmith and Axesmith?", ""),
		sp("Do I need to be Armorsmith for Enchanted Thorium?", ""),
		sp("Can I unlearn Armorsmith?", ""),
		sp("Is there a quest to become a Master Hammersmith?", ""),
		sp("Which blacksmiths train specializations in Ironforge?", ""),
	}
	tzRun(t, "advice-blacksmith-specialisation", "Offline blacksmithing specialisations: the data holds none, said without a requirement or a recipe list", true, cases)
}

// TestOfflineBenchmarkMiningNodeByZone: which ore a zone holds and which zone holds an ore, from the node table's zones, the guide's Mining steps and the skill a question states.
func TestOfflineBenchmarkMiningNodeByZone(t *testing.T) {
	zone := func(q, ref string, guide, before bool, want ...string) mrcCase {
		return mrcCase{q: q, side: "Horde", class: "HUNTER", want: append([]string{tzNodeHead}, want...), not: []string{tzNotInData}, guide: guide, ref: ref, src: tzOreSrc, before: before}
	}
	cases := []mrcCase{
		zone("Where is Copper in Durotar?", "dataset gather node: Copper Vein, Mining 1, found in Durotar (game: the same)", true, true, "In Durotar the node table lists Copper Vein (needs Mining 1)"),
		zone("Where is tin ore in the Barrens?", "dataset gather node: Tin Vein, Mining 65, found in The Barrens (game: the same)", true, true, "Tin Vein: needs Mining 65", "In The Barrens the node table lists Copper Vein (needs Mining 1), Tin Vein (needs Mining 65), Silver Vein (needs Mining 75)"),
		zone("Which ore is in Tanaris?", "the node table lists no ore in Tanaris; the guide's Mining 175 to 245 step gathers Mithril Ore and Truesilver Ore there (game: the same)", true, true,
			"In Tanaris the node table lists no Mining node; the wow-professions guide gathers there at Mining 175 to 245 (Mithril Ore, Truesilver Ore)"),
		zone("What ore is in The Hinterlands?", "the node table lists no ore in The Hinterlands; the guide's Mining 175 to 245 step gathers Mithril Ore and Truesilver Ore there (game: the same)", true, true,
			"In The Hinterlands the node table lists no Mining node; the wow-professions guide gathers there at Mining 175 to 245 (Mithril Ore, Truesilver Ore)"),
		zone("Is there Iron in Hillsbrad?", "dataset gather node: Iron Deposit, Mining 125, found in Hillsbrad Foothills (game: the same)", true, true, "Iron Deposit: needs Mining 125", "Iron Deposit (needs Mining 125)"),
		zone("Where do I mine in Hillsbrad Foothills?", "dataset gather nodes in Hillsbrad Foothills: Copper, Tin, Silver and Iron (game: the same)", true, true, "In Hillsbrad Foothills the node table lists Copper Vein (needs Mining 1), Tin Vein (needs Mining 65), Silver Vein (needs Mining 75), Iron Deposit (needs Mining 125)"),
		zone("Is Silver Vein in Duskwood?", "dataset gather node: Silver Vein, Mining 75, found in Hillsbrad Foothills, Silverpine Forest, Stonetalon Mountains, The Barrens, Thousand Needles: no Duskwood", true, true, "Silver Vein: needs Mining 75; found in Hillsbrad Foothills, Silverpine Forest, Stonetalon Mountains, The Barrens, Thousand Needles"),
		zone("Best mining zone at 200 skill?", "dataset gather nodes up to Mining 200; the guide's Mining 175 to 245 step: The Hinterlands, Tanaris", true, true, "At Mining 200: can gather Copper Vein, Tin Vein, Silver Vein, Iron Deposit.", "At Mining 200 the wow-professions guide gathers in The Hinterlands, Tanaris"),
		zone("Where is the best ore at 125?", "dataset gather nodes up to Mining 125; the guide's Mining 125 to 175 step: Arathi Highlands, Thousand Needles, Desolace", true, true, "At Mining 125: can gather Copper Vein, Tin Vein, Silver Vein, Iron Deposit.", "At Mining 125 the wow-professions guide gathers in Arathi Highlands, Thousand Needles, Desolace"),
		zone("Where can I find Copper Veins at level 5?", "dataset gather node: Copper Vein, Mining 1 (game: the same)", true, false, "Copper Vein: needs Mining 1"),
		{q: "What mining skill does Truesilver Vein need?", side: "Horde", want: []string{tzNodeHead, "Truesilver Ore: the node table has no row for it", "Mining 175 to 245 in The Hinterlands, Tanaris"}, not: []string{tzNotInData}, guide: true,
			ref: "guide step: Truesilver Ore at Mining 175 to 245 (game: Truesilver Vein needs 230)", src: tzOreSrc, data: "no node row and no skill in the guide's note; the game's is 230"},
		{q: "Which zone has Gold Vein at skill 155?", side: "Horde", want: []string{tzNodeHead, "Gold Ore: the node table has no row for it", "At Mining 155: can gather Copper Vein, Tin Vein, Silver Vein, Iron Deposit."}, not: []string{tzNotInData}, guide: true,
			ref: "guide step: Gold Ore at Mining 125 to 175 (game: Gold Vein needs 155)", src: tzOreSrc, data: "no node row and no skill in the guide's note; the game's is 155"},
		{q: "Where do I mine Thorium in Un'Goro Crater?", side: "Horde", want: []string{tzNodeHead, "Thorium Ore: the node table has no row for it", "Un'Goro Crater"}, not: []string{tzNotInData}, guide: true,
			ref: "guide step: Thorium Ore at Mining 245 to 275 in Un'Goro Crater (game: Thorium Vein needs 230)", src: tzOreSrc, data: "no node row and no skill in the guide's note; the game's is 230"},
	}
	tzRun(t, "advice-mining-node-by-zone", "Offline mining nodes by zone: the node table's zones, the guide's steps and the skill a question states", true, cases)
}

// TestOfflineBenchmarkAmmoCarryLevelQuiverRecipes: which ammo a hunter fires and from what level, which class fires any, which quiver or pouch a leatherworker makes and at what skill; the dataset holds no ammo vendor, damage or slot count.
func TestOfflineBenchmarkAmmoCarryLevelQuiverRecipes(t *testing.T) {
	ammo := func(q, class string, guide bool, ref string, want ...string) mrcCase {
		return mrcCase{q: q, side: "Horde", class: class, level: 40, want: want, guide: guide, ref: ref, src: tzAmmoSrc}
	}
	cases := []mrcCase{
		ammo("What is the best arrow for a level 40 hunter?", "HUNTER", false, "dataset items: Explosive Arrow needs level 37, the highest arrow at or below 40 (the data lists three arrows)",
			tzAmmoHead, "The highest arrows the data lists at level 40: Explosive Arrow (needs level 37)."),
		ammo("What is the best ammo at level 60?", "HUNTER", false, "dataset items: Swiftfeather Arrow and Swiftstrike Shot need level 60",
			"The highest arrows the data lists at level 60: Swiftfeather Arrow (needs level 60).", "The highest bullets the data lists at level 60: Swiftstrike Shot (needs level 60)."),
		ammo("Do hunters use arrows with guns?", "HUNTER", true, "game: a gun fires bullets, a bow or crossbow arrows", "a bow or crossbow fires arrows, a gun fires bullets"),
		ammo("Does a mage need ammo for a wand?", "MAGE", false, "game: a wand needs none", "a thrown weapon and a wand need none"),
		ammo("Which class uses ammo?", "HUNTER", false, "game: a hunter, rogue or warrior with a bow, crossbow or gun", "only a hunter, rogue or warrior fires ammo"),
		ammo("Should a warrior buy ammo?", "WARRIOR", false, "game: a warrior with a bow, crossbow or gun fires ammo", "only a hunter, rogue or warrior fires ammo"),
		ammo("Can a warrior use a quiver?", "WARRIOR", false, "dataset items: a quiver holds arrows; no class limit on any of the six", tzQuiverHead, "0 of the 6 quivers and pouches in the data carry a class limit"),
		ammo("Can a hunter put bullets in a quiver?", "HUNTER", false, "game: a quiver holds only arrows, an ammo pouch only bullets", "a quiver (container subclass 2) holds arrows and an ammo pouch (subclass 3) holds bullets"),
		ammo("Which quivers can leatherworkers make?", "HUNTER", false, "dataset recipes: Light Leather Quiver 25, Heavy Quiver 125, Quickdraw Quiver 200 (Leatherworking)",
			"Light Leather Quiver (quiver, Leatherworking): learned at skill 25, a trainer teaches it", "Heavy Quiver (quiver, Leatherworking): learned at skill 125, a trainer teaches it; needs level 30 to carry",
			"Quickdraw Quiver (quiver, Leatherworking): learned at skill 200, a trainer teaches it; needs level 40 to carry"),
		ammo("Which leatherworking skill makes the Heavy Quiver?", "HUNTER", false, "dataset recipe: Heavy Quiver, Leatherworking 125; 8 Heavy Leather, 2 Fine Thread",
			"Heavy Quiver (quiver, Leatherworking): learned at skill 125", "from 2 Fine Thread, 8 Heavy Leather"),
		ammo("Is the Quickdraw Quiver craftable?", "HUNTER", false, "dataset recipe: Quickdraw Quiver, Leatherworking 200, needs level 40 to carry", "Quickdraw Quiver (quiver, Leatherworking): learned at skill 200"),
		{q: "Where do I buy arrows in Orgrimmar?", side: "Horde", class: "HUNTER", level: 40, want: []string{tzAmmoHead, "The data holds no ammo damage, bonus, stack size or vendor of its own"}, guide: true,
			ref: "the dataset holds no ammo vendor row: say so, name no vendor", src: tzAmmoSrc, data: "the data holds no vendor offer row for any arrow or bullet; the game's ammo vendors of each capital sell them"},
		{q: "How many slots does a Light Quiver have?", side: "Horde", class: "HUNTER", level: 40, want: []string{tzSlotsLine}, guide: true, ref: "the dataset holds no quiver slot count: say so, give none", src: tzAmmoSrc,
			data: "the data holds no quiver slot count; the game's is 6 for the Light Quiver"},
	}
	tzRun(t, "advice-ammo-quiver", "Offline ammo, quivers and ammo pouches: the carry level of each ammo, the class rule, the leatherworking recipes, and no vendor or slot count from memory", false, cases)
}
