package paths_test

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/farm"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline item-source benchmark: the answers to "where do I get this item", "who sells it", "where does it drop" and
// "where do I learn this recipe", for both factions and a spread of levels, beside the dataset's own rows (loot_sources,
// vendor_sources, npcs, recipes, recipe_items, trainers, trainer_spells), with no network. It reads the places, advice,
// sources and drops snapshots together (every row of each is the dataset's). The dataset names no vendor in these snapshots
// (every vendor_sources npc has no name), so the cases that need a named vendor give two of an item's real vendor rows a
// name and a zone (one in a Horde capital, one in an Alliance capital), the one thing composed here; the rest stay the
// dataset's. A difference whose cause is a missing or wrong dataset row is marked "(data)". make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	isVendorSrc = "dataset vendor_sources (npc_id, price_copper), items.buy_price; two vendors named for the case (Stormwind City, Orgrimmar)"
	isNoNameSrc = "dataset vendor_sources (npc_id, price_copper); npcs holds no name for any of them"
	isDropSrc   = "dataset loot_sources (creature: drops, kills), npcs (name)"
	isObjectSrc = "dataset loot_sources (object: drops, kills)"
	isFarmSrc   = "dataset loot_sources (drops, kills per creature or object)"
	isLearnSrc  = "dataset recipes (learn_skill, learned_from), recipe_items, trainer_spells, trainers, vendor_sources, loot_sources, npcs"
	isCraftSrc  = "dataset recipes (skill_line_name, learn_skill), loot_sources (crafted)"
)

// isUnion reads several stores as one: a row is the first store's that has it, a filter is every store's rows without
// the repeats.
type isUnion []store.DataStore

func (u isUnion) Get(table string, id int64) (store.Row, error) {
	var err error
	for _, d := range u {
		r, e := d.Get(table, id)
		if e == nil {
			return r, nil
		}
		err = e
	}
	return nil, err
}

func (u isUnion) Filter(table string, rg ...store.Range) ([]store.Row, error) {
	var out []store.Row
	var err error
	seen, ok := map[string]bool{}, false
	for _, d := range u {
		rows, e := d.Filter(table, rg...)
		if e != nil {
			err = e
			continue
		}
		ok = true
		for _, r := range rows {
			if k := fmt.Sprint(r); !seen[k] {
				seen[k] = true
				out = append(out, r)
			}
		}
	}
	if ok {
		err = nil
	}
	return out, err
}

func (u isUnion) SearchName(table, text string, limit int) ([]store.Row, error) {
	var out []store.Row
	var err error
	ok := false
	for _, d := range u {
		rows, e := d.SearchName(table, text, limit)
		if e != nil {
			err = e
			continue
		}
		ok = true
		out = append(out, rows...)
	}
	if ok {
		err = nil
	}
	return out, err
}

var (
	isOnce  sync.Once
	isCache store.DataStore
)

func isStore() store.DataStore {
	isOnce.Do(func() {
		isCache = isUnion{store.NewDir(qbPlacesDir), store.NewDir(qbAdviceDir), store.NewDir(srcDir), store.NewDir(rdDir)}
	})
	return isCache
}

// isNamedStore names (and places) the vendors the dataset has a row for and no name.
type isNamedStore struct {
	store.DataStore
	npcs map[int64][2]string // npc id -> name, zone
}

func (n isNamedStore) Get(table string, id int64) (store.Row, error) {
	if v, ok := n.npcs[id]; ok && table == "npcs" {
		return store.Row{"id": id, "name": v[0], "zone_name": v[1]}, nil
	}
	return n.DataStore.Get(table, id)
}

func isChar(side string, level int) character.Character {
	return character.Character{Name: "Benchtest", Faction: side, Class: "MAGE", Level: &level}
}

func isItem(t *testing.T, name string) int64 {
	t.Helper()
	return num(rowByName(t, isStore(), "items", name)["id"])
}

func isRows(t *testing.T, table, col string, id int64) []store.Row {
	t.Helper()
	return mbRows(t, isStore(), table, col, id)
}

