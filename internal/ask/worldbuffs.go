package ask

import "regexp"

// The game data holds no spell or aura row for a world buff: not Rallying Cry of the Dragonslayer, Spirit of Zandalar, Warchief's Blessing, Songflower Serenade, the Dire Maul tribute buffs or the
// Darkmoon Faire's Sayge buff, and so no effect, duration, source, level or faction limit for one. What class_spells holds under those names' words is a warrior's rune ability Rallying Cry and a druid's
// Maul, which are no world buff, so a question about a world buff must neither read as a class spell level question nor go unanswered. The model may read a guide page for the rest.

// worldBuffName names a world buff, a place or turn-in that gives one, or the word for them: the names are the game's, the nicknames the ones players use. A bare "Rallying Cry" is the warrior's ability and a
// bare "Darkmoon Faire" is the event, so neither is here.
const worldBuffName = `(?:rallying cry of the dragon ?slayer|dragon ?slayer(?:'s)? (?:buff|rallying cry)|spirit of zandalar|zandalar(?:ian)? (?:buff|blessing)|heart of hakkar|(?:zg|zul'?gurub) buff|warchief'?s blessing|` +
	`songflowers?(?: serenade)?|fengus'?(?: ferocity)?|slip'?kik'?s(?: savvy)?|mol'?dar'?s(?: moxie)?|sayge(?:'s)?(?: dark fortune)?|dark fortune|` +
	`(?:dire maul|dm|gordok) (?:tribute )?buffs?|(?:dire maul|dm|gordok) tribute|world buffs?|(?:darkmoon|dmf)(?: faire)? (?:buffs?|cards?|fortunes?)|` +
	`(?:ony(?:xia)?|nef(?:arian)?)'?s? (?:head )?buffs?|head of (?:onyxia|nefarian)|(?:onyxia|nefarian)'?s head)`

// worldBuffAsk is a question that names a world buff.
var worldBuffAsk = regexp.MustCompile(`(?i)\b` + worldBuffName + `(?:\b|$)`)

// worldBuffCorpseAsk is a graveyard, corpse or spirit healer word: a death question that asks about one is the death line's even when a world buff is named.
var worldBuffCorpseAsk = regexp.MustCompile(`(?i)\b(?:graveyards?|corpses?|spirit healers?|resurrect\w*|res|rez|release|ghost|durability|repair\w*|soulstones?)\b`)

// worldBuffAsked is true for a question about a world buff; a world buff's death rule is no resurrection or graveyard question.
func worldBuffAsked(text string) bool { return worldBuffAsk.MatchString(currentText(text)) }

// worldBuffText is the question with every world buff cut out of it, for the lines whose own words a buff's name holds (the Maul of "Dire Maul buff", the Rallying Cry of the warrior).
func worldBuffText(text string) string { return worldBuffAsk.ReplaceAllString(text, " world-buff ") }

// worldBuffFact says what the data holds of a world buff, which is none of what a player asks.
const worldBuffFact = "World buffs: the game data holds no spell or aura row for a world buff (Rallying Cry of the Dragonslayer, Spirit of Zandalar, Warchief's Blessing, Songflower Serenade, the Dire Maul tribute buffs " +
	"Fengus' Ferocity, Slip'kik's Savvy and Mol'dar's Moxie, the Darkmoon Faire's Sayge's Dark Fortune), so it holds no effect, duration, source (the NPC, head turn-in, flower, boss or Faire that gives one), position, " +
	"level or faction limit for one, and no rule for whether one survives death or how many a character may carry. A class_spells row of the same words is no world buff: a warrior's Rallying Cry is a rune ability and a druid's Maul is a " +
	"druid attack. Say so; give no effect, duration, source, position, level, faction limit or death rule from memory, and rest no answer on a class spell row. What the data holds is a Darkmoon Faire item " +
	"(a prize or a card) as an item row with its level, binding and vendor price, and nothing of what the Faire or its buffs give. The model may read a guide page for the rest."
