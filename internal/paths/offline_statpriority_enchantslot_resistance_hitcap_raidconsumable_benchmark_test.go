package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/stats"
)

// The offline stat priority, enchant by slot, resistance gear, defense and hit cap and raid consumable recheck: what the advisor puts in front of the model when a player asks, in words the earlier benchmarks did
// not use, which stat a class and spec should stack, which enchant goes on a slot, which resistance gear and how much resistance a raid boss wants, how much hit or defense a character needs, and which flasks,
// elixirs, potions, food and weapon buffs a raid takes, beside the dataset's rows (items with resistance stat types, Enchanting recipes and their slot word, Alchemy and Cooking recipes, item levels and prices) and
// the values the Forever class and wow-professions guides give (no browser was used). The dataset holds no stat priority, hit or defense cap, enchant effect or ranking, boss resistance or list of raid
// consumables, so a case it cannot answer checks that the advisor says so, names nothing from memory and lets the model read a guide page: the difference is the dataset's, marked "(data)". A stat priority is
// the advisor's own stat compass (internal/stats), compared with the order the guides give. A row marked "before" gave the model a wrong line, no line or no guide lookup before the fix. make
// offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	spPrioSrc = "advisor stat compass (internal/stats, curated ballpark table); the dataset has no stat priority table; game: the Forever class guides' stat order by spec"
	spCapSrc  = "dataset items (the Hit, Defense and Resilience ratings an item carries; no cap, no percentage conversion); game: the Forever class guides (melee hit cap 9% for special attacks and 28% for white dual wield against a level 63 boss, 16% spell hit, 490 defense for crit immunity)"
	spEnchSrc = "dataset recipes (Enchanting: the slot is the word after \"Enchant\" in a formula's name; learn_skill), no enchant effect or ranking; game: the Forever enchanting guides rank the enchant of each slot"
	spResSrc  = "dataset items (class 4, stat types 51 to 56 with an amount), recipes (protection potions); no boss resistance or cap; game: five resistance per level of the attacker reach the 75% ceiling (315 against a level 63 boss), the Forever raid guides name the fights"
	spRaidSrc = "dataset items (level, binding, vendor price), recipes (Alchemy, Cooking: learn_skill); no list of what a raid expects and no consumable effect; game: the Forever raid consumable guides"

	spCombatMark = "Combat ratings and caps:"
	spRaidMark   = "Raid consumables:"
	spConsMark   = "Consumables (flasks, elixirs"
	spEnchMark   = "Enchants and gems:"
	spResMark    = "Resistance gear (items class 4"
	spStackMark  = "Stack size:"
	spLootMark   = "Boss and raid loot:"
)

// spFacts is every facts line the advisor adds for a question of these kinds, for a level 60 character of the class, in the order the ask path adds them.
func spFacts(q, class string) string { return rzFacts(q, class) }

func spRun(t *testing.T, area, title string, cases []egCase, n, per int) {
	t.Helper()
	lo, hi := n*per, n*per+per
	if hi > len(cases) {
		hi = len(cases)
	}
	egRunWith(t, spFacts, area, title, cases[lo:hi])
}

// spPrioCase is a spec's stat order the guides give, asked in a wording that names no priority table.
type spPrioCase struct {
	q, class, spec, role string
	order                []string // the stats the guides put first, in order
	before               bool     // before the fix the question did not reach the stat compass
}

