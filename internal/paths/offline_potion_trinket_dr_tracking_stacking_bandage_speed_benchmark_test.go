package paths_test

import "testing"

// The offline shared cooldown and stacking benchmark: what the advisor puts in front of the model when a player asks whether potions or trinkets share a cooldown, how diminishing returns group crowd control,
// what a tracking ability shows and how many can be on at once, whether two buffs or debuffs stack, what a bandage and the Recently Bandaged debuff allow, or how fast a mount, a form or a speed spell is, beside
// the dataset (items: name, level, binding, slot, price; class_spells: a spell's name, rank and level) and the guides (the Forever guides the earlier benchmarks cite: no page was read for this run), with no network.
// The dataset holds no cooldown, shared cooldown, diminishing returns category, tracking rule, stacking rule, bandage heal or movement speed. A question about one of those gets the line that says so, no figure from
// memory, and a guide page the model may read (ask.GuideLookup); a question for a level gets the level from class_spells. A game value the dataset lacks is marked "(data)". A row marked "before" gave the model no
// line, a wrong one, or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ptPotSrc    = "dataset items (potion rows: name, level, binding, price; no cooldown, category or effect column); guides: potion and elixir cooldowns, sharing and stacking are guide values"
	ptTrinkSrc  = "dataset items (trinket, insignia and mana gem rows: name, level, binding, slot, price, stats; no on-use effect, cooldown or shared cooldown) and class_spells (Conjure Mana Ruby, Conjure Mana Agate: name, level); guides: trinket and gem cooldowns are guide values"
	ptDRSrc     = "dataset class_spells (Polymorph, Sap, Kidney Shot, Hammer of Justice, Freezing Trap: name, rank, level); no crowd control type, diminishing returns category, reset time or immunity; guides: the categories and the reset are guide values"
	ptTrackSrc  = "dataset class_spells (hunter Track Beasts, Humanoids, Undead, Hidden, Elementals, Demons, Giants, Dragonkin; warlock Sense Demons: name and level; no Sense Undead, Find Herbs, Find Minerals, Find Fish or Find Treasure row); no tracking effect or limit; guides: tracking rules are guide values"
	ptStackSrc  = "dataset class_spells (Power Word: Fortitude, Mark of the Wild, Arcane Intellect, curses, seals, Sunder Armor: name, rank, level); no buff or debuff slot, stack or overwrite rule; guides: what stacks and what replaces what are guide values"
	ptBandSrc   = "dataset items (bandage rows: name, binding, price) and recipes (the skill each is learned at); no heal amount, channel time, Recently Bandaged rule or target rule; guides: bandage rules are guide values"
	ptSpeedSrc  = "dataset items (mount rows: required level, binding) and class_spells (Travel Form, Aspect of the Cheetah, Aspect of the Pack, Ghost Wolf, Sprint: name, rank, level); no speed percentage or stacking rule; guides: speeds and what stacks are guide values"
	ptQuietSrc  = "no such question: the trinket, tracking and speed lines must not be added"
	ptPotHead   = "Potions, elixirs and flasks:"
	ptTrinkHead = "Trinkets and on-use item cooldowns:"
	ptDRHead    = "Crowd control and diminishing returns:"
	ptTrackHead = "Tracking abilities:"
	ptDurHead   = "Buff and debuff durations:"
	ptBandHead  = "First Aid bandages:"
	ptRideHead  = "Riding and mounts:"
	ptSpeedHead = "Movement speed effects:"
	ptStanceHd  = "Stances, auras, blessings and shapeshift forms:"
	ptStackHead = "Stack size:"
	ptLvl       = "Class spell levels (class_spells:"
)

