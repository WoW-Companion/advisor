package paths_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/farm"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline gold, farming, vendor-or-auction, bag, training-cost and mount-cost benchmark: what the advisor puts in front of the model when a player asks where to farm a material at a level,
// whether to vendor or auction an item, which bag to buy or make and what it costs, what training costs up to a level and what riding and a first mount need in gold, beside the dataset's
// rows (loot_sources, gathering_nodes, items' sell_price and buy_price, recipes, recipe_reagents, vendor_sources, profession_tiers, trainer_spells, weapon_masters, class_spells) and the Forever
// guides the profession rows were read from, with no network and no browser. The dataset holds no Auction House price, no skinning, disenchanting or prospecting yield, no bag slot count, no class
// spell training cost, no riding skill, riding trainer or riding cost and no mount vendor, so a question about one must carry the line that says so and give no figure. A row marked "before" gave
// the model a wrong line, an extra line or none before the fix. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	mfNodeSrc    = "dataset loot_sources (object rows: kills, drops), gathering_nodes (name, skill_required, zone_name, reporters), items (sell_price)"
	mfDropSrc    = "dataset loot_sources (creature rows: kills, drops; the highest drops per loot window first), items (sell_price)"
	mfNoDropSrc  = "dataset loot_sources (no creature or object row for the item); skinning, disenchanting and prospecting yields are in no table"
	mfAuctionSrc = "dataset: no Auction House price; items (sell_price, bonding): the vendor's price to the copper and whether the item can be listed"
	mfGoldSrc    = "dataset: vendor prices only (items sell_price, buy_price); no Auction House price, demand, profit or gold per hour"
	mfBagSrc     = "dataset items (class 1 containers: buy_price, sell_price, required_level; no slot count), recipes, recipe_reagents, vendor_sources"
	mfTrainSrc   = "dataset profession_tiers (cost_copper), weapon_masters (cost_copper, min_level), trainer_spells (cost_copper); no class spell training cost"
	mfMountSrc   = "dataset items (a mount item's required_level, buy_price, bonding); no riding skill, riding trainer, riding cost or mount vendor row"
)

// mfFacts is every facts line the advisor adds for a question of these kinds, in the order the ask path adds them, for a Horde character of the class at the level, read from the store.
func mfFacts(ds func() store.DataStore, class string, level int) func(q string) string {
	return mfFactsWith(ds, class, level, false)
}

// mfFactsWith is mfFacts, with the crafting-uses line when materials is true (it reads the recipe tables, so a test that asks nothing about a craft leaves it out to stay within the test cap).
func mfFactsWith(ds func() store.DataStore, class string, level int, materials bool) func(q string) string {
	return func(q string) string {
		c := tsChar("Horde", level)
		c.Class = class
		d := ds()
		var parts []string
		fs := []string{ask.ItemTooltipFacts(d, q), ask.AmmoBagFacts(d, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.ProfessionRankFacts(c, d, q), ask.WeaponFacts(c, d, q)}
		if materials {
			fs = append(fs, ask.MaterialUseFacts(d, q))
		}
		for _, f := range fs {
			if f != "" {
				parts = append(parts, f)
			}
		}
		if ask.GuideLookup(q) {
			parts = append(parts, "[a guide page may be read]")
		}
		if len(parts) == 0 {
			return "[no facts line]"
		}
		return strings.Join(parts, "\n")
	}
}

func mfTS() store.DataStore { return tsStore() }

func mfItem(t *testing.T, ds store.DataStore, id int64) store.Row {
	t.Helper()
	r, err := ds.Get("items", id)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// mfAll is every row of a table, read by a column the table holds.
func mfAll(t *testing.T, ds store.DataStore, table, col string) []store.Row {
	t.Helper()
	rows, err := ds.Filter(table, store.Range{Column: col})
	if err != nil {
		t.Fatalf("%s: %v", table, err)
	}
	return rows
}

// mfFirst is the first line of the farm answer that starts with "1. ".
func mfFirst(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "1. ") {
			return l
		}
	}
	return "no spot line"
}