func spPrioCases() []spPrioCase {
	return []spPrioCase{
		{"What should a fury warrior stack first?", "WARRIOR", "Fury", "damage", []string{"strength", "agility"}, true},
		{"Which stat comes first for an arms warrior?", "WARRIOR", "Arms", "damage", []string{"strength"}, false},
		{"What stat does a protection warrior want most?", "WARRIOR", "Protection", "tank", []string{"stamina"}, false},
		{"What is the main stat for a retribution paladin?", "PALADIN", "Retribution", "damage", []string{"strength"}, false},
		{"Which stat should a holy paladin stack?", "PALADIN", "Holy", "healer", []string{"intellect"}, false},
		{"What are the best stats for a marksmanship hunter?", "HUNTER", "Marksmanship", "damage", []string{"agility", "stamina"}, false},
		{"Strength or agility for a subtlety rogue?", "ROGUE", "Subtlety", "damage", []string{"agility", "strength"}, false},
		{"What is the stat order for a shadow priest?", "PRIEST", "Shadow", "damage", []string{"intellect"}, false},
		{"Should an enhancement shaman stack strength or agility?", "SHAMAN", "Enhancement", "damage", []string{"strength", "agility"}, false},
		{"What stat should an elemental shaman want most?", "SHAMAN", "Elemental", "damage", []string{"intellect"}, false},
		{"Which stats matter most for a fire mage?", "MAGE", "Fire", "damage", []string{"intellect"}, false},
		{"What should a destruction warlock stack?", "WARLOCK", "Destruction", "damage", []string{"intellect", "stamina"}, true},
		{"Agility or strength for a feral druid in cat form?", "DRUID", "Feral Combat", "damage", []string{"agility", "strength"}, false},
		{"What stat should a bear tank stack first?", "DRUID", "Feral Combat", "tank", []string{"stamina", "agility"}, false},
		{"What stat matters most for a restoration druid?", "DRUID", "Restoration", "healer", []string{"intellect", "spirit"}, false},
	}
}

var spPrio = spPrioCases()

// spPrioRun checks that the question goes to the stat compass and that the compass gives the order the guides give.
func spPrioRun(t *testing.T, n, per int) {
	t.Helper()
	lo, hi := n*per, n*per+per
	if hi > len(spPrio) {
		hi = len(spPrio)
	}
	var out []benchRow
	for _, tc := range spPrio[lo:hi] {
		lv := 40
		c := character.Character{Name: "Bench", Class: tc.class, Level: &lv, Profile: &character.Profile{Role: tc.role, Focus: "leveling", Spec: tc.spec}}
		r := stats.Check(c, nil, "")
		got := strings.Join(r.Priority, " > ")
		n := min(len(tc.order), len(r.Priority))
		bad := ""
		switch {
		case !ask.StatQuestion(ask.Question{Text: tc.q}):
			bad = "the question does not reach the stat compass"
		case len(r.Priority) < len(tc.order) || strings.Join(r.Priority[:n], ",") != strings.Join(tc.order, ","):
			bad = "another stat order than the guides'"
		}
		out = append(out, prRow(tc.q, "stat compass: "+got, strings.Join(tc.order, " > ")+" first", spPrioSrc, tc.before, bad))
	}
	finish(t, "stat-priority-by-spec", "Offline stat priority by class and spec", out)
}

func TestOfflineBenchmarkSpPrioA(t *testing.T) { spPrioRun(t, 0, 5) }
func TestOfflineBenchmarkSpPrioB(t *testing.T) { spPrioRun(t, 1, 5) }
func TestOfflineBenchmarkSpPrioC(t *testing.T) { spPrioRun(t, 2, 5) }

// spStackCases: a question of which stat to stack is a stat question, no item stack size, and keeps its own line.
func spStackCases() []egCase {
	return []egCase{
		{q: "Should an enhancement shaman stack agility or strength?", class: "SHAMAN", not: []string{spStackMark}, game: "a stat question for the stat compass: the item stack size line does not apply", src: spPrioSrc, before: true},
		{q: "Is spirit worth stacking as a mage?", class: "MAGE", want: []string{"Mana regeneration:"}, not: []string{spStackMark}, guide: 1, game: "a mana regeneration question: Spirit is worth little while casting (the five-second rule)", src: spPrioSrc, before: true},
		{q: "Which stat should a feral druid tank stack?", class: "DRUID", want: []string{"Tank gear and defense:"}, not: []string{spStackMark}, guide: 1, game: "a tank's stat question: Stamina, Agility and armor", src: spPrioSrc, before: true},
		{q: "Is it worth stacking intellect as a holy priest?", class: "PRIEST", not: []string{spStackMark}, game: "a stat question for the stat compass", src: spPrioSrc, before: true},
		{q: "How many potions stack in one bag slot?", want: []string{spStackMark}, game: "an item stack size question keeps its line", src: spPrioSrc},
	}
}

