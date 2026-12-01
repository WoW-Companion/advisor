package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline hunter pet, warlock minion, class quest and racial ability benchmark: what the advisor puts in front of the model when a player asks how to tame a pet, what a pet eats or
// learns, what a warlock's minions do and which quests give them, which quest a class does for a spell, stance, form or mount, and what a race's passive or active ability does, beside the
// dataset and the game's guides, with no network. It adds to the hunter pet, class utility, class quest and racial benchmarks the questions put in other words: "which pet should I use for
// raiding", "what does Mend Pet do", "can my voidwalker tank", "which class has a quest for a flying form", "can a dwarf priest cast Fear Ward", "which race is best for a hunter". The dataset
// holds no pet diet, family name, tameable flag, pet ability row, minion creature or ability, racial row, class quest line or quest reward, and class_spells carries a priest's racial spells with
// no race, so each case it cannot answer checks that the advisor says so and names nothing from memory. What the dataset does hold (the level of each pet, minion and racial spell, a few
// warlock quests by title and level) is checked against the guides' values. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	pmPetSrc    = "dataset npcs (creature_type, numeric family_id only), items (no diet column), class_spells (class_id 3: no pet ability rows); game: Warcraft Wiki Hunter pets, Pet food, Taming (families, diets, pet skills taught by Beast Training and pet books)"
	pmPetFxSrc  = "dataset class_spells (class_id 3: name, rank, level; no effect, cost, cooldown or range column); game: Warcraft Wiki Mend Pet, Revive Pet, Beast Lore, Scare Beast, Bestial Wrath"
	pmMinionSrc = "dataset class_spells (class_id 9: summon spell names and levels only), npcs (no minion link); game: Warcraft Wiki Warlock minions (Imp, Voidwalker, Succubus, Felhunter), their abilities and roles"
	pmMountSrc  = "dataset items (a mount's required level and binding only; no riding, class mount spell or quest row); game: Warcraft Wiki Warlock class quests (Felsteed at 40, Dreadsteed at 60), Paladin class quests (Warhorse at 40, Charger at 60)"
	pmQuestSrc  = "dataset quest_lines (three lines, none a class's), quests_observed (a few class quests by title, level and side); game: Warcraft Wiki class quests and the Forever guides' class quest pages"
	pmRaceSrc   = "dataset has no race table, racial ability or passive row (class_spells has a priest's racial spells with no race); game: Warcraft Wiki Racial abilities (Classic Era races)"
	pmLevelSrc  = "dataset class_spells (name, rank, level; the level a rank is learnable); game: Warcraft Wiki class spell pages"
	pmCtlSrc    = "no pet, minion, class quest or racial question: the line must not be added"
)

type pmCase struct {
	q, class      string // the question and the capture's class token for the spell levels
	has           string // markers the facts must carry, "|" between
	not           string // markers the facts must not carry
	game, src     string
	spell, wantLv string // a spell the facts must give the level of, and the level
}

func pmFacts(t *testing.T, q, class string) string {
	t.Helper()
	facts, _, _ := cfFacts(t, q)
	c := ieChar(60)
	c.Class = class
	if sf := ask.SpellFacts(c, usabStore(), q); sf != "" {
		facts += "\n" + sf
	}
	return facts
}

func pmRun(t *testing.T, area, title string, cases []pmCase) {
	var out []benchRow
	for _, tc := range cases {
		facts := pmFacts(t, tc.q, tc.class)
		var bad []string
		got := "no line added"
		if tc.has != "" {
			got = "the line(s) " + tc.has
			for _, m := range strings.Split(tc.has, "|") {
				if !strings.Contains(facts, m) {
					bad = append(bad, "no line "+m)
				}
			}
		}
		for _, m := range strings.Split(tc.not, "|") {
			if m != "" && strings.Contains(facts, m) {
				bad = append(bad, "the line "+m+" was added to another question")
			}
		}
		ref := "no row for it: say so, name none; game: " + tc.game
		if tc.has == "" {
			ref = tc.game
		}
		if tc.spell != "" {
			want := "level " + tc.wantLv
			var lines []string
			for _, l := range strings.Split(facts, "\n") {
				if strings.Contains(l, tc.spell+" (") {
					lines = append(lines, l)
				}
			}
			if len(lines) == 0 || !strings.Contains(lines[0], want) {
				bad = append(bad, fmt.Sprintf("%s: %q is not in the spell levels", tc.spell, want))
			}
			got = "the spell level line: " + strings.Join(lines, " ")
			ref = fmt.Sprintf("%s learned at %s; game: %s", tc.spell, want, tc.game)
		}
		if len(bad) > 0 {
			got = "missing: " + strings.Join(bad, "; ")
		}
		out = append(out, benchRow{"\"" + tc.q + "\"", got, ref, tc.src, resultIf(len(bad) == 0, strings.Join(bad, "; "))})
	}
	finish(t, area, title, out)
}

