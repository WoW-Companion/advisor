package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline gold and money, honor and PvP rank, profession specialisation, consumable buff, spell rank training, and tabard and heirloom recheck: what the advisor puts in front of the model when a player asks,
// beside the dataset's rows (class_spells ranks and levels; items with price, binding, required level and slot; recipes with their learn skill) and the wow-professions Forever leveling guides' recorded skill ranges.
// The dataset holds no gold target, riding or training price, honor point, rank, rank requirement or title, specialisation row, consumable duration, stacking or category rule, tabard effect or heirloom row, so a
// question that asks one must carry the line that says so; what it does hold (a spell rank's level, an item's price, binding and level, a recipe's skill) must be what is stated. A row marked "(data)" asks a value
// the game has and the dataset lacks: a data finding that does not fail the run. A row marked "before" gave the model a wrong line, noise, or none before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables. No network and no browser.

const (
	gbGoldSrc   = "dataset: no gold target, riding or training price, repair cost, gold cap or respec cost; items buy_price and sell_price; class_spells hold levels only"
	gbHonorSrc  = "dataset: no honor, rank, rank requirement, title or honor vendor; rank pieces are item rows (required level, class mask, binding)"
	gbSpecSrc   = "dataset: no specialisation, branch or specialisation trainer row; the Forever guides record skill ranges and materials only"
	gbBuffSrc   = "dataset: items hold no effect, duration, category or stacking rule; recipes hold the skill; the Forever Alchemy and Cooking guides record skill ranges and materials only"
	gbSpellSrc  = "dataset class_spells (spell, class, rank, level)"
	gbTabardSrc = "dataset items (the four tabard rows: slot 19, binding, buy_price), no reputation or effect column; no item of heirloom quality (quality 7)"
)

// gbFacts is every facts line the advisor adds for a question of these areas, in the order the ask path adds them.
func gbFacts(q string, c character.Character) string { return gbFactsOf(q, c, false) }

// gbBuffFacts is gbFacts with the lines of the consumables a question names, which scan the item names and cost most of the time of a row.
func gbBuffFacts(q string, c character.Character) string { return gbFactsOf(q, c, true) }

