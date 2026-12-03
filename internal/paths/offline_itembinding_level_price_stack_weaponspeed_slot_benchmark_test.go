package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline item binding, required level, vendor price, stack size, weapon speed and equippable slot recheck: what the advisor puts in front of the model when a player asks how an item binds, what level it needs
// beside its item level, what a vendor pays or charges, how many fit in a stack or a bag, how fast a weapon swings and what it does per second, and which slot a piece is worn in, beside the dataset's item rows
// (items: item_level, required_level, bonding, sell_price, buy_price, slot, speed_ms, dmg_min, dmg_max; read at run time, so a case compares the advisor's line with the row and not with a number typed here) and
// the game's rules from the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite (no browser was used). The dataset holds no stack size, no bag size and no unique flag, and a weapon's damage
// and speed are computed from the item level tables rather than read off the tooltip: a case that needs one of those is a data finding, marked "(data)". A row marked "before" gave the model no line, a wrong
// line or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ibBindSrc   = "dataset items.bonding (1 Bind on Pickup, 2 Bind on Equip, 3 Bind on Use); game: the item tooltip's binding line and the trade rules the Warcraft Wiki gives for each"
	ibLevelSrc  = "dataset items.item_level and items.required_level; game: the item level and 'Requires Level' lines of the tooltip (only the required level limits who may equip an item)"
	ibPriceSrc  = "dataset items.sell_price and buy_price (copper); game: the vendor sell and buy prices of the tooltip"
	ibVendorSrc = "game: a vendor's sell value is one fixed price per item, set by the item and not by its quality or condition; dataset items.sell_price (one per item), no rule by quality"
	ibStackSrc  = "game: the maximum stack of an item (Warcraft Wiki and the Forever guides' material pages); dataset: no stack size column"
	ibBagSrc    = "game: the slots of a bag and the price of a bank slot (Warcraft Wiki bag and bank pages); dataset: no bag or bank size"
	ibWeaponSrc = "dataset items.dmg_min, dmg_max, speed_ms (computed from the item level tables); DPS = (dmg_min + dmg_max) / 2 / (speed_ms / 1000); game: the weapon speed and damage range of the tooltip"
	ibKindSrc   = "game: weapon speed by weapon kind (daggers fast, staves and two-hand weapons slow: Warcraft Wiki weapon pages); dataset items.speed_ms per weapon, no summary by kind"
	ibSlotSrc   = "dataset items.slot (the game's inventory type); game: the slot a piece is worn in (Warcraft Wiki inventory types)"
	ibLevelRule = "game: the required level against the item level (Warcraft Wiki: an item needs its required level to be equipped, its item level is only a rating)"

	ibStack  = "Stack size: the game data holds no maximum stack size"
	ibBag    = "Bag and bank size:"
	ibBind   = "Item binding:"
	ibWeapon = "Weapon damage and speed:"
	ibVendor = "Vendor rules:"
	ibLvl    = "Item level and required level:"
)

// ibCase is one question: the items it links (read from the dataset), the kinds of value checked on each, the lines the facts must carry as written ("|" between), and whether a guide page may be read.
type ibCase struct {
	q      string
	items  []string
	kinds  string // bind sell buy ilvl req (irExpect), speed dps dmg noweapon slot
	lit    string
	guide  int // 1: a guide page may be read, -1: not, 0: not checked
	src    string
	game   string
	data   string // set when the dataset lacks or gets wrong the value the game gives
	before bool
}

// ibSlotWords are the words the slot line carries for each inventory type of the dataset, from the game's inventory type names.
var ibSlotWords = map[int64]string{1: "head slot", 3: "shoulder slot", 5: "chest slot", 6: "waist slot", 7: "legs slot", 8: "feet slot", 9: "wrist slot", 10: "hands slot", 11: "finger slot",
	12: "trinket slot", 13: "one-hand weapon", 14: "shield", 15: "ranged slot", 16: "back slot", 17: "two-hand weapon", 18: "bag", 19: "tabard slot", 20: "chest slot", 21: "main hand weapon",
	22: "off hand weapon", 23: "held in off hand", 25: "ranged slot", 26: "ranged slot", 28: "relic", 4: "shirt slot"}

