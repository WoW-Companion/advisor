package ask

import "regexp"

// soulstoneAskSrc is the part of reagentAsk for a warlock's stones and Drain Soul: how long a Soulstone lasts, how it is used, a stone's cooldown or charges, and what Drain Soul gives. The data holds the stones as
// item rows (binding, no size or duration) and Drain Soul as a name, a rank and a level, so a question on one gets the soul shard line, not a buff duration.
const soulstoneAskSrc = `\b(?:soulstones?|healthstones?|spellstones?|firestones?)\b[^.?!]{0,60}\b(?:last\w*|duration|how long|expire\w*|cooldowns?|charges?|work\w*|used?|using|combat|trad\w+|resurrect\w*|on (?:a|my|an|another|the)\b|sizes?|stack\w*)\b|` +
	`\b(?:how long|duration|cooldown|how do i use|how to use)\b[^.?!]{0,30}\b(?:soulstones?|healthstones?|spellstones?|firestones?)\b|` +
	`\b(?:my|extra|spare|more|delete|destroy|lose|carry|farm\w*|buy|full) (?:warlock )?shards?\b|\bshards? (?:cap|limit|bag|pouch|count)\b|` +
	`\bdrain soul\b[^.?!]{0,40}\b(?:give\w*|get\w*|gain\w*|shards?|proc\w*|work\w*|does)\b|\b(?:what|how)\b (?:does|do|is)\b[^.?!]{0,20}\bdrain soul\b`

// classResourceWordAsk is a question about a class resource the effect line's own wording misses: how many combo points a rogue or a cat druid can hold, what one does, which moves spend them, whether they stay
// when the target changes or dies; what rage or energy is, how much a class starts with, whether it holds out of combat or comes back faster; what Bloodrage, Berserker Rage or Adrenaline Rush give.
var classResourceWordAsk = regexp.MustCompile(`(?i)\bcombo[- ]?points?\b|\bfinish(?:ing moves?|ers?)\b|\bwhat(?:'s| is| are)\b[^.?!]{0,10}\b(?:rage|energy)\b|` +
	`\b(?:rage|energy)\b[^.?!]{0,40}\b(?:combat (?:ends?|stops?)|(?:out of|leav\w+|after) combat|fast(?:er)?|quick(?:er)?|slow(?:er)?|regain\w*|restor\w*|refill\w*|refund\w*|talents?|potions?|buffs?|go(?:es)? (?:away|down|up)|empt\w+|full|start\w*|begin\w*|zero|kept|keep|stay\w*|hold\w*)\b|` +
	`\b(?:regain\w*|restor\w*|refill\w*|generat\w*|get|got|have|has|start\w* with)\b[^.?!]{0,25}\b(?:rage|energy)\b|\b(?:out of|no|low|not enough|run(?:ning)? (?:out|low)(?: of)?|enough|more|less|extra)\s+(?:rage|energy)\b|` +
	`\b(?:bloodrage|berserker rage|adrenaline rush|cold blood|blade flurry)\b[^.?!]{0,40}\b(?:work\w*|give\w*|gain\w*|generat\w*|restor\w*|rage|energy|combo)\b|\b(?:how|what) (?:does|do|is)\b[^.?!]{0,10}\b(?:bloodrage|berserker rage|adrenaline rush|cold blood)\b`)

// imbueSpell is a shaman's weapon imbue by name; a totem of the same name is a totem, and cut from the question first.
const imbueSpell = `(?:rockbiter|flametongue|frostbrand|windfury) weapon`

var imbueTotem = regexp.MustCompile(`(?i)\b(?:rockbiter|flametongue|frostbrand|windfury|grace of air|searing|magma|fire nova) totems?\b`)

// imbueAsk is a question about a shaman's weapon enchant, or imbue: Rockbiter, Flametongue, Frostbrand or Windfury Weapon, what one does, how long it lasts, which weapon takes it, whether it stacks with a poison or an oil, which is best.
// A question for the level of one is the spell level line's, and the word "enchant" alone is the Enchanting line's.
var imbueAsk = regexp.MustCompile(`(?i)\bimbues?\b|\bimbued\b|\bshaman'?s? (?:weapon )?(?:enchant\w*|buffs?|imbues?)\b|\bshaman weapon (?:enchant\w*|buffs?|spells?)\b|\bweapon (?:enchant\w*|buffs?)\b[^.?!]{0,40}\bshamans?\b|` +
	`\b` + imbueSpell + `\b[^.?!]{0,50}\b(?:effects?|does|do|work\w*|last\w*|duration|how long|proc\w*|chance|slow\w*|damage|stack\w*|scal\w*|off-?hand|main-?hand|two-?hand\w*|2h|1h|one-?hand\w*|dagger|poisons?|oils?|stones?|mana|costs?|charges?|best|better|worse|should|vs\.?|versus|or|extra attacks?|attack power|spell power|buffs?|log\w*|persist\w*|death|both|dual|tank\w*|give\w*|bonus\w*|threat|worth)\b|` +
	`\b(?:effects?|duration|how long|proc\w*|chance|best|better|should|vs\.?|versus|what (?:is|does|do)|what's|how (?:does|do)|weapons?|used? on)\b[^.?!]{0,30}\b` + imbueSpell + `\b`)

// imbueFact says the data holds no effect of a shaman's weapon imbue.
const imbueFact = "Shaman weapon imbues: the game data holds no effect, duration, charge, proc chance or mana cost for Rockbiter, Flametongue, Frostbrand or Windfury Weapon (class_spells has each one's name, rank and the level it is learned at, and nothing else), " +
	"no rule on which weapon takes one (one-handed, two-handed, main hand or off hand) or on whether it stays through a log out or death, and no rule on whether one stacks with a poison, an oil or a sharpening stone or replaces another imbue; " +
	"no Enchanting recipe or item row stands for an imbue (an imbue is a shaman spell, not an Enchanting formula). Say so; give no damage, slow, extra attack, duration or cooldown from memory; only a guide page that was read may. " +
	"What the data does hold is the level each rank of each imbue is learned at."
