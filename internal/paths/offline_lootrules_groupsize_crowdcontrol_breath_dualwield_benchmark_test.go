package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/dungeons"
)

// The offline loot rule, party and raid size, crowd control, breath, fatigue and fall, and dual wield recheck: what the advisor puts in front of the model when a player asks how need, greed, a master looter and a
// roll work, how many players a party, a raid and a dungeon take and how a party becomes a raid, which class holds which crowd control spell and how long it lasts, how long a character holds breath or falls
// without harm, and which classes dual wield and from what level, beside the dataset (items hold a binding, a quality and a class limit; instances hold a group size; class_spells hold a spell's name, rank and
// learn level; none holds a loot method, a roll rule, a duration, a diminishing returns category, a breath or fatigue timer or a fall figure) and the game's values (the Forever class and dungeon guides and the
// Warcraft Wiki pages Loot, Party, Raid, Crowd control, Diminishing returns, Breath, Fatigue, Falling damage and Dual Wield; no browser was used). A question the dataset cannot answer must carry the line that
// says so and let the model read a guide page; a value the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, the wrong line or no guide lookup before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	lgLootSrc  = "dataset items (bonding, quality, class_id, allowable_class_mask; no loot method, threshold, roll range, timer or trade window); game: Warcraft Wiki Loot and Need, the Forever dungeon guides (group loot, need before greed, master looter, round robin, a roll of 1 to 100)"
	lgSizeSrc  = "dataset instances (max_players: 10 or 20 for some five-player dungeons, a raid's own size; no rule on converting, inviting or assisting); game: a party is 5 players, a raid is up to 40 in eight groups of 5, a dungeon takes 5 (Warcraft Wiki Party and Raid)"
	lgNamedSrc = "dataset instances (name, min_level, max_level, entrance_zone_name, max_players); game: a dungeon takes 5 players (Upper Blackrock Spire 10), Zul'Gurub and the Ruins of Ahn'Qiraj 20, the other raids 40 (Warcraft Wiki, the Forever dungeon guides)"
	lgCCSrc    = "dataset class_spells (spell name, rank, learn level: Polymorph 8, Fear 8, Hibernate 18, Hammer of Justice 8, Sap 10, Shackle Undead 20 ...; no type, duration, category or immunity); game: Warcraft Wiki Crowd control and Diminishing returns, the Forever class guides"
	lgFallSrc  = "dataset: no fall, drowning or fatigue figure (class_spells holds Slow Fall, Water Breathing and Unending Breath by learn level only); game: Warcraft Wiki Breath, Fatigue, Drowning and Falling damage, the Forever class guides"
	lgDualSrc  = "dataset class_spells and weapon_skills (no Dual Wield row; no hit penalty); game Dual Wield: rogue 10, warrior 20, hunter 20, shaman 40 (class trainer; one-handed weapons only), no other class (Warcraft Wiki Dual Wield, the Forever class guides)"
	lgQuietSrc = "no such question: the line must not be added"

	lgLootMark = "Group loot rules:"
	lgSizeMark = "Party and raid sizes"
	lgCCMark   = "Crowd control and diminishing returns:"
	lgFallMark = "Falling, breath and drowning:"
	lgDualOwn  = "this class learns it at level "
	lgDualNone = "cannot dual wield"

	lgNoLoot  = "the dataset holds no loot method, threshold, roll range or timer"
	lgNoSize  = "the dataset holds no rule on converting a party to a raid, on inviting or on assistants"
	lgNoCC    = "the dataset holds no crowd control duration, category or immunity"
	lgNoFall  = "the dataset holds no fall, breath, fatigue or drowning figure"
	lgNoDual  = "the dataset holds no dual wield hit penalty or off hand damage rule"
	lgDataCCs = " (the class and learn level are the dataset's)"
)

