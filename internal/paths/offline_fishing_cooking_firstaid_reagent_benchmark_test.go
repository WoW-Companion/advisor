package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline fishing, Cooking, First Aid and reagent-vendor benchmark: what the advisor puts in front of the model when a player asks what a Cooking or First Aid
// item is made of, where a fish is caught, who trains the three secondary skills, what a recipe needs, and where a crafting reagent is sold, beside the dataset's rows
// and the game's own recipes, with no network. It reads testdata/tradeskills_snapshot (recipes, recipe_reagents, items, profession_tiers, vendor_sources, npcs) and
// testdata/companions_snapshot (fishing_catches). It adds to the gathering, secondary-skill and reagent benchmarks: the questions that ask what a made item needs, a
// fish whose name holds another word (Rockscale Cod, Mithril Head Trout), and a bandage's reagents, which are no class spell's. A difference the dataset's own rows
// cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	fcMadeSrc   = "dataset recipes (creates_item_id, learn_skill), recipe_reagents (reagent_item_id, count), items (name); game: Warcraft Wiki Cooking and First Aid recipe tables"
	fcLineSrc   = "dataset tables and the advisor's own wording: a question that only shares a word is not about mail, a consumable, an ore or a class spell"
	fcCatchSrc  = "dataset fishing_catches (zone_name, item_id, casts, rate), items (name)"
	fcTierSrc   = "dataset profession_tiers (the wow-professions guide's trainers, books and quests, with the place)"
	fcVendorSrc = "dataset vendor_sources (npc_id, price_copper), npcs (name, zone_name), items (buy_price); game: Warcraft Wiki vendor lists"
)

// fcMade is a made item, the question that asks what it needs, the profession and the reagents the game gives for its recipe.
var fcMade = []struct{ q, item, prof, game string }{
	{"What do I need to make Spiced Wolf Meat?", "Spiced Wolf Meat", "Cooking", "1 Mild Spices, 1 Stringy Wolf Meat"},
	{"What are the ingredients for Smoked Sagefish?", "Smoked Sagefish", "Cooking", "1 Mild Spices, 1 Raw Sagefish"},
	{"What do I need to cook Crocolisk Steak?", "Crocolisk Steak", "Cooking", "1 Crocolisk Meat, 1 Mild Spices"},
	{"What do I need to craft Heavy Silk Bandage?", "Heavy Silk Bandage", "First Aid", "2 Silk Cloth"},
	{"What do I need to make Heavy Linen Bandage?", "Heavy Linen Bandage", "First Aid", "2 Linen Cloth"},
	{"What do I need to make Wool Bandage?", "Wool Bandage", "First Aid", "1 Wool Cloth"},
	{"What do I need to make Boiled Clams?", "Boiled Clams", "Cooking", "1 Clam Meat, 1 Refreshing Spring Water"},
	{"What do I need to craft Mageweave Bandage?", "Mageweave Bandage", "First Aid", "1 Mageweave Cloth"},
}

func TestOfflineBenchmarkFishCookFirstAidMadeItems(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range fcMade {
		rec := ssRecipeRow(t, tc.item, tc.prof)
		want := strings.Join(ccMaterials(t, ds, num(rec["spell_id"])), ", ")
		got := ask.MaterialUseFacts(ds, tc.q)
		line := firstLineMatching(got, "- "+tc.item+":")
		ok := strings.Contains(line, fmt.Sprintf("it is made by %s recipe %s", tc.prof, tc.item)) && strings.Contains(line, " from "+want) && !strings.Contains(line, "name no craft")
		res := resultIf(ok, "the line says no craft makes it, or lacks the recipe's reagents")
		if res == "match" && want != tc.game {
			res = fmt.Sprintf("differ (data): the dataset's reagents are %s, the game's %s", want, tc.game)
		}
		out = append(out, benchRow{tc.q, line, "dataset: " + want + "; game: " + tc.game, fcMadeSrc, res})
	}
	finish(t, "advice-made-item-reagents", "Offline Cooking and First Aid: what a made item needs", out)
}