const (
	pmPet    = "Hunter pets, diet, abilities and taming:"
	pmPetFx  = "Hunter pet spells (Call Pet"
	pmMinion = "Warlock minions:"
	pmQuest  = "Class quest chains:"
	pmRacial = "Racial traits:"
	pmRiding = "Riding and mounts:"
)

func TestOfflineBenchmarkPetTamingAbilities(t *testing.T) {
	pmRun(t, "pets-taming", "Offline hunter pets: taming, diet, abilities, choice", []pmCase{
		{q: "How do I tame a bear?", class: "HUNTER", has: pmPet, game: "Tame Beast on a beast of the family; Beast Training teaches its skills", src: pmPetSrc},
		{q: "What does a wolf eat?", class: "HUNTER", has: pmPet, game: "wolves eat meat", src: pmPetSrc},
		{q: "What does a tallstrider eat?", class: "HUNTER", has: pmPet, game: "tallstriders eat fruit, fungus and cheese", src: pmPetSrc},
		{q: "Can I feed my pet Boar Ribs?", class: "HUNTER", has: pmPet, game: "Boar Ribs is meat, which most beasts eat", src: pmPetSrc},
		{q: "Can I tame a gorilla?", class: "HUNTER", has: pmPet, game: "gorillas are a tameable family in Classic", src: pmPetSrc},
		{q: "Can I tame a dragonkin?", class: "HUNTER", has: pmPet, game: "dragonkin cannot be tamed in Classic", src: pmPetSrc},
		{q: "How do I teach my pet Dash?", class: "HUNTER", has: pmPet, game: "Dash is a pet ability learned by Beast Training or a pet skill book, not a hunter spell", src: pmPetSrc},
		{q: "Can my pet use Prowl?", class: "HUNTER", has: pmPet, game: "Prowl is a cat ability a pet learns from a skill book", src: pmPetSrc},
		{q: "How many pets can I keep in the stable?", class: "HUNTER", has: pmPet, game: "the stable holds the pets of the slots bought from a stable master", src: pmPetSrc},
		{q: "Does my pet level with me?", class: "HUNTER", has: pmPet, game: "a pet gains levels with the hunter, up to the hunter's level", src: pmPetSrc},
		{q: "Which pet should I use for raiding as a hunter?", class: "HUNTER", has: pmPet, game: "the choice rests on a family's abilities and diet; the data holds none", src: pmPetSrc},
		{q: "What are the best pets for hunters in Classic?", class: "HUNTER", has: pmPet, game: "the choice rests on a family's abilities and diet; the data holds none", src: pmPetSrc},
		{q: "Which pet does the most damage?", class: "HUNTER", has: pmPet, game: "pet damage depends on its family; the data holds no pet stats", src: pmPetSrc},
		{q: "What does Bestial Wrath do?", class: "HUNTER", has: pmPet, game: "Bestial Wrath enrages the pet; its effect is in no table", src: pmPetFxSrc},
		{q: "What is Cobra Reflexes?", class: "HUNTER", has: pmPet, game: "a pet passive of the serpent skill; no pet ability row", src: pmPetFxSrc},
	})
}

