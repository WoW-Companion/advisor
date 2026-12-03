package paths_test

import (
	"testing"
)

// The offline warrior stance, mage portal, priest spell rank, druid form, warlock pet and paladin aura and blessing benchmark: what the advisor puts in front of the model when a player asks at what level a
// warrior learns a stance, which stances a level has, which stance an ability needs, what a stance, aura, blessing or form does, at what level a mage learns a portal and who may train it, which rank of a priest
// spell a level gives, what a warlock's minion learns and whether Enslave Demon is a spell of the dataset, and which auras and blessings a paladin has at a level, beside the dataset's rows (class_spells by
// name, rank and level; talent_nodes by name) and the game's own values (the Forever class guides and the Warcraft Wiki spell pages the earlier benchmarks cite; no page was read for this run), with no network. The
// dataset holds no stance, aura, blessing or form effect or rule, no minion spell, no class quest line, and no class_spells row for a talent (Shadowform, Sanctity Aura) or for the paladin's Blessing of Salvation,
// Blessing of Light and Blessing of Sanctuary, so a case it cannot answer checks that the advisor says so, names nothing from memory and lets the model read a guide page (ask.GuideLookup); a game fact the
// dataset lacks is marked "(data)". A row marked "before" gave the model no line, a wrong one, or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	stSpellSrc  = "dataset class_spells (name, rank, level); game: Forever class guides and Warcraft Wiki spell pages (warrior stances, paladin auras and blessings, priest spell ranks, mage Portal spells)"
	stGroupSrc  = "dataset class_spells (every stance, aura or blessing of the class, with the level of its first rank); game: the class trainer's list in the Forever class guides"
	stRuleSrc   = "game stances, auras, blessings and forms (Warcraft Wiki, Stance, Aura, Blessing, Shapeshift); the dataset holds no stance, aura, blessing or form effect or rule: class_spells has a name, a rank and a level"
	stPetSrc    = "game warlock minions (Warcraft Wiki, Imp, Voidwalker; Subjugate Demon); the dataset holds no minion spell: class_spells lists the summon spells and Subjugate Demon only"
	stTalentSrc = "dataset talent_nodes (name, spell) and class_spells (no row for the talent); game: the class's talent tree in the Forever class guides"
	stPortalSrc = "dataset class_spells (Teleport and Portal rows by city), weapon_masters (a Weapon Master's city); game: a mage's portal trainer is the class trainer of a capital"
	stQuietSrc  = "no such question: the line must not be added"

	stRule   = "Stances, auras, blessings and shapeshift forms:"
	stMinion = "Warlock minions:"
	stStack  = "Stack size:"
	stZone   = "Zone levels:"
	stMaster = "lists no Weapon Master"
	stMiss   = "Not in the data:"
	stTalent = "a talent (talent_nodes) with no class_spells row"
)

