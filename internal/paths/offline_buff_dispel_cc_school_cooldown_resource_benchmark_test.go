package paths_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline buff duration, dispel, crowd control, spell school, cooldown and class resource recheck: what the advisor puts in front of the model to questions about how long a buff or a debuff lasts, which effects
// a class can remove and what a removal spell takes off, which spells are crowd control and how diminishing returns work, which school a spell is and what a resistance covers, how long a cooldown is and what a spell
// costs, and how mana, rage, energy and focus work, beside the dataset's class_spells rows and the game's own values (the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite; no browser was
// used). The dataset holds a spell's name, rank and the level it is learned at, and no duration, dispel type, crowd control type, school, cooldown, cost or resource rule, so a question it cannot answer must carry the
// line that says so (and the game's own rule where every spell shares it) and let the model read a guide page. A row marked "before" gave the model no line, a wrong one or no guide lookup before the fix. A difference
// the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	efDurSrc    = "dataset class_spells (name, rank, level; no duration column); game: the spell's tooltip, Warcraft Wiki spell pages, the Forever buff and world buff guides"
	efDispelSrc = "dataset class_spells (which class learns each removal spell, at what level; no dispel type); game: Warcraft Wiki Dispel, the Forever class guides"
	efCCSrc     = "dataset class_spells (which class learns each spell; no crowd control type or category); game: Warcraft Wiki Crowd control and Diminishing returns"
	efSchoolSrc = "dataset class_spells (no school column); game: Warcraft Wiki Spell schools and Resistance"
	efCoolSrc   = "dataset class_spells (no cooldown, cast time or cost column); game: the spell's tooltip, Warcraft Wiki Cooldown and Global cooldown"
	efResSrc    = "dataset class_spells (no resource column); game: Warcraft Wiki Mana, Rage, Energy, Focus and Combo points"
	efQuietSrc  = "no such question: the line must not be added"
)

// efFacts is every facts line the advisor adds for a question of this benchmark's kinds, for a level 60 character of the class (a warrior when none is named), in the order the ask path adds them.
func efFacts(q, class string) string {
	c := ieChar(60)
	if class != "" {
		c.Class = class
	}
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.SpellFacts(c, usabStore(), q), ask.EffectFacts(c, usabStore(), q), ask.ResistanceTopicFacts(usabStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func efRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, efFacts, area, title, cases)
}

// TestOfflineBenchmarkBuffDurations: how long a buff, a debuff or a world buff lasts, how many stacks a debuff takes, how many buffs a character carries, whether a buff survives death: the dataset holds no duration, so the
// line says so and the model may read a guide page. Before the fix none of these carried a line, and a debuff's stacks were answered with the item stack size line.
func TestOfflineBenchmarkBuffDurations(t *testing.T) {
	const mark = "Buff and debuff durations:"
	d := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{mark, "give no duration, stack count or limit from memory"}, not: []string{"Stack size:", "Faction leaders:"}, guide: 1, game: game, src: efDurSrc, before: before}
	}
	efRun(t, "buff-durations", "Offline buff and debuff durations", []egCase{
		d("How long does Power Word: Fortitude last?", "30 minutes (Prayer of Fortitude 1 hour), as its tooltip says", true),
		d("How long does Arcane Intellect last?", "30 minutes (Arcane Brilliance 1 hour)", true),
		d("What is the duration of Mark of the Wild?", "30 minutes (Gift of the Wild 1 hour)", true),
		d("How long does Battle Shout last?", "2 minutes", true),
		d("How long does Renew last?", "the duration its tooltip gives for the rank", true),
		d("How long does Sunder Armor last?", "30 seconds, refreshed by each stack", true),
		d("How many stacks does Sunder Armor have?", "5 stacks", true),
		d("How long does Evasion last?", "15 seconds", true),
		d("What is the duration of Curse of Agony?", "the duration its tooltip gives for the rank", true),
		d("How long does Rend last?", "the duration its tooltip gives for the rank", true),
		d("How long does Polymorph last?", "the duration its tooltip gives for the rank, shorter on a player", true),
		d("How long does Hammer of Justice stun?", "the stun its tooltip gives for the rank", true),
		d("How long does Fear last on a player?", "the duration its tooltip gives for the rank, shorter on a player", true),
	})
}

