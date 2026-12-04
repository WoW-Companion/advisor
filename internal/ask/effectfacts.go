package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/levelup"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The game data holds a class spell's name, rank and the level it is learned at, and nothing else: no duration, dispel type, crowd control type, school, cooldown, cost or resource rule. A question
// about one of those gets a line that says so, the game's own rule where the rule is the same for every spell (the four dispel types, the schools, which class uses which resource), and what the data
// does hold: which class learns a removal or crowd control spell, and at what level. The model may read a guide page for the rest (see GuideLookup).

// effectSpellName names a buff, a debuff, a damage or healing over time or a crowd control spell of the classes, or a world buff. A duration or a stack count asked of one is a spell effect question.
// The dataset names each of them (class_spells), so the benchmark checks the list against it.
const effectSpellName = `(?:power word: ?(?:fortitude|shield)|prayer of (?:fortitude|spirit|shadow protection)|divine spirit|shadow protection|inner fire|renew|fear ward|power infusion|levitate|shadow word: ?pain|vampiric (?:embrace|touch)|devouring plague|mind flay|mind control|shackle undead|psychic scream|` +
	`arcane (?:intellect|brilliance|power)|dampen magic|amplify magic|mage armor|ice armor|frost armor|mana shield|ice barrier|fire ward|frost ward|ice block|presence of mind|icy ?veins|combustion|polymorph(?:: \w+)?|frost nova|` +
	`mark of the wild|gift of the wild|thorns|omen of clarity|barkskin|innervate|rejuvenation|regrowth|lifebloom|tiger'?s fury|frenzied regeneration|entangling roots|hibernate|faerie fire|moonfire|insect swarm|pounce|bash|rake|rip|` +
	`battle shout|commanding shout|demoralizing shout|intimidating shout|rallying cry|shield wall|last stand|recklessness|retaliation|death wish|berserker rage|bloodrage|sweeping strikes|sunder armor|rend|deep wounds|thunder clap|hamstring|piercing howl|concussion blow|mocking blow|` +
	`evasion|sprint|slice and dice|vanish|expose armor|garrote|rupture|blade flurry|adrenaline rush|cold blood|sap|blind|gouge|cheap shot|kidney shot|` +
	`lightning shield|water shield|earth shield|flame shock|frost shock|earthbind totem|` +
	`(?:greater )?blessing of \w+|divine shield|divine protection|lay on hands|avenging wrath|holy shield|righteous fury|hammer of justice|repentance|turn undead|(?:seal|judgement) of \w+|` +
	`aspect of the \w+|hunter'?s mark|(?:serpent|viper|scorpid) sting|rapid fire|bestial wrath|deterrence|freezing trap|scare beast|scatter shot|concussive shot|wing clip|` +
	`curse of \w+(?: \w+)?|bane of \w+|corruption|immolate|siphon life|fear|howl of terror|death coil|banish|unending breath|demon (?:armor|skin)|soulstone|health funnel|` +
	`rallying cry of the dragonslayer|spirit of zandalar|songflower serenade|warchief'?s blessing|fengus'? ferocity|slip'?kik'?s savvy|mol'?dar'?s moxie|dark fortune|sayge'?s dark fortune|hakkar'?s blood|ony(?:xia)? scale cloak|world buffs?)`

// ccVerb is a word of a crowd control spell or of what it does, ccCreature a creature type or a group of creatures a question puts beside one.
const (
	ccVerb     = `(?:polymorph\w*|sheep\w*|sap\w*|shackl\w*|banish\w*|hibernat\w*|traps?|trapp\w*|freez\w*|fear\w*|scare\w*|turn(?:s|ed|ing)?(?: undead)?|stun\w*|root\w*|sleep\w*|slept|enslav\w*|charm\w*|mind control\w*|seduc\w*|scatter\w*|psychic scream|howl of terror|intimidat\w*)`
	ccCreature = `(?:beasts?|humanoids?|undead|demons?|elementals?|dragon(?:kin|s)?|giants?|mechanicals?|critters?|aberrations?|totems?|bosse?s?|elites?|players?|animals?|mobs?|monsters?|enemies)`
)