func TestOfflineBenchmarkPetSpellsAndLevels(t *testing.T) {
	pmRun(t, "pets-spells", "Offline hunter pet spells: effects with no row, levels with a row", []pmCase{
		{q: "What does Mend Pet do?", class: "HUNTER", has: pmPetFx, game: "Mend Pet heals the pet over time", src: pmPetFxSrc},
		{q: "What does Revive Pet do?", class: "HUNTER", has: pmPetFx, game: "Revive Pet raises a dead pet", src: pmPetFxSrc},
		{q: "What does Beast Lore do?", class: "HUNTER", has: pmPetFx, game: "Beast Lore shows a beast's family, diet and abilities", src: pmPetFxSrc},
		{q: "How long does Scare Beast last?", class: "HUNTER", has: pmPetFx, game: "Scare Beast fears a beast for a time that rises with its rank", src: pmPetFxSrc},
		{q: "At what level do I get Tame Beast?", class: "HUNTER", has: pmPet, spell: "Tame Beast", wantLv: "10", game: "Tame Beast is learned at level 10 (a quest)", src: pmLevelSrc},
		{q: "At what level does a hunter learn Mend Pet?", class: "HUNTER", spell: "Mend Pet", wantLv: "12", game: "Mend Pet rank 1 at level 12", src: pmLevelSrc},
		{q: "At what level does a hunter learn Eyes of the Beast?", class: "HUNTER", spell: "Eyes of the Beast", wantLv: "14", game: "Eyes of the Beast at level 14", src: pmLevelSrc},
		{q: "At what level does a hunter learn Beast Lore?", class: "HUNTER", spell: "Beast Lore", wantLv: "24", game: "Beast Lore at level 24", src: pmLevelSrc},
		{q: "At what level does a hunter learn Scare Beast?", class: "HUNTER", spell: "Scare Beast", wantLv: "14", game: "Scare Beast rank 1 at level 14", src: pmLevelSrc},
		{q: "At what level does a hunter learn Revive Pet?", class: "HUNTER", spell: "Revive Pet", wantLv: "10", game: "Revive Pet at level 10", src: pmLevelSrc},
	})
}

func TestOfflineBenchmarkWarlockMinions(t *testing.T) {
	pmRun(t, "minions", "Offline warlock minions: abilities, roles, quests, mounts, levels", []pmCase{
		{q: "How do I get a Felhunter?", class: "WARLOCK", has: pmMinion, game: "Summon Felhunter is learned at level 30 after a class quest", src: pmMinionSrc},
		{q: "What does a Succubus do?", class: "WARLOCK", has: pmMinion, game: "the Succubus is the damage minion (Lash of Pain, Seduction, Soothing Kiss)", src: pmMinionSrc},
		{q: "Can my voidwalker tank?", class: "WARLOCK", has: pmMinion, game: "the Voidwalker is the tanking minion (Torment, Sacrifice, Consume Shadows)", src: pmMinionSrc},
		{q: "How do I make my imp stronger?", class: "WARLOCK", has: pmMinion, game: "the Imp's Firebolt, Blood Pact and Fire Shield ranks come as grimoires from a demon trainer", src: pmMinionSrc},
		{q: "Which minion should a warlock use for leveling?", class: "WARLOCK", has: pmMinion, game: "the choice rests on a minion's abilities; the data holds none", src: pmMinionSrc},
		{q: "What does Enslave Demon do?", class: "WARLOCK", has: pmMinion, game: "Enslave Demon takes control of a demon for a time", src: pmMinionSrc},
		{q: "What does the Felguard do?", class: "WARLOCK", has: pmMinion, game: "the Felguard is a Demonology talent minion of Burning Crusade, not a Classic Era trainer spell", src: pmMinionSrc},
		{q: "What does Sacrifice do to a voidwalker?", class: "WARLOCK", has: pmMinion, game: "Sacrifice shields the warlock and costs the Voidwalker", src: pmMinionSrc},
		{q: "Which quest gives the Voidwalker?", class: "WARLOCK", has: pmMinion + "|" + pmQuest, game: "Summon Voidwalker is learned at level 10 after a class quest", src: pmQuestSrc},
		{q: "Does Summon Imp need a soul shard?", class: "WARLOCK", has: pmMinion + "|Class reagents, soul shards", game: "Summon Imp needs no soul shard", src: pmMinionSrc},
		{q: "How do I get the warlock mount at level 40?", class: "WARLOCK", has: pmRiding, game: "Summon Felsteed is a level 40 class quest reward", src: pmMountSrc},
		{q: "How do I get the Dreadsteed?", class: "WARLOCK", has: pmRiding, game: "Summon Dreadsteed is a level 60 class quest chain reward", src: pmMountSrc},
		{q: "At what level does a warlock learn Summon Imp?", class: "WARLOCK", spell: "Summon Imp", wantLv: "1", game: "Summon Imp at level 1", src: pmLevelSrc},
		{q: "At what level does a warlock learn Summon Voidwalker?", class: "WARLOCK", spell: "Summon Voidwalker", wantLv: "10", game: "Summon Voidwalker at level 10", src: pmLevelSrc},
		{q: "At what level does a warlock learn Summon Succubus?", class: "WARLOCK", spell: "Summon Succubus", wantLv: "20", game: "Summon Succubus at level 20", src: pmLevelSrc},
		{q: "At what level does a warlock learn Summon Felhunter?", class: "WARLOCK", spell: "Summon Felhunter", wantLv: "30", game: "Summon Felhunter at level 30", src: pmLevelSrc},
		{q: "At what level does a warlock learn Eye of Kilrogg?", class: "WARLOCK", spell: "Eye of Kilrogg", wantLv: "22", game: "Eye of Kilrogg at level 22", src: pmLevelSrc},
		{q: "At what level does a warlock learn Ritual of Doom?", class: "WARLOCK", spell: "Ritual of Doom", wantLv: "60", game: "Ritual of Doom at level 60", src: pmLevelSrc},
	})
}

