package paths_test

import (
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline racial ability, starting zone, faction capital, language, group size, lockout, quest chain prerequisite and world boss recheck: what the advisor puts in front of the model when a player asks, in
// wordings the earlier benchmarks did not use (a plural or capitalised race, a race's ability asked without the word racial, which capital a race or a side uses, how many days a raid stays locked, whether a quest
// must be done before another, where a green dragon stands), beside the dataset's rows (instances: group size, level range, entrance zone; instance_bosses: the world bosses as raid encounters; ui_maps) and the values
// the Forever class and wow-professions guides and the game give (no browser was used). The dataset holds no race, racial, starting zone, capital, language, lockout, quest prerequisite or world boss zone row, so a
// question it cannot answer checks that the advisor says so, names nothing from memory and lets the model read a guide page: the difference is the dataset's, marked "(data)". A group size and an entrance zone are
// compared with the instance row's own values. A row marked "before" gave the model no line, a wrong line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rxRacialSrc  = "dataset: no race table, racial ability or passive; game: the Forever class guides (each race's racials: Blood Fury, Hardiness, Berserking, Stoneform, Shadowmeld, Will of the Forsaken, Underwater Breathing, War Stomp, Escape Artist)"
	rxAccessSrc  = "dataset: no race and class combination, no city access rule; game: Classic races and classes (Tauren cannot be a paladin, undead cannot be a hunter, gnomes cannot be priests; Horde players cannot enter an Alliance capital without being attacked)"
	rxStartSrc   = "dataset: no starting zone row (ui_maps holds a zone's name and continent); game: the Forever leveling guides (dwarves and gnomes Dun Morogh, orcs and trolls Durotar, humans Elwynn Forest, tauren Mulgore, undead Tirisfal Glades, night elves Teldrassil)"
	rxCapitalSrc = "dataset: ui_maps holds a city's name and continent only, no faction or race link; game: Horde capitals Orgrimmar, Thunder Bluff, Undercity; Alliance capitals Stormwind City, Ironforge, Darnassus (six in Classic)"
	rxLangSrc    = "dataset: no language or language trainer row; game: Orcish (Horde races), Common (Alliance races), and each race's own language (Darnassian, Dwarvish, Gnomish, Taurahe, Darkspeak, Gutterspeak)"
	rxSizeSrc    = "dataset instances (max_players, entrance_zone_name); game: Zul'Gurub and the Ruins of Ahn'Qiraj 20 players, the other raids 40, a dungeon 5 (Upper Blackrock Spire 10), the Forever dungeon and raid guides"
	rxLockSrc    = "dataset instances (no lockout, reset or saved-instance column); game: Onyxia's Lair 5 days, Zul'Gurub and the Ruins of Ahn'Qiraj 3 days, the 40-player raids 7 days, dungeons no lockout but five entries an hour (Forever guides)"
	rxChainSrc   = "dataset: no prerequisite, follow-up or breadcrumb flag, quest_lines hold three lines; game: the Forever dungeon and attunement guides (Rise of the Silithid before the Scepter of the Shifting Sands chain, the Drakefire Amulet and Onyxia attunement chains)"
	rxWorldSrc   = "dataset instance_bosses (the six world bosses as encounters of The Tainted Scar, Storm Cliffs and Nightmare Grove; Nightmare Grove holds no player cap), instances; game: Lord Kazzak in the Blasted Lands, Azuregos in Azshara, the four dragons of Nightmare in Duskwood, the Hinterlands, Feralas and Ashenvale, 40 players each"
	rxQuietSrc   = "no such question: the line must not be added"

	rxRacialMark  = "Racial traits:"
	rxAccessMark  = "Race, class and faction access:"
	rxStartMark   = "Starting areas:"
	rxCapitalMark = "Faction capitals:"
	rxLangMark    = "Languages:"
	rxSizeMark    = "Party and raid sizes"
	rxLockMark    = "Raid lockouts and resets:"
	rxChainMark   = "Quest prerequisites, follow-ups and breadcrumbs:"
	rxWorldMark   = "World bosses:"
	rxWorldRows   = "World boss rows the data holds:"
	rxMissMark    = "Not in the data:"
)