// effectWord are the words that name a kind of effect in general: a buff, a debuff, an effect over time, a curse or a crowd control effect.
const effectWord = `(?:buffs?|debuffs?|seals?|stings?|dots?|hots?|damage over time|heal(?:ing)? over time|curses?|bleeds?|stuns?|stunned|fears?|feared|roots?|rooted|polymorph\w*|sheep\w*|silence[sd]?|incapacitat\w+|disorient\w*|world buffs?|crowd control|cc)`

var (
	effectSubjectRE = regexp.MustCompile(`(?i)\b(?:` + effectSpellName + `|` + effectWord + `)\b`)

	// effectDurationAsk is a question about how long an effect lasts, how many stacks it takes, whether it survives death or a log out, how many a character can carry, or what a buff or debuff list holds.
	effectDurationAsk = regexp.MustCompile(`(?i)\bhow (?:long|many (?:seconds|minutes|hours|ticks))\b[^.?!]{0,60}\b(?:last|lasts|lasting|stay|stays|remain|remains|stuns?|roots?|fears?|sheeps?|incapacitat\w+|ticks?|duration)\b|` +
		`\b(?:durations?|lengths?)\b[^.?!]{0,30}\b(?:of|for)\b|\bwhat(?:'s| is) the (?:duration|length)\b|\b(?:expires?|expiry|expiring|wear(?:s)? off|falls? off|fades?|runs? out|time left)\b|` +
		`\b(?:persist\w*|survive\w*|stay|stays|keep|keeps|lose|lost|kept)\b[^.?!]{0,25}\b(?:death|dying|dies|die|log ?out|logging out|loading screen)\b|\b(?:after|through|when i) (?:death|dying|i die|a log ?out|logging out)\b|` +
		`\b(?:two|2|both|more than one|multiple|several)\b[^.?!]{0,25}\b(?:` + effectSpellName + `|` + effectWord + `)\b[^.?!]{0,40}\b(?:on|at|once|same|one|apply|applied|active|together|up)\b|\b(?:overlap\w*|overwrit\w*|overrid\w*|replac\w*|strongest|highest|biggest)\b[^.?!]{0,40}\b(?:buffs?|debuffs?|curses?|seals?|stings?)\b|\b(?:buffs?|debuffs?)\b[^.?!]{0,40}\b(?:overlap\w*|overwrit\w*|overrid\w*|replac\w*|win|wins)\b|` +
		`\bhow many (?:buffs?|debuffs?)\b|\b(?:buffs?|debuffs?) (?:limit|cap|slots?)\b|\bmax(?:imum)? (?:number of )?(?:buffs?|debuffs?)\b|\b(?:stacks?|stacking|stacked)\b|` +
		`\b(?:which|what)\b[^.?!]{0,40}\b(?:buffs?|debuffs?|dots?)\b[^.?!]{0,40}\b(?:can|does|do|should|apply|applies|cast|use|has|have)\b`)

	// effectDispelVerb is a word of dispelling that no spell's name is; effectDispelAsk is any question about what can be removed from a target and by whom.
	dispelMagicSpell = regexp.MustCompile(`(?i)\bdispel magic\b`)
	effectDispelVerb = regexp.MustCompile(`(?i)\b(?:dispel\w*|purg(?:e|es|ed|ing)|cleans(?:e|es|ed|ing)|decurse\w*|depoison\w*|dispel types?)\b`)
	effectDispelAsk  = regexp.MustCompile(`(?i)\b(?:dispel\w*|purg(?:e|es|ed|ing)|cleans(?:e|es|ed|ing)|decurse\w*|depoison\w*)\b|` +
		`\bremov(?:e|es|ed|ing|al)\b[^.?!]{0,30}\b(?:curses?|poisons?|diseases?|magic|buffs?|debuffs?|effects?|polymorph|roots?|stuns?|fears?)\b|\b(?:curses?|poisons?|diseases?|magic effects?|buffs?|debuffs?)\b[^.?!]{0,30}\b(?:be |can be |got |gets )?(?:remov\w+|cur(?:ed|es)|cancel\w+)\b|` +
		`\b(?:what|which)\b[^.?!]{0,20}\b(?:cures?|abolish|removes?)\b[^.?!]{0,20}\b(?:curses?|poisons?|diseases?|magic)\b|\bcancel\w*\b[^.?!]{0,15}\bbuffs?\b|\bbuffs?\b[^.?!]{0,20}\bcancel\w*\b`)

	// effectCCAsk is a question about crowd control: the term, diminishing returns, or one of its effects asked of a target or of a class.
	effectCCWord = regexp.MustCompile(`(?i)\b(?:stuns?|stunned|fears?|feared|roots?|rooted|silence[sd]?|incapacitat\w+|polymorph\w*|sheep\w*|sap|sapped|banish\w*|hibernate|disorient\w*|mind control\w*)\b`)
	// effectCCDurationAsk is a question how long a named crowd control spell holds a target, on a player or a creature: it gets the crowd control line beside the duration line.
	effectCCDurationAsk = regexp.MustCompile(`(?i)\bhow (?:long|many seconds|many minutes)\b[^.?!]{0,50}\b(?:` + ccVerb + `|frost nova|cheap shot|kidney shot|gouge|blind|hammer of justice|repentance|death coil|entangling roots|bash|pounce|psychic scream|concussion blow)\b|\b(?:` + ccVerb + `|frost nova|cheap shot|kidney shot|gouge|blind|hammer of justice|repentance|death coil|entangling roots|bash|pounce|psychic scream|concussion blow)\b[^.?!]{0,40}\b(?:duration|how long|last|lasts)\b`)
	effectCCLearn       = regexp.MustCompile(`(?i)\b(?:levels?|lvl|ranks?|learn\w*|train\w*|teach\w*|unlock\w*)\b`)
	effectCCFrame       = regexp.MustCompile(`(?i)\b(?:share|shared|sharing|immune|immunity|immunities|breaks?|categor\w+|which|what|who|list|classes? (?:have|has|can)|can (?:i|a|an|you|my|we)|do(?:es)? (?:i|a|an|you|my))\b`)
	effectCCNot         = regexp.MustCompile(`(?i)\b(?:enchant\w*|gear|trinkets?|items?|armou?r|resist\w*)\b`) // a stun resistance enchant or an item that frees a player from a fear is no crowd control question
	effectCCExplicit    = regexp.MustCompile(`(?i)\bcrowd[- ]?control\b|\bcc\b|\bhard cc\b`)
	effectCCAsk         = regexp.MustCompile(`(?i)\bhow many times\b[^.?!]{0,40}\b(?:before|until)\b[^.?!]{0,30}\bimmune\b|\bhow many times\b[^.?!]{0,40}\b(?:stunn?ed|feared|rooted|polymorphed|sheeped|sapped|silenced|slept|incapacitated|disoriented|crowd[- ]?controlled|cc'?d)\b|\b(?:stunn?ed|feared|rooted|polymorphed|sapped|silenced|slept|incapacitated|disoriented)\b[^.?!]{0,20}\b(?:in a row|back[- ]to[- ]back|over and over|repeatedly)\b|\b(?:is|are|count as|counts as)\b[^.?!]{0,35}\b(?:a|an)\b (?:fear|stun|root|sleep|silence|incapacitate|disorient|polymorph|crowd[- ]?control)\b|\bcrowd[- ]?control\b|\bcc\b|\bdiminish\w*|\bdrs?\b|\bcc[- ]?(?:chain\w*|break\w*)\b|\bhard cc\b`)

	// effectCCTypeAsk is a question about which creatures a crowd control spell works on: a spell and a creature type in one question ("can I shackle an undead", "does Hibernate work on dragons"), the
	// types a spell takes ("what can be put to sleep") or what a named spell targets ("what does Scare Beast work on").
	effectCCTypeAsk = regexp.MustCompile(`(?i)\b(?:can|could|does|do|will|would|is|are|which|what)\b[^.?!]{0,40}\b` + ccVerb + `\b[^.?!]{0,30}\b` + ccCreature + `\b|\b` + ccCreature + `\b[^.?!]{0,30}\b(?:can|could|be|are|is|immune|work|works)\b[^.?!]{0,25}\b` + ccVerb + `\b|` +
		`\b(?:which|what)\b[^.?!]{0,30}\b(?:creatures?|types?|mobs?|enemies|monsters?|targets?)\b[^.?!]{0,30}\b(?:can|could|be|are|is|put|work|works)\b[^.?!]{0,20}\b` + ccVerb + `\b|` +
		`\b` + ccVerb + `\b[^.?!]{0,30}\b(?:work|works|affect|affects|target|targets|hit|hits|take|takes)\b[^.?!]{0,10}\b(?:on|against|which|what|creatures?|types?)\b|\bwhat\b[^.?!]{0,10}\b(?:does|do|can)\b[^.?!]{0,8}\b` + ccVerb + `\b[^.?!]{0,10}\b(?:work|affect|target|hit)\b|` +
		`\b(?:put|puts|putting) (?:\w+ ){0,3}to sleep\b|\bcrowd[- ]?control(?:led)?\b[^.?!]{0,20}\b` + ccCreature + `\b`)

	// effectInterruptNot is a question that uses an interrupt word for something that is no spell cast: a download, a connection, a loading screen or an addon.
	effectInterruptNot = regexp.MustCompile(`(?i)\b(?:download\w*|connection|disconnect\w*|updates?|install\w*|loading|addons?|servers?|log ?in|login|queue|chat|voice|sleep|afk)\b`)

	// effectInterruptAsk is a question about interrupting a cast or silencing a caster: the word, a spell that does it asked what it does, or who can stop a cast.
	effectInterruptAsk = regexp.MustCompile(`(?i)\binterrupt\w*\b|\bsilenc\w+\b|\bkick(?:s|ed|ing)?\b[^.?!]{0,30}\b(?:casts?|casters?|casting|spells?|healers?|heals?)\b|\b(?:stop|prevent|counter|lock|locks|locking|cancel)\w*\b[^.?!]{0,20}\b(?:cast|casts|casting|spell|spells|heal|heals|healing)\b|` +
		`\b(?:pummel|shield bash|counterspell|earth shock|spell lock|feral charge)\b[^.?!]{0,40}\b(?:interrupt\w*|silenc\w*|lock\w*|stop\w*|work|works|affect\w*|casts?)\b|\b(?:what|how)\b[^.?!]{0,15}\b(?:does|do)\b[^.?!]{0,5}\b(?:pummel|shield bash|counterspell|earth shock|spell lock|kick)\b[^.?!]{0,10}\b(?:do|does|work|work for)\b`)

	// effectSchoolAsk is a question about spell schools or what a school is for a spell.
	effectSchoolAsk = regexp.MustCompile(`(?i)\bspell schools?\b|\bschools? of magic\b|\bmagic schools?\b|\b(?:what|which) school\b|\bschool (?:is|does|of)\b|\bwhich (?:schools?|damage types?)\b|\bdamage (?:school|type)s?\b|` +
		`\b(?:is|are)\b[^.?!]{0,40}\b(?:a |an )?(?:fire|frost|nature|shadow|arcane|holy|physical) (?:spell|damage|school)\b|\b(?:fire|frost|nature|shadow|arcane|holy|physical) (?:spell|school)s?\b|` +
		`\b(?:holy|physical|arcane) resist\w*|\bresist\w* (?:school|schools|types?)\b|\bschool lock(?:out)?\b|\bwhich (?:spells|abilities)\b[^.?!]{0,20}\b(?:fire|frost|nature|shadow|arcane|holy|physical)\b`)

	// effectCooldownAsk is a question about an ability's cooldown, the global cooldown, a cast time or what a spell costs in mana, rage, energy or focus.
	effectCooldownAsk = regexp.MustCompile(`(?i)\bcool ?downs?\b|\bglobal cd\b|\bgcd\b|\bcast times?\b|\bcasting times?\b|\binstant cast\b|\b(?:mana|rage|energy|focus) costs?\b|\bcosts? (?:how much |any )?(?:mana|rage|energy|focus)\b|` +
		`\bhow much (?:mana|rage|energy|focus)\b[^.?!]{0,30}\b(?:cost|costs|use|uses|take|takes|need|needs)\b|\bhow (?:often|soon)\b[^.?!]{0,30}\b(?:cast|use|activate)\b|\b(?:spell|ability) (?:range|radius)\b`)

	// effectResourceAsk is a question about how mana, rage, energy, focus or combo points work, which resource a class uses, or how fast mana comes back.
	effectResourceAsk = regexp.MustCompile(`(?i)\b(?:rage|energy|combo points?)\b[^.?!]{0,40}\b(?:work|works|generat\w+|gain\w*|build\w*|los[et]\w*|decay\w*|regen\w*|max\w*|cap|capped|rate|per|tick\w*|resets?|runs? out|bar|resource|from|how)\b|` +
		`\b(?:work|works|generat\w+|gain|build|lose|decay|regen\w*|max\w*|cap)\b[^.?!]{0,30}\b(?:rage|energy|combo points?)\b|\b(?:mana|energy|rage|focus) (?:regen\w*|regeneration|pool|resource|bar)\b|\b(?:five|5)[- ]?second rule\b|\bfsr\b|\bmp5\b|\bmana regen\w*|` +
		`\b(?:what|which) (?:resource|power)s?\b|\b(?:class|my|your|the) resources?\b|\b(?:resource|power type)\b[^.?!]{0,30}\b(?:use|uses|have|has|need|needs|is)\b|\bspirit\b[^.?!]{0,20}\bmana\b|\bhow much mana\b[^.?!]{0,25}\b(?:have|has|get|gets|start|pool|at (?:level )?\d+)\b|\b(?:pet|hunter) focus\b|\bfocus\b[^.?!]{0,20}\b(?:pet|hunter)\b`)

	// effectLeave are the questions whose own line says the data holds none of the effect: a stance or aura, a potion, a totem, a minion or pet spell, a poison, a crafting cooldown, the hearthstone, a consumable.
	effectLeave = []*regexp.Regexp{trinketUseAsk, trackingAsk, moveSpeedAsk, potionAsk, reagentAsk, petSpellEffectAsk, craftCooldownAsk, poisonAsk, hearthstoneAsk, consumableWord}

	// warchiefBlessing is the world buff of Orgrimmar, a blessing no paladin casts and a warchief no faction leader question asks about.
	warchiefBlessing = regexp.MustCompile(`(?i)\bwarchief'?s blessing\b`)

	effectTypeWord = regexp.MustCompile(`(?i)\b(?:magic|curse|poison|disease)\b`)

	// effectTypeAsk is a question whether a named effect is of a kind: a buff or a debuff, or one of the dispel types.
	effectTypeAsk = regexp.MustCompile(`(?i)\b(?:is|are|does)\b[^.?!]{0,40}\b(?:a |an )?(?:magic|curse|poison|disease|bleed|physical)(?: effects?| debuffs?| buffs?| type)?\s*[?.!]*\s*$|\b(?:is|are)\b[^.?!]{0,40}\ba (?:buff|debuff|dot|hot)\b|\b(?:dispel|debuff|effect) types?\b`)
)

