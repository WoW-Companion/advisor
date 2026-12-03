package paths_test

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline enchant, weapon enchant, weapon buff, scroll and rune benchmark: what the advisor puts before the model when a player asks which Enchanting formulas a slot has and what a formula needs, about a
// weapon enchant by its short name (Crusader, Fiery Weapon, a Mongoose-style enchant the game's later builds add), which enchants take a material, what a sharpening stone, weightstone, oil, poison or scroll
// costs and needs, whether one goes on a weapon type, the engraving runes of Season of Discovery, and which enchant a class or role should use, beside the dataset's rows (testdata/consumables_snapshot: the
// Enchanting recipes, their reagents, the consumable items; testdata/tradeskills_snapshot: the Blacksmithing stones; testdata/recipelearn_snapshot: where a recipe is learned) and the Forever Enchanting
// guide's skill steps, with no network. The reference of a row is read from those rows, never from the advisor. The dataset holds no enchant effect, ranking, weapon type, rune slot or rune ability: a case on
// one checks that the advisor says so and names none from memory, and it is a data finding, marked "(data)". The game column is general game knowledge, qualitative only (the Forever guides and the
// Warcraft Wiki pages for each item; no browser was used). A row marked "before" gave the model no line, a wrong one or a Weapon Master line it never asked for before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	enFormulaSrc = "dataset recipes (Enchanting: name, learn_skill, learn_skill_source), recipe_reagents, items (reagent names); the slot of a formula is the word after \"Enchant\" in its name"
	enShortSrc   = "dataset recipes (Enchanting formulas \"Enchant Weapon - <name>\" and \"Enchant 2H Weapon - <name>\"); game: the weapon enchants of the Forever Enchanting guides and the Warcraft Wiki Enchanting pages"
	enAbsentSrc  = "dataset recipes: no Enchanting row for the name (the Classic-era data holds no Mongoose, Executioner or Lightning Speed formula; a later build adds them)"
	enMatSrc     = "dataset recipe_reagents (reagent_item_id), recipes (skill_line_name)"
	enItemSrc    = "dataset items (class 0: required_level, buy_price), recipes, vendor_sources"
	enGapSrc     = "the dataset holds no effect, weapon type, ranking, rune slot or rune ability (an item row has name, levels, binding and prices only); game: the Forever guides and the Warcraft Wiki page of each item"
	enQuietSrc   = "no such question: the line must not be added"
	enMasters    = "Weapon Masters of the character's faction"
	enNoCraft    = "Crafting uses ("
	enEnchants   = "Enchants and gems:"
	enConsumable = "Consumables (flasks, elixirs"
	enPotions    = "Potions, elixirs and flasks:"
	enRuneLine   = "Engraving runes:"
	enShortGone  = "(a weapon enchant): the data holds no Enchanting recipe named"
)

var (
	enOnce, enTSOnce   sync.Once
	enCache, enTSCache store.DataStore
)

