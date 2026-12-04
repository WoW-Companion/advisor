package ask

import "regexp"

// Gold versus skill for a profession: when leveling one stops paying, and whether to level it or sell what it yields. The dataset holds vendor prices, recipe skill colours, rank caps
// and gathering skills, and no Auction House price, demand or profit, so no profession can be cut off or ranked by gold from it. The question gets the line that says so and names
// what the data does hold; the guides give the gold advice, and the model may read one when the player allows it.

const profWordRE = `(?:professions?|mining|herbalism|skinning|alchemy|blacksmith\w*|engineering|leatherwork\w*|tailoring|enchanting|cooking|first aid|fishing)`

var (
	// profGoldStopAsk is a question of when to stop leveling a profession, or whether to level it or sell what it yields, with gold, selling or profit in it, the profession named before or after.
	profGoldStopAsk = regexp.MustCompile(`(?i)\b` + profWordRE + `\b[^.?!]{0,70}\b(?:stop\w*|quit\w*|enough|until|worth\w*|bother\w*|instead of|rather than|or (?:just )?sell\w*|keep\b|continue|pay|pays|paying)\b[^.?!]{0,70}\b(?:gold|money|profit\w*|sell\w*|auction|vendor\w*)\b|` +
		`\b(?:stop\w*|quit\w*|enough|until|worth\w*|bother\w*|instead of|rather than|keep\b|continue)\b[^.?!]{0,50}\b` + profWordRE + `\b[^.?!]{0,70}\b(?:gold|money|profit\w*|sell\w*|auction|vendor\w*)\b|` +
		`\b(?:gold|money|profit\w*|sell\w*|auction|vendor\w*)\b[^.?!]{0,60}\b(?:stop\w*|quit\w*|enough|until|worth\w*|bother\w*|instead of|rather than|keep\b|continue)\b[^.?!]{0,50}\b` + profWordRE + `\b|` +
		`\b(?:level\w*|train\w*|skill\w*)\b[^.?!]{0,40}\b` + profWordRE + `\b[^.?!]{0,30}\bor\b[^.?!]{0,20}\b(?:sell\w*|vendor\w*)\b`)
	// profGoldPickAsk is a question of which profession to take or level for gold.
	profGoldPickAsk = regexp.MustCompile(`(?i)\b(?:which|what|best|good|top)\b[^.?!]{0,30}\bprofessions?\b[^.?!]{0,50}\b(?:gold|money|profit\w*|rich|earn\w*|sell\w*)\b|\bprofessions?\b[^.?!]{0,30}\b(?:for|to make|to earn|that make)\b[^.?!]{0,10}\b(?:gold|money|profit\w*)\b`)
	// profGoldNot is a question the line does not answer: what a craft or an item sells for, or a trainer's price.
	profGoldNot = regexp.MustCompile(`(?i)\bhow much (?:gold|money|does|do|is|will|would)\b[^.?!]{0,30}\b(?:cost|train\w*|learn\w*|recipe|pattern)\b|\bcosts? (?:me )?(?:to )?(?:train|learn)\b`)
)

const profGoldFact = "Profession gold and skill: the game data does not say when a profession stops being worth leveling for gold, whether to level a profession or sell what it yields, or which profession earns the most: " +
	"it holds vendor prices only (no Auction House price, demand or profit), so none can be cut off or ranked by gold. Say so; give no skill level to stop at and no gold figure from memory. " +
	"What the data does hold: each recipe's skill-up colours (a recipe stops raising skill once it turns grey, so a rank's route ends where its recipes do), the rank cap a profession is held at until the next rank is trained, " +
	"what a craft's materials cost a vendor and what the item sells for to a vendor, and the skill a gathering node needs. Leveling a gathering profession costs no materials; a crafting profession spends them on every skill-up."

// profGoldFacts is the profession gold and skill line when the question asks it.
func profGoldFacts(text string) []string {
	if profGoldNot.MatchString(text) || !profGoldStopAsk.MatchString(text) && !profGoldPickAsk.MatchString(text) {
		return nil
	}
	return []string{profGoldFact}
}
