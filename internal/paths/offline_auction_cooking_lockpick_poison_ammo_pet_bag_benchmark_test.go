package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline auction house selling, cooking recipe, lockpicking, rogue poison, ammo and quiver, hunter and warlock pet, and bag and bank space recheck: what the advisor puts in front of the model when a player
// asks, beside the dataset's rows (recipes with their learn skill, yellow and grey skill and where they are learned from; profession_tiers and profession_routes, which the wow-professions Forever cooking guide
// was read into; class_spells with the level of every pet and summon spell; items with the required level of ammo, quivers and ammo pouches) and the Forever guides' recorded skill ranges. The dataset holds no
// auction price, no lock table, no lockbox contents, no pet family or level range, and no bag or bank slot count, so a question that asks one must carry the line that says so; what it does hold (a recipe's
// skill and source, a spell's level, an ammo's and a quiver's level) must be what is stated. A row marked "(data)" asks a value the game has and the dataset lacks: a data finding that does not fail the run.
// A row marked "before" gave the model a wrong line, noise or none before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables. No network and no browser.

const (
	apAuctionSrc = "dataset: no auction price, deposit, cut, demand or listing advice; recipes and items give a craft's vendor value only; the Forever guides record skill ranges, not what sells"
	apCookSrc    = "dataset recipes (learn_skill, yellow_skill, grey_skill, learned_from), profession_tiers, profession_routes (the Forever cooking leveling guide)"
	apLockSrc    = "dataset: no lockpicking skill, Pick Lock spell, lock table or lockbox contents (a lockbox is an item row with no level); game: the Forever rogue guides record the lock skills"
	apPoisonSrc  = "dataset recipes (the Poisons rows: learn_skill, learn_skill_source, learned_from; no character level) and class_spells (no Poisons or Pick Lock row)"
	apAmmoSrc    = "dataset items (class 6 ammo: name, required_level; class 11 quivers and ammo pouches: name, required_level, buy_price; no slot count)"
	apPetSrc     = "dataset class_spells (class 3 and class 9: Tame Beast, Call Pet, Revive Pet, Mend Pet, Summon Imp, Voidwalker, Succubus, Incubus, Felhunter, Inferno, Ritual of Doom: name, rank, level)"
	apBagSrc     = "dataset: no bag slot count, bank size or bank slot price; items give a bag's required level and buy price only"

	apAuctionLine = "Auction House: the game data holds no Auction House prices"
	apLockLine    = "Lockpicking:"
	apPoisonLine  = "Rogue poisons:"
	apRecipeLine  = "Recipe skills (what each needs, from the recipe rows"
	apSpellLine   = "Class spell levels (class_spells: the level a rank becomes learnable"
	apBagLine     = "Bag and bank size:"
	apPetLine     = "Hunter pets, diet, abilities and taming:"
)

