package ask

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/route"
	"github.com/WoW-Companion/advisor/internal/session"
)

// The game data holds each creature's level (npcs) and each quest's level (quests_observed) and nothing about experience: no gray level, no difficulty colour, no kill XP, no XP by level difference.
// A question about one of those gets the game's own rule, which is the same for every creature and quest (the Warcraft Wiki's Mob difficulty colors and Experience point pages, the rule the
// advisor already uses to mark a quest grey), worked out here for the character's level or the level the question names, and the line that says the data holds no figure. The model may read a
// guide page for the rest (see GuideLookup).

var (
	// xpNot are the words of a recipe, a gathering skill or an item: their grey and colours are the skill colour line's and the item quality's, no creature's.
	xpNot = regexp.MustCompile(`(?i)\b(?:recipes?|skill-?ups?|skill points?|crafts?|crafting|patterns?|schematics?|professions?|trade ?skills?|mining|herbalism|herbs?|skinning|fishing|cooking|first aid|lockpick\w*|gather\w*|enchant\w*|alchemy|blacksmith\w*|tailoring|leatherworking|engineering|bandages?|items?|gear|armou?r|weapons?|vendors?|sell\w*|junk|loot\w*|drops?|quality|rarity|hit|miss|resist\w*|crit\w*|dodge|parry|block|glancing|damage|threat|honou?r|reputation|rested)\b`)

	xpWord     = `(?:xp|exp|experience)`
	creature   = `(?:mobs?|monsters?|creatures?|enem(?:y|ies)|elites?|bosses|boss|rares?|npcs?|critters?|targets?)`
	xpCreature = regexp.MustCompile(`(?i)\b` + xpWord + `\b[^.?!]{0,50}\b(?:kill\w*|` + creature + `|grind\w*|slay\w*|slain)\b|\b(?:kill\w*|` + creature + `|grind\w*|slay\w*)\b[^.?!]{0,50}\b` + xpWord + `\b`)

	// xpGrayAsk is a question about the gray level: what a gray creature or quest is, at what level creatures stop giving XP, why a kill gave none.
	xpGrayAsk = regexp.MustCompile(`(?i)\bgr[ae]y\b[^.?!]{0,30}\b(?:levels?|` + creature + `|quests?|` + xpWord + `|kills?|con)\b|\b(?:levels?|` + creature + `|quests?)\b[^.?!]{0,30}\bgr[ae]y\b|` +
		`\b(?:stop|stops|stopped|quit|quits)\b[^.?!]{0,15}\b(?:giv\w+|grant\w*|award\w*|worth)\b[^.?!]{0,10}\b` + xpWord + `\b|` +
		`\b(?:no|zero|0|any)\s+` + xpWord + `\b[^.?!]{0,40}\b(?:` + creature + `|kills?|killing)\b|\b(?:` + creature + `|killing|kills?)\b[^.?!]{0,40}\b(?:no|zero|0|any)\s+` + xpWord + `\b|` +
		`\b(?:why|how come)\b[^.?!]{0,30}\b(?:no|zero|not (?:get|getting|give|giving))\b[^.?!]{0,20}\b` + xpWord + `\b|\btrivial (?:` + creature + `|quests?)\b|\bworthless (?:` + creature + `)\b`)

	// xpColourAsk is a question about the colour of a creature or quest, or what a colour means.
	xpColourAsk = regexp.MustCompile(`(?i)\b(?:red|orange|yellow|green|skull|gr[ae]y)\b[^.?!]{0,25}\b(?:` + creature + `|quests?)\b|\b(?:` + creature + `|quests?)\b[^.?!]{0,30}\b(?:colou?rs?|skull)\b|` +
		`\b(?:mob|monster|creature|quest|level|difficulty|name) (?:difficulty|colou?rs?)\b|\bdifficulty colou?rs?\b|\b(?:what|which) colou?rs? (?:is|are|does|do|will|would)\b|\b(?:creature|quests?)\b[^.?!]{0,25}\b(?:red|orange|yellow|green|gr[ae]y)\b[^.?!]{0,25}\b(?:for|to|at) (?:a |an |my |the )?(?:level \d+|lvl \d+|characters?|players?|me)\b|\bcolou?r[- ](?:code|coding|coded)\b|` +
		`\bwhat (?:does|do|is|are) (?:a |an |the )?(?:red|orange|yellow|green|skull|gr[ae]y)\b|\b(?:red|orange|yellow|green|gr[ae]y)\b[^.?!]{0,25}\b(?:for|to) (?:a |an |my |the )?(?:level \d+|lvl \d+|characters?|players?|me)\b|\b(?:red|orange|yellow|green|skull)\b[^.?!]{0,15}\b(?:mean|means|difficulty)\b|` +
		`\b(?:why|what|how)\b[^.?!]{0,40}\b(?:` + creature + `|quests?)\b[^.?!]{0,30}\b(?:red|orange|yellow|green|gr[ae]y)\b`)

	// xpTurnAsk is a question about when a creature or quest changes colour: "when does a quest turn green", "at what level do mobs go grey".
	xpTurnAsk = regexp.MustCompile(`(?i)\b(?:turns?|turned|turning|becomes?|became|goes|go|going|gone|stops? being|changes? to|be|is|are|stays?|remains?|shows?|appears?|counts?)\s+(?:to |into )?(?:red|orange|yellow|green|gr[ae]y)\b|\bchanges? colou?rs?\b`)

	// xpDifficultyAsk is a question whether a quest or creature is too easy, too hard or worth the time at a level, or how to tell: the colour at the character's level answers it.
	xpDifficultyAsk = regexp.MustCompile(`(?i)\b(?:` + creature + `|quests?)\b[^.?!]{0,40}\b(?:too (?:easy|hard|difficult|high|low|tough)|easy enough|hard enough|trivial|worth (?:doing|it|my time|the time|finishing|taking|bothering))\b|` +
		`\bhow (?:can|do|would) (?:i|you|we) tell\b[^.?!]{0,30}\b(?:quests?|mobs?)\b|` +
		`\b(?:lowest|minimum|min)\b[^.?!]{0,25}\b(?:` + creature + `|quests?)\b[^.?!]{0,30}\b(?:still )?(?:gives?|giving|worth)\b[^.?!]{0,15}\b(?:good |any |decent |full )?` + xpWord + `\b`)

	// xpSoloWord is a question of a group: a quest too hard to do alone is the group quest line's.
	xpSoloWord = regexp.MustCompile(`(?i)\b(?:alone|solo(?:ing|ed|able)?|by (?:my|your)self|on (?:my|your) own|groups?|part(?:y|ies))\b`)

	// xpStopAsk is a question at what level a quest or creature stops giving experience: its gray level.
	xpStopAsk = regexp.MustCompile(`(?i)\b(?:stop|stops|stopped|quit|quits)\b[^.?!]{0,15}\b(?:giv\w+|grant\w*|worth|count\w*)\b`)

	// xpGapAsk is a question about what a level difference does to experience: kills above or below the character, out-levelling a quest.
	xpGapAsk = regexp.MustCompile(`(?i)\blevel (?:difference|diff|gap|delta)\b|\b\d{1,2} levels? (?:above|higher|over|more|below|lower|under|less|beneath)\b|\b(?:higher|lower|under|over)[- ]level(?:l?ed)? (?:` + creature + `|quests?)\b|` +
		`\b(?:out-?level\w*|over-?level\w*|under-?level\w*|outlev\w*)\b|\b(?:levels?|levelled|leveled) (?:above|past|beyond|over) (?:the|a|this) (?:quest|mob|creature|monster)\b|\b(?:above|below|over|under) (?:my|your|the character's) level\b`)

	// xpQuestAsk is a question about a quest's XP changing with the character's level.
	xpQuestAsk = regexp.MustCompile(`(?i)\bquests?\b[^.?!]{0,60}\b` + xpWord + `\b|\b` + xpWord + `\b[^.?!]{0,60}\bquests?\b`)

	// xpQuestPenaltyAsk is a quest XP question that asks for the cut and no figure: low-level quests giving less, what outlevelling a quest costs, when it gives none.
	xpQuestPenaltyAsk = regexp.MustCompile(`(?i)\b(?:less|lower|fewer|reduc\w*|penalt\w*|drops?|dropp\w*|shrink\w*|decreas\w*|diminish\w*|lose|loses|lost|scal\w*|too high|out-?level\w*|over-?level\w*|no (?:xp|exp|experience)|nothing|low[- ]level|fall\w* off|halved)\b`)

	// xpMobLevel is a creature's or quest's level named in a question: "a level 45 mob", "the mob is level 45", "a level 30 quest".
	xpMobLevel = regexp.MustCompile(`(?i)\b(?:level|lvl)\s*(\d{1,2})\s+(?:\w+\s+)?(?:` + creature + `|quests?)\b|\b(?:` + creature + `|quests?)\s+(?:in (?:my|the) (?:quest )?log )?(?:is |are |was |of |at |that is |that's )?(?:level|lvl)\s*(\d{1,2})\b`)
	// xpPlayerLevel is a level that is no creature's: the character's.
	xpPlayerLevel = regexp.MustCompile(`(?i)\b(?:level|lvl)\s*(\d{1,2})\b|\b(\d{1,2})(?:st|nd|rd|th) level\b`)
	// xpLevelsApart is "3 levels higher" or "5 levels below": the creature's level against the character's.
	xpLevelsApart = regexp.MustCompile(`(?i)\b(\d{1,2}) levels? (above|higher|over|more|below|lower|under|less|beneath)\b`)
	// xpSelfApart is the character's own gap: "I'm 7 levels above the quest" puts the character above the quest, not the quest above the character.
	xpSelfApart = regexp.MustCompile(`(?i)\b(?:i am|i'm|im|we are|we're|my character is)\s+(?:(?:about|only|just|already|now|currently|still) )?(\d{1,2}) levels? (?:above|higher|over|more|below|lower|under|less|beneath)\b`)
)

