package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline armor and weapon proficiency by class, rested XP and rested bar, hearthstone and innkeeper binding, secondary skill rank (cooking, fishing, first aid) and class quest reward recheck: what the advisor
// puts in front of the model when a player asks, in words the earlier benchmarks did not use, at what level a class gains an armor type, which classes may use a weapon, what the purple bar and the Zzz icon of a
// resting character are, whether binding and rebinding at an innkeeper cost anything, what a secondary skill rank asks and which class quest gives which reward, beside the dataset's rows (weapon_skills, profession_tiers,
// profession_notes: no browser was used) and the Forever leveling guides and Warcraft Wiki pages the earlier benchmarks cite. The dataset holds no armor proficiency table, no rested XP rule, no hearthstone row and no
// class quest reward, so a question whose answer is one of those checks that the advisor says the data holds none, names no figure from memory and lets a guide page be read; the class quest reward rows are the
// dataset's gap, marked "(data)". A row marked "before" gave the model no line, the wrong line or a spurious one before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	alArmorSrc  = "game armor proficiency (cloth, leather, mail, plate; plate and mail from level 40; shields: warrior, paladin, shaman; Warcraft Wiki, Armor; Forever class guides); the dataset holds no armor proficiency table"
	alWeaponSrc = "dataset weapon_skills (the skills each class can learn); game weapon proficiency by class (Warcraft Wiki, Weapon skill)"
	alRestSrc   = "game: rested XP builds while resting at an inn or in a city and shows as a purple bar and a Zzz icon (Warcraft Wiki, Rested; Forever leveling guides); the dataset holds no rested XP rule"
	alHearthSrc = "game: the hearthstone binds at an innkeeper, with no cost, and may be rebound once every hour (Warcraft Wiki, Hearthstone); the dataset holds no hearthstone row or bind rule"
	alRankSrc   = "dataset profession_tiers (skill and character level each rank asks: Journeyman 50 and 10, Expert 125 and 20, Artisan 225 and 35; trainer, book or quest), profession_notes (rank table); game: Warcraft Wiki, First Aid, Cooking and Fishing"
	alQuestSrc  = "dataset quests_observed (a class quest's title, level and faction only; no reward row); game: Forever guides' class quest pages name the reward and choice"
	alQuietSrc  = "no such question: the line must not be added"

	alProf   = "Weapon and armor rules by class"
	alRested = "Rested XP:"
	alHearth = "Hearthstone:"
	alRank   = "Profession ranks"
	alClassQ = "Class quest chains:"
	alQuestR = "Quest rewards:"
)

// alCase is one question: which facts it puts through, the markers they must carry and must not, whether a guide page may be read (1 yes, -1 no, 0 unchecked), the game's value and the dataset's.
type alCase struct {
	kind           string // prof, limit, rank or trainer
	q, side, class string
	want, not      []string
	guide          int
	ref, src       string
	data           string // set when the dataset's own gap leaves the game's value unanswered: the row is a data finding
	before         bool
}

func alFacts(tc alCase, side, class string) string {
	c := character.Character{Name: "Altest", Faction: side, Class: class}
	switch tc.kind {
	case "prof":
		return ask.ProficiencyFacts(c, usabStore(), tc.q)
	case "rank":
		return ask.ProfessionRankFacts(c, tsStore(), tc.q)
	case "trainer":
		return ask.ProfessionTrainerFacts(c, tsStore(), tc.q)
	}
	return ask.LimitFacts(tc.q)
}

