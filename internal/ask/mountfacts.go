package ask

import (
	"regexp"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/mount"
)

// mountGoalAsk is a question about the character's first mount: when, how much, where to learn it, how close they are.
var mountGoalAsk = regexp.MustCompile(`(?i)\b(?:when|how (?:soon|close|far)|how much|what|where|who)\b[^.?!]{0,40}\b(?:mount|riding|ride|horse)\b|\b(?:mount|riding)\b[^.?!]{0,30}\b(?:cost|price|trainer|goal|gold|level)\b|\blearn(?:ing)? to ride\b|\bhow close am i to my mount\b`)

// MountGoalFacts is the character's own first-mount numbers and their race's riding trainer, for a question about the mount: the cost at
// their standing, the gold they hold, what is missing and where it is learned, plus one line on level 60 riding. "" when the character
// has no mount goal (under level 30, riding known, or the capture lists no skills) or the question is about something else.
func MountGoalFacts(c character.Character, text string) string {
	if !mountGoalAsk.MatchString(text) {
		return ""
	}
	st := mount.Of(c, nil)
	if st.Kind == mount.None {
		return ""
	}
	return "The character's own first mount (from the capture and the advisor's riding table; answer from these numbers and name this trainer, no other NPC from memory): " + st.Answer(c.Name)
}
