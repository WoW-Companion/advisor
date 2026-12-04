package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline profession specialization, class quest, recipe vendor and drop source, and crafted bag and quiver recheck: what the advisor puts in front of the model when a player asks which specialization
// opens at which skill and level and where its trainer stands, which quest a class does for a spell, a pet, a stance or an item, whether a recipe is sold by a vendor or dropped, and which bags, quivers and
// ammo pouches a profession crafts at which skill, beside the dataset's rows (testdata/tradeskills_snapshot, recipelearn_snapshot, usability_snapshot) and the Forever guides and Warcraft Wiki pages the earlier
// benchmarks cite (no browser was used). The dataset holds no specialization, branch or specialization trainer, no class quest line or reward, no bag slot count and, for a recipe item, a vendor or creature the
// npcs table names for only a few, so a question it cannot answer must carry the line that says so and let the model read a guide page; what it does hold (a recipe's learn skill and how it is learned, a
// class spell's level, a vendor row's price) is checked against the rows read apart from the advisor. A difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the model no
// line, a wrong line, a wrong source or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	scSpecSrc  = "dataset: no specialization, branch or specialization trainer row (docs/schema.md lists none; recipes hold a learn skill and where it is learned only); game: Armorsmith, Weaponsmith, Dragonscale, Elemental and Tribal, Gnomish and Goblin are chosen at a trainer (Forever wow-professions guides, Warcraft Wiki Profession specializations)"
	scQuestSrc = "dataset class_spells (the level a spell becomes learnable), quests_observed (a few class quests by title, level and side); no class quest line, giver or reward; game: the Forever leveling guides and Warcraft Wiki class pages name each class quest"
	scBagSrc   = "dataset items (class 1 containers, class 11 quiver and ammo pouch: name, required_level; no slot count), recipes (learn_skill, learned_from, learn_skill_source); game: Warcraft Wiki Bag and Quiver lists, the Forever tailoring and leatherworking guides"
	scVendSrc  = "dataset recipes (learned_from), recipe_items, vendor_sources (npc, price), loot_sources (creature drops), npcs (name); game: the Forever profession guides name the vendor or creature of each pattern"
	scSizeSrc  = "dataset: no slot count for any bag, quiver or ammo pouch (items hold a name, level and price); game: Warcraft Wiki Bag lists each bag's slots"
	scQuietSrc = "no such question: the line must not be added"

	scSpecMark = "Profession specializations:"
	scBagMark  = "Bag and bank size:"
	scCraftMsk = "Crafted bags, quivers and ammo pouches"
)

// ---- specializations ----

// TestOfflineBenchmarkSpecClassBagSpecializations: which specialization opens at which skill and level, who trains it and what it lets a craftsman make, in the words a player uses: the data holds no specialization,
// so the line says so, names no skill, level or trainer from memory, and a guide page may be read.
func TestOfflineBenchmarkSpecClassBagSpecializationsA(t *testing.T) {
	cqRun(t, "spec-more-asks-a", "Offline specializations: skill, level, trainer and what a branch makes (a)", scSpecCases()[:9])
}

// TestOfflineBenchmarkSpecClassBagSpecializationsB: the same, for the other questions and the two that are no profession specialization.
func TestOfflineBenchmarkSpecClassBagSpecializationsB(t *testing.T) {
	cqRun(t, "spec-more-asks-b", "Offline specializations: skill, level, trainer and what a branch makes (b)", scSpecCases()[9:])
}

