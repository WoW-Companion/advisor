package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline hunter pet taming and training, warlock soul shard and demon quest, shaman totem quest, druid form quest, and paladin and warrior class quest recheck: what the advisor puts in front of the
// model when a player asks, in words the earlier benchmarks did not use, when a hunter gets a first pet and what its training costs, when a warlock gets a stone or a demon and which quests the dataset names for
// it, when a shaman gets a totem, a druid a form, a paladin the Redemption spell or a mount and a warrior a stance, beside the dataset's rows and the Forever class guides' recorded values. The dataset holds
// class_spells (the level of every rank of every class spell, with no word of whether a trainer or a quest gives it) and, under a class heading of quests_observed, the quests players reported for the warlock
// (Horde, levels 20, 25 and 30), the paladin (Horde, levels 1 to 4) and the hunter (one quest at level 2); it holds no pet family, pet ability, taming or training row, no shaman, druid or warrior class quest,
// no row that ties a quest to the spell it teaches, no giver and no reward. No browser was used, so a guide value is checked as "the advisor states what the dataset or the guide rows hold, says what they lack,
// names no value from memory and offers the guide lookup"; a row whose value the data lacks is a data finding, marked "(data)". A row marked "before" gave the model a wrong line or no line before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	cqrPetSrc     = "dataset class_spells (Tame Beast, Call Pet, Feed Pet, Mend Pet, Beast Lore: level and ranks); no pet family, ability, training cost or trainer row; game: the Forever hunter guide (Tame Beast quest at 10; pets are trained at the Beast Training hunter trainers)"
	cqrWarlockSrc = "dataset class_spells (Create Healthstone, Soulstone and Spellstone, the summons) and quests_observed under the Warlock heading (title, level, side); no row ties a quest to a demon; game: the Forever warlock guide (Voidwalker 10, Succubus 20, Felhunter 30, Felsteed 40, Dreadsteed 60)"
	cqrTotemSrc   = "dataset class_spells (each totem and rank: level) and quests_observed (no shaman row); game: the Forever shaman guide (the Earth, Fire, Water and Air totem quests at levels 4, 10, 20 and 30)"
	cqrFormSrc    = "dataset class_spells (Bear, Aquatic, Cat, Travel and Dire Bear Form: level) and quests_observed (no druid row); game: the Forever druid guide (Bear Form 10, Aquatic 16, Cat 20, Travel 30, Dire Bear 40)"
	cqrPalWarSrc  = "dataset class_spells (Redemption, the stances: level), quests_observed under the Paladin heading (levels 1 to 4) and none for the warrior; no Warhorse or Charger row; game: the Forever paladin and warrior guides (Redemption 12, Warhorse 40, Charger 60; Defensive Stance 10, Berserker Stance 30)"

	cqrRows     = "Class quests players reported for the "
	cqrNoRows   = "): none. The data names no "
	cqrLevelHdr = "Class spell levels (class_spells:"
)

// cqrFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, for the character that puts it.
func cqrFacts(c mrcCase) string {
	ds := pcbStore()
	side, class, lv := c.side, c.class, c.level
	if side == "" {
		side = "Horde"
	}
	if class == "" {
		class = "MAGE"
	}
	if lv == 0 {
		lv = 40
	}
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	var parts []string
	for _, f := range []string{ask.LimitFacts(c.q), ask.NamedQuestFacts(ds, c.q), ask.ClassQuestRowFacts(ch, ds, c.q), ask.GuideGapFacts(c.q), ask.PlaceMissFacts(ds, nil, c.q), ask.TrainerWhereFacts(ch, c.q),
		ask.SpellFacts(ch, ds, c.q), ask.EffectFacts(ch, ds, c.q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// cqrRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func cqrRun(t *testing.T, area, title string, cases []mrcCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := cqrFacts(tc)
		bad, got := "", ""
		for _, w := range tc.want {
			switch {
			case !strings.Contains(facts, w):
				if bad == "" {
					bad = "no " + w
				}
			default:
				got = mrcAround(facts, w) // the last marker is the most specific
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = mrcAround(facts, n)
			}
		}
		if g := pcbGuide(tc.q); bad == "" && tc.guide != g {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// cqrHunterCases: when a hunter gets a first pet and the spells that make and keep it, the level of each from class_spells; what a pet learns and what its training costs is the data's gap.
func cqrHunterCases() []mrcCase {
	h := func(q, side string, lv int, want, ref string, guide, before bool) mrcCase {
		return mrcCase{q: q, side: side, class: "HUNTER", level: lv, want: []string{cqrLevelHdr, want}, guide: guide, ref: ref, src: cqrPetSrc, before: before}
	}
	gap := func(q, side string, lv int, ref, game string) mrcCase {
		return mrcCase{q: q, side: side, class: "HUNTER", level: lv, want: []string{"Hunter pets, diet, abilities and taming:"}, guide: true, ref: ref, src: cqrPetSrc, data: "the data holds no pet ability, training or trainer row; the game's is " + game}
	}
	cases := []mrcCase{
		h("What level do I need to be to get my first hunter pet?", "Alliance", 5, "- Tame Beast (hunter): level 10.", "dataset class_spells: Tame Beast at 10 (game: the taming quest at level 10)", false, true),
		h("When do hunters get their pet?", "Alliance", 5, "- Tame Beast (hunter): level 10.", "dataset class_spells: Tame Beast at 10 (game 10)", true, true),
		h("At what level can I tame my first pet?", "Horde", 10, "- Tame Beast (hunter): level 10.", "dataset class_spells: Tame Beast at 10 (game 10)", true, false),
		h("When do I learn Call Pet?", "Horde", 10, "- Call Pet (hunter): level 10.", "dataset class_spells: Call Pet at 10 (game 10)", false, false),
		h("Which level does a hunter get Feed Pet?", "Horde", 20, "- Feed Pet (hunter): level 10.", "dataset class_spells: Feed Pet at 10 (game 10)", true, false),
		h("What level do hunters learn Beast Lore?", "Horde", 20, "- Beast Lore (hunter): level 24.", "dataset class_spells: Beast Lore at 24 (game 24)", false, false),
		h("When does a hunter learn Mend Pet?", "Horde", 12, "- Mend Pet (hunter): Rank 1 level 12;", "dataset class_spells: Mend Pet rank 1 at 12 (game 12)", false, false),
		h("When do I learn Eyes of the Beast?", "Horde", 20, "- Eyes of the Beast (hunter): level 14.", "dataset class_spells: Eyes of the Beast at 14 (game 14)", false, false),
		gap("Which pet abilities can I train for my wolf?", "Horde", 20, "no pet ability row: the line says so and names none", "Bite, Growl and the ranks a wolf trains with its training points"),
		gap("Where do I train Beast Training?", "Alliance", 20, "no pet training or trainer row: the line says so and names none", "a hunter trainer teaches Beast Training"),
		gap("How much does Beast Training cost?", "Horde", 20, "no pet training cost row: the line says so and gives none", "the cost of each pet skill rank"),
		gap("Can I tame an elite?", "Horde", 40, "no tameable or elite flag: the line says so and names none", "elite beasts of the hunter's own level can be tamed, rare ones included"),
	}
	return cases
}

// cqrWarlockCases: the warlock's stones and demons by level from class_spells, and the quests the dataset names under the Warlock heading, by title, level and side.
func cqrWarlockCases() []mrcCase {
	spell := func(q string, lv int, want, ref string, guide, before bool) mrcCase {
		return mrcCase{q: q, side: "Horde", class: "WARLOCK", level: lv, want: []string{cqrLevelHdr, want}, guide: guide, ref: ref, src: cqrWarlockSrc, before: before}
	}
	quest := func(q string, lv int, want, ref string, guide, before bool) mrcCase {
		return mrcCase{q: q, side: "Horde", class: "WARLOCK", level: lv, want: []string{cqrRows + "warlock", want}, guide: guide, ref: ref, src: cqrWarlockSrc, before: before}
	}
	cases := []mrcCase{
		spell("At what level do I get a soulstone?", 30, "- Create Soulstone (warlock): Rank 1 level 18;", "dataset class_spells: Create Soulstone rank 1 at 18 (game 18)", true, true),
		spell("How do I make a Healthstone?", 20, "- Create Healthstone (warlock): Rank 1 level 10; Rank 2 level 22;", "dataset class_spells: Create Healthstone rank 1 at 10, rank 2 at 22 (game 10, 22)", false, true),
		spell("What level do I get my first Healthstone?", 20, "- Create Healthstone (warlock): Rank 1 level 10;", "dataset class_spells: Create Healthstone rank 1 at 10 (game 10)", false, true),
		spell("When can I make a Spellstone?", 30, "- Create Spellstone (warlock): Rank 1 level 36;", "dataset class_spells: Create Spellstone rank 1 at 36 (game 36)", false, false),
		spell("When do warlocks get Summon Voidwalker?", 10, "- Summon Voidwalker (warlock): level 10.", "dataset class_spells: Summon Voidwalker at 10 (game 10)", true, false),
		spell("Where do I do the Succubus quest?", 20, "- Summon Succubus (warlock): level 20.", "dataset class_spells: Summon Succubus at 20 (game 20)", true, false),
		spell("How do I get the Felhunter?", 30, "- Summon Felhunter (warlock): level 30.", "dataset class_spells: Summon Felhunter at 30 (game 30)", true, false),
		quest("Which warlock quests are at level 20?", 20, "Horde, level 20: Devourer of Souls, Blind Cazul,", "dataset quests_observed, Warlock heading: seven Horde quests at level 20 (game: the Horde Succubus chain is level 20)", true, true),
		quest("What warlock quests do I do at level 30?", 30, "Horde, level 30: Tome of the Cabal", "dataset quests_observed, Warlock heading: Tome of the Cabal, Horde level 30 (game: the Felhunter chain is level 30)", true, true),
		quest("What level is Devourer of Souls?", 20, "Horde, level 20: Devourer of Souls", "dataset quests_observed: Devourer of Souls, Warlock heading, Horde, level 20", false, true),
		quest("What is the Binding quest?", 20, "The Binding", "dataset quests_observed: The Binding, Warlock heading, Horde, level 20", false, true),
		{q: "What level are the warlock demon quests?", side: "Horde", class: "WARLOCK", level: 20, want: []string{cqrRows + "warlock", "no quest is tied to a spell, a minion"}, guide: true,
			ref: "dataset quests_observed lists titles and levels and no link to a minion; game: Voidwalker 10, Succubus 20, Felhunter 30", src: cqrWarlockSrc, before: true, data: "no row ties a warlock quest to the demon it teaches, and none is reported at level 10; the game's Voidwalker quest is level 10"},
		{q: "Where do I get the quest for my Voidwalker?", side: "Horde", class: "WARLOCK", level: 10, want: []string{"- Summon Voidwalker (warlock): level 10.", "Class quest chains:"}, guide: true,
			ref: "dataset class_spells: Summon Voidwalker at 10; no quest row for it", src: cqrWarlockSrc, data: "no Voidwalker quest or giver row; the game's quest is level 10"},
	}
	return cases
}

// cqrShamanDruidCases: the level of each shaman totem and druid form from class_spells, and the totem and form quests the dataset lacks.
func cqrShamanDruidCases() []mrcCase {
	cl := func(q, class, side string, lv int, want, ref, src string, guide bool) mrcCase {
		return mrcCase{q: q, side: side, class: class, level: lv, want: []string{cqrLevelHdr, want}, guide: guide, ref: ref, src: src}
	}
	noQuest := func(q, class, side string, lv int, class2, game, src string) mrcCase {
		return mrcCase{q: q, side: side, class: class, level: lv, want: []string{cqrRows + class2 + " (quests_observed, heading \"" + strings.ToUpper(class2[:1]) + class2[1:] + "\"" + cqrNoRows + class2 + " class quest"}, guide: true,
			ref: "dataset quests_observed: no " + class2 + " class quest; the line says so and names none", src: src, before: true, data: "no " + class2 + " class quest row; the game's: " + game}
	}
	cases := []mrcCase{
		cl("At what level do shamans get Grounding Totem?", "SHAMAN", "Alliance", 30, "- Grounding Totem (shaman): level 30.", "dataset class_spells: Grounding Totem at 30 (game: the Air totem quest, level 30)", cqrTotemSrc, false),
		cl("When can a shaman use Searing Totem?", "SHAMAN", "Horde", 10, "- Searing Totem (shaman): Rank 1 level 10;", "dataset class_spells: Searing Totem rank 1 at 10 (game: the Fire totem quest, level 10)", cqrTotemSrc, false),
		cl("What level do I get Healing Stream Totem?", "SHAMAN", "Alliance", 20, "- Healing Stream Totem (shaman): Rank 1 level 20;", "dataset class_spells: Healing Stream Totem rank 1 at 20 (game: the Water totem quest, level 20)", cqrTotemSrc, false),
		{q: "Which level is the first shaman totem?", side: "Horde", class: "SHAMAN", level: 4, want: []string{"Stoneskin Totem level 4"}, ref: "dataset class_spells: Stoneskin Totem at 4 (game: the Earth totem quest, level 4)", src: cqrTotemSrc},
		noQuest("Which levels do shamans do the elemental totem quests?", "SHAMAN", "Alliance", 20, "shaman", "the Earth, Fire, Water and Air totem quests at levels 4, 10, 20 and 30", cqrTotemSrc),
		cl("What level do I turn into a bear?", "DRUID", "Alliance", 10, "- Bear Form (druid): level 10.", "dataset class_spells: Bear Form at 10 (game 10)", cqrFormSrc, false),
		cl("What level do druids learn Aquatic Form?", "DRUID", "Horde", 16, "- Aquatic Form (druid): level 16.", "dataset class_spells: Aquatic Form at 16 (game 16)", cqrFormSrc, true),
		cl("When is the druid cat form quest?", "DRUID", "Alliance", 20, "- Cat Form (druid): level 20.", "dataset class_spells: Cat Form at 20 (game 20)", cqrFormSrc, true),
		cl("How do I learn travel form?", "DRUID", "Horde", 30, "- Travel Form (druid): level 30.", "dataset class_spells: Travel Form at 30 (game 30)", cqrFormSrc, true),
		cl("At what level do I get Dire Bear Form?", "DRUID", "Alliance", 40, "- Dire Bear Form (druid): level 40.", "dataset class_spells: Dire Bear Form at 40 (game 40)", cqrFormSrc, true),
		noQuest("Where do I do the bear form quest?", "DRUID", "Horde", 10, "druid", "the level 10 Bear Form quest", cqrFormSrc),
	}
	return cases
}

// cqrPalWarCases: the Redemption spell and the stances by level from class_spells, the paladin quests the dataset names, and the mount and stance quests it lacks.
func cqrPalWarCases() []mrcCase {
	cl := func(q, class, side string, lv int, want, ref string, guide bool) mrcCase {
		return mrcCase{q: q, side: side, class: class, level: lv, want: []string{cqrLevelHdr, want}, guide: guide, ref: ref, src: cqrPalWarSrc}
	}
	cases := []mrcCase{
		cl("When does a paladin get Redemption?", "PALADIN", "Alliance", 12, "- Redemption (paladin): Rank 1 level 12;", "dataset class_spells: Redemption rank 1 at 12 (game 12)", false),
		cl("Where do warriors learn Defensive Stance?", "WARRIOR", "Alliance", 10, "- Defensive Stance (warrior): level 10.", "dataset class_spells: Defensive Stance at 10 (game 10)", true),
		cl("What level is the Berserker Stance quest?", "WARRIOR", "Horde", 30, "- Berserker Stance (warrior): level 30.", "dataset class_spells: Berserker Stance at 30 (game 30)", true),
		cl("What level is the warrior Battle Stance?", "WARRIOR", "Horde", 1, "- Battle Stance (warrior): level 1.", "dataset class_spells: Battle Stance at 1 (game 1)", false),
		{q: "What quests do paladins get at level 20?", side: "Alliance", class: "PALADIN", level: 20, want: []string{cqrRows + "paladin", "Horde, level 4: Coming to Terms, Continue Your Training", "The highest level reported is 4"}, guide: true,
			ref: "dataset quests_observed, Paladin heading: Horde quests at levels 1, 2 and 4 (game: Redemption at 12, the Warhorse chain at 40)", src: cqrPalWarSrc, before: true, data: "no paladin quest above level 4 and none for the Alliance; the game's Redemption quest is level 12 and its mount chain level 40"},
		{q: "Where is the paladin mount quest?", side: "Alliance", class: "PALADIN", level: 40, want: []string{"Class quest chains:", cqrRows + "paladin", "The highest level reported is 4"}, guide: true,
			ref: "dataset quests_observed: no paladin quest above level 4; no Warhorse row", src: cqrPalWarSrc, before: true, data: "no Warhorse spell, quest or giver row; the game's Warhorse quest is level 40"},
		{q: "At what level can a paladin get the Warhorse?", side: "Alliance", class: "PALADIN", level: 40, want: []string{"Class quest chains:"}, not: []string{"Summon Warhorse (paladin)"}, guide: true,
			ref: "dataset class_spells: no Summon Warhorse row; the line says so", src: cqrPalWarSrc, data: "no Summon Warhorse row; the game's is level 40"},
		{q: "Which level for the warrior stance quests?", side: "Alliance", class: "WARRIOR", level: 30, want: []string{"The warrior's stances in class_spells", cqrRows + "warrior (quests_observed, heading \"Warrior\"" + cqrNoRows + "warrior class quest"}, guide: true,
			ref: "dataset class_spells: Defensive Stance 10, Berserker Stance 30; no warrior quest row", src: cqrPalWarSrc, before: true, data: "no warrior class quest row; the game's: the Defensive Stance quest at 10 and the Berserker Stance quest at 30"},
	}
	return cases
}

// cqrControlsCases: a question that is no class quest question gets no class quest rows, and a stone asked by a class that makes none gets no warlock spell.
func cqrControlsCases() []mrcCase {
	cases := []mrcCase{
		{q: "Which quests are in The Barrens at level 15?", side: "Horde", class: "WARLOCK", level: 15, not: []string{cqrRows}, ref: "a zone's quests are no class's: no class quest line", src: cqrWarlockSrc},
		{q: "What level do warlocks get Corruption?", side: "Horde", class: "WARLOCK", level: 4, want: []string{"- Corruption (warlock): Rank 1 level 4;"}, not: []string{cqrRows}, ref: "dataset class_spells: Corruption rank 1 at 4 (game 4)", src: cqrWarlockSrc},
		{q: "Where can I buy a healthstone?", side: "Horde", class: "MAGE", level: 30, not: []string{"Create Healthstone", cqrRows}, guide: true, ref: "a mage has no Create Healthstone: the vendor and recipe lines answer", src: cqrWarlockSrc},
		{q: "What is the level of a Greater Healthstone?", side: "Horde", class: "WARLOCK", level: 30, not: []string{"Create Healthstone", cqrRows}, ref: "a Greater Healthstone is an item's rank, not the spell", src: cqrWarlockSrc},
	}
	return cases
}

// cqrChunk runs the n-th pair of questions of a table, so each test stays inside the per-test time cap.
func cqrChunk(t *testing.T, area, title string, cases []mrcCase, n int) {
	t.Helper()
	lo, hi := n*2, n*2+2
	if hi > len(cases) {
		hi = len(cases)
	}
	cqrRun(t, area, title, cases[lo:hi])
}

var (
	cqrHunter    = cqrHunterCases()
	cqrWarlock   = cqrWarlockCases()
	cqrShamanDru = cqrShamanDruidCases()
	cqrPalWar    = cqrPalWarCases()
	cqrControls  = cqrControlsCases()
)

func TestOfflineBenchmarkCqrHunterA(t *testing.T) {
	cqrChunk(t, "advice-hunter-pet-taming-training", "Offline hunter pets: the first pet's level and the pet spells, and what the data lacks of training", cqrHunter, 0)
}

func TestOfflineBenchmarkCqrHunterB(t *testing.T) {
	cqrChunk(t, "advice-hunter-pet-taming-training", "Offline hunter pets: the first pet's level and the pet spells, and what the data lacks of training", cqrHunter, 1)
}

func TestOfflineBenchmarkCqrHunterC(t *testing.T) {
	cqrChunk(t, "advice-hunter-pet-taming-training", "Offline hunter pets: the first pet's level and the pet spells, and what the data lacks of training", cqrHunter, 2)
}

func TestOfflineBenchmarkCqrHunterD(t *testing.T) {
	cqrChunk(t, "advice-hunter-pet-taming-training", "Offline hunter pets: the first pet's level and the pet spells, and what the data lacks of training", cqrHunter, 3)
}

func TestOfflineBenchmarkCqrHunterE(t *testing.T) {
	cqrChunk(t, "advice-hunter-pet-taming-training", "Offline hunter pets: the first pet's level and the pet spells, and what the data lacks of training", cqrHunter, 4)
}

func TestOfflineBenchmarkCqrHunterF(t *testing.T) {
	cqrChunk(t, "advice-hunter-pet-taming-training", "Offline hunter pets: the first pet's level and the pet spells, and what the data lacks of training", cqrHunter, 5)
}

func TestOfflineBenchmarkCqrWarlockA(t *testing.T) {
	cqrChunk(t, "advice-warlock-stone-demon-quest", "Offline warlock stones, demons and the quests the dataset names for the class", cqrWarlock, 0)
}

func TestOfflineBenchmarkCqrWarlockB(t *testing.T) {
	cqrChunk(t, "advice-warlock-stone-demon-quest", "Offline warlock stones, demons and the quests the dataset names for the class", cqrWarlock, 1)
}

func TestOfflineBenchmarkCqrWarlockC(t *testing.T) {
	cqrChunk(t, "advice-warlock-stone-demon-quest", "Offline warlock stones, demons and the quests the dataset names for the class", cqrWarlock, 2)
}

func TestOfflineBenchmarkCqrWarlockD(t *testing.T) {
	cqrChunk(t, "advice-warlock-stone-demon-quest", "Offline warlock stones, demons and the quests the dataset names for the class", cqrWarlock, 3)
}

func TestOfflineBenchmarkCqrWarlockE(t *testing.T) {
	cqrChunk(t, "advice-warlock-stone-demon-quest", "Offline warlock stones, demons and the quests the dataset names for the class", cqrWarlock, 4)
}

func TestOfflineBenchmarkCqrWarlockF(t *testing.T) {
	cqrChunk(t, "advice-warlock-stone-demon-quest", "Offline warlock stones, demons and the quests the dataset names for the class", cqrWarlock, 5)
}

func TestOfflineBenchmarkCqrWarlockG(t *testing.T) {
	cqrChunk(t, "advice-warlock-stone-demon-quest", "Offline warlock stones, demons and the quests the dataset names for the class", cqrWarlock, 6)
}

func TestOfflineBenchmarkCqrShamanDruidA(t *testing.T) {
	cqrChunk(t, "advice-shaman-totem-druid-form-quest", "Offline shaman totems and druid forms: the level of each, and the quests the dataset lacks", cqrShamanDru, 0)
}

func TestOfflineBenchmarkCqrShamanDruidB(t *testing.T) {
	cqrChunk(t, "advice-shaman-totem-druid-form-quest", "Offline shaman totems and druid forms: the level of each, and the quests the dataset lacks", cqrShamanDru, 1)
}

func TestOfflineBenchmarkCqrShamanDruidC(t *testing.T) {
	cqrChunk(t, "advice-shaman-totem-druid-form-quest", "Offline shaman totems and druid forms: the level of each, and the quests the dataset lacks", cqrShamanDru, 2)
}

func TestOfflineBenchmarkCqrShamanDruidD(t *testing.T) {
	cqrChunk(t, "advice-shaman-totem-druid-form-quest", "Offline shaman totems and druid forms: the level of each, and the quests the dataset lacks", cqrShamanDru, 3)
}

func TestOfflineBenchmarkCqrShamanDruidE(t *testing.T) {
	cqrChunk(t, "advice-shaman-totem-druid-form-quest", "Offline shaman totems and druid forms: the level of each, and the quests the dataset lacks", cqrShamanDru, 4)
}

func TestOfflineBenchmarkCqrShamanDruidF(t *testing.T) {
	cqrChunk(t, "advice-shaman-totem-druid-form-quest", "Offline shaman totems and druid forms: the level of each, and the quests the dataset lacks", cqrShamanDru, 5)
}

func TestOfflineBenchmarkCqrPaladinWarriorA(t *testing.T) {
	cqrChunk(t, "advice-paladin-warrior-class-quest", "Offline paladin and warrior class quests: Redemption and the stances by level, the paladin rows the dataset names", cqrPalWar, 0)
}

func TestOfflineBenchmarkCqrPaladinWarriorB(t *testing.T) {
	cqrChunk(t, "advice-paladin-warrior-class-quest", "Offline paladin and warrior class quests: Redemption and the stances by level, the paladin rows the dataset names", cqrPalWar, 1)
}

func TestOfflineBenchmarkCqrPaladinWarriorC(t *testing.T) {
	cqrChunk(t, "advice-paladin-warrior-class-quest", "Offline paladin and warrior class quests: Redemption and the stances by level, the paladin rows the dataset names", cqrPalWar, 2)
}

func TestOfflineBenchmarkCqrPaladinWarriorD(t *testing.T) {
	cqrChunk(t, "advice-paladin-warrior-class-quest", "Offline paladin and warrior class quests: Redemption and the stances by level, the paladin rows the dataset names", cqrPalWar, 3)
}

func TestOfflineBenchmarkCqrControlsA(t *testing.T) {
	cqrChunk(t, "advice-class-quest-controls", "Offline class quest controls: no class quest rows for a zone or a spell question", cqrControls, 0)
}

func TestOfflineBenchmarkCqrControlsB(t *testing.T) {
	cqrChunk(t, "advice-class-quest-controls", "Offline class quest controls: no class quest rows for a zone or a spell question", cqrControls, 1)
}
