package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/farm"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline item-source benchmark for gear: what the advisor puts before the model, or what its tools say, when a player asks which creature drops an item, how likely the drop is, whether an item is a
// world drop, who sells a piece of gear, which quest rewards a piece, and what upgrade a level and a slot get, beside the dataset's rows and the Forever guides, with no network. It reads the places, advice,
// sources, drops, usability, upgrades and consumables snapshots together. The dataset holds a creature's drops and kills (loot_sources) and a vendor's offers (vendor_sources, the vendor's npc id, no name),
// and no drop table, no world drop flag, no boss link, and no quest reward row at all; so a question the rows cannot answer must carry the line that says so and let a guide page be read, and a source the
// rows do hold must be worded as what it is: a vendor is no drop, a quest reward is no drop, a share of nine kills is no fixed chance. A difference the dataset's own rows cause is marked "(data)". A row
// marked "before" gave the model a wrong line, no line or no guide page, or worded a source wrongly, before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	dgDropSrc   = "dataset loot_sources (source_kind creature: drops, kills), npcs (name, no zone); no drop table; game: a creature's loot table and a drop's chance are on the Warcraft Wiki creature and item pages (Forever guides for the leveling picks)"
	dgChanceSrc = "dataset loot_sources (drops, kills per creature: a share players saw, not the game's table); game: a drop's chance is a fixed percentage on the Warcraft Wiki item page"
	dgWorldSrc  = "dataset loot_sources (creatures that carry an item), items (quality, binding), no world drop flag; game: a world drop is carried by many creatures of the level range (Warcraft Wiki, Loot)"
	dgVendorSrc = "dataset vendor_sources and loot_sources (source_kind sold by: the vendor's npc id and the price; npcs holds no name or zone for them); game: the vendor and its town are on the Warcraft Wiki item page"
	dgQuestSrc  = "dataset loot_sources (source_kind quest reward: none in the build), quests_observed (title, level, side); game: a quest's reward items are on the Warcraft Wiki quest page and in the Forever guides"
	dgUpSrc     = "dataset items (item_level, required_level, class and armor type, slot) and loot_sources against the finder's rules (docs/gear.md)"
	dgQuietSrc  = "no such question: the line must not be added"

	dgDropMark  = "Drop chances and world drops:"
	dgBossMark  = "Boss and raid loot:"
	dgQuestMark = "Quest-line rewards and faction choices:"
	dgRewMark   = "Quest rewards:"
)

var (
	dgOnce  sync.Once
	dgCache store.DataStore
)

// dgStore reads the snapshots that hold the rows these questions touch.
func dgStore() store.DataStore {
	dgOnce.Do(func() {
		dgCache = isUnion{store.NewDir(qbPlacesDir), store.NewDir(qbAdviceDir), store.NewDir(srcDir), store.NewDir(rdDir), store.NewDir(usabDir), store.NewDir("../../testdata/upgrades_snapshot"), store.NewDir("../../testdata/consumables_snapshot")}
	})
	return dgCache
}