func scSpecCases() []cqCase {
	s := func(q, class, game string, before bool) cqCase {
		return cqCase{q: q, side: "Alliance", class: class, want: []string{scSpecMark}, guide: true, game: game, src: scSpecSrc, before: before}
	}
	return []cqCase{
		s("What skill level do I need to become an Armorsmith?", "WARRIOR", "the guides give the Blacksmithing skill and character level that open Armorsmith", false),
		s("What character level do I need to specialize in Weaponsmithing?", "WARRIOR", "the guides give the level that opens Weaponsmith", false),
		s("Where do I learn Armorsmith?", "WARRIOR", "the guides name the Armorsmith trainer", false),
		s("Who trains Master Swordsmith?", "WARRIOR", "the guides name the Master Swordsmith trainer", false),
		s("Where do I train Master Axesmith?", "WARRIOR", "the guides name the Master Axesmith trainer", false),
		s("Who can teach me Master Hammersmith in Stormwind?", "PALADIN", "the guides name the Master Hammersmith trainer", false),
		s("Can I be both an Armorsmith and a Weaponsmith?", "WARRIOR", "a blacksmith holds one of the two (guides)", false),
		s("Do I need a quest to become a Goblin Engineer?", "MAGE", "the guides name the Goblin Engineering requirement", false),
		s("Can a Horde engineer learn Gnomish Engineering?", "MAGE", "either engineering branch may be chosen by either side (guides)", false),
		s("What skill do I need for Tribal Leatherworking?", "HUNTER", "the guides give the Leatherworking skill that opens Tribal", false),
		s("Is Dragonscale Leatherworking available at level 40?", "HUNTER", "the guides give the level that opens Dragonscale", false),
		s("What does Elemental Leatherworking let me craft?", "SHAMAN", "the guides list the Elemental recipes", false),
		s("Where do I learn Transmutation Master?", "MAGE", "the guides name the alchemy specialization trainer", false),
		s("Which specialization lets me make Thorium Brotherhood armor?", "WARRIOR", "the guides say which smith branch makes the plate", true),
		s("Is there an Engineering specialization quest at level 40?", "MAGE", "the guides name the Gnomish and Goblin Engineering requirements", true),
		{q: "What is the gnome Engineering Specialization racial?", side: "Alliance", class: "MAGE", want: []string{"Racial traits:"}, not: []string{scSpecMark}, guide: true, game: "a gnome racial, no profession specialization line", src: scQuietSrc},
		{q: "Is sword specialization good for a human warrior?", side: "Alliance", class: "WARRIOR", not: []string{scSpecMark}, guide: true, game: "a human racial weapon skill, no profession specialization line", src: scQuietSrc},
	}
}

// ---- class quests ----

// TestOfflineBenchmarkSpecClassBagClassQuests: a class quest asked by its class, spell, pet, stance, mount or reward gets the line that the data holds no class quest line, giver or reward, the level of the
// spell it teaches where class_spells holds one, and a guide page.
func TestOfflineBenchmarkSpecClassBagClassQuestsA(t *testing.T) {
	cqRun(t, "classquest-more-asks-a", "Offline class quests: spells, pets, stances, mounts and rewards (a)", scClassQuestCases(t)[:10])
}

// TestOfflineBenchmarkSpecClassBagClassQuestsB: the same, for the other classes and the control.
func TestOfflineBenchmarkSpecClassBagClassQuestsB(t *testing.T) {
	cqRun(t, "classquest-more-asks-b", "Offline class quests: spells, pets, stances, mounts and rewards (b)", scClassQuestCases(t)[10:])
}

