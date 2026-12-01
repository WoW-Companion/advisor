package paths_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/farm"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline vendor, currency, crafting-material and farming benchmark: what the advisor answers when a player asks who sells a crafting item and for how much, which
// currency or token buys something, where to gather or farm a crafting material and what a material is used for, beside the dataset's rows and the wow-professions
// guide rows it holds, with no network. It reads the places, advice, sources and drops snapshots together (vendor_sources, loot_sources, items, npcs) and the
// tradeskills snapshot (gathering_nodes, recipes, recipe_reagents, profession_routes). The dataset holds no currency table, names no vendor in vendor_sources and gives
// most creatures no level or zone: a question that needs one of those must say so, and a difference the dataset's own rows cause is marked "(data)". make
// offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	vcmVendorSrc = "dataset vendor_sources (item_id, npc_id, price_copper: one row per offer), npcs (no name for these vendors)"
	vcmNoneSrc   = "dataset vendor_sources, loot_sources (no vendor row for the item)"
	vcmCurSrc    = "the dataset has no currency, token, coin or mark table; an item row holds a gold price only (items.buy_price, vendor_sources.price_copper)"
	vcmGatherSrc = "dataset gathering_nodes (skill_required, zone_name), profession_routes (the wow-professions guide's ore and herb steps)"
	vcmFarmSrc   = "dataset loot_sources (source_kind, source_id, kills, drops), npcs (name, min_level, max_level, zone_name)"
	vcmUseSrc    = "dataset recipe_reagents (reagent_item_id, spell_id), recipes (skill_line_name, name)"
)

var vcmOffers = regexp.MustCompile(`(\d+) offers?`)

// vcmOfferSpan is the dataset's vendor offers for an item: how many, and the lowest and highest price in copper.
func vcmOfferSpan(t *testing.T, item string) (n, lo, hi int64) {
	t.Helper()
	for _, r := range isRows(t, "vendor_sources", "item_id", isItem(t, item)) {
		p := num(r["price_copper"])
		if n == 0 || p < lo {
			lo = p
		}
		hi = max(hi, p)
		n++
	}
	return
}

var vcmVendorCases = []struct{ q, item, query string }{
	{"Who sells Rune Thread?", "Rune Thread", "Rune Thread"},
	{"Where can I buy Coarse Thread?", "Coarse Thread", "Coarse Thread"},
	{"Which vendor sells Fine Thread?", "Fine Thread", "Fine Thread"},
	{"Where do I buy an Empty Vial?", "Empty Vial", "Empty Vial"},
	{"Who sells Leaded Vial?", "Leaded Vial", "Leaded Vial"},
	{"Where can I buy Crystal Vial?", "Crystal Vial", "Crystal Vial"},
	{"What vendor sells Salt?", "Salt", "Salt"},
	{"Who sells Strange Dust?", "Strange Dust", "Strange Dust"},
	{"Where do I buy Rune Thread in Orgrimmar?", "Rune Thread", "Rune Thread in Orgrimmar"},
	{"Where can I buy Coarse Thread in Stormwind?", "Coarse Thread", "Coarse Thread in Stormwind"},
}

func TestOfflineBenchmarkVendorCurrencyMaterialVendorsA(t *testing.T) {
	vcmVendors(t, "a", vcmVendorCases[:5])
}
func TestOfflineBenchmarkVendorCurrencyMaterialVendorsB(t *testing.T) {
	vcmVendors(t, "b", vcmVendorCases[5:])
}

// vcmVendors: an item the dataset lists vendor offers for gets those offers (how many, the prices) with the statement that no vendor is named, never "no vendor sells it".
func vcmVendors(t *testing.T, part string, cases []struct{ q, item, query string }) {
	var out []benchRow
	for _, tc := range cases {
		n, lo, hi := vcmOfferSpan(t, tc.item)
		if n == 0 {
			t.Fatalf("%s: no vendor offer in the snapshot; the case must change", tc.item)
		}
		res := vendors.Search(isStore(), nil, vendors.Query{Text: tc.query, Faction: "Horde"})
		got := res.Text
		m := vcmOffers.FindStringSubmatch(got)
		price := vendors.Money(lo)
		if hi != lo {
			price += " to " + vendors.Money(hi)
		}
		ok := len(res.Found) == 0 && m != nil && m[1] == fmt.Sprint(n) && strings.Contains(got, price) && strings.Contains(got, tc.item) && strings.Contains(got, "names none") && strings.HasPrefix(got, "No vendor can be named")
		adv := firstLine(got)
		if len(adv) > 150 {
			adv = adv[:150] + "..."
		}
		out = append(out, benchRow{tc.q, adv, fmt.Sprintf("%d vendor offers for %s at %s; no vendor is named", n, tc.item, price), vcmVendorSrc, resultIf(ok, "the answer says no vendor sells it, or gives another offer count or price")})
	}
	finish(t, "advice-vendor-item-offers-"+part, "Offline vendors: who sells a crafting item ("+part+")", out)
}

