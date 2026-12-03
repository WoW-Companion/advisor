package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline weapon and armor restriction, dual wield, rare elite spawn, vendor restock, flight time and talent respec cost recheck: what the advisor puts in front of the model for a question about which
// classes may use which weapon and armor types, how dual wielding works, when a rare elite spawns and respawns, when a vendor restocks, how long a flight takes and what a talent respec costs, beside the dataset
// (weapon_skills holds the weapon skills a class can learn; items hold each piece's armor type and class limit; npcs, vendor rows, class_spells and the trainer rows hold no armor proficiency table, no dual wield
// penalty, no respawn timer, no restock time, no flight time and no respec cost) and the game's values (the Forever class guides and the Warcraft Wiki pages Weapon skill, Dual Wield, Armor, Rare, Respawn,
// Vendor, Flight path and Talent; no browser was used). The weapon and armor rows are checked against the game's own tables (prGameWeapons and the armor ladder). A question the dataset cannot answer must carry
// the line that says so and let the model read a guide page; a value the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, the wrong line or no guide lookup before
// the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	wrWeaponSrc  = "dataset weapon_skills (the skills a class can learn); game: Warcraft Wiki Weapon skill, the Forever class guides"
	wrArmorSrc   = "game armor proficiency (cloth, leather, mail, plate; mail and plate from level 40; shields: warrior, paladin, shaman); the dataset holds each item's armor type and no proficiency table"
	wrDualSrc    = "game Dual Wield: rogue 10, warrior 20, hunter 20, shaman 40 (class trainer; one-handed weapons only); the dataset has no Dual Wield row and no hit penalty"
	wrRareSrc    = "dataset npcs (no classification, respawn, spawn point or spawn condition); game: Warcraft Wiki Rare creature and Respawn, the Forever leveling guides"
	wrRestockSrc = "dataset items (buy_price, sell_price; no restock time or stock count); game: Warcraft Wiki Vendor (limited supply items return on a timer), the Forever vendor guides"
	wrFlightSrc  = "dataset: no flight path, flight master or flight time row; game: Warcraft Wiki Flight path, the Forever flight path pages"
	wrRespecSrc  = "dataset: no talent respec cost; game: Warcraft Wiki Talent and Class trainer (the class trainer resets talents for a fee that rises with each reset)"
	wrQuietSrc   = "no such question: the line must not be added"

	wrRaceMark    = "Race, class and faction access:"
	wrRareMark    = "Rare spawns and named elites:"
	wrVendorMark  = "Vendor rules:"
	wrTravelMark  = "Travel times:"
	wrFlightMark  = "Flight paths:"
	wrGoldMark    = "Gold and fees:"
	wrProfMark    = "Weapon and armor rules by class"
	wrTrainerMark = "Class trainer location:"
)

