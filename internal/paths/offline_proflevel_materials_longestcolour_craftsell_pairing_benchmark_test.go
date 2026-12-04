package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline profession leveling, material total, longest-lasting recipe, craft-to-sell and pairing benchmark: what the advisor puts in front of the model when a player asks
// which recipe to make at a skill and in what order a profession is leveled, how many of each material a range of skill points takes, which recipes stay orange or yellow the
// longest, whether a crafted item sells to a vendor for more than it costs, and which gathering profession goes with which crafting profession, beside the dataset's rows
// (profession_routes, the wow-professions.com Forever guides' steps; recipes with their learn, yellow and grey skills; recipe_reagents; items' vendor prices; vendor_sources; profession_notes'
// pairings), with no network and no browser. The reference of each case is worked out here from the tables, never through the advisor. The dataset holds no Auction House price and no
// number of items a craft makes, so a sell case is a vendor figure: the item's sell price against its materials' cost (a material a vendor sells at its buy price, any other at the price a vendor
// would pay for it). A row marked "before" gave the model no line, a wrong line or no total before the fix. A difference the dataset's own rows cause is marked "(data)".
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	plRouteSrc   = "dataset profession_routes (the wow-professions.com Forever guide's steps: skill_from, skill_to, recipe_name, crafts, materials per craft)"
	plTotalSrc   = "dataset profession_routes (crafts scaled to the skill range, times each craft's materials), recipes (creates_item_id): a material an earlier step crafts is not added again"
	plColourSrc  = "dataset recipes (learn_skill, yellow_skill, grey_skill; green halfway between yellow and grey; skill_line_name)"
	plSellSrc    = "dataset items (sell_price, buy_price), recipes (creates_item_id), recipe_reagents (reagent_item_id, count), vendor_sources; no Auction House price"
	plPairingSrc = "dataset profession_notes (section pairings: subject, related, text); game: ore and stone feed Blacksmithing and Engineering, herbs Alchemy, hides and leather Leatherworking"
)

// plStep is a main step of a profession's route as the dataset holds it.
type plStep struct {
	from, to, crafts int
	recipe           string
	spell            int64
	mats             []plMat
	gather           bool
}

type plMat struct {
	id    int64
	name  string
	count int
}

// plMats reads the store's column-by-column list: n ids, n names, n counts.
func plMats(v any) []plMat {
	l, _ := v.([]any)
	n := len(l) / 3
	var out []plMat
	for i := 0; i < n; i++ {
		id, _ := l[i].(int64)
		name, _ := l[n+i].(string)
		c, _ := l[2*n+i].(int64)
		out = append(out, plMat{id, name, int(c)})
	}
	return out
}

// plRoute is a profession's main route rows, lowest skill first.
func plRoute(t *testing.T, prof string) []plStep {
	t.Helper()
	var out []plStep
	for _, r := range tsRows(t, "profession_routes", "profession", prof) {
		if num(r["alternative_of"]) > 0 || num(r["skill_to"]) <= num(r["skill_from"]) {
			continue
		}
		out = append(out, plStep{from: int(num(r["skill_from"])), to: int(num(r["skill_to"])), crafts: int(num(r["crafts"])), recipe: text(r["recipe_name"]), spell: num(r["recipe_spell_id"]),
			mats: plMats(r["materials"]), gather: text(r["kind"]) == "gather"})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].from < out[j].from })
	if len(out) == 0 {
		t.Fatalf("profession_routes: no rows for %s", prof)
	}
	return out
}

// between is the crafts of a step between two skills inside it, rounded up.
func (s plStep) between(lo, hi int) int {
	lo, hi = max(lo, s.from), min(hi, s.to)
	if hi <= lo {
		return 0
	}
	return (s.crafts*(hi-lo) + (s.to - s.from) - 1) / (s.to - s.from)
}

// plChar is a Horde mage with one profession at a skill.
func plChar(prof string, skill int) character.Character {
	return tsChar("Horde", 60, tsSkill{prof, skill, 300})
}

func plPlanFacts(prof string, skill int) func(q string) string {
	return func(q string) string { return ask.ProfessionPlanFacts(plChar(prof, skill), tsStore(), q) }
}