// ibMarks are the markers an item's lines must carry for one kind, and the plain reference.
func ibMarks(t *testing.T, ds store.DataStore, row store.Row, kind string) ([]string, string, bool) {
	t.Helper()
	lo, hi, ms := num(row["dmg_min"]), num(row["dmg_max"]), num(row["speed_ms"])
	switch kind {
	case "speed":
		return []string{fmt.Sprintf("speed %.2f seconds", float64(ms)/1000)}, fmt.Sprintf("speed %.2f seconds", float64(ms)/1000), false
	case "dps":
		d := float64(lo+hi) / 2 / (float64(ms) / 1000)
		return []string{fmt.Sprintf("%.1f damage per second", d)}, fmt.Sprintf("%.1f damage per second", d), false
	case "dmg":
		return []string{fmt.Sprintf("damage %d to %d", lo, hi)}, fmt.Sprintf("damage %d to %d", lo, hi), false
	case "noweapon":
		return []string{"holds no damage range or speed"}, "not a weapon: no speed, no damage per second", false
	case "slot":
		w, ok := ibSlotWords[num(row["slot"])]
		if !ok {
			t.Fatalf("slot %d: no words", num(row["slot"]))
		}
		return []string{w}, fmt.Sprintf("slot %d: %s", num(row["slot"]), w), false
	}
	return irExpect(t, ds, row, kind)
}

// ibFacts is every facts line the advisor adds for an item rule, price, level, stack, weapon or slot question, in the order the ask path adds them.
func ibFacts(q string) string {
	ds := usabStore()
	var out []string
	for _, f := range []string{ask.ItemTooltipFacts(ds, q), ask.ItemSlotFacts(ds, q), ask.LimitFacts(q), ask.ItemFitFacts(ds, q), ask.StatFacts(ds, q)} {
		if f != "" {
			out = append(out, f)
		}
	}
	return strings.Join(out, "\n")
}

func ibRun(t *testing.T, area, title string, cases []ibCase) {
	t.Helper()
	ds := usabStore()
	var out []benchRow
	for _, tc := range cases {
		facts := ibFacts(tc.q)
		var bad, shown, refs []string
		dataGap := false
		for _, name := range tc.items {
			row := irRow(t, name)
			var lines []string
			for _, l := range strings.Split(facts, "\n") {
				if strings.HasPrefix(l, "- "+name+":") {
					lines = append(lines, l)
				}
			}
			line := strings.Join(lines, "\n")
			for _, kind := range strings.Fields(tc.kinds) {
				marks, ref, isData := ibMarks(t, ds, row, kind)
				refs = append(refs, name+": "+ref)
				missing := false
				for _, m := range marks {
					if !strings.Contains(line, m) {
						missing = true
						bad = append(bad, fmt.Sprintf("%s: no %q", name, m))
					}
				}
				switch {
				case isData && missing:
					dataGap = true
					bad = bad[:len(bad)-len(marks)]
				case !missing:
					shown = append(shown, name+": "+irShow(line, marks))
				}
			}
		}
		for _, m := range strings.Split(tc.lit, "|") {
			if m == "" {
				continue
			}
			if !strings.Contains(facts, m) {
				bad = append(bad, "no line "+m)
			} else {
				shown = append(shown, ptxAround(facts, m))
			}
		}
		if g := ask.GuideLookup(tc.q); tc.guide == 1 && !g || tc.guide == -1 && g {
			bad = append(bad, fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1))
		}
		ref := strings.Join(refs, " / ")
		if tc.game != "" {
			ref = strings.TrimPrefix(tc.game+" / "+ref, " / ")
			ref = strings.TrimSuffix(ref, " / ")
		}
		got := strings.ReplaceAll(strings.Join(shown, " / "), "\n", " ")
		if got == "" {
			got = firstLine(facts)
			if got == "" {
				got = "no facts line"
			}
		}
		badText := strings.Join(bad, "; ")
		if badText == "" && (tc.data != "" || dataGap) {
			badText = tc.data + " (data)"
			if tc.data == "" {
				badText = "the dataset holds no price for it, so none is given (data)"
			}
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, badText))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkItemRuleBinding: how an item binds and whether it can be traded, given away, mailed or vendored, with the item linked or not.
func TestOfflineBenchmarkItemRuleBinding(t *testing.T) {
	ibRun(t, "itemrule-binding", "Offline item binding: how an item binds and who it may go to", []ibCase{
		{q: "Will [Knightly Longsword] bind to me if I loot it?", items: []string{"Knightly Longsword"}, kinds: "bind", src: ibBindSrc},
		{q: "Can I give [Robe of Power] to a guildmate?", items: []string{"Robe of Power"}, kinds: "bind", src: ibBindSrc, before: true},
		{q: "Can I send [Knightly Longsword] to a friend in the mail?", items: []string{"Knightly Longsword"}, kinds: "bind", src: ibBindSrc},
		{q: "Is [Heavy Mithril Shoulder] bound to me once I put it on?", items: []string{"Heavy Mithril Shoulder"}, kinds: "bind", src: ibBindSrc},
		{q: "Can I sell a soulbound item to a vendor?", lit: ibBind + "|only sold to a vendor", game: "a soulbound item can be sold to a vendor and nowhere else", src: ibBindSrc, before: true},
		{q: "Do green items bind when equipped?", lit: ibBind + "|read off its own row", game: "an item's binding is its own, not set by its quality", src: ibBindSrc, before: true},
		{q: "Which items are bind on pickup?", lit: ibBind, game: "a Bind on Pickup item is soulbound when looted", src: ibBindSrc, before: true},
		{q: "Is [Defias Mage Ring] bind on pickup?", items: []string{"Defias Mage Ring"}, kinds: "bind", src: ibBindSrc},
	})
}