// enStore is the consumables snapshot (Enchanting recipes, reagents and the consumable items) with the weapon skills and masters of the usability and places snapshots.
func enStore() store.DataStore {
	enOnce.Do(func() {
		enCache = store.New(ptxMix{store.DirSource(consDir), store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/world_snapshot")})
	})
	return enCache
}

// enTSStore is the tradeskills snapshot (every profession's recipes: the Blacksmithing stones) with the same weapon skills.
func enTSStore() store.DataStore {
	enTSOnce.Do(func() {
		enTSCache = store.New(ptxMix{store.DirSource(tsDir), store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/world_snapshot")})
	})
	return enTSCache
}

// enFactsOf is every facts line the advisor adds for a question of this benchmark's kinds, for a level 60 character of the class, in the order the ask path adds them.
func enFactsOf(ds store.DataStore) func(q, class string) string {
	return func(q, class string) string {
		c := ieChar(60)
		if class != "" {
			c.Class = class
		}
		var parts []string
		for _, f := range []string{ask.WeaponFacts(c, ds, q), ask.ItemTooltipFacts(ds, q), ask.RecipeSkillFacts(ds, q), ask.MaterialUseFacts(ds, q), ask.ConsumableFacts(ds, q), ask.LimitFacts(q), ask.SpellFacts(c, ds, q), ask.EffectFacts(c, ds, q)} {
			if f != "" {
				parts = append(parts, f)
			}
		}
		return strings.Join(parts, "\n")
	}
}

func enRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, enFactsOf(enStore()), area, title, cases)
}

func enRows(t *testing.T, ds store.DataStore, table, col string, v any) []store.Row {
	t.Helper()
	rows, err := ds.Filter(table, store.Range{Column: col, Min: v, Max: v})
	if err != nil {
		t.Fatalf("%s %s=%v: %v", table, col, v, err)
	}
	return rows
}

// enRec is the first recipe row of a name in the profession.
func enRec(t *testing.T, ds store.DataStore, name, prof string) store.Row {
	t.Helper()
	for _, r := range enRows(t, ds, "recipes", "name", name) {
		if text(r["skill_line_name"]) == prof {
			return r
		}
	}
	t.Fatalf("no %s recipe %q in the snapshot", prof, name)
	return nil
}

// enSkill is how the answer must say a recipe's skill: "(skill 300)", or "(skill 225, the data's own estimate)" for an estimated one.
func enSkill(r store.Row) string {
	n := num(r["learn_skill"])
	switch {
	case n <= 1:
		return ""
	case text(r["learn_skill_source"]) == "estimate":
		return fmt.Sprintf(" (skill %d, the data's own estimate)", n)
	}
	return fmt.Sprintf(" (skill %d)", n)
}

// enReagents are the materials a recipe row's reagent rows hold, "2 Righteous Orb, 4 Large Brilliant Shard".
func enReagents(t *testing.T, ds store.DataStore, r store.Row) string {
	t.Helper()
	var mats []string
	for _, rr := range enRows(t, ds, "recipe_reagents", "spell_id", num(r["spell_id"])) {
		it, err := ds.Get("items", num(rr["reagent_item_id"]))
		if err != nil {
			t.Fatalf("reagent item %d: %v", num(rr["reagent_item_id"]), err)
		}
		mats = append(mats, fmt.Sprintf("%d %s", max(num(rr["count"]), 1), text(it["name"])))
	}
	sort.Strings(mats)
	return strings.Join(mats, ", ")
}

// enFormula is the line the facts must carry for an Enchanting formula, from its row.
func enFormula(t *testing.T, name string) string {
	t.Helper()
	r := enRec(t, enStore(), name, "Enchanting")
	return fmt.Sprintf("- %s: an Enchanting recipe%s from %s", name, enSkill(r), enReagents(t, enStore(), r))
}

// enMoney is a price in the answer's words: 160 copper is "1s 60c", 50000 is "5g".
func enMoney(c int64) string {
	var parts []string
	if g := c / 10000; g > 0 {
		parts = append(parts, fmt.Sprintf("%dg", g))
	}
	if s := c % 10000 / 100; s > 0 {
		parts = append(parts, fmt.Sprintf("%ds", s))
	}
	if cp := c % 100; cp > 0 {
		parts = append(parts, fmt.Sprintf("%dc", cp))
	}
	return strings.Join(parts, " ")
}

// enItem is the item row of a name with the lowest id (the Classic item, not a Season of Discovery copy).
func enItem(t *testing.T, name string) store.Row {
	t.Helper()
	var best store.Row
	for _, r := range enRows(t, enStore(), "items", "name", name) {
		if best == nil || num(r["id"]) < num(best["id"]) {
			best = r
		}
	}
	if best == nil {
		t.Fatalf("no item %q in the snapshot", name)
	}
	return best
}

// enHeld are the markers the facts must carry for an item the data holds: its required level and its vendor price.
func enHeld(t *testing.T, name string) []string {
	t.Helper()
	it := enItem(t, name)
	want := []string{fmt.Sprintf("- %s: requires level %d", name, num(it["required_level"]))}
	if p := num(it["buy_price"]); p > 0 {
		want = append(want, "vendor price "+enMoney(p))
	}
	return want
}

// enFormulaCase is a question that names a formula: the facts carry its line, from the recipe row.
func enFormulaCase(t *testing.T, q, formula, game string, before bool) egCase {
	return egCase{q: q, want: []string{enFormula(t, formula)}, game: game, src: enFormulaSrc, before: before}
}

func enEnchantFormulaNamedCases(t *testing.T) (area, title string, cases []egCase) {
	return "enchant-formula-named", "Offline enchants: what a named formula needs, from the recipe rows", []egCase{
		enFormulaCase(t, "What do I need to make Enchant Weapon - Crusader?", "Enchant Weapon - Crusader", "Crusader is made from a formula at the top Enchanting skill", false),
		enFormulaCase(t, "What enchanting skill do I need for Enchant Weapon - Fiery Weapon?", "Enchant Weapon - Fiery Weapon", "Fiery Weapon is a mid-skill weapon enchant", false),
		enFormulaCase(t, "What does Enchant Weapon - Lifestealing need?", "Enchant Weapon - Lifestealing", "Lifestealing is a top-skill weapon enchant", false),
		enFormulaCase(t, "What are the materials for Enchant Weapon - Icy Chill?", "Enchant Weapon - Icy Chill", "Icy Chill is a weapon enchant", false),
		enFormulaCase(t, "At what skill can I make Enchant 2H Weapon - Superior Impact?", "Enchant 2H Weapon - Superior Impact", "a two-handed weapon enchant", false),
		enFormulaCase(t, "How much enchanting skill for Enchant Chest - Greater Stats?", "Enchant Chest - Greater Stats", "a chest enchant", false),
	}
}

func enEnchantFormulaAskedCases(t *testing.T) (area, title string, cases []egCase) {
	good := func(q, formula, game string, before bool) egCase {
		c := enFormulaCase(t, q, formula, game, before)
		c.want = append(c.want, enEnchants)
		return c
	}
	return "enchant-formula-asked", "Offline enchants: a named formula asked about without a how-to-make word", []egCase{
		good("Is Enchant Weapon - Crusader worth it?", "Enchant Weapon - Crusader", "Crusader's worth is a guide's ranking", true),
		good("Is Enchant Cloak - Greater Defense good for a tank?", "Enchant Cloak - Greater Defense", "a cloak enchant for tanks", true),
		good("Is Enchant Weapon - Lifestealing worth the materials?", "Enchant Weapon - Lifestealing", "Lifestealing's worth is a guide's ranking", false),
		good("Does Enchant Weapon - Unholy Weapon work on a two-hander?", "Enchant Weapon - Unholy Weapon", "Unholy Weapon fits a weapon", false),
	}
}

func enEnchantShortNamesCases(t *testing.T) (area, title string, cases []egCase) {
	short := func(q, formula, game string) egCase {
		c := enFormulaCase(t, q, formula, game, true)
		c.want = append(c.want, enEnchants)
		return c
	}
	return "enchant-short-names", "Offline weapon enchants: named by the effect's name, not the formula's", []egCase{
		short("Does Crusader work on a two-handed weapon?", "Enchant Weapon - Crusader", "Crusader is a weapon enchant"),
		short("What skill do I need for the Fiery Weapon enchant?", "Enchant Weapon - Fiery Weapon", "Fiery Weapon is a weapon enchant"),
		short("Is Lifestealing a good weapon enchant for a rogue?", "Enchant Weapon - Lifestealing", "Lifestealing is a weapon enchant"),
		short("What materials does the Icy Chill enchant need?", "Enchant Weapon - Icy Chill", "Icy Chill is a weapon enchant"),
		short("Which weapon enchant is Crusader?", "Enchant Weapon - Crusader", "Crusader is a weapon enchant"),
		short("Can I put the Unholy Weapon enchant on a staff?", "Enchant Weapon - Unholy Weapon", "Unholy Weapon is a weapon enchant"),
	}
}

func enEnchantNotInDataCases(t *testing.T) (area, title string, cases []egCase) {
	absent := func(q, name string) egCase {
		return egCase{q: q, want: []string{"- " + name + " " + enShortGone, "name none from memory"}, game: name + " is no formula the game's Classic-era build holds", src: enAbsentSrc, before: true}
	}
	both := absent("Is the Mongoose enchant better than Crusader for a rogue?", "Mongoose")
	both.want = append(both.want, enFormula(t, "Enchant Weapon - Crusader"))
	both.game = "Mongoose has no formula in the data; Crusader has its recipe row"
	return "enchant-not-in-data", "Offline weapon enchants: a name the data holds no formula for", []egCase{
		absent("What materials does Enchant Weapon - Mongoose need?", "Mongoose"),
		absent("Does Enchant Weapon - Lightning Speed exist?", "Lightning Speed"),
		absent("Where do I learn the Executioner enchant?", "Executioner"),
		absent("What skill does the Mongoose enchant need?", "Mongoose"),
		both,
		{q: "How long does Elixir of the Mongoose last?", want: []string{enPotions}, not: []string{enShortGone}, guide: 1, game: "an elixir, no enchant", src: enQuietSrc},
		{q: "What level do paladins learn Crusader Strike?", class: "PALADIN", not: []string{enShortGone, "Enchant Weapon - Crusader"}, game: "a paladin spell, no enchant", src: enQuietSrc},
	}
}

func enEnchantSlotsMoreCases(t *testing.T) (area, title string, cases []egCase) {
	// first is the lowest-skill formula of a slot in the rows, the first the slot line lists.
	first := func(slot string) string {
		var best store.Row
		for _, r := range enRows(t, enStore(), "recipes", "skill_line_name", "Enchanting") {
			n := text(r["name"])
			if !strings.HasPrefix(n, "Enchant "+slot+" - ") {
				continue
			}
			if best == nil || num(r["learn_skill"]) < num(best["learn_skill"]) || num(r["learn_skill"]) == num(best["learn_skill"]) && n < text(best["name"]) {
				best = r
			}
		}
		if best == nil {
			t.Fatalf("no %s formula in the rows", slot)
		}
		return text(best["name"])
	}
	slot := func(q, slotName, game string, before bool) egCase {
		c := egCase{q: q, want: []string{"- Enchanting formulas for " + slotName + ":", first(slotName)}, game: game, src: enFormulaSrc, before: before}
		if slotName != "Gloves" {
			c.not = []string{"Enchanting formulas for Gloves"}
		}
		return c
	}
	return "enchant-slots-more", "Offline enchant slots: the off hand, the main hand and the formulas of a two-hander", []egCase{
		slot("Can I enchant my off hand?", "Off-Hand", "the off hand has its own formulas", true),
		slot("Which Enchanting formulas are for 2H weapons?", "2H Weapon", "a two-hander has its own formulas", true),
		slot("What enchants are there for the main hand?", "Weapon", "the main hand takes the weapon formulas", true),
		slot("Which enchants can I put on a shield?", "Shield", "a shield has its own formulas", false),
		slot("What enchants can I put on my gloves?", "Gloves", "gloves have their own formulas", false),
	}
}

// enUsers is the count of recipes, and of Enchanting recipes, that take a reagent, from the reagent rows.
func enUsers(t *testing.T, item string) (all, enchanting int) {
	t.Helper()
	spells := map[int64]bool{}
	for _, rr := range enRows(t, enStore(), "recipe_reagents", "reagent_item_id", num(enItem(t, item)["id"])) {
		spells[num(rr["spell_id"])] = true
	}
	for _, r := range enRows(t, enStore(), "recipes", "skill_line_name", "Enchanting") {
		if spells[num(r["spell_id"])] {
			enchanting++
		}
	}
	for _, r := range enRows(t, enStore(), "recipes", "skill_line_name", "Alchemy") {
		if spells[num(r["spell_id"])] {
			all++
		}
	}
	for _, r := range enRows(t, enStore(), "recipes", "skill_line_name", "Cooking") {
		if spells[num(r["spell_id"])] {
			all++
		}
	}
	return all + enchanting, enchanting
}

func enEnchantMaterialUsersCases(t *testing.T) (area, title string, cases []egCase) {
	users := func(q, item, game string, before bool) egCase {
		all, ench := enUsers(t, item)
		return egCase{q: q, want: []string{fmt.Sprintf("- %s: a reagent of %d recipes: Enchanting %d", item, all, ench)}, game: game, src: enMatSrc, before: before}
	}
	return "enchant-material-users", "Offline enchant materials: which enchants take a material", []egCase{
		users("Which enchants need Large Brilliant Shard?", "Large Brilliant Shard", "the shard goes into most high Enchanting formulas", true),
		users("Which enchants use Greater Eternal Essence?", "Greater Eternal Essence", "the essence goes into the chest and bracer formulas", true),
		users("What can I make with Large Brilliant Shard?", "Large Brilliant Shard", "the same list asked another way", false),
		users("What is Large Radiant Shard used for?", "Large Radiant Shard", "the shard goes into mid-skill formulas", false),
		users("What formulas need Vision Dust?", "Vision Dust", "dust goes into the low and mid formulas", false),
	}
}

func enWeightstoneSharpeningStonePricesCases(t *testing.T) (area, title string, cases []egCase) {
	item := func(q, name, game string, before bool) egCase {
		return egCase{q: q, want: enHeld(t, name), game: game, src: enItemSrc, before: before}
	}
	return "stone-prices", "Offline sharpening stones and weightstones: the level and the price, from the item rows", []egCase{
		item("How much does a Dense Weightstone cost?", "Dense Weightstone", "a level 35 stone a vendor sells", true),
		item("What level do I need for Heavy Weightstone?", "Heavy Weightstone", "a level 15 stone a vendor sells", true),
		item("What does a Coarse Weightstone cost?", "Coarse Weightstone", "a level 5 stone a vendor sells", true),
		item("What level do I need to use a Solid Sharpening Stone?", "Solid Sharpening Stone", "a level 25 stone a vendor sells", false),
		item("How much does Elemental Sharpening Stone cost?", "Elemental Sharpening Stone", "the Classic Elemental stone (the lowest id of the name)", false),
		item("What level is Dense Sharpening Stone?", "Dense Sharpening Stone", "a level 35 stone a vendor sells", false),
	}
}

func enWeaponBuffOnWeaponTypeCases(t *testing.T) (area, title string, cases []egCase) {
	buff := func(q, class, game string, before bool) egCase {
		return egCase{q: q, class: class, want: []string{enConsumable, "no weapon type a sharpening stone, weightstone or oil goes on"}, not: []string{enMasters}, game: game, src: enGapSrc, data: "the dataset holds no weapon type a stone fits: the advisor says so and names none", before: before}
	}
	return "weapon-buff-weapon-type", "Offline sharpening stones and weightstones: which weapon they go on", []egCase{
		buff("Can I use a weightstone on a mace?", "", "a weightstone goes on a blunt weapon", true),
		buff("Can a rogue use a sharpening stone on a dagger?", "ROGUE", "a sharpening stone goes on a blade", true),
		buff("Does a sharpening stone work on bows?", "HUNTER", "a stone goes on a melee weapon, no bow", true),
		buff("Can I use a sharpening stone on a staff?", "", "a stone goes on a melee weapon", true),
		{q: "Does Instant Poison work on daggers?", class: "ROGUE", want: []string{"Rogue poisons:"}, not: []string{enMasters}, guide: 1, game: "a poison goes on a melee weapon", src: enGapSrc, data: "the dataset holds no poison effect or weapon type", before: true},
		{q: "Where do I learn Enchant Weapon - Crusader?", not: []string{enMasters}, game: "a formula question, no weapon skill", src: enQuietSrc, before: true},
	}
}

func enWeaponBuffPicksCases(t *testing.T) (area, title string, cases []egCase) {
	pick := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{enConsumable}, game: game, src: enGapSrc, data: "the dataset holds no ranking of oils, stones or scrolls: the advisor says so and names none", before: before}
	}
	return "weapon-buff-picks", "Offline oils, stones and scrolls: which to use", []egCase{
		pick("Which oil is best for a mage?", "a wizard oil for spell power", true),
		pick("Which sharpening stone is best at level 40?", "a stone of the level's tier", false),
		pick("What is the best scroll for a tank?", "a stamina or armor scroll", false),
		pick("Which scroll should a hunter use?", "an agility scroll", false),
		pick("What does Brilliant Wizard Oil give?", "spell damage for a while", false),
	}
}

