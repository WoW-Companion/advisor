package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The facts for a question about a crafting cooldown (a transmute, Mooncloth, the Salt Shaker) and about the tool a profession needs: what the game data
// holds, and a plain line where it holds nothing, so the answer states no cooldown length or tool from memory.

// craftCooldownAsk is a question about the cooldown of a craft: how long a transmute, Mooncloth or the Salt Shaker waits, how often it can be made, whether
// transmutes share one, or which recipes have one. A hearthstone, potion, totem or class ability cooldown is none of these.
var craftCooldownAsk = regexp.MustCompile(`(?i)\b(?:transmut\w*|mooncloth|salt shaker|refined deeprock salt|arcanite (?:bars?|transmut\w*))\b.{0,60}\b(?:cooldowns?|cool down|cds?|timers?|resets?|again|how (?:often|long|soon)|shared?|sharing|every|per day|daily|ready|wait\w*)\b|` +
	`\b(?:cooldowns?|cool down|cds?|timers?|how (?:often|long|soon)|again)\b.{0,60}\b(?:transmut\w*|mooncloth|salt shaker|refined deeprock salt|arcanite bars?)\b|` +
	`\b(?:crafting|craft|recipe|profession|trade ?skill) (?:cooldowns?|cool down|cds?)\b|\b(?:recipes?|crafts?)\b.{0,30}\b(?:cooldowns?|cool down)\b|\b(?:cooldowns?|cool down)\b.{0,30}\b(?:crafts?|crafting|recipes?|transmutes?|trade ?skills?)\b|` + craftCooldownMore)

// craftCooldownMore are the other ways to ask it: how many times in a day a craft can be made ("can I transmute twice a day", "Mooncloth more than once a day", "how many days between Mooncloth crafts"),
// a craft made again at once ("two Arcanite Bars back to back"), the recipes that lock a player out, a lockout on a transmute and waiting to use the Salt Shaker again.
const craftCooldownMore = `\b(?:transmut\w*|mooncloth|salt shaker|refined deeprock salt|arcanite bars?)\b.{0,40}\b(?:twice|two times|three times|same day|a day|per day|each day|every day|days?|back to back|in a row|lock ?outs?|locked out)\b|` +
	`\b(?:twice|two times|three times|same day|a day|days?|back to back|in a row)\b.{0,40}\b(?:transmut\w*|mooncloth|salt shaker|refined deeprock salt|arcanite bars?)\b|` +
	`\b(?:lock(?:s|ed)? (?:me )?out|lockouts?)\b.{0,40}\b(?:crafting|crafts?|recipes?|transmut\w*)\b|\b(?:recipes?|crafts?)\b.{0,40}\block(?:s|ed)? (?:me )?out\b|` +
	`\b(?:craft\w*|make|making|made|transmut\w*)\b.{0,20}\barcanite\b.{0,30}\b(?:twice|two times|three times|same day|back to back|in a row|again|cooldowns?)\b|` +
	`\b(?:wait|waiting)\b.{0,30}\b(?:salt shaker|mooncloth|transmut\w*)\b|\b(?:salt shaker|mooncloth|transmut\w*)\b.{0,30}\b(?:wait|waiting)\b|\b(?:transmut\w*|mooncloth|salt shaker)\b.{0,30}\b(?:use|made|make|craft\w*)\b.{0,15}\b(?:again|another)\b`

// craftCooldownFact says the data holds no crafting cooldown.
const craftCooldownFact = "Crafting cooldowns: the game data holds no crafting cooldown: no recipe has a cooldown flag, length or shared-cooldown group (a recipe row holds a spell, skill line, name, item, learn skill and reagents only), " +
	"and the character capture records no craft's last-made time or time left. Say so; give no cooldown length, shared cooldown or time until a craft is ready from memory, and do not state which transmute has one. " +
	"The only cooldown rule the advisor applies is its own list of names, not game data: a skill-up plan leaves out transmutes, Mooncloth, the Salt Shaker, Arcanite Bars and Refined Deeprock Salt and any recipe that needs them."

