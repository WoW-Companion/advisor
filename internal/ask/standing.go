package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
)

// standingWords make a question one about reputation: a faction's standing, what a standing unlocks, or how to earn it.
var standingWords = regexp.MustCompile(`(?i)\b(reputations?|reps?|standings?|friendly|honou?red|revered|exalted|unfriendly|hostile|hated|grind(?:ing)? reps?|renown|at war)\b|` + factionUnlockAsk + `|` + pvpRepRewardAsk)

// factionUnlockAsk is a question about what a faction gives or asks without the word reputation: a faction named beside unlocking its quartermaster,
// buying its goods, or being liked by it ("how do I unlock the Timbermaw Hold quartermaster", "can I buy the Thorium Brotherhood plans", "how do I get
// Stormwind guards to like me again"). A city or race faction (Stormwind, Orgrimmar) counts only beside the words about being liked or a discount,
// since a city's name is in a great many other questions.
const factionUnlockAsk = `\b(?:argent dawn|timbermaw|cenarion circle|thorium brotherhood|hydraxian waterlords|zandalar tribe|brood of nozdormu|bloodsail buccaneers|steamwheedle cartel|ravenholdt|wintersaber|frostwolf clan|stormpike guard|warsong outriders|silverwing sentinels|league of arathor|the defilers|shen'?dralar)\b[^.?!]{0,60}\b(?:quartermasters?|unlock\w*|lik(?:e|ed|es)|favou?r|discounts?|plans?|patterns?|recipes?|buy|sells?|vendors?|tabards?|insignia|commission|valor|rewards?|turn ?-?ins?|turn(?:s|ed|ing)? in|hand(?:s|ed|ing)? in|donat\w+|attack\w*|hostile|enem(?:y|ies)|kill\w*|help\w*|anger\w*|hat(?:e|ed|es))\b|` +
	`\b(?:quartermasters?|unlock\w*|discounts?|buy|sells?|vendors?|lik(?:e|ed) by|turn(?:s|ed|ing)? in|hand(?:s|ed|ing)? in)\b[^.?!]{0,50}\b(?:argent dawn|timbermaw|cenarion circle|thorium brotherhood|hydraxian waterlords|zandalar tribe|brood of nozdormu|bloodsail buccaneers|steamwheedle cartel|ravenholdt)\b|` +
	`\b(?:stormwind|ironforge|darnassus|gnomeregan(?: exiles)?|orgrimmar|thunder bluff|undercity|darkspear(?: trolls)?)\b[^.?!]{0,40}\b(?:lik(?:e|ed|es) me|liked by|discounts?|guards?|quartermasters?|unlock\w*)\b|` +
	`\b(?:lik(?:e|ed) by|discounts?|unlock\w*)\b[^.?!]{0,30}\b(?:stormwind|ironforge|darnassus|gnomeregan|orgrimmar|thunder bluff|undercity|darkspear)\b`

// pvpRepRewardAsk names a battleground faction's reputation reward without the faction: the Alterac Valley mounts and the battleground battle tabards (Exalted or Honored rewards).
const pvpRepRewardAsk = `\b(?:stormpike battle charger|horn of the frostwolf howler|frostwolf howler|(?:\w+ )?battle tabards?(?: of the \w+)?)\b`