func scClassQuestCases(t *testing.T) []cqCase {
	cs := func(class, lower, spell string) string {
		lv := cqSpellAt(t, class, spell)
		if lv == 0 {
			t.Fatalf("%s: no class_spells row for %s", class, spell)
		}
		return fmt.Sprintf("level %d", lv)
	}
	q := func(q, side, class, game string, before bool, want ...string) cqCase {
		return cqCase{q: q, side: side, class: class, want: append([]string{cqClassLine}, want...), guide: true, game: game, src: scQuestSrc, before: before}
	}
	return []cqCase{
		q("What level do I get the warlock Voidwalker quest?", "Horde", "WARLOCK", "the warlock Voidwalker quest, level 10", false, "Summon Voidwalker (warlock): "+cs("WARLOCK", "warlock", "Summon Voidwalker")),
		q("Where do I start the warlock Succubus quest?", "Alliance", "WARLOCK", "the warlock Succubus quest, level 20", false, "Summon Succubus (warlock): "+cs("WARLOCK", "warlock", "Summon Succubus")),
		{q: "How do I get a Felhunter as a warlock?", side: "Horde", class: "WARLOCK", want: []string{"Warlock minions: the game data holds no minion creature", "Summon Felhunter (warlock): " + cs("WARLOCK", "warlock", "Summon Felhunter")}, guide: true, game: "the warlock Felhunter quest, level 30: the minion line says no table links a summon spell to its quest", src: scQuestSrc},
		q("What are the steps of the Dreadsteed quest?", "Horde", "WARLOCK", "the warlock Dreadsteed quest chain, level 60", false),
		q("What do I need for the warlock epic mount quest at 40?", "Alliance", "WARLOCK", "the warlock Felsteed quest, level 40", false),
		q("How do I get the paladin Warhorse?", "Alliance", "PALADIN", "the paladin Warhorse quest, level 40", false),
		q("What is the paladin level 60 mount quest?", "Alliance", "PALADIN", "the paladin Charger quest, level 60", false),
		q("What does the paladin Redemption quest reward?", "Alliance", "PALADIN", "the Redemption quest teaches the spell", false, "Redemption (paladin): Rank 1 "+cs("PALADIN", "paladin", "Redemption")),
		q("Which quest gives paladins their first Seal?", "Alliance", "PALADIN", "the paladin quest at level 6 teaches Seal of Righteousness", true),
		q("What level do hunters get Tame Beast and where?", "Horde", "HUNTER", "the hunter quest at level 10 teaches Tame Beast", false, "Tame Beast (hunter): "+cs("HUNTER", "hunter", "Tame Beast")),
		q("What do I get for the hunter Ancient Armor quest?", "Alliance", "HUNTER", "a hunter class quest reward", false),
		q("Which quest gives a hunter the Quel'Thalas ranged weapon?", "Horde", "HUNTER", "a hunter class item quest", true),
		q("How do I get Bear Form as a druid?", "Alliance", "DRUID", "the druid Bear Form quest, level 10", false, "Bear Form (druid): "+cs("DRUID", "druid", "Bear Form")),
		q("What level and quest gives druids Aquatic Form?", "Alliance", "DRUID", "the druid Aquatic Form quest, level 16", false, "Aquatic Form (druid): "+cs("DRUID", "druid", "Aquatic Form")),
		q("What quest gives a warrior Berserker Stance?", "Alliance", "WARRIOR", "the Berserker Stance quest, level 30", false, "Berserker Stance (warrior): "+cs("WARRIOR", "warrior", "Berserker Stance")),
		q("How do I get the priest Shadow Word Pain quest?", "Alliance", "PRIEST", "a priest spell with its quest", true, "Shadow Word: Pain (priest): Rank 1 "+cs("PRIEST", "priest", "Shadow Word: Pain")),
		q("What is the rogue Gouge quest?", "Alliance", "ROGUE", "a rogue spell quest", false, "Gouge (rogue): Rank 1 "+cs("ROGUE", "rogue", "Gouge")),
		q("What is the mage quest for Polymorph?", "Alliance", "MAGE", "a mage spell quest", false, "Polymorph (mage): Rank 1 "+cs("MAGE", "mage", "Polymorph")),
		{q: "Which quests give a good weapon at level 12 for a paladin?", side: "Alliance", class: "PALADIN", game: "a quest reward question: the quest reward line, not a class quest chain", src: scQuietSrc, want: []string{"Quest rewards:"}, guide: true},
	}
}

// ---- recipe vendor and drop sources ----

// scSourceRows are what the rows say of the recipe item that teaches a recipe: the vendor rows (with the vendor's name where the npcs table names it) and the creature drop rows.
type scSourceRows struct {
	item         int64
	vendors      []string // the vendor_sources rows, named or "" for an NPC the npcs table lacks
	drops        []string
	named, price int64
}

