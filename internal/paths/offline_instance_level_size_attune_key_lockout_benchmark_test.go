package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline dungeon and raid instance recheck: what the advisor puts in front of the model for a question about the level range, group size, entrance, attunement, key, reputation gate, lockout and reset of a dungeon
// or raid, beside the dataset (instances: name, type, min and max level, entrance zone, a group cap; no lockout, reset, key, attunement or reputation row) and the game's values (the Forever guides and the Warcraft Wiki
// pages Instance, Attunement, Raid and the Classic dungeon and raid lists; no browser was used). The level range, entrance zone and raid size are checked against the game; the advisor words a dungeon's party as five
// whatever the table's cap. A question the dataset cannot answer must carry the line that says so and let the model read a guide page; a value the game has and the dataset lacks or gets wrong is marked "(data)". A row
// marked "before" gave the model no line, the wrong line or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	drLevelSrc  = "dataset instances (min_level, max_level, curated); game: Warcraft Wiki Classic dungeon list and the Forever dungeon guides (the ranges match)"
	drSizeSrc   = "dataset instances (max_players: 10 or 20 for some five-player dungeons, a raid's own size); game: a dungeon takes 5 players (Upper Blackrock Spire 10), Zul'Gurub and the Ruins of Ahn'Qiraj 20, the other raids 40"
	drEntrySrc  = "dataset instances (entrance_zone_name); game: Warcraft Wiki Classic dungeon and raid pages (the entrance zones match)"
	drKeySrc    = "dataset instances, items (key rows by name, no link to a door or an instance, no attunement or reputation gate); game: Warcraft Wiki and the Forever raid guides (Molten Core, Onyxia's Lair, Blackwing Lair and Naxxramas have attunements, Scholomance, Dire Maul and Upper Blackrock Spire keys)"
	drLockSrc   = "dataset instances (no lockout, reset or saved-instance column); game: raids reset on a fixed period by raid (Onyxia's Lair 5 days, Zul'Gurub 3 days, the Ruins of Ahn'Qiraj 3 days, the 40-player raids 7 days), dungeons have no lockout but five entries an hour (Forever guides)"
	drGateSrc   = "dataset instances (level range; a character's level); game: a dungeon opens at its minimum level and its range ends at its maximum"
	drQuietSrc  = "no such question: the line must not be added"
	drKeyMark   = "Dungeon keys and attunements:"
	drLockMark  = "Raid lockouts and resets:"
	drSizeMark  = "Party and raid sizes"
	drNotKnown  = "not known yet"
	drDataKeys  = "the dataset holds no key, attunement or reputation gate row"
	drDataLocks = "the dataset holds no lockout or reset row"
)

// drFacts is every line the advisor adds for an instance question of this benchmark's kinds, for a character of the level (60 when the class names none): the instance's own facts, the limit lines and the group size line.
func drFacts(t *testing.T) func(q, level string) string {
	return func(q, level string) string {
		n := 60
		if level != "" {
			fmt.Sscan(level, &n)
		}
		_, txt, _ := ieGround(t, ieChar(n), q)
		var parts []string
		for _, f := range []string{txt, ask.LimitFacts(q), ask.GroupSizeFacts(gateStore(), q)} {
			if f != "" {
				parts = append(parts, f)
			}
		}
		return strings.Join(parts, "\n")
	}
}

func drRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, drFacts(t), area, title, cases)
}

// drAsk is a question whose facts must carry the markers; level is the character's level.
func drAsk(src, level string, before bool) func(q, game string, want ...string) egCase {
	return func(q, game string, want ...string) egCase {
		return egCase{q: q, class: level, want: want, game: game, src: src, before: before}
	}
}

func TestOfflineBenchmarkRecheckInstanceLevelRange(t *testing.T) {
	a := drAsk(drLevelSrc, "", false)
	drRun(t, "instance-level-range", "Offline dungeon and raid level range", []egCase{
		a("What level should I be for Scarlet Monastery?", "Scarlet Monastery is for levels 28 to 38", "Scarlet Monastery (about levels 28–38;"),
		a("What is the level range of Wailing Caverns?", "Wailing Caverns is for levels 15 to 25", "Wailing Caverns (about levels 15–25;"),
		a("What level do I need to enter Blackrock Depths?", "Blackrock Depths is for levels 52 to 60", "Blackrock Depths (about levels 52–60;"),
		a("Minimum level for Zul'Farrak?", "Zul'Farrak is for levels 44 to 54", "Zul'Farrak (about levels 44–54;"),
		a("What level is Stratholme for?", "Stratholme is for levels 58 to 60", "Stratholme (about levels 58–60;"),
		a("At what level do I start Ragefire Chasm?", "Ragefire Chasm is for levels 13 to 18", "Ragefire Chasm (about levels 13–18;"),
		a("What's the highest level for Shadowfang Keep?", "Shadowfang Keep is for levels 18 to 28", "Shadowfang Keep (about levels 18–28;"),
		a("What level range is the Stockade?", "the Stormwind Stockade is for levels 22 to 30", "Stormwind Stockade (about levels 22–30;"),
		a("What is the minimum level for Dire Maul?", "Dire Maul is for levels 55 to 60", "Dire Maul (about levels 55–60;"),
		a("What level do I need for Blackwing Lair?", "Blackwing Lair is a level 60 raid", "Blackwing Lair (level 60;"),
		a("What level is Naxxramas?", "Naxxramas is a level 60 raid", "Naxxramas (level 60;"),
		a("Is Scholomance level 60?", "Scholomance is for levels 58 to 60", "Scholomance (about levels 58–60;"),
		a("What level should I be to run Uldaman?", "Uldaman is for levels 35 to 45", "Uldaman (about levels 35–45;"),
	})
}