func TestOfflineBenchmarkClassQuests(t *testing.T) {
	pmRun(t, "class-quests", "Offline class quests: spells, stances, forms, mounts, totems", []pmCase{
		{q: "Where do I get the warrior Berserker Stance quest?", class: "WARRIOR", has: pmQuest, game: "the Berserker Stance quest is a warrior class quest from level 30", src: pmQuestSrc},
		{q: "What does the warrior Defensive Stance quest give?", class: "WARRIOR", has: pmQuest + "|Quest rewards:", game: "the Defensive Stance quest at level 10 teaches the stance", src: pmQuestSrc},
		{q: "What is the rogue poisons quest at level 20?", class: "ROGUE", has: pmQuest, game: "the Poisons quest at level 20 teaches the poison skill", src: pmQuestSrc},
		{q: "What is the druid Bear Form quest?", class: "DRUID", has: pmQuest, game: "Bear Form is a level 10 druid quest", src: pmQuestSrc},
		{q: "Where do I find the druid Moonglade quest?", class: "DRUID", has: pmQuest, game: "druid class quests lead to Moonglade", src: pmQuestSrc},
		{q: "Where do I start the shaman fire totem quest?", class: "SHAMAN", has: pmQuest, game: "the Fire totem quest is a low level shaman quest", src: pmQuestSrc},
		{q: "What does the shaman Earth Totem quest need?", class: "SHAMAN", has: pmQuest + "|Class reagents, soul shards", game: "the Earth totem quest is a low level shaman quest", src: pmQuestSrc},
		{q: "What is the paladin mount quest?", class: "PALADIN", has: pmQuest + "|" + pmRiding, game: "Summon Warhorse is a level 40 paladin class quest", src: pmMountSrc},
		{q: "Where do I learn the paladin Redemption quest?", class: "PALADIN", has: pmQuest, game: "Redemption is learned from the paladin trainer at level 12", src: pmQuestSrc},
		{q: "What does the priest class quest at level 20 give?", class: "PRIEST", has: pmQuest + "|Quest rewards:", game: "a level 20 priest class quest teaches an ability", src: pmQuestSrc},
		{q: "What does the mage class quest need?", class: "MAGE", has: pmQuest, game: "mage class quests teach teleports and spells", src: pmQuestSrc},
		{q: "Where do I get the hunter pet quest in Durotar?", class: "HUNTER", has: pmQuest, game: "the hunter Tame Beast quest is at level 10", src: pmQuestSrc},
		{q: "Which class has a quest for a flying form?", class: "DRUID", has: pmQuest, game: "no Classic class has a flying form quest; Flight Form is a Burning Crusade druid spell", src: pmQuestSrc},
		{q: "Where do I start the warlock Summon Voidwalker quest?", class: "WARLOCK", has: pmQuest + "|" + pmMinion, game: "the Voidwalker quest starts from a warlock trainer at level 10", src: pmQuestSrc},
		{q: "Which quest teaches the Succubus, Devourer of Souls?", class: "WARLOCK", has: pmQuest + "|" + pmMinion, game: "the Succubus is taught after the level 20 warlock quest line", src: pmQuestSrc},
		{q: "What level is the Felhunter quest?", class: "WARLOCK", has: pmQuest + "|" + pmMinion, game: "the Felhunter quest Tome of the Cabal is level 30", src: pmQuestSrc},
	})
}