// wrFacts is every facts line the advisor adds for a question of this benchmark's kinds, for a level 60 character of the class (a warrior when none is named), in the order the ask path adds them.
func wrFacts(q, class string) string {
	c := ieChar(60)
	if class != "" {
		c.Class = class
	}
	ds := cqStore()
	var parts []string
	for _, f := range []string{ask.WeaponFacts(c, ds, q), ask.LimitFacts(q), ask.TrainerWhereFacts(c, q), ask.ProficiencyFacts(c, ds, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func wrRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, wrFacts, area, title, cases)
}

// wrOwn is the line of the weapon skills the character's class can learn; wrNamed is the same for a class the question names.
func wrOwn(class string) string {
	return "The class can learn: " + strings.Join(prGameWeapons[class], ", ") + "."
}

func wrNamed(class string) string {
	return "- " + class + ": can learn these weapon skills: " + strings.Join(prGameWeapons[class], ", ") + " ("
}

// wrAsk is a question the facts must answer with the markers; before is true when they did not before the fix.
func wrAsk(src string, before bool) func(q, class, game string, want ...string) egCase {
	return func(q, class, game string, want ...string) egCase {
		return egCase{q: q, class: class, want: want, game: game, src: src, before: before}
	}
}

// wrNo is a question that must not get the lines.
func wrNo(q, game string, not ...string) egCase {
	return egCase{q: q, not: not, game: game, src: wrQuietSrc}
}

func TestOfflineBenchmarkWeaponTypeRestriction(t *testing.T) {
	a := wrAsk(wrWeaponSrc, false)
	wrRun(t, "weapon-type-restriction", "Offline weapon type restriction: what a class can learn", []egCase{
		a("Can a mage use a sword?", "Mage", "a mage learns One-Handed Swords", wrOwn("Mage")),
		a("Which weapons can a hunter use?", "Hunter", "a hunter learns bows, crossbows, guns, thrown, axes, swords, polearms, staves, daggers and fist weapons", wrOwn("Hunter")),
		a("Can a rogue use a two-handed sword?", "Rogue", "a rogue learns no Two-Handed Swords", wrOwn("Rogue")),
		a("Can a warlock wield a staff?", "Warlock", "a warlock learns Staves", wrOwn("Warlock")),
		a("Can a druid use a mace?", "Druid", "a druid learns One-Handed and Two-Handed Maces", wrOwn("Druid")),
		a("Can a warrior use a wand?", "Warrior", "a warrior learns no Wands", wrOwn("Warrior")),
		a("Can priests equip daggers?", "Warrior", "a priest learns Daggers", wrNamed("Priest")),
		a("Can paladins use bows?", "Warrior", "a paladin learns no Bows", wrNamed("Paladin")),
		a("Can a shaman use a two-handed axe?", "Shaman", "a shaman learns Two-Handed Axes", wrOwn("Shaman")),
		a("Can a paladin use a polearm?", "Paladin", "a paladin learns Polearms", wrOwn("Paladin")),
	})
}

func TestOfflineBenchmarkArmorTypeRestriction(t *testing.T) {
	a := wrAsk(wrArmorSrc, false)
	wrRun(t, "armor-type-restriction", "Offline armor type restriction: type, level and shield by class", []egCase{
		a("Can a priest wear mail?", "Priest", "a priest wears cloth only", "Armor: cloth at every level."),
		a("Can a druid wear leather?", "Druid", "a druid wears leather", "Armor: leather at every level."),
		a("Can warriors wear plate at level 40?", "Warrior", "plate from level 40", "Armor: mail until level 40, then plate."),
		a("Can hunters wear mail at level 40?", "Hunter", "mail from level 40", "Armor: leather until level 40, then mail."),
		a("Do shamans get to use shields?", "Shaman", "a shaman carries a shield and wears mail from level 40", "Can carry a shield.", "Armor: leather until level 40, then mail."),
		a("Can a rogue ever wear plate?", "Rogue", "a rogue wears leather only", "Armor: leather at every level."),
		a("Can a hunter use a shield?", "Hunter", "a hunter carries no shield", "Cannot use a shield."),
		a("Can a paladin use a shield and a two-hander?", "Paladin", "a paladin carries a shield; a two-hander takes both hands", "Can carry a shield."),
		wrAsk(wrArmorSrc, true)("Which classes can use shields?", "Warrior", "warriors, paladins and shamans carry shields", "Can carry a shield.", "Cannot use a shield.", wrNamed("Paladin")),
		wrAsk(wrArmorSrc, true)("Which classes can wear plate?", "Warrior", "warriors and paladins wear plate from level 40", "then plate.", wrNamed("Paladin")),
		wrAsk(wrWeaponSrc, true)("Which classes can use two-handed swords?", "Warrior", "warriors, paladins and hunters learn Two-Handed Swords", wrNamed("Paladin"), wrNamed("Hunter")),
	})
	// the first three markers hold for the rows above; the race and class line is another line's question and must not ride along with them.
	wrRun(t, "armor-type-no-race-line", "Offline armor and weapon questions about every class: no race and class line", []egCase{
		{q: "Which classes can use shields?", not: []string{wrRaceMark}, game: "a gear question: the weapon and armor rules', no race and class pairing", src: wrQuietSrc, before: true},
		{q: "Which classes can wear plate?", not: []string{wrRaceMark}, game: "a gear question: the weapon and armor rules', no race and class pairing", src: wrQuietSrc, before: true},
		{q: "Which classes can use two-handed swords?", not: []string{wrRaceMark}, game: "a gear question: the weapon and armor rules', no race and class pairing", src: wrQuietSrc, before: true},
		{q: "Which classes can dual wield?", not: []string{wrRaceMark}, game: "a gear question: the dual wield rule's, no race and class pairing", src: wrQuietSrc, before: true},
		{q: "Which races can be a paladin?", want: []string{wrRaceMark}, not: []string{wrProfMark}, game: "a race and class pairing: the data holds none", src: wrRaceSrc},
	})
}

const wrRaceSrc = "dataset: no race and class combination table; game: Warcraft Wiki Class (which races may play which class)"

func TestOfflineBenchmarkDualWield(t *testing.T) {
	a := wrAsk(wrDualSrc, false)
	one := "holds one-handed weapons in both hands"
	nopen := "no dual wield hit penalty or off hand damage rule"
	wrRun(t, "dual-wield", "Offline dual wield: who learns it, at what level, with what", []egCase{
		a("Can a rogue dual wield daggers at level 10?", "Rogue", "a rogue learns Dual Wield at level 10", "learns it at level 10"),
		a("Can a warrior dual wield at level 10?", "Warrior", "a warrior learns Dual Wield at level 20", "learns it at level 20"),
		a("How do I learn dual wield as a shaman?", "Shaman", "a shaman learns Dual Wield at level 40 from the class trainer", "learns it at level 40", "a Weapon Master does not teach it"),
		a("Does a hunter dual wield?", "Hunter", "a hunter learns Dual Wield at level 20", "learns it at level 20"),
		a("Can a paladin dual wield?", "Paladin", "a paladin cannot dual wield", "cannot dual wield"),
		a("Can a rogue use a mace in the off hand?", "Rogue", "a rogue dual wields one-handed maces from level 10", "learns it at level 10"),
		wrAsk(wrDualSrc, true)("Can I dual wield two-handed weapons?", "Warrior", "no: dual wielding takes one-handed weapons", one),
		wrAsk(wrDualSrc, true)("Can you dual wield a shield?", "Warrior", "no: a shield is not a weapon and takes the off hand", one),
		wrAsk(wrDualSrc, true)("Is there a hit penalty for dual wielding?", "Warrior", "a dual wielder misses more with both hands; the dataset holds no figure", nopen),
		wrAsk(wrDualSrc, true)("Is dual wield worse than a two-hander?", "Warrior", "a comparison the guides make; the dataset holds no dual wield rule", nopen),
		{q: "How does dual wielding affect my hit?", class: "Warrior", want: []string{nopen}, guide: 1, game: "a dual wielder misses more with both hands; the dataset holds no figure", src: wrDualSrc, before: true, data: "the dataset holds no dual wield hit penalty"},
		wrAsk(wrDualSrc, true)("Which classes can dual wield?", "Warrior", "rogues, warriors, hunters and shamans", "learns it at level 20", wrNamed("Rogue")),
	})
}

func TestOfflineBenchmarkRareEliteSpawn(t *testing.T) {
	r := func(q, game string) egCase {
		return egCase{q: q, want: []string{wrRareMark, "Say so"}, guide: 1, game: game, src: wrRareSrc, data: "the dataset holds no rare marking, spawn point or respawn timer"}
	}
	wrRun(t, "rare-elite-spawn", "Offline rare elite spawn and respawn", []egCase{
		r("How often does a rare elite respawn?", "a rare elite comes back some time after it is killed; the timer is long"),
		r("What is the respawn time of Mor'Ladim?", "Mor'Ladim is a rare elite of Duskwood with a long respawn"),
		r("Where does Lord Sakrasis spawn?", "Lord Sakrasis stands at a fixed place in his zone"),
		r("Do rare elites always spawn?", "a rare spawns on a timer after the last one dies; it is not always up"),
		r("When does Old Vicejaw respawn after he is killed?", "Old Vicejaw is a rare elite with a long respawn"),
		r("How long before a rare elite comes back after I kill it?", "a rare elite's respawn is long, set by the game"),
		r("Are rare spawns only up at night?", "some rares appear at a set time of day or after a trigger, most are always up on a timer"),
		r("How many players do I need for the rare elite Mor'Ladim?", "an elite needs a group; the number depends on the creature"),
		r("What time does the rare spawn?", "a rare has a respawn timer, not a clock time"),
		r("Where do rare elites spawn in Elwynn Forest?", "each rare has its own place in the zone"),
		{q: "Do vendor items respawn?", want: []string{wrVendorMark}, not: []string{wrRareMark}, guide: 1, game: "a vendor's limited items return on a restock timer; no creature's respawn", src: wrRestockSrc, before: true},
		wrNo("What is a rare quality item?", "an item's quality: no creature", wrRareMark),
	})
}

func TestOfflineBenchmarkVendorRestock(t *testing.T) {
	v := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{wrVendorMark, "no restock time or stock count"}, guide: 1, game: game, src: wrRestockSrc, before: before, data: "the dataset holds no restock time or stock count"}
	}
	wrRun(t, "vendor-restock", "Offline vendor restock and limited supply", []egCase{
		v("How often do vendors restock?", "a vendor with limited supply restocks an item on a timer", false),
		v("How long does it take a vendor to restock?", "a limited supply item returns after a set time", false),
		v("When do vendors refresh their stock?", "a limited supply item returns after a set time", false),
		v("Does a vendor with limited supply restock?", "yes: a limited supply item comes back", false),
		v("How long until the vendor has the recipe in stock again?", "a limited supply recipe returns on the vendor's timer", false),
		v("Is the vendor's stock limited?", "some vendor items have a limited supply; most are unlimited", false),
		v("Why is the vendor out of stock?", "a limited supply item sold out and returns on a timer", false),
		v("Do limited supply items at vendors come back?", "yes: on a timer", true),
		v("The vendor sold out. When will it get more?", "a sold out limited supply item returns on a timer", true),
		v("How often does the vendor restock the recipe?", "a limited supply recipe returns on a timer", false),
		wrNo("Where can I restock my reagents?", "a shopping question: a vendor's name and place, no vendor rule", wrVendorMark),
		wrNo("What does the vendor sell for a warrior?", "a vendor's goods: the vendor rows' question", wrVendorMark),
	})
}