// effectKind is one kind of spell effect question and the line it gets.
type effectKind int

const (
	effectDuration effectKind = iota
	effectDispel
	effectCrowdControl
	effectSchool
	effectCooldown
	effectResource
	effectInterrupt
)

// effectKinds are the kinds of spell effect question the text asks, in a fixed order.
func effectKinds(text string) []effectKind {
	text = currentText(text)
	var out []effectKind
	leave, leaveType := false, false // leaveType: a leave other than a pet spell, which a hunter's Scare Beast is as well as a crowd control spell
	for _, re := range effectLeave {
		if re.MatchString(text) {
			leave = true
			leaveType = leaveType || re != petSpellEffectAsk
		}
	}
	level := spellLevelAsk.MatchString(text) || classQuestAsk.MatchString(text)
	stance := stanceRuleAsk.MatchString(warchiefBlessing.ReplaceAllString(text, " ")) // the stance line says the data holds no duration or cost of a stance, aura, blessing or form
	if !leave && !stance && (effectDurationAsk.MatchString(text) && effectSubjectRE.MatchString(text) || effectTypeAsk.MatchString(text) && !effectDispelAsk.MatchString(text) && !effectDispelType(text)) {
		out = append(out, effectDuration)
	}
	if (effectDispelAsk.MatchString(text) || effectDispelType(text)) && !(level && !effectDispelVerb.MatchString(dispelMagicSpell.ReplaceAllString(text, " "))) {
		out = append(out, effectDispel)
	}
	if (effectCCAsk.MatchString(text) || effectCCWord.MatchString(text) && effectCCFrame.MatchString(text) && !level && !leave && !effectCCNot.MatchString(text) || effectCCTypeAsk.MatchString(text) && !level && !leaveType && !effectCCNot.MatchString(text) || effectCCDurationAsk.MatchString(text) && !effectCCLearn.MatchString(text) && !leave && !effectCCNot.MatchString(text)) && !(mitigationAsked(text) && !effectCCExplicit.MatchString(text)) { // dodging while stunned, or diminishing returns on dodge, is the mitigation line's
		out = append(out, effectCrowdControl)
	}
	if effectInterruptAsk.MatchString(text) && !effectInterruptNot.MatchString(text) && !level {
		out = append(out, effectInterrupt)
	}
	if effectSchoolAsk.MatchString(text) && !(ResistanceGearAsked(text) && !strings.Contains(strings.ToLower(text), "school")) {
		out = append(out, effectSchool)
	}
	if !leave && !stance && effectCooldownAsk.MatchString(text) {
		out = append(out, effectCooldown)
	}
	if !leave && (effectResourceAsk.MatchString(text) || classResourceWordAsk.MatchString(text)) {
		out = append(out, effectResource)
	}
	return out
}

