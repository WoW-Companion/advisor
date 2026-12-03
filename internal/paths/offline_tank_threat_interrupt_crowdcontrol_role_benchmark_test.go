package paths_test

import (
	"testing"
)

// The offline tanking gear, threat, interrupt, crowd control by creature type and group role fit benchmark: what the advisor puts before the model when a player asks what gear and stats a tank needs, how
// threat and the tank abilities work, which classes can interrupt or silence, which creatures a crowd control spell works on, and which role a class or spec fills in a group, beside the dataset's rows
// (class_spells holds a spell's name, rank and the level it is learned at: Defensive Stance, Righteous Fury, Holy Shield, Shield Slam, Pummel, Shield Bash, Kick, Counterspell, Earth Shock, Polymorph, Hibernate,
// Shackle Undead and the like; items holds the armor and stats of a piece; npcs holds a bare creature type id on some rows; none holds an interrupt flag, a threat value, a tank gear list, a defense target,
// the creature types a spell works on or a class's worth to a group) and the game's rules and the Forever guides they come from (the Warcraft Wiki pages Tank, Threat, Interrupt, Crowd control, Polymorph,
// Shackle Undead and Hibernate; no browser was used). The dataset holds none of those rules, so a question it cannot answer must carry the line that says so, and let the model read a guide page; a figure
// the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, the wrong line (the race and class pairing for a question of which classes can interrupt) or no guide
// lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	tkGearSrc   = "dataset items (armor, stamina, strength, agility, defense, dodge, parry and block rating, a shield's block value), class_spells (Defensive Stance, Holy Shield, Bear Form: name, rank, level); no tank gear list, stat target or defense value; game: Warcraft Wiki Tank, the Forever tank guides"
	tkRatingSrc = "dataset items (the rating an item carries: no hit cap, defense target or stat priority); game: Warcraft Wiki Defense, Critical strike, Tank, the Forever tank guides"
	tkThreatSrc = "dataset class_spells (Taunt, Growl, Righteous Fury, Holy Shield, Shield Slam, Revenge, Sunder Armor, Challenging Shout: name, rank, learn level; no threat value or multiplier); game: Warcraft Wiki Threat and Taunt, the Forever tank guides"
	tkIntSrc    = "dataset class_spells (Pummel, Shield Bash, Kick, Counterspell, Earth Shock: name, rank, learn level; no interrupt flag, lockout length, pet spell or immunity); game: Warcraft Wiki Interrupt, the Forever class guides"
	tkCCSrc     = "dataset class_spells (crowd control spells: name, rank, learn level), npcs (creature_type: a bare id, null on rows from Everloot; no name for an id and no link from a spell to a type); game: Warcraft Wiki Crowd control, Polymorph, Shackle Undead, Hibernate, Banish, Freezing Trap, the Forever class guides"
	tkRoleSrc   = "dataset: no role flag on a spec, no rating of a class for a dungeon or raid, no list of what a class brings; advisor class role table (Protection, Holy, Discipline, Restoration, Feral Combat); game: the Forever dungeon and raid guides"
	tkQuietSrc  = "no such question: the line must not be added"

	tkGearMark   = "Tank gear and defense:"
	tkThreatMark = "Group roles and threat:"
	tkIntMark    = "Interrupts and silences:"
	tkCCMark     = "Crowd control and diminishing returns:"
	tkFitMark    = "Group role fit:"
	tkRolesMark  = "Class roles:"
)

func tkRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, efFacts, area, title, cases)
}

// tkAsk is a question one line answers: the line says the dataset holds no value and a guide page may be read.
func tkAsk(mark, src, data string) func(q, game string, before bool, want ...string) egCase {
	return func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{mark}, want...), guide: 1, game: game, src: src, data: data, before: before}
	}
}