// isSideOf is the side a capital or starting zone belongs to, written here and not read from the advisor.
func isSideOf(zone string) string {
	switch zone {
	case "Orgrimmar", "Durotar", "Undercity", "Tirisfal Glades", "Silverpine Forest", "Mulgore", "Thunder Bluff":
		return "Horde"
	case "Stormwind City", "Elwynn Forest", "Westfall", "Ironforge", "Dun Morogh", "Loch Modan", "Darnassus", "Teldrassil":
		return "Alliance"
	}
	return ""
}

// isVendorRows are an item's vendor rows by npc id, with the item's base price (the dearer of the listed price and the
// item's own buy price).
func isVendorRows(t *testing.T, id int64) (rows []store.Row, base func(store.Row) int64) {
	t.Helper()
	seen := map[int64]bool{}
	for _, r := range isRows(t, "vendor_sources", "item_id", id) {
		if !seen[num(r["npc_id"])] {
			seen[num(r["npc_id"])] = true
			rows = append(rows, r)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return num(rows[i]["npc_id"]) < num(rows[j]["npc_id"]) })
	it, _ := isStore().Get("items", id)
	return rows, func(r store.Row) int64 { return max(num(r["price_copper"]), num(it["buy_price"])) }
}

// isNameTwo gives the first two vendor rows of an item a name and a zone: the first an Alliance capital's, the second a Horde
// capital's.
func isNameTwo(t *testing.T, id int64) (ds isNamedStore, ally, horde store.Row, base func(store.Row) int64) {
	t.Helper()
	rows, base := isVendorRows(t, id)
	if len(rows) < 2 {
		t.Fatalf("item %d: %d vendor rows, the case needs two", id, len(rows))
	}
	a, h := num(rows[0]["npc_id"]), num(rows[1]["npc_id"])
	ds = isNamedStore{isStore(), map[int64][2]string{a: {fmt.Sprintf("Stormwind Seller %d", a), "Stormwind City"}, h: {fmt.Sprintf("Orgrimmar Seller %d", h), "Orgrimmar"}}}
	return ds, rows[0], rows[1], base
}

// ---- who sells it: the side of a vendor ----

var isVendorCases = []struct {
	item  string
	level int
}{{"Coarse Thread", 5}, {"Empty Vial", 20}, {"Bleach", 20}, {"Silken Thread", 40}, {"Heavy Silken Thread", 60}, {"Simple Flour", 10}}

func TestOfflineBenchmarkItemSourceVendorSide(t *testing.T) {
	var out []benchRow
	for _, tc := range isVendorCases {
		id := isItem(t, tc.item)
		ds, ally, horde, base := isNameTwo(t, id)
		for _, side := range []string{"Horde", "Alliance"} {
			res := paths.For(isChar(side, tc.level), ds, id, paths.Options{})
			want, other := horde, ally // the vendor of the player's side
			if side == "Alliance" {
				want, other = ally, horde
			}
			wantName, otherName := ds.npcs[num(want["npc_id"])][0], ds.npcs[num(other["npc_id"])][0]
			p, ok := res.Best()
			got := res.Text()
			good := ok && p.Offer != nil && p.Offer.Vendor == wantName && p.Offer.PriceCopper == base(want) && !strings.Contains(got, otherName)
			if ok && p.Offer != nil {
				got = fmt.Sprintf("%s for %s", p.Offer.Vendor, p.Offer.Price)
			}
			out = append(out, benchRow{fmt.Sprintf("Where do I buy %s? (%s, level %d)", tc.item, side, tc.level), got,
				fmt.Sprintf("%s for %dc (the %s vendor row; the other row is %s's)", wantName, base(want), strings.ToLower(side), strings.ToLower(isSideOf(ds.npcs[num(other["npc_id"])][1]))), isVendorSrc, resultIf(good, "a vendor of the other side, or the wrong price")})
		}
	}
	finish(t, "advice-item-source-vendor-side", "Offline item sources: the vendor named for each side", out)
}