// plOrder is the facts line the dataset's route gives at a skill: the step that covers it, then the next two.
func plOrder(t *testing.T, prof string, skill int) (want []string, ref string) {
	t.Helper()
	route := plRoute(t, prof)
	i := -1
	for k, s := range route {
		if skill >= s.from && skill < s.to {
			i = k
			break
		}
	}
	if i < 0 {
		t.Fatalf("%s %d: no step covers it", prof, skill)
	}
	var steps []string
	for k := i; k < min(i+3, len(route)); k++ {
		s := route[k]
		lead := map[bool]string{true: "Now", false: "Then"}[k == i]
		start := max(skill, s.from)
		if s.gather {
			w := fmt.Sprintf("%s: skill %d to %d: gather", lead, start, s.to)
			want, steps = append(want, w), append(steps, fmt.Sprintf("%d-%d gather", start, s.to))
			continue
		}
		left := s.crafts
		if skill > s.from {
			left = (s.crafts*(s.to-skill) + (s.to - s.from) - 1) / (s.to - s.from)
		}
		want = append(want, fmt.Sprintf("%s: skill %d to %d: %d x %s", lead, start, s.to, left, s.recipe))
		steps = append(steps, fmt.Sprintf("%d-%d %d x %s", start, s.to, left, s.recipe))
	}
	return want, "dataset route at " + prof + " " + fmt.Sprint(skill) + ": " + strings.Join(steps, "; ")
}

// TestOfflineBenchmarkProfLevelOrder: the order of the recipes for a skill, however the player words the question: the step the skill is in, the next two, the crafts left in the first.
func TestOfflineBenchmarkProfLevelOrder(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, prof string
		skill   int
		before  bool
	}{
		{"Which recipe should I make at Blacksmithing 60?", "Blacksmithing", 60, true},
		{"What is the best recipe for Tailoring at 100?", "Tailoring", 100, true},
		{"How do I go from 200 to 225 in Engineering?", "Engineering", 200, true},
		{"What is the next recipe for my Leatherworking?", "Leatherworking", 250, true},
		{"Which Alchemy recipe now?", "Alchemy", 140, true},
		{"What do I craft to level Alchemy from 1 to 75?", "Alchemy", 1, false},
		{"What is the fastest way to level Cooking from 1?", "Cooking", 1, false},
		{"What should I make for skill ups in Enchanting?", "Enchanting", 120, false},
		{"Walk me through leveling First Aid", "First Aid", 1, false},
		{"Which recipes should I use to level Tailoring?", "Tailoring", 215, false},
		{"Where should I go to level Mining?", "Mining", 100, false},
		{"What is the cheapest way to get Herbalism to 150?", "Herbalism", 70, false},
	} {
		want, ref := plOrder(t, c.prof, c.skill)
		cases = append(cases, ckCase{q: c.q, ref: ref, src: plRouteSrc, facts: plPlanFacts(c.prof, c.skill), want: want, before: c.before})
	}
	ckRun(t, "advice-proflevel-order", "Offline profession leveling: the order of recipes at a skill", cases)
}

// plTotal is the materials of a skill range from the route rows, each as "N Name": every step's crafts scaled to the range, times one craft's materials, a material an earlier step of the range crafts left out.
func plTotal(t *testing.T, prof string, from, to int) (want []string, ref string) {
	t.Helper()
	total := map[string]int{}
	var order []string
	made := map[int64]bool{}
	for _, s := range plRoute(t, prof) {
		n := s.between(from, to)
		if s.gather || n == 0 {
			continue
		}
		for _, m := range s.mats {
			if made[m.id] {
				continue
			}
			if _, ok := total[m.name]; !ok {
				order = append(order, m.name)
			}
			total[m.name] += m.count * n
		}
		for _, r := range tsRows(t, "recipes", "spell_id", s.spell) {
			if id := num(r["creates_item_id"]); id > 0 {
				made[id] = true
			}
		}
	}
	if len(order) == 0 {
		t.Fatalf("%s %d to %d: the route rows hold no materials", prof, from, to)
	}
	for _, name := range order {
		want = append(want, fmt.Sprintf("%d %s", total[name], name))
	}
	return want, fmt.Sprintf("dataset route %s %d to %d, materials added over the steps: %s", prof, from, to, strings.Join(want, ", "))
}