// standingLadderAsk is a question about the ladder itself: the standings in order, the points a standing or the next one needs, the points between two standings, the cap.
var standingLadderAsk = regexp.MustCompile(`(?i)\b(?:how (?:much|many)|what(?:'s| is| are)?)\b[^.?!]{0,40}\b(?:reputation|rep|points?|standing)\b[^.?!]{0,60}\b(?:neutral|friendly|honou?red|revered|exalted|next (?:standing|level|rank)|each (?:standing|level|rank)|to (?:reach|get|hit|go from|rank up)|cap|max(?:imum)?)\b|` +
	`\b(?:reputation|rep|standing)s? (?:levels?|ranks?|tiers?|ladder|thresholds?|brackets?|steps?)\b|\b(?:levels?|ranks?|tiers?|stages?) of (?:reputation|rep|standing)\b|` +
	`\b(?:reputation|rep|standing)s?\b[^.?!]{0,30}\b(?:cap|maximum|max|limit)\b|\b(?:neutral|friendly|honou?red|revered) (?:to|until|->) (?:friendly|honou?red|revered|exalted)\b|` +
	`\b(?:hated|hostile|unfriendly|neutral|friendly|honou?red|revered|exalted)\b[^.?!]{0,30}\b(?:in order|order)\b|\bhow many (?:standings|reputation (?:levels|ranks))\b|` +
	// The ends and the neighbours of the ladder: the highest or lowest standing, what comes after or before one, whether Exalted is the most.
	`\b(?:highest|top|maximum|max|lowest|final|last|worst)\b[^.?!]{0,15}\b(?:reputation|rep|standing)(?: (?:standing|rank|level))?s?\b|\b(?:comes?|is|are|was)\b[^.?!]{0,10}\b(?:after|before|below|above|under|over|next to)\b[^.?!]{0,6}\b(?:hated|hostile|unfriendly|neutral|friendly|honou?red|revered|exalted)\b|\bexalted\b[^.?!]{0,25}\b(?:max|maximum|highest|top|cap|last|final)\b|\b(?:reputation|rep|standing)s? (?:level|rank|standing)s? (?:is |are )?(?:below|above|after|before)\b|` +
	// The order of the standings, and a standing asked beside a figure of points ("is Exalted 43000 points").
	`\b(?:order|sequence|progression)\b[^.?!]{0,25}\b(?:reputations?|reps?|standings?)\b|\b(?:reputations?|reps?|standings?)\b[^.?!]{0,20}\b(?:order|sequence|progression)\b|` +
	`\b(?:hated|hostile|unfriendly|neutral|friendly|honou?red|revered|exalted)\b[^.?!]{0,30}\b\d[\d,.]*k?\s*(?:points?|rep|reputation)\b|\b\d[\d,.]*k?\s*(?:points?|rep|reputation)\b[^.?!]{0,30}\b(?:hated|hostile|unfriendly|neutral|friendly|honou?red|revered|exalted)\b|` +
	// The standings named or listed, lowest to highest: "what are the standings called".
	`\b(?:reputation )?(?:standings?|levels|ranks|tiers)\b[^.?!]{0,30}\b(?:called|named|names?)\b|\b(?:reputation )?standings?\b[^.?!]{0,40}\b(?:lowest|worst|bottom)\b[^.?!]{0,15}\bto\b[^.?!]{0,10}\b(?:highest|best|top)\b`)

// NoStandingGrindFacts is said for a reputation question: the game data holds no faction, no standing a vendor or an item asks for and
// no reputation grind route, so the advisor names none.
const NoStandingGrindFacts = "Reputation: the game data holds no faction reputation, no standing that an item, vendor or recipe asks for, and no reputation grind route. " +
	"Say so for any such part of the question; never name a standing an item needs, a number of points a quest or kill gives, or a grind route from memory. " +
	"It holds no rivalry between factions either (which faction another one's kills or quests lower, which factions exclude each other, which side may earn one): name none from memory."

// StandingFacts is the reputation section of the facts for a reputation question: the player's own standing and points to the next
// standing for every faction the question names (or for every captured faction when it names none, up to maxStandings), and what the
// game data does not hold. "" for a question that is not about reputation.
func StandingFacts(c character.Character, text string) string {
	if !standingWords.MatchString(text) {
		return ""
	}
	var b strings.Builder
	b.WriteString(NoStandingGrindFacts + "\n")
	if standingLadderAsk.MatchString(text) {
		b.WriteString(character.StandingLadder() + "\n")
	}
	if named := c.ReputationsNamed(text); len(named) > 0 {
		if len(named) == 1 {
			if p := named[0].Progress(); p != "" {
				b.WriteString("The character's standing (from the capture): " + p + ".\n")
			}
		} else {
			b.WriteString("The character's standing with the factions the question names (from the capture):\n")
			for _, r := range named {
				if p := r.Progress(); p != "" {
					b.WriteString("- " + p + "\n")
				}
			}
		}
		return strings.TrimRight(b.String(), "\n")
	}
	if len(c.Reputations) == 0 {
		b.WriteString("The character's reputations were not captured, so their standing with any faction is not known.")
		return b.String()
	}
	n := 0
	for _, r := range c.Reputations {
		if p := r.Progress(); p != "" && n < maxStandings {
			b.WriteString("- " + p + "\n")
			n++
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// maxStandings caps the factions listed when a reputation question names none.
const maxStandings = 8