// mfSell is the vendor price of an item the way the advisor words it, from the item's sell_price.
func mfSell(t *testing.T, ds store.DataStore, name string) string {
	t.Helper()
	return vendors.Money(num(rowByName(t, ds, "items", name)["sell_price"]))
}

// TestOfflineBenchmarkMoneyFarmNodes: where to farm an ore or an herb is the node the dataset's object row names, with the skill it needs and the zones its gathering rows hold; before the fix the answer said
// "object 1731: level unknown, zone unknown" for a vein the dataset names and places in eight zones.
func TestOfflineBenchmarkMoneyFarmNodes(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct{ item, prof string }{{"Copper Ore", "Mining"}, {"Tin Ore", "Mining"}, {"Iron Ore", "Mining"}, {"Peacebloom", "Herbalism"}, {"Earthroot", "Herbalism"}, {"Briarthorn", "Herbalism"}} {
		id, name, _ := farm.Resolve(ds, tc.item)
		var node int64
		best, kills := -1.0, int64(0)
		for _, r := range mbRows(t, ds, "loot_sources", "item_id", id) {
			if k := num(r["kills"]); text(r["source_kind"]) == "object" && k > 0 {
				if c := 100 * float64(num(r["drops"])) / float64(k); c > best {
					best, kills, node = c, k, num(r["source_id"])
				}
			}
		}
		var nodeName string
		zones := map[string]bool{}
		skill := int64(0)
		for _, r := range mbRows(t, ds, "gathering_nodes", "node_id", node) {
			if s := num(r["skill_required"]); s > 0 {
				nodeName, zones[text(r["zone_name"])] = text(r["name"]), true
				if skill == 0 || s < skill {
					skill = s
				}
			}
		}
		render := farm.Render(name, farm.Spots(horde(20), ds, id), farm.Crafted(ds, id), 5) + farm.Value(ds, id)
		line := mfFirst(render)
		listed := 0
		for z := range zones {
			if strings.Contains(line, z) {
				listed++
			}
		}
		ok := strings.Contains(line, fmt.Sprintf("%s (object %d): needs %s %d skill", nodeName, node, tc.prof, skill)) && strings.Contains(line, fmt.Sprintf("%.1f%% of %d loot windows", best, kills)) &&
			listed == min(5, len(zones)) && (len(zones) <= 5 || strings.Contains(line, fmt.Sprintf("and %d more", len(zones)-5))) && strings.Contains(render, "A vendor pays "+mfSell(t, ds, name)+" for each")
		out = append(out, benchRow{fmt.Sprintf("%q (before: differ)", "Where should I farm "+tc.item+" at level 20?"), line,
			fmt.Sprintf("dataset: %s (object %d) needs %s %d, %d zones in gathering_nodes, %.1f%% of %d loot windows; a vendor pays %s each", nodeName, node, tc.prof, skill, len(zones), best, kills, mfSell(t, ds, name)),
			mfNodeSrc, resultIf(ok, "the node's name, skill or zones, the chance or the vendor price")})
	}
	finish(t, "advice-farm-nodes", "Offline farming: ore and herb nodes by name, skill and zone", out)
}

