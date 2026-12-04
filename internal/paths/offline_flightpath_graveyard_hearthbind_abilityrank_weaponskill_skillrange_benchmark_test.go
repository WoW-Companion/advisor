package paths_test

import "testing"

// The offline flight path, graveyard, hearthstone and bind point, class ability rank level, weapon skill training and profession skill range recheck: what the advisor puts in front of the model when a
// player asks, in words the earlier benchmarks did not use, which flight points to open and how they link, where a ghost wakes and what the spirit healer does, where the hearthstone is bound and how
// the bind changes, at which level a class learns a rank of an ability, which Weapon Master teaches a weapon skill and how a weapon skill rises, and between which skills a recipe is orange, yellow, green and grey,
// beside the dataset's rows and the Forever guides' recorded values. The dataset holds no flight master or node, no graveyard or spirit healer, no Hearthstone item or bind rule (the guides hold those); it
// holds class_spells (name, rank, level), weapon_skills and weapon_masters (the skills a class learns, each master's skills, costs and levels) and recipes (learn, yellow and grey skill). No browser was used, so a
// guide value is checked only as "the advisor states what the dataset holds, says what it lacks, names no value from memory and offers the guide lookup"; a row whose value the dataset lacks is a data finding,
// marked "(data)". An ability rank's level and a recipe's bands are compared with the dataset's own row. A row marked "before" gave the model no line, a wrong line or no guide page before the fix. make
// offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	fgrGraveSrc = "dataset: no graveyard, spirit healer or resurrection row (instances hold each entrance zone); game: the Forever guides name the graveyard of each zone and the spirit healer's rules"
	fgrBindSrc  = "dataset: no Hearthstone item row, bind rule, cooldown or inn row; the capture holds the character's bound place; game: the Forever guides give the hearthstone and innkeeper rules"
	fgrWeapSrc  = "dataset weapon_skills (class_name, skill_name, learnable, default_known) and weapon_masters (city, skills, cost_copper, min_level); no weapon skill rank, cap by level or rule for how a skill rises; game: the Forever class guides"
	fgrDeath    = "Death and resurrection:"
	fgrHearth   = "Hearthstone:"
	fgrWeapLvl  = "Weapon skill levels:"
	fgrMasters  = "Weapon Masters of the character's faction"
)

func fgrFlight(q, side string, level int, game string, before ...bool) mrcCase {
	return mrcCase{q: q, side: side, level: level, want: []string{mrcFlight}, guide: true, ref: game, src: mrcFlightSrc, data: mrcNoFlight, before: len(before) > 0}
}

func fgrGrave(q, side string, level int, game string) mrcCase {
	return mrcCase{q: q, side: side, level: level, want: []string{fgrDeath}, guide: true, ref: game, src: fgrGraveSrc, data: "the dataset holds no graveyard or spirit healer row"}
}

func fgrBind(q, side string, game string, before ...bool) mrcCase {
	return mrcCase{q: q, side: side, level: 20, want: []string{fgrHearth}, guide: true, ref: game, src: fgrBindSrc, data: "the dataset holds no hearthstone or bind rule", before: len(before) > 0}
}

// fgrGuide is a colour question whose wording also offers a guide page (an elixir's name is a consumable guide's).
func fgrGuide(c pcbCase) pcbCase {
	c.guide = true
	return c
}

func TestOfflineBenchmarkFlightPathWordings(t *testing.T) {
	mrcRun(t, "flightpath-wordings", "Offline flight paths: the points to open, the links and the masters, in a player's words", []mrcCase{
		fgrFlight("Where can I find the nearest flight master in Westfall?", "Alliance", 20, "the Forever leveling guides name the Sentinel Hill flight master"),
		fgrFlight("Which flight points should a Horde player unlock in Stranglethorn Vale?", "Horde", 35, "the Forever leveling guides give the Grom'gol and Booty Bay points"),
		fgrFlight("Is there a flight path from Orgrimmar to Thunder Bluff?", "Horde", 30, "the Forever guides give the flight links of Orgrimmar"),
		fgrFlight("Do I need to discover a flight path before I can fly to it?", "Horde", 20, "a node must be opened by talking to its flight master: a guide value"),
		fgrFlight("Which flight path connects Southshore to Ironforge?", "Alliance", 30, "the Forever guides give the Eastern Kingdoms flight links"),
		fgrFlight("Does the flight master in Thelsamar link to Menethil Harbor?", "Alliance", 20, "the Forever guides give the Loch Modan links"),
		fgrFlight("Which gryphon master is in Ironforge?", "Alliance", 20, "the Forever guides name the Ironforge flight master"),
		fgrFlight("Can bats fly me from Undercity to Silverpine?", "Horde", 20, "the Forever guides give the Undercity flight links", true),
	})
}

