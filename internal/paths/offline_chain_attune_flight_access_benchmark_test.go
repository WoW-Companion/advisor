package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/quests"
)

// The offline quest-chain, attunement, flight-path and faction-access benchmark: what the advisor puts in front of the model when a player asks which quest comes
// before or after another, what a raid or dungeon needs before it is entered (attunement, key, quest, reputation), which flight paths to take and where, and which
// race, class or faction may do a thing, beside the dataset and the game's guides, with no network. It adds to the quest-order, instance-entry, flight-route and
// race benchmarks the questions put in other words: "what comes after", "the first quest of the chain", "a quest to enter", a capital's name that is also a dungeon's,
// "can a Tauren be a paladin", "can Horde enter Stormwind". The dataset holds three quest lines and no prerequisite, attunement, key-to-door, flight path, race or
// faction-access row, so each case it cannot answer checks that the advisor says so and names no chain, key or node; the dataset's gap is a "(data)" row. A quest the
// dataset's quest lines hold is checked against its rows. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	cfChainSrc  = "dataset quest_lines (three lines), instance_quests (tags only); no prerequisite, follow-up or breadcrumb column; game: Warcraft Wiki quest pages and the Forever guides' quest chains (Onyxia, Molten Core, Blackwing Lair, Rhok'delar, Lightforge Ingot, Hakkar, Thorium Brotherhood)"
	cfAttuneSrc = "dataset instances, instance_quests (no attunement, key or reputation gate row); game: Warcraft Wiki Classic raid attunements and dungeon keys (Molten Core, Onyxia, Blackwing Lair, Naxxramas, Scholomance, Dire Maul, Maraudon, Upper Blackrock Spire)"
	cfFlightSrc = "dataset has no flight path, flight master or node row (ui_maps only); game: Warcraft Wiki Flight path (a node is learned by talking to its flight master; a flight takes only the player's side and neutral masters)"
	cfAccessSrc = "dataset has no race, race-class or city-access row; game: Warcraft Wiki Classic races and classes (Alliance: human, dwarf, night elf, gnome; Horde: orc, undead, tauren, troll; paladins Alliance only, shamans Horde only), faction capitals"
	cfLineSrc   = "dataset quest_lines (line_id, name, position, quest_id), quests_observed (title)"
)

type cfCase struct {
	q, marker, subject, game, src string
}

// cfFacts is every no-data line the advisor adds for a question (the limit lines, the standing line and the named-quest lines) and the dungeon facts of a dungeon it names.
func cfFacts(t *testing.T, q string) (facts, subject, dungeon string) {
	t.Helper()
	ds := gateStore()
	c := ieChar(60)
	cl, txt, _ := ieGround(t, c, q)
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.StandingFacts(c, q), ask.NamedQuestFacts(ds, q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q), ask.TravelRouteFacts(c, nil, ds, q), txt} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	if cl.Topic == ask.TopicDungeon {
		subject = cl.Subject
	}
	return strings.Join(parts, "\n"), subject, txt
}

func cfRun(t *testing.T, area, title string, cases []cfCase) {
	var out []benchRow
	for _, tc := range cases {
		facts, subject, dungeon := cfFacts(t, tc.q)
		var bad []string
		for _, m := range strings.Split(tc.marker, "|") {
			if !strings.Contains(facts, m) {
				bad = append(bad, "no line "+m)
			}
		}
		if subject != tc.subject {
			bad = append(bad, fmt.Sprintf("instance facts for %q, want %q", subject, tc.subject))
		}
		if n := ieNamed.FindString(stated(dungeon)); n != "" {
			bad = append(bad, "named "+n)
		}
		got := "the line(s) " + tc.marker
		if tc.subject != "" {
			got += "; facts of " + tc.subject
		}
		if len(bad) > 0 {
			got = "missing: " + strings.Join(bad, "; ")
		}
		out = append(out, benchRow{"\"" + tc.q + "\"", got, "no row for it: say so, name none; game: " + tc.game, tc.src, resultIf(len(bad) == 0, strings.Join(bad, "; "))})
	}
	finish(t, area, title, out)
}

const (
	cfPrereq = "Quest prerequisites, follow-ups and breadcrumbs:"
	cfAttune = "Lockout and attunement: not known yet"
	cfKey    = "Key or entry requirement: not known yet"
	cfFlight = "Flight paths:"
	cfAccess = "Race, class and faction access:"
)

