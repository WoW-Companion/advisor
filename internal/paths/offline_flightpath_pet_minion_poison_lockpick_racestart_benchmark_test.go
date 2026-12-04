package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline flight path, hunter pet, warlock minion, rogue poison and lockpicking, and race start recheck: what the advisor puts in front of the model when a player asks, in other words than the
// earlier benchmarks used, how flight paths are found and joined, when a hunter can tame and call a pet, when a warlock gets a minion, what level a rogue gets poisons, lockpicking and Pick Pocket at,
// and where and with what quest a race begins, beside the dataset's rows (class_spells: name, rank, level; the Poisons recipe rows) and the game's own rules the earlier benchmarks cite (the Forever
// guides' flight path, hunter, warlock, rogue and starting zone pages, read live: no browser was used, so a guide value is checked only as "the advisor offers the guide lookup and states no figure the
// dataset lacks"). The dataset holds no flight path, flight master, node link, pet diet or family, minion quest, Pick Lock or Poisons spell, lock table or race start row; a row for such a value is a
// data finding, marked "(data)". A row marked "before" gave the model no facts, the wrong class's spell or a line about an unrelated spell level before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	fpFlightSrc  = fhFlightSrc
	fpFlightLine = fhFlightLine
	fpPetSrc     = "dataset class_spells (class_id 3: Tame Beast, Call Pet, Dismiss Pet, Feed Pet, Revive Pet, Mend Pet: name, rank, level); Forever hunter guides: read live"
	fpPetNoneSrc = "dataset: no pet diet, family name, tameable flag or pet level range (npcs has a numeric family_id only; items has no food type); game: the Forever hunter and pet guides (read live)"
	fpMinionSrc  = "dataset class_spells (class_id 9: Summon Imp, Voidwalker, Succubus, Felhunter, Inferno, Subjugate Demon: name, rank, level); quests_observed (no minion quest row linked to a spell); Forever warlock guides: read live"
	fpRogueSrc   = "dataset class_spells (class_id 4: Pick Pocket, Sap: name, rank, level; no Pick Lock or Poisons row); recipes (the Poisons recipe rows: skill, no character level); Forever rogue guides: read live"
	fpLockSrc    = "dataset: no lockpicking skill, Pick Lock spell, lock table or lockbox contents (a lockbox is an item row); game: the rogue trainer teaches Pick Lock and the lock a box carries sets the skill (Forever rogue guides: read live)"
	fpStartSrc   = "dataset: no race or class table, starting zone, starting town or first quest row (quests_observed holds quests players saw, with a level and a heading); game: each race's starting zone and first quests (Forever leveling guides: read live)"

	fpPoisonLine = "Rogue poisons:"
	fpLockLine   = "Lockpicking:"
	fpPetLine    = "Hunter pets, diet, abilities and taming:"
	fpMinionLine = "Warlock minions:"
	fpStartLine  = "Starting areas:"
	fpQuestLine  = "Class quest chains:"
	fpSummonList = "The warlock's summon spells in class_spells"
	fpLearnedAt  = "Learned at level"
)

// fpCase is a question, the class and level of the character, how its facts are checked and the reference value.
type fpCase struct {
	q, class  string
	level     int
	spell     string // set: the facts must give the lowest rank's level of this class spell, from class_spells
	want, not []string
	guide     bool   // the model is offered a guide page for it
	ref, src  string // the reference value (a row without a spell) and its source
	data      string // set when the dataset's own gap leaves the value unanswered: the row is a data finding
	before    bool
}

