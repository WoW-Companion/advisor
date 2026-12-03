package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline enchant slot, armor kit, quiver and bag size, item set bonus and ammo benchmark: what the advisor puts before the model when a player asks which slot an Enchanting formula is for and which
// formulas a slot has, what a leatherworking armor kit needs and at what level it is used, who makes a quiver or ammo pouch and what level it needs, how many slots a bag or quiver holds, which pieces a
// set holds and what its bonus is, and which ammo a weapon type and a level take, beside the dataset's rows and the Forever leatherworking guide steps (profession_routes), with no network. The reference
// of each case is read from the rows (testdata/tradeskills_snapshot: recipes, recipe_reagents, items, profession_routes; testdata/items_snapshot: item_sets, items); the dataset holds no enchant effect,
// no armor a kit adds, no bag or quiver slot count and no set bonus (the source's ItemSetSpell table is not published), so a case on those checks that the advisor says so, names nothing from memory and
// lets a guide page be read. A difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the model nothing or the wrong line before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	ebEnchSrc  = "dataset recipes (Enchanting: name, learn_skill, learn_skill_source), recipe_reagents; the slot of a formula is the word after \"Enchant\" in its name (the dataset has no slot column)"
	ebKitSrc   = "dataset recipes (Leatherworking: name, learn_skill, learn_skill_source), recipe_reagents, items (class 0 subclass 6: required_level, item_level, buy_price), profession_routes (Forever leatherworking guide)"
	ebKitFxSrc = "the dataset holds no armor or stat a kit adds and no rule for what takes one (items has no kit effect); game: a kit's armor is on its tooltip (Warcraft Wiki, Armor kit)"
	ebQuivSrc  = "dataset recipes (Leatherworking quivers and ammo pouches: learn_skill), recipe_reagents, items (class 11: required_level, buy_price; no slot column)"
	ebSizeSrc  = "the dataset holds no bag, quiver or ammo pouch slot count (items has no slots column); game: a bag's slots are on its tooltip (Warcraft Wiki, Bag)"
	ebSetSrc   = "dataset item_sets (set id, name, member item), items (name, slot, armor type, required_level); the dataset holds no set bonus (the source's ItemSetSpell table is not published); game: a set's bonus is on its Forever item set page"
	ebAmmoSrc  = "dataset items (class 6: subclass 2 arrow, subclass 3 bullet, required_level); the dataset links no weapon to its ammo; game: a bow or crossbow fires arrows, a gun bullets (Warcraft Wiki, Ammunition)"
)

type ebCase struct {
	q         string
	facts     func(q string) string
	want, not []string
	guide     int    // 1: a guide page may be read, -1: it may not, 0: not checked
	ref       string // the reference the row shows
	src       string
	data      string // set when the dataset's own gap leaves the value unanswered: the row is a data finding
	before    bool
}

