package ask

import "regexp"

// What the data does not hold of a raid's loot, its tier set tokens and what a raid asks players to bring. The words below only decide when a line is added and when a guide page may be read:
// they state no drop, token or consumable.

// raidNames are the raids by name and short name.
const raidNames = `molten core|mc|onyxia'?s lair|onyxia|ony|blackwing lair|bwl|zul'?gurub|zg|ruins of ahn'?qiraj|aq20|ahn'?qiraj temple|temple of ahn'?qiraj|ahn'?qiraj|aq40|aq|naxxramas|naxx`

// raidBossNames are the raid bosses of Classic by the name a player uses.
const raidBossNames = `lucifron|magmadar|gehennas|garr|shazzrah|baron geddon|geddon|sulfuron|golemagg|majordomo|ragnaros|razorgore|vaelastrasz|broodlord|firemaw|ebonroc|flamegor|chromaggus|nefarian|onyxia|` +
	`jeklik|venoxis|mar'?li|thekal|arlokk|hakkar|mandokir|jin'?do|gahz'?ranka|kurinnaz|rajaxx|moam|buru|ayamiss|ossirian|skeram|sartura|fankriss|viscidus|huhuran|vek'?lor|vek'?nilash|twin emperors|ouro|c'?thun|` +
	`anub'?rekhan|faerlina|maexxna|noth|heigan|loatheb|razuvious|gothik|four horsemen|patchwerk|grobbulus|gluth|thaddius|sapphiron|kel'?thuzad`

// tierSetNames are the raid tier sets by name, as a player says them.
const tierSetNames = `lawbringer|giantstalker|nightslayer|felheart|arcanist|earthfury|prophecy|judgement|judgment|dragonstalker|bloodfang|nemesis|netherwind|stormrage|ten storms|transcendence|redemption|cryptstalker|bonescythe|plagueheart|frostfire|dreamwalker|earthshatterer|dreadnaught|deathdealer|doomcaller|genesis raiment|avenger'?s battlegear|striker'?s garb|enigma|conqueror'?s|oracle'?s|vestments of the devout`

var (
	raidPlaceWord = regexp.MustCompile(`(?i)\b(?:raids?|raiding|raiders?|` + raidNames + `)\b`)
	raidBossWord  = regexp.MustCompile(`(?i)\b(?:` + raidBossNames + `)\b`)
	// tierWord is a tier number or a raid tier set by name; tokenKind is a token a raid gives for gear.
	tierWord   = regexp.MustCompile(`(?i)\btiers?(?: ?(?:set|sets|armou?r|gear))?(?: ?\d(?:\.5)?| (?:zero|one|two|three))?\b|\bt[0-3](?:\.5)?\b|\b(?:` + tierSetNames + `)\b`)
	tokenKind  = regexp.MustCompile(`(?i)\bdesecrated\b|\bqiraji (?:bindings?|tokens?|ornate|lord|martial|magisterial|spiked|regal|ceremonial|imperial|monarch|ritual|battlegear)|\bhead of (?:onyxia|nefarian)\b|\b(?:ring|scarab|idol)s? of (?:the )?(?:qiraji|silithid)\b`)
	tokenWord  = regexp.MustCompile(`(?i)\btokens?\b|\bturn(?:s|ed|ing)? ?-?in\b|\bhand(?:s|ed|ing)? in\b|\bexchang\w+|\bredeem\w*|\btrad(?:e|es|ed|ing) (?:in|for)\b`)
	turnInWord = regexp.MustCompile(`(?i)\bturn(?:s|ed|ing)? ?-?in\b|\bhand(?:s|ed|ing)? in\b|\bexchang\w+|\bredeem\w*|\btrad(?:e|es|ed|ing) (?:in|for)\b`)

	// raidLootWord asks what a boss or raid gives.
	raidLootWord = `(?:drops?|dropped|dropping|loot\w*|gives?|gave|rewards?|carr(?:y|ies)|gear|pieces?|weapons?|trinkets?|armou?r|helm\w*|tier|tokens?|sets?)`
	raidLootAsk  = regexp.MustCompile(`(?i)\b(?:` + raidBossNames + `)\b[^.?!]{0,80}\b` + raidLootWord + `\b|\b` + raidLootWord + `\b[^.?!]{0,80}\b(?:` + raidBossNames + `)\b|` +
		`\b(?:raids?|raiding|` + raidNames + `)\b[^.?!]{0,60}\b(?:drops?|dropped|loot\w*|gear|pieces?|tier|tokens?|weapons?|trinkets?|sets?)\b|\b(?:drops?|dropped|loot\w*|gear|pieces?|tier|tokens?|weapons?|trinkets?|sets?)\b[^.?!]{0,60}\b(?:raids?|raiding|` + raidNames + `)\b|` +
		`\b(?:which|what|who)\b[^.?!]{0,30}\b(?:boss\w*|raids?)\b[^.?!]{0,30}\b(?:drops?|gives?|rewards?|carr(?:y|ies)|has)\b`)

	// raidConsumableWord is a consumable beside a raid, a raid boss or a raider.
	raidConsumableNot = regexp.MustCompile(`(?i)\b(?:where|buy|bought|sells?|sold|vendors?|price|prices|cost|costs|craft\w*|recipes?|learn\w*|make|made)\b`)
)