// TestOfflineBenchmarkMoneyFarmDrops: where to farm cloth and a common drop is the creature the loot rows give the highest drops per loot window, with what a vendor pays for each and no gold per hour; an item the
// loot rows hold no creature for (leather and dust come from skinning and disenchanting) is told so and never called undropped for good.
func TestOfflineBenchmarkMoneyFarmDrops(t *testing.T) {
	ds := tsStore()
	perHour := regexp.MustCompile(`\d+ ?(g|gold)? per hour`)
	var out []benchRow
	for _, item := range []string{"Wool Cloth", "Linen Cloth", "Silk Cloth", "Mageweave Cloth", "Boar Intestines"} {
		id, name, _ := farm.Resolve(ds, item)
		var top int64
		best, kills := -1.0, int64(0)
		for _, r := range mbRows(t, ds, "loot_sources", "item_id", id) {
			if k := num(r["kills"]); text(r["source_kind"]) == "creature" && k > 0 {
				c := 100 * float64(num(r["drops"])) / float64(k)
				if c > best || c == best && num(r["source_id"]) < top {
					best, kills, top = c, k, num(r["source_id"])
				}
			}
		}
		render := farm.Render(name, farm.Spots(horde(20), ds, id), farm.Crafted(ds, id), 3) + farm.Value(ds, id)
		line := mfFirst(render)
		ok := strings.Contains(line, fmt.Sprintf("creature %d", top)) && strings.Contains(line, fmt.Sprintf("%.1f%% of %d loot windows", best, kills)) &&
			strings.Contains(render, "A vendor pays "+mfSell(t, ds, name)+" for each") && !perHour.MatchString(render)
		out = append(out, benchRow{fmt.Sprintf("%q", "Where is the best place to farm "+item+" at level 20?"), line,
			fmt.Sprintf("dataset: creature %d, %.1f%% of %d loot windows, the highest; a vendor pays %s each; no gold per hour", top, best, kills, mfSell(t, ds, name)), mfDropSrc, resultIf(ok, "the top creature, its chance, the vendor price or a gold-per-hour figure")})
	}
	for _, tc := range []struct{ item, want string }{{"Light Leather", "it is crafted, see profession_plan"}, {"Ruined Leather Scraps", "No creature or object drops it in the dataset"}, {"Strange Dust", "It is no drop, though: "}} {
		id, name, _ := farm.Resolve(ds, tc.item)
		spots := farm.Spots(horde(20), ds, id)
		render := farm.Render(name, spots, farm.Crafted(ds, id), 3)
		if len(spots) == 0 {
			render += farm.Elsewhere(ds, id)
		}
		ok := len(spots) == 0 && strings.Contains(render, tc.want) && strings.Contains(render, "holds no skinning, disenchanting or prospecting yields")
		out = append(out, benchRow{fmt.Sprintf("%q (before: differ)", "Where do I farm "+tc.item+"?"), strings.ReplaceAll(strings.TrimSpace(render), "\n", " "),
			"dataset: no creature or object row; skinning, disenchanting and prospecting yields are not in the dataset, so say that and not that nothing gives it", mfNoDropSrc, resultIf(ok, "a spot, or no note that the yields are missing")})
	}
	finish(t, "advice-farm-drops", "Offline farming: the best creature, what a vendor pays and the items with no spot", out)
}

// TestOfflineBenchmarkMoneyVendorAuction: whether to vendor or auction an item is the vendor's price to the copper and whether the item can be listed, with the Auction House line that says the data holds no price
// to compare; before the fix a question that set "vendor" against "auction" or "AH" without a price word carried no Auction House line, so the model had nothing against quoting prices from memory.
func TestOfflineBenchmarkMoneyVendorAuction(t *testing.T) {
	ah := "Auction House: the game data holds no Auction House prices"
	guide := "[a guide page may be read]"
	ckRun(t, "advice-vendor-auction", "Offline vendor or auction: the line that says the data holds no Auction House price", []ckCase{
		{q: "Should I vendor or auction my Linen Cloth?", ref: "no Auction House price in the data: say so, name none", src: mfAuctionSrc, facts: mfFacts(mfTS, "MAGE", 30), want: []string{ah, guide}, before: true},
		{q: "Vendor or auction for Silk Cloth?", ref: "no Auction House price in the data: say so, name none", src: mfAuctionSrc, facts: mfFacts(mfTS, "MAGE", 30), want: []string{ah, guide}, before: true},
		{q: "Should I vendor or AH my Mageweave Cloth?", ref: "no Auction House price in the data: say so, name none", src: mfAuctionSrc, facts: mfFacts(mfTS, "MAGE", 30), want: []string{ah, guide}, before: true},
		{q: "Do I sell Runecloth to a vendor or list it?", ref: "no Auction House price in the data: say so, name none", src: mfAuctionSrc, facts: mfFacts(mfTS, "MAGE", 30), want: []string{ah, guide}, before: true},
		{q: "Is it better to vendor Wool Cloth or auction it?", ref: "no Auction House price in the data: say so, name none", src: mfAuctionSrc, facts: mfFacts(mfTS, "MAGE", 30), want: []string{ah}, before: true},
	})
}