func enOilStoneScrollDurationsCases(t *testing.T) (area, title string, cases []egCase) {
	dur := func(q, game string) egCase {
		return egCase{q: q, want: []string{enPotions}, guide: 1, game: game, src: enGapSrc, data: "the dataset holds no duration for an oil, stone or scroll"}
	}
	return "weapon-buff-durations", "Offline oils, stones and scrolls: how long they last and whether they stack", []egCase{
		dur("How long does Elemental Sharpening Stone last?", "a stone lasts about half an hour"),
		dur("How long does Brilliant Wizard Oil last?", "an oil lasts about half an hour"),
		dur("How long does a Scroll of Agility last?", "a scroll lasts about half an hour"),
		dur("Do scrolls stack with Elixir of Giants?", "a scroll is a separate buff from an elixir"),
		dur("How long does Dense Sharpening Stone last?", "a stone lasts about half an hour"),
	}
}

// enMade is the line a made-by clause must carry for a recipe of a profession in the store, from its row.
func enMade(t *testing.T, ds store.DataStore, name, prof string) string {
	t.Helper()
	r := enRec(t, ds, name, prof)
	return fmt.Sprintf("made by %s recipe %s%s from %s", prof, name, enSkill(r), enReagents(t, ds, r))
}

func enOilRecipesCases(t *testing.T) (area, title string, cases []egCase) {
	oil := func(q, name, game string) egCase {
		return egCase{q: q, want: []string{enMade(t, enStore(), name, "Enchanting")}, game: game, src: enFormulaSrc}
	}
	return "oil-recipes", "Offline oils: the Enchanting recipe, its skill and its materials", []egCase{
		oil("What do I need to make Brilliant Wizard Oil?", "Brilliant Wizard Oil", "the top wizard oil is made from Enchanting"),
		oil("How do I make Brilliant Mana Oil?", "Brilliant Mana Oil", "the top mana oil is made from Enchanting"),
		oil("What skill do I need to make Lesser Mana Oil?", "Lesser Mana Oil", "a mid mana oil is made from Enchanting"),
		oil("What does Minor Wizard Oil need?", "Minor Wizard Oil", "the first wizard oil is made from Enchanting"),
		oil("What do I need for Wizard Oil?", "Wizard Oil", "a wizard oil is made from Enchanting"),
	}
}