func gbFactsOf(q string, c character.Character, consumables bool) string {
	ts, rz := tsStore(), rzStoreOnce()
	named := ""
	if consumables {
		named = ask.ConsumableFacts(rz, q)
	}
	var parts []string
	for _, f := range []string{
		ask.StandingFacts(c, q), ask.ItemTooltipFacts(rz, q), ask.ItemSlotFacts(rz, q), ask.RecipeSkillFacts(ts, q), ask.SkillColorFacts(ts, q), ask.MaterialUseFacts(ts, q), ask.ProfessionToolFacts(ts, q),
		named, ask.ConsumableTierFacts(c, rz, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.ProfessionTrainerFacts(c, ts, q), ask.ProfessionRankFacts(c, ts, q), ask.ProfessionSlotFacts(ts, q),
		ask.SpellFacts(c, rz, q), ask.EffectFacts(c, rz, q), ask.XPFacts(c, q), ask.TrainerWhereFacts(c, q), ask.ProfessionQuestFacts(ts, q), ask.NamedTrainerFacts(ts, q),
	} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func gbRun(t *testing.T, area, title string, cases []fqCase) {
	t.Helper()
	fqRunWith(t, area, title, cases, gbFacts)
}

func gbBuffRun(t *testing.T, area, title string, cases []fqCase) {
	t.Helper()
	fqRunWith(t, area, title, cases, gbBuffFacts)
}

// TestOfflineBenchmarkGoldMoneyWordings: gold wanted at a level, what training, riding, a mount, a bag, repairs and a talent reset cost, and how much gold a character may carry. The data holds an item's vendor price
// and no other price of the game.
func TestOfflineBenchmarkGoldMoneyWordings(t *testing.T) {
	gold, riding, fees := "Gold targets:", "Riding and mounts:", "Gold and fees:"
	gbRun(t, "gold-money-wordings", "Offline gold and money: what a level, a skill, a bag, a repair and a reset cost", []fqCase{
		{q: "How much gold should I have saved by level 40 for my mount?", level: 40, want: []string{gold, riding}, guide: true, src: gbGoldSrc, ref: "dataset: no gold target, mount price or riding cost; the advisor gives none"},
		{q: "How much money should I have at level 40?", level: 40, want: []string{gold}, guide: true, src: gbGoldSrc, ref: "dataset: no gold target for a level"},
		{q: "How much gold do I need to be fully prepared at level 60?", class: "WARRIOR", level: 60, want: []string{gold, "Level 60 preparation:"}, guide: true, src: gbGoldSrc, ref: "dataset: no gold target and no level 60 checklist"},
		{q: "How much does Apprentice Riding cost?", class: "WARRIOR", level: 40, want: []string{riding, "riding training cost"}, guide: true, src: gbGoldSrc, ref: "dataset: no riding trainer or price",
			data: "game: the Warcraft Wiki records the riding skill's price; the dataset holds none"},
		{q: "How much does a mount cost at level 40?", class: "WARRIOR", level: 40, want: []string{riding}, guide: true, src: gbGoldSrc, ref: "dataset: mount items hold a required level and binding, no vendor price row",
			data: "game: a mount's price is a vendor row the dataset lacks"},
		{q: "How much will it cost to train all my new spells at level 30?", class: "PRIEST", level: 30, want: []string{"Class trainer prices:", "Learned at level 30 by a priest"}, src: gbGoldSrc, ref: "dataset class_spells: the spells learned at level 30, no training cost",
			data: "game: a class trainer charges per spell; the dataset holds no price"},
		{q: "How much does a Linen Bag cost?", class: "WARRIOR", level: 30, want: []string{"Linen Bag: item level 5", "sells to a vendor for 2s each (200 copper)"}, guide: true, src: gbGoldSrc, ref: "dataset items: Linen Bag sell price 2s (200 copper), item level 5"},
		{q: "How much does it cost to reset talents?", class: "WARRIOR", level: 60, want: []string{fees, "no talent respec cost"}, guide: true, src: gbGoldSrc, ref: "dataset: no respec cost", data: "game: the respec price rises with each reset; the dataset holds none"},
		{q: "What does it cost to repair my gear?", class: "WARRIOR", level: 40, want: []string{fees, "no repair cost"}, guide: true, src: gbGoldSrc, ref: "dataset: no repair cost or rate", data: "game: the repair rate is not in the dataset"},
		{q: "Can I carry more than 200 gold?", class: "WARRIOR", level: 40, want: []string{fees, "no gold cap"}, guide: true, before: true, src: gbGoldSrc, ref: "dataset: no gold cap", data: "game: the gold cap is not in the dataset"},
	})
}

// TestOfflineBenchmarkHonorRankWordings: the honor a rank asks, the gear a rank buys, what the Insignia does, how honor decays and how fast a rank is reached, and the level and class of a rank piece by name.
func TestOfflineBenchmarkHonorRankWordings(t *testing.T) {
	honor := "Honor and PvP ranks:"
	gbRun(t, "honor-rank-wordings", "Offline honor and PvP ranks: what a rank asks and gives", []fqCase{
		{q: "What rank do I need to buy Knight-Lieutenant gear?", class: "WARRIOR", level: 60, want: []string{honor, "no honor points, rank, rank requirement"}, guide: true, src: gbHonorSrc, ref: "dataset: no rank requirement for a piece",
			data: "game: the rank a piece asks is not in the dataset"},
		{q: "How many honor points do I need for rank 5?", class: "WARRIOR", level: 55, want: []string{honor}, guide: true, src: gbHonorSrc, ref: "dataset: no honor points per rank", data: "game: the honor a rank asks is not in the dataset"},
		{q: "What is the first PvP rank and how do I get it?", class: "WARRIOR", level: 40, want: []string{honor}, guide: true, src: gbHonorSrc, ref: "dataset: no rank rows", data: "game: the first rank's title and rule are not in the dataset"},
		{q: "Does honor decay if I stop playing for a week?", class: "WARRIOR", level: 60, want: []string{honor}, guide: true, src: gbHonorSrc, ref: "dataset: no honor rule", data: "game: honor decay is not in the dataset"},
		{q: "Can I reach rank 10 in a month?", class: "WARRIOR", level: 60, want: []string{honor}, guide: true, before: true, src: gbHonorSrc, ref: "dataset: no honor or rank rule", data: "game: the pace of a rank is not in the dataset"},
		{q: "How fast can I get to rank 10 in the Horde?", class: "WARRIOR", level: 60, want: []string{honor}, guide: true, src: gbHonorSrc, ref: "dataset: no honor or rank rule", data: "game: the pace of a rank is not in the dataset"},
		{q: "What level do I need to wear Legionnaire's Mail Cinch?", class: "WARRIOR", level: 60, want: []string{"Legionnaire's Mail Cinch: item level 60; requires level 55", "only shamans can use it", "Bind on Pickup"}, guide: true, src: gbHonorSrc,
			ref: "dataset items: Legionnaire's Mail Cinch needs level 55, class mask 64 (shaman), binds on pickup"},
		{q: "What does the Insignia of the Alliance do?", class: "WARRIOR", level: 60, want: []string{honor, "Trinkets and on-use item cooldowns:"}, guide: true, src: gbHonorSrc, ref: "dataset: no Insignia row, no on-use effect", data: "game: the Insignia's effect is not in the dataset"},
		{q: "What does the PvP vendor sell for honor?", class: "WARRIOR", level: 60, want: []string{honor}, guide: true, src: gbHonorSrc, ref: "dataset: no honor vendor or price", data: "game: the honor vendor's list is not in the dataset"},
	})
}

// TestOfflineBenchmarkSpecialisationWordings: which branch a profession has, when one may be chosen, how it is learned and whether two may be held.
func TestOfflineBenchmarkSpecialisationWordings(t *testing.T) {
	spec := "Profession specializations:"
	gbRun(t, "specialisation-wordings", "Offline profession specialisations: branches, levels and trainers", []fqCase{
		{q: "Should I pick Armorsmith or Weaponsmith for blacksmithing?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no branch rows", data: "game: the branches of Blacksmithing are not in the dataset"},
		{q: "At what level can I choose a leatherworking specialization?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no specialisation level", data: "game: the level and skill a branch asks are not in the dataset"},
		{q: "Where do I learn Dragonscale Leatherworking?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no specialisation trainer", data: "game: the trainer of a branch is not in the dataset"},
		{q: "Can I switch from Gnomish to Goblin engineering later?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no specialisation rule", data: "game: the switching rule is not in the dataset"},
		{q: "Is Tribal or Elemental leatherworking better?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no branch rows to compare"},
		{q: "How do I become a Goblin Engineer?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no specialisation quest or trainer", data: "game: the quest chain of a branch is not in the dataset"},
		{q: "Can I be both an Armorsmith and a Weaponsmith?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no specialisation rule", data: "game: the exclusive choice is not in the dataset"},
		{q: "How much does it cost to unlearn a profession specialization?", class: "WARRIOR", want: []string{spec}, guide: true, src: gbSpecSrc, ref: "dataset: no specialisation cost", data: "game: the unlearn price is not in the dataset"},
	})
}

// TestOfflineBenchmarkConsumableBuffWordings: how long a flask, elixir or food buff lasts, whether two stack, whether one survives death or a log out, and which category a consumable is. The recipe rows hold the skill
// an elixir or a dish is learned at, which the Forever guides' steps start at or after.
func TestOfflineBenchmarkConsumableBuffWordings(t *testing.T) {
	pot, food := "Potions, elixirs and flasks:", "Cooking fires and food effects:"
	dur := "game: the duration and stacking rule are in the Warcraft Wiki; the dataset holds none"
	gbBuffRun(t, "consumable-buff-wordings", "Offline flasks, elixirs and food: duration, stacking, death and category", []fqCase{
		{q: "Can I have a flask and an elixir active at the same time?", class: "MAGE", level: 60, want: []string{pot}, guide: true, src: gbBuffSrc, ref: "dataset: no stacking rule", data: dur},
		{q: "How many elixirs can I have on at once?", class: "MAGE", level: 60, want: []string{pot}, guide: true, src: gbBuffSrc, ref: "dataset: no active limit", data: dur},
		{q: "Can I use a guardian elixir and a battle elixir together?", class: "MAGE", level: 60, want: []string{pot}, guide: true, src: gbBuffSrc, ref: "dataset: no battle or guardian category", data: dur},
		{q: "How long does Flask of Supreme Power last and does it survive death?", class: "MAGE", level: 60, want: []string{pot}, guide: true, src: gbBuffSrc, ref: "dataset: no duration, no death rule", data: dur},
		{q: "Does Elixir of the Sages last through logout?", class: "MAGE", level: 60, want: []string{pot}, guide: true, src: gbBuffSrc, ref: "dataset: no log out rule", data: dur},
		{q: "Is Spirit of Zanza a flask or elixir?", class: "MAGE", level: 60, want: []string{pot}, guide: true, before: true, src: gbBuffSrc, ref: "dataset: no category", data: dur},
		{q: "Does Well Fed from two different foods stack?", class: "MAGE", level: 60, want: []string{food, "what Well Fed gives"}, not: []string{"Stack size:"}, guide: true, before: true, src: gbBuffSrc, ref: "dataset: no food effect; a buff's stacking is no item stack size", data: dur},
		{q: "Does a new food replace the old Well Fed buff?", class: "MAGE", level: 60, want: []string{food, "what Well Fed gives"}, not: []string{"Stack size:"}, guide: true, src: gbBuffSrc, ref: "dataset: no food effect", data: dur},
		{q: "Do I lose my elixir buffs when I die?", class: "MAGE", level: 60, want: []string{pot, "Death and resurrection:"}, guide: true, src: gbBuffSrc, ref: "dataset: no death rule for a buff", data: dur},
		{q: "At what Alchemy skill can I make Elixir of Wisdom?", class: "MAGE", level: 40, want: []string{"made by Alchemy recipe Elixir of Wisdom (skill 80, the data's own estimate)"}, src: gbBuffSrc,
			ref: "dataset recipes: Elixir of Wisdom learned at about 80 (an estimate); the Forever Alchemy guide crafts it from 90 to 120"},
		{q: "What alchemy skill does Elixir of Fire Power need?", class: "MAGE", level: 40, want: []string{"made by Alchemy recipe Elixir of Fire Power (skill 125, the data's own estimate)", "requires level 18"}, src: gbBuffSrc,
			ref: "dataset recipes: Elixir of Fire Power about 125 (an estimate); the Forever Alchemy guide crafts it from 150 to 165"},
		{q: "What skill do I need to cook Nightfin Soup?", class: "MAGE", level: 60, want: []string{"Nightfin Soup (Cooking): It needs Cooking 250", "Artisan rank, trained from character level 35"}, src: gbBuffSrc,
			ref: "dataset recipes: Nightfin Soup needs Cooking 250 (Artisan); the Forever Cooking guide crafts it from 285 to 300"},
	})
}

// TestOfflineBenchmarkSpellRankWordings: the level a named rank of a class spell is learned at, how many ranks a spell has and which is the highest at a level, from class_spells. A spell written short (PW:S) is the
// spell; a spell that shares its name with a recipe (Corruption) gets no crafting line.
func TestOfflineBenchmarkSpellRankWordings(t *testing.T) {
	lead := "Class spell levels (class_spells: the level a rank becomes learnable"
	gbRun(t, "spell-rank-wordings", "Offline spell rank training: the level of a named rank", []fqCase{
		{q: "At what level do I learn Fireball rank 3?", class: "MAGE", level: 20, want: []string{lead, "Fireball (mage): Rank 1 level 1; Rank 2 level 6; Rank 3 level 12", "Rank 3: level 12"}, src: gbSpellSrc, ref: "class_spells: Fireball Rank 3 at level 12"},
		{q: "What level is Frostbolt rank 4?", class: "MAGE", level: 40, want: []string{"Rank 4 level 20", "Rank 4: level 20"}, src: gbSpellSrc, ref: "class_spells: Frostbolt Rank 4 at level 20"},
		{q: "When do I learn Heroic Strike rank 4?", class: "WARRIOR", level: 30, want: []string{"Heroic Strike (warrior)", "Rank 4: level 24"}, src: gbSpellSrc, ref: "class_spells: Heroic Strike Rank 4 at level 24"},
		{q: "What level is PW:S rank 4?", class: "PRIEST", level: 40, want: []string{"Power Word: Shield (priest)", "Rank 4: level 24"}, before: true, src: gbSpellSrc, ref: "class_spells: Power Word: Shield Rank 4 at level 24"},
		{q: "What level do I get Corruption rank 3?", class: "WARLOCK", level: 40, want: []string{"Corruption (warlock)", "Rank 3: level 24"}, not: []string{"Crafting uses"}, before: true, src: gbSpellSrc,
			ref: "class_spells: Corruption Rank 3 at level 24; the Blacksmithing recipe of the same name is no answer"},
		{q: "What level is Charge rank 2?", class: "WARRIOR", level: 40, want: []string{"Charge (warrior): Rank 1 level 4; Rank 2 level 26; Rank 3 level 46", "Rank 2: level 26"}, src: gbSpellSrc, ref: "class_spells: Charge Rank 2 at level 26"},
		{q: "When do I get Fireball rank 13?", class: "MAGE", level: 40, want: []string{"12 ranks, the highest Rank 12 at level 60", "There is no Rank 13"}, src: gbSpellSrc, ref: "class_spells: Fireball has 12 ranks"},
		{q: "What rank of Frostbolt should I have at level 40?", class: "MAGE", level: 40, want: []string{"At level 40 the highest rank learnable is Rank 7 (level 38)", "Rank 8, comes at level 44"}, src: gbSpellSrc, ref: "class_spells: Frostbolt Rank 7 at 38, Rank 8 at 44"},
		{q: "What level do I get Greater Heal?", class: "PRIEST", level: 30, want: []string{"Greater Heal (priest): Rank 1 level 40; Rank 2 level 46; Rank 3 level 52; Rank 4 level 58; Rank 5 level 60"}, src: gbSpellSrc, ref: "class_spells: Greater Heal Rank 1 at level 40, five ranks"},
		{q: "What level is Chain Heal rank 1?", class: "SHAMAN", level: 40, want: []string{"Chain Heal (shaman): Rank 1 level 40; Rank 2 level 46; Rank 3 level 54", "Rank 1: level 40"}, src: gbSpellSrc, ref: "class_spells: Chain Heal Rank 1 at level 40"},
		{q: "What level is Mortal Strike?", class: "WARRIOR", level: 40, want: []string{"Mortal Strike (warrior): Rank 1 level 40; Rank 2 level 48; Rank 3 level 54; Rank 4 level 60", "It is also a talent"}, src: gbSpellSrc, ref: "class_spells: Mortal Strike Rank 1 at level 40, also a talent"},
		{q: "Level for Shadow Word: Pain rank 5?", class: "PRIEST", level: 40, want: []string{"Shadow Word: Pain (priest)", "Rank 5: level 34"}, src: gbSpellSrc, ref: "class_spells: Shadow Word: Pain Rank 5 at level 34"},
	})
}

// TestOfflineBenchmarkTabardHeirloomWordings: a tabard named by its own name gets its price and binding from its row; what a tabard does for reputation or stats and whether heirlooms exist are no row of the dataset.
func TestOfflineBenchmarkTabardHeirloomWordings(t *testing.T) {
	vanity, heir := "Companion pets and vanity items:", "Heirlooms:"
	rep := "game: the reputation a tabard gives is not in the dataset"
	gbRun(t, "tabard-heirloom-wordings", "Offline tabards and heirlooms: price, binding, reputation and existence", []fqCase{
		{q: "How much does the Guild Tabard cost?", class: "WARRIOR", level: 40, want: []string{"Guild Tabard: item level 1", "charges 1g (10000 copper) for one", "binds to no one"}, guide: true, before: true, src: gbTabardSrc, ref: "dataset items: Guild Tabard buy_price 10000 (1g), no binding"},
		{q: "What does Tabard of Stormwind cost and is it soulbound?", class: "WARRIOR", level: 40, want: []string{"Tabard of Stormwind: item level 1", "Bind on Pickup", "no vendor sell price"}, before: true, src: gbTabardSrc, ref: "dataset items: Tabard of Stormwind binds on pickup, no price"},
		{q: "Can I wear a tabard over my chest armor for stats?", class: "WARRIOR", level: 60, want: []string{"Shirts and tabards:", "never replaces it"}, src: gbTabardSrc, ref: "dataset items: a tabard has its own slot (19) and no stats"},
		{q: "Does Tabard of the Argent Dawn give reputation?", class: "WARRIOR", level: 60, want: []string{"Reputation:", vanity}, guide: true, src: gbTabardSrc, ref: "dataset: no Argent Dawn tabard row, no reputation effect", data: rep},
		{q: "Which tabard gives reputation in dungeons?", class: "WARRIOR", level: 60, want: []string{"Shirts and tabards:", vanity}, guide: true, src: gbTabardSrc, ref: "dataset: no tabard reputation effect", data: rep},
		{q: "Does the Tabard of the Hand of A'dal do anything?", class: "WARRIOR", level: 60, want: []string{vanity, "no tabard or toy effect"}, src: gbTabardSrc, ref: "dataset: no tabard effect", data: "game: a tabard's effect is not in the dataset"},
		{q: "Do heirloom items exist in this game?", class: "WARRIOR", level: 40, want: []string{heir, "no item row of the heirloom quality"}, guide: true, before: true, src: gbTabardSrc, ref: "dataset: no item of quality 7", data: "game: whether heirlooms exist is no dataset row"},
		{q: "Is there an heirloom that gives bonus experience for leveling?", class: "WARRIOR", level: 20, want: []string{heir, "no bonus experience"}, not: []string{"Rested XP:"}, guide: true, before: true, src: gbTabardSrc, ref: "dataset: no heirloom row and no bonus experience",
			data: "game: whether heirlooms exist is no dataset row"},
		{q: "Can I buy heirloom armor to level faster?", class: "WARRIOR", level: 40, want: []string{heir, "no heirloom vendor"}, guide: true, before: true, src: gbTabardSrc, ref: "dataset: no heirloom vendor row", data: "game: whether heirlooms exist is no dataset row"},
	})
}
