package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline first aid bandage, fishing, food and water, potion, bag upgrade and resistance gear recheck: what the advisor puts in front of the model when a player asks, in wordings the earlier benchmarks did not
// use, which bandage a First Aid skill makes, where to fish at a fishing skill, which food, water and potion tier suits a character level, when a bigger bag is worth buying and where it comes from, and which
// resistance gear a dungeon or boss calls for, beside the dataset's rows (recipes with their learn, yellow and grey skills; profession_tiers and profession_routes from the wow-professions Forever guides; items of
// class 0 subclass 1 potions and subclass 5 food and drink with required_level, buy_price and vendor_sources; class_spells Conjure Water and Conjure Food ranks; containers and their recipes; armor with resistance
// stats) and the values the Forever guides and the Warcraft Wiki record, with no network and no browser. The dataset holds no bandage heal, no fishing skill per zone, no food or potion amount, no bag slot count and
// no resistance a fight asks for, so such a row is a data finding, marked "(data)". A row marked "before" gave the model a wrong line or none before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	fqAidSrc    = "dataset recipes (First Aid: learn_skill, learn_skill_source, yellow_skill, grey_skill) and profession_tiers (rank skill, character level, trainer, book or quest); game: the wow-professions Forever First Aid guide"
	fqFishSrc   = "dataset profession_routes (Fishing steps: skill_from, skill_to, where, notes), profession_tiers (rank skill, character level, trainer) and fishing_catches; game: the wow-professions Forever Fishing guide"
	fqFoodSrc   = "dataset items (class 0 subclass 5 food and drink: required_level, buy_price, vendor_sources), class_spells (Conjure Water and Conjure Food: rank, level); game: Warcraft Wiki Food and Drink, Conjure Water"
	fqPotSrc    = "dataset items (class 0 subclass 1 potions: required_level, buy_price); game: Warcraft Wiki Healing Potion and Mana Potion (Minor, Lesser, plain, Greater, Superior and Major tiers)"
	fqBagSrc    = "dataset items (class 1 containers: name, item level, buy_price), recipes (Tailoring bags: learn_skill), vendor_sources; no slot count; game: Warcraft Wiki Container, the Forever Tailoring guide"
	fqResistSrc = "dataset items (class 4 armor: stat types 51 to 56 with an amount, slot, required level, class mask), recipes (protection potions), instance_bosses; no fight's resistance; game: the Forever raid and dungeon guides"
)

// fqCase is one question put by a character of the side, class and level.
type fqCase struct {
	q, side, class string
	level          int
	want, not      []string
	guide          bool
	ref, src       string
	data           string // set when the dataset's own gap or error leaves the game's value unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker, carried a wrong one or the guide lookup was off
}

