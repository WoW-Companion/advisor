package paths_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline item binding, vendor price, stack size and item level benchmark: what the advisor puts in front of the model when a player asks how an item binds and whether it
// can be traded, what a vendor pays for it or charges for it, how many fit in a stack, and its item level and required level, beside the dataset's item rows, with no network.
// Each question links the item the way the game does ([Name]) or names none. The expected values are read from testdata/usability_snapshot (items: item_level, required_level,
// bonding, class_id, sell_price, buy_price; vendor_sources) at run time, so a case compares the advisor's line with the row, not with a number typed here. The dataset holds no
// stack size, no unique flag, no buyback or reputation-discount rule, so those cases check that the advisor says so and gives none from memory. A null price in the dataset is
// a data difference, marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	irBindSrc  = "dataset items (bonding 0 none, 1 Bind on Pickup, 2 Bind on Equip, 3 Bind on Use, 4 quest; class_id 12 quest); game: item tooltip binding"
	irSellSrc  = "dataset items (sell_price copper; null when the client stores zero); game: the vendor sell price on the tooltip"
	irBuySrc   = "dataset items (buy_price copper), vendor_sources (the vendors that list the item); game: the vendor buy price"
	irLevelSrc = "dataset items (item_level, required_level); game: the item level and 'Requires Level' lines of the tooltip"
	irNoneSrc  = "the dataset has no stack size, unique flag, buyback or vendor discount column"
)

// irItems is the rows a case reads from, by name.
func irRow(t *testing.T, name string) store.Row { return usabItem(t, name) }

// irKinds say which parts of the item's line a case checks: bind, sell, buy, ilvl, req.
type irCase struct {
	q     string
	items []string // the items the question links, by name
	kinds string   // "bind sell buy ilvl req"
	lit   string   // markers the facts must carry as written, "|" between (no-answer lines)
	src   string
}

// irExpect is what the dataset row says for one kind, as the markers the advisor's line must carry, and the plain reference for the table.
func irExpect(t *testing.T, ds store.DataStore, row store.Row, kind string) (marks []string, ref string, data bool) {
	t.Helper()
	switch kind {
	case "ilvl":
		return []string{fmt.Sprintf("item level %d", num(row["item_level"]))}, fmt.Sprintf("item level %d", num(row["item_level"])), false
	case "req":
		if r := num(row["required_level"]); r > 0 {
			return []string{fmt.Sprintf("requires level %d", r)}, fmt.Sprintf("requires level %d", r), false
		}
		return []string{"no required level listed"}, "no required level (0)", false
	case "bind":
		b := num(row["bonding"])
		if b == 0 && num(row["class_id"]) == 12 {
			b = 4
		}
		switch b {
		case 1:
			return []string{"Bind on Pickup", "cannot be traded, mailed or put on the Auction House"}, "Bind on Pickup: soulbound, no trade, mail or Auction House", false
		case 2:
			return []string{"Bind on Equip", "can be traded, mailed and put on the Auction House"}, "Bind on Equip: tradeable until worn", false
		case 3:
			return []string{"Bind on Use", "until it is used it can be traded"}, "Bind on Use: tradeable until used", false
		case 4:
			return []string{"quest item", "cannot be traded, mailed or put on the Auction House"}, "quest item: not tradeable", false
		}
		return []string{"binds to no one", "can be traded, mailed and put on the Auction House"}, "no binding: tradeable", false
	case "sell":
		p, ok := row["sell_price"].(int64)
		if !ok {
			if num(row["bonding"]) == 1 {
				return []string{"no vendor buys it"}, "sell_price null on a Bind on Pickup item: no vendor buys it", false
			}
			return []string{"sells to a vendor for"}, "a vendor sell price in the game; sell_price is null in the dataset", true
		}
		return []string{fmt.Sprintf("sells to a vendor for %s each (%d copper)", vendors.Money(p), p)}, fmt.Sprintf("sell %s (%d copper)", vendors.Money(p), p), false
	case "buy":
		p, ok := row["buy_price"].(int64)
		if !ok {
			return []string{"charges"}, "a vendor buy price in the game; buy_price is null in the dataset", true
		}
		marks = []string{fmt.Sprintf("charges %s (%d copper)", vendors.Money(p), p)}
		n := len(mbRows(t, ds, "vendor_sources", "item_id", num(row["id"])))
		if n == 0 {
			marks = append(marks, "lists no vendor that sells it")
			return marks, fmt.Sprintf("buy %s (%d copper); no vendor_sources row: no vendor known to sell it", vendors.Money(p), p), false
		}
		marks = append(marks, fmt.Sprintf("lists %d vendor", n))
		return marks, fmt.Sprintf("buy %s (%d copper); %d vendor_sources row(s)", vendors.Money(p), p, n), false
	}
	t.Fatalf("unknown kind %q", kind)
	return nil, "", false
}

