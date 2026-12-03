package ask

import (
	"regexp"
	"strings"
)

// What a tank wears and needs, and how a class or spec fits a group. The dataset holds each item's armor, stamina, strength, agility and its defense, dodge, parry and block rating and a shield's block value, the tank
// spells of each class by name and level (class_spells: Defensive Stance, Holy Shield, Righteous Fury, Bear Form), and no tank gear list, no defense or health a tank needs, no rating of a class for a dungeon or raid and
// no list of what a class brings to a group. A question on either gets a line that says so, the advisor's own tables where it has them (the stat a tank's gear carries, the roles a spec fills) and a guide page to read.

// tankWord names a tank in the words a player uses.
const tankWord = `(?:tank|tanks|tanking|tanked|off-?tanks?|main tank|mt)`

var (
	// tankGearAsk is a question about the gear, stats, shield or weapon a tank wears or needs, or what stat matters for tanking.
	tankGearAsk = regexp.MustCompile(`(?i)\b` + tankWord + `\b[^.?!]{0,40}\b(?:gear|armou?r|equipment|shields?|stamina|stats?|weapons?|wear|wears|wearing|equip\w*|plate|health|look(?:s|ing)? for|armou?r kits?)\b|` +
		`\b(?:gear|armou?r|equipment|shields?|stamina|stats?|weapons?)\b[^.?!]{0,30}\b` + tankWord + `\b|\b(?:protection|prot|bear|feral)\b[^.?!]{0,40}\b(?:gear|armou?r|stats?|stamina|equipment|shield|look(?:s|ing)? for|wear)\b|` +
		`\bwhat (?:do|does|should|must|can|would)\b[^.?!]{0,12}\b` + tankWord + `\b[^.?!]{0,10}\b(?:need|use|wear|have|want|stack|look)\b`)

	// tankGearNot is a question that has a tank word and is another line's: where an item is bought or dropped, an enchant, a gem, a bag, a consumable, a trinket or a best-in-slot list, and the roles a group needs.
	tankGearNot = regexp.MustCompile(`(?i)\b(?:enchants?|gems?|bags?|potions?|elixirs?|flasks?|food|mounts?|vendors?|buy|sell|sells|price|cost|where|recipes?|craft\w*|bis|best[- ]in[- ]slot|trinkets?|set bonus|tier \d|how many|healers?|dps)\b`)

	// threatSpellAsk is a tank's threat ability named in a question of how it works, what it does or whether to use it.
	threatSpellAsk = regexp.MustCompile(`(?i)\b(?:righteous fury|challenging (?:shout|roar)|holy shield|shield slam|revenge|sunder armor|mocking blow|distracting shot|shield block|blessing of sanctuary)\b`)

	// threatSpellHow is the words that make a named threat ability a question of what it does.
	threatSpellHow = regexp.MustCompile(`(?i)\b(?:how|what)\b[^.?!]{0,25}\b(?:work|works|does|do|did|is)\b|\bshould\b|\buse\b|\busing\b|\bgenerate\w*|\bgives?\b|\bworth\b|\bany good\b|\bneed\b|\bkeep\b`)

	// fitGroup are the words of a dungeon, raid or group; fitClassWord is a class or a spec a player names for one.
	fitGroup     = `(?:dungeons?|raids?|groups?|part(?:y|ies)|instances?|` + instanceNames + `)`
	fitClassWord = regexp.MustCompile(`(?i)\b(?:warriors?|paladins?|hunters?|rogues?|priests?|shamans?|mages?|warlocks?|druids?|ret|retribution|prot|protection|disc|discipline|shadow|feral|balance|moonkin|boomkin|resto|restoration|elemental|enhancement|arms|fury|affliction|demonology|destruction|beast mastery|marksmanship|survival|assassination|subtlety)\b`)

	// groupFitAsk is a question of what a class or spec is worth to a group, or which class suits a role: whether one is good, wanted or useful in a dungeon or raid, what it brings, which classes to bring, which class tanks or heals best.
	groupFitAsk = regexp.MustCompile(`(?i)\b(?:good|great|useful|wanted|welcome|viable|bad|worth|needed|valuable|helpful|suited|suitable|any use|ok|okay|fine|strong|weak|enough|wanted)\b[^.?!]{0,40}\b` + fitGroup + `\b|` +
		`\b` + fitGroup + `\b[^.?!]{0,30}\b(?:good|great|useful|wanted|viable|worth|needed|valuable|helpful)\b|` +
		`\b(?:what|which)\b[^.?!]{0,10}\b(?:does|do|can|will)\b[^.?!]{0,50}\b(?:bring|brings|add|adds|offer|offers|contribute|contributes|provide|provides)\b|` +
		`\b(?:which|what)\b[^.?!]{0,20}\bclass(?:es)?\b[^.?!]{0,30}\b(?:bring|take|want|need|should)\b[^.?!]{0,30}\b` + fitGroup + `\b|` +
		`\b(?:good|best|ideal|great|solid)\b[^.?!]{0,15}\b(?:dungeon|raid|party|group)\b[^.?!]{0,20}\b(?:of (?:five|5|ten|10|forty|40)|for (?:five|5)|with (?:five|5)|setup|makeup|composition|build)\b|` +
		`\b(?:which|what)\b[^.?!]{0,20}\b(?:class|classes|spec|specs)\b[^.?!]{0,20}\b(?:best|better|good|worst|strongest|top)\b[^.?!]{0,25}\b` + tankWord + `\b|\b(?:which|what)\b[^.?!]{0,20}\b(?:class|classes|spec|specs)\b[^.?!]{0,20}\b(?:best|better|good|worst|strongest|top)\b[^.?!]{0,25}\b(?:heal\w*|dps|damage)\b|` +
		`\bbest\b[^.?!]{0,10}\b(?:class|classes|spec|specs)\b[^.?!]{0,25}\b(?:` + tankWord + `|heal\w*|dps)\b|\bbest (?:off-?)?tanks?\b|\bbest healers?\b`)

	// groupFitNeedsClass is a fit question that only counts with a class or spec named; the ones that name a role or ask which class need none.
	groupFitRole = regexp.MustCompile(`(?i)\b(?:which|what)\b[^.?!]{0,20}\b(?:class|classes|spec|specs)\b|\bbest (?:off-?)?(?:tanks?|healers?)\b|\b(?:good|best|ideal|great|solid)\b[^.?!]{0,15}\b(?:dungeon|raid|party|group)\b`)
)