// bossGiveAsk is a question that asks which boss gives an item, in the words other than drop: "which boss gives the Onyxia Scale Cloak".
var bossGiveAsk = regexp.MustCompile(`(?i)\b(?:which|what|who)\b[^.?!]{0,30}\b(?:boss\w*|raids?|encounters?)\b[^.?!]{0,20}\b(?:gives?|gave|rewards?|awards?|has|carr(?:y|ies)|holds?)\b`)

// raidLootAsked is true for a question about what a raid boss or a raid drops or gives: a named boss beside a loot word, a raid beside a loot word, or which boss gives an item.
func raidLootAsked(text string) bool {
	t := currentText(text)
	return raidLootAsk.MatchString(weaponBuffWord.ReplaceAllString(t, " ")) // "which weapon buff in raids" asks for a buff, no weapon drop
}

// turnInToEnter is a question of what to turn in, hand in or bring to get into a raid or dungeon.
var turnInToEnter = regexp.MustCompile(`(?i)\b(?:to|before|in order to) (?:enter|get into|get in|unlock|access|go into|walk into|zone into)\b`)

// tierTokenAsked is true for a question about a tier set token: which boss drops it, who takes it in, what it turns into. A world buff's head turn-in is no tier token.
func tierTokenAsked(text string) bool {
	t := currentText(text)
	if worldBuffAsk.MatchString(t) {
		return false
	}
	context := tierWord.MatchString(t) || tokenKind.MatchString(t)
	if !context && turnInToEnter.MatchString(t) {
		return false // what to turn in to get into a raid is an entry question (the key and attunement line), no tier token
	}
	if tokenWord.MatchString(t) && (context || raidPlaceWord.MatchString(t) || raidBossWord.MatchString(t)) {
		return true
	}
	return context && turnInWord.MatchString(t)
}

// raidConsumableAsked is true for a question about the flasks, elixirs, potions, food or scrolls a raid, a raid boss or a raider takes, not where one is bought or how it is made.
func raidConsumableAsked(text string) bool {
	t := currentText(text)
	if raidConsumableNot.MatchString(t) || consumablePetFood.MatchString(t) {
		return false
	}
	raid := raidPlaceWord.MatchString(t) || raidBossWord.MatchString(t)
	if !(consumableWord.MatchString(t) || potionWord.MatchString(t)) {
		return raid && (raidPrepAsk.MatchString(t) || weaponBuffWord.MatchString(t)) && !resistWord.MatchString(t)
	}
	return raid
}

// raidPrepAsk is a question of what to bring or have up for a raid or a raid boss, with no consumable named: "what do raiders bring to Naxxramas", "what buffs should I have before pulling Ragnaros".
var raidPrepAsk = regexp.MustCompile(`(?i)\b(?:what|which)\b[^.?!]{0,40}\b(?:bring|brings|bringing|stock up|prepare|prep|pre-?pot\w*)\b|\bbuffs?\b[^.?!]{0,20}\b(?:should i have|do i need|to have|before (?:pulling|the pull|a pull|the fight|the raid))\b|\bbefore (?:pulling|the pull)\b[^.?!]{0,30}\bbuffs?\b`)

// weaponBuffWord is a weapon buff by its general name: an oil, a stone or a weapon enchant a raider puts on, with no item named.
var weaponBuffWord = regexp.MustCompile(`(?i)\bweapon (?:buffs?|oils?|stones?)\b`)

// tierTokenFact says what the data holds of a tier set token, which is none of what a player asks.
const tierTokenFact = "Tier set tokens: the game data holds a raid set only as an item set (item_sets: a set id, a name and its member item ids; no tier number, no set bonus) and a token only as an item row when the items table holds it " +
	"(a name, binding, required level and class mask). It links no token to the boss that drops it (no boss is linked to a creature, so it holds no raid loot), no token to the piece it turns into, and no NPC that takes a token in " +
	"(no exchange, turn-in or quartermaster row, and no NPC position). Say so; name no token, boss, NPC, tier number or piece pairing from memory. What it does hold is which items make up a set, and each piece's class, slot and binding. " +
	"The model may read a guide page for the rest."

// raidConsumableFact says what the data holds of the consumables a raid expects, which is none.
const raidConsumableFact = "Raid consumables: the game data holds no list of what a raid or a boss expects players to bring: no flask, elixir, potion, food or scroll tied to a raid, a boss or a role, no fire, frost, nature or shadow protection " +
	"potion's effect or the resistance a boss needs, and no rule for how many a raider takes. Say so; name no raid consumable, resistance figure or amount from memory. What the data holds is each consumable's required level, " +
	"binding and vendor price when its item row is in the table, and a raid's group size and level. The model may read a guide page for the rest."
