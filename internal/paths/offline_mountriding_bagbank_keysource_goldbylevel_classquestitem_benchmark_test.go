package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline mount and riding training, bag and bank slot, dungeon and raid key source, gold needed by level and class quest item recheck: what the advisor puts in front of the model when a player asks,
// in words the earlier benchmarks did not use, what the riding skill and a mount cost and when they can be learned, how many slots a bag or a bank bag has and what a bank slot costs, where a key or an
// attunement item comes from, how much gold a level needs and which item a class quest wants, beside the dataset's rows and the Forever guides' recorded values. The dataset holds a mount, a bag and a key
// only as an item row (required level, binding, sell and buy price): no riding skill, trainer or training cost, no slot count, no bank slot price, no key-to-door link, no gold target and no class quest
// line or quest item; the guides hold those values. No browser was used, so a guide value is checked only as "the advisor states what the dataset holds, says what it lacks, names no value from memory
// and offers the guide lookup"; a row whose value the dataset lacks is a data finding, marked "(data)". A row marked "before" gave the model no line or no guide page before the fix. make
// offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	mbkRideSrc  = "dataset items (a mount's required_level, binding and buy_price only); no riding skill, trainer, cost or speed row; game: Apprentice Riding at level 40 and Journeyman Riding at level 60 from the race's riding trainer, the mount from the race's mount vendor (Warcraft Wiki, Riding; the Forever mount guides)"
	mbkBagSrc   = "dataset items (class 1 container, class 11 quiver: name, required level, price; no slot count column); no bank slot price row; game: the Forever guides and Wowhead give a bag's slots and the bank slot prices"
	mbkKeySrc   = "dataset items (class 13 key items: name, binding; no row links a key to a door, a quest or an instance), instances (level range, group size, entrance); game: Warcraft Wiki Key and Attunement pages; the Forever dungeon and raid guides"
	mbkGoldSrc  = "dataset: no gold target, budget or income row for a level; items.buy_price and sell_price, vendor_sources; game: the Forever leveling guides give the gold to have at each milestone (training, bags, the level 40 mount, the level 60 mount)"
	mbkClassSrc = "dataset quests_observed (a few class quests by title and level), no quest reward, item or objective row; items (name, binding); game: the Forever class guides give each class quest's items and where they drop"
)

func mbkR(q, side, class string, level int, game string, mark ...string) mrcCase {
	return mrcCase{q: q, side: side, class: class, level: level, want: append([]string{mrcRide}, mark...), guide: true, ref: game, src: mbkRideSrc, data: mrcNoRide}
}

func mbkB(q, game string, mark ...string) mrcCase {
	return mrcCase{q: q, want: append([]string{bkBag}, mark...), guide: true, ref: game, src: mbkBagSrc, data: "the dataset holds no bag slot count or bank slot price"}
}

func mbkK(q, game string) mrcCase {
	return mrcCase{q: q, want: []string{mrcKey}, guide: true, ref: game, src: mbkKeySrc, data: mrcNoKey}
}

func mbkG(q, game string) mrcCase {
	return mrcCase{q: q, want: []string{mrcGold}, guide: true, ref: game, src: mbkGoldSrc, data: "the dataset holds no gold target for a level"}
}

func mbkC(q, class, game string) mrcCase {
	return mrcCase{q: q, class: class, level: 30, want: []string{mrcClassQ}, guide: true, ref: game, src: mbkClassSrc, data: mrcNoClassQ}
}

// mbkBefore marks a question that got no line, a wrong line or no guide page before the fix.
func mbkBefore(c mrcCase) mrcCase {
	c.before = true
	return c
}

