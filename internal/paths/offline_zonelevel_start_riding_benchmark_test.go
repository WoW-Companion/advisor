package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/learn"
)

// The offline leveling-zone, starting-area and mount or riding-skill benchmark: what the advisor puts in front of the model when a player asks which zone to level in
// at a level or what comes after a zone, where a race or class starts, and when, where and for how much to learn riding or get a mount, beside the dataset's rows and the
// game's own lists, with no network. It reads testdata/consumables_snapshot (every mount item: required_level, bonding) and testdata/places_snapshot (quests_observed) through
// the helpers the other benchmarks share. The dataset holds no zone level range, no race or starting-zone table, no riding skill, riding trainer, riding cost or mount vendor, so a
// question about one must carry the facts line that says so and a question about anything else must not. A difference the dataset's own rows cause is marked "(data)".
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	zsrLevelSrc = "dataset ui_maps (no level column), quests_observed (level, category); Warcraft Wiki zone level brackets (Classic): the dataset holds no zone level range"
	zsrStartSrc = "game race starting areas (Warcraft Wiki, Starting zone); the dataset has no race table, no starting zone and no first quest of an Alliance start; quests_observed holds quests under a heading only"
	zsrRideSrc  = "dataset: no riding skill, trainer, cost, mount vendor or race row (docs/schema.md lists none); game: Apprentice Riding at level 40, Journeyman at level 60, learned from a riding trainer of the race"
	zsrMountSrc = "dataset items (class 15, subclass 5: required_level, bonding)"
	zsrSideSrc  = "dataset quests_observed (faction, category); the advisor's home-zone list (gather.SideOfZone); game starting areas"
)

// zsrSays is whether the limit facts for a question carry the topic and the instruction to say so, with no figure in them.
func zsrSays(q, topic string) (string, bool) {
	f := ask.LimitFacts(q)
	return firstLine(f), strings.Contains(f, topic) && strings.Contains(f, "Say so") && !evDigit.MatchString(strings.ReplaceAll(f, "ui_maps", ""))
}

// zsrBatch checks a batch of questions: each carries the topic's line (want) or none of it (not want).
func zsrBatch(t *testing.T, area, title, src, topic string, want bool, cases [][2]string) {
	var out []benchRow
	for _, c := range cases {
		line, ok := zsrSays(c[0], topic)
		has := strings.Contains(ask.LimitFacts(c[0]), topic)
		got := firstLine(line)
		bad := "no statement that the data holds nothing, or a figure in it"
		if !want {
			ok = !has
			got = fmt.Sprintf("no %s line: %v", strings.TrimSuffix(topic, ":"), !has)
			bad = "the line was added to a question it does not answer"
		}
		out = append(out, benchRow{fmt.Sprintf("%q", c[0]), got, c[1], src, resultIf(ok, bad)})
	}
	finish(t, area, title, out)
}

// ---- leveling zones ----

func TestOfflineBenchmarkZoneStartRidingLevelAsks(t *testing.T) {
	zsrBatch(t, "advice-zone-level-asks", "Offline leveling zones: which zone at a level, in the words a player uses", zsrLevelSrc, "Zone levels:", true, [][2]string{
		{"What zone should I level in at level 20?", "no level column; game: Ashenvale 18-30, Wetlands 20-30, Hillsbrad Foothills 20-30"},
		{"best zone for level 30", "no level column; game: Arathi Highlands 30-40, Desolace 30-40, Stranglethorn Vale 30-45"},
		{"where do I level from 40 to 50?", "no level column; game: Tanaris 40-50, Feralas 40-50, The Hinterlands 40-50"},
		{"Where should I quest at level 45 as Alliance?", "no level column; game: Dustwallow Marsh 35-45, Tanaris 40-50, Azshara 45-55"},
		{"what is the level range of Duskwood?", "no level column; game: Duskwood 18-30"},
		{"What levels is Westfall for?", "no level column; game: Westfall 10-20"},
		{"Is Stranglethorn Vale good for level 35?", "no level column; game: Stranglethorn Vale 30-45"},
		{"Which zones are for levels 50 to 60?", "no level column; game: Un'Goro Crater 48-55, Winterspring 53-60, Eastern Plaguelands 53-60, Silithus 55-60"},
		{"what level should I be to go to Un'Goro Crater?", "no level column; game: Un'Goro Crater 48-55"},
		{"What is the minimum level for Silithus?", "no level column; game: Silithus 55-60"},
		{"What's the best place to grind at level 48?", "no level column; game: Un'Goro Crater 48-55, Felwood 48-55"},
		{"Where do I level a level 28 mage?", "no level column; game: Duskwood 18-30, Thousand Needles 25-35"},
		{"Which zone comes after Elwynn Forest?", "no level column; game: Elwynn Forest 1-10 then Westfall 10-20 or Redridge Mountains 15-27"},
		{"Where do I go after Durotar?", "no level column; game: Durotar 1-10 then The Barrens 10-25"},
		{"what's the next zone after Redridge Mountains?", "no level column; game: Redridge Mountains 15-27 then Duskwood 18-30"},
		{"is Hillsbrad too hard for level 22", "no level column; game: Hillsbrad Foothills 20-30"},
		{"is the Barrens good for leveling at 12?", "no level column; game: The Barrens 10-25"},
		{"leveling zones for level 55-60", "no level column; game: Winterspring 53-60, Silithus 55-60, Eastern Plaguelands 53-60"},
	})
}