// fqFacts is every facts line the advisor adds for the question, in the order the ask path adds them.
func fqFacts(q string, c character.Character) string {
	ts, rz := tsStore(), rzStoreOnce()
	var parts []string
	for _, f := range []string{
		ask.ItemTooltipFacts(ts, q), ask.ItemTooltipFacts(rz, q), ask.CraftedBagFacts(ts, q), ask.GatherFacts(compStore(), q), ask.RecipeSkillFacts(ts, q), ask.SkillColorFacts(ts, q), ask.MaterialUseFacts(ts, q),
		ask.ProfessionToolFacts(ts, q), ask.ConsumableFacts(rz, q), ask.ConsumableTierFacts(c, rz, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.ProfessionTrainerFacts(c, ts, q), ask.ProfessionRankFacts(c, ts, q),
		ask.SpellFacts(c, rz, q), ask.ResistanceGearFacts(c, rz, q), ask.ResistanceTopicFacts(rz, q),
	} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// fqRun checks each question's facts for the markers, the unwanted markers and the guide lookup, and sets the line they came from beside the reference.
func fqRun(t *testing.T, area, title string, cases []fqCase) {
	t.Helper()
	fqRunWith(t, area, title, cases, fqFacts)
}

// fqRunWith is fqRun with the facts the ask path adds put together by build.
func fqRunWith(t *testing.T, area, title string, cases []fqCase, build func(string, character.Character) string) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		side, class, lv := tc.side, tc.class, tc.level
		if side == "" {
			side = "Horde"
		}
		if class == "" {
			class = "MAGE"
		}
		if lv == 0 {
			lv = 40
		}
		facts := build(tc.q, character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv})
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
		if g := ask.GuideLookup(tc.q); bad == "" && tc.guide != g {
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

// TestOfflineBenchmarkFirstAidBandageTierWordings: which bandage a First Aid skill makes, when a bandage opens, which rank and character level First Aid asks, and when a bandage stops giving skill: the recipe rows' learn,
// yellow and grey skills (a learn skill the dataset only estimates is no proof a bandage is open: Heavy Mageweave, Runecloth and Heavy Runecloth are learned at 240, 260 and 290 in the guide, the rows say 200, 200 and 230).
func TestOfflineBenchmarkFirstAidBandageTierWordings(t *testing.T) {
	ladder := "First Aid bandages (from the recipe rows"
	heal := "game: a bandage's heal amount is in the Forever first aid guide; the recipe rows hold none"
	fqRun(t, "firstaid-bandage-tier-wordings", "Offline first aid: which bandage a skill makes, when a rank opens, and when a bandage turns grey", []fqCase{
		{q: "I'm at 230 first aid, which bandage should I make?", want: []string{ladder, "the highest is Mageweave Bandage"}, not: []string{"the highest is Heavy Runecloth Bandage"}, before: true, src: fqAidSrc,
			ref: "guide: Mageweave Bandage is learned at 210, Heavy Mageweave at 240 (yellow 240): at 230 the highest open bandage is Mageweave Bandage"},
		{q: "What bandage should I be making at first aid 275?", want: []string{ladder, "the highest is Runecloth Bandage"}, not: []string{"the highest is Heavy Runecloth Bandage"}, before: true, src: fqAidSrc,
			ref: "guide: Runecloth Bandage is learned at 260, Heavy Runecloth at 290: at 275 the highest open bandage is Runecloth Bandage"},
		{q: "What bandage can I make with first aid 100?", want: []string{ladder, "the highest is Wool Bandage"}, src: fqAidSrc, ref: "recipes: Wool Bandage is learned at 80 (yellow 80, grey 150), Heavy Wool Bandage at 115"},
		{q: "When can I start making Heavy Silk Bandages?", want: []string{"Heavy Silk Bandage (First Aid): It needs First Aid 180", "Expert rank, trained from character level 20"}, src: fqAidSrc,
			ref: "recipes: Heavy Silk Bandage is learned at 180 from a manual; the Expert rank asks character level 20"},
		{q: "What first aid skill does Heavy Wool Bandage need?", want: []string{"Heavy Wool Bandage (First Aid): It needs First Aid 115", "Journeyman rank, trained from character level 10"}, src: fqAidSrc,
			ref: "recipes: Heavy Wool Bandage is learned at 115, a Journeyman recipe"},
		{q: "Where does an Alliance player learn Journeyman First Aid?", want: []string{"Journeyman: a First Aid trainer teaches it, the dataset names none"}, guide: true, src: fqAidSrc,
			ref: "dataset profession_tiers: Journeyman First Aid holds no trainer name; game: a First Aid trainer in each Alliance city teaches it", data: "game: the guide names the Journeyman First Aid trainer; the profession_tiers row names none"},
		{q: "At what character level can I train Artisan First Aid?", want: []string{"Artisan First Aid: needs First Aid skill 225 and character level 35", "Triage quest"}, src: fqAidSrc,
			ref: "dataset profession_tiers: Artisan First Aid needs skill 225 and character level 35, gained by the Triage quest"},
		{q: "Does Linen Bandage still give skill-ups at 80 first aid?", want: []string{"At skill 80 it is grey (no skill-up)"}, src: fqAidSrc, ref: "recipes: Linen Bandage is yellow 30, grey 60, so grey at 80"},
		{q: "At what skill does Silk Bandage turn green?", want: []string{"green 180 to 209"}, src: fqAidSrc, ref: "recipes: Silk Bandage is yellow 150, grey 210, so green from 180"},
		{q: "How much does a Silk Bandage heal?", want: []string{"First Aid bandages:", "no heal amount"}, guide: true, src: fqAidSrc, ref: "recipes: no heal amount", data: heal},
	})
}

// TestOfflineBenchmarkFishingSkillSpotWordings: where to fish at a fishing skill, what a rank asks and how high a rank goes, asked by the skill, the zone or the rank: the Fishing steps of the guide's route and the rank
// rows; the skill a zone asks is no row of the dataset.
func TestOfflineBenchmarkFishingSkillSpotWordings(t *testing.T) {
	fqRun(t, "fishing-skill-spot-wordings", "Offline fishing: where to fish at a skill, and what a rank asks", []fqCase{
		{q: "Where's a good spot to fish at skill 120?", want: []string{"Fishing 75 to 150 in Darnassus, Stormwind City, Orgrimmar, Undercity, Thunder Bluff", "The Barrens, Darkshore, Ironforge, Loch Modan, Silverpine Forest, Westfall"}, guide: true, src: fqFishSrc,
			ref: "dataset Fishing step 75 to 150: a capital city, or The Barrens, Darkshore, Ironforge, Loch Modan, Silverpine Forest, Westfall"},
		{q: "Where should I be fishing between 225 and 300?", want: []string{"Fishing 225 to 300 in Felwood, Feralas, The Hinterlands, Tanaris, Un'Goro Crater, Western Plaguelands"}, guide: true, src: fqFishSrc,
			ref: "dataset Fishing step 225 to 300: Felwood, Feralas, The Hinterlands, Tanaris, Un'Goro Crater, Western Plaguelands"},
		{q: "Which lake is best for fishing at 60 skill?", want: []string{"Fishing 1 to 75 in any starting zone lake, pond or river"}, guide: true, src: fqFishSrc, ref: "dataset Fishing step 1 to 75: any starting zone lake, pond or river"},
		{q: "Where should a level 25 move to fish at skill 200?", want: []string{"Fishing 150 to 225 in Dustwallow Marsh", "needs Expert, level 20"}, guide: true, src: fqFishSrc,
			ref: "dataset Fishing step 150 to 225: Dustwallow Marsh and others, needs Expert, level 20"},
		{q: "Can a level 10 learn Journeyman Fishing?", want: []string{"Journeyman Fishing: needs Fishing skill 50 and character level 10"}, guide: true, src: fqFishSrc, ref: "dataset profession_tiers: Journeyman Fishing needs skill 50 and character level 10"},
		{q: "Where do I train Artisan Fishing?", want: []string{"Artisan: Nat Pagle in Dustwallow Marsh"}, guide: true, src: fqFishSrc, ref: "dataset profession_tiers: Artisan Fishing is Nat Pagle's quest in Dustwallow Marsh"},
		{q: "How high can fishing go as an Apprentice?", want: []string{"Apprentice skill 1 to 75"}, src: fqFishSrc, ref: "dataset profession_tiers: Apprentice covers skill 1 to 75"},
		{q: "What fishing skill do I need to fish in Un'Goro Crater?", want: []string{"the game data holds no fishing skill needed for a zone", "Un'Goro Crater"}, guide: true, src: fqFishSrc,
			ref: "dataset: no fishing skill per zone; the guide route fishes Un'Goro Crater at 225 to 300", data: "game: the guides give the skill a zone asks; the dataset holds none"},
		{q: "Is there fishing in Stormwind harbor?", want: []string{"For any other zone, say there is no report"}, guide: true, src: fqFishSrc, ref: "dataset fishing_catches: no report for Stormwind City; the guide route lists a capital city for skill 75 to 150"},
	})
}

// TestOfflineBenchmarkFoodWaterTierWordings: which food and water a level suits, asked by the level, the vendor, the mage's conjured water and food or the item's own name: the vendor food and drink rows by required
// level (1, 5, 15, 25, 35, 45), the mage's Conjure Water and Conjure Food ranks and the level of each, and a named item's level and price. The data marks no item as food or drink and holds no restore amount.
func TestOfflineBenchmarkFoodWaterTierWordings(t *testing.T) {
	tier := "highest food and drink tier the character may use"
	noAmount := "game: the restore amounts are in the Forever guides; the items rows hold none"
	fqRun(t, "food-water-tier-wordings", "Offline food and water: which tier a level may use", []fqCase{
		{q: "What water should a level 35 mage drink?", class: "MAGE", level: 35, want: []string{"highest Conjure Water rank a mage has learned is Rank 4 (level 30)", "Rank 5 comes at level 40", "Moonberry Juice"}, before: true, src: fqFoodSrc,
			ref: "class_spells: Conjure Water Rank 4 at level 30, Rank 5 at 40; items: Moonberry Juice needs level 35, the vendor drink for the level"},
		{q: "Which conjured food does a level 30 mage get?", class: "MAGE", level: 30, want: []string{"highest Conjure Food rank a mage has learned is Rank 3 (level 22)", "Rank 4 comes at level 32"}, before: true, src: fqFoodSrc,
			ref: "class_spells: Conjure Food Rank 3 at level 22, Rank 4 at 32"},
		{q: "What drink can I buy at level 45?", class: "WARRIOR", level: 45, want: []string{tier + " needs level 45", "Morning Glory Dew"}, before: true, src: fqFoodSrc,
			ref: "items subclass 5 sold by vendors: Morning Glory Dew needs level 45 (the top vendor tier)", data: noAmount},
		{q: "Which food is best for a level 25 warrior to buy?", class: "WARRIOR", level: 25, want: []string{tier + " needs level 25", "Mulgore Spice Bread"}, before: true, src: fqFoodSrc,
			ref: "items subclass 5 sold by vendors: Mulgore Spice Bread and Wild Hog Shank need level 25; the next tier needs 35", data: noAmount},
		{q: "What is the best water for a level 50 priest to buy from a vendor?", class: "PRIEST", level: 50, want: []string{tier + " needs level 45", "Morning Glory Dew", "no higher tier"}, guide: true, before: true, src: fqFoodSrc,
			ref: "items subclass 5 sold by vendors: Morning Glory Dew needs level 45 and no vendor tier is higher"},
		{q: "Which drink does a level 20 warlock buy, Melon Juice or Ice Cold Milk?", class: "WARLOCK", level: 20, want: []string{tier + " needs level 15", "Melon Juice", "Ice Cold Milk"}, before: true, src: fqFoodSrc,
			ref: "items: Ice Cold Milk needs level 5, Melon Juice needs 15, Sweet Nectar needs 25: at level 20 Melon Juice"},
		{q: "At what level can I eat Tough Hunk of Bread?", want: []string{"Tough Hunk of Bread: food or drink, requires level 1"}, before: true, src: fqFoodSrc, ref: "items: Tough Hunk of Bread needs level 1, vendor price 25c"},
		{q: "What level can I use Refreshing Spring Water?", want: []string{"Refreshing Spring Water: food or drink, requires level 1"}, before: true, src: fqFoodSrc, ref: "items: Refreshing Spring Water needs level 1, vendor price 25c"},
		{q: "How much does Morning Glory Dew cost?", want: []string{"Morning Glory Dew: food or drink, requires level 45", "vendor price 40s"}, before: true, src: fqFoodSrc, ref: "items: Morning Glory Dew needs level 45, vendor price 40s"},
	})
}

// TestOfflineBenchmarkPotionTierWordings: which healing or mana potion a level may use, which tier comes next and what a named potion needs: the potion rows' required levels (healing: Minor 1, Lesser 3, Healing 12,
// Greater 21, Superior 35, Major 45; mana: Minor 5, Lesser 14, plain 22, Greater 31, Superior 41, Major 49). The data holds no heal or mana amount.
func TestOfflineBenchmarkPotionTierWordings(t *testing.T) {
	line := "Potion tiers (items subclass 1"
	amount := "game: a potion's heal and mana amount is in the Forever guides; the items rows hold none"
	fqRun(t, "potion-tier-wordings", "Offline potions: which tier a level may use", []fqCase{
		{q: "Which healing potion should I use at level 30?", class: "WARRIOR", level: 30, want: []string{line, "highest healing potion tier the character may use is Greater Healing Potion (level 21)", "Superior Healing Potion, needs level 35"}, before: true, src: fqPotSrc,
			ref: "items subclass 1: Greater Healing Potion needs level 21, Superior Healing Potion 35", data: amount},
		{q: "What's the best mana potion for a level 40 priest?", class: "PRIEST", level: 40, want: []string{line, "highest mana potion tier the character may use is Greater Mana Potion (level 31)", "Superior Mana Potion, needs level 41"}, before: true, src: fqPotSrc,
			ref: "items subclass 1: Greater Mana Potion needs level 31, Superior Mana Potion 41", data: amount},
		{q: "Is a Greater Healing Potion worth using at level 35?", class: "WARRIOR", level: 35, want: []string{line, "highest healing potion tier the character may use is Superior Healing Potion (level 35)"}, before: true, src: fqPotSrc,
			ref: "items subclass 1: Superior Healing Potion needs level 35, so it is the tier at 35"},
		{q: "Which healing potion tier comes after Healing Potion?", want: []string{line, "Greater Healing Potion (level 21"}, before: true, src: fqPotSrc, ref: "items subclass 1: Healing Potion needs level 12, the next tier Greater Healing Potion 21"},
		{q: "Which mana potion should a level 20 healer carry?", class: "PRIEST", level: 20, want: []string{line, "highest mana potion tier the character may use is Lesser Mana Potion (level 14)", "Mana Potion, needs level 22"}, before: true, src: fqPotSrc,
			ref: "items subclass 1: Lesser Mana Potion needs level 14, Mana Potion 22", data: amount},
		{q: "Should my level 55 warrior carry Major Healing Potions?", class: "WARRIOR", level: 55, want: []string{line, "highest healing potion tier the character may use is Major Healing Potion (level 45)", "no higher tier"}, before: true, src: fqPotSrc,
			ref: "items subclass 1: Major Healing Potion needs level 45, the top tier"},
		{q: "At what level can I use a Superior Mana Potion?", want: []string{"Superior Mana Potion: requires level 41"}, src: fqPotSrc, ref: "items: Superior Mana Potion needs level 41"},
		{q: "What level does a Major Healing Potion need?", want: []string{"Major Healing Potion: requires level 45"}, src: fqPotSrc, ref: "items: Major Healing Potion needs level 45"},
		{q: "What is the level requirement for the Lesser Mana Potion?", want: []string{"Lesser Mana Potion: requires level 14"}, src: fqPotSrc, ref: "items: Lesser Mana Potion needs level 14"},
		{q: "Do health potions and mana potions share a cooldown?", not: []string{line}, guide: true, src: fqPotSrc, ref: "a cooldown question is the potion line's, no tier line"},
	})
}

// TestOfflineBenchmarkBagUpgradeWordings: when a bigger bag is worth buying, what the next bag costs and where it comes from: the container and recipe rows (name, item level, price, the Tailoring skill a bag is learned at);
// the slot count of a bag is no row of the dataset and the data lists no vendor that sells a bag.
func TestOfflineBenchmarkBagUpgradeWordings(t *testing.T) {
	size := "Bag and bank size:"
	noSlots := "game: the guides and the wiki give each bag's slot count; the items rows hold none"
	fqRun(t, "bag-upgrade-wordings", "Offline bag upgrades: when, how big and from where", []fqCase{
		{q: "When should I buy a bigger bag?", class: "WARRIOR", level: 20, want: []string{size}, guide: true, src: fqBagSrc, ref: "dataset: no slot count or bag price; game: buy the best bag affordable once the pack fills", data: noSlots},
		{q: "Is it worth replacing my Linen Bag at level 25?", class: "WARRIOR", level: 25, want: []string{size, "Linen Bag: item level 5"}, guide: true, src: fqBagSrc, ref: "dataset items: Linen Bag item level 5; no slot count", data: noSlots},
		{q: "How many slots does a Mageweave Bag have?", want: []string{size}, guide: true, src: fqBagSrc, ref: "dataset items: Mageweave Bag item level 35; no slot count", data: noSlots},
		{q: "Which bag can a tailor craft at skill 175?", want: []string{"Crafted bags, quivers and ammo pouches", "Green Woolen Bag (bag, Tailoring): learned at skill 75"}, src: fqBagSrc, ref: "recipes: Tailoring bags by skill, Green Woolen Bag at 75"},
		{q: "What level do I need to use a Runecloth Bag?", want: []string{"Runecloth Bag: item level 52", "no required level listed"}, src: fqBagSrc, ref: "dataset items: Runecloth Bag item level 52, no required level"},
		{q: "How much does a Small Silk Pack cost?", want: []string{"Small Silk Pack: item level 25", size}, guide: true, src: fqBagSrc, ref: "dataset items: Small Silk Pack, a vendor asks 80s; no slot count", data: noSlots},
		{q: "Which bags can a vendor sell me?", class: "WARRIOR", level: 25, want: []string{size}, guide: true, before: true, src: fqBagSrc, ref: "dataset vendor_sources: no bag row; no slot count", data: "game: vendors sell bags; the vendor_sources rows hold none"},
		{q: "Where do I buy a Small Brown Pouch?", want: []string{size}, guide: true, before: true, src: fqBagSrc, ref: "dataset vendor_sources: no bag row; no slot count", data: "game: a vendor sells the Small Brown Pouch; the vendor_sources rows hold none"},
	})
}

// TestOfflineBenchmarkResistanceDungeonWordings: whether resistance gear is needed for a named dungeon, raid or boss, and which gear the character may wear: the armor rows with a resistance amount at or below the
// character's level, and the line that says the data holds no resistance a fight asks for.
func TestOfflineBenchmarkResistanceDungeonWordings(t *testing.T) {
	line := "Resistance gear (items class 4;"
	none := "no resistance a boss or raid asks for"
	need := "game: the Forever raid guides give the school and amount a fight asks for; the data holds none"
	fqRun(t, "resistance-dungeon-wordings", "Offline resistance gear for named dungeons and bosses", []fqCase{
		{q: "Do I need fire resistance gear for Molten Core?", class: "WARRIOR", level: 60, want: []string{line, none, "Fire resistance:"}, guide: true, src: fqResistSrc, ref: "dataset: fire resistance armor by level; no raid target", data: need},
		{q: "How much fire resistance do I need for Baron Geddon?", class: "WARRIOR", level: 60, want: []string{line, none, "315 against a level 63 boss"}, guide: true, src: fqResistSrc, ref: "game: the 75% ceiling takes 315 against a level 63 boss", data: need},
		{q: "Do I need shadow resistance for Nefarian?", class: "WARRIOR", level: 60, want: []string{line, none}, guide: true, src: fqResistSrc, ref: "dataset: no fight target", data: need},
		{q: "Does Onyxia require fire resistance?", class: "WARRIOR", level: 60, want: []string{line, none}, guide: true, src: fqResistSrc, ref: "dataset: no fight target", data: need},
		{q: "Frost resistance for Sapphiron?", class: "WARRIOR", level: 60, want: []string{line, none}, guide: true, src: fqResistSrc, ref: "dataset: no fight target", data: need},
		{q: "Do I need resistance gear for Scarlet Monastery?", class: "WARRIOR", level: 40, want: []string{line, none}, guide: true, src: fqResistSrc, ref: "dataset: no fight target; a dungeon at level 40 asks for none in the guides", data: need},
		{q: "Is fire resistance worth wearing in Blackrock Depths?", class: "WARRIOR", level: 50, want: []string{line, none, "Fire resistance:"}, guide: true, before: true, src: fqResistSrc, ref: "dataset: fire resistance armor at or below level 50; no dungeon target", data: need},
		{q: "What fire resistance gear can a level 45 get for Blackrock Spire?", class: "WARRIOR", level: 45, want: []string{line, "at or below level 45", "Fire resistance:"}, guide: true, src: fqResistSrc, ref: "dataset: fire resistance armor needing level 45 or less"},
		{q: "Is a fire resistance potion worth it for Magmadar?", class: "WARRIOR", level: 60, want: []string{"Resistance potions (Alchemy recipes", "Greater Fire Protection Potion"}, guide: true, src: fqResistSrc, ref: "recipes: the protection potions and their skill; no amount", data: need},
	})
}