// TestOfflineBenchmarkItemRuleLevels: the level an item needs and what its item level means.
func TestOfflineBenchmarkItemRuleLevels(t *testing.T) {
	ibRun(t, "itemrule-levels", "Offline required level and item level", []ibCase{
		{q: "How many levels until I can use [Knightly Longsword]?", items: []string{"Knightly Longsword"}, kinds: "req", src: ibLevelSrc, before: true},
		{q: "What do I need to equip [Knightly Longsword]?", items: []string{"Knightly Longsword"}, kinds: "req", src: ibLevelSrc, before: true},
		{q: "What is the min level to equip [Heavy Mithril Shoulder]?", items: []string{"Heavy Mithril Shoulder"}, kinds: "req", src: ibLevelSrc},
		{q: "What is the item level of [Robe of Power] and what level do I need to wear it?", items: []string{"Robe of Power"}, kinds: "ilvl req", src: ibLevelSrc},
		{q: "Is [Worn Shortsword] item level 2?", items: []string{"Worn Shortsword"}, kinds: "ilvl", src: ibLevelSrc},
		{q: "What is the difference between item level and required level?", lit: ibLvl, game: "the required level limits who may equip an item; the item level is a rating of its power", src: ibLevelRule, before: true},
		{q: "Can I equip an item above my level?", lit: ibLvl, game: "no: a character must be at the required level to equip an item", src: ibLevelRule, before: true},
		{q: "Does a higher item level mean I can equip it earlier?", lit: ibLvl, game: "no: only the required level decides when it can be equipped", src: ibLevelRule, before: true},
	})
}

// TestOfflineBenchmarkItemRulePrices: what a vendor pays or charges, for a linked item and in general.
func TestOfflineBenchmarkItemRulePrices(t *testing.T) {
	ibRun(t, "itemrule-prices", "Offline vendor buy and sell prices", []ibCase{
		{q: "How many copper is [Worn Shortsword] worth?", items: []string{"Worn Shortsword"}, kinds: "sell", src: ibPriceSrc},
		{q: "What is [Robe of Power] worth?", items: []string{"Robe of Power"}, kinds: "sell", src: ibPriceSrc},
		{q: "How much does [Knightly Longsword] cost from a vendor?", items: []string{"Knightly Longsword"}, kinds: "buy", src: ibPriceSrc},
		{q: "Should I vendor [Knightly Longsword] or sell it on the auction house?", items: []string{"Knightly Longsword"}, kinds: "sell", src: ibPriceSrc},
		{q: "How much does a stack of [Worn Shortsword] sell for?", items: []string{"Worn Shortsword"}, kinds: "sell", src: ibPriceSrc},
		{q: "How much does a vendor give for gray items?", lit: ibVendor, game: "a vendor pays the one sell price each item has; the dataset holds none by quality", src: ibVendorSrc, before: true},
		{q: "How much gold do I get for selling a green item?", lit: ibVendor, game: "a vendor pays the one sell price each item has; the dataset holds none by quality", src: ibVendorSrc, before: true},
	})
}

// TestOfflineBenchmarkItemRuleStacks: how many fit in a stack or a bag: the dataset holds neither, so the line says so, no number comes from memory and a guide page may be read.
func TestOfflineBenchmarkItemRuleStacks(t *testing.T) {
	s := func(q, game string, before bool) ibCase {
		return ibCase{q: q, lit: ibStack, guide: 1, src: ibStackSrc, game: game, data: "the dataset holds no stack size", before: before}
	}
	ibRun(t, "itemrule-stacks", "Offline stack size and bag size", []ibCase{
		s("How many [Copper Bar] in a stack?", "the guides give the stack of a bar", true),
		s("Do potions stack?", "the guides give the stack of a potion", true),
		s("What is the largest stack of arrows I can carry?", "the guides give the stack of arrows", true),
		s("Can I split a stack of [Copper Bar]?", "a stack is split with shift and click", true),
		{q: "How many slots is [Mageweave Bag]?", items: []string{"Mageweave Bag"}, kinds: "slot", lit: ibBag, guide: 1, src: ibBagSrc, game: "the guides give a Mageweave Bag's slots", data: "the dataset holds no bag size"},
		{q: "How much does the first bank slot cost?", lit: ibBag, guide: 1, src: ibBagSrc, game: "the guides give the bank slot prices", data: "the dataset holds no bank slot price"},
	})
}