// TestOfflineBenchmarkMoneyVendorAuctionLinked: the same choice for an item the question links: the vendor's price to the copper, whether the item can be listed, and no Auction House price.
func TestOfflineBenchmarkMoneyVendorAuctionLinked(t *testing.T) {
	ah := "Auction House: the game data holds no Auction House prices"
	linkedSell := func(name string) string { return "sells to a vendor for " + mfSell(t, tsStore(), name) + " each" }
	ckRun(t, "advice-vendor-auction-linked", "Offline vendor or auction: an item named in the question", []ckCase{
		{q: "Should I sell [Wool Cloth] to a vendor or put it on the auction house?", ref: "dataset items Wool Cloth sell_price " + mfSell(t, tsStore(), "Wool Cloth") + "; no Auction House price", src: mfAuctionSrc, facts: mfFacts(mfTS, "MAGE", 30),
			want: []string{linkedSell("Wool Cloth"), ah}},
		{q: "Should I vendor my [Heavy Leather] or auction it?", ref: "dataset items Heavy Leather sell_price " + mfSell(t, tsStore(), "Heavy Leather") + "; no Auction House price", src: mfAuctionSrc, facts: mfFacts(mfTS, "MAGE", 30),
			want: []string{linkedSell("Heavy Leather"), ah}, before: true},
		{q: "Can I auction the [Brown Horse Bridle] instead of vendoring it?", ref: "dataset items Brown Horse Bridle bonding 1 (binds when picked up): it cannot be put on the Auction House", src: mfAuctionSrc,
			facts: mfFacts(func() store.DataStore { return consStore() }, "MAGE", 40), want: []string{"soulbound when picked up: it cannot be traded, mailed or put on the Auction House"}},
		{q: "What is the best way to make gold at level 30?", ref: "vendor prices only: no Auction House price, profit or gold per hour in the data", src: mfGoldSrc, facts: mfFacts(mfTS, "MAGE", 30),
			want: []string{"Gold making: the game data holds vendor prices only", "no Auction House price", "no profit"}},
	})
}

// TestOfflineBenchmarkMoneyBags: which bag to buy or make is the item row's price and level, the recipe's materials with what a vendor charges for them, and no slot count, which the dataset does not hold.
func TestOfflineBenchmarkMoneyBags(t *testing.T) {
	ds := tsStore()
	f := mfFacts(mfTS, "MAGE", 40)
	slots := "Bag and bank size: the game data holds no bag slot count"
	buy := func(name string) string {
		r := rowByName(t, ds, "items", name)
		return fmt.Sprintf("a vendor that sells it charges %s (%d copper) for one", vendors.Money(num(r["buy_price"])), num(r["buy_price"]))
	}
	noVendor := "the data lists no vendor that sells it, so the buy price does not mean a vendor stocks it"
	ckRun(t, "advice-bags", "Offline bags: slots, price, level and materials", []ckCase{
		{q: "How many slots does a [Linen Bag] have?", ref: "no slot count in the dataset's item rows: say so, name none", src: mfBagSrc, facts: f, want: []string{slots, "[a guide page may be read]"},
			dataNote: "the dataset holds no bag slot count (items has no container size); the Forever guides hold the sizes"},
		{q: "Which bag should I buy first?", ref: "no slot count in the data: say so, name none", src: mfBagSrc, facts: f, want: []string{slots},
			dataNote: "the dataset holds no bag slot count, so no bag can be ranked by size; the Forever guides hold the sizes"},
		{q: "Is a [Runecloth Bag] better than a [Mageweave Bag]?", ref: "no slot count in the data: say so, name none", src: mfBagSrc, facts: f,
			want: []string{slots}, before: true, dataNote: "the dataset holds no bag slot count, so two bags cannot be compared by size; the Forever guides hold the sizes"},
		{q: "How much does the [Mageweave Bag] cost?", ref: "dataset items Mageweave Bag buy_price " + vendors.Money(num(rowByName(t, ds, "items", "Mageweave Bag")["buy_price"])) + ", no vendor row", src: mfBagSrc, facts: f, want: []string{buy("Mageweave Bag"), noVendor}},
		{q: "What level do I need for the [Mooncloth Bag]?", ref: "dataset items Mooncloth Bag required_level 0: no level listed", src: mfBagSrc, facts: f, want: []string{"Mooncloth Bag: item level 60; no required level listed in the data"}},
	})
}