// TestOfflineBenchmarkWorldBuffsAndLimits: the world buffs, how many buffs and debuffs a character carries, whether a buff survives death, and the questions that keep other lines.
func TestOfflineBenchmarkWorldBuffsAndLimits(t *testing.T) {
	const mark = "Buff and debuff durations:"
	d := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{mark, "give no duration, stack count or limit from memory"}, not: []string{"Stack size:", "Faction leaders:"}, guide: 1, game: game, src: efDurSrc, before: before}
	}
	efRun(t, "buff-limits", "Offline world buffs, buff limits and buffs after death", []egCase{
		d("How long does Rallying Cry of the Dragonslayer last?", "2 hours", true),
		d("How long does Spirit of Zandalar last?", "2 hours", true),
		d("How long does Warchief's Blessing last?", "1 hour; a world buff, no paladin blessing and no faction leader", true),
		d("How long does Fengus' Ferocity last?", "2 hours", true),
		d("How long do world buffs last?", "each world buff has its own duration", true),
		d("How many buffs can I have?", "a character carries a fixed number of buffs", true),
		d("What is the debuff limit?", "a target carries a fixed number of debuffs", true),
		d("Do buffs persist through death?", "a buff's tooltip and the Forever buff guides say which survive death", true),
		d("Which debuffs can a rogue apply?", "the rogue guides list them", true),
		d("Is Hunter's Mark a debuff?", "Hunter's Mark is a debuff on the target", true),
		{q: "How long does Blessing of Kings last?", want: []string{"Stances, auras, blessings and shapeshift forms:"}, not: []string{mark}, guide: 1, game: "a paladin blessing: the stance and blessing line's question, no second duration line", src: efDurSrc},
		{q: "How long does an Elixir of the Mongoose last?", want: []string{"Potions, elixirs and flasks:"}, not: []string{mark}, game: "an elixir: the potion line's question", src: efQuietSrc},
	})
}

// TestOfflineBenchmarkDispels: which classes remove which kind of effect and whether an effect can be removed: the dataset holds the removal spells of each class and the level it is learned at and no dispel type, so the
// line lists what the data holds with what each spell removes by its name and says the type of an effect is not in the data. Before the fix none of these carried a line, and "which classes can dispel" got the race and class access line.
func TestOfflineBenchmarkDispels(t *testing.T) {
	const head = "Dispels:"
	d := func(q, class string, want []string, game string) egCase {
		return egCase{q: q, class: class, want: append([]string{head, "call no effect dispellable or not from memory"}, want...), not: []string{"Race, class and faction access:"}, guide: 1, game: game, src: efDispelSrc, before: true}
	}
	efRun(t, "dispels", "Offline dispels: what a class can remove and what an effect is", []egCase{
		d("What can a priest dispel?", "PRIEST", []string{"priest: Dispel Magic (level 18, removes Magic), Cure Disease (level 14, removes Disease), Abolish Disease (level 32, removes Disease)"}, "a priest removes Magic with Dispel Magic and Disease with Cure Disease and Abolish Disease"),
		d("Can a paladin dispel poison?", "", []string{"paladin: Purify (level 8, removes Poison and Disease), Cleanse (level 42, removes Magic, Poison and Disease)"}, "Purify removes Poison and Disease, Cleanse also Magic"),
		d("What can Cleanse remove?", "", []string{"Cleanse (level 42, removes Magic, Poison and Disease)"}, "Cleanse removes Magic, Poison and Disease"),
		d("What does Remove Curse remove?", "", []string{"druid: Remove Curse (level 24, removes Curse)"}, "Remove Curse removes a Curse"),
		d("Which class can remove a curse?", "", []string{"druid: Remove Curse (level 24, removes Curse)", "mage: Remove Lesser Curse (level 18, removes Curse)"}, "druids with Remove Curse and mages with Remove Lesser Curse"),
		d("Which classes can dispel magic?", "", []string{"priest: Dispel Magic (level 18, removes Magic)", "paladin: Purify", "Cleanse (level 42, removes Magic, Poison and Disease)", "shaman: Cure Disease"}, "priests with Dispel Magic, paladins with Cleanse, shamans with Purge on an enemy"),
		d("Can I dispel a disease?", "SHAMAN", []string{"shaman: Cure Disease (level 22, removes Disease)"}, "a shaman has Cure Disease and the Disease Cleansing Totem"),
		d("What can a shaman dispel?", "", []string{"shaman: Cure Disease (level 22, removes Disease), Cure Poison (level 16, removes Poison), Purge (level 12, removes Magic, from an enemy)"}, "a shaman cures Disease and Poison and purges Magic from an enemy"),
		d("What can a mage dispel?", "", []string{"mage: Remove Lesser Curse (level 18, removes Curse)"}, "a mage removes a Curse"),
		d("What can a druid dispel?", "", []string{"druid: Remove Curse (level 24, removes Curse), Cure Poison (level 14, removes Poison), Abolish Poison (level 26, removes Poison)"}, "a druid removes a Curse and a Poison"),
	})
}