func TestOfflineBenchmarkItemSourceVendorSearchSide(t *testing.T) {
	var out []benchRow
	for _, item := range []string{"Coarse Thread", "Empty Vial", "Silken Thread"} {
		id := isItem(t, item)
		ds, _, _, _ := isNameTwo(t, id)
		for _, side := range []string{"Horde", "Alliance"} {
			res := vendors.Search(ds, nil, vendors.Query{Text: item, Faction: side})
			var bad []string
			listed := 0
			for _, f := range res.Found {
				if !strings.Contains(f.Name, "Seller") {
					continue
				}
				listed++
				if s := isSideOf(f.Zone); s != "" && s != side {
					bad = append(bad, f.Name+" ("+f.Zone+")")
				}
				if f.Faction == "" && !strings.Contains(f.Line(), "not in the data") {
					bad = append(bad, f.Name+" is called open to both")
				}
				if f.Faction == "" && strings.Contains(f.Line(), "not in the data") && isSideOf(f.Zone) != "" {
					bad = append(bad, f.Name+": its side is not stated though "+f.Zone+" is one side's")
				}
			}
			out = append(out, benchRow{fmt.Sprintf("Who sells %s? (%s)", item, side), strings.ReplaceAll(res.Text, "\n", " / "),
				fmt.Sprintf("%d named vendor of the %s's side, stated as that side's", 1, strings.ToLower(side)), isVendorSrc,
				resultIf(listed == 1 && len(bad) == 0, strings.Join(bad, "; "))})
		}
	}
	finish(t, "advice-item-source-vendor-search", "Offline item sources: who sells it, by side", out)
}

// ---- where a recipe is learned from a vendor: the side of a vendor ----

func TestOfflineBenchmarkItemSourceRecipeVendorSide(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ recipe, item string }{{"Blue Overalls", "Pattern: Blue Overalls"}, {"Linen Reagent Bag", "Pattern: Linen Reagent Bag"}} {
		id := isItem(t, tc.item)
		ds, ally, horde, base := isNameTwo(t, id)
		for _, side := range []string{"Horde", "Alliance"} {
			res, err := learn.Find(isChar(side, 20), ds, nil, tc.recipe)
			if err != nil {
				t.Fatal(err)
			}
			want, other := horde, ally
			if side == "Alliance" {
				want, other = ally, horde
			}
			wantName, otherName := ds.npcs[num(want["npc_id"])][0], ds.npcs[num(other["npc_id"])][0]
			ok := len(res.Ways) > 0 && res.Ways[0].Kind == learn.Vendor && res.Ways[0].Name == wantName && !strings.Contains(res.Text, otherName)
			out = append(out, benchRow{fmt.Sprintf("Where do I learn %s? (%s)", tc.recipe, side), firstLine(res.Text),
				fmt.Sprintf("the pattern is sold by %s for %dc (the %s vendor row), not by %s", wantName, base(want), strings.ToLower(side), otherName), isVendorSrc, resultIf(ok, "a vendor of the other side")})
		}
	}
	finish(t, "advice-item-source-recipe-vendor-side", "Offline item sources: the vendor of a recipe item, by side", out)
}

// ---- vendors the dataset names none of ----

