package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/names"
)

// The offline honor rank and battleground reward, repair cost, vendor and Auction House price, rare and elite spawn, and inn and rested area recheck: what the advisor puts in front of the model when a player
// asks, in wordings the earlier benchmarks did not use, beside the dataset's rows (items sell and buy price, npcs, loot_sources) and the values the Forever class and wow-professions guides and the game give (no
// browser was used). The dataset holds no honor, rank, repair, Auction House, spawn, inn or rested rule, so a question it cannot answer checks that the advisor says so, names nothing from memory and lets the
// model read a guide page: the difference is the dataset's, marked "(data)". A vendor price is compared with the item row's own sell and buy price. A row marked "before" gave the model a wrong line, no line or no
// price before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	hvHonorSrc   = "dataset: no honor, rank, rank requirement, title, battleground reward or honor vendor; game: the Forever PvP guides (14 ranks, a rank needs weekly honor standing, marks and honor buy the rewards)"
	hvRepairSrc  = "dataset: no durability, repair cost or rate, repair vendor row; game: the Forever guides (a repair bill scales with item level and quality, a vendor or an anvil repairs, reputation discounts it)"
	hvPriceSrc   = "dataset items (sell_price, buy_price in copper, bonding); game: the item's tooltip"
	hvAuctionSrc = "dataset: no Auction House price, deposit, cut or listing rule; game: the Forever wow-professions guides (a 5% cut, a deposit by vendor value and time, 12, 24 or 48 hour listings)"
	hvRareSrc    = "dataset npcs (classification, zone_id null for every creature of the drops snapshot), loot_sources (drops, kills); game: the Forever dungeon and zone guides (a rare's zone, level, respawn)"
	hvInnSrc     = "dataset: no innkeeper, inn or rested rule; the player's QuestieDB holds each innkeeper's place (find_vendor); game: the Forever leveling guides (rested XP builds at an inn or in a capital)"
	hvQuietSrc   = "no such question: the line must not be added"

	hvHonorMark  = "Honor and PvP ranks:"
	hvBGMark     = "Battlegrounds:"
	hvRepairMark = "Repair and durability:"
	hvFeesMark   = "Gold and fees:"
	hvAHMark     = "Auction House:"
	hvGoldMark   = "Gold making:"
	hvVendorMark = "Vendor rules:"
	hvRareMark   = "Rare spawns and named elites:"
	hvRestedMark = "Rested XP:"
	hvCityMark   = "Capital city services:"
	hvFindVendor = "call find_vendor"
	hvTipMark    = "Item tooltips (from the item rows"
)