func TestOfflineBenchmarkFlightTime(t *testing.T) {
	f := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{wrTravelMark, "flight time", "Say so"}, guide: 1, game: game, src: wrFlightSrc, before: before, data: "the dataset holds no flight time"}
	}
	wrRun(t, "flight-time", "Offline flight time between common points", []egCase{
		f("How long is the flight from Orgrimmar to Crossroads?", "a flight of a few minutes along the flight path", true),
		f("How many minutes is the flight from Stormwind to Ironforge?", "a flight of a few minutes along the flight path", true),
		f("What is the flight time from Ironforge to Menethil Harbor?", "a flight along the flight path; the time is on the flight master's route", true),
		f("How long does the flight from Southshore to Ironforge take?", "a flight along the flight path", true),
		f("How long does it take to fly from Stormwind to Darkshire?", "a short flight", true),
		f("How long will the flight take from Thunder Bluff to Orgrimmar?", "a flight of a few minutes", true),
		f("Is the gryphon ride from Ironforge to Stormwind long?", "a short gryphon flight", true),
		f("How quickly can I fly from Org to the Crossroads?", "a short flight", true),
		f("How long is the wind rider flight to Gadgetzan?", "a long wind rider flight", true),
		f("How many minutes does a flight take?", "depends on the route", true),
		f("What's the longest flight path?", "a flight across a continent is the longest", true),
		f("How long is the flight time?", "depends on the route", true),
		f("How long is the zeppelin ride from Orgrimmar to Undercity?", "a zeppelin ride of a few minutes", true),
		f("How long is the boat from Auberdine to Stormwind?", "a boat ride of a few minutes", true),
		wrNo("Which flight path should I take to Tarren Mill?", "a route question: the travel list answers it, no flight time asked", wrTravelMark),
		wrNo("Where do I take the zeppelin to Undercity?", "a route question: the travel list answers it", wrTravelMark),
	})
}

