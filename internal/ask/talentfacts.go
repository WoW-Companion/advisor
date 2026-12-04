package ask

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/talents"
)

// Talent point, talent tier, leveling spec and class role questions. The dataset holds none of their rules (talent_nodes has no tier, row or
// points-required column, nothing says how many points a level gives, and no table gives a spec a role), so the advisor states them from its
// own tables in talents (the game's point and tier rules, the leveling specs of the WoW Forever guides, the specs that fill each
// role) and the model gives no figure of its own.

const talentClassRE = `(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?`

var (
	talentLevelRE = regexp.MustCompile(`(?i)\b(?:level|lvl|lv)\s*(\d{1,2})\b|\b(\d{1,2})(?:st|nd|rd|th)?\s*(?:level|lvl)\b|\b(?:at|by|to|reach\w*|hit\w*)\s+(\d{1,2})\b`)
	talentTierRE  = regexp.MustCompile(`(?i)\b(?:tier|row)\s*(\d)\b|\b(\d)(?:st|nd|rd|th)\s*(?:tier|row)\b|\b(first|second|third|fourth|fifth|sixth|seventh)\s+(?:tier|row)\b|\b(top|bottom)\s+(?:tier|row)\b|\b(?:tier|row)\s+(one|two|three|four|five|six|seven)\b|\b(capstone)\b|\b(31)[- ]points?\b`)
	tierOrdinals  = map[string]int{"first": 1, "second": 2, "third": 3, "fourth": 4, "fifth": 5, "sixth": 6, "seventh": 7, "top": 1, "bottom": 7, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "capstone": 7, "31": 7}

	// talentPointsAsk is a question about how many talent points a level gives, when the first one comes, or the most a character earns. A pet's talent
	// points, the points a player has left to spend and what a reset costs are other questions.
	talentPointsAsk = regexp.MustCompile(`(?i)\bhow many\b.{0,30}\btalent points?\b|\bhow many\b[^.?!]{0,25}\b(?:points?|talents?)\b[^.?!]{0,25}\b(?:can|could|do|will|should|may)\b[^.?!]{0,12}\b(?:i|you|we)\b[^.?!]{0,12}\b(?:spend|put|place|use|invest|allocate|assign|pick|take|choose|select|learn)\b[^.?!]{0,30}\b(?:talents?|talent trees?|trees?|level|lvl|\d{1,2})\b|\btalent points?\b.{0,40}(?:\b(?:level|lvl|total|max|maximum|most|per|each|every|earn\w*|gain\w*|give[ns]?|get|first|available|start\w*|begin\w*|unlock\w*)\b|\b(?:at|by)\s+\d)|\b(?:total|max|maximum|most|number of)\b.{0,20}\btalent points?\b|\b(?:what|which|at what|when)\b.{0,25}\b(?:levels?|lvl)\b.{0,30}\b(?:talents?|talent points?)\b|\b(?:when|what level|at what level)\b.{0,30}\b(?:do|can|will|does|should)\b.{0,15}\b(?:i|you|we|a character|characters|players?)\b.{0,15}\b(?:get|unlock|start|earn|have|receive|gain|first)\b.{0,12}\b(?:talents?|talent points?)\b|\btalents?\b.{0,20}\b(?:unlock\w*|start\w*|begin\w*|open\w*|available)\b.{0,25}\b(?:level|lvl|\d)|\b(?:level|lvl)\s*\d{1,2}\b.{0,40}\btalent points?\b|\b(?:when|what level|at what level)\b.{0,15}\b(?:do|does|will|can|are|is)\b.{0,10}\b(?:my )?talents?\b.{0,15}\b(?:unlock\w*|start\w*|begin\w*|open\w*|available)\b`)
	talentPointsNot = regexp.MustCompile(`(?i)\bpets?\b|\bunspent\b|\bremaining\b|\bleft (?:to|over)\b|\brespec\w*|\breset\w*|\bunlearn\w*|\bmy (?:talent points?|talents?) (?:are|is)\b|\bspent\b`)

	// talentTierAsk is a question about the tiers (rows) of a talent tree and the points that open them. A tier of an item set or a profession is not one.
	talentTierAsk = regexp.MustCompile(`(?i)\btalents?\b.{0,40}\b(?:tiers?|rows?)\b|\b(?:tiers?|rows?)\b.{0,40}\b(?:talents?|talent trees?|trees?)\b|\bpoints?\b.{0,30}\b(?:in|into|to|from|spent in)\b.{0,15}\b(?:a|the|that|one|this|my|each|same|its)\b.{0,15}\b(?:talent )?(?:tree|spec)\b.{0,50}\b(?:unlock\w*|reach|get|take|open\w*|next|bottom|deeper|deepest|lower|before|need\w*|requir\w*|to be able)|\b(?:unlock\w*|open\w*|reach|get to|take)\b.{0,25}\b(?:the )?(?:next|bottom|lower|deeper|deepest|last|final|top)\b.{0,8}\b(?:tier|row|talent)s?\b|\b(?:bottom|deepest|last|final)(?:-| )(?:tier |row )?talents?\b|\bhow many points\b.{0,50}\b(?:tier|row)\b|\b(?:capstones?|31[- ]points?)\b.{0,20}\b(?:talents?|spells?)\b|\btalents?\b.{0,20}\bcapstones?\b`)

	// talentSpecAsk is a question about which spec or build a class should level in.
	talentSpecAsk = regexp.MustCompile(`(?i)\b(?:specs?|specc?ed|specc?ing|builds?|trees?|talents?)\b.{0,50}\b(?:levell?ing|lvl\w*|quest\w*|solo\w*|grind\w*|to level)\b|\b(?:specs?|specc?ed|builds?)\b.{0,40}\blevel(?:ing)?\b(?:\s+(?:as|in|with|up|a|an|the|my)\b|\s*[?.!]?$)|\b(?:levell?ing|lvl\w*|quest\w*|solo\w*|grind\w*|to level)\b.{0,50}\b(?:specs?|specc?ed|builds?|trees?|talents?)\b|\b(?:levell?ing|lvl\w*|level|to level|leveled|levelled)\b.{0,12}\b(?:as|in|with)\b.{0,25}\b(?:arms|fury|protection|holy|retribution|beast mastery|marksmanship|survival|assassination|combat|subtlety|discipline|shadow|elemental|enhancement|restoration|arcane|fire|frost|affliction|demonology|destruction|balance|feral)\b|\b(?:arms|fury|protection|holy|retribution|beast mastery|marksmanship|survival|assassination|combat|subtlety|discipline|shadow|elemental|enhancement|restoration|arcane|fire|frost|affliction|demonology|destruction|balance|feral)\b.{0,30}\bor\b.{0,30}\bfor (?:levell?ing|questing|solo\w*)\b|\b(?:arms|fury|protection|holy|retribution|beast mastery|marksmanship|survival|assassination|combat|subtlety|discipline|shadow|elemental|enhancement|restoration|arcane|fire|frost|affliction|demonology|destruction|balance|feral)\b[^.?!]{0,40}\bor\b[^.?!]{0,50}\b(?:levell?ing|questing|soloing|grinding)\b|\b(?:specs?|builds?|trees?)\b[^.?!]{0,25}\blevels? (?:faster|quicker|better|best|well)\b|\b(?:levell?ing|questing|soloing)\b[^.?!]{0,30}\b(?:arms|fury|protection|holy|retribution|beast mastery|marksmanship|survival|assassination|combat|subtlety|discipline|shadow|elemental|enhancement|restoration|arcane|fire|frost|affliction|demonology|destruction|balance|feral)\b[^.?!]{0,15}\bor\b|\b(?:arms|fury|protection|holy|retribution|beast mastery|marksmanship|survival|assassination|combat|subtlety|discipline|shadow|elemental|enhancement|restoration|arcane|fire|frost|affliction|demonology|destruction|balance|feral)\b[^.?!]{0,30}\b(?:good|bad|worth|viable|ok|okay|fine|decent|better|best|worse)\b[^.?!]{0,15}\bfor (?:levell?ing|questing|soloing|grinding)\b`)
	talentSpecNot = regexp.MustCompile(`(?i)\b(?:mining|herbalism|skinning|fishing|cooking|first aid|alchemy|blacksmith\w*|leatherwork\w*|tailoring|engineering|enchanting|lockpicking|riding|weapon skill|skill)\b`)

	// classRoleAsk is a question about the roles a class or spec can fill in a group: whether it can tank or heal, which classes can, which spec does.
	classRoleAsk = regexp.MustCompile(`(?i)\b(?:tank|tanks|tanking|tanked|off-?tanks?|healers?|heals|heal|healing|dps|damage dealers?|roles?)\b`)
	// whoRoleAsk is a question of who tanks or heals, asked with no class named: "who should tank Deadmines". specRoleCan is a question of which specs can tank or heal, no question of which spec to level in.
	whoRoleAsk    = regexp.MustCompile(`(?i)\bwho\b[^.?!]{0,15}\b(?:should|can|could|will|would|do|does|is going to|has to|must)\b[^.?!]{0,10}\b(?:tank|tanks|heal|heals|off-?tank)\b`)
	specRoleCan   = regexp.MustCompile(`(?i)\b(?:can|could|able to|capable of)\s+(?:\w+\s+){0,2}(?:tank|tanks|heal|heals|off-?tank)\b`)
	classRoleNot  = regexp.MustCompile(`(?i)\bhealing (?:touch|wave|potions?|stream|rain|surge|power|spells?|auras?|received|bonus|done|ward|totems?|gift|crystal)|\bspirit healers?\b|\bhealth\b|\bstats?\b|\bgear\b|\barmou?r\b|\bweapons?\b|\bitems?\b|\benchant\w*|\bgems?\b|\bpets?\b|\bbandages?\b|\bfirst aid\b|\bthreat\b`)
	classRoleWho  = regexp.MustCompile(`(?i)\b` + talentClassRE + `\b|\bclasses\b|\bclass\b|\bspecs?\b|\b(?:protection|holy|discipline|restoration|feral|retribution|shadow|balance|arms|fury|enhancement|elemental)\b`)
	groupMakeupRE = `\b(?:ideal|best|good|standard|usual|typical|proper|right|recommended|perfect)\b.{0,20}\b(?:group|party)\b.{0,25}\b(?:comp\w*|make-?up|setup|roles?|mix|balance)\b|\b(?:group|party)\b.{0,20}\b(?:make-?up|mix|balance)\b|\b(?:what|which)\b.{0,20}\b(?:roles?|classes|class)\b.{0,30}\b(?:does|do|should|need|needed|for|bring)\b.{0,30}\b(?:dungeons?|groups?|part(?:y|ies)|instances?|` + instanceNames + `)\b|\b(?:with ?out|with no|no|missing)\b.{0,6}\b(?:a |the )?(?:tank|healer)\b.{0,40}\b(?:dungeons?|groups?|part(?:y|ies)|instances?|runs?|` + instanceNames + `)\b|\b(?:dungeons?|groups?|part(?:y|ies)|instances?|runs?|` + instanceNames + `)\b.{0,40}\b(?:with ?out|with no|no|missing)\b.{0,6}\b(?:a |the )?(?:tank|healer)\b|\b(?:do|does|will)\b.{0,10}\b(?:i|we|a group|a party|a dungeon)\b.{0,10}\bneed\b.{0,6}\b(?:a |an )?(?:tank|healer)\b`
)

