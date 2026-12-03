package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline armor and weapon proficiency by class, racial trait, hunter pet diet and skill, and riding skill benchmark: what the advisor puts in front of the model when a player asks, in
// other words than the earlier benchmarks, which armor a class gets and when, which weapons a class can use, what a race gives, what a pet eats or learns, and what the riding skill asks, beside
// the dataset's rows and the game's own values (the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite), with no network. The dataset holds the weapon skills a class can
// learn (weapon_skills) and no armor proficiency table, no race table or racial row, no pet diet or pet skill row and no riding skill, trainer or cost, so a case it cannot answer checks that
// the advisor says so, names nothing from memory and lets the model read a guide page. A row marked "before" gave the model no line, a wrong one, or no guide to read, before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	axArmorSrc  = "game armor proficiency (cloth, leather, mail, plate; mail and plate from level 40; shields: warrior, paladin, shaman); the dataset holds no armor proficiency table"
	axWeaponSrc = "dataset weapon_skills (learnable per class); game weapon proficiency (Warcraft Wiki, Weapon skill; WoW Forever lets a priest learn Staves, a rogue One-Handed Axes, a druid Polearms)"
	axRaceSrc   = "dataset: no race table, racial ability or passive row; game: Warcraft Wiki Racial abilities and the Forever race pages"
	axPetSrc    = "dataset: no pet diet, family name or pet skill row (npcs has a numeric family id, items no food type); game: Warcraft Wiki Pet food, Pet skills, Forever hunter pet guide"
	axRideSrc   = "dataset: no riding skill, trainer or cost (items hold a mount's level and binding); game: Forever riding guide, Warcraft Wiki Riding"
	axQuietSrc  = "no such question: the line must not be added"

	axArmorLine = "Weapon and armor rules by class"
	axRaceLine  = "Racial traits:"
	axPetLine   = "Hunter pets, diet, abilities and taming:"
	axRideLine  = "Riding and mounts:"
)

// axFacts is every facts line the advisor adds for a question of this benchmark's kinds, for a character of the class and level 60, in the order the ask path adds them.
func axFacts(q, class string) (all, armor string) {
	lv := 60
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: class, Level: &lv}
	armor = ask.ProficiencyFacts(c, usabStore(), q)
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), armor, ask.WeaponFacts(c, usabStore(), q), ask.SpellFacts(c, usabStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n"), armor
}

