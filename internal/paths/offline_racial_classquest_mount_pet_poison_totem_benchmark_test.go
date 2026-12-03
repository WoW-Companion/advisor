package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline racial ability, class quest, class mount, hunter pet, rogue poison and shaman totem recheck: what the advisor puts in front of the model to questions about what a race
// gives, how a class gets a spell, form, totem or mount, how a hunter keeps, names and loses a pet, how a rogue applies and buys poisons and picks a chest, and how a shaman places, moves and
// learns totems, in wordings the earlier benchmarks did not use, beside the dataset's class_spells rows and the game's own values (the Forever guides and the Warcraft Wiki pages the earlier
// benchmarks cite; no browser was used). The dataset holds no race table or racial row, no class quest line, no warlock or paladin class mount spell, no pet ability or diet row, no Poisons
// or Pick Lock spell and no totem effect, so a question it cannot answer must carry the line that says so, name nothing from memory and let the model read a guide page; what it does hold
// (the level a totem, form, summon or pet spell is learned at) is checked against the game's levels. A row marked "before" gave the model no line, a wrong one or no spell level before the
// fix. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rkRaceSrc   = "dataset: no race table, racial ability or passive row; game: Warcraft Wiki Racial abilities (Classic Era races) and the Forever race pages"
	rkQuestSrc  = "dataset: no class quest line, quest prerequisite or reward (quests_observed names a few class quests); game: Warcraft Wiki class quests and the Forever class pages"
	rkMountSrc  = "dataset class_spells (no Summon Felsteed, Dreadsteed, Warhorse or Charger row), items (a mount's level and binding only); game: Warcraft Wiki Warlock and Paladin class quests (mounts at 40 and 60)"
	rkPetSrc    = "dataset: no pet diet, family name, pet skill or stable row (npcs has a numeric family id only); game: Warcraft Wiki Hunter pets, Pet skills, Pet food, the Forever hunter pet guide"
	rkPoisonSrc = "dataset recipes (Poisons rows: skill, colours, reagents), no Poisons spell in class_spells, no poison effect or application rule; game: Warcraft Wiki Poisons and the Forever rogue guide"
	rkLockSrc   = "dataset: no lock table, Pick Lock spell row or lockbox contents (a lockbox is an item row); game: Warcraft Wiki Lockpicking"
	rkTotemSrc  = "dataset class_spells (class_id 7: totem name, rank, level; no effect, range, duration, cost or limit); game: Warcraft Wiki Totem (shaman), Shaman class quests"
	rkLevelSrc  = "dataset class_spells (name, rank, level); game: Warcraft Wiki class spell pages (the level a spell is learned at)"
	rkQuietSrc  = "no such question: the line must not be added"

	rkRaceLine  = "Racial traits:"
	rkQuestLine = "Class quest chains:"
	rkPetLine   = "Hunter pets, diet, abilities and taming:"
	rkMinion    = "Warlock minions:"
	rkPoison    = "Rogue poisons:"
	rkLock      = "Lockpicking:"
	rkTotem     = "Class reagents, soul shards, totems and rituals:"
	rkRide      = "Riding and mounts:"
)

// rkSpell checks the "Class spell levels" line for a question put by a character of the class: each case names the spell and the level its first rank is learned at in the game.
type rkSpellCase struct {
	q, class, spell, lv, game string
	before                    bool
}