const (
	tankGearFact = "Tank gear and defense: the game data holds each item's armor, stamina, strength, agility and its defense, dodge, parry and block rating and a shield's block value, and the tank spells of each class by name and level " +
		"(class_spells: Defensive Stance, Holy Shield, Righteous Fury, Bear Form); it holds no tank gear list, no set for a tank, no defense, health or armor a tank needs and no rule of which gear a dungeon or raid asks for. " +
		"Say so; give no defense, health or armor target and name no piece from memory; only a guide page that was read may. The advisor's own table for a tank's gear: Stamina gives health, Strength block and threat, Agility dodge and armor, " +
		"and Armor means fewer hits land; a druid tanks in bear form, cannot block and holds no shield (its Strength gives attack power and threat), and a warrior or paladin tank can hold one."

	groupFitFact = "Group role fit: the game data holds no rating of a class or spec for a dungeon, a raid or a role, no list of what a class brings to a group (a buff, crowd control, a resurrection or other utility) and no count of each class a group wants; " +
		"class_spells holds each class's spells by name and level only. Say so; rate no class, say none is the best at a role and name no buff or utility a class brings from memory. " +
		"The advisor's own table holds which specs tank, heal or deal damage (the class roles line); a guide page may be read for how classes compare."
)

// groupFitAsked is true for a question of what a class or spec is worth to a group, or which class fills a role best. A class or spec named is needed unless the question asks which class or names a group.
func groupFitAsked(text string) bool {
	if !groupFitAsk.MatchString(text) {
		return false
	}
	if tankGearAsk.MatchString(text) && !tankGearNot.MatchString(text) || mitigationAsked(text) || combatRatingAsk.MatchString(text) {
		return false // what a tank wears is the gear line's
	}
	if groupFitRole.MatchString(text) {
		return true
	}
	return fitClassWord.MatchString(text) || len(classesNamed(text)) > 0
}

// tankGearAsked is true for a question about a tank's gear or stats that no other line answers.
func tankGearAsked(text string) bool {
	return tankGearAsk.MatchString(text) && !tankGearNot.MatchString(text) && !combatRatingAsk.MatchString(combatRatingNot.ReplaceAllString(text, " ")) && !mitigationAsked(text) && !bestInSlotAsk.MatchString(text)
}

// threatSpellAsked is true for a question of how a tank's threat ability works that gets the threat line.
func threatSpellAsked(text string) bool {
	return threatSpellAsk.MatchString(text) && threatSpellHow.MatchString(text) && !threatNot.MatchString(text) && !spellLevelAsk.MatchString(text) && !strings.Contains(strings.ToLower(text), "cooldown")
}
