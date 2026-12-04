package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// slotNouns are the pieces and slots a player names when asking where a piece is worn.
const slotNouns = `(?:cloaks?|capes?|backs?|rings?|fingers?|trinkets?|shields?|tabards?|shirts?|relics?|librams?|idols?|off[- ]?hands?|main[- ]?hands?|ranged|two[- ]?hand(?:ers?|ed)?|2h|neck(?:laces?|s)?|amulets?|helm(?:et)?s?|heads?|shoulders?|pauldrons?|chest|robes?|belts?|waist|legs|pants|leggings|boots|feet|gloves?|hands|bracers?|wrists?|bows?|guns?|crossbows?|wands?|thrown)`

// equipSlotAsk is a question about which slot a piece goes in, how many ring or trinket slots there are, or which pieces share the hands: "what slot does a cloak go in", "how many ring slots do I have",
// "where does a bow go", "can I wear two trinkets", "can I wear a shield with a two-hander". The bag, bank and trade window's slots are no equipment slots.
var equipSlotAsk = regexp.MustCompile(`(?i)\b(?:what|which)\b[^.?!]{0,20}\b(?:slots?|hands?)\b[^.?!]{0,40}\b` + slotNouns + `\b|` +
	`\b(?:what|which)\b[^.?!]{0,20}\b` + slotNouns + `\b[^.?!]{0,10}\b(?:slots?|hands?)\b|` +
	`\bhow many\b[^.?!]{0,15}\b` + slotNouns + `(?: weapon)?[ -]slots?\b|\b` + slotNouns + `(?: weapon)?[ -]slots?\b|` +
	`\bwhere\b[^.?!]{0,25}\b(?:put|wear|equip|place|slot|go|goes|fit|fits)\b[^.?!]{0,25}\b` + slotNouns + `\b|\bwhere\b[^.?!]{0,25}\b` + slotNouns + `\b[^.?!]{0,15}\b(?:go|goes|fit|fits|equip\w*|worn|wear)\b|` +
	`\bhow many\b[^.?!]{0,15}\b(?:rings?|trinkets?|shields?|tabards?|shirts?|cloaks?|off[- ]?hands?|relics?)\b[^.?!]{0,25}\b(?:wear|equip\w*|use|have|carry|hold|put on|at (?:once|a time))\b|` +
	`\b(?:two|2|both|second|another|more than one)\b[^.?!]{0,10}\b(?:rings?|trinkets?|shields?|tabards?|shirts?|cloaks?|off[- ]?hands?)\b|` +
	`\b(?:two[- ]?hand\w*|2h)\b[^.?!]{0,40}\b(?:and|with|plus)\b[^.?!]{0,20}\b(?:off[- ]?hands?|shields?)\b|\b(?:off[- ]?hands?|shields?)\b[^.?!]{0,20}\b(?:with|and|plus|alongside)\b[^.?!]{0,10}\b(?:a |an |the )?(?:two[- ]?hand\w*|2h)\b|` +
	`\b(?:robes?)\b[^.?!]{0,20}\bchest\b|` + heldOffHandAsk)

// heldOffHandAsk is an item held in the off hand asked about as a slot: what it is, who may hold one, and whether it goes with a two-hand weapon or a shield.
const heldOffHandAsk = `\bheld[- ]in[- ](?:the |my |an? )?off[- ]?hands?\b|\bheld (?:in )?off[- ]?hands?\b`