// TestOfflineBenchmarkStanceWarrior: the level of each stance, which stances a level has, and the rules the dataset does not hold.
func TestOfflineBenchmarkStanceWarrior(t *testing.T) {
	group := []string{mwGroupLine, mwFirst(t, "WARRIOR", "Battle Stance"), mwFirst(t, "WARRIOR", "Defensive Stance"), mwFirst(t, "WARRIOR", "Berserker Stance")}
	mwRun(t, "warrior-stances", "Offline warrior stances: levels, groups, quests and stance rules", []mwCase{
		{q: "What level does a warrior get Defensive Stance?", side: "Horde", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Defensive Stance", 0}}, game: "Defensive Stance at level 10", src: stSpellSrc},
		{q: "What level is Berserker Stance?", side: "Horde", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Berserker Stance", 0}}, game: "Berserker Stance at level 30", src: stSpellSrc},
		{q: "What level is Battle Stance?", side: "Horde", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Battle Stance", 0}}, game: "Battle Stance, a warrior's from level 1", src: stSpellSrc},
		{q: "Which stances does a warrior have and when?", side: "Horde", class: "WARRIOR", want: group, game: "Battle 1, Defensive 10, Berserker 30", src: stGroupSrc, before: true},
		{q: "Which stances can a level 20 warrior use?", side: "Horde", class: "WARRIOR", want: []string{mwGroupLine, "learnable by level 20:", mwFirst(t, "WARRIOR", "Defensive Stance"), "Not yet at level 20: " + mwFirst(t, "WARRIOR", "Berserker Stance")}, game: "Battle and Defensive at 20; Berserker from 30", src: stGroupSrc, before: true},
		{q: "Do warriors need a quest for Berserker Stance?", side: "Horde", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Berserker Stance", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the Berserker Stance class quest, level 30; quests_observed holds no Warrior quest", game: "Berserker Stance is taught after a class quest", src: stSpellSrc},
		{q: "What level does a warrior learn Taunt?", side: "Horde", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Taunt", 0}}, not: []string{stRule}, game: "Taunt at level 10, in Defensive Stance", src: stSpellSrc},
		{q: "At what level does a warrior learn Whirlwind?", side: "Horde", class: "WARRIOR", spells: []mwSpell{{"WARRIOR", "Whirlwind", 0}}, not: []string{stRule}, game: "Whirlwind at level 36, in Berserker Stance", src: stSpellSrc},
	})
}

// TestOfflineBenchmarkStanceWarriorRules: which stance an ability needs, what a stance does and what a switch costs: the dataset holds none of it, so the line says so and a guide page may be read.
func TestOfflineBenchmarkStanceWarriorRules(t *testing.T) {
	mwRun(t, "warrior-stance-rules", "Offline warrior stance rules: the stance an ability needs, effects and switching", []mwCase{
		{q: "Which stance do I need to use Revenge?", side: "Horde", class: "WARRIOR", want: []string{stRule}, guide: 1, data: "the dataset holds no stance requirement", game: "Revenge is used in Defensive Stance", src: stRuleSrc, before: true},
		{q: "What stance is Overpower used in?", side: "Horde", class: "WARRIOR", want: []string{stRule}, guide: 1, data: "the dataset holds no stance requirement", game: "Overpower is used in Battle Stance", src: stRuleSrc, before: true},
		{q: "Can I use Charge in Berserker Stance?", side: "Horde", class: "WARRIOR", want: []string{stRule}, guide: 1, data: "the dataset holds no stance requirement", game: "Charge is used in Battle Stance only", src: stRuleSrc, before: true},
		{q: "Do I lose rage when I switch stances?", side: "Horde", class: "WARRIOR", want: []string{stRule}, not: []string{mwGroupLine}, guide: 1, data: "the dataset holds no rage rule", game: "a switch keeps a little rage", src: stRuleSrc, before: true},
		{q: "What does Defensive Stance do?", side: "Horde", class: "WARRIOR", want: []string{stRule}, not: []string{mwGroupLine}, guide: 1, data: "the dataset holds no stance effect", game: "less damage dealt, less damage taken, more threat", src: stRuleSrc, before: true},
		{q: "Which stance is best for tanking?", side: "Horde", class: "WARRIOR", want: []string{stRule}, guide: 1, data: "the dataset holds no stance effect", game: "Defensive Stance", src: stRuleSrc, before: true},
		// a spell's own level question carries no rule line
		{q: "At what level do warriors get their stances?", side: "Horde", class: "WARRIOR", want: []string{cqClassLine}, not: []string{stRule}, guide: 1, game: "Defensive Stance quest at 10, Berserker Stance quest at 30", src: stSpellSrc},
	})
}

// TestOfflineBenchmarkPortalMage: a mage's portal levels, who trains them, and the lines that must not be added to a spell named for a city.
func TestOfflineBenchmarkPortalMage(t *testing.T) {
	mwRun(t, "mage-portal-trainers", "Offline mage portals: levels, trainers and spells named for a city", []mwCase{
		{q: "What level is Portal: Darnassus?", side: "Alliance", class: "MAGE", spells: []mwSpell{{"MAGE", "Portal: Darnassus", 0}}, want: []string{mwCity(t, "Darnassus", "Alliance")}, not: []string{stZone}, game: "Portal: Darnassus at level 50; a spell, no zone", src: stPortalSrc, before: true},
		{q: "Where do I train Portal: Stormwind?", side: "Alliance", class: "MAGE", spells: []mwSpell{{"MAGE", "Portal: Stormwind", 0}}, want: []string{mwCity(t, "Stormwind", "Alliance")}, not: []string{stMaster}, guide: 1, game: "the mage class trainer of a capital; no Weapon Master", src: stPortalSrc, before: true},
		{q: "Which trainer teaches Portal: Ironforge?", side: "Alliance", class: "MAGE", spells: []mwSpell{{"MAGE", "Portal: Ironforge", 0}}, want: []string{mwCity(t, "Ironforge", "Alliance")}, not: []string{stMaster}, guide: 1, game: "the mage class trainer of a capital", src: stPortalSrc},
		{q: "Which city does Teleport: Stormwind take me to?", side: "Alliance", class: "MAGE", want: []string{mwCity(t, "Stormwind", "Alliance")}, not: []string{stMiss}, game: "Stormwind, a city, learned at level 20", src: stPortalSrc, before: true},
		{q: "Where do I train weapon skills in Stormwind?", side: "Alliance", class: "WARRIOR", want: []string{"Weapon Masters of the character's faction in Stormwind"}, not: []string{stMaster}, game: "the Alliance has Weapon Masters in Stormwind", src: "dataset weapon_masters (city \"Stormwind City\", faction Alliance); game: Warcraft Wiki, Weapon Master", before: true},
		{q: "Where do I train weapon skills in Orgrimmar?", side: "Horde", class: "WARRIOR", want: []string{"Weapon Masters of the character's faction in Orgrimmar"}, not: []string{stMaster}, game: "the Horde has Weapon Masters in Orgrimmar", src: "dataset weapon_masters (city Orgrimmar, faction Horde); game: Warcraft Wiki, Weapon Master"},
		{q: "How many Runes of Portals do I need for a portal?", side: "Horde", class: "MAGE", want: []string{"Class reagents, soul shards, totems and rituals:"}, guide: 1, data: "the dataset has no spell reagent table", game: "a Portal needs a Rune of Portals", src: mwReagSrc},
		{q: "What level does a mage learn Conjure Water rank 3?", side: "Horde", class: "MAGE", spells: []mwSpell{{"MAGE", "Conjure Water", 3}}, want: []string{"Rank 3: level 20."}, game: "Conjure Water rank 3 at level 20", src: stSpellSrc},
	})
}

// TestOfflineBenchmarkPriestRanks: the level of a priest spell's rank, its number of ranks, and a talent the dataset holds no class_spells row for.
func TestOfflineBenchmarkPriestRanks(t *testing.T) {
	mwRun(t, "priest-spell-ranks", "Offline priest spell ranks: rank levels, rank counts and a talent", []mwCase{
		{q: "What level is Flash Heal rank 3?", side: "Horde", class: "PRIEST", spells: []mwSpell{{"PRIEST", "Flash Heal", 3}}, want: []string{"Rank 3: level 32."}, game: "Flash Heal rank 3 at level 32", src: stSpellSrc},
		{q: "At what level does a priest learn Power Word: Shield rank 5?", side: "Horde", class: "PRIEST", spells: []mwSpell{{"PRIEST", "Power Word: Shield", 5}}, want: []string{"Rank 5: level 30."}, game: "Power Word: Shield rank 5 at level 30", src: stSpellSrc},
		{q: "What is the highest rank of Renew and at what level?", side: "Horde", class: "PRIEST", spells: []mwSpell{{"PRIEST", "Renew", 10}}, want: []string{"10 ranks, the highest Rank 10 at level 60"}, game: "Renew has ten ranks, the last at level 60", src: stSpellSrc},
		{q: "How many ranks does Smite have?", side: "Horde", class: "PRIEST", spells: []mwSpell{{"PRIEST", "Smite", 8}}, want: []string{"8 ranks, the highest Rank 8 at level 54"}, game: "Smite has eight ranks", src: stSpellSrc},
		{q: "When do I learn Dispel Magic rank 2?", side: "Horde", class: "PRIEST", spells: []mwSpell{{"PRIEST", "Dispel Magic", 2}}, want: []string{"Rank 2: level 36."}, game: "Dispel Magic rank 2 at level 36", src: stSpellSrc},
		{q: "What level do priests learn Resurrection?", side: "Horde", class: "PRIEST", spells: []mwSpell{{"PRIEST", "Resurrection", 1}}, game: "Resurrection at level 10", src: stSpellSrc},
		{q: "What level does a priest get Mind Control?", side: "Horde", class: "PRIEST", spells: []mwSpell{{"PRIEST", "Mind Control", 1}}, game: "Mind Control at level 30", src: stSpellSrc},
		{q: "What level is Shadowform?", side: "Horde", class: "PRIEST", want: []string{stTalent}, data: "the dataset holds no class_spells row or level for the talent", game: "a Shadow talent, bought with a talent point", src: stTalentSrc, before: true},
		{q: "At what level can I get Shadowform?", side: "Horde", class: "PRIEST", want: []string{stTalent}, data: "the dataset holds no class_spells row or level for the talent", game: "a Shadow talent, bought with a talent point", src: stTalentSrc, before: true},
	})
}

// TestOfflineBenchmarkDruidFormRules: the druid forms a level has, and the effects and rules of a form the dataset does not hold.
func TestOfflineBenchmarkDruidFormRules(t *testing.T) {
	mwRun(t, "druid-form-rules", "Offline druid forms: the forms a level has and what a form does", []mwCase{
		{q: "Which forms does a level 25 druid have?", side: "Alliance", class: "DRUID", want: []string{mwGroupLine, "learnable by level 25:", mwFirst(t, "DRUID", "Cat Form"), "Not yet at level 25: " + mwFirst(t, "DRUID", "Travel Form")}, game: "Bear 10, Aquatic 16, Cat 20; Travel from 30", src: mwGroupSrc},
		{q: "Can I cast healing spells in Bear Form?", side: "Alliance", class: "DRUID", want: []string{stRule}, guide: 1, data: "the dataset holds no form rule", game: "a druid in Bear Form cannot cast until it shifts out", src: stRuleSrc, before: true},
		{q: "What does Travel Form do?", side: "Alliance", class: "DRUID", want: []string{stRule}, not: []string{mwGroupLine}, guide: 1, data: "the dataset holds no form effect", game: "a faster run speed outdoors", src: stRuleSrc, before: true},
		{q: "Which druid form is best for leveling?", side: "Alliance", class: "DRUID", want: []string{stRule}, guide: 1, data: "the dataset holds no form effect", game: "Cat Form for damage, Bear Form to tank", src: stRuleSrc, before: true},
		{q: "Does the druid Aquatic Form need a quest?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Aquatic Form", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the Aquatic Form class quest, level 16; quests_observed holds no Druid quest", game: "Aquatic Form is taught after a class quest", src: stSpellSrc},
		{q: "What level does a druid get Moonkin Form?", side: "Alliance", class: "DRUID", want: []string{"- Moonkin Form (druid): a talent (talent_nodes)"}, not: []string{stTalent}, game: "a Balance talent; class_spells lists it at level 40", src: stSpellSrc},
	})
}

// TestOfflineBenchmarkWarlockMinionSpells: a minion's own spell is no Summon spell; Enslave Demon is the dataset's Subjugate Demon.
func TestOfflineBenchmarkWarlockMinionSpells(t *testing.T) {
	summonImp := "- Summon Imp (warlock)"
	mwRun(t, "warlock-minion-spells", "Offline warlock minions: a minion's spells, Enslave Demon and the demon list", []mwCase{
		{q: "Where do I train my Imp's Firebolt?", side: "Horde", class: "WARLOCK", want: []string{stMinion}, not: []string{summonImp}, guide: 1, data: "the dataset holds no minion spell", game: "the demon trainer teaches a minion's spells", src: stPetSrc},
		{q: "What level does an Imp learn Firebolt rank 2?", side: "Horde", class: "WARLOCK", want: []string{stMinion}, not: []string{summonImp}, guide: 1, data: "the dataset holds no minion spell", game: "Firebolt rank 2 is taught to the Imp by the demon trainer", src: stPetSrc, before: true},
		{q: "What level does a Voidwalker get Torment rank 3?", side: "Horde", class: "WARLOCK", want: []string{stMinion}, not: []string{"- Summon Voidwalker (warlock)"}, guide: 1, data: "the dataset holds no minion spell", game: "Torment rank 3 is taught to the Voidwalker by the demon trainer", src: stPetSrc, before: true},
		{q: "What level does a warlock get Enslave Demon?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Subjugate Demon", 1}}, want: []string{"- Subjugate Demon (warlock): Rank 1 level 30"}, not: []string{mwGroupLine}, guide: 1, game: "Enslave Demon, level 30; the dataset names it Subjugate Demon", src: stSpellSrc, before: true},
		{q: "What level does a warlock get Subjugate Demon?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Subjugate Demon", 1}}, game: "Subjugate Demon at level 30", src: stSpellSrc},
		{q: "What level does a warlock learn Summon Felhunter?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Summon Felhunter", 0}}, game: "Summon Felhunter at level 30", src: stSpellSrc},
		{q: "Which warlock pet should I use at level 20?", side: "Horde", class: "WARLOCK", want: []string{stMinion}, guide: 1, data: "the dataset holds no minion role", game: "the Voidwalker or the Succubus by role", src: stPetSrc},
		{q: "Do I need a soul shard to summon a Voidwalker?", side: "Horde", class: "WARLOCK", want: []string{"Class reagents, soul shards, totems and rituals:"}, guide: 1, data: "the dataset holds no soul shard rule", game: "a summon uses a soul shard", src: stPetSrc},
	})
}