// hvFacts is every facts line the advisor adds for a question of these areas that names no item, for a level 60 Horde character, in the order the ask path adds them.
func hvFacts(q string, c character.Character) string {
	return hvJoin(ask.StandingFacts(c, q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.HearthstoneFacts(c, q, 0), ask.CreatureFacts(rdStore(), q), ask.PlaceMissFacts(rzStoreOnce(), nil, q))
}

// hvPriceFacts adds the lines of the items a question names (the tooltip and the crafting uses), which scan the item names and cost most of the time of a row.
func hvPriceFacts(q string, c character.Character) string {
	ds := rzStoreOnce()
	return hvJoin(ask.ItemTooltipFacts(ds, q), ask.MaterialUseFacts(ds, q), hvFacts(q, c))
}

func hvJoin(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

func hvRun(t *testing.T, area, title string, cases []fqCase) {
	hvRunWith(t, area, title, cases, hvFacts)
}

func hvRunWith(t *testing.T, area, title string, cases []fqCase, facts func(string, character.Character) string) {
	t.Helper()
	for i := range cases {
		if cases[i].level == 0 {
			cases[i].level = 60
		}
	}
	fqRunWith(t, area, title, cases, facts)
}

// hvHonorCases: the honor a rank asks and a battleground gives are not in the data: the honor and battleground lines say so and name no figure.
func hvHonorRewardRankAsksCases() (string, string, []fqCase) {
	h := func(q string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: append([]string{hvHonorMark}, want...), guide: true, src: hvHonorSrc, ref: "dataset: no honor or rank row", before: before, data: "game: the honor, rank or reward is not in the dataset"}
	}
	return "honor-rank-reward-asks", "Offline honor rank and battleground reward asks", []fqCase{
		h("How many honor points does it take to reach rank 8?", false),
		h("What rank is a Knight-Captain?", false),
		h("What is the highest PvP rank in classic?", false),
		h("How much honor does an honorable kill give?", false),
		h("How much honor for killing a rank 14 player?", false),
		h("What is the cheapest honor reward for a level 60?", false),
		h("Where do I buy my PvP gear at Horde honor vendors?", false),
		{q: "What does the Warsong Gulch quartermaster sell?", want: []string{hvBGMark}, guide: true, src: hvHonorSrc, ref: "dataset: no battleground vendor stock", data: "game: a battleground vendor's stock is not in the dataset"},
		{q: "How many battleground marks do I need for the rank reward?", want: []string{hvBGMark}, guide: true, src: hvHonorSrc, ref: "dataset: no battleground mark or reward row", data: "game: the marks a reward asks are not in the dataset"},
		{q: "How much honor does a battleground win give?", want: []string{hvBGMark, hvHonorMark}, guide: true, src: hvHonorSrc, ref: "dataset: no honor or battleground reward row", data: "game: the honor of a win is not in the dataset"},
	}
}

// TestOfflineBenchmarkRepairCostAsks: the repair bill, the price per piece and who repairs are not in the data: the advisor says so, names no figure, and for where a repair vendor stands points to find_vendor.
func hvRepairCostAsksCases() (string, string, []fqCase) {
	r := func(q, mark string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: append([]string{mark}, want...), guide: true, src: hvRepairSrc, ref: "dataset: no repair cost, rate or discount", before: before, data: "game: the repair price is not in the dataset"}
	}
	return "repair-cost-asks", "Offline repair cost and repair vendor asks", []fqCase{
		r("What is the cost to repair my gear at a vendor?", hvFeesMark, false),
		r("Why is my repair bill so high?", hvFeesMark, false),
		r("How much do I pay the vendor to repair a full set of gear?", hvFeesMark, false),
		r("Does repairing in a city cost more?", hvFeesMark, false),
		r("Is the repair cost based on item level?", hvFeesMark, false),
		r("Does repair cost less with a good reputation?", hvFeesMark, false),
		r("Where is the nearest repair vendor in Orgrimmar?", hvRepairMark, false, hvFindVendor),
		r("Can I repair in a dungeon?", hvRepairMark, false),
		r("Are repairs free in battlegrounds?", hvRepairMark, false),
	}
}

// hvPrice is an item's sell or buy price asked in plain words: the facts carry the item row's own price in copper, as for a linked item.
type hvPrice struct {
	q, item string
	sell    bool // the question asks what a vendor pays; else what a vendor charges
	before  bool
}

var hvPrices = []hvPrice{
	{"How much does Linen Cloth sell for to a vendor?", "Linen Cloth", true, true},
	{"What does a vendor pay for Runecloth?", "Runecloth", true, true},
	{"What's the vendor sell price of a Wool Cloth?", "Wool Cloth", true, true},
	{"What is the vendor price of Heavy Leather?", "Heavy Leather", true, true},
	{"How much does the Mageweave Cloth sell for?", "Mageweave Cloth", true, true},
	{"How much does the Heavy Mithril Shoulder sell for?", "Heavy Mithril Shoulder", true, true},
	{"How much does it cost to buy a Thorium Bar from a vendor?", "Thorium Bar", false, true},
	{"How much does a Runecloth Bag cost?", "Runecloth Bag", false, false},
	{"What does a vendor charge for Light Leather?", "Light Leather", false, true},
	{"How much is [Silk Cloth] worth to a vendor?", "Silk Cloth", true, false},
}

