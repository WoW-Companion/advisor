package paths_test

import "testing"

// The offline character basics benchmark: what the advisor puts in front of the model when a player asks about a race's traits, where a race starts, how the hearthstone binds and recalls, what a spirit healer
// and resurrection sickness cost, how durability is lost and gear repaired, how a weapon skill rises and is trained, and which language a race speaks, beside the dataset (class_spells, the weapon masters by zone,
// instances) and the guides (the Forever guides the earlier benchmarks cite: no page was read for this run), with no network. The dataset holds no race table, racial ability, starting zone, hearthstone rule, graveyard,
// spirit healer, resurrection sickness, durability, repair price, weapon skill rank or language row. A question about one of those gets the line that says so, no figure from memory, and a guide page the model may
// read (ask.GuideLookup); a game value the dataset lacks is marked "(data)". A row marked "before" gave the model no line, a wrong one, or no guide page before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	chbRacialSrc = "dataset: no race table, racial ability, passive or race requirement (class_spells holds a priest's racial spells as plain priest rows); guides: racial traits are guide values"
	chbStartSrc  = "dataset: no race, class or starting zone row (ui_maps holds a zone's name and continent, quests_observed the quests players saw); guides: the starting zone of each race is a guide value"
	chbHearthSrc = "dataset: no Hearthstone item row, bind rule, cooldown or cast time; the capture holds the bound place; guides: the hearthstone rules are guide values"
	chbDeathSrc  = "dataset: no graveyard, spirit healer or resurrection sickness row; instances hold each entrance zone; guides: the death rules are guide values"
	chbRepairSrc = "dataset: no durability, repair price, discount or repair vendor row; the capture holds the worn items' durability; guides: durability loss and repair prices are guide values"
	chbWeaponSrc = "dataset: the weapon skills a class learns and the Weapon Masters by zone; no weapon skill rank, cap by level or training price; guides: the skill caps and how a skill rises are guide values"
	chbLangSrc   = "dataset: no language, language skill or language trainer row; guides: each race's language and the faction chat rule are guide values"
	chbQuietSrc  = "no such question: the character basics lines must not be added"

	chbRacial = "Racial traits:"
	chbStart  = "Starting areas:"
	chbHearth = "Hearthstone:"
	chbDeath  = "Death and resurrection:"
	chbRepair = "Repair and durability:"
	chbFees   = "Gold and fees:"
	chbWeapon = "Weapon skill levels:"
	chbLang   = "Languages:"
	chbCapSvc = "Capital city services:"
)

// chbFacts is the facts a question of these kinds gets: the limit lines, the weapon and spell lines, and the death lines.
func chbFacts(q, class string, level int, dir string) string {
	return cqFacts(q, "Horde", class, level, nil) + "\n" + dtFacts(q)
}

func chbRun(t *testing.T, area, title string, cases []swCase) {
	t.Helper()
	swRunWith(t, area, title, cases, chbFacts)
}

