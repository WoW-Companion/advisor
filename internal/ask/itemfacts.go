package ask

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/WoW-Companion/advisor/internal/gear"
	itemdata "github.com/WoW-Companion/advisor/internal/items"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// tooltipWords make a question one about an item's tooltip: its levels, its binding, or whether it can be traded, mailed, auctioned or stacked.
var tooltipWords = regexp.MustCompile(`(?i)\b(trade|trading|tradeable|tradable|mail|mailed|mailing|soulbound|bound|bind|binds|bop|boe|auction|ah|sell|sells|selling|sold|vendor|vendors|vendoring|vendored|price|prices|priced|worth|cost|costs|how much|gold|silver|copper|cheap|cheaper|cheapest|expensive|pricey|afford|affordable|buy|buys|buying|purchase|charge|charges|tooltip|item level|ilvl|required level|requires|needs?|needed|level|levels|lvl|equip|equips|equipped|equipping|gift|gifting|giving|give (?:it |\[[^\]]{2,60}\] |\w+ )?to|stack|stacks|stacking|stackable|unique|quest items?)\b`)

// ItemTooltipFacts is the tooltip for each item the question links by [name]: item level, required level, binding and what the binding
// lets a player do with it, from the dataset row. "" for a question that is not about those or that links no item. An item the dataset does
// not hold says so and states nothing about it.
func ItemTooltipFacts(ds store.DataStore, text string) string {
	if ds == nil || !tooltipWords.MatchString(text) {
		return ""
	}
	var lines []string
	done := map[int64]bool{}
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		name := strings.TrimSpace(m[1])
		hits, _, err := names.Find(ds, names.Items, name, 1)
		var row store.Row
		if err == nil && len(hits) == 1 && strings.EqualFold(hits[0].Name, name) {
			row, _ = ds.Get("items", hits[0].ID)
		}
		tip, ok := gear.ItemTooltip(row)
		if ok {
			tip.VendorRows = vendorRowCount(ds, hits[0].ID)
		}
		if !ok {
			lines = append(lines, "- "+name+": the dataset has no row for this item, so its levels, binding and whether it can be traded are not known")
			continue
		}
		done[hits[0].ID] = true
		line := "- " + name + ": " + tip.Text()
		if note := itemdata.RankGearNote(itemdata.RankFaction(hits[0].Name)); note != "" {
			line += "; " + note
		}
		if isBagRow(row) {
			line += bagNoSlots
		}
		lines = append(lines, line+sameNameNote(ds, row))
	}
	// A PvP rank piece or a mount named in plain words ("what level is Legionnaire's Mail Cinch", "is the Gray Kodo soulbound") gets its tooltip too: the honor and the riding lines say the data
	// holds a rank piece's or a mount's level and binding, and a player seldom links the item.
	priced := vendorPriceAsk.MatchString(text) && !craftCostAsk.MatchString(text) // a trade good, potion or piece of gear asked what a vendor pays or charges, named in plain words, gets its price from its row
	for _, id := range itemsNamed(ds, text) {
		if done[id] || len(lines) >= maxLootItems {
			continue
		}
		row, err := ds.Get("items", id)
		if err != nil || row == nil {
			continue
		}
		name := str(row["name"])
		bag := isBagRow(row)
		if itemdata.RankFaction(name) == "" && !bag && !plainMount(row, text) && !tabardRow(row) && !engineeringProduct(ds, id) && !priced {
			continue
		}
		tip, ok := gear.ItemTooltip(row)
		if !ok {
			continue
		}
		tip.VendorRows = vendorRowCount(ds, id)
		line := "- " + name + ": " + tip.Text()
		if note := itemdata.RankGearNote(itemdata.RankFaction(name)); note != "" {
			line += "; " + note
		}
		if bag {
			// A bag, quiver or ammo pouch named in plain words ("how much is the Linen Bag") gets its price and levels from its row; the row holds no slot count.
			line += bagNoSlots
		}
		lines = append(lines, line+sameNameNote(ds, row))
	}
	if len(lines) == 0 {
		return ""
	}
	return "Item tooltips (from the item rows; answer from these, not from memory):\n" + strings.Join(lines, "\n")
}

// vendorWord is a vendor or a sale in a question: what a rare creature drops is a vendor's question only when one is named.
var vendorWord = regexp.MustCompile(`(?i)\b(?:vendors?|merchants?|sell\w*|sold)\b`)

// vendorPriceAsk is a question for what a vendor pays for an item or charges for it: the sell price or the buy price of an item named in plain words.
var vendorPriceAsk = regexp.MustCompile(`(?i)\b(?:sell|sells|selling|sold) (?:for|to)\b|\b(?:vendor|merchant)s? (?:price|prices|value|pays?|charges?|buys?|sells?)\b|\b(?:vendors?|merchants?) (?:pay|charge|give|offer|buy)\b|\b(?:sell|buy|vendor) (?:price|value)\b|\bworth (?:to|at) (?:a |the )?(?:vendors?|merchants?)\b|\bprice of\b|\bhow much\b[^.?!]{0,50}\b(?:sell|sells|sold|worth|cost|costs|pay|charge|buy|vendor)\b|\bwhat (?:does|do|is|are)\b[^.?!]{0,30}\b(?:cost|costs|worth|sell for)\b|\bcost to buy\b`)

// tabardRow is true for a tabard item (the tabard slot, inventory type 19): a question that names one by its own name gets its price and binding, which the vanity line says the data holds.
func tabardRow(row store.Row) bool { return num(row["slot"]) == 19 }

// engineeringProduct is true for an item an Engineering recipe makes (a gadget, a trinket, a device, a part): a question that names one in plain words gets its levels and price from its row, which says when the
// row lists no required level.
func engineeringProduct(ds store.DataStore, id int64) bool {
	rows, err := ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
	if err != nil {
		return false
	}
	for _, r := range rows {
		if str(r["skill_line_name"]) == "Engineering" {
			return true
		}
	}
	return false
}

// plainMount is true for a mount item (class 15, subclass 5) a question names in plain words, unless the question is a hunter's about a pet: a kodo or a ram named beside taming or feeding is no mount.
func plainMount(row store.Row, text string) bool {
	return num(row["class_id"]) == 15 && num(row["subclass_id"]) == 5 && !ridingPetWords.MatchString(text)
}

// bagNoSlots is the end of a bag's tooltip line: the row holds no slot count.
const bagNoSlots = "; the data holds no slot count for this bag, so give none from memory"

// isBagRow is an item row that is a container (items class 1) or a quiver or ammo pouch (class 11).
func isBagRow(row store.Row) bool {
	c := num(row["class_id"])
	return c == 1 || c == 11
}

// sameNameNote says when the dataset holds other item rows of the row's name that need another level, as rank pieces do (the game kept an earlier and a later version of a piece under one name): the
// tooltip line is one row's, and a player asking what level the piece needs is told the others, never given one level as the only one. "" when every row of the name needs the same level.
func sameNameNote(ds store.DataStore, row store.Row) string {
	name := str(row["name"])
	rows, err := ds.Filter("items", store.Range{Column: "name", Min: name, Max: name})
	if err != nil {
		return ""
	}
	own := num(row["required_level"])
	seen := map[int64]bool{own: true}
	var others []string
	for _, r := range rows {
		if l := num(r["required_level"]); !seen[l] {
			seen[l] = true
			others = append(others, fmt.Sprintf("level %d (item level %d)", l, num(r["item_level"])))
		}
	}
	if len(others) == 0 {
		return ""
	}
	slices.Sort(others)
	return "; the dataset holds another item row of this name that needs " + strings.Join(others, " and ") + ": say both when the level is asked, and which one the player holds is only known from the link"
}

// vendorRowCount is how many vendor rows list the item, -1 when the table cannot be read.
func vendorRowCount(ds store.DataStore, id int64) int {
	rows, err := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: id, Max: id})
	if err != nil {
		return -1
	}
	return len(rows)
}

// classTrainer is a class's trainer by name: "mage trainer", "priest trainers".
const classTrainer = `(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?(?:'s)? trainers?`

// bagWord is a container a player asks the size of: a bag (including one named for its cloth or kind, a sack, pouch, satchel or haversack), the bank, the key ring, a quiver or ammo pouch, or a class bag.
const bagWord = `(?:\w*bags?|backpack|bank|bank slots?|key ?rings?|quivers?|sacks?|pouch(?:es)?|satchels?|haversacks?|bandoliers?|ammo ?pouch(?:es)?|ammo bags?|soul (?:bags?|pouch(?:es)?)|herb(?:alism)? bags?|enchanting bags?|mining bags?|gem bags?|silk packs?|knapsacks?)`

// vendorBagWord is a bag a player buys, named as a bag, a pack or a sack, or a pouch by its size or colour: a quiver, an ammo pouch and the bank are ammunition and bank questions of their own.
const vendorBagWord = `(?:\w*bags?|backpack|sacks?|satchels?|haversacks?|knapsacks?|silk packs?|(?:small|large|big|brown|black|green|red|blue|woolen|linen)\s+(?:\w+\s+)?pouch(?:es)?)`

// bagSizeFact says the data holds no bag, bank or quiver size and no bank slot price.
const bagSizeFact = "Bag and bank size: the game data holds no bag slot count, no backpack, bank or key ring size, no quiver, ammo pouch or special bag (soul, herb, enchanting) size and no bank slot price. Say so; give no slot count or price from memory."

// dungeonKeyAsk is a question about the key or attunement a dungeon or raid needs: which instances need one, what opens a door or gate, how a key is made or found. A key talent, a key binding
// or a key ring is no such question.
var dungeonKeyAsk = regexp.MustCompile(`(?i)\b(?:dungeons?|raids?|instances?|bosses)\b[^.?!]{0,50}\b(?:keys?|attunements?)\b|\b(?:keys?|attunements?)\b[^.?!]{0,40}\b(?:dungeons?|raids?|instances?|doors?|gates?|enter|entry|entrance|open\w*|unlock\w*)\b|` +
	`\b(?:shadowforge|skeleton|crescent|scarlet|gordok|reservoir|brazier|jail(?:er|or)'?s?|viewing room|shattered halls|flamewrought|auchenai|warpforged|master'?s|mallet|prison|workshop) keys?\b|\bkey to the city\b|\bkeys? to (?:enter|get into|open|unlock)\b|\b(?:needs?|requires?|takes?) a keys?\b|\b(?:what|which) keys?\b[^.?!]{0,30}\b(?:do|does|will|would|is|are|opens?|unlocks?|needed|required)\b|\b(?:` + instanceNames + `)\b[^.?!]{0,30}\bkeys?\b|\bkeys?\b[^.?!]{0,30}\b(?:` + instanceNames + `)\b|` +
	`\b(?:opens?|unlocks?|opening|unlocking)\b[^.?!]{0,30}\b(?:doors?|gates?)\b|\bgates? (?:of|to) (?:the )?ahn'?qiraj\b|\bahn'?qiraj\b[^.?!]{0,20}\b(?:gates?|keys?)\b|\b(?:gate|door) keys?\b|\b(?:how|where)\b[^.?!]{0,25}\b(?:attuned?|attune|attuning)\b|\battunements?\b[^.?!]{0,30}\b(?:quests?|chains?|requirements?|needed|required|raids?|dungeons?)\b|\b(?:get|got|getting|need|needs|require\w*|enter|into) (?:the |an? )?attunements?\b|\battun(?:e|ed|ing|ement|ements)\b|\b(?:drakefire amulet|seal of ascension|marks? of ascension|orb of command|scepter of the shifting sands|blackhand'?s command|attunement to the core|aqual quintessence|onyxia attunement)\b|\bargent dawn\b[^.?!]{0,50}\b(?:naxx\w*|naxxramas)\b|\bnaxx\w*\b[^.?!]{0,50}\bargent dawn\b|` +
	`\b(?:reputation|standing|revered|honou?red|exalted)\b[^.?!]{0,50}\b(?:enter|entry|into|access|get in)\b[^.?!]{0,40}\b(?:dungeons?|raids?|instances?|` + instanceNames + `)\b|\b(?:what|which|how much)\b[^.?!]{0,15}\b(?:reputation|standing|rep)\b[^.?!]{0,30}\b(?:for|to (?:enter|get into|attune))\b[^.?!]{0,20}\b(?:` + instanceNames + `)\b`)

// entryRequirementAsk is a question what a player needs to get into a named dungeon or raid, in words that name no key or attunement ("what do I need to enter Blackwing Lair", "how do I get into Upper
// Blackrock Spire"); a question of the level or group size it takes, or where the entrance is, is answered by the instance's own rows.
var (
	entryRequirementAsk = regexp.MustCompile(`(?i)\b(?:what|which|anything|something)\b[^.?!]{0,30}\b(?:need|needs|require\w*|takes?)\b[^.?!]{0,30}\b(?:to|before) (?:enter|start|unlock|get into|get in|access)\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\bhow\b[^.?!]{0,20}\b(?:enter|get into|get in|gain access to|access|unlock)\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\b(?:who|where)\b[^.?!]{0,20}\b(?:gives?|starts?|offers?|hands? out)\b[^.?!]{0,30}\b(?:entry|access) quests?\b`)
	// entryRequirementMore are the other ways to ask it: "what are the entry requirements for Blackwing Lair", "requirements for Blackrock Depths", "what is needed to enter Zul'Gurub", "do I need a quest to
	// enter the Temple of Ahn'Qiraj", "what do I need to do before I can raid Naxxramas".
	entryRequirementMore = regexp.MustCompile(`(?i)\b(?:entry|entrance|entering|access) (?:requirements?|conditions?)\b[^.?!]{0,30}\b(?:` + instanceNames + `)\b|\b(?:what|which|any|an?)\b[^.?!]{0,20}\b(?:items?|things?|objects?)\b[^.?!]{0,40}\b(?:needed|required|opens?|unlocks?|lets? (?:me|you|us)|gets? (?:me|you|us)|allows? (?:me|you|us))\b[^.?!]{0,30}\b(?:in|into|past|through|for|to|bypass\w*|enter)\b[^.?!]{0,30}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\b(?:items?|keys?)\b[^.?!]{0,30}\bneeds?\b[^.?!]{0,10}\bfor\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b[^.?!]{0,15}\b(?:gates?|doors?|entrance|vault)\b|\b(?:what|which|anything|something)\b[^.?!]{0,30}\b(?:need|needs|require\w*)\b[^.?!]{0,10}\bbefore (?:the |a |an )?(?:` + instanceNames + `)\b[^.?!]{0,10}\b(?:raids?|dungeons?|instances?|runs?)\b|\b(?:what|which)\b[^.?!]{0,25}\b(?:turn in|hand in|bring|carry|collect|loot)\b[^.?!]{0,25}\b(?:to|before|in order to) (?:enter|get into|get in|unlock|access|go into|walk into|zone into)\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\brequirements?\b[^.?!]{0,10}\b(?:for|to enter|to get into|of)\b[^.?!]{0,10}\b(?:` + instanceNames + `)\b|` +
		`\b(?:need|needs|needed|require\w*|takes?)\b[^.?!]{0,40}\b(?:to|before) (?:enter|entering|unlock|get into|get in|access|go into|go in|walk into|walk in|zone into|zone in|step into|set foot in|be let into|be allowed into|raid|run)\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|` +
		`\bbefore (?:i|we|you) can (?:raid|enter|run|go into|get into|go in|walk into|zone into|step into|start)\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|` +
		`\b(?:enter|get into|get in|go into|zone into|walk into|raid|run)\b[^.?!]{0,30}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b[^.?!]{0,30}\b(?:without|with no|skipping|bypass\w*)\b[^.?!]{0,15}\b(?:quests?|quest chains?|keys?|attunements?)\b`)
	// entryQuestAsk is the quest or quest chain that unlocks a named dungeon or raid: "what quests unlock Blackwing Lair", "what's the quest to unlock Dire Maul", "which quest chain opens Onyxia's Lair".
	entryQuestAsk = regexp.MustCompile(`(?i)\b(?:quests?|quest ?lines?|chains?|quest chains?)\b[^.?!]{0,30}\b(?:unlock\w*|opens?|opening|access\w*|attun\w*|lets? (?:me|you|us)|allows? (?:me|you|us))\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|` +
		// "is there a quest to get into Blackwing Lair", "which raids make me do a quest chain before I can zone in".
		`\bquests?\b[^.?!]{0,20}\b(?:to|for)\b[^.?!]{0,10}\b(?:get|go|walk|zone|step|come)\b[^.?!]{0,8}\b(?:into|in)\b[^.?!]{0,25}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\b(?:raids?|instances?|dungeons?)\b[^.?!]{0,40}\b(?:quests?|quest ?lines?|chains?|quest chains?)\b[^.?!]{0,40}\b(?:before|to)\b[^.?!]{0,12}\b(?:enter\w*|zone in|get in|get into|go in|go into|access\w*)\b`)
	entryNotRequirement = regexp.MustCompile(`(?i)\blevels?\b|\bhow many\b|\bgroup size\b|\bplayers\b|\bentrances?\b|\bwhere is\b`)
)

// dungeonKeyFact says the data holds no key or attunement requirement of a dungeon or raid.
const dungeonKeyFact = "Dungeon keys and attunements: the game data holds no key or attunement requirement for any dungeon or raid: no row links a key to a door or an instance, none lists which instances need a key, an attunement or an entry quest, " +
	"and none says how a key is made or found or what standing it needs (a key is an item row with a name, binding and required level; instances holds a level range, a group size and an entrance zone). " +
	"Say so; name no key, door, attunement quest chain or reputation from memory; only a guide page that was read may."

// heroicAbility is a warrior or paladin ability whose name carries "heroic": no dungeon mode.
var heroicAbility = regexp.MustCompile(`(?i)\bheroic (?:strike|throw|leap|presence|bearing|fury|rank)\b`)

// wyvernSting is a hunter spell, no wyvern flight: the flight line's "wyvern" must not read it.
var wyvernSting = regexp.MustCompile(`(?i)\bwyvern stings?\b`)

// heroicAccessAsk is a question about getting into a heroic dungeon: the level, reputation standing or key it needs, how it is unlocked, which dungeons have one.
var heroicAccessAsk = regexp.MustCompile(`(?i)\bheroics?\b[^.?!]{0,60}\b(?:unlock\w*|access\w*|enter\w*|entry|requir\w*|need\w*|keys?|reputation|rep|honou?red|revered|exalted|friendly|open\w*|attun\w*|qualif\w*|available|levels?|tokens?)\b|` +
	`\b(?:unlock\w*|access\w*|enter\w*|entry|requir\w*|need\w*|keys?|reputation|rep|honou?red|revered|exalted|attun\w*|qualif\w*|levels?|open\w*|tokens?)\b[^.?!]{0,60}\bheroics?\b|\bwhich (?:dungeons?|instances?)\b[^.?!]{0,30}\bheroics?\b`)

// heroicAccessFact says the data holds no heroic unlock.
const heroicAccessFact = "Heroic dungeon access: the game data holds no heroic unlock: no level, reputation standing or key a heroic dungeon needs, no list of which dungeons have a heroic mode and no heroic key or token row. " +
	"Say so; give no level, standing or key from memory; only a guide page that was read may."

// limitTopics are the game limits and tools the game data holds nothing on: a question that touches one gets the line that says so.
// travelTimesAsk is a question about how often the hearthstone can be used, a boat, zeppelin, tram or airship schedule or ride time, or what a flight costs or takes.
var travelTimesAsk = regexp.MustCompile(`(?i)\bhearth(?:stone|stones|ing|ed)?\b.{0,40}\b(cooldown|cool down|cds?|timer|how often|reuse\w*|how long|minutes?)\b|\b(cooldown|cool down|cds?|timer)\b.{0,20}\bhearth|\bhow (?:often|soon|long)\b.{0,40}\bhearth(?:stone|stones|ing|ed)?\b|\b(boats?|zeppelins?|ferr(?:y|ies)|airships?|trams?)\b.{0,50}\b(schedule|how often|how long|every|minutes?|wait\w*|fares?|costs?|price|how much)\b|\b(schedule|how often|how long)\b.{0,30}\b(boats?|zeppelins?|ferr(?:y|ies)|airships?|trams?)\b|\bflight (path|master)s?\b.{0,40}\b(costs?|price|fares?|how much|how long|how many minutes)\b|\bhow (long|much)\b.{0,20}\b(is|does)\b.{0,15}\b(?:flight|tram)\b|\b(?:costs?|prices?|fares?|how much)\b.{0,30}\b(?:to fly|flying|flights?|a flight)\b|\bhow much\b.{0,20}\bto fly\b|\bwhat does it cost to fly\b|\b(?:flights?|flying|fly|gryphons?|wind ?riders?|bats?|hippogryphs?)\b[^.?!]{0,40}\b(?:costs?|prices?|fares?|discounts?|cheaper|expensive|free|gold|silver)\b|\b(?:costs?|prices?|fares?|discounts?|cheaper|expensive|free)\b[^.?!]{0,40}\b(?:flights?|flying|fly|gryphons?|wind ?riders?|hippogryphs?)\b|` + flightTimeAsk)

// flightTimeAsk is the words of a question how long a flight, a gryphon, wind rider or hippogryph ride, or a boat, zeppelin or tram ride takes: "how many minutes is the flight", "what is the flight time", "how long will the
// flight take", "how quickly can I fly from Orgrimmar to the Crossroads", "what is the longest flight", "is the gryphon ride long".
const flightTimeAsk = `\bflight (?:times?|duration|length)\b|\b(?:how many minutes|how many seconds|how much time|how long|how quick\w*|how fast|how soon)\b[^.?!]{0,50}\b(?:flights?|fly|flying|flies|gryphons?|wind ?riders?|hippogryphs?|wyverns?|bat ride|zeppelins?|ferr(?:y|ies)|airships?|boat ride)\b|\b(?:gryphon ride|wind ?rider ride|hippogryph ride|bat ride|zeppelin ride|boat ride|ferry ride)\b[^.?!]{0,40}\b(?:take|takes|taking|minutes?|long|short|quick\w*|duration)\b|\b(?:is|was|are) the (?:\w+ ){0,3}(?:flights?|flight paths?)\b[^.?!]{0,40}\b(?:long|short|quick\w*)\b|\b(?:longest|shortest|quickest|fastest|slowest)\b[^.?!]{0,15}\b(?:flights?|flight paths?|rides?)\b`

// ridingAsk is a question about the riding skill or a mount: the skill, its trainer, level or cost, learning to ride, or riding a named kind of mount.
var ridingAsk = regexp.MustCompile(`(?i)\briding\b|\b(?:flying|flight) (?:skill|training|trainers?)\b|\b(mounts?|mounted|saddles?|bridles?|steeds?|warhorse|felsteed|dreadsteed|chargers?|frostwolf howler)\b|\bcan (?:i|we|my \w+) ride (?:at|by|yet|before|until|now|already|a mount|one)\b|\b(?:learn(?:ing)?|train(?:ing)?) to ride\b|\bride (?:a |an |the |my |your )?(?:horses?|kodos?|rams?|wolf|wolves|raptors?|mechanostriders?|striders?|sabers?|nightsabers?|frostsabers?|tigers?|skeletal)\b`)

// ridingFact says the data holds no riding skill, trainer or mount vendor.
const ridingFact = "Riding and mounts: the game data holds no riding skill, riding trainer, riding training cost or level, no mount speed (what a riding skill or a mount adds to running speed), no mount vendor or drop, and no reputation or race requirement for a mount. What it does hold is a mount item's required level and binding. Say so; give no trainer, training or gold price, riding level, speed percentage or reputation from memory."

// ridingMore is a racial mount named with its trainer, its vendor or its price ("the kodo trainer", "how much is the skeletal horse", "buy a mechanostrider"). A kodo, ram, wolf or raptor
// is a hunter's pet too, so a pet, taming or feeding word keeps the question out of it (ridingPetWords).
var (
	mountKind  = `(?:horses?|kodos?|rams?|wolf|wolves|raptors?|mechanostriders?|striders?|battlestriders?|galestriders?|nightsabers?|frostsabers?|dawnsabers?|mistsabers?|stormsabers?|sabercats?|saber|skeletal (?:war)?horses?|warhorses?|stallions?|palominos?|mares?|war ?steeds?|sea turtles?|roosters?|prideclaws?|zulian tigers?|war tigers?)`
	ridingMore = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b` + mountKind + ` (?:trainers?|vendors?|masters?|breeders?|instructors?|merchants?)\b`),
		regexp.MustCompile(`(?i)\b(?:costs?|prices?|how much|buy|buying|purchase|purchasing|sold|sells?)\b[^.?!]{0,30}\b` + mountKind + `\b`),
		regexp.MustCompile(`(?i)\b` + mountKind + `\b[^.?!]{0,30}\b(?:costs?|prices?|how much|cost)\b`),
		regexp.MustCompile(`(?i)\b(?:get|obtain|find|learn)\b[^.?!]{0,20}\b(?:horses?|skeletal horses?|stallions?|palominos?|mares?|mechanostriders?|striders?)\b`),
		regexp.MustCompile(`(?i)\b(?:which|what) (?:races?|factions?)\b[^.?!]{0,30}\b` + mountKind + `\b`),
		regexp.MustCompile(`(?i)\b(?:learn|need|train|skill|requires?|unlock)\b[^.?!]{0,30}\b(?:to|in order to|so i can|before i can) (?:use|ride|mount|get on)\b[^.?!]{0,10}\b(?:my|a|the|your) (?:\w+ )?` + mountKind + `\b`),
		regexp.MustCompile(`(?i)\b(?:paladin|warlock)s?(?:'s)?\s+(?:horse|mount|steed|warhorse|charger)\b[^.?!]{0,30}\b(?:free|costs?|prices?|gold|pay|paid|buy|cheap|expensive)\b`),
		regexp.MustCompile(`(?i)\b` + mountProper + `\b`),
		regexp.MustCompile(`(?i)\b(?:reputations?|reps?|standing|exalted|honou?red|revered|friendly)\b[^.?!]{0,40}\b` + mountKind + `\b|\b` + mountKind + `\b[^.?!]{0,40}\b(?:reputations?|reps?|standing|exalted|honou?red|revered)\b`),
	}
	// mountProper is a mount named by its own name, with no word of a mount, a trainer or a price beside it: Swift Razzashi Raptor, Deathcharger's Reins, Qiraji Battle Tank, Whistle of the Ivory Raptor, Winterspring Frostsaber, Frostwolf Howler.
	mountProper = `(?:swift\s+(?:[a-z']+\s+){0,2}` + mountKind + `|deathcharger(?:'s)?(?: reins)?|razzashi raptors?|(?:qiraji )?(?:battle ?tanks?|resonating crystals?)|(?:reins|whistle|horn|bridle) of (?:the )?[a-z']+(?: [a-z']+)?|winterspring frostsabers?|frostwolf howler|stormpike battle chargers?)`
	mountNamed  = `(?:swift\s+(?:[a-z']+\s+){0,2}` + mountKind + `|black war (?:steeds?|kodos?|rams?|wolf|wolves|raptors?|mechanostriders?|tigers?|sabers?|nightsabers?)|(?:epic|ground|basic|slow|fast) mounts?|mounts?|mounted|riding|steeds?|` + mountKind + `)`
	mountSpeed  = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(?:speed|fast|faster|fastest|quicker|slower|slowest)\b[^.?!]{0,40}\b` + mountNamed + `\b`),
		regexp.MustCompile(`(?i)\b` + mountNamed + `\b[^.?!]{0,40}\b(?:speed|fast|faster|fastest|quicker|slower|slowest)\b`),
		regexp.MustCompile(`(?i)\b\d{2,3} ?% ?(?:mounts?|faster|speed|movement|run)`),
		regexp.MustCompile(`(?i)\b(?:speed|faster)\b[^.?!]{0,20}\b\d{2,3} ?%|\bhow fast\b[^.?!]{0,25}\b(?:run|walk|move|ride|travel)\b|\b(?:run|running|movement|walking|mounted) speed\b`),
	}
	mountGhost      = regexp.MustCompile(`(?i)\b(?:ghost|spirit|corpse|wolf form|travel form|ghost wolf|cheetah|dash|sprint|sprinting|aspect of the)\b`)
	mountPossessive = regexp.MustCompile(`(?i)\b` + mountKind + `'s?\b`)
	// mountFoodName is a dish or a part of a beast that carries a mount's name (Hot Wolf Ribs, Tender Wolf Steak, Roast Raptor, Heavy Kodo Stew, Wolf Meat): no mount is asked.
	mountFoodName  = regexp.MustCompile(`(?i)\b(?:(?:hot|tender|lean|spiced|charred|roast(?:ed)?|smoked|grilled|baked|boiled|barbecued|crispy|tough|heavy|cooked|raw) )?` + mountKind + ` (?:meat|ribs?|steaks?|chops?|stew|flesh|liver|haunch|bites?|rump|roast|jerky|brisket|pie|sausage|hides?|pelts?|leather|claws?|fangs?|tails?|hearts?|eggs?|feathers?)\b|\b(?:hot|tender|lean|spiced|charred|roast(?:ed)?|barbecued|heavy|tough) ` + mountKind + `\b`)
	ridingPetWords = regexp.MustCompile(`(?i)\b(?:pets?|tam(?:e|es|ed|ing)|feed\w*|food|diet|beast mastery|stables?|stabled)\b`)
)