func TestOfflineBenchmarkRecheckInstanceCharacterGate(t *testing.T) {
	drRun(t, "instance-character-gate", "Offline dungeon level range against the character's level", []egCase{
		drAsk(drGateSrc, "20", false)("Can I do Scarlet Monastery?", "a level 20 character is under Scarlet Monastery's 28", "it opens around 28"),
		drAsk(drGateSrc, "20", false)("Can I run Blackrock Depths yet?", "a level 20 character is under Blackrock Depths' 52", "it opens around 52"),
		drAsk(drGateSrc, "38", false)("Am I high enough for Maraudon?", "a level 38 character is under Maraudon's 40", "it opens around 40"),
		drAsk(drGateSrc, "52", false)("Can I do Scarlet Monastery?", "a level 52 character is past Scarlet Monastery's 38", "it tops out around 38"),
		drAsk(drGateSrc, "38", false)("Can I run Wailing Caverns?", "a level 38 character is past Wailing Caverns' 25", "it tops out around 25"),
		drAsk(drGateSrc, "52", false)("Can I run Blackrock Depths yet?", "a level 52 character is in Blackrock Depths' range", "Blackrock Depths (about levels 52–60;"),
	})
}

func TestOfflineBenchmarkRecheckInstanceGroupSize(t *testing.T) {
	a := drAsk(drSizeSrc, "", false)
	bad := drSizeSrc + "; the table's 10 and 20 are no five-player group"
	drRun(t, "instance-group-size", "Offline dungeon and raid group size", []egCase{
		a("How many players do I need for Molten Core?", "Molten Core takes 40 players", "Molten Core (level 60; entrance in Searing Gorge; 40 players)"),
		a("How many people for Onyxia?", "Onyxia's Lair takes 40 players", "Onyxia's Lair (level 60; entrance in Dustwallow Marsh; 40 players)"),
		a("How many players in Zul'Gurub?", "Zul'Gurub takes 20 players", "Zul'Gurub (level 60; entrance in Stranglethorn Vale; 20 players)"),
		a("How big is the Ruins of Ahn'Qiraj group?", "the Ruins of Ahn'Qiraj takes 20 players", "Ruins of Ahn'Qiraj (level 60; entrance in Silithus; 20 players)"),
		a("How many players for AQ40?", "the Temple of Ahn'Qiraj takes 40 players", "Ahn'Qiraj Temple (level 60; entrance in Silithus; 40 players)"),
		a("How many players for LBRS?", "Lower Blackrock Spire takes 5 and Upper 10", "5 players in Lower Blackrock Spire, 10 in Upper"),
		{q: "Is Deadmines a 5 man?", want: []string{"entrance in Westfall; 5 players)"}, game: "the Deadmines takes 5 players", src: bad, data: "the dataset's cap for the Deadmines is 10"},
		{q: "How many players for Sunken Temple?", want: []string{"entrance in Swamp of Sorrows; 5 players)"}, game: "the Temple of Atal'Hakkar takes 5 players", src: bad, data: "the dataset's cap for Sunken Temple is 20"},
		{q: "Is Wailing Caverns for 10 players?", want: []string{"entrance in The Barrens; 5 players)"}, game: "Wailing Caverns takes 5 players", src: bad, data: "the dataset's cap for Wailing Caverns is 10"},
		a("What is the max party size?", "a party is 5 players", drSizeMark, "a dungeon takes a party of 5 players"),
		a("How many groups make up a raid?", "a 40-player raid is eight groups of 5", drSizeMark, "eight groups of 5"),
		drAsk(drSizeSrc, "", true)("Which raids are 40 players?", "Ahn'Qiraj Temple, Blackwing Lair, Molten Core, Naxxramas and Onyxia's Lair", drSizeMark, "40 players: Ahn'Qiraj Temple, Blackwing Lair, Molten Core, Naxxramas, Onyxia's Lair"),
		a("What are the 20 man raids?", "Zul'Gurub and the Ruins of Ahn'Qiraj", drSizeMark, "20 players: Ruins of Ahn'Qiraj, Zul'Gurub"),
	})
}

