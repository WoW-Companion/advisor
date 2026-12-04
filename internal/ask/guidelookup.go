package ask

import (
	"regexp"
	"strings"
)

const lookupClassRE = `(warriors?|paladins?|hunters?|rogues?|priests?|shamans?|mages?|warlocks?|druids?|death knights?)`

// craftMaterialWord is a cloth, leather or thread, a crafting material whose sellers and droppers the data names few of (a vendor row with no name, a few creature reports) and a guide page lists.
const craftMaterialWord = `\b(?:wool|linen|silk|mageweave|runecloth|felcloth|cloth|leather|hides?|scraps|(?:coarse |fine |silken |heavy silken |rune )?thread|(?:rough |coarse |heavy |solid |dense )?blasting powder|flux|dyes?)\b`

// lookupGearWord is a slot or a kind of gear: a question that names one asks about a piece of gear.
const lookupGearWord = `\b(?:armou?r|weapons?|gear|equipment|upgrades?|helms?|helmets?|chest|robes?|belts?|boots|gloves|gauntlets|bracers?|pants|leggings|legs|shoulders?|cloaks?|capes?|rings?|necklaces?|amulets?|trinkets?|shields?|swords?|axes|axe|maces?|daggers?|staves|staffs?|bows?|guns?|wands?|crossbows?|polearms?|hammers?)\b`