func TestOfflineBenchmarkTalentRespecCost(t *testing.T) {
	p := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{wrGoldMark, "no talent respec cost", "Say so"}, guide: 1, game: game, src: wrRespecSrc, before: before, data: "the dataset holds no talent respec cost"}
	}
	wrRun(t, "talent-respec-cost", "Offline talent respec cost", []egCase{
		p("How much does it cost to respec?", "a fee at the class trainer that rises with each reset", false),
		p("What is the maximum respec cost?", "the fee rises with each reset up to a cap", false),
		p("Does the respec cost reset?", "the fee falls back over time", false),
		p("How much to respec at level 60?", "a fee at the class trainer", false),
		p("How much will it cost to respec my talents the third time?", "the fee rises with each reset", false),
		p("Does respec price go down over time?", "the fee falls back after a time without a reset", false),
		p("What does a talent reset cost?", "a fee at the class trainer", false),
		p("How much gold do I need to respec?", "a fee at the class trainer", false),
		p("Is there a free respec?", "the class trainer charges for every reset", true),
		p("Does it cost gold to change my talents?", "the class trainer charges for a reset", true),
		p("Is a respec free at low level?", "the fee depends on how many times talents were reset, not level", true),
		{q: "Where do I go to respec?", class: "Warrior", want: []string{wrTrainerMark}, guide: 0, game: "the class trainer resets talents", src: wrRespecSrc, before: true},
		{q: "How much does it cost to untrain my pet?", class: "Hunter", want: []string{"Hunter pets, diet, abilities and taming:", "training cost"}, guide: 1, game: "a pet's skills are untrained at the pet trainer for a fee", src: wrRespecSrc, before: true, data: "the dataset holds no pet training or untraining cost"},
		wrNo("Should I respec to arms or fury?", "a spec choice: the talent lines', no respec cost", wrGoldMark),
	})
}
