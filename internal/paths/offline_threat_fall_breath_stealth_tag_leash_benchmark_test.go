package paths_test

import (
	"testing"
)

// The offline threat and taunt, fall damage, breath and drowning, stealth detection, tagging and loot rights, and leash and evade recheck: what the advisor puts in front of the model to questions about how threat
// and a taunt work, how much a fall or lava hurts, how long a player holds breath and what drowning does, how far a mob sees a stealthed player, who may loot a mob another player hit, and how far a mob chases and
// what makes it reset, beside the dataset (class_spells holds the name, rank and learn level of Taunt, Growl, Stealth, Vanish, Slow Fall, Feign Death and the like; npcs holds a creature's level and
// classification; neither holds a threat value, a damage figure, a timer, a range or a rule) and the game's values (the Forever tank, rogue and class guides and the Warcraft Wiki pages Threat, Taunt, Falling
// damage, Breath, Fatigue, Stealth, Tagging, Loot rights, Leash and Evade the earlier benchmarks cite; no browser was used). The dataset holds no such figure or rule, so a question it cannot answer must carry the line that
// says so and let the model read a guide page; a figure the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, the wrong line or no guide lookup before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	wmThreatSrc  = "dataset class_spells (Taunt, Growl, Defensive Stance, Righteous Fury: name, rank, learn level; no threat value, multiplier or taunt duration); game: Warcraft Wiki Threat and Taunt, the Forever tank guides"
	wmFallSrc    = "dataset: no fall, lava, fire or fatigue damage or distance (class_spells has Slow Fall by level only); game: Warcraft Wiki Falling damage, Drowning, Lava, the Forever class guides"
	wmBreathSrc  = "dataset: no breath, fatigue or drowning timer or damage (class_spells has Unending Breath by level only); game: Warcraft Wiki Breath, Fatigue, Drowning, the Forever class guides"
	wmStealthSrc = "dataset class_spells (Stealth, Vanish, Prowl, Shadowmeld: name, rank, learn level; no detection range, stealth level or rule); game: Warcraft Wiki Stealth and Detection, the Forever rogue and druid guides"
	wmTagSrc     = "dataset: no tag, tap, credit or loot rights rule; game: Warcraft Wiki Tagging and Loot rights, the Forever leveling guides"
	wmLeashSrc   = "dataset npcs (a creature's level and classification only: no aggro radius, leash distance, evade or reset rule); game: Warcraft Wiki Aggro radius, Leash and Evade, the Forever dungeon guides"
	wmQuietSrc   = "no such question: the line must not be added"

	wmThreatMark = "Group roles and threat:"
	wmFallMark   = "Falling, breath and drowning:"
	wmStealthMk  = "Stealth and detection:"
	wmTagMark    = "Tagging and loot rights:"
	wmLeashMark  = "Leashing and evading:"
	wmNoFigure   = "give no figure, range, timer or rule from memory"
)

func wmRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, efFacts, area, title, cases)
}

// wmAsk is a question one world mechanic line answers: the line says the dataset holds no value and a guide page may be read.
func wmAsk(mark, src, data string) func(q, game string, not ...string) egCase {
	return func(q, game string, not ...string) egCase {
		return egCase{q: q, want: []string{mark}, not: not, guide: 1, game: game, src: src, data: data, before: true}
	}
}

// wmHad marks a row whose facts already carried the line before the fix.
func wmHad(c egCase) egCase {
	c.before = false
	return c
}

func TestOfflineBenchmarkThreatTaunt(t *testing.T) {
	a := wmAsk(wmThreatMark, wmThreatSrc, "the dataset holds no threat value, multiplier or taunt duration")
	wmRun(t, "threat-taunt", "Offline threat and taunt", []egCase{
		a("How does taunt work?", "a taunt forces the target to attack the taunter for a few seconds and sets its threat to that of the top of the table"),
		a("What does Taunt do?", "the target attacks the taunter and the taunter's threat is raised to the target's current top"),
		a("How long does taunt last?", "a taunt lasts a few seconds, set by the spell"),
		a("Does Growl taunt?", "a hunter pet's or druid's Growl forces an attack for a few seconds"),
		a("How do I hold aggro as a tank?", "build more threat than every other player with threat abilities, a tank stance and a taunt"),
		a("How do I stop pulling aggro as a rogue?", "wait for the tank to build threat, or drop it with Vanish or Feint"),
		wmHad(a("What is the threat multiplier of Defensive Stance?", "a tank stance multiplies the threat of what a warrior does")),
		wmHad(a("How much threat does Sunder Armor generate?", "a set amount of threat per cast, taken from the spell")),
		a("Does Righteous Fury increase threat?", "Righteous Fury raises the Holy damage threat of a paladin"),
		a("Do healers generate threat?", "healing generates threat on every mob in combat with the target"),
		a("Does Feign Death drop aggro?", "a hunter's Feign Death makes every mob forget the hunter"),
		wmHad(a("What is the threat table?", "a list of each player's threat on one mob; the mob attacks the top")),
		a("Does Vanish reset threat?", "Vanish removes the rogue from combat and from every threat table"),
	})
}

