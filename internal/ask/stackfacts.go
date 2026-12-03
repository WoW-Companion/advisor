package ask

import "regexp"

// The game data holds a trinket, a mana gem, a tracking spell and a speed spell as an item row or a class_spells row (name, rank, level), and nothing of what they do: no on-use effect, no cooldown, no shared
// cooldown with a potion or another trinket, no tracking rule, no movement speed. A question about one gets the line that says so, and the model may read a guide page for the rest.

// onUseItemName is an item whose use is a cooldown: a trinket, a PvP insignia, a mana gem or a named on-use trinket.
const onUseItemName = `(?:trinkets?|insignias?(?: of the (?:alliance|horde))?|mana (?:agate|jade|citrine|ruby)s?|earthstrike|zandalarian hero (?:medallion|charm)|blackhand'?s breadth|hand of justice|jom gabbar|badge of the swarmguard|diamond flask|kiss of the spider|slayer'?s crest|darkmoon card)`

// onUseWord is the wording of a question about an on-use item's cooldown, what it shares one with, whether it works under crowd control or after death, or what it does.
const onUseWord = `(?:cool ?downs?|shares?|shared|sharing|on-?use|activat\w+|procs?|how long|duration|charges?|resets?|stunned|silenced|feared|rooted|polymorphed|crowd control|breaks?|frees?|same time|at once|together|both|effects?|trigger\w*|stack\w*|global)`

// trinketUseAsk is a question about a trinket's, an insignia's or a mana gem's cooldown, its shared cooldown, its on-use effect, or whether it works while stunned or after a death. A question about the best trinket,
// where one drops or what a class may wear is the gear lines'.
var trinketUseAsk = regexp.MustCompile(`(?i)\b` + onUseItemName + `\b[^.?!]{0,60}\b` + onUseWord + `\b|\b` + onUseWord + `\b[^.?!]{0,40}\b` + onUseItemName + `\b|` +
	`\bwhat (?:does|do|is)\b[^.?!]{0,30}\b(?:insignia of the (?:alliance|horde)|pvp trinkets?|on-?use trinkets?)\b|\b(?:insignia of the (?:alliance|horde)|pvp trinkets?)\b[^.?!]{0,20}\b(?:do|does)\b\s*[?.!]*\s*$`)

// trinketFact says the data holds no on-use effect or cooldown for a trinket or a mana gem.
const trinketFact = "Trinkets and on-use item cooldowns: the game data holds a trinket, a PvP insignia or a mana gem only as an item row (name, item level, binding, slot, vendor price and the stats it carries) and the spell that conjures a gem as a class_spells row (name and level): " +
	"no on-use or proc effect, no cooldown, no shared cooldown with a potion, a Healthstone, an engineering device or another trinket, no rule on whether one works while stunned, feared or silenced or whether its cooldown holds through death or a log out, and no charge count. " +
	"Say so; give no cooldown, duration or sharing rule from memory; only a guide page that was read may. What the data does hold is the item's level, binding, slot and vendor price."

// levelAsk is a question for the level a spell is learned at, which the spell level line answers.
var levelAsk = regexp.MustCompile(`(?i)\b(?:levels?|lvl|learn\w*|train\w*|teach\w*|unlock\w*)\b`)

// trackingSpell names a tracking spell: a hunter's Track, a paladin's or warlock's Sense, or a gathering profession's Find.
const trackingSpell = `(?:track(?:ing)? (?:beasts?|humanoids?|undead|hidden|elementals?|demons?|giants?|dragonkin|mechanicals?|herbs?|minerals?|ore|treasure|fish)|find (?:herbs|minerals|treasure|fish)|sense (?:undead|demons?))`