// xpCreatureWord is a creature or a quest named in a question.
var xpCreatureWord = regexp.MustCompile(`(?i)\b(?:` + creature + `|quests?)\b`)

// xpAsked is true for a question about a gray level, a difficulty colour, kill XP or what a level difference does to XP.
func xpAsked(text string) bool {
	text = currentText(text)
	if xpNot.MatchString(text) && !xpCreatureWord.MatchString(text) && !xpMobLevel.MatchString(text) {
		return false // a recipe's colour, an item's quality or a combat roll is another line's
	}
	if xpRestedWord.MatchString(text) {
		return false // rested XP has its own line
	}
	switch {
	case xpGrayAsk.MatchString(text), xpColourAsk.MatchString(text), xpCreature.MatchString(text):
		return true
	case xpTurnAsk.MatchString(text):
		return xpCreatureWord.MatchString(text)
	case xpDifficultyAsk.MatchString(text):
		return xpCreatureWord.MatchString(text) && !xpSoloWord.MatchString(text)
	case xpQuestAsk.MatchString(text) && xpMobLevel.MatchString(text):
		return true // the XP of a quest of a level named: the share its level difference leaves
	case xpQuestAsk.MatchString(text) && xpQuestPenaltyAsk.MatchString(text):
		return true // the cut a quest's XP takes as the character outlevels it, asked with no level named
	case xpGapAsk.MatchString(text):
		lower := strings.ToLower(text)
		return (xpCreatureWord.MatchString(text) || strings.Contains(lower, "xp") || strings.Contains(lower, "exp")) && !xpHitWords.MatchString(text)
	}
	return false
}