var irSegment = regexp.MustCompile(`; `)

// irShow is the segments of an item line that carry a marker, so the table shows what answered.
func irShow(line string, marks []string) string {
	var keep []string
	for _, s := range irSegment.Split(line, -1) {
		for _, m := range marks {
			if strings.Contains(s, m) || strings.Contains(m, strings.TrimSpace(s)) && len(s) > 6 {
				keep = append(keep, s)
				break
			}
		}
	}
	if len(keep) == 0 {
		return "no matching line"
	}
	return strings.Join(keep, "; ")
}

func irRun(t *testing.T, area, title string, cases []irCase) {
	ds := usabStore()
	var out []benchRow
	for _, tc := range cases {
		facts := ask.ItemTooltipFacts(ds, tc.q)
		if l := ask.LimitFacts(tc.q); l != "" {
			facts += "\n" + l
		}
		var bad, shown, refs []string
		data := false
		for _, name := range tc.items {
			row := irRow(t, name)
			line := ""
			for _, l := range strings.Split(facts, "\n") {
				if strings.HasPrefix(l, "- "+name+":") {
					line = l
				}
			}
			for _, kind := range strings.Fields(tc.kinds) {
				marks, ref, isData := irExpect(t, ds, row, kind)
				refs = append(refs, name+": "+ref)
				missing := false
				for _, m := range marks {
					if !strings.Contains(line, m) {
						missing = true
						bad = append(bad, fmt.Sprintf("%s: no %q", name, m))
					}
				}
				if isData && !missing {
					isData = false // the advisor stated a price the dataset holds none of: not this case
				}
				if isData && missing {
					data = true
					bad = bad[:len(bad)-len(marks)]
				}
				if !missing {
					shown = append(shown, name+": "+irShow(line, marks))
				}
			}
		}
		if tc.lit != "" {
			for _, m := range strings.Split(tc.lit, "|") {
				if !strings.Contains(facts, m) {
					bad = append(bad, "no line "+m)
				} else {
					shown = append(shown, "the line "+m)
				}
			}
			refs = append(refs, "no row for it: say so, name none")
		}
		got := strings.Join(shown, " / ")
		res := resultIf(len(bad) == 0, strings.Join(bad, "; "))
		if len(bad) == 0 && data {
			res = "differ (data): the dataset holds no price for it, so none is given"
			got = "no price stated"
		}
		if len(bad) > 0 {
			got = "missing: " + strings.Join(bad, "; ")
		}
		out = append(out, benchRow{"\"" + tc.q + "\"", got, strings.Join(refs, " / "), tc.src, res})
	}
	finish(t, area, title, out)
}

const irStack = "Stack size: the game data holds no maximum stack size"