// TestOfflineBenchmarkProfLevelMaterialTotals: how many of each material a skill range takes is the route's crafts in the range times a craft's materials, added over every step; before the fix the facts held
// the next three steps only, each with its own counts, and no total.
func TestOfflineBenchmarkProfLevelMaterialTotals(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, prof  string
		from, to int
		before   bool
	}{
		{"How many Silk Cloth do I need to take Tailoring from 100 to 150?", "Tailoring", 100, 150, true},
		{"How many bars do I need to level Blacksmithing from 60 to 100?", "Blacksmithing", 60, 100, true},
		{"What materials does Alchemy take from 1 to 75?", "Alchemy", 1, 75, true},
		{"How much do I need to get Engineering from 1 to 75?", "Engineering", 1, 75, true},
		{"How many leather do I need to level Leatherworking from 100 to 150?", "Leatherworking", 100, 150, true},
		{"How many bandages worth of cloth to level First Aid from 1 to 150?", "First Aid", 1, 150, true},
		{"What do I need to take Cooking from 1 to 100?", "Cooking", 1, 100, false},
		{"Everything I need for Enchanting from 1 to 100?", "Enchanting", 1, 100, true},
		{"How many bolts of Linen Cloth to get Tailoring from 1 to 30?", "Tailoring", 1, 30, false},
		{"How many bars to level Blacksmithing to 75?", "Blacksmithing", 60, 75, false},
	} {
		want, ref := plTotal(t, c.prof, c.from, c.to)
		skill := c.from
		cases = append(cases, ckCase{q: c.q, ref: ref, src: plTotalSrc, facts: plPlanFacts(c.prof, skill), want: want, before: c.before})
	}
	ckRun(t, "advice-proflevel-material-totals", "Offline profession leveling: materials for a skill range", cases)
}

// plColours is a profession's recipes that the game keeps orange (or orange and yellow) the longest, from the rows' thresholds: each name with its colour ranges.
type plColour struct {
	name                            string
	learn, yellow, green, grey, end int
}

func plLongest(t *testing.T, prof string, start int, orangeOnly bool) []plColour {
	t.Helper()
	var all []plColour
	seen := map[string]bool{}
	rows := tsRows(t, "recipes", "skill_line_name", prof)
	sort.SliceStable(rows, func(i, j int) bool { return num(rows[i]["spell_id"]) < num(rows[j]["spell_id"]) })
	for _, r := range rows {
		c := plColour{name: text(r["name"]), learn: int(num(r["learn_skill"])), yellow: int(num(r["yellow_skill"])), grey: int(num(r["grey_skill"]))}
		c.green = (c.yellow + c.grey) / 2
		c.end = c.green
		if orangeOnly {
			c.end = c.yellow
		}
		if c.name == "" || c.grey == 0 || c.learn > 300 || start > 0 && (c.learn > start || c.end <= start) {
			continue
		}
		all = append(all, c)
	}
	sort.SliceStable(all, func(i, j int) bool {
		ki, kj := all[i].end, all[j].end
		if start == 0 {
			ki, kj = ki-all[i].learn, kj-all[j].learn
		}
		return ki > kj
	})
	var out []plColour
	for _, c := range all {
		if !seen[c.name] {
			seen[c.name] = true
			out = append(out, c)
		}
	}
	return out
}

func (c plColour) line() string {
	return fmt.Sprintf("%s: learned at %d, orange to %d, yellow %d to %d, green %d to %d, grey from %d", c.name, c.learn, c.yellow-1, c.yellow, c.green-1, c.green, c.grey-1, c.grey)
}

// TestOfflineBenchmarkLongestColour: which recipes of a profession stay orange or yellow the longest, from the rows' learn, yellow and grey skills; before the fix the model got the colour rule and no recipe.
func TestOfflineBenchmarkLongestColour(t *testing.T) {
	f := func(q string) string { return ask.LongestColourFacts(tsStore(), q) }
	var cases []ckCase
	for _, c := range []struct {
		q, prof    string
		start      int
		orangeOnly bool
	}{
		{"Which Alchemy recipe stays yellow the longest?", "Alchemy", 0, false},
		{"Which Tailoring recipe stays orange the longest at skill 100?", "Tailoring", 100, true},
		{"Which Blacksmithing recipes stay orange for the longest from skill 1 to 100?", "Blacksmithing", 1, true},
		{"Which Engineering recipe stays orange or yellow the longest at skill 150?", "Engineering", 150, false},
		{"Which Leatherworking recipes keep giving skill points the longest, yellow or orange?", "Leatherworking", 0, false},
		{"Which Cooking recipe stays orange the longest?", "Cooking", 0, true},
		{"What First Aid recipe stays yellow the longest at skill 100?", "First Aid", 100, false},
		{"Which Enchanting recipe stays orange the longest at skill 200?", "Enchanting", 200, true},
	} {
		top := plLongest(t, c.prof, c.start, c.orangeOnly)
		if len(top) == 0 {
			t.Fatalf("%s: no recipe for %q", c.prof, c.q)
		}
		cases = append(cases, ckCase{q: c.q, ref: "dataset recipes: the longest-lasting is " + top[0].line(), src: plColourSrc, facts: f, want: []string{"1. " + top[0].line()}, before: true})
	}
	ckRun(t, "advice-longest-colour", "Offline profession recipes: which stay orange or yellow the longest", cases)
}

