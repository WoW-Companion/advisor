package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/learn"
)

// The offline druid form, warrior stance, mage teleport and portal, class reagent and ammo, class mount and fishing and cooking recipe source recheck: what the advisor puts in front of the model when a
// player asks, in words the earlier benchmarks did not use, at what level a druid takes a form or a warrior a stance, which mage spell takes a group to a city, which warlock stone a level makes, what a class
// spell needs to cast, which ammunition a level fires, how a class mount is had, and where a fishing or cooking rank, book, quest or recipe is learned, beside the dataset's rows (class_spells: name, rank, level;
// items class 6; profession_tiers; recipes, trainer_spells, recipe_items) and the game's own rules the earlier benchmarks cite (the Forever class and profession guides, read live: no browser was used, so a guide
// value is checked only as "the advisor offers the guide lookup and states no figure the dataset lacks"). The dataset holds no spell reagent table, no class quest line, no class mount spell, no Beast Training
// row and no recipe item vendor for a cooking recipe; a row for such a value is a data finding, marked "(data)". A row marked "before" gave the model no line, a wrong line or a line about another topic
// before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	acStoneSrc  = "dataset class_spells (Create Healthstone, Create Soulstone, Create Firestone, Create Spellstone: rank, level); game: Forever warlock guides (the stones a warlock makes)"
	acMountSrc  = "dataset class_spells (no Summon Warhorse, Summon Charger, Summon Felsteed or Summon Dreadsteed row), quests_observed (no class mount quest); game: Forever paladin and warlock class mount pages"
	acRecipeSrc = "dataset recipes (learned_from, learn_skill, learn_skill_source), trainer_spells, trainers, recipe_items, items (name)"

	acReagentLine = "Class reagents, soul shards, totems and rituals: the game data holds no spell reagent table"
	acKeysLine    = "Dungeon keys and attunements:"
	acAmmoLine    = "Ammunition (items class 6"
	acTrainerHead = " trainers (from the game data"
)

// ---- druid forms and warrior stances ----

// TestOfflineBenchmarkFormStanceWordings: a druid's form named by the animal it makes ("become a bear", "turn into a cat") and a warrior's stance asked by its place in the order, not by its name; the
// quest a form or stance is learned from is no row of the dataset.
func TestOfflineBenchmarkFormStanceWordings(t *testing.T) {
	forms := []string{mwGroupLine, mwFirst(t, "DRUID", "Bear Form"), mwFirst(t, "DRUID", "Cat Form"), mwFirst(t, "DRUID", "Aquatic Form"), mwFirst(t, "DRUID", "Travel Form")}
	stances := []string{mwGroupLine, mwFirst(t, "WARRIOR", "Defensive Stance"), mwFirst(t, "WARRIOR", "Berserker Stance")}
	mwRun(t, "form-stance-wordings", "Offline druid forms and warrior stances: asked by the animal or by the order", []mwCase{
		{q: "At what level can a druid become a bear?", side: "Horde", class: "DRUID", spells: []mwSpell{{"DRUID", "Bear Form", 0}}, game: "Bear Form at level 10", src: mwSpellSrc, before: true},
		{q: "What level can I turn into a cat as a druid?", side: "Horde", class: "DRUID", spells: []mwSpell{{"DRUID", "Cat Form", 0}}, game: "Cat Form at level 20", src: mwSpellSrc, before: true},
		{q: "When does a druid shift into a dire bear?", side: "Horde", class: "DRUID", spells: []mwSpell{{"DRUID", "Dire Bear Form", 0}}, game: "Dire Bear Form at level 40", src: mwSpellSrc, before: true},
		{q: "Do I need a quest to shapeshift into a cat?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Cat Form", 0}}, want: []string{stRule}, guide: 1, game: "Cat Form is taught after a class quest at level 20", src: mwSpellSrc, before: true},
		{q: "When does a druid get a swim form?", side: "Horde", class: "DRUID", want: forms[:1], game: "Aquatic Form at level 16", src: mwGroupSrc},
		{q: "At what level do druids get a faster running form?", side: "Horde", class: "DRUID", want: forms[:1], game: "Travel Form at level 30", src: mwGroupSrc},
		{q: "Which druid form do I get at level 20?", side: "Alliance", class: "DRUID", want: []string{mwFirst(t, "DRUID", "Cat Form")}, game: "Cat Form at level 20", src: mwSpellSrc},
		{q: "When do I get my third warrior stance?", side: "Horde", class: "WARRIOR", want: stances, game: "Berserker Stance at level 30", src: stGroupSrc},
		{q: "Which stance do I get at 30?", side: "Alliance", class: "WARRIOR", want: stances, game: "Berserker Stance at level 30", src: stGroupSrc},
		{q: "How do I unlock Berserker Stance?", side: "Horde", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Berserker Stance", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the level 30 Berserker Stance class quest; quests_observed holds no Warrior quest", game: "Berserker Stance at level 30 after a class quest", src: stSpellSrc},
		{q: "Who gives the warrior stance quest?", side: "Horde", class: "WARRIOR", want: []string{cqClassLine}, guide: 1, data: "game: the stance quest givers (Forever warrior guides); quests_observed holds no Warrior quest", game: "a warrior class trainer of the home city gives each stance quest", src: stSpellSrc},
		{q: "Is the Defensive Stance quest at level 10?", side: "Alliance", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Defensive Stance", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the level 10 Defensive Stance quest; quests_observed holds no Warrior quest", game: "Defensive Stance at level 10", src: stSpellSrc},
	})
}