// lgFacts is every facts line the advisor adds for a question of these kinds, for a level 60 character of the class (a warrior when none is named), in the order the ask path adds them.
func lgFacts(q, class string) string {
	c := ieChar(60)
	if class != "" {
		c.Class = class
	}
	var parts []string
	for _, f := range []string{ask.WeaponFacts(c, cqStore(), q), ask.LootRollFacts(c, usabStore(), q), ask.GroupSizeFacts(gateStore(), q), ask.LimitFacts(q), ask.ProficiencyFacts(c, cqStore(), q),
		ask.SpellFacts(c, usabStore(), q), ask.EffectFacts(c, usabStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func lgRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, lgFacts, area, title, cases)
}

// lgAsk is a question one line answers: the line says the dataset holds no value and a guide page may be read.
func lgAsk(mark, src, data string) func(q, game string, before bool, more ...string) egCase {
	return func(q, game string, before bool, more ...string) egCase {
		return egCase{q: q, want: append([]string{mark}, more...), guide: 1, game: game, src: src, data: data, before: before}
	}
}

// TestOfflineBenchmarkLootRules: how need, greed, a master looter, round robin and a roll work, and who may trade a drop, in the words a player uses: the data holds no loot method, so the line says so and a guide page may be read.
func TestOfflineBenchmarkLootRules(t *testing.T) {
	a := lgAsk(lgLootMark, lgLootSrc, lgNoLoot)
	lgRun(t, "loot-rules", "Offline loot rules: need, greed, master looter, rolls and trading", []egCase{
		a("What is the difference between need and greed?", "Need is for gear the character will use, Greed for the rest; a Need roll wins over a Greed roll", false),
		a("How does master looter work?", "the master looter hands each drop to a player of the leader's choice", false),
		a("What is round robin looting?", "each player in turn takes a corpse's loot", false),
		a("Can I trade a bind on pickup item after I loot it?", "a Bind on Pickup item is soulbound on pickup and cannot be traded in Classic", false),
		a("Can a warrior roll need on cloth?", "a class may Need only on gear it can use", false),
		a("Who wins a tie on a loot roll?", "equal rolls are rolled again", false),
		a("What is the minimum quality for an item to be rolled on?", "the loot threshold (green by default) sets which drops are rolled for", true),
		a("How is a roll of 1 to 100 decided?", "each roller is given a random number from 1 to 100 and the highest wins", true),
		a("How long is the loot window when rolling?", "a roll window stays open for a short time, set by the game", true),
		a("Does greed beat need?", "a Need roll beats every Greed roll", true),
		a("How do I give loot to another player after the boss?", "a drop is given by the master looter or traded where the game allows it", true),
		a("What loot setting should my dungeon group use?", "group loot (need before greed) is the usual dungeon setting, master loot in a raid", false),
	})
}

// TestOfflineBenchmarkGroupSizes: how many players a party, a raid, a raid group and a dungeon take and how a party becomes a raid: the line gives the sizes from the instances rows and says the data holds no rule on converting, inviting or assisting.
func TestOfflineBenchmarkGroupSizes(t *testing.T) {
	a := lgAsk(lgSizeMark, lgSizeSrc, lgNoSize)
	size := func(q, game string, before bool) egCase {
		c := a(q, game, before, "a dungeon takes a party of 5 players")
		c.data, c.guide = "", 0
		return c
	}
	lgRun(t, "group-sizes", "Offline party and raid sizes: group limits and converting to a raid", []egCase{
		size("How many members can a party have?", "a party holds 5 players", false),
		size("How many people can join a raid group?", "a raid group holds 5 players; a raid has up to eight", false),
		size("What is the largest raid in the game?", "the largest raids take 40 players", false),
		size("How many subgroups are in a raid?", "a 40-player raid is eight groups of 5", false),
		a("How do I turn my party into a raid?", "the party leader converts the party to a raid", true),
		a("How do I convert a party to a raid group?", "the party leader converts the party to a raid", true),
		a("Who can invite players into a raid?", "the raid leader and the assistants invite", true),
		size("Can I enter a dungeon with more than five players?", "a dungeon takes 5 players", false),
		a("How many assistants can a raid have?", "the raid leader promotes assistants", true),
	})
}

// TestOfflineBenchmarkInstanceSizes: how many players a named dungeon or raid takes: the question is the dungeon's, and the instance's facts carry the size from the instances row.
func TestOfflineBenchmarkInstanceSizes(t *testing.T) {
	ds := gateStore()
	var out []benchRow
	for _, tc := range []struct{ q, subject, want, game string }{
		{"How many players does Molten Core take?", "Molten Core", "40 players", "Molten Core is a 40-player raid"},
		{"How many players can enter Scarlet Monastery?", "Scarlet Monastery", "5 players", "Scarlet Monastery is a 5-player dungeon"},
		{"How many people can go into Zul'Gurub?", "Zul'Gurub", "20 players", "Zul'Gurub is a 20-player raid"},
		{"How many players for Blackwing Lair?", "Blackwing Lair", "40 players", "Blackwing Lair is a 40-player raid"},
		{"Can I bring six people into Deadmines?", "Deadmines", "5 players", "the Deadmines take 5 players"},
		{"Can I do Naxxramas with 25 people?", "Naxxramas", "40 players", "Naxxramas is a 40-player raid"},
		{"Is Onyxia a 40 man raid?", "Onyxia's Lair", "40 players", "Onyxia's Lair is a 40-player raid in Classic"},
		{"How many people for Upper Blackrock Spire?", "Blackrock Spire", "10 in Upper", "Upper Blackrock Spire takes 10 players, Lower 5"},
	} {
		cl := ask.Classify(tc.q, ds, nil)
		txt := ""
		if cl.Topic == ask.TopicDungeon {
			if p, togo, err := dungeons.Named(ieChar(60), ds, nil, cl.Subject); err == nil && p != nil {
				txt = dungeons.RenderNamed(ieChar(60), *p, togo)
			}
		}
		bad := ""
		switch {
		case cl.Topic != ask.TopicDungeon || cl.Subject != tc.subject:
			bad = fmt.Sprintf("topic %q subject %q, want the dungeon %q", cl.Topic, cl.Subject, tc.subject)
		case !strings.Contains(txt, tc.want):
			bad = "no " + tc.want
		}
		out = append(out, prRow(tc.q, ptxAround(txt, tc.want), tc.game+"; carries: "+tc.want, lgNamedSrc, false, bad))
	}
	finish(t, "instance-sizes", "Offline dungeon and raid sizes: how many players a named instance takes", out)
}

// TestOfflineBenchmarkCrowdControlClasses: which class holds a crowd control spell and from what level, asked by effect (sleep, fear, polymorph, root, stun, banish): the line gives each class's spells from class_spells and says the data holds no type or duration.
func TestOfflineBenchmarkCrowdControlClasses(t *testing.T) {
	a := lgAsk(lgCCMark, lgCCSrc, "")
	lgRun(t, "crowd-control-classes", "Offline crowd control: which class holds which spell", []egCase{
		a("Which classes can polymorph?", "the mage learns Polymorph at level 8", false, "mage: Polymorph (level 8"),
		a("Which class can put mobs to sleep?", "the druid learns Hibernate at level 18", false, "druid: Entangling Roots (level 8), Hibernate (level 18)"),
		a("Which class can fear a target?", "the warlock learns Fear at level 8, the priest Psychic Scream at 14", false, "warlock: Fear (level 8)", "priest: Psychic Scream (level 14)"),
		a("Who can root enemies?", "the druid learns Entangling Roots at level 8, the mage Frost Nova at 10", false, "Entangling Roots (level 8)", "Frost Nova (level 10)"),
		a("Which classes can stun?", "the paladin learns Hammer of Justice at level 8, the rogue Cheap Shot at 26 and Kidney Shot at 30, the druid Bash at 14", false, "Hammer of Justice (level 8)", "Cheap Shot (level 26)", "Bash (level 14)"),
		a("Which class can shackle undead?", "the priest learns Shackle Undead at level 20", false, "Shackle Undead (level 20)"),
		a("Which classes can banish?", "the warlock learns Banish at level 28", false, "Banish (level 28)"),
		a("Can hunters trap mobs?", "the hunter learns Freezing Trap at level 20", true, "Freezing Trap (level 20)"),
		a("Is Howl of Terror a fear?", "Howl of Terror is a warlock fear learned at level 40", true, "Howl of Terror (level 40)"),
		a("What crowd control does a rogue have?", "Sap 10, Gouge 6, Cheap Shot 26, Kidney Shot 30, Blind 34", false, "Sap (level 10)", "Gouge (level 6)", "Blind (level 34)"),
	})
}

// TestOfflineBenchmarkCrowdControlDurations: how long a crowd control spell lasts on a player or a creature and how many times a target is stunned in a row: the data holds no duration or diminishing returns, so the line says so beside the classes' spells.
func TestOfflineBenchmarkCrowdControlDurations(t *testing.T) {
	a := lgAsk(lgCCMark, lgCCSrc, lgNoCC)
	lgRun(t, "crowd-control-durations", "Offline crowd control: duration against players and diminishing returns", []egCase{
		a("How long does Polymorph last on a player?", "Polymorph lasts a few seconds on a player and longer on a creature", false),
		a("How long does fear last on players?", "Fear lasts a few seconds on a player", false),
		a("How long does polymorph last in PvP?", "Polymorph is shorter on a player than on a creature", true),
		a("How long does Hibernate last?", "Hibernate holds a beast or dragonkin for a set time", true),
		a("How many seconds does Hammer of Justice stun a player for?", "Hammer of Justice stuns for a few seconds", true),
		a("How many times can a player be stunned in a row?", "diminishing returns shorten each repeat and the fourth is immune", true),
		a("What is diminishing returns?", "each repeat of a crowd control kind on a player is shorter until the target is immune", false),
		a("Does Mind Control work on players?", "Mind Control takes a player for a few seconds", false),
		a("Can you stun a boss?", "bosses are immune to most crowd control", false),
	})
}

// TestOfflineBenchmarkBreathFatigueFall: how long a character holds its breath, what fatigue and drowning do and how far a fall is safe, in the words a player uses: the data holds no timer or figure, so the line says so and a guide page may be read.
func TestOfflineBenchmarkBreathFatigueFall(t *testing.T) {
	a := lgAsk(lgFallMark, lgFallSrc, lgNoFall)
	lgRun(t, "breath-fatigue-fall", "Offline breath, fatigue and fall damage", []egCase{
		a("How long can I breathe underwater?", "the breath bar empties in a set time", false),
		a("How does fatigue work?", "fatigue drains health at a zone's far edge", false),
		a("How long until the breath bar runs out?", "the breath timer is set by the game", false),
		a("What is the fall damage per yard?", "fall damage grows with the height", false),
		a("How do I avoid drowning?", "a breathing spell or potion, or leaving the water", false),
		a("How long can a character stay underwater?", "the breath bar empties in a set time", false),
		a("How high can I jump from without dying?", "a short drop does no damage and a long one kills", true),
		a("Can I swim under water forever as a warlock?", "Unending Breath lets a warlock breathe underwater for a long time, not forever", true),
		a("Why do I take damage in the water?", "drowning or fatigue deals damage", true),
		a("How deep can I dive before I take damage?", "the breath bar sets how long a character dives", true),
		a("How much damage does fatigue do?", "fatigue deals damage each second", false),
	})
}

// lgDualCase is a dual wield question put by a character of a class: the advisor says the class that is asked about learns it at its level, or cannot.
func lgDualCase(q, class, game string, before bool, want, not []string) egCase {
	return egCase{q: q, class: class, want: want, not: not, game: game, src: lgDualSrc, before: before}
}

// TestOfflineBenchmarkDualWieldClassLevels: which classes dual wield and at what level, asked in words other than "dual wield": the line gives the asked class's level (or that it cannot) from the class rules.
func TestOfflineBenchmarkDualWieldClassLevels(t *testing.T) {
	own := func(level string) []string { return []string{lgDualOwn + level} }
	none := []string{lgDualNone}
	lgRun(t, "dual-wield", "Offline dual wield: which classes and from what level", []egCase{
		lgDualCase("At what level does a warrior learn dual wield?", "WARRIOR", "a warrior learns Dual Wield at 20", false, own("20"), nil),
		lgDualCase("At what level do rogues get dual wield?", "ROGUE", "a rogue learns Dual Wield at 10", false, own("10"), nil),
		lgDualCase("When does a hunter get dual wield?", "HUNTER", "a hunter learns Dual Wield at 20", false, own("20"), nil),
		lgDualCase("What level does a shaman learn to dual wield?", "SHAMAN", "a shaman learns Dual Wield at 40", false, own("40"), nil),
		lgDualCase("Can my priest dual wield?", "PRIEST", "a priest cannot dual wield", false, none, []string{"learns it at"}),
		lgDualCase("Can a mage use two weapons?", "MAGE", "a mage cannot dual wield", true, none, []string{"learns it at"}),
		lgDualCase("Can I wield two daggers as a rogue?", "ROGUE", "a rogue dual wields from level 10", true, own("10"), nil),
		lgDualCase("Can a warrior hold a sword in each hand?", "WARRIOR", "a warrior dual wields from level 20", true, own("20"), nil),
		lgDualCase("Can a hunter dual wield two axes?", "HUNTER", "a hunter dual wields from level 20", false, own("20"), nil),
		lgDualCase("Can warlocks dual wield daggers?", "WARLOCK", "a warlock cannot dual wield", false, none, nil),
		lgDualCase("Can a druid dual wield?", "DRUID", "a druid cannot dual wield", false, none, nil),
		lgDualCase("When does a shaman get dual wield?", "ROGUE", "a shaman learns Dual Wield at 40, not the asking rogue's 10", true, []string{"learns it at level 40"}, []string{lgDualOwn + "10"}),
		lgDualCase("Can paladins dual wield?", "ROGUE", "a paladin cannot dual wield, whatever the asking rogue can do", true, []string{"Paladin:", "Dual Wield: this class cannot dual wield"}, []string{"Weapon skills (from the game data for WoW Forever; use these, never your memory of Classic):\n- The character's weapon skills were not captured, so what they have learned is unknown.\n- The class can learn: Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Maces, One-Handed Swords, Thrown.\n- Dual Wield is a class trainer spell"}),
		lgDualCase("Which classes can dual wield and at what level?", "MAGE", "rogue 10, warrior 20, hunter 20, shaman 40", false, []string{"Rogue:", "learns it at level 10", "Shaman:", "learns it at level 40", "Paladin:"}, nil),
	})
}

// TestOfflineBenchmarkLootGroupCCControls: a question about gear, a bag, a quest or a threat is no loot rule, group size, crowd control or fall question, and carries none of the lines.
func TestOfflineBenchmarkLootGroupCCControls(t *testing.T) {
	no := func(q string, not ...string) egCase {
		return egCase{q: q, not: not, game: "a question of another line", src: lgQuietSrc}
	}
	lgRun(t, "loot-group-cc-controls", "Offline loot, group, crowd control and fall: no line for other questions", []egCase{
		no("What is the best weapon for a rogue at level 40?", lgLootMark, lgSizeMark, lgCCMark, lgFallMark),
		no("How many slots does my bag have?", lgSizeMark, lgLootMark),
		no("Where do I turn in the quest in Stormwind?", lgLootMark, lgSizeMark, lgCCMark),
		no("How do I hold aggro as a tank?", lgCCMark, lgFallMark),
		no("Do mobs drop cloth in Westfall?", lgCCMark, lgLootMark),
		no("What is the best spec for a warlock?", lgCCMark, lgFallMark, lgSizeMark),
	})
}