// effectDispelType is a question whether a named effect is a Magic, Curse, Disease or Poison effect.
func effectDispelType(text string) bool {
	return effectTypeAsk.MatchString(text) && effectTypeWord.MatchString(text)
}

// effectGuideAsk is true for a spell effect question: the data cannot answer it, so the model may read a guide page.
func effectGuideAsk(text string) bool { return len(effectKinds(text)) > 0 }

const (
	effectNone = "(class_spells has a spell's name, rank and the level it is learned at, and nothing else)"

	effectDurationFact = "Buff and debuff durations: the game data holds no duration, tick count, stack limit, refresh rule or expiry for any buff, debuff, curse, damage or healing over time or crowd control effect, " +
		"no rule for whether a buff survives death or a log out and no limit on how many buffs or debuffs a character or target can carry " + effectNone + ". " +
		"Say so; give no duration, stack count or limit from memory. What the data does hold is the level each spell is learned at."

	effectDispelHead = "Dispels: the game data holds no dispel type for any buff, debuff or crowd control effect, so it cannot say whether a named effect (a curse, a poison, a disease, Polymorph, Fear) can be removed or what type it is " + effectNone + ". " +
		"Say so; call no effect dispellable or not from memory. The game has four types an ability can remove: Magic, Curse, Disease and Poison."

	effectCCHead = "Crowd control and diminishing returns: the game data holds no crowd control type (stun, fear, root, sleep, incapacitate or silence) for any spell, no duration, no diminishing returns category or reset time, " +
		"no rule for which creatures are immune and no rule for which effects break on damage " + effectNone + ". Say so; put no spell in a category, and give no duration or immunity from memory."

	effectInterruptHead = "Interrupts and silences: the game data holds no interrupt or silence flag for any spell, no lockout or silence length, no list of which casts can be interrupted, no rule for which boss or creature is immune to one " + effectNone + ". " +
		"Say so; call no spell an interrupt from memory beyond the list below, and give no lockout length, cooldown or immunity from memory."

	effectCCTypeFact = " The data holds no rule for which creature type a spell works on: an npcs row may hold a bare creature type id (empty on many rows) with no name for the id, and no spell is linked to a type. " +
		"Say so; name no creature type a spell works or fails on from memory, and no immune boss; only a guide page that was read may."

	effectSchoolFact = "Spell schools and resistances: the game data holds no school, resistance, immunity or damage type for any spell " + effectNone + ". Say so; name no spell's school from memory. " +
		"The game's own rule: Classic has seven schools (Physical, Holy, Fire, Nature, Frost, Shadow and Arcane), and a resistance stat covers only the five magic schools Fire, Nature, Frost, Shadow and Arcane " +
		"(armor reduces Physical damage, and there is no Holy resistance)."

	effectCooldownFact = "Spell cooldowns, costs and cast times: the game data holds no cooldown, global cooldown, cast time, range, or mana, rage, energy or focus cost for any spell or ability, and no talent or gear change to any of them " + effectNone + ". " +
		"Say so; give no cooldown, cost or cast time from memory. What the data does hold is the level each rank is learned at."

	effectResourceFact = "Class resources: the game data holds no resource type, maximum, regeneration, generation or decay rule for mana, rage, energy, focus or combo points " + effectNone + ". Say so; give no maximum, rate, decay or timing figure from memory. " +
		"The game's own rule of who uses what: warriors use rage, rogues use energy, druids use mana and change to rage in bear form and to energy in cat form, hunters, mages, paladins, priests, shamans and warlocks use mana, a hunter's pet uses focus, " +
		"and rogues and druids in cat form also build combo points on a target."
)

