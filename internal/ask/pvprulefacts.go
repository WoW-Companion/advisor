package ask

import "regexp"

// duelAsk is a question about duelling another player: how to challenge, the range and boundary, who may duel whom, what a duel costs or gives.
var duelAsk = regexp.MustCompile(`(?i)\bduel(?:s|ed|ing|ling|led|ist|ists)?\b`)

// duelFact says the data holds no duel rule.
const duelFact = "Duels: the game data holds no duel rule: no way to challenge a player, no duel range or boundary, no countdown, no rule on who may duel whom (the same or the other faction, in a city, a dungeon, a battleground or an instance), " +
	"no rule on what a duel costs or gives (durability, honor, reputation, experience, a death or a lost fight), no effect on pets, buffs, cooldowns or resources, and no spell, item or quest that starts a duel. " +
	"Say so; give no range, penalty, reward or restriction from memory; only a guide page that was read may. A duel is no honorable kill, and the honor line says what the data holds of honor."

// pvpFlagAsk is a question about the PvP flag and where players may attack each other: switching the flag on or off, how long it lasts, what flags a player, sanctuaries and safe towns, PvP and PvE
// servers, and which zones or towns allow PvP combat.
var pvpFlagAsk = regexp.MustCompile(`(?i)\bpvp\b[^.?!]{0,25}\b(?:flags?|flagged|flagging|timers?|status|toggle\w*|switch\w*|enabled?|disabled?)\b|\b(?:flags?|flagged|flagging|unflag\w*|toggle\w*|turn(?:ed|ing)? (?:on|off)|switch\w* (?:on|off))\b[^.?!]{0,30}\bpvp\b|` +
	`\b(?:flag(?:ged|ging)?|unflag\w*) (?:for|as|to) (?:pvp|war|combat|player combat)\b|\bsanctuar(?:y|ies)\b|\b(?:pvp|player[- ]vs[- ]player) (?:zones?|areas?|towns?|servers?|realms?|combat zones?)\b|\b(?:pve|rp|rp-pvp)(?: realm| server)\b|\b(?:pvp|pve) or (?:pve|pvp)\b|` +
	`\b(?:ffa|free[- ]for[- ]all) (?:pvp|zones?|areas?|arena|combat)\b|\bsafe\b[^.?!]{0,25}\b(?:pvp|from (?:other )?players?|from (?:the )?(?:horde|alliance))\b|` +
	`\b(?:can|could|will|do|does|am|would|may)\b[^.?!]{0,30}\b(?:attacked|killed|ganked|griefed|jumped)\b[^.?!]{0,25}\b(?:in|inside|within|at)\b[^.?!]{0,12}\b(?:cit(?:y|ies)|towns?|capitals?|inns?|ratchet|booty bay|gadgetzan|everlook|shattrath|stormwind|orgrimmar|ironforge|undercity|darnassus|thunder bluff|sanctuar\w+)\b`)

// pvpFlagFact says the data holds no PvP flag, flag timer, sanctuary or PvP zone rule.
const pvpFlagFact = "PvP flagging and sanctuaries: the game data holds no PvP flag and no flag timer (how a player is flagged or unflagged, whether helping or attacking a flagged player flags another, how long the flag lasts after combat), " +
	"no sanctuary, safe town or inn list (which cities or towns bar combat between players), no PvP, contested or free-for-all flag on a zone and no server type (normal, PvP or roleplaying); " +
	"ui_maps and areas hold a name, a map type and a parent and no PvP column. Say so; give no timer, list of safe towns or zone rule from memory; only a guide page that was read may. " +
	"Which side a zone belongs to is the zone territory line's, and what honor is the honor line's."

// worldPvPAsk is a question about world PvP: the objectives players fight over in a zone (the towers of the Eastern Plaguelands, the Silithus Silithyst, the Hellfire, Zangarmarsh and Terokkar towers, Halaa, Wintergrasp,
// Tol Barad), what holding one gives, and the open-world fights between towns.
var worldPvPAsk = regexp.MustCompile(`(?i)\bworld ?pvp\b|\bpvp objectives?\b|\bpvp (?:towers?|events?|buffs?|quests?|dailies)\b|\bhalaa\b|\bsilithyst\b|\bwintergrasp\b|\btol barad\b|` +
	`\b(?:silithus|eastern plaguelands|epl|hellfire(?: peninsula)?|zangarmarsh|terokkar(?: forest)?|nagrand|stranglethorn(?: vale)?|stv|alterac|hillsbrad)\b[^.?!]{0,40}\b(?:pvp|towers?|objectives?|captur\w+|control\w*|holding|hold|flags?|buffs?|silithyst|southwind|twilight|world fights?)\b|` +
	`\b(?:captur\w+|holding|control\w*|defend\w*)\b[^.?!]{0,25}\b(?:towers?|villages?|halaa|graveyards?|the (?:horde|alliance) (?:towers?|bases?))\b|\b(?:towers?)\b[^.?!]{0,25}\b(?:captur\w+|control\w*|pvp|buffs?|objectives?)\b|` +
	`\b(?:tarren mill|southshore)\b[^.?!]{0,30}\b(?:vs\.?|versus|battles?|raids?|pvp|fights?|wars?)\b|` +
	`\bhellfire fortifications?\b|\b(?:twin spire ruins|spirit towers|bone wastes towers?|eastern plaguelands towers?|plaguewood tower|northpass tower|eastwall tower|crown guard tower|silithyst (?:bulge|hive)s?)\b|` +
	// holding or taking a zone's objective, the sides fighting over towers or villages, and a fight in the open world
	`\b(?:holding|holds?|held|owning|capturing|winning|taking)\b[^.?!]{0,20}\b(?:silithus|eastern plaguelands|epl|hellfire(?: peninsula)?|zangarmarsh|terokkar(?: forest)?|nagrand)\b|` +
	`\b(?:fight\w*|battl\w*|war|wars|contest\w*|compet\w*)\b[^.?!]{0,25}\b(?:over|for)\b[^.?!]{0,20}\b(?:towers?|villages?|objectives?|graveyards?)\b|` +
	`\bopen[- ]world\b[^.?!]{0,25}\b(?:pvp|fights?|battles?)\b|\b(?:pvp|fights?|battles?)\b[^.?!]{0,30}\bopen[- ]world\b|\boutdoor pvp\b`)