func TestOfflineBenchmarkItemSourceUnnamedVendors(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		item, side string
		level      int
	}{{"Sweet Nectar", "Horde", 25}, {"Ice Cold Milk", "Alliance", 5}, {"Shiny Red Apple", "Horde", 1}, {"Strange Dust", "Alliance", 30}, {"Maple Seed", "Horde", 60}, {"Pattern: Red Linen Bag", "Alliance", 10}} {
		id := isItem(t, tc.item)
		rows, _ := isVendorRows(t, id)
		res := paths.For(isChar(tc.side, tc.level), isStore(), id, paths.Options{})
		got := firstLine(res.Text())
		ok := len(rows) > 0 && strings.Contains(got, "vendors sell it") && strings.Contains(got, "names none") && !regexp.MustCompile(`\b\d{3,}\b`).MatchString(got)
		out = append(out, benchRow{fmt.Sprintf("Where do I buy %s? (%s, level %d)", tc.item, tc.side, tc.level), got,
			fmt.Sprintf("%d vendor rows, no name for any: vendors sell it, none is named", len(rows)), isNoNameSrc, resultIf(ok, "no vendor stated, or a vendor id")})
	}
	// an item vendors sell and crafters make: the vendors are not dropped from the answer
	id := isItem(t, "Lesser Healing Potion")
	rows, _ := isVendorRows(t, id)
	res := paths.For(isChar("Horde", 10), isStore(), id, paths.Options{})
	out = append(out, benchRow{"Where do I get Lesser Healing Potion? (Horde, level 10)", strings.ReplaceAll(res.Text(), "\n", " / "),
		fmt.Sprintf("%d vendor rows (none named) and a First Aid craft: both are said", len(rows)), isNoNameSrc,
		resultIf(strings.Contains(strings.ToLower(res.Text()), "vendors") && strings.Contains(res.Text(), "First Aid"), "the vendors that sell it are left out")})
	for _, side := range []string{"Horde", "Alliance"} {
		r, err := learn.Find(isChar(side, 15), isStore(), nil, "Slitherskin Mackerel")
		if err != nil {
			t.Fatal(err)
		}
		rows, _ := isVendorRows(t, isItem(t, "Recipe: Slitherskin Mackerel"))
		skill := num(rowByName(t, isStore(), "recipes", "Slitherskin Mackerel")["learn_skill"])
		guided := len(r.Ways) > 0 // every way is a vendor and town the wow-professions guide names (profession_routes), none a vendor row of the dataset
		for _, w := range r.Ways {
			guided = guided && w.Guide && w.Kind == learn.Vendor
		}
		unnamed := strings.Contains(r.Text, "Recipe: Slitherskin Mackerel") && strings.Contains(r.Text, "names no place")
		out = append(out, benchRow{fmt.Sprintf("Where do I learn Slitherskin Mackerel? (%s)", side), firstLine(r.Text),
			fmt.Sprintf("the recipe item is sold by %d vendors, none named: says the item and that no place is named, or names the vendor and town of the guide's route (learn skill %d: a client minimum states no number)", len(rows), skill), isNoNameSrc,
			resultIf((unnamed || guided) && (skill <= 1 || strings.Contains(r.Text, fmt.Sprintf("Cooking %d", skill))), "the item, the missing place or the skill")})
	}
	finish(t, "advice-item-source-unnamed-vendors", "Offline item sources: vendors the dataset does not name", out)
}

// ---- drops ----

// isCreatureRows are the creature rows of an item summed per creature: id -> (kills, drops).
func isCreatureRows(t *testing.T, id int64) (ids []int64, kills, drops map[int64]int64) {
	t.Helper()
	kills, drops = map[int64]int64{}, map[int64]int64{}
	for _, r := range isRows(t, "loot_sources", "item_id", id) {
		if text(r["source_kind"]) != "creature" {
			continue
		}
		sid := num(r["source_id"])
		if _, ok := kills[sid]; !ok {
			ids = append(ids, sid)
		}
		kills[sid] += num(r["kills"])
		drops[sid] += num(r["drops"])
	}
	return
}

var isPct = regexp.MustCompile(`(\d+)%`)