// equipSlotFact says which slots the character has and what fits each, from the item rows' slot (inventory type) and the capture's slot list.
const equipSlotFact = "Equipment slots: an item row holds the slot it goes in (items.slot, an inventory type); the character's slots are head, neck, shoulders, back, chest, shirt, tabard, wrists, hands, waist, legs, feet, two finger slots (rings), " +
	"two trinket slots, main hand, off hand and ranged. A cloak goes in the back slot; a ring fits either finger slot and a trinket either trinket slot; a shield, an off hand weapon or an item held in the off hand goes in the off hand, a one-hand weapon in the main hand " +
	"or, for a class that can dual wield, the off hand, and a two-hand weapon takes the main hand and the off hand together; a bow, gun, crossbow, thrown weapon or wand goes in the ranged slot, and so does a libram, idol or totem for the paladin, druid or shaman; " +
	"a robe is chest armor; a shirt and a tabard have a slot of their own beside the chest armor and never replace it. The data holds no slot count and no rule on which class can use which slot (the weapon and armor lines give the class rules): " +
	"say so for any other slot question, and name no slot from memory beyond these."

// slotItemAsk makes a question about a linked [item] one about where it is worn: its slot, the hand it goes in, whether it is a ranged, off hand or two-hand piece.
var slotItemAsk = regexp.MustCompile(`(?i)\bslots?\b|\bhands?\b|\bwhere\b[^.?!]{0,30}\b(?:go|goes|fit|fits|worn|wear|equip\w*)\b|\b(?:go|goes|fit|fits|worn|equipped) (?:in|on|into)\b|\branged\b|\boff[- ]?hands?\b|\bmain[- ]?hands?\b|\btwo[- ]?hand\w*\b|\bone-?hand\w*\b|\bheld in\b|\b` + slotNouns + ` (?:items?|pieces?)\b`)