// guideLookupRE are the kinds of question, beyond the dataset gaps of GuideGap, where the facts often lack the
// answer and a guide page may have it: where an item comes from, where to farm a material, what a dungeon
// drops for a class, where a recipe is learned, the steps of a class quest. They only let the model read
// guides when our facts cannot answer; the facts still come first.
var guideLookupRE = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bwhere\b.*\b(come|comes|drop|drops|dropped)\b`),
	regexp.MustCompile(`(?i)\bwhere\b.*\b(get|obtain|learn|loot)\b`),
	regexp.MustCompile(`(?i)\bfarm(ing)?\b`),
	// A creature or boss named as the dropper, a vendor named as the seller and a quest named as the reward of a piece of gear: the data holds a creature's drop rows and a vendor's offers
	// (an npc id, no name or town) and no quest reward, so the names and towns are a guide page's.
	regexp.MustCompile(`(?i)\b(?:who|what|which \w+) (?:drops?|dropped|loots?)\b`),
	regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,40}\b(?:buy|purchase|sold|sells?)\b`),
	regexp.MustCompile(`(?i)\b(?:who|which (?:\w+ )?(?:vendors?|merchants?|npcs?))\b[^.?!]{0,30}\b(?:sells?|sold|stocks?)\b|\b(?:vendors?|merchants?)\b[^.?!]{0,30}\b(?:sells?|sold|stocks?)\b[^.?!]{0,40}` + lookupGearWord + `|\b(?:sold|bought|buy|purchase)\b[^.?!]{0,30}\b(?:from|by|at) (?:a |an |the )?(?:vendors?|merchants?)\b|\b(?:buy|purchase)\b[^.?!]{0,30}\b(?:vendors?|merchants?)\b[^.?!]{0,40}\b(?:or|vs\.?|versus)\b`),
	regexp.MustCompile(`(?i)\bdrops?\b[^.?!]{0,30}\b(?:from|off)\b[^.?!]{0,20}\b(?:boss|bosses|mobs?|creatures?|elites?|rares?|trash|dungeons?|raids?|vendors?|quests?)\b`),
	// Which reward of a quest to pick: the data holds no reward row, so the choice for a class is a guide page's.
	regexp.MustCompile(`(?i)\b(?:pick|choose|take|select)\b[^.?!]{0,40}\brewards?\b|\bwhich rewards?\b|\bbest rewards?\b|\brewards? (?:should|is best|is better|to (?:pick|choose|take))\b|\breward choices?\b`),
	regexp.MustCompile(`(?i)\bquest[- ]rewards?\b|\bquests?\b[^.?!]{0,25}\b(?:rewards?|gives?|gave|grants?)\b[^.?!]{0,40}` + lookupGearWord),
	regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,40}\b(?:buy|purchase|sold|sells?)\b[^.?!]{0,40}` + craftMaterialWord),
	regexp.MustCompile(`(?i)\b(?:drops?|dropped|carr(?:y|ies))\b[^.?!]{0,30}` + craftMaterialWord + `|` + craftMaterialWord + `[^.?!]{0,30}\b(?:drops?|dropped|drop from)\b`),
	regexp.MustCompile(`(?i)\b(loot|drops?)\b.*\b` + lookupClassRE + `\b`),
	regexp.MustCompile(`(?i)\b` + lookupClassRE + `\b.*\b(loot|drops?)\b`),
	regexp.MustCompile(`(?i)\b(dungeons?|instances?)\b.*\b(loot|drops?)\b`),
	regexp.MustCompile(`(?i)\b(recipes?|schematics?|formulas?|patterns?)\b.*\b(where|learn|source|get|come|drops?|vendor)\b`),
	regexp.MustCompile(`(?i)\b(where|learn|source|get|come|drops?|vendor)\b.*\b(recipes?|schematics?|formulas?|patterns?)\b`),
	regexp.MustCompile(`(?i)\bclass quests?\b`),
	// What a linked [item] does, and which relic a class should carry: the data holds an item's levels, binding and slot and no effect, proc or relic ranking, so a guide page may be read.
	regexp.MustCompile(`(?i)\bwhat (?:does|do|is)\b[^.?!]{0,10}\[[^\]]{2,60}\]\s*(?:do|does|give|gives|proc|procs|grant|grants|effects?)\b|\[[^\]]{2,60}\][^.?!]{0,20}\b(?:effects?|procs?|on-use|on use)\b`),
	regexp.MustCompile(`(?i)\b(?:which|what)\b[^.?!]{0,15}\b(?:relics?|librams?|idols?)\b[^.?!]{0,30}\b(?:should|to|use|equip|wear|get|pick|choose|recommend\w*)\b`),
	regexp.MustCompile(`(?i)\bdual[- ]?wield\w*\b[^.?!]{0,50}\b(?:penalty|penalties|miss\w*|hit|damage|chance|worse|better|worth|viable)\b|\b(?:penalty|penalties|miss\w*|hit|damage|chance|worse|better|worth|viable)\b[^.?!]{0,50}\bdual[- ]?wield\w*\b`),
	regexp.MustCompile(`(?i)\bhow much (?:xp|exp|experience)\b[^.?!]{0,40}\b(?:give|gives|reward|rewards|worth|grant|grants)\b`),
	regexp.MustCompile(`(?i)\bsteps?\b.*\bquests?\b`),
	regexp.MustCompile(`(?i)\bquests?\b.*\bsteps?\b`),
}

// GuideLookup reports whether the model may read guide pages for the question when the facts cannot answer
// it: a dataset gap (GuideGap) or one of the guideLookupRE kinds.
func GuideLookup(text string) bool {
	if GuideGap(text) {
		return true
	}
	text = currentText(text)
	if levelRouteQuestion(text) || limitGuideQuestion(text) || DisenchantSkillAsked(text) || ResistanceGearAsked(text) || resistGuideAsk(text) || ammoVendorAsk(text) || gatherGuideQuestion(text) || summonQuestion(text) || summonPeopleAsk.MatchString(text) || worldBossAsk.MatchString(text) || raidLootAsked(text) || tierTokenAsked(text) || raidConsumableAsked(text) || consumableEffectGuide(text) || enchantPickGuide(text) || repGuideAsk(text) || resurrectWhoAsk.MatchString(text) || effectGuideAsk(text) || xpGuideAsk(text) || statGuideAsk(text) || tabardGuideAsk.MatchString(text) || dungeonQuestNamedAsk.MatchString(text) && instanceWord.MatchString(text) {
		return true
	}
	for _, re := range guideLookupRE {
		if re.MatchString(text) {
			return true
		}
	}
	return false
}

// tabardGuideAsk is a question about what a tabard does for reputation, where one is sold or what it is worth: the data holds the tabard's item row (its price and binding) and no effect, no reputation it gives and no list of the factions that have one, so a guide page may be read.
var tabardGuideAsk = regexp.MustCompile(`(?i)\btabards?\b[^.?!]{0,60}\b(?:reputations?|reps?|standing|dungeons?|instances?|raids?|factions?|vendors?|sold|sells?|buy|buying|purchase|worth|gives?|grants?|effects?|proc|glow|dye|dyed|dyes|obtain|get|source|quartermasters?|requirements?|exalted|honou?red|revered|friendly)\b|\b(?:reputations?|reps?|standing|vendors?|sold|buy|buying|purchase|worth|requirements?|obtain|get)\b[^.?!]{0,40}\btabards?\b`)

// limitGuideMarks start the limit facts whose answer a guide holds where the data holds none: the size of a bag and the price of a bank slot, the key or attunement of a dungeon or raid, the
// way into a heroic dungeon, what riding and a mount cost, the class quests that teach a spell, a pet or a mount, the skill a lock needs and when a rogue learns Pick Lock, a rogue's poisons, what a
// bandage heals, what a food restores, what a profession tool adds, the flight paths, the hearthstone's rules, a holiday event's dates and rewards, a raid's lockout and reset, the roles a group needs, the experience a level needs, how rested XP builds, what a repair, the Auction House, the post, the bank, a guild, the trade window and a vendor's buyback cost and allow, which side holds a zone, a quest's XP, its group size and the level it takes, where a rare or an elite stands, what an item set gives and where it drops, a drop's chance and the rules of group loot, how long a craft's cooldown is, how a profession specialization is chosen, a totem's effect or a ritual's rules, a warlock minion's abilities or quest, what Jewelcrafting, prospecting and gem cutting hold, a race's traits, and a hunter pet's diet, skills and training.
var limitGuideMarks = []string{"Bag and bank size:", "Stack size:", "Dungeon keys and attunements:", "Heroic dungeon access:", "Riding and mounts:", "Class quest chains:",
	"Best in slot gear:", "Lockpicking:", "Rogue poisons:", "Engineering devices and goggles:", "First Aid bandages:", "Cooking fires and food effects:", "Profession tool effects:",
	"Flight paths:", "Travel times:", "Hearthstone:", "Holiday and world events:", "World buffs:", "Raid lockouts and resets:", "Group roles and threat:", "Tank gear and defense:", "Group role fit:", "Falling, breath and drowning:", "Stealth and detection:", "Tagging and loot rights:", "Leashing and evading:",
	"Experience per level:", "Zone exploration XP:", "Character slots:", "Rested XP:", "Repair and durability:", "Gold and fees:", "Gold targets:", "Profession gold and skill:", "Auction House:", "Mail:", "Zone territory:", "Level 60 preparation:",
	"Quest givers and where a quest starts:", "Quest turn-in:", "Quest prerequisites, follow-ups and breadcrumbs:", "Quest rewards:", questRewardGapMarker, "Quest items and what a quest asks for:", "Race, class and faction limits on quests:",
	"Quest givers and where a quest starts:", "Quest turn-in:", "Quest prerequisites, follow-ups and breadcrumbs:", "Quest rewards:", "Quest items and what a quest asks for:", "Race, class and faction limits on quests:",
	"Quest XP rewards:", "Elite and group quests:", "Dungeon quests:", "Dungeon quest count:", "Dungeon boss order and wings:", "Quest minimum level:", "Rare spawns and named elites:", "Item set bonuses:", "Drop chances and world drops:", "Group loot rules:", "Where a mount can be used:", "Unique items:", "Crafting cooldowns:", "Profession specializations:",
	"Class reagents, soul shards, totems and rituals:", "Armor kits:", "Warlock minions:", "Stances, auras, blessings and shapeshift forms:", "Jewelcrafting and prospecting:", "Racial traits:", "Languages:", "Hunter pets, diet, abilities and taming:",
	"Weapon skill levels:", "Weapon choice by class and spec:", "Combat ratings and caps:", "Mitigation and avoidance:", "Capital city services:", "Escort quests:", "Starting areas:", "Faction leaders:", "Bank rules:", "Trade window:", "Vendor rules:", "Guild:", "Duels:", "PvP flagging and sanctuaries:", "World PvP objectives:", "Battlegrounds:", "Honor and PvP ranks:", "Arenas:", "Heirlooms:", "Shaman weapon imbues:", "Trinkets and on-use item cooldowns:", "Tracking abilities:", "Movement speed effects:", "Potions, elixirs and flasks:", "Engraving runes:"}

// fishingGuideAsk is a question about fishing the data holds nothing on beyond a few zones' catches: the skill a zone or a catch needs, the best place, a pool, a lure or bait, a bite.
var fishingGuideAsk = regexp.MustCompile(`(?i)\b(?:skill|levels?|pools?|spots?|where|zones?|best|bites?|bite time|lures?|baits?|bobbers?|baubles?|nightcrawlers?|catch\w*|casts?|poles?|rods?|worms?|attractors?|rare|bonus|minimum|required?|needs?)\b|\bfish(?:ing)? (?:in|at|from|near|around)\b|\bcan i fish\b|\bfish\b.{0,15}\b(?:live|lives|found|swim|swims|available)\b`)

// limitGuideQuestion is true for a question that gets one of those limit facts, so the model may read a guide page for what the data does not hold.
func limitGuideQuestion(text string) bool {
	if t := strings.ToLower(text); (fishWords.MatchString(t) || lureAsk.MatchString(t) && !lureNot.MatchString(t)) && fishingGuideAsk.MatchString(t) {
		return true
	}
	if groupRaidRuleAsk.MatchString(text) {
		return true // converting a party to a raid, inviting and assisting: the data holds no rule, a guide page does
	}
	facts := LimitFacts(text)
	for _, m := range limitGuideMarks {
		if strings.Contains(facts, m) && !(m == "Honor and PvP ranks:" && setPiecesAsk.MatchString(text) && !pvpPiecesWord.MatchString(text)) && !(m == "Stack size:" && !stackWord.MatchString(text)) { // how many arrows to carry is no stack size asked
			return true
		}
	}
	return false
}

// setPiecesAsk is a question of which pieces a set holds or how many: the item_sets rows answer it, so a rank set named in it (the Lieutenant Commander's Aegis) is no cue to read a guide page for honor ranks.
var setPiecesAsk = regexp.MustCompile(`(?i)\b(?:which|what|how many|list)\b[^.?!]{0,25}\bpieces\b|\bpieces\b[^.?!]{0,20}\b(?:does|has|have|are in|of the)\b`)

// pvpPiecesWord names the pieces of PvP gear in general ("which PvP pieces can a priest wear"): no set's piece list is asked, so the honor line keeps its guide page.
var pvpPiecesWord = regexp.MustCompile(`(?i)\b(?:pvp|honou?r|rank(?:ed)?) (?:pieces?|armou?r|gear|items?)\b`)

// ammoVendorWords make a question about ammunition one about where to buy it: the data holds no ammo vendor row, a guide page lists the vendors.
var ammoVendorWords = regexp.MustCompile(`(?i)\b(?:vendors?|merchants?|sold|sells?|suppliers?|purchase)\b|\bwhere\b[^.?!]{0,30}\b(?:buy|get|find|purchase|stock)\b`)

// ammoVendorAsk is true for a question about where to buy arrows, bullets or other ammunition.
func ammoVendorAsk(text string) bool {
	return ammoAsk.MatchString(text) && ammoVendorWords.MatchString(text)
}

// consumableGuideWord is a flask, elixir, potion, scroll, oil or stone: a consumable whose effect the data does not hold and a guide page does.
var consumableGuideWord = regexp.MustCompile(`(?i)\b(?:flasks?|elixirs?|potions?|scrolls?|juju|zanza|oils?|(?:sharpening|weight) ?stones?|weightstones?)\b`)

// consumableEffectGuide is true for a question of what a flask, elixir, potion, scroll or oil gives, whether it is worth using or which one to use: the data holds the item's level, binding and price and no effect
// (ConsumableFacts says so), and a guide page holds the effect. Where one is bought or how it is made, a pet's food, the potion cooldown line and the potions an herb goes into ("which potions use Briarthorn") are other questions.
func consumableEffectGuide(text string) bool {
	t := currentText(text)
	if tierHealAsk.MatchString(t) || tierManaAsk.MatchString(t) || consumableLevelOrPrice.MatchString(t) || consumableByReagent.MatchString(t) {
		return false // the potion tier line orders healing and mana potions by level, and a level or price is the item row's
	}
	return consumableGuideWord.MatchString(t) && consumableEffectAsk.MatchString(t) && !gatherNames.MatchString(t) && !raidConsumableNot.MatchString(t) && !consumablePetFood.MatchString(t) && !consumableLevelling.MatchString(t) && !potionAsk.MatchString(t)
}

// consumableByReagent asks which consumables take a material ("which potions use Briarthorn"): the recipe rows answer it, no effect is asked.
var consumableByReagent = regexp.MustCompile(`(?i)\b(?:which|what) (?:\w+ ){0,2}(?:flasks?|elixirs?|potions?|scrolls?|oils?)\b[^.?!]{0,10}\b(?:use|uses|take|takes|need|needs|require\w*|contain\w*)\b`)

// consumableLevelOrPrice asks the level, the requirement, the binding or the price of a consumable, which its item row holds.
var consumableLevelOrPrice = regexp.MustCompile(`(?i)\b(?:levels?|lvl|requires?|required|requirements?|bind\w*|bound|prices?|costs?)\b`)

// enchantPickAsk is a question of which enchant is best or which to put on a slot or for a class: the data holds each Enchanting formula and no enchant effect or ranking (the enchants line says so), and a guide page ranks them.
var enchantPickAsk = regexp.MustCompile(`(?i)\b(?:best|better|good|great|top|recommended|worth)\s+(?:\w+\s+){0,3}enchants?\b|\b(?:which|what)\s+(?:\w+\s+){0,3}enchants?\b[^.?!]{0,30}\b(?:should|to (?:use|get|put)|do i|for)\b|\bwhat should i enchant\b|\benchants?\b[^.?!]{0,20}\b(?:should i|to (?:use|get|put))\b`)

// enchantPickNot is a question of an enchant formula (its skill, trainer, materials, cost or slot), which the recipe rows answer.
var enchantPickNot = regexp.MustCompile(`(?i)\b(?:skill|formulas?|learn\w*|trainers?|materials?|reagents?|costs?|price|recipes?|rods?|slot is|which slot|what slot|disenchant\w*)\b`)

// enchantPickGuide is true for a question of which enchant to use, so the model may read a guide page for what the data does not rank.
func enchantPickGuide(text string) bool {
	t := currentText(text)
	return enchantPickAsk.MatchString(t) && !enchantPickNot.MatchString(t) && !gemBag.MatchString(t)
}