func alRun(t *testing.T, area, title string, cases []alCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		side, class := tc.side, tc.class
		if side == "" {
			side = "Alliance"
		}
		if class == "" {
			class = "WARRIOR"
		}
		facts := alFacts(tc, side, class)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if bad == "" && tc.guide != 0 && ask.GuideLookup(tc.q) != (tc.guide > 0) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", tc.guide < 0, tc.guide > 0)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide > 0 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- armor ladder and weapon proficiency by class ----

func alArmorCases() []alCase {
	return []alCase{
		{kind: "prof", q: "Is there an armor level requirement for mail on hunters?", class: "HUNTER", want: []string{alProf, "Armor: leather until level 40, then mail."}, ref: "hunters wear leather until level 40, then mail", src: alArmorSrc, before: true},
		{kind: "prof", q: "Do hunters switch to mail at 40?", class: "HUNTER", want: []string{"Armor: leather until level 40, then mail."}, ref: "yes: mail from level 40", src: alArmorSrc, before: true},
		{kind: "prof", q: "Is level 40 the plate level for warriors?", class: "WARRIOR", want: []string{"Armor: mail until level 40, then plate."}, ref: "yes: warriors learn plate at level 40", src: alArmorSrc, before: true},
		{kind: "prof", q: "Is plate armor a skill I learn from the class trainer?", class: "PALADIN", want: []string{"- Paladin:", "Armor: mail until level 40, then plate."}, ref: "plate is the paladin's own armor type from level 40", src: alArmorSrc, before: true},
		{kind: "prof", q: "Is mail better than leather for a level 42 hunter?", class: "HUNTER", want: []string{"Armor: leather until level 40, then mail."}, ref: "a hunter wears mail from level 40", src: alArmorSrc, before: true},
		{kind: "prof", q: "Do druids ever wear better than leather?", class: "DRUID", want: []string{"Armor: leather at every level."}, ref: "druids wear leather at every level", src: alArmorSrc},
		{kind: "prof", q: "When do hunters stop wearing leather?", class: "HUNTER", want: []string{"Armor: leather until level 40, then mail."}, ref: "at level 40", src: alArmorSrc},
		{kind: "prof", q: "Can a warlock ever wear anything besides cloth?", class: "WARLOCK", want: []string{"Armor: cloth at every level."}, ref: "warlocks wear cloth at every level", src: alArmorSrc},
		{kind: "prof", q: "Which armor does a rogue get?", class: "ROGUE", want: []string{"Armor: leather at every level.", "Cannot use a shield."}, ref: "leather, no shield", src: alArmorSrc},
		{kind: "prof", q: "What mail do I get in the post?", class: "HUNTER", not: []string{alProf}, ref: "the post is no armor question: no line", src: alQuietSrc},
		{kind: "prof", q: "Where do I buy leather for my rogue?", class: "ROGUE", not: []string{alProf}, ref: "buying leather is no proficiency question: no line", src: alQuietSrc},
	}
}

func TestOfflineBenchmarkArmorLadderPhrasings(t *testing.T) {
	alRun(t, "armor-ladder-phrasings", "Offline armor ladder by class in new phrasings", alArmorCases())
}

func alWeaponCases() []alCase {
	return []alCase{
		{kind: "prof", q: "Which class can use polearms?", want: []string{"- Paladin: can learn these weapon skills:", "Polearms", "- Warrior:", "- Druid:", "- Hunter:"}, ref: "polearms: warrior, paladin, hunter, druid (weapon_skills)", src: alWeaponSrc, before: true},
		{kind: "prof", q: "Who can use a staff?", want: []string{"- Priest: can learn these weapon skills:", "Staves", "- Mage:", "- Warlock:"}, ref: "staves: druid, hunter, mage, priest, shaman, warlock, warrior (weapon_skills)", src: alWeaponSrc, before: true},
		{kind: "prof", q: "Can anybody use fist weapons?", want: []string{"- Rogue: can learn these weapon skills:", "Fist Weapons", "- Shaman:", "- Druid:"}, ref: "fist weapons: rogue, shaman, druid, hunter, warrior (weapon_skills)", src: alWeaponSrc, before: true},
		{kind: "prof", q: "Which classes can use wands?", want: []string{"- Mage: can learn these weapon skills: Daggers, One-Handed Swords, Staves, Wands", "- Priest:", "- Warlock:"}, ref: "wands: mage, priest, warlock", src: alWeaponSrc},
	}
}

func TestOfflineBenchmarkWeaponClassesWithoutAClass(t *testing.T) {
	alRun(t, "weapon-classes-no-class", "Offline which classes use a weapon, asked with no class named", alWeaponCases())
}

// ---- rested XP and the rested bar ----

func alRestedCases() []alCase {
	return []alCase{
		{kind: "limit", q: "How many hours of rest until the bar is full at level 55?", want: []string{alRested}, guide: 1, ref: "no hours from the data: the rate and the cap are the guide's", src: alRestSrc, before: true},
		{kind: "limit", q: "Why is my XP bar purple?", want: []string{alRested}, not: []string{"Experience per level:"}, guide: 1, ref: "the purple bar is rested XP", src: alRestSrc, before: true},
		{kind: "limit", q: "What does the Zzz icon on my portrait mean?", want: []string{alRested}, guide: 1, ref: "the character is resting: rested XP is building", src: alRestSrc, before: true},
		{kind: "limit", q: "Does rested XP stack with group bonus?", want: []string{alRested}, not: []string{"Stack size:"}, guide: 1, ref: "an XP bonus rule, no item stack", src: alRestSrc, before: true},
		{kind: "limit", q: "Does rested XP carry over when I level up?", want: []string{alRested}, guide: 1, ref: "the pool carries over to the next level", src: alRestSrc},
		{kind: "limit", q: "Does resting at a campfire give rested XP?", want: []string{alRested}, guide: 1, ref: "the guide names where rested XP builds", src: alRestSrc},
		{kind: "limit", q: "Do I get rested bonus in a city while logged in?", want: []string{alRested}, guide: 1, ref: "resting in a city builds the pool, more slowly than offline", src: alRestSrc},
		{kind: "limit", q: "Does rested XP apply to elite kills?", want: []string{alRested}, guide: 1, ref: "rested XP doubles kill XP", src: alRestSrc},
	}
}

func TestOfflineBenchmarkRestedXPPhrasings(t *testing.T) {
	alRun(t, "rested-xp-phrasings", "Offline rested XP and the rested bar in new phrasings", alRestedCases())
}

// ---- hearthstone and innkeeper binding ----

func alHearthCases() []alCase {
	return []alCase{
		{kind: "limit", q: "Do I need to be near an innkeeper to rebind?", want: []string{alHearth}, guide: 1, ref: "yes: the innkeeper binds the stone", src: alHearthSrc, before: true},
		{kind: "limit", q: "Does binding cost anything?", want: []string{alHearth}, guide: 1, ref: "no cost to bind", src: alHearthSrc, before: true},
		{kind: "limit", q: "Can I rebind every 5 minutes?", want: []string{alHearth}, guide: 1, ref: "no: once an hour (the hearthstone cooldown)", src: alHearthSrc, before: true},
		{kind: "limit", q: "Can I hearth from Blackrock Depths?", want: []string{alHearth}, guide: 1, ref: "the stone works inside a dungeon", src: alHearthSrc},
		{kind: "limit", q: "Does the hearthstone cast time get interrupted by damage?", want: []string{alHearth}, guide: 1, ref: "yes: the cast is interrupted", src: alHearthSrc},
		{kind: "limit", q: "How many charges does the hearthstone have?", want: []string{alHearth}, guide: 1, ref: "unlimited uses, with a cooldown", src: alHearthSrc},
		{kind: "limit", q: "Can an Alliance player bind in a Horde inn?", want: []string{alHearth}, guide: 1, ref: "neutral inns only", src: alHearthSrc},
		{kind: "limit", q: "How do I bind at Booty Bay?", want: []string{alHearth}, guide: 1, ref: "talk to the innkeeper and choose to make it home", src: alHearthSrc},
	}
}

func TestOfflineBenchmarkHearthstoneBindingPhrasings(t *testing.T) {
	alRun(t, "hearthstone-binding-phrasings", "Offline hearthstone and innkeeper binding in new phrasings", alHearthCases())
}

// ---- secondary skill ranks: cooking, fishing and first aid ----

func alRankCases() []alCase {
	return []alCase{
		{kind: "rank", q: "At what skill do I need to upgrade first aid?", want: []string{alRank, "Journeyman First Aid: needs First Aid skill 50 and character level 10", "Artisan First Aid: needs First Aid skill 225 and character level 35"}, ref: "Journeyman 50, Expert 125, Artisan 225", src: alRankSrc, before: true},
		{kind: "rank", q: "Is there a book for Expert First Aid?", want: []string{"Expert First Aid: needs First Aid skill 125 and character level 20", "book: Expert First Aid - Under Wraps book"}, ref: "Expert First Aid is learned from a book", src: alRankSrc, before: true},
		{kind: "rank", q: "What are the first aid skill levels?", want: []string{"Expert First Aid: needs First Aid skill 125 and character level 20", "Skill range of each rank"}, ref: "ranks run Apprentice 1-75, Journeyman 75-150, Expert 150-225, Artisan 225-300", src: alRankSrc, before: true},
		{kind: "rank", q: "What is the cooking skill cap at level 30?", want: []string{"Expert Cooking: needs Cooking skill 125 and character level 20", "Artisan Cooking: needs Cooking skill 225 and character level 35"}, ref: "level 30 is below Artisan's level 35: the Expert cap of 225", src: alRankSrc, before: true},
		{kind: "rank", q: "How high can my first aid go at level 25?", want: []string{"Expert First Aid: needs First Aid skill 125 and character level 20", "Artisan First Aid: needs First Aid skill 225 and character level 35"}, ref: "level 25 holds Expert: skill up to 225", src: alRankSrc, before: true},
		{kind: "trainer", q: "Which trainer gives the Artisan Fishing rank?", want: []string{"Fishing trainers", "Nat Pagle in Dustwallow Marsh"}, ref: "Nat Pagle, Dustwallow Marsh (Artisan Fishing)", src: alRankSrc, before: true},
		{kind: "rank", q: "Which level do I need for Journeyman Cooking?", want: []string{"Journeyman Cooking: needs Cooking skill 50 and character level 10"}, ref: "Journeyman: skill 50, level 10", src: alRankSrc},
		{kind: "rank", q: "What skill must I have before I can train Expert Cooking?", want: []string{"Expert Cooking: needs Cooking skill 125 and character level 20"}, ref: "Expert: skill 125, level 20", src: alRankSrc},
		{kind: "rank", q: "Can I train Artisan First Aid at level 30?", want: []string{"Artisan First Aid: needs First Aid skill 225 and character level 35"}, ref: "no: Artisan needs level 35", src: alRankSrc},
	}
}

func TestOfflineBenchmarkSecondarySkillRankPhrasings(t *testing.T) {
	alRun(t, "secondary-rank-phrasings", "Offline cooking, fishing and first aid ranks in new phrasings", alRankCases())
}

// ---- class quest rewards ----

func alClassQuestCases() []alCase {
	return []alCase{
		{kind: "limit", q: "What does the warrior Whirlwind Axe quest reward?", class: "WARRIOR", want: []string{alClassQ}, guide: 1, ref: "the guide's class quest page names the reward", src: alQuestSrc, data: "the dataset holds no class quest reward"},
		{kind: "limit", q: "Which class quests give a choice of weapon?", class: "WARRIOR", want: []string{alClassQ, alQuestR}, guide: 1, ref: "the guide's class quest pages name each choice", src: alQuestSrc, data: "the dataset holds no class quest reward choice"},
		{kind: "limit", q: "Should I pick the bow or the gun from the hunter quest?", class: "HUNTER", want: []string{alClassQ}, guide: 1, ref: "the guide's hunter quest page names the choice", src: alQuestSrc, data: "the dataset holds no class quest reward choice"},
		{kind: "limit", q: "What do priests get from the Desperate Prayer quest?", class: "PRIEST", want: []string{alQuestR}, guide: 1, ref: "no reward row: say so and read a guide", src: alQuestSrc, data: "the dataset holds no quest reward"},
	}
}

func TestOfflineBenchmarkClassQuestRewardPhrasings(t *testing.T) {
	alRun(t, "class-quest-reward-phrasings", "Offline class quest rewards in new phrasings", alClassQuestCases())
}