// TestOfflineBenchmarkMoneyBagMaterials: what a bag is made from is the recipe rows' materials and counts, and which classes may use a class bag is the item row's class limit.
func TestOfflineBenchmarkMoneyBagMaterials(t *testing.T) {
	ds := tsStore()
	f := mfFactsWith(mfTS, "MAGE", 40, true)
	need := func(spell string) []string {
		rec := rowByName(t, ds, "recipes", spell)
		var w []string
		for _, r := range mbRows(t, ds, "recipe_reagents", "spell_id", num(rec["spell_id"])) {
			w = append(w, fmt.Sprintf("%d %s", num(r["count"]), text(mfItem(t, ds, num(r["reagent_item_id"]))["name"])))
		}
		return w
	}
	ckRun(t, "advice-bag-materials", "Offline bags: materials and class bags", []ckCase{
		{q: "What do I need to craft a [Woolen Bag]?", ref: "dataset recipe Woolen Bag (Tailoring, skill 50): " + strings.Join(need("Woolen Bag"), ", "), src: mfBagSrc, facts: f,
			want: append([]string{"Tailoring recipe Woolen Bag (skill 50) from "}, need("Woolen Bag")...)},
		{q: "Can a mage use a Soul Pouch?", ref: "dataset items Soul Pouch allowable_class_mask: warlocks only", src: mfBagSrc, facts: f, want: []string{"Soul Pouch (warlocks only)"}},
	})
}

// TestOfflineBenchmarkMoneyBagCosts: what the vendor-sold materials of a bag cost and whether to make or buy it: the materials' price a reader finds in the craft path is the unit price times the count, and a bag no
// vendor sells is made, with no profit stated.
func TestOfflineBenchmarkMoneyBagCosts(t *testing.T) {
	ds := mbNamed()
	profit := regexp.MustCompile(`(?i)\b(profit|margin|worth it|gold per hour|per hour)\b`)
	var out []benchRow
	for _, name := range []string{"Linen Bag", "Woolen Bag"} {
		id := num(rowByName(t, ds, "items", name)["id"])
		c := mbChar(40, "Horde", map[string]int{"Tailoring": 150})
		res := paths.For(c, ds, id, paths.Options{})
		p, ok := moneyCraft(res)
		if !ok {
			t.Fatalf("%s: no craft path: %s", name, res.Text())
		}
		var got, want int64
		var parts []string
		for _, g := range p.Reagents {
			unit := moneyUnit(t, ds, g.ItemID)
			want += unit * int64(g.Need)
			cp, each := moneyFor(g.How)
			if each {
				cp *= int64(g.Need)
			}
			got += cp
			parts = append(parts, fmt.Sprintf("%dx %s %s", g.Need, g.Name, moneyWords(unit*int64(g.Need))))
		}
		out = append(out, benchRow{fmt.Sprintf("%q", "How much do the materials a vendor sells for a "+name+" cost?"), fmt.Sprintf("%s (%s)", moneyWords(got), strings.Join(parts, ", ")),
			moneyWords(want) + " from recipe_reagents and the vendor rows", mfBagSrc, resultIf(got == want, "the materials' price, or a unit price read as a total")})
		first := ""
		if len(res.Paths) > 0 {
			first = res.Paths[0].Kind
		}
		sold := len(mbRows(t, ds, "vendor_sources", "item_id", id))
		out = append(out, benchRow{fmt.Sprintf("%q", "Should I craft or buy the "+name+"?"), first, fmt.Sprintf("%s: %d vendor rows sell it, the recipe is the way", paths.Craft, sold), mfBagSrc,
			resultIf(sold == 0 && first == paths.Craft && !profit.MatchString(res.Text()), "the way put first, or a profit was stated")})
	}
	finish(t, "advice-bag-costs", "Offline bags: the cost of the materials and craft or buy", out)
}

