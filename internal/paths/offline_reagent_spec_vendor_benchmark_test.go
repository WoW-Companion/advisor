package paths_test

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline crafting-reagent, profession-specialization and vendor-price benchmark: the materials and counts a craft needs and
// what a skill-up band multiplies them by, which recipes a plan keeps for a character who has chosen no specialization and what the
// advisor says to a question about choosing one, and the price a vendor shows for a crafting material to each faction, beside the
// dataset's rows and the wow-professions Forever guides' recorded craft counts, with no network. The dataset holds no specialization,
// branch or specialization-trainer table, so a question about which to pick must carry the facts line that says so and name no
// branch's benefit. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	rsvMatSrc  = "dataset recipes (creates_item_id, skill_line_name), recipe_reagents (reagent_item_id, count), items (name)"
	rsvBandSrc = "dataset recipe_reagents (count) times the band's crafts"
	rsvSpecSrc = "game specializations (public: Dragonscale, Elemental, Tribal Leatherworking; Armorsmith, Weaponsmith Blacksmithing; Gnomish, Goblin Engineering); the dataset has no specialization, branch or specialization-trainer table"
	rsvVenSrc  = "dataset vendor_sources (npc_id, price_copper, limited), items (buy_price), npcs (name, zone_name, faction)"
)

// ---- crafting reagent lists and quantities ----

// rsvMaterialCases are crafted items the craft answer must list the materials of, each with the character's side and skill: a skill at or
// above the recipe's learn skill, and one below it (the craft is then information only, the materials are still the recipe's).
var rsvMaterialCases = []struct {
	item, prof, side string
	skill            int
}{
	{"Light Armor Kit", "Leatherworking", "Alliance", 40}, {"Linen Bandage", "First Aid", "Horde", 1}, {"Minor Mana Potion", "Alchemy", "Alliance", 1},
	{"Rough Copper Vest", "Blacksmithing", "Horde", 20}, {"Simple Linen Pants", "Tailoring", "Alliance", 20}, {"Rough Sharpening Stone", "Blacksmithing", "Horde", 1},
	{"Spiced Wolf Meat", "Cooking", "Alliance", 110}, {"Smoked Bear Meat", "Cooking", "Horde", 40}, {"Handstitched Leather Boots", "Leatherworking", "Horde", 60},
	{"Heavy Mageweave Bandage", "First Aid", "Alliance", 250}, {"Elixir of Giant Growth", "Alchemy", "Horde", 90}, {"Thorium Bar", "Mining", "Alliance", 250}, {"Elixir of Giant Growth", "Alchemy", "Alliance", 1},
}

func TestOfflineBenchmarkReagentSpecVendorMaterialsA(t *testing.T) {
	rsvMaterials(t, "a", rsvMaterialCases[:5])
}
func TestOfflineBenchmarkReagentSpecVendorMaterialsB(t *testing.T) {
	rsvMaterials(t, "b", rsvMaterialCases[5:9])
}

func TestOfflineBenchmarkReagentSpecVendorMaterialsC(t *testing.T) {
	rsvMaterials(t, "c", rsvMaterialCases[9:])
}

// rsvMaterials: the materials and the count of each in the craft answer are the recipe's, for both factions and for a skill above and
// below the recipe's learn skill.
func rsvMaterials(t *testing.T, part string, cases []struct {
	item, prof, side string
	skill            int
}) {
	ds := consVendors{tsStore()}
	var out []benchRow
	for _, tc := range cases {
		rows, _ := ds.Filter("items", store.Range{Column: "name", Min: tc.item, Max: tc.item})
		if len(rows) == 0 {
			t.Fatalf("%s: not in the snapshot", tc.item)
		}
		id := num(rows[0]["id"])
		recs, _ := ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
		var rec store.Row
		for _, r := range recs {
			if strings.EqualFold(text(r["skill_line_name"]), tc.prof) && (rec == nil || num(r["spell_id"]) < num(rec["spell_id"])) {
				rec = r
			}
		}
		if rec == nil {
			t.Fatalf("%s: no %s recipe in the snapshot", tc.item, tc.prof)
		}
		want := ccMaterials(t, ds, num(rec["spell_id"]))
		res := paths.For(tsChar(tc.side, 60, tsSkill{tc.prof, tc.skill, 300}), ds, id, paths.Options{})
		p, found := ccCraft(res)
		label := fmt.Sprintf("%s: %s L60, %s %d: the materials and counts", tc.item, tc.side, tc.prof, tc.skill)
		if !found {
			out = append(out, benchRow{label, "no craft way", strings.Join(want, ", "), rsvMatSrc, "differ: no craft way"})
			continue
		}
		// a craft far above the skill carries no reagent rows (it is information only): its line must still state every material and count
		got := ccGot(p)
		if len(got) == 0 {
			for _, w := range want {
				n, name, _ := strings.Cut(w, " ")
				if strings.Contains(p.Line, "0/"+n+" "+name) {
					got = append(got, w)
				}
			}
		}
		ok := strings.Join(got, ", ") == strings.Join(want, ", ")
		for _, g := range p.Reagents {
			ok = ok && strings.Contains(p.Line, fmt.Sprintf("0/%d %s", g.Need, g.Name))
		}
		out = append(out, benchRow{label, strings.Join(got, ", "), strings.Join(want, ", "), rsvMatSrc,
			resultIf(ok, "a material or a count other than the recipe's, or a line that does not state each count")})
	}
	finish(t, "advice-reagent-materials-"+part, "Offline crafting reagents: the materials and counts of a recipe, both factions and skill ranges ("+part+")", out)
}