var spStack = spStackCases()

func TestOfflineBenchmarkSpStackA(t *testing.T) {
	spRun(t, "stat-stack-wording", "Offline stacking a stat is no item stack", spStack, 0, 3)
}
func TestOfflineBenchmarkSpStackB(t *testing.T) {
	spRun(t, "stat-stack-wording", "Offline stacking a stat is no item stack", spStack, 1, 3)
}

// spCapCases: how much hit or defense a character needs: the combat rating line says the data holds no cap, and a guide page may be read.
func spCapCases() []egCase {
	c := func(q, class, game string, before bool) egCase {
		return egCase{q: q, class: class, want: []string{spCombatMark}, guide: 1, game: game, src: spCapSrc, data: "the dataset holds no hit or defense cap, no conversion of a rating to a percentage and no crit immunity figure", before: before}
	}
	return []egCase{
		c("Do I need 490 defense to tank Molten Core?", "WARRIOR", "490 defense makes a tank immune to critical hits from a level 63 boss", true),
		c("How much defense skill makes a warrior uncrittable?", "WARRIOR", "490 defense skill makes a tank uncrittable by a raid boss", false),
		c("How many defense do I need to tank a raid boss without being crit?", "PALADIN", "490 defense for crit immunity against a level 63 boss", true),
		c("How much hit does a rogue need with daggers?", "ROGUE", "9% for special attacks, 28% for white damage dual wielding", false),
		c("What is the spell hit cap for a mage against a raid boss?", "MAGE", "16% spell hit against a level 63 boss", false),
		c("How much hit rating do I need for a two-handed warrior?", "WARRIOR", "9% hit for special attacks against a level 63 boss", false),
		c("How much resilience do I need?", "WARRIOR", "a player-versus-player stat, with no cap of its own", false),
	}
}

var spCap = spCapCases()

func TestOfflineBenchmarkSpCapA(t *testing.T) {
	spRun(t, "defense-hit-cap", "Offline defense and hit caps: the data holds none", spCap, 0, 3)
}
func TestOfflineBenchmarkSpCapB(t *testing.T) {
	spRun(t, "defense-hit-cap", "Offline defense and hit caps: the data holds none", spCap, 1, 3)
}
func TestOfflineBenchmarkSpCapC(t *testing.T) {
	spRun(t, "defense-hit-cap", "Offline defense and hit caps: the data holds none", spCap, 2, 3)
}

// spEnchantCases: which enchants a slot has, from the formulas' names, and the picks the data cannot rank.
func spEnchantCases() []egCase {
	slot := func(q, class, slot string, before bool, not ...string) egCase {
		return egCase{q: q, class: class, want: []string{"- Enchanting formulas for " + slot + ":"}, not: not, game: "the Enchanting formulas of the " + slot + " slot, named as the word after \"Enchant\"", src: spEnchSrc, before: before}
	}
	pick := func(q, class string, before bool) egCase {
		return egCase{q: q, class: class, want: []string{spEnchMark, "no ranking of enchants"}, guide: 1, game: "the Forever enchanting guides name the best enchant of the slot for the class", src: spEnchSrc,
			data: "the dataset holds no enchant ranking or class pick: the advisor says so and names none", before: before}
	}
	return []egCase{
		slot("What should I enchant my bracers with?", "PRIEST", "Bracer", true),
		slot("What enchant goes on a two-hand weapon?", "WARRIOR", "2H Weapon", true, "- Enchanting formulas for Gloves:"),
		slot("Which enchants fit a one-handed weapon?", "ROGUE", "Weapon", false, "- Enchanting formulas for Gloves:"),
		slot("Should I enchant my offhand?", "WARRIOR", "Off-Hand", true),
		slot("What enchant can I put on my gloves?", "MAGE", "Gloves", false),
		slot("Can I put an enchant on my cloak?", "ROGUE", "Cloak", false),
		{q: "What is the best head enchant at level 60?", class: "WARRIOR", want: []string{spEnchMark, "- Enchanting formulas for that slot: none in the data"}, guide: 1,
			game: "no head enchant is an Enchanting formula (a head enchant comes from a faction vendor), so the slot has none", src: spEnchSrc, before: true},
		pick("What are the best enchants for a rogue?", "ROGUE", true),
		pick("What enchant is best for a tank's chest?", "WARRIOR", true),
		pick("Which enchants should I put on a priest's cloak and bracers?", "PRIEST", true),
		{q: "At what skill do I learn Enchant Bracer - Minor Stamina?", class: "PRIEST", want: []string{"Enchant Bracer - Minor Stamina"}, guide: -1, game: "a formula's skill is a recipe row: no guide page is needed", src: spEnchSrc},
	}
}

