package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
)

// hearthReadyAsk is a hearthstone question the capture answers for the character: whether it is ready, how long is left, how long the whole wait is, or whether the character has one.
var hearthReadyAsk = regexp.MustCompile(`(?i)\b(?:cooldowns?|cool down|cds?|timer|ready|how (?:often|soon|long)|again|reuse\w*|on cooldown|do i (?:have|still have)|did i (?:lose|lost)|where (?:is|am|does)|bound|bind)\b`)

// HearthstoneFacts is what the capture holds of the character's own hearthstone for a question about it: the place it is bound to, whether the
// character has one, whether it is ready or how long is left (the captured wait aged to now), and the whole wait the capture recorded. The game
// data holds none of this, so a capture without the fields says so and gives no figure. "" for any other question.
func HearthstoneFacts(c character.Character, text string, now int64) string {
	if !hearthstoneAsk.MatchString(text) || !hearthReadyAsk.MatchString(text) {
		return ""
	}
	var parts []string
	if h := strings.TrimSpace(c.Hearth); h != "" {
		parts = append(parts, "bound to "+h)
	} else {
		parts = append(parts, "no bind place captured")
	}
	switch wait, usable := c.HearthWait(now); {
	case c.HearthHave != nil && !*c.HearthHave:
		parts = append(parts, "no hearthstone in the bags")
	case c.HearthReadyIn == nil:
		parts = append(parts, "whether it is ready was not captured")
	case !usable:
		parts = append(parts, "not usable: no bind place")
	case wait == 0:
		parts = append(parts, "ready now")
	default:
		parts = append(parts, fmt.Sprintf("ready in about %d minutes", (wait+59)/60))
	}
	if c.HearthCD != nil && *c.HearthCD > 0 {
		parts = append(parts, fmt.Sprintf("the whole cooldown it recorded is %d minutes", *c.HearthCD/60))
	}
	return "The character's own hearthstone (from the capture; the game data holds none): " + strings.Join(parts, "; ") + ". Quote only these; add no cooldown, cast time or rule from memory."
}