// ---- mage teleports and portals ----

// TestOfflineBenchmarkMagePortalWordings: a mage's Portal asked for by the group it takes to a city, a Teleport written with no colon, and the reagent and the trainer of one; none of them is a zone's level or a
// dungeon's door.
func TestOfflineBenchmarkMagePortalWordings(t *testing.T) {
	mwRun(t, "mage-portal-wordings", "Offline mage teleports and portals: asked by what they do", []mwCase{
		{q: "Which mage spell takes my group to Stormwind?", side: "Alliance", class: "MAGE", want: []string{mwCity(t, "Stormwind", "Alliance")}, not: []string{stZone}, game: "Portal: Stormwind at level 40", src: mwSpellSrc, before: true},
		{q: "What spell opens a gate to Orgrimmar?", side: "Horde", class: "MAGE", want: []string{mwCity(t, "Orgrimmar", "Horde")}, not: []string{acKeysLine}, game: "Portal: Orgrimmar at level 40; no dungeon door", src: mwSpellSrc, before: true},
		{q: "Which mage level gets the spell that sends the party to Undercity?", side: "Horde", class: "MAGE", want: []string{mwCity(t, "Undercity", "Horde")}, not: []string{stZone}, game: "Portal: Undercity at level 40", src: mwSpellSrc, before: true},
		{q: "What level for Teleport Ironforge?", side: "Alliance", class: "MAGE", spells: []mwSpell{{"MAGE", "Teleport: Ironforge", 0}}, not: []string{stZone}, game: "Teleport: Ironforge at level 20; no zone", src: mwSpellSrc, before: true},
		{q: "When do I get to teleport to Ironforge?", side: "Alliance", class: "MAGE", want: []string{mwCity(t, "Ironforge", "Alliance")}, game: "Teleport: Ironforge at level 20", src: mwSpellSrc},
		{q: "What mage level lets me portal to Darnassus?", side: "Alliance", class: "MAGE", want: []string{mwCity(t, "Darnassus", "Alliance")}, not: []string{stZone}, game: "Portal: Darnassus at level 50", src: mwSpellSrc, before: true},
		{q: "Where does a mage learn Teleport: Thunder Bluff?", side: "Horde", class: "MAGE", spells: []mwSpell{{"MAGE", "Teleport: Thunder Bluff", 0}}, guide: 1, game: "the mage class trainer of a capital; Teleport: Thunder Bluff at level 30", src: stPortalSrc},
		{q: "Does an Alliance mage get Teleport: Orgrimmar?", side: "Alliance", class: "MAGE", spells: []mwSpell{{"MAGE", "Teleport: Orgrimmar", 0}}, want: []string{"A mage learns the spells of its own side's cities only", "This character is Alliance"}, game: "an Alliance mage has no Horde city spell", src: mwSideSrc},
		{q: "Can a mage teleport to Moonglade?", side: "Alliance", class: "MAGE", want: []string{"Say so when a destination asked about has no row above"}, game: "Teleport: Moonglade is a druid spell, no mage row", src: mwSideSrc},
		{q: "Is there a mage teleport to Shattrath?", side: "Alliance", class: "MAGE", want: []string{"Say so when a destination asked about has no row above"}, game: "no Shattrath row among the mage's spells", src: mwSideSrc},
		{q: "What rune does Portal: Stormwind consume?", side: "Alliance", class: "MAGE", want: []string{acReagentLine}, guide: 1, data: "game: Rune of Portals; the dataset has no spell reagent table", game: "a Portal needs a Rune of Portals", src: mwReagSrc},
		{q: "How many Runes of Teleportation does a teleport use?", side: "Alliance", class: "MAGE", want: []string{acReagentLine}, guide: 1, data: "game: one Rune of Teleportation a cast; the dataset has no spell reagent table", game: "a Teleport needs a Rune of Teleportation", src: mwReagSrc},
		{q: "Do mages need a reagent to teleport?", side: "Alliance", class: "MAGE", want: []string{acReagentLine}, guide: 1, data: "game: Rune of Teleportation; the dataset has no spell reagent table", game: "a Teleport needs a Rune of Teleportation", src: mwReagSrc},
	})
}