// ridingLevelAsk is a question at what level a character may ride, in words that name no riding skill or mount: "can a dwarf paladin ride at level 40", "what is the earliest level to ride",
// "what level can I ride at". A boat, zeppelin, flight or tram ride is no riding skill (ridingTransport).
var (
	ridingLevelAsk = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bride\b[^.?!]{0,10}\b(?:at|by|before|until|from)\b[^.?!]{0,10}\b(?:level|lvl|\d{1,2})\b`),
		regexp.MustCompile(`(?i)\b(?:earliest|lowest|first|minimum|min)\b[^.?!]{0,25}\b(?:level|lvl)\b[^.?!]{0,25}\b(?:to|can|could)\b[^.?!]{0,10}\b(?:ride|mount up)\b`),
		regexp.MustCompile(`(?i)\b(?:what|which|at what|from what|when)\b[^.?!]{0,15}\b(?:level|lvl)\b[^.?!]{0,30}\b(?:can|do|does|will|could|should|may)\b[^.?!]{0,30}\b(?:ride|mount up)\b`),
		regexp.MustCompile(`(?i)\b(?:level|lvl)\b[^.?!]{0,20}\b(?:to|before|until) (?:i can |we can |you can )?(?:ride|mount up)\b`),
		regexp.MustCompile(`(?i)\b(?:what|which)\b[^.?!]{0,25}\b(?:do|does|can|will|would|should)\b[^.?!]{0,25}\b(?:ride|mount up)\b`),
	}
	ridingTransport = regexp.MustCompile(`(?i)\b(?:boats?|zeppelins?|ferr(?:y|ies)|airships?|trams?|gryphons?|wind ?riders?|hippogryphs?|bats?|wyverns?|flights?|elevators?|lifts?|taxi|carts?|rides? (?:to|from))\b`)
)

// ridingMoreAsk is a mount-kind question the riding line answers.
func ridingMoreAsk(text string) bool {
	if ridingPetWords.MatchString(text) {
		return false
	}
	if !ridingTransport.MatchString(text) {
		for _, re := range ridingLevelAsk {
			if re.MatchString(text) {
				return true
			}
		}
	}
	text = mountFoodName.ReplaceAllString(mountPossessive.ReplaceAllString(text, " "), " ") // a ram's horn is no ram, and Hot Wolf Ribs are no wolf
	for _, re := range ridingMore {
		if re.MatchString(text) {
			return true
		}
	}
	if !mountGhost.MatchString(text) { // a ghost's, a druid's or a shaman's own speed is no mount's
		for _, re := range mountSpeed {
			if re.MatchString(text) {
				return true
			}
		}
	}
	return false
}

// serviceNPCPointer ends the lines for an innkeeper, flight master, stable master, battlemaster or repair vendor: the game data holds none of them, the player's QuestieDB holds each one's service flag and place.
const serviceNPCPointer = " Where an innkeeper, flight master, stable master, battlemaster or repair vendor stands is not in the game data but is in the player's QuestieDB: call find_vendor (kind inn, flight, stable, battlemaster or repair, with the zone) and name the NPC, place and coordinates it returns; when it finds none, say so and name none from memory."

// flightPathAsk is a question about which flight path to discover, where a flight master stands, which nodes connect, or what a node is called.
var flightPathAsk = regexp.MustCompile(`(?i)\bflight (?:paths?|masters?|points?|nodes?|routes?|connections?)\b|\bfly(?:ing)? (?:from|between)\b.{0,40}\b(?:to|and)\b|\bcan (?:the )?(?:alliance|horde)\b.{0,15}\bfly\b|\bflightmasters?\b|\b(?:gryphon|wind ?rider|bat|hippogryph) (?:masters?|handlers?|paths?|routes?)\b|\btaxi (?:paths?|nodes?|masters?)\b|\b(?:fly|flying|flight)\b[^.?!]{0,30}\b(?:between|across|to another|to the other) (?:continents?|kalimdor|eastern kingdoms|outland|islands?)\b|\b(?:fly|flying|flight)\b[^.?!]{0,30}\bcontinents?\b|\b(?:gryphons?|wind ?riders?|hippogryphs?|bats?) (?:from|to|between|ride|rides)\b|\b(?:taxi|taxis|wyverns?)\b|\b(?:wind ?rider|wyvern|bat) (?:masters?|handlers?)\b|\bwhere (?:can|could|do|does|would) (?:i|we|you|one)\b[^.?!]{0,12}\bfl(?:y|ies|ight)\b|\bfl(?:y|ying) (?:from|to)\b|` + flightMoreAsk)

// flightNodeNames are the flight points of the original continents a player names when asking whether to discover one: "should I discover Splintertree Post on my way to Ashenvale".
const flightNodeNames = `sentinel hill|lakeshire|darkshire|thelsamar|menethil(?: harbor)?|southshore|refuge pointe|aerie peak|nethergarde keep|kargath|thorium point|morgan'?s vigil|chillwind camp|light'?s hope chapel|hammerfall|flame crest|crossroads|splintertree post|zoram'?gar outpost|astranaar|auberdine|rut'?theran village|feathermoon stronghold|ratchet|gadgetzan|marshal'?s refuge|cenarion hold|everlook|talonbranch glade|bloodvenom post|camp mojache|shadowprey village|sun rock retreat|stonetalon peak|freewind post|nijel'?s point|theramore|tarren mill|the sepulcher|revantusk village|grom'?gol|stonard|valormok|booty bay|brackenwall village|mudsprocket|thalanaar|nighthaven|talrendis point|forest song`

// flightMoreAsk is the other ways to ask about a flight path: "the flight from Stormwind to Booty Bay", the hops or stopovers of a flight, flying through or via a town, flying straight from one city to another, going somewhere by flight.
const flightMoreAsk = `\bflights?\s+(?:from|to|between|times?|durations?|options?)\b|\b(?:fl(?:y|ies|ying)|flights?|gryphons?|wind ?riders?|hippogryphs?)\b[^.?!]{0,40}\b(?:through|via|stop ?overs?|hops?|layovers?|connect\w*|direct\w*)\b|\b(?:hops?|stop ?overs?|layovers?|direct)\b[^.?!]{0,30}\b(?:flights?|fl(?:y|ies|ying)|gryphons?|wind ?riders?|hippogryphs?)\b|\bfl(?:y|ies|ying)\b[^.?!]{0,15}\b(?:straight|directly|non-?stop|all the way|there)\b[^.?!]{0,15}\b(?:from|to)\b|\b(?:by|via|using)\b (?:a |the )?(?:flights?|flight paths?|gryphons?|wind ?riders?|hippogryphs?)\b|\b(?:can|could|to|before|until)\b[^.?!]{0,10}\bfl(?:y|ying) (?:there|here|to it|from there|from here)\b|\bfl(?:y|ies) (?:me|us|you|them)\b|\b(?:discover\w*|unlock\w*|pick(?:ing)? up|open(?:ing)?)\b[^.?!]{0,25}\b(?:` + flightNodeNames + `)\b`

// transportSideAsk is a question about which faction may ride a boat, zeppelin, tram or airship, or which ports one joins.
var transportSideAsk = regexp.MustCompile(`(?i)\b(boats?|zeppelins?|ferr(?:y|ies)|airships?|trams?)\b.{0,60}\b(horde|alliance|faction|neutral|both sides|either side|each side|my side|our side|other side)\b|\b(horde|alliance|faction|neutral|both sides|either side|each side|other side)\b.{0,60}\b(boats?|zeppelins?|ferr(?:y|ies)|airships?|trams?)\b|\bwhich (?:boats?|zeppelins?|ferr(?:y|ies)|airships?)\b|\bwhere (?:does|do) the (?:boats?|zeppelins?|ferr(?:y|ies)|airships?)\b.{0,30}\bgo\b`)

// hearthstoneAsk is a question about the hearthstone itself: where it binds, how to change or replace it, what it does, or where it takes you.
var hearthstoneAsk = regexp.MustCompile(`(?i)\bhearth(?:stone|stones|ing|ed)?\b|\bhome (?:location|inn|bind|point)\b|\b(?:set|change|make|move|switch) (?:my |your |this |the )?(?:home|inn)\b|\bbind(?:ing|s)? (?:me |my \w+ )?(?:at|in|to)\b[^.?!]{0,25}\b(?:inn|innkeepers?|home|town|city|capital|stormwind|ironforge|darnassus|orgrimmar|undercity|thunder bluff|goldshire|booty bay|gadgetzan|everlook|ratchet|crossroads|sentinel hill|southshore|tarren mill|menethil|auberdine|theramore|kargath|aerie peak|refuge pointe)\b|\b(?:inn|innkeepers?)\b[^.?!]{0,25}\bbind\w*\b|\bbind(?:ing)? (?:point|location|place|spot|area)\b|\bmy (?:bind|home) (?:point|spot|place|location|town)\b|\bwhere\b[^.?!]{0,30}\bbind\b|\bplace to bind\b|\bbind(?:ing)? (?:me |us |my \w+ )?(?:at|in)\b|\bbind(?:ing)?\b[^.?!]{0,12}\b(?:home|hearth\w*)\b|\bwhere (?:am i|is my \w+) bound\b|\bam i bound\b|\brebind\w*|\b(?:my|your) bind\b\s*(?:point|spot|place|location|town|when|if|after|changes?|\?|$)|\bbound to\b[^.?!]{0,15}\binns?\b|\binns?\b[^.?!]{0,25}\bbound\b|\bbind(?:ing)?\b[^.?!]{0,12}\b(?:cost|costs|price|fees?|free|cooldown|limit)\b`)

// levelMilestoneAsk is a question what a character should have done, learned or unlocked by a level: a level checklist or milestones, "what unlocks at 40", "what should I have by level 30".
var levelMilestoneAsk = regexp.MustCompile(`(?i)\b(?:checklist|milestones?|to-?do list)\b.{0,30}\b(?:level|lvl|\d{1,2})\b|\b(?:level|lvl)\s*\d{1,2}\b.{0,20}\b(?:checklist|milestones?)\b|\bwhat\b.{0,30}\b(?:happens|changes|unlocks?|opens up|do i unlock|becomes? available|is available)\b.{0,20}\b(?:at|by|when i (?:hit|reach)|after)\b.{0,12}\d{1,2}\b|\bwhat\b.{0,25}\b(?:should i (?:already )?have(?: done)?|do i need to have(?: done)?)\b.{0,25}\b(?:by|at|before)\b.{0,12}\d{1,2}\b|\bbefore (?:level|lvl)\s*\d{1,2}\b.{0,40}\b(?:do|get|have|learn|buy|finish)\b|\banything (?:new|special)\b.{0,20}\b(?:ding|level up|next level)`)

// goldTargetAsk is a question how much gold the character should have or save: by a level, for riding or a mount, bags, gear or training, or what to spend gold on.
var goldTargetAsk = regexp.MustCompile(`(?i)\bhow (?:much|many) (?:gold|money|silver|coins?)\b.{0,30}\b(?:should i (?:have|save|carry|keep)|do i need|will i need|to (?:have|save)|is enough)\b|\bhow (?:much|many) (?:gold|money|silver|coins?)\b.{0,25}\b(?:for|on)\b.{0,15}\b(?:gear|armou?r|weapons?|bags?|training|mount|riding|level \d+)\b|\bhow (?:rich|wealthy)\b.{0,20}\b(?:should|do|must) (?:i|we|you)\b|\b(?:gold|money|silver)\b.{0,20}\bshould i (?:have|save|keep|carry|bring|set aside|put aside)\b|\bhow much (?:gold|money)\b.{0,25}\b(?:does|do|would|should) (?:a|an|the|most|your|the average)\b.{0,20}\b(?:players?|characters?|people|chars?)\b.{0,15}\b(?:have|carry|own|hold)\b|\bhow much\b.{0,25}\b(?:save|saving|set aside|put aside|budget)\b.{0,20}\b(?:mount|riding|level \d+|bags?|gear|training|epic)\b|\b(?:levell?ing|leveling)\b.{0,25}\bcosts?\b.{0,15}\b(?:gold|money)\b|\bwhat should i (?:spend|save|use) (?:my |the )?(?:gold|money|coin)\b|\bwhat (?:gold|money)\b.{0,25}\b(?:do|should|will) i\b.{0,20}\b(?:need|have|save|carry|keep)\b|\b(?:gold|money)\b.{0,15}\b(?:target|goal|budget|benchmark)\b|\bwhat should i (?:buy|get|purchase)\b.{0,15}\b(?:at|by|before)\s+(?:level|lvl)?\s*\d{1,2}\b|\b(?:how much|enough) (?:gold|money)\b.{0,25}\b(?:by|at)\s+(?:level|lvl)?\s*\d{1,2}\b`)

// classPriceAsk is a question what a class trainer charges: for its spells and abilities, a rank of one ("how much to learn Frostbolt Rank 3"), everything up to a level ("the total training cost to level 40") or the class trainer itself.
var classPriceAsk = regexp.MustCompile(classPriceBase.String() + `|` + classPriceMore)

// classPriceBase is the class trainer or spell price question the line answered before the rank, level and total wordings.
var classPriceBase = regexp.MustCompile(`(?i)\b(class trainers?|` + classTrainer + `)\b.*\b(costs?|prices?|charges?|gold|silver|copper|how much)\b|\b(costs?|prices?|charges?|how much)\b.*\b(class trainers?|` + classTrainer + `)\b|\b(how much|costs?|prices?)\b.*\b(train|trains|training|learn|learning)\b.*\b(spells?|abilit(y|ies))\b`)

const classPriceMore = `\b(?:how much|costs?|prices?|total|gold|money|silver|copper)\b[^.?!]{0,50}\b(?:train|trains|training|trained|learn|learning)\b[^.?!]{0,60}\b(?:ranks?|everything|all (?:of )?(?:my|the|these|those)|new|up to|to level|until|by level|through level|level \d{1,2}|(?:at|by) \d{1,2})\b|` +
	`\b(?:pay|paying|spend|charged?|charges?)\b[^.?!]{0,30}\b(?:spell|ability|abilities|class|skill)s? (?:training|trainers?)\b|\b(?:spell|class) training\b[^.?!]{0,20}\b(?:free|costs?|gold|expensive|cheap)\b|` +
	`\b(?:ranks?|everything|all (?:of )?(?:my|the)|new)\b[^.?!]{0,30}\b(?:cost|costs|price|how much)\b[^.?!]{0,20}\b(?:to )?(?:train|learn)\b|\b(?:total|whole|full) (?:class )?(?:training|trainer) (?:cost|bill|price)s?\b|` +
	`\b(?:spells?|abilit(?:y|ies))\b[^.?!]{0,25}\b(?:cost|price)\b[^.?!]{0,30}\b(?:up to|to level|until|by level|level \d{1,2})\b`

// classPriceNot are the words that make a training price a profession rank or recipe, a weapon skill, riding or a talent respec: each has its own line or a row of the data.
var classPriceNot = regexp.MustCompile(`(?i)\b(?:riding|mounts?|flying|professions?|alchemy|blacksmith\w*|cooking|enchanting|engineering|first aid|fishing|herbalism|leatherwork\w*|mining|skinning|tailoring|lockpicking|recipes?|patterns?|plans?|formulas?|journeyman|expert|artisan|apprentice|weapons?|weapon masters?|polearms?|staves|staff|swords?|axes|maces|daggers|fist|bows?|crossbows?|guns?|thrown|dual[- ]wield\w*|languages?|talents?|respec\w*|pets?)\b`)

// trainMoney is the words of a question what training costs, cut from a gold-target question: the money check of the spells due answers it.
var trainMoney = regexp.MustCompile(`(?i)\b(?:to|for|on) (?:train|training|learn|learning)\b`)

// gearCheckpointAsk is a question whether the character is geared for a level or a dungeon, or what gear to have by a level.
var gearCheckpointAsk = regexp.MustCompile(`(?i)\bwhat (?:gear|armou?r|weapons?|equipment|items?)\b.{0,30}\b(?:should i (?:have|be wearing|be using)|do i need)\b.{0,25}\b(?:at|by|before|for)\b.{0,10}\d{1,2}\b|\bam i (?:well[- ]|fully |under[- ])?(?:geared|equipped|ready|prepared)\b.{0,25}\b(?:for|at)\b|\bis my gear\b.{0,25}\b(?:ok|okay|good|enough|fine|on par|behind|ready)\b|\bwhat gear should i have\b`)

// uniqueAsk is a question whether an item is unique or only one may be held, or whether two copies of a ring or trinket can be worn at once: "are rings
// unique-equipped", "can I wear two of the same ring", "can I wear the same ring on both fingers", "can I equip two copies of a trinket".
var uniqueAsk = regexp.MustCompile(`(?i)\bunique(?:-equipped)?\b|\bonly one\b.*\b(carry|equip|wear|hold)\b|\b(carry|equip|wear|hold)\b.*\bonly one\b|` +
	`\b(?:wear|equip\w*|put on|use|carry|have|hold)\b.{0,50}\b(?:same|identical|duplicates?|cop(?:y|ies)|twice|two of)\b.{0,30}\b(?:rings?|trinkets?|necklaces?|amulets?)\b|` +
	`\b(?:same|identical|duplicates?|cop(?:y|ies)|two of)\b.{0,30}\b(?:rings?|trinkets?)\b.{0,40}\b(?:both|each|twice|two|slots?|fingers?|worn|wear|equip\w*)\b|` +
	`\b(?:two|2|both)\b.{0,12}\b(?:rings?|trinkets?)\b.{0,30}\b(?:same|identical|twice)\b|` +
	`\b(?:two|2|more than one|multiple|several|a second|another)\b(?: cop(?:y|ies))?(?: of)? \[|\[[^\]]+\].{0,20}\b(?:twice|two copies|more than once|duplicates?)\b`)

// vendorRulesAsk is a question about a vendor's rules rather than one item's price: buying an item back, a reputation discount, whether every vendor charges the same, or a vendor's stock and restock.
var vendorRulesAsk = regexp.MustCompile(`(?i)` + vendorQualityAsk + `|\bbuy ?back\b|\b(?:vendors?|merchants?)\b.{0,40}\b(?:discounts?|cheaper|restock\w*|re-?stock\w*|run out|stock)\b|\b(?:discounts?|cheaper)\b.{0,30}\b(?:vendors?|merchants?|reputation|honou?red|friendly|revered|exalted)\b|` +
	`\b(?:buy|sell|vendor)(?: price)?\b.{0,30}\b(?:price|prices)\b.{0,30}\b(?:same|differ\w*|change\w*|vary|varies|reputation|standing)\b|\bsame price\b.{0,30}\b(?:vendors?|merchants?|everywhere)\b|\b(?:vendors?|merchants?)\b.{0,20}\b(?:same|differ\w*) prices?\b|` +
	`\brepurchas\w+\b|\b(?:undo|reverse|revert|take back|get back|recover|reclaim|re-?buy)\b[^.?!]{0,40}\b(?:sold|sell\w*|sale|vendor\w*|merchants?)\b|\b(?:sold|sell|selling|vendored)\b[^.?!]{0,40}\b(?:by mistake|by accident|accidentally|get (?:it|them|that|this) back|buy (?:it|them|that|this) back|take (?:it|them|that|this) back)\b|` + vendorStockAsk)

// vendorStockAsk is the words of a question about a vendor's limited stock: an item with a limited supply, a vendor that sold out or is out of stock, when it gets more, and whether its items come back or respawn.
const vendorStockAsk = `\b(?:limited|finite|restricted)[- ](?:supply|stock|quantit(?:y|ies)|numbers?)\b|\b(?:sold out|out of stock|sells? out|runs? out of)\b[^.?!]{0,60}\b(?:vendors?|merchants?|items?|stock|more|again|back)\b|\b(?:vendors?|merchants?)\b[^.?!]{0,40}\b(?:sold out|out of stock|refresh\w*|replenish\w*|resuppl\w*|(?:get|gets|getting|have|has|bring|brings) (?:more|new|fresh)|more stock|comes? back)\b|\b(?:vendors?|merchants?)\b[^.?!]{0,40}\b(?:items?|stock|goods|wares|inventory|recipes?|plans?|patterns?)\b[^.?!]{0,25}\b(?:respawn\w*|spawn\w*|come back|comes back|return\w*|reset\w*)\b|\b(?:restock\w*|re-?stock\w*)\b[^.?!]{0,30}\b(?:timers?|times?|rates?|schedules?|how (?:long|often)|every)\b|\bhow (?:long|often)\b[^.?!]{0,30}\b(?:re-?stock\w*)\b`

// vendorStockRE is vendorStockAsk as a question, and rareWord a word that makes a respawn question about a creature after all.
var (
	vendorStockRE = regexp.MustCompile(`(?i)` + vendorStockAsk)
	rareWord      = regexp.MustCompile(`(?i)\b(?:rares?|elites?|named|bosse?s?|mobs?|creatures?)\b`)
)

// buybackWords make a question one about a vendor's buyback, not the size of a stack: how many items a vendor keeps for it is that line's.
var buybackWords = regexp.MustCompile(`(?i)\bbuy ?back\b|\brepurchas\w+\b`)

// itemLevelAsk is a question what an item level is or means beside the level an item needs, or whether a character can equip an item above its level, asked with no item linked: "what is the difference between item level and
// required level", "can I equip an item above my level", "does a higher item level mean I can equip it earlier".
var itemLevelAsk = regexp.MustCompile(`(?i)\b(?:item level|ilvl|ilevel)\b[^.?!]{0,50}\b(?:required|requirements?|requires?|equip\w*|wear\w*|use|usable|needs?|min(?:imum)?)\b|\b(?:required|requirements?|requires?|equip\w*|wear\w*|min(?:imum)?)\b[^.?!]{0,40}\b(?:item level|ilvl|ilevel)\b|` +
	`\b(?:difference|different|same|mean|means|matter|matters|used for|for)\b[^.?!]{0,25}\b(?:item level|ilvl|ilevel)\b|\b(?:equip\w*|wear\w*|use|put on|wield\w*)\b[^.?!]{0,30}\b(?:above|over|higher than|too high|beyond|before|under|below|lower than)\b[^.?!]{0,10}\b(?:my|the|its|your) (?:level|required level)\b|` +
	`\b(?:items?|gear|armou?r|weapons?)\b[^.?!]{0,20}\b(?:above|over|higher than|beyond|too high for)\b[^.?!]{0,10}\b(?:my|your) level\b|\b(?:can|could|may)\b[^.?!]{0,15}\b(?:equip|wear|use)\b[^.?!]{0,30}\b(?:before|below|under) (?:the |its )?(?:required |minimum )?level\b`)

// itemLevelFact says what the item rows hold of an item's level and of the level it needs.
const itemLevelFact = "Item level and required level: an item row holds two numbers, item_level (a rating of how strong the item is) and required_level (the lowest character level that may equip or use it; none listed means any level may). " +
	"Only the required level limits a character: one below it cannot equip or use the item, and a higher item level never raises or lowers it. The data holds no formula that links the two and no rule beyond them. " +
	"Say so; read the levels off the item's own row, and give no level from memory."

// vendorQualityAsk is a question what a vendor pays for or charges for items of a quality or kind ("how much does a vendor give for gray items", "what do I get for selling a green item"): the data holds one price per item row
// and no price by quality.
const vendorQualityAsk = `\b(?:how much|what (?:price|do (?:i|you) get|will a vendor (?:pay|give)|does a vendor (?:pay|give)))\b[^.?!]{0,60}\b(?:gr[ae]y|white|green|blue|purple|epic|rare|uncommon|common|poor|junk|quality)\b[^.?!]{0,20}\b(?:items?|gear|drops?|loot|armou?r|weapons?)\b|` +
	`\b(?:sell|vendor|buy) prices? (?:of|for)\b[^.?!]{0,15}\b(?:gr[ae]y|white|green|blue|purple|epic|rare|uncommon|common|poor|junk)\b[^.?!]{0,20}\b(?:items?|gear|drops?|loot)\b`

// vendorRulesFact says the data holds one buy and sell price per item and no vendor rule.
const vendorRulesFact = "Vendor rules: the game data holds one buy price and one sell price for an item (items.buy_price, items.sell_price) and the price a vendor row lists, and whether stock was seen limited; it holds no buyback rule (how many items or how long a vendor keeps a sold item), no reputation discount (what a standing takes off a price), no restock time or stock count, no rule on which vendors charge a different price, and no price by an item's quality or kind (each item's own price is on its row). Say so; give no buyback window, discount percentage or restock time from memory."

// shirtAsk is a question about a shirt, or about what a tabard does for the character: "do shirts give stats", "can a warrior wear a shirt", "does a tabard replace my chest armor".
var shirtAsk = regexp.MustCompile(`(?i)\bshirts?\b|\btabards?\b.{0,60}\b(?:stats?|armou?r|chest|class(?:es)?|slots?|wear|worn|equip\w*|replace\w*|upgrade\w*|better|best)\b|\b(?:wear|equip\w*|put on|replace\w*|which|best|better)\b.{0,40}\btabards?\b`)

// specChoiceAsk is a question about a profession specialization: Armorsmith or Weaponsmith (and its Swordsmith, Axesmith and
// Hammersmith branches), Dragonscale, Elemental or Tribal Leatherworking, Gnomish or Goblin Engineering, or a specialization named beside
// Blacksmithing or Leatherworking. "Engineering specialization" alone is the gnome racial, so Engineering needs Gnomish or Goblin beside it.
var specChoiceAsk = regexp.MustCompile(`(?i)\b(?:armou?rsmith\w*|weaponsmith\w*|(?:master )?(?:swordsmith|axesmith|hammersmith)\w*|dragonscale|(?:elemental|tribal) leather\w*|` +
	`(?:gnomish|goblin)\b.{0,40}\bengineer\w*|engineer\w*\b.{0,40}\b(?:gnomish|goblin)|(?:gnomish|goblin) or (?:gnomish|goblin)|` +
	`special(?:iz|is)\w+\b.{0,40}\b(?:blacksmith\w*|leatherwork\w*|alchem\w*|tailor\w*|enchant\w*|transmut\w*|mooncloth)|(?:blacksmith\w*|leatherwork\w*|alchem\w*|tailor\w*|enchant\w*)\b.{0,40}\bspecial(?:iz|is)\w+|` +
	`(?:potion|elixir|transmutation) master\w*|master of (?:elixirs?|potions?|transmut\w+)|(?:mooncloth|shadoweave|spellfire) tailor\w*|` +
	`\bwhich engineer\w* special(?:iz|is)\w+\b.{0,25}\b(?:should|pick|choose|best|better)|engineer\w* special(?:iz|is)\w+\b.{0,30}\b(?:pick|choose|choice|go for)|` +
	`special(?:iz|is)\w+\b.{0,30}\b(?:artisan|expert|journeyman)|\b(?:artisan|expert|journeyman)\b.{0,30}\bspecial(?:iz|is)\w+|` +
	`\b(?:leatherwork\w*|blacksmith\w*|engineer\w*|alchem\w*|tailor\w*)\b.{0,30}\b(?:branch(?:es)?|spec|specs|sub-?specs?)\b|\b(?:branch(?:es)?|paths?)\b.{0,15}\b(?:of|in) (?:leatherwork\w*|blacksmith\w*|engineer\w*)|` +
	`\bleatherwork\w*\b.{0,40}\b(?:tribal|elemental)\b|\b(?:tribal|elemental)\b.{0,40}\bleatherwork\w*|` +
	`\bengineer\w*\b(?: \w+){1,5} special(?:iz|is)ations?\b|\bspecial(?:iz|is)ations? (?:in|for|of) engineer\w*|\bspecial(?:iz|is)(?:e|ing)\b.{0,30}\bengineer\w*|\bengineer\w*\b.{0,30}\bspecial(?:iz|is)(?:e|ing)\b|` +
	`\b(?:took|take|taken|chose|choose|chosen|picked|pick|become|became)\s+(?:the\s+)?(?:gnomish|goblin)\b|` +
	`\b(?:profession|crafting|trade ?skill)s?\b.{0,30}\bspecial(?:iz|is)\w+|\bspecial(?:iz|is)\w+\b.{0,30}\b(?:professions?|crafting|trade ?skills?)|` +
	`\b(?:unlearn\w*|forget\w*|abandon\w*|drop\w*|lose|give up)\b.{0,30}\bspecial(?:iz|is)ations?|` + craftSpecAsk + `)\b`)

// craftSpecAsk is a specialization asked beside a recipe, a craft or a made thing, with no branch named: "is Mooncloth Bag a specialization recipe", "can I make it without a specialization",
// "does Soul Pouch need a specialization", "do I need a specialization for Wolfshead Helm", "which recipes need a specialization".
const craftSpecAsk = `special(?:iz|is)ations?\b[^.?!]{0,25}\b(?:make|makes|making|craft\w*|let\w*|allow\w*|need\w*|require\w*)\b[^.?!]{0,45}\b(?:armou?r|weapons?|gear|swords?|axes?|hammers?|maces?|daggers?|boots|gloves|helms?|shoulders|bracers|belts?|cloaks?|vests?|robes?|leggings|pants|chestpieces?|breastplates?)\b|` +
	`\bengineering special(?:iz|is)ations?\b[^.?!]{0,30}\b(?:quests?|trainers?|requirements?|unlock\w*|choos\w*|choice|pick\w*|available|learn\w*|where|what level|which level|how (?:do|can) i|how to)\b|` +
	`\b(?:quests?|trainers?|requirements?|unlock\w*|where|learn\w*|how (?:do|can) i|how to)\b[^.?!]{0,30}\bengineering special(?:iz|is)ations?\b|` +
	`special(?:iz|is)ations?\b.{0,40}\b(?:recipes?|patterns?|schematics?|formulas?|craft\w*|bags?|pouch\w*|packs?|kits?|bombs?|grenades?|goggles|helm\w*|gadgets?|devices?|explosives?)|` +
	`(?:recipes?|patterns?|schematics?|formulas?|craft\w*|make|making|made|bags?|pouch\w*|packs?|kits?|bombs?|grenades?|goggles|helm\w*|gadgets?|devices?|explosives?)\b.{0,50}\bspecial(?:iz|is)ations?`

var engineeringSpec = regexp.MustCompile(`(?i)\bengineering specializations?\b`)

// gnomishGoblinDevice is an engineering item named Gnomish or Goblin ("Goblin Mining Helmet", "Gnomish Shrink Ray"): a question about making one is no question about the Gnomish or Goblin specialization.
var gnomishGoblinDevice = regexp.MustCompile(`(?i)\b(?:gnomish|goblin)\s+(?:army knife|battle chicken|cloaking device|death ray|goggles|ham radio|harm prevention belt|mind control cap|net-o-matic projector|poultryizer|rocket boots|shrink ray|universal remote|weather machine|"?boom"? box|bomb dispenser|construction helmet|dragon gun|jumper cables|land mine|mining helmet|mortar|radio|rocket fuel|rocket helmet|sapper charge)\b`)

// specChoiceFact says the data holds no profession specialization.
const specChoiceFact = "Profession specializations: the game data holds no specialization, branch or specialization-trainer row: no list of which branches a profession has, what a branch " +
	"teaches or gives up, the skill or quest that opens one, where its trainer stands or what it costs. Say so; name no branch's benefit, recipe list or requirement from memory. " +
	"What it does hold is each recipe's learn skill and where it is learned; a plan leaves a branch's recipes out unless the character knows them."

// jewelcraftAsk is a question about Jewelcrafting, prospecting an ore or cutting a gem: "what does prospecting Tin Ore give", "who teaches jewelcrafting", "what skill do I need to cut a Star Ruby".
// A prospector (a title or a quest giver) is none.
var jewelcraftAsk = regexp.MustCompile(`(?i)\bjewel[- ]?craft\w*|\bjewel(?:er|ler)s?\b|\bprospect(?:s|ed|ing|able)?\b|\bgem[- ]?(?:cut\w*|smith\w*)|` +
	`\b(?:cut|cuts|cutting)\b.{0,25}\b(?:gems?|gemstones?|malachite|tigerseye|shadowgem|moss agate|lesser moonstone|jade|citrine|aquamarine|star ruby|blue sapphire|large opal|azerothian diamond|huge emerald|black diamond)\b`)

// jewelcraftFact says the data holds no Jewelcrafting.
const jewelcraftFact = "Jewelcrafting and prospecting: the game data holds no Jewelcrafting skill line: no Jewelcrafting recipe, no gem cut (its skill, materials or result), no prospecting result (which gems and how many an ore gives, " +
	"which ore can be prospected, the skill it takes), no Jewelcrafting trainer and no Jewelcrafting levelling route. Say so; name no prospecting result, gem cut, cut skill or " +
	"Jewelcrafting trainer from memory. A gem or an ore is an item the data may hold, with the recipes of other professions that take it as a reagent (a crafting-uses line says which)."

// enchantGemWord names an enchant or a gem. Enchanting the profession ("Enchanting") and Enchanted items are neither, and disenchant has no word boundary before "enchant".
var enchantGemWord = regexp.MustCompile(`(?i)\b(?:enchants?|enchantments?|gems?|gemstones?|sockets?|socketed|jewel[- ]?craft\w*)\b`)

// enchantGemContext is wording that asks for a choice or an effect, so a bare mention does not match.
var enchantGemContext = regexp.MustCompile(`(?i)\b(?:best|better|good|great|which|what|worth|should|recommend\w*|put|putting|use|using|slot|work|works|fit|fits|give|gives|giving|stats?|bonus(?:es)?|effects?|rating|hit|crit|how much|how many|has|have|can|could|cut|cutting|craft\w*|make|replace\w*|overwrit\w*|both|two|stack\w*|exists?|there|cost\w*|cheap\w*|materials?|remove\w*|swap\w*)\b`)

// enchantGemAsk is a question that asks which enchant or gem to use, what one gives or what it fits: "best enchant for my chest", "does Enchant Weapon - Crusader work on a dagger",
// "which gem for my helm", "does my chest have a socket". A gem bag is a bag question.
func enchantGemAsk(text string) bool {
	text = gemBag.ReplaceAllString(text, " ")
	return (enchantGemWord.MatchString(text) || enchantShortAsk(text)) && enchantGemContext.MatchString(text)
}

// gemBag is a gem bag, a bag question and no gem question.
var gemBag = regexp.MustCompile(`(?i)\bgem bags?\b`)

// enchantGemFact says the data holds no enchant effect and no gem.
const enchantGemFact = "Enchants and gems: the game data holds no enchant effect (no stat or amount an enchant gives), no weapon type an enchant fits and no ranking of enchants, " +
	"and no gem item, gem color, socket or socket bonus. Say so; name no enchant as best, no enchant stat or amount and no gem from memory, and rate none against another. " +
	"What it does hold is each Enchanting formula as a recipe (its learn skill, where it is learned and its materials); the slot of a formula is the word after \"Enchant\" in its name (Enchant Chest - ..., Enchant Boots - ...), and a slot no formula is named for has no Enchanting formula in the data; an enchant on a worn item is left out of that item's stats."

// engravingRuneAsk is a question about the engraving runes of Season of Discovery ("Rune of Aegis", "an engraving rune", "how many runes can I have"). A mage's Rune of Teleportation and Rune of Portals are spell
// reagents (the class reagent line's), and a Runed rod, Runecloth or an Ulduar rune is none of them.
var engravingRuneAsk = regexp.MustCompile(`(?i)\bengrav\w*|\bruneslots?\b|\brunes? slots?\b|\b(?:season of discovery|sod)\b.{0,40}\brunes?\b|\brunes?\b.{0,40}\b(?:season of discovery|sod)\b|\brune of (?:the |an? )?[a-z][a-z' ]+|\b(?:how many|which|what|where)\b.{0,30}\brunes\b|\bwhat is an? (?:\w+ )?rune\b`)

// mageRuneAsk is a mage's reagent rune: Rune of Teleportation and Rune of Portals.
var mageRuneAsk = regexp.MustCompile(`(?i)\brunes? of (?:teleportation|portals?)(?:\b[^:]|\b$)`)

// engravingRuneFact says what the data holds of an engraving rune.
const engravingRuneFact = "Engraving runes: the game data holds each rune (Rune of Aegis, Rune of Fortune and the like) as an item row with its required level, binding and vendor price, and holds no engraving rule, rune slot, limit on how many a " +
	"character may have, ability or effect for one, no class that may use one and no teacher or source beyond a vendor row. Say so; name no rune's ability, slot, class or source from memory. The model may read a guide page for the rest."

// armorKitEffectAsk is a question about what an armor kit gives or which one is best, not how to make or buy one: the armor it adds, what it fits, whether it stacks or replaces.
var armorKitEffectAsk = regexp.MustCompile(`(?i)\barmou?r kits?\b[^.?!]{0,60}\b(?:best|better|worse|worth|gives?|giving|adds?|bonus(?:es)?|effects?|stats?|stack\w*|replace\w*|overwrit\w*|apply|applies|applied|applying|work|works|permanent\w*|last|lasts|upgrade\w*|most|more|biggest|highest|enough|useful|which slots?|all (?:items|slots)|armou?r)\b|\b(?:best|better|worth|most|biggest|highest)\b[^.?!]{0,40}\barmou?r kits?\b|\bwhat does (?:an? |the )?(?:[a-z]+ )?armou?r kits? (?:do|give|add)\b|\barmou?r kits?\b[^.?!]{0,40}\b(?:can i (?:put|use|apply)|(?:on|onto|for) (?:my|a|an|the|every|all|any)\b|go(?:es)? on)|\bcan i (?:put|use|apply)\b[^.?!]{0,20}\barmou?r kits?\b|\b(?:which|what) armou?r kits?\b[^.?!]{0,30}\b(?:for|use|gives?|adds?|should)\b`)

// armorKitFact says the data holds no armor amount, stat or slot rule for an armor kit.
const armorKitFact = "Armor kits: the game data holds each kit as an item (its required level, item level and price) and as a Leatherworking recipe (its learn skill and materials), but no armor or stat a kit adds, no rule for which slots or items take one, whether one stacks with an enchant or replaces another kit, and no ranking of kits. " +
	"Say so; give no armor amount, slot rule or best kit from memory, and compare kits only by the level and skill the rows hold."

// worldBossAsk is a question about a world boss: the six Classic open-world bosses by name, the Dragons of Nightmare, or the words world boss.
var worldBossAsk = regexp.MustCompile(`(?i)\bworld[- ]bosses\b|\bworld[- ]boss\b|\b(?:azuregos|kazzak|emeriss|lethon|taerar|ysondre|dragons? of (?:the )?nightmare|emerald dragons?)\b|\b(?:green|nightmare|emerald) dragons\b|\bfour dragons\b`)

// rankPieceAsk is a PvP rank piece named by its rank ("Warlord's Plate Headpiece", "Champion's Chain Helm", "Marshal's Plate Helm"), an insignia of a faction or a PvP trinket, weapon or armor.
// A rank's own word beside an ordinary noun ("a champion's weapon") is no rank piece: the rank name must be possessive and followed by an armor type or a rank-gear slot.
const rankPieceAsk = `\b(?:marshal|warlord|champion|commander|lieutenant commander|lieutenant general|general|sergeant major|first sergeant|senior sergeant|sergeant|corporal|private|scout|grunt|knight)'?s'?\s+(?:plate|mail|chain|leather|dragonhide|silk|dreadweave|satin|lamellar|battle|\w+\s+(?:plate|mail|chain|leather|dragonhide|silk|dreadweave|satin|lamellar))\b|` +
	`\binsignia of the (?:alliance|horde)\b|\bpvp (?:trinkets?|weapons?|armou?r|items?|cloaks?|rings?|necklaces?|helms?|chests?|shoulders?|boots?|gloves?)\b|\bbest pvp\b`

// pvpRankWordAsk is a question that names a PvP rank or the insignia without the word "honor": "rank 7 PvP", "the first rank in PvP", "what rank is Sergeant Major", "which rank buys the Insignia".
const pvpRankWordAsk = `\branks?\s*\d{1,2}\b.{0,30}\bpvp\b|\branks?\b.{0,20}\bpvp\b|\b(?:ranks?|titles?)\b.{0,30}\b(?:sergeant(?: major)?|corporal|grunt|stone guard|blood guard|legionnaire|centurion)\b|\b(?:sergeant(?: major)?|corporal|grunt)\b.{0,30}\b(?:ranks?|titles?)\b|` +
	`\binsignia\b.{0,40}\b(?:ranks?|honou?r|buy|vendors?|where)\b|\b(?:ranks?|honou?r)\b.{0,40}\binsignia\b`

// pvpLootAsk is a question about the gear PvP gives that names neither honor nor a rank: "which PvP pieces can a priest wear", "what armor do I get from PvP", "what do I get for killing players".
const pvpLootAsk = `\bpvp (?:pieces?|armou?r|items?|weapons?|loot|upgrades?|equipment|trinkets?)\b|\b(?:get|buy|earn|obtain|find|wear|gets?)\b[^.?!]{0,30}\bfrom pvp\b|\bkilling (?:enemy |other |opposing |rival )?players\b`

// honorRankMoreAsk is a question about a PvP rank by its number, its faction's title or its reward, with no word "honor" or "pvp" in it: "what do I get at rank 14", "what is rank 1 in the Horde", "the Alliance
// rank 7 title", "how do I become a Sergeant", "what does honor buy", "how many rank points do I need". A spell's rank ("rank 3 of Frostbolt") has a spell after the number and is no such question.
const honorRankMoreAsk = `\b(?:horde|alliance)\b.{0,20}\b(?:ranks?|titles?)\b|\b(?:ranks?|titles?)\b.{0,25}\b(?:in|for|of) the (?:horde|alliance)\b|\bpvp (?:ranks?|titles?)\b|\brank points?\b|` +
	`\b(?:reach|hit|attain|achieve|earn|get to|get|at|for|to|is|does|do|the)\s+(?:an? )?rank\s*\d{1,2}\s*(?:[?.!,]|$|gives?|rewards?|titles?|gear|unlocks?|requires?|needs?|items?|pieces?|vendors?)|\brank\s*\d{1,2}\s+(?:gives?|rewards?|titles?|gear|unlocks?|requires?|needs?)\b|` +
	`\brewards?\b.{0,15}\brank\s*\d{1,2}\b|\b(?:ranks?|titles?)\b.{0,15}\b(?:gives?|grants?)\b.{0,15}\btitles?\b|\b(?:become|reach|attain|promoted to)\b.{0,12}\b(?:private|scout|corporal|grunt|(?:senior |first )?sergeant|sergeant major|knight|stone guard|blood guard|legionnaire|centurion|champion|lieutenant|commander|general|marshal|warlord)\b|` +
	`\b(?:reach|hit|attain|achieve|make|get to)\s+(?:an? )?rank\s*\d{1,2}\b.{0,12}\b(?:in|within|by|after|before)\b.{0,15}\b(?:days?|weeks?|months?|hours?|years?)\b|\bhonou?r\b.{0,20}\b(?:buy|buys|purchase|sells?)\b|\bhonou?r\b.{0,25}\b(?:titles?|ranks?)\b|\btitles?\b.{0,25}\bhonou?r\b|\bwhat is an? (?:private|scout|corporal|grunt|sergeant|knight|stone guard|blood guard|legionnaire|centurion|champion)\b`

// pvpVendorAsk is a question about the vendor of PvP gear named without the word "honor" or "rank": the Horde or Alliance PvP quartermaster, the battleground quartermaster, a rank vendor.
const pvpVendorAsk = `\b(?:pvp|honou?r|battleground|bg|rank(?:ed)?|alliance|horde)\b[^.?!]{0,15}\b(?:quartermasters?|armorers?|weaponsmiths?|weapons? vendors?|armou?r vendors?|gear vendors?|rewards? vendors?)\b|\bquartermasters?\b[^.?!]{0,20}\b(?:pvp|honou?r|battleground|ranks?|marks?)\b`

// honorMechanicsAsk is a question about earning, losing or counting honor: farming it, its decay, honorable kills, rank points.
const honorMechanicsAsk = `\b(?:farm\w*|grind\w*|lose|losing|decay\w*|gain\w*)\b.{0,25}\bhonou?r\b|\bhonou?r\b.{0,30}\b(?:decay\w*|farm\w*|per (?:hour|week|day)|each (?:week|day))\b|\bhonou?rable kills?\b`

// raceClassAccessAsk is a question about which race may play a class, which classes a race has, which faction may enter a city or use its services, or which faction a town belongs to.
var raceClassAccessAsk = regexp.MustCompile(`(?i)\b(?:races?|tauren|taurens|orcs?|trolls?|undead|forsaken|humans?|dwarf|dwarves|dwarven|gnomes?|night ?elf|night ?elves|draenei|blood ?elf|blood ?elves)\b.{0,25}\b(?:be|play|become|make|roll|choose|pick)\b.{0,15}\b(?:an? |the )?(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?\b|` +
	`\b(?:which|what) (?:races?|classes) (?:can|may|are|could|does)\b|\b(?:which|what) classes? (?:can|may) (?:a|an) \w+|` +
	`\b(?:can|may|could)\b.{0,12}\b(?:the )?(?:horde|alliance)\b.{0,25}\b(?:enter|visit|use|go (?:in|into|to)|walk|access|get into|ride)\b|\buse\b.{0,40}\bas an? (?:horde|alliance)\b|` +
	`\bwhich faction\b.{0,30}\b(?:does|is|owns?|controls?|belong\w*|run)\b`)

// recipeSideAsk is a question whether a race or a faction may learn, buy or use a recipe, pattern, plan, formula or schematic, or whether one is limited to a side: "can a Horde
// player learn the Frostsaber Boots pattern", "is the Kodo Hide Bag pattern only for Horde", "is that recipe faction specific".
var recipeSideAsk = regexp.MustCompile(`(?i)\b(?:can|could|may|does|do|is|are|will)\b[^.?!]{0,30}\b(?:horde|alliance|tauren|taurens|orcs?|trolls?|undead|forsaken|humans?|dwarf|dwarves|gnomes?|night ?elf|night ?elves|draenei|blood ?elf|blood ?elves)\b[^.?!]{0,40}\b(?:learn|buy|use|make|craft|get|obtain|purchase|have|access)\b[^.?!]{0,40}\b(?:patterns?|recipes?|plans|formulas?|schematics?)\b|` +
	`\b(?:patterns?|recipes?|plans|formulas?|schematics?)\b[^.?!]{0,50}(?:\bonly (?:for|to|by|available to|usable by) (?:the )?(?:horde|alliance|tauren|taurens|orcs?|trolls?|undead|forsaken|humans?|dwarf|dwarves|gnomes?|night ?elf|night ?elves|draenei|blood ?elf|blood ?elves)\b|\b(?:horde|alliance)[- ]only\b)|` +
	`\b(?:patterns?|recipes?|plans|formulas?|schematics?)\b[^.?!]{0,50}\b(?:faction|race|racial)[- ](?:specific|restricted|exclusive|locked|only)\b|\b(?:faction|race|racial)[- ](?:specific|restricted|exclusive|locked|only)\b[^.?!]{0,50}\b(?:patterns?|recipes?|plans|formulas?|schematics?)\b`)

// recipeSideFact says the data holds no race or faction limit on an item or recipe.
const recipeSideFact = "Race and faction limits on a recipe or pattern: the game data holds no race limit and no faction flag for an item, a recipe item or a recipe (an item row carries a class limit, not a race limit). " +
	"Say so; name no race or faction restriction from memory. What the data does hold is the faction of the NPC that trains or sells it, so the where-to-learn answer lists only the trainers and vendors that serve the character's side."

// classGearAsk is a weapon, armor, shield or dual wield word that makes "which classes can ..." a question about gear, and raceNameWord a race that makes it one about who may play a class.
var (
	classGearAsk = regexp.MustCompile(`(?i)\b(?:wear|wears|wield|wields|equip|equips|dual[- ]?wield\w*|shields?|plate|mail|leather|cloth|armou?r|weapons?|swords?|axes?|maces?|daggers?|bows?|guns?|crossbows?|staves|staffs?|wands?|polearms?|spears?|fist|thrown|two-?handers?|one-?handers?|relics?|librams?|idols?|totems?)\b`)
	raceNameWord = regexp.MustCompile(`(?i)\b(?:races?|tauren|taurens|orcs?|trolls?|undead|forsaken|humans?|dwarf|dwarves|dwarven|gnomes?|night ?elf|night ?elves|draenei|blood ?elf|blood ?elves)\b`)
)

// raceWordRE is a race named in a question.
var raceWordRE = regexp.MustCompile(`(?i)\b(?:races?|tauren|taurens|orcs?|trolls?|undead|forsaken|humans?|dwarf|dwarves|dwarven|gnomes?|night ?elf|night ?elves|draenei|blood ?elf|blood ?elves)\b`)

// raceClassAccessFact says the data holds no race, race-class or city-access row.
const raceClassAccessFact = "Race, class and faction access: the game data holds no race table, no race and class combination (which races may play which class), and no rule on which faction may enter a city or use its services or on which faction a town belongs to. Say so; state no race and class pairing, no city or town access rule and no faction of a town from memory. What the advisor knows is the race, class and faction the capture reports for the character, and the side a quest was reported under (quests_observed)."

// capitalAsk is a question which city is a race's or a side's capital, which the capitals are or how many there are, or whether a named city is a capital. A capital asked for its trainers, banks, inn, portals or a way
// to it is the capital city services line's or the travel lines' question (capitalNot).
var (
	capitalAsk = regexp.MustCompile(`(?i)\b(?:which|what|name|list)\b[^.?!]{0,30}\b(?:capitals?|capital cit(?:y|ies)|main cit(?:y|ies)|home cit(?:y|ies)|(?:main|home|major) (?:horde|alliance) cit(?:y|ies))\b|` +
		`\bhow many\b[^.?!]{0,25}\bcapitals?\b|\b(?:is|are)\b[^.?!]{0,40}\b(?:a|an|the)\b[^.?!]{0,20}\bcapitals?\b|\b(?:horde|alliance) capitals?\b|\bcapitals? (?:of|for) (?:the )?(?:horde|alliance|` + raceNames + `)\b|` +
		`\b(?:which|what) cit(?:y|ies)\b[^.?!]{0,30}\b(?:belong\w*|home|capital)\b|\b(?:main|home|major) (?:horde|alliance) cit(?:y|ies)\b`)
	capitalNot = regexp.MustCompile(`(?i)\b(?:trainers?|banks?|bankers?|auction\w*|mail ?box|inns?|innkeepers?|portals?|teleport\w*|flight|fly|zeppelins?|boats?|hearth\w*|route|travel|get to|reach|closest|nearest|near|services?|vendors?|sells?|quartermasters?)\b`)
)

// capitalFact says the data holds no faction or race link for a city.
const capitalFact = "Faction capitals: the game data holds no faction, race or home city for any city: ui_maps names a city's map and its continent only, and no row says which race or side a capital serves, how many capitals a side has or which city a race belongs to. " +
	"Say so; name no race's or side's capital, no count of capitals and no continent of one from memory; only a guide page that was read may."

// raceNames are the playable races of a Classic game, as a player writes them.
const raceNames = `(?:humans?|orcs?|dwarf|dwarves|dwarven|gnomes?|trolls?|tauren|taurens|undead|forsaken|night ?elf|night ?elves)`

// racialAsk is a question about a race's traits: the word racial, a race's bonus, a racial ability or passive by name (a priest's racial spell included), or which race suits a class.
var racialAsk = regexp.MustCompile(`(?i)\bracials?\b|\b(race|races)\b.{0,25}\b(bonus|bonuses|traits?|abilit(y|ies)|passives?|perks?|advantages?)\b|\b(blood fury|berserking|war stomp|stoneform|shadowmeld|will of the forsaken|cannibalize|escape artist|expansive mind|cultivation|engineering specialization|beast slaying|wisp spirit|gun specialization|bow specialization|throwing specialization)\b|\b(blood fury|berserking|war stomp|stoneform|shadowmeld|will of the forsaken|cannibalize|escape artist|expansive mind|cultivation|engineering specialization|beast slaying|wisp spirit|gun specialization|bow specialization|throwing specialization|sword specialization|mace specialization|axe specialization|frost resistance|nature resistance|shadow resistance|fire resistance|underwater breathing|the human spirit|hardiness|regeneration|perception|diplomacy|quickness|endurance)\b.{0,40}\b(humans?|orcs?|dwarf|dwarves|gnomes?|trolls?|tauren|taurens|undead|forsaken|night ?elf|night ?elves)\b|\b(humans?|orcs?|dwarf|dwarves|gnomes?|trolls?|tauren|taurens|undead|forsaken|night ?elf|night ?elves)\b.{0,40}\b(blood fury|berserking|war stomp|stoneform|shadowmeld|will of the forsaken|cannibalize|escape artist|expansive mind|cultivation|engineering specialization|beast slaying|wisp spirit|gun specialization|bow specialization|throwing specialization|sword specialization|mace specialization|axe specialization|frost resistance|nature resistance|shadow resistance|fire resistance|underwater breathing|the human spirit|hardiness|regeneration|perception|diplomacy|quickness|endurance)\b` +
	`|\b(?:humans?|orcs?|dwarf|dwarves|dwarven|gnomes?|trolls?|tauren|taurens|undead|forsaken|night ?elf|night ?elves)\b.{0,30}\b(?:bonus(?:es)?|racials?|passives?|perks?)\b` +
	`|\b(?:fear ward|desperate prayer|elune'?s grace|starshards|hex of weakness|shadowguard|touch of weakness|devouring plague|the human spirit|diplomacy)\b|(?-i:\bPerception\b)` +
	`|\b(?:underwater breathing|every man for himself|hardiness)\b|\b(?:undead|forsaken)\b[^.?!]{0,25}\bbreath\w*\b|\bbreath\w*\b[^.?!]{0,25}\b(?:undead|forsaken)\b|\b(?:at|on|from) character creation\b|\bstarting (?:bonus(?:es)?|racials?|abilit(?:y|ies)|traits?|perks?)\b` +
	`|\b` + raceNames + `\b[^.?!]{0,25}\b(?:get|gets|have|has|receive\w*|regenerat\w*|resist\w*)\b[^.?!]{0,30}\b(?:bonus(?:es)?|resist\w*|stun|fear|health|swords?|axes?|maces?|guns?|bows?|engineering|mining|herbalism|fishing|skinning|enchanting|alchemy|cooking|first aid|lockpicking|skill|faster)\b` +
	`|\b` + raceNames + `\b[^.?!]{0,25}\b(?:get|gets|have|has|receive\w*|resist\w*|start\w* with)\b[^.?!]{0,40}\b(?:stealth|roots?|escape|attack speed|haste|speed buff|intellect|strength|stamina|agility|spirit|mana|heals?|healing|poison|disease|frost|fire|nature|shadow|arcane|passives?|racial abilit\w+|abilit(?:y|ies))\b` +
	`|\b(?:what|which)\b[^.?!]{0,12}\b(?:do|does|will|can)\b[^.?!]{0,12}\b` + raceNames + `\b[^.?!]{0,12}\b(?:get|gets|have|has)\b[^.?!]{0,12}\bfor (?:a |an |the )?(?:warriors?|paladins?|hunters?|rogues?|priests?|shamans?|mages?|warlocks?|druids?)\b` +
	`|\bbonus(?:es)?\b[^.?!]{0,25}\b` + raceNames + `\b` +
	`|\b(?:best|better|worst|optimal|top|strongest|good|right) races?\b|\bwhich races?\b.{0,30}\b(?:best|better|good|pick|choose|should|play|roll|make|suits?|is strongest)\b|\b(?:what|which) races? (?:is|are) (?:best|better|good|strongest|worst)\b` + `|` + racialMore)

// stackSizeAsk is a question about how many of an item fit in one stack, or how many an item holder carries.
var stackSizeAsk = regexp.MustCompile(`(?i)\bstack(s|ed|ing|able)?\b|\bhow many\b.*\b(carry|hold|fit)\b|\bhow many\b.{0,40}\b(?:in|per|to) (?:one|a|each|every|the) (?:bag )?(?:slot|stack)\b`)

// mailAsk is a question about the post: what a mail holds, costs, takes, keeps, who it can go to and where it can be read.
var mailAsk = regexp.MustCompile(`(?i)\b(mail|mailbox|mails|postage|cod)\b.*\b(attach\w*|limit|expire\w*|days?|cost|fee|postage|cod|how many|max\w*|return\w*|stay|stays|kept|keep|last|lasts|held|wait|sent|send|sending|arrive|arrives|delay|delayed|late|slow|hours?|instant\w*|immediately|delivered|delivery|gold|money|soulbound|bound|bind on pickup|bop|bind on equip|boe)\b|\b(attach\w*|postage|cod)\b.*\bmail|\b(send|sending|sent|attach\w*)\b.{0,70}\b(through|by|via|in|with) (the )?(mail|mailbox)\b|` +
	`\b(?:return\w*|bounce|refuse|decline|delete|collect\w*|retrieve|retrieving|receive|receiving|withdraw\w*)\b[^.?!]{0,25}\b(?:mail|mails|mailbox)\b` + "|" + mailMoreAsk + "|" + mailPostAsk)

// mailPostAsk is the mail questions that name no mail before the word that settles them: cash on delivery asked for itself ("how do I send COD", "what is a COD"), gold moved into or out of a mail, and a delay or arrival time before the word mail.
const mailPostAsk = `\b(?:send\w*|using|use|set\w*|attach\w*|make|making) (?:a |an |the )?(?:cod|c\.o\.d\.?)\b|\bwhat(?:'s| is) (?:a |an |the )?(?:cod|c\.o\.d\.?)\b|\b(?:gold|money|silver|copper)\b[^.?!]{0,40}\b(?:in|from|out of|via|by|through|with|on|into) (?:a |the |my |your |an )?(?:mail|mails|mailbox)\b|\b(?:gold|money)\b[^.?!]{0,25}\b(?:i|you|we|one) can (?:mail|send)\b|\b(?:delay\w*|arriv\w*|deliver\w*)\b[^.?!]{0,30}\b(?:mail|mails|mailbox)\b`

// mailMoreAsk is the rest of the mail questions: who a mail may go to (the other faction, an alt, another realm), what it costs to send, cash on delivery, where a mailbox can be read
// and how many mails a mailbox holds.
const mailMoreAsk = `\b(?:mail|mails|mailbox|mailing|postage)\b[^.?!]{0,50}\b(?:other faction|opposite faction|enemy faction|horde|alliance|another realm|other realms?|alts?|own characters?|my characters?|other characters?|another characters?|a different character|an alt|a friend|someone|anywhere|any city|any town|everywhere|from anywhere|hold|holds|capacity|inbox|full|read|open|collect|free|charged?|how much|cheap|expensive)\b|` +
	`\b(?:cost|costs|fee|fees|price|charged?|pay|free)\b[^.?!]{0,40}\b(?:mail|mailing|mailbox|send(?:ing)? (?:a )?(?:letter|mail|item|items|gold))\b|\bcash on delivery\b|\bc\.o\.d\b|\b(?:mail|mails|mailing)\b[^.?!]{0,30}\b(?:an|the|this|my) items?\b|\bsend(?:ing)? (?:a )?(?:mail|letters?)\b|\bhow many (?:mails|letters|messages|emails?)\b`

// mailCapacityAsk is how many mails a mailbox holds: not the size of a stack.
var mailCapacityAsk = regexp.MustCompile(`(?i)\b(?:mails?|letters?|mailbox|inbox)\b[^.?!]{0,40}\b(?:hold|holds|fit|fits|capacity|full|carry)\b`)

// stackWord is the word stack itself: a stack asked about with an auction is still a stack size question.
var stackWord = regexp.MustCompile(`(?i)\bstack(s|ed|ing|able)?\b`)

// statStackAsk is a question of stacking a stat ("should an enhancement shaman stack agility or strength", "is spirit worth stacking", "which stat should a feral druid stack"): a gear question, no item stack size.
const statStackWords = `(?:strength|agility|stamina|intellect|spirit|str|agi|sta|int|spi|mp5|spell power|healing power|attack power|haste|crit|critical|hit|defen[cs]e|dodge|parry|block|armou?r|stats?)`

var statStackAsk = regexp.MustCompile(`(?i)\bstack(?:s|ed|ing)?\b[^.?!]{0,25}\b` + statStackWords + `\b|\b` + statStackWords + `\b[^.?!]{0,40}\bstack(?:s|ed|ing)?\b`)

// bankSlotWords is a bank slot or a bank bag slot named: what it costs and how many there are is the bag and bank size line's.
var bankSlotWords = regexp.MustCompile(`(?i)\bbank(?: bag)? slots?\b|\bbank bags?\b|\bslots? (?:in|of|at) (?:the |my )?bank\b`)

// bankGoldAsk is a question about gold in the bank: whether it holds money, or a limit on it.
const bankGoldAsk = `\bbanks?\b[^.?!]{0,30}\b(?:gold|money|silver|copper|coins?)\b|\b(?:gold|money|silver|copper|coins?)\b[^.?!]{0,30}\b(?:in|into|to|from|inside) (?:the |my |a )?banks?\b`

// bankRulesAsk is a question about what the bank may be used for: who can reach it and where, what it refuses, and whether characters share it. The guild bank is a gold and fees question.
var bankRulesAsk = regexp.MustCompile(`(?i)` + bankGoldAsk + `|\b(?:banks?|bankers?)\b[^.?!]{0,60}\b(?:access\w*|shar\w*|account|alts?|other characters?|my characters?|every character|any (?:city|town|inn|capital)|anywhere|everywhere|quest items?|soulbound|bind on pickup|reach|unlock\w*|requires?|required)\b|\b(?:access\w*|shar\w*|reach|unlock\w*|open)\b[^.?!]{0,50}\b(?:my |the |a )?banks?\b|\b(?:can|could|may|am i able|is it possible)\b[^.?!]{0,40}\b(?:quest items?|soulbound(?: items?)?|bind on pickup|ammo|reagents?|bags?)\b[^.?!]{0,30}\b(?:in|into|to|from|inside) (?:the |my |a )?banks?\b`)

// guildBankWords is cut from a question before the bank rules are matched: the guild bank is the gold and fees line's.
var bankGoldRE = regexp.MustCompile(`(?i)` + bankGoldAsk)

var guildBankWords = regexp.MustCompile(`(?i)\bguild[- ]banks?\b`)

// bankRulesFact says the data holds no bank rule.
const bankRulesFact = "Bank rules: the game data holds no bank rule: not what the bank stores or refuses (quest items, soulbound items, ammo, reagents, gold), not which cities or inns have a banker, not whether characters share it or where it can be reached, and no unlock level. Say so; give no rule from memory. What the data does hold is an item's binding, and the capture lists the bank's own items."

// guildRulesAsk is a question about a guild's rules: what a charter costs and how many signatures it takes, how to start, join, leave or disband a guild, its size, ranks and tabard, and the guild bank.
var guildRulesAsk = regexp.MustCompile(`(?i)\bguild[- ](?:banks?|vaults?|charters?|tabards?|petitions?)\b|\b(?:charters?|petitions?)\b[^.?!]{0,40}\b(?:guilds?|signatures?|signers?|sign\w*|cost|price|buy|sold|vendor|level|requirements?)\b|\b(?:signatures?|signers?|sign\w*)\b[^.?!]{0,30}\b(?:charter|petition)\b|` +
	`\b(?:create|creating|make|making|start|starting|found|founding|form|forming|set up|setting up|register|disband\w*|leave|leaving|quit|join|joining|rename|renaming|invite|inviting|kick\w*|promote|promoting|demote)\b[^.?!]{0,25}\bguilds?\b|` +
	`\bguilds?\b[^.?!]{0,30}\b(?:members?|ranks?|size|limits?|max\w*|how many|cost|costs|level|perks?|names?|requirements?|signatures?|permissions?|roster)\b|\bhow (?:much|many)\b[^.?!]{0,30}\b(?:to|for)\b[^.?!]{0,20}\bguilds?\b|\b(?:members?|players?|people)\b[^.?!]{0,30}\b(?:a|one|my|the|each) guilds?\b|\b(?:in|of|join|joined) (?:two|2|more than one|multiple|several|another|a second|different) guilds?\b`)

// guildRulesFact says the data holds no guild rule.
const guildRulesFact = "Guild: the game data holds no guild rule: not what a guild charter costs, how many signatures or what level it needs, how a guild is started, joined, left or disbanded, its size, ranks or permissions, and no guild bank (its tabs, slots, deposits or withdrawal limits). Say so; give no figure from memory. What the data does hold is an item row for a guild tabard (its price and binding) when the question names it."

// tradeWindowAsk is a question about the trade window between two players: its slots, the gold and items it takes, the range, the other faction, and what may be traded once bound.
var tradeWindowAsk = regexp.MustCompile(`(?i)\btrade (?:window|slots?)\b|\b(?:trade|trading)\b.*\b(?:how many|limit|max\w*|slots?|gold|distance|range)\b|` +
	`\btrad(?:e|ing|ed)\b[^.?!]{0,40}\b(?:other faction|opposite faction|enemy faction|different faction|cross-?faction|horde|alliance|close|near|far|away|more than \d+|\d+ items|items? at once|at once)\b|` +
	`\b(?:bind on equip|boe|bound on equip)\b[^.?!]{0,40}\btrad\w*\b|\btrad(?:e|ing|ed|eable|able)\b[^.?!]{0,40}\b(?:bind on equip|boe)\b|` +
	`\btrad(?:e|ing)\b[^.?!]{0,20}\b(?:items?|gold|money|gear) (?:to|with) (?:another|a|an|other|my|someone|somebody)\b|\bhow (?:do|can|to) (?:i|you|we)(?: to)? trade\b|\b(?:close|near|far|distance|range)\b[^.?!]{0,30}\btrad(?:e|ing)\b|` +
	`\bhow many\b[^.?!]{0,30}\b(?:items?|things?|slots?|stacks?)\b[^.?!]{0,30}\btrad(?:e|es|ing|ed)\b|\bslots?\b[^.?!]{0,20}\b(?:a|the|each|one) trade\b|\b(?:gold|money|silver|copper)\b[^.?!]{0,40}\b(?:in|into|with|via|using|through|by) (?:a |the |one |my )?trad(?:e|es|ing)(?: window)?\b`)

// tradeNotWindow is cut from a question before the trade window is matched: the trade chat channel, trade skills and trade goods are no window between two players.
var tradeNotWindow = regexp.MustCompile(`(?i)\btrade ?(?:chat|channels?|skills?|goods|districts?|quarters?|prince|zone)\b|\btradeskills?\b`)

// weaponRankAsk is a question about how far a weapon skill goes or how it rises: its cap at a level, how to raise it, how many points it has. Which skills a class learns and where is the Weapon Master facts' question.
var weaponRankAsk = regexp.MustCompile(`(?i)\bweapon skills?\b[^.?!]{0,40}\b(?:cap|capped|max|maximum|limit|ranks?|points?|raise|increase|improve|levels? (?:up|by)|leveling|levelling|go(?:es)? up|gains?|skill-?ups?|progress\w*)\b|` +
	`\b(?:cap|max|maximum|raise|increase|improve|level(?:ing|ling)? up|train up|gain|skill-?ups?)\b[^.?!]{0,25}\b(?:weapon skills?|(?:my )?(?:sword|axe|mace|dagger|bow|gun|staff|polearm|fist|unarmed|crossbow|thrown|wand|defense)s? skills?)\b|` +
	`\b(?:sword|axe|mace|dagger|bow|gun|staff|polearm|crossbow|unarmed|defense)s?\b[^.?!]{0,10}\bskill\b[^.?!]{0,30}\b(?:level|cap|max|go up|raise|increase)\b|` +
	`\bhow (?:do|does|can)\b[^.?!]{0,20}\bweapon skills?\b[^.?!]{0,20}\b(?:work|increase|improve|level|rise|go up)\b|` +
	`\b(?:highest|best|top|how high|how far|how much)\b[^.?!]{0,25}\b(?:weapon skills?|(?:my )?(?:sword|axe|mace|dagger|bow|gun|staff|polearm|fist|unarmed|crossbow|thrown|wand|defense)s? skills?)\b|` +
	`\bweapon skills?\b[^.?!]{0,30}\b(?:at|by|for) (?:level|lvl) ?\d+\b|\bskill points?\b[^.?!]{0,20}\b(?:per|each|every) level\b|` + weaponRankMore)

// weaponRankFact says the data holds the weapon skills a class learns and their masters, and no weapon skill rank, cap or rule for how it rises.
const weaponRankFact = "Weapon skill levels: the game data holds which weapon skills a class can learn and where a Weapon Master teaches them, and no weapon skill rank, no cap by level and no rule for how a skill rises (by character level, by use). Say so; give no cap, rank or gain rule from memory."

// combatRatingAsk is a question about a combat rating's cap or worth: the hit cap (melee, ranged, spell), how much hit a boss needs, the defense skill or rating that makes a tank
// immune to crits, what resilience does and whether it matters, the expertise cap, a rating's worth against another ("hit or crit"), and which stats a class or spec should prioritise.
var combatRatingAsk = regexp.MustCompile(`(?i)\bhit (?:cap|capped|rating|ratings|chance|percent|percentage|%)|\b(?:melee|ranged|spell|physical|dual[- ]?wield|yellow|white) hit\b|\bhit (?:and|or|vs\.?|versus|over|than) (?:crit|haste|expertise|spell power|attack power|agility|strength|stamina|intellect)\b|\b(?:crit|haste|expertise) (?:or|vs\.?|versus|over|than) hit\b|\bhit\b[^.?!]{0,15}\b(?:better|worse|worth|matters?|important|useful)\b|` +
	`\bhow much hit\b|\b(?:need|needs|needed|stack|stacking|cap|capping|capped|enough)\s+(?:\d+%?\s+)?hit(?:\s*(?:rating|[?.!,]|$)|\s+(?:to|for|or|and|vs|against|on)\b)|\b(?:miss chance|chance to miss|miss(?:ing)? (?:a |the )?boss(?:es)?)\b|` +
	`\bdefen[cs]e\b[^.?!]{0,20}\b(?:cap|capped|rating|ratings|needed|immun\w*|uncrit\w*)\b|\b\d{3} defen[cs]e\b|\bhow (?:much|many) defen[cs]e\b|\b(?:need|needs|needed|requires?|required)\b[^.?!]{0,20}\bdefen[cs]e\b|\bdefen[cs]e\b[^.?!]{0,20}\b(?:to tank|for tanking|to be (?:a )?(?:raid )?tank\w*)\b|\b(?:crit(?:ical)?(?: strike)?s?|crushing|crush(?:es)?) (?:immun\w+|cap|capped)\b|\b(?:immune|immunity) (?:to|from) (?:crit\w*|crushing)\b|\buncrit\w*\b|\bcrit immune\b|` +
	`\bresilien(?:ce|t)\b|\bexpertise (?:cap|rating|capped)\b|\b(?:parry|dodge|block) cap\b|\bstat priorit\w+|\bprioriti[sz]\w*\b[^.?!]{0,20}\bstats?\b|\bstats?\b[^.?!]{0,25}\b(?:prioriti[sz]\w*|priority)\b|\bwhat stats? (?:should|do|does|to)\b`)

// combatRatingNot is cut from a question before the combat rating line is matched: a talent named for resilience is a talent.
var combatRatingNot = regexp.MustCompile(`(?i)\barcane resilience\b`)

// combatRatingFact says the data holds the amounts of the ratings an item carries and nothing about their caps, conversions or worth.
const combatRatingFact = "Combat ratings and caps: the game data holds the amount of Hit, Crit, Defense, Resilience, Expertise and the other ratings an item carries, and nothing else about them: no hit cap (melee, ranged or spell), no defense skill or defense rating that makes a tank immune to crits, no resilience effect or PvP target, no expertise cap, no conversion of a rating to a percentage at a level, no miss chance by level difference, and no stat priority for a class or spec. Say so; give no cap, percentage, rating or skill figure from memory; only a guide page that was read may. The advisor's own gear advice counts a rating as wanted or not and never says how much is enough."

// languageAsk is a question about a language of the game: what a race speaks, whether a language is learned and from whom, or whether the two factions understand each other's chat.
// The game's own interface language, a translation and a programming language are none.
var languageAsk = regexp.MustCompile(`(?i)\b(?:languages?|orcish|darnassian|dwarvish|taur-?ahe|darkspeak|gutterspeak|thalassian|kalimag|zandali)\b|` +
	`\b(?:speak|speaks|speaking|spoke|learn|know|understand|understands|read)\b[^.?!]{0,15}\b(?:common|gnomish)\b|\bcommon (?:tongue|speech)\b|` +
	`\b(?:horde|alliance|other faction|opposite faction|enemy faction)\b[^.?!]{0,40}\b(?:understand\w*|gibberish|garbled|gobbledy\w*)\b|\b(?:understand\w*|gibberish|garbled)\b[^.?!]{0,40}\b(?:horde|alliance|other faction|opposite faction|enemy faction)\b|` +
	`\b(?:talk|speak|chat|communicate|whisper)\w*\b[^.?!]{0,25}\b(?:horde|alliance|other faction|opposite faction|enemy faction)\b[^.?!]{0,20}\b(?:players?|chat|friends?)\b|` + languageMore)

// languageNot is a language that is no language of the game: the client's interface language, a translation, a programming or scripting language, a language model.
var languageNot = regexp.MustCompile(`(?i)\b(?:game|client|interface|ui|display|text|voice|audio|spoken|server|programming|scripting|coding|lua|addon|locale|region|regional) languages?\b|\blocali[sz]\w+|\btranslat\w+|\blanguage model\b`)

// languageFact says the data holds no language.
const languageFact = "Languages: the game data holds no language, language skill or language trainer row: no table of what each race speaks, no way to learn a language or who teaches it, and no rule for whether the two factions understand each other's chat. Say so; name no language, trainer or cost from memory."

var limitTopics = []struct {
	about *regexp.Regexp
	fact  string
}{
	{specChoiceAsk, specChoiceFact},
	{jewelcraftAsk, jewelcraftFact},
	{craftCooldownAsk, craftCooldownFact},
	{regexp.MustCompile(`(?i)\b(?:should|shall) i\b.{0,15}\b(?:buy|get|craft|make|upgrade|replace|have)\b.{0,20}\b` + bagWord + `\b|\b(?:what|which) (?:bags?|bag sizes?|quivers?|ammo ?pouch(?:es)?)\b.{0,30}\b(?:should i|do i|is (?:better|best))\b|\b(?:best|better|good|worth)\b[^.?!]{0,45}\b(?:bags?|quivers?|ammo ?pouch(?:es)?)\b|\b` + bagWord + `\b.*\b(slots?|size|sizes|space|capacity|big|bigger|biggest|large|larger|largest|many|price|cost|hold|holds|fit|fits|more)\b|\b(slots?|size|capacity|big|bigger|biggest|large|larger|largest|many|price|cost)\b.*\b` + bagWord + `\b|\b(?:buy|bought|buying|purchase|purchasing|afford)\b[^.?!]{0,40}\b` + vendorBagWord + `\b|\bhow (?:much|many) (?:space|room)\b[^.?!]{0,15}\b(?:in|of) the (?:bank|backpack|key ?rings?)\b|\b(?:buy|buying|get|need|unlock|obtain|find)\b[^.?!]{0,25}\bkey ?rings?\b|\bkey ?rings?\b[^.?!]{0,25}\b(?:free|cost|costs|buy|unlock|obtain)\b|\b(?:which|what) bags?\b[^.?!]{0,30}\b(?:vendors?|sell|sells|sold|available|buy|afford)\b`),
		bagSizeFact},
	{stackSizeAsk,
		"Stack size: the game data holds no maximum stack size for any item. Say so; give no stack size from memory (the capture's own counts are what the character holds)."},
	{vendorRulesAsk, vendorRulesFact},
	{itemLevelAsk, itemLevelFact},
	{uniqueAsk,
		"Unique items: the game data holds no unique or unique-equipped flag and no per-character limit on an item. Say so; call no item unique. The advisor's own gear advice offers one copy of a ring or trinket for one slot only, never the same item for both."},
	{equipSlotAsk, equipSlotFact},
	{bindingMeaningAsk, bindingFact},
	{mountUseAsk, mountUseFact},
	{mailAsk,
		"Mail: the game data holds no mail rules (items per mail, postage, cash on delivery, the delivery delay, how long a mail is kept, how much gold a mail may carry). Say so; give no figure from memory. What the data does hold is an item's binding, which decides whether it can be mailed at all."},
	{bankRulesAsk, bankRulesFact},
	{guildRulesAsk, guildRulesFact},
	{auctionAsk,
		"Auction House: the game data holds no Auction House prices, deposit, cut, listing duration, listing limit, bid or buyout rule, which factions share a house, or the level or other requirement to use it. Say so; name no price, fee, percentage, number of hours or level from memory. What the data does hold is an item's binding and quality, which decide whether it can be listed."},
	{goldMaking,
		"Gold making: the game data holds vendor prices only (an item's sell price to a vendor and a vendor's asking price): no Auction House price, no demand or how fast an item sells, and no profit, margin or gold per hour for a craft, a farm, a profession or a route. Say so; give no market price, profit or gold-per-hour figure from memory and do not rank professions or items by gold. What the data does hold is each item's vendor sell price, a recipe's materials and a drop's chance, which give the vendor value of what is made or farmed."},
	{goldFees,
		"Gold and fees: the game data holds no gold cap, no repair cost or rate, no talent respec cost (what it costs to reset talents, whether it rises with each reset) and no guild bank rule. Say so; give no figure from memory."},
	{restedAsk,
		"Rested XP: the game data holds no rested XP rule: no rate it builds at, no bonus it gives, no cap on the pool and no list of where it builds (inn, city, elsewhere). Say so; give no rate, percentage, cap or hours from memory. The one figure to quote is the character's own rested XP, in points, in the Progress line of its facts (never a percentage); when that line says it was not captured, say so."},
	{exploreXPAsk, exploreXPFact},
	{xpLevelAsk, xpLevelFact},
	{charSlotAsk, charSlotFact},
	{repairAsk, repairFact},
	{weaponChoiceAsk, weaponChoiceFact},
	{levelMilestoneAsk,
		"Level milestones: the game data holds no list of what a character should have done, learned or bought by a level: no riding, mount, bag, profession rank or quest-unlock row tied to a level, and no checklist. Say so; give no milestone list or level from memory. What it does hold: the spells and ranks a class learns at each level (ask what is new at a level), the character level each profession rank needs, a dungeon's level range and an item's required level."},
	{goldTargetAsk,
		"Gold targets: the game data holds no gold target, budget or savings goal for a level, a mount, riding, bags or gear. Say so; give no figure from memory. What it does hold is what a vendor charges for an item, what the player's own trainer showed for a spell, and what the character carries now."},
	{gearCheckpointAsk,
		"Gear checkpoints: the game data holds no target gear, item level or stat total a character should have at a level or before a dungeon. Say so; give no list of what to wear by a level from memory. What it holds is each item's required level, slot, quality and stats and where it drops or is sold: judge the character's own gear only by the upgrades the facts list."},
	{tradeWindowAsk,
		"Trade window: the game data holds no trade window rules (items or gold per trade, range). Say so; give no figure from memory. What the data does hold is an item's binding, which decides whether it can be traded."},
	{lootRuleAsk, lootRuleFact},
	{regexp.MustCompile(`(?i)\b(battlegrounds?|bgs?|wsg|av|ab|warsong gulch|arathi basin|alterac valley|battlemasters?|deserter)\b|\b[1-6]0 ?(?:-|to) ?[1-6]9 brackets?\b`),
		"Battlegrounds: the game data holds no battleground row (no entry level, level bracket, team size, queue or objective rule, map or reward). Say so; give no level or bracket from memory. What the data does hold is the level, class and binding of a battleground's consumable or rank item." + serviceNPCPointer},
	{worldBossAsk,
		"World bosses: the game data holds a world boss only as a raid encounter (an instance_bosses row under a raid instance, such as The Tainted Scar, Storm Cliffs or Nightmare Grove): a name, an order and, for some instances, a player cap, with no creature linked to it. It holds no entrance, zone, spawn point, respawn timer, level, group size for the boss or loot table. Say so; name no zone, level, respawn time, group size or drop from memory beyond those rows."},
	{regexp.MustCompile(`(?i)\bhonou?r (ranks?|points?|system|vendors?|rewards?|kills?|decay|standing|costs?|tokens?)\b|\b(how much|how many|earn|earns|gain|gains|gives?|gets?)\b.{0,30}\bhonou?r\b|\b(ranks?|points?)\b.{0,20}\bhonou?r\b|\bmarks? of honou?r\b|\bpvp\b.{0,20}\b(ranks?|titles?|vendors?|rewards?|sets?|gear)\b|` + pvpRankWordAsk + `|` + honorRankMoreAsk + `|\b(grand marshal|field marshal|high warlord|lieutenant (commander|general)|knight-(captain|lieutenant|champion)|stone guard|blood guard|legionnaire|centurion)\b|` + rankPieceAsk + `|` + honorMechanicsAsk + `|` + pvpVendorAsk + `|` + pvpLootAsk),
		"Honor and PvP ranks: the game data holds no honor points, rank, rank requirement or title, and no honor vendor or its prices. Say so; give no honor cost, rank number or title from memory. What the data does hold is a rank piece's required level, class and binding, and which items only one faction can wear."},
	{travelTimesAsk,
		"Travel times: the game data holds no hearthstone cooldown, no boat, zeppelin or tram schedule or ride time, and no flight path fare or flight time. Say so; give no cooldown, schedule, fare or duration from memory. The routes and minute estimates a plan shows come from the advisor's own hand-written travel list, not from the game data."},
	{transportSideAsk,
		"Boats and zeppelins: the game data holds no boat, zeppelin, tram or airship row: no list of ports, no list of which ports a route joins and no faction that may ride one. Say so; name no port, route or faction from memory. What the advisor has is its own short hand-written list that words the route steps of a plan (the Horde zeppelins, the Alliance boats and the Ratchet to Booty Bay boat both sides share); the route step a plan shows is the answer to a route question."},
	{raceClassAccessAsk, raceClassAccessFact},
	{capitalAsk, capitalFact},
	{recipeSideAsk, recipeSideFact},
	{ridingAsk, ridingFact},
	{flightPathAsk,
		"Flight paths: the game data holds no flight path, flight master or flight node row: no list of which nodes exist, where a flight master stands, which nodes link to which, or the order to discover them in. Say so; name no node, link, fare or order from memory. What the advisor does have is the flight masters the character opened (the capture) and a short hand-written list of the direct flights to each class trainer city." + serviceNPCPointer},
	{hearthstoneAsk,
		"Hearthstone: the game data holds no row for the Hearthstone item, no cooldown length (how many minutes pass between two uses), no bind rule (which inns or towns, how often it can be changed), no replacement rule for a lost one and no cast time or combat rule. Say so; give none from memory. What the advisor has is the place the character's hearthstone is bound to, from the capture." + serviceNPCPointer},
	{classPriceAsk,
		"Class trainer prices: the game data holds no training cost for a class spell or ability and no class trainer's name or position. Say so; give no price from memory. What it does hold is the level a spell is learned at."},
	{languageAsk, languageFact},
	{weaponRankAsk, weaponRankFact},
	{combatRatingAsk, combatRatingFact},
	{mitigationAsk, mitigationFact},
	{racialAsk,
		"Racial traits: the game data holds no race table, no racial ability or passive, no weapon skill, profession skill or resistance bonus by race, and no race requirement on a spell or item; the advisor knows only the race and faction the capture reports. Say so; give no racial ability, bonus or percentage from memory. A priest's racial spells (Fear Ward, Desperate Prayer, Feedback, Chastise, Elune's Grace, Starshards, Hex of Weakness, Shadowguard, Touch of Weakness, Devouring Plague) are in class_spells as plain priest rows with a level and no race: the row does not say which race may learn it. Give no race for one and no weapon-skill, resistance or profession bonus of a race from memory; when asked which race suits a class, rest no answer on a racial figure from memory."},
	{regexp.MustCompile(`(?i)\b(bankers?|auctioneers?|mail ?box(?:es)?|innkeepers?|stable ?masters?|battlemasters?|barbers?|barber ?shops?|portals?|teleport(?:s|ation)? trainers?)\b|\b(where|find|nearest|closest|locat\w+|which)\b.{0,40}\b(banks?|auction houses?|ahs?|inns?|mail ?box|stables?)\b|\b(banks?|auction houses?|ahs?|inns?|mail ?box)\b.{0,30}\b(in|at|of)\b.{0,15}\b(orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar|capital|capitals|city|cities)\b|\b(nearest|closest)\b[^.?!]{0,20}\b(capital|major city|city|cities)\b|\b(?:which|what) (?:capital|city)\b[^.?!]{0,30}\b(?:closest|nearest|near)\b|\bneutral (auction|ah|city|cities|goblin|town)\w*\b|\bpost ?office\b|\b(?:is|are) there\b[^.?!]{0,15}\b(?:inns?|innkeepers?|banks?|bankers?|auction houses?|mail ?box(?:es)?|stable ?masters?|stables)\b|\b(?:what|which) (?:inn|innkeeper)\b|\b(?:inns?|innkeepers?)\b[^.?!]{0,30}\b(?:closest|nearest|near|next to)\b|\b(?:profession|trade ?skill|crafting|all|every)\b(?: the)?(?: \w+)? trainers?\b[^.?!]{0,30}\b(?:in|at|of)\b[^.?!]{0,12}\b(?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar|booty bay|gadgetzan|everlook|capital|capitals|city|cities)\b|\b(?:which|what)\b[^.?!]{0,10}\b(?:city|capital)\b[^.?!]{0,25}\b(?:has|have|offers?)\b[^.?!]{0,25}\b(?:trainers?|services)\b|\bservices\b[^.?!]{0,30}\b(?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar|booty bay|gadgetzan|everlook|capital|capitals|city|cities)\b|\b(?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar|booty bay|gadgetzan|everlook|capital|capitals|city|cities)\b[^.?!]{0,30}\bservices\b|\b(?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar|booty bay|gadgetzan|everlook|capital|capitals|city|cities)\b[^.?!]{0,25}\b(?:have|has)\b[^.?!]{0,15}\b(?:banks?|bankers?|auction houses?|ah|inns?|mail ?box(?:es)?|stable ?masters?|stables?)\b|\bwhere\b[^.?!]{0,50}\bauctions?\b[^.?!]{0,15}\b(?:in|at|of)\b[^.?!]{0,12}\b(?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar|capital|city)\b|\bwhere\b[^.?!]{0,40}\b(?:deposit\w*|stash\w*|stor(?:e|ing))\b[^.?!]{0,50}\b(?:in|at|of)\b[^.?!]{0,12}\b(?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar|capital|city)\b|\b(?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|silvermoon|exodar)(?:'s)?\s+(?:banks?|auction houses?|ah|mail ?box(?:es)?|inns?|stables?)\b|\bguild ?masters?\b`),
		"Capital city services: the game data holds no bank, auction house, mailbox, innkeeper, stable master, battlemaster, barber or portal row, and no position for any of them in a capital. (A mage's Teleport and Portal spells are class_spells rows, named for the city they lead to, with a level: that is the mage teleport line, not a capital's service.) What it holds is the capital's map, its profession trainers and Weapon Masters (by zone, not position). Say so; name no NPC, building or position from memory, except an innkeeper, stable master or battlemaster, which find_vendor reads." + serviceNPCPointer},
	{regexp.MustCompile(`(?i)\b(warchief|faction leaders?|city leaders?|(horde|alliance) (leader|leaders|leadership|king|queen|ruler)|leaders? of (the )?(horde|alliance|orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|night elves|dwarves|humans|orcs|tauren|undead|forsaken|trolls|gnomes)|who (leads|rules|runs|commands|governs)|who is (?:in charge|the boss)|high king|archdruid|thrall|cairne|sylvanas|vol'?jin|bolvar|varian|magni|tyrande|anduin|garrosh|saurfang|dark lady|high priestess|(?:king|queen|chieftain|ruler|head|lord|lady|regent|overlord) of (?:the )?(?:horde|alliance|orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus|night elves|dwarves|humans|orcs|tauren|undead|forsaken|trolls|gnomes)|(?:tauren|orc|troll|dwarf|dwarven|human|night elf|gnome|undead|forsaken) (?:chieftain|chief|king|queen|leader|ruler)|(?:which|what) (?:leader|ruler|king|queen)|(?:leader|ruler|king|queen)s? (?:in|at|of) (?:orgrimmar|undercity|thunder bluff|stormwind|ironforge|darnassus))\b`),
		"Faction leaders: the game data marks no NPC as a faction or city leader (no title, ruler or leadership row) and holds no leader's position, level or reputation reward. Say so; name no leader, title or position from memory."},
	{zoneTerritoryAsk,
		zoneTerritoryFact},
	{levelCapPrepAsk, levelCapPrepFact},
	{duelAsk, duelFact},
	{pvpFlagAsk, pvpFlagFact},
	{worldPvPAsk, worldPvPFact},
	{arenaAsk, arenaFact},
	{heirloomAsk, heirloomFact},
	{holidayAsk,
		"Holiday and world events: the game data holds no event table: no event dates or calendar, no event vendor, reward, currency or item source (an event item's row names no event), and no Darkmoon Faire row. Say so; give no date, vendor, price or reward from memory. State when an event runs only from the 'Running today' lines, the 'Holiday event windows' line or the seasonal_events tool: that line is the advisor's own table of the usual dates of its holiday events, which the game moves by a few days some years."},
	{weatherAsk,
		"Weather and time of day: the game data holds no weather, no day and night cycle or in-game clock, no night-only or day-only spawn and no spawn or respawn timer. Say so; give no weather, hour or spawn time from memory. The only time the advisor knows is the date of the capture, which decides which holiday event runs."},
	{encounterAsk,
		"Boss abilities and strategy: the game data holds no boss ability, spell, phase, enrage timer, health or resistance for any boss (instance_bosses has a name, an order and a mode, and no boss is linked to a creature), and no encounter strategy or interrupt list. Say so; name no ability, phase, timer or tactic from memory. What it does hold is a dungeon's or raid's bosses in order and its group size and level range."},
	{lockoutAsk,
		"Raid lockouts and resets: the game data holds no lockout, reset day or period, saved-instance or raid ID rule, and no limit on instances entered per hour. Say so; give no reset day, length or entry limit from memory. What it does hold is a raid's group size, level and entrance."},
	{dungeonKeyAsk, dungeonKeyFact},
	{heroicAccessAsk, heroicAccessFact},
	{difficultyAsk,
		"Dungeon difficulty and modes: the game data holds no difficulty rating, heroic or hard mode, and no gear or level recommendation beyond a dungeon's minimum and maximum level; an extra mode of a map in it is an alternate set of encounters with an id, not a named difficulty. Say so; call no dungeon heroic, easy or hard from memory. What it does hold is a dungeon's level range and group size."},
	{rolesAsk, rolesFact},
	{reagentAsk,
		"Class reagents, soul shards, totems and rituals: the game data holds no spell reagent table (recipe_reagents lists profession recipes only), no soul shard rule (how many a spell uses, how they are gained, kept or limited), no Soulstone or Healthstone size, duration or cooldown, and no totem or ritual row (class_spells has a spell's name, rank and level, and no effect, duration, range, cost, reagent, cooldown or number of players a ritual needs). Say so; give no reagent, shard count, totem effect or ritual rule from memory. What the data does hold is a spell's name, rank and level, and a reagent or stone item's binding and vendor price."},
	{petAsk,
		"Hunter pets, diet, abilities and taming: the game data holds no pet diet or food type (no item row says what a pet eats), no beast family table (npcs has a creature type and a numeric family id, with no family name, no tameable or exotic flag and no pet level range), no pet ability or pet skill row and no rank or training cost for one (class_spells holds a class's own spells; the Growl, Claw, Cower, Dash and Prowl rows in it are the druid's, not a pet's), and no pet loyalty, happiness, talent point or stable slot rule. Say so; name no food, family, tameable beast, pet ability, rank or training cost from memory. What the data does hold is the level a hunter learns Tame Beast, Call Pet, Dismiss Pet, Feed Pet, Revive Pet, Mend Pet's ranks, Beast Lore and Eyes of the Beast at, and a food item's level, binding and vendor price."},
	{minionAsk, minionFact},
	{stanceRuleAsk, stanceRuleFact},
	{imbueAsk, imbueFact},
	{trinketUseAsk, trinketFact},
	{trackingAsk, trackingFact},
	{moveSpeedAsk, moveSpeedFact},
	{petSpellEffectAsk, petSpellEffectFact},
	{classQuestAsk, classQuestFact},
	{achievementAsk,
		"Achievements and titles: the game data holds no achievement, achievement point, criteria or achievement reward, and no character title (earned or otherwise); a quest row's title is only its name. Say so; name no achievement, point value or title and no way to earn one from memory."},
	{shirtAsk,
		"Shirts and tabards: the game data holds a shirt or tabard only as an item row (its own slot, quality, binding, vendor price) with no stats, no armor type and no class limit: any class may wear one, it sits in its own slot beside the chest armor and never replaces it, and no shirt or tabard is an upgrade over another, so the advisor's gear advice lists none. Say so; give no shirt or tabard stat, armor value or class limit from memory. The data has no race or faction column, so do not call a tabard faction-locked."},
	{vanityAsk,
		"Companion pets and vanity items: the game data holds a pet, tabard or toy only as an item row (name, item level, binding, vendor price, and a loot or vendor source for some): no pet species, summon spell, pet ability or level, no collection or active-pet limit, no pet battle and no tabard or toy effect. Say so; give no limit, ability or effect from memory. Where a pet comes from is only what its loot and vendor rows say."},
	{toolEffectAsk,
		"Profession tool effects: the game data holds a profession tool only as an item row (name, binding, buy price, vendor): no skill bonus, durability, lure or bait effect, speed or charges, and no row saying what a tool is needed for. Say so; give no bonus or comparison between tools from memory. The advisor's own table of which profession needs which tool (pick, knife, hammer, spanner, rod, pole) is the only tool rule it states."},
	{firstAidAsk,
		"First Aid bandages: the game data holds a bandage only as an item row (name, binding, price, a required level for the battleground ones) and a recipe row (the skill it is learned at and the skills it turns yellow and grey): no heal amount, no channel time or duration, no Recently Bandaged rule (its length, or what it blocks), no rule on bandaging in combat, while moving, an ally, a pet or oneself, or two bandages back to back, and no Anti-Venom, Strong Anti-Venom or Powerful Anti-Venom effect (what poison it cures). Say so; name no heal amount, seconds or cure from memory."},
	{lockpickAsk,
		"Lockpicking: the game data holds no lockpicking skill, no skill-up route and no lock table beyond what a fact line below carries (the data's lockpicking_routes and lock_requirements tables give the faction's route and each lockbox's skill): take a place or a lock's skill only from such a line, and with none say no route or lock data is loaded. Lockpicking has no ranks, tiers or trainer: its cap is five times the character level, three hundred at most, and it rises only by picking locks, so name no rank, tier or trainer for it. The data holds no Pick Lock spell row (class_spells lists none for the rogue, so no level the rogue learns it) and no lockbox or junkbox contents. Thieves' Tools: the data holds no item row of that name and no row says a rogue needs a tool to pick a lock, so it gives no source, vendor, price or rule for one. Say so; name no lockpicking skill number, rogue level, tool or contents from memory."},
	{engineeringUseAsk,
		"Engineering devices and goggles: the game data holds an engineering device, goggles or helmet only as an item row (name, level, binding, price, and the armor and stats of a helm): no Engineering skill needed to use or wear it (required_level is the character level and is often 0, so it says nothing of a skill), no charges, cooldown, duration, effect or failure chance, and no rule on who may use one; a recipe row gives only the skill to make it. Say so; name no Engineering skill to use or wear one, effect, cooldown or charge from memory."},
	{poisonAsk,
		"Rogue poisons: the game data holds the Poisons recipe rows (the skill each is learned at, the skills it turns yellow and grey, its reagents and the poison item it makes) and two Poisons trainer NPC ids with no name or zone, but no character level at which a rogue learns Poisons, no Poisons spell in class_spells, no poison effect (damage, proc chance, duration, charges or which weapon takes it), no rule for applying a poison and no table of which poison is best. Say so; name no rogue level, poison damage, proc chance, duration or charge count from memory."},
	{cookingAsk,
		"Cooking fires and food effects: the game data holds no cooking fire or campfire rule (where one can be lit, how long it burns) and no food effect (what a dish restores, over how long, or what Well Fed gives); a dish is only an item row (name, level, price) and a recipe row (the skill it is learned at and the skills it turns yellow and grey). Say so; name no restore amount, duration or Well Fed bonus from memory."},
	{regexp.MustCompile(`(?i)\bmacros?\b|/cast\b|/use\b|/castsequence\b`),
		"Macros: the game data holds no macro commands or macro text and the advisor has no macro advice. Say so; do not write a macro and present it as from the game data."},
	{questXPAsk,
		questXPFact},
	{questGroupAsk, questGroupFact},
	{dungeonQuestAsk, dungeonQuestFact},
	{dungeonQuestCountAsk, dungeonQuestCountFact},
	{bossOrderAsk, bossOrderFact},
	{questMinLevelAsk,
		questMinLevelFact},
	{escortAsk,
		"Escort quests: the game data marks no quest as an escort and holds no escort NPC, route, waypoint, attacker wave or restart rule (quests has no flag or objective-type column; quests_observed has a \"group\" or \"dungeon\" tag on some quests only). Say so; do not call a quest an escort, give an escort's route, its attackers or the time it takes from memory. The player's own Questie objective text is the only place a quest says to escort someone."},
	{repeatQuestAsk, repeatQuestFact},
	{timedAsk,
		"Timed quests: the game data holds no time limit, timer or countdown for any quest (quests and quests_observed have no such column) and no flag that a quest is timed. Say so; give no time limit, and do not call a quest timed or untimed, from memory. A quest the game has failed shows as failed in the quest log; the advisor then says to abandon it and, if its giver offers it again, take it again."},
	{itemStartAsk,
		"Quests that start from an item: the game data holds no link between an item and a quest it starts (items has no start-quest column and no loot row says an item begins a quest; a quest item is only an item of the quest class or one bound to a quest) and no quest-giver row for such a quest. Say so; name no item's quest and no quest's starting item from memory. Only the player's own Questie, where it names a starting item, says which quest an item begins; such an item is kept, not destroyed or sold, until the quest is taken."},
	{raceQuestAsk, raceQuestFact},
	{rareAsk,
		"Rare spawns and named elites: the game data marks no creature as a rare, a rare elite or an elite (npcs.classification is zero or empty on every row) and holds no zone, spawn point, patrol route, respawn timer or spawn condition (a night-only, quest-triggered or placeholder spawn) for any creature, and no group size an elite needs; it holds a level and a faction for a few creatures only (no rare among them). It names a creature only where players saw it drop an item (loot_sources: the item, the drops and kills, the share). Say so; name no zone, level, faction, spawn point, respawn time or elite status from memory, and call no creature a rare or an elite."},
	{setBonusAsk,
		"Item set bonuses: the game data holds an item set only as a name and its member items (item_sets: set id, name, item id); it holds no set bonus, no piece-count threshold (2, 3, 5 or 8 pieces), no bonus text or spell, no tier number and no set's source. Say so; state no set bonus, threshold, tier or where a set drops from memory. What it does hold is which items make up a set, and each piece's class, slot and binding."},
	{armorKitEffectAsk, armorKitFact},
	{dropRateAsk,
		"Drop chances and world drops: the game data holds no drop table, no guaranteed or bonus drop and no world drop flag, no loot level range and no creature's level for most drops; it holds the share of kills players saw drop an item (loot_sources: drops, kills and the share, for the creatures players reported) and nothing for a creature nobody reported. Say so; give a chance only as \"seen on N% of M kills\", never a fixed percentage from memory, and call an item a random world drop only when many creatures carry it."},
	{questRewardAsk,
		questRewardFact},
	{currencyAsk,
		currencyFact},
	{bestInSlotAsk,
		bestInSlotFact},
	{potionAsk,
		"Potions, elixirs and flasks: the game data holds no potion cooldown (shared or per potion), no elixir, flask, wizard or mana oil, sharpening stone, scroll, Zanza or Juju duration, no rule for whether one lasts through death or a log out or how many may be active, no battle or guardian category, no stacking, replacement or shared-slot rule and no effect text (an item row has a name, levels, binding, quality and prices only). Say so; give no cooldown, duration, category or stacking rule from memory. What the data does hold is the item's required level, binding and vendor price, and which recipe makes it."},
}

// raceQuestFact says the data holds no race or class limit for a quest.
const raceQuestFact = "Race, class and faction limits on quests: the game data holds no race limit or class limit for any quest (quests has no race or class mask); it holds only the faction a few players saw a quest under (quests_observed.faction) and, for a class quest, the class that heading names. Say so; do not say a quest is open or closed to a race or a class from memory. The player's own Questie holds the race and class masks, and the advisor offers no quest those masks close to the character, nor one whose only givers are of the other faction."

// questXPAsk is a question about the XP a quest gives (its reward, or how much of it a character keeps below the quest's level).
var questXPAsk = regexp.MustCompile(`(?i)\b(?:xp|exp|experience)\b.{0,30}\b(?:from|for|of|does|do|will|would|per|gives?|rewards?)\b.{0,25}\bquests?\b|\bquests?\b.{0,40}\b(?:gives?|giving|rewards?|worth|pays?|yields?|grants?|awards?)\b.{0,30}\b(?:xp|exp|experience)\b|\bhow much (?:xp|exp|experience)\b.{0,40}\bquests?\b|` +
	`\bquests?'?s? (?:xp|exp|experience)\b|\b(?:xp|exp|experience) (?:rewards?|values?|amounts?)\b[^.?!]{0,30}\bquests?\b|` +
	`\b(?:best|most|highest|biggest|fastest|good|great)\b[^.?!]{0,15}\b(?:xp|exp|experience)\b[^.?!]{0,15}\bquests?\b|\bquests?\b[^.?!]{0,30}\b(?:best|most|highest|biggest) (?:xp|exp|experience)\b`)

// questXPFact says the data holds no quest XP.
const questXPFact = "Quest XP rewards: the game data holds no XP reward for any quest (quests has no XP column). A quest's XP comes only from the player's own quest XP table when the game folder has one; otherwise it is an estimate from the quest's level, and the answer must call it an estimate. Say so; name no quest's XP from memory beyond what the facts give."

// questGroupFact says the data holds no group size and no elite flag for a quest, only a player's tag on some.
const questGroupFact = "Elite and group quests: the game data holds no elite flag and no suggested group size for any quest (the group size column of quests_observed is empty); it holds only a few players' tags, \"group\" or \"dungeon\", on some quests, and nothing for a quest no player tagged. Say so; state no group size, elite status or number of players for a quest from memory, and do not call an untagged quest solo."

// questGroupLoose is the wider form for a quest named by its title, with no word "quest": "how many players does Arikara need", "do I need a party for Kurzen's Mystery".
var questGroupLoose = regexp.MustCompile(`(?i)\b(?:group|party|team) (?:size|members?)\b|\bhow many (?:players|people|party members|group members|members|friends)\b|\b(?:need|needs|require\w*)\b[^.?!]{0,15}\b(?:a |an |the |some )?(?:full |whole )?(?:party|group|team|friends|helpers?|elites?)\b|\bsolo(?:able|ed|ing)?\b|\b(?:elite|group)\b|\b(?:alone|by (?:myself|yourself|himself|herself|ourselves)|on (?:my|your|our) own|single-?handed\w*|party|parties)\b|\b(?:bring|take|invite|ask|need)\b[^.?!]{0,20}\b(?:friends?|helpers?|others|people|players|help)\b|\bwho\b[^.?!]{0,25}\b(?:bring|take|invite)\b`)

// questGroupAsk is a question about whether a quest is elite or needs a group, a party or a team, or how many players it is meant for.
var questGroupAsk = regexp.MustCompile(`(?i)\b(?:elite|group|party) quests?\b|\b(?:need|needs|require\w*)\b[^.?!]{0,15}\b(?:a |an |the |some )?(?:full |whole )?(?:party|group|team|friends|helpers?)\b[^.?!]{0,60}\bquests?\b|\bquests?\b[^.?!]{0,50}\b(?:need|needs|require\w*)\b[^.?!]{0,15}\b(?:a |an |the |some )?(?:full |whole )?(?:party|group|team|friends|helpers?)\b|\bhow many (?:party members|group members|members)\b[^.?!]{0,40}\bquests?\b|\bquests?\b[^.?!]{0,40}\bhow many (?:party members|group members|members)\b|\bquests?\b.{0,40}\b(?:elite|needs? (?:a )?(?:group|party)|requires? (?:a )?(?:group|party)|(?:suggested|recommended) (?:group|players?)|how many (?:players|people))\b|\bhow many (?:players|people)\b.{0,60}\bquests?\b|\b(?:suggested|recommended) (?:group|players?)\b.{0,30}\bquests?\b|\bsolo(?:able|ed)?\b.{0,30}\bquests?\b|\bquests?\b.{0,30}\bsolo(?:able|ed)?\b|` +
	`\bquests?\b[^.?!]{0,40}\b(?:is|are|meant|made|intended|designed|built)? ?for (?:a |an |the )?(?:group|party|team|groups|parties)\b|\b(?:which|what|any|are there)\b[^.?!]{0,30}\bquests?\b[^.?!]{0,40}\b(?:group|party|team)\b|\b(?:elite|group|dungeon)[)\]]? (?:tags?|labels?|markers?|marks?|icons?)\b[^.?!]{0,40}\bquests?\b|\bquests?\b[^.?!]{0,40}\b(?:elite|group|dungeon)[)\]]? (?:tags?|labels?|markers?|marks?|icons?)\b|\(group \d+\)|\bgroup \d+\b[^.?!]{0,30}\bquests?\b|\bquests?\b[^.?!]{0,30}\bgroup \d+\b|` +
	`\bquests?\b[^.?!]{0,40}\b(?:meant|made|intended|designed|built|aimed) for (?:a |an |the |some )?(?:group|party|team|groups|parties|several|more than one|multiple)\b|` +
	`\b(?:alone|by myself|by yourself|on my own|on your own)\b[^.?!]{0,30}\bquests?\b|\bquests?\b[^.?!]{0,40}\b(?:alone|by myself|by yourself|on my own|on your own)\b|` +
	`\bneeds? (?:at least |about |around )?(?:\d{1,2}|two|three|four|five|six|ten)\b[^.?!]{0,10}\b(?:players?|people|members)\b[^.?!]{0,40}\bquests?\b|\bquests?\b[^.?!]{0,40}\bneeds? (?:at least |about |around )?(?:\d{1,2}|two|three|four|five|six|ten)\b[^.?!]{0,10}\b(?:players?|people|members)\b`)

// itemStartWord is a word that names an item or a drop that begins a quest.
var itemStartWord = regexp.MustCompile(`(?i)\b(?:items?|drops?|dropped|loot\w*|scrolls?|letters?|notes?|maps?)\b|\[[^\]]+\]`)

// dungeonQuestFact says what the data ties a quest to a dungeon by, and that it does not say where the quest starts or ends.
const dungeonQuestFact = "Dungeon quests: the game data ties a quest to a dungeon only by the heading it sits under (instance_quests, reason \"category\") and by a player's \"dungeon\" tag in quests_observed. It holds no flag for a quest that is picked up inside the dungeon, one that is handed in there, or one that only asks for a boss or an item from it, and no turn-in NPC or position (giver ids are few). Say so; do not say a quest starts or ends inside a dungeon, name its giver or its turn-in, or give a party size, from memory. The dungeon's own plan lists the quests the data ties to it; a guide page holds where each one starts and ends."

// dungeonQuestAsk is a question about the quests of a dungeon, in the words that name the dungeon only as a kind ("dungeon quests", "quests inside a dungeon"): a named dungeon is the named-quest facts' question, which reads the dungeon list.
var dungeonQuestAsk = regexp.MustCompile(`(?i)\b(?:dungeon|instance) quests?\b[^.?!]{0,40}\b(?:start\w*|begin\w*|pick\w*|given|offered|inside|where|from)\b|\bquests?\b[^.?!]{0,40}\b(?:start\w*|begin\w*|turn\w*|hand\w*|pick\w*|given|offered|end\w*|finish\w*)\b[^.?!]{0,15}\b(?:inside|within|in|at|from)\b[^.?!]{0,6}\b(?:an? |the |any )?(?:dungeons?|instances?)\b|\bis\b[^.?!]{0,40}\ba (?:dungeon|instance) quest\b|\bwhere\b[^.?!]{0,30}\b(?:dungeon|instance) quests?\b`)

// dungeonQuestCountFact says that a count of a dungeon's quests is no figure the data holds: it files quests under a dungeon's heading for some dungeons only, so the number it gives is a lower bound.
const dungeonQuestCountFact = "Dungeon quest count: the game data holds no count of a dungeon's quests. It files a quest under a dungeon's heading (instance_quests) for some dungeons only, and a dungeon with no row there still has quests in the game, so a row count is the least the dungeon has, never its total, and the plan lists those of the character's side, at most eight. " +
	"Say so; give no count, no giver and no starting town from memory. A guide page lists a dungeon's quests, who gives each and where it starts."

// dungeonQuestCountAsk is a question how many quests a dungeon has or offers: "how many quests does Wailing Caverns have", "number of quests in the Deadmines", "how many dungeon quests are there".
// The dungeon is named by its title or by kind; a count of the character's own quests ("how many quests do I have") is the quest log's, no dungeon's.
var dungeonQuestCountAsk = regexp.MustCompile(`(?i)\b(?:how many|number of|count of|total)\b[^.?!]{0,25}\b(?:(?:dungeon|instance) )?quests?\b[^.?!]{0,50}\b(?:dungeons?|instances?|` + instanceNames + `)\b|\b(?:how many|number of|count of|total)\b[^.?!]{0,15}\b(?:dungeon|instance) quests?\b|\b(?:dungeons?|instances?|` + instanceNames + `)\b[^.?!]{0,40}\b(?:how many|number of|count of|total)\b[^.?!]{0,15}\bquests?\b`)

// bossOrderFact says what the data holds of the order of a dungeon's bosses and of its wings: the client's list, no route and no wing.
const bossOrderFact = "Dungeon boss order and wings: the game data lists a dungeon's or raid's bosses (instance_bosses: a name and an order number from the client's encounter list), and the dungeon plan's \"All bosses\" line gives them in that order. That order is the client's list, not a route: " +
	"the data holds no wing, quarter or part (Scarlet Monastery's Graveyard, Library, Armory and Cathedral; Dire Maul's East, West and North; Maraudon's parts; Lower and Upper Blackrock Spire; Stratholme's two sides), no way in to one, no flag for an optional, summoned or rare boss, and no rule for which bosses must die before another. " +
	"A list can end with rare spawns after the final boss and can spell a name another way than the game. Say so; give the list as the data's order, and name no wing split, route, final boss or boss to skip from memory. A guide page holds the wings and the usual route."

// wingClip is the hunter spell whose name holds the word wing.
var wingClip = regexp.MustCompile(`(?i)\bwing clip\b`)

// bossOrderAsk is a question about the order a dungeon's bosses come in, which comes first or last, how many there are, or which wing, part or side to run: "what order are the Scarlet Monastery bosses in",
// "who is the last boss of Stratholme", "which wing of Dire Maul first", "how many bosses are in Gnomeregan". A boss named for its abilities or its loot is another topic's.
var bossOrderAsk = regexp.MustCompile(`(?i)\b(?:bosses|boss kills|encounters)\b[^.?!]{0,30}\b(?:order|sequence|come|comes|go|goes|first|last|final|next)\b|\bboss(?:es)? (?:order|sequence|route|path)\b|\bboss\b[^.?!]{0,20}\b(?:comes?|goes|is|are)\b[^.?!]{0,10}\b(?:first|last|final|next)\b|\b(?:order|sequence|route|path)\b[^.?!]{0,25}\b(?:of|for|to kill|to do|to fight)?\s*(?:the )?(?:bosses|boss kills|encounters)\b|\b(?:first|last|final|next|opening|closing|end)\b[^.?!]{0,10}\b(?:boss|bosses|encounter)\b|\bhow many (?:bosses|encounters)\b|\bwhich (?:wing|part|quarter|side|section|half|path)\b|\bwings?\b[^.?!]{0,40}\b(?:first|order|should|best|start|skip|run|clear|do)\b|\b(?:first|order|should|best|start|skip|run|clear|do)\b[^.?!]{0,40}\bwings?\b|\b(?:lbrs|ubrs|lower blackrock spire|upper blackrock spire)\b[^.?!]{0,30}\b(?:first|before|after|order)\b|\bwhat (?:order|sequence)\b[^.?!]{0,40}\b(?:dungeons?|instances?|` + instanceNames + `)\b|\b(?:dungeons?|instances?|` + instanceNames + `)\b[^?!]{0,60}\b(?:kill|fight|pull|clear|do|take)\w*\b[^?!]{0,40}\b(?:before|after|first)\b|\b(?:` + instanceNames + `)\b[^.?!]{0,50}\b` + wingWords + `\b[^.?!]{0,40}\b(?:side|wing|part|first|before|after)\b|\b` + wingWords + `\b[^.?!]{0,50}\b(?:first|before|after)\b[^.?!]{0,40}\b(?:` + instanceNames + `)\b`)

// wingWords are the names of the wings and sides of the dungeons that have them, as a player says them with the dungeon named.
const wingWords = `(?:living|undead|graveyard|library|armory|cathedral|east|west|north|orange|purple|wicked grotto)`

// dungeonQuestNamedAsk is the quest words that ask where a dungeon's quest starts, ends or comes from, with the dungeon named by its title.
var dungeonQuestNamedAsk = regexp.MustCompile(`(?i)\bquests?\b[^.?!]{0,60}\b(?:start\w*|begin\w*|inside|within|turn\w*|hand\w*|pick\w*|given|offered|end\w*|finish\w*|sends?|into)\b|\b(?:what|which|any|are there|do i get|can i get)\b[^.?!]{0,30}\bquests?\b`)

// questMinLevelAsk is a question about the level needed to pick up or start a quest.
var questMinLevelAsk = regexp.MustCompile(`(?i)\b(?:min(?:imum)?|lowest|required|requirement)\b.{0,20}\blevels?\b.{0,30}\bquests?\b|\bquests?\b.{0,40}\b(?:min(?:imum)?|lowest|required|requirement)\b.{0,15}\blevels?\b|\bwhat level\b.{0,30}\b(?:to|do i need to|can i|must i)\b.{0,15}\b(?:pick up|accept|start|take|get)\b.{0,20}\bquests?\b|\bquests?\b.{0,30}\b(?:available|offered|open)\b.{0,20}\b(?:at|from) level\b|\bhow low\b.{0,40}\bquests?\b|` +
	`\bwhat level\b[^.?!]{0,30}\b(?:should|must|do|can|would|need)\b[^.?!]{0,20}\b(?:be|have|reach)\b[^.?!]{0,25}\b(?:to|for)\b[^.?!]{0,20}\b(?:do|doing|attempt|start|begin|take on|pick up|accept|complete)\b[^.?!]{0,25}\bquests?\b|\bcan (?:a |an |my )?(?:level|lvl) ?\d+\b[^.?!]{0,30}\b(?:take|accept|do|start|pick up)\b[^.?!]{0,25}\bquests?\b|` +
	`\bquest (?:log )?levels?\b[^.?!]{0,50}\b(?:accept|pick up|start|take|required|minimum|suggested)\b|\b(?:suggested|recommended) levels?\b[^.?!]{0,40}\b(?:required|minimum|accept|pick up)\b|` +
	`\bquests?\b[^.?!]{0,50}\b(?:accept|pick up|take|start)\w*\b[^.?!]{0,10}\bat (?:level )?\d+\b|\b(?:accept|pick up|take|start)\w*\b[^.?!]{0,10}\bat (?:level )?\d+\b[^.?!]{0,60}\bquests?\b|\b(?:what|which) level\b[^.?!]{0,20}\b(?:can|do) i\b[^.?!]{0,20}\b(?:start|accept|pick up|take)\b[^.?!]{0,20}\bquests?\b`)

// classReagentNames are the class reagents the advisor lists (package classreagent), as a player names them.
const classReagentNames = `soul shards?|infernal stones?|demonic figurines?|(?:maple|stranglethorn|ashwood|hornbeam|ironwood) seeds?|wild (?:berries|thornroot)|symbols? of (?:kings|divinity)|runes? of (?:teleportation|portals)|arcane powder|light feathers?|(?:holy|sacred) candles?|flash powder|blinding powder|ankhs?|shiny fish scales|fish oil`

// escortAsk is a question about an escort quest or about escorting someone.
var escortAsk = regexp.MustCompile(`(?i)\bescort(?:s|ed|ing)?\b`)

// timedAsk is a question about a quest's time limit or timer.
var timedAsk = regexp.MustCompile(`(?i)\b(?:timers?|time limits?|countdown)\b.{0,25}\bquests?\b|\b(?:timed|time[- ]limited|time[- ]limit(?:ed)?)\b.{0,20}\bquests?\b|\bquests?\b.{0,40}\b(?:time limit|timer|times? out|countdown|runs? out of time|(?:\d+|a few|some) (?:minutes?|mins?|seconds?) (?:left|to (?:complete|finish|do)))|\bhow (?:long|much time)\b.{0,30}\b(?:complete|finish|do)\b.{0,20}\bquests?\b`)

// itemStartAsk is a question about an item that starts a quest, or about which quest an item begins.
var itemStartAsk = regexp.MustCompile(`(?i)\bitems? (?:that |which |to )?(?:starts?|begins?|starting|triggers?|kicks? off)\b.{0,15}\bquests?\b|\b(?:what|which) quests?\b.{0,30}\b(?:does|will)\b.{0,40}\b(?:start|begin|unlock)\b|\b(?:starts?|begins?) (?:a|the|an) quests?\b|\bquest[- ]?start(?:er|ing) items?\b|\bitem[- ]started quests?\b|\bdrops? (?:that )?(?:start|begin)s? (?:a )?quests?\b|\bwhich quest\b.{0,30}\b(?:starts?|begins?) (?:from|with|at|when)\b.{0,20}\b(?:item|drop)\b`)

// raceQuestAsk is a question about a quest only a race, a class or a faction can take.
var raceQuestAsk = regexp.MustCompile(`(?i)\bquests?\b.{0,30}\b(?:race|class|faction|racial|horde|alliance|human|orc|dwarf|gnome|troll|tauren|undead|night ?elf|forsaken)s?[- ](?:only|specific|exclusive|restricted|locked)\b|\bquests? only\b.{0,20}\b(?:human|orc|dwarf|gnome|troll|tauren|undead|night ?elf|forsaken|horde|alliance)(?:s|es)?\b|\b(?:race|faction|horde|alliance|human|orc|dwarf|gnome|troll|tauren|undead|night ?elf|forsaken)[- ](?:only|specific|exclusive|restricted|locked)\b.{0,30}\bquests?\b|\bquests?\b.{0,30}\b(?:only|restricted|exclusive|limited|available|open)\b.{0,15}\b(?:to|for)\b.{0,10}\b(?:a |an |the )?(?:race|class|faction|horde|alliance|humans?|orcs?|dwarves|dwarf|gnomes?|trolls?|taurens?|undead|night ?elves|night ?elf|forsaken)\b|\b(?:can|could|may) (?:an? |the )?(?:human|orc|dwarf|gnome|troll|tauren|undead|night ?elf|forsaken|horde|alliance)s?\b.{0,40}\b(?:do|take|accept|start|get|pick up)\b.{0,25}\bquests?\b|\bquests?\b.{0,25}\b(?:my|which|what) race\b|\b(?:race|class|faction)[- ](?:specific|restricted|locked)\b.{0,15}\bquests?\b|\bquests?\b.{0,20}\b(?:for|to) (?:my|the other) (?:race|faction)\b|\bquests?\b[^.?!]{0,30}\b(?:only|exclusive|restricted)\b[^.?!]{0,20}\b(?:an? |the )?(?:warriors?|paladins?|hunters?|rogues?|priests?|shamans?|mages?|warlocks?|druids?)\b`)

// reagentSpellNames are the class spells that use a reagent up, as a player names them.
const reagentSpellNames = `rebirth|gift of the wild|prayer of (?:fortitude|spirit|shadow protection)|arcane brilliance|vanish|levitate|slow fall|enslave demon|create (?:health|soul|fire|spell)stone|blind|water (?:breathing|walking)|inferno|divine intervention|reincarnation|ritual of (?:summoning|doom|souls)|(?:greater )?blessing of (?:kings|sanctuary|might|wisdom)|(?:teleport|portal): ?\w+|summon (?:the )?(?:imp|voidwalker|succubus|felhunter|infernal|doomguard|felsteed|dreadsteed|a (?:voidwalker|succubus|felhunter|felsteed))`

// reagentAsk is a question about a class's spell reagents or soul shards (what a spell uses up, how many, how to get them), a totem's effect, range, duration or cooldown,
// or the rules of a summoning ritual. A question that only names a totem to equip, or asks where to buy a reagent, is none.
var reagentAsk = regexp.MustCompile(`(?i)\bsoul shards?\b|` + soulstoneAskSrc + `|\bwarlocks?\b.{0,40}\bsummon\w*\b.{0,30}\b(?:party|group|friends?|members?|people|players?|someone|them)\b|\b(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?\b.{0,40}\b(?:reagents?|need(?:s|ed)? (?:any )?(?:reagents?|materials))\b|\b(?:which|what) class(?:es)?\b.{0,40}\breagents?\b|\breagents?\b.{0,30}\bfor\b.{0,30}\b(?:` + reagentSpellNames + `)\b|\b(?:needs?|requires?|uses?|use up|consumes?|costs?)\b.{0,40}\b(?:` + reagentSpellNames + `)\b|\b(?:` + reagentSpellNames + `)\b.{0,30}\b(?:needs?|requires?|uses?|costs? in|consumes?)\b|\b(?:needs?|requires?|carry|bring)\b.{0,30}\b(?:` + classReagentNames + `)\b|\b(?:class |spell )?reagents?\b.{0,60}\b(?:needs?|needed|requires?|required|uses?|used|cast\w*|spells?|how many|count|cost|per|last|consume\w*|run out|rank)\b|\b(?:spells?|rebirth|gift of the wild|portals?|teleport\w*|vanish|levitate|inferno|divine intervention|reincarnation|ritual of \w+)\b.{0,50}\b(?:reagents?|` + classReagentNames + `)\b|\b(?:` + classReagentNames + `)\b.{0,40}\b(?:needs?|needed|requires?|used for|uses?|how many|count|per cast|consume\w*|run out|carry|for (?:rebirth|reincarnation|vanish|levitate|inferno|ritual|portals?|teleport\w*))\b|\b(?:totems?|totem spells?)\b.{0,50}\b(?:effects?|range|radius|duration|lasts?|cooldown|mana cost|how long|how many|stack\w*|ticks?|bonus|buffs?|mp5|per second|work|works|does|do)\b|\b(?:effects?|range|radius|duration|cooldown|how long|how many|stack\w*|what does)\b.{0,40}\b(?:\w+ totem|totems?)\b|\btotems?\b[^.?!]{0,50}\b(?:items?|relics?|reagents?|costs?|break\w*|remov\w*|mov\w*|recall\w*|replac\w*|destroy\w*|kill\w*|plac(?:e|es|ed|ing)|drop (?:out|down)|dropping|limits?|at once|at a time|simultaneous\w*|trainers?)\b|\b(?:can|do|does|will|which|what|how many|how do i|how can i)\b[^.?!]{0,40}\b(?:recall|move|replace|place|drop|destroy|reset)\b[^.?!]{0,20}\btotems?\b|\b(?:need|needs|require|requires|required)\b[^.?!]{0,30}\b(?:air|earth|fire|water) totems?\b[^.?!]{0,30}\b(?:to|for)\b|\b(?:train\w*|learn\w*)\b[^.?!]{0,20}\b(?:shaman )?totems\b|\b(?:ritual of (?:summoning|doom|souls)|summoning (?:ritual|stone)|meeting stones?|portal of summoning|soulwell)\b.{0,60}\b(?:needs?|requires?|how many|people|players|clickers?|work|works|cost|reagents?|shards?|cooldown|range|duration|how|what)\b|\b(?:how many|how|what|needs?|requires?)\b.{0,50}\b(?:ritual of (?:summoning|doom|souls)|summoning (?:ritual|stone)|portal of summoning)\b`)

// classReagentSubject names a class spell, reagent, totem, ritual or soul shard, which keeps the class reagent line for a question that also names a profession.
var classReagentSubject = regexp.MustCompile(`(?i)\bsoul shards?\b|\btotems?\b|\britual\b|\b(?:` + reagentSpellNames + `|` + classReagentNames + `)\b`)

// petSpells are the hunter's pet spells, which the data holds the level of: a question on one of them is no question on a pet's diet or abilities.
var petSpells = regexp.MustCompile(`(?i)\b(call|dismiss|feed|revive|mend|improved mend) pet\b|\bbeast lore\b|\beyes of the beast\b`)

// petAbility names the abilities a hunter's pet learns, which are no spell of the hunter's list.
const petAbility = `growl|bite|claw|cower|screech|dash|dive|prowl|furious howl|lightning breath|thunderstomp|scorpid poison|shell shield|great stamina|natural armor|avoidance|cobra reflexes|warp|charge|gore|arcane resistance|fire resistance|frost resistance|nature resistance|shadow resistance`

// petSkillOnly names the pet skills no player class has, so the name alone makes a question about a pet; petSkillClear adds the ones a class shares (Bite, Claw, Growl, Cower, Dash, Prowl)
// that a beast family beside them makes a pet's.
const (
	petSkillOnly  = `furious howl|lightning breath|thunderstomp|scorpid poison|shell shield|great stamina|natural armor`
	petSkillClear = petSkillOnly + `|growl|bite|claw|cower|screech|dash|dive|prowl|gore|cobra reflexes`
)

// petFamily names the beasts a hunter tames, singular and plural.
const petFamily = `wolf|wolves|cats?|boars?|bears?|owls?|raptors?|hyenas?|crabs?|gorillas?|crocolisks?|scorpids?|turtles?|bats?|spiders?|vultures?|carrion birds?|birds?|striders?|tallstriders?|serpents?|wind serpents?`

// petAsk is a question about a hunter's pet: what it eats, its abilities, skills and training, its loyalty and happiness, which beasts can be tamed and how, the stable.
// A companion pet, a warlock's minion and the hunter's own pet spells are no such question.
var petAsk = regexp.MustCompile(`(?i)\b(tame|tames|taming|tamed|tameable|tamable)\b|\b(?:un-?train\w*|unlearn\w*)\b[^.?!]{0,25}\b(?:my |your |the |a )?pets?\b|\bbeast training\b|\bdiets?\b|\bexotic\b|\bstable slots?\b|\b(more than one|second|another|two|multiple) pets?\b|\bpets?\b.{0,50}\b(eat|eats|eating|ate|food|foods|feed|feeding|fed|(?:un)?happ(?:y|iness)|loyal\w*|abilit(?:y|ies)|skills?|train\w*|learn\w*|talents?|focus|famil(?:y|ies)|stable|stables|best|` + petAbility + `)\b|\b(food|foods|eat|eats|feed|feeding|abilit(?:y|ies)|skills?|train\w*|famil(?:y|ies)|best|stable|stables|(?:un)?happ(?:y|iness)|loyal\w*)\b.{0,40}\b(?:hunter'?s? )?pets?\b|\b(?:` + petAbility + `)\b.{0,40}\b(?:pets?|hunters?|` + petFamily + `)\b|\b(?:what|which)\b.{0,25}\b(?:does|do|will|can)\b.{0,15}\b(?:my |the |a )?(?:` + petFamily + `)\b.{0,15}\b(?:eat|eats)\b|\b(?:food|foods)\b.{0,25}\b(?:` + petFamily + `)\b|\b(?:which|what|best|good|better|right|ideal|top|strongest) (?:\w+ ){0,2}pets?\b.{0,40}\b(?:hunters?|use|should|raid\w*|dungeons?|pvp|solo\w*|tank\w*|dps|damage)\b|\bpets?\b.{0,25}\b(?:to use|to bring|to take|to pick|to get|for (?:raid\w*|dungeons?|pvp|solo\w*|tanking|damage|dps|level\w*|farming)|level|levels|scale|scales|damage|dps|tank|tanks|threat|health|armou?r|stats?|speed|kind|type)\b|\b(?:abandon\w*|renam\w*|dismiss\w*|reviv\w*|resurrect\w*|releas\w*|tam\w+)\b[^.?!]{0,25}\b(?:my |your |the |a )?pets?\b|\bpets?\b[^.?!]{0,25}\b(?:dies?|dead|death|abandon\w*|renam\w*|dismiss\w*)\b|\b(?:` + petFamily + `)\b[^.?!]{0,25}\b(?:use|uses|learn|learns|get|gets|have|has|know|knows|can|cast|casts)\b[^.?!]{0,25}\b(?:` + petAbility + `)\b|\b(?:` + petFamily + `)\b[^.?!]{0,25}\b(?:vs\.?|versus|or|compared? to|difference between)\b[^.?!]{0,25}\b(?:` + petFamily + `)\b[^.?!]{0,15}\bpets?\b|\bdifference between\b[^.?!]{0,25}\b(?:` + petFamily + `)\b[^.?!]{0,25}\b(?:` + petFamily + `)\b|\bbestial wrath\b|\bcobra reflexes\b|\b(?:` + petFamily + `)\b.{0,25}\b(?:eat|eats|eating|ate|diet|diets)\b|\b(?:eat|eats|eating)\b.{0,25}\b(?:` + petFamily + `)\b|\b(?:` + petFamily + `)\b.{0,40}\b(?:` + petSkillClear + `)\b|\b(?:` + petSkillOnly + `)\b`)

// petCompanion is a question about a companion or vanity pet, or a warlock's minion, which the pet line does not answer.
var petCompanion = regexp.MustCompile(`(?i)\b(companion|vanity|non-?combat|critter|battle) pets?\b|\bpet (journal|battles?|collection|species)\b|\b(imp|voidwalker|succubus|incubus|felhunter|felguard|infernal|doomguard|warlocks?)\b`)

// minionAsk is a question about a warlock's minion: one of its demons by name (the imp, an infernal or a doomguard with a word that makes it the warlock's), the word minion, Enslave Demon or Demonic Sacrifice, "my pet" of a warlock.
var minionAsk = regexp.MustCompile(`(?i)\b(?:voidwalkers?|succubus|succubi|incubus|felhunters?|felguards?|minions?|enslave demon|subjugate demon|demonic sacrifice|warlock'?s? (?:pets?|demons?))\b|\b(?:my|your|the|a|an|summon(?:ing)?|get|use|best|which) (?:\w+ )?(?:imps?|infernals?|doomguards?)\b|\b(?:firebolt|blood pact|phase shift|torment|consume shadows|lash of pain|soothing kiss|seduction|spell lock|devour magic|tainted blood|paranoia|lesser invisibility)\b|\bfirst (?:demon|minion)\b|\bwarlock'?s? first (?:pet|demon)\b`)

// stanceSubject names a warrior stance, a paladin or hunter aura, a paladin blessing or a druid shapeshift form, and stanceStrong is the wording of a question for what one does or how it works, not the level
// it is learned at: its effect, rule, cost, duration, who it reaches, which ability needs it, what is lost by a switch, which is best.
const (
	stanceSubject = `(?:stances?|auras?|blessings?|shapeshift\w*|(?:bear|dire bear|cat|travel|aquatic|moonkin|tree of life) form|(?:shift\w*|chang\w*|leav\w*|switch\w*|cancel\w*|exit\w*) (?:in|out of|into|from|to) (?:a |an |the |my |any )?(?:\w+ )?forms?|leaving (?:a |an |the |my )?forms?|druid forms?)`
	stanceStrong  = `(?:effects?|bonus\w*|penalt\w+|rage|stack\w*|lasts?|duration|range|radius|mana|costs?|cooldown|works?|needs?|needed|requires?|required|switch\w*|shift\w*|swap\w*|us(?:e|es|ed|ing)|cast\w*|affects?|party|raid|active|at once|same time|in combat|best|better|difference|versus|vs|tank\w*|threat|damage|heal\w*|armou?r|remove\w*|cancel\w*|keeps?|lose|share|replace\w*|override\w*|allowed|refresh\w*|which (?:stance|aura|blessing|form)|what (?:stance|aura|blessing|form)|give|gives|grant\w*|provides?)`
)

var stanceRuleAsk = regexp.MustCompile(`(?i)\b` + stanceSubject + `\b[^.?!]{0,60}\b` + stanceStrong + `\b|\b` + stanceStrong + `\b[^.?!]{0,60}\b` + stanceSubject + `\b|\bwhat does\b[^.?!]{0,40}\b` + stanceSubject + `\b|\b` + stanceSubject + `\b[^.?!]{0,30}\bdo[?.! ]*$`)

// stanceRuleFact says the data holds no effect or rule of a stance, aura, blessing or form, only the level of each.
const stanceRuleFact = "Stances, auras, blessings and shapeshift forms: the game data holds no effect or rule for any warrior stance, paladin or hunter aura, paladin blessing or druid form: no bonus or penalty a stance or form gives, no list of which ability needs which stance or form, " +
	"no rage kept or lost on a switch, no aura or blessing effect, range, duration, mana cost or stacking rule, no limit on how many are active and no rule for who a blessing reaches (class_spells has a spell's name, rank and the level it is learnable at, and nothing else). " +
	"Say so; give none of them from memory. What the data does hold is the level each stance, aura, blessing and form is learnable at."

// minionFact says the data holds nothing of a warlock's minions but the level of each summon spell.
const minionFact = "Warlock minions: the game data holds no minion creature, ability, stat, resistance or role for the imp, voidwalker, succubus, felhunter, felguard, infernal or doomguard (no npcs row is linked to a summon spell and no table holds a minion's abilities), " +
	"no table that links a summon spell, the Felsteed or the Dreadsteed to the quest that teaches it (quests_observed names a few warlock quests by title, level and side, with no reward), no row for Demonic Sacrifice (Enslave Demon is the Subjugate Demon row of class_spells, with its ranks), no pet spell, pet spell rank or pet spell level (class_spells lists none; a demon's spells are not in it), no soul shard cost for a summon and no rule for which minion suits tanking, damage or leveling; class_spells holds only a summon spell's name and the level it is learned at. " +
	"Say so; name no minion ability, role, best minion, quest or soul shard cost from memory. What the data does hold is the level a warlock learns Summon Imp, Summon Voidwalker, Summon Succubus and Summon Felhunter at, and Eye of Kilrogg, Ritual of Summoning, Inferno and Ritual of Doom."

// petSpellEffectAsk is a question what one of the hunter's pet spells does, costs or lasts: the data holds the level of each, nothing of its effect.
var petSpellEffectAsk = regexp.MustCompile(`(?i)\b(?:what|how)\b.{0,30}\b(?:does|do|is|are)\b.{0,30}\b(?:(?:call|dismiss|feed|revive|mend|improved mend) pet|beast lore|eyes of the beast|scare beast)\b|\b(?:(?:call|dismiss|feed|revive|mend|improved mend) pet|beast lore|eyes of the beast|scare beast)\b.{0,30}\b(?:do|does|heal\w*|cost\w*|cooldown|last\w*|range|mana|cast\w*|work\w*|effects?|duration)\b`)

// petSpellEffectFact says the data holds no effect of a hunter's pet spell.
const petSpellEffectFact = "Hunter pet spells (Call Pet, Dismiss Pet, Feed Pet, Revive Pet, Mend Pet, Beast Lore, Eyes of the Beast, Scare Beast): class_spells holds each one's name, rank and the level it is learned at, and no effect, heal amount, duration, cost, cooldown, range or cast time. Say so; give none from memory."

// classQuestSpellNames are the class spells a quest teaches, as a player names them to ask where or how to get them: the shaman totems, the warrior stances, the druid forms, the
// hunter's Tame Beast, the warlock summons and the paladin's mounts.
const classQuestSpellNames = `(?:earth|fire|water|air) totems?|call of (?:the )?(?:earth|fire|water|air)|defensive stance|berserker stance|(?:bear|cat|aquatic|travel) form|tame beast|summon (?:voidwalker|succubus|felhunter|felsteed|dreadsteed|warhorse|charger)|redemption`

// classQuestFact says the data holds no class quest line, its order, giver or reward.
const classQuestFact = "Class quest chains: the game data holds no class quest line and no prerequisite, follow-up or class restriction for any quest (its three quest lines are none of them a class's), and no quest reward; players' reports name only a few class quests, by title, level and faction. Say so; name no class quest, its order, its giver or its reward from memory. The class quests the player's own Questie holds are the ones in the Next list; name none besides."

// classQuestAsk is a question about a class's quests or quest chain: the class-only quests that teach a spell, a pet, a totem or a mount.
var classQuestAsk = regexp.MustCompile(`(?i)\bclass[- ]quests?\b|\b(?:get|obtain|unlock|earn)\b[^.?!]{0,15}\b(?:my |the |a )?(?:first )?pet(?: (?:as|for|at|by|when|before)\b|\s*[?.!]?$)|\bquests?\b[^.?!]{0,40}\b(?:tame|tames|taming|tamed)\b[^.?!]{0,30}\b(?:pets?|beasts?)\b|\b(?:tame|tames|taming|tamed)\b[^.?!]{0,40}\b(?:pets?|beasts?)\b[^.?!]{0,15}\bquests?\b|\b(?:how|where|what|which)\b.{0,40}\b(?:get|learn|obtain|unlock|start|earn|find|train|teach\w*)\b.{0,30}\b(?:` + classQuestSpellNames + `)\b|\b(?:` + classQuestSpellNames + `)\b.{0,30}\b(?:from where|from whom|taught|teaches|quest givers?|start)\b|\b(?:pet|totem|stance|form|poisons?|mount) quests?\b|\b(?:how|where|what|which)\b[^.?!]{0,30}\b(?:get|learn|unlock|start|earn|find|obtain)\b[^.?!]{0,15}\b(?:first|starter|starting) (?:totem|totems|stance|form|pet|mount|demon|minion)\b|\bclass quest ?(chains?|lines?)\b|\b(warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?(?:'s)? (?:[\w'-]+ ){0,4}(?:quest ?chains?|quest ?lines?|quests?)\b|\b(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?(?:'s)?\b[^.?!]{0,30}\b(?:level|lvl) \d{1,2} quests?\b|\bquests?\b[^.?!]{0,20}\b(?:gives?|teach\w*|grants?|unlock\w*|starts?)\b[^.?!]{0,12}\b(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?\b|\b(quest ?chains?|quest ?lines?|quests?)\b.{0,25}\b(for|of|as) (?:a |an |the )?(warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?\b|\b(?:which|what) class(?:es)?\b.{0,40}\bquests?\b|\b(?:voidwalker|succubus|felhunter|felsteed|dreadsteed|warhorse|charger) quests?\b|\b(?:voidwalker|succubus|felhunter|felsteed|dreadsteed)\b[^.?!]{0,30}\bquests?\b|\bminions?\b[^.?!]{0,30}\bquests?\b|\bquests?\b.{0,30}\b(?:summon (?:imp|voidwalker|succubus|felhunter|felsteed|dreadsteed|warhorse|charger)|voidwalker|succubus|felhunter|felsteed|dreadsteed)\b|\b(?:` + classQuestSpellNames + `)\b[^.?!]{0,30}\bquests?\b|\bquests?\b[^.?!]{0,40}\b(?:` + classQuestSpellNames + `)\b|\b(?:when|what level|at what level|which level)\b[^.?!]{0,40}\b(?:first (?:totem|stance|form)|(?:warrior|druid|shaman)s?\b[^.?!]{0,20}\b(?:stances|forms|totems))\b|\b(?:what|which)\s+quests?\b[^.?!]{0,12}\b(?:do|does|can|will)\s+(?:a |an |the )?(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?\b[^.?!]{0,12}\b(?:get|have|receive|learn|unlock|offered)\b`)

// classMountAsk is a question about the warlock's or the paladin's own mount, asked by its name, its class or as a class mount: no word of a quest in it, though the mount is the reward of a class quest chain.
var classMountAsk = regexp.MustCompile(`(?i)\bclass[- ]mounts?\b|\b(?:felsteed|dreadsteed)\b|\b(?:paladin|warlock)s?(?:'s)?\b[^.?!]{0,40}\b(?:mounts?|steeds?|horses?|warhorse|charger)\b|\b(?:mounts?|steeds?|warhorse|charger)\b[^.?!]{0,30}\b(?:for|of|as) (?:a |an |the |my )?(?:paladins?|warlocks?)\b`)

// achievementAsk is a question about an achievement, its points or a character title: the Classic titles the advisor knows by name, or earning, unlocking or a reward of a title.
var achievementAsk = regexp.MustCompile(`(?i)\bachievements?\b|\bachievement points?\b|\b(earn|earns|earning|get|gets|getting|gain|unlock|unlocks|obtain|win|wins|how do i)\b.{0,25}\b(the )?titles?\b|\btitles?\b.{0,25}\b(earn\w*|rewards?|unlock\w*|obtain\w*|available|requirements?|for (killing|exploring|completing|reaching|winning))\b|\bwhat titles\b|\b(scarab lord|bloodsail admiral|loremaster|the explorer|the insane|salty|the diplomat|the seeker)\b.{0,15}\btitles?\b|\btitles?\b.{0,15}\b(scarab lord|bloodsail admiral|loremaster|the explorer|the insane|salty|the diplomat|the seeker)\b`)

// vanityAsk is a question about companion pets as a collection, a pet's abilities, tabards, toys or vanity items; a hunter's or warlock's pet is no companion.
var vanityAsk = regexp.MustCompile(`(?i)\b(companion|vanity|non-?combat|critter|battle) pets?\b|\bpet (journal|battles?|collection|species)\b|\b(my|the|your) (companions?|critters?)\b|\bcompanions? (limit|slots?|abilit\w+|collection)\b|\b(toys?|tabards?|vanity items?)\b`)

// toolEffectAsk is a question about what a profession tool gives (a skill bonus, durability, a lure) or which of two is better.
var toolEffectAsk = regexp.MustCompile(`(?i)\b(mining picks?|pickaxes?|skinning knives|skinning knife|blacksmith(?:ing)? hammers?|(?:runed )?(?:copper|silver|golden|truesilver|arcanite) rods?|enchanting rods?|arclight spanners?|fishing (?:poles?|rods?)|fishing lures?|bobbers?|thieves'? tools|jewelcrafting chisels?)\b.{0,60}\b(bonus|\+ ?\d+|skill|durability|break\w*|wears?|degrade\w*|last|faster|speed|best|better|worth|upgrade\w*|stats?|charges?|difference)\b|\b(bonus|durability|best|better|worth|faster|upgrade\w*|stats?|skill)\b.{0,40}\b(mining picks?|pickaxes?|skinning knives|skinning knife|blacksmith(?:ing)? hammers?|enchanting rods?|arclight spanners?|fishing (?:poles?|rods?|lures?|bait)|bobbers?)\b|\bwhich\b.{0,20}\b(?:mining picks?|pickaxes?|skinning knives|skinning knife|fishing (?:poles?|rods?))\b.{0,30}\b(?:should|to|buy|get|use|pick|choose|carry|recommend\w*)\b`)

// firstAidAsk is a question about what a bandage or an anti-venom does: its heal, its channel time, the Recently Bandaged debuff, bandaging in combat or what poison an anti-venom cures.
// A question about the skill a bandage needs, its price or which one to make to level First Aid is no such question: the data holds those.
var firstAidAsk = regexp.MustCompile(`(?i)\brecently bandaged\b|\b(?:bandages?|bandaging|anti-?venoms?|tourniquets?)\b.{0,60}\b(?:heals?|healing|heal amounts?|per second|hps|channel\w*|cast time|how long|seconds?|duration|in combat|interrupt\w*|cures?|removes?|poisons?|diseases?|cooldown)\b|\b(?:heals?|healing|how long|channel\w*|cures?|removes?)\b.{0,40}\b(?:bandages?|bandaging|anti-?venoms?|tourniquets?)\b|\b(?:best|better|strongest|biggest|most)\b.{0,20}\bbandages?\b|\bwhich bandages?\b.{0,30}\b(?:use|best|better|for a level \d+|at level \d+)\b|\b(?:two|2|another|second|multiple|several)\b.{0,15}\bbandages?\b|\bbandages?\b.{0,40}\b(?:in a row|back to back|again|twice|one after|stack\w*|other players|another player|party members?|pets?|allies|ally|friends?|someone else|others)\b|\bbandag(?:e|es|ing)\b.{0,25}\b(?:on|for)\b.{0,15}\b(?:others?|another|party|friends?|allies|ally|pets?|players?|someone|group|raid|targets?)\b|\bbandage\b.{0,20}\b(?:moving|walking|running|mounted|while|stealth\w*)\b`)

// metalSkeletonKey is a blacksmith's skeleton key (Silver, Golden, Truesilver, Arcanite), a key for locks and lockboxes, not a dungeon key.
var metalSkeletonKey = regexp.MustCompile(`(?i)\b(?:silver|gold(?:en)?|truesilver|arcanite) skeleton keys?\b`)

// lockpickAsk is a question about lockpicking or Pick Lock, about the skill a lockbox or a locked chest needs, or about what a lockbox or junkbox holds.
var lockpickAsk = regexp.MustCompile(`(?i)\block ?picking\b|\block ?picks?\b|\bpick(?:ing)? (?:a |the |my )?locks?\b|\bpick lock\b|\block ?box(?:es)?\b|\bjunk ?box(?:es)?\b|\bthieves'? tools?\b|\b(?:silver|gold(?:en)?|truesilver|arcanite) skeleton keys?\b[^.?!]{0,40}\b(?:open\w*|unlock\w*|lock\w*|chests?|box\w*|doors?)\b|\blocked (?:chests?|doors?|boxes)\b|\bpick(?:ing)? (?:a |the |an |my )?(?:\w+ ){0,2}(?:chests?|doors?|boxes|box)\b`)

// engineeringUseAsk is a question about what is needed to use or wear an engineering device, goggles or helmet: "do I need engineering to use the Goblin Mining Helmet", "can a non-engineer use a Shrink Ray".
// Making one is the recipe rows'.
var engineeringUseAsk = regexp.MustCompile(`(?i)\b(?:goggles|helm(?:et)?s?|devices?|gadgets?|gizmos?|engineer\w*|non-?engineers?)\b.{0,60}\b(?:use|using|wear|wearing|worn|equip\w*|operate|wield\w*)\b|\b(?:use|using|wear|wearing|equip\w*|operate)\b.{0,50}\b(?:goggles|devices?|engineer\w*|non-?engineers?)\b`)

// poisonAsk is a question about a rogue's poisons: learning the Poisons skill, a poison by name, how one is applied or what it does. A bandage or an anti-venom question about poison is the First Aid line's.
var poisonAsk = regexp.MustCompile(`(?i)\b(?:instant|deadly|wound|crippling|mind[- ]?numbing|anesthetic) poisons?\b|\b(?:rogue|rogues'?|my) poisons?\b|\bpoisons? (?:skill|trainers?|recipes?|ranks?|vendors?)\b|\b(?:which|what|best|better|good|worth)\b.{0,30}\bpoisons?\b.{0,40}\b(?:rogues?|levels?|apply|learn|make|weapons?|pvp|pve|dps|leveling|levelling)\b|\bpoisons?\b.{0,40}\b(?:at level \d+|by level|level \d+|unlock\w*|available|should i use|can i (?:use|make|learn)|should (?:a|my) rogue)\b|\brogues?\b.{0,40}\bpoisons?\b|\bapply\w*\b.{0,25}\bpoison\b|\b(?:learn|train|level|raise|skill|trainers?|make|craft|apply|use|get|obtain|unlock|start|begin)\w*\b.{0,25}\bpoisons\b|\bpoisons?\b.{0,40}\b(?:on (?:my|your|a) weapons?|proc\w*|charges?|damage|dps|last\w*|duration|stack\w*)\b|\bblinding powder\b|\bhow many\b[^.?!]{0,20}\bpoisons?\b|\bpoisons?\b[^.?!]{0,40}\b(?:weapons?|main ?hands?|off ?hands?|both hands?|daggers?|thrown)\b|\bpoisons?\b[^.?!]{0,20}\b(?:profession|quests?|trainers?)\b|\b(?:buy|sell|vendors?|sold)\b[^.?!]{0,20}\bpoisons?\b|\b(?:dust of (?:decay|deterioration)|essence of (?:pain|agony))\b|\b(?:first|next|new|better|stronger|starter) poisons?\b`)

// poisonNotRogue is the First Aid cure of a poison, which is no rogue poison question.
var poisonNotRogue = regexp.MustCompile(`(?i)\b(?:anti-?venoms?|bandages?|bandaging|cures?|cleanse|antidote)\b`)

// cookingAsk is a question about a cooking fire or campfire, or about what a food restores or the Well Fed buff gives.
var cookingAsk = regexp.MustCompile(`(?i)\b(?:cooking ?fires?|camp ?fires?|well fed)\b|\b(?:cook\w*|food)\b.{0,30}\b(?:fires?|campfires?)\b|\bfires?\b.{0,30}\b(?:cook\w*|food)\b|\bhow (?:much|many) (?:health|mana|hp)\b.{0,50}\b(?:restores?|gives?|heals?|regenerat\w*)\b|\b(?:food|dish(?:es)?|meals?|stews?|drinks?)\b.{0,40}\b(?:restores?|regenerat\w*|per second|buffs?)\b`)

// goldMaking is a question about making gold: a profession, a farm, a craft or an item for profit, or what sells well.
var goldMaking = regexp.MustCompile(`(?i)\b(make|making|makes|earn|earning|earns|farm|farming)\b.{0,25}\b(gold|money)\b|\bgold[- ]?(making|per hour|an hour|farm\w*|guide|tips)\b|\b(profit|profits|profitable|profiting|margins?|money[- ]?making|flip|flipping|undercut\w*)\b|\b(best|most)\b.{0,30}\b(gold|money)\b|\b(gold|money)\b.{0,30}\b(per hour|an hour|each hour|hourly)\b|\bwhat sells (best|well|fast)\b|\bworth (crafting|making|selling|farming|gathering)\b`)

// respecCostAsk is a question about what it costs to reset talents, in the words other than "respec": "how much does it cost to reset my talents the 5th time", "price to unlearn talents".
const respecCostAsk = `\b(?:costs?|price|how much|gold|silver|expensive|fees?|pay\w*)\b[^.?!]{0,40}\b(?:talents?|talent points?|specs?)[- ](?:resets?|respecs?|wipes?|refunds?)\b|\b(?:talents?|talent points?|specs?)[- ](?:resets?|respecs?|wipes?|refunds?)\b[^.?!]{0,30}\b(?:costs?|price|how much|gold|silver|expensive|fees?|pay\w*|free)\b|\b(?:reset\w*|unlearn\w*|retrain\w*|refund\w*|reallocat\w*|re-allocat\w*|wip\w*)\b.{0,25}\b(?:talents?|talent points?|specs?|build)\b.{0,60}\b(?:costs?|price|how much|gold|silver|expensive|fees?|pay\w*)\b|\b(?:costs?|price|how much|gold|silver|expensive|fees?|pay\w*)\b.{0,60}\b(?:reset\w*|unlearn\w*|retrain\w*|refund\w*|reallocat\w*|re-allocat\w*|wip\w*)\b.{0,25}\b(?:talents?|talent points?|specs?|build)\b|\b(?:talents?|talent points?)\b.{0,15}\b(?:reset|respec)\w*\b.{0,20}\b(?:costs?|price|fees?|gold)\b|\b(?:change|switch|swap|redo|reset\w*|unlearn\w*|redistribut\w*|reassign\w*|respec\w*|re-spec\w*)\b[^.?!]{0,25}\b(?:talents?|talent points?|specs?|build)\b[^.?!]{0,40}\b(?:costs?|price|how much|gold|silver|expensive|cheap\w*|fees?|pay\w*|charge\w*|free)\b|\b(?:costs?|price|how much|gold|silver|expensive|cheap\w*|fees?|pay\w*|charge\w*|free)\b[^.?!]{0,40}\b(?:change|switch|swap|redo|reset\w*|unlearn\w*|redistribut\w*|reassign\w*|re-spec\w*)\b[^.?!]{0,25}\b(?:talents?|talent points?|specs?|build)\b|\b(?:respec\w*|re-spec\w*)\b[^.?!]{0,40}\b(?:free|cheap\w*|expensive|fees?|pay\w*|charge\w*|goes? (?:up|down)|increas\w*|decreas\w*|discount\w*|maximum|max|cap|limit)\b|\b(?:free|cheap\w*|expensive|fees?|pay\w*|charge\w*|maximum|max|cap)\b[^.?!]{0,30}\b(?:respec\w*|re-spec\w*)\b|\bhow (?:often|many times)\b[^.?!]{0,25}\b(?:respec\w*|re-spec\w*|reset\w*|change|swap|switch)\b[^.?!]{0,20}\b(?:talents?|specs?|build)\b`

// auctionMoreAsk is the rest of the Auction House questions, in words that name no house: what the auctioneer charges, a deposit asked about for itself (is it the same for every item, does it depend on the item or the time), and the listing times a seller may choose.
// auctionVendorAsk is a choice between a vendor and the Auction House ("vendor or auction my Linen Cloth", "AH or vendor for Silk", "sell it to a vendor or list it"): the Auction House line answers
// it, and the data holds no price to weigh the vendor's against.
const auctionVendorAsk = `\b(?:vendor\w*|merchants?)\b[^.?!]{0,40}\b(?:or|vs\.?|versus|rather than|instead of)\b[^.?!]{0,30}\b(?:auctions?(?: house)?|ah|list(?:ing|ed)? (?:it|them|that|these|those)|post(?:ing|ed)? (?:it|them|that|these|those)|put(?:ting)? (?:it|them|that|these|those) up)\b|` +
	`\b(?:auctions?(?: house)?|ah)\b[^.?!]{0,40}\b(?:or|vs\.?|versus|rather than|instead of)\b[^.?!]{0,30}\b(?:vendor\w*|merchants?)\b`

// auctionUseAsk is a question for what to put on the Auction House, or for the level or the access to use it, in words that name no price or fee: "what should I put on the auction house as a skinner", "what level can
// I use the AH", "what should I farm for the AH". The data holds no listing advice and no level to use the house.
const auctionUseAsk = `\b(?:put|putting|place|placing|stick|dump|toss|throw|farm|farming|gather|gathering|craft|crafting|make|making|collect|stock|use)\w*\b[^.?!]{0,50}\b(?:on|in|onto|into|to|at|for|with) (?:the |an? |my )?(?:auction house|auctions?|ah)\b|` +
	`\b(?:what|which|at what|minimum|lowest)\b[^.?!]{0,20}\blevels?\b[^.?!]{0,30}\b(?:auction house|auctions?|ah)\b|\b(?:auction house|ah)\b[^.?!]{0,30}\b(?:unlock\w*|access\w*|available|requirements?)\b`

const auctionMoreAsk = `\bauctioneers?\b[^.?!]{0,30}\b(?:takes?|charg\w+|commission|keeps?|fees?|cuts?|taxe?s?|deposits?)\b|\b(?:the|an?|my|any|every|each|same|no) deposits?\b[^.?!]{0,40}\b(?:same|differ\w*|depend\w*|vary|varies|calculat\w*|work\w*|vendor (?:price|value)|sell price|per item|every item|each item|duration|listing|how much)\b|\bdeposits?\b[^.?!]{0,20}\b(?:for|on|per) (?:a |an |the |each |every )?(?:listing|auction|item)s?\b|` +
	`\b(?:longest|shortest|maximum|max|minimum|min|how long)\b[^.?!]{0,25}\b(?:list|listed|listing|post|posted|posting)\b|\b(?:list|listing|post|posting)\b[^.?!]{0,30}\b(?:for|up to) (?:\d+|twelve|twenty[- ]four|forty[- ]eight|two|four|eight) ?(?:hours?|hrs?|days?)\b|\b(?:12|24|48)(?:[- ]?(?:hours?|hrs?))?\b[^.?!]{0,25}\b(?:12|24|48)\b[^.?!]{0,20}\b(?:hours?|hrs?)\b`

// auctionAsk is a question about the Auction House's rules: the deposit, the cut, how long a listing runs, how many may be posted, a bid or buyout, who shares a house, what may be listed.
var auctionAsk = regexp.MustCompile(`(?i)\b(auction|auctions|auction house|auction houses|ah)\b.*\b(takes?|percent\w*|charg\w+|commission|keeps?|deposits?|fees?|cuts?|taxe?s?|durations?|hours?|how long|listing|listings|limits?|max\w*|price|prices|worth|cost|much|many|expire\w*|sell|sells|selling|sold|list|post\w*|refund\w*|cancel\w*|share\w*|neutral|both factions?|opposite faction|profit\w*|margin|undercut\w*|bid|bids|buyout)\b|\b(takes?|percent\w*|charg\w+|commission|deposits?|fees?|cuts?|taxe?s?|durations?|hours?|how long|listing|listings|limits?|max\w*|price|prices|worth|cost|much|many|expire\w*|sell|sells|selling|sold|list|post\w*|refund\w*|cancel\w*|share\w*|neutral|profit\w*|margin|undercut\w*|bid|bids|buyout)\b.*\b(auction|auctions|auction house|auction houses|ah)\b|\bbuy ?outs?\b|\b(?:starting|minimum|min) bids?\b|\bdeposits?\b[^.?!]{0,40}\b(?:refund\w*|returned?|get back|forfeit\w*)\b|\b(?:refund\w*|get back)\b[^.?!]{0,30}\bdeposits?\b|\b(?:auction houses?|ah)\b[^.?!]{0,40}\b(?:booty bay|gadgetzan|everlook|ratchet|goblin|neutral|anywhere|any (?:city|town|capital)|every (?:city|town|capital)|all (?:cities|towns|capitals)|other (?:cities|towns|capitals))\b|\b(?:booty bay|gadgetzan|everlook|ratchet|goblin|neutral)\b[^.?!]{0,40}\b(?:auction houses?|ah)\b|` + auctionMoreAsk + `|` + auctionVendorAsk + `|` + auctionUseAsk)

// xpLevelAsk is a question about the experience a level needs or a kill gives: the points to the next level or to a level, the total, the bar, how long the leveling takes. A quest's XP and rested XP have their own lines.
var xpLevelAsk = regexp.MustCompile(`(?i)\b(?:xp|exp|experience)\b[^.?!]{0,40}\b(?:needed|required|requirements?|to (?:reach|get to|hit|ding|level|go|make)|per level|each level|every level|(?:a|the next|next|this) level|bar|totals?|table|curve|formula|takes?|from (?:level )?\d+|for (?:level )?\d+|to (?:level )?\d+|per (?:kill|mob|creature|monster|hour))\b|\b(?:how much|how many|what(?:'s| is)(?: the)?)\b[^.?!]{0,30}\b(?:xp|exp|experience)\b[^.?!]{0,40}\b(?:level|lvl|ding|\d{1,2})\b|\b(?:xp|exp|experience) (?:points? )?(?:per|until|till|for each) (?:level|kill|mob|creature|monster)\b|\b(?:xp|exp|experience) (?:needed|required)\b|\bhow long\b[^.?!]{0,30}\b(?:level|leveling|levelling)\b[^.?!]{0,30}\b(?:from|to|1 to|up to)\b[^.?!]{0,15}\b\d{1,2}\b|` +
	`\bhow (?:many|much)\b[^.?!]{0,20}\b(?:kills?|mobs?|monsters?|creatures?)\b[^.?!]{0,30}\b(?:until|to|before|till|for|needed|more)\b[^.?!]{0,15}\b(?:level|lvl|ding|next level)\w*\b|` +
	`\b(?:percent\w*|%)[^.?!]{0,25}\b(?:next level|level up|levell?ing|ding|level)\b|\bhow close\b[^.?!]{0,25}\b(?:level\w*|ding|next level)\b|` +
	`\b(?:what(?:'s| is)|show|tell me|check) my (?:current )?(?:xp|exp|experience)\b`)

// charSlotAsk is a question about how many characters a realm or an account holds, and the slots of the character list.
var charSlotAsk = regexp.MustCompile(`(?i)\bcharacter slots?\b|\bcharacters?\b[^.?!]{0,25}\b(?:per|each|on a|on the|on one|on my|in a|in the|in one|on every) (?:realm|server|account|battle\.?net)\b|\bhow many (?:characters?|toons?|alts?)\b[^.?!]{0,40}\b(?:can|could|may|do|does|will|allowed|have|make|create|hold|fit)\b|\b(?:max|maximum|limit|cap)\b[^.?!]{0,15}\b(?:characters?|toons?|alts?)\b[^.?!]{0,25}\b(?:realm|server|account)\b|\b(?:character|toon|alt) (?:limit|cap|count)\b|\b(?:create|make|roll|start)\b[^.?!]{0,15}\b(?:more|another|an? (?:new|other))\b[^.?!]{0,15}\b(?:characters?|toons?|alts?)\b[^.?!]{0,30}\b(?:realm|server|account|slots?|full|limit)\b`)

// charSlotFact says the data holds no character slot limit.
const charSlotFact = "Character slots: the game data holds no limit on characters per realm or per account, no character slot count, no cost for a slot and no rule for a full character list; the capture holds the characters the addon has seen, not a limit. " +
	"Say so; give no number of characters or slots from memory; only a guide page that was read may. (The two primary profession slots of one character are the profession slots line's.)"

// xpLevelNot is an experience question with its own answer: rested XP, a quest's XP.
var xpLevelNot = regexp.MustCompile(`(?i)\brested\b|` + restedBarAsk + `|\bquests?\b|\bhonou?r\b|\breputation\b|\bprofession\b|\bskill\b`)

const xpLevelFact = "Experience per level: the game data holds no experience table: no points a level needs, no total to reach a level, no points a kill, a gathering or a discovery gives and no time a level takes. Say so; give no XP figure, total or hours from memory. " +
	"The one figure to quote is the character's own XP bar in the Progress line of its facts (points earned over the points its current level needs); when that line says it was not captured, say so."

// exploreXPAsk is a question about the experience that exploring gives: discovering a new area, location or zone, uncovering the map, or whether exploring is worth it for leveling.
var exploreXPAsk = regexp.MustCompile(`(?i)\b(?:xp|exp|experience)\b[^.?!]{0,50}\b(?:explor\w+|discover\w*|uncover\w*|reveal\w*|new (?:areas?|locations?|zones?|places?|spots?))\b|` +
	`\b(?:explor\w+|discover\w*|uncover\w*|reveal\w*|find(?:ing)? new (?:areas?|locations?|zones?|places?|spots?))\b[^.?!]{0,50}\b(?:xp|exp|experience)\b|` +
	`\b(?:explor\w+|discover\w*|uncover\w*)\b[^.?!]{0,30}\b(?:areas?|zones?|locations?|maps?)\b[^.?!]{0,40}\b(?:worth|gives?|grants?|rewards?|levell?ing)\b`)

const exploreXPFact = "Zone exploration XP: the game data holds no experience for exploring: no points for discovering an area, location or zone, no table of them by level or zone, and no list of a zone's areas to discover. Say so; give no XP figure, " +
	"no number of areas and no verdict on whether exploring is worth it for leveling from memory. Only a guide page that was read may, as the guide's words."

// repairAsk is a question about repairing gear and the durability of an item: where a repair is done, a broken item, what happens at no durability. The cost of a repair is the gold-and-fees line's.
var repairAsk = regexp.MustCompile(`(?i)\brepair\w*\b|\bdurabilit\w+\b|\bbroken (?:items?|gear|weapons?|armou?r|pieces?|equipment)\b|\b(?:items?|gear|weapons?|armou?r|equipment) (?:is |are |gets? |got )?(?:broken|worn out|damaged)\b|\b(?:items?|gear|weapons?|armou?r|equipment|pieces?)\b[^.?!]{0,12}\b(?:breaks?|breaking|broke|breaks down|reaches? (?:0|zero)|hits? (?:0|zero)|at (?:0|zero))\b|\b(?:breaks?|breaking|broke)\b[^.?!]{0,12}\b(?:my |the |your )?(?:items?|gear|weapons?|armou?r|equipment)\b|\b(?:0|zero|no) durability\b|\b(?:gear|armou?r|items?|equipment|weapons?)\b[^.?!]{0,15}\b(?:is|are|turned|turns|went|goes|gone|looks?) red\b|\bred (?:gear|durability|items?|armou?r|icons?)\b|\barmou?rers?\b|\bweaponsmiths?\b|` + repairMore)

const repairFact = "Repair and durability: the game data holds no durability value for an item, no repair price or rate, no list of the vendors and trainers who repair, no repair discount and no rule for what a broken item does. Say so; give no figure or percentage from memory. " +
	"What the addon captured is the durability of the character's worn items, where it was read; when the facts hold none, say so." + serviceNPCPointer

// restedAsk is a question about rested XP: how it builds, what it gives, its cap, where it builds.
var restedAsk = regexp.MustCompile(`(?i)\brested\b|\brest(?:ing)? (?:xp|exp|experience|bonus|state|bar|area|zone|pool)\b|\b(?:inns?|innkeepers?)\b.{0,40}\b(?:xp|exp|experience|bonus)\b|\b(?:xp|exp|experience)\b.{0,30}\b(?:inns?|innkeepers?)\b|\bdouble (?:xp|exp|experience)\b|\bbonus (?:xp|exp|experience)\b|\b(?:sleep\w*|resting|rest up|rested up|log(?:ging|ged)? out|offline)\b[^.?!]{0,25}\b(?:inns?|innkeepers?|cit(?:y|ies)|tavern)\b|\b(?:inns?|innkeepers?|tavern)\b[^.?!]{0,25}\b(?:sleep\w*|resting|rest up|log(?:ging|ged)? out)\b|\bsleep\w*\b[^.?!]{0,20}\b(?:in|at) an? (?:inn|tavern)\b|` + restedBarAsk)

// restedBarAsk is the rest of the rested XP questions: the hours of rest a full bar takes, the purple or yellow bar and the Zzz icon of a resting character.
const restedBarAsk = `\b(?:hours?|days?|time) (?:of|to|for) (?:rest|resting)\b|\bfull(?:y)? rest(?:ed)?\b|\brest(?:ed|ing)? (?:up )?(?:fully|completely|all the way)\b|\b(?:rest|resting)\b[^.?!]{0,25}\b(?:until|till|to)\b[^.?!]{0,15}\b(?:bar|full)\b|\b(?:purple|blue|violet|yellow)\b[^.?!]{0,12}\b(?:(?:xp|exp|experience) )?(?:bar|bubbles?)\b|\b(?:xp|exp|experience) bar\b[^.?!]{0,20}\b(?:purple|blue|violet|yellow)\b|\bzz+z?\b`

// goldFees is a question about the gold cap, a repair bill, a respec or a guild bank (the guild line holds the rest of a guild's rules).
var goldFees = regexp.MustCompile(`(?i)\b(?:gold|silver|copper|money) (?:cap|limit)\b|\bgold cap\b|\b(max|maximum|most|limit)\b.{0,15}\b(gold|money)\b.{0,15}\b(carry|hold|have)\b|\bhow much (gold|money)\b.{0,20}\b(carry|hold)\b|\b(?:can|could|may|able|allowed)\b.{0,15}\b(?:carry|hold)\b.{0,30}\b(?:gold|money)\b|\brepair\w*\b.{0,30}\b(costs?|price|fees?|bills?|how much)\b|\b(costs?|price|how much)\b.{0,30}\brepair\w*\b|\brespec\w*\b.{0,30}\b(costs?|price|how much|gold)\b|\b(costs?|price|how much)\b.{0,30}\brespec\w*\b|` + respecCostAsk + `|\bguild bank\b`)

// holidayAsk is a question about a holiday or world event: one the advisor lists by name, a Darkmoon Faire, or "holiday" or "world event" words.
var holidayAsk = regexp.MustCompile(`(?i)\b(holidays?|world events?|seasonal events?|darkmoon faire|midsummer|fire festival|hallow[’']?s end|winter[’']?s? veil|lunar festival|love is in the air|noble ?garden|children[’']?s week|harvest festival|brew ?fest|(?:stranglethorn )?fishing extravaganza|extravaganza|christmas|halloween|valentine[’']?s?|easter|greatfather winter|gaily wrapped presents?|candy buckets?|trick or treat\w*|coren direbrew|fireworks spectacular)\b|\bevents? (?:calendar|schedule)\b|\b(?:what|which) events? (?:are|is) (?:on|running|active|up)\b|\bevents? (?:are|is) (?:on|running|active)\b`)

// phaseFact says the data holds no phase, patch, release, expansion or removal row.
const phaseFact = "Content phases, releases and expansion cutoffs: the game data holds no phase, patch, release date, expansion, season or removal row and no cutoff: nothing says which phase or expansion a raid, dungeon, item, recipe, vendor, mount, battleground or event belongs to, whether it is open yet or when it opens, or whether it was removed or is limited to a season. " +
	"A row in the data (a dungeon, an item, a recipe, a vendor offer) says only that the client lists it, not that it is available in the player's phase; the instances table also lists season-specific maps (Demon Fall Canyon, Karazhan Crypts) beside the classic ones, with no level range. " +
	"Say so; name no phase, patch, release date or expansion cutoff, and call nothing available, unreleased, removed or seasonal from memory. What the advisor does know is the client version, build and TOC the capture reports (the Client line), the holiday windows of its own table (the 'Running today' lines) and what the character has seen in the game."

var (
	// phaseNamed is a numbered or named phase, or a "which phase" question: a release phase of the game's content.
	phaseNamed = regexp.MustCompile(`(?i)\bphases?\s*(?:\d+|one|two|three|four|five|six|seven|eight|i{1,3}|iv|vi{0,3})\b|\b(?:which|what|current|next|later|earlier|latest|new|my|this|that) phase\b|\bphases\b`)
	// phaseScope are words that ask about the game's release stage on their own: an expansion, a patch, a season, a cutoff or a release schedule.
	phaseScope = regexp.MustCompile(`(?i)\bexpansions?\b|\bxpacs?\b|\b(?:which|what|current|latest|new|next) patch\b|\bpatch \d|\bseason of (?:mastery|discovery)\b|\b(?:anniversary|progression|era) (?:realms?|servers?)\b|\bcontent (?:cut-?offs?|schedule|releases?|drops?)\b|\brelease (?:dates?|schedule)\b|\bburning crusade\b|\btbc\b|\bwrath of the lich king\b|\bwotlk\b|\bcataclysm\b|\bmists of pandaria\b|\bwarlords of draenor\b|\bshadowlands\b|\bdragonflight\b|\bwar within\b`)
	// phaseRelease are the words of a question whether content is out, open, released, removed or still in the game.
	phaseRelease = regexp.MustCompile(`(?i)\breleas(?:e|es|ed|ing)\b|\b(?:comes?|came|coming) out\b|\bout yet\b|\b(?:go|goes|went|going) live\b|\blive yet\b|\bopen(?:s|ed)? yet\b|\b(?:yet available|available yet)\b|\bavailable (?:at launch|in (?:this|my|the|that) (?:phase|expansion|patch|season|realm|server))\b|\bunlock(?:s|ed)? yet\b|\bin the game (?:yet|now|anymore|any more)\b|\b(?:added|introduced) (?:to|in|into) the game\b|\bremoved\b.{0,25}\b(?:game|patch|expansion|phase)\b|\b(?:game|patch)\b.{0,25}\bremoved\b|\bno longer (?:in the game|available|obtainable|exists?|sold|drops?|learnable|craftable|there)\b|\bstill (?:in the game|available|obtainable|exists?|sold|learnable|craftable|drops?|there|around)\b|\bdiscontinued\b|\bunavailable\b|\bnot (?:yet )?(?:released|available|out)\b`)
	// phaseLater is content of a later stage of the game than the classic dungeons and raids; it counts with a word of availability.
	phaseLater = regexp.MustCompile(`(?i)\boutland\b|\bnorthrend\b|\bkarazhan\b|\bsunwell\b|\bblack temple\b|\bulduar\b|\bicecrown\b|\bdeath knights?\b|\bdemon hunters?\b|\bdalaran\b|\bshattrath\b|\bjewelcrafting\b|\binscription\b|\bflying mounts?\b|\bheroic dungeons?\b|\bdungeon finder\b|\barenas?\b|\bpandaren\b`)
	// phaseInstance is a dungeon, raid or battleground the data lists, or a season-specific map it lists; with the words of a question whether it is available, released, open or removed it asks for its phase.
	phaseInstance  = regexp.MustCompile(`(?i)\b(?:` + instanceNames + `|ahn'?qiraj|alterac valley|warsong gulch|arathi basin|battlegrounds?|demon fall canyon|karazhan crypts|the crystal vale|the tainted scar|storm cliffs|nightmare grove|scarlet enclave|shadow hold|starfall barrow den|emerald dream|caverns of time|old hillsbrad|black morass)\b`)
	phaseOpenWords = regexp.MustCompile(`(?i)\b(?:available|availability|released|playable|accessible|enabled|removed|retired|deprecated|gone)\b|\b(?:is|are|was|were)\b[^.?!]{0,40}\bopen(?:ed)?\b`)
	phaseByLevel   = regexp.MustCompile(`(?i)\b(?:at|by|from|for|until|before|above|below) (?:level|lvl) ?\d|\blevel ?\d|\bwhat level\b`)
	// phaseAvail are the words that ask whether such content exists in the game.
	phaseAvail = regexp.MustCompile(`(?i)\b(?:available|availability|accessible|playable|exists?|in the game|in game|is there|are there|can (?:i|we) (?:make|roll|play|create|do|go|enter|get|fly)|does (?:the|this) game have|do we have)\b`)
)

// phaseAsk is a question about a phase, a release, an expansion cutoff or whether content was removed: "what phase", "is it out yet", "is it still in the game", "is Outland available".
// A boss's phase (the phases of a fight) is no such question unless the words of a release come with it.
func phaseAsk(text string) bool {
	text = releaseSpirit.ReplaceAllString(currentText(text), " ")
	if phaseRelease.MatchString(text) {
		return true
	}
	if phaseNamed.MatchString(text) {
		return !encounterAsk.MatchString(text)
	}
	return phaseScope.MatchString(text) || phaseLater.MatchString(text) && phaseAvail.MatchString(text) ||
		phaseInstance.MatchString(text) && phaseOpenWords.MatchString(text) && !phaseByLevel.MatchString(text)
}

// bossNames are the encounters a player names without the word boss: the bosses of the Classic raids and the last bosses of its dungeons.
const bossNames = `ragnaros|onyxia|nefarian|hakkar|kel'?thuzad|c'?thun|majordomo(?: executus)?|razorgore|vaelastrasz|broodlord(?: lashlayer)?|chromaggus|firemaw|ebonroc|flamegor|lucifron|magmadar|gehennas|garr|baron geddon|shazzrah|sulfuron(?: harbinger)?|golemagg|ossirian|kurinnaxx|rajaxx|moam|buru|ayamiss|anub'?rekhan|faerlina|maexxna|patchwerk|grobbulus|gluth|thaddius|heigan|loatheb|razuvious|gothik|sapphiron|jeklik|venoxis|mandokir|gri'?lek|hazza'?rah|renataki|wushoolay|thekal|arlokk|jin'?do|edwin vancleef|vancleef|arugal|rivendare|ras frostwhisper|rend blackhand|wyrmthalan|dagran thaurissan|emperor thaurissan|mekgineer thermaplugg|aku'?mai|ukorz sandscalp|amnennar|whitemane|hearthsinger forresten|morphaz|princess theradras|chief ukorz`

// instanceNames are the dungeons and raids a player names in a question about their difficulty or reset.
// gearLevelPat matches a question about the gear level, item level or gear score a dungeon or raid wants ("what item level do I need for Molten Core", "recommended gear level for Blackrock Depths"):
// the data holds each item's level, but no recommendation for a dungeon. A question about the item level of a drop or a piece of gear is no such question.
const gearLevelPat = `\b(?:recommended|suggested|required|minimum|needed|enough|good)\b[^.?!]{0,15}\b` + gearWord + `\b[^.?!]{0,40}\b(?:dungeons?|raids?|instances?|` + instanceNames + `)\b|\b(?:dungeons?|raids?|instances?|` + instanceNames + `)\b[^.?!]{0,40}\b(?:recommended|suggested|required|minimum|needed|enough|good)\b[^.?!]{0,15}\b` + gearWord + `\b|\b(?:what|which)\b[^.?!]{0,10}\b(?:gear ?(?:score|level)|ilvl|gs)\b[^.?!]{0,40}\b(?:dungeons?|raids?|instances?|` + instanceNames + `)\b|\b` + gearWord + `\b[^.?!]{0,30}\b(?:do i need|should i have|to (?:enter|run|do|clear))\b[^.?!]{0,20}\b(?:dungeons?|raids?|instances?|` + instanceNames + `)\b`

// gearWord is how a player names the gear level a dungeon asks for.
const gearWord = `(?:gear ?(?:score|level)|item ?levels?|ilvl|gs)`

const instanceNames = `ragefire chasm|rfc|wailing caverns|deadmines|shadowfang keep|sfk|blackfathom deeps|bfd|stockade|gnomeregan|gnomer|razorfen kraul|rfk|razorfen downs|rfd|scarlet monastery|uldaman|zul'?farrak|maraudon|mara|sunken temple|temple of atal'?hakkar|blackrock depths|brd|blackrock spire|lbrs|ubrs|brs|dire maul|scholomance|scholo|stratholme|strat|molten core|mc|onyxia'?s lair|onyxia|ony|blackwing lair|bwl|zul'?gurub|zg|ruins of ahn'?qiraj|aq20|ahn'?qiraj temple|temple of ahn'?qiraj|aq40|ahn'?qiraj|aq|naxxramas|naxx`

// instanceWord is a dungeon's or raid's name in a question: the dataset's instances rows hold its level range, entrance zone and group size, so it is no zone to level in.
var instanceWord = regexp.MustCompile(`(?i)\b(?:` + instanceNames + `)\b`)

// instanceHourAsk is a question about the limit on how many instances a character can enter in an hour, in the words other than "per hour": "too many dungeons this hour", "a fifth dungeon in an hour", "the instance cap".
const instanceHourAsk = `\b(?:enter|run|do|start|join|zone into|go into)\b[^.?!]{0,20}\banother (?:instances?|dungeons?)\b[^.?!]{0,40}\b(?:how long|until|wait\w*|soon|before)\b|\b(?:how long|until|wait\w*|soon|before)\b[^.?!]{0,40}\b(?:enter|run|do|start|join|go into)\b[^.?!]{0,20}\banother (?:instances?|dungeons?)\b|\btoo many (?:instances?|dungeons?|raids?)\b|\b(?:instances?|dungeons?|raids?|entr(?:y|ies))\b[^.?!]{0,40}\b(?:in|within|during|over|for|this|last|past|every|each|an|per|one|1|the same) (?:the )?(?:last |past )?(?:hour|hourly)\b|\b(?:in|within|this|last|past|an|one|1|the same) (?:the )?(?:last |past )?hour\b[^.?!]{0,40}\b(?:instances?|dungeons?|raids?)\b|` +
	`\b(?:hourly|per[- ]hour)\b[^.?!]{0,25}\b(?:instance|dungeon|entry|entries|limit|cap|lockout)\w*|\b(?:instance|dungeon) (?:entry |entries |enter |entrance )?(?:limit|cap|throttle)s?\b|\b(?:limit|cap|maximum|max)\b[^.?!]{0,20}\b(?:instances?|dungeons?) (?:entries|entered|per|an|each)\b`

var (
	bossWord = `\b(boss(?:es)?|encounters?|` + bossNames + `)\b`
	// encounterAsk is a question about a boss's abilities, phases, health or the way to beat it.
	encounterAsk = regexp.MustCompile(`(?i)` + bossWord + `.{0,80}\b(abilit(?:y|ies)|phases?|enrages?|mechanics?|strateg(?:y|ies)|tactics?|interrupt\w*|spells?|casts?|resist\w*|immune|immunit\w*|hit points|health|hp|stun\w*|fear\w*|debuffs?|adds)\b|\b(abilit(?:y|ies)|phases?|enrages?|mechanics?|strateg(?:y|ies)|tactics?|interrupt\w*|spells?|casts?|resist\w*|immune|hit points|health|hp)\b.{0,80}` + bossWord + `|\bhow (?:do|can|should|would|to)\b.{0,12}\b(?:beat|kill|defeat|handle|survive|fight|solo|tank|pull)\b.{0,50}` + bossWord)

	// lockoutAsk is a question about a raid's or dungeon's lockout, reset or the limit on entering instances.
	lockoutAsk = regexp.MustCompile(`(?i)\blockouts?\b|\block(?:ed)? out\b|\braid ids?\b|\bsaved (?:to|raids?|instances?|dungeons?)\b|\binstances?\b.{0,30}\b(?:per|an|each|every) hour\b|\b(?:per|an|each|every) hour\b.{0,30}\binstances?\b|\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b.{0,40}\bresets?\b|\bresets?\b.{0,40}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\b(?:once|twice|\d+ times|(?:two|three|four) times)\b[^.?!]{0,12}\b(?:a|per|each|every|in a) (?:week|days?|3 days|three days)\b[^.?!]{0,40}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b[^.?!]{0,40}\b(?:once|twice|\d+ times|(?:two|three|four) times)\b[^.?!]{0,12}\b(?:a|per|each|every|in a) (?:week|days?|3 days|three days)\b|\b(?:weekly|3[- ]day|three[- ]day|5[- ]day|five[- ]day|7[- ]day|seven[- ]day) (?:raids?|resets?|lockouts?|saves?)\b|\b(?:saves?|saved)\b[^.?!]{0,30}\b(?:expires?|expired|expiring|runs? out|ends?|resets?|lasts?|runs? for)\b|\b(?:expires?|expiry|expiration)\b[^.?!]{0,30}\b(?:saves?|saved|raid ids?|lockouts?)\b|\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b[^.?!]{0,40}\b(?:stay|stays|stayed|remain|remains|remained)\b[^.?!]{0,6}\b(?:locked|saved)\b|\bhow (?:long|many days)\b[^.?!]{0,30}\b(?:locked|saved)\b[^.?!]{0,20}\b(?:after|for)\b|\bhow often\b[^.?!]{0,30}\b(?:run|do|clear|raid|enter|farm)\b[^.?!]{0,30}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b[^.?!]{0,40}\bevery (?:\d+|three|five|seven) days?\b|\bevery (?:\d+|three|five|seven) days?\b[^.?!]{0,40}\b(?:raids?|instances?|dungeons?|` + instanceNames + `)\b|` + instanceHourAsk)

	// difficultyAsk is a question about a dungeon's or raid's difficulty or mode.
	difficultyAsk = regexp.MustCompile(`(?i)\bheroics?\b|\bmythics?\b|\bhard ?modes?\b|\bnormal (?:mode|difficulty)\b|\bdifficulty (?:levels?|settings?|ratings?)\b|\b(?:dungeons?|raids?|instances?|boss(?:es)?|` + instanceNames + `|` + bossNames + `)\b.{0,40}\b(?:difficult\w*|how hard|too hard|hard enough|how easy|easy enough)\b|\b(?:difficult\w*|how hard|too hard|hard enough|how easy|easy enough)\b.{0,40}\b(?:dungeons?|raids?|instances?|boss(?:es)?|` + instanceNames + `|` + bossNames + `)\b|` + gearLevelPat)

	// rolesAsk is a question about the tanks, healers or damage dealers a group needs, or about threat.
	rolesAsk = regexp.MustCompile(`(?i)\b(?:two|2|three|3|double|extra|second|another|more than one|just one|only one)\b[^.?!]{0,10}\b(?:tanks?|healers?)\b[^.?!]{0,50}\b(?:dungeons?|raids?|instances?|groups?|part(?:y|ies)|5-?man|five-?man|10-?man|ten-?man|runs?|` + instanceNames + `)\b|\b(?:how many|number of|ratio of|enough|composition|comp|setup)\b.{0,50}\b(?:tanks?|healers?|dps|damage dealers?)\b|\b(?:tanks?|healers?|dps|damage dealers?)\b.{0,50}\b(?:how many|number of|composition|ratio|enough)\b|\b(?:need|needs|needed|require\w*|bring)\b.{0,30}\b(?:tanks?|healers?|dps|damage dealers?)\b.{0,40}\b(?:dungeons?|raids?|instances?|groups?|part(?:y|ies)|` + instanceNames + `)\b|\b(?:group|party|raid) (?:composition|comp|setup|makeup|roles?)\b|\b(?:threat|aggro)\b.{0,40}\b(?:how much|numbers?|table|per second|tps|multipliers?|modifiers?|generat\w*|cap|limit|\d)|` + groupMakeupRE)
)

// rolesFact says the data holds no group composition, role flag or threat value.
const rolesFact = "Group roles and threat: the game data holds no tank, healer or damage count for any dungeon or raid (instances has a group size and a level range only), no role flag on a spec, and no threat, aggro or taunt value. Say so; give no group composition or threat figure from memory. The advisor's own tables hold which talent trees fit a tank, a healer or a damage dealer and which stats each role weighs; use those for a spec or role question."

// weatherAsk is a question about weather or the time of day in the game world.
var weatherAsk = regexp.MustCompile(`(?i)\b(weather|rain|raining|snowing|foggy|day[ /-]?(and )?night|night ?time|day ?time|sunrise|sunsets?|time of day|(at|during|in) the (night|day)|(only|spawns?|appears?|comes? out) (at|during) (night|day))\b`)

// zoneLevelAsk is a question about the level a zone is meant for; the zone is a "zone" word or a zone the advisor knows by name.
var (
	zoneLevelAsk = regexp.MustCompile(`(?i)\b(what|which)\b.{0,20}\blevels?\b|\blevel (range|bracket)s?\b|\b(recommended|suggested|suitable|appropriate) levels?\b|\blevels? (is|are) (the )?(zone|area)\b|\bhow (?:high|low)\b.{0,20}\blevels?\b|\b(?:minimum|maximum|lowest|highest) levels?\b|\b(?:levell?|lvl|lv)\.? ?\d{1,2}(?:\s?-\s?\d{1,2})? (?:zones?|areas?)\b|\b(?:levell?|lvl)\b.{0,30}\b(?:to|before) (?:enter|go to|go into|visit|travel to|get into)\b`)
	zoneWord     = regexp.MustCompile(`(?i)\b(zones?|areas?)\b`)
)

// zoneWhereAsk is a question about where to level, quest or grind at a level, in the words a player uses ("where should I level at level 25", "which zones are good for a level 18",
// "best zone for level 12 horde", "where should I go next, I'm level 35"): it asks for the zone bracket the data does not hold. A level with a profession ("where do I level my mining") is no zone question.
var zoneWhereAsk = regexp.MustCompile(`(?i)\b(?:where|which)\b[^.?!]{0,50}\b(?:levell?(?:ing)?|quest(?:ing)?|grind(?:ing)?|farm(?:ing)?|go|head|hunt(?:ing)?|adventur\w+|zones?|areas?|places?|spots?)\b[^.?!]{0,60}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b|\bwhat\b[^.?!]{0,30}\b(?:zones?|areas?|places?|spots?)\b[^.?!]{0,60}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b|\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b[^.?!]{0,50}\b(?:where|which|what)\b[^.?!]{0,30}\b(?:zones?|areas?|places?|spots?|go|grind\w*|level up|levell?ing)\b`)

// The looser ways a player asks where to level at a level: "where to level at 55", "best zone to level at 22", "I'm level 14, where do I quest?", "where should my level 33
// paladin quest?", "is Hillsbrad Foothills good for level 25?". A profession or skill word, or a question about finding something, is no zone question.
var (
	zoneLvl        = `(?:(?:levell?|lvl|lv)\.? ?\d{1,2}|(?:at|from|around|until|by) (?:levell?\.? ?)?\d{1,2})\b`
	zoneDoing      = `(?:levell?(?:ing)?(?: up)?|quest(?:ing)?|grind(?:ing)?|farm(?:ing)?|go|head|hunt(?:ing)?|adventur\w+|move|travel|be|stay|spend (?:my |our )?time)`
	zoneWhereLoose = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,50}\b` + zoneDoing + `\b[^.?!]{0,40}\b` + zoneLvl),
		regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,30}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b[^.?!]{0,30}\b` + zoneDoing + `\s*[?.!]?\s*$`),
		regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,30}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b[^.?!]{0,30}\b` + zoneDoing + `\b[^.?!]{0,10}\bfor (?:good |the best |fast |decent )?(?:xp|exp|experience|quests?|levels?)\b`),
		regexp.MustCompile(`(?i)\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b[^.?!]{0,10}\bwhere (?:to|next)\b`),
		regexp.MustCompile(`(?i)\b(?:best|good|great|top|ideal|right|next)\b[^.?!]{0,15}\b(?:zones?|areas?|places?|spots?)\b[^.?!]{0,40}\b` + zoneLvl),
		regexp.MustCompile(`(?i)\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b[^.?!]{0,30}\bwhere\b[^.?!]{0,20}\b(?:do|should|can) (?:i|we)\b[^.?!]{0,10}\b` + zoneDoing + `\b`),
		regexp.MustCompile(`(?i)\b(?:i'?m|i am|just hit|just reached|hit|reached)\b[^.?!]{0,10}\b\d{1,2}\b[^.?!]{0,20}\bwhere\b[^.?!]{0,20}\b(?:next|do i go|should i go|to go|to quest|to level)\b`),
		regexp.MustCompile(`(?i)\bshould (?:i|we) (?:go|head|move|travel|level|quest|grind|stay|continue)\b[^.?!]{0,40}\b` + zoneLvl),
		regexp.MustCompile(`(?i)\bwhere'?s? (?:the )?(?:good|best|great)\b[^.?!]{0,25}\b(?:xp|exp|experience|quests?|grinding)\b[^.?!]{0,25}\b` + zoneLvl),
		regexp.MustCompile(`(?i)\b(?:zones?|areas?)\b[^.?!]{0,40}\b(?:between|in the|from)\b[^.?!]{0,10}\b\d{1,2}(?:s\b|\b)`),
		regexp.MustCompile(`(?i)\b(?:zones?|areas?)\b[^.?!]{0,30}\b(?:at|for|by|around)\b[^.?!]{0,6}\b\d{2}\b`),
		regexp.MustCompile(`(?i)\b(?:levell?|lvl|lv)\.? ?\d{1,2} ?(?:to|-|–) ?\d{1,2}\b[^.?!]{0,15}\b(?:quests?|mobs?|zones?|areas?)\b`),
		regexp.MustCompile(`(?i)\b(?:hardest|toughest|highest|lowest|easiest)\b[^.?!]{0,15}\b(?:zones?|areas?)\b|\b(?:zones?|areas?)\b[^.?!]{0,15}\b(?:hardest|toughest|highest|lowest|easiest)\b`),
		// "I'm level 38, should I go to Tanaris or Feralas?" (the level first) and "best questing zone 45-50" (a range of levels, no "at").
		regexp.MustCompile(`(?i)\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b[^.?!]{0,30}\bshould (?:i|we) (?:go|head|move|travel|level|quest|grind|stay|continue)\b`),
		regexp.MustCompile(`(?i)\b(?:best|good|great|top|ideal)\b[^.?!]{0,25}\b(?:zones?|areas?)\b[^.?!]{0,15}\b\d{2}\s?(?:-|–|to)\s?\d{2}\b`),
	}
	// zoneFitAsk asks whether a zone suits a level; it needs a zone in the question.
	zoneFitAsk = regexp.MustCompile(`(?i)\b(?:can|will|could)\b[^.?!]{0,30}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b[^.?!]{0,20}\b(?:survive|handle|manage|cope|quest|level)\b[^.?!]{0,15}\b(?:in|at)\b|\b(?:is|are)\b[^.?!]{0,50}\b(?:good|ok|okay|fine|suitable|right|too (?:high|low|hard|easy)|worth)\b[^.?!]{0,25}\b(?:for|at)\b[^.?!]{0,25}\b(?:(?:levell?|lvl|lv)\.? ?\d{1,2}|(?:levell?ing|questing|grinding|farming)\b[^.?!]{0,6}\bat \d{1,2})\b|\b(?:is|are)\b[^.?!]{0,40}\b(?:for|meant for|made for|designed for|aimed at)\b[^.?!]{0,8}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b|\b(?:is|are)\b[^.?!]{0,50}\bworth\b[^.?!]{0,15}\b(?:at|for)\b[^.?!]{0,6}\b\d{2}\b`)
	// zoneAfterAsk asks which zone follows the one the player is leaving ("which zone comes after Elwynn Forest", "where do I go after Durotar"); it needs a zone in the question.
	// It also reads the hand-off asked the other way round ("I'm done with Hillsbrad Foothills, where next?", "after Redridge, which zone next?", "which zone follows Stonetalon Mountains?",
	// "is it time to leave the Barrens at level 25?", "when should I start Silithus?").
	zoneAfterAsk = regexp.MustCompile(`(?i)\b(?:where|which|what)\b[^.?!]{0,50}\b(?:after|following|past|beyond|done with|finished with|outgrow\w*|leaving)\b|\bnext (?:zones?|areas?)\b|\bwhen\b[^.?!]{0,30}\b(?:leave|move on|outgrow\w*|move from|stop questing in)\b|` +
		`\b(?:after|following|done with|finished with|through with|done|finished)\b[^.?!]{0,50}\b(?:where|which|what)\b[^.?!]{0,30}\bnext\b|\b(?:zones?|areas?)\b[^.?!]{0,20}\b(?:follows?|comes? next)\b|\bhand-?offs?\b|` +
		`\b(?:time|ready) to (?:leave|move on|move to|go to|head to|outgrow)\b|\bwhen should (?:an? |the |my )?(?:\w+ ){0,3}(?:players?|characters?|alts?)\b[^.?!]{0,20}\b(?:go|head|move|travel) (?:to|on to|over to|into)\b|\bshould (?:i|we) (?:leave|move on|outgrow)\b|\bwhen\b[^.?!]{0,20}\b(?:should|do|can) (?:i|we)\b[^.?!]{0,10}\b(?:start|begin)\b`)
	// zoneMobsAsk asks where creatures of a level are, which a zone's level answers.
	zoneMobsAsk = regexp.MustCompile(`(?i)\b(?:where|which|what)\b[^.?!]{0,30}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\s+(?:mobs?|monsters?|creatures?|enemies)\b`)
	// zonesForLevel is "leveling zones for level 55-60": a zone word, then a level.
	zonesForLevel = regexp.MustCompile(`(?i)\b(?:zones?|areas?)\b[^.?!]{0,10}\b(?:for|at)\b[^.?!]{0,10}\b(?:levell?s?|lvl|lv)\.? ?\d{1,2}\b`)
	// zoneDifficultyAsk asks how hard a zone is, or whether it is one of the high or low level zones; it needs a zone in the question.
	zoneDifficultyAsk = regexp.MustCompile(`(?i)\bhow (?:hard|difficult|dangerous|tough|easy)\b[^.?!]{0,40}\b(?:levell?|lvl|lv)\.? ?\d{1,2}\b|\b(?:high|low|mid|top|end ?game)[- ]?(?:level)? (?:zones?|areas?)\b`)
	zoneNot           = regexp.MustCompile(`(?i)\b(?:skill|mining|herbalism|herbs?|skinning|fishing|cooking|first aid|alchemy|blacksmithing|engineering|enchanting|leatherworking|tailoring|lockpicking|riding|professions?|find|get|buy|learn|train|pick up|obtain|loot|drops?|items?|gear|spells?)\b`)
)

