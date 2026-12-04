package ask

import "regexp"

// What the data does not hold of how a reputation is raised and what a faction's standing buys: the words below only decide when a guide page may be read for a reputation question:
// they state no standing, point count, mob, quest or reward.
var (
	// repGainAsk is a question about raising a reputation: how, how fast, by which mobs, quests or turn-ins.
	repGainAsk = regexp.MustCompile(`(?i)\b(?:rais\w+|gain\w*|earn\w*|grind\w*|farm\w*|increas\w+|build\w* up|boost\w*|improv\w+|speed\w*|fast\w*|quick\w*|best way|(?:cheap|easy|easi(?:er|est)|efficien\w+)|ways? to (?:get|gain|earn|raise|build)|turn ?-?ins?|turn(?:s|ed|ing)? in|hand(?:s|ed|ing)? in)\b|` +
		`\bhow (?:do|can|should|would|could|long|many (?:days|runs|hours|quests))\b[^.?!]{0,30}\b(?:get|reach|become|be|hit|take|need)\b[^.?!]{0,40}\b(?:reputation|rep|standing|friendly|honou?red|revered|exalted)\b|` +
		`\b(?:which|what)\b[^.?!]{0,15}\b(?:mobs?|creatures?|quests?|dungeons?|instances?|items?|kills?|bosses)\b[^.?!]{0,25}\b(?:give|gives|grant|grants|reward|rewards|count|counts)\b|` +
		`\b(?:reputation|rep)\b[^.?!]{0,25}\b(?:from|for|per|in)\b[^.?!]{0,20}\b(?:kills?|quests?|mobs?|dungeons?|instances?|turn ?-?ins?)\b|` +
		`\bhow much (?:reputation|rep)\b[^.?!]{0,50}\b(?:give|gives|gain|gained|get|earn|grant|grants|reward|rewards|per)\b`)
	// repRewardAsk is a question about what a faction sells or gives and the standing it asks: its vendor's goods, its rewards, what a standing unlocks.
	repRewardAsk = regexp.MustCompile(`(?i)\b(?:sells?|sold|buy|purchase|vendors?|quartermasters?|rewards?|unlock\w*|offers?|stocks?)\b|\b(?:what|which)\b[^.?!]{0,30}\b(?:give|gives|grant|grants|get|gets|comes?|come)\b[^.?!]{0,30}\b(?:at|from|with|for)\b[^.?!]{0,20}\b(?:friendly|honou?red|revered|exalted)\b|` +
		`\b(?:friendly|honou?red|revered|exalted)\b[^.?!]{0,40}\b(?:get|gets|give|gives|grant|grants|unlock\w*|opens?|brings?|earns?)\b[^.?!]{0,10}\b(?:me|us|you)\b|` +
		`\b(?:standing|reputation|rep)\b[^.?!]{0,40}\b(?:needs?|needed|require\w*|ask\w*|opens?|opening|gates?|access\w*)\b|\b(?:need|needs|needed|require\w*)\b[^.?!]{0,30}\b(?:friendly|honou?red|revered|exalted|standing)\b[^.?!]{0,30}\b(?:buy|plans?|patterns?|recipes?|enchants?|mounts?|tabards?|items?|reward|use)\b`)
	// repRivalAsk is a question about factions that work against each other: what lowers a reputation (a kill, a quest, a rival's standing), which factions exclude each other and which side may earn which faction.
	repRivalAsk = regexp.MustCompile(`(?i)\b(?:lower\w*|los(?:e|es|ing|t)|drop\w*|decreas\w*|reduc\w*|hurt\w*|damag\w*|harm\w*|penalt\w*|negative|go(?:es)? down|oppos\w+|rival\w*|enem(?:y|ies)|exclusive|exclud\w*|conflict\w*|at the same time|at once|both|either|kill\w*|attack\w*|what happens|guards?|enter)\b|` +
		`\b(?:alliance|horde)\b[^.?!]{0,40}\b(?:can|could|may|able|allowed|possible|get|gets|gain|earn|become|reach|use|work|works|count|counts)\b|\b(?:can|could|may|able|allowed|possible|work|works|count|counts)\b[^.?!]{0,40}\b(?:alliance|horde)\b`)
)

// repGuideAsk is true for a reputation question about how a reputation is raised, what a faction sells at a standing or which factions work against each other: the data holds no faction, no points per kill or quest and no standing an item asks for, so a guide page may be read.
func repGuideAsk(text string) bool {
	t := currentText(text)
	return standingWords.MatchString(t) && (repGainAsk.MatchString(t) || repRewardAsk.MatchString(t) || repRivalAsk.MatchString(t))
}