func TestOfflineBenchmarkFallDamage(t *testing.T) {
	a := wmAsk(wmFallMark, wmFallSrc, "the dataset holds no fall, lava or fire damage or height")
	wmRun(t, "fall-damage", "Offline fall damage and environmental damage", []egCase{
		a("How much damage does falling do?", "damage from a percent of maximum health that grows with the height fallen"),
		a("How far can I fall without taking damage?", "a short drop deals no damage"),
		a("How much fall damage will I take from a 100 yard fall?", "a fall of that height is fatal for most characters"),
		a("Can I die from fall damage?", "a long fall kills a character"),
		a("What height of fall kills you?", "a fall of enough height deals more than a character's health"),
		a("Does Slow Fall prevent fall damage?", "Slow Fall slows a fall so it deals no damage"),
		a("How much damage does lava do?", "lava deals damage each second the character is in it"),
		a("How much damage does fire damage do when you stand in it?", "standing in fire deals damage each second"),
	})
}

func TestOfflineBenchmarkBreathDrowning(t *testing.T) {
	a := wmAsk(wmFallMark, wmBreathSrc, "the dataset holds no breath, fatigue or drowning timer or damage")
	wmRun(t, "breath-drowning", "Offline breath, fatigue and drowning", []egCase{
		a("How long can I hold my breath underwater?", "a character holds breath for a set time before drowning"),
		a("How long until I drown?", "the breath bar empties in a set time and drowning starts"),
		a("How much damage does drowning do?", "drowning takes a percent of maximum health each second"),
		a("What is fatigue in the game?", "fatigue is the timer for how long a character can stay in the far reaches of a zone's edge"),
		a("How does the breath bar work?", "the breath bar empties underwater and refills at the surface"),
		a("How do I breathe underwater?", "a Potion of Water Breathing, an Elixir, the spell Water Breathing or Unending Breath lets a character breathe"),
		{q: "Can undead breathe underwater?", want: []string{"Racial traits:"}, not: []string{wmFallMark}, guide: 1, game: "an Undead's racial trait lets it breathe underwater", src: wmBreathSrc, data: "the dataset holds no racial trait", before: true},
		a("Can I swim underwater forever?", "no: breath runs out unless a spell, potion or racial lets the character breathe"),
		a("How long does the breath timer last?", "a set time that a spell or potion lengthens"),
	})
}

func TestOfflineBenchmarkStealthDetection(t *testing.T) {
	a := wmAsk(wmStealthMk, wmStealthSrc, "the dataset holds no stealth detection range or rule")
	wmRun(t, "stealth-detection", "Offline stealth and detection", []egCase{
		a("How far can mobs see me while stealthed?", "a mob sees a stealthed player within a short range that falls with the stealth rank and the level difference"),
		a("What is the stealth detection range?", "a range by stealth skill and the mob's level"),
		a("How does stealth detection work?", "a mob detects a stealthed player by range, level difference and line of sight"),
		a("Can I stealth in combat?", "a rogue cannot stealth in combat but Vanish and Shadowmeld can drop it"),
		a("How do I sneak past mobs as a rogue?", "stay out of a mob's detection range and keep to its sides and back"),
		a("How can I see stealthed players?", "no ability reveals a stealthed player in Classic except by range"),
		a("Does stealth level matter?", "a higher stealth rank cuts the range a mob sees the player"),
		a("Can I stealth past the boss in a dungeon?", "a stealthed player may be seen by a boss at its detection range"),
		a("How much does stealth reduce my movement speed?", "stealth slows movement to a set percent", "Riding and mounts:"),
		a("Do druids stealth like rogues?", "druid Prowl and rogue Stealth share the detection rule"),
	})
}

