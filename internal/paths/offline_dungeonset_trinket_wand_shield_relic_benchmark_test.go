package paths_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline slot-gear benchmark: what the advisor puts before the model when a player asks about a dungeon set and its bonus, a trinket, a wand, a shield or a class relic, who may equip each and where
// each comes from, beside the dataset's rows and the Forever guides, with no network. The dataset holds a set only as a name and its member items (item_sets), an item's slot, subclass, level, binding and
// class limit (items), the weapon skills a class may learn (weapon_skills) and the creatures that carry an item (loot_sources); it holds no set bonus, no piece threshold, no set source, no trinket or relic
// effect, no relic ranking and no boss link, and the shield and relic rules are the advisor's own class table. So a question the rows cannot answer must carry the line that says so and let a guide page be
// read, and a question the rows can answer (a wand's level, a shield's class, a relic's class limit) must carry the row's value. A difference the dataset's own gap causes is marked "(data)". A row marked
// "before" gave the model a wrong line, no line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	gsSetSrc    = "dataset item_sets (set id, name, member item: no bonus, threshold, tier or source), items (slot, class limit); game: a dungeon set's pieces, bonus and source are on its Forever item set page"
	gsTrinkSrc  = "dataset items (slot 12: level, binding, class limit; no on-use or proc effect, no cooldown), loot_sources; game: a trinket takes either of two trinket slots and its effect is on its Forever item page"
	gsWandSrc   = "dataset items (class 2, subclass 19, slot ranged: level, binding), weapon_skills (Wands by class); game: priests, mages and warlocks use wands (Warcraft Wiki, Wand; Forever class guides)"
	gsShieldSrc = "dataset items (class 4, subclass 6: level, binding), advisor class armor table (gear.ArmorLadder: shield or none); game: warriors, paladins and shamans carry shields (Forever class guides)"
	gsRelicSrc  = "dataset items (class 4, subclass 7 libram, 8 idol, 9 totem: slot relic, class limit; no relic effect), advisor class relic rule; game: a paladin holds a libram, a druid an idol, a shaman a totem in the ranged slot (Warcraft Wiki, Relic)"
	gsEquipSrc  = "dataset items (slot, class limit, level), weapon_skills, advisor class rules; game: an item's slot and class limit decide who may wear it (Warcraft Wiki, Equipment slot)"

	gsSet   = "Item set bonuses:"
	gsBest  = "Best in slot gear:"
	gsBoss  = "Boss and raid loot:"
	gsTrink = "Trinkets and on-use item cooldowns:"
	gsFit   = "Who can use a linked item"
)

var (
	gsOnce  sync.Once
	gsCache store.DataStore
)

// gsStore reads every snapshot that holds the rows these questions touch.
func gsStore() store.DataStore {
	gsOnce.Do(func() {
		gsCache = isUnion{store.NewDir(itemsDir), store.NewDir(usabDir), store.NewDir(qbPlacesDir), store.NewDir(qbAdviceDir), store.NewDir(srcDir), store.NewDir(rdDir),
			store.NewDir("../../testdata/upgrades_snapshot"), store.NewDir("../../testdata/world_snapshot"), store.NewDir("../../testdata/consumables_snapshot"), store.NewDir("../../testdata/gating_snapshot")}
	})
	return gsCache
}