type axCase struct {
	q, class  string   // the question and the capture's class token
	line      string   // the class whose line of the proficiency facts is checked ("" checks every facts line)
	want, not []string // markers the checked facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own value differs from the game's: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

func axRun(t *testing.T, area, title string, cases []axCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		class := tc.class
		if class == "" {
			class = "WARRIOR"
		}
		facts, armor := axFacts(tc.q, class)
		checked := facts
		if tc.line != "" {
			checked = prClassLine(armor, tc.line)
		}
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(checked, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(checked, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(checked, n) {
				bad = "wrongly has " + n
				got = ptxAround(checked, n)
			}
		}
		if g := ask.GuideLookup(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(checked); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// axWeapons is the line of weapon skills a class can learn, as the game lists them (prGameWeapons).
func axWeapons(class string) string {
	return "can learn these weapon skills: " + strings.Join(prGameWeapons[class], ", ") + " ("
}

// TestOfflineBenchmarkArmorByClassWords: which armor a class gets and when, in the words a player uses: the advisor's own armor ladder (cloth, leather, mail and plate; mail and plate at level 40), with the
// class's line added for a question that names the class and asks what it gets, starts with, is limited to or wears before a level; a question about cloth or leather as a material is no such question.
func TestOfflineBenchmarkArmorByClassWords(t *testing.T) {
	axRun(t, "armor-by-class", "Offline armor by class: what a class gets, starts with and is limited to", []axCase{
		{q: "Do hunters ever get plate?", class: "HUNTER", line: "Hunter", want: []string{"Armor: leather until level 40, then mail."}, not: []string{"then plate"}, game: "a hunter wears leather, then mail from level 40, and never plate", src: axArmorSrc, before: true},
		{q: "Do shamans get plate armor?", class: "SHAMAN", line: "Shaman", want: []string{"Armor: leather until level 40, then mail."}, not: []string{"then plate"}, game: "a shaman wears leather, then mail from level 40, and never plate", src: axArmorSrc, before: true},
		{q: "Does a hunter get mail armor at 40?", class: "HUNTER", line: "Hunter", want: []string{"Armor: leather until level 40, then mail."}, game: "a hunter learns mail at level 40", src: axArmorSrc, before: true},
		{q: "Do paladins start with plate?", class: "PALADIN", line: "Paladin", want: []string{"Armor: mail until level 40, then plate."}, game: "a paladin starts in mail and learns plate at level 40", src: axArmorSrc, before: true},
		{q: "Does a priest ever get leather?", class: "PRIEST", line: "Priest", want: []string{"Armor: cloth at every level."}, not: []string{"then leather"}, game: "a priest wears cloth at every level", src: axArmorSrc, before: true},
		{q: "What do warriors wear before level 40?", line: "Warrior", want: []string{"Armor: mail until level 40, then plate."}, game: "a warrior wears mail until level 40", src: axArmorSrc, before: true},
		{q: "What gear type should a shaman wear after 40?", class: "SHAMAN", line: "Shaman", want: []string{"Armor: leather until level 40, then mail."}, game: "a shaman wears mail from level 40", src: axArmorSrc, before: true},
		{q: "What armor class is a mage limited to?", class: "MAGE", line: "Mage", want: []string{"Armor: cloth at every level."}, game: "a mage wears cloth only", src: axArmorSrc, before: true},
		{q: "Is a druid limited to leather?", class: "DRUID", line: "Druid", want: []string{"Armor: leather at every level."}, game: "a druid wears leather only", src: axArmorSrc, before: true},
		{q: "Is a priest restricted to cloth?", class: "PRIEST", line: "Priest", want: []string{"Armor: cloth at every level."}, game: "a priest wears cloth only", src: axArmorSrc, before: true},
		{q: "Which classes can wear plate armor?", line: "Paladin", want: []string{"then plate."}, game: "warriors and paladins wear plate from level 40", src: axArmorSrc},
		{q: "Which classes can wear mail?", line: "Shaman", want: []string{"then mail."}, game: "hunters and shamans learn mail at 40; warriors and paladins wear it from the start", src: axArmorSrc},
		{q: "Which armor does a level 20 paladin wear?", class: "PALADIN", line: "Paladin", want: []string{"Armor: mail until level 40, then plate."}, game: "a paladin of level 20 wears mail", src: axArmorSrc},
		{q: "When does a hunter stop wearing leather?", class: "HUNTER", line: "Hunter", want: []string{"Armor: leather until level 40, then mail."}, game: "a hunter changes to mail at level 40", src: axArmorSrc},
		{q: "Do hunters get leather from skinning boars?", class: "HUNTER", not: []string{axArmorLine}, guide: 0, game: "a skinning question: no armor line", src: axQuietSrc},
		{q: "Where do warriors get cloth for bandages?", not: []string{axArmorLine}, game: "a material question: no armor line", src: axQuietSrc},
	})
}

// TestOfflineBenchmarkWeaponsByClassWords: the weapons a class can use, in the words a player uses: the dataset's weapon_skills row of the class, which the game's own lists agree with.
func TestOfflineBenchmarkWeaponsByClassWords(t *testing.T) {
	axRun(t, "weapons-by-class", "Offline weapons by class: what a class can equip", []axCase{
		{q: "Which weapons can a priest equip?", line: "Priest", want: []string{axWeapons("Priest")}, game: "a priest learns Daggers, One-Handed Maces, Staves and Wands", src: axWeaponSrc},
		{q: "What weapons can warlocks equip?", line: "Warlock", want: []string{axWeapons("Warlock")}, game: "a warlock learns Daggers, One-Handed Swords, Staves and Wands", src: axWeaponSrc},
		{q: "Do druids get polearm skill?", line: "Druid", want: []string{"Polearms"}, game: "a druid learns Polearms on WoW Forever", src: axWeaponSrc},
		{q: "Can a priest use a crossbow?", class: "PRIEST", want: []string{"The class can learn: Daggers, One-Handed Maces, Staves, Wands."}, game: "a priest has no Crossbows skill", src: axWeaponSrc},
		{q: "Can mages use maces?", line: "Mage", want: []string{axWeapons("Mage")}, not: []string{"Maces"}, game: "a mage has no Maces skill", src: axWeaponSrc},
		{q: "Can a hunter use a two-handed mace?", line: "Hunter", want: []string{axWeapons("Hunter")}, not: []string{"Two-Handed Maces"}, game: "a hunter has no Two-Handed Maces skill", src: axWeaponSrc},
		{q: "Can rogues use two-handed weapons?", line: "Rogue", want: []string{axWeapons("Rogue")}, not: []string{"Two-Handed"}, game: "a rogue learns no Two-Handed skill", src: axWeaponSrc},
		{q: "Which classes can use daggers?", line: "Mage", want: []string{"Daggers"}, game: "every class but the paladin learns Daggers", src: axWeaponSrc},
	})
}

// TestOfflineBenchmarkRacialTraitsWords: what a race gives, in more words ("at character creation", "starting bonuses", a racial by its own name, a race beside a weapon or profession): the dataset holds no
// race table or racial row, so the advisor says so, gives no figure from memory and lets the model read a guide page.
func TestOfflineBenchmarkRacialTraitsWords(t *testing.T) {
	axRun(t, "racial-traits", "Offline racial traits: what a race gives", []axCase{
		{q: "What does a tauren get at character creation?", want: []string{axRaceLine}, guide: 1, game: "tauren have Endurance, Nature Resistance, War Stomp and Cultivation", src: axRaceSrc, before: true},
		{q: "What starting bonuses does an undead have?", want: []string{axRaceLine}, guide: 1, game: "the Forsaken have Will of the Forsaken, Cannibalize, Underwater Breathing and Shadow Resistance", src: axRaceSrc, before: true},
		{q: "How does Hardiness work?", want: []string{axRaceLine}, guide: 1, game: "Hardiness is the orc passive that shortens stuns", src: axRaceSrc, before: true},
		{q: "Do orcs get a stun resistance?", want: []string{axRaceLine}, guide: 1, game: "Hardiness lessens the duration of stuns on an orc", src: axRaceSrc, before: true},
		{q: "Do trolls regenerate health faster?", want: []string{axRaceLine}, guide: 1, game: "the troll Regeneration passive raises health regeneration", src: axRaceSrc, before: true},
		{q: "What does Underwater Breathing do?", want: []string{axRaceLine}, guide: 1, game: "Underwater Breathing is the undead passive that lengthens breath", src: axRaceSrc, before: true},
		{q: "What is Axe Specialization for orcs?", want: []string{axRaceLine}, guide: 1, game: "Axe Specialization is the orc passive that raises axe skill", src: axRaceSrc, before: true},
		{q: "What does Every Man for Himself do?", want: []string{axRaceLine}, guide: 1, game: "the human active that breaks stuns and similar effects", src: axRaceSrc, before: true},
		{q: "What bonus does a human get for swords?", want: []string{axRaceLine}, guide: 1, game: "humans have Sword Specialization and Mace Specialization passives", src: axRaceSrc, before: true},
		{q: "What does a gnome get for engineering?", want: []string{axRaceLine}, guide: 1, game: "gnomes have Engineering Specialization", src: axRaceSrc, before: true},
		{q: "What bonus does a tauren hunter get?", class: "HUNTER", want: []string{axRaceLine}, guide: 1, game: "a tauren's racials: Endurance, Nature Resistance, War Stomp, Cultivation", src: axRaceSrc, before: true},
		{q: "What does Stoneform remove?", want: []string{axRaceLine}, guide: 1, game: "the dwarf active that removes poison and disease effects", src: axRaceSrc, before: true},
		{q: "Which racial helps a warrior most?", want: []string{axRaceLine}, guide: 1, game: "a racial comparison is on the Forever race guide", src: axRaceSrc, before: true},
		{q: "How many troll racials are there?", want: []string{axRaceLine}, guide: 1, game: "the troll racial list is on its Forever race page", src: axRaceSrc, before: true},
		{q: "How do I get a racial ability?", want: []string{axRaceLine}, guide: 1, game: "racials come with the character's race", src: axRaceSrc, before: true},
		{q: "How do I get ahead in Silverpine Forest?", not: []string{axRaceLine}, game: "a quest question: no racial line", src: axQuietSrc},
	})
}

// TestOfflineBenchmarkPetDietAndSkillsWords: what a hunter's pet eats and learns, in the words a player uses ("does my crab eat bread", "teach my wolf Furious Howl"): the dataset holds no pet diet or pet skill row,
// so the advisor says so, names no food or rank from memory and lets the model read a guide page.
func TestOfflineBenchmarkPetDietAndSkillsWords(t *testing.T) {
	axRun(t, "pet-diet-skills", "Offline hunter pets: diet, pet skills and training", []axCase{
		{q: "Does my crab eat bread?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "a crab's diet is on the Forever hunter pet guide (Warcraft Wiki, Pet food)", src: axPetSrc, before: true},
		{q: "Can my cat eat cheese?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "cats eat meat and fish", src: axPetSrc, before: true},
		{q: "Can a bird eat fruit?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "a bird family's diet is on the Forever hunter pet guide (Warcraft Wiki, Pet food)", src: axPetSrc, before: true},
		{q: "Do spiders eat meat?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "spiders eat meat", src: axPetSrc, before: true},
		{q: "Do bears eat honey?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "a bear's diet is on the Forever hunter pet guide (Warcraft Wiki, Pet food)", src: axPetSrc, before: true},
		{q: "What happens if my pet is unhappy?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "an unhappy pet does less damage and then may leave; happiness is on the Forever hunter pet guide", src: axPetSrc, before: true},
		{q: "How do I get Dive for my bird?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "Dive is a pet skill taught by a pet skill book: on the Forever hunter pet guide", src: axPetSrc, before: true},
		{q: "How do I teach my wolf Furious Howl?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "Furious Howl is a wolf skill taught by a Beast Training book", src: axPetSrc, before: true},
		{q: "What is the highest Furious Howl rank?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "Furious Howl's ranks are on its pet skill page", src: axPetSrc, before: true},
		{q: "Which pet family has Thunderstomp?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "Thunderstomp is a gorilla skill", src: axPetSrc, before: true},
		{q: "What do bats eat?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "bats eat fruit and fungus", src: axPetSrc, before: true},
		{q: "What does a hunter pet eat?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "each family has its own diet: on the Forever hunter pet guide", src: axPetSrc, before: true},
		{q: "Where do I buy the pet skill book?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "the books are sold by pet trainers and dropped; on the Forever hunter pet guide", src: axPetSrc, before: true},
		{q: "What does my raptor eat?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "raptors eat meat", src: axPetSrc, before: true},
		{q: "Does a wolf eat bread?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "wolves eat meat only", src: axPetSrc, before: true},
		{q: "Do boars eat cheese?", class: "HUNTER", want: []string{axPetLine}, guide: 1, game: "a boar's diet is on the Forever hunter pet guide (Warcraft Wiki, Pet food)", src: axPetSrc, before: true},
		{q: "How do I get Charge for my warrior?", class: "WARRIOR", not: []string{axPetLine}, game: "Charge is the warrior's own spell: no pet line", src: axQuietSrc},
		{q: "What do wolves in Durotar drop?", class: "HUNTER", not: []string{axPetLine}, game: "a loot question: no pet line", src: axQuietSrc},
	})
}

// TestOfflineBenchmarkRidingSkillWords: the riding skill's levels, trainers and costs and the mounts it opens, in more words: the dataset holds a mount's level and binding and no riding skill, trainer or cost,
// so the advisor says so, names no price or level from memory and lets the model read a guide page.
func TestOfflineBenchmarkRidingSkillWords(t *testing.T) {
	axRun(t, "riding-skill", "Offline riding skill: levels, trainers and costs", []axCase{
		{q: "How much does it cost to learn to ride?", want: []string{axRideLine}, guide: 1, game: "the riding trainer's price is on the Forever riding guide", src: axRideSrc},
		{q: "Where do I go to learn to ride?", want: []string{axRideLine}, guide: 1, game: "each race's riding trainer is on the Forever riding guide", src: axRideSrc},
		{q: "How much is Expert Riding?", want: []string{axRideLine}, guide: 1, game: "Expert Riding's price and level are on the Forever riding guide", src: axRideSrc},
		{q: "What does the epic mount cost?", want: []string{axRideLine}, guide: 1, game: "the epic mount and its riding skill are on the Forever riding guide", src: axRideSrc},
		{q: "At what level do I get apprentice riding?", want: []string{axRideLine}, guide: 1, game: "Apprentice Riding's level is on the Forever riding guide", src: axRideSrc},
		{q: "What level do I need for artisan riding?", want: []string{axRideLine}, guide: 1, game: "Artisan Riding's level is on the Forever riding guide", src: axRideSrc},
		{q: "Is riding skill needed to ride a raptor?", want: []string{axRideLine}, guide: 1, game: "every mount needs the riding skill", src: axRideSrc},
		{q: "Do I need riding skill to use a mount?", want: []string{axRideLine}, guide: 1, game: "every mount needs the riding skill", src: axRideSrc},
		{q: "How fast does a 100% mount go?", want: []string{axRideLine}, guide: 1, game: "the epic mount's speed is on the Forever riding guide", src: axRideSrc},
		{q: "How much gold should I save for my level 40 mount?", want: []string{axRideLine}, guide: 1, game: "the riding training and the mount price are on the Forever riding guide", src: axRideSrc},
		{q: "What level is the Horde mount vendor?", want: []string{axRideLine}, guide: 1, game: "the mount vendors are on the Forever riding guide", src: axRideSrc},
		{q: "How much gold is the first riding training?", want: []string{axRideLine}, guide: 1, game: "the first riding training's price is on the Forever riding guide", src: axRideSrc},
		{q: "Which armor type gets the best stats at level 40?", not: []string{axRideLine}, game: "no riding question: no riding line", src: axQuietSrc},
	})
}