// ---- reagents, stones and class mounts ----

// TestOfflineBenchmarkStoneReagentWordings: a warlock's stone asked by what the spell makes, and what a class spell needs to be cast: the dataset holds the spell's level and no reagent.
func TestOfflineBenchmarkStoneReagentWordings(t *testing.T) {
	mwRun(t, "stone-reagent-wordings", "Offline warlock stones and class spell reagents: asked by what they make or need", []mwCase{
		{q: "When can warlocks make Healthstones?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Create Healthstone", 1}}, game: "Create Healthstone Rank 1 at level 10", src: acStoneSrc, before: true},
		{q: "What level does the warlock make a Soulstone?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Create Soulstone", 1}}, game: "Create Soulstone Rank 1 at level 18", src: acStoneSrc, before: true},
		{q: "What level can I create a Firestone?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Create Firestone", 1}}, game: "Create Firestone Rank 1 at level 28", src: acStoneSrc, before: true},
		{q: "At what level can a warlock conjure a Spellstone?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Create Spellstone", 1}}, game: "Create Spellstone Rank 1 at level 36", src: acStoneSrc, before: true},
		{q: "Can a mage make a Healthstone?", side: "Alliance", class: "MAGE", not: []string{"Create Healthstone (warlock)"}, game: "a mage has no Healthstone: no warlock spell is given for a mage's question", src: acStoneSrc},
		{q: "Does Soulstone Resurrection need a shard?", side: "Horde", class: "WARLOCK", want: []string{acReagentLine}, guide: 1, data: "game: a Soul Shard makes the Soulstone; the dataset has no spell reagent table", game: "Create Soulstone uses a Soul Shard", src: mwReagSrc},
		{q: "How many soul shards can a warlock carry?", side: "Horde", class: "WARLOCK", want: []string{acReagentLine}, guide: 1, data: "game: shards are an item with a stack size; the dataset holds no stack size or soul shard rule", game: "shards are kept in the bags (Soul Pouch)", src: mwReagSrc},
		{q: "What reagent does Divine Intervention need?", side: "Alliance", class: "PALADIN", want: []string{acReagentLine}, guide: 1, data: "game: Symbol of Divinity; the dataset has no spell reagent table", game: "Divine Intervention needs a Symbol of Divinity", src: mwReagSrc},
		{q: "What reagent do druids need for Rebirth?", side: "Horde", class: "DRUID", want: []string{acReagentLine}, guide: 1, data: "game: Maple Seed; the dataset has no spell reagent table", game: "Rebirth needs a Maple Seed", src: mwReagSrc},
		{q: "Which reagent does Arcane Brilliance use?", side: "Alliance", class: "MAGE", want: []string{acReagentLine}, guide: 1, data: "game: Arcane Powder; the dataset has no spell reagent table", game: "Arcane Brilliance needs Arcane Powder", src: mwReagSrc},
		{q: "What does a shaman need for Reincarnation?", side: "Horde", class: "SHAMAN", want: []string{acReagentLine}, guide: 1, data: "game: an Ankh; the dataset has no spell reagent table", game: "Reincarnation needs an Ankh", src: mwReagSrc},
		{q: "What reagent is needed for Prayer of Fortitude?", side: "Alliance", class: "PRIEST", want: []string{acReagentLine}, guide: 1, data: "game: a Holy Candle (a Sacred Candle for the top rank); the dataset has no spell reagent table", game: "Prayer of Fortitude needs a Holy Candle, a Sacred Candle at the top rank", src: mwReagSrc},
		{q: "Do rogues need a reagent for Distract?", side: "Alliance", class: "ROGUE", want: []string{acReagentLine}, guide: 1, data: "game: no reagent (Distract); the dataset has no spell reagent table", game: "Distract needs no reagent", src: mwReagSrc},
	})
}