func TestOfflineBenchmarkGraveyardSpiritHealerWordings(t *testing.T) {
	mrcRun(t, "graveyard-wordings", "Offline graveyards and spirit healers: where a ghost wakes and what the healer does", []mrcCase{
		fgrGrave("Where does my ghost respawn if I die in Duskwood?", "Alliance", 25, "the Forever guides name Darkshire's graveyard"),
		fgrGrave("Which graveyard do I wake up in after dying in Stranglethorn?", "Horde", 40, "the Forever guides name the Stranglethorn graveyards"),
		fgrGrave("Where is the graveyard in the Barrens?", "Horde", 15, "the Forever guides name the Crossroads graveyard"),
		fgrGrave("Can I choose which graveyard I release at?", "Alliance", 20, "a ghost wakes at the nearest graveyard of its zone: a guide value"),
		fgrGrave("Which graveyard will I get sent to if I don't release at the right spot?", "Horde", 25, "the nearest graveyard of the zone: a guide value"),
		fgrGrave("Does the spirit healer in a graveyard resurrect me for free?", "Horde", 25, "resurrection sickness and durability cost: a guide value"),
		fgrGrave("Is there a graveyard near the Dark Portal?", "Horde", 60, "the Forever guides name the Blasted Lands graveyards"),
	})
}

func TestOfflineBenchmarkHearthstoneBindWordings(t *testing.T) {
	mrcRun(t, "hearthbind-wordings", "Offline hearthstone and bind point: which inn, how the bind changes", []mrcCase{
		fgrBind("Where is the best inn to set my hearthstone for Westfall?", "Alliance", "the Sentinel Hill inn: a guide value"),
		fgrBind("Where do I set my bind point as a Horde in Ashenvale?", "Horde", "the Astranaar or Splintertree inn: a guide value"),
		fgrBind("How do I rebind my hearth to Booty Bay?", "Horde", "the Booty Bay innkeeper binds it: a guide value"),
		fgrBind("Does the hearthstone take me to my last inn?", "Alliance", "it takes you to the inn you are bound to: a guide value"),
		fgrBind("What happens to my bind when I use a new inn?", "Alliance", "the new inn replaces the old bind: a guide value", true),
		fgrBind("Can I be bound to two inns at once?", "Alliance", "one bind at a time: a guide value", true),
		fgrBind("Do I lose my bind if I log out?", "Alliance", "the bind is kept: a guide value", true),
	})
}

func TestOfflineBenchmarkAbilityRankLevelsA(t *testing.T) {
	csrRun(t, "abilityrank-levels-a", "Offline class ability ranks: the level of a rank, by class, in new words (a)", []csrCase{
		{"What level does a warlock learn Shadow Bolt rank 4?", "warlock", "Shadow Bolt", "level", 4},
		{"At what level do hunters learn Serpent Sting rank 3?", "hunter", "Serpent Sting", "level", 3},
		{"When does a priest get Power Word: Shield rank 5?", "priest", "Power Word: Shield", "level", 5},
		{"What level is Lightning Bolt rank 6 for shamans?", "shaman", "Lightning Bolt", "level", 6},
		{"When does a druid get Wrath rank 5?", "druid", "Wrath", "level", 5},
		{"At what level do rogues get Backstab rank 3?", "rogue", "Backstab", "level", 3},
		{"When can a paladin learn Holy Light rank 4?", "paladin", "Holy Light", "level", 4},
		{"When does a warrior get Hamstring rank 2?", "warrior", "Hamstring", "level", 2},
	})
}

func TestOfflineBenchmarkAbilityRankLevelsB(t *testing.T) {
	csrRun(t, "abilityrank-levels-b", "Offline class ability ranks: the level of a rank, by class, in new words (b)", []csrCase{
		{"At what level does a mage get Polymorph rank 2?", "mage", "Polymorph", "level", 2},
		{"When do I learn the third rank of Arcane Intellect?", "mage", "Arcane Intellect", "level", 3},
		{"Which level gives me Rank 2 of Flash of Light?", "paladin", "Flash of Light", "level", 2},
		{"What level do I need for Moonfire rank 7?", "druid", "Moonfire", "level", 7},
		{"At which level does a warlock learn Immolate rank 5?", "warlock", "Immolate", "level", 5},
		{"What level is Execute rank 2 for warriors?", "warrior", "Execute", "level", 2},
		{"What level is Gouge rank 3?", "rogue", "Gouge", "level", 3},
		{"Which level has Sunder Armor rank 4?", "warrior", "Sunder Armor", "level", 4},
		{"At what level is the first rank of Prayer of Healing?", "priest", "Prayer of Healing", "level", 0},
		{"When does a hunter learn Aspect of the Cheetah?", "hunter", "Aspect of the Cheetah", "level", 0},
		{"How many ranks does Rend have for a warrior?", "warrior", "Rend", "count", 0},
		{"At what level is the max rank of Frost Armor?", "mage", "Frost Armor", "top", 0},
	})
}

