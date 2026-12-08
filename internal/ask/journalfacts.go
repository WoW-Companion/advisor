package ask

import (
	"regexp"

	"github.com/WoW-Companion/advisor/internal/dungeons"
)

// journalAsk is a question about what a dungeon holds that the player's DungeonJournal addon lists: its bosses, their loot and its quest lines.
var journalAsk = regexp.MustCompile(`(?i)\b(bosses|boss|drops?|loot|quests?|chains?|breadcrumbs?|pick ?up|entrance|order)\b`)

// journalDungeonFacts is what the player's own DungeonJournal addon says about the dungeon a question names: the bosses in order, each
// one's loot for the character's class and spec, and the dungeon's quest chains. It stands in for the dataset's statement that it holds
// no boss loot, for this dungeon. "" without the addon, for a question that names no dungeon it knows, or one that asks about none of these.
func journalDungeonFacts(cc loaded, text string) string {
	if cc.dj == nil || cc.ds == nil || !journalAsk.MatchString(text) {
		return ""
	}
	name := dungeons.Mentioned(cc.ds, cc.qx, text)
	if name == "" {
		return ""
	}
	p, _, err := dungeons.NamedWith(cc.c, cc.ds, cc.qx, cc.dj, name)
	if err != nil || p == nil || !p.Journal {
		return ""
	}
	facts := p.JournalFacts()
	if facts == "" {
		return ""
	}
	return "Dungeon facts from the player's DungeonJournal addon, which hold for this dungeon whatever the loot line above says of the game data.\n" + facts
}
