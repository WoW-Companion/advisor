package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline spell rank, class ability unlock, totem and paladin quest, and early bag recheck: what the advisor puts in front of the model when a player asks the level a spell rank is trained at (put
// as a number, a word or a Roman numeral after the spell's name), which rank a level allows, the level a class gets a key ability, when a talent can be had, which quests teach a shaman's totems and a
// paladin's mount, and what an early bag, quiver or ammo pouch costs and holds, beside the dataset's rows (class_spells: name, rank, level; talent_nodes; items: required level, binding, buy and sell price,
// no slot count) and the game's public rules the earlier class and storage benchmarks cite (the first talent point comes at level 10; a shaman's four totem quests are at levels 4, 10, 20 and 30; a backpack holds 16 slots, the bank 24,
// a Linen Bag 6). The Forever guides the dataset records hold no class quest page of their own here: the guide the advisor reads is a live one, so a row checks that the advisor offers the guide lookup and states
// no figure the dataset lacks. A difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the model no facts or a wrong answer before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	sbRankSrc   = "dataset class_spells (name, rank, level; the lowest level of a rank); Forever class spell guides: read live"
	sbAtSrc     = "dataset class_spells (the ranks' levels: the highest rank with a level at or below the character's, and the next); Forever class spell guides: read live"
	sbUnlockSrc = "dataset class_spells (name, level; the lowest rank's level); Forever class guides: read live"
	sbTalentSrc = "dataset class_spells and talent_nodes (a talent's spell id: no tier, row or level); game: the first talent point comes at level 10 (docs/talents.md)"
	sbDualSrc   = "dataset class_spells (no Dual Wield row for any class: the advisor's own Classic Era table, warrior and hunter 20, rogue 10, shaman 40); Forever class guides: read live"
	sbTotemSrc  = "dataset class_spells (a shaman's totem spells: name, rank, level), quests_observed (no totem quest); game: the four totem quests at levels 4, 10, 20 and 30 (Earth, Fire, Water, Air); Forever shaman guides: read live"
	sbPalSrc    = "dataset class_spells (Redemption: rank, level; no Summon Warhorse row), quests_observed (no paladin class quest); game: the paladin class quests at levels 12 and 40; Forever paladin guides: read live"
	sbBagSrc    = "dataset items (Linen, Mageweave and Runecloth Bag, Light Quiver, Small Ammo Pouch: required level, binding, buy and sell price; no slot count column)"
	sbBankSrc   = "dataset items (no backpack, bank or bank slot row: nothing holds a slot count or price); game: the backpack holds 16 slots, the bank 24 and six bank bag slots are bought at rising prices; Forever guides: read live"
)

// sbCase is a question, the class and level of the character, how its facts are checked and the reference value.
type sbCase struct {
	q, class  string
	level     int
	kind      string // rank, rankat, unlock, marker
	spell     string
	rank      int
	want, not []string
	guide     bool   // the model is offered a guide page for it
	ref, src  string // the reference value (marker rows) and its source
	data      string // set when the dataset's own gap leaves the value unanswered: the row is a data finding
	before    bool
}

// sbFacts is every facts line the advisor adds for the question: the class spell, limit and quest lines, the item tooltips and the weapon lines.
func sbFacts(t *testing.T, tc sbCase) string {
	t.Helper()
	lv := tc.level
	if lv == 0 {
		lv = 60
	}
	facts := crFacts(t, tc.q, tc.class, lv)
	c := ieChar(lv)
	c.Class = tc.class
	for _, f := range []string{ask.ItemTooltipFacts(ptxStore(), tc.q), ask.WeaponFacts(c, usabStore(), tc.q)} {
		if f != "" {
			facts += "\n" + f
		}
	}
	return facts
}