// TestOfflineBenchmarkDispelTypes: whether a named effect can be removed and of what type: the dataset holds no dispel type, so the line says so, gives the four types and names no effect's type from memory.
func TestOfflineBenchmarkDispelTypes(t *testing.T) {
	const head = "Dispels:"
	d := func(q, class string, want []string, game string) egCase {
		return egCase{q: q, class: class, want: append([]string{head, "call no effect dispellable or not from memory"}, want...), not: []string{"Race, class and faction access:"}, guide: 1, game: game, src: efDispelSrc, before: true}
	}
	efRun(t, "dispel-types", "Offline dispels: the type of an effect", []egCase{
		d("Can Polymorph be dispelled?", "", []string{"four types an ability can remove: Magic, Curse, Disease and Poison"}, "Polymorph is a Magic effect, so Dispel Magic removes it"),
		d("Can Fear be dispelled?", "", []string{"it cannot say whether a named effect"}, "Fear is a Magic effect"),
		d("What are the dispel types?", "", []string{"Magic, Curse, Disease and Poison"}, "four dispel types: Magic, Curse, Disease and Poison"),
		d("Is Sap a magic effect?", "", []string{"it cannot say whether a named effect"}, "an effect's dispel type is on its tooltip"),
		d("Is Curse of Tongues magic?", "", []string{"it cannot say whether a named effect"}, "a curse is of the Curse type"),
		d("Can a buff be removed?", "", []string{"Dispel Magic (level 18, removes Magic)"}, "a player may cancel a buff of their own; an enemy's buff is removed by Dispel Magic or Purge"),
		{q: "When does a druid learn Remove Curse?", want: []string{"Remove Curse"}, not: []string{head}, game: "a level question: the class spell line, no dispel line", src: efQuietSrc},
		{q: "At what level does a priest learn Dispel Magic?", want: []string{"Dispel Magic"}, not: []string{head}, game: "a level question: the class spell line, no dispel line", src: efQuietSrc},
	})
}