// rxFacts is every facts line the advisor adds for a question of these areas, in the order the ask path adds them: the instance's own lines, the limit, quest and place lines, the group size line and the world boss lines.
func rxFacts(t *testing.T) func(string, character.Character) string {
	return func(q string, c character.Character) string {
		_, inst, _ := ieGround(t, c, q)
		return hvJoin(inst, cqFacts(q, c.Faction, c.Class, *c.Level, nil), dtFacts(q), ask.GroupSizeFacts(gateStore(), q))
	}
}

func rxRun(t *testing.T, area, title string, cases []fqCase) {
	t.Helper()
	for i := range cases {
		if cases[i].level == 0 {
			cases[i].level = 60
		}
	}
	fqRunWith(t, area, title, cases, rxFacts(t))
}

// rxPart runs one slice of a case list so each test stays within the per-test time cap: part is 0-based of parts.
func rxPart(t *testing.T, area, title string, cases []fqCase, part, parts int) {
	t.Helper()
	n := (len(cases) + parts - 1) / parts
	lo, hi := part*n, (part+1)*n
	if hi > len(cases) {
		hi = len(cases)
	}
	if lo >= hi {
		return
	}
	rxRun(t, area, title, cases[lo:hi])
}

func rxRacialCases() []fqCase {
	r := func(q string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: want, guide: true, src: rxRacialSrc, ref: "dataset: no racial row", before: before, data: "game: the racial is not in the dataset"}
	}
	return []fqCase{
		r("Which race has the Blood Fury racial?", false, rxRacialMark),
		r("Does the human racial Diplomacy give faster rep?", false, rxRacialMark),
		r("What is the dwarf racial that removes poison?", false, rxRacialMark),
		r("Do night elves get a stealth racial?", false, rxRacialMark),
		r("Which race can breathe underwater?", true, rxRacialMark),
		r("Which race can survive longer swimming?", true, rxRacialMark),
		r("What is the troll racial Berserking?", false, rxRacialMark),
		{q: "Can a Tauren be a paladin?", want: []string{rxAccessMark}, guide: true, before: true, src: rxAccessSrc, ref: "dataset: no race and class row", data: "game: which races play which class is not in the dataset"},
		{q: "Can undead be a hunter?", want: []string{rxAccessMark}, guide: true, before: true, src: rxAccessSrc, ref: "dataset: no race and class row", data: "game: which races play which class is not in the dataset"},
		{q: "Can Horde enter Stormwind?", want: []string{rxAccessMark}, guide: true, before: true, src: rxAccessSrc, ref: "dataset: no city access row", data: "game: a city's access rule is not in the dataset"},
	}
}

func rxStartCases() []fqCase {
	s := func(q string, before bool, not ...string) fqCase {
		return fqCase{q: q, want: []string{rxStartMark}, not: not, guide: true, before: before, src: rxStartSrc, ref: "dataset: no starting zone row", data: "game: the starting zone is not in the dataset"}
	}
	return []fqCase{
		s("Where do Dwarves start?", false, rxMissMark),
		s("Where do Orcs and Trolls start?", false, rxMissMark),
		s("Where do Forsaken start?", false, rxMissMark),
		s("Which town is the Forsaken start near?", true, rxMissMark),
		s("Where does the Forsaken starting area sit?", false, rxMissMark),
		s("Which zone do Tauren start in?", false, rxMissMark),
		s("What level do you leave the Echo Isles?", false, rxMissMark),
		s("Where do Humans start leveling?", false, rxMissMark),
	}
}