func TestOfflineBenchmarkZoneStartRidingLevelNotAsked(t *testing.T) {
	zsrBatch(t, "advice-zone-level-scope", "Offline leveling zones: questions that are not about a zone's level get no such line", zsrLevelSrc, "Zone levels:", false, [][2]string{
		{"where do I level my mining?", "a profession skill, not a zone bracket"},
		{"where do I level first aid to 150?", "a profession skill, not a zone bracket"},
		{"What level is the quest Rude Awakening?", "a quest's level, from quests_observed"},
		{"Where do I learn Mooncloth after Elwynn Forest?", "a recipe question: the where-to-learn facts answer it"},
		{"where do I get Linen Cloth at level 12?", "an item source question"},
	})
}

// ---- starting areas ----

func TestOfflineBenchmarkZoneStartRidingStartAsks(t *testing.T) {
	zsrBatch(t, "advice-start-area-asks", "Offline starting areas: where a race or class starts, in the words a player uses", zsrStartSrc, "Starting areas:", true, [][2]string{
		{"Where do night elves start?", "no race table; game: Night Elf start in Shadowglen, Teldrassil"},
		{"What is the starting zone for Tauren?", "no race table; game: Tauren start at Camp Narache, Mulgore"},
		{"What zone do human characters start in?", "no race table; game: Human start in Northshire Valley, Elwynn Forest"},
		{"Where do Undead start the game?", "no race table; game: Undead start at Deathknell, Tirisfal Glades"},
		{"what's the gnome starting area?", "no race table; game: Gnome start in Coldridge Valley, Dun Morogh"},
		{"Which race starts in Dun Morogh?", "no race table; game: Dwarf and Gnome (Coldridge Valley)"},
		{"What is the starting area for Orcs?", "no race table; game: Orc start in the Valley of Trials, Durotar"},
		{"Where does a new dwarf hunter start?", "no race table; game: Dwarf start in Coldridge Valley, Dun Morogh"},
		{"What is the newbie zone for Alliance?", "no race table; game: Elwynn Forest, Dun Morogh, Teldrassil"},
		{"Where is the starting area for Blood Elves?", "no race table; game: Blood Elf start on Sunstrider Isle, Eversong Woods"},
		{"Which starting zone do trolls begin in?", "no race table; game: Troll start in the Echo Isles, Durotar"},
		{"Where does a new Undead mage start?", "no race table; game: Undead start at Deathknell, Tirisfal Glades"},
		{"Where do draenei start?", "no race table; game: Draenei start in Ammen Vale, Azuremyst Isle"},
	})
}

func TestOfflineBenchmarkZoneStartRidingStartNotAsked(t *testing.T) {
	zsrBatch(t, "advice-start-area-scope", "Offline starting areas: questions that only use the word start get no such line", zsrStartSrc, "Starting areas:", false, [][2]string{
		{"Where does the quest Rude Awakening start?", "a quest's giver, not a race's start"},
		{"When does the Darkmoon Faire start?", "an event date"},
		{"Where do I start leveling alchemy?", "a profession question"},
		{"Where do I start the Onyxia attunement?", "a quest chain's first step"},
		{"What is the best class to start with for solo play?", "a class choice, not a start zone"},
	})
}

// TestOfflineBenchmarkZoneStartRidingHomeZones: the start areas named in the quest log belong to the side whose race starts there, like the starting zones around them, so a
// character of the other side is not sent to fish or trade in one.
func TestOfflineBenchmarkZoneStartRidingHomeZones(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ area, parent, side string }{
		{"Deathknell", "Tirisfal Glades", "horde"}, {"Valley of Trials", "Durotar", "horde"}, {"Camp Narache", "Mulgore", "horde"},
		{"Northshire Valley", "Elwynn Forest", "alliance"}, {"Coldridge Valley", "Dun Morogh", "alliance"}, {"Shadowglen", "Teldrassil", "alliance"},
	} {
		got, parent := gather.SideOfZone(tc.area), gather.SideOfZone(tc.parent)
		a, h := zlSides(t, tc.area)
		out = append(out, benchRow{tc.area + ": which side's home", got, fmt.Sprintf("%s, as %s is; quests_observed under the heading: %d alliance, %d horde; ContinentOf %q", tc.side, tc.parent, a, h, learn.ContinentOf(tc.area)), zsrSideSrc,
			resultIf(got == tc.side && parent == tc.side, "the start area is neutral or another side's, as the zone around it is not")})
	}
	finish(t, "advice-start-home-zones", "Offline starting areas: the side whose home a start area is", out)
}