// effectResource is the resource a class uses, by lower-case class name.
var classResource = map[string]string{"warrior": "rage", "rogue": "energy", "druid": "mana (rage in bear form, energy in cat form)", "paladin": "mana", "hunter": "mana (its pet uses focus)",
	"priest": "mana", "shaman": "mana", "mage": "mana", "warlock": "mana"}

// effectDispelSpells are the removal spells of the classes and what each removes, in the order they are listed.
var effectDispelSpells = []struct{ name, removes string }{
	{"dispel magic", "Magic"}, {"cure disease", "Disease"}, {"abolish disease", "Disease"}, {"purify", "Poison and Disease"}, {"cleanse", "Magic, Poison and Disease"},
	{"remove curse", "Curse"}, {"remove lesser curse", "Curse"}, {"cure poison", "Poison"}, {"abolish poison", "Poison"}, {"purge", "Magic, from an enemy"},
	{"disease cleansing totem", "Disease"}, {"poison cleansing totem", "Poison"},
}

// effectCCSpells are the crowd control spells of the classes, in the order they are listed.
var effectCCSpells = []string{"polymorph", "frost nova", "sap", "blind", "gouge", "cheap shot", "kidney shot", "fear", "howl of terror", "death coil", "banish", "psychic scream", "mind control", "shackle undead",
	"entangling roots", "hibernate", "bash", "pounce", "hammer of justice", "repentance", "turn undead", "freezing trap", "scare beast", "scatter shot", "intimidating shout", "concussion blow"}