func rxCapitalCases() []fqCase {
	c := func(q string, before bool) fqCase {
		return fqCase{q: q, want: []string{rxCapitalMark}, guide: true, before: before, src: rxCapitalSrc, ref: "dataset: ui_maps names the cities, no faction or race row", data: "game: a race's capital is not in the dataset"}
	}
	return []fqCase{
		c("What is the Forsaken capital?", true),
		c("What is the capital of the night elves?", true),
		c("Which capital does a dwarf use?", true),
		c("Which city is the Alliance capital?", true),
		c("What is the main Horde city?", true),
		c("Which are the three Horde capitals?", true),
		c("How many capital cities are there in classic?", true),
		c("Is Thunder Bluff a Horde capital?", true),
		c("What is the Horde capital in Eastern Kingdoms?", true),
		c("Which Alliance capital is on Kalimdor?", true),
		c("Is Orgrimmar the capital of the Horde?", true),
		{q: "Which capital has a Herbalism trainer?", not: []string{rxCapitalMark}, src: rxQuietSrc, ref: "a trainer question: the trainer lines answer it, no capital line", guide: ask.GuideLookup("Which capital has a Herbalism trainer?")},
		{q: "How do I get to Orgrimmar?", not: []string{rxCapitalMark}, src: rxQuietSrc, ref: "a route question: no capital line", guide: ask.GuideLookup("How do I get to Orgrimmar?")},
	}
}

func rxLanguageCases() []fqCase {
	l := func(q string) fqCase {
		return fqCase{q: q, want: []string{rxLangMark}, guide: true, src: rxLangSrc, ref: "dataset: no language row", data: "game: the language is not in the dataset"}
	}
	return []fqCase{
		l("What language do gnomes speak?"),
		l("What language do Forsaken speak?"),
		l("Do all Horde races speak Orcish?"),
		l("Can I learn Common as a Horde?"),
		l("Can I talk to Alliance players as a Horde?"),
		l("Is Darnassian the dwarf language?"),
	}
}

func rxSizeCases() []fqCase {
	z := func(q string, want ...string) fqCase {
		return fqCase{q: q, want: want, src: rxSizeSrc, ref: "dataset instances: " + want[0]}
	}
	return []fqCase{
		z("How many people go to Ruins of Ahn'Qiraj?", "Ruins of Ahn'Qiraj (level 60; entrance in Silithus; 20 players)"),
		z("How many players can enter Blackwing Lair?", "Blackwing Lair (level 60; entrance in Burning Steppes; 40 players)"),
		z("How many people does Zul'Gurub take?", "Zul'Gurub (level 60; entrance in Stranglethorn Vale; 20 players)"),
		z("What is the group size of Naxxramas?", "Naxxramas (level 60; entrance in Eastern Plaguelands; 40 players)"),
		z("What is the group size for Temple of Ahn'Qiraj?", "Ahn'Qiraj Temple (level 60; entrance in Silithus; 40 players)"),
		z("How many players does Lower Blackrock Spire take?", "5 players in Lower Blackrock Spire, 10 in Upper"),
		z("How many players for the Deadmines?", "Deadmines (about levels 15–25; entrance in Westfall; 5 players)"),
		z("Is Scholomance a 5 man dungeon?", "Scholomance (about levels 58–60; entrance in Western Plaguelands; 5 players)"),
		{q: "How many raid groups make a 40 man?", want: []string{rxSizeMark, "eight groups of 5"}, src: rxSizeSrc, ref: "arithmetic: a party is 5 players, so 40 players are eight groups"},
		{q: "How many people fit in a raid?", want: []string{rxSizeMark, "40 players"}, src: rxSizeSrc, ref: "dataset instances: the 40-player raids"},
	}
}

func rxLockoutCases() []fqCase {
	k := func(q string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: append([]string{rxLockMark}, want...), guide: true, before: before, src: rxLockSrc, ref: "dataset: no lockout or reset row", data: "game: the lockout is not in the dataset"}
	}
	return []fqCase{
		k("When does Molten Core reset?", false),
		k("How many days is the Blackwing Lair lockout?", false),
		k("Does Temple of Ahn'Qiraj reset weekly?", false),
		k("How many days does Zul'Gurub stay locked?", true),
		k("How long does Onyxia's Lair stay locked after a kill?", true),
		k("Can I be saved to a dungeon?", false),
		k("Which raids have a 3 day lockout?", false),
		k("How many instances can I enter per hour?", false),
		k("Can I do Molten Core twice in a week?", false),
		{q: "How long is the raid ID?", want: []string{rxLockMark}, not: []string{rxMissMark}, guide: true, before: true, src: rxLockSrc, ref: "dataset: no lockout row; ID is no place or NPC the data lacks", data: "game: the lockout is not in the dataset"},
	}
}