func enStoneRecipesCases(t *testing.T) (area, title string, cases []egCase) {
	stone := func(q, name, game string) egCase {
		return egCase{q: q, want: []string{enMade(t, enTSStore(), name, "Blacksmithing")}, game: game, src: "dataset recipes (Blacksmithing), recipe_reagents, items; the Classic stones are made by Blacksmithing", before: false}
	}
	return "stone-recipes", "Offline sharpening stones and weightstones: the Blacksmithing recipe, its skill and its materials", []egCase{
		stone("What does Dense Sharpening Stone need?", "Dense Sharpening Stone", "a stone is made from stone and Blacksmithing"),
		stone("How do I make a Dense Weightstone?", "Dense Weightstone", "a weightstone is made from stone and Blacksmithing"),
		stone("What skill do I need to make a Heavy Sharpening Stone?", "Heavy Sharpening Stone", "a stone is made from stone and Blacksmithing"),
		stone("What do I need to make Solid Weightstone?", "Solid Weightstone", "a weightstone is made from stone and Blacksmithing"),
		stone("What does an Elemental Sharpening Stone need?", "Elemental Sharpening Stone", "the Elemental stone is made from elementium and Blacksmithing"),
	}
}

func enScrollsCases(t *testing.T) (area, title string, cases []egCase) {
	scroll := func(q, name, game string) egCase {
		return egCase{q: q, want: enHeld(t, name), game: game, src: enItemSrc}
	}
	return "scrolls", "Offline scrolls: the level and the price, from the item rows, and the questions the data cannot answer", []egCase{
		scroll("What level do I need for Scroll of Strength IV?", "Scroll of Strength IV", "a level 55 scroll a vendor sells"),
		scroll("How much is a Scroll of Stamina III?", "Scroll of Stamina III", "a level 35 scroll a vendor sells"),
		scroll("What level do I need for Scroll of Strength II?", "Scroll of Strength II", "a level 25 scroll a vendor sells"),
		{q: "What does a Scroll of Strength do?", want: []string{enConsumable}, game: "a strength buff for a while", src: enGapSrc, data: "the dataset holds no scroll effect: the advisor says so and names none"},
		{q: "How do I make an enchant scroll?", want: []string{enEnchants}, game: "the game's Classic-era build has no enchant scroll", src: enGapSrc, data: "the dataset holds no enchant scroll or vellum row: the advisor says the data holds enchants as formulas only"},
	}
}

