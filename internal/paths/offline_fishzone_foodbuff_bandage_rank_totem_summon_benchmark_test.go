package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline fishing zone, cooked food buff, first aid bandage, spell rank level and shaman totem or warlock summon benchmark: what the advisor puts in front of the model when a player asks what
// fishing skill a zone asks or where a fish lives, what a cooked dish gives, what skill a dish or bandage needs and which bandage to use, at what level a class learns a rank of a spell, and what a
// totem or a warlock minion needs (its level, its class quest, its effect), beside the dataset's rows and the game's own values (the Forever guides and the Warcraft Wiki pages the earlier
// benchmarks cite), with no network. The dataset holds no fishing skill per zone, no food buff, no bandage heal, no totem effect and no minion row: a case it cannot answer checks that the advisor says
// so, names nothing from memory and lets the model read a guide page. A row marked "before" gave the model a wrong or missing line, or no guide to read, before the fix. A difference the dataset's own
// rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	fzFishSrc  = "dataset fishing_catches (a few zones' catches; no skill per zone, pool, lure or bite time); game: the fishing skill a zone asks and the fish it holds are on the Forever fishing guide"
	fzFoodSrc  = "dataset recipes (Cooking: learn_skill, yellow_skill, grey_skill, creates_item_id), items (name, level, price); no food effect or Well Fed row; game: a dish's buff is on its Forever item page"
	fzAidSrc   = "dataset recipes (First Aid rows: learn_skill, learn_skill_source, yellow_skill, grey_skill); no bandage heal; game: Warcraft Wiki First Aid recipe table, Forever first aid guide"
	fzRankSrc  = "dataset class_spells (name, rank, level of every rank of the class); game: Warcraft Wiki and Wowhead Classic class trainer lists"
	fzTotemSrc = "dataset class_spells (a totem's name, rank, level; no effect, duration or cost), quests_observed (no class quest line); game: Forever guides' shaman totem pages and class quest pages"
	fzSumSrc   = "dataset class_spells (class_id 9: Summon Imp, Summon Voidwalker, Summon Succubus, Summon Felhunter, Eye of Kilrogg, Ritual of Summoning, Inferno, Ritual of Doom: name and level); no minion row, no quest; game: Forever warlock class quest pages"
	fzQuietSrc = "no such question: the line must not be added"
)