// gsFacts is every facts line the advisor adds for a question of these kinds, in the order the ask path adds them, for a level 40 character of the class.
func gsFacts(q, class string) string {
	ds := gsStore()
	c := levChar(class, 40)
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.ItemTooltipFacts(ds, q), ask.ItemSlotFacts(ds, q), ask.LootRollFacts(c, ds, q), ask.SetFacts(ds, q), ask.CreatureFacts(ds, q), ask.BossLootFacts(ds, q),
		ask.ProficiencyFacts(c, ds, q), ask.ItemFitFacts(ds, q), ask.WeaponFacts(c, ds, q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

type gsCase struct {
	q, class  string // class is the character's; "" is a warrior
	want, not []string
	guide     int // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own gap leaves the game's value unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

func gsRun(t *testing.T, area, title string, cases []gsCase) {
	t.Helper()
	for i := range cases {
		if cases[i].class == "" {
			cases[i].class = "WARRIOR"
		}
	}
	mx := make([]mxCase, len(cases))
	class := map[string]string{}
	for i, tc := range cases {
		mx[i] = mxCase{q: tc.q, want: tc.want, not: tc.not, guide: tc.guide, game: tc.game, src: tc.src, data: tc.data, before: tc.before}
		class[tc.q] = tc.class
	}
	mxRunWith(t, func(q string) string { return gsFacts(q, class[q]) }, area, title, mx)
}

func TestOfflineBenchmarkDungeonSetAnswers(t *testing.T) {
	d := "the dataset holds no set bonus, threshold or source"
	gsRun(t, "slotgear-dungeon-set", "Offline dungeon sets: pieces, bonus, source, who wears them and whether they are worth it", []gsCase{
		{q: "Which dungeon drops the Dreadmist Raiment set?", class: "WARLOCK", want: []string{gsSet, "Dreadmist Raiment (set 183)"}, not: []string{"Not in the data:"}, guide: 1, game: "the set's dungeon is on its item set page", src: gsSetSrc, data: d, before: true},
		{q: "What does the Dreadmist Raiment set bonus give?", class: "WARLOCK", want: []string{gsSet, "Dreadmist Raiment (set 183)"}, guide: 1, game: "the bonus is on its item set page", src: gsSetSrc, data: d},
		{q: "How many pieces of the Dreadmist set do I need for the bonus?", class: "WARLOCK", want: []string{gsSet}, guide: 1, game: "a bonus applies from its piece count", src: gsSetSrc, data: d},
		{q: "What is dungeon set 1?", want: []string{gsSet}, guide: 1, game: "the first dungeon set tier is one set per class", src: gsSetSrc, data: d, before: true},
		{q: "Which class wears the Dreadmist Raiment set?", want: []string{"Dreadmist Raiment (set 183)"}, guide: 1, game: "the Dreadmist Raiment set is for warlocks", src: gsSetSrc, data: "the dataset's pieces are not in its items table, so no class limit is held", before: true},
		{q: "What are the pieces of the Garb of Thero-shan set?", want: []string{"Garb of Thero-shan (set 221): 6 pieces in the dataset", "only rogues"}, game: "a rogue's set of six pieces", src: gsSetSrc},
		{q: "Is the Deathbone Guardian set worth wearing at level 40?", want: []string{gsSet}, guide: 1, game: "worth is a guide's judgement of the set's bonus", src: gsSetSrc, data: d, before: true},
		{q: "Do set bonuses stack if I wear two different sets?", want: []string{gsSet}, not: []string{"Stack size:"}, guide: 1, game: "each set's bonus applies on its own piece count", src: gsSetSrc, data: d, before: true},
		{q: "What are the tier 0 sets?", want: []string{gsSet}, guide: 1, game: "the tier 0 sets are the class dungeon sets", src: gsSetSrc, data: d},
		{q: "Where do I get the Deathbone Guardian set?", want: []string{"Deathbone Guardian (set 124)"}, guide: 1, game: "the set drops in a dungeon", src: gsSetSrc, data: d},
		{q: "Which pieces does the Stormshroud Armor set have?", want: []string{"Stormshroud Armor (set 142): 4 pieces"}, not: []string{gsSet}, game: "four crafted leather pieces", src: gsSetSrc},
		{q: "Which dungeon set is best for a level 40 warrior?", want: []string{gsSet}, guide: 1, game: "the class guides list sets by level", src: gsSetSrc, data: d, before: true},
	})
}

func TestOfflineBenchmarkTrinketAnswers(t *testing.T) {
	gsRun(t, "slotgear-trinket", "Offline trinkets: slots, effects, sources and who may wear one", []gsCase{
		{q: "How many trinkets can I wear?", want: []string{"two trinket slots"}, game: "two trinket slots", src: gsTrinkSrc, before: true},
		{q: "Which trinket slot does [Frozen Heart of the Mountain] use?", want: []string{"either of the two trinket slots"}, game: "either trinket slot", src: gsTrinkSrc},
		{q: "Does [Frozen Heart of the Mountain] bind when picked up?", want: []string{"Bind on Pickup"}, game: "Bind on Pickup", src: gsTrinkSrc},
		{q: "Where do I get [Frozen Heart of the Mountain]?", guide: 1, game: "the source is on its item page", src: gsTrinkSrc, data: "the dataset names no source for it"},
		{q: "What does [Frozen Heart of the Mountain] do?", guide: 1, game: "an on-use effect on its item page", src: gsTrinkSrc, data: "the dataset holds no trinket effect", before: true},
		{q: "What is the best trinket for a level 40 warrior?", want: []string{gsBest}, guide: 1, game: "a best in slot question", src: gsTrinkSrc, data: "the dataset holds no ranking"},
		{q: "What does the Insignia of the Alliance do?", want: []string{gsTrink}, guide: 1, game: "an on-use effect", src: gsTrinkSrc, data: "the dataset holds no trinket effect"},
		{q: "Can a mage use a trinket?", class: "MAGE", want: []string{"trinkets have no armor type, so any class may wear them"}, game: "any class may wear a trinket", src: gsTrinkSrc},
		{q: "Can I use [Alchemist's Stone]?", want: []string{gsFit, "a trinket", "requires level 45"}, game: "a trinket of level 45 any class may wear", src: gsTrinkSrc, before: true},
		{q: "Which trinket drops from Scarlet Monastery?", guide: 1, game: "the dungeon's loot is on its page", src: gsTrinkSrc, data: "the dataset names no boss's drops"},
		{q: "Which dungeon drops the best trinket for a rogue?", class: "ROGUE", want: []string{gsBest, gsBoss}, guide: 1, game: "a dungeon boss's loot is on its page", src: gsTrinkSrc, data: "the dataset links no boss to a creature"},
	})
}

func TestOfflineBenchmarkWandAnswers(t *testing.T) {
	gsRun(t, "slotgear-wand", "Offline wands: who may use one, the level of a wand and where to get one", []gsCase{
		{q: "Which classes can use wands?", want: []string{"Priest: can learn these weapon skills: Daggers, One-Handed Maces, Staves, Wands", "Mage: can learn these weapon skills: Daggers, One-Handed Swords, Staves, Wands", "Warlock: can learn"}, game: "priests, mages and warlocks use wands", src: gsWandSrc},
		{q: "Can a mage use a wand?", class: "MAGE", want: []string{"The class can learn: Daggers, One-Handed Swords, Staves, Wands"}, game: "a mage may learn Wands", src: gsWandSrc},
		{q: "Can a warrior use a wand?", want: []string{"The class can learn: Bows"}, not: []string{"Wands"}, game: "a warrior cannot learn Wands", src: gsWandSrc},
		{q: "Can a warrior use [Greater Magic Wand]?", want: []string{gsFit, "a wand", "Priest, Mage, Warlock"}, game: "a wand is for priests, mages and warlocks", src: gsWandSrc, before: true},
		{q: "What level do I need for [Greater Magic Wand]?", class: "MAGE", want: []string{"requires level 13"}, game: "required level 13", src: gsWandSrc},
		{q: "Who sells [Lesser Magic Wand]?", class: "MAGE", want: []string{"a vendor that sells it charges 5s 50c"}, guide: 1, game: "a vendor sells it; the town is on the item page", src: gsWandSrc, data: "the dataset names no vendor for it"},
		{q: "Where do I buy a wand?", class: "MAGE", guide: 1, game: "a wand is sold by weapon vendors and crafted by enchanters", src: gsWandSrc, data: "the dataset names no vendor"},
		{q: "What is the best wand for a level 30 priest?", class: "PRIEST", want: []string{gsBest}, guide: 1, game: "a best in slot question", src: gsWandSrc, data: "the dataset holds no ranking"},
		{q: "Which dungeon drops a wand for a warlock?", class: "WARLOCK", want: []string{gsBoss}, guide: 1, game: "a dungeon boss's loot is on its page", src: gsWandSrc, data: "the dataset links no boss to a creature"},
	})
}

func TestOfflineBenchmarkShieldAnswers(t *testing.T) {
	gsRun(t, "slotgear-shield", "Offline shields: who may carry one, a shield's level and what a shield leaves free", []gsCase{
		{q: "Can priests use shields?", class: "PRIEST", want: []string{"Cannot use a shield."}, game: "priests cannot use shields", src: gsShieldSrc},
		{q: "Can my paladin use a shield?", class: "PALADIN", want: []string{"Can carry a shield."}, game: "paladins carry shields", src: gsShieldSrc},
		{q: "Which classes can use shields?", want: []string{"Warrior: ", "Priest: ", "Can carry a shield.", "Cannot use a shield."}, game: "warriors, paladins and shamans", src: gsShieldSrc},
		{q: "At what level can a shaman equip a shield?", class: "SHAMAN", want: []string{"Can carry a shield."}, game: "a shaman carries a shield", src: gsShieldSrc, data: "the dataset holds no proficiency level"},
		{q: "Can a priest equip [Banded Buckler]?", class: "PRIEST", want: []string{gsFit, "a shield", "Warrior, Paladin, Shaman"}, game: "a priest cannot carry a shield", src: gsShieldSrc, before: true},
		{q: "What level does [Ringed Buckler] need?", want: []string{"requires level 14"}, game: "required level 14", src: gsShieldSrc},
		{q: "Can I equip a shield with a two-handed weapon?", want: []string{"takes the main hand and the off hand together"}, game: "a two-hand weapon takes both hands", src: gsShieldSrc},
		{q: "What is the best shield for a level 40 warrior?", want: []string{gsBest}, guide: 1, game: "a best in slot question", src: gsShieldSrc, data: "the dataset holds no ranking"},
		{q: "Which dungeon drops a shield for a warrior?", want: []string{gsBoss}, guide: 1, game: "a dungeon boss's loot is on its page", src: gsShieldSrc, data: "the dataset links no boss to a creature"},
	})
}

func TestOfflineBenchmarkRelicAnswers(t *testing.T) {
	r := "the dataset holds no relic effect or ranking"
	gsRun(t, "slotgear-relic", "Offline relics: the class that holds each kind, the slot and the class limit of a relic", []gsCase{
		{q: "What relic can a paladin use?", class: "PALADIN", want: []string{"takes a libram and no other relic"}, game: "a paladin holds a libram", src: gsRelicSrc, data: r},
		{q: "Can a druid use a libram?", class: "DRUID", want: []string{"takes an idol and no other relic"}, game: "a druid holds an idol, no libram", src: gsRelicSrc, data: r},
		{q: "What does a shaman put in the relic slot?", class: "SHAMAN", want: []string{"takes a totem and no other relic"}, game: "a shaman holds a totem", src: gsRelicSrc, data: r},
		{q: "Can a warrior equip a totem?", want: []string{"Has no relic slot"}, game: "a warrior has no relic slot", src: gsRelicSrc},
		{q: "Which idol should a druid use at level 40?", class: "DRUID", want: []string{"no relic can be ranked above another"}, guide: 1, game: "the class guides name the idol to carry", src: gsRelicSrc, data: r, before: true},
		{q: "What slot does [Libram of Invocation] go in?", class: "PALADIN", want: []string{"relic: the ranged slot"}, game: "a libram takes the relic slot", src: gsRelicSrc},
		{q: "Can a druid use [Libram of Invocation]?", class: "DRUID", want: []string{gsFit, "a libram", "only a paladin holds it"}, game: "only a paladin holds a libram", src: gsRelicSrc, before: true},
		{q: "Which classes can use [Tenets of the Silver Hand]?", want: []string{"only paladins can use it"}, not: []string{"Race, class and faction access:"}, game: "the relic is for paladins", src: gsRelicSrc, before: true},
		{q: "Can a rogue wear [Tenets of the Silver Hand]?", class: "ROGUE", want: []string{"only paladins can use it", gsFit}, game: "a rogue cannot use a paladin relic", src: gsRelicSrc, before: true},
		{q: "What does [Tenets of the Silver Hand] do?", class: "PALADIN", guide: 1, game: "its effect is on its item page", src: gsRelicSrc, data: r, before: true},
		{q: "Where do I get a libram?", class: "PALADIN", guide: 1, game: "a libram is a quest, crafted or dropped item", src: gsRelicSrc, data: "the dataset names no source"},
		{q: "Can a shaman wear an idol?", class: "SHAMAN", want: []string{"takes a totem and no other relic"}, game: "a shaman holds a totem, no idol", src: gsRelicSrc},
	})
}

func TestOfflineBenchmarkEquipRestrictionAnswers(t *testing.T) {
	gsRun(t, "slotgear-equip-restriction", "Offline equip limits: the off hand, a class limit and an item the class cannot learn to use", []gsCase{
		{q: "Which classes can equip a held in off-hand item?", want: []string{"Equipment slots:"}, game: "an off hand item takes the off hand slot", src: gsEquipSrc, data: "the dataset holds no per-class off hand rule"},
		{q: "Can a mage use [Orb of Mystic Insight]?", class: "MAGE", want: []string{gsFit, "held in the off hand"}, game: "an orb is held in the off hand", src: gsEquipSrc, before: true},
		{q: "What slot does [Orb of Souls] go in?", class: "WARLOCK", want: []string{"held in off hand: the off hand"}, game: "held in the off hand", src: gsEquipSrc},
	})
}