func TestOfflineBenchmarkItemSourceDrops(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		item, side string
		level      int
	}{{"Goretusk Liver", "Horde", 8}, {"Murloc Eye", "Alliance", 10}, {"Skullsplitter Tusk", "Horde", 40}, {"Split Bone Necklace", "Alliance", 40}, {"Pattern: Boots of the Enchanter", "Horde", 50},
		{"Large Fang", "Alliance", 12}, {"Silk Cloth", "Horde", 35}, {"Mana Fragment", "Alliance", 60}, {"Citrine", "Horde", 45}, {"Solid Stone", "Alliance", 20}, {"Blueprint: Arcane Salvager", "Horde", 60}} {
		id := isItem(t, tc.item)
		ids, kills, drops := isCreatureRows(t, id)
		type namedDrop struct {
			name   string
			chance float64
			id     int64
		}
		var named []namedDrop // the named creatures that drop it at 5% or more, best chance first
		most := 0.0
		below := true
		for _, sid := range ids {
			ch := 0.0
			if kills[sid] > 0 {
				ch = 100 * float64(drops[sid]) / float64(kills[sid])
			}
			most = max(most, ch)
			if ch >= 5 {
				below = false
			}
			if n, err := isStore().Get("npcs", sid); err == nil && text(n["name"]) != "" && ch >= 5 {
				named = append(named, namedDrop{text(n["name"]), ch, sid})
			}
		}
		sort.SliceStable(named, func(i, j int) bool {
			return named[i].chance > named[j].chance || named[i].chance == named[j].chance && named[i].id < named[j].id
		})
		if len(named) > paths.NamedMax {
			named = named[:paths.NamedMax]
		}
		world := len(ids) > paths.WorldDropMany || below
		detail := ""
		res := paths.For(isChar(tc.side, tc.level), isStore(), id, paths.Options{})
		got := res.Text()
		var bad string
		switch {
		case world:
			if !strings.Contains(got, "world drop") && !strings.Contains(got, "random drop") {
				bad = "not called a world drop"
			}
		case len(named) == 0:
			if !strings.Contains(got, "does not name") {
				bad = "the unnamed creature is not said to be unnamed"
			}
		default:
			var rates []float64
			var who []string
			for _, n := range named {
				who = append(who, n.name)
				rates = append(rates, n.chance)
				if !strings.Contains(got, n.name) {
					bad = "a named creature is left out: " + n.name
				}
			}
			// every percent the answer states lies between the rates of the creatures it names
			var nums []int
			for _, m := range isPct.FindAllStringSubmatch(got, -1) {
				v, _ := strconv.Atoi(m[1])
				nums = append(nums, v)
			}
			hi, lo := int(rates[0]+0.5), int(rates[len(rates)-1]+0.5)
			if bad == "" && (len(nums) == 0 || nums[0] != min(lo, hi) || nums[len(nums)-1] != max(lo, hi)) {
				bad = fmt.Sprintf("states %v%%, the creatures it names drop it at %d%% to %d%%", nums, lo, hi)
			}
			detail = fmt.Sprintf("; named: %s (%d%% to %d%%)", strings.Join(who, ", "), lo, hi)
		}
		ref := fmt.Sprintf("%d creature rows, best %.0f%%", len(ids), most) + detail
		out = append(out, benchRow{fmt.Sprintf("Where does %s drop? (%s, level %d)", tc.item, tc.side, tc.level), firstLine(got), ref, isDropSrc, resultIf(bad == "", bad)})
	}
	finish(t, "advice-item-source-drops", "Offline item sources: where an item drops", out)
}

func TestOfflineBenchmarkItemSourceFarmSpots(t *testing.T) {
	var out []benchRow
	for _, item := range []string{"Wool Cloth", "Jade", "Sweet Nectar", "Raptor Flesh", "Pyrite", "Mageroyal"} {
		id := isItem(t, item)
		type sum struct{ kills, drops int64 }
		want := map[string]*sum{}
		for _, r := range isRows(t, "loot_sources", "item_id", id) {
			if k := text(r["source_kind"]); k == "creature" || k == "object" {
				key := fmt.Sprintf("%s %d", k, num(r["source_id"]))
				if want[key] == nil {
					want[key] = &sum{}
				}
				want[key].kills += num(r["kills"])
				want[key].drops += num(r["drops"])
			}
		}
		spots := farm.Spots(isChar("Horde", 30), isStore(), id)
		bad := ""
		if len(spots) != len(want) {
			bad = fmt.Sprintf("%d spots for %d sources", len(spots), len(want))
		}
		for _, s := range spots {
			w := want[fmt.Sprintf("%s %d", s.Kind, s.ID)]
			if w == nil || (w.kills > 0) != (s.Chance != nil) || (w.kills > 0 && absf(*s.Chance-100*float64(w.drops)/float64(w.kills)) > 0.001) {
				bad = fmt.Sprintf("%s %d: the chance is not drops over kills", s.Kind, s.ID)
			}
		}
		out = append(out, benchRow{fmt.Sprintf("Where do I farm %s?", item), firstLine(farm.Render(item, spots, farm.Crafted(isStore(), id), 5)), fmt.Sprintf("%d sources, each at drops over kills", len(want)), isFarmSrc, resultIf(bad == "", bad)})
	}
	finish(t, "advice-item-source-farm", "Offline item sources: the farm spots of an item", out)
}