func enEngravingRunesCases(t *testing.T) (area, title string, cases []egCase) {
	runeCase := func(q, game string, extra ...string) egCase {
		return egCase{q: q, want: append([]string{enRuneLine}, extra...), game: game, src: enItemSrc, before: true}
	}
	held := func(q string) egCase {
		c := runeCase(q, "a level 1 rune a vendor sells", enHeld(t, "Rune of Aegis")...)
		return c
	}
	gap := func(c egCase, why string) egCase {
		c.src, c.data = enGapSrc, why
		return c
	}
	return "engraving-runes", "Offline engraving runes: what the data holds of a rune and what it does not", []egCase{
		held("What level do I need for Rune of Aegis?"),
		held("How much does Rune of Aegis cost?"),
		gap(runeCase("What does Rune of Aegis do?", "a rune gives a class ability", "no ability an engraving rune gives"), "the dataset holds no rune ability"),
		gap(runeCase("How many runes can a character have?", "a rune takes an equipment slot"), "the dataset holds no rune slot or limit"),
		gap(runeCase("What is an engraving rune?", "an engraving teaches a rune's ability to a slot"), "the dataset holds no engraving rule"),
		gap(runeCase("Where do I buy Rune of Aegis?", "a rune is bought, dropped or quest-given"), "the dataset holds no source beyond a vendor row"),
		gap(runeCase("Can a warrior use the Rune of Aegis?", "a rune is for one class"), "the dataset holds no class for a rune"),
	}
}