// TestOfflineBenchmarkTankGear: what gear and stats a tank needs, whether a tank uses a shield, how much stamina or armor, and the defense and crit rules the combat rating and mitigation lines already hold.
func TestOfflineBenchmarkTankGear(t *testing.T) {
	g := tkAsk(tkGearMark, tkGearSrc, "the dataset holds no tank gear list, stat target or defense value")
	r := func(q, mark, game string, not ...string) egCase {
		return egCase{q: q, want: []string{mark}, not: not, guide: 1, game: game, src: tkRatingSrc}
	}
	tkRun(t, "tank-gear", "Offline tanking gear and defense", []egCase{
		g("What gear should a tank wear?", "a tank wears the plate or leather with the most armor and stamina, and a shield where the class can hold one", true, "give no defense, health or armor target"),
		g("Which stat matters most for a tank?", "stamina and armor, then defense, dodge, parry and block", true),
		g("Should a tank use a shield?", "a warrior or paladin tank holds a shield; a druid bear tank cannot", true),
		g("How much stamina does a tank need?", "a tank needs enough health to survive a boss's hits; no figure is fixed", true),
		g("Is armor important for a tank?", "armor lowers the physical damage a tank takes", true),
		g("What is a good tanking weapon?", "a slow weapon with threat and stamina; the guides name the pieces", true),
		g("What should a protection paladin look for in gear?", "stamina, armor, defense and the shield's block", true),
		g("What gear does a bear druid need to tank?", "leather with armor and stamina, agility for dodge", true),
		r("What is the defense cap for a tank?", "Combat ratings and caps:", "a tank needs enough defense to be immune to crushing blows and crits; the guides give the figure"),
		r("Do tanks need hit rating?", "Combat ratings and caps:", "a tank wants hit to keep threat; the guides give how much"),
		r("What defense do I need to be uncrushable?", "Mitigation and avoidance:", "a tank is uncrushable at a defense level the guides give"),
		r("How do I get uncrittable?", "Combat ratings and caps:", "a tank is immune to crits at a defense level the guides give"),
		{q: "What is the best tanking trinket?", want: []string{"Best in slot gear:"}, not: []string{tkGearMark}, guide: 1, game: "a best-in-slot list is the guides'", src: tkGearSrc},
		{q: "Where can I buy a shield?", not: []string{tkGearMark}, game: "a vendor question, no tank line", src: tkQuietSrc},
		{q: "Can a mage wear a shield?", not: []string{tkGearMark}, game: "a class wear question, no tank line", src: tkQuietSrc},
	})
}

// TestOfflineBenchmarkThreatAbilities: how a tank's threat abilities work, asked of the ability by name or in general.
func TestOfflineBenchmarkThreatAbilities(t *testing.T) {
	a := tkAsk(tkThreatMark, tkThreatSrc, "the dataset holds no threat value, multiplier or taunt duration")
	tkRun(t, "threat-abilities", "Offline threat and the tank abilities", []egCase{
		a("How does Righteous Fury work?", "Righteous Fury raises the threat of a paladin's Holy damage", true),
		a("Should a paladin tank use Righteous Fury?", "a paladin tank keeps Righteous Fury up for the extra threat", true),
		a("What does Challenging Shout do?", "it forces every nearby enemy to attack the warrior for a few seconds", true),
		a("What does Challenging Roar do?", "it forces every nearby enemy to attack the druid for a few seconds", true),
		a("Does Holy Shield generate threat?", "each block of a Holy Shield deals Holy damage and threat", false),
		a("How much threat does Shield Slam generate?", "a set amount of threat from the spell's rank", false),
		a("Does Taunt work on bosses?", "a boss resists Taunt on some fights; the guides say which", false),
		a("Is threat shared between tanks?", "each player has a threat of their own on a mob", false),
		a("How do I reduce my threat?", "stop attacking, or drop threat with Feint, Vanish or Feign Death", false),
		a("How do I generate threat as a warrior?", "Defensive Stance, Sunder Armor and Revenge raise a warrior's threat", false),
		a("How do I get more threat as a bear druid?", "Maul and Swipe in bear form build threat", false),
		a("Does Sunder Armor generate threat?", "Sunder Armor adds threat on each cast", false),
		{q: "At what level does a warrior learn Taunt?", want: []string{"Taunt"}, not: []string{tkThreatMark}, game: "a level question: the class spell line, no threat line", src: tkQuietSrc},
	})
}