func TestOfflineBenchmarkItemRulesBinding(t *testing.T) {
	irRun(t, "item-rules-binding", "Offline item binding and tradeability", []irCase{
		{q: "Is [Robe of Power] bind on pickup?", items: []string{"Robe of Power"}, kinds: "bind", src: irBindSrc},
		{q: "Does [Heavy Mithril Shoulder] bind when equipped?", items: []string{"Heavy Mithril Shoulder"}, kinds: "bind", src: irBindSrc},
		{q: "Is [Deprecated Cat's Paw] bind on use?", items: []string{"Deprecated Cat's Paw"}, kinds: "bind", src: irBindSrc},
		{q: "Is [Ryedol's Lucky Pick] a quest item?", items: []string{"Ryedol's Lucky Pick"}, kinds: "bind", src: irBindSrc},
		{q: "Is [Torch of Retribution] soulbound?", items: []string{"Torch of Retribution"}, kinds: "bind", src: irBindSrc},
		{q: "Does [Copper Bar] bind to my character?", items: []string{"Copper Bar"}, kinds: "bind", src: irBindSrc},
		{q: "Is [Sageclaw] soulbound when I loot it?", items: []string{"Sageclaw"}, kinds: "bind", src: irBindSrc},
		{q: "Can I trade [Robe of Power] to a friend?", items: []string{"Robe of Power"}, kinds: "bind", src: irBindSrc},
		{q: "Can I send [Heavy Mithril Shoulder] to my alt by mail?", items: []string{"Heavy Mithril Shoulder"}, kinds: "bind", src: irBindSrc},
		{q: "Can I put [Mageweave Bag] on the Auction House?", items: []string{"Mageweave Bag"}, kinds: "bind", src: irBindSrc},
		{q: "Is [Red Power Crystal] tradeable?", items: []string{"Red Power Crystal"}, kinds: "bind", src: irBindSrc},
		{q: "Can I still sell [Heavy Mithril Shoulder] to another player after I wear it?", items: []string{"Heavy Mithril Shoulder"}, kinds: "bind", src: irBindSrc},
	})
}

func TestOfflineBenchmarkItemRulesVendorPrices(t *testing.T) {
	irRun(t, "item-rules-vendor-price", "Offline vendor sell and buy prices", []irCase{
		{q: "How much does a vendor pay for [Heavy Mithril Shoulder]?", items: []string{"Heavy Mithril Shoulder"}, kinds: "sell", src: irSellSrc},
		{q: "What does [Thick Cloth Vest] sell for?", items: []string{"Thick Cloth Vest"}, kinds: "sell", src: irSellSrc},
		{q: "How much gold will I get for vendoring [Mageweave Bag]?", items: []string{"Mageweave Bag"}, kinds: "sell", src: irSellSrc},
		{q: "What is the vendor sell price of [Sageclaw]?", items: []string{"Sageclaw"}, kinds: "sell", src: irSellSrc},
		{q: "Can I sell [Shen'dorei Magister's Cloak] to a vendor?", items: []string{"Shen'dorei Magister's Cloak"}, kinds: "sell", src: irSellSrc},
		{q: "Will a vendor take [Razor Arrow]?", items: []string{"Razor Arrow"}, kinds: "sell", src: irSellSrc},
		{q: "How much does a vendor charge for [Linen Bag]?", items: []string{"Linen Bag"}, kinds: "buy", src: irBuySrc},
		{q: "At what price can I buy [Mageweave Bag] from a vendor?", items: []string{"Mageweave Bag"}, kinds: "buy", src: irBuySrc},
		{q: "What does [Copper Bar] cost at the vendor?", items: []string{"Copper Bar"}, kinds: "buy", src: irBuySrc},
		{q: "How much is [Razor Arrow] to buy from a vendor?", items: []string{"Razor Arrow"}, kinds: "buy", src: irBuySrc},
		{q: "What is the buy price of [Thick Cloth Vest]?", items: []string{"Thick Cloth Vest"}, kinds: "buy", src: irBuySrc},
		{q: "How much would [Robe of Power] cost from a vendor?", items: []string{"Robe of Power"}, kinds: "buy", src: irBuySrc},
		{q: "How much do [Linen Bag] and [Mageweave Bag] cost?", items: []string{"Linen Bag", "Mageweave Bag"}, kinds: "buy", src: irBuySrc},
		{q: "Which pays more at a vendor, [Linen Bag] or [Mageweave Bag]?", items: []string{"Linen Bag", "Mageweave Bag"}, kinds: "sell", src: irSellSrc},
		{q: "What is the buy price and the sell price of [Copper Bar]?", items: []string{"Copper Bar"}, kinds: "buy sell", src: irBuySrc},
	})
}