// ItemSlotFacts is the slot of each item the question links by [name], from the item row's slot: where it is worn, which hand it takes, and whether it is worn at all. "" for a question that is not about
// where a piece goes or that links no item. An item the dataset does not hold says so and states nothing about it.
func ItemSlotFacts(ds store.DataStore, text string) string {
	if ds == nil || !slotItemAsk.MatchString(text) {
		return ""
	}
	var lines []string
	var linked []string
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		linked = append(linked, strings.TrimSpace(m[1]))
	}
	if len(linked) == 0 {
		linked = toolItemsNamed(ds, text)
	}
	for _, name := range linked {
		hits, _, err := names.Find(ds, names.Items, name, 1)
		var row store.Row
		if err == nil && len(hits) == 1 && strings.EqualFold(hits[0].Name, name) {
			row, _ = ds.Get("items", hits[0].ID)
		}
		switch slot := gear.SlotLine(row); {
		case row == nil:
			lines = append(lines, "- "+name+": the dataset has no row for this item, so its slot is not known")
		case slot == "":
			lines = append(lines, "- "+name+": the item row names no worn slot (it is not worn gear)")
		default:
			lines = append(lines, "- "+name+": "+slot)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Item slots (from the item rows' slot; answer from these, not from memory):\n" + strings.Join(lines, "\n")
}

// toolItemWords are the profession tools a player names in plain words, with the item each is: a tool is worn like a weapon, so the question where it goes has the item row's answer.
var toolItemWords = []struct {
	words *regexp.Regexp
	item  string
}{
	{regexp.MustCompile(`(?i)\bfishing (?:poles?|rods?)\b`), "Fishing Pole"},
	{regexp.MustCompile(`(?i)\bmining (?:picks?|pickaxes?)\b`), "Mining Pick"},
	{regexp.MustCompile(`(?i)\bskinning knife\b`), "Skinning Knife"},
	{regexp.MustCompile(`(?i)\bblacksmith(?:ing)? hammers?\b`), "Blacksmith Hammer"},
}

// toolItemsNamed is the profession tool items a question names without a link, kept only when the dataset holds the item's row.
func toolItemsNamed(ds store.DataStore, text string) []string {
	var out []string
	for _, t := range toolItemWords {
		if !t.words.MatchString(text) {
			continue
		}
		if hits, _, err := names.Find(ds, names.Items, t.item, 1); err == nil && len(hits) == 1 && strings.EqualFold(hits[0].Name, t.item) {
			out = append(out, t.item)
		}
	}
	return out
}

// bindingMeaningAsk is a question what a binding means or how two differ, with no item named: "what does bind on equip mean", "what is the difference between BoP and BoE", "what does soulbound mean".
var bindingMeaningAsk = regexp.MustCompile(`(?i)\b(?:what|how)\b[^.?!]{0,25}\b(?:does|do|is|are|means?|mean)\b[^.?!]{0,30}\b(?:bind on (?:pick ?up|equip|use)|bind when \w+|bop|boe|bou|soulbound|binding)\b|` +
	`\b(?:difference|differences|diff)\b[^.?!]{0,20}\b(?:bop|boe|bou|bind on|soulbound)\b|\b(?:bop|boe|bind on (?:pick ?up|equip))\b[^.?!]{0,15}\b(?:vs\.?|versus|or|and)\b[^.?!]{0,15}\b(?:bop|boe|bind on (?:pick ?up|equip))\b|` +
	`\b(?:when|how)\b[^.?!]{0,20}\b(?:does|do|is)\b[^.?!]{0,25}\b(?:bind|binds|soulbound|bound)\b|` + bindingKindAsk)

// bindingKindAsk is a question about the items that bind, asked with no item named: "can I sell a soulbound item to a vendor", "do green items bind when equipped", "which items are bind on pickup".
const bindingKindAsk = `\b(?:soulbound|bound|bind on (?:pick ?up|equip|use)|bop|boe|bou)\b[^.?!]{0,30}\b(?:items?|gear|pieces?|drops?|loot)\b|` +
	`\b(?:items?|gear|pieces?|drops?|loot)\b[^.?!]{0,25}\b(?:bind|binds|bound|soulbound|bop|boe|bou)\b`

// bindingFact says what each binding of the dataset lets a player do with the item, as the item tooltips word it.
var bindingFact = "Item binding: the item rows hold a binding for each item (items.bonding: none, on pickup, on equip, on use; a quest item has its own). " + gear.BindingRules() + ". " +
	"An item's binding belongs to the item, not to its quality or kind (a green or a blue item may bind on pickup, on equip or on use, or bind to no one), so it is read off its own row; the data holds no list of the items that bind. " +
	"The data holds no rule beyond these (no trade window after a boss drop, no refund time): say so; give none from memory."

// mountPlace is a place a player asks whether a mount works in: indoors, an instance, a cave, a building, a city or a battleground.
const mountPlace = `(?:indoors?|inside|dungeons?|raids?|instances?|caves?|caverns?|buildings?|cit(?:y|ies)|capitals?|towns?|inns?|battlegrounds?|bgs?|alterac valley|arathi basin|warsong gulch|stormwind|ironforge|darnassus|orgrimmar|thunder bluff|undercity|ahn'?qiraj|` + instanceNames + `)`

// mountUseAsk is a question whether a mount can be summoned or ridden in a place: "can I mount indoors", "are mounts allowed in dungeons", "why can't I ride in the Deadmines", "why am I dismounted in a raid".
// mountUseNot are the words of a question about a mount's price, its training, its drop or reputation or a boat ride, which is no question about where it works.
var (
	mountUseAsk = regexp.MustCompile(`(?i)\b(?:mount|mounts|mounted|mounting|dismount\w*|ride|riding|rides|rode)\b[^.?!]{0,50}\b` + mountPlace + `\b|\b` + mountPlace + `\b[^.?!]{0,40}\b(?:mount|mounts|mounted|mounting|dismount\w*|ride|riding)\b|` +
		`\b(?:mounts?|riding)\b[^.?!]{0,15}\b(?:allowed|usable|permitted|disabled|blocked|restricted|work|works)\b|\b(?:why|how come)\b[^.?!]{0,30}\b(?:can'?t|cannot|unable to|dismounted|get dismounted)\b[^.?!]{0,25}\b(?:mount|ride|riding|mounted)\b|` +
		// The places asked for: "in which places can't I get on my mount", "where can I use my mount", "which zones forbid riding".
		`\b(?:where|which|what) (?:places?|zones?|areas?|locations?|maps?)\b[^.?!]{0,40}\b(?:can'?t|cannot|can not|unable to|not allowed to|may not|forbid\w*|ban\w*|block\w*|disabled?)\b[^.?!]{0,25}\b(?:mount|mounts|mounted|ride|riding|get on)\b|\bwhere\b[^.?!]{0,15}\b(?:can|may|could)\b[^.?!]{0,10}\b(?:i|we|you)\b[^.?!]{0,10}\b(?:use|summon|ride|mount)\b[^.?!]{0,10}\b(?:my |a |the )?mounts?\b`)
	mountUseNot = regexp.MustCompile(`(?i)\b(?:cost|costs|price|prices|buy|buying|purchase|train|trains|trainer|trainers|learn|learning|vendor|vendors|sells?|sold|how much|gold|boat|boats|zeppelins?|tram|ship|elevator|taxi|flight path|gryphons?|wyverns?|bats?|drops?|dropped|dropping|loot|looted|guaranteed|reputation|exalted|honou?red|revered)\b`)
)

// mountUseFact says the data holds no rule on where a mount works.
const mountUseFact = "Where a mount can be used: the game data holds no rule on where a mount may be summoned or ridden (indoors, inside a dungeon, raid or other instance, in a cave, a building, a city or a battleground) and no flag on a map, zone or area " +
	"that blocks one; a map row holds its name, type, level range and group size only. Say so; give no rule for a place from memory (neither that a mount works there nor that it does not), and let the model read a guide page."

// groupSizeAsk is a question how many players a party, a raid group, a dungeon or a raid takes, or how many groups make a raid.
var groupSizeAsk = regexp.MustCompile(`(?i)\b(?:how many|how big|how large)\b[^.?!]{0,50}\b(?:players?|people|persons?|members?|characters?|friends|man|men)\b[^.?!]{0,50}\b(?:part(?:y|ies)|groups?|raids?|dungeons?|instances?)\b|` +
	`\bhow many\b[^.?!]{0,12}\bin (?:a |an |the |one |each )?(?:dungeon |raid |5-?man |five-?man )?(?:group|party|raid group)\b|` +
	`\b(?:how big|how large|how small|what size|what is the size|size of)\b[^.?!]{0,20}\b(?:a |an |the |one )?(?:raid|dungeon|party|group|raid group|5-?man)\b|` +
	`\b(?:max(?:imum)?|min(?:imum)?|biggest|largest|limit)\b[^.?!]{0,15}\b(?:part(?:y|ies)|group|raid|dungeon)\b|\b(?:party|group|raid|dungeon)[ -]size\b|` +
	`\bhow many\b[^.?!]{0,10}\b(?:raid (?:groups|parties|subgroups?)|(?:groups|parties|subgroups?)\b[^.?!]{0,20}\braids?)\b|` +
	`\b(?:\d{1,2}|five|ten|twenty|forty)[- ]?(?:man|men|players?)\b[^.?!]{0,10}\b(?:raids?|dungeons?|instances?)\b|\b(?:raids?|dungeons?|instances?)\b[^.?!]{0,25}\b(?:\d{1,2}|five|ten|twenty|forty)[- ]?(?:man|men|players?)\b|` +
	`\bhow many (?:players|people)\b[^.?!]{0,15}\b(?:for|to (?:run|do|clear|enter))\b[^.?!]{0,25}\b(?:aq|ahn'?qiraj)\b|` +
	`\bhow many (?:players|people|persons|members)\b[^.?!]{0,30}\b(?:` + instanceNames + `)\b|\b(?:` + instanceNames + `)\b[^.?!]{0,30}\bhow many (?:players|people|persons|members)\b|` +
	groupSizeMore)

// groupRaidRule is the words of a question about how a party becomes a raid or who may invite, promote or assist: the data holds no such rule, so a guide page may be read for it.
const groupRaidRule = `\b(?:convert\w*|turn\w*|chang\w+|switch\w*|upgrad\w+|make)\b[^.?!]{0,25}\b(?:party|group)\b[^.?!]{0,25}\b(?:into|to)\b[^.?!]{0,10}\braids?\b|` +
	`\b(?:who|how)\b[^.?!]{0,15}\b(?:can|do|does|may)\b[^.?!]{0,15}\b(?:invit\w+|promot\w+|lead\w*)\b[^.?!]{0,30}\b(?:raid|party|group)\b|\b(?:assistants?|assists?)\b[^.?!]{0,30}\b(?:raid|party|group|invit\w+|promot\w+)\b`

// groupRaidRuleAsk is a question about converting a party to a raid, inviting or assisting.
var groupRaidRuleAsk = regexp.MustCompile(`(?i)` + groupRaidRule)

// groupSizeMore are the other words of a group size question: the converting, inviting and assisting words, and a head count beside a dungeon or raid ("more than five players", "with 25 people").
const groupSizeMore = groupRaidRule + `|` +
	`\b(?:more|fewer|less|greater|larger) than (?:\w+ )?(?:players|people|members)\b[^.?!]{0,40}\b(?:dungeons?|instances?|part(?:y|ies)|groups?|raids?)\b|\b(?:dungeons?|instances?|part(?:y|ies)|groups?|raids?)\b[^.?!]{0,40}\b(?:more|fewer|less|greater|larger) than (?:\w+ )?(?:players|people|members)\b|` +
	`\b(?:bring|take|invite|enter|run|do|clear)\b[^.?!]{0,40}\b(?:\d{1,2}|five|six|seven|eight|nine|ten|eleven|twelve|fifteen|twenty|twenty[- ]five|thirty|forty)\s+(?:players|people|friends|members)\b[^.?!]{0,40}\b(?:dungeons?|instances?|raids?|` + instanceNames + `)\b|` +
	`\b(?:dungeons?|instances?|raids?|` + instanceNames + `)\b[^.?!]{0,40}\b(?:with|using|bring|take)\b[^.?!]{0,10}\b(?:\d{1,2}|five|six|seven|eight|nine|ten|eleven|twelve|fifteen|twenty|twenty[- ]five|thirty|forty)\s+(?:players|people|friends|members)\b`

// GroupSizeFacts is the party and raid sizes of the data: a dungeon's party of five and each raid's size from the instances rows. "" for a question that is not about a group's size. A table that cannot be read says so and
// states no size.
func GroupSizeFacts(ds store.DataStore, text string) string {
	if ds == nil || !groupSizeAsk.MatchString(currentText(text)) {
		return ""
	}
	const head = "Party and raid sizes (from the instances rows and the advisor's party rule; answer from these, not from memory): "
	const tail = " The data holds no rule on converting a party to a raid, on leading or inviting, or on how many groups a raid has: say so; give none from memory."
	raids, err := dungeons.RaidSizes(ds)
	if err != nil || len(raids) == 0 {
		return head + fmt.Sprintf("a dungeon takes a party of %d players, but the instances table could not be read for the raids, so no raid size is known.", dungeons.DungeonParty) + tail
	}
	var bySize []string
	for i := 0; i < len(raids); {
		j := i
		var group []string
		for ; j < len(raids) && raids[j].Players == raids[i].Players; j++ {
			group = append(group, raids[j].Name)
		}
		bySize = append(bySize, fmt.Sprintf("%d players: %s", raids[i].Players, strings.Join(group, ", ")))
		i = j
	}
	return head + fmt.Sprintf("a dungeon takes a party of %d players, whatever the table's cap (it holds 10 or 20 for some five-player dungeons, which is no group a player can bring); Blackrock Spire has a five-player part (Lower) and a ten-player part (Upper). "+
		"Raids the data gives a level range: %s. A party is %d players, so by arithmetic a 40-player raid is eight groups of %d and a 20-player raid four.", dungeons.DungeonParty, strings.Join(bySize, "; "), dungeons.DungeonParty, dungeons.DungeonParty) + tail
}