// TestOfflineBenchmarkInterrupts: which classes can interrupt or silence and with what, from the dataset's class spells, and the lockout and immunity the dataset does not hold.
func TestOfflineBenchmarkInterrupts(t *testing.T) {
	const noList = "no spell named for an interrupt"
	i := func(q, class string, before bool, game string, want ...string) egCase {
		return egCase{q: q, class: class, want: append([]string{tkIntMark, "call no spell an interrupt from memory"}, want...), not: []string{"Race, class and faction access:"}, guide: 1, game: game, src: tkIntSrc, before: before}
	}
	tkRun(t, "interrupts", "Offline interrupts and silences", []egCase{
		i("Who can interrupt a spell?", "", true, "warriors (Pummel, Shield Bash), rogues (Kick), mages (Counterspell) and shamans (Earth Shock) interrupt", "warrior: Pummel (level 38), Shield Bash (level 12)", "rogue: Kick (level 12)", "mage: Counterspell (level 24)", "shaman: Earth Shock (level 4)"),
		i("Which classes can interrupt?", "", true, "warriors, rogues, mages and shamans have a spell that interrupts", "warrior: Pummel", "rogue: Kick", "mage: Counterspell", "shaman: Earth Shock"),
		i("What interrupts does a warrior have?", "", true, "Pummel and Shield Bash", "warrior: Pummel (level 38), Shield Bash (level 12)"),
		i("What interrupts does a rogue have?", "", true, "Kick", "rogue: Kick (level 12)"),
		i("Does a mage have an interrupt?", "", true, "Counterspell", "mage: Counterspell (level 24)"),
		i("What does Earth Shock do for a shaman's interrupts?", "", true, "Earth Shock interrupts a cast", "shaman: Earth Shock (level 4)"),
		i("What can I use to interrupt as a hunter?", "HUNTER", true, "a hunter has no spell that interrupts a cast of its own", noList),
		i("What does Counterspell do?", "", true, "Counterspell interrupts a cast and locks the school", "mage: Counterspell (level 24)"),
		i("What does Pummel do?", "", true, "Pummel interrupts a cast", "warrior: Pummel (level 38)"),
		i("Which classes can silence?", "", true, "Counterspell, Kick and Pummel lock out a cast; Silence is a priest talent", "mage: Counterspell (level 24)"),
		i("Can I interrupt a boss?", "", true, "some boss casts can be interrupted, some are immune", "warrior: Pummel (level 38), Shield Bash (level 12)"),
		{q: "How long does Counterspell silence last?", want: []string{tkIntMark, "Buff and debuff durations:"}, guide: 1, game: "the silence lasts a few seconds, set by the rank", src: tkIntSrc, before: true},
		{q: "What can a warlock use to interrupt a cast?", class: "WARLOCK", want: []string{tkIntMark, noList}, guide: 1, game: "a warlock's felhunter casts Spell Lock", src: tkIntSrc, data: "class_spells holds no pet spell: the felhunter's Spell Lock is not in it", before: true},
		{q: "When does a mage learn Counterspell?", want: []string{"Counterspell"}, not: []string{tkIntMark}, game: "a level question: the class spell line, no interrupt line", src: tkQuietSrc},
		{q: "Did my download get interrupted?", not: []string{tkIntMark}, game: "no interrupt of a cast", src: tkQuietSrc},
	})
}