// TestOfflineBenchmarkFishCookFirstAidReagentUse: the uses of a raw fish or a cloth are still the recipes that take it, and a made item no recipe takes says so.
func TestOfflineBenchmarkFishCookFirstAidReagentUse(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct{ q, item, want string }{
		{"What recipes use Raw Rockscale Cod?", "Raw Rockscale Cod", "a reagent of 2 recipes: Cooking 2 (Rockscale Cod, Specklefin Feast)"},
		{"What is Wool Cloth used for?", "Wool Cloth", "First Aid 3 (Wool Bandage, Heavy Wool Bandage, Woolen Tourniquet)"},
	} {
		line := firstLineMatching(ask.MaterialUseFacts(ds, tc.q), "- "+tc.item+":")
		out = append(out, benchRow{tc.q, line, tc.want, fcMadeSrc, resultIf(strings.Contains(line, tc.want), "the recipes that take the material")})
	}
	finish(t, "advice-material-uses-secondary", "Offline Cooking and First Aid: what a raw fish or a cloth is used for", out)
}

// TestOfflineBenchmarkFishCookFirstAidFalseLines: a fish named Cod, a Mithril trout, a raw fish and a bandage's reagents are none of the questions the mail, ore, consumable
// and class reagent lines answer; each control that is that question keeps its line.
func TestOfflineBenchmarkFishCookFirstAidFalseLines(t *testing.T) {
	ds := tsStore()
	has := func(f, sub string) bool { return strings.Contains(f, sub) }
	var out []benchRow
	for _, tc := range []struct {
		q    string
		line func(q string) bool
		want bool
		what string
	}{
		{"How many Raw Rockscale Cod do I need for Rockscale Cod?", func(q string) bool { return has(ask.LimitFacts(q), "Mail:") }, false, "the mail line"},
		{"Where can I sell Raw Rockscale Cod?", func(q string) bool { return has(ask.LimitFacts(q), "Mail:") }, false, "the mail line"},
		{"How many Raw Rockscale Cod can I keep in my bags?", func(q string) bool { return has(ask.LimitFacts(q), "Mail:") }, false, "the mail line"},
		{"How many items can I attach to a mail with a COD?", func(q string) bool { return has(ask.LimitFacts(q), "Mail:") }, true, "the mail line"},
		{"Where do I buy Recipe: Mithril Head Trout?", func(q string) bool { return has(ask.GatherFacts(ds, q), "Mithril Ore") }, false, "the Mithril Ore line"},
		{"Where do I learn Mithril Head Trout?", func(q string) bool { return has(ask.GatherFacts(ds, q), "Mithril Ore") }, false, "the Mithril Ore line"},
		{"What does Raw Mithril Head Trout sell for?", func(q string) bool { return has(ask.GatherFacts(ds, q), "Mithril Ore") }, false, "the Mithril Ore line"},
		{"Where do I find Mithril ore?", func(q string) bool { return has(ask.GatherFacts(ds, q), "Mithril Ore") }, true, "the Mithril Ore line"},
		{"How much is Raw Rockscale Cod worth?", func(q string) bool { return has(ask.ConsumableFacts(ds, q), "Consumables (") }, false, "the consumables line"},
		{"How much is Rockscale Cod worth?", func(q string) bool { return has(ask.ConsumableFacts(ds, q), "Consumables (") }, true, "the consumables line"},
		{"What reagents does Silk Bandage use?", func(q string) bool { return has(ask.LimitFacts(q), "Class reagents,") }, false, "the class reagent line"},
		{"What reagents does Anti-Venom use?", func(q string) bool { return has(ask.LimitFacts(q), "Class reagents,") }, false, "the class reagent line"},
		{"What reagents does Rebirth use?", func(q string) bool { return has(ask.LimitFacts(q), "Class reagents,") }, true, "the class reagent line"},
		{"What do I need to cast Vanish?", func(q string) bool { return has(ask.LimitFacts(q), "Class reagents,") }, true, "the class reagent line"},
	} {
		got := tc.line(tc.q)
		adv := map[bool]string{true: "gives " + tc.what, false: "gives no " + tc.what}[got]
		ref := map[bool]string{true: "gives " + tc.what + ": the question asks it", false: "no " + tc.what + ": the question is about a fish, a bandage or a recipe"}[tc.want]
		out = append(out, benchRow{tc.q, adv, ref, fcLineSrc, resultIf(got == tc.want, "the line is "+map[bool]string{true: "added", false: "missing"}[got])})
	}
	finish(t, "advice-secondary-false-lines", "Offline fishing, Cooking and First Aid: questions that only share a word with another topic", out)
}