func TestOfflineBenchmarkRecheckInstanceEntrance(t *testing.T) {
	a := drAsk(drEntrySrc, "", false)
	drRun(t, "instance-entrance", "Offline dungeon and raid entrance zone", []egCase{
		a("Where is the entrance to Blackrock Depths?", "Blackrock Depths is in Searing Gorge", "entrance in Searing Gorge"),
		a("Where do I enter Maraudon?", "Maraudon is in Desolace", "entrance in Desolace"),
		a("Where is Dire Maul?", "Dire Maul is in Feralas", "entrance in Feralas"),
		a("Where is the entrance to Onyxia's Lair?", "Onyxia's Lair is in Dustwallow Marsh", "entrance in Dustwallow Marsh"),
		a("Where is the Zul'Gurub entrance?", "Zul'Gurub is in Stranglethorn Vale", "entrance in Stranglethorn Vale"),
		a("Where is the Stratholme entrance?", "Stratholme is in the Eastern Plaguelands", "entrance in Eastern Plaguelands"),
		a("Where is the Temple of Atal'Hakkar?", "the Temple of Atal'Hakkar is Sunken Temple, in the Swamp of Sorrows", "Sunken Temple (about levels 50–60; entrance in Swamp of Sorrows"),
		a("Where do I enter the Ruins of Ahn'Qiraj?", "the Ruins of Ahn'Qiraj are in Silithus", "entrance in Silithus"),
	})
}

func TestOfflineBenchmarkRecheckInstanceAttuneKey(t *testing.T) {
	k := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{drKeyMark, "Say so"}, guide: 1, game: game, src: drKeySrc, before: before, data: drDataKeys}
	}
	drRun(t, "instance-attunement-key", "Offline dungeon and raid attunement, key and reputation gate", []egCase{
		k("Do I need an attunement for Molten Core?", "Molten Core has an attunement", false),
		k("What is the attunement for Onyxia's Lair?", "Onyxia's Lair has an attunement quest chain", false),
		k("How do I get attuned to Blackwing Lair?", "Blackwing Lair has an attunement quest chain", false),
		k("Is there an attunement for Zul'Gurub?", "Zul'Gurub has none", false),
		k("What is the key for Scholomance?", "the Skeleton Key opens Scholomance", false),
		k("What key do I need for Dire Maul?", "the Crescent Key opens a Dire Maul gate", false),
		k("What opens the Shadowforge Key door in Blackrock Depths?", "the Shadowforge Key opens a vault door", false),
		k("How do I enter Upper Blackrock Spire?", "the Seal of Ascension opens the Upper Blackrock Spire door", false),
		k("How do I get into Ony?", "Onyxia's Lair has an attunement quest chain", true),
		k("What reputation do I need for Naxxramas?", "Naxxramas needs the Argent Dawn", true),
		k("What reputation do I need to enter Naxxramas?", "Naxxramas needs the Argent Dawn", false),
		k("Do I need a key for SM?", "Scarlet Monastery needs no key", false),
		k("Which raids need attunement?", "Molten Core, Onyxia's Lair, Blackwing Lair and Naxxramas", false),
		egCase{q: "How do I get the Skeleton Key?", want: []string{drKeyMark}, guide: 1, game: "the Skeleton Key is made from Key Mold parts and a blacksmith's skill", src: drKeySrc, data: drDataKeys},
		egCase{q: "What is the Seal of Ascension for?", want: []string{drKeyMark}, guide: 1, game: "the Seal of Ascension opens the Upper Blackrock Spire door", src: drKeySrc, data: drDataKeys},
	})
}

func TestOfflineBenchmarkRecheckInstanceLockoutReset(t *testing.T) {
	l := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{drLockMark, "Say so"}, guide: 1, game: game, src: drLockSrc, before: before, data: drDataLocks}
	}
	drRun(t, "instance-lockout-reset", "Offline raid lockout, reset timer and instance entry limit", []egCase{
		l("When does Molten Core reset?", "Molten Core resets every 7 days", false),
		l("How long is the Naxxramas lockout?", "Naxxramas resets every 7 days", false),
		l("Does Zul'Gurub have a lockout?", "Zul'Gurub resets every 3 days", false),
		l("How long until the Ruins of Ahn'Qiraj resets?", "the Ruins of Ahn'Qiraj reset every 3 days", false),
		l("Can I do Molten Core twice a week?", "no: one clear a week", false),
		l("How often does Onyxia reset?", "Onyxia's Lair resets every 5 days", true),
		l("When does Onyxia reset?", "Onyxia's Lair resets every 5 days", true),
		l("Can I run Onyxia every 5 days?", "Onyxia's Lair resets every 5 days", true),
		l("How often does Ony reset?", "Onyxia's Lair resets every 5 days", true),
		l("When does Scholo reset?", "a dungeon has no lockout", true),
		l("How many dungeons can I run per hour?", "five entries an hour", true),
		l("How many instances can I enter per hour?", "five entries an hour", false),
		l("What happens if I enter too many dungeons?", "the sixth entry in an hour is refused", false),
		l("Which raids have a lockout?", "every raid", false),
		{q: "Where is the entrance to Molten Core?", not: []string{drLockMark, drKeyMark}, game: "an entrance question: the zone, no lockout or key line", src: drQuietSrc},
		{q: "What level is Naxxramas?", not: []string{drLockMark, drKeyMark}, game: "a level question: the range, no lockout or key line", src: drQuietSrc},
	})
}