func rxChainCases() []fqCase {
	k := func(q string, before bool) fqCase {
		return fqCase{q: q, want: []string{rxChainMark}, guide: true, before: before, src: rxChainSrc, ref: "dataset: no prerequisite or follow-up flag", data: "game: the quest order is not in the dataset"}
	}
	return []fqCase{
		k("Do I need to finish Rise of the Silithid before Scepter of the Shifting Sands?", true),
		k("Do I need to complete Rise of the Silithid before another quest?", true),
		k("What quests are required before Eye of Shadow?", true),
		k("Which quest follows The Missing Diplomat?", false),
		k("What is the quest that comes after Drakefire Amulet?", false),
		k("What are the steps of the Drakefire Amulet quest chain?", false),
		k("Which quest should I do first in the Marshal Windsor chain?", false),
		{q: "Which quest unlocks the Molten Core?", want: []string{rxChainMark, "Molten Core (level 60; entrance in Searing Gorge; 40 players)"}, guide: true, src: rxChainSrc, ref: "dataset instances: Molten Core row; no prerequisite flag", data: "game: the attunement quest order is not in the dataset"},
	}
}

func rxWorldBossCases() []fqCase {
	w := func(q string, before bool, want ...string) fqCase {
		return fqCase{q: q, want: append([]string{rxWorldMark}, want...), not: []string{rxMissMark}, guide: true, before: before, src: rxWorldSrc, ref: "dataset instance_bosses: the world boss is a raid encounter, no zone", data: "game: the world boss's zone, level and spawn are not in the dataset"}
	}
	return []fqCase{
		w("Where is Azuregos?", true, "Azuregos is an encounter of Storm Cliffs (raid, 40 players)"),
		w("Where do I find Lethon?", true, "Lethon is an encounter of Nightmare Grove"),
		w("Where is Ysondre?", true, "Ysondre is an encounter of Nightmare Grove"),
		w("Which zone has Taerar?", true, "Taerar is an encounter of Nightmare Grove"),
		w("Is Lord Kazzak a raid boss or a world boss?", true, "Lord Kazzak is an encounter of The Tainted Scar (raid, 40 players)"),
		w("Which zones do the four green dragons spawn in?", true, "Emeriss is an encounter of Nightmare Grove"),
		w("What do the green dragons drop?", true, "Ysondre is an encounter of Nightmare Grove"),
		w("How many players do I need for Kazzak?", false, "Lord Kazzak is an encounter of The Tainted Scar (raid, 40 players)"),
		w("What level is Azuregos?", false, "Azuregos is an encounter of Storm Cliffs (raid, 40 players)"),
		w("How many players for the Dragons of Nightmare?", false, "Emeriss is an encounter of Nightmare Grove (raid, no player cap in its row)"),
		w("When does Azuregos spawn?", false, "Azuregos is an encounter of Storm Cliffs"),
		{q: "What does a green dragon whelp drop?", not: []string{rxWorldMark}, guide: ask.GuideLookup("What does a green dragon whelp drop?"), src: rxQuietSrc, ref: "a whelp is no world boss: no world boss line"},
	}
}

func TestOfflineBenchmarkRacialAbilityAccessWordingsA(t *testing.T) {
	rxPart(t, "racial-access-wordings", "Offline racial ability and race and class access in other wordings", rxRacialCases(), 0, 3)
}
func TestOfflineBenchmarkRacialAbilityAccessWordingsB(t *testing.T) {
	rxPart(t, "racial-access-wordings", "Offline racial ability and race and class access in other wordings", rxRacialCases(), 1, 3)
}

func TestOfflineBenchmarkRacialAbilityAccessWordingsC(t *testing.T) {
	rxPart(t, "racial-access-wordings", "Offline racial ability and race and class access in other wordings", rxRacialCases(), 2, 3)
}

