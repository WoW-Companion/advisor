package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/dungeons"
)

// The offline equipment slot, unique-equipped, loot rule, party and raid size and mount-use recheck: what the advisor puts in front of the model to questions about which slot a piece goes in (a cloak, a ring, a
// trinket, a tabard, a shirt, a shield, a ranged weapon, a relic, a one-hand or two-hand weapon), whether two copies of an item can be worn, how a group rolls for and trades a drop, how many players a party and
// each raid takes, and where a mount can be used, beside the dataset's item and instances rows and the game's own values (the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite; no browser
// was used). The dataset holds each item's slot, binding and class limit and each instance's size, and no unique flag, loot method, roll rule, party rule or mount restriction, so a question it cannot answer must
// carry the line that says so and let the model read a guide page. A row marked "before" gave the model no line, a wrong one or no guide lookup before the fix. A difference the dataset's own rows cause is marked
// "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	egSlotSrc   = "dataset items.slot (inventory type) and the capture's slot list; game: Warcraft Wiki Equipment slot and Inventory type, the Forever gear pages"
	egItemSrc   = "dataset items row (slot, inventory type); game: the item's tooltip"
	egUniqueSrc = "dataset: no unique or unique-equipped column on items; game: an item tooltip's Unique and Unique-Equipped lines, Warcraft Wiki Unique"
	egLootSrc   = "dataset items.bonding and class limit; no loot method, threshold or roll rule; game: Warcraft Wiki Loot and Need Before Greed, the Forever dungeon guides"
	egBindSrc   = "dataset items.bonding (0 none, 1 pickup, 2 equip, 3 use); game: Warcraft Wiki Binding"
	egSizeSrc   = "dataset instances.max_players; game: Warcraft Wiki Party, Raid and each instance page (a dungeon takes 5 players, Zul'Gurub and the Ruins of Ahn'Qiraj 20, the other raids 40)"
	egMountSrc  = "dataset: no mount restriction on a map, zone or area row; game: Warcraft Wiki Mount (no mounts indoors or in instances), the Forever mount guide"
	egQuietSrc  = "no such question: the line must not be added"
)

