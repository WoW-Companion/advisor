package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline corpse run, resurrection, rested XP, repair, summoning stone and world boss benchmark: what the advisor puts before the model when a player asks where a ghost goes in a zone, how a corpse run
// into a dungeon ends, which classes resurrect and at what level, how rested XP builds, where and for how much gear is repaired, which dungeons have a summoning stone and where a world boss stands, beside the
// dataset's rows (class_spells, instances, instance_bosses) and the game, with no network. The dataset holds no graveyard, spirit healer, resurrection sickness, rested XP rule, durability, repair price or vendor,
// summoning stone or world boss zone, level or loot, so a case on those checks the advisor says so, names none from memory and lets the model read a Forever guide page; a case the dataset can answer (a class's
// resurrection spell and its levels, a dungeon's entrance zone, the raid a world boss is listed under) checks the advisor puts that row before the model. A difference the dataset's gap causes is a data finding,
// marked "(data)". A row marked "before" gave the model the wrong or no line before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	dtDeathSrc  = "game death rules (Warcraft Wiki: Graveyard, Spirit healer, Corpse run, Resurrection sickness; WoW Forever death guide); the dataset holds no graveyard, spirit healer or resurrection rule row"
	dtResSrc    = "dataset class_spells (Resurrection, Redemption, Ancestral Spirit, Reincarnation, Rebirth, Create Soulstone: rank levels); game: Warcraft Wiki class spell pages"
	dtEntrySrc  = "dataset instances (entrance_zone_name, level range, max_players); game: Warcraft Wiki dungeon pages"
	dtRestedSrc = "game rested XP (Warcraft Wiki, Rest; WoW Forever leveling guide); the dataset holds no rested XP rule, rate or cap"
	dtRepairSrc = "game repair (Warcraft Wiki: Repair, Durability; every armorer, weaponsmith and many vendors repair); the dataset holds no durability, repair price or repair flag on a vendor"
	dtStoneSrc  = "game summoning stones (Warcraft Wiki, Meeting stone; WoW Forever dungeon guides); the dataset holds no stone row, position or per-dungeon flag"
	dtBossSrc   = "dataset instance_bosses and instances (the six world bosses are encounters of raid rows); game: Warcraft Wiki, World boss"
	dtDeathMark = "Death and resurrection:"
	dtResMark   = "Resurrection spells by class"
	dtBossMark  = "World boss rows the data holds:"
	dtWBLine    = "World bosses:"
	dtRestMark  = "Rested XP:"
	dtRepMark   = "Repair and durability:"
	dtFeeMark   = "Gold and fees:"
	dtStoneMark = "Summoning stones (also called meeting stones)"
	dtRareMark  = "Rare spawns and named elites:"
	dtRaceMark  = "Race, class and faction access:"
)