// effectInterruptSpells are the spells of the classes that interrupt a cast, in the order they are listed: a warrior's Pummel and Shield Bash, a rogue's Kick, a mage's Counterspell and a shaman's Earth Shock. A pet's
// spell, a talent and a rune are not class spells the data lists, so a class without one here may still have a way to interrupt.
var effectInterruptSpells = []string{"pummel", "shield bash", "kick", "counterspell", "earth shock"}

// effectClasses are the classes a spell effect question is about: the ones it names, else the character's own class for a question about "my" or "I", else all nine.
func effectClasses(c character.Character, text string) []string {
	if cl := classesNamed(text); len(cl) > 0 {
		return cl
	}
	if c.Class != "" && personalAsk.MatchString(text) {
		return []string{strings.ToLower(c.Class)}
	}
	return classOrder
}

var personalAsk = regexp.MustCompile(`(?i)\b(?:i|my|me|mine|myself|i'm|i've|i'd)\b`)

// effectSpellLines is "class: Spell (level N, what it removes)" for each spell of names the classes list in class_spells; "" when none lists one.
func effectSpellLines(ds store.DataStore, classes []string, names []string, note map[string]string) string {
	known := levelup.SpellClasses(ds)
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	var parts []string
	for _, cl := range classes {
		has := false
		for _, n := range names {
			has = has || hasClass(known[n], cl)
		}
		if !has {
			continue
		}
		level := map[string]int{}
		for _, a := range levelup.Abilities(ds, cl, want) {
			if len(a.Ranks) > 0 {
				level[strings.ToLower(a.Name)] = a.Ranks[0].Level
			}
		}
		var s []string
		for _, n := range names {
			lv, ok := level[n]
			if !ok {
				continue
			}
			item := fmt.Sprintf("%s (level %d", titleSpell(n), lv)
			if note[n] != "" {
				item += ", removes " + note[n]
			}
			s = append(s, item+")")
		}
		if len(s) > 0 {
			parts = append(parts, cl+": "+strings.Join(s, ", "))
		}
	}
	return strings.Join(parts, "; ")
}

