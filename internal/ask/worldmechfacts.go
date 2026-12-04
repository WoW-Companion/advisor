package ask

import (
	"regexp"
	"slices"
)

// The world mechanics the data holds no rule for: how threat and a taunt work, what a fall, lava, fire or drowning does and how long breath lasts, how far a mob sees a stealthed player, who may loot a mob that
// more than one player hit, and how far a mob chases, when it resets and how far away it notices a player. The dataset holds a class ability's name, rank and the level it is learned at (class_spells: Taunt,
// Growl, Stealth, Vanish, Prowl, Slow Fall, Feign Death, Unending Breath, Water Breathing) and a creature's level and classification (npcs), and none of the values below, so each question gets a line that says so
// and lets the model read a guide page. No figure is given from memory: only a guide page that was read may give one.

// threatWords are the words of a question about threat: the threat a thing generates, a taunt, holding or losing aggro.
var threatWords = regexp.MustCompile(`(?i)\b(?:taunts?|taunted|taunting|growl|threat|aggro|agro|aggroed|hate list)\b`)

// threatNot are the words that make a threat word another line's question: the level a taunt is learned at, the talent, item or stance that gives threat, who may tank, and aggro as a mob's sight (the leash line's).
var threatNot = regexp.MustCompile(`(?i)\b(?:what level|which level|at what level|when (?:do|does|can|will)\b[^.?!]{0,25}\b(?:learn|get|unlock)|learn\w*|train\w*|trainers?|talents?|tree|gear|items?|enchants?|gems?|which (?:classes|class|stance|spec|race)|what (?:stance|spec|race))\b|\b(?:aggro|agro)\b[^.?!]{0,12}\b(?:range|radius|distance)\b`)

// threatAsked is true for a question about threat or a taunt that gets the group roles and threat line.
func threatAsked(text string) bool {
	return threatWords.MatchString(text) && !threatNot.MatchString(text) || threatSpellAsked(text)
}