// ---- riding and mounts ----

func TestOfflineBenchmarkZoneStartRidingRidingAsks(t *testing.T) {
	zsrBatch(t, "advice-riding-more-asks", "Offline riding and mounts: trainer, cost, level and vendor, in the words a player uses", zsrRideSrc, "Riding and mounts:", true, [][2]string{
		{"At what level can I learn riding?", "no riding row; game: Apprentice Riding at level 40"},
		{"How much does Apprentice Riding cost?", "no riding cost row; game: the cost is the riding trainer's"},
		{"Where is the riding trainer for Night Elves?", "no riding trainer row; game: a night elf learns riding from the night elf riding trainer"},
		{"What level is the Journeyman Riding?", "no riding row; game: Journeyman Riding at level 60"},
		{"Where do I train riding as an Orc?", "no riding trainer row; game: an orc learns riding from the orc riding trainer"},
		{"Where do I buy my first mount as a Human?", "no mount vendor row; game: the human horse vendor is in Goldshire, Elwynn Forest"},
		{"Where is the Tauren kodo trainer?", "no riding trainer row; game: the kodo trainer is in Mulgore"},
		{"Where do I buy the Mechanostrider as a gnome?", "no mount vendor row; game: the mechanostrider vendor is in Dun Morogh"},
		{"how much does the Undead skeletal horse cost?", "no mount vendor row; game: the skeletal horse vendor is in Tirisfal Glades"},
		{"Where is the wolf vendor in Orgrimmar?", "no mount vendor row; game: the wolf vendor sells the orc racial mount"},
		{"Can I ride at level 30?", "no riding row; game: Apprentice Riding needs level 40"},
		{"Where is the horse trainer in Stormwind?", "no riding trainer row; game: the human horse trainer is in Goldshire, Elwynn Forest"},
		{"Is the Paladin's Charger worth the quest?", "no mount row; game: the Charger is a level 60 class quest"},
		{"How much gold for the epic mount?", "no mount price row; game: an epic mount needs level 60"},
		{"What level do I need for the epic mount?", "no riding row; game: Journeyman Riding at level 60"},
		{"How much does a nightsaber cost?", "no mount vendor row; game: the nightsaber is the night elf racial mount, sold by its racial mount vendor"},
	})
}

func TestOfflineBenchmarkZoneStartRidingRidingNotAsked(t *testing.T) {
	zsrBatch(t, "advice-riding-more-scope", "Offline riding and mounts: transport, pets and prices that are not a mount's get no such line", zsrRideSrc, "Riding and mounts:", false, [][2]string{
		{"How do I ride the zeppelin to Undercity?", "a zeppelin is not the riding skill"},
		{"How much does it cost to feed a wolf pet?", "a hunter pet's food"},
		{"Can I tame a frostsaber as a hunter?", "a hunter's taming, not a mount"},
		{"Where do I buy a ram's horn for a quest?", "an item, not a mount"},
	})
}

// TestOfflineBenchmarkZoneStartRidingMountLevels: the level a mount item needs is the dataset's own row, told with its binding when a player asks what level to be to use it.
func TestOfflineBenchmarkZoneStartRidingMountLevels(t *testing.T) {
	ds := consStore()
	var out []benchRow
	for _, name := range []string{"Black Skeletal Horse", "Swift Green Mechanostrider", "Whistle of the Mottled Red Raptor", "Brown Ram", "Teal Kodo", "Black Battlestrider"} {
		row := rowByName(t, ds, "items", name)
		line := firstLine(strings.TrimPrefix(ask.ItemTooltipFacts(ds, "what level do I need to use ["+name+"]?"), "Item tooltips (from the item rows; answer from these, not from memory):\n"))
		ok := strings.Contains(line, fmt.Sprintf("requires level %d;", num(row["required_level"]))) && strings.Contains(line, "Bind on Pickup")
		out = append(out, benchRow{name + ": the level to use it", line, fmt.Sprintf("required_level %d, bonding %d (Bind on Pickup)", num(row["required_level"]), num(row["bonding"])), zsrMountSrc, resultIf(ok, "another level or binding than the item row")})
	}
	finish(t, "advice-mount-levels", "Offline mounts: the level a mount item needs", out)
}