// dtFacts is every facts line the advisor adds for a question of this benchmark's kinds, in the order the ask path adds them, for a level 60 priest of the Horde.
func dtFacts(q string) string {
	lv := 60
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: "PRIEST", Level: &lv}
	ds := ptxStore()
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.SummonStoneFacts(ds, q), ask.CorpseRunFacts(ds, q), ask.ResurrectionFacts(ds, q), ask.WorldBossFacts(ds, q), ask.SpellFacts(c, ds, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

type dtCase struct {
	q         string
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own value differs from the game's: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

func dtRun(t *testing.T, area, title string, cases []dtCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := dtFacts(tc.q)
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

// ---- spirit healer and graveyard of a zone ----

func TestOfflineBenchmarkGraveyardSpiritHealerByZone(t *testing.T) {
	dtRun(t, "graveyard-spirit-healer-zone", "Offline graveyards and spirit healers by zone: the dataset holds none, a guide does", []dtCase{
		{q: "Where is the spirit healer in Elwynn Forest?", want: []string{dtDeathMark}, guide: 1, game: "a spirit healer stands in each zone's graveyard; the dataset holds no position", src: dtDeathSrc, data: "the dataset holds no spirit healer or graveyard row"},
		{q: "Where is the nearest graveyard in Duskwood?", want: []string{dtDeathMark}, guide: 1, game: "Duskwood has graveyards at Darkshire and Raven Hill", src: dtDeathSrc, data: "the dataset holds no graveyard row"},
		{q: "Which graveyard do I respawn at in the Barrens?", want: []string{dtDeathMark}, not: []string{dtRareMark}, guide: 1, game: "a ghost wakes at the graveyard of the zone it died in, such as the Crossroads", src: dtDeathSrc, before: true},
		{q: "Where do I respawn when I die in Duskwood?", want: []string{dtDeathMark}, not: []string{dtRareMark}, guide: 1, game: "the nearest graveyard of the zone", src: dtDeathSrc, before: true},
		{q: "Where is the graveyard in Westfall?", want: []string{dtDeathMark}, guide: 1, game: "Westfall has a graveyard by Sentinel Hill", src: dtDeathSrc, data: "the dataset holds no graveyard row"},
		{q: "Which spirit healer is closest to Stormwind?", want: []string{dtDeathMark}, guide: 1, game: "the graveyard outside Stormwind's gates", src: dtDeathSrc, data: "the dataset holds no spirit healer row"},
		{q: "Does a spirit healer cost anything to use?", want: []string{dtDeathMark}, guide: 1, game: "resurrecting at a spirit healer gives resurrection sickness and costs durability", src: dtDeathSrc},
		{q: "Where do I run to when I die in Scarlet Monastery?", want: []string{dtDeathMark, "Scarlet Monastery", "its entrance is in Tirisfal Glades"}, guide: 1, game: "a ghost returns to Tirisfal Glades and runs back to the entrance", src: dtEntrySrc, before: true},
	})
}

// ---- the corpse run into a dungeon ----

func TestOfflineBenchmarkCorpseRunIntoDungeon(t *testing.T) {
	dtRun(t, "corpse-run-dungeon", "Offline corpse runs into a dungeon: the zone its entrance is in", []dtCase{
		{q: "How do I do a corpse run into Wailing Caverns?", want: []string{"Corpse run into Wailing Caverns", "its entrance is in The Barrens"}, guide: 1, game: "Wailing Caverns is entered in the Barrens", src: dtEntrySrc, before: true},
		{q: "How do I get my body back in Blackrock Depths?", want: []string{"Corpse run into Blackrock Depths", "its entrance is in Searing Gorge"}, guide: 1, game: "Blackrock Depths is entered from Blackrock Mountain in the Searing Gorge", src: dtEntrySrc, before: true},
		{q: "How do I get back to my corpse in Maraudon?", want: []string{"Corpse run into Maraudon", "its entrance is in Desolace"}, guide: 1, game: "Maraudon is entered in Desolace", src: dtEntrySrc, before: true},
		{q: "I died in Zul'Farrak, how do I get back to my body?", want: []string{"Corpse run into Zul'Farrak", "its entrance is in Tanaris"}, guide: 1, game: "Zul'Farrak is entered in Tanaris", src: dtEntrySrc, before: true},
		{q: "Where does my ghost run to after I wipe in Stratholme?", want: []string{"Corpse run into Stratholme", "its entrance is in Eastern Plaguelands"}, guide: 1, game: "Stratholme is entered in the Eastern Plaguelands", src: dtEntrySrc, before: true},
		{q: "How do I corpse run to Dire Maul?", want: []string{"Corpse run into Dire Maul", "its entrance is in Feralas"}, guide: 1, game: "Dire Maul is entered in Feralas", src: dtEntrySrc, before: true},
		{q: "I died in the Deadmines and released, how do I run back?", want: []string{"Corpse run into Deadmines", "its entrance is in Westfall"}, guide: 1, game: "the Deadmines is entered in Westfall", src: dtEntrySrc, before: true},
		{q: "What happens if I release inside a dungeon?", want: []string{dtDeathMark}, guide: 1, game: "a ghost wakes at the graveyard nearest the instance, outside it", src: dtDeathSrc, before: true},
		{q: "Can I resurrect at the spirit healer inside Blackrock Depths?", want: []string{dtDeathMark, "its entrance is in Searing Gorge"}, guide: 1, game: "no spirit healer in the instance: a ghost runs back from the graveyard outside", src: dtDeathSrc, before: true},
		{q: "How do I corpse run into Molten Core?", want: []string{"Corpse run into Molten Core", "its entrance is in Searing Gorge"}, guide: 1, game: "Molten Core is entered through Blackrock Mountain", src: dtEntrySrc, before: true},
		// a dungeon named in a question that is no death question gets no corpse run line
		{q: "What level is Wailing Caverns for?", not: []string{"Corpse run into"}, game: "a level question, not a death question", src: axQuietSrc},
	})
}

// ---- resurrection spells by class ----

func TestOfflineBenchmarkResurrectionByClass(t *testing.T) {
	dtRun(t, "resurrection-by-class", "Offline resurrection by class: which classes have a spell, and the levels", []dtCase{
		{q: "Which classes can resurrect other players?", want: []string{dtResMark, "a priest has Resurrection (learnable at level 10, 22, 34, 46, 58)", "a paladin has Redemption (learnable at level 12, 24, 36, 48, 60)", "a druid has Rebirth (learnable at level 20, 30, 40, 50, 60)"}, not: []string{dtRaceMark}, guide: 1, game: "priests, paladins, shamans and druids bring a player back", src: dtResSrc, before: true},
		{q: "Which classes can resurrect?", want: []string{dtResMark, "a shaman has Ancestral Spirit (learnable at level 12, 24, 36, 48, 60)"}, not: []string{dtRaceMark}, guide: 1, game: "the shaman's spell is Ancestral Spirit", src: dtResSrc, before: true},
		{q: "Who can res me?", want: []string{dtResMark}, guide: 1, game: "priests, paladins, shamans and druids", src: dtResSrc, before: true},
		{q: "Can a druid battle res?", want: []string{dtResMark, "a druid has Rebirth"}, guide: 1, game: "the druid's Rebirth brings a player back in combat", src: dtResSrc, before: true},
		{q: "Which class has a battle res?", want: []string{dtResMark, "Rebirth"}, guide: 1, game: "the druid's Rebirth", src: dtResSrc, before: true},
		{q: "Can paladins resurrect people?", want: []string{dtResMark, "a paladin has Redemption"}, guide: 1, game: "yes: Redemption from level 12", src: dtResSrc, before: true},
		{q: "How does a shaman self resurrect?", want: []string{dtResMark, "Reincarnation (learnable at level 30)"}, guide: 1, game: "Reincarnation at level 30 with an Ankh", src: dtResSrc, before: true},
		{q: "Does a warlock have a combat resurrection?", want: []string{dtResMark, "a warlock has Create Soulstone (learnable at level 18, 30, 40, 50, 60)"}, guide: 1, game: "the warlock makes a soulstone, which brings its holder back", src: dtResSrc, before: true},
		{q: "Can a mage resurrect someone?", want: []string{dtResMark, "no resurrection or soulstone spell for mage"}, guide: 1, game: "a mage has no resurrection", src: dtResSrc, before: true},
		{q: "What does a soulstone do?", want: []string{dtDeathMark}, guide: 1, game: "a soulstone lets its holder come back after dying", src: dtDeathSrc, before: true},
		{q: "How do I use Ankh?", want: []string{dtDeathMark}, guide: 1, game: "an Ankh is the shaman's Reincarnation reagent", src: dtDeathSrc, before: true},
		{q: "What level does a priest learn Resurrection?", want: []string{"Resurrection"}, not: []string{dtResMark}, game: "a priest learns Resurrection at 10", src: dtResSrc},
		{q: "What level does a druid get Rebirth?", want: []string{"Rebirth"}, not: []string{dtResMark}, game: "a druid learns Rebirth at 20", src: dtResSrc},
		{q: "What level does a warlock learn Create Soulstone?", want: []string{"Create Soulstone"}, not: []string{dtDeathMark}, game: "a spell's level, not a death question", src: dtResSrc},
	})
}

// dtResLevels checks the dataset's levels of each resurrection spell against the game's own table.
func TestOfflineBenchmarkResurrectionLevelsAgainstGame(t *testing.T) {
	var out []benchRow
	ds := ptxStore()
	for _, g := range []struct {
		class  int64
		spell  string
		levels []int64
	}{
		{5, "Resurrection", []int64{10, 22, 34, 46, 58}},
		{2, "Redemption", []int64{12, 24, 36, 48, 60}},
		{7, "Ancestral Spirit", []int64{12, 24, 36, 48, 60}},
		{11, "Rebirth", []int64{20, 30, 40, 50, 60}},
		{9, "Create Soulstone", []int64{18, 30, 40, 50, 60}},
		{7, "Reincarnation", []int64{30}},
		{9, "Ritual of Summoning", []int64{20}},
	} {
		rows, _ := ds.Filter("class_spells", store.Range{Column: "name", Min: g.spell, Max: g.spell})
		seen := map[int64]bool{}
		for _, r := range rows {
			if r["class_id"] == g.class {
				seen[r["level"].(int64)] = true
			}
		}
		var got []string
		bad := ""
		for _, l := range g.levels {
			got = append(got, fmt.Sprint(l))
			if !seen[l] {
				bad = fmt.Sprintf("no level %d", l)
			}
		}
		if len(seen) != len(g.levels) && bad == "" {
			bad = fmt.Sprintf("%d levels, game has %d", len(seen), len(g.levels))
		}
		out = append(out, benchRow{g.spell + ": the dataset's levels against the game's table", fmt.Sprintf("%d rank levels in class_spells", len(seen)), "game: " + strings.Join(got, ", "), dtResSrc, resultIf(bad == "", bad)})
	}
	finish(t, "resurrection-levels", "Offline resurrection spell levels: the dataset against the game's table", out)
}

// ---- rested XP ----

func TestOfflineBenchmarkRestedXPBuildAndInn(t *testing.T) {
	dtRun(t, "rested-xp", "Offline rested XP: how it builds, where, and the cap", []dtCase{
		{q: "How does rested XP work?", want: []string{dtRestMark}, guide: 1, game: "rested XP builds while logged out, faster in an inn or city, and doubles the XP from kills", src: dtRestedSrc, data: "the dataset holds no rested XP rule"},
		{q: "How much rested XP can I store?", want: []string{dtRestMark}, guide: 1, game: "a pool of one and a half levels", src: dtRestedSrc, data: "the dataset holds no cap"},
		{q: "Does rested XP build in an inn?", want: []string{dtRestMark}, guide: 1, game: "yes, faster than in the field", src: dtRestedSrc},
		{q: "How fast does rested XP accumulate?", want: []string{dtRestMark}, guide: 1, game: "a rate by hours logged out", src: dtRestedSrc},
		{q: "What do I get from sleeping in an inn?", want: []string{dtRestMark}, guide: 1, game: "rested XP builds faster", src: dtRestedSrc, before: true},
		{q: "Is it better to log out in a city for rested XP?", want: []string{dtRestMark}, guide: 1, game: "a city or inn builds it faster", src: dtRestedSrc},
		{q: "How long to fill the rested bar?", want: []string{dtRestMark}, guide: 1, game: "hours logged out in an inn", src: dtRestedSrc},
		{q: "Where does rested XP accrue fastest?", want: []string{dtRestMark}, guide: 1, game: "in an inn or a capital city", src: dtRestedSrc},
		{q: "What does rested XP give me?", want: []string{dtRestMark}, guide: 1, game: "double XP from kills until the pool is used", src: dtRestedSrc},
		{q: "Do I get double XP at an inn?", want: []string{dtRestMark}, guide: 1, game: "rested XP doubles kill XP", src: dtRestedSrc},
		{q: "What is the best way to level with rested XP?", want: []string{dtRestMark}, guide: 1, game: "spend it on kills", src: dtRestedSrc},
		// a bank, a mailbox or the next inn's hearth is no rested question
		{q: "Where is the innkeeper in Goldshire?", not: []string{dtRestMark}, game: "a place question", src: axQuietSrc},
		{q: "How do I set my hearthstone at the inn?", not: []string{dtRestMark}, game: "a hearthstone question", src: axQuietSrc},
	})
}

// ---- repair ----

func TestOfflineBenchmarkRepairVendorsAndBroken(t *testing.T) {
	dtRun(t, "repair", "Offline repair: where, how much, and what a broken item does", []dtCase{
		{q: "Where is the nearest repair vendor in Orgrimmar?", want: []string{dtRepMark}, guide: 1, game: "repairs are done by an armorer, a weaponsmith or a repair vendor", src: dtRepairSrc, data: "the dataset holds no repair flag on a vendor"},
		{q: "Which vendors can repair armor in Stormwind?", want: []string{dtRepMark}, guide: 1, game: "armor merchants of the city repair", src: dtRepairSrc},
		{q: "Can I repair in the field?", want: []string{dtRepMark}, guide: 1, game: "only at a vendor who repairs", src: dtRepairSrc},
		{q: "How do I repair broken gear?", want: []string{dtRepMark}, guide: 1, game: "at a repair vendor", src: dtRepairSrc},
		{q: "What happens when my gear breaks?", want: []string{dtRepMark}, guide: 1, game: "a broken item gives no stats until repaired", src: dtRepairSrc, before: true},
		{q: "What happens when my weapon reaches zero durability?", want: []string{dtRepMark}, guide: 1, game: "it stops working until repaired", src: dtRepairSrc},
		{q: "How do I repair my weapon in a dungeon?", want: []string{dtRepMark}, guide: 1, game: "a repair vendor, or out of the dungeon", src: dtRepairSrc},
		{q: "How much does it cost to repair my gear?", want: []string{dtFeeMark}, guide: 1, game: "a repair price by item level and damage", src: dtRepairSrc, data: "the dataset holds no repair price"},
		{q: "What is the repair cost of a level 60 set?", want: []string{dtFeeMark}, guide: 1, game: "a repair price by item level and damage", src: dtRepairSrc},
		{q: "Does repairing cost less with good reputation?", want: []string{dtFeeMark}, guide: 1, game: "a reputation discount at a faction's vendor", src: dtRepairSrc},
		{q: "How much does it cost to repair my gear after dying?", want: []string{dtFeeMark, dtDeathMark}, guide: 1, game: "a repair price, and the durability lost by dying", src: dtRepairSrc},
		{q: "Do I lose durability when I die?", want: []string{dtDeathMark}, not: []string{dtRepMark}, guide: 1, game: "dying costs durability", src: dtDeathSrc},
		{q: "Is there a repair vendor in Ratchet?", want: []string{dtRepMark}, guide: 1, game: "a town's armorer repairs", src: dtRepairSrc},
		{q: "Where can I repair my armor in Tanaris?", want: []string{dtRepMark}, guide: 1, game: "Gadgetzan's vendors repair", src: dtRepairSrc},
		{q: "Can I repair a broken item with a bandage?", not: []string{dtFeeMark}, game: "a bandage heals a player, not an item", src: axQuietSrc},
	})
}

// ---- summoning stones ----

func TestOfflineBenchmarkSummoningStones(t *testing.T) {
	dtRun(t, "summoning-stones", "Offline summoning stones: which dungeons, and the party at the entrance", []dtCase{
		{q: "Which dungeons have summoning stones?", want: []string{dtStoneMark}, guide: 1, game: "most dungeon entrances have a stone; the dataset holds no list", src: dtStoneSrc, before: true},
		{q: "Is there a summoning stone at Wailing Caverns?", want: []string{dtStoneMark, "its entrance is in The Barrens"}, guide: 1, game: "the entrance is in the Barrens", src: dtStoneSrc, before: true},
		{q: "Where is the meeting stone for Stratholme?", want: []string{dtStoneMark, "its entrance is in Eastern Plaguelands"}, guide: 1, game: "Stratholme's entrance is in the Eastern Plaguelands", src: dtStoneSrc, before: true},
		{q: "Does Scarlet Monastery have a summoning stone?", want: []string{dtStoneMark, "its entrance is in Tirisfal Glades"}, guide: 1, game: "the entrance is in Tirisfal Glades", src: dtStoneSrc, before: true},
		{q: "Where is the summoning stone for Blackrock Spire?", want: []string{dtStoneMark, "its entrance is in Burning Steppes"}, guide: 1, game: "Blackrock Spire is entered in the Burning Steppes", src: dtStoneSrc, before: true},
		{q: "How do I summon my friends to Blackrock Depths?", want: []string{dtStoneMark, "its entrance is in Searing Gorge"}, guide: 1, game: "a stone or a warlock's ritual at the entrance", src: dtStoneSrc, before: true},
		{q: "Can I summon my guild to Zul'Gurub?", want: []string{dtStoneMark, "its entrance is in Stranglethorn Vale"}, guide: 1, game: "Zul'Gurub's entrance is in Stranglethorn Vale", src: dtStoneSrc, before: true},
		{q: "Do I need a warlock to summon the party into Zul'Farrak?", want: []string{dtStoneMark, "Ritual of Summoning (class_spells: learnable at level 20)"}, guide: 1, game: "a stone or a warlock's Ritual of Summoning, learned at 20", src: dtStoneSrc, before: true},
		{q: "Do warlocks have to be present for the summoning ritual?", want: []string{dtStoneMark, "Ritual of Summoning"}, guide: 1, game: "the ritual is the warlock's spell", src: dtStoneSrc, before: true},
		{q: "How do I use the summoning stone?", want: []string{dtStoneMark}, guide: 1, game: "click it with the party standing by it", src: dtStoneSrc},
		{q: "How many people do I need at the summoning stone?", want: []string{dtStoneMark}, guide: 1, game: "two players click it", src: dtStoneSrc},
		{q: "Where is the Lower Blackrock Spire summoning stone?", want: []string{dtStoneMark}, guide: 1, game: "the stone is by the entrance of Blackrock Spire", src: dtStoneSrc, before: true},
		// summoning a pet or a mount is no stone question
		{q: "How do I summon my warlock imp?", not: []string{dtStoneMark}, game: "a pet, not a party", src: axQuietSrc},
		{q: "How do I summon my mount?", not: []string{dtStoneMark}, game: "a mount, not a party", src: axQuietSrc},
	})
}

// ---- world bosses ----

func TestOfflineBenchmarkWorldBosses(t *testing.T) {
	dtRun(t, "world-bosses", "Offline world bosses: the raid each is listed under, and what the dataset lacks", []dtCase{
		{q: "Where is Kazzak?", want: []string{dtBossMark, "Lord Kazzak is an encounter of The Tainted Scar (raid, 40 players)"}, guide: 1, game: "Lord Kazzak stands in the Blasted Lands", src: dtBossSrc, data: "the dataset names no zone for a world boss", before: true},
		{q: "Where do I find Azuregos?", want: []string{dtBossMark, "Azuregos is an encounter of Storm Cliffs (raid, 40 players)"}, guide: 1, game: "Azuregos stands in Azshara", src: dtBossSrc, data: "the dataset names no zone for a world boss", before: true},
		{q: "Where do the Emerald Dragons spawn?", want: []string{dtBossMark, "Emeriss is an encounter of Nightmare Grove (raid", "Ysondre is an encounter of Nightmare Grove"}, not: []string{dtRareMark}, guide: 1, game: "the four dragons of Nightmare stand in Duskwood, the Hinterlands, Ashenvale and Feralas", src: dtBossSrc, data: "the dataset names no zone for a world boss", before: true},
		{q: "Which zones have world bosses?", want: []string{dtBossMark, "Lord Kazzak is an encounter", "Azuregos is an encounter", "Taerar is an encounter"}, guide: 1, game: "six world bosses: Azuregos, Lord Kazzak and the four dragons", src: dtBossSrc, data: "the dataset names no zone for a world boss", before: true},
		{q: "Is Azuregos a raid boss?", want: []string{dtBossMark, "Azuregos is an encounter of Storm Cliffs (raid"}, guide: 1, game: "a 40-player world boss", src: dtBossSrc, before: true},
		{q: "How many players do I need for Kazzak?", want: []string{dtBossMark, "(raid, 40 players)"}, guide: 1, game: "Lord Kazzak is a 40-player boss", src: dtBossSrc, before: true},
		{q: "Where is Taerar?", want: []string{dtBossMark, "Taerar is an encounter of Nightmare Grove"}, guide: 1, game: "Taerar stands in Ashenvale after the dragons wake", src: dtBossSrc, data: "the dataset names no zone for a world boss", before: true},
		{q: "How many world bosses are there?", want: []string{dtBossMark, "Emeriss", "Lethon", "Ysondre"}, guide: 1, game: "six", src: dtBossSrc, before: true},
		{q: "When does Lord Kazzak respawn?", want: []string{dtWBLine, "no zone, level, respawn time"}, not: []string{dtRareMark}, guide: 1, game: "a long respawn; the dataset holds no timer", src: dtBossSrc, data: "the dataset holds no respawn timer for a world boss", before: true},
		{q: "What level is Azuregos?", want: []string{dtWBLine}, guide: 1, game: "level 60 elite", src: dtBossSrc, data: "the dataset holds no creature row for a world boss", before: true},
		{q: "What does Azuregos drop?", want: []string{dtWBLine}, guide: 1, game: "the Mantle of the Dawn and Azuresong Mageblade among others", src: dtBossSrc, data: "the dataset links no creature to the encounter, so holds no loot", before: true},
		{q: "Can I solo a world boss?", want: []string{dtWBLine}, guide: 1, game: "no: a 40-player encounter", src: dtBossSrc, before: true},
		{q: "When do the Dragons of Nightmare spawn?", want: []string{dtWBLine}, not: []string{dtRareMark}, guide: 1, game: "a long respawn; the dataset holds no timer", src: dtBossSrc, data: "the dataset holds no respawn timer for a world boss", before: true},
		// a boss of a dungeon is no world boss
		{q: "Where is Ragnaros?", not: []string{dtBossMark, dtWBLine}, game: "a raid boss, not a world boss", src: axQuietSrc},
	})
}

// ---- the data findings ----

func TestOfflineBenchmarkDeathRestedRepairSummonWorldBossDataFindings(t *testing.T) {
	var out []benchRow
	for _, g := range []struct{ what, game, src string }{
		{"the position of each graveyard and spirit healer, and which graveyard a zone sends a ghost to", "a graveyard and spirit healer in each zone, such as Darkshire and Raven Hill in Duskwood", dtDeathSrc},
		{"resurrection sickness: its length, level and stat penalty; the durability lost by dying or at a spirit healer", "sickness for resurrecting at a spirit healer, scaled by level; a durability loss on death", dtDeathSrc},
		{"what a resurrection spell restores, costs and casts in, and whether it can be cast in combat", "Rebirth is the one cast in combat; the others need no combat", dtResSrc},
		{"the rested XP rate, bonus, cap and the places it builds", "rested XP builds while logged out, faster at an inn or in a capital, and doubles kill XP up to a cap of a level and a half", dtRestedSrc},
		{"an item's durability, the repair price and rate, a repair discount and which vendors repair", "every armorer, weaponsmith and many vendors repair; the price rises with the item's level and the damage", dtRepairSrc},
		{"a summoning stone row, its position and which dungeons have one", "most dungeon entrances have a stone; two players click it to summon the party", dtStoneSrc},
		{"a world boss's zone, spawn point, level, respawn timer and loot: no creature is linked to its encounter", "Lord Kazzak in the Blasted Lands, Azuregos in Azshara, the dragons in four zones", dtBossSrc},
		{"the player cap of Nightmare Grove, and an entrance zone for The Tainted Scar, Storm Cliffs, Nightmare Grove and Emerald Dream", "Nightmare Grove is a 40-player encounter; each stands in an open-world zone", dtBossSrc},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, g.src, "differ (data): the dataset holds no such row, so the advisor says so and names none"})
	}
	finish(t, "advice-death-rested-repair-summon-worldboss-data", "Offline corpse run, resurrection, rested XP, repair, summoning stone and world boss: what the dataset does not hold", out)
}