// toolAsk is a question about which tool a profession needs or whether it needs one: the word tool, or a need beside a tool item (pick, knife, hammer, rod, pole, spanner).
var toolAsk = regexp.MustCompile(`(?i)\b(?:tools?|equipment|gear)\b.{0,40}\b(?:need\w*|requires?|required|carry|bring|have|use|for)\b|` + toolMore + `|\b(?:need\w*|requires?|required|carry|bring|equip\w*)\b.{0,50}\b(?:tools?|picks?|pickaxes?|knife|knives|hammers?|rods?|poles?|spanners?)\b|` +
	`\b(?:what|which|any)\b.{0,25}\b(?:tools?|picks?|pickaxes?|knife|knives|hammers?|rods?|poles?|spanners?)\b.{0,40}\b(?:need\w*|requires?|required|for|use|does|do|to)\b|\bwhat\b.{0,15}\btools?\b`)

// toolMore are the other ways to ask whether a profession needs a tool: the tool "needed" or "required", a craft done "without" it, "have to carry" and "which tool lets an engineer craft".
const toolMore = `\b(?:best|better|good|upgrade\w*|next|which)\b.{0,15}\b(?:fishing (?:poles?|rods?)|mining picks?|pickaxes?|skinning knives?)\b|\b(?:how many|one|every|each|next|better|higher|different|another|first|second|upgraded?)\b.{0,15}\b(?:tools?|picks?|pickaxes?|knife|knives|hammers?|rods?|poles?|spanners?)\b.{0,40}\b(?:enchant\w*|engineer\w*|miner|mining|skinn\w*|smith\w*|fish\w*|need\w*|use|used|carry|have|work|works)\b|\b(?:rods?|picks?|knife|knives|hammers?|poles?|spanners?)\b.{0,25}\b(?:every|each|all|any) (?:enchant\w*|formulas?|recipes?|crafts?)\b|\b(?:tools?|picks?|pickaxes?|knife|knives|hammers?|rods?|poles?|spanners?)\b.{0,30}\b(?:needed|required|necessary|mandatory|compulsory)\b|` +
	`\b(?:without|lack\w*|missing|no) (?:a |an |the |my |any )?(?:\w+ )?(?:tools?|picks?|pickaxes?|knife|knives|hammers?|rods?|poles?|spanners?)\b|` +
	`\b(?:has|have|had|must|got) to (?:carry|bring|equip|own|have|use)\b|\b(?:what|which)\b.{0,15}\btools?\b.{0,30}\b(?:lets?|allows?|enables?|is|are|makes?)\b`

// toolMadeAsk is a question about where the tool a profession makes itself is had ("where do I get a Runed Copper Rod", "how do I make an Arclight Spanner"): an enchanter or an engineer crafts it and no
// vendor sells it. Where a vendor sells a tool (a mining pick, a skinning knife, a blacksmith hammer, a fishing pole) the vendor lookup answers, and no tool line is added.
var toolMadeAsk = regexp.MustCompile(`(?i)\b(?:where|how)\b[^.?!]{0,40}\b(?:get|find|obtain|make|craft|learn|source)\b[^.?!]{0,30}\b(?:runed \w+ rods?|enchant\w* rods?|arclight spanners?|spanners?)\b`)

// toolNeedAsk is a question about what a practitioner of a profession needs or carries ("what does a tailor need to carry", "what do I need to start mining"); a skill, a level, a price or a
// reagent asked beside it is another question (toolNeedNot). toolAllAsk is a question about the tools of the professions as a group, naming none: "which professions need a tool", "what tools
// do gatherers need".
var (
	toolNeedAsk  = regexp.MustCompile(`(?i)\b(?:what|which)\b[^.?!]{0,30}\b(?:need\w*|requires?|required|carry|bring|equip\w*)\b`)
	toolNeedNot  = regexp.MustCompile(`(?i)\b(?:levels?|skills?|ranks?|reputation|rep|standing|gold|silver|copper|costs?|honou?r|quests?|xp|experience|points?|materials?|mats|reagents?|ingredients?|recipes?|patterns?|plans|schematics?|formulas?|trainers?|train|learn\w*|how (?:much|many))\b`)
	toolAllAsk   = regexp.MustCompile(`(?i)\b(?:professions?|trade ?skills?|gatherers?|crafters?|crafting)\b[^.?!]{0,40}\btools?\b|\btools?\b[^.?!]{0,40}\b(?:professions?|trade ?skills?|gatherers?|crafters?|crafting)\b`)
	gatherersAsk = regexp.MustCompile(`(?i)\bgatherers?\b|\bgathering\b`)
)