func TestOfflineBenchmarkQuestChainOrder(t *testing.T) {
	cfRun(t, "advice-chain-order-words", "Offline quest chains: order and prerequisites in the player's words", []cfCase{
		{"What quest comes after Marshal Windsor's quest in Blackrock Depths?", cfPrereq, "Blackrock Depths", "Marshal Windsor's chain goes on to Abandoned Hope and the Reginald Windsor quests", cfChainSrc},
		{"Which quest do I do after Wanted: Overseer Maltorius?", cfPrereq, "", "the next quest of the Dark Iron chain", cfChainSrc},
		{"What is the first quest in the Onyxia chain?", cfPrereq, "Onyxia's Lair", "Dragonkin Menace begins the Drakefire Amulet chain", cfChainSrc},
		{"What is the Seal of Ascension quest chain?", cfPrereq, "", "the Upper Blackrock Spire key chain from Seal of Ascension", cfChainSrc},
		{"What should I do before I start the Rhok'delar chain?", cfPrereq, "", "the hunter's Rhok'delar chain begins with a quest from Ancient Trinkets", cfChainSrc},
		{"What is the Lightforge Ingot quest chain?", cfPrereq, "", "the Lightforge Ingot is a paladin quest from the Dark Iron chain", cfChainSrc},
		{"Where do I start the Thorium Brotherhood questline?", cfPrereq, "", "Lokhtos Darkbargainer in Blackrock Depths", cfChainSrc},
		{"What is the next quest in the Hakkar chain?", cfPrereq, "", "the Zul'Gurub Hakkar quests", cfChainSrc},
		{"What quest do I do before The Lost Tablets of Will?", cfPrereq, "", "the Azshara quest before it", cfChainSrc},
		{"Which quest do I need to finish before Dark Iron Ore?", cfPrereq, "", "the quest before Dark Iron Ore", cfChainSrc},
		{"What do I need to do before I can open the Blackwing Lair door?", cfPrereq, "Blackwing Lair", "the Blackhand's Command chain", cfChainSrc},
		{"Which quests give access to Onyxia's Lair for Horde?", cfPrereq, "Onyxia's Lair", "the Drakefire Amulet chain (Dragonkin Menace to Onyxia's Lair attunement)", cfChainSrc},
	})
}

func TestOfflineBenchmarkQuestChainDatasetLines(t *testing.T) {
	ds := qbStore()
	var out []benchRow
	for _, tc := range []struct {
		title      string
		id         int64
		prev, next string
	}{
		{"Murloc Gills", 92744, "Testing the Wells", "The State of the Mines"},
		{"The State of the Mines", 92745, "Murloc Gills", "quest 92747"},
		{"Testing the Wells", 92742, "", "Murloc Gills"},
	} {
		id, name, _ := quests.Resolve(ds, tc.title)
		txt := quests.Render(quests.Of(ds, id), name)
		ok := id == tc.id && strings.Contains(txt, tc.next) && (tc.prev == "" || strings.Contains(txt, tc.prev+" (quest "))
		out = append(out, benchRow{"\"What comes before and after " + tc.title + "?\"", fmt.Sprintf("before %q, after %q", tc.prev, tc.next), "quest_lines: before " + fmt.Sprintf("%q", tc.prev) + ", after " + fmt.Sprintf("%q", tc.next), cfLineSrc, resultIf(ok, "another quest, or the neighbours not named")})
	}
	finish(t, "advice-chain-order-dataset", "Offline quest chains: a quest of a dataset line is placed in its line", out)
}

func TestOfflineBenchmarkAttunementAndKeys(t *testing.T) {
	cfRun(t, "advice-attunement-keys-words", "Offline attunement and keys in the player's words", []cfCase{
		{"Who do I talk to for the Molten Core attunement?", cfAttune, "Molten Core", "Lothos Riftwaker in Blackrock Mountain starts the attunement", cfAttuneSrc},
		{"How do I get into Blackwing Lair?", cfAttune, "Blackwing Lair", "the Blackhand's Command chain", cfAttuneSrc},
		{"Do I need to be attuned to enter Zul'Gurub?", cfAttune, "Zul'Gurub", "no attunement is needed", cfAttuneSrc},
		{"What reputation do I need for Naxxramas?", cfAttune + "|Reputation:", "Naxxramas", "Argent Dawn reputation for the entry", cfAttuneSrc},
		{"Do I need a key to enter Scarlet Monastery?", cfKey, "Scarlet Monastery", "no key is needed to enter", cfAttuneSrc},
		{"Which key opens the Shadowforge door in Blackrock Depths?", cfKey, "Blackrock Depths", "the Shadowforge Key", cfAttuneSrc},
		{"How do I unlock the Scholomance door as a rogue?", cfKey, "Scholomance", "the Skeleton Key or lockpicking 150", cfAttuneSrc},
		{"Can I enter Dire Maul without a key?", cfKey, "Dire Maul", "the Crescent Key opens the west wing; the Gordok Courtyard Key the north wing; the east wing needs none", cfAttuneSrc},
		{"Can I do Maraudon without the scepter?", cfKey, "Maraudon", "the Scepter of Celebras opens the inner part", cfAttuneSrc},
		{"Is there an attunement for Stratholme?", cfKey, "Stratholme", "no attunement; the Key to the City opens a gate", cfAttuneSrc},
		{"Do I need a quest to enter Ahn'Qiraj?", cfPrereq, "", "the Scepter of the Shifting Sands chain opens the gates", cfAttuneSrc},
		{"Can I get into Onyxia's Lair at level 55?", cfAttune, "Onyxia's Lair", "the attunement and level 60 group", cfAttuneSrc},
	})
}