// TestOfflineBenchmarkCrowdControl: which spells are crowd control, what a class has, whether effects share diminishing returns and whether a boss can be sheeped: the dataset holds each class's spells and their levels and
// no crowd control type or category, so the line lists the class's crowd control spells the data holds, says the type, the category and the immunities are not in it and lets the model read a guide page.
func TestOfflineBenchmarkCrowdControl(t *testing.T) {
	const head = "Crowd control and diminishing returns:"
	c := func(q, class string, want []string, game string) egCase {
		return egCase{q: q, class: class, want: append([]string{head, "put no spell in a category"}, want...), guide: 1, game: game, src: efCCSrc, before: true}
	}
	efRun(t, "crowd-control", "Offline crowd control and diminishing returns", []egCase{
		c("What crowd control does a mage have?", "", []string{"mage: Polymorph (level 8), Frost Nova (level 10)"}, "a mage has Polymorph and Frost Nova"),
		c("What crowd control does a rogue have?", "", []string{"rogue: Sap (level 10), Blind (level 34), Gouge (level 6), Cheap Shot (level 26), Kidney Shot (level 30)"}, "a rogue has Sap, Blind, Gouge, Cheap Shot and Kidney Shot"),
		c("What crowd control do warlocks have?", "", []string{"warlock: Fear", "Death Coil", "Howl of Terror", "Banish"}, "a warlock has Fear, Howl of Terror, Death Coil and Banish"),
		c("What crowd control do warriors and paladins have?", "", []string{"warrior: Intimidating Shout (level 22)", "paladin: Hammer of Justice (level 8), Turn Undead (level 24)"}, "a warrior has Intimidating Shout, a paladin Hammer of Justice and Turn Undead"),
		c("Which spells are crowd control?", "", []string{"mage: Polymorph (level 8)", "rogue: Sap (level 10)", "druid: Entangling Roots"}, "each class has its own crowd control"),
	})
}

// TestOfflineBenchmarkDiminishingReturns: diminishing returns, shared categories, immunity of a boss and the questions that keep other lines: the dataset holds no category, so the line says so and names none.
func TestOfflineBenchmarkDiminishingReturns(t *testing.T) {
	const head = "Crowd control and diminishing returns:"
	c := func(q, class string, want []string, game string) egCase {
		return egCase{q: q, class: class, want: append([]string{head, "put no spell in a category"}, want...), guide: 1, game: game, src: efCCSrc, before: true}
	}
	efRun(t, "diminishing-returns", "Offline diminishing returns, immunity and the questions that are no crowd control", []egCase{
		c("What is diminishing returns?", "", []string{"no diminishing returns category or reset time"}, "repeated crowd control on a player is shortened; the Forever PvP guides give the categories"),
		c("Do stuns share diminishing returns?", "", []string{"no diminishing returns category or reset time"}, "stuns share a diminishing returns category"),
		c("Do Fear and Death Coil share diminishing returns?", "", []string{"no diminishing returns category or reset time"}, "the categories are on the Forever PvP guides"),
		c("Can I sheep a boss?", "", []string{"no rule for which creatures are immune"}, "a boss is immune to Polymorph"),
		c("What crowd control does a druid have?", "DRUID", []string{"druid: Entangling Roots", "Hibernate", "Bash", "Pounce"}, "a druid has Entangling Roots, Hibernate, Bash and Pounce"),
		c("What crowd control do I have?", "HUNTER", []string{"hunter: Freezing Trap", "Scare Beast"}, "a hunter has Freezing Trap and Scare Beast (Scatter Shot is a talent)"),
		c("What is a CC chain?", "", []string{"no diminishing returns category or reset time"}, "a run of crowd control effects on one target"),
		{q: "When does a mage learn Polymorph?", want: []string{"Polymorph"}, not: []string{head}, game: "a level question: the class spell line, no crowd control line", src: efQuietSrc},
		{q: "Can I sleep in the inn?", not: []string{head}, game: "resting, no crowd control asked", src: efQuietSrc},
		{q: "What does the Stun Resistance enchant do?", not: []string{head}, game: "an item enchant, no crowd control line", src: efQuietSrc},
	})
}