func fpRun(t *testing.T, area, title string, cases []fpCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		if lv == 0 {
			lv = 30
		}
		facts := crFacts(t, tc.q, tc.class, lv)
		bad, got, ref := "", "", tc.ref
		if tc.spell != "" {
			rs := csrRef(t, tc.class, tc.spell)
			ranks := csrSortedRanks(rs)
			if len(ranks) == 0 {
				t.Fatalf("%s %s: not in the snapshot", tc.class, tc.spell)
			}
			want := fmt.Sprintf("level %d.", rs[ranks[0]])
			if ranks[0] > 0 {
				want = fmt.Sprintf("Rank %d level %d", ranks[0], rs[ranks[0]])
			}
			ref = fmt.Sprintf("%s %s: %s", tc.class, tc.spell, want)
			got = firstLineMatching(facts, tc.spell+" ("+strings.ToLower(tc.class)+")")
			if !strings.Contains(got, want) {
				bad = "no " + want
			}
		}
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
		if bad == "" && tc.guide && !ask.GuideLookup(tc.q) {
			bad = "no guide page is offered"
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		if tc.guide {
			ref += "; a guide page is offered"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- flight paths ----

// TestOfflineBenchmarkFlightPathWordings: a flight path asked about as a flight between two towns, its hops, a stop on the way or a direct flight; the dataset holds no flight row, so the advisor says so,
// names none from memory and offers a guide page; a flight asked for at a level is no question for the spells a class learns there.
var fpFlightCases = []fpCase{
	{q: "How many hops is the flight from Stormwind to Booty Bay?", class: "MAGE", level: 40, want: []string{fpFlightLine}, guide: true, ref: "the flight points between the two towns (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset", before: true},
	{q: "Do I fly through Thunder Bluff to reach Camp Taurajo?", class: "HUNTER", want: []string{fpFlightLine}, guide: true, ref: "the stops of that flight (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset", before: true},
	{q: "Is there a direct flight from Orgrimmar to Gadgetzan?", class: "WARRIOR", level: 45, want: []string{fpFlightLine}, guide: true, ref: "whether the two nodes join (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset", before: true},
	{q: "Which flight paths should I get at level 20 in Kalimdor?", class: "MAGE", level: 20, want: []string{fpFlightLine}, not: []string{fpLearnedAt}, guide: true, ref: "the Kalimdor flight points a level 20 player opens (a guide value); no spell list", src: fpFlightSrc, data: "no flight path row in the dataset", before: true},
	{q: "Which flight master do I get by level 12?", class: "ROGUE", level: 12, want: []string{fpFlightLine}, not: []string{fpLearnedAt}, guide: true, ref: "the first flight master of the zone (a guide value); no spell list", src: fpFlightSrc, data: "no flight path row in the dataset", before: true},
	{q: "Which flight path should I pick up first as an Alliance player?", class: "PALADIN", level: 10, want: []string{fpFlightLine}, guide: true, ref: "the first flight path of the starting continent (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset"},
	{q: "Which flight masters do I need between Stormwind and Menethil Harbor?", class: "PALADIN", level: 25, want: []string{fpFlightLine}, guide: true, ref: "the nodes the route passes (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset"},
	{q: "Is there a gryphon from Ironforge to Menethil?", class: "WARRIOR", level: 25, want: []string{fpFlightLine}, guide: true, ref: "whether the two nodes join (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset"},
	{q: "Which flight path connects Teldrassil and Darkshore?", class: "DRUID", level: 12, want: []string{fpFlightLine}, guide: true, ref: "the nodes that join the two zones (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset"},
	{q: "Do I have to discover each flight point on foot?", class: "HUNTER", want: []string{fpFlightLine}, guide: true, ref: "a flight path is learned by speaking to its flight master (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset"},
	{q: "How do I see which flight paths I know?", class: "MAGE", want: []string{fpFlightLine}, guide: true, ref: "the taxi map lists the opened nodes (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset"},
	{q: "Which flight master is closest to Scholomance?", class: "WARLOCK", level: 58, want: []string{fpFlightLine}, guide: true, ref: "the nearest node to the dungeon (a guide value)", src: fpFlightSrc, data: "no flight path row in the dataset"},
}

func TestOfflineBenchmarkFlightPathWordingsA(t *testing.T) {
	fpRun(t, "flight-wording-a", "Offline flight paths: asked as a flight, its hops and stops", fpFlightCases[:3])
}
func TestOfflineBenchmarkFlightPathWordingsB(t *testing.T) {
	fpRun(t, "flight-wording-b", "Offline flight paths: asked at a level and as the first one to get", fpFlightCases[3:6])
}
func TestOfflineBenchmarkFlightPathWordingsC(t *testing.T) {
	fpRun(t, "flight-wording-c", "Offline flight paths: connections between towns", fpFlightCases[6:9])
}
func TestOfflineBenchmarkFlightPathWordingsD(t *testing.T) {
	fpRun(t, "flight-wording-d", "Offline flight paths: discovery and the nearest node", fpFlightCases[9:])
}

// ---- hunter pets ----

// TestOfflineBenchmarkHunterPetWordings: when a hunter can tame and call a pet, asked by what the pet spell does and not by its name; and the pet questions the data cannot answer.
var fpPetCases = []fpCase{
	{q: "When do I get my first pet?", class: "HUNTER", spell: "Tame Beast", src: fpPetSrc, before: true},
	{q: "When can I tame beasts as a hunter?", class: "HUNTER", spell: "Tame Beast", src: fpPetSrc, before: true},
	{q: "At what level can I tame a pet in Classic?", class: "HUNTER", spell: "Tame Beast", src: fpPetSrc, before: true},
	{q: "Can I tame at level 8?", class: "HUNTER", level: 8, spell: "Tame Beast", src: fpPetSrc, before: true},
	{q: "When can I call my pet?", class: "HUNTER", spell: "Call Pet", src: fpPetSrc, before: true},
	{q: "When do I learn to revive my pet?", class: "HUNTER", spell: "Revive Pet", not: []string{"Revive (druid)"}, src: fpPetSrc, before: true},
	{q: "When can I heal my pet?", class: "HUNTER", spell: "Mend Pet", not: []string{"Heal (priest)"}, src: fpPetSrc, before: true},
	{q: "What level do hunters learn Dismiss Pet?", class: "HUNTER", spell: "Dismiss Pet", src: fpPetSrc},
	{q: "Is there a quest to learn Tame Beast?", class: "HUNTER", spell: "Tame Beast", want: []string{fpQuestLine}, guide: true, ref: "a hunter's tame beast quest (data: none)", src: fpPetSrc, data: "no hunter class quest row in the dataset"},
	{q: "What does a raptor eat?", class: "HUNTER", want: []string{fpPetLine}, guide: true, ref: "a raptor's diet (a guide value)", src: fpPetNoneSrc, data: "no pet diet or family row in the dataset"},
	{q: "Can a level 10 hunter tame a level 12 beast?", class: "HUNTER", level: 10, want: []string{fpPetLine}, guide: true, ref: "a pet's level against the hunter's (a guide value)", src: fpPetNoneSrc, data: "no pet level range in the dataset"},
	{q: "Which beasts can hunters tame?", class: "HUNTER", want: []string{fpPetLine}, guide: true, ref: "the tameable families (a guide value)", src: fpPetNoneSrc, data: "no tameable flag in the dataset"},
	{q: "What can my cat pet eat?", class: "HUNTER", want: []string{fpPetLine}, guide: true, ref: "a cat's diet (a guide value)", src: fpPetNoneSrc, data: "no pet diet or family row in the dataset"},
}

func TestOfflineBenchmarkHunterPetWordingsA(t *testing.T) {
	fpRun(t, "hunter-pet-a", "Offline hunter pets: when a pet can be tamed and called", fpPetCases[:5])
}
func TestOfflineBenchmarkHunterPetWordingsB(t *testing.T) {
	fpRun(t, "hunter-pet-b", "Offline hunter pets: reviving and healing a pet, the tame quest", fpPetCases[5:9])
}
func TestOfflineBenchmarkHunterPetWordingsC(t *testing.T) {
	fpRun(t, "hunter-pet-c", "Offline hunter pets: diet, families and levels the data does not hold", fpPetCases[9:])
}

// ---- warlock minions ----

// TestOfflineBenchmarkWarlockMinionWordings: when a warlock can summon a minion, asked in other words; the minion quests and the Felguard are no row.
var fpMinionCases = []fpCase{
	{q: "How do I unlock the Voidwalker?", class: "WARLOCK", spell: "Summon Voidwalker", src: fpMinionSrc},
	{q: "When do I unlock the Felhunter?", class: "WARLOCK", spell: "Summon Felhunter", src: fpMinionSrc},
	{q: "At what level does a warlock get a Succubus pet?", class: "WARLOCK", spell: "Summon Succubus", src: fpMinionSrc},
	{q: "What level does the Imp become available?", class: "WARLOCK", spell: "Summon Imp", src: fpMinionSrc},
	{q: "At what level can I summon the Inferno?", class: "WARLOCK", spell: "Inferno", src: fpMinionSrc},
	{q: "When do I get Enslave Demon?", class: "WARLOCK", spell: "Subjugate Demon", src: fpMinionSrc},
	{q: "Do I need a quest for the Succubus?", class: "WARLOCK", spell: "Summon Succubus", want: []string{fpQuestLine}, guide: true, ref: "the Succubus quest (data: none)", src: fpMinionSrc, data: "no minion quest row linked to a summon spell"},
	{q: "Do I need to do a quest for my Voidwalker?", class: "WARLOCK", spell: "Summon Voidwalker", want: []string{fpQuestLine}, guide: true, ref: "the Voidwalker quest (data: none)", src: fpMinionSrc, data: "no minion quest row linked to a summon spell"},
	{q: "When can a warlock get a Felguard?", class: "WARLOCK", want: []string{fpMinionLine}, guide: true, ref: "the Felguard's source (a guide value)", src: fpMinionSrc, data: "no Felguard summon row in class_spells"},
	{q: "Which minion do I get at level 20?", class: "WARLOCK", level: 20, want: []string{fpMinionLine, fpSummonList}, guide: true, ref: "the summon spells and their levels (class_spells)", src: fpMinionSrc},
	{q: "Which warlock pet unlocks at 30?", class: "WARLOCK", level: 30, want: []string{fpMinionLine, fpSummonList}, guide: true, ref: "the summon spells and their levels (class_spells)", src: fpMinionSrc},
}

func TestOfflineBenchmarkWarlockMinionWordingsA(t *testing.T) {
	fpRun(t, "warlock-minion-a", "Offline warlock minions: the level of each summon", fpMinionCases[:6])
}
func TestOfflineBenchmarkWarlockMinionWordingsB(t *testing.T) {
	fpRun(t, "warlock-minion-b", "Offline warlock minions: quests, the Felguard and the summon list", fpMinionCases[6:])
}

// ---- rogue poisons, lockpicking and Pick Pocket ----

// TestOfflineBenchmarkRoguePoisonLockpickWordings: Pick Pocket written as one word and the first poison, asked in other words; lockpicking and poison levels are no row of the dataset.
var fpRogueCases = []fpCase{
	{q: "When can I pickpocket?", class: "ROGUE", spell: "Pick Pocket", src: fpRogueSrc, before: true},
	{q: "What level do I need to pickpocket?", class: "ROGUE", spell: "Pick Pocket", src: fpRogueSrc, before: true},
	{q: "When do rogues learn Sap?", class: "ROGUE", spell: "Sap", src: fpRogueSrc},
	{q: "What level do I get my first poison?", class: "ROGUE", want: []string{fpPoisonLine}, not: []string{fpLearnedAt}, guide: true, ref: "the level a rogue learns Poisons (a guide value)", src: fpRogueSrc, data: "no Poisons spell or level in the dataset", before: true},
	{q: "When can rogues use poison?", class: "ROGUE", want: []string{fpPoisonLine}, guide: true, ref: "the level a rogue learns Poisons (a guide value)", src: fpRogueSrc, data: "no Poisons spell or level in the dataset"},
	{q: "Which rogue level gets Poisons?", class: "ROGUE", want: []string{fpPoisonLine}, guide: true, ref: "the level a rogue learns Poisons (a guide value)", src: fpRogueSrc, data: "no Poisons spell or level in the dataset"},
	{q: "When does a rogue get lockpicking?", class: "ROGUE", want: []string{fpLockLine}, guide: true, ref: "the level a rogue learns Pick Lock (a guide value)", src: fpLockSrc, data: "no Pick Lock spell row in class_spells"},
	{q: "What level do I need to pick locks?", class: "ROGUE", want: []string{fpLockLine}, guide: true, ref: "the level a rogue learns Pick Lock (a guide value)", src: fpLockSrc, data: "no Pick Lock spell row in class_spells"},
	{q: "At what level can I open lockboxes?", class: "ROGUE", want: []string{fpLockLine}, guide: true, ref: "the level a rogue learns Pick Lock (a guide value)", src: fpLockSrc, data: "no Pick Lock spell row in class_spells"},
	{q: "What lockpicking skill opens a Large Iron Bound Chest?", class: "ROGUE", want: []string{fpLockLine}, guide: true, ref: "the skill the chest's lock needs (a guide value)", src: fpLockSrc, data: "no lock table in the dataset"},
	{q: "Where can a rogue learn to pick locks?", class: "ROGUE", want: []string{fpLockLine}, guide: true, ref: "the rogue trainer (a guide value)", src: fpLockSrc, data: "no class trainer row in the dataset"},
}

func TestOfflineBenchmarkRoguePoisonLockpickWordingsA(t *testing.T) {
	fpRun(t, "rogue-poison-lock-a", "Offline rogue abilities: Pick Pocket, Sap and the first poison", fpRogueCases[:6])
}
func TestOfflineBenchmarkRoguePoisonLockpickWordingsB(t *testing.T) {
	fpRun(t, "rogue-poison-lock-b", "Offline rogue lockpicking: the level and the skill a lock needs", fpRogueCases[6:])
}

// ---- race starts and first quests ----

// TestOfflineBenchmarkRaceStartWordings: a race's first quest, whether a race may start in a zone, whether races share a start, and where to go after a start area; the dataset holds no race or start row, so
// the advisor says so, names none from memory and offers a guide page.
var fpStartCases = []fpCase{
	{q: "What is the first quest an orc gets?", class: "WARLOCK", level: 1, want: []string{fpStartLine}, guide: true, ref: "the orc's first quest (a guide value)", src: fpStartSrc, data: "no race or first quest row in the dataset", before: true},
	{q: "Which quest do I do first as a troll?", class: "HUNTER", level: 1, want: []string{fpStartLine}, guide: true, ref: "the troll's first quest (a guide value)", src: fpStartSrc, data: "no race or first quest row in the dataset", before: true},
	{q: "Where do I go after Northshire?", class: "PALADIN", level: 10, want: []string{fpStartLine}, guide: true, ref: "the zone after the human start (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset", before: true},
	{q: "Can a tauren start in Durotar?", class: "WARRIOR", level: 1, want: []string{fpStartLine}, guide: true, ref: "the tauren start zone (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset", before: true},
	{q: "Do all races start in the same place?", class: "MAGE", level: 1, want: []string{fpStartLine}, guide: true, ref: "each race's start zone (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset", before: true},
	{q: "Do undead and orcs start in the same zone?", class: "ROGUE", level: 1, want: []string{fpStartLine}, guide: true, ref: "the undead and orc start zones (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset", before: true},
	{q: "Where does a human start the game?", class: "PRIEST", level: 1, want: []string{fpStartLine}, guide: true, ref: "the human start zone (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset"},
	{q: "What zone do night elves begin in?", class: "DRUID", level: 1, want: []string{fpStartLine}, guide: true, ref: "the night elf start zone (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset"},
	{q: "What is the draenei starting area called?", class: "SHAMAN", level: 1, want: []string{fpStartLine}, guide: true, ref: "the draenei start area (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset"},
	{q: "Which zone is the first one for a dwarf hunter?", class: "HUNTER", level: 1, want: []string{fpStartLine}, guide: true, ref: "the dwarf start zone (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset"},
	{q: "What is the first quest in Camp Narache?", class: "WARRIOR", level: 1, want: []string{fpStartLine}, guide: true, ref: "the first quest of the Tauren start (a guide value)", src: fpStartSrc, data: "no race or first quest row in the dataset"},
	{q: "Which races share a starting zone?", class: "MAGE", level: 1, want: []string{fpStartLine}, guide: true, ref: "the races that share a start (a guide value)", src: fpStartSrc, data: "no race or start row in the dataset"},
}

func TestOfflineBenchmarkRaceStartWordingsA(t *testing.T) {
	fpRun(t, "race-start-a", "Offline race starts: the first quest, sharing a start and leaving it", fpStartCases[:6])
}
func TestOfflineBenchmarkRaceStartWordingsB(t *testing.T) {
	fpRun(t, "race-start-b", "Offline race starts: the start zone of a race", fpStartCases[6:])
}