// TestOfflineBenchmarkPotionTrinketCooldowns: potion, trinket, insignia and mana gem cooldowns and what they share.
func TestOfflineBenchmarkPotionTrinketCooldowns(t *testing.T) {
	rsbRun(t, "potion-trinket-cooldown", "Offline potion and trinket cooldowns", []swCase{
		{q: "Do health potions and mana potions share a cooldown?", class: "MAGE", dir: "usability_snapshot", want: []string{ptPotHead, "no potion cooldown (shared or per potion)"}, guide: 1, data: "the dataset holds no potion cooldown", game: "potions share one cooldown: a guide value", src: ptPotSrc, before: true},
		{q: "Can I use a healing potion and a mana potion at the same time?", dir: "usability_snapshot", want: []string{ptPotHead}, guide: 1, data: "the dataset holds no potion cooldown", game: "one potion at a time: a guide value", src: ptPotSrc, before: true},
		{q: "What is the cooldown on a Major Healing Potion?", dir: "usability_snapshot", want: []string{ptPotHead}, not: []string{ptTrinkHead}, guide: 1, data: "the dataset holds no potion cooldown", game: "a potion's cooldown is a guide value", src: ptPotSrc, before: true},
		{q: "Can I drink a potion right after using a healthstone?", class: "PRIEST", dir: "usability_snapshot", want: []string{ptPotHead}, guide: 1, data: "the dataset holds no shared cooldown", game: "a Healthstone and a potion have their own cooldowns: a guide value", src: ptPotSrc, before: true},
		{q: "Do flasks and elixirs share a cooldown?", dir: "usability_snapshot", want: []string{ptPotHead}, guide: 1, data: "the dataset holds no elixir rule", game: "an elixir has no cooldown but a duration: a guide value", src: ptPotSrc, before: true},
		{q: "Do trinkets share a cooldown with each other?", dir: "usability_snapshot", want: []string{ptTrinkHead, "no shared cooldown with a potion"}, not: []string{"Spell cooldowns, costs and cast times:"}, guide: 1, data: "the dataset holds no trinket cooldown", game: "on-use trinkets share a cooldown: a guide value", src: ptTrinkSrc, before: true},
		{q: "Can I use two trinkets at the same time?", dir: "usability_snapshot", want: []string{ptTrinkHead}, guide: 1, data: "the dataset holds no trinket cooldown", game: "two trinkets may be worn; their use shares a cooldown: a guide value", src: ptTrinkSrc, before: true},
		{q: "What is the cooldown of the Insignia of the Horde?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptTrinkHead}, not: []string{"Spell cooldowns, costs and cast times:"}, guide: 1, data: "the dataset holds no insignia cooldown", game: "the insignia's cooldown is a guide value", src: ptTrinkSrc, before: true},
		{q: "Can I use my PvP trinket while stunned?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptTrinkHead, "stunned, feared or silenced"}, guide: 1, data: "the dataset holds no trinket effect", game: "the PvP trinket frees a player from a stun: a guide value", src: ptTrinkSrc, before: true},
		{q: "What does the Insignia of the Alliance do?", dir: "usability_snapshot", want: []string{ptTrinkHead}, guide: 1, data: "the dataset holds no trinket effect", game: "an on-use effect: a guide value", src: ptTrinkSrc, before: true},
		{q: "Does the Blackhand's Breadth trinket share a cooldown with potions?", dir: "usability_snapshot", want: []string{ptTrinkHead, ptPotHead}, guide: 1, data: "the dataset holds no shared cooldown", game: "a trinket and a potion do not share a cooldown: a guide value", src: ptTrinkSrc, before: true},
		{q: "How long is the cooldown on Mana Ruby?", class: "MAGE", dir: "usability_snapshot", want: []string{ptTrinkHead}, not: []string{"Spell cooldowns, costs and cast times:"}, guide: 1, data: "the dataset holds no gem cooldown", game: "a mana gem's cooldown is a guide value", src: ptTrinkSrc, before: true},
		{q: "Does Mana Ruby share a cooldown with mana potions?", class: "MAGE", dir: "usability_snapshot", want: []string{ptTrinkHead, ptPotHead}, guide: 1, data: "the dataset holds no shared cooldown", game: "a gem and a potion have their own cooldowns: a guide value", src: ptTrinkSrc, before: true},
		{q: "Does a trinket cooldown reset when I die?", dir: "usability_snapshot", want: []string{ptTrinkHead}, guide: 1, data: "the dataset holds no cooldown rule", game: "a cooldown's behaviour through death is a guide value", src: ptTrinkSrc, before: true},
		{q: "How long is the cooldown on Earthstrike?", dir: "usability_snapshot", want: []string{ptTrinkHead}, guide: 1, data: "the dataset holds no trinket cooldown", game: "a named trinket's cooldown is a guide value", src: ptTrinkSrc, before: true},
	})
}

// TestOfflineBenchmarkSharedDiminishingCategories: crowd control categories, the reset and immunity.
func TestOfflineBenchmarkSharedDiminishingCategories(t *testing.T) {
	rsbRun(t, "diminishing-returns", "Offline diminishing returns", []swCase{
		{q: "How do diminishing returns work?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptDRHead, "no diminishing returns category or reset time"}, guide: 1, data: "the dataset holds no diminishing returns rule", game: "each repeat is shorter until immune: a guide value", src: ptDRSrc},
		{q: "Do stuns and incapacitates share diminishing returns?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptDRHead}, guide: 1, data: "the dataset holds no category", game: "the categories are a guide value", src: ptDRSrc},
		{q: "How long until diminishing returns reset?", class: "MAGE", dir: "usability_snapshot", want: []string{ptDRHead}, guide: 1, data: "the dataset holds no reset time", game: "the reset time is a guide value", src: ptDRSrc},
		{q: "What spells share a diminishing return category with Sap?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptDRHead}, guide: 1, data: "the dataset holds no category", game: "a spell's category is a guide value", src: ptDRSrc},
		{q: "What is the diminishing returns category of Freezing Trap?", class: "HUNTER", dir: "usability_snapshot", want: []string{ptDRHead}, guide: 1, data: "the dataset holds no category", game: "a spell's category is a guide value", src: ptDRSrc},
		{q: "Do Hammer of Justice and Kidney Shot share diminishing returns?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptDRHead}, guide: 1, data: "the dataset holds no category", game: "both are stuns: a guide value", src: ptDRSrc},
		{q: "Do silences have diminishing returns?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptDRHead}, guide: 1, data: "the dataset holds no category", game: "the categories are a guide value", src: ptDRSrc},
		{q: "How many times can I polymorph before the target is immune?", class: "MAGE", dir: "usability_snapshot", want: []string{ptDRHead, ptLvl}, guide: 1, data: "the dataset holds no diminishing returns rule", game: "class_spells Polymorph ranks 1 to 4; the repeat limit is a guide value", src: ptDRSrc, before: true},
	})
}

// TestOfflineBenchmarkTracking: the tracking abilities of a hunter, a warlock, a paladin and the gathering professions.
func TestOfflineBenchmarkTracking(t *testing.T) {
	rsbRun(t, "tracking", "Offline tracking abilities", []swCase{
		{q: "What does Track Humanoids do?", class: "HUNTER", dir: "usability_snapshot", want: []string{ptTrackHead, "no effect, no range"}, guide: 1, data: "the dataset holds no tracking effect", game: "it shows humanoids near the player on the minimap: a guide value", src: ptTrackSrc, before: true},
		{q: "Can I use two tracking abilities at once?", class: "HUNTER", dir: "usability_snapshot", want: []string{ptTrackHead, "how many can be active at once"}, guide: 1, data: "the dataset holds no tracking limit", game: "one tracking ability at a time: a guide value", src: ptTrackSrc, before: true},
		{q: "Can I find herbs and minerals at the same time?", class: "DRUID", dir: "usability_snapshot", want: []string{ptTrackHead}, guide: 1, data: "the dataset holds no tracking limit", game: "a gathering tracking spell replaces another: a guide value", src: ptTrackSrc, before: true},
		{q: "How do I track herbs with Find Herbs?", class: "DRUID", dir: "usability_snapshot", want: []string{ptTrackHead, "no row for the gathering professions' Find Herbs"}, guide: 1, data: "the dataset holds no Find Herbs row", game: "Herbalism teaches Find Herbs: a guide value", src: ptTrackSrc, before: true},
		{q: "What does Find Minerals do?", class: "DRUID", dir: "usability_snapshot", want: []string{ptTrackHead}, guide: 1, data: "the dataset holds no Find Minerals row", game: "Mining teaches Find Minerals: a guide value", src: ptTrackSrc, before: true},
		{q: "What does Find Treasure do?", dir: "usability_snapshot", want: []string{ptTrackHead}, guide: 1, data: "the dataset holds no Find Treasure row", game: "Find Treasure is a dwarf racial: a guide value", src: ptTrackSrc, before: true},
		{q: "Which professions give a tracking ability?", dir: "usability_snapshot", want: []string{ptTrackHead}, guide: 1, data: "the dataset holds no profession tracking row", game: "Herbalism, Mining and Fishing teach tracking: a guide value", src: ptTrackSrc, before: true},
		{q: "Does tracking show on the minimap?", class: "DRUID", dir: "usability_snapshot", want: []string{ptTrackHead, "no minimap rule"}, guide: 1, data: "the dataset holds no tracking rule", game: "tracked nodes show on the minimap: a guide value", src: ptTrackSrc, before: true},
		{q: "What does Sense Undead do?", class: "PALADIN", dir: "usability_snapshot", want: []string{ptTrackHead, "paladin's Sense Undead"}, guide: 1, data: "the dataset holds no Sense Undead row", game: "Sense Undead shows undead nearby: a guide value", src: ptTrackSrc, before: true},
		{q: "What does Sense Demons do?", class: "WARLOCK", dir: "usability_snapshot", want: []string{ptTrackHead}, guide: 1, data: "the dataset holds no tracking effect", game: "it shows demons nearby: a guide value", src: ptTrackSrc, before: true},
		{q: "Does Track Hidden show stealthed rogues?", class: "HUNTER", dir: "usability_snapshot", want: []string{ptTrackHead, "Stealth and detection:"}, guide: 1, data: "the dataset holds no tracking effect", game: "Track Hidden shows hidden units: a guide value", src: ptTrackSrc, before: true},
		{q: "What level does a hunter learn Track Beasts?", class: "HUNTER", dir: "usability_snapshot", want: []string{ptLvl, "- Track Beasts (hunter): level 1."}, not: []string{ptTrackHead}, guide: 0, game: "class_spells Track Beasts level 1", src: ptTrackSrc},
		{q: "At what level does a hunter learn Track Demons?", class: "HUNTER", dir: "usability_snapshot", want: []string{ptLvl, "- Track Demons (hunter): level 32."}, not: []string{ptTrackHead}, guide: 0, game: "class_spells Track Demons level 32", src: ptTrackSrc},
	})
}

// TestOfflineBenchmarkBuffStacking: whether two buffs, debuffs, seals, curses or totems stack.
func TestOfflineBenchmarkBuffStacking(t *testing.T) {
	rsbRun(t, "buff-stacking", "Offline buff and debuff stacking", []swCase{
		{q: "Do blessings from two paladins stack?", class: "PALADIN", dir: "usability_snapshot", want: []string{ptStanceHd}, guide: 1, data: "the dataset holds no blessing rule", game: "a blessing of one kind does not stack: a guide value", src: ptStackSrc},
		{q: "Does Mark of the Wild stack with Gift of the Wild?", class: "DRUID", dir: "usability_snapshot", want: []string{ptDurHead, "stack limit, refresh rule"}, guide: 1, data: "the dataset holds no stacking rule", game: "the stronger replaces the weaker: a guide value", src: ptStackSrc},
		{q: "Does Power Word: Fortitude stack with Prayer of Fortitude?", class: "PRIEST", dir: "usability_snapshot", want: []string{ptDurHead}, guide: 1, data: "the dataset holds no stacking rule", game: "the stronger replaces the weaker: a guide value", src: ptStackSrc},
		{q: "Can I have two Power Word: Fortitude on me?", class: "PRIEST", dir: "usability_snapshot", want: []string{ptDurHead}, guide: 1, data: "the dataset holds no stacking rule", game: "only one applies: a guide value", src: ptStackSrc, before: true},
		{q: "Do different seals stack?", class: "PALADIN", dir: "usability_snapshot", want: []string{ptDurHead}, not: []string{ptStackHead}, guide: 1, data: "the dataset holds no seal rule", game: "one seal at a time: a guide value", src: ptStackSrc, before: true},
		{q: "Can a warlock have two curses on one target?", class: "WARLOCK", dir: "usability_snapshot", want: []string{ptDurHead}, guide: 1, data: "the dataset holds no curse rule", game: "one curse of a kind per warlock: a guide value", src: ptStackSrc, before: true},
		{q: "Does the strongest buff win when two buffs overlap?", dir: "usability_snapshot", want: []string{ptDurHead}, guide: 1, data: "the dataset holds no overwrite rule", game: "the overwrite rule is a guide value", src: ptStackSrc, before: true},
		{q: "Do Sunder Armor and Faerie Fire stack?", dir: "usability_snapshot", want: []string{ptDurHead}, guide: 1, data: "the dataset holds no debuff rule", game: "armor debuffs are a guide value", src: ptStackSrc},
		{q: "How many stacks of Sunder Armor can I apply?", dir: "usability_snapshot", want: []string{ptLvl, "- Sunder Armor (warrior): Rank 1 level 10", ptDurHead}, guide: 1, data: "the dataset holds no stack limit", game: "class_spells Sunder Armor ranks; the stack limit is a guide value", src: ptStackSrc},
		{q: "How many debuffs can a target have?", class: "WARLOCK", dir: "usability_snapshot", want: []string{ptDurHead, "no limit on how many buffs or debuffs"}, guide: 1, data: "the dataset holds no debuff limit", game: "a target carries a fixed number of debuffs: a guide value", src: ptStackSrc},
		{q: "Do Windfury Totem and Grace of Air Totem stack?", dir: "usability_snapshot", want: []string{"Class reagents, soul shards, totems and rituals:"}, not: []string{ptStackHead}, guide: 1, data: "the dataset holds no totem rule", game: "totem buffs of one kind do not stack: a guide value", src: ptStackSrc, before: true},
		{q: "Do poisons stack on a weapon?", class: "ROGUE", dir: "usability_snapshot", want: []string{"Rogue poisons:"}, not: []string{ptStackHead}, guide: 1, data: "the dataset holds no poison rule", game: "a weapon holds one poison: a guide value", src: ptStackSrc, before: true},
		{q: "Does Juju Power stack with Elixir of the Mongoose?", dir: "usability_snapshot", want: []string{ptPotHead, "no stacking, replacement or shared-slot rule"}, guide: 1, data: "the dataset holds no stacking rule", game: "a juju and an elixir are separate effects: a guide value", src: ptPotSrc, before: true},
	})
}

// TestOfflineBenchmarkBandages: what a bandage and the Recently Bandaged debuff allow.
func TestOfflineBenchmarkBandages(t *testing.T) {
	rsbRun(t, "bandages", "Offline bandages and Recently Bandaged", []swCase{
		{q: "How long does the Recently Bandaged debuff last?", dir: "usability_snapshot", want: []string{ptBandHead, "no Recently Bandaged rule"}, guide: 1, data: "the dataset holds no debuff duration", game: "the debuff's length is a guide value", src: ptBandSrc},
		{q: "Can I bandage myself in combat?", dir: "usability_snapshot", want: []string{ptBandHead, "no rule on bandaging in combat"}, guide: 1, data: "the dataset holds no combat rule", game: "a bandage cannot be started in combat: a guide value", src: ptBandSrc},
		{q: "Can I use two bandages in a row?", dir: "usability_snapshot", want: []string{ptBandHead, "two bandages back to back"}, guide: 1, data: "the dataset holds no Recently Bandaged rule", game: "the debuff blocks a second bandage for a time: a guide value", src: ptBandSrc, before: true},
		{q: "Are bandages usable on other players?", dir: "usability_snapshot", want: []string{ptBandHead}, guide: 1, data: "the dataset holds no target rule", game: "a bandage works on a friend or a pet: a guide value", src: ptBandSrc, before: true},
		{q: "How much does a Heavy Runecloth Bandage heal?", class: "PRIEST", dir: "usability_snapshot", want: []string{ptBandHead, "no heal amount"}, guide: 1, data: "the dataset holds no heal amount", game: "a bandage's heal is a guide value", src: ptBandSrc},
		{q: "Does a bandage get interrupted when I take damage?", dir: "usability_snapshot", want: []string{ptBandHead}, guide: 1, data: "the dataset holds no interrupt rule", game: "damage and movement interrupt a bandage: a guide value", src: ptBandSrc},
		{q: "Does Recently Bandaged block bandages from other players?", class: "PRIEST", dir: "usability_snapshot", want: []string{ptBandHead}, guide: 1, data: "the dataset holds no Recently Bandaged rule", game: "the debuff blocks any bandage on the target: a guide value", src: ptBandSrc},
		{q: "Can I bandage while moving?", dir: "usability_snapshot", want: []string{ptBandHead}, guide: 1, data: "the dataset holds no channel rule", game: "a bandage is a channel and stops on movement: a guide value", src: ptBandSrc, before: true},
	})
}

// TestOfflineBenchmarkMountAndFormSpeed: mount tiers and what a form, an aspect or a potion adds to running speed.
func TestOfflineBenchmarkMountAndFormSpeed(t *testing.T) {
	rsbRun(t, "mount-speed", "Offline mount and movement speed", []swCase{
		{q: "How fast is a level 40 mount?", dir: "usability_snapshot", want: []string{ptRideHead, "no mount speed"}, guide: 1, data: "the dataset holds no mount speed", game: "a basic mount runs 60 percent faster: a guide value", src: ptSpeedSrc},
		{q: "What speed does the epic mount give?", dir: "usability_snapshot", want: []string{ptRideHead}, guide: 1, data: "the dataset holds no mount speed", game: "an epic mount runs 100 percent faster: a guide value", src: ptSpeedSrc},
		{q: "How much faster is a 100% mount than a 60% mount?", dir: "usability_snapshot", want: []string{ptRideHead}, guide: 1, data: "the dataset holds no mount speed", game: "the speed tiers are a guide value", src: ptSpeedSrc},
		{q: "How fast is the Swift Frostsaber compared with the Frostsaber?", dir: "usability_snapshot", want: []string{ptRideHead}, guide: 1, data: "the dataset holds no mount speed", game: "a swift mount is the epic tier: a guide value", src: ptSpeedSrc},
		{q: "Can I mount in combat?", dir: "usability_snapshot", want: []string{ptRideHead}, guide: 1, data: "the dataset holds no mount rule", game: "mounting is blocked in combat: a guide value", src: ptSpeedSrc},
		{q: "How fast is Travel Form?", class: "DRUID", dir: "usability_snapshot", want: []string{ptSpeedHead, "no speed percentage"}, guide: 1, data: "the dataset holds no form speed", game: "Travel Form speeds running: a guide value", src: ptSpeedSrc, before: true},
		{q: "How fast is Aspect of the Cheetah?", class: "HUNTER", dir: "usability_snapshot", want: []string{ptSpeedHead}, guide: 1, data: "the dataset holds no aspect speed", game: "the aspect speeds running: a guide value", src: ptSpeedSrc, before: true},
		{q: "How much does Sprint increase speed?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptSpeedHead}, guide: 1, data: "the dataset holds no Sprint speed", game: "Sprint speeds running for a time: a guide value", src: ptSpeedSrc, before: true},
		{q: "How long does a Swiftness Potion last?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptSpeedHead, ptPotHead}, guide: 1, data: "the dataset holds no potion duration", game: "a potion's duration is a guide value", src: ptSpeedSrc, before: true},
		{q: "Does a mount speed stack with Travel Form or a speed potion?", dir: "usability_snapshot", want: []string{ptRideHead, ptPotHead}, guide: 1, data: "the dataset holds no stacking rule", game: "speed effects replace one another: a guide value", src: ptSpeedSrc},
		{q: "What level does a druid learn Travel Form?", class: "DRUID", dir: "usability_snapshot", want: []string{ptLvl, "- Travel Form (druid): level 30."}, not: []string{ptSpeedHead}, guide: 0, game: "class_spells Travel Form level 30", src: ptSpeedSrc},
		{q: "At what level does a rogue get Sprint?", class: "ROGUE", dir: "usability_snapshot", want: []string{ptLvl, "- Sprint (rogue): Rank 1 level 10; Rank 2 level 34; Rank 3 level 58"}, not: []string{ptSpeedHead}, guide: 0, game: "class_spells Sprint ranks 1 to 3 at levels 10, 34, 58", src: ptSpeedSrc},
	})
}

// TestOfflineBenchmarkCooldownStackQuiet: questions that share a word with these lines do not get them.
func TestOfflineBenchmarkCooldownStackQuiet(t *testing.T) {
	rsbRun(t, "cooldown-stack-quiet", "Offline trinket, tracking and speed lines: questions they must not answer", []swCase{
		{q: "What is the best trinket for a warrior tank?", dir: "usability_snapshot", not: []string{ptTrinkHead}, game: "a best in slot question", src: ptQuietSrc},
		{q: "What trinkets can a mage use?", class: "MAGE", dir: "usability_snapshot", not: []string{ptTrinkHead}, game: "a class gear question", src: ptQuietSrc},
		{q: "What is the cooldown of Shield Wall?", dir: "usability_snapshot", want: []string{"Spell cooldowns, costs and cast times:"}, not: []string{ptTrinkHead}, game: "a spell cooldown question", src: ptQuietSrc},
		{q: "How do I track an escort quest NPC?", dir: "usability_snapshot", not: []string{ptTrackHead}, game: "a quest question", src: ptQuietSrc},
		{q: "Where can I farm Mana Ruby shards?", class: "MAGE", dir: "usability_snapshot", not: []string{ptTrinkHead}, game: "a farming question", src: ptQuietSrc},
		{q: "What level does a shaman learn Ghost Wolf?", class: "SHAMAN", dir: "usability_snapshot", not: []string{ptSpeedHead}, game: "a spell level question", src: ptQuietSrc},
	})
}