var spEnchant = spEnchantCases()

func TestOfflineBenchmarkSpEnchantA(t *testing.T) {
	spRun(t, "enchant-by-slot", "Offline enchant advice by slot", spEnchant, 0, 3)
}
func TestOfflineBenchmarkSpEnchantB(t *testing.T) {
	spRun(t, "enchant-by-slot", "Offline enchant advice by slot", spEnchant, 1, 3)
}
func TestOfflineBenchmarkSpEnchantC(t *testing.T) {
	spRun(t, "enchant-by-slot", "Offline enchant advice by slot", spEnchant, 2, 3)
}
func TestOfflineBenchmarkSpEnchantD(t *testing.T) {
	spRun(t, "enchant-by-slot", "Offline enchant advice by slot", spEnchant, 3, 3)
}

// spResistCases: the resistance gear a class may wear, the rule and the potions; the resistance a boss asks for is not in the data.
func spResistCases() []egCase {
	gear := func(q, class, game string, before bool, want ...string) egCase {
		return egCase{q: q, class: class, want: append([]string{spResMark}, want...), guide: 1, game: game, src: spResSrc, data: "the dataset holds no resistance a boss or raid asks for and no cap", before: before}
	}
	return []egCase{
		gear("How much frost resistance does a priest need for Sapphiron?", "PRIEST", "the Forever guides name the frost resistance Sapphiron asks for", false, "The question names no gear, so no piece is listed"),
		gear("Which shadow resistance items should a warrior wear for Nefarian?", "WARRIOR", "the Forever guides name the shadow resistance gear for Nefarian", false, "Shadow resistance:"),
		gear("What nature resistance gear can I wear for Hakkar?", "PRIEST", "the Forever guides name the nature resistance gear for Hakkar", false, "Nature resistance:"),
		gear("Best nature resist trinket?", "WARRIOR", "the Forever guides name the nature resistance trinket", false, "Nature resistance:"),
		gear("Is there arcane resistance gear for AQ40?", "MAGE", "the Forever guides name the arcane resistance gear for the Temple of Ahn'Qiraj", false, "Arcane resistance:"),
		{q: "How many resist do I need to be immune to a boss's fire damage?", class: "WARRIOR", want: []string{"Resistance rules:", "315 against a level 63 boss"}, guide: 1,
			game: "resistance never makes a hit fully immune; five resistance per level of the attacker reach the 75% ceiling (315 against a level 63 boss)", src: spResSrc},
		{q: "Do I need nature protection potions in Zul'Gurub?", class: "WARRIOR", want: []string{"Resistance potions", spRaidMark}, guide: 1, game: "the Forever guides say whether Zul'Gurub fights ask for nature protection", src: spResSrc,
			data: "the dataset holds no amount a protection potion absorbs and no raid's need"},
	}
}

var spResist = spResistCases()

func TestOfflineBenchmarkSpResistA(t *testing.T) {
	spRun(t, "resistance-gear-raid", "Offline resistance gear for raids", spResist, 0, 4)
}
func TestOfflineBenchmarkSpResistB(t *testing.T) {
	spRun(t, "resistance-gear-raid", "Offline resistance gear for raids", spResist, 1, 4)
}