var (
	mbkRiding = []mrcCase{
		mbkR("What is the price of the riding skill for an orc?", "Horde", "WARRIOR", 40, "Apprentice Riding at level 40 from the race's riding trainer"),
		mbkR("At which level can a human paladin buy the Warhorse?", "Alliance", "PALADIN", 40, "the paladin's class mount quest at level 40; the racial horse needs Apprentice Riding"),
		mbkBefore(mbkR("How many gold for riding lessons plus a horse at 40?", "Alliance", "MAGE", 40, "Apprentice Riding and the mount are bought at level 40", mrcGold)),
		mbkR("Can I learn to ride before level 40?", "Horde", "ROGUE", 38, "riding is trained from level 40"),
		mbkR("Where do I train riding as a blood elf?", "Horde", "MAGE", 40, "the Forever mount guides name the riding trainer"),
		mbkR("Which city has the riding trainer for gnomes?", "Alliance", "WARLOCK", 40, "the Forever mount guides name the gnome riding trainer"),
		mbkR("What do I need to buy my first mount?", "Horde", "PRIEST", 40, "level 40, Apprentice Riding and the gold for the mount"),
		mbkR("Does the riding trainer want a reputation?", "Alliance", "HUNTER", 40, "no reputation is asked for the riding skill of the original game"),
		mbkR("How much more is the epic mount than the basic one?", "Horde", "WARRIOR", 60, "Journeyman Riding at level 60 and the faster mount"),
		mbkR("How much do I owe for the Journeyman riding book?", "Horde", "SHAMAN", 60, "Journeyman Riding at level 60 from the riding trainer"),
		mbkBefore(mbkR("What do I need to learn in order to use my ram?", "Alliance", "WARRIOR", 40, "Apprentice Riding at level 40 teaches the use of the race's mount")),
		mbkBefore(mbkR("Is the paladin horse free?", "Alliance", "PALADIN", 40, "the paladin's Warhorse comes from the level 40 class quest, with Apprentice Riding learned first")),
	}
	mbkBags = []mrcCase{
		mbkB("What is the largest bag I can use at 30?", "the Forever guides give the bag a level 30 can use"),
		mbkB("Is a 16 slot bag worth crafting as a tailor?", "the Forever tailoring guide gives the bag's slots and cost"),
		mbkB("How many bank bag slots can I unlock in all?", "the Forever guides give the bank bag slots and their prices"),
		mbkB("At what gold price is the second bank bag slot?", "the Forever guides give each bank slot's price"),
		mbkB("Should I buy bank bag slots before bigger bags?", "the guides give the slot prices and the bags' sizes"),
		mbkB("Does a quiver take up a bag slot?", "a quiver is worn in a bag slot and holds ammo only"),
		mbkB("Which bag holds the most slots for herbs?", "the herb bag's slots are the guides' to name"),
		mbkBefore(mbkB("How much space is in the bank?", "the bank has 24 slots before any bank bag")),
		mbkBefore(mbkB("Do I need to buy the key ring?", "the Forever guides give where the key ring is got and that it takes no bag slot")),
	}
	mbkKeys = []mrcCase{
		mbkK("Which mob drops the Scarlet Key?", "the Forever guides give the Scarlet Key's source"),
		mbkK("Where does the Shadowforge Key come from?", "the Forever guides give the Shadowforge Key's source"),
		mbkK("What item do I need to be attuned for Molten Core?", "the Forever guides give the Molten Core attunement"),
		mbkK("Where do I get the Drakefire Amulet?", "the Forever guides give the Onyxia attunement chain"),
		mbkK("What do I use the Crescent Key for?", "the Forever guides give the Dire Maul keys"),
		mbkK("How do I make the Seal of Ascension?", "the Forever guides give the Upper Blackrock Spire key"),
		mbkBefore(mbkK("Which item opens the way into Onyxia's Lair?", "the Onyxia attunement chain ends with the Drakefire Amulet")),
		mbkBefore(mbkK("Is there an item that lets me bypass the Stratholme gate?", "the Forever guides give the Scarlet Key and the Baron Run")),
		mbkBefore(mbkK("What do I turn in to get into Molten Core?", "the Forever guides give the Molten Core attunement")),
		mbkBefore(mbkK("What item is needed for the Temple of Atal'Hakkar?", "the Forever guides give the Sunken Temple entry")),
		mbkBefore(mbkK("Which item do I need for the Blackrock Depths Lyceum door?", "the Forever guides give the Shadowforge Key")),
		mbkBefore(mbkK("What do I need before the Naxxramas raid?", "the Forever guides give the Naxxramas entry requirement")),
	}
	mbkGold = []mrcCase{
		mbkBefore(mbkG("How much money should I have saved by level 40?", "the Forever guides give the gold to have by level 40")),
		mbkBefore(mbkG("What is a good gold target for level 20?", "the Forever guides give the gold target by milestone")),
		mbkBefore(mbkG("How much money do I need at 60?", "the Forever guides give the gold to have at 60")),
		mbkBefore(mbkG("How rich should I be at level 40?", "the Forever guides give the gold to have by level 40")),
		mbkBefore(mbkG("How many silver should I have at 10?", "the Forever guides give the gold to have at each milestone")),
		mbkBefore(mbkG("How much will levelling cost me in gold?", "the Forever guides give the gold a leveling run needs")),
		mbkBefore(mbkG("How much gold does a player normally have at level 50?", "the Forever guides give the gold to have at each milestone")),
		mbkBefore(mbkG("How much do I need to save for my epic mount?", "Journeyman Riding and the epic mount at level 60")),
		mbkBefore(mbkG("What gold do I need before level 40?", "the Forever guides give the gold to have by level 40")),
	}
	mbkClass = []mrcCase{
		mbkC("Which items does the warlock need for the Succubus quest?", "WARLOCK", "the Forever warlock guide gives the Succubus quest's items"),
		mbkC("Where to farm the items for the mage Water Elemental quest?", "MAGE", "the Forever mage guide gives the class quest's items"),
		mbkC("What do I turn in for the rogue Blackjack quest?", "ROGUE", "the Forever rogue guide gives the class quest's items"),
		mbkC("What does a priest need for the level 20 class quest?", "PRIEST", "the Forever priest guide gives the class quest's items"),
		mbkC("What do shamans need to collect for the Earth Totem quest?", "SHAMAN", "the Forever shaman guide gives the totem quest items"),
		mbkC("What does the rogue need to make for the Poison quest?", "ROGUE", "the Forever rogue guide gives the poisons quest items"),
		mbkC("What do I need to gather for the Defensive Stance quest?", "WARRIOR", "the Forever warrior guide gives the stance quest items"),
		mbkC("Where do I find a soul shard for the Voidwalker quest?", "WARLOCK", "the Forever warlock guide gives the Voidwalker quest's items"),
		mbkBefore(mbkC("What quest item do paladins need for their level 12 quest?", "PALADIN", "the Forever paladin guide gives the level 12 quest's item")),
	}
)

