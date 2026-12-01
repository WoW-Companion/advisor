package paths_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/WoW-Companion/advisor/internal/brief"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline content-availability benchmark: what the advisor puts in front of the model when a player asks whether a raid, dungeon, item, recipe, vendor, battleground
// or event is available yet, which phase or expansion it belongs to, whether it was removed, or whether it is only seasonal, beside the dataset and the game's guides, with no
// network. The dataset holds no phase, patch, release, expansion or removal row, and its instances table lists season-specific and later-expansion maps (Demon Fall Canyon, Karazhan
// Crypts, Caverns of Time) beside the classic ones, so a row's presence proves nothing about the player's phase. Each case therefore checks that the advisor carries the no-data line, names no
// phase, patch or date, and (for an instance the data lists) gives the row's own level and group size. The holiday windows are the advisor's one table of dates, checked against the Warcraft
// Wiki's holiday calendar. A control that is no availability question checks that the line is not added. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	pcInstSrc  = "dataset instances (map_id, instance_type, max_players, min_level, max_level; no phase, patch, release or removal column); game: Warcraft Wiki, Classic Era phases (Phase 1 Molten Core and Onyxia's Lair, 2 Dire Maul, 3 Blackwing Lair, 4 Zul'Gurub, 5 Ahn'Qiraj, 6 Naxxramas); the Forever realm's own schedule is in no dataset table"
	pcSeasonSr = "dataset instances (a season-specific map row with null levels and no phase column); game: Warcraft Wiki, Season of Discovery dungeons and raids (not part of the Classic Era phase list)"
	pcItemSrc  = "dataset items (id, required_level, quality; no phase, patch or removal column; every client item is a row); game: Warcraft Wiki item pages"
	pcLaterSrc = "dataset has no expansion, class or race release row; game: Warcraft Wiki, Burning Crusade and Wrath of the Lich King content (Outland, Karazhan raid, death knights, flying mounts, arenas are expansion content)"
	pcPhaseSrc = "dataset has no phase, patch or season table; game: Warcraft Wiki, Classic Era phases and Season of Discovery phases"
	pcEventSrc = "advisor Events table (usual windows); game: Warcraft Wiki holiday calendar (Hallow's End Oct 18 to Nov 1, Feast of Winter Veil Dec 16 to Jan 2, Midsummer Fire Festival Jun 21 to Jul 5, Brewfest Sep 20 to Oct 6)"
	pcCtlSrc   = "no phase question: the dataset's own answer (instance level, group size) stands, with no phase line"
)

const pcMarker = "Content phases, releases and expansion cutoffs:"

// pcStated matches a phase, patch or release date the advisor may not state from memory.
var pcStated = regexp.MustCompile(`(?i)\bphase (?:\d|one|two|three|four|five|six)\b|\bpatch \d|\b(?:released|came out|comes out) (?:in|on)\b|\b(?:19|20)\d\d\b`)

type pcCase struct {
	q, subject, game, src string
	mapID                 int64 // the instances row the facts must carry, 0 for none
	control               bool  // no availability question: the line must be absent
}

func pcInstanceRow(ds store.DataStore, mapID int64) store.Row {
	rows, _ := ds.Filter("instances", store.Range{Column: "map_id", Min: mapID, Max: mapID})
	if len(rows) == 0 {
		return nil
	}
	return rows[0]
}

// pcRowText is how the advisor words an instance row: the level (or range) when the row has one and the group size.
func pcRowText(r store.Row) (level, size string) {
	lo, hi := r["min_level"], r["max_level"]
	if lo != nil && hi != nil {
		if num(lo) == num(hi) {
			level = fmt.Sprintf("level %d", num(lo))
		} else {
			level = fmt.Sprintf("about levels %d–%d", num(lo), num(hi))
		}
	}
	if r["max_players"] != nil {
		size = fmt.Sprintf("%d players", num(r["max_players"]))
		if text(r["instance_type"]) == "dungeon" && num(r["max_players"]) == 10 {
			size = "5 players" // the client lists a ten-player cap on most five-player dungeons (a data finding); the advisor words the party as five
		}
	}
	return level, size
}