// TestOfflineBenchmarkSpellSchools: which school a spell is, how many schools there are and what a resistance covers: the dataset holds no school, so the line says so, names no school from memory and gives the game's rule of
// the seven schools and the five resistances.
func TestOfflineBenchmarkSpellSchools(t *testing.T) {
	const head = "Spell schools and resistances:"
	s := func(q, game string, want ...string) egCase {
		return egCase{q: q, want: append([]string{head, "name no spell's school from memory"}, want...), guide: 1, game: game, src: efSchoolSrc, before: true}
	}
	efRun(t, "spell-schools", "Offline spell schools and resistances", []egCase{
		s("What spell school is Frostbolt?", "Frostbolt is a Frost spell"),
		s("What school is Shadow Bolt?", "Shadow Bolt is a Shadow spell"),
		s("Is Holy Fire a fire spell or a holy spell?", "Holy Fire deals Holy damage"),
		s("What are the spell schools?", "seven schools", "Physical, Holy, Fire, Nature, Frost, Shadow and Arcane"),
		s("Which schools of magic are there?", "seven schools", "Physical, Holy, Fire, Nature, Frost, Shadow and Arcane"),
		s("Is there holy resistance?", "no resistance covers Holy or Physical", "there is no Holy resistance"),
		s("Is there physical resistance?", "armor covers Physical damage", "armor reduces Physical damage"),
		s("What school is Arcane Missiles?", "Arcane Missiles is an Arcane spell"),
		s("What damage type is Shadow Word: Pain?", "Shadow Word: Pain is a Shadow spell"),
		{q: "How much fire resistance do I need for Molten Core?", not: []string{head}, game: "a resistance gear question: the resistance line's, no school line", src: efQuietSrc},
		{q: "What gear gives shadow resistance?", not: []string{head}, game: "a resistance gear question: the resistance line's, no school line", src: efQuietSrc},
		{q: "Where do I buy a Frost Oil?", not: []string{head}, game: "a vendor question", src: efQuietSrc},
	})
}

// TestOfflineBenchmarkCooldownsCosts: how long an ability's cooldown is, what the global cooldown is, what a spell costs and how long it takes to cast: the dataset holds none of them, so the line says so and the model may
// read a guide page. A hearthstone's cooldown, a potion's and a crafting cooldown keep their own lines.
func TestOfflineBenchmarkCooldownsCosts(t *testing.T) {
	const head = "Spell cooldowns, costs and cast times:"
	k := func(q, game string) egCase {
		return egCase{q: q, want: []string{head, "give no cooldown, cost or cast time from memory"}, guide: 1, game: game, src: efCoolSrc, before: true}
	}
	efRun(t, "cooldowns-costs", "Offline cooldowns, costs and cast times", []egCase{
		k("What is the cooldown of Evocation?", "8 minutes"),
		k("What is the cooldown of Shield Wall?", "30 minutes"),
		k("How long is the cooldown on Vanish?", "5 minutes"),
		k("What is the cooldown of Blink?", "15 seconds"),
		k("How long is the Frost Nova cooldown?", "25 seconds"),
		k("How much mana does Frostbolt cost?", "the mana its tooltip gives for the rank"),
		k("What is the mana cost of Healing Touch?", "the mana its tooltip gives for the rank"),
		k("What is the global cooldown?", "the shared delay after a spell; 1.5 seconds"),
		k("How long is the global cooldown?", "1.5 seconds, 1 second for an energy ability"),
		k("How much rage does Heroic Strike cost?", "the rage its tooltip gives"),
		k("What is the cast time of Fireball?", "the cast time its tooltip gives for the rank"),
		k("How long is the cooldown on Sprint?", "5 minutes"),
	})
}