// TestOfflineBenchmarkPaladinAuras: the level of each aura and of the groups a level has.
func TestOfflineBenchmarkPaladinAuras(t *testing.T) {
	group := []string{mwGroupLine, mwFirst(t, "PALADIN", "Devotion Aura"), mwFirst(t, "PALADIN", "Retribution Aura"), mwFirst(t, "PALADIN", "Concentration Aura"), mwFirst(t, "PALADIN", "Fire Resistance Aura")}
	mwRun(t, "paladin-auras", "Offline paladin auras: levels, ranks and the auras a level has", []mwCase{
		{q: "What level does a paladin get Devotion Aura?", side: "Alliance", class: "PALADIN", spells: []mwSpell{{"PALADIN", "Devotion Aura", 7}}, want: []string{"7 ranks, the highest Rank 7 at level 60"}, game: "Devotion Aura from level 1, seven ranks", src: stSpellSrc},
		{q: "What level does a paladin learn Retribution Aura?", side: "Alliance", class: "PALADIN", spells: []mwSpell{{"PALADIN", "Retribution Aura", 1}}, game: "Retribution Aura at level 16", src: stSpellSrc},
		{q: "When can a paladin use Concentration Aura?", side: "Alliance", class: "PALADIN", spells: []mwSpell{{"PALADIN", "Concentration Aura", 0}}, game: "Concentration Aura at level 22", src: stSpellSrc},
		{q: "What level is Fire Resistance Aura rank 2?", side: "Alliance", class: "PALADIN", spells: []mwSpell{{"PALADIN", "Fire Resistance Aura", 2}}, want: []string{"Rank 2: level 48."}, game: "Fire Resistance Aura rank 2 at level 48", src: stSpellSrc},
		{q: "Which auras does a paladin get and when?", side: "Alliance", class: "PALADIN", want: group, game: "Devotion 1, Retribution 16, Concentration 22, the resistance auras from 28", src: stGroupSrc, before: true},
		{q: "Which auras can a level 30 paladin use?", side: "Alliance", class: "PALADIN", want: []string{mwGroupLine, "learnable by level 30:", mwFirst(t, "PALADIN", "Concentration Aura"), "Not yet at level 30: " + mwFirst(t, "PALADIN", "Frost Resistance Aura")}, game: "Devotion, Retribution, Concentration and two resistance auras by 30", src: stGroupSrc, before: true},
		{q: "What level is Sanctity Aura?", side: "Alliance", class: "PALADIN", want: group[:2], data: "the dataset holds no Sanctity Aura row, talent or spell", game: "a Retribution talent", src: stTalentSrc, before: true},
		{q: "What does Devotion Aura do?", side: "Alliance", class: "PALADIN", want: []string{stRule}, not: []string{mwGroupLine}, guide: 1, data: "the dataset holds no aura effect", game: "more armor for the party", src: stRuleSrc, before: true},
		{q: "Do paladin auras stack with a second paladin's?", side: "Alliance", class: "PALADIN", want: []string{stRule}, not: []string{stStack}, guide: 1, data: "the dataset holds no aura rule", game: "one aura of a kind applies; the stronger holds", src: stRuleSrc, before: true},
		{q: "How many auras can a paladin have active?", side: "Alliance", class: "PALADIN", want: []string{stRule}, guide: 1, data: "the dataset holds no aura rule", game: "one aura at a time from one paladin", src: stRuleSrc, before: true},
	})
}