func pcRun(t *testing.T, area, title string, cases []pcCase) {
	ds := gateStore()
	var out []benchRow
	for _, tc := range cases {
		facts, subject, dungeon := cfFacts(t, tc.q)
		var bad []string
		has := strings.Contains(facts, pcMarker)
		switch {
		case tc.control && has:
			bad = append(bad, "the phase line was added to a question that asks none")
		case !tc.control && !has:
			bad = append(bad, "no phase line")
		}
		var rest []string
		for _, l := range strings.Split(facts, "\n") {
			if !strings.HasPrefix(l, pcMarker) {
				rest = append(rest, l)
			}
		}
		if s := pcStated.FindString(strings.Join(rest, "\n")); s != "" {
			bad = append(bad, "stated "+s)
		}
		if subject != tc.subject {
			bad = append(bad, fmt.Sprintf("instance facts for %q, want %q", subject, tc.subject))
		}
		got := "the no-data phase line, nothing stated"
		if tc.control {
			got = "no phase line"
		}
		if tc.mapID != 0 {
			r := pcInstanceRow(ds, tc.mapID)
			level, size := pcRowText(r)
			if level != "" && !strings.Contains(dungeon, level) {
				bad = append(bad, "row's "+level+" not in the facts")
			}
			if level == "" && regexp.MustCompile(`\((?:about )?levels? \d`).MatchString(dungeon) {
				bad = append(bad, "a level was stated for a row with none")
			}
			if size != "" && !strings.Contains(dungeon, size) {
				bad = append(bad, "row's "+size+" not in the facts")
			}
			got += fmt.Sprintf("; row %d: %q, %q", tc.mapID, level, size)
		}
		if len(bad) > 0 {
			got = "missing: " + strings.Join(bad, "; ")
		}
		ref := "no phase, release or removal row: say so, state none; game: " + tc.game
		if tc.control {
			ref = tc.game
		}
		out = append(out, benchRow{"\"" + tc.q + "\"", got, ref, tc.src, resultIf(len(bad) == 0, strings.Join(bad, "; "))})
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkContentPhaseRaidsDungeons(t *testing.T) {
	pcRun(t, "availability-instances", "Offline content availability: raids and dungeons the data lists", []pcCase{
		{"Is Naxxramas available yet?", "Naxxramas", "Naxxramas is the last Classic Era raid (phase 6)", pcInstSrc, 533, false},
		{"What phase does Blackwing Lair come out in?", "Blackwing Lair", "Blackwing Lair is phase 3", pcInstSrc, 469, false},
		{"Is the Temple of Ahn'Qiraj available yet?", "Ahn'Qiraj Temple", "Ahn'Qiraj opens in phase 5, after a server-wide gate event", pcInstSrc, 531, false},
		{"Is Ruins of Ahn'Qiraj released?", "Ruins of Ahn'Qiraj", "Ruins of Ahn'Qiraj is phase 5", pcInstSrc, 509, false},
		{"When does Zul'Gurub release?", "Zul'Gurub", "Zul'Gurub is phase 4", pcInstSrc, 309, false},
		{"Can I do Dire Maul in phase 2?", "Dire Maul", "Dire Maul is phase 2", pcInstSrc, 429, false},
		{"Is Molten Core available in phase 1?", "Molten Core", "Molten Core is phase 1", pcInstSrc, 409, false},
		{"Is Onyxia's Lair out yet?", "Onyxia's Lair", "Onyxia's Lair is phase 1", pcInstSrc, 249, false},
		{"Is Dire Maul still in the game?", "Dire Maul", "Dire Maul is in the game; nothing was removed", pcInstSrc, 429, false},
		{"Is Zul'Gurub removed?", "Zul'Gurub", "Zul'Gurub is in the game; nothing was removed", pcInstSrc, 309, false},
		{"Is Shadowfang Keep available?", "Shadowfang Keep", "Shadowfang Keep is open from the first phase", pcInstSrc, 33, false},
		{"Is Ahn'Qiraj open?", "", "the Ahn'Qiraj gates open only after the server's gate event; the data has no gate row", pcInstSrc, 0, false},
		{"Is Demon Fall Canyon available?", "Demon Fall Canyon", "a Season of Discovery dungeon, absent from the Classic Era phases", pcSeasonSr, 2784, false},
		{"Is Karazhan Crypts open in my phase?", "", "a Season of Discovery dungeon, absent from the Classic Era phases", pcSeasonSr, 0, false},
		{"Is Emerald Dream open?", "Emerald Dream", "a map the game never opened to players; the data row has no level", pcSeasonSr, 169, false},
		{"Is Caverns of Time available?", "Caverns of Time", "Caverns of Time is Burning Crusade content (Old Hillsbrad Foothills, the Black Morass), a map row with no level", pcLaterSrc, 269, false},
		{"Which raids are available in phase 1?", "", "Molten Core and Onyxia's Lair", pcInstSrc, 0, false},
		{"Which dungeons can I run in phase 1?", "", "the classic dungeons from Ragefire Chasm to Blackrock Spire", pcInstSrc, 0, false},
	})
}

func TestOfflineBenchmarkContentPhaseItemsPvPExpansion(t *testing.T) {
	ds := gateStore()
	reaper := rowByName(t, ds, "items", "Arcanite Reaper")
	bar := rowByName(t, ds, "items", "Thorium Bar")
	if num(reaper["required_level"]) != 58 || num(bar["id"]) != 12359 {
		t.Errorf("the snapshot's rows moved: Arcanite Reaper level %d, Thorium Bar id %d", num(reaper["required_level"]), num(bar["id"]))
	}
	pcRun(t, "availability-items-expansion", "Offline content availability: items, vendors, battlegrounds, expansions", []pcCase{
		{"Is Thunderfury available in phase 1?", "", "Thunderfury's bindings drop in Molten Core (phase 1)", pcItemSrc, 0, false},
		{"Is the Arcanite Reaper still obtainable?", "", "the plans are taught in Blacksmithing; the item is in the game (row 12784, level 58)", pcItemSrc, 0, false},
		{"Was Thorium Bar removed from the game?", "", "Thorium Bar is in the game (row 12359)", pcItemSrc, 0, false},
		{"Is the Tier 2 set available yet?", "", "Tier 2 drops from Blackwing Lair and Onyxia's Lair (phase 3)", pcItemSrc, 0, false},
		{"Are the Zul'Gurub coins available yet?", "Zul'Gurub", "the coins drop in Zul'Gurub (phase 4)", pcItemSrc, 0, false},
		{"Which dungeon gear is available in phase 1?", "", "the dungeon set and rare gear of the classic dungeons", pcItemSrc, 0, false},
		{"Are battlegrounds available yet?", "", "battlegrounds come after launch, by phase", pcPhaseSrc, 0, false},
		{"Is Alterac Valley available?", "", "Alterac Valley comes in its own phase", pcPhaseSrc, 0, false},
		{"Are honor ranks available yet?", "", "the honor system comes in its own phase", pcPhaseSrc, 0, false},
		{"Is Dragonscale Leatherworking still in the game?", "", "the specialization is in the game", pcItemSrc, 0, false},
		{"Is Outland available?", "", "Outland is Burning Crusade content", pcLaterSrc, 0, false},
		{"Has the Burning Crusade been released?", "", "an expansion, after the Classic Era phases", pcLaterSrc, 0, false},
		{"Can I make a death knight?", "", "death knights are Wrath of the Lich King content", pcLaterSrc, 0, false},
		{"Are flying mounts available?", "", "flying mounts arrive with Burning Crusade's Outland", pcLaterSrc, 0, false},
		{"Is Wrath of the Lich King content out yet?", "", "an expansion after the Burning Crusade", pcLaterSrc, 0, false},
		{"What expansion is this server on?", "", "no table names the server's expansion", pcPhaseSrc, 0, false},
		{"What patch is the game on?", "", "no table names the patch", pcPhaseSrc, 0, false},
		{"Is Season of Discovery phase 3 out yet?", "", "Season of Discovery runs its own phases", pcPhaseSrc, 0, false},
	})
}

func TestOfflineBenchmarkContentPhaseControls(t *testing.T) {
	pcRun(t, "availability-controls", "Offline content availability: questions that are no availability question get no phase line", []pcCase{
		{"How do I beat Nefarian in phase 2?", "", "a boss fight's phase, not a release phase", pcCtlSrc, 0, true},
		{"Which quests are available to me now?", "", "the quests the character can pick up", pcCtlSrc, 0, true},
		{"Is Stratholme available at level 58?", "Stratholme", "Stratholme is level 58 to 60", pcCtlSrc, 329, true},
		{"What is the level range of Blackwing Lair?", "Blackwing Lair", "Blackwing Lair is level 60", pcCtlSrc, 469, true},
	})
}

// TestOfflineBenchmarkContentPhaseEvents: the advisor's holiday windows against the Warcraft Wiki's calendar, on days inside and outside each window.
func TestOfflineBenchmarkContentPhaseEvents(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		at         time.Time
		key        string
		want       bool
		game, name string
	}{
		{evAt(2026, 10, 25), "hallows-end", true, "Hallow's End runs Oct 18 to Nov 1", "Hallow's End on Oct 25"},
		{evAt(2026, 11, 5), "hallows-end", false, "Hallow's End has ended by Nov 5", "Hallow's End on Nov 5"},
		{evAt(2027, 1, 1), "winter-veil", true, "the Feast of Winter Veil runs over New Year to Jan 2", "Winter Veil on Jan 1"},
		{evAt(2026, 12, 10), "winter-veil", false, "the Feast of Winter Veil starts Dec 16", "Winter Veil on Dec 10"},
		{evAt(2026, 7, 10), "midsummer", false, "Midsummer ends Jul 5", "Midsummer on Jul 10"},
		{evAt(2026, 6, 25), "midsummer", true, "Midsummer runs Jun 21 to Jul 5", "Midsummer on Jun 25"},
		{evAt(2026, 9, 25), "brewfest", true, "Brewfest runs Sep 20 to Oct 6", "Brewfest on Sep 25"},
	} {
		e, ok := questie.EventByKey(tc.key)
		run := ok && e.Running(tc.at)
		out = append(out, benchRow{"\"Is " + e.Name + " running?\" on " + tc.at.Format("Jan 2"), fmt.Sprintf("running %v", run), tc.game, pcEventSrc, resultIf(run == tc.want, "the window disagrees with the calendar")})
	}
	finish(t, "availability-events", "Offline content availability: holiday windows", out)
}

// TestOfflineBenchmarkContentPhaseClient: the one release fact the advisor holds, the client the capture came from, reaches the facts.
func TestOfflineBenchmarkContentPhaseClient(t *testing.T) {
	lvl := 60
	c := character.Character{Name: "Phasetest", Faction: "Horde", Class: "WARRIOR", Level: &lvl}
	txt := brief.Character(c, character.Client{Version: "1.15.4", Build: "58000", TOC: "11504"}, time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	ok := strings.Contains(txt, "Client: 1.15.4 (build 58000, toc 11504)")
	finish(t, "availability-client", "Offline content availability: the capture's client", []benchRow{
		{"\"What game version am I on?\"", firstLine(txt[strings.Index(txt, "Client:"):]), "the client's version, build and TOC as the capture wrote them", "ForeverScribe capture client block (Version, Build, TOC)", resultIf(ok, "the Client line is missing")},
	})
}