func TestOfflineBenchmarkItemRulesLevels(t *testing.T) {
	irRun(t, "item-rules-levels", "Offline item level and required level", []irCase{
		{q: "What is the item level of [Sageclaw]?", items: []string{"Sageclaw"}, kinds: "ilvl req", src: irLevelSrc},
		{q: "What's the ilvl of [Heavy Mithril Shoulder]?", items: []string{"Heavy Mithril Shoulder"}, kinds: "ilvl", src: irLevelSrc},
		{q: "What level do I need to equip [Robe of Power]?", items: []string{"Robe of Power"}, kinds: "req", src: irLevelSrc},
		{q: "Which has the higher item level, [Linen Bag] or [Mageweave Bag]?", items: []string{"Linen Bag", "Mageweave Bag"}, kinds: "ilvl", src: irLevelSrc},
		{q: "What is the required level of [Copper Bar]?", items: []string{"Copper Bar"}, kinds: "req", src: irLevelSrc},
		{q: "At what level can I use [Deprecated Cat's Paw]?", items: []string{"Deprecated Cat's Paw"}, kinds: "req", src: irLevelSrc},
		{q: "Can a level 30 wear [Robe of Power]?", items: []string{"Robe of Power"}, kinds: "req", src: irLevelSrc},
		{q: "What are the item level and required level of [Gloves of Spell Mastery]?", items: []string{"Gloves of Spell Mastery"}, kinds: "ilvl req", src: irLevelSrc},
		{q: "Is [Don Rodrigo's Band] bind on equip, and what level does it need?", items: []string{"Don Rodrigo's Band"}, kinds: "bind req", src: irLevelSrc},
	})
}

func TestOfflineBenchmarkItemRulesStackAndVendorRules(t *testing.T) {
	irRun(t, "item-rules-stack", "Offline stack size and vendor rules with no row", []irCase{
		{q: "What is the stack size of [Copper Bar]?", items: []string{"Copper Bar"}, kinds: "bind", lit: irStack + "|stack size and any unique limit: not in the game data", src: irNoneSrc},
		{q: "Is [Copper Bar] stackable?", lit: irStack, src: irNoneSrc},
		{q: "How many [Copper Bar] can I put in one bag slot?", lit: irStack, src: irNoneSrc},
		{q: "How many Linen Cloth go in one stack?", lit: irStack, src: irNoneSrc},
		{q: "How high does Runecloth stack?", lit: irStack, src: irNoneSrc},
		{q: "What is the largest stack of arrows I can carry?", lit: irStack, src: irNoneSrc},
		{q: "Do healing potions stack to 20?", lit: irStack, src: irNoneSrc},
		{q: "Can I have two of [Don Rodrigo's Band]?", lit: "Unique items:", src: irNoneSrc},
		{q: "Can I buy back an item I sold to a vendor?", lit: "Vendor rules:", src: irNoneSrc},
		{q: "Does the vendor price change with reputation?", lit: "Vendor rules:", src: irNoneSrc},
		{q: "Is the buy price the same at every vendor?", lit: "Vendor rules:", src: irNoneSrc},
		{q: "Does a vendor restock the items it sells?", lit: "Vendor rules:", src: irNoneSrc},
	})
}