var (
	// fallAsk is a question about what a fall, lava, fire, slime, fatigue or drowning does, or how long breath lasts.
	fallAsk = regexp.MustCompile(`(?i)\bfall(?:ing|s)? (?:damage|dmg|death|distance|height)\b|\bfalling\b[^.?!]{0,30}\b(?:damage|die|death|kill\w*|hurt|survive|safe|hurts?)\b|\b(?:how (?:far|high|much)|what (?:height|distance)|which height)\b[^.?!]{0,30}\b(?:fall|fell|falling|drop)\b|` +
		`\b(?:fall|fell)\b[^.?!]{0,30}\b(?:damage|die|death|kill\w*|hurt|survive|safe|without)\b|\b(?:die|death|killed|hurt|damage)\b[^.?!]{0,25}\b(?:fall|falling|fell)\b|\bheight\b[^.?!]{0,25}\b(?:fall|kills?|damage)\b|` +
		`\bslow fall\b[^.?!]{0,30}\b(?:prevent\w*|stop\w*|negat\w*|damage|cancel\w*|protect\w*)\b|\b(?:lava|slime|environmental)\b[^.?!]{0,20}\b(?:damage|dmg|hurts?|kills?)\b|\b(?:damage|dmg)\b[^.?!]{0,20}\b(?:lava|slime)\b|` +
		`\bfire damage\b[^.?!]{0,30}\b(?:stand\w*|in it|ground|floor)\b|\b(?:stand\w*|in) (?:the )?fire\b[^.?!]{0,20}\bdamage\b|` +
		`\bdrown\w*\b|\bfatigue\b|\bbreath\b|\bbreath(?:e|ing)? (?:bar|timer|meter|time|under ?water)\b|\bunder ?water\b[^.?!]{0,30}\b(?:how long|long|breath\w*|forever|timer|damage|die|dies|swim\w*)\b|\b(?:how long|forever)\b[^.?!]{0,30}\b(?:under ?water|swim\w*)\b|\bmirror timers?\b|` +
		`\b(?:jump\w*|leap\w*|drop\w*|dive|diving)\b[^.?!]{0,30}\b(?:without|before)\b[^.?!]{0,15}\b(?:dying|die|damage|hurt|taking)\b|\b(?:damage|dmg|hurt\w*|dying)\b[^.?!]{0,25}\b(?:in|under|while) (?:the )?water\b|\b(?:how deep|how far down)\b[^.?!]{0,30}\b(?:dive|diving|swim\w*|go)\b[^.?!]{0,25}\b(?:damage|die|drown\w*|hurt|breath\w*)\b`)

	// fallNot are the words that make a fall or breath word another line's question: a spell's learn level, a recipe, an item or where to buy it, or a race's trait.
	fallNot = regexp.MustCompile(`(?i)\b(?:what level|which level|at what level|when (?:do|does|can|will)\b[^.?!]{0,25}\b(?:learn|get|unlock)|learn\w*|train\w*|trainers?|where (?:can|do|to|is)|buy|sells?|sold|vendors?|prices?|costs?|recipes?|craft\w*|undead|racials?|races?|talents?|gear|items?|enchants?|boots|cloaks?)\b`)

	// stealthAsk is a question about stealth: how far a mob sees a stealthed player, whether stealth works in combat, how to see a stealthed player or how stealth skill matters.
	stealthAsk = regexp.MustCompile(`(?i)\bstealth\w*\b|\bsneak\w*\b|\bprowl\b|\bdetection (?:range|radius|distance|level|skill)\b|\b(?:see|spot|find|reveal\w*|detect)\b[^.?!]{0,25}\b(?:invisible|rogues?|vanish\w*)\b|\b(?:mobs?|enemies|guards?|bosses|npcs?)\b[^.?!]{0,25}\b(?:detect\w*|notice\w*|spot\w*)\b[^.?!]{0,20}\b(?:me|you|rogues?|players?)\b`)

	// stealthNot are the words that make a stealth word another line's question: the level a stealth spell is learned at, a talent, gear, a potion or a poison.
	stealthNot = regexp.MustCompile(`(?i)\b(?:what level|which level|at what level|when (?:do|does|can|will)\b[^.?!]{0,25}\b(?:learn|get|unlock)|learn\w*|train\w*|trainers?|talents?|gear|items?|enchants?|potions?|elixirs?|recipes?|poisons?|reagents?|where (?:can|do|to|is)|buy|sold|prices?|costs?)\b`)

	// tagAsk is a question about tagging a mob, loot rights, kill credit or looting a corpse: who may loot a mob another player hit, who gets quest credit, and how long a corpse can be looted.
	tagAsk = regexp.MustCompile(`(?i)\bloot\w*\b[^.?!]{0,40}\b(?:after|when|if)\b[^.?!]{0,20}\b(?:leav\w+|quit\w*|left)\b[^.?!]{0,10}\b(?:the |my )?(?:group|party)\b|\b(?:tag|tags|tagged|tagging|tapped|untapped|kill[- ]?steal\w*|loot rights?|loot credit|kill credit|tap credit|quest credit)\b|\b(?:grey|gray) (?:health ?bar|name|nameplate)\b|\b(?:health ?bar|name)\b[^.?!]{0,15}\b(?:grey|gray)\b|` +
		`\b(?:someone else'?s?|another player'?s?|other players?'?s?)\b[^.?!]{0,25}\b(?:mobs?|kills?|corpses?|loot|creatures?|enemy|enemies|monsters?)\b|\b(?:loot|skin|gather)\b[^.?!]{0,25}\b(?:someone else'?s?|another player'?s?|other players?'?s?)\b|` +
		`\b(?:another|other|different) players?\b[^.?!]{0,30}\b(?:kills?|killed|hit|hits|attacks?|attacked|steals?|stole)\b[^.?!]{0,20}\b(?:my|the|this|that|a)\b[^.?!]{0,10}\b(?:mobs?|creatures?|enemy|monsters?|kill)\b|` +
		`\b(?:two|both|several|multiple|many|more than one)\b[^.?!]{0,20}\b(?:players?|people|groups?|parties)\b[^.?!]{0,40}\b(?:same|one) (?:mobs?|creatures?|enemy|monsters?|boss|target)\b|` +
		`\b(?:who|which (?:player|group))\b[^.?!]{0,25}\b(?:gets?|receives?|earns?|keeps?)\b[^.?!]{0,15}\b(?:credit|loot rights?|the kill)\b|` + corpseLootPattern)

	// corpseLootAsk is a question about how long a corpse can be looted or skinned before it decays.
	corpseLootAsk = regexp.MustCompile(`(?i)` + corpseLootPattern)

	// tagNot are the words that make a tag word something else: a name tag, a Battle.net tag or a chat tag.
	tagNot = regexp.MustCompile(`(?i)\(group \d+\) tags?|\b(?:name ?tags?|battle ?tags?|gamer ?tags?|addon|macro|weakaura|nameplate addon|(?:elite|group|dungeon) tags?[^.?!]{0,40}quests?|quests?[^.?!]{0,40}(?:elite|group|dungeon) tags?)\b`)

	// leashAsk is a question about a mob's leash, evading, resetting, chase distance, aggro or link radius, or pulling one mob alone.
	leashAsk = regexp.MustCompile(`(?i)\bleash\w*\b|\bevad(?:e|es|ed|ing)\b|\bevade bug\b|\bresets?\b[^.?!]{0,30}\b(?:boss|mob|mobs|creature|enemy|encounter|pull)\b|\b(?:boss|mob|mobs|creature|enemy|encounter|pull)\b[^.?!]{0,25}\bresets?\b|` +
		`\b(?:boss|mob|creature|enemy|it)\b[^.?!]{0,20}\b(?:heals? to full|runs? back|goes? back|go back|returns? to (?:its|their) (?:spawn|camp|home))\b|\b(?:chase|chases|chasing|follow|follows|following|pursue\w*)\b[^.?!]{0,30}\b(?:far|distance|range|forever|how long)\b|` +
		`\bhow far\b[^.?!]{0,30}\b(?:chase|chases|follow|follows|pursue\w*|run after)\b|\b(?:aggro|agro|aggression|detection|sight|pull|pulling|social|link\w*)\b[^.?!]{0,12}\b(?:range|radius|distance)\b|\bkite\b[^.?!]{0,30}\b(?:out of|away from)\b[^.?!]{0,15}\b(?:camp|spawn|area|home)\b|` +
		`\b(?:pull|pulling)\b[^.?!]{0,30}\b(?:without|alone|single|one at a time|safely|friends|adds)\b|\bstop\w* (?:chasing|following)\b|\b(?:mob|boss)\b[^.?!]{0,30}\b(?:stop\w*|quit)\b[^.?!]{0,10}\b(?:chas\w+|follow\w*)\b`)

	// leashNot are the words that make a reset word another line's question: a raid or dungeon lockout, a talent respec or a daily reset, and a death (a player who runs back to a corpse or a spirit healer is no creature that runs back to its camp).
	leashNot = regexp.MustCompile(`(?i)\b(?:lockouts?|saved|raid ids?|instance resets?|resets? (?:the )?(?:instance|dungeon)s?|talents?|respec|daily|weekly|server|honou?r|arena|corpses?|ghosts?|graveyards?|spirit healers?|my body|resurrect\w*|releas(?:e|ed|ing) (?:my |the |your )?spirit)\b`)
)