// xpRestedWord is a word of rested XP: its own line answers it ("bonus XP" alone may be a creature's higher level).
var xpRestedWord = regexp.MustCompile(`(?i)\b(?:rested|resting|inns?|innkeepers?)\b`)

// xpQuestWord is a quest named in a question.
var xpQuestWord = regexp.MustCompile(`(?i)\bquests?\b`)

// xpHitWords are combat words: a level difference that changes a miss, a crit or a resist is the combat rating line's.
var xpHitWords = regexp.MustCompile(`(?i)\b(?:hit|miss|resist\w*|crit\w*|dodge|parry|block|glancing|damage|threat)\b`)

// xpGuideAsk is true for a question the gray level, colour and kill XP line answers: a guide page may be read for what it lacks.
func xpGuideAsk(text string) bool { return xpAsked(text) }

// levelIn is a level of 1 to 60 from a match's groups, or 0.
func levelIn(m []string) int {
	for _, g := range m[1:] {
		if g == "" {
			continue
		}
		if n, err := strconv.Atoi(g); err == nil && n >= 1 && n <= 60 {
			return n
		}
	}
	return 0
}

// xpLevels are the character's level and the creature's or quest's the question names or the character's level and the gap imply; 0 for one that is not known.
func xpLevels(c character.Character, text string) (player, mob int) {
	rest := text
	if m := xpMobLevel.FindStringSubmatch(text); m != nil {
		mob = levelIn(m)
		rest = strings.Replace(text, m[0], " ", 1)
	}
	if m := xpPlayerLevel.FindStringSubmatch(rest); m != nil {
		player = levelIn(m)
	}
	if player == 0 && c.Level != nil && *c.Level >= 1 && *c.Level <= 60 {
		player = *c.Level
	}
	if m := xpLevelsApart.FindStringSubmatch(text); m != nil && mob == 0 && player > 0 {
		n, _ := strconv.Atoi(m[1])
		above := false
		switch strings.ToLower(m[2]) {
		case "above", "higher", "over", "more":
			above = true
		}
		if xpSelfApart.MatchString(text) { // "I'm 7 levels above the quest": the character is the one that is above
			above = !above
		}
		if above {
			mob = player + n
		} else {
			mob = player - n
		}
		if mob < 1 {
			mob = 0
		}
	}
	return player, mob
}