// plCraft is a crafted item's vendor value from the rows: what a vendor pays for it and what its materials cost.
type plCraft struct {
	product       string
	sell, cost    int64
	spell         int64
	learn         int
	learnEstimate bool
}

// plTables are the item, recipe, reagent and vendor rows a sell case reads, taken whole once (a table read is cheaper than a lookup per row).
type plTables struct {
	items    map[int64]store.Row
	byName   map[string]store.Row
	recipes  []store.Row
	reagents map[int64][]store.Row
	vendor   map[int64]bool
}

var (
	plOnce  sync.Once
	plCache plTables
)

func plLoad(t *testing.T) *plTables {
	t.Helper()
	plOnce.Do(func() {
		ds := tsStore()
		plCache = plTables{items: map[int64]store.Row{}, byName: map[string]store.Row{}, reagents: map[int64][]store.Row{}, vendor: map[int64]bool{}}
		items, _ := ds.Filter("items", store.Range{Column: "id"})
		for _, r := range items {
			plCache.items[num(r["id"])] = r
			plCache.byName[text(r["name"])] = r
		}
		plCache.recipes, _ = ds.Filter("recipes", store.Range{Column: "spell_id"})
		sort.SliceStable(plCache.recipes, func(i, j int) bool { return num(plCache.recipes[i]["spell_id"]) < num(plCache.recipes[j]["spell_id"]) })
		reagents, _ := ds.Filter("recipe_reagents", store.Range{Column: "spell_id"})
		for _, r := range reagents {
			plCache.reagents[num(r["spell_id"])] = append(plCache.reagents[num(r["spell_id"])], r)
		}
		vendors, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id"})
		for _, r := range vendors {
			plCache.vendor[num(r["item_id"])] = true
		}
	})
	return &plCache
}

// plCraftOfRecipe is the vendor value of a recipe row's craft.
func plCraftOfRecipe(tb *plTables, rec store.Row) plCraft {
	it := tb.items[num(rec["creates_item_id"])]
	c := plCraft{product: text(it["name"]), sell: num(it["sell_price"]), spell: num(rec["spell_id"])}
	for _, r := range tb.reagents[c.spell] {
		m := tb.items[num(r["reagent_item_id"])]
		each := num(m["sell_price"])
		if tb.vendor[num(m["id"])] && num(m["buy_price"]) > 0 {
			each = num(m["buy_price"])
		}
		c.cost += each * max(num(r["count"]), 1)
	}
	return c
}

// plCraftOf is the vendor value of the craft of the lowest spell id that makes the item.
func plCraftOf(t *testing.T, item string) plCraft {
	t.Helper()
	tb := plLoad(t)
	it, ok := tb.byName[item]
	if !ok {
		t.Fatalf("items: no %s", item)
	}
	for _, r := range tb.recipes {
		if num(r["creates_item_id"]) == num(it["id"]) {
			return plCraftOfRecipe(tb, r)
		}
	}
	t.Fatalf("no recipe makes %s", item)
	return plCraft{}
}

