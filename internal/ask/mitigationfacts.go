package ask

import "regexp"

// mitigationAsk is a question about how a hit is turned aside or reduced, or how often a strike is critical: armor's damage reduction (its formula, its cap, what lowers it), the dodge, parry and block
// chances and which classes have them, block value, glancing and crushing blows, the attack table, the chance to be hit, missed or crit by a target of another level, defense skill's effect, how a
// resistance reduces damage, and the crit chance (base, per point of agility or intellect, suppression against higher level targets). The hit and expertise caps, the miss chance a hit rating covers, the
// crit and defense caps and a stat priority are the combat rating line's.
var mitigationAsk = regexp.MustCompile(`(?i)\barmou?r\b[^.?!]{0,30}\b(?:mitigat\w*|damage reduction|reduc\w+\b[^.?!]{0,15}\bdamage|reduces? (?:the )?hits?|formula|cap|capped|percent\w*|effective|ignor\w*|penetrat\w*|works?|matters?|helps?)\b|` +
	`\b(?:armou?r (?:reduction|penetration|pen|mitigation)|(?:reduces?|lowers?|shred\w*|strips?|removes?) (?:the |a |your |its )?(?:target'?s |enemy'?s |boss'?s )?armou?r)\b|` +
	`\b(?:mitigation|damage reduction|reduces? (?:physical )?damage taken)\b|\b(?:dodg(?:e|es|ed|ing)|parr(?:y|ies|ied|ying)|riposte)\b|` +
	`\bblock (?:chance|value|rating|amount|percent\w*|%)\b|\b(?:chance|odds) to block\b|\bblock(?:ing)? (?:work|works|damage)\b|\bhow (?:does|do) (?:block|blocking)\b|\b(?:can|could|do|does|which|what)\b[^.?!]{0,25}\b(?:block|blocks|blocking)\b\s*[?.!]*\s*$|\bclasses?\b[^.?!]{0,25}\b(?:can|could)\b[^.?!]{0,15}\bblock\b|\bblocked (?:hits?|attacks?|damage)\b|` +
	`\bglancing\b|\bcrushing\b|\bcrushed\b|\b(?:attack|combat) table\b|\bavoidance (?:chance|cap|stats?|rating|percent\w*)\b|` +
	`\bchance (?:to be|of being) (?:hit|missed|crit\w*|crushed|parried|dodged|blocked|avoided)\b|\bchance (?:for|that) (?:an? |the )?(?:boss|mob|enemy|monster|creature|attacker)\b[^.?!]{0,20}\b(?:miss\w*|hit\w*|crit\w*)\b|` +
	`\bdefen[cs]e\b[^.?!]{0,25}\b(?:reduc\w+|chance|each point|per point|give|gives|help|helps|do|does|matters?)\b|\bdefen[cs]e skill\b[^.?!]{0,25}\b(?:hit|miss\w*|crit\w*|crush\w*)\b|` +
	`\bresist\w*\b[^.?!]{0,25}\b(?:reduc\w+|mitigat\w*|cap|capped|formula|percent\w*|partial\w*|average|chance)\b|\bpartial resist\w*|` +
	`\bcrit suppression\b|\bsuppress\w*\b[^.?!]{0,25}\bcrit\w*|\bcrit\w*\b[^.?!]{0,25}\bsuppress\w*|\bbase crit\b|\bcrit(?:ical)?(?: strike)?(?: chance| rate| percentage| percent| %)|\bchance to (?:crit|crit(?:ically)? (?:hit|strike))\b|\bhow much (?:spell |melee |ranged )?crit\b|` +
	`\b(?:agility|intellect|agi|int)\b[^.?!]{0,25}\bcrit\w*\b|\bcrit\w*\b[^.?!]{0,25}\b(?:per point|per agility|per intellect|from (?:agility|intellect|agi|int)|(?:for|from) each|every)\b|\b(?:spell|melee|ranged) crit\b|\bcan (?:a |the |my )?(?:boss|bosses|mobs?)\b[^.?!]{0,10}\bcrit\w*`)

