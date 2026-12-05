package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/provider"
)

// Web search fills the gaps in the player's own data. It runs in the player's own AI client (the provider's
// server-side search for an Anthropic API client, Claude Code's WebSearch, Gemini CLI's google_web_search),
// only when the facts cannot answer, and nothing it finds is stored.

// MaxWebSearches is how many searches one answer may make.
const MaxWebSearches = 3

// ForeverSources are the sites the answer is ranked toward, best first; the prompt tells the model to
// prefer them and to say so when only a Classic or retail page answers.
var ForeverSources = []string{
	"wowhead.com/forever",
	"icy-veins.com/wow-forever",
	"wow-professions.com",
	"mobalytics.gg",
	"method.gg",
	"the official Blizzard forums (us.forums.blizzard.com)",
	"reddit.com/r/wowforever",
}

// CanSearch reports whether the client that will answer can search the web by itself: an Anthropic API
// client, Claude Code or Gemini CLI.
func CanSearch(cfg Config) bool {
	if cfg.API != nil {
		_, ok := cfg.API.Adapter.(provider.Anthropic)
		return ok
	}
	n := ClientName(cfg.Command)
	return n == "claude" || n == "gemini"
}

// webMissRE are questions about content the data tends to miss and Forever changed: a new zone or dungeon,
// how to reach a zone, a faction choice, where an item comes from.
var webMissRE = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(new|added|changed|different)\b.*\b(zones?|dungeons?|raids?|quests?|areas?|instances?)\b`),
	regexp.MustCompile(`(?i)\b(zones?|dungeons?|raids?|areas?)\b.*\b(new|added|changed|different)\b`),
	regexp.MustCompile(`(?i)\bhow\b.*\b(do i|to|can i)\b.*\b(get|go|reach|travel|run|fly|enter)\b.*\b(to|into)\b`),
	regexp.MustCompile(`(?i)\b(entrance|portal|boat|zeppelin|flight path|flightpath)\b.*\b(to|for|where)\b`),
	regexp.MustCompile(`(?i)\bwhere\b.*\b(is|are|find)\b.*\b(zone|dungeon|raid|entrance|portal)\b`),
	regexp.MustCompile(`(?i)\bwhere\b.*\b(does|do|can|to)\b.*\b(item|gear|piece|weapon|trinket|ring|cloak|boots|helm|staff|sword|dagger|bow)\b`),
	regexp.MustCompile(`(?i)\b(is|are)\b.*\b(in|on)\b.*\b(wow )?forever\b`),
}

// whereAsk is a question about where something is or how to get there (not about its bosses or loot).
var whereAsk = regexp.MustCompile(`(?i)\bwhere\b|\b(?:entrance|located|location|find)\b|\bhow\b.*\b(?:get|go|reach|travel|run|fly|enter)\b|\b(?:directions?|route|way)\b.*\bto\b`)

// verifiedEntrance is a dungeon fact with the entrance zone and its coordinates: Questie's "entrance in Stranglethorn Vale (41.5, 62.2)"
// or the dataset's position line.
var verifiedEntrance = regexp.MustCompile(`entrance in [^;)(]+ \(\d+\.\d, \d+\.\d\)|` + regexp.QuoteMeta(dungeons.EntrancePosition))

// WebGap reports whether the facts cannot answer the question: a dataset gap or lookup (GuideLookup), or
// something the data misses (webMissRE). A travel question the facts already routed is answered.
func WebGap(text, facts string) bool {
	if GuideLookup(text) {
		return true
	}
	if strings.Contains(facts, dungeons.UnverifiedEntrance) && whereAsk.MatchString(text) {
		return true // the data only guesses the dungeon's entrance: search, whatever route the facts hold
	}
	text = currentText(text)
	for _, re := range webMissRE {
		if re.MatchString(text) {
			if verifiedEntrance.MatchString(facts) {
				return false // the dungeon's entrance zone and coordinates are verified: the facts answer where it is
			}
			return !strings.Contains(facts, "Travel route (from the advisor's travel engine)") || strings.Contains(facts, "cannot place the destination")
		}
	}
	return false
}

// factsOf is the pre-fetched facts block of a prompt, "" when it has none.
func factsOf(prompt string) string {
	const open = "already fetched: answer from them and call a tool only for something they lack.\n---\n"
	i := strings.Index(prompt, open)
	if i < 0 {
		return ""
	}
	rest := prompt[i+len(open):]
	if j := strings.LastIndex(rest, "\n---\n\nQuestion: "); j >= 0 {
		return rest[:j]
	}
	return rest
}

// searchFor reports whether the answer to q searches the web: the player's setting is on, the client can,
// and the question is about the world or both (KindOf). Personal questions never search. The Check guides button never searches.
func (c Config) searchFor(q Question, prompt string) bool {
	return c.Guides && !q.Icy && CanSearch(c) && KindOf(q.Text).SearchesFirst()
}

// SearchFor is searchFor for callers outside the package.
func (c Config) SearchFor(q Question, prompt string) bool { return c.searchFor(q, prompt) }

// WebSearchTool is the provider tool an API client is offered when searching: three searches an answer, the
// whole web (Forever sources are ranked first by the prompt, not by a domain filter, as a filter would
// hide the Classic and retail pages the answer may fall back on).
func WebSearchTool() *provider.WebSearch { return &provider.WebSearch{MaxUses: MaxWebSearches} }

// SearchRule is added to the prompt when the model may search the web.
const SearchRule = " This is a question about the game world: search the web first (where something is, how to reach or do it, what drops it, which quest, a trainer, a vendor, a faction choice, " +
	"anything Forever changed), at most 3 searches, before you answer." + DisagreementRule + " Rank WoW Forever pages first: wowhead.com/forever, icy-veins.com/wow-forever, wow-professions.com, " +
	"mobalytics.gg, method.gg, the official Blizzard site and forums, reddit.com/r/wowforever. Use a Classic or retail page only when nothing Forever-specific answers, and then say the page is for Classic or retail and may differ. " +
	"Never contradict the character's own state from the capture. Paraphrase every page and quote at most one short phrase per source. " +
	"The sources, the search count and the \"Tactics: web\" line are added under your answer for you; do not write them. "

// withSearchRule puts SearchRule before the answer-format rule, after the guide rule.
func withSearchRule(p string) string {
	if i := strings.Index(p, " "+FormatRule); i >= 0 {
		return p[:i] + SearchRule + p[i+1:]
	}
	if i := strings.LastIndex(p, "\n\nQuestion: "); i >= 0 {
		return p[:i] + SearchRule + p[i:]
	}
	return p + SearchRule
}

// SearchNote is the small per-answer note shown when search ran: "searched the web: 2 searches".
func SearchNote(n int) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return "searched the web: 1 search"
	}
	return fmt.Sprintf("searched the web: %d searches", n)
}

// cleanTitle is a cited page's title as one short plain line, its address when it has none.
func cleanTitle(t, rawURL string) string {
	t = strings.Join(strings.Fields(strings.NewReplacer("[", "(", "]", ")").Replace(t)), " ")
	if r := []rune(t); len(r) > 90 {
		t = string(r[:90])
	}
	if t == "" {
		t = rawURL
	}
	return t
}

// MergeSources is a and b together, in order, without a repeated address.
func MergeSources(a, b []Source) []Source {
	out := append([]Source(nil), a...)
	for _, s := range b {
		dup := false
		for _, o := range out {
			dup = dup || o.URL == s.URL
		}
		if !dup {
			out = append(out, s)
		}
	}
	return out
}