// TestOfflineBenchmarkCrowdControlTypes: which creatures a crowd control spell works on, and which class has one. The dataset holds no creature type for a spell, so the line says so.
func TestOfflineBenchmarkCrowdControlTypes(t *testing.T) {
	const noType = "which creature type a spell works on"
	c := func(q, class string, before bool, game string, want ...string) egCase {
		return egCase{q: q, class: class, want: append([]string{tkCCMark, "put no spell in a category"}, want...), guide: 1, game: game, src: tkCCSrc, data: "the dataset holds no creature type name and no link from a spell to a type", before: before}
	}
	tkRun(t, "crowd-control-types", "Offline crowd control by creature type", []egCase{
		c("Which creatures can be polymorphed?", "", true, "Polymorph works on beasts, humanoids and critters", noType),
		c("Can I sheep a humanoid?", "", true, "Polymorph works on a humanoid", noType),
		c("Can I sap an undead?", "", true, "Sap works on humanoids only, so not on an undead", noType),
		c("Which creatures can be banished?", "", true, "Banish works on demons and elementals", noType),
		c("What creature types can be put to sleep?", "", true, "Hibernate works on beasts and dragonkin", noType),
		c("Can I shackle an undead?", "PRIEST", true, "Shackle Undead works on undead", noType, "Shackle Undead (level 20)"),
		c("Does Hibernate work on dragons?", "", true, "Hibernate works on beasts and dragonkin", noType, "Hibernate (level 18)"),
		c("Can I trap an elemental with Freezing Trap?", "HUNTER", true, "Freezing Trap works on most creatures but not on a boss", noType, "Freezing Trap (level 20)"),
		c("What does Scare Beast work on?", "", true, "Scare Beast works on beasts", noType, "Scare Beast (level 14)"),
		c("What does Turn Undead work on?", "", true, "Turn Undead works on undead", noType, "Turn Undead (level 24)"),
		c("Which creatures can be feared?", "", true, "Fear works on most creatures except undead and some bosses", noType),
		c("Are bosses immune to stuns?", "", false, "most bosses are immune to stuns", "no rule for which creatures are immune"),
		c("What can a priest crowd control?", "PRIEST", false, "Shackle Undead, Psychic Scream and Mind Control", "Shackle Undead (level 20)", "Psychic Scream"),
		c("Can a hunter crowd control?", "HUNTER", false, "a hunter has Freezing Trap and Scare Beast", "hunter: Freezing Trap", "Scare Beast"),
		c("Which class has the best crowd control?", "", false, "a mage's Polymorph is the staple; the guides rank the rest", "mage: Polymorph (level 8)"),
		{q: "What does the Stun Resistance enchant do?", not: []string{tkCCMark}, game: "an item enchant, no crowd control line", src: tkQuietSrc},
	})
}

// TestOfflineBenchmarkGroupRoleFit: which role a class or spec fills in a group and whether it suits a dungeon or raid, from the advisor's class role table and the line that says the data holds no rating of a class.
func TestOfflineBenchmarkGroupRoleFit(t *testing.T) {
	f := tkAsk(tkFitMark, tkRoleSrc, "the dataset holds no rating of a class or spec for a dungeon or raid")
	r := func(q, class string, before bool, game string, want ...string) egCase {
		return egCase{q: q, class: class, want: append([]string{tkRolesMark}, want...), game: game, src: tkRoleSrc, before: before}
	}
	tkRun(t, "group-role-fit", "Offline group role fit by class and spec", []egCase{
		f("Is a retribution paladin good in a dungeon?", "a retribution paladin deals damage and brings Blessings and Seals; the guides rate it", true),
		f("What does a warlock bring to a group?", "a warlock brings damage, Fear and Banish crowd control, and a Soulstone", true),
		f("What does a rogue bring to a dungeon group?", "a rogue brings damage, Sap crowd control and Kick", true),
		f("What does a shadow priest bring to a raid?", "a shadow priest brings damage and Vampiric Embrace", true),
		f("Which classes should I bring to a raid?", "the guides name the classes a raid wants", true),
		f("What is a good dungeon group of five?", "one tank, one healer and three damage dealers", true),
		f("Is a hunter useful in a dungeon?", "a hunter brings damage, Freezing Trap and a pet", true),
		f("Is a mage good in a group?", "a mage brings damage, Polymorph and food and water", true),
		r("Is a feral druid good at tanking?", "", false, "a feral druid tanks as a bear in Feral Combat", "Druid: tank (Feral Combat)"),
		r("Can a shaman tank?", "", false, "a shaman has no tank spec", "Shaman: no tank spec"),
		r("Can I tank as a retribution paladin?", "", false, "a paladin tanks as Protection", "Paladin: tank (Protection)"),
		r("What role does a hunter play in a raid?", "", false, "a hunter deals damage and has no tank or healer spec", "Hunter: no tank spec; no healer spec"),
		{q: "Which class is the best off tank?", want: []string{tkRolesMark}, guide: 1, game: "the guides rank the off tanks", src: tkRoleSrc, before: true},
		{q: "Which class is best for tanking dungeons?", want: []string{tkRolesMark, tkThreatMark}, guide: 1, game: "warrior, paladin and druid tank; the guides rank them", src: tkRoleSrc},
		{q: "Do I need a healer for a dungeon?", want: []string{tkThreatMark}, guide: 1, game: "a dungeon wants one healer; no count in the data", src: tkRoleSrc},
		{q: "How many players does Blackrock Spire take?", not: []string{tkFitMark}, game: "a group size is the instance row's: no role fit line", src: tkQuietSrc},
	})
}