// ebRun checks each case's facts for the markers (read from the rows by the caller) and the guide lookup.
func ebRun(t *testing.T, area, title string, cases []ebCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		f := tc.facts(tc.q)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(f, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(f, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(f, n) {
				bad = "wrongly has " + n
				got = ptxAround(f, n)
			}
		}
		if g := ask.GuideLookup(tc.q); bad == "" && tc.guide != 0 && g != (tc.guide > 0) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide > 0)
		}
		if got == "" {
			if got = firstLine(f); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide > 0 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, pcCut(got, 190), pcCut(ref, 230), tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ebCraft is the crafting facts of a question over the tradeskills snapshot, with the limit facts and the kit and quiver level facts beside them.
func ebCraft(q string) string {
	var out []string
	for _, p := range []string{ask.MaterialUseFacts(tsStore(), q), ask.LimitFacts(q), ask.KitBagFacts(tsStore(), q), ask.AmmoBagFacts(tsStore(), q)} {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

func ebLimit(q string) string { return ask.LimitFacts(q) }

// ebSlotFormulas are the names and learn skills of the Enchanting formulas whose name starts "Enchant <slot> - ", read from the recipe rows.
func ebSlotFormulas(t *testing.T, slot string) (names []string) {
	t.Helper()
	for _, r := range tsRows(t, "recipes", "skill_line_name", "Enchanting") {
		if n := text(r["name"]); strings.HasPrefix(n, "Enchant "+slot+" - ") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// ebFormula checks the slot of a named formula: the question names the formula and the facts give the slot the row's name does, with its skill.
func ebFormula(t *testing.T, name string) (slot string, want []string) {
	t.Helper()
	r := sgRec(t, name, "Enchanting")
	rest, _ := strings.CutPrefix(text(r["name"]), "Enchant ")
	slot, _, _ = strings.Cut(rest, " - ")
	want = []string{"- " + name + ":", "slot: " + slot}
	if learn := num(r["learn_skill"]); learn > 1 {
		want = append(want, fmt.Sprintf("skill %d", learn))
	}
	return slot, want
}

func TestOfflineBenchmarkEnchantSlotNamed(t *testing.T) {
	var cases []ebCase
	for _, c := range []struct {
		q, name string
		before  bool
	}{
		{"What slot is Enchant Bracer - Minor Stamina for?", "Enchant Bracer - Minor Stamina", true},
		{"Which slot does Enchant Boots - Minor Speed go on?", "Enchant Boots - Minor Speed", true},
		{"What slot does Enchant Cloak - Minor Resistance enchant?", "Enchant Cloak - Minor Resistance", true},
		{"What gear does Enchant Gloves - Mining go on?", "Enchant Gloves - Mining", true},
		{"Which piece does Enchant 2H Weapon - Lesser Intellect go on?", "Enchant 2H Weapon - Lesser Intellect", true},
		{"Can I put Enchant Shield - Minor Stamina on a weapon?", "Enchant Shield - Minor Stamina", true},
		{"What does Enchant Weapon - Crusader need and which slot is it?", "Enchant Weapon - Crusader", true},
		{"At what enchanting skill can I make Enchant Chest - Greater Stats?", "Enchant Chest - Greater Stats", true},
	} {
		slot, want := ebFormula(t, c.name)
		cases = append(cases, ebCase{q: c.q, facts: ebCraft, want: want, ref: fmt.Sprintf("%s formula named for the %s slot; skill from its row", c.name, slot), src: ebEnchSrc, before: c.before})
	}
	ebRun(t, "enchant-slot-named", "Offline enchant slot: the slot and skill of a formula the question names", cases)
}

func TestOfflineBenchmarkEnchantSlotLists(t *testing.T) {
	var cases []ebCase
	for _, c := range []struct{ q, slot string }{
		{"Which enchants can I put on bracers?", "Bracer"},
		{"What can I enchant my boots with?", "Boots"},
		{"Which enchants are there for cloaks?", "Cloak"},
		{"What enchants exist for shields?", "Shield"},
		{"Which enchants can I put on a two-handed weapon?", "2H Weapon"},
		{"Can I enchant my necklace?", "Necklace"},
		{"Which enchants go on gloves?", "Gloves"},
	} {
		names := ebSlotFormulas(t, c.slot)
		if len(names) == 0 {
			t.Fatalf("no %s formula in the rows", c.slot)
		}
		cases = append(cases, ebCase{q: c.q, facts: ebCraft, want: append([]string{"- Enchanting formulas for " + c.slot + ":"}, names...), ref: fmt.Sprintf("%d %s formulas: %s", len(names), c.slot, pcCut(strings.Join(names, ", "), 120)), src: ebEnchSrc, before: true})
	}
	ebRun(t, "enchant-slot-lists", "Offline enchant slot: the formulas a slot has", cases)
}

func TestOfflineBenchmarkEnchantSlotNone(t *testing.T) {
	var cases []ebCase
	for _, c := range []struct{ q, slot string }{{"Can I enchant a ring?", "Ring"}, {"Which enchants can I put on a helm?", "Helm"}} {
		if n := ebSlotFormulas(t, c.slot); len(n) != 0 {
			t.Fatalf("the rows hold %d %s formulas", len(n), c.slot)
		}
		cases = append(cases, ebCase{q: c.q, facts: ebCraft, want: []string{"Enchanting formulas for", "none in the data", "the formulas it holds are for"}, ref: "no formula in the rows is named for the " + c.slot + " slot", src: ebEnchSrc, before: true})
	}
	ebRun(t, "enchant-slot-none", "Offline enchant slot: a slot no formula is named for", cases)
}

func TestOfflineBenchmarkEnchantScope(t *testing.T) {
	var cases []ebCase
	for _, q := range []string{
		"What does disenchanting a green sword give?",
		"How do I level Enchanting from 1 to 75?",
		"What do I need to make Thick Armor Kit?",
	} {
		cases = append(cases, ebCase{q: q, facts: ebCraft, not: []string{"Enchanting formulas for"}, ref: "no slot question: no formula list", src: ebEnchSrc})
	}
	ebRun(t, "enchant-slot-scope", "Offline enchant slot: questions that are not about a slot get no slot list", cases)
}

func TestOfflineBenchmarkArmorKitRecipes(t *testing.T) {
	sgRun(t, "armorkit-recipes", "Offline armor kits: the recipe, its Leatherworking skill and what it takes", ebKitSrc, "Leatherworking", []sgCase{
		{"What do I need to make a Heavy Armor Kit?", "Heavy Armor Kit", false},
		{"What skill do I need to make a Thick Armor Kit?", "Thick Armor Kit", false},
		{"What does a Rugged Armor Kit need?", "Rugged Armor Kit", false},
		{"At what leatherworking skill can I make Core Armor Kit?", "Core Armor Kit", false},
		{"How do I make a Medium Armor Kit?", "Medium Armor Kit", false},
	})
}

func TestOfflineBenchmarkArmorKitList(t *testing.T) {
	var kits []string
	for _, r := range tsRows(t, "recipes", "skill_line_name", "Leatherworking") {
		if n := text(r["name"]); strings.HasSuffix(n, "Armor Kit") {
			kits = append(kits, n)
		}
	}
	sort.Strings(kits)
	var cases []ebCase
	for _, q := range []string{"Which armor kits does leatherworking make and at what skill?", "Which profession makes armor kits?", "What armor kits are there?"} {
		cases = append(cases, ebCase{q: q, facts: ebCraft, want: append([]string{"- Leatherworking armor kits:"}, kits...), ref: fmt.Sprintf("%d Leatherworking armor kit recipes: %s", len(kits), pcCut(strings.Join(kits, ", "), 100)), src: ebKitSrc, before: true})
	}
	ebRun(t, "armorkit-list", "Offline armor kits: which kits a profession makes and at what skill", cases)
}

// TestOfflineBenchmarkArmorKitGuide: the Forever leatherworking guide's step for a kit lies in the recipe row's orange to grey skill range; where it does not, the row is a data finding.
func TestOfflineBenchmarkArmorKitGuide(t *testing.T) {
	var out []benchRow
	for _, name := range []string{"Light Armor Kit", "Heavy Armor Kit", "Thick Armor Kit"} {
		rec := sgRec(t, name, "Leatherworking")
		from, to, ok := sgGuideStep(t, rec)
		bad := ""
		switch {
		case !ok:
			bad = "(data) the Forever guide has no step for the kit in profession_routes"
		case to > num(rec["grey_skill"]):
			bad = fmt.Sprintf("(data) the guide's step %d to %d lies past the row's grey skill %d", from, to, num(rec["grey_skill"]))
		}
		line := sgRecLine(ask.MaterialUseFacts(tsStore(), "What do I need to make a "+name+"?"), name)
		if bad == "" && line == "" {
			bad = "no line for the kit"
		}
		out = append(out, prRow("What do I need to make a "+name+"?", pcCut(line, 150), fmt.Sprintf("recipe orange %d, grey %d; Forever guide step %d to %d", num(rec["learn_skill"]), num(rec["grey_skill"]), from, to), ebKitSrc, false, bad))
	}
	finish(t, "armorkit-guide", "Offline armor kits: the Forever guide's skill step against the recipe row", out)
}

func TestOfflineBenchmarkArmorKitLevel(t *testing.T) {
	var cases []ebCase
	for _, c := range []struct{ q, name string }{
		{"What level do I need to use a Heavy Armor Kit?", "Heavy Armor Kit"},
		{"What level is the Thick Armor Kit?", "Thick Armor Kit"},
		{"What level can I apply a Core Armor Kit?", "Core Armor Kit"},
		{"What level is the Rugged Armor Kit?", "Rugged Armor Kit"},
	} {
		rows := tsRows(t, "items", "name", c.name)
		if len(rows) == 0 {
			t.Fatalf("no %s item row", c.name)
		}
		lv := num(rows[0]["required_level"])
		cases = append(cases, ebCase{q: c.q, facts: ebCraft, want: []string{"- " + c.name + " (armor kit):", fmt.Sprintf("requires level %d", lv)}, ref: fmt.Sprintf("%s item row: required_level %d", c.name, lv), src: ebKitSrc, before: true})
	}
	ebRun(t, "armorkit-level", "Offline armor kits: the level a kit is used at, from its item row", cases)
}

func TestOfflineBenchmarkArmorKitEffect(t *testing.T) {
	var cases []ebCase
	for _, q := range []string{
		"Which armor kit is best for a level 40?",
		"How much armor does a Heavy Armor Kit give?",
		"Does an armor kit stack with an enchant?",
		"Is a Core Armor Kit better than a Rugged Armor Kit?",
		"What does an armor kit do?",
		"Which armor kits can I put on my cloak?",
	} {
		cases = append(cases, ebCase{q: q, facts: ebLimit, want: []string{"Armor kits:", "Say so"}, guide: 1, ref: "the data holds the kit as an item and a recipe: no armor, slot rule or ranking", src: ebKitFxSrc, data: "the dataset holds no armor a kit adds: the advisor says so and names none", before: true})
	}
	ebRun(t, "armorkit-effect", "Offline armor kits: the armor a kit adds and what it fits, which the data does not hold", cases)
}

func TestOfflineBenchmarkQuiverMakers(t *testing.T) {
	var names []string
	for _, r := range tsRows(t, "recipes", "skill_line_name", "Leatherworking") {
		if n := text(r["name"]); strings.Contains(n, "Quiver") || strings.Contains(n, "Ammo Pouch") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var cases []ebCase
	for _, q := range []string{"Which profession makes a quiver?", "Who can make an ammo pouch?"} {
		cases = append(cases, ebCase{q: q, facts: ebCraft, want: append([]string{"- Leatherworking quivers and ammo pouches:"}, names...), ref: fmt.Sprintf("%d Leatherworking quiver and ammo pouch recipes: %s", len(names), pcCut(strings.Join(names, ", "), 100)), src: ebQuivSrc, before: true})
	}
	rec := sgRec(t, "Quickdraw Quiver", "Leatherworking")
	cases = append(cases, ebCase{q: "Who makes the Quickdraw Quiver?", facts: ebCraft, want: []string{"made by Leatherworking recipe Quickdraw Quiver", fmt.Sprintf("skill %d", num(rec["learn_skill"]))}, ref: fmt.Sprintf("Leatherworking recipe Quickdraw Quiver, skill %d", num(rec["learn_skill"])), src: ebQuivSrc, before: true})
	ebRun(t, "quiver-makers", "Offline quivers and ammo pouches: which profession makes them", cases)
}

func TestOfflineBenchmarkQuiverRecipes(t *testing.T) {
	sgRun(t, "quiver-recipes", "Offline quivers and ammo pouches: the recipe, its skill and what it takes", ebQuivSrc, "Leatherworking", []sgCase{
		{"What do I need to make a Quickdraw Quiver?", "Quickdraw Quiver", false},
		{"At what skill can I make a Heavy Quiver?", "Heavy Quiver", false},
		{"What does a Scarlet Quiver need?", "Scarlet Quiver", false},
		{"What does a Thick Leather Ammo Pouch need?", "Thick Leather Ammo Pouch", false},
	})
}

func TestOfflineBenchmarkQuiverLevel(t *testing.T) {
	var cases []ebCase
	for _, c := range []struct{ q, name, kind string }{
		{"What level do I need to use a Quickdraw Quiver?", "Quickdraw Quiver", "quiver"},
		{"What level is the Heavy Leather Ammo Pouch?", "Heavy Leather Ammo Pouch", "ammo pouch"},
		{"Can I use a Heavy Quiver at level 20?", "Heavy Quiver", "quiver"},
	} {
		rows := tsRows(t, "items", "name", c.name)
		if len(rows) == 0 {
			t.Fatalf("no %s item row", c.name)
		}
		lv := num(rows[0]["required_level"])
		cases = append(cases, ebCase{q: c.q, facts: ebCraft, want: []string{"- " + c.name + " (" + c.kind + "):", fmt.Sprintf("requires level %d", lv)}, ref: fmt.Sprintf("%s item row: required_level %d", c.name, lv), src: ebQuivSrc, before: true})
	}
	ebRun(t, "quiver-level", "Offline quivers and ammo pouches: the level one is carried at, from its item row", cases)
}

func TestOfflineBenchmarkBagQuiverSize(t *testing.T) {
	var cases []ebCase
	for _, q := range []string{
		"How many slots does a Light Quiver have?",
		"How many arrows fit in a Heavy Quiver?",
		"Is the Heavy Leather Ammo Pouch bigger than the Small Leather Ammo Pouch?",
		"Which quiver is the biggest?",
		"How many slots does a Mooncloth Bag have?",
		"How big is a Soul Pouch?",
	} {
		cases = append(cases, ebCase{q: q, facts: ebCraft, want: []string{"Bag and bank size:", "give no slot count"}, guide: 1, ref: "the dataset holds no slot count for any bag, quiver or pouch", src: ebSizeSrc, data: "the dataset holds no bag slot count: the advisor says so and names none"})
	}
	ebRun(t, "bag-quiver-size", "Offline bag and quiver size: the slot count, which the data does not hold", cases)
}

func TestOfflineBenchmarkQuiverWho(t *testing.T) {
	var cases []ebCase
	for _, q := range []string{"Can a mage use a quiver?", "Which classes can use an ammo pouch?"} {
		cases = append(cases, ebCase{q: q, facts: ebCraft, want: []string{"Quivers, ammo pouches and class bags:", "only a hunter, rogue or warrior fires ammo"}, ref: "no quiver or ammo pouch row carries a class limit; only a hunter, rogue or warrior fires ammo", src: ebQuivSrc})
	}
	ebRun(t, "quiver-who", "Offline quivers and ammo pouches: which class has a use for one", cases)
}

// ---- item sets ----

func ebSetFacts(q string) string { return ask.SetFacts(itemsStore(), q) + "\n" + ask.LimitFacts(q) }

// ebSetRows is the number of member rows of the set and the names of the member items the items table holds.
func ebSetRows(t *testing.T, name string) (id int64, rows int, pieces []string) {
	t.Helper()
	got := map[int64]bool{}
	for _, r := range tsSetRows(t, name) {
		got[num(r["set_id"])] = true
		if id == 0 {
			id = num(r["set_id"])
		}
		if num(r["set_id"]) == id {
			rows++
			if it, err := itemsStore().Get("items", num(r["item_id"])); err == nil && it != nil && text(it["name"]) != "" {
				pieces = append(pieces, text(it["name"]))
			}
		}
	}
	sort.Strings(pieces)
	return id, rows, pieces
}

func tsSetRows(t *testing.T, name string) []store.Row {
	t.Helper()
	rows, err := itemsStore().Filter("item_sets", store.Range{Column: "name", Min: name, Max: name})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestOfflineBenchmarkSetPieces(t *testing.T) {
	var cases []ebCase
	for _, c := range []struct{ q, set string }{
		{"Which pieces are in the Stormshroud Armor set?", "Stormshroud Armor"},
		{"Which pieces make up the Volcanic Armor set?", "Volcanic Armor"},
		{"How many pieces does the Dreadmist Raiment set have?", "Dreadmist Raiment"},
		{"How many pieces are in The Elements set?", "The Elements"},
	} {
		id, rows, pieces := ebSetRows(t, c.set)
		if rows == 0 {
			t.Fatalf("no %s rows", c.set)
		}
		tc := ebCase{q: c.q, facts: ebSetFacts, want: []string{fmt.Sprintf("%s (set %d): %d pieces in the dataset", c.set, id, rows)}, ref: fmt.Sprintf("item_sets: set %d, %d member rows; items names %d of them", id, rows, len(pieces)), src: ebSetSrc}
		for _, p := range pieces {
			tc.want = append(tc.want, p)
		}
		if len(pieces) < rows {
			tc.data = fmt.Sprintf("%d of the set's items are not in the items table: the advisor says so and names none", rows-len(pieces))
		}
		cases = append(cases, tc)
	}
	ebRun(t, "set-pieces", "Offline item sets: the pieces a set holds", cases)
}

func TestOfflineBenchmarkSetBonus(t *testing.T) {
	var cases []ebCase
	for _, q := range []string{
		"What is the set bonus of Stormshroud Armor?",
		"How many pieces do I need for the Volcanic Armor bonus?",
		"What does the Dreadmist Raiment set give?",
		"What are the Tier 0 pieces for a warrior?",
		"What bonus do I get from wearing 3 pieces of the Stormshroud Armor set?",
	} {
		cases = append(cases, ebCase{q: q, facts: ebSetFacts, want: []string{"Item set bonuses:", "no set bonus", "Say so"}, guide: 1, ref: "the dataset holds no set bonus or threshold (ItemSetSpell is not published)", src: ebSetSrc, data: "the dataset holds no set bonus: the advisor says so and names none", before: q == "How many pieces do I need for the Volcanic Armor bonus?"})
	}
	ebRun(t, "set-bonus", "Offline item sets: the bonus and piece count, which the data does not hold", cases)
}

// TestOfflineBenchmarkSetDuplicate: the dataset lists the Deathbone Guardian pieces under two set ids (124 and 1786); the advisor gives each id's row count, hiding neither.
func TestOfflineBenchmarkSetDuplicate(t *testing.T) {
	ids := map[int64]int{}
	for _, r := range tsSetRows(t, "Deathbone Guardian") {
		ids[num(r["set_id"])]++
	}
	var want []string
	for id, n := range ids {
		want = append(want, fmt.Sprintf("(set %d): %d pieces", id, n))
	}
	sort.Strings(want)
	ebRun(t, "set-duplicate", "Offline item sets: one name under two set ids", []ebCase{{q: "Which pieces are in the Deathbone Guardian set?", facts: ebSetFacts, want: want, ref: fmt.Sprintf("item_sets holds Deathbone Guardian under %d set ids: %s", len(ids), strings.Join(want, ", ")), src: ebSetSrc, data: fmt.Sprintf("the dataset lists one set under %d ids: the advisor gives each", len(ids))}})
}

func TestOfflineBenchmarkSetScope(t *testing.T) {
	var cases []ebCase
	for _, q := range []string{"Which pieces should I wear for a level 40 warrior?", "How many pieces of leather armor can I wear?", "What armor type does my paladin wear?"} {
		cases = append(cases, ebCase{q: q, facts: ebSetFacts, not: []string{"Item set bonuses:", "Item sets (from the item_sets table"}, ref: "no set question: no set line", src: ebSetSrc})
	}
	ebRun(t, "set-scope", "Offline item sets: questions that are not about a set get no set line", cases)
}

// ---- ammo ----

func ebAmmoFacts(q string) string {
	lv := 40
	c := character.Character{Class: "HUNTER", Level: &lv}
	return ask.AmmoFacts(c, tsStore(), q)
}

// ebAmmo is the ammo rows of one subclass (2 arrow, 3 bullet) with the level each needs, lowest first.
func ebAmmo(t *testing.T, sub int64) (names []string, levels map[string]int64) {
	t.Helper()
	levels = map[string]int64{}
	for _, r := range tsRows(t, "items", "class_id", int64(6)) {
		if num(r["subclass_id"]) == sub && text(r["name"]) != "" {
			names = append(names, text(r["name"]))
			levels[text(r["name"])] = num(r["required_level"])
		}
	}
	sort.Slice(names, func(i, j int) bool {
		if levels[names[i]] != levels[names[j]] {
			return levels[names[i]] < levels[names[j]]
		}
		return names[i] < names[j]
	})
	return names, levels
}

// ebBest is the highest-level ammo of the kind at or under the level.
func ebBest(names []string, levels map[string]int64, level int64) string {
	best := ""
	for _, n := range names {
		if levels[n] <= level {
			best = fmt.Sprintf("%s (needs level %d)", n, levels[n])
		}
	}
	return best
}

func TestOfflineBenchmarkAmmoByLevel(t *testing.T) {
	arrows, al := ebAmmo(t, 2)
	bullets, bl := ebAmmo(t, 3)
	var cases []ebCase
	for _, c := range []struct {
		q     string
		sub   int64
		level int64
	}{
		{"Which arrows can I use at level 25?", 2, 25},
		{"What is the best arrow for a level 40 hunter?", 2, 40},
		{"What bullets can I use at level 30?", 3, 30},
		{"What bullets does a gun use at level 15?", 3, 15},
		{"Which ammo can a rifle use at level 44?", 3, 44},
	} {
		names, lv := arrows, al
		word := "arrows"
		if c.sub == 3 {
			names, lv, word = bullets, bl, "bullets"
		}
		best := ebBest(names, lv, c.level)
		tc := ebCase{q: c.q, facts: ebAmmoFacts, want: []string{fmt.Sprintf("The highest %s the data lists at level %d: %s", word, c.level, best)}, ref: fmt.Sprintf("class 6 rows: the highest %s at or under level %d is %s", word, c.level, best), src: ebAmmoSrc}
		if c.level == 40 {
			tc.data = "the snapshot's items table holds ten ammo rows and none of the vendor arrows (Rough, Sharp, Jagged): the advisor says the list is not every ammo"
		}
		cases = append(cases, tc)
	}
	ebRun(t, "ammo-by-level", "Offline ammo: the highest arrow or bullet a level can use", cases)
}

func TestOfflineBenchmarkAmmoNamed(t *testing.T) {
	var cases []ebCase
	for _, c := range []struct{ q, name string }{
		{"What level do I need for Razor Arrow?", "Razor Arrow"},
		{"What level do I need for Thorium Shells?", "Thorium Shells"},
		{"At what level can I use Hi-Impact Mithril Slugs?", "Hi-Impact Mithril Slugs"},
		{"What level is Explosive Arrow?", "Explosive Arrow"},
	} {
		rows := tsRows(t, "items", "name", c.name)
		if len(rows) == 0 {
			t.Fatalf("no %s row", c.name)
		}
		cases = append(cases, ebCase{q: c.q, facts: ebAmmoFacts, want: []string{fmt.Sprintf("%s needs character level %d to use", c.name, num(rows[0]["required_level"]))}, ref: fmt.Sprintf("%s item row: required_level %d", c.name, num(rows[0]["required_level"])), src: ebAmmoSrc})
	}
	ebRun(t, "ammo-named", "Offline ammo: the level a named arrow or bullet needs", cases)
}

func TestOfflineBenchmarkAmmoByWeapon(t *testing.T) {
	bullets, _ := ebAmmo(t, 3)
	arrows, _ := ebAmmo(t, 2)
	var cases []ebCase
	cases = append(cases,
		ebCase{q: "What ammo does a crossbow use?", facts: ebAmmoFacts, want: []string{"a bow or crossbow fires arrows", "Arrows the data lists:"}, not: []string{"Bullets the data lists:"}, ref: "a crossbow fires arrows: the arrow rows, no bullet rows", src: ebAmmoSrc},
		ebCase{q: "What ammo do I use for a gun?", facts: ebAmmoFacts, want: []string{"a gun fires bullets", "Bullets the data lists:", bullets[0]}, not: []string{"Arrows the data lists:"}, ref: "a gun fires bullets: the bullet rows, no arrow rows", src: ebAmmoSrc},
		ebCase{q: "Do hunters need arrows for a bow?", facts: ebAmmoFacts, want: []string{"a bow or crossbow fires arrows", arrows[0]}, ref: "a bow fires arrows", src: ebAmmoSrc},
		ebCase{q: "Which ammo does a wand use?", facts: ebAmmoFacts, want: []string{"a thrown weapon and a wand need none", "the data holds no ammo for them"}, not: []string{"Arrows the data lists:", "Bullets the data lists:"}, ref: "a wand needs no ammo", src: ebAmmoSrc},
		ebCase{q: "Can a mage use arrows?", facts: ebAmmoFacts, want: []string{"only a hunter, rogue or warrior fires ammo"}, ref: "only a hunter, rogue or warrior fires ammo", src: ebAmmoSrc},
		ebCase{q: "Where do I buy arrows?", facts: ebAmmoFacts, guide: 1, want: []string{"holds no ammo damage, bonus, stack size or vendor"}, ref: "the data holds no ammo vendor row", src: ebAmmoSrc, data: "the dataset holds no ammo vendor: the advisor says so and names none"},
	)
	ebRun(t, "ammo-by-weapon", "Offline ammo: which ammo a weapon type takes and who fires it", cases)
}
