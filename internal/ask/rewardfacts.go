package ask

import (
	"regexp"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/rewards"
	"github.com/WoW-Companion/advisor/internal/store"
)

// rewardAsk is a reward, faction or "which line" question: what a quest or line gives, which line ends better,
// which faction a quest builds.
var rewardAsk = regexp.MustCompile(`(?i)\brewards?\b|\bwhat (?:does|do|will|would)\b.{0,40}\b(?:give|gives|offer|offers)\b|\bfinal (?:quest|reward)\b|\b(?:quest ?lines?|quest chains?|questlines?)\b|\bfactions?\b|\breputation\b|\bwhich (?:line|chain)\b`)

// rewardChoiceAsk is a question of which item to take from a quest that does not use the word reward: "which item should I choose from the quest", "what should I pick when I turn in",
// "which turn-in item is better". It names the quest or its turn-in beside a verb of choosing, or a quest item beside a word of better. rewardChoiceNot is a quest named as a giver, a log or a chain,
// where nothing is chosen.
var (
	rewardChoiceAsk = regexp.MustCompile(`(?i)\b(?:pick|choose|chose|take|select|grab|go with)\b[^.?!]{0,40}\b(?:from|off|out of|of|in)\b[^.?!]{0,10}\b(?:the |this |that |my |a )?(?:quest|turn-?\s?in|hand-?\s?in)\b|` +
		`\b(?:pick|choose|take|select)\b[^.?!]{0,25}\b(?:when|as|after|while|before)\b[^.?!]{0,15}\b(?:turn(?:ing)?|hand(?:ing)?)[- ]?in\b|` +
		`\b(?:choices?|options?|picks?|items?|one)\b[^.?!]{0,25}\b(?:at|on|when|for)\b[^.?!]{0,10}\b(?:turn-?\s?in|hand-?\s?in)\b|\b(?:turn-?\s?in|hand-?\s?in)\b[^.?!]{0,10}\b(?:items?|choices?|options?|picks?)\b|` +
		`\bquest (?:items?|gear|loot|pieces?)\b[^.?!]{0,20}\b(?:upgrade|better|best|worth|take|pick|choose)\b`)
	rewardChoiceNot = regexp.MustCompile(`(?i)\bquest (?:givers?|logs?|chains?|lines?|hubs?|areas?|zones?)\b`)
)

// QuestRewardFacts is the facts block of the rewards the player's own game showed, for a reward, faction or
// quest-line question; it comes before the guides and general knowledge. "" for any other question, or when the
// capture holds no quest rewards and the text names no quest line.
func QuestRewardFacts(c character.Character, ds store.DataStore, ix *questie.Index, text string) string {
	text = currentText(text)
	if ds == nil || !rewardAsk.MatchString(text) && !(rewardChoiceAsk.MatchString(text) && !rewardChoiceNot.MatchString(text)) {
		return ""
	}
	return rewards.Facts(c, ds, ix, text, namedQuests(ds, text))
}