func scSources(t *testing.T, ds store.DataStore, recipe string) scSourceRows {
	t.Helper()
	rs, _ := ds.Filter("recipes", store.Range{Column: "name", Min: recipe, Max: recipe})
	if len(rs) == 0 {
		t.Fatalf("recipe %q: no row in the snapshot", recipe)
	}
	var out scSourceRows
	spell := num(rs[0]["spell_id"])
	ris, _ := ds.Filter("recipe_items", store.Range{Column: "teaches_spell_id", Min: spell, Max: spell})
	for _, ri := range ris {
		id := num(ri["item_id"])
		out.item = id
		vs, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: id, Max: id})
		for _, v := range vs {
			name := ""
			if n, err := ds.Get("npcs", num(v["npc_id"])); err == nil {
				name = text(n["name"])
			}
			out.vendors = append(out.vendors, name)
			// a reporter's price can be below the item's buy price (a standing discount), so the row's price is raised to the buy price, as the game's base price
			p := num(v["price_copper"])
			if it, err := ds.Get("items", id); err == nil && num(it["buy_price"]) > p && p > 0 {
				p = num(it["buy_price"])
			}
			if p > 0 && (out.price == 0 || p < out.price) {
				out.price = p
			}
		}
		ls, _ := ds.Filter("loot_sources", store.Range{Column: "item_id", Min: id, Max: id})
		for _, l := range ls {
			k := strings.ToLower(text(l["source_kind"]))
			if strings.Contains(k, "creature") || strings.Contains(k, "npc") {
				name := ""
				if n, err := ds.Get("npcs", num(l["source_id"])); err == nil {
					name = text(n["name"])
				}
				out.drops = append(out.drops, name)
			}
		}
	}
	return out
}

// TestOfflineBenchmarkSpecClassBagRecipeSources: whether a pattern, plan or formula is sold by a vendor or dropped is what the vendor and loot rows say: a named vendor or creature is named, and a row whose vendor
// or creature the npcs table lacks still says that a vendor sells it or a creature drops it, never that nothing does.
func TestOfflineBenchmarkSpecClassBagRecipeSources(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, tc := range []struct {
		recipe string
		before bool
	}{
		{"Red Linen Bag", true}, {"Red Woolen Bag", true}, {"Blue Linen Vest", true}, {"Blue Linen Robe", true}, {"Blue Overalls", true}, {"Greater Adept's Robe", true},
		{"Earthen Silk Belt", false}, {"White Bandit Mask", true}, {"Red Mageweave Pants", true}, {"Boots of the Enchanter", false}, {"Stormcloth Gloves", true},
	} {
		src := scSources(t, ds, tc.recipe)
		res, err := learn.Find(rmChar("Alliance", 60), ds, nil, tc.recipe)
		var want, bad string
		got := strings.ReplaceAll(strings.TrimSpace(res.Text), "\n", " ")
		low := strings.ToLower(res.Text)
		namedVendor, namedDrop := "", ""
		for _, v := range src.vendors {
			if v != "" && namedVendor == "" {
				namedVendor = v
			}
		}
		for _, d := range src.drops {
			if d != "" && namedDrop == "" {
				namedDrop = d
			}
		}
		switch {
		case err != nil:
			bad = err.Error()
		case namedVendor != "":
			want = "sold by " + namedVendor
			if !strings.Contains(res.Text, namedVendor) {
				bad = "the vendor the rows name is not named"
			}
		case namedDrop != "":
			want = "dropped by " + namedDrop
			if !strings.Contains(res.Text, namedDrop) || !strings.Contains(low, "drops from") {
				bad = "the creature the rows name is not named"
			}
		case len(src.vendors) > 0:
			want = fmt.Sprintf("sold by %d vendor row(s) the npcs table does not name, from %s", len(src.vendors), map[bool]string{true: moneyOf(src.price), false: "no listed price"}[src.price > 0])
			if !strings.Contains(low, "rows do say") || !strings.Contains(low, "vendor sells it") && !strings.Contains(low, "vendors sell it") {
				bad = "the rows list a vendor and the answer says no vendor sells it"
			} else if src.price > 0 && !strings.Contains(res.Text, "(from "+moneyOf(src.price)+")") {
				bad = "the vendor price the rows list is not given"
			}
		case len(src.drops) > 0:
			want = fmt.Sprintf("dropped by %d creature row(s) the npcs table does not name", len(src.drops))
			if !strings.Contains(low, "drop") || !strings.Contains(low, "rows do say") {
				bad = "the rows list a creature drop and the answer says nothing drops it"
			}
		default:
			want = "no vendor or creature row: the answer names no place"
			if !strings.Contains(low, "names no place") {
				bad = "the rows list none and the answer names one"
			}
		}
		g := ask.GuideLookup("Where do I buy the pattern "+tc.recipe+"?") || ask.RecipeSourceGuide(ds, "Where do I buy the pattern "+tc.recipe+"?")
		if bad == "" && !g {
			bad = "no guide page may be read for the place"
		}
		out = append(out, prRow("Where do I get the recipe for "+tc.recipe+": vendor or drop?", got, want+"; a guide page may be read", scVendSrc, tc.before, bad))
	}
	finish(t, "recipe-vendor-drop", "Offline recipe sources: sold by a vendor or dropped, from the rows", out)
}