// TestOfflineBenchmarkVendorCurrencyMaterialNoVendor: an item no vendor offer lists gets "not in my data", and no vendor or offer count.
func TestOfflineBenchmarkVendorCurrencyMaterialNoVendor(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, item string }{
		{"Where can I buy Mageweave Cloth?", "Mageweave Cloth"},
		{"Who sells Thorium Bar?", "Thorium Bar"},
		{"Which vendor sells Black Pearl?", "Black Pearl"},
		{"Where do I buy Runecloth?", "Runecloth"},
	} {
		if n, _, _ := vcmOfferSpan(t, tc.item); n != 0 {
			t.Fatalf("%s: the snapshot lists %d vendor offers; the case must change", tc.item, n)
		}
		res := vendors.Search(isStore(), nil, vendors.Query{Text: tc.item, Faction: "Horde"})
		ok := len(res.Found) == 0 && strings.HasPrefix(res.Text, "Not in my data") && !vcmOffers.MatchString(res.Text)
		out = append(out, benchRow{tc.q, firstLine(res.Text)[:60] + "...", "no vendor_sources row for " + tc.item, vcmNoneSrc, resultIf(ok, "a vendor or an offer is stated for an item no row lists")})
	}
	finish(t, "advice-vendor-item-none", "Offline vendors: an item no vendor sells", out)
}

var vcmCurrencyCases = []string{
	"How many Scourgestones does the Argent Dawn vendor want for a reward?",
	"Where do I turn in Hakkari Bijous?",
	"How many Righteous Orbs can I carry?",
	"What do I get for Argent Dawn Valor Tokens?",
	"Where can I spend Cenarion Circle Insignia?",
	"What currency does the Ironforge vendor take?",
	"What can I buy with a Zandalarian Honor Token?",
	"How many Bloodscalp Coins do I need to trade for the ring?",
	"What are Hakkari Coins used for?",
	"Is there a token limit on Coins of Zul'Gurub?",
}

func TestOfflineBenchmarkVendorCurrencyMaterialCurrencyA(t *testing.T) {
	vcmCurrency(t, "a", vcmCurrencyCases[:5])
}
func TestOfflineBenchmarkVendorCurrencyMaterialCurrencyB(t *testing.T) {
	vcmCurrency(t, "b", vcmCurrencyCases[5:])
}

// vcmCurrency: a token or currency question carries the line that says the data holds no currency, and the dataset has no currency table to say otherwise.
func vcmCurrency(t *testing.T, part string, qs []string) {
	for _, tb := range []string{"currencies", "currency", "tokens"} {
		if _, err := isStore().Filter(tb, store.Range{Column: "id"}); err == nil {
			t.Fatalf("the dataset now has a %s table; the cases must change", tb)
		}
	}
	var out []benchRow
	for _, q := range qs {
		facts := ask.LimitFacts(q)
		ok := strings.Contains(facts, "Tokens and currencies: the game data holds no currency")
		adv := "no line saying the data holds no currency: the answer may state a count from memory"
		if ok {
			adv = "says the data holds no currency, token, coin or mark; gives no count"
		}
		out = append(out, benchRow{q, adv, "no currency table: no token, its cost or its cap is in the data", vcmCurSrc, resultIf(ok, "no statement that the data holds no currency")})
	}
	finish(t, "advice-currency-"+part, "Offline currencies and tokens ("+part+")", out)
}

var vcmGatherCases = []struct{ q, ore, want string }{
	{"Where do I find Iron Ore?", "Iron Deposit", "- Iron Deposit:"},
	{"Where do I farm Thorium Ore?", "Thorium Ore", "- Thorium Ore:"},
	{"Where can I mine Mithril Ore?", "Mithril Ore", "- Mithril Ore:"},
	{"Where do I farm Dark Iron Ore?", "Dark Iron Ore", "- Dark Iron Ore:"},
	{"What zone has Dark Iron Ore to mine?", "Dark Iron Ore", "- Dark Iron Ore:"},
}

// TestOfflineBenchmarkVendorCurrencyMaterialGather: an ore asked by name gets its own line, never another ore's (Dark Iron Ore is no Iron Ore), and a line the data cannot fill says so.
func TestOfflineBenchmarkVendorCurrencyMaterialGather(t *testing.T) {
	var out []benchRow
	for _, tc := range vcmGatherCases {
		facts := ask.GatherFacts(tsStore(), tc.q)
		line := firstLineMatching(facts, tc.want)
		ok := line != "" && strings.Contains(line, tc.ore)
		if tc.ore == "Dark Iron Ore" {
			ok = ok && !strings.Contains(facts, "- Iron Ore:") && strings.Contains(line, "state no skill or zone")
		}
		if !ok {
			line = firstLineMatching(facts, "- ")
		}
		out = append(out, benchRow{tc.q, line, "gathering_nodes and the guide's steps hold a row for the ore asked, or none: no other ore's row stands for it", vcmGatherSrc, resultIf(ok, "the line is another ore's, or the ore has no line")})
	}
	finish(t, "advice-gather-ore", "Offline crafting materials: where an ore is gathered", out)
}