// TestOfflineBenchmarkClassMountWordings: how a class mount is had asked in other words: the dataset holds no mount spell, class mount quest or mount cost, so the advisor says so and a guide page may be read.
func TestOfflineBenchmarkClassMountWordings(t *testing.T) {
	mwRun(t, "class-mount-wordings", "Offline class mounts: the paladin and warlock mounts asked in other words", []mwCase{
		{q: "Where do I learn the paladin Charger spell?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine}, guide: 1, data: "game: the level 60 paladin mount quest; the dataset has no Summon Charger row", game: "Summon Charger after a class quest at level 60", src: acMountSrc},
		{q: "What quest do I do for the paladin charger?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine, cqClassLine}, guide: 1, data: "game: the level 60 paladin mount quest chain; the dataset holds no such quest", game: "the Charger quest chain at level 60", src: acMountSrc},
		{q: "Which class gets the Dreadsteed?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine}, guide: 1, data: "game: the warlock's level 60 mount; the dataset has no Summon Dreadsteed row", game: "the warlock's Dreadsteed at level 60", src: acMountSrc},
		{q: "Which class gets a mount quest at level 40?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine, cqClassLine}, guide: 1, data: "game: the level 40 warlock and paladin mount quests; the dataset holds no such quest", game: "the warlock's and paladin's level 40 mount quests", src: acMountSrc},
		{q: "What is the paladin Summon Warhorse quest?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine, cqClassLine}, guide: 1, data: "game: the level 40 paladin mount quest chain; the dataset holds no such quest", game: "the Warhorse quest chain at level 40", src: acMountSrc},
		{q: "Where do I learn Beast Training?", side: "Alliance", class: "HUNTER", guide: 1, data: "game: Beast Training is a hunter ability learned at level 10; class_spells has no such row", game: "a hunter learns pet training at level 10 from the class trainer", src: mwSpellSrc},
	})
}

// ---- ammunition ----

// TestOfflineBenchmarkAmmoWordings: the arrows and bullets a level fires asked as "can use", "buy for a gun" and "who needs ammo": the highest ammo a level can use is the dataset's item row, and the rule of which
// weapon fires which ammo is the game's.
func TestOfflineBenchmarkAmmoWordings(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q, class, side string
		level          int
		sub            int64
		word           string
		rule           string
		before         bool
	}{
		{q: "Which arrows can I use at level 25?", class: "HUNTER", side: "Horde", level: 25, sub: 2, word: "arrows"},
		{q: "Which ammo do I buy for a gun at level 40?", class: "HUNTER", side: "Alliance", level: 40, sub: 3, word: "bullets"},
		{q: "What bullets can a level 20 rogue use?", class: "ROGUE", side: "Alliance", level: 20, sub: 3, word: "bullets"},
		{q: "Which arrows are best for a level 30 hunter?", class: "HUNTER", side: "Horde", level: 30, sub: 2, word: "arrows"},
		{q: "What ammo does a hunter need for a crossbow?", class: "HUNTER", side: "Horde", level: 40, rule: "a bow or crossbow fires arrows"},
		{q: "Do hunters use arrows with guns?", class: "HUNTER", side: "Horde", level: 40, rule: "a gun fires bullets"},
		{q: "Can warriors use arrows?", class: "WARRIOR", side: "Alliance", level: 40, rule: "only a hunter, rogue or warrior fires ammo"},
		{q: "Do mages need ammo for a wand?", class: "MAGE", side: "Alliance", level: 40, rule: "a wand need none"},
	} {
		facts := cqFacts(tc.q, tc.side, tc.class, 60, nil)
		bad, ref := "", ""
		if !strings.Contains(facts, acAmmoLine) {
			bad = "no ammunition line"
		}
		if tc.sub != 0 {
			ref = fmt.Sprintf("The highest %s the data lists at level %d: %s", tc.word, tc.level, srsBest(t, tc.sub, int64(tc.level)))
			if bad == "" && !strings.Contains(facts, ref) {
				bad = "the highest ammo is not the dataset's"
			}
		} else {
			ref = "the game's rule: " + tc.rule
			if bad == "" && !strings.Contains(facts, tc.rule) {
				bad = "no " + tc.rule
			}
		}
		out = append(out, prRow(tc.q, ptxAround(facts, "Ammunition"), ref, srsAmmoSrc, tc.before, bad))
	}
	finish(t, "ammo-wordings", "Offline ammunition: which ammo a level fires and which weapon fires which", out)
}

// ---- fishing and cooking sources ----

// TestOfflineBenchmarkFishingCookingRankSources: where a rank, its book or its quest is learned, asked as "a quest to learn", "who sells the Expert Cookbook" or "the Expert Fishing book": the trainer rows name
// the place, the book or the quest, and an unknown rank is said to have no row.
func TestOfflineBenchmarkFishingCookingRankSources(t *testing.T) {
	tr := func(q, prof, tier, side string, before bool, extra ...string) ckCase {
		r := ckTier(t, prof, tier, side)
		return ckCase{q: q, ref: fmt.Sprintf("dataset %s %s for %s (%s): %s", tier, prof, side, r.how, strings.Join(r.who, "; ")), src: ckTierSrc, facts: rkFacts(side),
			want: append(append([]string{prof + acTrainerHead}, r.who...), extra...), before: before}
	}
	ckRun(t, "fishing-cooking-rank-sources", "Offline fishing, cooking and first aid ranks: where the book or the quest is", []ckCase{
		tr("Is there a quest to learn Artisan Cooking?", "Cooking", "Artisan", "Horde", true, "Clamlette Surprise quest"),
		tr("Who sells the Expert Cookbook?", "Cooking", "Expert", "Horde", true, "Expert Cookbook"),
		tr("Where do I get the Expert Cookbook as an Alliance cook?", "Cooking", "Expert", "Alliance", true, "Expert Cookbook"),
		tr("Is there a quest to learn Artisan Fishing?", "Fishing", "Artisan", "Alliance", true, "Nat Pagle, Angler Extreme quest"),
		tr("Where do I get the Expert Fishing book?", "Fishing", "Expert", "Alliance", true, "Expert Fishing - The Bass and You book"),
		tr("Where do I get the Expert First Aid book?", "First Aid", "Expert", "Alliance", true, "Expert First Aid - Under Wraps book"),
		tr("Is there a quest to learn Artisan First Aid?", "First Aid", "Artisan", "Horde", true, "Triage quest"),
		tr("Where do I train Artisan Cooking?", "Cooking", "Artisan", "Alliance", false, "Clamlette Surprise quest"),
		{q: "Where do I learn Journeyman Cooking?", ref: "the dataset names no Journeyman Cooking trainer: a trainer teaches it", src: ckTierSrc, facts: rkFacts("Horde"),
			want: []string{"Journeyman: a Cooking trainer teaches it, the dataset names none"}},
		{q: "Where do I learn Apprentice Fishing?", ref: "no Apprentice row: a new character can learn it", src: ckTierSrc, facts: rkFacts("Horde"),
			want: []string{"Apprentice: no row in the data, no trainer named; a new character can learn it"}},
		{q: "Who trains Master Fishing?", ref: "the dataset has no Master rank for Fishing", src: ckTierSrc, facts: rkFacts("Alliance"),
			want: []string{"Master: the dataset has no Master rank for Fishing"}},
	})
}

// TestOfflineBenchmarkCookingRecipeSourceWordings: where a cooking recipe is learned, asked as "where is the recipe for X learned", for dishes the earlier benchmarks did not name: a trainer the rows name, else the
// recipe item that teaches it; the skill it needs is the trainer's or item's own, "about" where the dataset estimates it.
func TestOfflineBenchmarkCookingRecipeSourceWordings(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, name := range []string{"Roasted Kodo Meat", "Soothing Turtle Bisque", "Crispy Lizard Tail", "Savory Deviate Delight", "Hot Smoked Bass", "Kaldorei Spider Kabob", "Dig Rat Stew", "Lean Venison",
		"Boiled Clams", "Goldthorn Tea", "Herb Baked Egg", "Egg Nog"} {
		rec := rmRecipe(t, name)
		prof := text(rec["skill_line_name"])
		need, est := rmNeed(t, rec)
		names, byProf := rmNamedTrainers(t, rec)
		var items []string
		for _, ri := range rmRows(t, "recipe_items", "teaches_spell_id", num(rec["spell_id"])) {
			for _, it := range rmRows(t, "items", "id", num(ri["item_id"])) {
				items = append(items, text(it["name"]))
			}
		}
		res, err := learn.Find(rmChar("Horde", 60), ds, nil, name)
		wantNeed := fmt.Sprintf("It needs %s%s %d.", map[bool]string{true: "about ", false: ""}[est], prof, need)
		ok := err == nil && (need == 0 || strings.Contains(res.Text, wantNeed))
		var ref, dataNote string
		switch {
		case len(names) > 0 && !byProf:
			ok = ok && strings.Contains(res.Text, "Learn it from ")
			named := false
			for _, n := range names {
				named = named || strings.Contains(res.Text, n)
			}
			ok = ok && named
			ref = fmt.Sprintf("a trainer the rows name (%s); %s", strings.Join(names, ", "), wantNeed)
		case len(items) > 0:
			ok = ok && strings.Contains(res.Text, "learned from the recipe item "+items[0]) && !strings.Contains(strings.ToLower(res.Text), "learn it from ")
			ref = fmt.Sprintf("recipe item %q teaches it; %s", items[0], wantNeed)
		case len(names) > 0 && text(rec["learned_from"]) != "item":
			ok = ok && strings.Contains(res.Text, "Learn it from ")
			ref = fmt.Sprintf("no recipe item row: a named trainer of the profession; %s", wantNeed)
		default:
			ok = ok && strings.Contains(res.Text, "learned from a recipe item")
			ref = "the recipe row says a recipe item teaches it, with no item row: " + wantNeed
			dataNote = "the dataset's recipe_items hold no item row for this recipe: no item name or place"
		}
		row := benchRow{fmt.Sprintf("Where is the recipe for %s learned? (%s)", name, prof), strings.ReplaceAll(firstLine(res.Text), "\n", " "), ref, acRecipeSrc, resultIf(ok, "a source or a skill other than the rows give")}
		switch {
		case ok && dataNote != "":
			row.result = "differ (data): " + dataNote
		case ok && est:
			row.result = "differ (data): the skill is the dataset's own estimate (learn_skill_source estimate); the guides hold the game's skill"
		}
		out = append(out, row)
	}
	finish(t, "cooking-recipe-source-wordings", "Offline cooking recipes: where each is learned, asked of dishes not named before", out)
}