func moneyOf(c int64) string {
	var p []string
	if g := c / 10000; g > 0 {
		p = append(p, fmt.Sprintf("%dg", g))
	}
	if s := c % 10000 / 100; s > 0 {
		p = append(p, fmt.Sprintf("%ds", s))
	}
	if k := c % 100; k > 0 {
		p = append(p, fmt.Sprintf("%dc", k))
	}
	return strings.Join(p, " ")
}

// ---- crafted bags, quivers and ammo pouches ----

// scBag is a container a recipe makes, read from the rows apart from the advisor.
type scBag struct {
	name, prof string
	class, sub int64
	skill      int64
}

var (
	scBagOnce  sync.Once
	scBagCache map[string][]scBag
)

// scBags are the containers the profession's recipes make, in order of skill: the container rows of the items table are read once for the package and matched to the recipes by the item each makes.
func scBags(t *testing.T, profs ...string) []scBag {
	t.Helper()
	ds := ezStore()
	scBagOnce.Do(func() {
		items := map[int64]store.Row{}
		for _, class := range []int64{1, 11} {
			rows, err := ds.Filter("items", store.Range{Column: "class_id", Min: class, Max: class})
			if err != nil {
				t.Fatal(err)
			}
			for _, it := range rows {
				items[num(it["id"])] = it
			}
		}
		scBagCache = map[string][]scBag{}
		for _, prof := range []string{"Tailoring", "Leatherworking", "Engineering", "Blacksmithing"} {
			rows, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range rows {
				it := items[num(r["creates_item_id"])]
				if it == nil {
					continue
				}
				c, sub := num(it["class_id"]), num(it["subclass_id"])
				if c == 1 || c == 11 && (sub == 2 || sub == 3) {
					scBagCache[prof] = append(scBagCache[prof], scBag{text(it["name"]), prof, c, sub, num(r["learn_skill"])})
				}
			}
		}
	})
	var out []scBag
	for _, prof := range profs {
		out = append(out, scBagCache[prof]...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].skill < out[j].skill })
	return out
}

func scBagsWhere(bs []scBag, keep func(scBag) bool) []scBag {
	var out []scBag
	for _, b := range bs {
		if keep(b) {
			out = append(out, b)
		}
	}
	return out
}

// scCraftedLines are the bag lines of the crafted bag block of the facts.
func scCraftedLines(facts string) []string {
	var out []string
	in := false
	for _, l := range strings.Split(facts, "\n") {
		switch {
		case strings.HasPrefix(l, scCraftMsk):
			in = true
		case in && strings.HasPrefix(l, "- "):
			out = append(out, l)
		default:
			in = false
		}
	}
	return out
}