// fzFacts is every facts line the advisor adds for a question of this benchmark's kinds, in the order the ask path adds them, for a character of the side, class and level.
func fzFacts(q, side, class string, level int) string {
	c := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &level}
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.GatherFacts(compStore(), q), ask.RecipeSkillFacts(tsStore(), q), ask.SkillColorFacts(tsStore(), q), ask.MaterialUseFacts(tsStore(), q),
		ask.ConsumableFacts(consStore(), q), ask.NamedQuestFacts(qbStore(), q), ask.GuideGapFacts(q), ask.SpellFacts(c, cqStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// fzGuide is true when a guide page may be read for the question: the question kinds that name no dish or fish by the dataset's rows (GuideLookup), and a dish or a fish named by them.
func fzGuide(q string) bool {
	return ask.GuideLookup(q) || ask.DishBuffGuide(consStore(), q) || ask.FishCatchGuide(compStore(), q)
}

type fzCase struct {
	q, side, class string
	level          int      // 0 is 60
	want, not      []string // markers the facts must carry, and must not
	guide          bool     // a guide page may be read for the question
	noGuide        bool     // the guide lookup is not checked
	game, src      string
	data           string // set when the dataset's own value differs from the game's: the row is a data finding
	before         bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

// fzRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func fzRun(t *testing.T, area, title string, cases []fzCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		if lv == 0 {
			lv = 60
		}
		side, class := tc.side, tc.class
		if side == "" {
			side = "Horde"
		}
		if class == "" {
			class = "MAGE"
		}
		facts := fzFacts(tc.q, side, class, lv)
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
		if bad == "" && !tc.noGuide && fzGuide(tc.q) != tc.guide {
			bad = fmt.Sprintf("guide lookup is %v, want %v", !tc.guide, tc.guide)
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref = tc.game + "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide && !tc.noGuide {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// fzSkill is the learn_skill the dataset's recipe row of the profession holds.
func fzSkill(t *testing.T, name, prof string) int64 {
	t.Helper()
	return num(ssRecipeRow(t, name, prof)["learn_skill"])
}

// fzRank is the marker of a spell's rank level as the spell facts write it, read from the dataset's own class_spells row.
func fzRank(t *testing.T, class, spell string, rank int) string {
	t.Helper()
	lv, ok := csrRef(t, class, spell)[rank]
	if !ok {
		t.Fatalf("class_spells: no %s rank %d of %s", class, rank, spell)
	}
	return fmt.Sprintf("Rank %d level %d", rank, lv)
}

// TestOfflineBenchmarkFishingZoneSkillWords: the skill a fishing zone asks, where a fish lives and where a named fish is caught, in more wordings: the data holds no skill per zone, the advisor says so
// and lets the model read a guide page; a zone or fish the reports hold keeps its catches; a cooked dish named like its fish is no fishing question.
func TestOfflineBenchmarkFishingZoneSkillWords(t *testing.T) {
	fz := "Fishing: the game data holds no fishing skill needed for a zone"
	sagefish := fmt.Sprintf("Smoked Sagefish (Cooking): It needs Cooking %d.", fzSkill(t, "Smoked Sagefish", "Cooking"))
	yellowtail := fmt.Sprintf("Spotted Yellowtail (Cooking): It needs Cooking %d.", fzSkill(t, "Spotted Yellowtail", "Cooking"))
	fzRun(t, "fishing-zone-skill-words", "Offline fishing zones: the skill a zone asks and where a fish lives", []fzCase{
		{q: "What fishing skill do I need for Hillsbrad Foothills?", side: "Alliance", want: []string{fz, "Catches reported in Hillsbrad Foothills, best rate first:"}, guide: true, game: "the Forever fishing guide gives the skill of the zone; the reports hold its catches", src: fzFishSrc},
		{q: "At what fishing skill can I fish in Winterspring?", want: []string{fz}, guide: true, game: "the Forever fishing guide gives the skill of the zone", src: fzFishSrc},
		{q: "Where should I level fishing from 150 to 225?", want: []string{fz}, guide: true, game: "the Forever fishing guide lists the zones by skill", src: fzFishSrc},
		{q: "Can I fish in Ironforge?", side: "Alliance", want: []string{fz, "cover only these zones"}, guide: true, game: "the city's water has fish; the reports hold no Ironforge row", src: fzFishSrc, before: true},
		{q: "What fish live in Darkshore?", side: "Alliance", want: []string{fz, "cover only these zones"}, not: []string{"Catches reported in Darkshore"}, guide: true, game: "Darkshore's fish are on the Forever fishing guide; the reports hold no Darkshore row", src: fzFishSrc, before: true},
		{q: "What fishing skill is needed in Stranglethorn Vale?", want: []string{fz, "Catches reported in Stranglethorn Vale, best rate first:"}, guide: true, game: "the Forever fishing guide gives the skill of the zone; the reports hold its catches", src: fzFishSrc},
		{q: "Where do I catch Raw Spotted Yellowtail?", want: []string{"Raw Spotted Yellowtail is caught in these zones, best rate first: Stranglethorn Vale"}, guide: true, game: "the reports hold Stranglethorn Vale; a guide page lists the other waters", src: fzFishSrc, before: true},
		{q: "What do I need to cook Smoked Sagefish?", want: []string{sagefish}, not: []string{"Fishing:", "Raw Sagefish is caught"}, noGuide: true, game: "the dish asks Cooking 80 and a Raw Sagefish: no fishing question", src: fzFoodSrc, before: true},
		{q: "What skill do I need to cook Spotted Yellowtail?", want: []string{yellowtail}, not: []string{"Fishing:", "Raw Spotted Yellowtail is caught"}, noGuide: true, game: "the dish asks Cooking 225: no fishing question", src: fzFoodSrc, before: true},
		{q: "What does Smoked Sagefish do?", want: []string{"Smoked Sagefish: requires level 10"}, not: []string{"Fishing:", "Raw Sagefish is caught"}, guide: true, game: "the dish's buff is on its item page; the catch zones of its fish are none of the question", src: fzFoodSrc, before: true},
	})
}

// TestOfflineBenchmarkCookedFoodBuff: what a cooked dish gives, or which food gives a stat, in the words a player uses: the data holds no effect, the advisor says so, names no buff from memory and lets
// the model read a guide page; the skill a dish needs is the recipe row's.
func TestOfflineBenchmarkCookedFoodBuff(t *testing.T) {
	cons := "Consumables (flasks, elixirs, potions, scrolls, food, oils, stones, Zanza, Juju and augment items): the game data holds no effect for any of them"
	cook := "Cooking fires and food effects:"
	tender := fmt.Sprintf("Tender Wolf Steak (Cooking): It needs Cooking %d.", fzSkill(t, "Tender Wolf Steak", "Cooking"))
	dirge := fmt.Sprintf("Dirge's Kickin' Chimaerok Chops (Cooking): It needs Cooking %d.", fzSkill(t, "Dirge's Kickin' Chimaerok Chops", "Cooking"))
	fzRun(t, "cooked-food-buff", "Offline Cooking: what a dish gives and the skill it needs", []fzCase{
		{q: "What buff does Smoked Sagefish give?", want: []string{cons}, guide: true, game: "the dish's buff is on its item page", src: fzFoodSrc, before: true},
		{q: "What does Tender Wolf Steak give?", want: []string{cons, "Tender Wolf Steak: requires level 35"}, guide: true, game: "Tender Wolf Steak's buff is on its item page", src: fzFoodSrc, before: true},
		{q: "What buff does Dirge's Kickin' Chimaerok Chops give?", want: []string{cons}, guide: true, game: "the dish's buff is on its item page", src: fzFoodSrc, before: true},
		{q: "How much stamina does Nightfin Soup give?", want: []string{cons}, guide: true, game: "the dish's stamina is on its item page", src: fzFoodSrc, before: true},
		{q: "Does Grilled Squid give agility?", want: []string{cons}, guide: true, game: "the dish's stats are on its item page", src: fzFoodSrc, before: true},
		{q: "What does Runn Tum Tuber Surprise do?", want: []string{cons}, guide: true, game: "the dish's buff is on its item page", src: fzFoodSrc, before: true},
		{q: "Which food gives the most stamina?", want: []string{cons}, guide: true, game: "the food and dish lists of the Forever cooking guide", src: fzFoodSrc, before: true},
		{q: "Does Lobster Stew give a buff?", want: []string{cook, "Lobster Stew: requires level 45"}, guide: true, game: "the dish's buff is on its item page", src: fzFoodSrc},
		{q: "How long does Well Fed last on Grilled Squid?", want: []string{cook}, guide: true, game: "Well Fed's duration is on the Forever cooking guide", src: fzFoodSrc},
		{q: "What skill do I need to cook Tender Wolf Steak?", want: []string{tender}, noGuide: true, game: "Tender Wolf Steak needs Cooking 225", src: fzFoodSrc},
		{q: "What skill do I need to cook Dirge's Kickin' Chimaerok Chops?", want: []string{dirge}, noGuide: true, game: "Dirge's Kickin' Chimaerok Chops needs Cooking 300", src: fzFoodSrc},
		{q: "What food should I feed my wolf pet?", class: "HUNTER", not: []string{cook}, guide: true, game: "a hunter pet's food is the pet diet line's, with a guide page to read: no cooking line", src: fzQuietSrc},
	})
}

// TestOfflineBenchmarkFirstAidBandageChoice: which bandage to use, the skill a bandage needs and what it heals: the data holds the recipe rows and no heal; a recipe row the dataset marks as an estimate says
// "about", and where the game's skill differs the row is a data finding.
func TestOfflineBenchmarkFirstAidBandageChoice(t *testing.T) {
	aid := "First Aid bandages:"
	silk := fmt.Sprintf("Silk Bandage (First Aid): It needs First Aid %d.", fzSkill(t, "Silk Bandage", "First Aid"))
	mage := fmt.Sprintf("Mageweave Bandage (First Aid): It needs First Aid %d.", fzSkill(t, "Mageweave Bandage", "First Aid"))
	fzRun(t, "first-aid-bandage-choice", "Offline First Aid: which bandage, what skill and what it heals", []fzCase{
		{q: "Which bandage is best for a level 30?", level: 30, want: []string{aid}, guide: true, game: "the Forever first aid guide lists the bandage by skill and heal", src: fzAidSrc, before: true},
		{q: "Which bandage should I use at level 40?", level: 40, want: []string{aid}, guide: true, game: "the Forever first aid guide lists the bandage by skill and heal", src: fzAidSrc, before: true},
		{q: "What bandage heals the most?", want: []string{aid}, guide: true, game: "the heal of each bandage is on the Forever first aid guide", src: fzAidSrc},
		{q: "What does Heavy Linen Bandage heal for?", want: []string{aid, "made by First Aid recipe Heavy Linen Bandage (skill 40)"}, guide: true, game: "the heal is on the item page; the recipe asks First Aid 40", src: fzAidSrc},
		{q: "How long is the debuff after a bandage?", want: []string{aid}, guide: true, game: "Recently Bandaged lasts a set time: on the Forever first aid guide", src: fzAidSrc},
		{q: "What skill do I need to make Silk Bandage?", want: []string{silk}, noGuide: true, game: "Silk Bandage needs First Aid 150", src: fzAidSrc},
		{q: "How much first aid skill for a Mageweave Bandage?", want: []string{mage}, noGuide: true, game: "Mageweave Bandage needs First Aid 210", src: fzAidSrc},
		{q: "What first aid skill does Runecloth Bandage need?", want: []string{"Runecloth Bandage (First Aid): It needs about First Aid 200."}, noGuide: true, data: "game: Runecloth Bandage needs First Aid 260; the row's 200 is the dataset's own estimate", game: "Runecloth Bandage needs First Aid 260", src: fzAidSrc},
		{q: "At what skill do I learn Heavy Mageweave Bandage?", want: []string{"Heavy Mageweave Bandage (First Aid): It needs about First Aid 200."}, noGuide: true, data: "game: Heavy Mageweave Bandage needs First Aid 240; the row's 200 is the dataset's own estimate", game: "Heavy Mageweave Bandage needs First Aid 240", src: fzAidSrc},
		{q: "How much first aid skill for Heavy Runecloth Bandage?", want: []string{"Heavy Runecloth Bandage (First Aid): It needs about First Aid 230."}, noGuide: true, data: "game: Heavy Runecloth Bandage needs First Aid 290; the row's 230 is the dataset's own estimate", game: "Heavy Runecloth Bandage needs First Aid 290", src: fzAidSrc},
	})
}

// TestOfflineBenchmarkSpellRankLevels: the level a class learns a rank of a spell, in the words a player uses, is the class_spells row of the rank; the game's level is the Classic trainer list's.
func TestOfflineBenchmarkSpellRankLevels(t *testing.T) {
	type rk struct {
		q, class, spell string
		rank, game      int
	}
	var cases []fzCase
	for _, r := range []rk{
		{"What level is Fireball rank 5?", "MAGE", "Fireball", 5, 24},
		{"At what level do I learn Healing Touch rank 3?", "DRUID", "Healing Touch", 3, 14},
		{"What level does a warrior learn Heroic Strike rank 3?", "WARRIOR", "Heroic Strike", 3, 16},
		{"At what level does a priest learn Flash Heal rank 2?", "PRIEST", "Flash Heal", 2, 26},
		{"What level is Shadow Bolt rank 6 for a warlock?", "WARLOCK", "Shadow Bolt", 6, 36},
		{"When do I get Lightning Bolt rank 4?", "SHAMAN", "Lightning Bolt", 4, 20},
		{"What level does Chain Lightning rank 2 need?", "SHAMAN", "Chain Lightning", 2, 40},
		{"When does Rend rank 3 become available for a warrior?", "WARRIOR", "Rend", 3, 20},
		{"When does Mind Blast rank 3 unlock?", "PRIEST", "Mind Blast", 3, 22},
		{"What level is Flame Shock rank 2?", "SHAMAN", "Flame Shock", 2, 18},
		{"At what level does a druid learn Moonfire rank 4?", "DRUID", "Moonfire", 4, 22},
		{"When can I train Immolate rank 3?", "WARLOCK", "Immolate", 3, 20},
	} {
		c := fzCase{q: r.q, class: r.class, want: []string{fzRank(t, r.class, r.spell, r.rank)}, noGuide: true, game: fmt.Sprintf("%s rank %d is learned at level %d", r.spell, r.rank, r.game), src: fzRankSrc}
		if got := csrRef(t, r.class, r.spell)[r.rank]; got != r.game {
			c.data = fmt.Sprintf("game: level %d; the dataset's row is level %d", r.game, got)
		}
		cases = append(cases, c)
	}
	cases = append(cases, fzCase{q: "At what level does a hunter learn Multi-Shot rank 2?", class: "HUNTER", want: []string{"Multi-Shot (hunter): level 18. It has no ranks, so no Rank 2."}, noGuide: true,
		data: "game: Multi-Shot has four ranks (level 18, 30, 42 and 54); the dataset holds one row, level 18, with no rank", game: "Multi-Shot rank 2 is learned at level 30", src: fzRankSrc})
	fzRun(t, "spell-rank-levels", "Offline spell ranks: the level a class learns a rank", cases)
}

// TestOfflineBenchmarkShamanTotems: a totem's level, its class quest and its effect: the data holds each totem's name, rank and level and no effect, duration or quest line; the advisor says so and lets the
// model read a guide page.
func TestOfflineBenchmarkShamanTotems(t *testing.T) {
	line := "Class reagents, soul shards, totems and rituals:"
	quest := "Class quest chains:"
	cases := []fzCase{
		{q: "What level is the first rank of Stoneskin Totem?", class: "SHAMAN", want: []string{"Stoneskin Totem (shaman): " + fzRank(t, "SHAMAN", "Stoneskin Totem", 1)}, noGuide: true, game: "Stoneskin Totem rank 1 is learned at level 4", src: fzTotemSrc},
		{q: "At what level do I learn Searing Totem?", class: "SHAMAN", want: []string{"Searing Totem (shaman): " + fzRank(t, "SHAMAN", "Searing Totem", 1)}, noGuide: true, game: "Searing Totem rank 1 is learned at level 10", src: fzTotemSrc},
		{q: "At what level does Mana Spring Totem become available?", class: "SHAMAN", want: []string{"Mana Spring Totem (shaman): " + fzRank(t, "SHAMAN", "Mana Spring Totem", 1)}, noGuide: true, game: "Mana Spring Totem rank 1 is learned at level 26", src: fzTotemSrc},
		{q: "When do I get Grounding Totem?", class: "SHAMAN", want: []string{fmt.Sprintf("Grounding Totem (shaman): level %d.", cqSpellAt(t, "SHAMAN", "Grounding Totem"))}, noGuide: true, game: "Grounding Totem is learned at level 30", src: fzTotemSrc},
		{q: "What level do I get Tremor Totem?", class: "SHAMAN", want: []string{fmt.Sprintf("Tremor Totem (shaman): level %d.", cqSpellAt(t, "SHAMAN", "Tremor Totem"))}, noGuide: true, game: "Tremor Totem is learned at level 18", src: fzTotemSrc},
		{q: "What does Healing Stream Totem do?", class: "SHAMAN", want: []string{line}, guide: true, game: "the totem's heal per pulse and duration are on its Forever spell page", src: fzTotemSrc, before: true},
		{q: "How long does Searing Totem last?", class: "SHAMAN", want: []string{line}, guide: true, game: "the totem's duration is on its Forever spell page", src: fzTotemSrc, before: true},
		{q: "What does Tremor Totem do?", class: "SHAMAN", want: []string{line}, guide: true, game: "the totem's effect is on its Forever spell page", src: fzTotemSrc, before: true},
		{q: "Does a shaman need an ankh?", class: "SHAMAN", want: []string{line}, guide: true, game: "Reincarnation uses an Ankh: on the Forever shaman guide", src: fzTotemSrc, before: true},
		{q: "Which quest gives me the Earth Totem?", class: "SHAMAN", level: 10, want: []string{quest}, guide: true, game: "the level 4 Call of Earth quest teaches Earth Totem", src: fzTotemSrc},
		{q: "What do I need for the Call of Water quest?", class: "SHAMAN", level: 20, want: []string{quest}, guide: true, game: "the level 20 Call of Water quest teaches Water Totem", src: fzTotemSrc},
		{q: "What level is the shaman Call of Air quest?", class: "SHAMAN", want: []string{quest}, guide: true, game: "the level 30 Call of Air quest teaches Air Totem", src: fzTotemSrc},
	}
	fzRun(t, "shaman-totems", "Offline shaman totems: level, class quest and effect", cases)
}

// TestOfflineBenchmarkWarlockSummons: a warlock minion's summon level, class quest and abilities: the data holds the level of each summon spell and no minion row or quest; a minion named by itself ("a Succubus",
// "the Felhunter") reads as the spell that summons it, and the advisor says what the data lacks and lets the model read a guide page.
func TestOfflineBenchmarkWarlockSummons(t *testing.T) {
	min := "Warlock minions:"
	quest := "Class quest chains:"
	lvl := func(spell string) string {
		return fmt.Sprintf("%s (warlock): level %d.", spell, cqSpellAt(t, "WARLOCK", spell))
	}
	cases := []fzCase{
		{q: "At what level can I summon a Felhunter?", class: "WARLOCK", want: []string{min, lvl("Summon Felhunter")}, guide: true, game: "Summon Felhunter is learned at level 30 after a class quest", src: fzSumSrc, before: true},
		{q: "What level can a warlock summon the Felhunter?", class: "WARLOCK", want: []string{min, lvl("Summon Felhunter")}, guide: true, game: "Summon Felhunter is learned at level 30", src: fzSumSrc, before: true},
		{q: "At what level do I get a Succubus?", class: "WARLOCK", want: []string{min, lvl("Summon Succubus")}, guide: true, game: "Summon Succubus is learned at level 20", src: fzSumSrc, before: true},
		{q: "What level does a warlock learn Summon Imp?", class: "WARLOCK", want: []string{min, lvl("Summon Imp")}, noGuide: true, game: "Summon Imp is known from level 1", src: fzSumSrc},
		{q: "What level is the warlock Summon Voidwalker quest?", class: "WARLOCK", want: []string{quest, lvl("Summon Voidwalker")}, guide: true, game: "the warlock Voidwalker quest and spell are at level 10", src: fzSumSrc},
		{q: "Does the warlock Succubus need a quest?", class: "WARLOCK", want: []string{quest, lvl("Summon Succubus")}, guide: true, game: "the Succubus is a class quest reward at level 20", src: fzSumSrc, before: true},
		{q: "Which warlock minion needs a quest?", class: "WARLOCK", want: []string{quest}, guide: true, game: "the Voidwalker, Succubus and Felhunter each need a class quest", src: fzSumSrc, before: true},
		{q: "How do I get the Felhunter quest?", class: "WARLOCK", want: []string{quest}, guide: true, game: "the level 30 warlock quest teaches Summon Felhunter", src: fzSumSrc},
		{q: "What do I need to summon an Infernal?", class: "WARLOCK", want: []string{min}, guide: true, game: "Inferno (level 50) summons an Infernal and uses an Infernal Stone", src: fzSumSrc, before: true},
		{q: "What do I need to summon a Doomguard?", class: "WARLOCK", want: []string{min}, guide: true, game: "Ritual of Doom (level 60) needs a group and a Demonic Figurine", src: fzSumSrc, before: true},
		{q: "How many people does Ritual of Summoning need?", class: "WARLOCK", want: []string{"Class reagents, soul shards, totems and rituals:", lvl("Ritual of Summoning")}, guide: true, game: "Ritual of Summoning (level 20) needs three players to click and a Soul Shard", src: fzSumSrc, before: true},
		{q: "What level is Eye of Kilrogg?", class: "WARLOCK", want: []string{lvl("Eye of Kilrogg")}, noGuide: true, game: "Eye of Kilrogg is learned at level 22", src: fzSumSrc},
		{q: "What is the best warlock minion for leveling?", class: "WARLOCK", want: []string{min}, guide: false, noGuide: true, game: "the data holds no minion row; the line says so", src: fzSumSrc},
	}
	fzRun(t, "warlock-summons", "Offline warlock summons: level, class quest and what they need", cases)
}