func enRunesKeptCases(t *testing.T) (area, title string, cases []egCase) {
	return "runes-kept", "Offline runes: the questions that keep their own line", []egCase{
		{q: "What do I need for a Rune of Portals?", want: []string{"Class reagents, soul shards, totems and rituals:"}, not: []string{enRuneLine}, guide: 1, game: "a mage's portal reagent, no engraving", src: enQuietSrc},
		{q: "Where do I buy Rune of Teleportation?", class: "MAGE", not: []string{enRuneLine}, game: "a mage's teleport reagent, no engraving", src: enQuietSrc},
		{q: "What does a Runed Arcanite Rod need?", want: []string{enMade(t, enStore(), "Runed Arcanite Rod", "Enchanting")}, not: []string{enRuneLine}, game: "a rod, no rune", src: enFormulaSrc},
		{q: "How many Runecloth does a Runecloth Bag take?", not: []string{enRuneLine}, game: "cloth, no rune", src: enQuietSrc},
	}
}

func enEnchantPicksCases(t *testing.T) (area, title string, cases []egCase) {
	pick := func(q, class, game string) egCase {
		return egCase{q: q, class: class, want: []string{enEnchants, "no ranking of enchants"}, game: game, src: enGapSrc, data: "the dataset holds no enchant ranking or class pick: the advisor says so and names none"}
	}
	chest := pick("Which enchant should a tank put on chest?", "WARRIOR", "a stamina or stats chest enchant")
	chest.want = append(chest.want, "- Enchanting formulas for Chest:", "Enchant Chest - Greater Stats")
	return "enchant-picks", "Offline enchants: which enchant a class or a role should use", []egCase{
		pick("Which weapon enchant should a warrior use?", "WARRIOR", "a strength or a proc weapon enchant"),
		pick("What is the best weapon enchant for a rogue?", "ROGUE", "an agility or a proc weapon enchant"),
		chest,
		pick("What is the best enchant for a healer's weapon?", "PRIEST", "a healing power weapon enchant"),
		pick("Which enchant gives the most stamina on bracers?", "", "a stamina bracer enchant"),
	}
}