// scBagFacts is the facts lines the advisor adds for a bag question.
func scBagFacts(q string) string {
	ds := ezStore()
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.KitBagFacts(ds, q), ask.CraftedBagFacts(ds, q), ask.AmmoBagFacts(ds, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// TestOfflineBenchmarkSpecClassBagBagSize: a bag, pack or quiver asked for its slots carries the line that the data holds no slot count, so none is given from memory, and a guide page may be read.
func TestOfflineBenchmarkSpecClassBagBagSize(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q      string
		before bool
	}{
		{"How many slots does a Small Silk Pack have?", true}, {"How many slots does a Mooncloth Bag have?", false}, {"How many slots does the Heavy Quiver have?", false},
		{"How many slots does a Soul Pouch hold?", false}, {"How many slots is the Big Bag of Enchantment?", false}, {"Which tailored bag has 16 slots?", false},
		{"How many slots does Crusader's Knapsack have?", true}, {"How many slots does the Green Silk Pack hold?", true},
	} {
		facts := scBagFacts(tc.q)
		bad := ""
		if !strings.Contains(facts, scBagMark) {
			bad = "no " + scBagMark
		} else if !ask.GuideLookup(tc.q) {
			bad = "no guide page may be read"
		}
		out = append(out, prRow(tc.q, firstLine(facts), "the data holds no slot count: say so and give none; a guide page may be read", scSizeSrc, tc.before, bad))
	}
	finish(t, "bag-size", "Offline crafted bag sizes: the data holds no slot count", out)
}

// TestOfflineBenchmarkSpecClassBagCraftedBags: which bags, quivers and ammo pouches a profession crafts, at which skill and how each is learned, is the recipe rows': each bag the question asks for is listed with its
// skill, and none that it does not ask for.
func TestOfflineBenchmarkSpecClassBagCraftedBagsA(t *testing.T) {
	scCraftedRun(t, "bag-crafted-a", "Offline crafted bags and quivers: which a profession makes (a)", 0, 6)
}

// TestOfflineBenchmarkSpecClassBagCraftedBagsB: the same, for the kinds of bag and quiver.
func TestOfflineBenchmarkSpecClassBagCraftedBagsB(t *testing.T) {
	scCraftedRun(t, "bag-crafted-b", "Offline crafted bags and quivers: which a profession makes (b)", 6, 10)
}

// TestOfflineBenchmarkSpecClassBagCraftedBagsC: the same, for a bag named by its own name.
func TestOfflineBenchmarkSpecClassBagCraftedBagsC(t *testing.T) {
	scCraftedRun(t, "bag-crafted-c", "Offline crafted bags and quivers: the skill of a named bag", 10, 16)
}

func scCraftedRun(t *testing.T, area, title string, from, to int) {
	t.Helper()
	tail := scBags(t, "Tailoring")
	leath := scBags(t, "Leatherworking")
	plain := func(b scBag) bool { return b.class == 1 && b.sub == 0 }
	kind := func(c, s int64) func(scBag) bool { return func(b scBag) bool { return b.class == c && b.sub == s } }
	cases := []struct {
		q      string
		want   []scBag
		before bool
	}{
		{"Which bags can leatherworkers craft?", scBagsWhere(leath, func(b scBag) bool { return b.class == 11 || b.sub == 0 }), true},
		{"What is the first bag a tailor can make and at what skill?", scBagsWhere(tail, plain), true},
		{"What bag does tailoring make at 150?", scBagsWhere(tail, func(b scBag) bool { return plain(b) && b.skill <= 150 }), true},
		{"What is the biggest bag a tailor can make?", scBagsWhere(tail, plain), true},
		{"What quiver can a leatherworker craft?", scBagsWhere(leath, kind(11, 2)), true},
		{"Which ammo pouches can leatherworkers make?", scBagsWhere(leath, kind(11, 3)), true},
		{"What do I need to craft a quiver at level 20?", scBagsWhere(leath, kind(11, 2)), true},
		{"Which soul bags can a tailor make?", scBagsWhere(tail, kind(1, 1)), true},
		{"Which herb bags can tailors craft?", scBagsWhere(tail, kind(1, 2)), true},
		{"Which enchanting bags can a tailor make?", scBagsWhere(tail, kind(1, 3)), true},
		{"What skill do I need to craft a Runecloth Bag?", scBagsWhere(tail, func(b scBag) bool { return b.name == "Runecloth Bag" }), true},
		{"What skill does Core Felcloth Bag need?", scBagsWhere(tail, func(b scBag) bool { return b.name == "Core Felcloth Bag" }), true},
		{"What skill do I need to make a Light Leather Quiver?", scBagsWhere(leath, func(b scBag) bool { return b.name == "Light Leather Quiver" }), true},
		{"At what skill can I make the Mooncloth Bag?", scBagsWhere(tail, func(b scBag) bool { return b.name == "Mooncloth Bag" }), true},
		{"How do I learn the recipe for the Heavy Leather Ammo Pouch?", scBagsWhere(leath, func(b scBag) bool { return b.name == "Heavy Leather Ammo Pouch" }), true},
		{"Can I craft a Kodo Hide Bag and at what skill?", scBagsWhere(leath, func(b scBag) bool { return b.name == "Kodo Hide Bag" }), true},
	}
	var out []benchRow
	for _, tc := range cases[from:to] {
		facts := scBagFacts(tc.q)
		lines := scCraftedLines(facts)
		var wantTxt []string
		bad := ""
		want := tc.want
		if len(want) > 20 {
			want = want[:20]
			if strings.Contains(tc.q, " at 150") {
				want = tc.want[len(tc.want)-20:]
			}
		}
		for _, b := range want {
			wantTxt = append(wantTxt, fmt.Sprintf("%s skill %d", b.name, b.skill))
			found := false
			for _, l := range lines {
				found = found || strings.HasPrefix(l, "- "+b.name+" (") && strings.Contains(l, fmt.Sprintf("skill %d", b.skill))
			}
			if !found && bad == "" {
				bad = fmt.Sprintf("%s at skill %d is not listed", b.name, b.skill)
			}
		}
		if bad == "" && len(lines) != len(want) {
			bad = fmt.Sprintf("%d bag lines, the rows give %d", len(lines), len(want))
		}
		if bad == "" && !strings.Contains(facts, "no slot count") {
			bad = "no line that the data holds no slot count"
		}
		got := fmt.Sprintf("%d bag lines: %s", len(lines), strings.Join(firstN(lines, 3), " | "))
		out = append(out, prRow(tc.q, got, strings.Join(firstN(wantTxt, 6), "; ")+fmt.Sprintf(" (%d bags from the recipe rows, no slot count)", len(want)), scBagSrc, tc.before, bad))
	}
	finish(t, area, title, out)
}

func firstN(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// TestOfflineBenchmarkSpecClassBagBagControls: a bag question that is none of these must not get the crafted list.
func TestOfflineBenchmarkSpecClassBagBagControls(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"What is the best bag for a hunter?",
		"Where do I buy a bag?",
		"Which tailoring recipe makes Mooncloth?",
		"How many bag slots does the bank have?",
		"Should I buy a bigger bag at level 30?",
		"What is the best tailoring recipe to level at 100?",
	} {
		facts := scBagFacts(q)
		bad := ""
		if strings.Contains(facts, scCraftMsk) {
			bad = "the crafted bag list was added to a question about something else"
		}
		out = append(out, prRow(q, firstLine(facts), "no crafted bag list: another line or the tools answer it", scQuietSrc, false, bad))
	}
	finish(t, "bag-controls", "Offline crafted bags: no list for other questions", out)
}