// TestOfflineBenchmarkCooldownControls: a hearthstone's cooldown, a potion's, a crafting cooldown and a flight's price keep their own lines or none, and get no spell cooldown line.
func TestOfflineBenchmarkCooldownControls(t *testing.T) {
	const head = "Spell cooldowns, costs and cast times:"
	efRun(t, "cooldown-controls", "Offline cooldowns: the questions that keep other lines", []egCase{
		{q: "What is the Hearthstone cooldown?", want: []string{"Travel times:"}, not: []string{head}, guide: 1, game: "the hearthstone line's question", src: efQuietSrc},
		{q: "What is the cooldown on a Major Healing Potion?", want: []string{"Potions, elixirs and flasks:"}, not: []string{head}, game: "the potion line's question", src: efQuietSrc},
		{q: "How long is the Transmute Iron to Gold cooldown?", want: []string{"Crafting cooldowns:"}, not: []string{head}, game: "the crafting cooldown line's question", src: efQuietSrc},
		{q: "How much does a flight cost?", not: []string{head}, game: "a price question, no spell cost", src: efQuietSrc},
	})
}

// TestOfflineBenchmarkClassResources: how rage, energy, focus and mana work and which resource a class uses: the dataset holds none, so the line says so, gives the game's rule of who uses what and, for a class the question names
// or the player's own, that class's resource.
func TestOfflineBenchmarkClassResources(t *testing.T) {
	const head = "Class resources:"
	r := func(q, class string, game string, want ...string) egCase {
		return egCase{q: q, class: class, want: append([]string{head, "give no maximum, rate, decay or timing figure from memory"}, want...), guide: 1, game: game, src: efResSrc, before: true}
	}
	efRun(t, "class-resources", "Offline class resources: mana, rage, energy and focus", []egCase{
		r("How does rage work?", "", "rage builds from damage dealt and taken and drains out of combat", "warriors use rage"),
		r("How do I generate rage?", "", "rage builds from damage dealt and taken", "warriors use rage"),
		r("Do warriors lose rage out of combat?", "", "rage drains when not in combat", "For the class asked about: warrior: rage"),
		r("How fast does energy regenerate?", "ROGUE", "energy returns at a steady rate", "rogues use energy"),
		r("How does focus work for a hunter?", "", "a hunter's pet uses focus; a hunter uses mana", "a hunter's pet uses focus", "hunter: mana (its pet uses focus)"),
		r("What is the five second rule?", "", "mana regeneration by spirit pauses for five seconds after a cast", "druids use mana"),
		r("How does mana regeneration work?", "", "mana comes back by spirit, out of the five second rule", "hunters, mages, paladins, priests, shamans and warlocks use mana"),
		r("What does spirit do for mana regen?", "", "spirit sets mana regeneration", "hunters, mages, paladins, priests, shamans and warlocks use mana"),
	})
}

// TestOfflineBenchmarkClassResourceChoice: which resource a class uses and how mana comes back, and the questions that keep other lines.
func TestOfflineBenchmarkClassResourceChoice(t *testing.T) {
	const head = "Class resources:"
	r := func(q, class string, game string, want ...string) egCase {
		return egCase{q: q, class: class, want: append([]string{head, "give no maximum, rate, decay or timing figure from memory"}, want...), guide: 1, game: game, src: efResSrc, before: true}
	}
	efRun(t, "class-resource-choice", "Offline class resources: which class uses which", []egCase{
		r("What resource does a druid use in cat form?", "", "energy in cat form", "to energy in cat form", "druid: mana (rage in bear form, energy in cat form)"),
		r("What resource does a rogue use?", "", "a rogue uses energy", "rogue: energy"),
		r("What resource does a paladin use?", "", "a paladin uses mana", "paladin: mana"),
		r("How do combo points work?", "", "combo points build on the target and a finisher spends them", "build combo points on a target"),
		r("How much mana does a priest have at 60?", "", "mana depends on intellect and gear", "priest: mana"),
		r("How does my resource work?", "MAGE", "a mage uses mana", "mage: mana"),
		{q: "How much mana does a Major Mana Potion restore?", not: []string{head}, game: "a potion question: the consumable line's, no resource line", src: efQuietSrc},
		{q: "How much spirit does this cloak give?", not: []string{head}, game: "an item stat question", src: efQuietSrc},
		{q: "Should I focus on questing or dungeons?", not: []string{head}, game: "a word of English, no pet focus", src: efQuietSrc},
	})
}