func hvPriceRun(t *testing.T, n int) {
	t.Helper()
	ds := rzStoreOnce()
	var out []benchRow
	for _, tc := range hvPrices[n*2 : n*2+2] {
		hits, _, err := names.Find(ds, names.Items, tc.item, 1)
		if err != nil || len(hits) != 1 {
			t.Fatalf("item %q: %v %v", tc.item, hits, err)
		}
		row, err := ds.Get("items", hits[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		sell, buy := num(row["sell_price"]), num(row["buy_price"])
		want, label := sell, "sell"
		if !tc.sell {
			want, label = buy, "buy"
		}
		facts := hvPriceFacts(tc.q, character.Character{Name: "Benchtest", Faction: "Horde", Class: "WARRIOR", Level: ptr(60)})
		need := fmt.Sprintf("(%d copper)", want)
		bad := ""
		if !strings.Contains(facts, hvTipMark) || !strings.Contains(facts, "- "+tc.item+":") {
			bad = "no price line for the item"
		} else if !strings.Contains(facts, need) {
			bad = "the line does not carry the row's " + label + " price " + need
		}
		got := firstLine(facts)
		if strings.Contains(facts, "- "+tc.item+":") {
			got = ptxAround(facts, "- "+tc.item+":")
		}
		out = append(out, prRow(tc.q, got, fmt.Sprintf("dataset items %s: sell %d copper, buy %d copper (%s price asked)", tc.item, sell, buy, label), hvPriceSrc, tc.before, bad))
	}
	finish(t, "vendor-price-plain-words", "Offline vendor price of an item named in plain words", out)
}

func TestOfflineBenchmarkVendorPricePlainWordsA(t *testing.T) { hvPriceRun(t, 0) }
func TestOfflineBenchmarkVendorPricePlainWordsB(t *testing.T) { hvPriceRun(t, 1) }
func TestOfflineBenchmarkVendorPricePlainWordsC(t *testing.T) { hvPriceRun(t, 2) }
func TestOfflineBenchmarkVendorPricePlainWordsD(t *testing.T) { hvPriceRun(t, 3) }
func TestOfflineBenchmarkVendorPricePlainWordsE(t *testing.T) { hvPriceRun(t, 4) }

func ptr(n int) *int { return &n }

// TestOfflineBenchmarkRepairCostNoCraftLine: a repair price asked of an anvil is no crafting question.
func TestOfflineBenchmarkRepairCostNoCraftLine(t *testing.T) {
	hvRunWith(t, "repair-cost-no-craft-line", "Offline repair cost: no crafting line of the anvil", []fqCase{
		{q: "How much does an anvil repair cost for a level 60 warrior?", want: []string{hvFeesMark}, not: []string{"Crafting uses"}, guide: true, before: true, src: hvRepairSrc, ref: "a repair question: no crafting line of the anvil item", data: "game: the repair price is not in the dataset"},
	}, hvPriceFacts)
}

// hvControls: a price asked of no item, a craft's cost, a level or a recipe skill asked of an item named in plain words adds no tooltip line.
func hvControls() []fqCase {
	no := func(q, ref string) fqCase {
		return fqCase{q: q, not: []string{hvTipMark}, src: hvQuietSrc, ref: ref, guide: ask.GuideLookup(q)}
	}
	return []fqCase{
		no("How much does it cost to make Heavy Leather?", "a craft cost question: the crafting line, no tooltip"),
		no("What level do I need to use Wool Cloth?", "a level question of a material: no price line"),
		no("How much does a Mage cost to level?", "no item named"),
		no("What is the price of a hearthstone?", "the Hearthstone has no item row of its own"),
	}
}

func TestOfflineBenchmarkPriceControlsA(t *testing.T) {
	hvRunWith(t, "vendor-price-controls", "Offline vendor price: questions that add no item price line", hvControls()[:2], hvPriceFacts)
}
func TestOfflineBenchmarkPriceControlsB(t *testing.T) {
	hvRunWith(t, "vendor-price-controls", "Offline vendor price: questions that add no item price line", hvControls()[2:], hvPriceFacts)
}

// TestOfflineBenchmarkAuctionHouseAsks: the Auction House's prices, cut, deposit and listing rules are not in the data: the advisor says so and names no price or percentage, and a vendor or Auction House choice
// is answered from the vendor price the row holds.
func hvAuctionHouseAsksCases() (string, string, []fqCase) {
	a := func(q string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: append([]string{hvAHMark}, want...), guide: true, src: hvAuctionSrc, ref: "dataset: no Auction House rule or price", before: before, data: "game: the Auction House's rule or price is not in the dataset"}
	}
	return "auction-house-asks", "Offline Auction House asks", []fqCase{
		a("How much gold does the auction house take when I sell something?", false),
		a("What is the auction deposit for a stack of Silk Cloth?", false),
		a("What is Black Lotus worth on the auction house?", false),
		a("How long can I list an item on the auction house?", false),
		a("How many times can I list on the AH at once?", false),
		a("What is the cut the AH takes?", false),
		a("Is it worth selling Wool Cloth to a vendor rather than the AH?", false, hvGoldMark),
		{q: "Can I buy back an item I sold to a vendor?", want: []string{hvVendorMark}, guide: true, src: hvAuctionSrc, ref: "dataset: no buyback rule", data: "game: the buyback rule is not in the dataset"},
	}
}

// TestOfflineBenchmarkRareEliteNamedAsks: a named creature or a rare asked in new wordings gets the line that the data marks no rare and holds no spawn, and a creature the drops data names has its row.
func hvRareEliteNamedAsksCases() (string, string, []fqCase) {
	r := func(q string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: append([]string{hvRareMark}, want...), guide: true, src: hvRareSrc, ref: "dataset: no rare, spawn point or respawn", before: before, data: "game: the creature's zone, level or respawn is not in the dataset"}
	}
	return "rare-elite-named-asks", "Offline rare and elite spawn asks", []fqCase{
		r("Where does the rare elite Lord Roccor spawn?", false),
		r("How long is the respawn of Mushgog?", false),
		r("Do I need a group to kill the elite Mor'Ladim?", false),
		r("Where do rare mobs spawn in Duskwood?", false),
		r("How often do rare elites respawn?", false),
		r("Is Lord Roccor a rare?", false),
		r("Which Hillsbrad elite do I need a group for?", false),
		r("Where does the elite Razorfen Battleguard stand in the Razorfen Downs?", false, "Razorfen Battleguard"),
		r("What does the rare Razorfen Thornweaver drop?", false, "Razorfen Thornweaver"),
		{q: "How much does a rare elite drop?", want: []string{hvRareMark}, not: []string{hvVendorMark}, guide: true, before: true, src: hvRareSrc, ref: "a rare's drop: no vendor line", data: "game: the rare's drops are not in the dataset"},
	}
}

