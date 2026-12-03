package ask

import (
	"regexp"

	"github.com/WoW-Companion/advisor/internal/learn"
)

// The leveling route and death questions: which zones a side levels in and in what order, and what happens when a character dies (the corpse run, graveyards, spirit healers,
// resurrection sickness, durability and the resurrection spells). The dataset holds neither: no zone order or route and no zone level range, no graveyard, spirit healer or
// resurrection rule. A question about one gets the line that says so, and may read the WoW Forever guides, which do hold a route.

// zoneOrderAsk is a question about the order the zones are leveled in or a leveling route for a side: "what is the zone order for Alliance", "best leveling route for a new Horde
// character", "which zones should I quest in as Horde", "how should I level from 1 to 60". A profession, an item, a spell or a quest "route" is no zone question (zoneNot).
var zoneOrderAsk = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(?:zones?|areas?|questing|levell?ing)\b[^.?!]{0,20}\b(?:order|sequence|progression|route|path|list|chain)\b`),
	regexp.MustCompile(`(?i)\b(?:order|sequence|progression|route|path|routes)\b[^.?!]{0,25}\b(?:zones?|areas?|questing|levell?ing|(?:1|one)\s?(?:-|to|through)\s?(?:60|sixty|\d{2}))\b`),
	regexp.MustCompile(`(?i)\b(?:best|fastest|quickest|efficient|optimal|recommended|standard|usual|good) (?:way|route|path|order)\b[^.?!]{0,20}\blevell?(?:ing)?\b`),
	regexp.MustCompile(`(?i)\b(?:levell?ing|leveling|questing) (?:route|path|order|progression|zones)\b`),
	regexp.MustCompile(`(?i)\bhow (?:do|should|can|would) (?:i|we|you|a (?:new )?(?:alliance|horde)[a-z ]{0,20})\b[^.?!]{0,10}\blevell?(?: up)?\b[^.?!]{0,25}\b(?:1|one)\s?(?:-|to|through)\s?(?:60|sixty|\d{2})\b`),
	regexp.MustCompile(`(?i)\bwhich (?:zones?|areas?)\b[^.?!]{0,30}\b(?:levell?|quest|grind|go|adventure)\w*\b`),
	regexp.MustCompile(`(?i)\bwhat (?:zones?|areas?)\b[^.?!]{0,30}\b(?:levell?|quest|grind)\w* (?:in|through|across)\b`),
	regexp.MustCompile(`(?i)\b(?:where|which zones?)\b[^.?!]{0,20}\b(?:do|should|can) (?:i|we|alliance|horde)\b[^.?!]{0,20}\b(?:levell?|quest)(?:ing)?\b[^.?!]{0,30}\b(?:as|for) (?:an? )?(?:alliance|horde)\b`),
}

// zoneOrderFact says the data holds no leveling route or zone order.
const zoneOrderFact = "Leveling route: the game data holds no leveling route, zone order or list of zones for a side: nothing says which zone Alliance or Horde should quest in after another, " +
	"in what order to take the zones on the way up, or which zones suit a level. Say so; name no zone order, route or zone range from memory; only a guide page that was read may. " +
	"What it does hold is the quests players saw (quests_observed: title, level, side and the heading they were seen under), each creature's level and zone (npcs) and the level range and entrance zone of each dungeon (instances)."

// zoneOrderQuestion is true for a question about a leveling route or the order of the zones: the words above, or the zone that comes after one the question names.
func zoneOrderQuestion(text string) bool {
	if zoneNot.MatchString(text) {
		return false
	}
	for _, re := range zoneOrderAsk {
		if re.MatchString(text) {
			return true
		}
	}
	return zoneAfterAsk.MatchString(text) && learn.ZoneIn(text)
}

// professionSkillLevel is a profession's "level": the skill rank of a gathering or secondary profession, not a character level.
var professionSkillLevel = regexp.MustCompile(`(?i)\b(?:fishing|cooking|first aid|herbalism|mining|skinning|lockpicking|riding)(?: skill)? levels?\b`)

// zoneLevelQuestion is true for a question about the level a zone is for, or where to level at a level.
func zoneLevelQuestion(text string) bool {
	text = professionSkillLevel.ReplaceAllString(text, " skill ") // "what fishing level do I need to fish in Tanaris" asks a profession skill, not a zone's level
	return zoneLevelAsk.MatchString(text) && (zoneWord.MatchString(text) || learn.ZoneIn(text)) || zoneWhereAsk.MatchString(text) || zoneWhereLooseAsk(text)
}

// deathAsk is a question about dying: the corpse run, a graveyard, a spirit healer, releasing the spirit, resurrection sickness, the durability lost by dying and the ways to be
// resurrected. Ghost Wolf is a shaman spell and a spell's rank or trainer is no death question (deathNot).
var (
	deathAsk = regexp.MustCompile(`(?i)\bcorpses?\b|\bcorpse ?runs?\b|\bgraveyards?\b|\bspirit (?:healers?|guides?)\b|\bres(?:s|urrection)? sickness\b|\bresurrect\w*|\brez(?:z\w*)?\b|` +
		`\b(?:to|can|will|could|and|then|should|do|did|how do i|how to) (?:i |we |you |someone |anyone )?(?:res|ress)\b|\b(?:res|ress)\b (?:me|him|her|them|at|in|my|timer)\b|` +
		`\bmy (?:body|ghost)\b|\b(?:release|releases|released|releasing)\b[^.?!]{0,12}\b(?:spirit|ghost|corpse|body)\b|\b(?:die|dies|died|dead|death|dying|ghost|corpse)\b[^.?!]{0,20}\breleas\w+\b|` +
		`\bas a ghost\b|\bsoulstones?\b|\bankh\b|\breincarnat\w+|\bself[- ]res\w*|\b(?:battle|combat) res\w*|\bbrez\b|\b(?:release|releases|released|releasing)\b[^.?!]{0,25}\b(?:in|inside|into|at|from)\b[^.?!]{0,10}\b(?:dungeons?|raids?|instances?)\b|\bas a ghost\b|\bghost (?:run|form|speed)\b|\b(?:run|ran|running) back\b[^.?!]{0,25}\b(?:ghost|corpse|body|spirit|dungeon|raid)\b|` +
		`\bdurability\b[^.?!]{0,40}\b(?:die|dies|dying|died|deaths?|dead|spirit)\b|\b(?:die|dies|dying|died|deaths?|dead|spirit healer)\b[^.?!]{0,40}\bdurability\b|\bdeath penalt\w+|` +
		`\bdying\b|\bspirit world\b|\b(?:when|after|once|if) (?:i|you|we) releas\w+|\bwhere (?:do|will|would|does|did|can) (?:i|we|you|my \w+)\b[^.?!]{0,25}\b(?:respawn|wake up|end up)\b|\bpenalt\w*\b[^.?!]{0,20}\b(?:die|dies|death)\b|` +
		`\breleas(?:e|ing)\b[^.?!]{0,15}\b(?:or|and|before|without)\b[^.?!]{0,20}\b(?:wait\w*|res|ress|rez|resurrect\w*)\b|\b(?:without|before|instead of) releasing\b|\bwait\w*\b[^.?!]{0,10}\bfor (?:a |an |the )?(?:res|ress|rez|resurrection)\b|` +
		`\b(?:when|if|after|before) (?:i|you|we|my \w+|a player|someone) (?:die|dies|died|dead)\b|\bwhat happens (?:when|if|after)\b[^.?!]{0,25}\b(?:die|dies|died|death|dead)\b|\bi (?:just )?died\b|\bafter dying\b|\bwhen (?:i|you) die\b`)
	ghostWolf = regexp.MustCompile(`(?i)\bghost wolf\b`)
	deathNot  = regexp.MustCompile(`(?i)\b(?:trainers?|ranks?|spell ?book|talents?|reagents?|learn\w*|train\w*)\b|\bwhat level\b[^.?!]{0,30}\b(?:get|have|unlock)\b`)
)

// deathFact says the data holds no death, graveyard, spirit healer or resurrection rule.
const deathFact = "Death and resurrection: the game data holds no graveyard, spirit healer or resurrection rule: no graveyard or spirit healer position (or which graveyard a zone sends a ghost to), " +
	"no release timer, no distance at which a corpse can be resurrected, no resurrection sickness (its length, the level it starts at or its stat penalty), no durability lost by dying or by a spirit healer " +
	"and no rule on what a resurrection spell, soulstone or ankh restores, or when it can be used. Say so; give no timer, distance, percentage or number of minutes from memory. " +
	"What it does hold is the entrance zone of each dungeon and raid (instances: where a corpse run into it ends) and, where the addon captured it, the durability of the character's worn items. " +
	"The plain steps (release, run back as a ghost, resurrect at the corpse or at a spirit healer) may be told in words, with no figure."

// releaseSpirit is releasing the spirit after a death: no release (of content) in the sense of a phase question.
var releaseSpirit = regexp.MustCompile(`(?i)\breleas(?:e|ing)\b[^.?!]{0,15}\b(?:or|and|before|without)\b[^.?!]{0,20}\b(?:wait\w*|res|ress|rez|resurrect\w*)\b|\b(?:without|before|instead of) releasing\b|\breleas(?:e|es|ed|ing)\b[^.?!]{0,12}\b(?:spirit|ghost|corpse|body)\b|\b(?:die|dies|died|dead|death|dying|ghost|corpse)\b[^.?!]{0,20}\breleas(?:e|es|ed|ing)\b|\b(?:after|when|before|once|if) (?:i |you |we )?releas(?:e|ed|ing)\b`)

// createSoulstone is the warlock spell that makes a soulstone: a question about its level or its trainer is a spell's (deathNot), and one about its reagent or rank no death question.
var createSoulstone = regexp.MustCompile(`(?i)\bcreate soulstones?\b|\b(?:minor|lesser|greater|major) soulstones?\b`)

// deathQuestion is true for a question about dying and coming back.
func deathQuestion(text string) bool {
	text = createSoulstone.ReplaceAllString(ghostWolf.ReplaceAllString(text, " "), " ")
	return deathAsk.MatchString(text) && !deathNot.MatchString(text)
}

// levelRouteQuestion is true for a question the WoW Forever guides answer where the data cannot: a leveling route, a zone order, which zone suits a level, and how dying works.
func levelRouteQuestion(text string) bool {
	return zoneOrderQuestion(text) || zoneLevelQuestion(text) || deathQuestion(text)
}