// askedLevelOf is the character level a talent question names, 0 when it names none.
func askedLevelOf(text string) int {
	m := talentLevelRE.FindStringSubmatch(text)
	for i := 1; i < len(m); i++ {
		if m[i] != "" {
			n, _ := strconv.Atoi(m[i])
			return n
		}
	}
	return 0
}

// talentClassesIn is the classes a question names, in the game's order; none when it names none.
func talentClassesIn(text string) []string {
	low := strings.ToLower(text)
	var out []string
	for _, c := range talents.Classes {
		if regexp.MustCompile(`\b` + strings.ToLower(c) + `s?\b`).MatchString(low) {
			out = append(out, c)
		}
	}
	return out
}

// talentPointsFact states the game's talent point rule, and the points the level a question names has.
func talentPointsFact(text string) string {
	f := fmt.Sprintf("Talent points: the game gives one talent point per level from level %d and none before it, so a level-L character has L-%d points in all (%d at level 60, the most). "+
		"The dataset holds no per-level count (talent_builds lists a leveling build's points, talent_nodes a tree's nodes); this is the game's own rule, which the advisor's talent plan follows. ",
		talents.FirstTalentLevel, talents.FirstTalentLevel-1, talents.PointsAtLevel(60))
	if l := askedLevelOf(text); l > 0 && l <= 60 {
		if n := talents.PointsAtLevel(l); n == 0 {
			f += fmt.Sprintf("A level %d character has no talent points yet: the first comes at level %d.", l, talents.FirstTalentLevel)
		} else {
			f += fmt.Sprintf("A level %d character has %d talent point%s in all.", l, n, plural(n))
		}
	}
	return f
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// talentTierFact states the game's tier rule, and the points the tier a question names needs.
func talentTierFact(text string) string {
	var tiers []string
	for t := 1; t <= talents.Tiers; t++ {
		tiers = append(tiers, fmt.Sprintf("tier %d: %d", t, talents.TierPoints(t)))
	}
	f := fmt.Sprintf("Talent tiers: a talent tree has %d tiers (rows); a tier opens when enough points are spent in that same tree, %d more for each tier below the first (%s), so the bottom talent needs %d points in its tree; "+
		"points spent in the other trees do not count, and a talent can also need ranks of another talent (its prerequisite). The dataset holds no tier, row or points-required column (talent_nodes has prerequisite_node_ids and max_rank only): "+
		"state no tier or point need for a named talent from memory. ",
		talents.Tiers, talents.TierStep, strings.Join(tiers, ", "), talents.TierPoints(talents.Tiers))
	if m := talentTierRE.FindStringSubmatch(text); m != nil {
		n, _ := strconv.Atoi(m[1] + m[2])
		if w := strings.ToLower(m[3] + m[4] + m[5] + m[6] + m[7]); w != "" {
			n = tierOrdinals[w]
		}
		if n >= 1 && n <= talents.Tiers {
			f += fmt.Sprintf("A tier %d talent needs %d points spent in its tree, so the earliest level a character can take one is level %d (every point before it spent in that tree; the first point is level %d).",
				n, talents.TierPoints(n), talents.EarliestTierLevel(n), talents.FirstTalentLevel)
		}
	}
	return f
}

// talentSpecFact names the spec the WoW Forever leveling guides open with for the classes a question names, or for every class.
func talentSpecFact(text string) string {
	classes := talentClassesIn(text)
	if len(classes) == 0 {
		classes = talents.Classes
	}
	var parts []string
	for _, c := range classes {
		parts = append(parts, c+" "+talents.LevelingSpec(c))
	}
	return "Leveling spec: the advisor follows the WoW Forever leveling guides, which level " + strings.Join(parts, ", ") + ". " +
		"Name that spec for a question of which spec to level in; another spec of the class can level too, but give no ranking of the others from memory. The dataset's talent_builds hold the guide's builds, and a talent question gets its next picks."
}

// classRolesFact lists the specs of the classes a question names (every class when it names none) that tank, heal or deal damage, from the advisor's own table.
func classRolesFact(text string) string {
	classes := talentClassesIn(text)
	whole := len(classes) == 0
	if whole {
		classes = talents.Classes
	}
	var lines []string
	for _, c := range classes {
		var parts []string
		for _, r := range talents.Roles {
			if specs := talents.ClassRoleSpecs(c, r); len(specs) > 0 {
				parts = append(parts, r+" ("+strings.Join(specs, ", ")+")")
			} else {
				parts = append(parts, "no "+r+" spec")
			}
		}
		lines = append(lines, c+": "+strings.Join(parts, "; "))
	}
	return "Class roles: the dataset holds no role flag on a spec; the advisor's own table says which specs fill each role (a druid tanks as a bear in Feral Combat, and Feral Combat also deals damage as a cat). " +
		strings.Join(lines, ". ") + ". Say a class cannot tank or heal when it has no spec for the role; give no role from memory beyond this table."
}

// talentRuleFacts are the lines for the talent point, talent tier, leveling spec and class role questions the text asks.
func talentRuleFacts(text string) []string {
	var out []string
	if talentPointsAsk.MatchString(text) && !talentPointsNot.MatchString(text) {
		out = append(out, talentPointsFact(text))
	}
	if talentTierAsk.MatchString(text) {
		out = append(out, talentTierFact(text))
	}
	if q := specChoiceAsk.ReplaceAllString(text, " "); talentSpecAsk.MatchString(q) && !talentSpecNot.MatchString(q) && !specRoleCan.MatchString(q) {
		out = append(out, talentSpecFact(text))
	}
	if (classRoleAsk.MatchString(text) || groupFitAsked(text)) && (classRoleWho.MatchString(text) || whoRoleAsk.MatchString(text)) && !classRoleNot.MatchString(text) {
		out = append(out, classRolesFact(text))
	}
	return out
}