// TestOfflineBenchmarkInnRestedAsks: where an inn stands is the QuestieDB's (find_vendor); the rested rules are not in the data.
func hvInnRestedAsksCases() (string, string, []fqCase) {
	in := func(q string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: append([]string{hvCityMark, hvFindVendor}, want...), guide: true, src: hvInnSrc, ref: "dataset: no innkeeper row; find_vendor reads the QuestieDB", before: before}
	}
	rs := func(q string, before bool) fqCase {
		return fqCase{q: q, want: []string{hvRestedMark}, guide: true, src: hvInnSrc, ref: "dataset: no rested XP rule", before: before, data: "game: the rested XP rate, cap and places are not in the dataset"}
	}
	return "inn-rested-asks", "Offline inn and rested area asks", []fqCase{
		in("Where is the closest inn to Ratchet?", false),
		in("Where is the innkeeper in Darkshire?", false),
		in("Where is the innkeeper in Orgrimmar?", false),
		in("Which inns are in the Barrens?", false),
		in("Which inn is in Stranglethorn Vale?", false),
		rs("Where do I get rested XP fastest?", false),
		rs("How much rested XP do I get from sleeping in an inn?", false),
		rs("Does rested XP build in a capital city?", false),
		rs("Do I get rested XP offline outside an inn?", false),
		rs("Does a tavern give me rested experience?", false),
		rs("Does Booty Bay's inn give rested XP?", false),
		{q: "Can I set my hearthstone to any inn?", want: []string{"Hearthstone:"}, guide: true, src: hvInnSrc, ref: "dataset: no hearthstone rule; the hearthstone line says so", data: "game: which inns bind is not in the dataset"},
	}
}

