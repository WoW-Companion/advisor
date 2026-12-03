package ask

import "regexp"

// What the data does not hold of how a reputation is raised and what a faction's standing buys: the words below only decide when a guide page may be read for a reputation question:
// they state no standing, point count, mob, quest or reward.
var (
	// repGainAsk is a question about raising a reputation: how, how fast, by which mobs, quests or turn-ins.
	repGainAsk = regexp.MustCompile(`(?i)\b(?:rais\w+|gain\w*|earn\w*|grind\w*|farm\w*|increas\w+|build\w* up|boost\w*|improv\w+|speed\w*|fast\w*|quick\w*|best way|turn ?-?ins?|turn(?:s|ed|ing)? in|hand(?:s|ed|ing)? in)\b|` +
		`\bhow (?:do|can|should|would|could|long|many (?:days|runs|hours|quests))\b[^.?!]{0,30}\b(?:get|reach|become|be|hit|take|need)\b[^.?!]{0,40}\b(?:reputation|rep|standing|friendly|honou?red|revered|exalted)\b|` +
		`\b(?:which|what)\b[^.?!]{0,15}\b(?:mobs?|creatures?|quests?|dungeons?|instances?|items?|kills?|bosses)\b[^.?!]{0,25}\b(?:give|gives|grant|grants|reward|rewards|count|counts)\b|` +
		`\b(?:reputation|rep)\b[^.?!]{0,25}\b(?:from|for|per|in)\b[^.?!]{0,20}\b(?:kills?|quests?|mobs?|dungeons?|instances?|turn ?-?ins?)\b|` +
		`\bhow much (?:reputation|rep)\b[^.?!]{0,50}\b(?:give|gives|gain|gained|get|earn|grant|grants|reward|rewards|per)\b`)
	// repRewardAsk is a question about what a faction sells or gives and the standing it asks: its vendor's goods, its rewards, what a standing unlocks.
	repRewardAsk = regexp.MustCompile(`(?i)\b(?:sells?|sold|buy|purchase|vendors?|quartermasters?|rewards?|unlock\w*|offers?|stocks?)\b|\b(?:what|which)\b[^.?!]{0,30}\b(?:give|gives|grant|grants|get|gets|comes?|come)\b[^.?!]{0,30}\b(?:at|from|with|for)\b[^.?!]{0,20}\b(?:friendly|honou?red|revered|exalted)\b|` +
		`\bstanding\b[^.?!]{0,30}\b(?:need|needs|needed|require\w*|ask\w*)\b|\b(?:need|needs|needed|require\w*)\b[^.?!]{0,30}\b(?:friendly|honou?red|revered|exalted|standing)\b[^.?!]{0,30}\b(?:buy|plans?|patterns?|recipes?|enchants?|mounts?|tabards?|items?|reward|use)\b`)
)

// repGuideAsk is true for a reputation question about how a reputation is raised or what a faction sells at a standing: the data holds no faction, no points per kill or quest and no standing an item asks for, so a guide page may be read.
func repGuideAsk(text string) bool {
	t := currentText(text)
	return standingWords.MatchString(t) && (repGainAsk.MatchString(t) || repRewardAsk.MatchString(t))
}