// xpColour is the colour of a creature or quest of level mob for a character of level player: red from five levels above, orange three or four above, yellow within two, green above the gray level, gray at or below it.
func xpColour(player, mob int) string {
	switch d := mob - player; {
	case d >= 5:
		return "red"
	case d >= 3:
		return "orange"
	case d >= -2:
		return "yellow"
	case mob > route.GreyLevel(player):
		return "green"
	}
	return "gray"
}

// xpTurnLine is the colour a creature or quest of level mob has for each character level from 1 to 60, for a question when it changes colour: red up to a level, then orange, yellow and green by
// the levels each holds, and the character level it turns gray at (a level above 51 never does by level 60).
func xpTurnLine(mob int) string {
	var parts []string
	for p := 1; p <= 60; {
		c, q := xpColour(p, mob), p
		for q < 60 && xpColour(q+1, mob) == c {
			q++
		}
		switch {
		case c == "red" && p == 1:
			parts = append(parts, fmt.Sprintf("red up to level %d", q))
		case c == "gray":
			parts = append(parts, fmt.Sprintf("gray from level %d", p))
		case p == q:
			parts = append(parts, fmt.Sprintf("%s level %d", c, p))
		default:
			parts = append(parts, fmt.Sprintf("%s %d to %d", c, p, q))
		}
		p = q + 1
	}
	return fmt.Sprintf("A level %d creature or quest, by the character's level: %s.", mob, strings.Join(parts, ", "))
}

// xpLadder is the levels of each colour for a character of level p.
func xpLadder(p int) string {
	gl := route.GreyLevel(p)
	span := func(lo, hi int) string {
		lo = max(lo, 1)
		switch {
		case hi < lo:
			return "none"
		case hi == lo:
			return fmt.Sprintf("level %d", lo)
		}
		return fmt.Sprintf("levels %d to %d", lo, hi)
	}
	gray := "none"
	if gl > 0 {
		gray = fmt.Sprintf("level %d and below", gl)
	}
	return fmt.Sprintf("for a level %d character: red %s and up, orange %s, yellow %s, green %s, gray %s",
		p, fmt.Sprintf("level %d", p+5), span(p+3, p+4), span(p-2, p+2), span(gl+1, p-3), gray)
}