func TestOfflineBenchmarkWeaponSkillTrainingWordings(t *testing.T) {
	pcbRun(t, "weaponskill-training-wordings", "Offline weapon skill training: the masters, the class's own skills and how a skill rises", "w", []pcbCase{
		{q: "Which weapon master do I visit in Undercity?", side: "Horde", class: "WARLOCK", want: []string{fgrMasters + " in Undercity", "Daggers (10s)", "Polearms (1g) [the class cannot learn it]"}, not: []string{"One-Handed Swords (10s) [the class cannot learn it]", "Daggers (10s) [the class cannot learn it]", "a master teaches no skill the class cannot learn"}, ref: "weapon_skills: a warlock learns Daggers, One-Handed Swords, Staves and Wands, not Polearms, Two-Handed Swords or Crossbows; weapon_masters: Archibald teaches Polearms, swords, Daggers, Crossbows", src: fgrWeapSrc, before: true},
		{q: "Which weapon master do I visit in Orgrimmar?", side: "Horde", class: "PRIEST", want: []string{fgrMasters + " in Orgrimmar", "Staves (10s)", "Bows (10s) [the class cannot learn it]", "Two-Handed Axes (10s) [the class cannot learn it]"}, not: []string{"Staves (10s) [the class cannot learn it]", "Daggers (10s) [the class cannot learn it]"}, ref: "weapon_skills: a priest learns Daggers, One-Handed Maces, Staves and Wands, not Bows, Thrown or axes; weapon_masters: Hanashi and Sayoc", src: fgrWeapSrc, before: true},
		{q: "Does a warlock have to train wands?", side: "Horde", class: "WARLOCK", want: []string{"Wands: the class starts knowing it and no Weapon Master teaches it"}, ref: "weapon_skills: Wands learnable and default_known for a warlock; weapon_masters: no master teaches Wands", src: fgrWeapSrc, before: true},
		{q: "Where do I train crossbow skill in Stormwind?", side: "Alliance", class: "ROGUE", want: []string{"Woo Ping in Stormwind City for 10s"}, ref: "weapon_masters: Woo Ping in Stormwind City teaches Crossbows for 10s", src: fgrWeapSrc},
		{q: "Which city has a weapon master for two-handed maces?", side: "Horde", class: "SHAMAN", want: []string{"Ansekhwa in Thunder Bluff, Lower Rise for 10s"}, ref: "weapon_masters: Ansekhwa in Thunder Bluff teaches Two-Handed Maces for 10s", src: fgrWeapSrc},
		{q: "At what level can a warrior learn polearms?", side: "Horde", class: "WARRIOR", want: []string{"Archibald in Undercity, War Quarter for 1g (level 20)"}, ref: "weapon_masters: Archibald teaches Polearms for 1g from level 20", src: fgrWeapSrc},
		{q: "Can a paladin learn to use a bow?", side: "Alliance", class: "PALADIN", want: []string{"the character's class cannot learn it"}, ref: "weapon_skills: a paladin cannot learn Bows", src: fgrWeapSrc},
		{q: "How do I level my axes skill fast?", side: "Horde", class: "WARRIOR", want: []string{fgrWeapLvl}, guide: true, ref: "the dataset holds no weapon skill rank rule: a guide value", src: fgrWeapSrc, data: "the dataset holds no skill rank rule", before: true},
		{q: "How do I increase my skill with swords?", side: "Horde", class: "WARRIOR", want: []string{fgrWeapLvl}, guide: true, ref: "the dataset holds no weapon skill rank rule: a guide value", src: fgrWeapSrc, data: "the dataset holds no skill rank rule", before: true},
		{q: "Do skill points for weapons increase when I fight bigger mobs?", side: "Horde", class: "WARRIOR", want: []string{fgrWeapLvl}, guide: true, ref: "the dataset holds no weapon skill rank rule: a guide value", src: fgrWeapSrc, data: "the dataset holds no skill rank rule", before: true},
	})
}

func TestOfflineBenchmarkProfessionSkillRangeWordings(t *testing.T) {
	pcbRun(t, "skillrange-wordings", "Offline profession skill ranges: where a recipe is orange, yellow, green and grey, asked as a skill range", "c", []pcbCase{
		scCase(t, "What skill range gives skill-ups for Bronze Bar?", "Smelt Bronze", 0, true),
		scCase(t, "What's the skill up range for Runecloth Bag?", "Runecloth Bag", 0, true),
		scCase(t, "What's the skill range for Elixir of Wisdom?", "Elixir of Wisdom", 0, true),
		scCase(t, "Between which skill levels should I make Copper Dagger?", "Copper Dagger", 0, true),
		scCase(t, "At which skill do I stop making Smelt Tin?", "Smelt Tin", 0, true),
		scCase(t, "Skill range for making Smelt Iron before it goes grey?", "Smelt Iron", 0, false),
		scCase(t, "Is Smelt Bronze still orange at skill 40?", "Smelt Bronze", 40, false),
		fgrGuide(scCase(t, "At what skill does Elixir of Minor Strength stop giving skill ups?", "Elixir of Minor Strength", 0, false)),
		scCase(t, "At what skill level does Heavy Linen Bandage turn yellow?", "Heavy Linen Bandage", 0, false),
		scCase(t, "Skill levels where Copper Dagger gives skill-ups?", "Copper Dagger", 0, false),
	})
}