// TestOfflineBenchmarkWeaponEnchantWhereLearned: where each weapon enchant and oil formula is learned, from the recipe-learning rows: a trainer, or a formula item that the data names no seller of.
func TestOfflineBenchmarkWeaponEnchantWhereLearned(t *testing.T) {
	var out []benchRow
	for _, c := range []struct{ name, prof string }{
		{"Enchant Weapon - Crusader", "Enchanting"}, {"Enchant Weapon - Fiery Weapon", "Enchanting"}, {"Enchant Weapon - Lifestealing", "Enchanting"},
		{"Enchant Weapon - Minor Striking", "Enchanting"}, {"Brilliant Wizard Oil", "Enchanting"}, {"Dense Sharpening Stone", "Blacksmithing"},
	} {
		rec := rmRows(t, "recipes", "name", c.name)
		if len(rec) == 0 {
			t.Fatalf("no recipe %q", c.name)
		}
		q := "Where do I learn " + c.name + "?"
		res, err := learn.Find(rmChar("Horde", 60), rmStore(), nil, c.name)
		learned := text(rec[0]["learned_from"])
		want := "Learn it from "
		if learned == "item" {
			want = "It is learned from the recipe item Formula: " + c.name
		}
		bad := ""
		switch {
		case err != nil || !strings.Contains(res.Text, want):
			bad = "the answer does not give the way the row says the recipe is learned"
		case learned == "item" && strings.Contains(res.Text, "names no place that sells or drops it"):
			bad = "(data) the recipe is learned from a formula item and the game data names no place that sells or drops it"
		}
		out = append(out, prRow(q, pcCut(firstLine(res.Text), 190), fmt.Sprintf("%s: learned_from %s; carries: %s", c.name, learned, want), "dataset recipes (learned_from), recipe_items, trainer_spells, loot_sources, vendor_sources; game: the Forever Enchanting guide and the Warcraft Wiki formula pages", false, bad))
	}
	if res, err := learn.Find(rmChar("Horde", 60), rmStore(), nil, "Enchant Weapon - Mongoose"); err == nil || res.Recipe != "" {
		t.Errorf("Enchant Weapon - Mongoose found a recipe: %v %q", err, res.Recipe)
	} else {
		out = append(out, prRow("Where do I learn Enchant Weapon - Mongoose?", err.Error(), "no recipe of the name: the answer says none is found", enAbsentSrc, false, ""))
	}
	finish(t, "weapon-enchant-where-learned", "Offline weapon enchants and oils: where the formula is learned", out)
}

// TestOfflineBenchmarkEnchantGuideSteps: the Forever Enchanting guide's skill step for an oil or a weapon enchant lies in the recipe row's orange to grey skill range; where it does not, the row is a data finding.
func TestOfflineBenchmarkEnchantGuideSteps(t *testing.T) {
	raw, err := os.ReadFile("../professions/testdata/forever_guides.json")
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Professions []struct {
			Profession string `json:"profession"`
			Steps      []struct {
				From   int64  `json:"from"`
				To     int64  `json:"to"`
				Recipe string `json:"recipe"`
			} `json:"steps"`
		} `json:"professions"`
	}
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	var out []benchRow
	for _, p := range g.Professions {
		if p.Profession != "Enchanting" {
			continue
		}
		for _, s := range p.Steps {
			if !strings.Contains(s.Recipe, "Oil") && !strings.Contains(s.Recipe, "Weapon") {
				continue
			}
			rec := enRec(t, enStore(), s.Recipe, "Enchanting")
			learnSkill, grey := num(rec["learn_skill"]), num(rec["grey_skill"])
			bad := ""
			switch {
			case s.From < learnSkill:
				bad = fmt.Sprintf("(data) the guide's step starts at %d, under the row's learn skill %d", s.From, learnSkill)
			case s.To > grey:
				bad = fmt.Sprintf("(data) the guide's step ends at %d, past the row's grey skill %d", s.To, grey)
			}
			q := "What skill do I need to make " + s.Recipe + "?"
			line := firstLineMatching(ask.MaterialUseFacts(enStore(), q), s.Recipe)
			if bad == "" && !strings.Contains(line, fmt.Sprintf("skill %d", learnSkill)) && learnSkill > 1 {
				bad = "the answer does not state the row's learn skill"
			}
			out = append(out, prRow(q+" (Enchanting guide step)", pcCut(line, 190), fmt.Sprintf("recipe orange %d, grey %d; Forever guide step %d to %d", learnSkill, grey, s.From, s.To), enFormulaSrc, false, bad))
		}
	}
	if len(out) == 0 {
		t.Fatal("the Enchanting guide holds no oil or weapon enchant step")
	}
	finish(t, "enchant-guide-steps", "Offline oils and weapon enchants: the Forever Enchanting guide's skill step against the recipe row", out)
}

