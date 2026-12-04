package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline bag size, bank slot cost, dungeon key, heroic access and mount cost benchmark: what the advisor puts in front of the model when a player asks how many slots a bag, quiver
// or the bank holds, what a bank slot costs, which key or attunement a dungeon needs, what a heroic dungeon needs, and what riding or a mount costs, beside the dataset's rows and the WoW
// Forever guides, with no network. The dataset holds no bag slot count (items has a class, subclass, required level and prices, no container size), no bank slot price, no key-to-door or
// attunement row, no heroic unlock and no riding skill, trainer or training cost, so a question about one must carry the line that says so, name no figure, and let the model read a guide when
// the player allows it; a question about anything else must not carry it. What the dataset does hold (a mount's required level and buy price, a quiver's required level) is checked against
// its own rows. The guides were not read for this benchmark (no browser): the reference for a size, a price or a key is "the dataset holds none, a guide does". A row marked "before" gave the
// model nothing, or the wrong line, or no guide to read, before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	bkBagSrc   = "dataset items (class 1 container, class 11 quiver: name, required level, price; no slot count column); the WoW Forever guides (Wowhead item pages) give a bag's slots"
	bkBankSrc  = "dataset: no bank slot or bank bag slot price (docs/schema.md lists none); the WoW Forever guides give the price of each bank slot"
	bkKeySrc   = "dataset items (class 13 key items: name, binding; no row links a key to a door or instance), instances (level range, group size, entrance); the WoW Forever guides give each key and attunement"
	bkHeroSrc  = "dataset instances (no heroic flag, unlock level, reputation or key); the WoW Forever guides give the heroic requirements"
	bkMountSrc = "dataset: no riding skill, trainer or training cost (docs/schema.md lists none); items.buy_price of a mount item is the only price; the WoW Forever guides give the riding and mount prices"
	bkNoneSrc  = "not a bag, key, heroic or mount question: the line must not appear"

	bkBag   = "Bag and bank size:"
	bkKey   = "Dungeon keys and attunements:"
	bkHero  = "Heroic dungeon access:"
	bkRide  = "Riding and mounts:"
	bkDiff  = "Dungeon difficulty and modes:"
	bkBank  = "Bank rules:"
	bkStack = "Stack size:"
)

// bkCase is one question: the marks its limit facts must carry and must not, whether the model may read a guide for it, the instance whose facts it reaches (and what they say), and whether
// it was answered wrongly before the fix.
type bkCase struct {
	q      string
	want   []string
	not    []string
	guide  bool
	inst   string // the instance the question is about, "" for none
	instIs string // text the instance's facts must carry
	before bool
}

// bkRun checks every case: each wanted line is there and tells the model to say the data holds none, states no figure, no other line is there that must not be, the guide lookup, and the instance facts.
func bkRun(t *testing.T, area, title, ref, src string, cases []bkCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := ask.LimitFacts(c.q)
		bad := ""
		for _, w := range c.want {
			line := zdLine(facts, w)
			switch {
			case line == "":
				bad = "no " + strings.TrimSuffix(w, ":") + " line"
			case !strings.Contains(line, "Say so"):
				bad = "the " + strings.TrimSuffix(w, ":") + " line does not tell the model to say the data holds none"
			case trDigit.MatchString(line):
				bad = "the " + strings.TrimSuffix(w, ":") + " line states a figure"
			}
			if bad != "" {
				break
			}
		}
		for _, n := range c.not {
			if bad == "" && zdLine(facts, n) != "" {
				bad = "wrongly has the " + strings.TrimSuffix(n, ":") + " line"
			}
		}
		if bad == "" && c.guide != ask.GuideLookup(c.q) {
			bad = fmt.Sprintf("guide lookup offered is %v, want %v", !c.guide, c.guide)
		}
		got := "no bag, key, heroic or mount line"
		if len(c.want) > 0 {
			got = strings.Join(zdGot(facts, c.want), " ; ")
		} else if l := bkAny(facts); l != "" {
			got = l
		}
		if c.inst != "" {
			cl, txt, p := ieGround(t, ieChar(60), c.q)
			if bad == "" && (!ieShape(cl, c.inst) || p == nil || !strings.Contains(txt, c.instIs) || ieNamed.FindString(stated(txt)) != "") {
				bad = "the instance facts do not say '" + c.instIs + "' for " + c.inst + ", or name a key or chain"
			}
			got += " ; instance facts: " + c.instIs
		}
		row := prRow(c.q, got, ref, src, c.before, bad)
		if c.guide {
			row.reference += "; a guide lookup is offered"
		}
		out = append(out, row)
	}
	finish(t, area, title, out)
}