func TestOfflineBenchmarkStartingZoneRaceNamesA(t *testing.T) {
	rxPart(t, "start-race-names", "Offline starting zone asked with plural and capitalised race names", rxStartCases(), 0, 2)
}
func TestOfflineBenchmarkStartingZoneRaceNamesB(t *testing.T) {
	rxPart(t, "start-race-names", "Offline starting zone asked with plural and capitalised race names", rxStartCases(), 1, 2)
}

func TestOfflineBenchmarkFactionCapitalsA(t *testing.T) {
	rxPart(t, "faction-capitals", "Offline faction capital asks", rxCapitalCases(), 0, 4)
}
func TestOfflineBenchmarkFactionCapitalsB(t *testing.T) {
	rxPart(t, "faction-capitals", "Offline faction capital asks", rxCapitalCases(), 1, 4)
}
func TestOfflineBenchmarkFactionCapitalsC(t *testing.T) {
	rxPart(t, "faction-capitals", "Offline faction capital asks", rxCapitalCases(), 2, 4)
}

func TestOfflineBenchmarkFactionCapitalsD(t *testing.T) {
	rxPart(t, "faction-capitals", "Offline faction capital asks", rxCapitalCases(), 3, 4)
}

func TestOfflineBenchmarkRaceLanguageAsksA(t *testing.T) {
	rxPart(t, "race-language-asks", "Offline race language asks", rxLanguageCases(), 0, 2)
}
func TestOfflineBenchmarkRaceLanguageAsksB(t *testing.T) {
	rxPart(t, "race-language-asks", "Offline race language asks", rxLanguageCases(), 1, 2)
}

func TestOfflineBenchmarkInstanceGroupSizeA(t *testing.T) {
	rxPart(t, "instance-group-size", "Offline dungeon and raid group size", rxSizeCases(), 0, 3)
}
func TestOfflineBenchmarkInstanceGroupSizeB(t *testing.T) {
	rxPart(t, "instance-group-size", "Offline dungeon and raid group size", rxSizeCases(), 1, 3)
}
func TestOfflineBenchmarkInstanceGroupSizeC(t *testing.T) {
	rxPart(t, "instance-group-size", "Offline dungeon and raid group size", rxSizeCases(), 2, 3)
}

func TestOfflineBenchmarkRaidLockoutResetA(t *testing.T) {
	rxPart(t, "raid-lockout-reset", "Offline raid lockout and reset asks", rxLockoutCases(), 0, 3)
}
func TestOfflineBenchmarkRaidLockoutResetB(t *testing.T) {
	rxPart(t, "raid-lockout-reset", "Offline raid lockout and reset asks", rxLockoutCases(), 1, 3)
}
func TestOfflineBenchmarkRaidLockoutResetC(t *testing.T) {
	rxPart(t, "raid-lockout-reset", "Offline raid lockout and reset asks", rxLockoutCases(), 2, 3)
}

func TestOfflineBenchmarkQuestChainPrerequisitesA(t *testing.T) {
	rxPart(t, "quest-chain-prerequisites", "Offline quest chain prerequisite asks", rxChainCases(), 0, 2)
}
func TestOfflineBenchmarkQuestChainPrerequisitesB(t *testing.T) {
	rxPart(t, "quest-chain-prerequisites", "Offline quest chain prerequisite asks", rxChainCases(), 1, 2)
}

func TestOfflineBenchmarkWorldBossAsksA(t *testing.T) {
	rxPart(t, "world-boss-asks", "Offline world boss asks", rxWorldBossCases(), 0, 3)
}
func TestOfflineBenchmarkWorldBossAsksB(t *testing.T) {
	rxPart(t, "world-boss-asks", "Offline world boss asks", rxWorldBossCases(), 1, 3)
}
func TestOfflineBenchmarkWorldBossAsksC(t *testing.T) {
	rxPart(t, "world-boss-asks", "Offline world boss asks", rxWorldBossCases(), 2, 3)
}