// mfRank is the training price a profession_tiers row holds, from the row for the tier and side.
func mfRank(t *testing.T, prof, tier, side string) (copper int64, line string) {
	t.Helper()
	for _, r := range tsRows(t, "profession_tiers", "profession", prof) {
		if text(r["tier"]) != tier {
			continue
		}
		if f := text(r["faction"]); f != "" && !strings.EqualFold(f, "both") && !strings.EqualFold(f, side) {
			continue
		}
		return num(r["cost_copper"]), text(r["trainer_name"])
	}
	t.Fatalf("profession_tiers: no %s %s row for %s", tier, prof, side)
	return 0, ""
}

// mfMaster is the weapon master the Horde side has for a skill, and what the master charges, from the weapon_masters rows.
func mfMaster(t *testing.T, skill string) (cost, level int64) {
	t.Helper()
	ds := usabStore()
	var id int64
	for _, r := range mfAll(t, ds, "weapon_skills", "skill_line_id") {
		if text(r["skill_name"]) == skill {
			id = num(r["skill_line_id"])
		}
	}
	for _, r := range mfAll(t, ds, "weapon_masters", "npc_id") {
		if !strings.EqualFold(text(r["faction"]), "Horde") {
			continue
		}
		skills, costs, levels := ints64(r["skills"]), ints64(r["cost_copper"]), ints64(r["min_level"])
		for i, s := range skills {
			if s == id && i < len(costs) && i < len(levels) {
				return costs[i], levels[i]
			}
		}
	}
	t.Fatalf("weapon_masters: no Horde master for %s", skill)
	return 0, 0
}

// TestOfflineBenchmarkMoneyTrainingCost: what training costs is the profession rank rows' price, a weapon master's price and level, and a recipe trainer's price, each to the copper; the cost of a class's spells up to a
// level is not in the data, and each question about it carries the line that says so and names none. A rank whose row holds no price says so.
func TestOfflineBenchmarkMoneyTrainingCost(t *testing.T) {
	warrior := mfFacts(mfTS, "WARRIOR", 40)
	weapons := mfFacts(func() store.DataStore { return usabStore() }, "WARRIOR", 40)
	cost := func(prof, tier, side string) string {
		c, _ := mfRank(t, prof, tier, side)
		return "price " + vendors.Money(c)
	}
	polearms, polearmsLevel := mfMaster(t, "Polearms")
	swords, _ := mfMaster(t, "Two-Handed Swords")
	ckRun(t, "advice-training-cost", "Offline training costs: ranks, weapon masters and class spells", []ckCase{
		{q: "How much does Expert Enchanting cost to learn?", ref: "dataset profession_tiers Expert Enchanting: " + cost("Enchanting", "Expert", "Horde"), src: mfTrainSrc, facts: warrior, want: []string{"Expert Enchanting: needs Enchanting skill 125", cost("Enchanting", "Expert", "Horde")}},
		{q: "How much is Artisan Enchanting training?", ref: "dataset profession_tiers Artisan Enchanting: " + cost("Enchanting", "Artisan", "Horde"), src: mfTrainSrc, facts: warrior, want: []string{"Artisan Enchanting: needs Enchanting skill 200", cost("Enchanting", "Artisan", "Horde")}},
		{q: "How much does Expert Blacksmithing cost for the Horde?", ref: "dataset profession_tiers Expert Blacksmithing (Horde): " + cost("Blacksmithing", "Expert", "Horde"), src: mfTrainSrc, facts: warrior, want: []string{"Expert Blacksmithing: needs Blacksmithing skill 125", cost("Blacksmithing", "Expert", "Horde")}},
		{q: "How much does it cost to learn Journeyman Cooking?", ref: "dataset profession_tiers Journeyman Cooking: no cost_copper", src: mfTrainSrc, facts: warrior, want: []string{"Journeyman Cooking: needs Cooking skill 50", "no price in the data"},
			dataNote: "the Journeyman rows hold no cost_copper, so no price is given; the Forever cooking guide's trainer price is not in the dataset"},
		{q: "How much does it cost to learn Polearms?", ref: fmt.Sprintf("dataset weapon_masters Polearms (Horde): %s, level %d", vendors.Money(polearms), polearmsLevel), src: mfTrainSrc, facts: weapons,
			want: []string{"teach Polearms", "for " + vendors.Money(polearms) + " (level " + fmt.Sprint(polearmsLevel) + ")"}},
		{q: "How much does the weapon master charge for Two-Handed Swords?", ref: "dataset weapon_masters Two-Handed Swords (Horde): " + vendors.Money(swords), src: mfTrainSrc, facts: weapons, want: []string{"teach Two-Handed Swords", "for " + vendors.Money(swords)}},
	})
}