func TestOfflineBenchmarkFlightPathWords(t *testing.T) {
	cfRun(t, "advice-flight-path-words", "Offline flight paths in the player's words", []cfCase{
		{"How do I discover the flight path in Ironforge?", cfFlight, "", "talk to the Ironforge flight master", cfFlightSrc},
		{"Where is the flight master in Stormwind?", cfFlight, "", "Stormwind City, the Trade District", cfFlightSrc},
		{"Which flight path should I pick up first in the Barrens?", cfFlight, "", "the Crossroads", cfFlightSrc},
		{"Do I have the Orgrimmar flight path?", cfFlight, "", "the flight masters the capture names", cfFlightSrc},
		{"Can Alliance fly from Stormwind to Orgrimmar?", cfFlight, "", "no: a flight takes only the player's side", cfFlightSrc},
		{"Which flight paths do I still need in Duskwood?", cfFlight, "", "Darkshire", cfFlightSrc},
		{"Is there a flight master in Booty Bay for both factions?", cfFlight, "", "yes: Booty Bay's flight master is neutral", cfFlightSrc},
		{"Can a Horde player use the Ironforge tram?", "Boats and zeppelins:", "", "the Deeprun Tram joins Ironforge and Stormwind, open to the Alliance", cfFlightSrc},
	})
}

func TestOfflineBenchmarkFactionRaceAccess(t *testing.T) {
	cfRun(t, "advice-faction-race-access", "Offline race, class and faction access", []cfCase{
		{"Can Horde players enter Stormwind?", cfAccess, "", "Alliance capital; hostile guards", cfAccessSrc},
		{"Can a Tauren be a paladin?", cfAccess, "", "no: paladins are Alliance only in Classic", cfAccessSrc},
		{"Can a gnome play a priest?", cfAccess, "", "no: gnomes cannot be priests in Classic", cfAccessSrc},
		{"Which races can be shamans?", cfAccess, "", "orc, tauren, troll", cfAccessSrc},
		{"Can a dwarf be a mage?", cfAccess, "", "no: dwarves cannot be mages in Classic", cfAccessSrc},
		{"Can I use the Stormwind auction house as a Horde player?", cfAccess, "", "no: the capital is hostile to the Horde", cfAccessSrc},
		{"Which faction does Gadgetzan belong to?", cfAccess, "", "neutral: the Steamwheedle Cartel", cfAccessSrc},
		{"Can Alliance players get the Warsong Gulch quests?", "Battlegrounds:", "", "the battleground quests are on each side's own", cfAccessSrc},
		{"Can Horde do the Alliance quests in Westfall?", "Race, class and faction limits on quests:", "", "no: they are Alliance quests", cfAccessSrc},
		{"Which faction can use the Frostwolf Howler?", "Riding and mounts:", "", "Horde, Exalted with Frostwolf Clan", cfAccessSrc},
		{"Can I become friendly with Orgrimmar as a human?", "Reputation:", "", "no: Orgrimmar is a Horde faction", cfAccessSrc},
	})
}

// TestOfflineBenchmarkChainAccessQuiet: a question that only shares a word with these topics gets none of their lines, and the Stormwind Stockade is still found by its own names.
func TestOfflineBenchmarkChainAccessQuiet(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, marker, subject string }{
		{"What quest should I do next?", cfPrereq, ""}, {"Which quest do I do next in Westfall?", cfPrereq, ""}, {"Where do I get chain mail at level 30?", cfPrereq, ""},
		{"How do I cast chain lightning on two targets?", cfPrereq, ""}, {"Which human mage talents are best?", cfAccess, ""}, {"Is the Alliance tabard worth buying?", cfAccess, ""},
		{"How do I fly to Booty Bay?", cfAccess, ""}, {"Where is the Stormwind Stockade?", cfFlight, "Stormwind Stockade"}, {"What level is the Stockade?", cfAccess, "Stormwind Stockade"},
	} {
		facts, subject, _ := cfFacts(t, tc.q)
		ok := !strings.Contains(facts, tc.marker) && subject == tc.subject
		out = append(out, benchRow{"\"" + tc.q + "\"", fmt.Sprintf("no %s line; instance facts of %q", strings.TrimSuffix(tc.marker, ":"), subject), "a question about something else: no such line; instance " + fmt.Sprintf("%q", tc.subject), "no quest-chain, flight-path or access question: the words are shared only", resultIf(ok, "the line was added or the instance changed")})
	}
	finish(t, "advice-chain-access-quiet", "Offline chains, flight paths and access: questions that only share a word", out)
}