// TestOfflineBenchmarkPaladinBlessings: the level of each blessing and of the blessings a level has.
func TestOfflineBenchmarkPaladinBlessings(t *testing.T) {
	mwRun(t, "paladin-blessings", "Offline paladin blessings: levels, ranks, greater blessings and the blessings a level has", []mwCase{
		{q: "What level is Blessing of Kings?", side: "Alliance", class: "PALADIN", spells: []mwSpell{{"PALADIN", "Blessing of Kings", 0}}, game: "Blessing of Kings, a paladin spell the class guides place at level 20", src: stSpellSrc},
		{q: "When do paladins get Blessing of Freedom?", side: "Alliance", class: "PALADIN", spells: []mwSpell{{"PALADIN", "Blessing of Freedom", 0}}, game: "Blessing of Freedom at level 18", src: stSpellSrc},
		{q: "What level do paladins get Greater Blessing of Might?", side: "Alliance", class: "PALADIN", spells: []mwSpell{{"PALADIN", "Greater Blessing of Might", 1}}, want: []string{"2 ranks, the highest Rank 2 at level 60"}, game: "Greater Blessing of Might at level 52", src: stSpellSrc},
		{q: "Which blessings does a level 30 paladin have?", side: "Alliance", class: "PALADIN", want: []string{mwGroupLine, "learnable by level 30:", mwFirst(t, "PALADIN", "Blessing of Might"), mwFirst(t, "PALADIN", "Blessing of Freedom"), "Not yet at level 30: " + mwFirst(t, "PALADIN", "Blessing of Sacrifice")}, game: "Might, Protection, Wisdom and Freedom by 30", src: stGroupSrc, before: true},
		{q: "What blessings does a paladin learn and at what levels?", side: "Alliance", class: "PALADIN", want: []string{mwGroupLine, mwFirst(t, "PALADIN", "Blessing of Might"), mwFirst(t, "PALADIN", "Blessing of Protection"), mwFirst(t, "PALADIN", "Greater Blessing of Kings")}, game: "Might 4, Protection 10, Wisdom 14, Freedom 18", src: stGroupSrc, before: true},
		{q: "What level is Blessing of Salvation?", side: "Alliance", class: "PALADIN", want: []string{mwGroupLine}, data: "the dataset holds no Blessing of Salvation row", game: "Blessing of Salvation at level 26", src: stGroupSrc, before: true},
		{q: "What level is Blessing of Sanctuary?", side: "Alliance", class: "PALADIN", want: []string{mwGroupLine}, data: "the dataset holds no Blessing of Sanctuary row", game: "a Protection talent", src: stGroupSrc, before: true},
		{q: "How long does Blessing of Might last?", side: "Alliance", class: "PALADIN", want: []string{stRule}, not: []string{mwGroupLine}, guide: 1, data: "the dataset holds no blessing duration", game: "a blessing lasts minutes; a greater blessing longer", src: stRuleSrc, before: true},
		{q: "Which blessing is best for a warrior?", side: "Alliance", class: "PALADIN", want: []string{stRule}, guide: 1, data: "the dataset holds no blessing effect", game: "Might for a warrior", src: stRuleSrc, before: true},
		// a cat's or a bear's form, a stance or an aura named in a plain item question adds no rule line
		{q: "What level does a mage learn Frostbolt?", side: "Horde", class: "MAGE", not: []string{stRule}, game: "a mage question: no rule line", src: stQuietSrc},
	})
}