// bkAny is the first words of the first bag, key, heroic, mount or difficulty line of the facts, "" when there is none.
func bkAny(facts string) string {
	for _, m := range []string{bkBag, bkKey, bkHero, bkRide, bkDiff, bkBank, bkStack} {
		if l := zdLine(facts, m); l != "" {
			if len(l) > 90 {
				l = l[:90] + "…"
			}
			return l
		}
	}
	return ""
}

// TestOfflineBenchmarkBagSize: how many slots a bag, a quiver, the backpack or the key ring holds, in the names players use, carries the line that the dataset holds no slot count and offers the guides.
func TestOfflineBenchmarkBagSize(t *testing.T) {
	bkRun(t, "bagsize", "Offline bag sizes: slots of a bag, quiver, pouch or the key ring", "no slot count in the dataset: say so, name no size", bkBagSrc, []bkCase{
		{q: "how many slots does a Netherweave Bag have?", want: []string{bkBag}, guide: true, before: true},
		{q: "what is the biggest bag in the game?", want: []string{bkBag}, guide: true, before: true},
		{q: "how many slots is the backpack?", want: []string{bkBag}, guide: true, before: true},
		{q: "how big is a Large Brown Sack?", want: []string{bkBag}, guide: true, before: true},
		{q: "how many slots does a Small Black Pouch hold?", want: []string{bkBag}, guide: true, before: true},
		{q: "how many slots does the Ebon Shadowbag have?", want: []string{bkBag}, guide: true, before: true},
		{q: "how many slots is a Satchel of Helpful Goods?", want: []string{bkBag}, guide: true, before: true},
		{q: "what is the largest quiver?", want: []string{bkBag}, guide: true, before: true},
		{q: "how many slots does the key ring have?", want: []string{bkBag}, guide: true, before: true},
		{q: "what is the biggest bag a tailor can make?", want: []string{bkBag}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkBankSlotCost: what a bank slot costs and how many there are carries the same line and offers the guides.
func TestOfflineBenchmarkBankSlotCost(t *testing.T) {
	bkRun(t, "bank-slot-cost", "Offline bank slots: the price of a bank slot", "no bank slot price in the dataset: say so, name no price", bkBankSrc, []bkCase{
		{q: "how much does the next bank slot cost?", want: []string{bkBag}, guide: true, before: true},
		{q: "what does the sixth bank bag slot cost?", want: []string{bkBag}, guide: true, before: true},
		{q: "how much gold to buy all the bank slots?", want: []string{bkBag}, guide: true, before: true},
		{q: "how many bank slots do I start with?", want: []string{bkBag}, guide: true, before: true},
		{q: "is there a limit to how many bank slots I can buy?", want: []string{bkBag}, guide: true, before: true},
		{q: "what does the bank cost to unlock?", want: []string{bkBag, bkBank}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkDungeonKeyAsks: a question about the key or attunement of a dungeon or raid, with no dungeon named, carries the line that the dataset links no key to a door and offers the guides.
func TestOfflineBenchmarkDungeonKeyAsks(t *testing.T) {
	bkRun(t, "dungeon-key-asks", "Offline dungeon keys: which key, which door, which attunement", "no key-to-door or attunement row in the dataset: say so, name no key or chain", bkKeySrc, []bkCase{
		{q: "which dungeons need a key?", want: []string{bkKey}, guide: true, before: true},
		{q: "do any dungeons need a key to enter?", want: []string{bkKey}, guide: true, before: true},
		{q: "what dungeon needs the Skeleton Key?", want: []string{bkKey}, guide: true, before: true},
		{q: "how do I get the Shadowforge Key?", want: []string{bkKey}, guide: true, before: true},
		{q: "what is the Shattered Halls key?", want: []string{bkKey}, guide: true, before: true},
		{q: "how do I get attuned?", want: []string{bkKey}, guide: true, before: true},
		{q: "what do I need for the attunement quest line?", want: []string{bkKey}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkDungeonKeyNamed: a dungeon named with its key reaches the instance's facts (key or entry requirement not known) and the key line, with a guide.
func TestOfflineBenchmarkDungeonKeyNamed(t *testing.T) {
	bkRun(t, "dungeon-key-named", "Offline dungeon keys: a named dungeon's key or entry", "no key-to-door row in the dataset: the instance facts say not known yet, name no key", bkKeySrc, []bkCase{
		{q: "what key do I need for Scholomance?", want: []string{bkKey}, guide: true, inst: "Scholomance", instIs: "Key or entry requirement: not known yet", before: true},
		{q: "do I need a key for Blackrock Depths?", want: []string{bkKey}, guide: true, inst: "Blackrock Depths", instIs: "Key or entry requirement: not known yet", before: true},
		{q: "do I need a key for SM?", want: []string{bkKey}, guide: true, inst: "Scarlet Monastery", instIs: "Key or entry requirement: not known yet", before: true},
		{q: "what do I need to enter Onyxia's Lair?", want: []string{bkKey}, guide: true, inst: "Onyxia's Lair", instIs: "Lockout and attunement: not known yet", before: true},
		{q: "do I need an attunement to enter Molten Core?", want: []string{bkKey}, guide: true, inst: "Molten Core", instIs: "Lockout and attunement: not known yet", before: true},
	})
}

// TestOfflineBenchmarkHeroicAccess: the level, reputation and key a heroic dungeon needs carry the line that the dataset holds no heroic unlock and offer the guides.
func TestOfflineBenchmarkHeroicAccess(t *testing.T) {
	bkRun(t, "heroic-access", "Offline heroic dungeons: level, reputation and key to enter", "no heroic unlock in the dataset: say so, name no level, standing or key", bkHeroSrc, []bkCase{
		{q: "what do I need for heroic dungeons?", want: []string{bkHero, bkDiff}, guide: true, before: true},
		{q: "what level can I run heroic Hellfire Ramparts?", want: []string{bkHero}, guide: true, before: true},
		{q: "do I need honored to run heroics?", want: []string{bkHero}, guide: true, before: true},
		{q: "how do I get a heroic key?", want: []string{bkHero}, guide: true, before: true},
		{q: "how do I unlock heroic Karazhan?", want: []string{bkHero}, guide: true, before: true},
		{q: "what reputation do I need for heroic dungeons?", want: []string{bkHero}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkHeroicNotAsked: a warrior's Heroic Strike, a key talent and a key binding are no heroic-dungeon, key or door question.
func TestOfflineBenchmarkHeroicNotAsked(t *testing.T) {
	not := []string{bkHero, bkDiff, bkKey}
	bkRun(t, "heroic-not-asked", "Offline heroic and key lines: questions that are neither", "not a heroic dungeon or dungeon key question: no such line", bkNoneSrc, []bkCase{
		{q: "what level do I learn Heroic Strike?", not: not, before: true},
		{q: "how much does training Heroic Strike cost?", not: not, before: true},
		{q: "is Heroic Strike worth using while leveling?", not: not, before: true},
		{q: "what are the key talents for a level 30 rogue?", not: not},
		{q: "how do I change a key binding?", not: not},
		{q: "how do I get a key for the Defias Brotherhood quest?", not: not},
	})
}

// TestOfflineBenchmarkMountCost: what riding and a mount cost, by skill or by the name of a mount, carries the line that the dataset holds no riding price and offers the guides.
func TestOfflineBenchmarkMountCost(t *testing.T) {
	bkRun(t, "mount-cost", "Offline riding and mounts: what training and a mount cost", "no riding skill, trainer or training cost in the dataset: say so, name no price", bkMountSrc, []bkCase{
		{q: "how much does apprentice riding cost?", want: []string{bkRide}, guide: true, before: true},
		{q: "how much does epic riding cost?", want: []string{bkRide}, guide: true, before: true},
		{q: "how much does a Brown Horse cost?", want: []string{bkRide}, guide: true, before: true},
		{q: "how much for a Great Kodo?", want: []string{bkRide}, guide: true, before: true},
		{q: "how much is the Warhorse?", want: []string{bkRide}, guide: true, before: true},
		{q: "what does the Black Battlestrider cost?", want: []string{bkRide}, guide: true, before: true},
		{q: "what does the Sea Turtle cost?", want: []string{bkRide}, guide: true, before: true},
		{q: "how much is a Swift Zulian Tiger?", want: []string{bkRide}, guide: true, before: true},
		{q: "how much is flying training?", want: []string{bkRide}, guide: true, before: true},
		{q: "what level do I need for a mount?", want: []string{bkRide}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkBagMountDatasetRows: what the dataset does hold is said as the row has it: a mount item's required level and buy price (a tooltip), and a quiver's required level.
func TestOfflineBenchmarkBagMountDatasetRows(t *testing.T) {
	var out []benchRow
	cons := consStore()
	for _, m := range []string{"Brown Horse Bridle", "Swift Palomino", "Black Battlestrider", "Swift Zulian Tiger"} {
		row := rowByName(t, cons, "items", m)
		lvl, buy := num(row["required_level"]), num(row["buy_price"])
		txt := ask.ItemTooltipFacts(cons, fmt.Sprintf("how much does [%s] cost and what level is it?", m))
		good := strings.Contains(txt, fmt.Sprintf("requires level %d", lvl))
		got := fmt.Sprintf("requires level %d", lvl)
		if buy > 0 {
			good = good && strings.Contains(txt, fmt.Sprintf("%s (%d copper)", vendors.Money(buy), buy)) && strings.Contains(txt, "does not mean a vendor stocks it")
			got += fmt.Sprintf("; buy %s (%d copper); no vendor row, so no vendor is said to stock it", vendors.Money(buy), buy)
		} else {
			good = good && !strings.Contains(txt, "copper) for one")
			got += "; no buy price stated"
		}
		out = append(out, benchRow{fmt.Sprintf("[%s]: tooltip level and buy price", m), got,
			fmt.Sprintf("dataset items row %d: required_level %d, buy_price %d (0 is null)", num(row["id"]), lvl, buy), bkMountSrc, resultIf(good, "the tooltip differs from the dataset row")})
	}
	use := usabStore()
	q := rowByName(t, use, "items", "Heavy Quiver")
	facts := ask.AmmoBagFacts(use, "how many slots does the Heavy Quiver hold?")
	good := strings.Contains(facts, fmt.Sprintf("Heavy Quiver (needs level %d,", num(q["required_level"]))) && strings.Contains(facts, "no slot count")
	out = append(out, benchRow{"Heavy Quiver: its level and its slots", fmt.Sprintf("needs %d to carry; no slot count", num(q["required_level"])), fmt.Sprintf("dataset items row %d: required_level %d, no slot column", num(q["id"]), num(q["required_level"])), bkBagSrc,
		resultIf(good, "the quiver's level differs from the row, or a slot count was stated")})
	finish(t, "bag-mount-dataset-rows", "Offline bags and mounts: what the dataset does hold", out)
}