// corpseLootPattern is the words of a question about how long a corpse can be looted or skinned.
const corpseLootPattern = `\bhow long\b[^.?!]{0,25}\b(?:loot|skin\w*)\b[^.?!]{0,25}\b(?:corpse|body|mob|kill)\b|\b(?:loot|skin)\w*\b[^.?!]{0,20}\bcorpse\b[^.?!]{0,30}\b(?:how long|before|expire\w*|decay\w*|disappear\w*)\b|\bcorpses?\b[^.?!]{0,30}\b(?:decay\w*|disappear\w*|despawn\w*|expire\w*)\b`

const (
	fallFact = "Falling, breath and drowning: the game data holds no fall damage rule (no damage by height, no height that deals none or that kills, no effect of a spell or a talent on a fall), no damage from lava, fire or slime, no breath time underwater, " +
		"no fatigue timer or damage and no drowning damage; a class ability row (Slow Fall, Unending Breath, Water Breathing) holds its name and the level it is learned at only, and an item row holds no breath time or fall rule. " +
		"Say so; give no height, damage, percentage or number of seconds from memory; only a guide page that was read may."
	stealthFact = "Stealth and detection: the game data holds no stealth detection range, no stealth level or rank effect, no rule for how a mob's level changes what it notices, no movement speed of a stealthed player and no list of what reveals one; " +
		"a class ability row (Stealth, Vanish, Prowl, Distract) holds its name, rank and the level it is learned at only, and a creature row (npcs) holds a level and a classification, no sight or detection value. " +
		"Say so; give no range in yards, percentage or skill figure from memory; only a guide page that was read may."
	tagFact = "Tagging and loot rights: the game data holds no tag, tap, kill credit or loot rights rule (who may loot or skin a mob that more than one player hit, who gets quest credit, how long a tag holds or a corpse can be looted, what a grey health bar means); " +
		"a loot_sources row holds a creature's drop and its chance, no rule on who may take it. Say so; give no timer, damage share or credit rule from memory; only a guide page that was read may."
	leashFact = "Leashing and evading: the game data holds no leash distance, no aggro or link radius, no chase range, no evade or reset rule and no sight value of a creature; a creature row (npcs) holds a level and a classification, " +
		"and a dungeon row holds its boss list, no encounter rule. Say so; give no distance in yards, timer or radius from memory; only a guide page that was read may."
)

// worldMechanicFacts adds to the limit facts already chosen the lines of the world mechanics a question asks: threat and taunt (the group roles and threat line), falling and breath, stealth, tagging and
// loot rights, and a mob's leash. A stealth question that names no mount drops the riding line its movement speed words would add.
func worldMechanicFacts(text string, out []string) []string {
	add := func(f string) {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	if threatAsked(text) {
		add(rolesFact)
	}
	if tankGearAsked(text) {
		add(tankGearFact)
	}
	if groupFitAsked(text) {
		add(groupFitFact)
	}
	if fallAsk.MatchString(text) && !fallNot.MatchString(text) {
		add(fallFact)
	}
	stealth := stealthAsk.MatchString(text) && !stealthNot.MatchString(text)
	if stealth {
		add(stealthFact)
		out = slices.DeleteFunc(out, func(f string) bool { return f == ridingFact && !ridingAsk.MatchString(text) })
	}
	if tagAsk.MatchString(text) && !tagNot.MatchString(text) {
		add(tagFact)
	}
	if leashAsk.MatchString(text) && !leashNot.MatchString(text) {
		add(leashFact)
	}
	return out
}