// TestOfflineBenchmarkMoneyClassTrainingCost: what a class's spells cost to train up to a level is not in the data, so each question about it carries the class trainer line that says so and names none; before the fix
// a rank, a total or "everything up to level 40" got no such line, only a question that said "spells" did. A riding question keeps its own line.
func TestOfflineBenchmarkMoneyClassTrainingCost(t *testing.T) {
	mage := mfFacts(mfTS, "MAGE", 20)
	noClass := "Class trainer prices: the game data holds no training cost for a class spell"
	classData := "the dataset holds no class spell training cost (trainer_spells lists profession recipes only); the Forever guides and the player's own trainer window hold them"
	ckRun(t, "advice-class-training-cost", "Offline training costs: a class's spells up to a level", []ckCase{
		{q: "What is the total training cost from 1 to 20 for a mage?", ref: "no class spell training cost in the data: say so, name none", src: mfTrainSrc, facts: mage, want: []string{noClass}, before: true, dataNote: classData},
		{q: "How much will it cost to train everything up to level 40?", ref: "no class spell training cost in the data: say so, name none", src: mfTrainSrc, facts: mage, want: []string{noClass}, before: true, dataNote: classData},
		{q: "How much does it cost to learn Frostbolt Rank 3?", ref: "no class spell training cost in the data: say so, name none", src: mfTrainSrc, facts: mage, want: []string{noClass}, before: true, dataNote: classData},
		{q: "How much gold will my spells cost up to level 35?", ref: "no class spell training cost in the data: say so, name none", src: mfTrainSrc, facts: mage, want: []string{noClass}, before: true, dataNote: classData},
		{q: "How much gold do I need to learn riding at level 40?", ref: "a riding question: the riding line, no class trainer price line", src: mfTrainSrc, facts: mage, want: []string{"Riding and mounts: the game data holds no riding skill"}, not: []string{noClass}},
	})
}

// TestOfflineBenchmarkMoneyTrainerRecipePrice: what a trainer charges for a recipe is the trainer_spells row's cost, which the where-to-learn answer states beside the trainer; before the fix it named the trainer and no
// price, though the row holds one.
func TestOfflineBenchmarkMoneyTrainerRecipePrice(t *testing.T) {
	ds := store.NewDir("../../testdata/recipelearn_snapshot")
	var out []benchRow
	for _, name := range []string{"Copper Chain Belt", "Thick War Axe", "Crippling Poison"} {
		rec := rowByName(t, ds, "recipes", name)
		low := int64(0)
		for _, r := range mbRows(t, ds, "trainer_spells", "spell_id", num(rec["spell_id"])) {
			if c := num(r["cost_copper"]); c > 0 && (low == 0 || c < low) {
				low = c
			}
		}
		res, err := learn.Find(tsChar("Horde", 40), ds, nil, name)
		if err != nil {
			t.Fatal(err)
		}
		first := strings.SplitN(res.Text, "\n", 2)[0]
		out = append(out, benchRow{fmt.Sprintf("%q (before: differ)", "How much does the trainer charge for "+name+"?"), first, "dataset trainer_spells cost_copper " + fmt.Sprint(low) + ": " + vendors.Money(low),
			mfTrainSrc, resultIf(low > 0 && strings.Contains(first, " for "+vendors.Money(low)), "the trainer's price")})
	}
	finish(t, "advice-trainer-recipe-price", "Offline training costs: what a trainer charges for a recipe", out)
}