// worldPvPFact says the data holds no world PvP objective.
const worldPvPFact = "World PvP objectives: the game data holds no world PvP objective, tower, village or capture point, no control or capture rule (how an objective is taken, held or lost), no buff, quest or reward for holding one, " +
	"no zone event and no Silithyst, mark or token an objective pays, and no row that names a zone as one fought over by the two sides. Say so; give no objective, timer, buff or reward from memory; only a guide page that was read may. " +
	"What the data does hold is a zone's name, map type and parent (ui_maps), the creatures and quests in it and, for a raid or dungeon in the zone, its entrance zone, level range and group size; honor is the honor line's."

// arenaAsk is a question about the PvP arena: the arena teams and brackets (2v2, 3v3, 5v5), the rating and points, the season and its gear, the queue and the arena maps. A place named an arena that is no PvP
// arena (the Gurubashi Arena, the arena of Blackrock Spire or Dire Maul, the Ring of Blood) is no such question.
var arenaAsk = regexp.MustCompile(`(?i)\b(?:arena (?:points?|teams?|ratings?|seasons?|brackets?|matches|match|queues?|gear|weapons?|rewards?|titles?|battlegear|skirmish\w*|tokens?|vendors?|masters? of)|(?:rated|ranked|pvp|skirmish) arenas?|arenas? (?:pvp|gear|sets?|weapons?))\b|` +
	`\b(?:2v2|3v3|5v5|2s|3s|5s)\b[^.?!]{0,30}\b(?:arena|rating|team|bracket|queue|matches?)\b|\b(?:gladiator|duelist|rival|challenger|merciless|vengeful|brutal)\b[^.?!]{0,25}\b(?:gear|set|weapons?|armou?r|shoulders|title|season)\b|` +
	`\b(?:is|are|was|were|does|do|will|can|could)\b[^.?!]{0,25}\b(?:there|have|has|get|got|exist\w*|available)\b[^.?!]{0,25}\barenas?\b|\b(?:join|queue|enter|play|do|start|form|create|make|sign up for|where is|where are)\b[^.?!]{0,20}\b(?:an |the |a |any )?(?:pvp |rated |ranked )?arenas?\b`)

// arenaNot is an arena that is a place or a fight of the open world or a dungeon, no PvP arena.
var arenaNot = regexp.MustCompile(`(?i)\b(?:gurubashi|dire maul|blackrock|brawl'?gar|ring of blood|arena of (?:annihilation|blood)|colosseum|mushgog|the arena (?:in|of|at))\b`)

// arenaFact says the data holds no arena row.
const arenaFact = "Arenas: the game data holds no PvP arena: no arena map or bracket (2v2, 3v3, 5v5), no team, rating, arena point or season, no arena-only gear, weapon or title, no queue or entry rule and no row that says whether the arena exists in this game. " +
	"The dataset's battleground maps are named in ui_maps and nothing else of PvP is held. Say so; give no rating, point cost, season, reward or entry level from memory, and do not say arenas exist or do not; only a guide page that was read may."

// heirloomAsk is a question about heirloom items: gear that scales with the wearer's level, bonus experience while leveling, an heirloom chest or vendor, an heirloom upgrade.
var heirloomAsk = regexp.MustCompile(`(?i)\bheirlooms?\b`)

// heirloomFact says the data holds no heirloom item.
const heirloomFact = "Heirlooms: the game data holds no heirloom item: no item row of the heirloom quality (the quality column holds none above epic), no scaling rule (gear that grows with the wearer's level), no bonus experience, no heirloom vendor, chest or upgrade, and no row that says whether heirlooms exist in this game. " +
	"Say so; give no stat, level range, experience bonus or price from memory, and do not say heirlooms exist or do not; only a guide page that was read may. Where the data does hold a level-matched answer is the gear lines (the best piece for a level) and the experience lines (what a level needs)."