func sbRun(t *testing.T, area, title string, cases []sbCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := sbFacts(t, tc)
		lv := tc.level
		if lv == 0 {
			lv = 60
		}
		bad, got, ref := "", "", tc.ref
		switch tc.kind {
		case "rank":
			rs := csrRef(t, tc.class, tc.spell)
			if len(rs) == 0 {
				t.Fatalf("%s %s: not in the snapshot", tc.class, tc.spell)
			}
			ref = fmt.Sprintf("%s %s rank %d: level %d", tc.class, tc.spell, tc.rank, rs[tc.rank])
			got = firstLineMatching(facts, tc.spell+" ("+strings.ToLower(tc.class)+")")
			if want := fmt.Sprintf("Rank %d: level %d.", tc.rank, rs[tc.rank]); !strings.Contains(got, want) {
				bad = "no " + want
			}
		case "rankat":
			rs := csrRef(t, tc.class, tc.spell)
			ranks := csrSortedRanks(rs)
			have, next := 0, 0
			for _, r := range ranks {
				if rs[r] <= lv {
					have = r
				} else if next == 0 {
					next = r
				}
			}
			want := fmt.Sprintf("At level %d the highest rank learnable is Rank %d (level %d).", lv, have, rs[have])
			ref = fmt.Sprintf("%s %s at level %d: Rank %d (level %d)", tc.class, tc.spell, lv, have, rs[have])
			if next > 0 {
				want += fmt.Sprintf(" The next, Rank %d, comes at level %d.", next, rs[next])
				ref += fmt.Sprintf("; next Rank %d at level %d", next, rs[next])
			}
			got = firstLineMatching(facts, tc.spell+" ("+strings.ToLower(tc.class)+")")
			if !strings.Contains(got, want) {
				bad = "no " + want
			}
		case "unlock":
			rs := csrRef(t, tc.class, tc.spell)
			ranks := csrSortedRanks(rs)
			if len(ranks) == 0 {
				t.Fatalf("%s %s: not in the snapshot", tc.class, tc.spell)
			}
			want := fmt.Sprintf("level %d.", rs[ranks[0]])
			if ranks[0] > 0 {
				want = fmt.Sprintf("Rank %d level %d", ranks[0], rs[ranks[0]])
			}
			ref = fmt.Sprintf("%s %s: %s", tc.class, tc.spell, want)
			got = firstLineMatching(facts, tc.spell+" ("+strings.ToLower(tc.class)+")")
			if !strings.Contains(got, want) {
				bad = "no " + want
			}
		default:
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
			if bad == "" && tc.guide && !ask.GuideLookup(tc.q) {
				bad = "no guide page is offered"
			}
			if got == "" {
				if got = firstLine(strings.TrimSpace(facts)); got == "" {
					got = "no facts line"
				}
			}
			if tc.guide {
				ref += "; a guide page is offered"
			}
			if bad == "" && tc.data != "" {
				bad = tc.data + " (data)"
			}
		}
		if got == "" {
			got = "no facts line"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- the level a spell rank is trained at ----

// TestOfflineBenchmarkSpellRankTrainingLevels: a rank asked with the Roman numeral after the spell's name, as the game writes it, or by number, and the rank a level allows.
var sbRankCases = []sbCase{
	{q: "When does a priest get Renew III?", class: "PRIEST", kind: "rank", spell: "Renew", rank: 3, src: sbRankSrc, before: true},
	{q: "At what level do I learn Fireball VI?", class: "MAGE", kind: "rank", spell: "Fireball", rank: 6, src: sbRankSrc, before: true},
	{q: "What is the level requirement for Mind Blast IV?", class: "PRIEST", kind: "rank", spell: "Mind Blast", rank: 4, src: sbRankSrc, before: true},
	{q: "At what level do priests learn Power Word: Shield rank 4?", class: "PRIEST", kind: "rank", spell: "Power Word: Shield", rank: 4, src: sbRankSrc},
	{q: "When do I learn Heroic Strike rank 5?", class: "WARRIOR", kind: "rank", spell: "Heroic Strike", rank: 5, src: sbRankSrc},
	{q: "What level is Rejuvenation rank 4 for a druid?", class: "DRUID", kind: "rank", spell: "Rejuvenation", rank: 4, src: sbRankSrc},
	{q: "When does a rogue get Backstab rank 3?", class: "ROGUE", kind: "rank", spell: "Backstab", rank: 3, src: sbRankSrc},
	{q: "What level is Flame Shock rank 3?", class: "SHAMAN", kind: "rank", spell: "Flame Shock", rank: 3, src: sbRankSrc},
	{q: "What level does a paladin learn Seal of Righteousness rank 3?", class: "PALADIN", kind: "rank", spell: "Seal of Righteousness", rank: 3, src: sbRankSrc},
	{q: "What level does a hunter learn Serpent Sting rank 5?", class: "HUNTER", kind: "rank", spell: "Serpent Sting", rank: 5, src: sbRankSrc},
	{q: "Which rank of Frostbolt do I have at level 25?", class: "MAGE", level: 25, kind: "rankat", spell: "Frostbolt", src: sbAtSrc, before: true},
	{q: "What rank of Lightning Bolt should I be using?", class: "SHAMAN", level: 30, kind: "rankat", spell: "Lightning Bolt", src: sbAtSrc, before: true},
	{q: "When do I get the next rank of Immolate?", class: "WARLOCK", level: 27, kind: "rankat", spell: "Immolate", src: sbAtSrc, before: true},
	{q: "What is the highest rank of Heroic Strike I can learn at level 3?", class: "WARRIOR", level: 3, kind: "rankat", spell: "Heroic Strike", src: sbAtSrc, before: true},
	{q: "Which rank of Moonfire do I get at level 8?", class: "DRUID", level: 8, kind: "rankat", spell: "Moonfire", src: sbAtSrc, before: true},
}

func TestOfflineBenchmarkSpellRankTrainingLevelsA(t *testing.T) {
	sbRun(t, "spell-rank-training-a", "Offline spell ranks: the level a rank is trained at", sbRankCases[:5])
}
func TestOfflineBenchmarkSpellRankTrainingLevelsB(t *testing.T) {
	sbRun(t, "spell-rank-training-b", "Offline spell ranks: the level a rank is trained at", sbRankCases[5:10])
}
func TestOfflineBenchmarkSpellRankAtLevel(t *testing.T) {
	sbRun(t, "spell-rank-at-level", "Offline spell ranks: the rank a level allows", sbRankCases[10:])
}

// ---- the level a class unlocks a key ability ----

// TestOfflineBenchmarkClassAbilityUnlockLevels: the lowest rank's level of a key ability from class_spells; a talent is no ability a character has before the first talent point, at level 10.
var sbUnlockCases = []sbCase{
	{q: "At what level does a warrior learn Taunt?", class: "WARRIOR", kind: "unlock", spell: "Taunt", src: sbUnlockSrc},
	{q: "When does a druid learn Cat Form?", class: "DRUID", kind: "unlock", spell: "Cat Form", src: sbUnlockSrc},
	{q: "When does a shaman learn Ghost Wolf?", class: "SHAMAN", kind: "unlock", spell: "Ghost Wolf", src: sbUnlockSrc},
	{q: "What level does a hunter learn Feign Death?", class: "HUNTER", kind: "unlock", spell: "Feign Death", src: sbUnlockSrc},
	{q: "What level do mages learn Blink?", class: "MAGE", kind: "unlock", spell: "Blink", src: sbUnlockSrc},
	{q: "When does a warrior get Berserker Stance?", class: "WARRIOR", kind: "unlock", spell: "Berserker Stance", src: sbUnlockSrc},
	{q: "What level does a warrior learn Whirlwind?", class: "WARRIOR", kind: "unlock", spell: "Whirlwind", src: sbUnlockSrc},
	{q: "At what level do shamans learn Reincarnation?", class: "SHAMAN", kind: "unlock", spell: "Reincarnation", src: sbUnlockSrc},
	{q: "What level do warlocks get Summon Voidwalker?", class: "WARLOCK", kind: "unlock", spell: "Summon Voidwalker", src: sbUnlockSrc},
	{q: "When can a druid shapeshift into Travel Form?", class: "DRUID", kind: "unlock", spell: "Travel Form", src: sbUnlockSrc},
	{q: "Do paladins get Divine Intervention?", class: "PALADIN", kind: "unlock", spell: "Divine Intervention", src: sbUnlockSrc},
	{q: "At what level does a paladin learn Divine Shield?", class: "PALADIN", kind: "unlock", spell: "Divine Shield", src: sbUnlockSrc},
	{q: "What level is Ice Block for a mage?", class: "MAGE", kind: "marker", want: []string{"no talent point exists before level 10", "Give no level below 10"}, not: []string{"the lowest level it can be had at."}, ref: "a talent: no talent point exists before level 10, so not at level 4 (class_spells' own level)", src: sbTalentSrc, before: true},
	{q: "At what level can a mage learn Shatter?", class: "MAGE", kind: "marker", want: []string{"no talent point exists before level 10"}, not: []string{"the lowest level it can be had at."}, ref: "a talent: no talent point exists before level 10, so not at level 1 (class_spells' own level)", src: sbTalentSrc, before: true},
	{q: "When does a warrior get dual wield?", class: "WARRIOR", kind: "marker", want: []string{"this class learns it at level 20"}, ref: "warrior learns Dual Wield at level 20 (class trainer); no class_spells row", src: sbDualSrc, data: "no Dual Wield row in the dataset's class_spells"},
	{q: "What level do rogues learn Dual Wield?", class: "ROGUE", kind: "marker", want: []string{"this class learns it at level 10"}, ref: "rogue learns Dual Wield at level 10 (class trainer); no class_spells row", src: sbDualSrc, data: "no Dual Wield row in the dataset's class_spells"},
}

func TestOfflineBenchmarkClassAbilityUnlockLevelsA(t *testing.T) {
	sbRun(t, "class-ability-unlock-a", "Offline class abilities: the level a class unlocks a key ability", sbUnlockCases[:6])
}
func TestOfflineBenchmarkClassAbilityUnlockLevelsB(t *testing.T) {
	sbRun(t, "class-ability-unlock-b", "Offline class abilities: the level a class unlocks a key ability", sbUnlockCases[6:12])
}
func TestOfflineBenchmarkClassAbilityUnlockTalentsAndDualWield(t *testing.T) {
	sbRun(t, "class-ability-unlock-c", "Offline class abilities: talents and Dual Wield", sbUnlockCases[12:])
}

// ---- shaman totem and paladin quests ----

const (
	sbNoQuest = "Class quest chains: the game data holds no class quest line"
	sbTotems  = "The shaman's totems in class_spells"
)

// TestOfflineBenchmarkTotemAndPaladinQuests: the data holds no class quest line, level or giver, so the advisor says so with no figure and offers a guide page; a totem or Redemption spell the data does hold is quoted from its row.
var sbQuestCases = []sbCase{
	{q: "What is the shaman Fire Totem quest and where is it?", class: "SHAMAN", want: []string{sbNoQuest}, guide: true, ref: "the Fire Totem quest is at level 10 (data: none)", src: sbTotemSrc, data: "no totem quest row in the dataset"},
	{q: "Where do I go for the shaman Air Totem quest?", class: "SHAMAN", want: []string{sbNoQuest}, guide: true, ref: "the Air Totem quest is at level 30 (data: none)", src: sbTotemSrc, data: "no totem quest row in the dataset"},
	{q: "What level does the shaman Water Totem quest start?", class: "SHAMAN", want: []string{sbNoQuest}, guide: true, ref: "the Water Totem quest is at level 20 (data: none)", src: sbTotemSrc, data: "no totem quest row in the dataset"},
	{q: "Which totem quest do I do at level 10 as a shaman?", class: "SHAMAN", level: 10, want: []string{sbNoQuest, sbTotems}, guide: true, ref: "the Fire Totem quest (data: none); the totem spells at or below level 10 are class_spells rows", src: sbTotemSrc, data: "no totem quest row in the dataset"},
	{q: "Do shamans need the four totem quests before level 30?", class: "SHAMAN", want: []string{sbNoQuest}, guide: true, ref: "the Earth, Fire, Water and Air quests at levels 4, 10, 20 and 30 (data: none)", src: sbTotemSrc, data: "no totem quest row in the dataset"},
	{q: "What are the shaman totem quests?", class: "SHAMAN", level: 8, want: []string{sbNoQuest}, guide: true, ref: "four quests, one for each of Earth, Fire, Water and Air (data: none)", src: sbTotemSrc, data: "no totem quest row in the dataset"},
	{q: "What level does the paladin get Redemption?", class: "PALADIN", kind: "marker", want: []string{"Redemption (paladin): Rank 1 level 12"}, guide: true, ref: "Redemption Rank 1 level 12 (class_spells)", src: sbPalSrc},
	{q: "Where do I start the paladin level 12 quest?", class: "PALADIN", level: 12, want: []string{sbNoQuest, "no NPC position"}, guide: true, ref: "the level 12 paladin class quest's giver (data: none)", src: sbPalSrc, data: "no paladin class quest or giver row in the dataset"},
	{q: "What level is the paladin warhorse quest?", class: "PALADIN", want: []string{sbNoQuest}, guide: true, ref: "the level 40 paladin class quest for Summon Warhorse (data: none)", src: sbPalSrc, data: "no paladin class quest row in the dataset"},
	{q: "At what level does a paladin learn Summon Warhorse?", class: "PALADIN", want: []string{sbNoQuest, "Riding and mounts: the game data holds no riding skill"}, guide: true, ref: "level 40 (data: no class_spells row for Summon Warhorse)", src: sbPalSrc, data: "no Summon Warhorse row in class_spells"},
	{q: "What level do shamans learn Searing Totem?", class: "SHAMAN", kind: "unlock", spell: "Searing Totem", src: sbTotemSrc},
	{q: "What level is the Earthbind Totem?", class: "SHAMAN", kind: "unlock", spell: "Earthbind Totem", src: sbTotemSrc},
}

func TestOfflineBenchmarkTotemAndPaladinQuestsA(t *testing.T) {
	sbRun(t, "totem-paladin-quests-a", "Offline class quests: shaman totem quests and paladin quests", sbQuestCases[:4])
}
func TestOfflineBenchmarkTotemAndPaladinQuestsB(t *testing.T) {
	sbRun(t, "totem-paladin-quests-b", "Offline class quests: shaman totem quests and paladin quests", sbQuestCases[4:8])
}
func TestOfflineBenchmarkTotemAndPaladinQuestsC(t *testing.T) {
	sbRun(t, "totem-paladin-quests-c", "Offline class quests: shaman totem quests and paladin quests", sbQuestCases[8:])
}

// ---- early bags, quivers and the bank ----

const sbBagFact = "Bag and bank size: the game data holds no bag slot count"

// TestOfflineBenchmarkEarlyBagAndBank: an early bag, quiver or ammo pouch named in plain words gets its price and levels from its row, which holds no slot count; the backpack, bank and bank slot sizes and prices are no row.
var sbBagCases = []sbCase{
	{q: "How much does the Linen Bag cost from a vendor?", class: "PRIEST", level: 8, want: []string{"Linen Bag: item level 5", "charges 8s (800 copper)", "holds no slot count for this bag"}, guide: true, ref: "Linen Bag: buy price 8s (800 copper), sells for 2s; slot count not in the data", src: sbBagSrc, before: true},
	{q: "What level do I need to use a Mageweave Bag?", class: "ROGUE", level: 40, want: []string{"Mageweave Bag: item level 35", "no required level listed in the data", "charges 1g (10000 copper)"}, ref: "Mageweave Bag: required level 0 (none), item level 35, buy price 1g", src: sbBagSrc, before: true},
	{q: "What does a Light Quiver cost?", class: "HUNTER", level: 10, want: []string{"Light Quiver: item level 1; requires level 1", "charges 4c (4 copper)", "holds no slot count for this bag"}, guide: true, ref: "Light Quiver: required level 1, buy price 4 copper; slot count not in the data", src: sbBagSrc, before: true},
	{q: "Is the Small Ammo Pouch soulbound?", class: "HUNTER", level: 10, want: []string{"Small Ammo Pouch: item level 1", "it binds to no one"}, ref: "Small Ammo Pouch: binding 0 (binds to no one)", src: sbBagSrc, before: true},
	{q: "How many slots does a Linen Bag have?", class: "WARRIOR", level: 10, want: []string{sbBagFact}, guide: true, ref: "6 slots (game; data: none)", src: sbBagSrc, data: "no bag slot count in the dataset"},
	{q: "How many slots does my backpack have?", class: "PALADIN", level: 1, want: []string{sbBagFact}, guide: true, ref: "16 slots (game; data: none)", src: sbBankSrc, data: "no backpack size in the dataset"},
	{q: "How many slots does the bank have at level 20?", class: "SHAMAN", level: 20, want: []string{sbBagFact}, guide: true, ref: "24 slots (game; data: none)", src: sbBankSrc, data: "no bank size in the dataset"},
	{q: "What is the cost of the second bank slot?", class: "DRUID", level: 20, want: []string{sbBagFact, "no bank slot price"}, guide: true, ref: "a price rising with each slot (game; data: none)", src: sbBankSrc, data: "no bank slot price in the dataset"},
	{q: "When should I buy my first bank bag slot?", class: "MAGE", level: 25, want: []string{sbBagFact}, guide: true, ref: "when the backpack and bags fill (guide advice; data: no slot price)", src: sbBankSrc, data: "no bank slot price in the dataset"},
	{q: "What are the best bags at level 30?", class: "ROGUE", level: 30, want: []string{sbBagFact}, guide: true, ref: "the largest bag a player can buy or make (data: no slot counts)", src: sbBankSrc, data: "no bag slot counts in the dataset"},
}

func TestOfflineBenchmarkEarlyBagAndBankA(t *testing.T) {
	sbRun(t, "early-bag-bank-a", "Offline bags and bank: early bag prices, levels and slots", sbBagCases[:5])
}
func TestOfflineBenchmarkEarlyBagAndBankB(t *testing.T) {
	sbRun(t, "early-bag-bank-b", "Offline bags and bank: early bag prices, levels and slots", sbBagCases[5:])
}