// pmQuestRow is a quests_observed row of a class heading, for the few class quests the dataset holds.
func pmQuestRow(t *testing.T, id int64) store.Row {
	t.Helper()
	rows, err := store.NewDir("../../testdata/places_snapshot").Filter("quests_observed", store.Range{Column: "quest_id", Min: id, Max: id})
	if err != nil || len(rows) == 0 {
		t.Fatalf("quest %d is not in the snapshot", id)
	}
	return rows[0]
}

// TestOfflineBenchmarkClassQuestRows: the class quests the dataset's quests_observed holds, against the levels and sides the guides give.
func TestOfflineBenchmarkClassQuestRows(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		id              int64
		title, category string
		level           int64
		faction, game   string
	}{
		{1513, "The Binding", "Warlock", 20, "horde", "The Binding: a Horde warlock level 20 quest of the Succubus line"},
		{1507, "Devourer of Souls", "Warlock", 20, "horde", "Devourer of Souls: a Horde warlock level 20 quest"},
		{1801, "Tome of the Cabal", "Warlock", 30, "horde", "Tome of the Cabal: the Horde warlock level 30 quest of the Felhunter line"},
	} {
		r := pmQuestRow(t, tc.id)
		var bad []string
		if text(r["title"]) != tc.title || text(r["category"]) != tc.category {
			bad = append(bad, fmt.Sprintf("row %d is %q under %q", tc.id, text(r["title"]), text(r["category"])))
		}
		if num(r["level"]) != tc.level {
			bad = append(bad, fmt.Sprintf("level %d, want %d", num(r["level"]), tc.level))
		}
		if text(r["faction"]) != tc.faction {
			bad = append(bad, fmt.Sprintf("side %q, want %q", text(r["faction"]), tc.faction))
		}
		q := "What is the minimum level for " + tc.title + "?"
		facts, _, _ := cfFacts(t, q)
		if !strings.Contains(facts, "Quest minimum level:") {
			bad = append(bad, "no minimum level line")
		}
		out = append(out, benchRow{"\"" + q + "\"", fmt.Sprintf("the minimum level line (the reported level is not a minimum); dataset row %d: level %d, %s, %s", tc.id, num(r["level"]), text(r["faction"]), text(r["category"])), tc.game, "dataset quests_observed (title, level, faction, category); game: Warcraft Wiki class quests", resultIf(len(bad) == 0, strings.Join(bad, "; "))})
	}
	finish(t, "class-quest-rows", "Offline class quests: rows the dataset holds", out)
}