// dgFacts is every facts line the advisor adds for a question of this benchmark's kinds, in the order the ask path adds them.
func dgFacts(q string) string {
	ds := dgStore()
	c := levChar("WARRIOR", 30)
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.ItemTooltipFacts(ds, q), ask.ItemSlotFacts(ds, q), ask.LootRollFacts(c, ds, q), ask.CreatureFacts(ds, q), ask.BossLootFacts(ds, q), ask.WorldBossFacts(ds, q),
		ask.NamedQuestFacts(ds, q), ask.QuestRewardFacts(c, ds, nil, q), ask.GuideGapFacts(q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func dgRun(t *testing.T, area, title string, cases []mxCase) {
	t.Helper()
	mxRunWith(t, dgFacts, area, title, cases)
}

func TestOfflineBenchmarkDropSourceWhoDrops(t *testing.T) {
	d := "the dataset names no creature for most drops and no boss for any"
	dgRun(t, "gear-drop-source", "Offline item drop source: which creature or boss drops a piece of gear", []mxCase{
		{q: "Which mob drops Pendant of Myzrael?", guide: 1, game: "the Pendant of Myzrael drops from Myzrael in the Arathi Highlands", src: dgDropSrc, data: "the dataset holds one unnamed creature row for it", before: true},
		{q: "Who drops [Pendant of Myzrael]?", guide: 1, game: "Myzrael drops the pendant", src: dgDropSrc, data: "the dataset holds one unnamed creature row for it", before: true},
		{q: "What mob drops Heavy Bronze Lockbox?", guide: 1, game: "a lockbox is a drop of many creatures", src: dgDropSrc, data: d},
		{q: "What creature drops Silk Cloth?", guide: 1, game: "silk cloth is dropped by humanoids of level 20 to 40", src: dgDropSrc, data: d},
		{q: "Where does Pendant of Myzrael drop?", guide: 1, game: "the pendant drops from Myzrael", src: dgDropSrc, data: "the dataset holds one unnamed creature row for it"},
		{q: "Which boss drops the best helm for a level 30 warrior?", want: []string{dgBossMark}, guide: 1, game: "a dungeon boss's loot is on the dungeon's page", src: dgDropSrc, data: d},
		{q: "Does Pendant of Myzrael drop from a boss or a regular mob?", want: []string{dgBossMark, "1 drop in 9 kills"}, guide: 1, game: "Myzrael is a rare elite, no dungeon boss", src: dgDropSrc, data: d, before: true},
		{q: "What drops in Scarlet Monastery for a rogue?", guide: 1, game: "the dungeon's loot for a rogue is in the guides", src: dgDropSrc, data: d},
	})
}

func TestOfflineBenchmarkDropChanceSample(t *testing.T) {
	d := "the dataset holds the share players saw on a few kills, not the game's fixed chance"
	dgRun(t, "gear-drop-chance", "Offline drop chance: the share of kills the data holds and the question kinds that ask for it", []mxCase{
		{q: "What is the drop chance for Pendant of Myzrael?", want: []string{dgDropMark}, guide: 1, game: "a fixed chance on the item page", src: dgChanceSrc, data: d},
		{q: "How many kills does it take to get Pendant of Myzrael?", want: []string{dgDropMark}, guide: 1, game: "the number of kills depends on a fixed chance", src: dgChanceSrc, data: d, before: true},
		{q: "What are my odds of getting Pendant of Myzrael from a kill?", want: []string{dgDropMark}, guide: 1, game: "a fixed chance", src: dgChanceSrc, data: d, before: true},
		{q: "How many runs until the helm drops?", want: []string{dgDropMark}, guide: 1, game: "a fixed chance", src: dgChanceSrc, data: d},
		{q: "Is Pendant of Myzrael a guaranteed drop?", want: []string{dgDropMark}, guide: 1, game: "no gear is guaranteed from Myzrael", src: dgChanceSrc, data: d},
		{q: "What percent of Myzrael kills drop the pendant?", want: []string{dgDropMark}, guide: 1, game: "a fixed chance on the item page", src: dgChanceSrc, data: d},
		{q: "Is the drop rate for rare items higher in dungeons?", want: []string{dgDropMark}, guide: 1, game: "boss loot is a fixed table", src: dgChanceSrc, data: d},
		// a vendor's price is no chance
		{q: "How much does a vendor pay for Linen Cloth?", not: []string{dgDropMark}, guide: -1, game: "a sell price, not a drop", src: dgQuietSrc},
	})
}

func TestOfflineBenchmarkWorldDropAnswers(t *testing.T) {
	d := "the dataset holds no world drop flag"
	dgRun(t, "gear-world-drop", "Offline world drops: the question kinds and what the data holds", []mxCase{
		{q: "Is Linen Cloth a world drop?", want: []string{dgDropMark}, guide: 1, game: "Linen Cloth drops from many humanoids", src: dgWorldSrc, data: d},
		{q: "Which green items are world drops at level 30?", want: []string{dgDropMark}, guide: 1, game: "green gear drops from any creature of the level range", src: dgWorldSrc, data: d},
		{q: "What blue world drops can I get at level 40?", want: []string{dgDropMark}, guide: 1, game: "rare world drops are carried by many creatures", src: dgWorldSrc, data: d},
		{q: "Are there any world drop epics in classic?", want: []string{dgDropMark}, guide: 1, game: "a few epics are world drops", src: dgWorldSrc, data: d},
		{q: "Is Pendant of Myzrael a world drop?", want: []string{dgDropMark}, guide: 1, game: "it is a drop of one rare creature", src: dgWorldSrc, data: d},
		{q: "Can a green item drop off any mob?", want: []string{dgDropMark}, guide: 1, game: "green gear is a random drop of creatures in its level range", src: dgWorldSrc, data: d, before: true},
		{q: "Do all mobs drop green items?", want: []string{dgDropMark}, guide: 1, game: "green gear is a random drop of creatures in its level range", src: dgWorldSrc, data: d, before: true},
		{q: "Are bind on equip items always world drops?", want: []string{dgDropMark}, guide: 1, game: "a bind on equip item may be a world drop, a crafted piece or a boss drop", src: dgWorldSrc, data: d},
	})
}

func TestOfflineBenchmarkVendorGearAnswers(t *testing.T) {
	d := "the dataset names no vendor or town for the offers it holds"
	dgRun(t, "gear-vendor-sold", "Offline vendor-sold gear: where to buy a piece, who sells it and what can be bought at a level", []mxCase{
		{q: "Where can I buy Chainmail Belt?", guide: 1, game: "a Chainmail Belt is sold by an armor vendor", src: dgVendorSrc, data: d, before: true},
		{q: "Who sells Chainmail Belt?", guide: 1, game: "an armor vendor sells it", src: dgVendorSrc, data: d, before: true},
		{q: "Can I buy Scalemail Pants from a vendor?", guide: 1, game: "an armor vendor sells it", src: dgVendorSrc, data: d, before: true},
		{q: "Is Scalemail Boots sold by a vendor?", guide: 1, game: "an armor vendor sells it", src: dgVendorSrc, data: d, before: true},
		{q: "What armor can I buy from a vendor at level 30?", guide: 1, game: "armor vendors sell a range of white and green armor", src: dgVendorSrc, data: d, before: true},
		{q: "Is there a vendor that sells weapons for a level 12 warrior?", guide: 1, game: "weapon vendors sell weapons of each type", src: dgVendorSrc, data: d, before: true},
		{q: "Is it better to buy gear from a vendor or get it from a dungeon at level 24?", guide: 1, game: "a dungeon drop is usually better than a vendor's white gear", src: dgVendorSrc, data: d, before: true},
		// a recipe's vendor and a material's vendor keep their own lines
		{q: "Where do I buy Silken Thread?", guide: 1, game: "thread is sold by a tailoring supply vendor", src: dgVendorSrc, data: d},
	})
}

func TestOfflineBenchmarkQuestRewardGearAnswers(t *testing.T) {
	d := "the dataset holds no quest reward row"
	dgRun(t, "gear-quest-reward", "Offline quest reward gear: which quest rewards a piece and whether it beats the worn one", []mxCase{
		{q: "What quest rewards boots at level 20?", want: []string{dgQuestMark}, guide: 1, game: "quest rewards are on the quest pages", src: dgQuestSrc, data: d, before: true},
		{q: "Is there a quest reward that is better than my helm at level 30?", want: []string{dgQuestMark}, guide: 1, game: "quest rewards are on the quest pages", src: dgQuestSrc, data: d, before: true},
		{q: "Which quest gives a chest piece for a level 20 warrior?", want: []string{dgRewMark}, guide: 1, game: "quest rewards are on the quest pages", src: dgQuestSrc, data: d},
		{q: "Which quest gives me a weapon upgrade at level 15?", want: []string{dgRewMark}, guide: 1, game: "quest rewards are on the quest pages", src: dgQuestSrc, data: d},
		{q: "Should I take the quest reward or buy from the vendor?", want: []string{dgQuestMark}, guide: 1, game: "a quest reward is free, a vendor's gear costs gold", src: dgQuestSrc, data: d, before: true},
		{q: "Is Pendant of Myzrael a quest reward?", guide: 1, game: "it is a creature drop", src: dgQuestSrc, data: d, before: true},
		{q: "What quest reward ring should a level 25 rogue pick?", want: []string{dgQuestMark}, guide: 1, game: "quest rewards are on the quest pages", src: dgQuestSrc, data: d, before: true},
	})
}

// ---- the sources the upgrade finder words ----

var dgVendorGear = []struct {
	item, slot string
	level      int
}{{"Scalemail Pants", "legs", 20}, {"Scalemail Boots", "feet", 20}, {"Scalemail Gloves", "hands", 20}, {"Battle Axe", "mainhand", 20}, {"Double Axe", "mainhand", 20}, {"Hatchet", "mainhand", 20}}

// dgCandidate is the finder's candidate for the item in the slot, for a character with nothing worn.
func dgCandidate(t *testing.T, ds store.DataStore, class string, level int, slot string, id int64) gear.Candidate {
	t.Helper()
	res, err := gear.Find(levChar(class, level), ds, "", gear.Options{Slot: slot, Limit: 300})
	if err != nil {
		t.Fatal(err)
	}
	for _, cd := range res.Slots[slot] {
		if cd.Item.ID == id {
			return cd
		}
	}
	t.Fatalf("item %d is not a candidate of %s level %d in %s", id, class, level, slot)
	return gear.Candidate{}
}

func dgSoldRows(t *testing.T, ds store.DataStore, id int64) int {
	t.Helper()
	seen := map[int64]bool{}
	for _, r := range mbRows(t, ds, "loot_sources", "item_id", id) {
		if text(r["source_kind"]) == "sold by" {
			seen[num(r["source_id"])] = true
		}
	}
	return len(seen)
}

func TestOfflineBenchmarkGearVendorSourceWording(t *testing.T) {
	ds := dgStore()
	var out []benchRow
	for _, tc := range dgVendorGear {
		id := num(rowByName(t, ds, "items", tc.item)["id"])
		cd := dgCandidate(t, ds, "WARRIOR", tc.level, tc.slot, id)
		rows := dgSoldRows(t, ds, id)
		var lines []string
		seen := map[string]bool{}
		bad := ""
		for _, s := range cd.Sources {
			l := s.String()
			lines = append(lines, l)
			if seen[l] {
				bad = "the same vendor line is said twice: " + l
			}
			seen[l] = true
			if strings.Contains(l, "drop chance") {
				bad = "a vendor is called a drop: " + l
			}
		}
		if rows > 1 && bad == "" && !strings.Contains(strings.Join(lines, "|"), fmt.Sprintf("%d vendors", min(rows, 99))) {
			bad = fmt.Sprintf("%d vendors sell it and the line does not say so", rows)
		}
		out = append(out, prRow(fmt.Sprintf("Where do I buy %s? (level %d warrior, %s upgrade)", tc.item, tc.level, tc.slot), strings.Join(lines, " | "),
			fmt.Sprintf("%d vendor rows, none named: one line saying %d vendors sell it", rows, rows), dgVendorSrc, rows > 1, bad))
	}
	finish(t, "gear-vendor-source-wording", "Offline upgrade sources: vendors the dataset does not name are said once", out)
}

func TestOfflineBenchmarkGearDropChanceSample(t *testing.T) {
	ds := dgStore()
	var out []benchRow
	id := num(rowByName(t, ds, "items", "Pendant of Myzrael")["id"])
	cd := dgCandidate(t, ds, "WARRIOR", 30, "neck", id)
	var lines []string
	for _, s := range cd.Sources {
		lines = append(lines, s.String())
	}
	line := strings.Join(lines, " | ")
	rows := mbRows(t, ds, "loot_sources", "item_id", id)
	drops, kills := num(rows[0]["drops"]), num(rows[0]["kills"])
	want := fmt.Sprintf("%d drop in %d kills", drops, kills)
	bad := ""
	if !strings.Contains(line, "11.1%") || !strings.Contains(line, want) {
		bad = "the chance is given as a fixed percentage with no count of the kills it comes from"
	}
	out = append(out, prRow("What is the drop chance of Pendant of Myzrael? (level 30 warrior, neck upgrade)", line, fmt.Sprintf("%d drop in %d kills seen by players: %.1f%% on a small sample, said with the kills", drops, kills, 100*float64(drops)/float64(kills)), dgChanceSrc, true, bad))
	finish(t, "gear-drop-chance-sample", "Offline upgrade sources: a drop share is said with the kills it comes from", out)
}

// dgQuestStore holds one quest reward row for an item: the build holds none, so the case composes one, with a real quest of the dataset.
type dgQuestStore struct {
	store.DataStore
	item, quest int64
}

func (s dgQuestStore) Filter(table string, rg ...store.Range) ([]store.Row, error) {
	rows, err := s.DataStore.Filter(table, rg...)
	if table == "loot_sources" && len(rg) == 1 && rg[0].Column == "item_id" && num(rg[0].Min) == s.item {
		rows = append(rows, store.Row{"source_kind": "quest reward", "source_id": s.quest, "item_id": s.item, "kills": int64(0), "drops": int64(0), "tier": "settled"})
	}
	return rows, err
}

func TestOfflineBenchmarkGearQuestRewardSource(t *testing.T) {
	base := dgStore()
	var out []benchRow
	for _, tc := range []struct {
		item, slot string
		level      int
		quest      int64
		title      string
	}{{"Chainmail Belt", "waist", 20, 9, "The Killing Fields"}, {"Chainmail Bracers", "wrist", 20, 20, "Blackrock Menace"}} {
		id := num(rowByName(t, base, "items", tc.item)["id"])
		q := mbRows(t, base, "quests_observed", "quest_id", tc.quest)
		if len(q) == 0 || text(q[0]["title"]) != tc.title {
			t.Fatalf("quest %d: the snapshot holds %v, the case names %q", tc.quest, q, tc.title)
		}
		ds := dgQuestStore{base, id, tc.quest}
		cd := dgCandidate(t, ds, "WARRIOR", tc.level, tc.slot, id)
		var lines []string
		bad := ""
		for _, s := range cd.Sources {
			l := s.String()
			lines = append(lines, l)
			if s.Kind == "quest reward" {
				switch {
				case strings.Contains(l, "drop chance") || strings.Contains(l, "kills"):
					bad = "a quest reward is called a drop: " + l
				case !strings.Contains(l, tc.title):
					bad = "the quest is not named: " + l
				case strings.Contains(l, fmt.Sprint(tc.quest)) || strings.Contains(l, "zone unknown"):
					bad = "a bare quest id or a zone is given for a quest reward: " + l
				}
			}
		}
		out = append(out, prRow(fmt.Sprintf("Which quest rewards %s? (level %d warrior, %s upgrade)", tc.item, tc.level, tc.slot), strings.Join(lines, " | "), fmt.Sprintf("a reward of the quest %q (quests_observed title), no drop chance, no id", tc.title), dgQuestSrc, true, bad))
	}
	finish(t, "gear-quest-reward-source", "Offline upgrade sources: a quest reward is named as one", out)
}

func TestOfflineBenchmarkFarmSpotsNotADrop(t *testing.T) {
	base := dgStore()
	var out []benchRow
	type tcase struct {
		item  string
		ds    store.DataStore
		want  []string
		label string
	}
	chainID := num(rowByName(t, base, "items", "Chainmail Belt")["id"])
	cases := []tcase{
		{"Chainmail Belt", base, []string{"sells it"}, "sold by a vendor"},
		{"Scalemail Pants", base, []string{"vendors sell it"}, "sold by vendors"},
		{"Hatchet", base, []string{"vendors sell it"}, "sold by vendors"},
		{"Chainmail Bracers", dgQuestStore{base, num(rowByName(t, base, "items", "Chainmail Bracers")["id"]), 20}, []string{"a quest rewards it"}, "a quest reward"},
	}
	_ = chainID
	c := levChar("WARRIOR", 20)
	for _, tc := range cases {
		id := num(rowByName(t, tc.ds, "items", tc.item)["id"])
		spots := farm.Spots(c, tc.ds, id)
		crafted := farm.Crafted(tc.ds, id)
		got := farm.Render(tc.item, spots, crafted, 5) + farm.Elsewhere(tc.ds, id)
		bad := ""
		if len(spots) != 0 {
			t.Fatalf("%s: the case needs an item no creature drops", tc.item)
		}
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				bad = "the answer says no creature drops it and not that it is " + tc.label + " (" + w + ")"
			}
		}
		out = append(out, prRow(fmt.Sprintf("Where does %s drop? (level 20 warrior, farm spots)", tc.item), strings.ReplaceAll(got, "\n", " / "), "no creature or object drops it; it is "+tc.label+" (loot_sources rows)", dgDropSrc, true, bad))
	}
	finish(t, "gear-farm-spots-not-a-drop", "Offline farm spots: an item no creature drops says where it comes from", out)
}