func rkSpellRun(t *testing.T, area, title string, cases []rkSpellCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		c := ieChar(60)
		c.Class = tc.class
		facts := ask.SpellFacts(c, usabStore(), tc.q)
		line, bad := "", ""
		for _, l := range strings.Split(facts, "\n") {
			if strings.HasPrefix(l, "- "+tc.spell+" (") {
				line = l
			}
		}
		switch {
		case line == "":
			bad = "no spell level line for " + tc.spell
		case !strings.Contains(line, "level "+tc.lv):
			bad = fmt.Sprintf("the line does not give level %s", tc.lv)
		}
		got := line
		if got == "" {
			got = "no spell level line"
		}
		out = append(out, prRow(tc.q, got, fmt.Sprintf("%s learned at level %s; game: %s", tc.spell, tc.lv, tc.game), rkLevelSrc, tc.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkRacialNewWords: what a race gives, asked as "do gnomes get an escape from roots", "do trolls get an attack speed buff", "what do night elves get for druids": the dataset has no
// racial row, so the advisor says so, gives no figure from memory and lets the model read a guide page.
func TestOfflineBenchmarkRacialNewWords(t *testing.T) {
	race := func(q, class, game string, before bool) axCase {
		return axCase{q: q, class: class, want: []string{rkRaceLine}, guide: 1, game: game, src: rkRaceSrc, before: before}
	}
	axRun(t, "racial-new-words", "Offline racial abilities: effects asked by what a race gets", []axCase{
		race("Do gnomes get an escape from roots?", "HUNTER", "gnomes have Escape Artist, which frees them from roots and snares", true),
		race("Do night elves get a stealth ability?", "HUNTER", "night elves have Shadowmeld", true),
		race("Do trolls get an attack speed buff?", "WARLOCK", "trolls have Berserking, a haste active", true),
		race("Do dwarves resist frost?", "WARLOCK", "dwarves have a Frost Resistance passive and Stoneform", true),
		race("What do night elves get for druids?", "DRUID", "the night elf racials (Shadowmeld, Quickness, Wisp Spirit, Nature Resistance) are the same for every class", true),
		race("Does a gnome get more intellect?", "MAGE", "gnomes have Expansive Mind", true),
		race("Does Escape Artist remove a root?", "MAGE", "Escape Artist is the gnome active that frees them from roots", false),
		race("What does Shadowmeld do?", "MAGE", "the night elf active that lets them hide while still", false),
		race("How long does War Stomp stun for?", "WARRIOR", "War Stomp is the tauren stun", false),
		race("Do tauren get extra health?", "HUNTER", "tauren have Endurance, a health passive", false),
		race("Which race has the best racial for a hunter?", "HUNTER", "a comparison is on the Forever race guide", false),
		race("Can I use Will of the Forsaken against fear?", "MAGE", "the undead active that breaks fear, charm and sleep", false),
	})
}

// TestOfflineBenchmarkRacialControls: a question that names a race and no racial gets no racial line.
func TestOfflineBenchmarkRacialControls(t *testing.T) {
	no := func(q, game string) axCase {
		return axCase{q: q, class: "WARRIOR", not: []string{rkRaceLine}, game: game, src: rkQuietSrc}
	}
	axRun(t, "racial-controls", "Offline racial abilities: no racial line for other questions", []axCase{
		no("Do orcs get a quest in Durotar?", "a quest question, no racial named"),
		no("Where do gnomes start the game?", "a starting-zone question"),
		no("Where do undead players hearth to?", "a travel question"),
		no("Do dwarves have a capital city?", "a city question"),
	})
}

// TestOfflineBenchmarkClassQuestFirst: how a class gets its first totem, demon or the Poisons skill: the dataset holds no class quest, so the line that says so is added, and no quest is named from memory.
func TestOfflineBenchmarkClassQuestFirst(t *testing.T) {
	q := func(q, class, line, game string, before bool) axCase {
		return axCase{q: q, class: class, want: []string{line}, guide: 1, game: game, src: rkQuestSrc, before: before}
	}
	axRun(t, "classquest-first", "Offline class quests: the first totem, the first demon and the Poisons quest", []axCase{
		q("How do I get my first totem?", "SHAMAN", rkQuestLine, "the shaman's first totem comes from the level 4 class quest", true),
		q("Where do I get the poison quest?", "ROGUE", rkQuestLine, "the rogue learns Poisons at level 20 (the Forever rogue guide)", true),
		q("How do I get my first demon?", "WARLOCK", rkMinion, "Summon Imp is the warlock's first minion, with no quest", true),
		q("What is the warlock's first minion?", "WARLOCK", rkMinion, "Summon Imp", false),
		q("Where do I get the Dreadsteed quest?", "WARLOCK", rkQuestLine, "the warlock epic mount quest at level 60", false),
		q("What's the quest for Travel Form?", "DRUID", rkQuestLine, "the druid's Travel Form quest at level 30", false),
		q("Which quest gives Earth Totem?", "SHAMAN", rkQuestLine, "the shaman's level 4 Call of Earth quest", false),
		q("Where is the class quest for Berserker Stance?", "WARRIOR", rkQuestLine, "the warrior's stance quests", false),
	})
}

// TestOfflineBenchmarkClassMountRows: the class mounts of the warlock and the paladin: the dataset has no Summon Felsteed, Dreadsteed, Warhorse or Charger spell and no quest, cost or level for them,
// so the advisor frames the question and names none; the game gives level 40 and level 60.
func TestOfflineBenchmarkClassMountRows(t *testing.T) {
	m := func(q, class, game string) axCase {
		return axCase{q: q, class: class, want: []string{rkRide}, guide: 1, game: game, src: rkMountSrc, data: "the dataset holds no mount spell, quest or cost row; the game and the guides give level 40 and level 60"}
	}
	axRun(t, "classmount-rows", "Offline class mounts: the warlock's and the paladin's, no row in the data", []axCase{
		m("When can I ride the Dreadsteed?", "WARLOCK", "the Dreadsteed is the warlock's level 60 mount"),
		m("How much does the Felsteed cost?", "WARLOCK", "the Felsteed is a level 40 class quest, no mount to buy"),
		m("Can a warlock ride a mount before 40?", "WARLOCK", "the first warlock mount is the level 40 Felsteed"),
		m("At what level do I get the Charger?", "PALADIN", "the Charger is the paladin's level 60 mount"),
		m("Do I need riding skill for the Warhorse?", "PALADIN", "the Warhorse is the paladin's level 40 class mount"),
		m("What are the paladin level 60 mount quest steps?", "PALADIN", "the Charger quest chain is on the Forever paladin guide"),
	})
}

// TestOfflineBenchmarkSpellLevelsGet: "how do I get" and "where do I get" a class spell, form, totem or summon is a question for the level it is learned at: the line gives the dataset's level.
func TestOfflineBenchmarkSpellLevelsGet(t *testing.T) {
	rkSpellRun(t, "spell-levels-get", "Offline class spells asked as \"how do I get\": the level a spell, form, totem or summon is learned at", []rkSpellCase{
		{"How do I get Mana Spring Totem?", "SHAMAN", "Mana Spring Totem", "26", "Mana Spring Totem at level 26", true},
		{"How do I get Stoneskin Totem?", "SHAMAN", "Stoneskin Totem", "4", "Stoneskin Totem at level 4", true},
		{"How do I get Windfury Totem?", "SHAMAN", "Windfury Totem", "32", "Windfury Totem at level 32", true},
		{"Where do I get Healing Stream Totem?", "SHAMAN", "Healing Stream Totem", "20", "Healing Stream Totem at level 20", true},
		{"Where do I get Grounding Totem?", "SHAMAN", "Grounding Totem", "30", "Grounding Totem at level 30", true},
		{"How do I get Tremor Totem?", "SHAMAN", "Tremor Totem", "18", "Tremor Totem at level 18", true},
		{"How do I get Ghost Wolf?", "SHAMAN", "Ghost Wolf", "20", "Ghost Wolf at level 20", true},
		{"How do I get the Reincarnation spell?", "SHAMAN", "Reincarnation", "30", "Reincarnation at level 30", true},
		{"Where do I get Inferno?", "WARLOCK", "Inferno", "50", "Inferno at level 50", true},
		{"How do I get a Felhunter?", "WARLOCK", "Summon Felhunter", "30", "Summon Felhunter at level 30", true},
		{"How do I get a Succubus?", "WARLOCK", "Summon Succubus", "20", "Summon Succubus at level 20", true},
		{"Where do I get a Voidwalker?", "WARLOCK", "Summon Voidwalker", "10", "Summon Voidwalker at level 10", true},
		{"Where do I get Bear Form?", "DRUID", "Bear Form", "10", "Bear Form at level 10", false},
		{"How do I get Aquatic Form?", "DRUID", "Aquatic Form", "16", "Aquatic Form at level 16", false},
		{"How do I get Travel Form?", "DRUID", "Travel Form", "30", "Travel Form at level 30", false},
		{"How do I get Tame Beast?", "HUNTER", "Tame Beast", "10", "Tame Beast at level 10", false},
		{"What level do I need for Cat Form?", "DRUID", "Cat Form", "20", "Cat Form at level 20", false},
		{"At what level does a shaman get Searing Totem?", "SHAMAN", "Searing Totem", "10", "Searing Totem at level 10", false},
	})
}

// TestOfflineBenchmarkPetKeeping: how a hunter abandons, renames, dismisses or revives a pet, what happens when it dies, whether a boar can use Charge and how two families differ: the dataset has no
// row for any of them, so the advisor says so, names no family skill or rule from memory and lets the model read a guide page.
func TestOfflineBenchmarkPetKeeping(t *testing.T) {
	p := func(q, game string, before bool) axCase {
		return axCase{q: q, class: "HUNTER", want: []string{rkPetLine}, guide: 1, game: game, src: rkPetSrc, before: before}
	}
	axRun(t, "pet-keeping", "Offline hunter pets: abandon, rename, dismiss, revive and family skills", []axCase{
		p("How do I abandon my pet?", "a pet is abandoned from the stable master or by taming a new one; the Forever hunter pet guide", true),
		p("How do I rename my pet?", "a pet is renamed once, from its pet panel, after taming; the Forever hunter pet guide", true),
		p("How do I dismiss my pet?", "Dismiss Pet is a hunter spell learned at level 10", true),
		p("How do I revive my dead pet?", "Revive Pet is a hunter spell learned at level 10", true),
		p("What happens when my pet dies?", "a dead pet is revived with Revive Pet; the Forever hunter pet guide", true),
		p("Can a boar use Charge?", "Charge is a boar pet skill taught by a pet skill book", true),
		p("What's the difference between a cat and a wolf pet?", "pet families differ in skills and diet: on the Forever hunter pet guide", true),
		{q: "What does Beast Lore tell me?", class: "HUNTER", want: []string{"Hunter pet spells (Call Pet"}, game: "Beast Lore shows a beast's family, diet and abilities; the pet spell line holds its level only", src: rkPetSrc},
		p("How do I tame a rare pet?", "Tame Beast works on a rare beast of a tameable family", false),
		p("How do I increase my pet's happiness?", "feeding a food the pet likes raises happiness", false),
		p("Can I tame an elite?", "elite beasts can be tamed in Classic", false),
		p("How many stable slots can I buy?", "stable slots are bought from a stable master", false),
	})
}

// TestOfflineBenchmarkPetControls: a question about a quest, a guild or a mount gets no hunter pet line, though it names rename, abandon or dismiss.
func TestOfflineBenchmarkPetControls(t *testing.T) {
	no := func(q, class string) axCase {
		return axCase{q: q, class: class, not: []string{rkPetLine}, game: "no pet is meant: no hunter pet line", src: rkQuietSrc}
	}
	axRun(t, "pet-controls", "Offline hunter pets: no pet line for other questions", []axCase{
		no("How do I abandon a quest?", "HUNTER"),
		no("How do I rename my guild?", "HUNTER"),
		no("How do I dismiss my mount?", "HUNTER"),
		no("How do I release my spirit?", "HUNTER"),
		no("What happens when my mount dies?", "HUNTER"),
	})
}

// TestOfflineBenchmarkPoisonAndLockNewWords: how many poisons a weapon takes, a poison on both hands, whether Poisons is a profession, where a poison is bought and what makes it, and how a chest is
// picked: the dataset holds the Poisons recipe rows and no effect, rule, vendor or lock, so the advisor says so and names none from memory.
func TestOfflineBenchmarkPoisonAndLockNewWords(t *testing.T) {
	r := func(q, game string, before bool) axCase {
		return axCase{q: q, class: "ROGUE", want: []string{rkPoison}, guide: 1, game: game, src: rkPoisonSrc, before: before}
	}
	l := func(q, game string, before bool) axCase {
		return axCase{q: q, class: "ROGUE", want: []string{rkLock}, guide: 1, game: game, src: rkLockSrc, before: before}
	}
	axRun(t, "poison-lock-new-words", "Offline rogue poisons and lockpicking: application, vendors, reagents and chests", []axCase{
		r("How many poisons can I apply to a weapon?", "one poison at a time on a weapon; no application rule in the data", true),
		r("Can I have a poison on both weapons?", "a rogue poisons the main hand and the off hand, one each", true),
		r("Which poison do I use on my main hand?", "the choice rests on the weapon; no poison effect in the data", true),
		r("Is Poisons a profession?", "Poisons is a rogue class skill, not a profession; the Poisons recipe rows hold its skill", true),
		r("Can I buy poisons from a vendor?", "poisons are crafted with the Poisons skill, and no poison row names a vendor", true),
		r("Where do I buy Dust of Decay?", "the reagents of a poison are sold by a reagent vendor; the Poisons recipe rows list them", true),
		r("What do I need to make Deadly Poison?", "the Poisons recipe row names the reagents and the skill", false),
		r("How long does a poison last?", "no duration in the data", false),
		r("Can I apply poison to my offhand?", "an off hand weapon takes its own poison", false),
		l("How do I pick a Mithril chest?", "a rogue picks a chest with Pick Lock; the lock's skill is in no table", true),
		l("How do I train lockpicking?", "Pick Lock is a rogue spell; no row in class_spells", false),
		l("Can a non-rogue pick locks?", "only a rogue has Pick Lock; others need a key or a rogue", false),
	})
}

// TestOfflineBenchmarkTotemNewWords: how many totems a shaman has out, whether one can be moved, recalled or replaced, whether a totem costs a reagent or needs a totem item, and what a totem breaks:
// the dataset holds a totem's name, rank and level only, so the advisor says so and names no effect, range or limit from memory.
func TestOfflineBenchmarkTotemNewWords(t *testing.T) {
	m := func(q, game string, before bool) axCase {
		return axCase{q: q, class: "SHAMAN", want: []string{rkTotem}, guide: 1, game: game, src: rkTotemSrc, before: before}
	}
	axRun(t, "totem-new-words", "Offline shaman totems: placing, moving, recalling and what a totem breaks", []axCase{
		m("Can I move my totems?", "a totem stays where it is dropped; Totemic Recall takes it back (no row in the data)", true),
		m("How do I recall totems?", "Totemic Recall is a shaman spell; the data holds its level", true),
		m("How do I replace a totem?", "a totem of the same element replaces the old one", true),
		m("Do totems need a totem item?", "a totem needs a reagent in the game; the data holds no totem reagent table", true),
		m("Which totems cost reagents?", "the totem reagents are in no table; the Forever shaman guide lists them", true),
		m("Does Tremor Totem break fear?", "Tremor Totem removes fear, charm and sleep effects; the data holds no effect", true),
		m("Do I need Water Totem for Mana Spring?", "Mana Spring Totem is a water totem; the data holds no element", true),
		m("Do I need an Air Totem to cast Windfury?", "Windfury Totem is an air totem and needs no other totem", true),
		m("Where do I train shaman totems in Orgrimmar?", "the shaman trainer's place is on the Forever shaman page; the data holds no trainer position", true),
		m("How many totems can a shaman drop?", "one totem of each element at a time", false),
		m("How long does a totem last?", "no duration in the data", false),
		m("What does Grounding Totem do?", "Grounding Totem draws a harmful spell; no effect in the data", false),
	})
}

// TestOfflineBenchmarkRowsTheDataLacks: the level a rogue learns Pick Lock and Poisons, a totem's effect, what a wolf eats and what Stoneform removes are each in the game and the guides and in no row of the
// dataset: the advisor says so, names none, and the row is a data finding.
func TestOfflineBenchmarkRowsTheDataLacks(t *testing.T) {
	axRun(t, "rows-data-lacks", "Offline racial, pet, poison and totem answers: values the data lacks", []axCase{
		{q: "At what level does a rogue learn Pick Lock?", class: "ROGUE", want: []string{rkLock}, guide: 1, game: "Pick Lock is learned at level 16", src: rkLockSrc, data: "class_spells holds no Pick Lock row for the rogue; the game gives level 16"},
		{q: "At what level does a rogue learn Poisons?", class: "ROGUE", want: []string{rkPoison}, guide: 1, game: "Poisons is learned at level 20", src: rkPoisonSrc, data: "class_spells holds no Poisons spell; the game gives level 20"},
		{q: "What does Searing Totem do?", class: "SHAMAN", want: []string{rkTotem}, guide: 1, game: "Searing Totem attacks nearby enemies with fire damage", src: rkTotemSrc, data: "class_spells holds a totem's name, rank and level only, no effect"},
		{q: "What does a wolf eat?", class: "HUNTER", want: []string{rkPetLine}, guide: 1, game: "wolves eat meat", src: rkPetSrc, data: "no pet diet row; the game and the guides give each family's food"},
		{q: "What does Stoneform remove?", class: "WARRIOR", want: []string{rkRaceLine}, guide: 1, game: "the dwarf active that removes poison and disease effects", src: rkRaceSrc, data: "no racial row; the game and the guides give the effect"},
	})
}