func TestOfflineBenchmarkMountRidingTrainingA(t *testing.T) {
	mrcRun(t, "mountriding-training-a", "Offline mount and riding training (a)", mbkRiding[:6])
}
func TestOfflineBenchmarkMountRidingTrainingB(t *testing.T) {
	mrcRun(t, "mountriding-training-b", "Offline mount and riding training (b)", mbkRiding[6:])
}
func TestOfflineBenchmarkBagBankSlotAdvice(t *testing.T) {
	mrcRun(t, "bagbank-slot-advice", "Offline bag and bank slot advice", mbkBags)
}
func TestOfflineBenchmarkKeyAttunementItemSourcesA(t *testing.T) {
	mrcRun(t, "key-attunement-item-sources-a", "Offline key and attunement item sources (a)", mbkKeys[:6])
}
func TestOfflineBenchmarkKeyAttunementItemSourcesB(t *testing.T) {
	mrcRun(t, "key-attunement-item-sources-b", "Offline key and attunement item sources (b)", mbkKeys[6:])
}
func TestOfflineBenchmarkGoldNeededByLevel(t *testing.T) {
	mrcRun(t, "gold-needed-by-level", "Offline gold needed by level", mbkGold)
}
func TestOfflineBenchmarkClassQuestItems(t *testing.T) {
	mrcRun(t, "class-quest-items", "Offline class quest items", mbkClass)
}

// TestOfflineBenchmarkMountItemRows: a mount item named in a question gets its own row's required level, binding and buy price, whatever the riding line says it lacks.
func TestOfflineBenchmarkMountItemRows(t *testing.T) {
	ds := consStore()
	var out []benchRow
	for _, name := range []string{"Gray Ram", "Black Stallion Bridle", "Whistle of the Emerald Raptor", "Gray Kodo"} {
		row := rowByName(t, ds, "items", name)
		q := "How much does the " + name + " cost and what level do I need?"
		facts := ask.ItemTooltipFacts(ds, q) + "\n" + ask.LimitFacts(q)
		wantLevel := fmt.Sprintf("requires level %d", num(row["required_level"]))
		wantPrice := fmt.Sprintf("(%d copper) for one", num(row["buy_price"]))
		bad := ""
		switch {
		case !strings.Contains(facts, wantLevel):
			bad = "no " + wantLevel
		case !strings.Contains(facts, wantPrice):
			bad = "no " + wantPrice
		case !strings.Contains(facts, "Bind on Pickup"):
			bad = "no binding"
		case !strings.Contains(facts, mrcRide):
			bad = "no riding line"
		}
		out = append(out, prRow(q, ptxAround(facts, wantLevel), fmt.Sprintf("dataset items: %s required_level %d, buy_price %d copper, binding %d", name, num(row["required_level"]), num(row["buy_price"]), num(row["bonding"])), mbkRideSrc, false, bad))
	}
	finish(t, "mount-item-rows", "Offline mount item rows: level, price and binding", out)
}