// EffectFacts is the facts for a question about how long a buff or debuff lasts, what can be dispelled and by whom, crowd control and its diminishing returns, a spell's school, a cooldown or cost, or how a
// class resource works: the line that says the data holds none of it, the game's own rule where one is the same for every spell, and (with a dataset) which class learns a removal or crowd control spell and at what
// level. "" for any other question.
func EffectFacts(c character.Character, ds store.DataStore, text string) string {
	kinds := effectKinds(text)
	if len(kinds) == 0 {
		return ""
	}
	text = currentText(text)
	var out []string
	for _, k := range kinds {
		switch k {
		case effectDuration:
			out = append(out, effectDurationFact)
		case effectDispel:
			l := effectDispelHead
			if ds != nil {
				var names []string
				note := map[string]string{}
				for _, d := range effectDispelSpells {
					names = append(names, d.name)
					note[d.name] = d.removes
				}
				if s := effectSpellLines(ds, effectClasses(c, text), names, note); s != "" {
					l += " What the data does hold is which class learns a removal spell and at what level, with what the spell removes by its name: " + s + "."
				}
			}
			out = append(out, l)
		case effectCrowdControl:
			l := effectCCHead
			if ds != nil {
				if s := effectSpellLines(ds, effectClasses(c, text), effectCCSpells, nil); s != "" {
					l += " What the data does hold is which class learns a crowd control spell and at what level: " + s + ". A spell a talent point buys is not in that list."
				}
			}
			if effectCCTypeAsk.MatchString(text) {
				l += effectCCTypeFact
			}
			out = append(out, l)
		case effectInterrupt:
			l := effectInterruptHead
			if ds != nil {
				classes := effectClasses(c, text)
				if s := effectSpellLines(ds, classes, effectInterruptSpells, nil); s != "" {
					l += " What the data does hold is which class learns a spell named for an interrupt and at what level: " + s + "."
				}
				if len(classes) < len(classOrder) {
					var none []string
					for _, cl := range classes {
						if effectSpellLines(ds, []string{cl}, effectInterruptSpells, nil) == "" {
							none = append(none, cl)
						}
					}
					if len(none) > 0 {
						l += " It lists no spell named for an interrupt for: " + strings.Join(none, ", ") + ". A pet's spell, a talent or a rune is not in that list, so say that the data does not show how that class interrupts and a guide page may."
					}
				}
			}
			out = append(out, l)
		case effectSchool:
			out = append(out, effectSchoolFact)
		case effectCooldown:
			out = append(out, effectCooldownFact)
		case effectResource:
			l := effectResourceFact
			if cl := classesNamed(text); len(cl) > 0 || c.Class != "" && personalAsk.MatchString(text) {
				if len(cl) == 0 {
					cl = []string{strings.ToLower(c.Class)}
				}
				var s []string
				for _, k := range cl {
					s = append(s, k+": "+classResource[k])
				}
				l += " For the class asked about: " + strings.Join(s, "; ") + "."
			}
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}
