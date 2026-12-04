package ask

import "regexp"

// The wordings of the character basics questions (a race's traits, where a race starts, how a broken item is fixed, how far a weapon skill goes, which language a race speaks) that the lines for them
// (racialAsk, startAreaQuestion, repairAsk, weaponRankAsk, languageAsk) did not catch: each is joined to its line's own pattern, so the line they add is the one that already says what the data holds.

// racialMore is a race asked for its perks, advantages or benefits, which race breaks a stun or resists a school, which race to pick for a class, and whether being of a race helps against a fear, a poison or a school.
const racialMore = `\b(?:perks?|advantages?|benefits?|passives?|traits?)\b[^.?!]{0,30}\b` + raceNames + `\b|\b` + raceNames + `\b[^.?!]{0,30}\b(?:advantages?|benefits?|traits?)\b` +
	`|\b(?:which|what)\b[^.?!]{0,10}\braces?\b[^.?!]{0,40}\b(?:resist\w*|stuns?|fears?|roots?|skill|swords?|axes?|maces?|guns?|bows?|break\w*|bonus\w*|passives?|extra|immun\w+|breath\w*|swim\w*|under ?water|stealth\w*|regenerat\w*)\b` +
	`|\b(?:pick|choose|play|roll|go|be)\b[^.?!]{0,12}\b` + raceNames + `\b[^.?!]{0,25}\b(?:or|vs\.?|versus|over)\b[^.?!]{0,12}\b` + raceNames + `\b[^.?!]{0,25}\bfor (?:a |an |my |the )?(?:warriors?|paladins?|hunters?|rogues?|priests?|shamans?|mages?|warlocks?|druids?)\b` +
	`|\b` + raceNames + `\b[^.?!]{0,30}\b(?:help|helps|helpful|immune|immunity|resist\w*|protect\w*|against|break\w*|frees?|cures?)\b[^.?!]{0,25}\b(?:fears?|charm\w*|sleep|stuns?|roots?|poisons?|diseases?|snares?|slows?|silence\w*|frost|fire|nature|shadow|arcane|magic)\b`

// startAreaMore are the other ways to ask where a race begins: where a new character spawns or appears, the zone of level 1 for a race.
var startAreaMore = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,25}\b(?:spawn\w*|appear\w*|wake\w* up|land|arrive\w*|show up|begin\w*|start\w*)\b[^.?!]{0,40}\b(?:make|making|create|creating|roll|rolling|new|first)\b[^.?!]{0,20}\b` + raceWord + `\b`),
	regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,25}\bnew\b[^.?!]{0,20}\b` + raceWord + `\b[^.?!]{0,25}\b(?:appear\w*|spawn\w*|start\w*|begin\w*|show up|arrive\w*|wake\w* up|land)\b`),
	regexp.MustCompile(`(?i)\b(?:zones?|areas?)\b[^.?!]{0,20}\b(?:level (?:1|one)|lvl ?1|new|first)\b[^.?!]{0,20}\b` + raceWord + `\b|\b(?:level (?:1|one)|lvl ?1)\b[^.?!]{0,20}\b(?:zones?|areas?)\b[^.?!]{0,20}\b` + raceWord + `\b`),
	// leaving a start area, a race asked whether it may start somewhere, whether races share a start
	regexp.MustCompile(`(?i)\b(?:after|leaving|leave|done with|finished with|outgrow\w*)\b[^.?!]{0,25}\b` + startAreaName + `\b`),
	regexp.MustCompile(`(?i)\b(?:can|could|may)\b[^.?!]{0,25}\b` + raceWord + `\b[^.?!]{0,20}\b(?:start|begin)\w*\b[^.?!]{0,20}\bin\b`),
	regexp.MustCompile(`(?i)\b(?:do|does|are|is)\b[^.?!]{0,30}\b` + raceWord + `\b[^.?!]{0,30}\b(?:start|begin)\w*\b[^.?!]{0,25}\b(?:same|different|together|apart|zone|area|place|town|city)\b`),
}

// repairMore is a broken item's red icon without a verb, an item asked to be fixed or mended.
const repairMore = `\b(?:gear|armou?r|items?|equipment|weapons?)\b[^.?!]{0,8}\b(?:all |completely |totally )?red\b|\b(?:fix|fixed|fixing|mend|mended|mending)\b[^.?!]{0,20}\b(?:my |the |your )?(?:` + repairPiece + `)\b|` +
	`\b(?:` + repairPiece + `)\b[^.?!]{0,12}\b(?:fixed|mended)\b`

// repairPiece are the pieces of gear a player asks to have fixed or mended: the gear in general and a piece by its name ("fix my robe").
const repairPiece = `gear|armou?r|items?|equipment|weapons?|robes?|boots|helm(?:et)?s?|shields?|cloaks?|gloves|gauntlets|belts?|pants|leggings|breastplate|chestpiece|shoulders|bracers`

// repairBotAsk is an engineering repair bot, a device of its own and no vendor's repair.
var repairBotAsk = regexp.MustCompile(`(?i)\brepair ?bots?\b`)

// weaponRankMore is a weapon skill asked how high it is capped or maxed, or how to raise it in the words "level my axes skill", "increase my skill with swords" and "skill points for weapons".
const weaponRankMore = `\b(?:sword|axe|mace|dagger|bow|gun|staff|polearm|crossbow|unarmed|defense|fist|thrown|wand)s?\b[^.?!]{0,10}\bskills?\b[^.?!]{0,30}\b(?:capped|maxed|limited|limit)\b|` +
	`\b(?:level|raise|increase|improve|boost|grow|build)\w*\b[^.?!]{0,15}\b(?:sword|axe|mace|dagger|bow|gun|staff|polearm|crossbow|unarmed|fist|thrown|wand)s?\b[^.?!]{0,6}\bskills?\b|\b(?:raise|increase|improve|level|boost)\w*\b[^.?!]{0,15}\bskills?\b[^.?!]{0,15}\b(?:with|for|in|on|of)\b[^.?!]{0,12}\b(?:sword|axe|mace|dagger|bow|gun|staff|polearm|crossbow|unarmed|fist|thrown|wand|weapon)s?\b|\bskill (?:points?|levels?)\b[^.?!]{0,12}\b(?:for|with|in|on|of)\b[^.?!]{0,10}\bweapons?\b`

// languageMore is a race asked what it speaks, one race asked to understand another, the other faction's chat that cannot be read, and the two factions asked to talk.
const languageMore = `\b(?:what|which)\b[^.?!]{0,20}\b` + raceNames + `\b[^.?!]{0,15}\b(?:speaks?|speaking|talks?)\b|\b(?:what|which)\b[^.?!]{0,20}\b(?:speaks?|speaking|talks?)\b[^.?!]{0,20}\b` + raceNames + `\b` +
	`|\b` + raceNames + `\b[^.?!]{0,15}\bunderstand\w*\b[^.?!]{0,15}\b` + raceNames + `\b` +
	`|\b(?:read|see|understand|hear|make out)\b[^.?!]{0,25}\b(?:alliance|horde|other faction|opposite faction|enemy faction)\b[^.?!]{0,15}\b(?:say|says|said|type|typing|write|writing|chat|talk\w*)\b` +
	`|\b(?:horde|alliance)\b[^.?!]{0,20}\b(?:and|with|or)\b[^.?!]{0,10}\b(?:horde|alliance)\b[^.?!]{0,25}\b(?:talk|speak|chat|communicate|whisper|understand)\w*\b`