// TestOfflineBenchmarkMoneyMounts: the gold a first mount and the riding skill need is not in the data (no riding trainer, cost or mount vendor row), so each question carries the line that says so and names no figure;
// a mount item named in the question gets its row's level, binding and price.
func TestOfflineBenchmarkMoneyMounts(t *testing.T) {
	f := mfFacts(func() store.DataStore { return consStore() }, "MAGE", 40)
	row := func(name string) store.Row { return rowByName(t, consStore(), "items", name) }
	gold := "Gold targets: the game data holds no gold target"
	riding := "Riding and mounts: the game data holds no riding skill, riding trainer, riding training cost or level"
	mountData := fmt.Sprintf("the dataset holds no riding training cost or mount vendor row; mount items carry a buy_price (%s at level 40, %s at level 60) on their item rows, which is no vendor's price", vendors.Money(num(row("Brown Horse Bridle")["buy_price"])), vendors.Money(num(row("Swift Umber Galestrider")["buy_price"])))
	ckRun(t, "advice-mount-gold", "Offline mount and riding gold: the first mount and the riding skill", []ckCase{
		{q: "How much gold do I need for my first mount?", ref: "no riding cost or mount vendor in the data: say so, name none", src: mfMountSrc, facts: f, want: []string{gold, riding, "[a guide page may be read]"}, dataNote: mountData},
		{q: "How much does Apprentice Riding cost?", ref: "no riding training cost in the data: say so, name none", src: mfMountSrc, facts: f, want: []string{riding}, dataNote: mountData},
		{q: "How much gold should I save for riding and a mount by level 40?", ref: "no riding cost or gold target in the data: say so, name none", src: mfMountSrc, facts: f, want: []string{gold, riding}, dataNote: mountData},
		{q: "How much does the epic mount cost?", ref: "no mount vendor or price in the data: say so, name none", src: mfMountSrc, facts: f, want: []string{riding}, dataNote: mountData},
	})
}

// TestOfflineBenchmarkMoneyMountItems: a mount item named in the question gets its row's level, binding and price, and no vendor buys a bound mount.
func TestOfflineBenchmarkMoneyMountItems(t *testing.T) {
	f := mfFacts(func() store.DataStore { return consStore() }, "MAGE", 40)
	row := func(name string) store.Row { return rowByName(t, consStore(), "items", name) }
	ckRun(t, "advice-mount-items", "Offline mounts: a mount item's level, binding and price", []ckCase{
		{q: "What does the [Brown Horse Bridle] cost?", ref: fmt.Sprintf("dataset items Brown Horse Bridle: requires level %d, buy_price %d", num(row("Brown Horse Bridle")["required_level"]), num(row("Brown Horse Bridle")["buy_price"])), src: mfMountSrc, facts: f,
			want: []string{"Brown Horse Bridle: item level 40; requires level 40", "a vendor that sells it charges " + vendors.Money(num(row("Brown Horse Bridle")["buy_price"])), "the buy price does not mean a vendor stocks it"}},
		{q: "What level do I need to use the [Swift Umber Galestrider]?", ref: fmt.Sprintf("dataset items Swift Umber Galestrider: requires level %d", num(row("Swift Umber Galestrider")["required_level"])), src: mfMountSrc, facts: f,
			want: []string{fmt.Sprintf("Swift Umber Galestrider: item level 60; requires level %d", num(row("Swift Umber Galestrider")["required_level"])), "Bind on Pickup"}},
		{q: "Can I sell the [Black Skeletal Horse] to a vendor?", ref: "dataset items Black Skeletal Horse: sell_price null, bound on pickup: no vendor buys it", src: mfMountSrc, facts: f, want: []string{"no vendor buys it"}},
	})
}