func TestOfflineBenchmarkGearUpgradeByLevelAndSlot(t *testing.T) {
	ds := dgStore()
	var out []benchRow
	for _, tc := range []struct {
		class, slot string
		level       int
	}{{"WARRIOR", "legs", 20}, {"WARRIOR", "feet", 20}, {"WARRIOR", "waist", 20}, {"MAGE", "back", 20}, {"ROGUE", "mainhand", 20}, {"PRIEST", "neck", 40}} {
		res, err := gear.Find(levChar(tc.class, tc.level), ds, "", gear.Options{Slot: tc.slot, Limit: 3})
		if err != nil {
			t.Fatal(err)
		}
		bad := ""
		var lines []string
		for _, cd := range res.Slots[tc.slot] {
			lines = append(lines, cd.Describe())
			if cd.Item.ReqLevel > tc.level+2 {
				bad = fmt.Sprintf("%s needs level %d, the character is level %d", cd.Item.Name, cd.Item.ReqLevel, tc.level)
			}
			if len(cd.Sources) == 0 && cd.Craft == nil && cd.Vendor == nil && !strings.Contains(cd.Describe(), "source unknown") {
				bad = cd.Item.Name + " has no source and does not say so"
			}
		}
		if len(lines) == 0 {
			bad = "no upgrade is offered for an empty slot"
		}
		out = append(out, prRow(fmt.Sprintf("What upgrade can a level %d %s get for the %s slot?", tc.level, strings.ToLower(tc.class), tc.slot), strings.Join(lines, " | "), "an item the class can wear, within two levels, with its source or \"source unknown\" said", dgUpSrc, false, bad))
	}
	finish(t, "gear-upgrade-level-slot", "Offline upgrades by level and slot: each is obtainable and says where from", out)
}

var _ = character.Character{}