// TestOfflineBenchmarkFishCookFirstAidCatches: the zones the advisor gives for a fish are the dataset's catch zones, best rate first, with the casts.
func TestOfflineBenchmarkFishCookFirstAidCatches(t *testing.T) {
	ds := compStore()
	var out []benchRow
	for _, tc := range []struct{ q, fish string }{
		{"Where do I fish for Firefin Snapper?", "Firefin Snapper"}, {"Where can I catch Oily Blackmouth?", "Oily Blackmouth"},
		{"Where do I catch Raw Rockscale Cod?", "Raw Rockscale Cod"}, {"Where can I get Raw Spotted Yellowtail?", "Raw Spotted Yellowtail"},
		{"Where do I fish Raw Mithril Head Trout?", "Raw Mithril Head Trout"},
	} {
		item := rowByName(t, ds, "items", tc.fish)
		rows := compRows(t, "fishing_catches", "item_id", num(item["id"]))
		type zr struct {
			zone  string
			rate  float64
			casts int64
		}
		var zs []zr
		for _, r := range rows {
			rate, _ := r["rate"].(float64)
			zs = append(zs, zr{text(r["zone_name"]), rate, num(r["casts"])})
		}
		sort.SliceStable(zs, func(i, j int) bool { return zs[i].rate > zs[j].rate })
		var parts []string
		for _, z := range zs {
			parts = append(parts, fmt.Sprintf("%s (%.0f%% of %d casts)", z.zone, 100*z.rate, z.casts))
		}
		want := fmt.Sprintf("%s is caught in these zones, best rate first: %s.", tc.fish, strings.Join(parts, ", "))
		facts := ask.GatherFacts(ds, tc.q)
		line := firstLineMatching(facts, tc.fish+" is caught")
		ok := strings.HasPrefix(line, want+" ") && strings.Contains(facts, "holds no fishing skill")
		out = append(out, benchRow{tc.q, line, want, fcCatchSrc, resultIf(ok, "the zones, their order or their rates")})
	}
	finish(t, "advice-fish-catch-zones", "Offline fishing: the zones a fish is caught in", out)
}