// gatherVerb starts the words that name mining or skinning as the verb a player does ("what do I need before I can mine", "to skin"), without taking the noun "mine" or "skin" of a place or an item.
const gatherVerb = `\b(?:to|can|could|will|would|and|start|begin|before i|before you) `

// toolProfessions are the professions a tool question names, by the words that name each (the profession, its practitioner or its tool).
var toolProfessions = []struct {
	name  string
	words *regexp.Regexp
}{
	{"Mining", regexp.MustCompile(`(?i)\b(?:mining|miners?|mining picks?|pickaxes?|picks?)\b|` + gatherVerb + `mine\b|\bmine (?:ore|veins?|nodes?|copper|tin|iron|mithril|thorium|silver|gold)\b`)},
	{"Skinning", regexp.MustCompile(`(?i)\b(?:skinning|skinners?|skinning knives|skinning knife|knife|knives)\b|` + gatherVerb + `skin\b|\bskin (?:beasts?|animals?|creatures?|corpses?|mobs?|wolves|boars?|bears?)\b`)},
	{"Enchanting", regexp.MustCompile(`(?i)\b(?:enchanting|enchanters?|enchant|rods?)\b`)},
	{"Engineering", regexp.MustCompile(`(?i)\b(?:engineering|engineers?|spanners?)\b`)},
	{"Blacksmithing", regexp.MustCompile(`(?i)\b(?:blacksmith\w*|hammers?)\b`)},
	{"Fishing", regexp.MustCompile(`(?i)\b(?:fishing|fish|fishers?|fishermen|poles?)\b`)},
	{"Alchemy", regexp.MustCompile(`(?i)\b(?:alchemy|alchemists?)\b`)},
	{"Tailoring", regexp.MustCompile(`(?i)\b(?:tailoring|tailors?)\b`)},
	{"Leatherworking", regexp.MustCompile(`(?i)\b(?:leatherworking|leatherworkers?)\b`)},
	{"Cooking", regexp.MustCompile(`(?i)\b(?:cooking|cooks?)\b`)},
	{"First Aid", regexp.MustCompile(`(?i)\bfirst aid\b`)},
	{"Herbalism", regexp.MustCompile(`(?i)\b(?:herbalism|herbalists?)\b`)},
}

// lockPickPhrase is the picking of a lock, a lockbox or a chest ("pick locks", "picking a junkbox", "lockpick"), whose "pick" is no Mining Pick.
var lockPickPhrase = regexp.MustCompile(`(?i)\bpick(?:ing|s)?\s+(?:a |the |an |my |any )?(?:\w+ ){0,2}(?:locks?|lock ?box(?:es)?|junk ?box(?:es)?|chests?|doors?|box(?:es)?)\b|\bpick lock\b|\block ?pick(?:s|ing)?\b`)

// ProfessionToolFacts is the tool each profession a tool question names needs, from the advisor's tool table with the dataset's vendor and recipe rows: the tool
// item, where it is bought and for how much, or that the profession makes it itself; a profession with no tool item says none is known. "" for any other question
// or without a dataset.
func ProfessionToolFacts(ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	if !toolAsk.MatchString(text) && !toolMadeAsk.MatchString(text) && !(toolNeedAsk.MatchString(text) && !toolNeedNot.MatchString(text)) {
		return ""
	}
	text = lockPickPhrase.ReplaceAllString(text, " ") // "pick locks" is a rogue's lockpicking, not the Mining Pick
	var lines []string
	for _, p := range toolProfessions {
		if p.words.MatchString(text) {
			lines = append(lines, "- "+professions.ToolFacts(ds, p.name))
		}
	}
	if len(lines) == 0 && toolAllAsk.MatchString(text) {
		for _, p := range toolProfessions {
			if gatherersAsk.MatchString(text) && p.name != "Mining" && p.name != "Skinning" && p.name != "Herbalism" && p.name != "Fishing" {
				continue
			}
			lines = append(lines, "- "+professions.ToolFacts(ds, p.name))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Profession tools (the tool a profession needs, from the advisor's tool table and the dataset's item, vendor and recipe rows; answer from these, name no other tool from memory):\n" + strings.Join(lines, "\n")
}