type rsvBand struct {
	prof, side string
	from, to   int
}

func TestOfflineBenchmarkReagentSpecVendorBandsAlchemy(t *testing.T) {
	rsvBands(t, "alchemy", rsvBand{"Alchemy", "Horde", 1, 60})
}
func TestOfflineBenchmarkReagentSpecVendorBandsFirstAid(t *testing.T) {
	rsvBands(t, "first-aid", rsvBand{"First Aid", "Alliance", 1, 80})
}
func TestOfflineBenchmarkReagentSpecVendorBandsCooking(t *testing.T) {
	rsvBands(t, "cooking", rsvBand{"Cooking", "Alliance", 1, 45})
}

// rsvBands: a skill-up band's materials are the recipe's count times the band's crafts, for a Horde and an Alliance character at the
// start of a profession (the planner takes about 100 ms a band, so each profession is its own test).
func rsvBands(t *testing.T, part string, tc rsvBand) {
	ds := consVendors{tsStore()}
	c := tsChar(tc.side, 60, tsSkill{tc.prof, tc.from, 300})
	pa := professions.ComputePath(c, ds, tc.prof, tc.to, 1)
	var out []benchRow
	for _, b := range pa.Bands {
		if b.Best.Recipe == "" || b.Best.Spell == 0 {
			continue
		}
		want := map[string]int{}
		for _, r := range tsRows(t, "recipe_reagents", "spell_id", b.Best.Spell) {
			it, _ := ds.Get("items", num(r["reagent_item_id"]))
			want[text(it["name"])] = int(max(num(r["count"]), 1)) * b.Best.Crafts
		}
		var got, ref []string
		ok := true
		for _, n := range b.Best.Needs {
			w, has := want[n.Item]
			if !has {
				continue // a material the planner prices apart (a vendor or gathered item the recipe holds under another name)
			}
			got = append(got, fmt.Sprintf("%d %s", n.Total, n.Item))
			ref = append(ref, fmt.Sprintf("%d %s", w, n.Item))
			ok = ok && n.Total == w
		}
		out = append(out, benchRow{fmt.Sprintf("%s %s %d-%d: %d x %s: the band's totals", tc.side, tc.prof, b.From, b.To, b.Best.Crafts, b.Best.Recipe), strings.Join(got, ", "), strings.Join(ref, ", "), rsvBandSrc,
			resultIf(ok && len(got) > 0, "a total is not the recipe's count times the band's crafts, or no material was compared")})
	}
	if len(out) == 0 {
		t.Fatalf("%s %s: no band to check", tc.side, tc.prof)
	}
	finish(t, "advice-reagent-bands-"+part, "Offline crafting reagents: a band's totals are the recipe's count times its crafts ("+part+")", out)
}

// ---- profession specializations ----

// rsvSpecQuestions are choices of a specialization asked in several ways; the facts must say the data holds none.
var rsvSpecQuestions = []string{
	"Should I pick Armorsmith or Weaponsmith for my blacksmith?",
	"Which engineering specialization is better, Gnomish or Goblin?",
	"Dragonscale, Elemental or Tribal leatherworking at level 40?",
	"Where do I learn the Armorsmith specialization?",
	"What does Gnomish engineering give me over Goblin engineering?",
	"Is Weaponsmith worth it, and should I go Swordsmith, Axesmith or Hammersmith?",
}

const rsvSpecHead = "Profession specializations:"

// TestOfflineBenchmarkReagentSpecVendorSpecChoice: a question about choosing a profession specialization gets the line saying the dataset
// holds no specialization, branch or trainer, so no branch's benefit is stated from memory.
func TestOfflineBenchmarkReagentSpecVendorSpecChoice(t *testing.T) {
	var out []benchRow
	for _, q := range rsvSpecQuestions {
		facts := ask.LimitFacts(q)
		ok := strings.Contains(facts, rsvSpecHead)
		got := "no line saying the data holds no specialization: the answer may state a benefit from memory"
		if ok {
			got = rsvSpecHead + " the data has none, say so"
		}
		out = append(out, benchRow{q, got, "the data holds no specialization: the facts say so and name no benefit", rsvSpecSrc, resultIf(ok, "the question gets no line saying the data holds nothing")})
	}
	finish(t, "advice-specialization-choice", "Offline specialization: which one to take, the dataset holds none", out)
}