// egCase is one question and what its facts must and must not carry.
type egCase struct {
	q, class  string
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset lacks or gets wrong the value the game gives: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

// egFacts is every facts line the advisor adds for a question of this benchmark's kinds, for a level 60 character of the class, in the order the ask path adds them.
func egFacts(q, class string) string {
	c := ieChar(60)
	if class != "" {
		c.Class = class
	}
	var parts []string
	for _, f := range []string{ask.LootRollFacts(c, usabStore(), q), ask.ItemTooltipFacts(usabStore(), q), ask.ItemSlotFacts(usabStore(), q), ask.LimitFacts(q), ask.GroupSizeFacts(gateStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func egRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, egFacts, area, title, cases)
}

// egRunWith is egRun for the facts of another set of lines.
func egRunWith(t *testing.T, factsOf func(q, class string) string, area, title string, cases []egCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := factsOf(tc.q, tc.class)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if g := ask.GuideLookup(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkEquipSlotsGeneral: which slot a piece goes in, how many ring and trinket slots there are and how the hands are shared, asked with no item named: the line gives the character's slots and what fits each.
func TestOfflineBenchmarkEquipSlotsGeneral(t *testing.T) {
	s := func(q, want, game string) egCase {
		return egCase{q: q, want: []string{"Equipment slots:", want}, game: game, src: egSlotSrc, before: true}
	}
	egRun(t, "equipslots-general", "Offline equipment slots: which slot a piece goes in, asked with no item named", []egCase{
		s("What slot does a cloak go in?", "A cloak goes in the back slot", "a cloak is worn in the back slot"),
		s("Where do I put a cloak?", "A cloak goes in the back slot", "a cloak is worn in the back slot"),
		s("How many ring slots do I have?", "two finger slots (rings)", "two finger slots"),
		s("How many trinket slots are there?", "two trinket slots", "two trinket slots"),
		s("What slots can I put rings in?", "a ring fits either finger slot", "a ring fits either finger slot"),
		s("Can I wear two trinkets?", "a trinket either trinket slot", "one trinket in each of the two trinket slots"),
		s("Can I wear two rings?", "a ring fits either finger slot", "one ring on each finger"),
		s("Which slot is the shield in?", "a shield, an off hand weapon or an item held in the off hand goes in the off hand", "a shield is worn in the off hand"),
		s("What goes in the off hand slot?", "goes in the off hand", "a shield, an off hand weapon or an item held in the off hand"),
		s("Can I wear a shield with a two-hander?", "a two-hand weapon takes the main hand and the off hand together", "a two-hand weapon leaves no off hand for a shield"),
		s("Can I use a two-hander and an off-hand?", "a two-hand weapon takes the main hand and the off hand together", "a two-hand weapon leaves no off hand free"),
		s("Where do relics go?", "so does a libram, idol or totem for the paladin, druid or shaman", "a relic takes the ranged slot in Classic"),
		s("Does a wand go in the ranged slot?", "a bow, gun, crossbow, thrown weapon or wand goes in the ranged slot", "a wand is a ranged weapon"),
		s("What slot are boots?", "feet", "boots are the feet slot"),
		s("Which slot does a belt go in?", "waist", "a belt is the waist slot"),
		s("Is a robe a chest piece?", "a robe is chest armor", "a robe is worn in the chest slot"),
		s("What slot is a bracer?", "wrists", "a bracer is the wrist slot"),
	})
}

// TestOfflineBenchmarkEquipSlotsControls: a bag, bank or trade window slot, a mount's cost and the best piece for a slot are no question where a piece goes.
func TestOfflineBenchmarkEquipSlotsControls(t *testing.T) {
	no := func(q, game string) egCase {
		return egCase{q: q, not: []string{"Equipment slots:"}, game: game, src: egQuietSrc}
	}
	egRun(t, "equipslots-controls", "Offline equipment slots: no slot line for other questions", []egCase{
		no("How many bag slots does a quiver have?", "a bag question: the bag line"),
		no("How many slots does the bank have?", "a bank question: the bag and bank line"),
		no("How many slots does the trade window have?", "a trade window question"),
		no("What is the best in slot ring?", "a best-in-slot question: that line's"),
		no("What is the best cloak slot item for a warrior?", "a best-in-slot question: that line's"),
		no("Where do I buy a ring?", "a vendor question, no slot named"),
		no("How do I sell my old cloak?", "a vendor question, no slot asked"),
	})
}

// TestOfflineBenchmarkItemSlotLinked: the slot of an item linked by [name], asked as "what slot", "which hand" or "is it a ranged weapon": the item row's slot, in the words of the character's slots, for a cloak, ring, trinket, tabard, shirt,
// shield, bow, gun, thrown weapon, relic, one-hand, two-hand, main hand, off hand and held-in-off-hand piece. An item the dataset lacks says so.
func TestOfflineBenchmarkItemSlotLinked(t *testing.T) {
	i := func(q, name, want, game string) egCase {
		return egCase{q: q, want: []string{"- " + name + ": " + want}, game: game, src: egItemSrc, before: true}
	}
	egRun(t, "itemslot-linked", "Offline item slots: the slot of a linked item", []egCase{
		i("What slot does [Finely Woven Cloak] go in?", "Finely Woven Cloak", "back slot (a cloak)", "a cloak is worn in the back slot"),
		i("Which slot does [Tabard of Stormwind] go in?", "Tabard of Stormwind", "tabard slot", "a tabard has its own slot"),
		i("What slot is [Recruit's Shirt]?", "Recruit's Shirt", "shirt slot", "a shirt has its own slot"),
		i("Is [Worn Shortbow] a ranged weapon?", "Worn Shortbow", "ranged slot (a bow)", "a bow is worn in the ranged slot"),
		i("Which hand does [Worn Wooden Buckler] go in?", "Worn Wooden Buckler", "shield: the off hand", "a shield is held in the off hand"),
		i("Is [Left-Handed Claw] an off-hand weapon?", "Left-Handed Claw", "off hand weapon: the off hand", "a left-handed claw is an off hand weapon"),
		i("What slot is [Totem of Life]?", "Totem of Life", "relic: the ranged slot", "a totem is a relic worn in the ranged slot"),
		i("What slot does [Defias Mage Ring] go in?", "Defias Mage Ring", "finger slot: either of the two ring slots", "a ring fits either finger"),
		i("Which slot does [Nifty Stopwatch] take?", "Nifty Stopwatch", "trinket slot: either of the two trinket slots", "a trinket fits either trinket slot"),
		i("Is [Balanced Throwing Dagger] a ranged weapon?", "Balanced Throwing Dagger", "ranged slot (a thrown weapon)", "a thrown weapon is worn in the ranged slot"),
		i("Is [Ornate Blunderbuss] in the ranged slot?", "Ornate Blunderbuss", "ranged slot (a gun, crossbow or wand)", "a gun is worn in the ranged slot"),
		i("Which hand does [Smoky Torch] go in?", "Smoky Torch", "held in off hand: the off hand", "a torch is held in the off hand"),
		i("Is [Bent Staff] a two-hand weapon?", "Bent Staff", "two-hand weapon: the main hand, and it takes the off hand too", "a staff is two-handed"),
		i("Which hand does [Worn Shortsword] go in?", "Worn Shortsword", "main hand weapon: the main hand", "a worn shortsword is a main hand weapon"),
		i("Can [Cutlass] go in the off hand slot?", "Cutlass", "one-hand weapon: the main hand, or the off hand for a class that can dual wield", "a cutlass is a one-hand sword"),
		{q: "What slot does [Blade of the Unmade Realm] go in?", want: []string{"the dataset has no row for this item, so its slot is not known"}, game: "an item the dataset lacks: no slot named", src: egItemSrc, before: true},
		{q: "How much does [Cutlass] sell for?", not: []string{"Item slots"}, game: "a price question: no slot line", src: egQuietSrc},
		{q: "Can I wear [Finely Woven Cloak]?", not: []string{"Item slots"}, game: "a wear question, no slot asked: no slot line", src: egQuietSrc},
	})
}

// TestOfflineBenchmarkUniqueItems: whether two copies of a ring, trinket or other item may be worn or held: the dataset has no unique or unique-equipped column, so the advisor says so and the model may read a guide or item page, which carries
// the tooltip's Unique line. Before the fix the guide lookup was off for every unique question.
func TestOfflineBenchmarkUniqueItems(t *testing.T) {
	u := func(q, game string) egCase {
		return egCase{q: q, want: []string{"Unique items:"}, guide: 1, game: game, src: egUniqueSrc, before: true}
	}
	egRun(t, "unique-items", "Offline unique and unique-equipped items", []egCase{
		u("Are rings unique-equipped?", "a ring is unique-equipped only when its tooltip says so"),
		u("Can I wear two of the same ring?", "two copies of a ring can be worn unless its tooltip says Unique-Equipped"),
		u("Can I equip two copies of [Defias Mage Ring]?", "the item's tooltip says whether it is Unique-Equipped"),
		u("Can I have two of the same trinket equipped?", "a trinket may be worn twice unless it is Unique-Equipped"),
		u("What does it mean when an item says Unique?", "Unique limits how many of the item a character can carry"),
		u("Can I wear two trinkets with the same effect?", "two trinkets of the same item need no Unique-Equipped tooltip"),
		{q: "Is [Ring of Pure Silver] unique?", want: []string{"Unique items:", "any unique limit: not in the game data"}, guide: 1, game: "the item's tooltip says whether it is Unique", src: egUniqueSrc, before: true},
	})
}

// TestOfflineBenchmarkLootRollWords: how a group rolls for and shares a drop, in wordings the earlier benchmarks did not use: who gets the loot, how loot works in a dungeon or a raid, the roll buttons, the highest roll, shared loot, a bound
// drop given away or kept after leaving the group, the range to get loot. The dataset holds no loot method or roll rule, so the advisor says so and gives none from memory; before the fix those wordings carried no line.
func TestOfflineBenchmarkLootRollWords(t *testing.T) {
	l := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{"Group loot rules:"}, guide: 1, game: game, src: egLootSrc, before: before}
	}
	egRun(t, "lootroll-words", "Offline group loot rules: new wordings", []egCase{
		l("Who gets the loot?", "the group's loot method decides who gets a drop", true),
		l("How does loot work in a dungeon?", "a dungeon's loot is shared by the group's loot method", true),
		l("How does loot work in a raid?", "a raid's loot is shared by the loot method", true),
		l("Why is the Need button greyed out?", "Need is not offered for an item the character cannot use", true),
		l("What does the roll button do?", "a roll button is the Need, Greed or Pass choice", true),
		l("Does the item go to the person with the highest roll?", "the highest roll wins an item", true),
		l("Is loot shared in a party?", "loot is shared by the group's method", true),
		l("What happens to BoP loot if I leave the party?", "a bound drop stays bound to its owner", true),
		l("Can a BoP item be given to another player?", "a Bind on Pickup item cannot be traded in Classic", true),
		l("Do I need to be in range to get loot?", "a player in range of the kill can roll", true),
		l("What happens if nobody rolls on an item?", "an item nobody rolls for goes to the loot method", false),
		l("Can I roll on BoE items when I can't use them?", "a Bind on Equip item can be rolled by anyone", false),
		l("What is round robin loot?", "round robin hands out drops in turn", false),
		l("What does need before greed mean?", "Need before Greed lets players who can use an item roll first", false),
		l("What is the loot roll timer?", "the roll timer is on the Forever dungeon guides", false),
		{q: "Can a warrior need on [Idol of Health]?", class: "WARRIOR", want: []string{"- Idol of Health: Greed (Bind on Pickup)"}, game: "an idol is a druid relic: a warrior has no use for it", src: egLootSrc},
		{q: "Should I greed or need on [Knightly Longsword]?", class: "WARRIOR", want: []string{"- Knightly Longsword: Need (Bind on Equip)"}, game: "a warrior can use a sword; it binds when equipped", src: egLootSrc},
		{q: "Can I roll need on [Don Rodrigo's Band]?", class: "WARRIOR", want: []string{"- Don Rodrigo's Band: Need (Bind on Pickup)", "cannot be traded or sold to a player afterwards"}, game: "any class can use a ring; it binds on pickup", src: egLootSrc},
		{q: "How do I roll a dice in chat?", not: []string{"Group loot rules:"}, game: "a chat command, no group loot asked", src: egQuietSrc},
	})
}

// TestOfflineBenchmarkBindingMeaning: what Bind on Pickup, Bind on Equip and soulbound mean, asked with no item named: the line gives the dataset's three bindings and what each lets a player do, the same sentences the item tooltips carry.
func TestOfflineBenchmarkBindingMeaning(t *testing.T) {
	b := func(q, want, game string) egCase {
		return egCase{q: q, want: []string{"Item binding:", want}, game: game, src: egBindSrc, before: true}
	}
	egRun(t, "binding-meaning", "Offline item binding: what each binding means", []egCase{
		b("What does bind on equip mean?", "Bind on Equip (binds when equipped", "Bind on Equip binds the item when it is first worn"),
		b("What is the difference between BoP and BoE?", "Bind on Pickup (soulbound when picked up", "BoP binds when looted, BoE when worn"),
		b("What does soulbound mean?", "cannot be traded, mailed or put on the Auction House", "a soulbound item cannot be traded"),
		{q: "Is [Shen'dorei Tabard] bind on pickup?", want: []string{"Bind on Pickup"}, game: "the item's binding is on pickup", src: egBindSrc},
		{q: "What does the bound tab in the guild bank do?", not: []string{"Item binding:"}, game: "a guild question, no item binding asked", src: egQuietSrc},
	})
}

// TestOfflineBenchmarkPartyRaidSize: how many players a party, a raid group, a dungeon and each raid takes, asked with no instance named: the line gives a dungeon's party of five and each raid's size from the instances rows. A question
// about how many players fit in a party got the stack size line before the fix.
func TestOfflineBenchmarkPartyRaidSize(t *testing.T) {
	g := func(q, want, game string, before bool) egCase {
		return egCase{q: q, want: []string{"Party and raid sizes", want}, not: []string{"Stack size:"}, game: game, src: egSizeSrc, before: before}
	}
	const raids40 = "40 players: Ahn'Qiraj Temple, Blackwing Lair, Molten Core, Naxxramas, Onyxia's Lair"
	const raids20 = "20 players: Ruins of Ahn'Qiraj, Zul'Gurub"
	egRun(t, "party-raid-size", "Offline party and raid sizes: asked with no instance named", []egCase{
		g("How many players in a raid?", raids40, "a raid takes up to 40 players", true),
		g("How many players can join a raid?", raids20, "a raid takes 20 or 40 players", true),
		g("How many people are in a party?", "a party of 5 players", "a party is five players", true),
		g("How many players can fit in a party?", "a party of 5 players", "a party is five players", true),
		g("What is the max party size?", "a party of 5 players", "a party is five players", true),
		g("How big is a raid group?", "eight groups of 5", "a raid is made of groups of five", true),
		g("How many raid groups are there?", "eight groups of 5", "a 40 player raid is eight groups of five", true),
		g("How many parties in a raid?", "a 20-player raid four", "a 20 player raid is four groups of five", true),
		g("Which raids are 40 man?", raids40, "Molten Core, Blackwing Lair, Onyxia's Lair, Ahn'Qiraj Temple and Naxxramas", true),
		g("What are the 20 man raids?", raids20, "Zul'Gurub and the Ruins of Ahn'Qiraj", true),
		g("How many players for AQ?", raids20, "AQ20 takes 20 players, AQ40 takes 40", true),
		g("How many players can be in a dungeon?", "a dungeon takes a party of 5 players", "a dungeon takes five players", true),
		g("What is the group size for a 5 man dungeon?", "a dungeon takes a party of 5 players", "a dungeon takes five players", true),
		g("How many people can enter a raid at once?", raids40, "a raid takes up to 40 players", true),
		g("How many players are in a 40 man raid?", raids40, "a 40 man raid takes 40 players", true),
		{q: "How many groups of murlocs are there?", not: []string{"Party and raid sizes"}, game: "a creature count, no group size asked", src: egQuietSrc},
		{q: "How many bosses are in Molten Core?", not: []string{"Party and raid sizes"}, game: "a boss count, no group size asked", src: egQuietSrc},
		{q: "How many players are online?", not: []string{"Party and raid sizes"}, game: "a server question, no group size asked", src: egQuietSrc},
	})
}

// egRaidGame is each raid's size in the game.
var egRaidGame = map[string]int{"Molten Core": 40, "Blackwing Lair": 40, "Onyxia's Lair": 40, "Naxxramas": 40, "Ahn'Qiraj Temple": 40, "Zul'Gurub": 20, "Ruins of Ahn'Qiraj": 20}

// TestOfflineBenchmarkRaidSizeRows: the raid sizes the advisor lists are the dataset's rows for the raids with a level range, each beside the game's size, and no raid map without a range is listed. A dungeon the table sizes at 10 or 20 is a
// data difference: the advisor words five players for it, and the row is marked.
func TestOfflineBenchmarkRaidSizeRows(t *testing.T) {
	raids, err := dungeons.RaidSizes(gateStore())
	if err != nil {
		t.Fatal(err)
	}
	var out []benchRow
	seen := map[string]bool{}
	for _, r := range raids {
		seen[r.Name] = true
		game, ok := egRaidGame[r.Name]
		res := resultIf(ok && game == r.Players, fmt.Sprintf("the advisor lists %d players, the game %d", r.Players, game))
		out = append(out, benchRow{r.Name + ": raid size", fmt.Sprintf("%d players", r.Players), fmt.Sprintf("%d players", game), egSizeSrc, res})
	}
	for name := range egRaidGame {
		if !seen[name] {
			out = append(out, benchRow{name + ": raid size", "not listed", fmt.Sprintf("%d players", egRaidGame[name]), egSizeSrc, "differ: the raid is missing from the advisor's list"})
		}
	}
	var extra []string
	for _, r := range raids {
		if _, ok := egRaidGame[r.Name]; !ok {
			extra = append(extra, r.Name)
		}
	}
	out = append(out, benchRow{"raids listed beyond the game's seven", strings.Join(extra, ", ") + " (none)", "no other raid in Classic", egSizeSrc, resultIf(len(extra) == 0, "a raid map with no level range is listed")})
	// the dataset's own sizes for five-player dungeons, which the advisor words as five
	for _, d := range []struct {
		name  string
		table int64
	}{{"Deadmines", 10}, {"Shadowfang Keep", 10}, {"Maraudon", 10}, {"Sunken Temple", 20}} {
		row := rowByName(t, gateStore(), "instances", d.name)
		said := dungeons.PartySize(d.name, false, int(num(row["max_players"])))
		res := resultIf(said == 5, fmt.Sprintf("the advisor words %d players", said))
		if res == "match" && num(row["max_players"]) != 5 {
			res = fmt.Sprintf("differ (data): the dataset's max_players is %d for a five-player dungeon; the advisor words 5", num(row["max_players"]))
		}
		out = append(out, benchRow{d.name + ": party size", fmt.Sprintf("%d players", said), "5 players", egSizeSrc, res})
	}
	finish(t, "raid-size-rows", "Offline raid sizes: the dataset's rows beside the game's", out)
}

// TestOfflineBenchmarkMountUse: whether a mount can be used indoors, in a dungeon, raid or other instance, in a cave, a city or a battleground, in the words a player uses: the dataset holds no mount restriction on any map row, so the advisor says
// so, gives no rule for a place from memory and lets the model read a guide page. Before the fix those questions carried only the riding skill line (or none for an instance named), which says nothing of where a mount works.
func TestOfflineBenchmarkMountUse(t *testing.T) {
	m := func(q, game string) egCase {
		return egCase{q: q, want: []string{"Where a mount can be used:"}, guide: 1, game: game, src: egMountSrc, before: true}
	}
	egRun(t, "mount-use", "Offline mounts: where a mount can be used", []egCase{
		m("Can I mount indoors?", "a mount cannot be used indoors"),
		m("Can I ride my mount in a dungeon?", "a mount cannot be used in a dungeon"),
		m("Are mounts allowed in dungeons?", "a mount cannot be used in a dungeon"),
		m("Can you ride in instances?", "a mount cannot be used in an instance"),
		m("Can I mount up in a raid?", "a mount cannot be used in a raid"),
		m("Can I use my mount in Arathi Basin?", "the battleground rule is on the Forever mount guide"),
		m("Do mounts work in Warsong Gulch?", "the battleground rule is on the Forever mount guide"),
		m("Can I mount in Stormwind city?", "a mount can be used in a city street, not in a building"),
		m("Can I ride in the Deadmines?", "a mount cannot be used in a dungeon"),
		m("Why am I dismounted when I enter a dungeon?", "a mount cannot be used inside an instance"),
		m("Can I summon my mount in a cave?", "a mount cannot be used indoors, which includes a cave"),
		m("Why can't I ride my mount in the Deadmines?", "a mount cannot be used in a dungeon"),
		m("Can I ride in Ahn'Qiraj?", "a mount cannot be used in a raid"),
		{q: "How much does a mount cost in Stormwind?", not: []string{"Where a mount can be used:"}, want: []string{"Riding and mounts:"}, game: "a price question: the riding line, no place rule", src: egQuietSrc},
		{q: "Can I ride the boat to Menethil?", not: []string{"Where a mount can be used:"}, game: "a boat question, no mount asked", src: egQuietSrc},
		{q: "Where can I learn riding?", not: []string{"Where a mount can be used:"}, want: []string{"Riding and mounts:"}, game: "a trainer question: the riding line", src: egQuietSrc},
	})
}

// TestOfflineBenchmarkSlotMountRowsTheDataLacks: the unique limit of an item and where a mount works are each in the game and the guides and in no column of the dataset: the item and instance rows are read for them, and a missing column is a data finding.
func TestOfflineBenchmarkSlotMountRowsTheDataLacks(t *testing.T) {
	has := func(row map[string]any, word string) string {
		for k := range row {
			if strings.Contains(strings.ToLower(k), word) {
				return k
			}
		}
		return ""
	}
	item := rowByName(t, usabStore(), "items", "Ring of Pure Silver")
	inst := rowByName(t, gateStore(), "instances", "Deadmines")
	var out []benchRow
	for _, c := range []struct {
		check, advisor, game string
		col                  string
	}{
		{"Ring of Pure Silver: a unique or unique-equipped column", "none: the advisor says the data holds no unique flag", "an item's tooltip carries Unique or Unique-Equipped", has(item, "unique")},
		{"Ring of Pure Silver: a column for how many may be carried", "none: the advisor says the data holds no per-character limit", "an item's tooltip carries its carry limit", has(item, "limit")},
		{"Deadmines: a mount restriction on the map row", "none: the advisor says the data holds no rule on where a mount works", "a mount cannot be used in a dungeon", has(inst, "mount")},
		{"Deadmines: an indoors or no-mount flag on the map row", "none: the advisor says the data holds no flag on a map", "a mount cannot be used indoors", has(inst, "indoor")},
	} {
		res := "differ (data): the dataset has no such column; the game and the guides give the value"
		if c.col != "" {
			res = "match"
		}
		out = append(out, benchRow{c.check, c.advisor, c.game, egSlotSrc, res})
	}
	finish(t, "rows-data-lacks-slot-mount", "Offline unique and mount-use answers: values the data lacks", out)
}