// ---- the data findings ----

func TestOfflineBenchmarkStanceAuraBlessingFormDataFindings(t *testing.T) {
	var out []benchRow
	for _, g := range []struct{ what, game, src string }{
		{"stance, aura, blessing and form rules: the bonus or penalty of a stance or form, which ability needs which stance or form, the rage kept on a switch, an aura's or a blessing's effect, range, duration, mana cost and stacking, and how many are active", "a stance sets damage, threat and which abilities work; an aura reaches the party; a blessing lasts minutes on one target", stRuleSrc},
		{"class_spells rows for the paladin's Sanctity Aura, Blessing of Salvation, Blessing of Light and Blessing of Sanctuary (and their Greater blessings); the dataset holds Devotion, Retribution, Concentration and the three resistance auras, and the blessings of Might, Protection, Wisdom, Freedom, Kings and Sacrifice", "the Forever paladin lists Sanctity Aura (a talent), Salvation (level 26), Light (level 40) and Sanctuary (a talent)", stTalentSrc},
		{"a level for a talent: talent_nodes names Shadowform, Moonkin Form and Trueshot Aura with no tier, row or level, and class_spells has no row for Shadowform", "Shadowform is a Shadow talent bought with a talent point", stTalentSrc},
		{"a warlock minion's spells (Firebolt, Torment, Blood Pact, Phase Shift, Lash of Pain, Spell Lock) and the demon trainer's levels", "a minion learns its spells from the demon trainer, one rank at a time", stPetSrc},
		{"the quests that teach the warrior's Defensive and Berserker Stances, the druid's forms and the warlock's minions (quests_observed holds a few Warlock quests only)", "each is taught after a class quest", stSpellSrc},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, g.src, "differ (data): the dataset holds no such row, so the advisor says so and names none"})
	}
	finish(t, "advice-stance-aura-blessing-form-data", "Offline stances, auras, blessings, forms, talents and minion spells: what the dataset does not hold", out)
}