// TestOfflineBenchmarkFishCookFirstAidTrainers: the trainers the advisor names for Fishing, Cooking and First Aid are the guide's rows for the character's side, with the book or
// quest each rank needs, and no trainer of the other side.
func TestOfflineBenchmarkFishCookFirstAidTrainers(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct{ q, prof, side string }{
		{"Where do I learn Expert First Aid?", "First Aid", "Horde"}, {"Where is the first aid trainer in Ironforge?", "First Aid", "Alliance"},
		{"Where do I learn Expert Cooking as Alliance?", "Cooking", "Alliance"}, {"Where is the cooking trainer in Undercity?", "Cooking", "Horde"},
		{"Where do I learn fishing?", "Fishing", "Horde"}, {"Where is the fishing trainer in Stormwind?", "Fishing", "Alliance"},
	} {
		got := ask.ProfessionTrainerFacts(tsChar(tc.side, 30), ds, tc.q)
		var want, other []string
		for _, r := range tsRows(t, "profession_tiers", "profession", tc.prof) {
			if text(r["how"]) == "trainer" {
				continue
			}
			l := fmt.Sprintf("%s: %s in %s (%s: %s)", text(r["tier"]), text(r["trainer_name"]), text(r["place"]), text(r["how"]), text(r["note"]))
			if f := text(r["faction"]); f != "" && f != "Both" && f != tc.side {
				other = append(other, text(r["trainer_name"]))
				continue
			}
			want = append(want, l)
		}
		ok := strings.Contains(got, "For "+tc.side+": ")
		for _, l := range want {
			ok = ok && strings.Contains(got, l)
		}
		for _, o := range other {
			ok = ok && !strings.Contains(got, o)
		}
		out = append(out, benchRow{tc.q + " (" + tc.side + ")", firstLine(got), strings.Join(want, "; "), fcTierSrc, resultIf(ok, "a trainer, book or quest other than the guide's rows for the side")})
	}
	finish(t, "advice-secondary-trainers", "Offline Fishing, Cooking and First Aid: where each rank is trained", out)
}

// TestOfflineBenchmarkFishCookFirstAidRecipeSkills: the skill a Cooking or First Aid recipe needs, for recipes the other benchmarks do not ask.
func TestOfflineBenchmarkFishCookFirstAidRecipeSkills(t *testing.T) {
	ssRecipes(t, "advice-secondary-recipes-more", "Offline Cooking and First Aid: the skill more recipes need", []ssRecipeCase{
		{"Dig Rat Stew", "Cooking", "where do I learn %s?", 90}, {"Gooey Spider Cake", "Cooking", "where do I learn %s?", 110},
		{"Tasty Lion Steak", "Cooking", "where do I learn %s?", 150}, {"Seasoned Wolf Kabob", "Cooking", "where do I learn %s?", 100},
		{"Lean Venison", "Cooking", "where do I learn %s?", 110}, {"Roast Raptor", "Cooking", "where do I learn %s?", 175},
		{"Baked Salmon", "Cooking", "where do I learn %s?", 275}, {"Wool Bandage", "First Aid", "where do I learn %s?", 80},
	})
}

// TestOfflineBenchmarkFishCookFirstAidReagentVendors: a reagent the dataset has vendor rows for gets a vendor only when the dataset names one; the dataset's own rows hold the price.
func TestOfflineBenchmarkFishCookFirstAidReagentVendors(t *testing.T) {
	ds := qbStore()
	var out []benchRow
	for _, name := range []string{"Mild Spices", "Soothing Spices", "Simple Flour", "Refreshing Spring Water", "Empty Vial"} {
		it := rowByName(t, ds, "items", name)
		rows, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: num(it["id"]), Max: num(it["id"])})
		named := 0
		for _, r := range rows {
			if n, err := ds.Get("npcs", num(r["npc_id"])); err == nil && text(n["name"]) != "" {
				named++
			}
		}
		res := paths.For(tsChar("Horde", 40), ds, num(it["id"]), paths.Options{})
		line := res.Reason
		if p, ok := res.Best(); ok {
			line = p.Line
		}
		ref := fmt.Sprintf("dataset: %d vendor rows, %d with an NPC name", len(rows), named)
		var result string
		switch {
		case named == 0 && strings.Contains(line, "names none of them"):
			result = "differ (data): the dataset has vendor rows but no NPC name or zone, so no vendor can be named; the game sells it at the trade-goods vendors of every town"
		case named > 0 && strings.Contains(line, "Buy from"):
			result = "match"
		default:
			result = "differ: the answer names a vendor the dataset does not, or none it does"
		}
		out = append(out, benchRow{"Where do I buy " + name + "?", line, ref, fcVendorSrc, result})
	}
	finish(t, "advice-reagent-vendors-secondary", "Offline reagent vendors: Cooking and First Aid materials", out)
}