// TestOfflineBenchmarkReagentSpecVendorNotRacial: a question about the Engineering specializations is not a racial-trait question; the
// racial line (no race table) is for the gnome's own Engineering Specialization racial.
func TestOfflineBenchmarkReagentSpecVendorNotRacial(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q      string
		racial bool
	}{
		{"Which engineering specialization is better, Gnomish or Goblin?", false},
		{"Should my engineer go Goblin or Gnomish engineering specialization?", false},
		{"What is the gnome Engineering Specialization racial?", true},
		{"Do gnomes get a bonus from engineering specialization?", true},
	} {
		got := strings.Contains(ask.LimitFacts(tc.q), "Racial traits:")
		want := map[bool]string{true: "the racial line", false: "no racial line"}[tc.racial]
		out = append(out, benchRow{tc.q, map[bool]string{true: "the racial line", false: "no racial line"}[got], want, rsvSpecSrc, resultIf(got == tc.racial, "the racial line is said for a specialization question, or missing for a racial one")})
	}
	finish(t, "advice-specialization-not-racial", "Offline specialization: an Engineering branch question is no racial question", out)
}

// ---- vendor prices of crafting materials ----

var rsvVendorItems = []struct {
	item, side string
}{
	{"Coarse Thread", "Horde"}, {"Fine Thread", "Alliance"}, {"Silken Thread", "Horde"}, {"Heavy Silken Thread", "Alliance"}, {"Empty Vial", "Alliance"}, {"Leaded Vial", "Horde"},
	{"Crystal Vial", "Alliance"}, {"Weak Flux", "Horde"}, {"Coal", "Alliance"}, {"Heavy Stock", "Horde"}, {"Red Dye", "Alliance"}, {"Soothing Spices", "Horde"},
}

func TestOfflineBenchmarkReagentSpecVendorPricesA(t *testing.T) {
	rsvPrices(t, "a", rsvVendorItems[:6])
}
func TestOfflineBenchmarkReagentSpecVendorPricesB(t *testing.T) {
	rsvPrices(t, "b", rsvVendorItems[6:])
}

// rsvPrices: the price shown for a vendor-sold crafting material is the item's base price (the dearer of the item's buy price and the
// row's), the same for both factions, never a reputation-discounted reporter's price.
func rsvPrices(t *testing.T, part string, cases []struct{ item, side string }) {
	ds := consVendors{tsStore()}
	var out []benchRow
	for _, tc := range cases {
		item := rowByName(t, ds, "items", tc.item)
		id := num(item["id"])
		rows := tsRows(t, "vendor_sources", "item_id", id)
		want := num(item["buy_price"])
		low := int64(0)
		for _, r := range rows {
			if p := num(r["price_copper"]); p > 0 && (low == 0 || p < low) {
				low = p
			}
		}
		if want == 0 {
			want = low
		}
		o, ok := vendors.BestFor(tsChar(tc.side, 40), ds, id)
		got := "no offer"
		if ok {
			got = o.Price
		}
		out = append(out, benchRow{fmt.Sprintf("%s (%s): the vendor price", tc.item, tc.side), got, fmt.Sprintf("buy_price %s (lowest row %s)", vendors.Money(want), vendors.Money(low)), rsvVenSrc,
			resultIf(ok && o.PriceCopper == want, "a price other than the item's base price")})
	}
	finish(t, "advice-vendor-price-materials-"+part, "Offline vendor prices: a crafting material's base price, both factions ("+part+")", out)
}