// spRaidCases: the flasks, elixirs, potions, food and weapon buffs a raid takes: the data holds each item's level, binding and price and its recipe, and no list of what a raid expects.
func spRaidCases() []egCase {
	raid := func(q, class, game string, before bool, want ...string) egCase {
		return egCase{q: q, class: class, want: append([]string{spRaidMark}, want...), guide: 1, game: game, src: spRaidSrc, data: "the dataset holds no list of the consumables a raid expects and no consumable effect", before: before}
	}
	held := func(q, class, game string, before bool, want ...string) egCase {
		return egCase{q: q, class: class, want: want, guide: 1, game: game, src: spRaidSrc, before: before}
	}
	noLoot := func(c egCase) egCase { c.not = append(c.not, spLootMark); return c } // a weapon buff asked for a raid is no weapon drop
	return []egCase{
		raid("What do raiders usually bring to Naxxramas?", "WARRIOR", "the Forever guides list the flasks, elixirs, potions and food a Naxxramas raider takes", true),
		raid("What buffs should I have before pulling Ragnaros?", "WARRIOR", "the Forever guides list the buffs and consumables for Ragnaros", true),
		raid("What food buff should I eat before a raid?", "WARRIOR", "the Forever guides name the stat food for each role", true),
		noLoot(raid("Which weapon buff should I use for a rogue in raids?", "ROGUE", "the Forever guides name the poison or the weapon oil for the rogue; no weapon drop is asked", true)),
		raid("Which Mageblood potion do healers use in raid?", "PRIEST", "the Forever guides name the healer's raid potions", false),
		raid("What oil should a mage use in raids?", "MAGE", "the Forever guides name the wizard oil", false),
		raid("Is Juju Power worth using in raids?", "WARRIOR", "the Forever guides say when Juju Power is worth its cost", false),
		raid("Do I need Spirit of Zanza for AQ40?", "WARRIOR", "the Forever guides say who takes Spirit of Zanza", false, "- Spirit of Zanza: requires level 55"),
		held("Is Elixir of the Sages good for a mage?", "MAGE", "the dataset's Elixir of the Sages row: level 38, an Alchemy recipe", true, spConsMark, "- Elixir of the Sages: requires level 38"),
		held("Where do I get Elixir of the Mongoose?", "ROGUE", "the dataset's Elixir of the Mongoose row: level 46, an Alchemy recipe", true, "- Elixir of the Mongoose: requires level 46", "made with Alchemy at skill "),
		held("Is Flask of the Titans worth it?", "WARRIOR", "the dataset's Flask of the Titans row: level 50, an Alchemy recipe at skill 300", true, spConsMark, "- Flask of the Titans: requires level 50"),
		held("Which potion should a healer drink on a boss fight?", "PRIEST", "the Forever guides name the healer's potions; the data holds no pick", true, spConsMark),
		{q: "What level do I need for the Flask of Supreme Power?", class: "MAGE", want: []string{"- Flask of Supreme Power: requires level 50"}, game: "the dataset's Flask of Supreme Power row: level 50", src: spRaidSrc},
		{q: "Where do I buy a mace?", class: "WARRIOR", not: []string{spRaidMark, spConsMark}, game: "a vendor question, no raid consumable line", src: spRaidSrc},
	}
}

var spRaid = spRaidCases()

func TestOfflineBenchmarkSpRaidA(t *testing.T) {
	spRun(t, "raid-consumables", "Offline raid consumable advice", spRaid, 0, 3)
}
func TestOfflineBenchmarkSpRaidB(t *testing.T) {
	spRun(t, "raid-consumables", "Offline raid consumable advice", spRaid, 1, 3)
}
func TestOfflineBenchmarkSpRaidC(t *testing.T) {
	spRun(t, "raid-consumables", "Offline raid consumable advice", spRaid, 2, 3)
}
func TestOfflineBenchmarkSpRaidD(t *testing.T) {
	spRun(t, "raid-consumables", "Offline raid consumable advice", spRaid, 3, 3)
}
func TestOfflineBenchmarkSpRaidE(t *testing.T) {
	spRun(t, "raid-consumables", "Offline raid consumable advice", spRaid, 4, 3)
}