// TestOfflineBenchmarkRacialTraitWording: a race's traits asked without a racial's name.
func TestOfflineBenchmarkRacialTraitWording(t *testing.T) {
	chbRun(t, "racial-wording", "Offline racial traits by race", []swCase{
		{q: "What are the racial abilities of a night elf?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Shadowmeld, Quickness, Nature Resistance, Wisp Spirit: guide values", src: chbRacialSrc},
		{q: "What racial traits do dwarves have?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Stoneform, Frost Resistance, Gun Specialization, Find Treasure: guide values", src: chbRacialSrc},
		{q: "What perks does a Tauren get?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "War Stomp, Endurance, Cultivation, Nature Resistance: guide values", src: chbRacialSrc, before: true},
		{q: "Which race has the best racial for a rogue?", class: "ROGUE", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "the best rogue racial is a guide value", src: chbRacialSrc},
		{q: "Which race is best for a warlock?", class: "WARLOCK", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "the race that suits a class is a guide value", src: chbRacialSrc},
		{q: "Do humans get a bonus to spirit?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "The Human Spirit raises Spirit by 5 percent: a guide value", src: chbRacialSrc},
		{q: "How much faster do trolls regenerate health?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Regeneration is a guide value", src: chbRacialSrc},
		{q: "Do gnomes get any intellect from their race?", class: "MAGE", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Expansive Mind raises mana: a guide value", src: chbRacialSrc},
		{q: "Which race gets the most resistances?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "racial resistances are guide values", src: chbRacialSrc, before: true},
		{q: "What does the undead racial Cannibalize heal?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Cannibalize heals while eating a corpse: a guide value", src: chbRacialSrc},
		{q: "Should I pick an orc or a troll for a hunter?", class: "HUNTER", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "the race that suits a class is a guide value", src: chbRacialSrc, before: true},
		{q: "Do night elves have a racial dodge?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Quickness raises dodge: a guide value", src: chbRacialSrc},
		{q: "What advantages does being an orc give?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Blood Fury, Hardiness, Command, Axe Specialization: guide values", src: chbRacialSrc, before: true},
		{q: "Which race can break a stun?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "the Gnome's Escape Artist frees from a root, Stoneform removes poison, the Human's Every Man for Himself is not in Classic: guide values", src: chbRacialSrc, before: true},
		{q: "What passives do night elves have?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Quickness, Nature Resistance: guide values", src: chbRacialSrc, before: true},
		{q: "Which race gets extra skill with swords?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "humans get Sword Specialization: a guide value", src: chbRacialSrc, before: true},
		{q: "Does being undead help against fear?", want: []string{chbRacial}, guide: 1, data: "the dataset holds no race table", game: "Will of the Forsaken frees from fear and charm: a guide value", src: chbRacialSrc, before: true},
	})
}

// TestOfflineBenchmarkStartingZoneWording: where a race begins the game, asked in other words.
func TestOfflineBenchmarkStartingZoneWording(t *testing.T) {
	chbRun(t, "start-wording", "Offline starting zones by race", []swCase{
		{q: "Where do dwarves begin their adventure?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "dwarves begin in Coldridge Valley, Dun Morogh: a guide value", src: chbStartSrc},
		{q: "What zone does a new gnome character spawn in?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "gnomes begin in Coldridge Valley, Dun Morogh: a guide value", src: chbStartSrc},
		{q: "What is the starter zone for undead?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "the Forsaken begin at Deathknell in Tirisfal Glades: a guide value", src: chbStartSrc},
		{q: "Where does a new troll start out?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "trolls begin in the Valley of Trials area (Durotar, Echo Isles): a guide value", src: chbStartSrc},
		{q: "Which zone do tauren begin in?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "tauren begin at Camp Narache in Mulgore: a guide value", src: chbStartSrc},
		{q: "Do orcs and trolls share a starting zone?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "orcs and trolls both begin in Durotar: a guide value", src: chbStartSrc},
		{q: "Which capital city is closest to the Tauren starting area?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "Thunder Bluff is the nearest capital to Mulgore: a guide value", src: chbStartSrc},
		{q: "What is the first zone a human sees when they create a character?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "humans begin in Northshire Valley, Elwynn Forest: a guide value", src: chbStartSrc},
		{q: "Is Shadowglen the night elf starting zone?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "night elves begin in Shadowglen, Teldrassil: a guide value", src: chbStartSrc},
		{q: "Which race starts in Dun Morogh?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "dwarves and gnomes begin in Dun Morogh: a guide value", src: chbStartSrc},
		{q: "Where is the human starting town?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "Northshire Abbey: a guide value", src: chbStartSrc},
		{q: "Where do I spawn when I make a new troll?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "trolls begin on the Echo Isles in Durotar: a guide value", src: chbStartSrc, before: true},
		{q: "Where do new Forsaken characters appear?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "Deathknell in Tirisfal Glades: a guide value", src: chbStartSrc, before: true},
		{q: "What zone is level 1 for an undead?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "Deathknell in Tirisfal Glades: a guide value", src: chbStartSrc, before: true},
		{q: "Which race starts closest to Orgrimmar?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "orcs and trolls begin in Durotar beside Orgrimmar: a guide value", src: chbStartSrc},
		{q: "Where do gnomes and dwarves begin?", want: []string{chbStart}, guide: 1, data: "the dataset holds no race row", game: "Coldridge Valley in Dun Morogh: a guide value", src: chbStartSrc},
	})
}

// TestOfflineBenchmarkHearthstoneBindWording: the cooldown, the bind, the replacement and the cast of the hearthstone.
func TestOfflineBenchmarkHearthstoneBindWording(t *testing.T) {
	chbRun(t, "hearthstone-rules", "Offline hearthstone binding and cooldown", []swCase{
		{q: "How long is the hearthstone cooldown?", want: []string{chbHearth, "no cast time or combat rule"}, guide: 1, data: "the dataset holds no hearthstone row", game: "the cooldown is a guide value", src: chbHearthSrc},
		{q: "Can I use my hearthstone in combat?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no hearthstone row", game: "it cannot be cast in combat: a guide value", src: chbHearthSrc},
		{q: "How often can I change where my hearthstone is bound?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no bind rule", game: "an innkeeper rebinds it at no limit: a guide value", src: chbHearthSrc},
		{q: "I lost my hearthstone, how do I get a new one?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no replacement rule", game: "an innkeeper gives a new one: a guide value", src: chbHearthSrc},
		{q: "How long is the cast of the hearthstone?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no cast time", game: "ten seconds: a guide value", src: chbHearthSrc},
		{q: "Can I set my home in a city that has no inn?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no bind rule", game: "only an innkeeper binds: a guide value", src: chbHearthSrc},
		{q: "Does the hearthstone cooldown reset when I die?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no cooldown rule", game: "the cooldown continues: a guide value", src: chbHearthSrc},
		{q: "Where can I bind my hearth in the Barrens?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no bind rule", game: "the Crossroads inn: a guide value", src: chbHearthSrc},
		{q: "Which inn should I bind to for Blackrock Depths?", want: []string{chbHearth}, guide: 1, data: "the dataset holds no bind rule", game: "an inn near the dungeon: a guide value", src: chbHearthSrc},
	})
}

// TestOfflineBenchmarkSpiritHealerAndSickness: what a spirit healer resurrection and resurrection sickness cost.
func TestOfflineBenchmarkSpiritHealerAndSickness(t *testing.T) {
	chbRun(t, "spirit-healer-sickness", "Offline spirit healer, resurrection sickness and durability", []swCase{
		{q: "How long does resurrection sickness last?", want: []string{chbDeath, "no resurrection sickness"}, guide: 1, data: "the dataset holds no sickness row", game: "the length depends on level: a guide value", src: chbDeathSrc},
		{q: "How much durability do I lose when I die?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no durability rule", game: "ten percent per death: a guide value", src: chbDeathSrc},
		{q: "Does a spirit healer resurrection cost durability?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no durability rule", game: "a spirit healer costs durability and gives sickness: a guide value", src: chbDeathSrc},
		{q: "At what level does resurrection sickness stop applying?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no sickness row", game: "a low level is spared: a guide value", src: chbDeathSrc},
		{q: "Should I res at the spirit healer or run back to my corpse?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no death rule", game: "the trade is a guide value", src: chbDeathSrc},
		{q: "Do I get sickness if another player resurrects me?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no sickness row", game: "a player's resurrection spell gives sickness only with a long cast: a guide value", src: chbDeathSrc},
		{q: "How many minutes until I can release my spirit?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no release timer", game: "the release timer is a guide value", src: chbDeathSrc},
		{q: "Can the spirit healer in a battleground bring me back?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no battleground rule", game: "a battleground spirit guide resurrects on a timer: a guide value", src: chbDeathSrc},
		{q: "Does ressing at the spirit healer give a debuff?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no sickness row", game: "resurrection sickness: a guide value", src: chbDeathSrc},
		{q: "How long am I weakened after a rez from the spirit healer?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no sickness row", game: "the sickness length is a guide value", src: chbDeathSrc},
		{q: "Do I lose gear when I die in a dungeon?", want: []string{chbDeath}, guide: 1, data: "the dataset holds no durability rule", game: "gear stays equipped and loses durability: a guide value", src: chbDeathSrc},
	})
}

// TestOfflineBenchmarkRepairAndDurabilityCost: durability loss, what a repair costs and who repairs.
func TestOfflineBenchmarkRepairAndDurabilityCost(t *testing.T) {
	chbRun(t, "repair-cost", "Offline durability and repair cost", []swCase{
		{q: "How much does it cost to repair a full set of armor?", want: []string{chbFees, "no repair cost or rate"}, guide: 1, data: "the dataset holds no repair price", game: "the price depends on item level and durability: a guide value", src: chbRepairSrc},
		{q: "Is repair cheaper with good reputation?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no repair discount", game: "the discount follows reputation: a guide value", src: chbRepairSrc},
		{q: "Can any vendor repair my gear?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no repair flag", game: "only some vendors repair: a guide value", src: chbRepairSrc},
		{q: "What happens when an item's durability hits zero?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no durability rule", game: "the item stops working: a guide value", src: chbRepairSrc},
		{q: "How much durability does my gear lose from a boss kill?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no durability rule", game: "durability loss is a guide value", src: chbRepairSrc},
		{q: "How much gold will repairs cost in a raid?", want: []string{chbFees, "no repair cost or rate"}, guide: 1, data: "the dataset holds no repair price", game: "repair price is a guide value", src: chbRepairSrc},
		{q: "Does a weapon lose durability when I miss?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no durability rule", game: "a weapon loses durability on hits: a guide value", src: chbRepairSrc},
		{q: "Why is my gear red?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no durability rule", game: "red gear is broken: a guide value", src: chbRepairSrc, before: true},
		{q: "Where can I get my armor fixed?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no repair vendor row", game: "an armorer or a repair vendor: a guide value", src: chbRepairSrc, before: true},
		{q: "Can I fix my gear in a dungeon?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no repair rule", game: "only at a vendor: a guide value", src: chbRepairSrc, before: true},
		{q: "What does the yellow durability icon mean?", want: []string{chbRepair}, guide: 1, data: "the dataset holds no durability rule", game: "yellow means damaged: a guide value", src: chbRepairSrc},
		{q: "How much gold do I need for repairs at level 60?", want: []string{chbFees, "no repair cost or rate"}, guide: 1, data: "the dataset holds no repair price", game: "repair price is a guide value", src: chbRepairSrc},
	})
}

// TestOfflineBenchmarkWeaponSkillTraining: how a weapon skill rises and where it is trained.
func TestOfflineBenchmarkWeaponSkillTraining(t *testing.T) {
	chbRun(t, "weapon-skill-training", "Offline weapon skill training and caps", []swCase{
		{q: "How do I level up my sword skill?", want: []string{chbWeapon}, guide: 1, data: "the dataset holds no skill rank rule", game: "a skill rises with use: a guide value", src: chbWeaponSrc},
		{q: "What is the maximum sword skill at level 30?", want: []string{chbWeapon}, guide: 1, data: "the dataset holds no skill cap", game: "five per level: a guide value", src: chbWeaponSrc},
		{q: "How many weapon skill points do I have at level 60?", want: []string{chbWeapon}, guide: 1, data: "the dataset holds no skill cap", game: "300: a guide value", src: chbWeaponSrc},
		{q: "Does my axe skill go up when I fight?", want: []string{chbWeapon}, guide: 1, data: "the dataset holds no skill rank rule", game: "a skill rises with use: a guide value", src: chbWeaponSrc},
		{q: "Where do I train two-handed axes as a warrior?", want: []string{"Weapon skills ("}, guide: 0, game: "the Weapon Masters of the faction in the data", src: chbWeaponSrc},
		{q: "How much does it cost to train dagger skill?", class: "ROGUE", want: []string{"Weapon skills ("}, guide: 0, game: "the data lists the master and cost", src: chbWeaponSrc},
		{q: "Can a mage learn to use crossbows?", class: "MAGE", want: []string{"Weapon skills ("}, guide: 0, game: "the class's learnable skills in the data", src: chbWeaponSrc},
		{q: "Do I have to train staves before I can use one?", class: "DRUID", want: []string{"Weapon skills ("}, guide: 0, game: "the class's learnable skills in the data", src: chbWeaponSrc},
		{q: "How do I raise my mace skill?", want: []string{chbWeapon}, guide: 1, data: "the dataset holds no skill rank rule", game: "a skill rises with use: a guide value", src: chbWeaponSrc},
		{q: "What is my sword skill capped at?", want: []string{chbWeapon}, guide: 1, data: "the dataset holds no skill cap", game: "the cap is five per level: a guide value", src: chbWeaponSrc, before: true},
		{q: "Where can I learn fist weapons?", class: "ROGUE", want: []string{"Weapon skills ("}, guide: 0, game: "the data lists the Weapon Masters", src: chbWeaponSrc},
	})
}

// TestOfflineBenchmarkLanguageWording: what a race speaks and whether the factions understand each other.
func TestOfflineBenchmarkLanguageWording(t *testing.T) {
	chbRun(t, "language-wording", "Offline languages", []swCase{
		{q: "What language do trolls speak?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "Zandali for trolls, Orcish for the Horde: a guide value", src: chbLangSrc, before: true},
		{q: "Can Horde players understand Alliance chat?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "the factions do not understand each other: a guide value", src: chbLangSrc, before: true},
		{q: "How do I learn Common as a human?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "a human knows Common from creation: a guide value", src: chbLangSrc, before: true},
		{q: "Which language does a Tauren speak?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "Taur-ahe: a guide value", src: chbLangSrc, before: true},
		{q: "Can I learn Orcish as an undead?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "a Forsaken speaks Gutterspeak and Orcish: a guide value", src: chbLangSrc, before: true},
		{q: "Why does Alliance chat look like gibberish to me?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "a faction's language is not understood by the other: a guide value", src: chbLangSrc, before: true},
		{q: "Can I talk to my night elf friend in Darnassian?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "a faction's languages are a guide value", src: chbLangSrc, before: true},
		{q: "Does an orc understand the Forsaken?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "the Horde shares Orcish: a guide value", src: chbLangSrc, before: true},
		{q: "What does a dwarf speak?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "Dwarvish and Common: a guide value", src: chbLangSrc, before: true},
		{q: "How come I can't read what the Alliance say?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "the factions' languages differ: a guide value", src: chbLangSrc, before: true},
		{q: "How do I learn Orcish?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "a Horde race knows Orcish from creation: a guide value", src: chbLangSrc, before: true},
		{q: "Can the Horde and the Alliance talk to each other?", want: []string{chbLang}, guide: 1, data: "the dataset holds no language row", game: "no, each faction speaks its own language: a guide value", src: chbLangSrc, before: true},
	})
}

// TestOfflineBenchmarkCharacterBasicsQuiet: questions that share a word with these lines do not get them.
func TestOfflineBenchmarkCharacterBasicsQuiet(t *testing.T) {
	chbRun(t, "character-basics-quiet", "Offline character basics lines: questions they must not answer", []swCase{
		{q: "How do I get to the Hearthglen quest hub?", not: []string{chbHearth}, game: "a place named like the stone", src: chbQuietSrc},
		{q: "What is the best armor repair bot for raids?", not: []string{chbRepair}, game: "an engineering device question", src: chbQuietSrc, before: true},
		{q: "Where do I start the Scarlet Crusade quest chain?", not: []string{chbStart}, game: "a quest chain, no starting zone", src: chbQuietSrc},
		{q: "What is the Common Sense quest?", not: []string{chbLang}, game: "a quest named with the word", src: chbQuietSrc},
		{q: "Which race can be a paladin on the Horde side?", not: []string{chbDeath}, game: "a race and class access question", src: chbQuietSrc},
		{q: "How long does Weakened Soul last?", class: "PRIEST", not: []string{chbDeath}, game: "a priest debuff question", src: chbQuietSrc},
	})
}
