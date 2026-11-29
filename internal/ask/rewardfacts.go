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

// QuestRewardFacts is the facts block of the rewards the player's own game showed, for a reward, faction or
// quest-line question; it comes before the guides and general knowledge. "" for any other question, or when the
// capture holds no quest rewards and the text names no quest line.
func QuestRewardFacts(c character.Character, ds store.DataStore, ix *questie.Index, text string) string {
	text = currentText(text)
	if ds == nil || !rewardAsk.MatchString(text) {
		return ""
	}
	return rewards.Facts(c, ds, ix, text, namedQuests(ds, text))
}