func hvHonorRewardRankAsksPart(t *testing.T, half int) {
	t.Helper()
	area, title, cases := hvHonorRewardRankAsksCases()
	m := (len(cases) + 1) / 2
	if half == 0 {
		cases = cases[:m]
	} else {
		cases = cases[m:]
	}
	hvRun(t, area, title, cases)
}

func TestOfflineBenchmarkHonorRewardRankAsksA(t *testing.T) { hvHonorRewardRankAsksPart(t, 0) }
func TestOfflineBenchmarkHonorRewardRankAsksB(t *testing.T) { hvHonorRewardRankAsksPart(t, 1) }

func hvRepairCostAsksPart(t *testing.T, half int) {
	t.Helper()
	area, title, cases := hvRepairCostAsksCases()
	m := (len(cases) + 1) / 2
	if half == 0 {
		cases = cases[:m]
	} else {
		cases = cases[m:]
	}
	hvRun(t, area, title, cases)
}

func TestOfflineBenchmarkRepairCostAsksA(t *testing.T) { hvRepairCostAsksPart(t, 0) }
func TestOfflineBenchmarkRepairCostAsksB(t *testing.T) { hvRepairCostAsksPart(t, 1) }

func hvAuctionHouseAsksPart(t *testing.T, half int) {
	t.Helper()
	area, title, cases := hvAuctionHouseAsksCases()
	m := (len(cases) + 1) / 2
	if half == 0 {
		cases = cases[:m]
	} else {
		cases = cases[m:]
	}
	hvRun(t, area, title, cases)
}

func TestOfflineBenchmarkAuctionHouseAsksA(t *testing.T) { hvAuctionHouseAsksPart(t, 0) }
func TestOfflineBenchmarkAuctionHouseAsksB(t *testing.T) { hvAuctionHouseAsksPart(t, 1) }

func hvRareEliteNamedAsksPart(t *testing.T, half int) {
	t.Helper()
	area, title, cases := hvRareEliteNamedAsksCases()
	m := (len(cases) + 1) / 2
	if half == 0 {
		cases = cases[:m]
	} else {
		cases = cases[m:]
	}
	hvRun(t, area, title, cases)
}

func TestOfflineBenchmarkRareEliteNamedAsksA(t *testing.T) { hvRareEliteNamedAsksPart(t, 0) }
func TestOfflineBenchmarkRareEliteNamedAsksB(t *testing.T) { hvRareEliteNamedAsksPart(t, 1) }

func hvInnRestedAsksPart(t *testing.T, half int) {
	t.Helper()
	area, title, cases := hvInnRestedAsksCases()
	m := (len(cases) + 1) / 2
	if half == 0 {
		cases = cases[:m]
	} else {
		cases = cases[m:]
	}
	hvRun(t, area, title, cases)
}

func TestOfflineBenchmarkInnRestedAsksA(t *testing.T) { hvInnRestedAsksPart(t, 0) }
func TestOfflineBenchmarkInnRestedAsksB(t *testing.T) { hvInnRestedAsksPart(t, 1) }