// TestOfflineBenchmarkReagentSpecVendorPriceLines: the craft answer's reagent line for a vendor-sold material says the price of one and
// "each" for more than one, and the items needed more than once are priced per unit and not as a stack.
func TestOfflineBenchmarkReagentSpecVendorPriceLines(t *testing.T) {
	ds := consVendors{tsStore()}
	var out []benchRow
	for _, tc := range []struct {
		craft, prof, reagent, side string
		skill                      int
	}{
		{"Elixir of Minor Fortitude", "Alchemy", "Empty Vial", "Horde", 80}, {"Heavy Linen Bandage", "First Aid", "Linen Cloth", "Alliance", 120},
		{"Handstitched Leather Belt", "Leatherworking", "Coarse Thread", "Alliance", 40}, {"Bolt of Woolen Cloth", "Tailoring", "Wool Cloth", "Horde", 120},
		{"Crafted Heavy Shot", "Engineering", "Coarse Blasting Powder", "Horde", 100}, {"Rough Boomstick", "Engineering", "Wooden Stock", "Alliance", 80},
	} {
		craft := lgItemID(t, ds, tc.craft)
		c := tsChar(tc.side, 50, tsSkill{tc.prof, tc.skill, 300})
		var g *paths.Reagent
		for _, p := range paths.For(c, ds, craft, paths.Options{}).Paths {
			for i := range p.Reagents {
				if p.Reagents[i].Name == tc.reagent {
					g = &p.Reagents[i]
				}
			}
		}
		if g == nil {
			out = append(out, benchRow{fmt.Sprintf("%s for %s (%s)", tc.reagent, tc.craft, tc.side), "no reagent line", "the recipe's reagent", rsvVenSrc, "differ: no reagent line"})
			continue
		}
		if g.Offer == nil {
			out = append(out, benchRow{fmt.Sprintf("%s for %s (%s)", tc.reagent, tc.craft, tc.side), g.How, "no vendor sells it", rsvVenSrc, resultIf(true, "")})
			continue
		}
		each := strings.Contains(g.How, "each")
		ok := each == (g.Need > 1) && strings.Contains(g.How, g.Offer.Price)
		out = append(out, benchRow{fmt.Sprintf("%s for %s (%s): %d needed", tc.reagent, tc.craft, tc.side, g.Need), g.How, fmt.Sprintf("price %s%s", g.Offer.Price, map[bool]string{true: " each", false: ""}[g.Need > 1]), rsvVenSrc,
			resultIf(ok, "'each' said for one unit or missing for several, or the price absent from the line")})
	}
	finish(t, "advice-vendor-price-lines", "Offline vendor prices: the reagent line states the unit price", out)
}

// ---- the Forever guides' reagent counts against the dataset ----

type rsvGuide struct {
	Professions []struct {
		Profession string `json:"profession"`
		Steps      []struct {
			From, To int
			Recipe   string
			Crafts   int
			Reagents []struct {
				Item string
				Per  int
			}
		} `json:"steps"`
	} `json:"professions"`
}

// TestOfflineBenchmarkReagentSpecVendorGuideCounts: the reagents per craft that the wow-professions Forever guide records for its longest
// skill-up step of each profession are the dataset's recipe_reagents for that recipe, and the advisor's craft answer for the item lists
// them; the advisor reads the dataset, so a guide step the dataset's reagent rows differ from is a data difference.
func TestOfflineBenchmarkReagentSpecVendorGuideCounts(t *testing.T) {
	ds := consVendors{tsStore()}
	raw, err := os.ReadFile("../professions/testdata/forever_guides.json")
	if err != nil {
		t.Fatal(err)
	}
	var g rsvGuide
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	var out []benchRow
	for _, pr := range g.Professions {
		best := -1
		for i, st := range pr.Steps {
			if len(st.Reagents) > 0 && (best < 0 || st.Crafts > pr.Steps[best].Crafts) {
				best = i
			}
		}
		if best < 0 {
			continue
		}
		st := pr.Steps[best]
		var want []string
		for _, r := range st.Reagents {
			want = append(want, fmt.Sprintf("%d %s", max(r.Per, 1), r.Item))
		}
		sort.Strings(want)
		label := fmt.Sprintf("%s %d-%d: %s (%d crafts)", pr.Profession, st.From, st.To, st.Recipe, st.Crafts)
		src := "wow-professions.com Forever " + pr.Profession + " leveling guide; " + rsvMatSrc
		rows, _ := ds.Filter("recipes", store.Range{Column: "name", Min: st.Recipe, Max: st.Recipe})
		var spell int64
		for _, r := range rows {
			if strings.EqualFold(text(r["skill_line_name"]), pr.Profession) && (spell == 0 || num(r["spell_id"]) < spell) {
				spell = num(r["spell_id"])
			}
		}
		if spell == 0 {
			out = append(out, benchRow{label, "no recipe of that name", strings.Join(want, ", "), src, "differ (data): the snapshot holds no recipe of that name"})
			continue
		}
		got := ccMaterials(t, ds, spell)
		// the recorded guide leaves out the vial a potion is bottled in, which the dataset's recipe holds
		noVial := func(l []string) string {
			var k []string
			for _, e := range l {
				if !strings.Contains(e, "Vial") {
					k = append(k, e)
				}
			}
			return strings.Join(k, ", ")
		}
		res := resultIf(noVial(got) == noVial(want), "the dataset's reagents differ from the guide's per-craft reagents")
		if strings.HasPrefix(res, "differ") {
			res = "differ (data): the dataset's recipe_reagents differ from the guide's reagents"
		}
		out = append(out, benchRow{label, strings.Join(got, ", "), strings.Join(want, ", "), src, res})
	}
	finish(t, "advice-reagent-guide-counts", "Offline crafting reagents: the Forever guide's per-craft reagents against the dataset", out)
}