var vcmFarmCases = []string{"Silk Cloth", "Mageweave Cloth", "Large Fang", "Iron Ore", "Wool Cloth", "Heavy Leather"}

// TestOfflineBenchmarkVendorCurrencyMaterialFarm: where to farm a material: the sources the loot rows hold, each at drops over kills, best rate first within the level window; and the zone and level of each, which the dataset gives for few creatures.
func TestOfflineBenchmarkVendorCurrencyMaterialFarm(t *testing.T) {
	var out []benchRow
	for _, item := range vcmFarmCases {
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
		spots := farm.Spots(isChar("Horde", 45), isStore(), id)
		render := farm.Render(item, spots, farm.Crafted(isStore(), id), 5)
		if len(spots) > 0 {
			render += farm.Value(isStore(), id)
		}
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
		if !strings.Contains(render, "A vendor pays") {
			bad = "no vendor sell price beside the farm spots"
		}
		out = append(out, benchRow{fmt.Sprintf("Where do I farm %s?", item), strings.ReplaceAll(strings.SplitN(render, "\n", 3)[1], "\n", " "), fmt.Sprintf("%d sources, each at drops over kills", len(want)), vcmFarmSrc, resultIf(bad == "", bad)})
		zone := "no zone for the best spot"
		res := "match"
		if len(spots) > 0 {
			zone = fmt.Sprintf("the best spot (%s %d): zone %q", spots[0].Kind, spots[0].ID, spots[0].Zone)
			if spots[0].Zone == "" {
				res = "differ (data): the creature or object row names no zone or level, so the answer cannot say where to farm it"
			}
		}
		out = append(out, benchRow{fmt.Sprintf("In which zone do I farm %s?", item), zone, "the guides name the zones to farm it; the npcs rows hold a zone for few of these creatures", vcmFarmSrc, res})
	}
	finish(t, "advice-farm-material", "Offline crafting materials: where to farm one", out)
}

var vcmUseCases = []struct{ q, item string }{
	{"What is Runecloth used for?", "Runecloth"},
	{"What can I craft with Mageweave Cloth?", "Mageweave Cloth"},
	{"Which recipes use Silk Cloth?", "Silk Cloth"},
	{"What do I need Linen Cloth for?", "Linen Cloth"},
	{"What is Black Pearl used for?", "Black Pearl"},
	{"What can I make with Star Ruby?", "Star Ruby"},
	{"What uses Thorium Bar?", "Thorium Bar"},
	{"What is Heavy Leather used in?", "Heavy Leather"},
}

func TestOfflineBenchmarkVendorCurrencyMaterialUseA(t *testing.T) { vcmUse(t, "a", vcmUseCases[:2]) }
func TestOfflineBenchmarkVendorCurrencyMaterialUseB(t *testing.T) { vcmUse(t, "b", vcmUseCases[2:4]) }
func TestOfflineBenchmarkVendorCurrencyMaterialUseC(t *testing.T) { vcmUse(t, "c", vcmUseCases[4:6]) }
func TestOfflineBenchmarkVendorCurrencyMaterialUseD(t *testing.T) { vcmUse(t, "d", vcmUseCases[6:]) }

// vcmUse: a material asked what it is used for gets the recipes that take it as a reagent, counted as the dataset counts them, with the professions.
func vcmUse(t *testing.T, part string, cases []struct{ q, item string }) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range cases {
		id := num(rowByName(t, ds, "items", tc.item)["id"])
		spells := map[int64]bool{}
		profs := map[string]bool{}
		rows, err := ds.Filter("recipe_reagents", store.Range{Column: "reagent_item_id", Min: id, Max: id})
		if err != nil {
			t.Fatal(err)
		}
		want := map[int64]bool{}
		for _, r := range rows {
			want[num(r["spell_id"])] = true
		}
		recs, err := ds.Filter("recipes", store.Range{Column: "spell_id", Min: int64(0)})
		if err != nil {
			t.Fatal(err)
		}
		for _, rec := range recs {
			if want[num(rec["spell_id"])] && !spells[num(rec["spell_id"])] {
				spells[num(rec["spell_id"])] = true
				profs[text(rec["skill_line_name"])] = true
			}
		}
		facts := ask.MaterialUseFacts(ds, tc.q)
		line := firstLineMatching(facts, "- "+tc.item+":")
		ok := line != "" && strings.Contains(line, fmt.Sprintf("a reagent of %d recipes", len(spells)))
		for p := range profs {
			ok = ok && strings.Contains(line, p)
		}
		if line == "" {
			line = "no line for the material: the answer may name uses from memory"
		}
		if len(line) > 160 {
			line = line[:160] + "..."
		}
		out = append(out, benchRow{tc.q, line, fmt.Sprintf("%d recipes take it, in %d professions", len(spells), len(profs)), vcmUseSrc, resultIf(ok, "no line, or another recipe count or profession than the recipe rows")})
	}
	finish(t, "advice-material-use-"+part, "Offline crafting materials: what a material is used for ("+part+")", out)
}