// zoneWhereLooseAsk is true for the looser "where to level at a level" phrasings above.
func zoneWhereLooseAsk(text string) bool {
	if zoneNot.MatchString(text) {
		return false
	}
	for _, re := range zoneWhereLoose {
		if re.MatchString(text) {
			return true
		}
	}
	return zoneDifficultyAsk.MatchString(text) && learn.ZoneIn(text) || zonesForLevel.MatchString(text) || zoneMobsAsk.MatchString(text) || zoneAfterAsk.MatchString(text) && learn.ZoneIn(text) || zoneFitAsk.MatchString(text) && (zoneWord.MatchString(text) || learn.ZoneIn(text))
}

// startAreaAsk is a question about where a race or class begins the game: "where do night elves start", "what is the starting zone for Tauren", "which race starts in Dun Morogh". A quest, a
// chain or an attunement that starts is no start area (startNotArea).
var (
	raceWord      = `(?:orcs?|trolls?|tauren|undead|forsaken|humans?|dwarf|dwarves|dwarven|gnomes?|night ?elf|night ?elves|blood ?elf|blood ?elves|draenei|races?|characters?)`
	startAreaName = `(?:northshire(?: valley| abbey)?|coldridge(?: valley)?|shadowglen|camp narache|valley of trials|deathknell|echo isles|sunstrider isle|ammen vale)`
	startAreaAsk  = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(?:starting|beginning|beginner|newbie|noob|starter|first)[ -](?:zones?|areas?|villages?|valleys?|camps?|towns?|islands?|locations?)\b`),
		regexp.MustCompile(`(?i)\b(?:where|which|what)\b[^.?!]{0,25}\b(?:start|begin)\w*\b[^.?!]{0,25}\b(?:as|for|with)\b[^.?!]{0,15}\b` + raceWord + `\b`),
		regexp.MustCompile(`(?i)\b(?:where|which|what)\b[^.?!]{0,40}\b` + raceWord + `\b[^.?!]{0,30}\b(?:starts?|started|starting|begins?|spawns?)\b`),
		regexp.MustCompile(`(?i)\b(?:start\w*|begin\w*|first)\b[^.?!]{0,40}\b` + startAreaName + `\b|\b` + startAreaName + `\b[^.?!]{0,30}\b(?:start\w*|begin\w*)\b`),
	}
	startNotArea = regexp.MustCompile(`(?i)\b(?:quests?|chains?|questlines?|attunements?|events?|faire|raids?|dungeons?|instances?|battlegrounds?|matches?|fights?|wars?|combat|auctions?|alchemy|cooking|fishing|professions?|first aid)\b`)
)

// startAreaFact says the data holds no race, class or starting-area row.
const startAreaFact = "Starting areas: the game data holds no race or class table and no starting zone, starting area or starting town for any race or class, no list of which races begin where and no first quest of a start. " +
	"What it does hold is the quests players saw (quests_observed: title, level, side and the heading they were seen under), the name and continent of a zone (ui_maps) and the profession trainers a zone has. " +
	"Say so; name no race's starting zone, starting area or first quest from memory; only a guide page that was read may."

// startHubAsk is a question about the first quest hub or the first quest of a race's start: it names a quest, which startNotArea otherwise keeps out.
var startHubAsk = regexp.MustCompile(`(?i)\b(?:first|starting|beginning|starter|newbie) (?:quest )?hubs?\b|\bquest hubs?\b[^.?!]{0,30}\b(?:for|of|in|after)\b[^.?!]{0,20}\b(?:` + raceWord + `|` + startAreaName + `)\b|\b(?:first|starting|beginning) quests?\b[^.?!]{0,30}\b(?:as|for|of|in|at)\b[^.?!]{0,20}\b(?:` + raceWord + `|` + startAreaName + `)\b|\b(?:first|starting|beginning|opening) quests?\b[^.?!]{0,25}\b` + raceWord + `\b|\bquests?\b[^.?!]{0,25}\b(?:first|start|begin)\b[^.?!]{0,15}\b(?:as|for|with)\b[^.?!]{0,10}\b` + raceWord + `\b`)

// startAreaQuestion is a question about where a race or class starts.
func startAreaQuestion(text string) bool {
	if startHubAsk.MatchString(text) {
		return true
	}
	if startNotArea.MatchString(text) {
		return false
	}
	for _, re := range startAreaAsk {
		if re.MatchString(text) {
			return true
		}
	}
	for _, re := range startAreaMore {
		if re.MatchString(text) {
			return true
		}
	}
	return false
}

// zoneTerritoryAsk is a question about which side holds a zone or whether it is hostile or contested ("is Ashenvale contested", "Horde territory", "guards attack me").
var zoneTerritoryAsk = regexp.MustCompile(`(?i)\b(?:contested|hostile|enemy|neutral)\b[^.?!]{0,30}\b(?:zones?|areas?|territor\w+|lands?|towns?|villages?|cit(?:y|ies)|guards?)\b|\b(?:towns?|villages?|cit(?:y|ies)|outposts?)\b[^.?!]{0,30}\b(?:contested|hostile|enemy|neutral)\b|\b(?:zones?|areas?|territor\w+|lands?)\b[^.?!]{0,30}\b(?:contested|hostile|enemy)\b|\b(?:horde|alliance|enemy|contested|hostile)[- ](?:controlled|held|owned|territor\w+)|\b(?:horde|alliance)(?:'s)? (?:zones?|areas?|lands?)\b|\bterritor(?:y|ies)\b|\bguards?\b[^.?!]{0,30}\b(?:attack\w*|kill\w*|hostile|aggro\w*)\b|\b(?:attack\w*|kill\w*)\b[^.?!]{0,20}\bby\b[^.?!]{0,15}\bguards?\b`)

// territoryTown is a town or camp a player asks the side of: the neutral goblin towns and the contested outposts, none of them a zone of the advisor's zone list.
var territoryTown = regexp.MustCompile(`(?i)\b(?:booty bay|gadgetzan|everlook|ratchet|light'?s hope chapel|tarren mill|southshore|astranaar|splintertree post|zoram'?gar|refuge pointe|hammerfall|menethil harbou?r|revantusk village|aerie peak|lakeshire|darkshire|sentinel hill|crossroads|camp taurajo|nesingwary'?s|marshal'?s refuge)\b`)

// zoneSideAsk is a question that names a zone and asks whether it is hostile, contested or one side's, or whether the character's side may quest there.
var zoneSideAsk = regexp.MustCompile(`(?i)\b(?:contested|hostile|enemy|attacked|ganked|neutral)\b|\b(?:who|(?:which|what) (?:faction|side))\b[^.?!]{0,20}\b(?:controls?|owns?|holds?|rules?|runs?|is)\b|\b(?:does|do|is|are)\b[^.?!]{0,15}\b(?:horde|alliance)\b[^.?!]{0,15}\b(?:own|owns|hold|holds|control|controls|rule|rules|guards?)\b|\b(?:are there|is there|do|does)\b[^.?!]{0,15}\b(?:horde|alliance)\b[^.?!]{0,12}\bguards?\b|\bsafe (?:towns?|cit(?:y|ies)|villages?|outposts?)\b|\b(?:horde|alliance)(?:'s)? (?:zone|area|land|town|side|territory)\b|\b(?:is|are)\b[^.?!]{0,40}\b(?:an? )?(?:horde|alliance)\b[^.?!]{0,10}\b(?:zone|area|land|town)\b|\b(?:can|may|should|am i allowed)\b[^.?!]{0,30}\b(?:quest|go|enter|visit|travel|run|level)\w*\b[^.?!]{0,40}\bas (?:an? )?(?:horde|alliance)\b|\bwhose (?:zone|territory|land)\b|\b(?:alliance|horde)\b[^.?!]{0,15}\b(?:or|vs\.?|versus)\b[^.?!]{0,10}\b(?:alliance|horde)\b|\b(?:can|may|could|should|do|does|will)\b[^.?!]{0,10}\b(?:an? |the )?(?:horde|alliance)\b[^.?!]{0,25}\b(?:quest|go|enter|visit|travel|run|level|farm|grind|fly)\w*\b|\b(?:safe|dangerous|allowed|welcome|friendly)\b[^.?!]{0,20}\b(?:for|to) (?:an? |the )?(?:horde|alliance)\b`)

const zoneTerritoryFact = "Zone territory: the game data holds no controlling faction, contested or hostile flag for a zone, and no town or guard hostility by side (ui_maps has no faction column; a trainer has no faction). " +
	"What it holds is the faction of the quests players saw in a zone (quests_observed), which says what quests a side is offered there and not who holds it. Say so; do not call a zone Horde, Alliance, contested, safe or hostile from memory."

const zoneLevelFact = "Zone levels: the game data holds no level range, bracket or recommended level for a zone (ui_maps has no level column). Say so; give no zone range from memory. What it does hold is each creature's level and zone (npcs) and each quest's level, which the farm and quest tools report."

// valleyOfHonor is Orgrimmar's district: a question about it is no question about honor.
var valleyOfHonor = regexp.MustCompile(`(?i)\bvalley of honou?r\b`)

// mailWord is the word mail in any case.
var mailWord = regexp.MustCompile(`(?i)mail`)

// mailArmor is the armor type: a question about mail armor is no question about the post.
var mailArmor = regexp.MustCompile(`(?i)\bmail (armou?r|gear|helms?|chest|pieces?|wearers?|proficiency|items?|boots|gloves|legs|shoulders|bracers|belts?)\b|\b(wear|wearing|wears|equip) mail\b|\bmail (and|or) (plate|leather|cloth)\b|\b(plate|leather|cloth|chain)(,)? (and|or) mail\b|\bmail at level\b|\bmail (?:cinch|vambraces|grips|walkers|wristguards|hauberk|girdle|armguards|spaulders|legguards|headpiece|sabatons|gauntlets|pauldrons|greaves|coif|footguards|bracers)\b`)

// rockscaleCod is the fish: its name is no cash on delivery ("COD") question, which the mail line is about.
var rockscaleCod = regexp.MustCompile(`(?i)\brockscale cod\b`)

// professionCraftNames are the First Aid and Cooking items, and the tools a profession makes, that a player asks the reagents of: a bandage's, a dish's or a rod's materials are the recipe rows', no class spell reagent.
var professionCraftNames = regexp.MustCompile(`(?i)\b(?:bandages?|anti-?venoms?|tourniquets?|first aid|cooking|recipes?|poisons?|mooncloth|transmut\w*|smelt\w*|elixirs?|potions?|flasks?|schematics?|patterns?|formulas?|plans?|crafts?|crafting|alchemy|alchemists?|blacksmith\w*|tailor\w*|leatherwork\w*|engineer\w*|enchanting|bolts? of \w+|armou?r kits?|rods?|spanners?|mining picks?|skinning knives|blacksmith hammers?|fishing poles?)\b`)

// clothBag is a bag the tailor makes, named by its cloth; clothBagCraftAsk is a question about what such a bag is made of or from, which is the recipe's materials and no bag size question.
var (
	clothBag         = regexp.MustCompile(`(?i)\b(?:linen|woolen|silk|mageweave|runecloth|netherweave) bags?\b`)
	clothBagCraftAsk = regexp.MustCompile(`(?i)\b(?:reagents?|ingredients?|materials?|mats|components?|thread|bolts?|cloth)\b|\b(?:made|crafted|created|sewn)\s+(?:of|from|out of|with)\b|\bhow (?:many|much)\b.{0,40}\b(?:for|to (?:make|craft))\b|\b(?:what|which)\b.{0,30}\b(?:needs?|takes?|requires?)\b`)
)

// rainOfFire is the warlock spell: a question about it is no question about weather.
var rainOfFire = regexp.MustCompile(`(?i)\brain of fire\b`)

// potionAsk is a question about a potion, elixir or flask's cooldown, duration, category (battle or guardian) or how it combines with others.
var potionAsk = regexp.MustCompile(`(?i)\b(?:battle|guardian) (?:elixirs?|flasks?)\b|\b(?:flasks?|elixirs?|potions?)\s+or\s+(?:an?\s+)?(?:flasks?|elixirs?|potions?)\b|\b(?:potions?|elixirs?|flasks?|(?:sharpening|weight) ?stones?|(?:wizard|mana|shadow|frost|blessed|brilliant|lesser|minor|holy) oils?|scrolls?|zanza|juju\w*)\b.{0,60}\b(?:cooldowns?|cool down|shares?|shared|sharing|durations?|last|lasts|lasting|how long|replace\w*|overwrit\w*|together|same time|at once|both|categor\w*|in combat|again|ready|wait\w*|right after|straight after|immediately after|back to back|in a row|one after another|timers?|after (?:death|dying)|after (?:i |you )?(?:die|dies|dying|death)|(?:if|when) (?:i |you )?(?:die|dies|log(?:ging)? out)|log(?:ging)? ?out|logout|persist\w*|survive\w*|expire\w*|active|at a time)\b|\b(?:cooldowns?|cool down|durations?|replace\w*|overwrit\w*|how long)\b.{0,60}\b(?:potions?|elixirs?|flasks?|(?:sharpening|weight) ?stones?|(?:wizard|mana|shadow|frost|blessed|brilliant|lesser|minor|holy) oils?|scrolls?|zanza|juju\w*)\b|\bhow many\b.{0,20}\b(?:potions?|elixirs?|flasks?)\b.{0,40}\b(?:fights?|encounters?|combats?|battles?|pulls?)\b|\b(?:drink|use|take|chug)\w*\b.{0,20}\b(?:two|2|another|more than one|multiple|several)\b.{0,20}\b(?:potions?|elixirs?|flasks?|(?:sharpening|weight) ?stones?|(?:wizard|mana|shadow|frost|blessed|brilliant|lesser|minor|holy) oils?|scrolls?|zanza|juju\w*)\b`)

// foodBuffStack is a question whether a food's buff, Well Fed, stacks, replaces another or lasts: the cooking line's, no size of an item stack.
var foodBuffStack = regexp.MustCompile(`(?i)\bwell fed\b|\b(?:food|dish(?:es)?|meals?)\b[^.?!]{0,30}\b(?:buffs?|effects?|replace\w*|overwrit\w*)\b`)

// stackSizeWords is a question of the size of a stack of items, which a food-buff question may also carry.
var stackSizeWords = regexp.MustCompile(`(?i)\bstack size\b|\b(?:in|per|to) (?:one|a|each|every|the) (?:bag )?(?:slot|stack)\b|\bhow many\b[^.?!]{0,30}\b(?:fit|carry|hold)\b`)

// potionStack is a potion, elixir or flask "stacking" with another: a buff rule, not the size of a stack of items.
var potionStack = regexp.MustCompile(`(?i)\bstack\w*\b.{0,30}\b(?:with|together|alongside|on top of)\b.{0,40}\b(?:potions?|elixirs?|flasks?|battle|guardian)\b|\b(?:potions?|elixirs?|flasks?)\b.{0,40}\bstack\w*\b.{0,30}\b(?:with|together|alongside|on top of|each other|another|other)\b|\b(?:battle|guardian) (?:elixirs?|flasks?)\b.{0,30}\bstack\w*|\bstack\w*\b.{0,30}\b(?:battle|guardian)\b|\b(?:(?:sharpening|weight) ?stones?|(?:wizard|mana|shadow|frost|blessed|brilliant|lesser|minor|holy) oils?|scrolls?|zanza|juju\w*)\b.{0,40}\bstack\w*\b.{0,20}\bwith\b`)

// detectInvisibilityElixir is the alchemy elixir whose name holds the words of a demon's ability ("Lesser Invisibility"): no question of a warlock's minions.
var detectInvisibilityElixir = regexp.MustCompile(`(?i)\b(?:elixirs? of )?detect (?:lesser )?invisibility(?: (?:elixirs?|potions?))?`)

// LimitFacts says what the game data does not hold about bags, banks, stacks, unique items, mail, the Auction House, gold making and gold fees, the trade window,
// holiday events, weather and time of day, quest XP rewards, elite and group quests, a quest's minimum level, escort and timed quests, quests that start from an item, race, class and faction limits on quests, zone levels, a hunter's pet diet, abilities and taming, boss abilities, raid lockouts, dungeon difficulty, group roles and threat, battlegrounds, honor ranks and honor mechanics, PvP rank pieces and insignia, world bosses, travel times, race and class combinations and faction access, content phases, releases and expansion cutoffs, riding and mounts, class trainer prices, racial traits, capital city services, faction leaders, class reagents, soul shards, totems and summoning rituals, bandage and anti-venom effects, lockpicking, cooking fires and food effects and macros, for a question that asks about one. "" for any other question.
func LimitFacts(text string) string {
	worldBuff := worldBuffAsked(text)
	text = warchiefBlessing.ReplaceAllString(text, " world-buff ") // a world buff is no paladin blessing and no faction leader
	text = mailArmor.ReplaceAllStringFunc(rainOfFire.ReplaceAllString(valleyOfHonor.ReplaceAllString(rockscaleCod.ReplaceAllString(text, " rockscale-fish "), " "), " "), func(m string) string { return mailWord.ReplaceAllString(m, "chainarmor") })
	text = itemInBrackets.ReplaceAllStringFunc(text, func(m string) string { return mailWord.ReplaceAllString(m, "chainarmor") }) // [Legionnaire's Mail Cinch] names the armor, no post
	text = wyvernSting.ReplaceAllString(heroicAbility.ReplaceAllString(text, " "), " ")
	text = detectInvisibilityElixir.ReplaceAllString(text, " detect-invisibility-elixir ") // the elixir is named for the potion effect, no demon ability of the warlock's minions
	text = portalGroupCity.ReplaceAllString(text, " ")                                     // a mage's portal for the group is no dungeon door and no zone's level
	if clothBagCraftAsk.MatchString(text) {
		text = clothBag.ReplaceAllString(text, " ") // the thread of a Runecloth Bag is the recipe rows', no bag size question
	}
	var out []string
	for _, tp := range limitTopics {
		q := gnomishGoblinDevice.ReplaceAllString(text, " ") // an item named Goblin or Gnomish is no branch of Engineering, and cutting it keeps the specialization cut below from taking the words beside it
		if tp.about != specChoiceAsk && specChoiceAsk.MatchString(q) {
			q = engineeringSpec.ReplaceAllString(specChoiceAsk.ReplaceAllString(q, " "), " ") // a branch named is no racial, weapon or armor question
		}
		if tp.about != potionAsk {
			q = potionStack.ReplaceAllString(q, " ")
		}
		if strings.HasPrefix(tp.fact, "Capital city services:") {
			q = darkPortalWords.ReplaceAllString(q, " ") // the Dark Portal is no capital's portal row: the transport list names it
		}
		if tp.about == bossOrderAsk && wingClip.MatchString(text) {
			continue // a hunter's Wing Clip is a spell, no wing of a dungeon
		}
		if tp.about == capitalAsk && capitalNot.MatchString(text) {
			continue // a capital's trainers, banks or inn, and the way to one, are other lines' questions
		}
		if tp.about == languageAsk && languageNot.MatchString(text) {
			continue // the client's language, a translation or a programming language is no language of the game
		}
		if tp.about == arenaAsk && arenaNot.MatchString(text) {
			continue // the Gurubashi Arena, the arena of Blackrock Spire and the Ring of Blood are places and fights of the open world and its dungeons, no PvP arena
		}
		if tp.about == itemLevelAsk && itemInBrackets.MatchString(text) {
			continue // a linked item's levels are on its tooltip line, which the item tooltip lines give
		}
		if tp.about == petAsk {
			if petCompanion.MatchString(text) {
				continue
			}
			q = petSpells.ReplaceAllString(q, " ")
		}
		if tp.about == reagentAsk && professionCraftNames.MatchString(text) && !classReagentSubject.MatchString(text) {
			continue // the reagents of a bandage or a dish are the recipe rows', not a class spell's
		}
		if tp.about == poisonAsk && poisonNotRogue.MatchString(text) {
			continue
		}
		if tp.about == weaponChoiceAsk && !weaponChoiceFor(text) {
			continue // any other question that names a weapon is the weapon skill facts' or another line's
		}
		if tp.about == itemStartAsk && questMinLevelAsk.MatchString(text) && !itemStartWord.MatchString(text) {
			continue // "at what level can I start the quest" asks the level a quest is taken at, no item that begins one
		}
		if tp.about == rareAsk {
			q = rareNotCreature.ReplaceAllString(q, " ")
		}
		if (tp.about == trackingAsk || tp.about == moveSpeedAsk) && levelAsk.MatchString(text) {
			continue // the level a tracking or speed spell is learned at is the spell level line's
		}
		if tp.about == setBonusAsk && talentTierAsk.MatchString(text) {
			continue // a talent tree's tier is no item set's tier
		}
		if (tp.about == stackSizeAsk || tp.about == raceClassAccessAsk || strings.HasPrefix(tp.fact, "Faction leaders:")) && effectGuideAsk(text) {
			continue // a buff's stacks, who can dispel an effect, or how long Warchief's Blessing lasts are the spell effect lines' questions, no item stack, race and class pairing or faction leader
		}
		if tp.about == combatRatingAsk && !combatRatingAsk.MatchString(combatRatingNot.ReplaceAllString(text, " ")) {
			continue // a talent named for resilience is a talent, no rating
		}
		if tp.about == mitigationAsk && !mitigationAsked(text) {
			continue // an armor type, a kit, a gear question for crit or a resistance is no mitigation question
		}
		if tp.about == raceClassAccessAsk && classGearAsk.MatchString(text) && !raceNameWord.MatchString(text) {
			continue // which classes can wear plate, use a shield or dual wield is the weapon and armor rules', no race and class pairing
		}
		if tp.about == raceClassAccessAsk && itemInBrackets.MatchString(text) && !raceNameWord.MatchString(text) {
			continue // which classes can use a linked [item] is the item's own class limit, no race and class pairing
		}
		if tp.about == raceClassAccessAsk && mitigationAsked(text) {
			continue // which classes can block, parry or dodge is the mitigation line's, no race and class pairing
		}
		if (tp.about == stackSizeAsk || tp.about == combatRatingAsk) && resistGuideAsk(text) && (tp.about == stackSizeAsk || resistRuleAsked(text)) {
			continue // to stack a resistance or what it does to a spell hit is the resistance lines' question, no item stack or rating
		}
		if tp.about == stackSizeAsk && foodBuffStack.MatchString(text) && !stackSizeWords.MatchString(text) {
			continue // whether two foods' Well Fed buffs stack is the food effect line's question, no item stack
		}
		if tp.about == stackSizeAsk && restedAsk.MatchString(text) {
			continue // whether rested XP stacks with a group bonus is the rested XP line's, no item stack
		}
		if tp.about == stackSizeAsk && setBonusAsk.MatchString(text) {
			continue // whether two sets' bonuses stack is the item set line's, no item stack size
		}
		if tp.about == stackSizeAsk && (combatRatingAsk.MatchString(text) || statStackAsk.MatchString(text) || statStackWhat.MatchString(text)) {
			continue // to stack hit, crit, Agility or Spirit is a stat question, no item stack
		}
		if tp.about == stackSizeAsk && (poisonAsk.MatchString(text) || trinketUseAsk.MatchString(text) || trackingAsk.MatchString(text) || moveSpeedAsk.MatchString(text) || totemStackAsk.MatchString(text)) {
			continue // poisons, a totem's or a speed effect's stacking are those lines' questions, no item stack
		}
		if tp.about == stackSizeAsk && stanceRuleAsk.MatchString(text) {
			continue // an aura's or a blessing's stacking is the stance line's, no item stack
		}
		if tp.about == stackSizeAsk && auctionAsk.MatchString(text) && !stackWord.MatchString(text) {
			continue // how many auctions a seller may hold is the Auction House line's, no stack
		}
		if tp.about == goldMaking && (tradeWindowAsk.MatchString(tradeNotWindow.ReplaceAllString(text, " ")) || mailAsk.MatchString(text)) {
			continue // the most gold a trade or a mail takes is that line's, no way to make gold
		}
		if tp.fact == bankRulesFact && bankSlotWords.MatchString(text) && !bankGoldRE.MatchString(text) {
			continue // what a bank slot costs or how many there are is the bag and bank size line's, no bank rule
		}
		if tp.about == stackSizeAsk && mailCapacityAsk.MatchString(text) {
			continue // how many mails a mailbox holds is the mail line's
		}
		if (tp.about == stackSizeAsk || tp.about == lockoutAsk) && craftCooldownAsk.MatchString(text) && !instanceWord.MatchString(text) {
			continue // a transmute's lockout or stacked cooldowns are the crafting cooldown line's, no raid lockout or item stack
		}
		if tp.about == bestInSlotAsk && bestInSlotNot.MatchString(text) && !bestInSlotNamed.MatchString(text) {
			continue // the best enchant, gem, bag or consumable is those lines' question
		}
		if tp.about != guildRulesAsk && tp.about != tradeWindowAsk && tp.about != goldFees {
			q = guildBankWords.ReplaceAllString(q, " ") // the guild bank is the gold line's and the guild line's, whatever the other lines match beside it
		}
		if tp.about == tradeWindowAsk {
			q = tradeNotWindow.ReplaceAllString(q, " ")
		}
		if tp.about == stackSizeAsk && groupSizeAsk.MatchString(text) {
			continue // how many players a party or raid takes is the group size line's, no stack
		}
		if tp.about == equipSlotAsk && bestInSlotAsk.MatchString(text) {
			continue // the best piece for a slot is the best-in-slot line's question, no question where a piece goes
		}
		if tp.about == mountUseAsk && mountUseNot.MatchString(text) {
			continue // a mount's price, its training or a boat ride is no question where a mount works
		}
		if tp.about == dungeonKeyAsk && metalSkeletonKey.MatchString(text) {
			continue // a blacksmith's silver, golden, truesilver or arcanite skeleton key opens a lockbox: the lockpicking line's, no dungeon's key
		}
		if tp.about == lootRuleAsk && guildRulesAsk.MatchString(text) {
			continue // a guild charter's signatures are no roll
		}
		if tp.fact == bagSizeFact && bankGoldRE.MatchString(text) {
			continue // whether the bank holds gold is the bank rules' question, not its slots
		}
		if tp.about == stackSizeAsk && buybackWords.MatchString(text) {
			continue // how many items a vendor buys back is the vendor line's
		}
		if tp.about == cookingAsk && statRegenAsk.MatchString(statSpiritNot.ReplaceAllString(text, " ")) && !consumableWord.MatchString(text) {
			continue // how much mana Spirit gives back is the mana regeneration line's, no dish's restore
		}
		if tp.about == restedAsk && heirloomAsk.MatchString(text) {
			continue // the bonus experience of an heirloom is the heirloom line's, no rested XP question
		}
		if tp.about == restedAsk && xpAsked(text) {
			continue // a creature's level above the character's ("bonus XP") is the gray level and kill XP line's, no rested XP question
		}
		if tp.about == xpLevelAsk && xpLevelNot.MatchString(text) {
			continue // rested XP, a quest's XP and the like have their own lines
		}
		if tp.about == xpLevelAsk && exploreXPAsk.MatchString(text) {
			continue // the XP of discovering an area is the exploration line's, which says the same of the discovery
		}
		if tp.about == raceClassAccessAsk && classRoleAsk.MatchString(text) && !raceWordRE.MatchString(text) {
			continue // which classes can tank or heal is the class roles line's, no race and class pairing
		}
		if tp.about == raceClassAccessAsk && deathQuestion(text) {
			continue // which classes can resurrect is the death line's and the spells', no race and class pairing
		}
		if tp.about == vendorRulesAsk && rareAsk.MatchString(text) && !vendorWord.MatchString(text) {
			continue // "how much does a rare elite drop" asks about a creature's drop, not what a vendor pays for a rare-quality item
		}
		if tp.about == rareAsk && vendorStockRE.MatchString(text) && !rareWord.MatchString(text) {
			continue // a vendor's items coming back or respawning is the vendor line's, no creature's respawn
		}
		if tp.about == rareAsk && (deathQuestion(text) || worldBossAsk.MatchString(text)) {
			continue // a ghost's respawn at a graveyard and a world boss's spawn have their own lines
		}
		if tp.about == repairAsk && (goldFees.MatchString(text) || deathQuestion(text) || repairBotAsk.MatchString(text)) {
			continue // what a repair costs is the gold line's and the durability lost by dying is the death line's
		}
		if tp.about == classPriceAsk && classPriceNot.MatchString(text) && !classPriceBase.MatchString(text) {
			continue // a profession rank, a recipe, a weapon skill, riding or a talent respec is priced by its own line or row, no class spell
		}
		if tp.about == goldTargetAsk && trainMoney.MatchString(text) { // what training costs the player is answered by the money check of the spells due, not a gold target
			continue
		}
		if tp.about.MatchString(q) || tp.about == potionAsk && potionStack.MatchString(text) {
			out = append(out, tp.fact)
		}
	}
	if !slices.Contains(out, dungeonKeyFact) && (entryRequirementAsk.MatchString(text) || entryRequirementMore.MatchString(text) || entryQuestAsk.MatchString(text)) && !entryNotRequirement.MatchString(text) {
		out = append(out, dungeonKeyFact) // what it takes to get into a named dungeon or raid, asked with no key or attunement word
	}
	if tierTokenAsked(text) {
		out = append(out, tierTokenFact) // which boss drops a tier set token, who takes it in and what it becomes
	}
	out = append(out, questLimitFacts(text)...)
	if phaseAsk(text) {
		out = append(out, phaseFact)
	}
	if enchantGemAsk(text) {
		out = append(out, enchantGemFact)
	}
	if engravingRuneAsk.MatchString(mageRuneAsk.ReplaceAllString(text, " ")) {
		out = append(out, engravingRuneFact)
	}
	if !deathQuestion(text) && zoneLevelQuestion(instanceWord.ReplaceAllString(portalSpellCity.ReplaceAllString(text, " "), " ")) { // where a ghost wakes is the death line's, no zone's level // a dungeon named is no zone: its level range is in instances
		out = append(out, zoneLevelFact)
	}
	out = append(out, talentRuleFacts(text)...)
	out = append(out, profGoldFacts(text)...)
	if zoneOrderQuestion(text) && !deathQuestion(text) {
		out = append(out, zoneOrderFact)
	}
	if worldBuff {
		out = append(out, worldBuffFact)
	}
	if deathQuestion(text) && !corpseLootAsk.MatchString(text) && !(worldBuff && !worldBuffCorpseAsk.MatchString(text)) { // how long a corpse can be looted is the tagging and loot rights line's, no death rule; a world buff's death rule is the world buff line's
		out = append(out, deathFact)
	}
	if zoneSideAsk.MatchString(text) && (learn.ZoneIn(text) || territoryTown.MatchString(text)) && !zoneTerritoryAsk.MatchString(text) {
		out = append(out, zoneTerritoryFact)
	}
	if startAreaQuestion(text) {
		out = append(out, startAreaFact)
	}
	if classMountAsk.MatchString(text) && !slices.Contains(out, classQuestFact) {
		out = append(out, classQuestFact) // the Felsteed, the Dreadsteed, the Warhorse and the Charger are class quest rewards, asked with no word of a quest
	}
	if ridingMoreAsk(text) && !slices.Contains(out, ridingFact) {
		out = append(out, ridingFact)
	}
	return strings.Join(worldMechanicFacts(text, out), "\n")
}

// rareAsk is a question about a rare spawn or a named elite: where it stands or how to find it, its level and strength, whether a group is needed, its faction, whether a creature is a rare or
// an elite, what makes it spawn and when it respawns. rareNotCreature is cut from the question first: a rare item, a rare herb, an elite quest or elite gear is no creature.
var rareAsk = regexp.MustCompile(`(?i)\b(?:rare|named|world) (?:spawns?|elites?|mobs?|creatures?|npcs?|monsters?)\b|\brare elites?\b|\belites? (?:mobs?|creatures?|npcs?|monsters?)\b|\b(?:respawns?|respawning|spawn(?:s|ed|ing)?|placeholders?)\b|\b(?:where|which zone|what zone|what level|which faction|what faction)\b.{0,40}\b(?:rare|elite)s?\b.{0,30}\b(?:spawns?|stands?|is|are|lives?|found|level|faction)\b|\b(?:a|an) (?:rare|elite)\s*[?.!]?\s*$|\b(?:where|what zone|which zone|what area|which area|find|locate|location|camp|farm)\w*\b.{0,60}\b(?:rares?|elites?)\b|\b(?:rares?|elites?)\b.{0,50}\b(?:located|location|found|stands?|lives?|roams?|patrols?|levels?|strong|tough|hard|difficult|dangerous|solo\w*|groups?|part(?:y|ies)|always up|up all the time|camp\w*|how many (?:people|players)|which faction|what faction)\b|\b(?:what level|which level|how strong|how hard|how tough|how many (?:people|players)|solo\w*|groups?|part(?:y|ies)|camp\w*|faction)\b.{0,50}\b(?:rares?|elites?)\b|\b(?:what level|which level|how strong)\b.{0,40}\bbosse?s?\b|` +
	`\b(?:strongest|toughest|hardest|biggest|most dangerous|highest level)\b[^.?!]{0,25}\b(?:elites?|rares?)\b|\b(?:which|what|who)\b[^.?!]{0,30}\b(?:elites?|rares?)\b|\b(?:elites?|rares?)\b[^.?!]{0,10}\b(?:in|around|near|of|at)\b`)

// rareNotCreature is a use of "rare" or "elite" that names no creature: the rare quality of an item, a rare herb or recipe, an elite quest, elite gear or an elite status.
var rareNotCreature = regexp.MustCompile(`(?i)\brare (?:quality|items?|gear|weapons?|armou?r|recipes?|patterns?|plans?|schematics?|formulas?|herbs?|ores?|gems?|loot|blues?|bows?|swords?|axes?|daggers?|staffs?|wands?|rings?|trinkets?|cloaks?|mounts?|pets?|materials?|reagents?|dyes?|finds?)\b|\b(?:elite|rare) quests?\b|\bquests?\b.{0,25}\b(?:elite|rare)\b|\b(?:elite|group|dungeon)[)\]]? (?:tags?|labels?|markers?|marks?|icons?)\b[^.?!]{0,40}\bquests?\b|\belite (?:gear|armou?r|sets?|weapons?|status|badges?|titles?|ranks?)\b|\bblue rares?\b`)

// setBonusAsk is a question about what an item set gives: its bonus, the piece counts that unlock one, or its tier.
var setBonusAsk = regexp.MustCompile(`(?i)\bset bonus(?:es)?\b|\bset effects?\b|\b(?:\d|two|three|four|five|six|eight)[- ]?(?:piece|pieces|pc|pcs)\b|\bpieces?\b.{0,30}\b(?:bonus(?:es)?|unlock\w*|gives?|grants?|needed|required)\b|\b(?:bonus(?:es)?)\b.{0,30}\b(?:from|of|for) (?:the |a |an )?(?:[a-z' ]{1,30} )?(?:set|armou?r set|raiment|regalia|battlegear)\b|\btier ?\d{1,2}\b|\bhow many (?:pieces?|items?|parts?)\b[^.?!]{0,60}\b(?:bonus(?:es)?|unlock\w*|activate\w*|effects?|proc\w*)\b|\b(?:bonus(?:es)?|effects?)\b[^.?!]{0,40}\b(?:pieces?|items?)\b[^.?!]{0,20}\b(?:needed|require\w*|for)\b|\bwhat does (?:the |a |an )?[a-z' ]{1,30} set (?:give|do|grant)\b|` +
	`\b(?:where|which (?:dungeon|raid|boss|zone)|what (?:dungeon|raid|boss)|who)\b[^.?!]{0,40}\b(?:drops?|dropped|comes?|come|get|obtain|find|farm|sells?)\b[^.?!]{0,30}\b(?:set|raiment|regalia|battlegear|armou?r set)\b|\b(?:set|raiment|regalia|battlegear)\b[^.?!]{0,25}\b(?:drops?|dropped|comes? from|sold|source)\b|\b(?:best|worth|good|better)\b[^.?!]{0,25}\b(?:item |armou?r |class |tier |dungeon )?sets?\b|\bsets?\b[^.?!]{0,25}\b(?:worth (?:it|getting|farming|wearing|using|having|keeping)|best|better|good)\b|` +
	`\bdungeon sets?(?: ?\d)?\b|\b(?:which|what) class(?:es)?\b[^.?!]{0,25}\b(?:wears?|uses?|can (?:wear|use))\b[^.?!]{0,40}\b(?:set|raiment|regalia|battlegear)\b`)

// dropRateAsk is a question about a drop chance, how many kills or runs a drop takes, the odds of getting one, a guaranteed drop, or a world drop (whether any creature drops an item).
var dropRateAsk = regexp.MustCompile(`(?i)\bworld drops?\b|\bdrop (?:rates?|chances?|tables?)\b|\b(?:guaranteed|bonus)\b.{0,20}\bdrops?\b|\bdrops?\b.{0,25}\b(?:guaranteed|every time|always)\b|\bhow (?:many|often|likely)\b.{0,30}\b(?:kills?|runs?|tries|attempts?)\b.{0,30}\bdrops?\b|\bchance\b.{0,25}\b(?:to drop|drops?|of dropping)\b|\b(?:to drop|drops?|dropping)\b.{0,25}\bchance\b|\bwhat (?:percent|percentage|%)\b.{0,30}\bdrops?\b|` +
	`\bhow many (?:kills?|runs?|tries|attempts?|times)\b[^.?!]{0,30}\b(?:to|until|before|for)\b[^.?!]{0,25}\b(?:get|see|loot|find|farm|obtain|have)\b|\b(?:odds|chances?)\b[^.?!]{0,20}\b(?:of|to)\b[^.?!]{0,15}\b(?:getting|get|seeing|looting|finding|loot|find)\b|` +
	`\b(?:any|every|all|random|regular|normal|ordinary|common|outdoor|open[- ]world)\s+(?:mobs?|creatures?|monsters?|enemies)\b[^.?!]{0,40}\bdrops?\b|\bdrops?\b[^.?!]{0,40}\b(?:any|every|all|random|regular|normal|ordinary|common|outdoor|open[- ]world)\s+(?:mobs?|creatures?|monsters?|enemies)\b|` +
	`\b(?:gear|items?|weapons?|armou?r|loot)\b[^.?!]{0,20}\bdrops?\b[^.?!]{0,15}\b(?:in|from|across|throughout) the (?:open |outdoor )?(?:world|wild|zones?)\b|\bdrops? (?:in|from|across|throughout) the (?:open |outdoor )?(?:world|wild)\b`)

// lootRuleAsk is a question about the rules of group loot: need before greed, a loot method or threshold, a roll's timer or range, who may roll Need, and trading a bound drop to a groupmate.
var lootRuleAsk = regexp.MustCompile(`(?i)\bneed (?:before|or|vs\.?|versus|and) ?greed\b|\bneed ?/ ?greed\b|\b(?:group|party|personal|master|free[- ]for[- ]all|round[- ]robin|ffa) loot(?:er|ing)?\b|\bmaster ?loot(?:er|ing)?\b|\bround[- ]robin\b|` +
	`\bloot (?:methods?|thresholds?|rules?|rolls?|rolling|timers?|settings?|options?|distribution|councils?|masters?)\b|\b(?:rolls?|rolling|rolled)\b[^.?!]{0,30}\b(?:need|greed|pass|loot|drops?|items?|gear)\b|\b(?:need|greed)(?:ed|ing)?\b[^.?!]{0,20}\b(?:rolls?|rolling)\b|` +
	`\b(?:can|could|may|should|must|does|do|did|am|is|are)\b[^.?!]{0,30}\b(?:need|greed|pass)(?:ing)? on\b|\b(?:need|greed|pass) on (?:a |an |the |this |that |any |every |all )?(?:items?|loot|drops?|gear|armou?r|cloth|leather|mail|plate|weapons?|bind)|` +
	`\b(?:can|could|may|must) (?:a |an |the |my |our |any )?(?:\w+ )?(?:\w+ )?(?:need|greed) (?:a|an|the|on|this|that|those|these)\b|\bif (?:everyone|everybody|nobody|no ?one|all) (?:passes|pass|rolls|rolled|greeds|needs)\b|` +
	`\b(?:rolls?|rolling)\b[^.?!]{0,25}\b(?:same|tie|tied|highest|range|timer|time limit|seconds)\b|\b(?:bind on pickup|bop|soulbound|bound)\b[^.?!]{0,50}\b(?:trade[ds]?|trading|tradeable|tradable|trade window|groupmates?|party members?)\b|` +
	`\b(?:trade|trading|give|hand)\b[^.?!]{0,40}\b(?:bind on pickup|bop|soulbound)\b|\btrade\b[^.?!]{0,30}\b(?:loot|drops?)\b[^.?!]{0,30}\b(?:after|boss|dungeon|raid)\b|\b(?:loot|drops?)\b[^.?!]{0,30}\b(?:trade|trading|tradeable|tradable)\b|` +
	`\b(?:who|which player|what player)\b[^.?!]{0,15}\b(?:gets?|receives?|wins?|takes?|keeps?)\b[^.?!]{0,20}\b(?:the |a |that |this )?(?:loot|drops?|items?|gear)\b|\bhow (?:does|do|is|are)\b[^.?!]{0,20}\bloot\b[^.?!]{0,20}\b(?:work|works|shared|split|divided|distributed|handled|decided|awarded)\b|` +
	`\bis (?:the )?loot\b[^.?!]{0,15}\b(?:shared|split|divided|distributed)\b|\b(?:need|greed|roll|pass)\b[^.?!]{0,12}\bbuttons?\b|\bbuttons?\b[^.?!]{0,20}\b(?:need|greed|roll|pass)\b|\b(?:highest|lowest) roll\b|\bwins? the roll\b|` +
	`\b(?:bind on pickup|bop|soulbound)\b[^.?!]{0,60}\b(?:leave|leaves|left|leaving|quit)\b[^.?!]{0,20}\b(?:group|party|raid)\b|\b(?:bind on pickup|bop|soulbound)\b[^.?!]{0,40}\b(?:given|gave|give|handed|passed)\b|` +
	`\bloot (?:quality|rarity|grade)\b|\b(?:quality|rarity)\b[^.?!]{0,25}\b(?:triggers?|starts?|causes?|needed for|required for|before)\b[^.?!]{0,15}\b(?:rolls?|rolling|a roll)\b|\b(?:nobody|no ?one|none of us|nobody in (?:the|my) (?:group|party|raid))\b[^.?!]{0,20}\b(?:wants?|needs?|rolls?)\b[^.?!]{0,25}\b(?:loot|items?|drops?|gear)\b|\b(?:loot|items?|drops?|gear)\b[^.?!]{0,25}\b(?:nobody|no ?one|none of us)\b[^.?!]{0,10}\b(?:wants?|needs?|rolls?)\b|\bninja\w*\b|` +
	`\b(?:in range|within range|out of range|too far|nearby|close enough)\b[^.?!]{0,30}\b(?:loot|roll|rolls|rolling)\b|\b(?:loot|rolls?|rolling)\b[^.?!]{0,30}\b(?:in range|within range|out of range|too far)\b|` +
	lootRuleMore)

// lootRuleMore are the other words of a group loot question: the quality an item must have to be rolled for, the 1 to 100 range of a roll, the loot or roll window, whether greed beats need, and giving a drop to a groupmate.
const lootRuleMore = `\b(?:quality|rarity)\b[^.?!]{0,40}\b(?:rolled|rolls?|rolling)\b|\b(?:rolled|rolls?|rolling)\b[^.?!]{0,40}\b(?:quality|rarity)\b|\brolls? (?:of|from|between) (?:1|one)\b|/roll\b|\b(?:1|one) (?:to|-) ?(?:100|99)\b[^.?!]{0,30}\brolls?\b|` +
	`\b(?:loot|roll|rolling|need|greed) (?:windows?|frames?|pop-?ups?|dialog|prompt)\b|\b(?:greed|need)\b[^.?!]{0,15}\b(?:beats?|wins?|outrolls?|trumps?|over|before|priority)\b[^.?!]{0,10}\b(?:greed|need)\b|\b(?:give|giving|hand|handing|pass|passing)\b[^.?!]{0,10}\b(?:loot|drops?)\b[^.?!]{0,25}\b(?:another|other|someone|groupmates?|party members?|raid members?)\b`

// lootRuleFact says the data holds no group loot rule.
const lootRuleFact = "Group loot rules: the game data holds no loot method (group loot, need before greed, master looter, round robin, free for all), no loot threshold, roll timer, roll range or tie rule, no rule for which class may roll Need on which armor or weapon type " +
	"and no rule on trading a Bind on Pickup drop to a groupmate or on any trade window after a drop, no rule on who receives a drop that nobody rolls for and none on a bound drop when its owner leaves the group; an item row holds its binding (Bind on Pickup, Bind on Equip), its type and the classes that can use it only. Say so; give no roll rule, timer, range or trade window from memory. " +
	"What the data does hold is a linked [item]'s binding and whether the character's class can use it, which the loot roll facts give."

// currencyFact is said for a question about a token, coin, mark or card a reward costs, or how many one can hold.
const currencyFact = "Tokens and currencies: the game data holds no currency, token, coin, mark or card: no Scourgestone, Coin of Zul'Gurub, bijou, idol, Righteous Orb, Zandalarian token, Darkmoon card or badge, no amount of one that a reward or vendor asks for and no limit on how many a character holds; an item row holds a gold price only (the buy price and a vendor's price). " +
	"Say so; give no token count, currency cap or exchange rate from memory."

// currencyAsk is a question about a token or currency: its name, what it buys, how many a reward costs or how many can be held.
var currencyAsk = regexp.MustCompile(`(?i)\b(?:scourgestones?|coins? of zul'?gurub|zul'?gurub coins?|zg coins?|(?:bloodscalp|gurubashi|hakkari|razzashi|sandfury|skullsplitter|vilebranch|witherbark|zulian) coins?|zandalarian (?:honou?r )?(?:tokens?|coins?)|hakkari bijous?|bijous?|righteous orbs?|valor tokens?|dungeon tokens?|honou?r tokens?|badges? of (?:justice|honou?r)|cenarion (?:circle )?insignia|currenc(?:y|ies)|tokens? (?:count|cap|limit))\b|\b(?:tokens?|coins?)\b.{0,30}\b(?:can i (?:hold|carry|have)|cap|limit|maximum|at once|do i need|are needed|does it cost|to buy)\b`)

// bestInSlotSlots are the gear slots and item kinds a "best <slot>" question names.
const bestInSlotSlots = `(?:rings?|trinkets?|weapons?|swords?|axes?|maces?|daggers?|staffs?|staves|wands?|bows?|guns?|crossbows?|shields?|off-?hands?|two-?handers?|2h|1h|helms?|helmets?|heads?|necks?|necklaces?|amulets?|shoulders?|shoulderpads?|cloaks?|capes?|backs?|chests?|bracers?|wrists?|gloves|gauntlets|hands|belts?|waists?|legs|pants|leggings|boots|feet|relics?|idols?|librams?|totems?)`

// bestInSlotJewels are the ring, neck and trinket words of a "what ring should I get" or "a good trinket" question, which asks for the best of a slot as "best ring" does.
const bestInSlotJewels = `(?:rings?|trinkets?|necks?|necklaces?|amulets?)`

// bestInSlotAsk is a question for the best gear: a best-in-slot or pre-raid list, the best piece of a slot, the best gear a dungeon or raid gives a class, or what to wear for raiding. The slot's own enchant,
// gem and bag questions are not it, nor is a stat priority.
var bestInSlotAsk = regexp.MustCompile(`(?i)\bbest[- ]in[- ]slots?\b|\bbis\b|\bpre[- ]?raid\b[^.?!]{0,25}\b(?:gear|items?|sets?|lists?|upgrades?|picks?|bis|loot|` + bestInSlotSlots + `)\b|\b(?:gear|items?|loot|upgrades?)\b[^.?!]{0,20}\bfor (?:pre[- ]?raid|raiding|raids?)\b|` +
	`\b(?:best|top|strongest|ideal|optimal|finest)\b[^.?!]{0,25}\b(?:gear|armou?r|equipment|loadout|items?|` + bestInSlotSlots + `)\b|` +
	`\bwhat (?:should i|do i|to) (?:wear|equip|use)\b[^.?!]{0,20}\b(?:in|for|at)\b[^.?!]{0,15}\b(?:raids?|raiding|endgame|max level|level 60)\b|\bwhat gear (?:should|do) (?:i|a \w+)\b[^.?!]{0,30}\b(?:raids?|raiding|endgame)\b|` +
	`\b(?:what|which)\b[^.?!]{0,25}\b` + bestInSlotJewels + `\b[^.?!]{0,30}\bshould\b[^.?!]{0,20}\b(?:get|buy|wear|equip|use|pick|choose|look for)\b|\b(?:good|great|decent|solid|worthwhile|recommended|nice)\b[^.?!]{0,12}\b` + bestInSlotJewels + `\b|\b` + bestInSlotJewels + `\b[^.?!]{0,15}\b(?:is|are)\s+(?:good|great|decent|solid|worth\w*|recommended)\b`)

// bestInSlotNot is a best-of question the best-in-slot line is not for: an enchant, gem, bag, armor kit, stat or consumable.
var bestInSlotNot = regexp.MustCompile(`(?i)\b(?:enchants?|enchanting|gems?|jewelcrafting|bags?|quivers?|kits?|stats?|potions?|elixirs?|flasks?|food|scrolls?|oils?|stones?|talents?|spec|build|rotation|profession|race)\b`)

// bestInSlotNamed is a question that names a best-in-slot or pre-raid list outright, whatever else it names.
var bestInSlotNamed = regexp.MustCompile(`(?i)\bbest[- ]in[- ]slots?\b|\bbis\b|\bpre[- ]?raid\b`)

// bestInSlotFact says the data holds no best-in-slot list.
const bestInSlotFact = "Best in slot gear: the game data holds no best-in-slot, pre-raid or raid gear list for any class, spec or slot, no ranking of one item above another beyond each item's own stats, levels, binding and class restriction, and no boss's loot (see the boss loot line). " +
	"Say so; name no item as the best, a best-in-slot pick or a pre-raid pick from memory. What the data does hold is each item's stats, levels and who can use it: the upgrade finder ranks the character's own bag and gear by their stat weights, and only a guide page that was read may say which item a guide picks."

// questRewardGapMarker starts the gap note for quest-line rewards and faction choices.
const questRewardGapMarker = "Quest-line rewards and faction choices:"

const questRewardFact = questRewardGapMarker + " the game data has no quest rewards for these lines (no reward item, choice or gold for any quest), no vendor or reputation-reward rows for a faction, " +
	"and no rule for how one line's reputation affects another. Say so plainly; never claim that no reward suits the player's class, that one line is harder or easier to combine with another, " +
	"or any reward, standing or mechanic from memory. Only a guide page that was read may say what a reward is, and then as the guide's words."

// questRewardAsk is a question about the rewards of a quest line or the choice between factions or reputation lines.
var questRewardAsk = regexp.MustCompile(`(?i)\b(?:rewards?|reward items?|loot)\b.{0,60}\b(?:quest ?lines?|quest chains?|quests?|chains?|lines?|factions?|clans?|reputation|rep)\b|` +
	`\b(?:quest ?lines?|quest chains?|quests?|chains?|lines?|factions?|clans?|centaurs?|reputation)\b.{0,60}\b(?:rewards?|reward items?|favou?rs?|best for|better for)\b|` +
	`\b(?:which|what|pick|choose|choice|side with|ally with|align)\b.{0,30}\b(?:factions?|clans?|reputation lines?|rep lines?)\b|\b(?:gelkis|magram)\b`)
