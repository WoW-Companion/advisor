package ask

import "regexp"

// QKind is what a question is about: the character's own state, the game world, or both.
type QKind int

const (
	// Personal questions are about this character (bags, gear, level, quest log, plan, money, what next):
	// the capture and plan answer them, with no web search.
	Personal QKind = iota
	// World questions are about the game (where, how to get, what drops, which quest, trainers, vendors):
	// the web is searched first.
	World
	// Mixed questions need a world fact and the character's own state.
	Mixed
)

func (k QKind) String() string { return [...]string{"personal", "world", "mixed"}[k] }

// personalCue marks a question about the character's own state or position.
var personalCue = regexp.MustCompile(`(?i)\b(?:my|mine|near me|around me|close to me|i have|i've|i am|i'm|am i|do i have|should i do|what now|what next|next step|what do i need)\b|\b(?:bags?|inventory|quest log|my plan|gold|money)\b|\bwhat should i (?:do|work on|focus)\b`)

// worldCue marks a question about the game itself.
var worldCue = regexp.MustCompile(`(?i)\bwhere\b.*\b(?:is|are|can|do|does|find|buy|train|learn|get|farm|drop\w*)\b|\bhow\b.*\b(?:do|to|can)\b.*\b(?:get|go|reach|travel|enter|level|train|learn|farm|unlock|start|finish|do)\b|\b(?:drops?|dropped|trainers?|vendors?|sells?|reputations?|factions?|dungeons?|raids?|zones?|quests?|flight paths?|portals?|boats?|zeppelins?|entrances?|spawns?|bosses|capital|capitals)\b|\bwhich\b.*\b(?:quest|faction|zone|dungeon|vendor|trainer|boss|item)\b|\bwhat\b.*\b(?:drops?|sells?|teaches|gives|rewards?)\b`)

// KindOf classifies a question by rules: a world cue and a personal cue make it Mixed. A question with
// neither is World only when the old data-gap rules (WebGap) say the facts cannot answer it, else Personal.
func KindOf(text string) QKind {
	text = currentText(text)
	p, w := personalCue.MatchString(text), worldCue.MatchString(text)
	switch {
	case p && w:
		return Mixed
	case w:
		return World
	case p:
		return Personal
	}
	if WebGap(text, "") {
		return World
	}
	return Personal
}

// SearchesFirst reports whether a question of kind k is answered from a web search first.
func (k QKind) SearchesFirst() bool { return k != Personal }

// DisagreementRule is added to the prompt of a world or mixed answer: the capture owns the character's
// state, the web owns world facts, and a disagreement follows the web with one short line.
const DisagreementRule = " Our data and the character's capture are context. The capture is the authority for the character's own state (level, skills, bags, gear, quests, position). " +
	"The web is the authority for world facts: quests, locations, trainers, vendors, dungeons and anything Forever changed. " +
	"When a web page and our data disagree on a world fact, answer with the web and say so in one short line (\"Our data differs: ...\"). " +
	"Name your sources, and say plainly when the search found nothing solid instead of guessing. "
