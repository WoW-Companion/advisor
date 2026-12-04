package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// Questions the dataset cannot answer: what a quest line finally rewards, which of two factions to
// pick, what a reputation vendor sells. For these the model may read the WoW Forever guides (Icy Veins
// and Wowhead) by itself, when the player's setting allows it.
var guideGapRE = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(quest ?lines?|quest chains?|questlines?)\b.*\b(reward|best|better|which|pick|choose|final|worth)`),
	regexp.MustCompile(`(?i)\b(reward|best|better|which|pick|choose|final|worth)\b.*\b(quest ?lines?|quest chains?|questlines?)\b`),
	regexp.MustCompile(`(?i)\bfactions?\b.*\b(which|best|better|pick|choose|between|join|side with|reward|worth)\b`),
	regexp.MustCompile(`(?i)\b(which|best|better|pick|choose|between|join|side with|worth)\b.*\bfactions?\b`),
	regexp.MustCompile(`(?i)\b(rep|reputation)\b.*\b(vendors?|rewards?|sells?|recipes?|honou?red|revered|exalted)\b`),
	regexp.MustCompile(`(?i)\b(vendors?|rewards?)\b.*\b(rep|reputation)\b`),
	// A clan or side is a faction too, and a vendor is named with the standing it needs.
	regexp.MustCompile(`(?i)\b(clans?|side with)\b.*\b(which|best|better|pick|choose|between|join|or|worth|reward)\b`),
	regexp.MustCompile(`(?i)\b(which|best|better|pick|choose|between|join|worth)\b.*\bclans?\b`),
	regexp.MustCompile(`(?i)\b(vendors?|quartermasters?|sells?|buy)\b.*\b(friendly|honou?red|revered|exalted)\b`),
	regexp.MustCompile(`(?i)\b(friendly|honou?red|revered|exalted)\b.*\b(vendors?|quartermasters?|sells?|buy|rewards?)\b`),
	regexp.MustCompile(`(?i)\b(reputation|rep)\b.*\b(first|better|best|worth|or)\b`),
}

// GuideGap reports whether the question is of a kind our data has no rows for (quest-line final rewards,
// faction or reputation choices, reputation vendor goods).
func GuideGap(text string) bool {
	text = currentText(text)
	for _, re := range guideGapRE {
		if re.MatchString(text) {
			return true
		}
	}
	return false
}

// currentText is the player's own question, without the chat history put before it.
func currentText(text string) string {
	if i := strings.LastIndex(text, currentMarker); i >= 0 {
		return text[i+len(currentMarker):]
	}
	return text
}

// GuideGapFacts is the facts line that tells the model the dataset has a hole for this question; "" for
// any other.
func GuideGapFacts(text string) string {
	if !GuideGap(text) {
		return ""
	}
	return "Dataset gap: our data has no quest-reward rows and no faction-vendor reputation rows, so it cannot say what a quest line finally rewards, " +
		"except the rewards listed above as seen in the player's own game, which come first and which a guide only fills the gaps of; " +
		"what a faction's vendor sells, or which faction to pick. Do not guess it; weigh the character's class, spec and professions above against what the guides say."
}

// guidesFor reports whether the answer to q may read guide pages: the player pressed Check guides, or
// the setting is on, the client can browse and the question is one the data cannot answer.
func (c Config) guidesFor(q Question) bool {
	return q.Icy || (c.Guides && CanBrowse(c) && (GuideLookup(q.Text) || c.placeMiss(q) || c.dataGuide(q)))
}

// dataGuide is true for a question whose facts the dataset holds part of, and a guide page the rest: whether a quest named by its title is an elite or a group quest (see NamedQuestGroupGuide), what a cooked dish gives, named by a Cooking recipe of the dataset (see DishBuffGuide),
// where a named fish is caught, of which the data's fishing reports cover a few zones (see FishCatchGuide), and what a dungeon boss the dataset names drops, of which it holds no table (see BossLootGuide).
func (c Config) dataGuide(q Question) bool {
	text := currentText(q.Text)
	if !consumableEffectAsk.MatchString(text) && !catchAsk.MatchString(text) && !recipeSourceAsk.MatchString(text) && !questGroupLoose.MatchString(text) && !bossLootAsked(text) {
		return false
	}
	var ds store.DataStore
	if cc, ok := load(c, q.Character); ok {
		ds = cc.ds
	} else if c.Dataset != "" {
		ds = store.NewDir(c.Dataset)
	}
	return DishBuffGuide(ds, text) || FishCatchGuide(ds, text) || RecipeSourceGuide(ds, text) || NamedQuestGroupGuide(ds, text) || BossLootGuide(ds, text)
}

// GuideRule is added to the prompt when the model may look guides up by itself.
const GuideRule = " Our facts come first. Only when they cannot answer (a quest line's final rewards, a faction or reputation choice, what a reputation vendor sells, " +
	"where an item comes from when the facts give no source, which dungeon drops suit a class, where to farm a material at a skill level, where a recipe is learned, " +
	"or the steps of a class quest, a quest's XP, where a rare or an elite stands, what an item set gives, the skill an ore or herb node needs, the rules of group loot, or a zone, place, dungeon or NPC the facts say is not in the data) read the WoW Forever guides with guide_fetch or your web fetch tool, at most 3 pages after the search (4 fetches): " +
	"search https://www.wowhead.com/forever/search?q=<words>, then open the best news, quest, item or npc page (for a which-of-two question, a news article or guide titled with both options); Icy Veins pages at icy-veins.com/wow-forever/ are allowed too. " +
	"Fetch nothing else, and nothing when the facts already answer. For a faction or quest-line choice, weigh the character's class, spec and professions from the facts " +
	"and say which pick fits them. Keep our facts over a page that differs. Paraphrase every page and quote at most one short phrase per source. " +
	"The sources and the \"Tactics: guides\" line are added under your answer for you; do not write them. "

// withGuideRule puts GuideRule before the answer-format rule of the prompt.
func withGuideRule(p string) string {
	if i := strings.Index(p, " "+FormatRule); i >= 0 {
		return p[:i] + GuideRule + p[i+1:]
	}
	if i := strings.LastIndex(p, "\n\nQuestion: "); i >= 0 {
		return p[:i] + GuideRule + p[i:]
	}
	return p + GuideRule
}

// GuidesFor is guidesFor for callers outside the package (the guide audit).
func (c Config) GuidesFor(q Question) bool { return c.guidesFor(q) }