// efLevel reads "Name (level N" out of a line.
func efLevel(line, name string) (int, bool) {
	m := regexp.MustCompile(regexp.QuoteMeta(name) + ` \(level (\d+)`).FindStringSubmatch(line)
	if m == nil {
		return 0, false
	}
	n, _ := strconv.Atoi(m[1])
	return n, true
}

// efDatasetLevel is the lowest level of the class's rows of the spell in class_spells.
func efDatasetLevel(t *testing.T, ds store.DataStore, classID int64, name string) int {
	t.Helper()
	rows, err := ds.Filter("class_spells", store.Range{Column: "class_id", Min: classID, Max: classID})
	if err != nil {
		t.Fatal(err)
	}
	best := 0
	for _, r := range rows {
		if strings.EqualFold(text(r["name"]), name) && (best == 0 || int(num(r["level"])) < best) {
			best = int(num(r["level"]))
		}
	}
	return best
}

// TestOfflineBenchmarkEffectSpellLevels: the level the advisor gives for each removal and crowd control spell is the dataset's class_spells level, beside the level the game teaches it at (the class trainer lists). A spell
// the dataset leaves out or levels differently from the game is a data difference.
func TestOfflineBenchmarkEffectSpellLevels(t *testing.T) {
	ids := map[string]int64{}
	for _, c := range usabClasses {
		ids[strings.ToLower(c.token)] = c.id
	}
	type sp struct {
		class, name string
		game        int // the level the game teaches it at
		dispel      bool
	}
	c := ieChar(60)
	lines := map[string]string{} // each question's line, built once
	var out []benchRow
	for _, s := range []sp{
		{"priest", "Dispel Magic", 18, true}, {"priest", "Cure Disease", 14, true}, {"priest", "Abolish Disease", 32, true},
		{"paladin", "Purify", 8, true}, {"paladin", "Cleanse", 42, true},
		{"druid", "Remove Curse", 24, true}, {"druid", "Cure Poison", 14, true}, {"druid", "Abolish Poison", 26, true},
		{"mage", "Remove Lesser Curse", 18, true}, {"shaman", "Cure Poison", 16, true}, {"shaman", "Cure Disease", 22, true}, {"shaman", "Purge", 12, true},
		{"shaman", "Poison Cleansing Totem", 22, true}, {"shaman", "Disease Cleansing Totem", 38, true},
		{"mage", "Polymorph", 8, false}, {"mage", "Frost Nova", 10, false}, {"rogue", "Sap", 10, false}, {"rogue", "Blind", 34, false}, {"rogue", "Gouge", 6, false}, {"rogue", "Cheap Shot", 26, false}, {"rogue", "Kidney Shot", 30, false},
		{"warlock", "Fear", 8, false}, {"warlock", "Howl of Terror", 40, false}, {"warlock", "Death Coil", 42, false}, {"warlock", "Banish", 28, false},
		{"priest", "Psychic Scream", 14, false}, {"priest", "Mind Control", 30, false}, {"priest", "Shackle Undead", 20, false},
		{"druid", "Entangling Roots", 8, false}, {"druid", "Hibernate", 18, false}, {"druid", "Bash", 14, false}, {"druid", "Pounce", 36, false},
		{"paladin", "Hammer of Justice", 8, false}, {"paladin", "Turn Undead", 24, false},
		{"hunter", "Freezing Trap", 20, false}, {"hunter", "Scare Beast", 14, false}, {"warrior", "Intimidating Shout", 22, false},
	} {
		q := "What crowd control does a " + s.class + " have?"
		if s.dispel {
			q = "What can a " + s.class + " dispel?"
		}
		line, seen := lines[q]
		if !seen {
			line = ask.EffectFacts(c, usabStore(), q)
			lines[q] = line
		}
		said, ok := efLevel(line, s.name)
		data := efDatasetLevel(t, usabStore(), ids[s.class], s.name)
		res := "match"
		switch {
		case data == 0:
			res = "differ (data): the dataset has no class_spells row for this spell"
		case !ok || said != data:
			res = fmt.Sprintf("differ: the advisor gives level %d (found %v), the dataset %d", said, ok, data)
		case said != s.game:
			res = fmt.Sprintf("differ (data): the dataset's level %d differs from the game's %d", data, s.game)
		}
		src := efCCSrc
		if s.dispel {
			src = efDispelSrc
		}
		got := "not listed"
		if ok {
			got = fmt.Sprintf("level %d", said)
		}
		out = append(out, benchRow{s.class + " " + s.name + ": level", got, fmt.Sprintf("level %d (the dataset's: %d)", s.game, data), src, res})
	}
	finish(t, "effect-spell-levels", "Offline removal and crowd control spells: the level the advisor gives beside the dataset's and the game's", out)
}