const (
	xpHead = "Gray level, mob colours and kill XP: the game data holds each creature's level (npcs) and each quest's level, and no gray level, no difficulty colour, no kill XP and no XP by level difference. " +
		"The game's own rule is the same for every creature and quest: a creature or quest is red from 5 levels above the character, orange 3 or 4 above, yellow from 2 below to 2 above, green below that down to the gray level, and gray at or below it. " +
		"Red is the hardest and gray the easiest; a skull in place of a level means 10 or more levels above the character. A gray creature gives no XP and a gray quest next to none. " +
		"The gray level is none below level 5, level - 5 - (level / 10, dropping the fraction) up to level 39, level - 1 - (level / 5, dropping the fraction) from level 40 to 59, and level - 9 at level 60"
	xpKill = "A kill's XP depends on the creature's level against the character's: more for a creature above the character, less for one below, none at the gray level or below, and an elite gives double a normal creature's. " +
		"The data holds no XP per creature, so give no XP figure for a kill from memory."
)

// xpAbove says how many levels the character is above a quest, or below it.
func xpAbove(d int) string {
	switch {
	case d > 0:
		return fmt.Sprintf("the character is %d level%s above it", d, plural(d))
	case d < 0:
		return fmt.Sprintf("the quest is %d level%s above the character, so its full XP", -d, plural(-d))
	}
	return "the same level"
}

// xpGray is the gray level at some levels, from the same rule the advisor marks a quest gray with.
func xpGray() string {
	var s []string
	for _, p := range []int{10, 20, 30, 40, 50, 60} {
		s = append(s, fmt.Sprintf("level %d: %d", p, route.GreyLevel(p)))
	}
	return "Gray level by character level: " + strings.Join(s, ", ") + "."
}

// xpQuestScale is the share of a quest's XP by how far the character is above it, from the table the advisor scales a quest's XP by.
func xpQuestScale() string {
	var s []string
	for d := 6; d <= 10; d++ {
		sfx := ""
		if d == 10 {
			sfx = " or more"
		}
		s = append(s, fmt.Sprintf("%d levels above%s: %d%%", d, sfx, int(session.Scale(d)*100+0.5)))
	}
	return "Quest XP by level difference: a quest gives its full XP while the character is up to 5 levels above it (up to 4 for a quest under level 10), then " + strings.Join(s, ", ") +
		"; a quest above the character's level gives its full XP, with no bonus. The quest's own XP is not in the data (see the Quest XP rewards line)."
}

// XPFacts is the facts for a question about the gray level, a creature's or quest's difficulty colour, how much XP a kill gives or what a level difference does to XP: the game's rule worked out for the
// character's level or the level the question names, and the line that says the data holds no figure. "" for any other question.
func XPFacts(c character.Character, text string) string {
	if !xpAsked(text) {
		return ""
	}
	text = currentText(text)
	out := []string{xpHead + ". " + xpGray() + " " + xpKill}
	player, mob := xpLevels(c, text)
	if player > 0 {
		l := "For this question: " + xpLadder(player) + "."
		if mob > 0 {
			l += fmt.Sprintf(" A level %d creature or quest is %s for a level %d character.", mob, xpColour(player, mob), player)
		}
		out = append(out, l)
	}
	if mob > 0 && (xpTurnAsk.MatchString(text) || xpStopAsk.MatchString(text)) {
		out = append(out, xpTurnLine(mob))
	}
	if xpQuestWord.MatchString(text) && mob > 0 && player > 0 {
		out = append(out, fmt.Sprintf("A level %d quest gives a level %d character %d%% of its XP (%s).", mob, player, int(session.ScaleFor(player, mob)*100+0.5), xpAbove(player-mob)))
	}
	if xpQuestWord.MatchString(text) || xpGapAsk.MatchString(text) && !xpCreatureWord.MatchString(text) {
		out = append(out, xpQuestScale())
	}
	return strings.Join(out, "\n")
}
