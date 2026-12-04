package ask

import "regexp"

// The level-cap preparation question: what to do, get or learn before or at the top level ("what should I do before level 60", "how do I prepare for Molten Core", "what do I need to get ready
// for level 60", "level 60 checklist"). The dataset holds no such list; the riding, attunement, resistance and consumable parts of it each have a line of their own.

// levelCapMark is the top level in the words a player uses: level 60, at 60, hitting 60, the level cap, max level, end game.
const levelCapMark = `(?:\b(?:levell?|lvl|lv)\.? ?60\b|\b(?:at|to|hit|hits|hitting|reach|reaches|reaching|before|by|until|once|when|after) (?:levell?\.? ?)?60\b|\b(?:level cap|max(?:imum)? level|max level|end ?game|capped)\b)`

// levelCapPrep is the words of getting ready: prepare, get ready, checklist, first things, what to do.
const levelCapPrep = `(?:\bprepar\w*|\bprep\b|\bget(?:ting)? ready\b|\bready for\b|\bcheck ?list\b|\bfirst things?\b|\bdo first\b|\bshould i do\b|\bneed to do\b|\bto-?do list\b)`

// raidName is a raid a level 60 prepares for.
const raidName = `(?:raids?|raiding|molten core|onyxia|blackwing lair|zul'?gurub|ruins of ahn'?qiraj|temple of ahn'?qiraj|ahn'?qiraj|naxxramas|\bmc\b|\bbwl\b|\bzg\b|\baq ?(?:20|40)\b)`

// levelCapPrepAsk is a question about getting ready for the level cap or for a raid.
var levelCapPrepAsk = regexp.MustCompile(`(?i)` + levelCapPrep + `[^.?!]{0,60}` + levelCapMark + `|` + levelCapMark + `[^.?!]{0,60}` + levelCapPrep + `|\b(?:prepar\w*|prep|get(?:ting)? ready|ready)\b[^.?!]{0,25}\bfor\b[^.?!]{0,25}\b` + raidName)

// levelCapPrepFact says the data holds no preparation list for the level cap.
const levelCapPrepFact = "Level 60 preparation: the game data holds no checklist for the level cap: no riding skill, riding trainer or mount cost, no attunement, key or entry quest, no resistance gear target, no consumable effect or raid consumable list, no gold target and no profession advice for it. " +
	"Say so; give no checklist, cost, attunement step or amount from memory; only a guide page that was read may. What the data does hold is each mount item's required level and binding, each class spell's level, each dungeon's and raid's level range and group size, an item's required level, binding and vendor price, and each recipe's skill. " +
	"Where the question touches riding, a key or attunement, resistance gear or consumables, the lines above for them are the answer's ground."