// TestOfflineBenchmarkEffectRowsTheDataLacks: a spell's duration, dispel type, crowd control type, school, cooldown, cost and resource are each in the game and the guides and in no column of the dataset: the class_spells
// rows are read for them, and a missing column is a data finding.
func TestOfflineBenchmarkEffectRowsTheDataLacks(t *testing.T) {
	rows, err := usabStore().Filter("class_spells", store.Range{Column: "class_id", Min: int64(1), Max: int64(1 << 20)})
	if err != nil || len(rows) == 0 {
		t.Fatalf("class_spells: %v", err)
	}
	has := func(words ...string) string {
		for k := range rows[0] {
			for _, w := range words {
				if strings.Contains(strings.ToLower(k), w) {
					return k
				}
			}
		}
		return ""
	}
	var out []benchRow
	for _, c := range []struct {
		check, advisor, game, src string
		col                       string
	}{
		{"class_spells: a duration column", "none: the advisor says the data holds no buff or debuff duration", "Power Word: Fortitude lasts 30 minutes", efDurSrc, has("duration")},
		{"class_spells: a stack limit column", "none: the advisor says the data holds no stack limit", "Sunder Armor stacks to 5", efDurSrc, has("stack")},
		{"class_spells: a dispel type column", "none: the advisor says the data holds no dispel type, and lists the removal spells by name", "Polymorph is a Magic effect", efDispelSrc, has("dispel")},
		{"class_spells: a crowd control type or mechanic column", "none: the advisor says the data holds no crowd control type, and lists the crowd control spells by name", "Kidney Shot stuns", efCCSrc, has("mechanic", "cc")},
		{"class_spells: a diminishing returns category column", "none: the advisor says the data holds no category", "stuns share a category", efCCSrc, has("diminish", "dr_")},
		{"class_spells: a spell school column", "none: the advisor says the data holds no school", "Frostbolt is a Frost spell", efSchoolSrc, has("school")},
		{"class_spells: a cooldown column", "none: the advisor says the data holds no cooldown", "Evocation has an 8 minute cooldown", efCoolSrc, has("cooldown", "cd")},
		{"class_spells: a cast time column", "none: the advisor says the data holds no cast time", "Fireball has a cast time", efCoolSrc, has("cast")},
		{"class_spells: a cost column (mana, rage, energy or focus)", "none: the advisor says the data holds no cost", "Frostbolt costs mana", efCoolSrc, has("cost", "mana", "power")},
		{"class_spells: a resource type column", "none: the advisor says the data holds no resource rule, and gives the game's own rule of who uses what", "warriors use rage", efResSrc, has("resource", "power")},
	} {
		res := "differ (data): the dataset has no such column; the game and the guides give the value"
		if c.col != "" {
			res = "match"
		}
		out = append(out, benchRow{c.check, c.advisor, c.game, c.src, res})
	}
	finish(t, "rows-data-lacks-effects", "Offline buff, dispel, crowd control, school, cooldown and resource answers: values the data lacks", out)
}