func absf(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// ---- gathered from objects ----

func TestOfflineBenchmarkItemSourceObjects(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		item, side string
		level      int
	}{{"Peacebloom", "Horde", 5}, {"Mageroyal", "Alliance", 15}, {"Purple Lotus", "Horde", 55}, {"Briarthorn", "Alliance", 10}, {"Frilled Lichen", "Horde", 40}, {"Pyrite", "Alliance", 60}, {"Earthroot", "Horde", 8}} {
		id := isItem(t, tc.item)
		best, n := 0.0, 0
		for _, r := range isRows(t, "loot_sources", "item_id", id) {
			if text(r["source_kind"]) == "object" {
				n++
				if k := num(r["kills"]); k > 0 {
					best = max(best, 100*float64(num(r["drops"]))/float64(k))
				}
			}
		}
		res := paths.For(isChar(tc.side, tc.level), isStore(), id, paths.Options{})
		got := res.Text()
		l := strings.ToLower(got)
		ok := strings.Contains(l, "object") || strings.Contains(l, "node") || strings.Contains(l, "gather")
		if strings.Contains(l, "random drop") || strings.Contains(l, "no dependable way") {
			ok = false
		}
		out = append(out, benchRow{fmt.Sprintf("Where do I get %s? (%s, level %d)", tc.item, tc.side, tc.level), firstLine(got),
			fmt.Sprintf("%d object rows, best %.0f%% of the loots: it comes from an object, not a random drop", n, best), isObjectSrc, resultIf(ok, "an object-only item is called a random drop or given no way")})
	}
	finish(t, "advice-item-source-objects", "Offline item sources: an item that comes from objects", out)
}

// TestOfflineBenchmarkItemSourceObjectNodes: when the dataset's gathering_nodes name the node an object row stands for (the
// snapshots hold no such table, so the rows of the published dataset's Peacebloom node 1618 are composed here, with one
// Alliance zone added), the answer names the profession and the zones of the player's side only.
func TestOfflineBenchmarkItemSourceObjectNodes(t *testing.T) {
	node := func(zone string) store.Row {
		return store.Row{"node_id": int64(1618), "name": "Peacebloom", "profession": "Herbalism", "skill_required": int64(1), "zone_name": zone}
	}
	ds := mbStore{DataStore: isStore(), nodes: []store.Row{node("Durotar"), node("Mulgore"), node("Elwynn Forest")}}
	var out []benchRow
	for _, tc := range []struct {
		side       string
		want, deny []string
	}{{"Horde", []string{"Durotar", "Mulgore"}, []string{"Elwynn Forest"}}, {"Alliance", []string{"Elwynn Forest"}, []string{"Durotar", "Mulgore"}}} {
		got := paths.For(isChar(tc.side, 8), ds, isItem(t, "Peacebloom"), paths.Options{}).Text()
		ok := strings.Contains(got, "Herbalism")
		for _, z := range tc.want {
			ok = ok && strings.Contains(got, z)
		}
		for _, z := range tc.deny {
			ok = ok && !strings.Contains(got, z)
		}
		out = append(out, benchRow{fmt.Sprintf("Where do I get Peacebloom? (%s, level 8, nodes named)", tc.side), got,
			fmt.Sprintf("Herbalism nodes in %s, none in %s", strings.Join(tc.want, " and "), strings.Join(tc.deny, " or ")), "dataset loot_sources (object 1618), gathering_nodes (profession, zone_name), composed",
			resultIf(ok, "no profession, a zone missing, or a zone of the other side")})
	}
	finish(t, "advice-item-source-object-nodes", "Offline item sources: an object whose node the dataset names", out)
}

// ---- recipes: trainers, items, crafts ----

func TestOfflineBenchmarkItemSourceRecipeTrainers(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ recipe, side string }{{"Linen Bandage", "Horde"}, {"Linen Bandage", "Alliance"}, {"Handstitched Leather Boots", "Horde"}, {"Handstitched Leather Boots", "Alliance"}, {"Rough Sharpening Stone", "Horde"}, {"Rough Sharpening Stone", "Alliance"}} {
		res, err := learn.Find(isChar(tc.side, 20), isStore(), nil, tc.recipe)
		if err != nil {
			t.Fatal(err)
		}
		row := rowByName(t, isStore(), "recipes", tc.recipe)
		prof := text(row["skill_line_name"])
		bad := ""
		if len(res.Ways) == 0 {
			bad = "no trainer"
		}
		named := map[string]bool{}
		trs, _ := isStore().Filter("trainers", store.Range{Column: "profession", Min: prof, Max: prof})
		for _, r := range trs {
			named[text(r["name"])] = true
		}
		for _, w := range res.Ways {
			if !named[w.Name] {
				bad = w.Name + " is no trainer of " + prof + " in the dataset"
			}
			if s := isSideOf(w.Zone); s != "" && s != tc.side {
				bad = w.Name + " in " + w.Zone + " is the other side's"
			}
		}
		out = append(out, benchRow{fmt.Sprintf("Where do I learn %s? (%s)", tc.recipe, tc.side), firstLine(res.Text), fmt.Sprintf("a %s trainer of the dataset's trainers rows, on the player's side", prof), isLearnSrc, resultIf(bad == "", bad)})
	}
	finish(t, "advice-item-source-recipe-trainers", "Offline item sources: the trainer that teaches a recipe, by side", out)
}