// trackingAsk is a question about a tracking ability: what one shows, how many a character can have on at once, which class or profession has one, or whether it shows on the minimap.
var trackingAsk = regexp.MustCompile(`(?i)\btracking (?:abilit\w+|spells?|skills?|buffs?|icons?|types?|options?|modes?)\b|\b(?:two|2|both|more than one|multiple|several)\b[^.?!]{0,25}\b(?:tracking|track\w*)\b|` +
	`\btracking\b[^.?!]{0,40}\b(?:minimap|at once|same time|together|stack\w*|switch\w*|cancel\w*|replace\w*|shows?|display\w*|range|which)\b|` +
	`\b` + trackingSpell + `\b[^.?!]{0,60}\b(?:does|do|work\w*|show\w*|minimap|at once|same time|together|stack\w*|replace\w*|range|cooldown|mana|costs?|last\w*|duration|how|which|why|detect\w*|reveal\w*|stealth\w*|classes|class|professions?)\b|` +
	`\bwhat (?:does|do|is)\b[^.?!]{0,10}\b` + trackingSpell + `\b|\bwhich\b[^.?!]{0,30}\b(?:professions?|classes)\b[^.?!]{0,30}\btrack\w*\b|\b(?:herbs?|minerals?|ore|treasure|fish)\b[^.?!]{0,30}\bon (?:the )?minimap\b|` +
	`\btrack\w* (?:herbs?|minerals?|ore|fish|treasure|nodes?)\b`)

// trackingFact says the data holds no tracking rule.
const trackingFact = "Tracking abilities: the game data holds the hunter's Track spells and the warlock's Sense Demons as class_spells rows (name and the level each is learned at) and nothing of what a tracking spell does: no effect, no range, no cost, no rule on how many can be active at once or what replaces what, " +
	"no minimap rule, and no row for the gathering professions' Find Herbs, Find Minerals, Find Fish or Find Treasure (a profession's tracking is no class_spells row, so no skill or level to get it) or for the paladin's Sense Undead. " +
	"Say so; name no tracking limit, range or profession rule from memory; only a guide page that was read may. What the data does hold is the level each of those class spells is learned at."

// moveSpeedName is a spell, form or item that changes how fast a character moves.
const moveSpeedName = `(?:travel form|aspect of the (?:cheetah|pack)|sprint|ghost wolf|swiftness potions?|potions? of swiftness|speed (?:potions?|boots|enchants?)|mithril spurs|carrot on a stick|run(?:ning)? speed|movement speed|move(?:ment)? speed (?:buffs?|boosts?|effects?))`

// moveSpeedAsk is a question about how much faster a speed spell, form or potion makes a character, how long it lasts or whether two speed effects stack.
var moveSpeedAsk = regexp.MustCompile(`(?i)\b` + moveSpeedName + `\b[^.?!]{0,60}\b(?:speed|fast|faster|%|percent|stack\w*|how much|increase\w*|boost\w*|last\w*|duration|cooldown|combine\w*|slow\w*|break\w*|cancel\w*|in combat)\b|` +
	`\b(?:how (?:fast|much faster)|speed|faster)\b[^.?!]{0,40}\b` + moveSpeedName + `\b|\bstack\w*\b[^.?!]{0,40}\b` + moveSpeedName + `\b`)

// moveSpeedFact says the data holds no movement speed.
const moveSpeedFact = "Movement speed effects: the game data holds Travel Form, Aspect of the Cheetah, Aspect of the Pack, Ghost Wolf and Sprint only as class_spells rows (name, rank and level) and a swiftness potion or speed item only as an item row: " +
	"no speed percentage, no duration, no cooldown, and no rule on whether two speed effects, a mount and a form, or a potion and a spell stack, replace one another or break in combat. " +
	"Say so; give no speed percentage, duration or stacking rule from memory; only a guide page that was read may. What the data does hold is the level each spell is learned at."

// totemStackAsk is a question whether two named totems stack, which the class reagent line (a totem's effect and what it stacks with) answers, no item stack.
var totemStackAsk = regexp.MustCompile(`(?i)\b(?:\w+ totems?)\b[^.?!]{0,40}\bstack\w*\b|\bstack\w*\b[^.?!]{0,40}\b\w+ totems?\b`)