func TestOfflineBenchmarkTaggingLootRights(t *testing.T) {
	a := wmAsk(wmTagMark, wmTagSrc, "the dataset holds no tag, credit or loot rights rule")
	wmRun(t, "tagging-loot-rights", "Offline tagging, credit and loot rights", []egCase{
		a("How does tagging work?", "the first player to hit a mob tags it; others get no loot or credit unless grouped"),
		a("Who gets credit if two players attack the same mob?", "the tagger's group gets the loot and the quest credit"),
		a("Can I loot a mob someone else tagged?", "no: a mob tagged by another player turns grey and gives no loot"),
		a("Why is the mob's health bar grey?", "a grey health bar means another player tagged the mob"),
		a("What happens if another player kills my mob?", "the tagger keeps the loot rights when the tagger did enough damage"),
		a("How long do I have to loot a corpse?", "a corpse can be looted for a few minutes before it decays", "Death and resurrection:"),
		a("Do I get quest credit if someone else killed the mob?", "only the tagger's group gets credit; a player in a group gets it too"),
		a("How long does a tag last?", "a tag holds while the tagger or the tagger's group fights the mob"),
		a("What is kill stealing?", "attacking a mob another player tagged so as to take its loot"),
		a("Can I loot a mob after leaving the group?", "loot rights belong to the group that tagged the mob"),
	})
}

func TestOfflineBenchmarkLeashEvade(t *testing.T) {
	a := wmAsk(wmLeashMark, wmLeashSrc, "the dataset holds no leash, aggro radius or evade rule")
	wmRun(t, "leash-evade", "Offline leash, evade and aggro range", []egCase{
		a("How far will a mob chase me?", "a mob chases a set distance from its spawn, then evades and resets"),
		a("What is leash range?", "the distance from its spawn that a mob will follow before it resets"),
		a("Why did the boss reset?", "a boss evades when it is pulled past its leash or when the group wipes"),
		a("What does evade mean?", "the mob stops fighting, runs home and heals"),
		a("Do mobs heal when they evade?", "an evading mob returns to full health"),
		a("Can I kite a mob out of its camp?", "a mob follows until its leash distance, then resets"),
		a("What is the aggro range of a mob?", "a mob sees a player at a range that grows with its level above the player's"),
		a("How does aggro radius change with level difference?", "a mob of a higher level aggros from further away"),
		a("How do I pull a mob without its friends?", "stay out of the other mobs' aggro radius and link range"),
		a("Why did the mob stop chasing me and go back?", "the mob reached its leash limit"),
	})
}

// TestOfflineBenchmarkWorldMechanicQuiet: questions that name one of these words and are another line's question get no world mechanic line.
func TestOfflineBenchmarkWorldMechanicQuiet(t *testing.T) {
	no := func(q, game string, not ...string) egCase {
		return egCase{q: q, not: append([]string{wmFallMark, wmStealthMk, wmTagMark, wmLeashMark}, not...), game: game, src: wmQuietSrc}
	}
	wmRun(t, "world-mechanic-quiet", "Offline world mechanics: no line for the questions that are other lines'", []egCase{
		no("What level does a mage learn Slow Fall?", "a spell's learn level: the spell rows'"),
		no("What level does a rogue learn Stealth?", "a spell's learn level: the spell rows'"),
		no("What level does a warrior learn Taunt?", "a spell's learn level: the spell rows'", wmThreatMark),
		no("How does group loot work?", "a group loot rule: the group loot line's"),
		no("Where does the Defias Pillager patrol?", "a creature's place: the creature rows'"),
		no("Which stance should a warrior tank use?", "a stance question: the stance line's", wmThreatMark),
		no("What is the level of the boss in Molten Core?", "a creature's level: the creature rows'"),
		no("Where can I buy a Potion of Water Breathing?", "an item's source: the item rows'"),
		no("How long does Water Breathing last?", "a buff's duration: the spell effect line's"),
		no("What is the best rogue talent tree for stealth?", "a talent question: the talent rows'"),
		no("Which talent gives a warrior more threat?", "a talent question: the talent rows'", wmThreatMark),
		no("Does my guild have a name tag?", "a name tag is no tagged mob"),
		no("When does the raid reset?", "a raid lockout: the lockout line's", wmLeashMark),
	})
}