func TestOfflineBenchmarkItemSourceRecipeItems(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ recipe, item, side string }{{"Golden Scale Cuirass", "Plans: Golden Scale Cuirass", "Horde"}, {"Elixir of Greater Strength", "Recipe: Elixir of Giants", "Alliance"},
		{"Mechanical Squirrel", "Schematic: Mechanical Squirrel", "Horde"}, {"Green Whelp Armor", "Pattern: Green Whelp Armor", "Alliance"}} {
		res, err := learn.Find(isChar(tc.side, 40), isStore(), nil, tc.recipe)
		if err != nil {
			t.Fatal(err)
		}
		row := rowByName(t, isStore(), "recipes", tc.recipe)
		ri := isRows(t, "recipe_items", "item_id", isItem(t, tc.item))
		skill := num(ri[0]["required_skill"])
		drops := 0
		for _, r := range isRows(t, "loot_sources", "item_id", isItem(t, tc.item)) {
			if k := text(r["source_kind"]); k == "creature" || k == "object" {
				drops++
			}
		}
		ok := strings.Contains(res.Text, tc.item) && strings.Contains(res.Text, fmt.Sprintf("%s %d", text(row["skill_line_name"]), skill))
		out = append(out, benchRow{fmt.Sprintf("Where do I learn %s? (%s)", tc.recipe, tc.side), firstLine(res.Text) + " " + strings.SplitN(res.Text, "\n", 3)[1],
			fmt.Sprintf("taught by %s (%d drop rows, no creature named), needs %s %d", tc.item, drops, text(row["skill_line_name"]), skill), isLearnSrc, resultIf(ok, "the recipe item or the skill it needs")})
	}
	finish(t, "advice-item-source-recipe-items", "Offline item sources: a recipe learned from an item that drops", out)
}

func TestOfflineBenchmarkItemSourceCrafts(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		item, prof string
		craft      int64
	}{{"Elixir of Minor Fortitude", "Alchemy", 2458}, {"Embossed Leather Vest", "Leatherworking", 2300}, {"Heavy Linen Bandage", "First Aid", 2581}, {"Bronze Mace", "Blacksmithing", 2848}} {
		id := isItem(t, tc.item)
		recs, _ := isStore().Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
		if len(recs) == 0 {
			t.Fatalf("%s: no recipe row", tc.item)
		}
		need := num(recs[0]["learn_skill"])
		for _, has := range []bool{false, true} {
			profs := map[string]int{}
			if has {
				profs[tc.prof] = 300
			}
			c := mbChar(40, map[bool]string{true: "Horde", false: "Alliance"}[has], profs)
			res := paths.For(c, isStore(), id, paths.Options{})
			var line string
			for _, p := range res.Paths {
				if p.Kind == paths.Craft {
					line = p.Line
				}
			}
			ok := strings.Contains(line, tc.prof) || strings.Contains(strings.ToLower(line), strings.ToLower(tc.prof[:5]))
			if need > 1 {
				ok = ok && strings.Contains(line, fmt.Sprintf("%d", need))
			}
			who := "no " + tc.prof
			if has {
				who = tc.prof + " 300"
			}
			out = append(out, benchRow{fmt.Sprintf("How do I get %s? (%s, level 40)", tc.item, who), line, fmt.Sprintf("crafted with %s, learn skill %d (recipes row)", tc.prof, need), isCraftSrc, resultIf(ok, "the profession or the skill it needs")})
		}
	}
	finish(t, "advice-item-source-crafts", "Offline item sources: a crafted item and the skill it needs", out)
}

var _ = gather.SideOfZone