// enRunPart runs one slice of three cases of a group: a test stays near the 100 ms a test may take, the name scan of a question over the items table being most of it.
func enRunPart(t *testing.T, ds store.DataStore, area, title string, cases []egCase, part int) {
	t.Helper()
	from := min(part*3, len(cases))
	egRunWith(t, enFactsOf(ds), fmt.Sprintf("%s-%d", area, part+1), title, cases[from:min(from+3, len(cases))])
}

func TestOfflineBenchmarkEnchantFormulaNamedA(t *testing.T) {
	area, title, cases := enEnchantFormulaNamedCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEnchantFormulaNamedB(t *testing.T) {
	area, title, cases := enEnchantFormulaNamedCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEnchantFormulaAskedA(t *testing.T) {
	area, title, cases := enEnchantFormulaAskedCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEnchantFormulaAskedB(t *testing.T) {
	area, title, cases := enEnchantFormulaAskedCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEnchantShortNamesA(t *testing.T) {
	area, title, cases := enEnchantShortNamesCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEnchantShortNamesB(t *testing.T) {
	area, title, cases := enEnchantShortNamesCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEnchantNotInDataA(t *testing.T) {
	area, title, cases := enEnchantNotInDataCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEnchantNotInDataB(t *testing.T) {
	area, title, cases := enEnchantNotInDataCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEnchantNotInDataC(t *testing.T) {
	area, title, cases := enEnchantNotInDataCases(t)
	enRunPart(t, enStore(), area, title, cases, 2)
}

func TestOfflineBenchmarkEnchantSlotsMoreA(t *testing.T) {
	area, title, cases := enEnchantSlotsMoreCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEnchantSlotsMoreB(t *testing.T) {
	area, title, cases := enEnchantSlotsMoreCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEnchantMaterialUsersA(t *testing.T) {
	area, title, cases := enEnchantMaterialUsersCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEnchantMaterialUsersB(t *testing.T) {
	area, title, cases := enEnchantMaterialUsersCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkWeightstoneSharpeningStonePricesA(t *testing.T) {
	area, title, cases := enWeightstoneSharpeningStonePricesCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkWeightstoneSharpeningStonePricesB(t *testing.T) {
	area, title, cases := enWeightstoneSharpeningStonePricesCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkWeaponBuffOnWeaponTypeA(t *testing.T) {
	area, title, cases := enWeaponBuffOnWeaponTypeCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkWeaponBuffOnWeaponTypeB(t *testing.T) {
	area, title, cases := enWeaponBuffOnWeaponTypeCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkWeaponBuffPicksA(t *testing.T) {
	area, title, cases := enWeaponBuffPicksCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkWeaponBuffPicksB(t *testing.T) {
	area, title, cases := enWeaponBuffPicksCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkOilStoneScrollDurationsA(t *testing.T) {
	area, title, cases := enOilStoneScrollDurationsCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkOilStoneScrollDurationsB(t *testing.T) {
	area, title, cases := enOilStoneScrollDurationsCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkOilRecipesA(t *testing.T) {
	area, title, cases := enOilRecipesCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkOilRecipesB(t *testing.T) {
	area, title, cases := enOilRecipesCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkStoneRecipesA(t *testing.T) {
	area, title, cases := enStoneRecipesCases(t)
	enRunPart(t, enTSStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkStoneRecipesB(t *testing.T) {
	area, title, cases := enStoneRecipesCases(t)
	enRunPart(t, enTSStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkScrollsA(t *testing.T) {
	area, title, cases := enScrollsCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkScrollsB(t *testing.T) {
	area, title, cases := enScrollsCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEngravingRunesA(t *testing.T) {
	area, title, cases := enEngravingRunesCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEngravingRunesB(t *testing.T) {
	area, title, cases := enEngravingRunesCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEngravingRunesC(t *testing.T) {
	area, title, cases := enEngravingRunesCases(t)
	enRunPart(t, enStore(), area, title, cases, 2)
}

func TestOfflineBenchmarkRunesKeptA(t *testing.T) {
	area, title, cases := enRunesKeptCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkRunesKeptB(t *testing.T) {
	area, title, cases := enRunesKeptCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}

func TestOfflineBenchmarkEnchantPicksA(t *testing.T) {
	area, title, cases := enEnchantPicksCases(t)
	enRunPart(t, enStore(), area, title, cases, 0)
}

func TestOfflineBenchmarkEnchantPicksB(t *testing.T) {
	area, title, cases := enEnchantPicksCases(t)
	enRunPart(t, enStore(), area, title, cases, 1)
}