func TestOfflineBenchmarkRacialAbilities(t *testing.T) {
	pmRun(t, "racials", "Offline racial abilities: effects, races, weapon bonuses, best race", []pmCase{
		{q: "What is the Tauren racial?", class: "HUNTER", has: pmRacial, game: "War Stomp, Endurance, Cultivation, Nature Resistance", src: pmRaceSrc},
		{q: "Does Blood Fury work for hunters?", class: "HUNTER", has: pmRacial, game: "Blood Fury raises attack power and spell damage for orcs", src: pmRaceSrc},
		{q: "Is Blood Fury better than Berserking?", class: "HUNTER", has: pmRacial, game: "Blood Fury is an orc racial and Berserking a troll one", src: pmRaceSrc},
		{q: "What does Berserking do?", class: "ROGUE", has: pmRacial, game: "Berserking is a troll racial that raises attack and casting speed", src: pmRaceSrc},
		{q: "Does Shadowmeld work in combat?", class: "ROGUE", has: pmRacial, game: "Shadowmeld is a night elf racial that cannot be used in combat", src: pmRaceSrc},
		{q: "What does Cannibalize do?", class: "ROGUE", has: pmRacial, game: "Cannibalize is the undead racial that restores health from a corpse", src: pmRaceSrc},
		{q: "What does Escape Artist do for gnomes?", class: "ROGUE", has: pmRacial, game: "Escape Artist frees a gnome from a root or slow", src: pmRaceSrc},
		{q: "Does War Stomp stun?", class: "WARRIOR", has: pmRacial, game: "War Stomp stuns nearby enemies for a short time", src: pmRaceSrc},
		{q: "Do orcs get a bonus to axes?", class: "WARRIOR", has: pmRacial, game: "orcs have Axe Specialization", src: pmRaceSrc},
		{q: "What is Perception?", class: "ROGUE", has: pmRacial, game: "Perception is the human racial that raises stealth detection", src: pmRaceSrc},
		{q: "What does Diplomacy do?", class: "WARRIOR", has: pmRacial, game: "Diplomacy is the human racial that raises reputation gains", src: pmRaceSrc},
		{q: "Can a dwarf priest cast Fear Ward?", class: "PRIEST", has: pmRacial + "|plain priest rows", game: "Fear Ward is a dwarf priest racial spell", src: pmRaceSrc},
		{q: "What is Hex of Weakness?", class: "PRIEST", has: pmRacial + "|plain priest rows", game: "Hex of Weakness is a troll priest racial spell", src: pmRaceSrc},
		{q: "Which race gets Devouring Plague?", class: "PRIEST", has: pmRacial + "|plain priest rows", game: "Devouring Plague is an undead priest racial spell", src: pmRaceSrc},
		{q: "What is the troll priest racial spell?", class: "PRIEST", has: pmRacial, game: "troll priests have Hex of Weakness and Shadowguard", src: pmRaceSrc},
		{q: "Which race is best for a hunter?", class: "HUNTER", has: pmRacial, game: "the choice rests on racials; the data holds none", src: pmRaceSrc},
		{q: "What is the best race for a warlock?", class: "WARLOCK", has: pmRacial, game: "the choice rests on racials; the data holds none", src: pmRaceSrc},
		{q: "At what level does a priest learn Fear Ward?", class: "PRIEST", spell: "Fear Ward", wantLv: "20", game: "Fear Ward at level 20 (dwarf)", src: pmLevelSrc},
		{q: "At what level does a priest learn Hex of Weakness?", class: "PRIEST", spell: "Hex of Weakness", wantLv: "10", game: "Hex of Weakness rank 1 at level 10 (troll)", src: pmLevelSrc},
		{q: "At what level does a priest learn Devouring Plague?", class: "PRIEST", spell: "Devouring Plague", wantLv: "20", game: "Devouring Plague rank 1 at level 20 (undead)", src: pmLevelSrc},
	})
}

// TestOfflineBenchmarkPetMinionControls: questions that are none of these get none of the lines.
func TestOfflineBenchmarkPetMinionControls(t *testing.T) {
	pmRun(t, "pets-controls", "Offline pets, minions, class quests, racials: questions that get no such line", []pmCase{
		{q: "Which companion pet can I buy in Stormwind?", class: "HUNTER", not: pmPet + "|" + pmMinion, game: "a companion pet is a vanity item, not a hunter's pet", src: pmCtlSrc},
		{q: "What gear should my warlock wear?", class: "WARLOCK", not: pmMinion + "|" + pmPet, game: "gear, not a minion", src: pmCtlSrc},
		{q: "Which race can be a paladin?", class: "PALADIN", has: "Race, class and faction access:", not: pmRacial, game: "humans and dwarves; the access line, not the racial one", src: pmCtlSrc},
		{q: "What level is the Scarlet Monastery?", class: "HUNTER", not: pmPet + "|" + pmMinion + "|" + pmRacial + "|" + pmQuest, game: "a dungeon's level range", src: pmCtlSrc},
		{q: "Where do I find the hunter trainer in Orgrimmar?", class: "HUNTER", not: pmPet + "|" + pmQuest, game: "a trainer's place, not a pet or a quest", src: pmCtlSrc},
	})
}