// apFacts is every facts line the advisor adds for a question of these areas, in the order the ask path adds them. The character holds Cooking at 100 of 150 when the question is about cooking, so the route
// of the Forever guide is offered.
func apFacts(q string, c character.Character) string {
	ts, rz := tsStore(), rzStoreOnce()
	if strings.Contains(strings.ToLower(q), "cooking from") {
		r, m := 100, 150
		c.Professions = []character.Skill{{Name: "Cooking", Rank: &r, Max: &m}}
	}
	var parts []string
	for _, f := range []string{
		ask.StandingFacts(c, q), ask.ItemTooltipFacts(rz, q), ask.ItemSlotFacts(rz, q), ask.KitBagFacts(rz, q), ask.CraftedBagFacts(ts, q), ask.GatherFacts(compStore(), q),
		ask.RecipeSkillFacts(ts, q), ask.SkillColorFacts(ts, q), ask.MaterialUseFacts(ts, q), ask.LongestColourFacts(ts, q), ask.CraftSellFacts(c, ts, q), ask.ProfessionPairingFacts(c, ts, q), ask.ProfessionToolFacts(ts, q),
		ask.ConsumableFacts(rz, q), ask.ConsumableTierFacts(c, rz, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.TrainerWhereFacts(c, q), ask.ProfessionTrainerFacts(c, ts, q), ask.ProfessionRankFacts(c, ts, q),
		ask.ProfessionSlotFacts(ts, q), ask.ProfessionQuestFacts(ts, q), ask.ProfessionPlanFacts(c, ts, q), ask.SpellFacts(c, rz, q), ask.EffectFacts(c, rz, q), ask.AmmoBagFacts(rz, q), ask.AmmoFacts(c, rz, q),
	} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func apRun(t *testing.T, area, title string, cases []fqCase) {
	t.Helper()
	fqRunWith(t, area, title, cases, apFacts)
}

// TestOfflineBenchmarkAuctionSellingWordings: what to sell on the auction house by level and profession. The data holds the vendor value of a craft and no auction price, so the line that says so, and the vendor
// value of an alchemist's crafts, are what a question can carry.
func TestOfflineBenchmarkAuctionSellingWordings(t *testing.T) {
	apRun(t, "auction-selling-wordings", "Offline auction house selling: what to list by level and profession", []fqCase{
		{q: "What should I sell on the auction house at level 30 as a miner?", class: "WARRIOR", level: 30, want: []string{apAuctionLine, "Gathering nodes:"}, guide: true, src: apAuctionSrc, ref: "dataset: no auction price or demand; gathering_nodes list the ores a miner finds",
			data: "game: what sells at a level is a market value the dataset lacks"},
		{q: "What can a level 20 herbalist sell on the auction house?", class: "MAGE", level: 20, want: []string{apAuctionLine, "Gathering nodes:"}, guide: true, src: apAuctionSrc, ref: "dataset: no auction price; gathering_nodes list the herbs",
			data: "game: what sells at a level is a market value the dataset lacks"},
		{q: "What should an alchemist make to sell on the auction house at skill 150?", class: "MAGE", level: 40, want: []string{apAuctionLine, "The Alchemy crafts (learnable at skill 150 or less)", "Elixir of Giant Growth (recipe Elixir of Giant Growth, learned at 90)"}, guide: true,
			src: apAuctionSrc, ref: "dataset recipes: Elixir of Giant Growth learned at 90 (recipe item); a vendor value only, no auction price", data: "game: an elixir's auction price is not in the dataset"},
		{q: "Is it worth selling cloth on the auction house at level 40?", class: "MAGE", level: 40, want: []string{apAuctionLine, "Gold making:"}, guide: true, src: apAuctionSrc, ref: "dataset: no auction price or demand for cloth",
			data: "game: the price of cloth is not in the dataset"},
		{q: "What do tailors sell best on the auction house at level 55?", class: "MAGE", level: 55, want: []string{apAuctionLine}, guide: true, src: apAuctionSrc, ref: "dataset: no auction price or demand", data: "game: what a tailor sells best is not in the dataset"},
		{q: "What should I put on the auction house as a skinner at level 30?", class: "WARRIOR", level: 30, want: []string{apAuctionLine}, guide: true, before: true, src: apAuctionSrc, ref: "dataset: no auction price or listing advice",
			data: "game: what a skinner sells is not in the dataset"},
		{q: "What level can I use the auction house?", class: "WARRIOR", level: 10, want: []string{apAuctionLine, "the level or other requirement to use it"}, guide: true, before: true, src: apAuctionSrc, ref: "dataset: no level or access rule for the auction house",
			data: "game: the access rule of the auction house is not in the dataset"},
		{q: "Should I vendor or auction green items at level 35?", class: "WARRIOR", level: 35, want: []string{apAuctionLine}, guide: true, src: apAuctionSrc, ref: "dataset: no auction price to weigh a vendor's sell price against", data: "game: an auction price is not in the dataset"},
		{q: "How much is the auction house deposit and cut?", class: "WARRIOR", level: 40, want: []string{apAuctionLine}, guide: true, src: apAuctionSrc, ref: "dataset: no deposit or cut rule", data: "game: the deposit and cut are not in the dataset"},
	})
}

// TestOfflineBenchmarkCookingRecipeWordings: the skill a dish is learned at, the skills it turns yellow and grey, who teaches it or whether a recipe item does, the cooking trainers and ranks, and the Forever guide's
// route from one skill to another, from the recipe rows, profession_tiers and profession_routes.
func TestOfflineBenchmarkCookingRecipeWordings(t *testing.T) {
	apRun(t, "cooking-recipe-wordings", "Offline cooking recipes: skill ranges, sources, trainers and ranks", []fqCase{
		{q: "At what cooking skill can I learn Spiced Wolf Meat?", class: "WARRIOR", level: 30, want: []string{apRecipeLine, "Spiced Wolf Meat (Cooking): It needs Cooking 10"}, src: apCookSrc, ref: "dataset recipes: Spiced Wolf Meat learned at 10 (trainer)"},
		{q: "At what skill does Smoked Bear Meat turn yellow?", class: "WARRIOR", level: 10, want: []string{"Smoked Bear Meat (Cooking): orange 40 to 79, yellow 80 to 99, green 100 to 119, grey from 120"}, src: apCookSrc,
			ref: "dataset recipes: Smoked Bear Meat learned at 40, yellow 80, grey 120 (recipe item)"},
		{q: "What skill range do I cook Roasted Boar Meat from?", class: "WARRIOR", level: 10, want: []string{"Roasted Boar Meat (Cooking): It needs about Cooking 5", "orange about 5 to 44, yellow 45 to 64, green 65 to 84, grey from 85"}, before: true, src: apCookSrc,
			ref: "dataset recipes: Roasted Boar Meat learned at about 5 (an estimate), yellow 45, grey 85"},
		{q: "Where do I learn Spider Sausage?", class: "WARRIOR", level: 40, want: []string{"Spider Sausage (Cooking): Ask a Cooking trainer", "It needs Cooking 200"}, guide: true, before: true, src: apCookSrc,
			ref: "dataset recipes: Spider Sausage learned at 200 from a trainer"},
		{q: "Where do I buy the recipe for Spider Sausage?", class: "WARRIOR", level: 40, want: []string{"Spider Sausage (Cooking): Ask a Cooking trainer", "It needs Cooking 200"}, guide: true, before: true, src: apCookSrc,
			ref: "dataset recipes: Spider Sausage learned at 200 from a trainer, no recipe item"},
		{q: "Where do I get the Recipe: Goblin Deviled Clams?", class: "WARRIOR", level: 40, want: []string{"Goblin Deviled Clams (Cooking): Ask a Cooking trainer", "It needs Cooking 125"}, guide: true, before: true, src: apCookSrc,
			ref: "dataset recipes: Goblin Deviled Clams learned at 125 from a trainer"},
		{q: "Where do I learn Smoked Bear Meat?", class: "WARRIOR", level: 20, want: []string{"Smoked Bear Meat (Cooking): It is learned from a recipe item", "names no place that sells or drops it"}, guide: true, before: true, src: apCookSrc,
			ref: "dataset recipes: Smoked Bear Meat is learned from a recipe item; vendor_sources names no seller", data: "game: the vendor of the recipe item is not in the dataset"},
		{q: "Where can I find the cooking trainer in Orgrimmar?", class: "WARRIOR", level: 10, want: []string{"In Orgrimmar the trainers table places a Cooking trainer NPC with no name or position", "Expert: Wulan in Shadowprey Village, Desolace"}, src: apCookSrc,
			ref: "dataset trainers: a Cooking trainer in Orgrimmar with no name; profession_tiers: Expert from Wulan, Desolace", data: "game: the cooking trainer's name and place in Orgrimmar are not in the dataset"},
		{q: "At what level can I learn Expert Cooking?", class: "WARRIOR", level: 20, want: []string{"Expert Cooking: needs Cooking skill 125 and character level 20", "Expert skill 150 to 225"}, src: apCookSrc,
			ref: "dataset profession_tiers: Expert Cooking needs skill 125 and level 20 (the Forever cooking guide)"},
		{q: "What level do I need to learn cooking?", class: "WARRIOR", level: 5, want: []string{"Apprentice Cooking: the rank a character starts with, no trainer or character level asked", "Journeyman Cooking: needs Cooking skill 50 and character level 10"}, before: true,
			src: apCookSrc, ref: "dataset profession_tiers: Apprentice needs no level, Journeyman needs level 10"},
		{q: "When should I go back to the cooking trainer?", class: "WARRIOR", level: 20, want: []string{"Expert Cooking: needs Cooking skill 125 and character level 20"}, not: []string{"Levels a warrior learns a new ability or rank"}, before: true, src: apCookSrc,
			ref: "dataset profession_tiers: Journeyman at skill 50 and level 10, Expert at 125 and level 20, Artisan at 225 and level 35"},
		{q: "What should I cook to level cooking from 100 to 150?", class: "WARRIOR", level: 20, want: []string{"Cooking route from skill 100 to 150", "53 x Bristle Whisker Catfish"}, src: apCookSrc,
			ref: "dataset profession_routes (the Forever cooking guide): skill 100 to 150 is 53 Bristle Whisker Catfish"},
	})
}

// TestOfflineBenchmarkLockpickPoisonWordings: the skill a lockbox needs and the level a rogue learns Pick Lock at (the dataset holds neither), the poisons' recipe skills, and who teaches a poison.
func TestOfflineBenchmarkLockpickPoisonWordings(t *testing.T) {
	lock := "game: the lock skills of the lockboxes and the level a rogue learns Pick Lock at are in the Forever rogue guides; the dataset holds neither"
	apRun(t, "lockpick-poison-wordings", "Offline lockpicking and rogue poisons: lock skills, recipe skills and teachers", []fqCase{
		{q: "What lockpicking skill do I need to open a Heavy Bronze Lockbox?", class: "ROGUE", level: 30, want: []string{apLockLine, "name no lockpicking skill number"}, guide: true, src: apLockSrc, ref: "dataset items: Heavy Bronze Lockbox is an item row with no lock skill", data: lock},
		{q: "At what level does a rogue learn Pick Lock?", class: "ROGUE", level: 20, want: []string{apLockLine, "no Pick Lock spell row"}, guide: true, src: apLockSrc, ref: "dataset class_spells: no Pick Lock row for the rogue", data: lock},
		{q: "Can I open a Strong Iron Lockbox at lockpicking 150?", class: "ROGUE", level: 40, want: []string{apLockLine}, guide: true, src: apLockSrc, ref: "dataset: no lock table", data: lock},
		{q: "How does lockpicking skill go up for a rogue?", class: "ROGUE", level: 25, want: []string{apLockLine, "no skill-up for it"}, guide: true, src: apLockSrc, ref: "dataset: no lockpicking skill-up", data: lock},
		{q: "When do rogues get Pick Pocket?", class: "ROGUE", level: 10, want: []string{"Pick Pocket (rogue): level 4"}, src: apPoisonSrc, ref: "dataset class_spells: Pick Pocket at level 4"},
		{q: "What level do rogues get Instant Poison?", class: "ROGUE", level: 20, want: []string{apRecipeLine, "Instant Poison (Poisons):", "It needs about Poisons 75", apPoisonLine, "no character level at which a rogue learns Poisons"}, guide: true, src: apPoisonSrc,
			ref: "dataset recipes: Instant Poison learned at about 75 (an estimate), no character level", data: "game: the rogue level a poison is learned at is in the Forever rogue guides; the dataset holds none"},
		{q: "What level does a rogue get Deadly Poison?", class: "ROGUE", level: 30, want: []string{"Deadly Poison (Poisons):", "It needs Poisons 130", apPoisonLine}, guide: true, src: apPoisonSrc,
			ref: "dataset recipes: Deadly Poison learned at 130 (trainer), no character level", data: "game: the rogue level a poison is learned at is not in the dataset"},
		{q: "What do I need to make Mind-numbing Poison?", class: "ROGUE", level: 30, want: []string{"Mind-numbing Poison (Poisons): It needs Poisons 100", "1 Dust of Decay, 1 Empty Vial, 1 Essence of Pain"}, guide: true, src: apPoisonSrc,
			ref: "dataset recipes: Mind-numbing Poison learned at 100 from 1 Dust of Decay, 1 Empty Vial, 1 Essence of Pain"},
		{q: "Who teaches Crippling Poison?", class: "ROGUE", level: 30, want: []string{"Crippling Poison (Poisons): Ask a Poisons trainer"}, guide: true, before: true, src: apPoisonSrc, ref: "dataset recipes: Crippling Poison is learned from a trainer"},
		{q: "Does a trainer teach Deadly Poison?", class: "ROGUE", level: 30, want: []string{"Deadly Poison (Poisons): Ask a Poisons trainer", "It needs Poisons 130"}, guide: true, before: true, src: apPoisonSrc, ref: "dataset recipes: Deadly Poison is learned from a trainer at 130"},
		{q: "Where do rogues learn poisons?", class: "ROGUE", level: 20, want: []string{apPoisonLine, "a rogue trainer stands in (Horde: Undercity, Orgrimmar"}, guide: true, src: apPoisonSrc, ref: "dataset recipes: Poisons are learned from a trainer; the advisor's capital list for the rogue trainer"},
	})
}

// TestOfflineBenchmarkAmmoQuiverWordings: the arrows and bullets by level and the quivers and ammo pouches by level, from the items rows.
func TestOfflineBenchmarkAmmoQuiverWordings(t *testing.T) {
	apRun(t, "ammo-quiver-wordings", "Offline ammo and quivers: what to carry at a level", []fqCase{
		{q: "What arrows should I use at level 25?", class: "HUNTER", level: 25, want: []string{"The highest arrows the data lists at level 25: Razor Arrow (needs level 25)"}, src: apAmmoSrc, ref: "dataset items: Razor Arrow needs level 25"},
		{q: "What bullets can I use at level 30?", class: "HUNTER", level: 30, want: []string{"The highest bullets the data lists at level 30: Crafted Solid Shot (needs level 30)"}, src: apAmmoSrc, ref: "dataset items: Crafted Solid Shot needs level 30"},
		{q: "How many arrows fit in a Light Quiver?", class: "HUNTER", level: 20, want: []string{"The highest arrows the data lists at level 20: none in the data at or below that level", "Stack size:"}, guide: true, src: apAmmoSrc,
			ref: "dataset items: the first arrow listed needs level 25; no slot count or stack size", data: "game: the arrows below level 25 and the quiver's slot count are not in the dataset"},
		{q: "Can a warrior use arrows?", class: "WARRIOR", level: 30, want: []string{"only a hunter, rogue or warrior fires ammo", "Razor Arrow (needs level 25)"}, src: apAmmoSrc, ref: "dataset items: arrows have no class limit; the game: a warrior fires ammo from a ranged weapon"},
		{q: "What ammo does a Heavy Crossbow use at level 40?", class: "WARRIOR", level: 40, want: []string{"a bow or crossbow fires arrows", "The highest arrows the data lists at level 40: Explosive Arrow (needs level 37)"}, src: apAmmoSrc,
			ref: "dataset items: Explosive Arrow needs level 37; a crossbow fires arrows"},
		{q: "What is the best quiver at level 20?", class: "HUNTER", level: 20, want: []string{"Light Leather Quiver (needs level 1, buy price 1s)", "Heavy Quiver (needs level 30, buy price 20s)", "Quickdraw Quiver (needs level 40"}, guide: true, before: true, src: apAmmoSrc,
			ref: "dataset items: Light Quiver and Light Leather Quiver need 1, Heavy Quiver 30, Quickdraw Quiver 40", data: "game: a quiver's slot count is not in the dataset"},
		{q: "What ammo pouch should a hunter with a gun buy at level 30?", class: "HUNTER", level: 30, want: []string{"Heavy Leather Ammo Pouch (needs level 30, buy price 20s)", "Small Leather Ammo Pouch (needs level 1"}, before: true, src: apAmmoSrc,
			ref: "dataset items: Small Ammo Pouch and Small Leather Ammo Pouch need 1, Heavy Leather Ammo Pouch 30, Thick Leather Ammo Pouch 40", data: "game: an ammo pouch's slot count is not in the dataset"},
		{q: "Do I need a quiver as a hunter at level 15?", class: "HUNTER", level: 15, want: []string{"holds only arrows", "Light Quiver (needs level 1"}, before: true, src: apAmmoSrc, ref: "dataset items: the Light Quiver needs level 1"},
		{q: "Can a rogue use a quiver?", class: "ROGUE", level: 30, want: []string{"0 of the 8 quivers and pouches in the data carry a class limit", "only a hunter, rogue or warrior fires ammo"}, src: apAmmoSrc, ref: "dataset items: no quiver carries a class limit"},
	})
}

// TestOfflineBenchmarkPetAvailabilityWordings: the level a hunter learns Tame Beast, Call Pet, Revive Pet and Mend Pet's ranks at and the level a warlock gets each minion at, including the Incubus, the Infernal
// and the Doomguard, which are Summon Incubus, Inferno and Ritual of Doom in class_spells.
func TestOfflineBenchmarkPetAvailabilityWordings(t *testing.T) {
	petData := "game: a beast's tameable level range and a minion's quest are in the Forever hunter and warlock guides; the dataset holds none"
	apRun(t, "pet-availability-wordings", "Offline hunter and warlock pets: the level each is learned at", []fqCase{
		{q: "At what level can a hunter tame a pet?", class: "HUNTER", level: 10, want: []string{apPetLine, "Tame Beast (hunter): level 10"}, guide: true, src: apPetSrc, ref: "class_spells: Tame Beast at level 10"},
		{q: "When does a hunter learn Call Pet?", class: "HUNTER", level: 10, want: []string{"Call Pet (hunter): level 10"}, src: apPetSrc, ref: "class_spells: Call Pet at level 10"},
		{q: "At what level does a hunter learn Revive Pet?", class: "HUNTER", level: 20, want: []string{"Revive Pet (hunter): level 10"}, src: apPetSrc, ref: "class_spells: Revive Pet at level 10"},
		{q: "When does a hunter get Mend Pet rank 2?", class: "HUNTER", level: 20, want: []string{"Mend Pet (hunter): Rank 1 level 12; Rank 2 level 20", "Rank 2: level 20"}, src: apPetSrc, ref: "class_spells: Mend Pet Rank 2 at level 20"},
		{q: "What rank of Mend Pet should I have at level 30?", class: "HUNTER", level: 30, want: []string{"At level 30 the highest rank learnable is Rank 3 (level 28)"}, src: apPetSrc, ref: "class_spells: Mend Pet Rank 3 at level 28, Rank 4 at 36"},
		{q: "Can I tame a level 30 wolf at level 20?", class: "HUNTER", level: 20, want: []string{apPetLine, "no pet level range"}, guide: true, src: apPetSrc, ref: "dataset npcs: no tameable flag or pet level range", data: petData},
		{q: "How many pets can a hunter keep in the stable?", class: "HUNTER", level: 40, want: []string{apPetLine, "stable slot rule"}, guide: true, src: apPetSrc, ref: "dataset: no stable slot rule", data: petData},
		{q: "At what level does a warlock get a Voidwalker?", class: "WARLOCK", level: 10, want: []string{"Warlock minions:", "Summon Voidwalker (warlock): level 10"}, guide: true, src: apPetSrc, ref: "class_spells: Summon Voidwalker at level 10"},
		{q: "When does a warlock learn Summon Succubus?", class: "WARLOCK", level: 20, want: []string{"Summon Succubus (warlock): level 20"}, guide: true, src: apPetSrc, ref: "class_spells: Summon Succubus at level 20"},
		{q: "What level is the Felhunter available?", class: "WARLOCK", level: 30, want: []string{"Summon Felhunter (warlock): level 30"}, guide: true, src: apPetSrc, ref: "class_spells: Summon Felhunter at level 30"},
		{q: "When do I get an incubus?", class: "WARLOCK", level: 40, want: []string{"Summon Incubus (warlock): level 20"}, guide: true, before: true, src: apPetSrc, ref: "class_spells: Summon Incubus at level 20"},
		{q: "When can a warlock summon an Infernal?", class: "WARLOCK", level: 50, want: []string{"Inferno (warlock): level 50"}, guide: true, before: true, src: apPetSrc, ref: "class_spells: Inferno at level 50"},
		{q: "When does a warlock get a Doomguard?", class: "WARLOCK", level: 60, want: []string{"Ritual of Doom (warlock): level 60"}, guide: true, before: true, src: apPetSrc, ref: "class_spells: Ritual of Doom at level 60"},
		{q: "Which minions can a warlock summon by level 30?", class: "WARLOCK", level: 30, want: []string{"Summon Felhunter level 30", "Not yet at level 30: Inferno level 50 (summons the Infernal); Ritual of Doom level 60 (summons the Doomguard)"}, guide: true,
			before: true, src: apPetSrc, ref: "class_spells: Imp 1, Voidwalker 10, Succubus 20, Incubus 20, Felhunter 30, Inferno 50, Ritual of Doom 60"},
		{q: "Does a warlock need a soul shard to summon an imp?", class: "WARLOCK", level: 10, want: []string{"Class reagents, soul shards, totems and rituals:", "no soul shard rule"}, guide: true, src: apPetSrc, ref: "dataset: no soul shard rule",
			data: "game: the soul shard cost of a summon is not in the dataset"},
	})
}

// TestOfflineBenchmarkBagBankSpaceWordings: when a bigger bag or a bank slot is bought, how many slots a bag or the bank has, and what a bank slot costs. The data holds none of them.
func TestOfflineBenchmarkBagBankSpaceWordings(t *testing.T) {
	bag := "game: a bag's slot count and a bank slot's price are in the Forever guides; the dataset holds none"
	apRun(t, "bag-bank-space-wordings", "Offline bag and bank space: slots, timing and bank slot price", []fqCase{
		{q: "How many bag slots do I get at the start and how do I get more?", class: "WARRIOR", level: 10, want: []string{apBagLine, "no bag slot count"}, guide: true, src: apBagSrc, ref: "dataset: no backpack or bag slot count", data: bag},
		{q: "When should I buy my first bigger bag?", class: "WARRIOR", level: 12, want: []string{apBagLine}, guide: true, src: apBagSrc, ref: "dataset: no bag timing rule", data: bag},
		{q: "When should I buy bank bag slots?", class: "WARRIOR", level: 30, want: []string{apBagLine, "no bank slot price"}, guide: true, src: apBagSrc, ref: "dataset: no bank slot price", data: bag},
		{q: "How many bank slots does a character have?", class: "WARRIOR", level: 40, want: []string{apBagLine, "bank"}, guide: true, src: apBagSrc, ref: "dataset: no bank size", data: bag},
		{q: "What is the biggest bag I can buy at level 20?", class: "WARRIOR", level: 20, want: []string{apBagLine}, guide: true, src: apBagSrc, ref: "dataset: no bag slot count", data: bag},
		{q: "How much does a bank bag slot cost?", class: "WARRIOR", level: 40, want: []string{apBagLine, "no bank slot price"}, guide: true, src: apBagSrc, ref: "dataset: no bank slot price", data: bag},
	})
}