// mitigationNot are the words that make a mitigation word something else: an armor type or kit (armor class and kit lines), a mage's Ice Block, Shield Block or Holy Shield as an ability, an item, gem,
// enchant or talent that gives crit (the item rows answer which), or a boss mechanic that is dodged by moving.
var mitigationNot = regexp.MustCompile(`(?i)\bice block\b|\bshield block\b|\barmou?r (?:types?|kits?|class|proficienc\w+|skill|set|sets|slots?|vendor)\b|\b(?:cloth|leather|mail|plate)\b|\bdodge (?:the|a|an|it|that|this|fire|mechanic|ball)\b|\bparry (?:hotel|gear)\b`)

// mitigationCritGear marks a crit question that asks for gear, a gem, an enchant, a talent or an item: those are answered from the item and talent rows, not a crit chance.
var mitigationCritGear = regexp.MustCompile(`(?i)\b(?:gear|items?|enchants?|enchanting|gems?|pieces?|rings?|trinkets?|necklaces?|weapons?|talents?|spec|best|bis|upgrades?|sets?|which|reduces?|increases?)\b`)

// mitigationItem marks a question that asks for gear, an enchant or a gem; with none of mitigationFigure beside it, it asks which item gives dodge, parry or block, which the item rows answer.
var mitigationItem = regexp.MustCompile(`(?i)\b(?:gear|items?|pieces?|enchants?|enchanting|gems?|bis|best)\b`)

// mitigationFigure marks a question after a figure or a rule: a chance, a formula, a cap, how a thing works or what it reduces.
var mitigationFigure = regexp.MustCompile(`(?i)\b(?:chance|formula|cap|capped|how (?:much|does|do)|works?|reduc\w+|mitigat\w*|glancing|crushing|table|suppress\w*|percent\w*|each|per point)\b|%`)

// mitigationCrit is a crit question: its words, and the gear words that make it a question about an item.
var mitigationCrit = regexp.MustCompile(`(?i)\bcrit(?:ical)?(?: strike)?(?: chance| rate| percentage| percent| %)|\bbase crit\b|\bchance to crit|\bhow much (?:spell |melee |ranged )?crit\b`)

// mitigationFact says the data holds no mitigation, avoidance or crit chance rule, and gives the one rule the game has for every attacker.
const mitigationFact = "Mitigation and avoidance: the game data holds no armor to damage reduction formula or table by level, no dodge, parry or block chance (base, by class, by agility or by defense), no block value, no glancing or crushing blow rule, " +
	"no attack table, no chance for a target to hit, miss, crit or crush by level difference, no base crit chance, no crit per point of agility or intellect and no crit suppression against higher level targets, " +
	"no rule for how a resistance reduces damage, no list of which classes can dodge, parry or block and no diminishing returns on any avoidance stat. What it does hold is the armor value an item carries and the Defense, Dodge, Parry, Block and Crit amounts of its stats (items), " +
	"and the level a class learns an ability like Shield Block (class_spells; it has no Parry, Dodge or Block passive row). Say so; give no percentage, formula, cap or class list from memory; only a guide page that was read may. " +
	"The game's own rule: armor reduces Physical damage only and never spell damage, and the damage armor takes off is capped at 75%."

// mitigationAsked is true for a question that gets the mitigation line: a mitigation word with no armor type, kit, ability or boss mechanic beside it, a crit chance with no gear asked for, and no gear
// question for a resistance.
func mitigationAsked(text string) bool {
	if !mitigationAsk.MatchString(text) || mitigationNot.MatchString(text) || ResistanceGearAsked(text) || resistRuleAsked(text) {
		return false
	}
	if mitigationItem.MatchString(text) && !mitigationFigure.MatchString(text) {
		return false // which item gives dodge, parry or block is the item rows' question
	}
	if mitigationCrit.MatchString(text) && mitigationCritGear.MatchString(text) && !mitigationAsk.MatchString(mitigationCrit.ReplaceAllString(text, " ")) {
		return false // which gear, gem or talent gives crit is the item rows' question
	}
	return true
}