// TestOfflineBenchmarkItemRuleWeapons: a weapon's speed, damage and damage per second from its row, and the questions about weapon speed in general.
func TestOfflineBenchmarkItemRuleWeapons(t *testing.T) {
	ibRun(t, "itemrule-weapons", "Offline weapon speed and damage per second", []ibCase{
		{q: "How fast is [Worn Shortsword]?", items: []string{"Worn Shortsword"}, kinds: "speed", src: ibWeaponSrc},
		{q: "What's the swing timer of [Bent Staff]?", items: []string{"Bent Staff"}, kinds: "speed", src: ibWeaponSrc},
		{q: "How long between swings with [Hatchet]?", items: []string{"Hatchet"}, kinds: "speed", src: ibWeaponSrc},
		{q: "Which has the higher DPS, [Worn Axe] or [Worn Mace]?", items: []string{"Worn Axe", "Worn Mace"}, kinds: "dps", src: ibWeaponSrc},
		{q: "Is [Bent Staff] faster than [Worn Shortsword]?", items: []string{"Bent Staff", "Worn Shortsword"}, kinds: "speed", src: ibWeaponSrc},
		{q: "What is the damage range of [Cutlass]?", items: []string{"Cutlass"}, kinds: "dmg", src: ibWeaponSrc},
		{q: "How hard does [Worn Shortbow] hit?", items: []string{"Worn Shortbow"}, kinds: "dps", src: ibWeaponSrc},
		{q: "What is the DPS of [Robe of Power]?", items: []string{"Robe of Power"}, kinds: "noweapon", src: ibWeaponSrc},
		{q: "Do slow weapons hit harder?", lit: ibWeapon, guide: 1, src: ibKindSrc, game: "a slow weapon hits harder per swing, and per second only by its damage range"},
		{q: "Which weapon types are slow and which are fast?", lit: ibWeapon, guide: 1, src: ibKindSrc, game: "daggers are fast, staves and two-hand weapons slow", before: true},
		{q: "Do two-handers always swing slower than one-handers?", lit: ibWeapon, guide: 1, src: ibKindSrc, game: "two-hand weapons are usually slower, with exceptions", before: true},
		{q: "Does a dagger have the lowest damage per hit?", lit: ibWeapon, guide: 1, src: ibKindSrc, game: "a dagger is a fast weapon of low damage per hit", before: true},
	})
}

// TestOfflineBenchmarkItemRuleSlots: which slot a linked piece is worn in and which hand a weapon takes.
func TestOfflineBenchmarkItemRuleSlots(t *testing.T) {
	ibRun(t, "itemrule-slots", "Offline equippable slot", []ibCase{
		{q: "Which slot does [Defias Mage Ring] go in?", items: []string{"Defias Mage Ring"}, kinds: "slot", src: ibSlotSrc},
		{q: "Is [Heavy Mithril Shoulder] a shoulder item?", items: []string{"Heavy Mithril Shoulder"}, kinds: "slot", src: ibSlotSrc, before: true},
		{q: "Where do I wear [Finely Woven Cloak]?", items: []string{"Finely Woven Cloak"}, kinds: "slot", src: ibSlotSrc},
		{q: "Is [Bent Staff] one-handed or two-handed?", items: []string{"Bent Staff"}, kinds: "slot", src: ibSlotSrc},
		{q: "Is [Hatchet] a main hand or an off hand?", items: []string{"Hatchet"}, kinds: "slot", src: ibSlotSrc},
		{q: "Can [Worn Shortbow] go in the main hand?", items: []string{"Worn Shortbow"}, kinds: "slot", src: ibSlotSrc},
		{q: "Where does [Totem of Life] go?", items: []string{"Totem of Life"}, kinds: "slot", src: ibSlotSrc},
		{q: "Is [Recruit's Shirt] a chest piece?", items: []string{"Recruit's Shirt"}, kinds: "slot", src: ibSlotSrc, before: true},
	})
}