func plMoney(c int64) string {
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

func (c plCraft) net() string {
	switch d := c.sell - c.cost; {
	case d > 0:
		return "gains " + plMoney(d)
	case d < 0:
		return "loses " + plMoney(-d)
	}
	return "breaks even"
}

var plSellItems = []struct{ q, item string }{
	{"Is it worth making Linen Bandages to sell to a vendor?", "Linen Bandage"},
	{"Can I sell Bolt of Linen Cloth to a vendor for profit after crafting it?", "Bolt of Linen Cloth"},
	{"Would crafting a Linen Bag and selling it to a vendor make money?", "Linen Bag"},
	{"Do I make a profit selling Woolen Reagent Bag to a vendor?", "Woolen Reagent Bag"},
	{"Is it worth it to make Rough Copper Bomb to vendor?", "Rough Copper Bomb"},
	{"Can I sell Heavy Linen Bandage to a vendor at a profit?", "Heavy Linen Bandage"},
}

// TestOfflineBenchmarkCraftSellValueA and B: whether a crafted item sells to a vendor for more than its materials cost is the item's sell price against the materials' cost; before the fix the facts said the data
// holds vendor prices and gave none, so the model had no figure.
func TestOfflineBenchmarkCraftSellValueA(t *testing.T) { plSellRun(t, "a", plSellItems[:3]) }
func TestOfflineBenchmarkCraftSellValueB(t *testing.T) { plSellRun(t, "b", plSellItems[3:]) }

func plSellRun(t *testing.T, part string, items []struct{ q, item string }) {
	c := plChar("Tailoring", 100)
	f := func(q string) string { return ask.CraftSellFacts(c, tsStore(), q) }
	var cases []ckCase
	for _, x := range items {
		k := plCraftOf(t, x.item)
		cases = append(cases, ckCase{q: x.q, ref: fmt.Sprintf("dataset: %s sells to a vendor for %s; its materials cost %s at vendor prices; the craft %s", x.item, plMoney(k.sell), plMoney(k.cost), k.net()), src: plSellSrc, facts: f,
			want: []string{x.item + " (", "a vendor pays " + plMoney(k.sell) + " for it", "the craft " + k.net()}, not: []string{"Auction House price of"}, before: true})
	}
	ckRun(t, "advice-craft-sell-value-"+part, "Offline crafted items: vendor value against materials ("+part+")", cases)
}

// TestOfflineBenchmarkCraftSellList: a question with no item names the profession's crafts that pay most above their materials, among the recipes learnable at the skill: the profession the question names, else the
// character's crafting professions.
func TestOfflineBenchmarkCraftSellList(t *testing.T) {
	c := plChar("Tailoring", 100)
	f := func(q string) string { return ask.CraftSellFacts(c, tsStore(), q) }
	tb := plLoad(t)
	var top plCraft
	seen := map[int64]bool{}
	for _, r := range tb.recipes {
		item := num(r["creates_item_id"])
		if text(r["skill_line_name"]) != "Tailoring" || item == 0 || seen[item] || int(num(r["learn_skill"])) > 100 || len(tb.reagents[num(r["spell_id"])]) == 0 || text(tb.items[item]["name"]) == "" {
			continue
		}
		seen[item] = true
		if k := plCraftOfRecipe(tb, r); k.sell-k.cost > top.sell-top.cost {
			top = k
		}
	}
	ref := fmt.Sprintf("dataset: the Tailoring craft learnable at skill 100 with the most above its materials is %s (%s above)", top.product, plMoney(top.sell-top.cost))
	want := []string{"1. " + top.product + " (", "the craft gains " + plMoney(top.sell-top.cost)}
	ckRun(t, "advice-craft-sell-list", "Offline crafted items: which of a profession's crafts pay most at a vendor", []ckCase{
		{q: "Which Tailoring items can I make to sell to a vendor for a profit?", ref: ref, src: plSellSrc, facts: f, want: want, before: true},
		{q: "Which crafted items can I sell to a vendor for a profit?", ref: ref + " (the character's profession)", src: plSellSrc, facts: f, want: want, before: true},
	})
}

// plPairing is the dataset's pairing note of two professions, in either order ("" when it holds none).
func plPairing(t *testing.T, a, b string) string {
	t.Helper()
	for _, r := range tsRows(t, "profession_notes", "section", "pairings") {
		s, o := text(r["subject"]), text(r["related"])
		if strings.EqualFold(s, a) && strings.EqualFold(o, b) || strings.EqualFold(s, b) && strings.EqualFold(o, a) {
			return text(r["text"])
		}
	}
	return ""
}

// TestOfflineBenchmarkProfessionPairings: the gathering profession a crafting profession goes with, and the crafting profession a gatherer feeds, are the dataset's pairing notes; two professions with no note
// are said to have none.
func TestOfflineBenchmarkProfessionPairings(t *testing.T) {
	c := character.Character{Class: "WARRIOR", Faction: "Horde"}
	f := func(q string) string { return ask.ProfessionPairingFacts(c, tsStore(), q) }
	var cases []ckCase
	for _, x := range []struct {
		q, a, b string
	}{
		{"Which gathering profession goes best with Alchemy?", "Herbalism", "Alchemy"},
		{"Does Skinning pair with Leatherworking?", "Skinning", "Leatherworking"},
		{"Should Mining go with Blacksmithing?", "Mining", "Blacksmithing"},
		{"Does Mining go with Engineering?", "Mining", "Engineering"},
		{"What should I pair with Tailoring?", "Tailoring", "Enchanting"},
		{"Which crafting profession pairs with Herbalism?", "Herbalism", "Alchemy"},
		{"What is the best profession to combine with Leatherworking?", "Skinning", "Leatherworking"},
	} {
		note := plPairing(t, x.a, x.b)
		if note == "" {
			t.Fatalf("profession_notes: no pairing %s + %s", x.a, x.b)
		}
		cases = append(cases, ckCase{q: x.q, ref: fmt.Sprintf("dataset pairing %s + %s: %s", x.a, x.b, note), src: plPairingSrc, facts: f, want: []string{x.a + " + " + x.b + ": " + note}, before: true})
	}
	for _, x := range []struct{ q, a, b string }{
		{"Does Mining pair with Tailoring?", "Mining", "Tailoring"},
		{"Does Herbalism go with Blacksmithing?", "Herbalism", "Blacksmithing"},
	} {
		if plPairing(t, x.a, x.b) != "" {
			t.Fatalf("profession_notes: a pairing note for %s + %s", x.a, x.b)
		}
		cases = append(cases, ckCase{q: x.q, ref: fmt.Sprintf("the dataset has no pairing note for %s + %s: say so", x.a, x.b), src: plPairingSrc, facts: f, want: []string{"no pairing note for " + x.a + " and " + x.b}, before: true})
	}
	ckRun(t, "advice-profession-pairings", "Offline profession pairings: gatherer with crafter", cases)
}

// TestOfflineBenchmarkProfessionPairingFeeds: a pairing note says the gatherer feeds the crafter, and the dataset agrees: recipes of the crafting profession take items that the gatherer's nodes yield.
func TestOfflineBenchmarkProfessionPairingFeeds(t *testing.T) {
	ds := tsStore()
	nodes, _ := ds.Filter("gathering_nodes", store.Range{Column: "node_id"})
	yields, _ := ds.Filter("gathering_yields", store.Range{Column: "node_id"})
	reagents, _ := ds.Filter("recipe_reagents", store.Range{Column: "spell_id"})
	bySpell := map[int64][]int64{}
	for _, r := range reagents {
		bySpell[num(r["spell_id"])] = append(bySpell[num(r["spell_id"])], num(r["reagent_item_id"]))
	}
	var out []benchRow
	for _, x := range [][2]string{{"Herbalism", "Alchemy"}, {"Mining", "Blacksmithing"}, {"Mining", "Engineering"}} {
		profOf := map[int64]string{}
		for _, n := range nodes {
			profOf[num(n["node_id"])] = text(n["profession"])
		}
		fed := map[int64]bool{}
		for _, y := range yields {
			if profOf[num(y["node_id"])] == x[0] {
				fed[num(y["item_id"])] = true
			}
		}
		total, uses := 0, 0
		for _, r := range tsRows(t, "recipes", "skill_line_name", x[1]) {
			total++
			for _, id := range bySpell[num(r["spell_id"])] {
				if fed[id] {
					uses++
					break
				}
			}
		}
		note := ""
		for _, a := range professions.Pairings(character.Character{Class: "WARRIOR"}, ds) {
			if a.A == x[0] && a.B == x[1] {
				note = a.Reason
			}
		}
		out = append(out, benchRow{fmt.Sprintf("%s feeds %s: the note against the recipes", x[0], x[1]), fmt.Sprintf("%s + %s: %s", x[0], x[1], note), fmt.Sprintf("%d of %d %s recipes take an item an %s node yields", uses, total, x[1], x[0]), plPairingSrc + "; gathering_nodes, gathering_yields, recipe_reagents",
			resultIf(note != "" && uses > 0, "the note names a feed the recipes do not use")})
	}
	finish(t, "advice-profession-pairing-feeds", "Offline profession pairings: the feed is in the recipes", out)
}
