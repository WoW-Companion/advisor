package paths_test

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline boat and zeppelin, mage portal, battleground bracket, honor rank and quest reward benchmark: what the advisor puts in front of the model when a player asks which boat or zeppelin
// to take and which side may ride it, which cities a mage teleports or portals to and at what level, what level a battleground opens at, what a PvP rank asks for, and which quest reward a class
// should pick, beside the dataset's rows (class_spells for the mage's Teleport and Portal spells, items, ui_maps) and the game's own routes and rules (the Forever guides and the Warcraft Wiki pages
// the earlier benchmarks cite), with no network. The dataset holds no transport, battleground, honor-rank or quest-reward row (loot_sources has no quest reward row in the live build), so a case it
// cannot answer checks that the advisor says so and names nothing from memory; a boat or zeppelin is answered from the advisor's own hand-written route list, which is not game data. A row marked
// "before" gave the model nothing, or a line that contradicted the dataset, before the fix. A difference the dataset's own gap causes is marked "(data)". make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	ptxBoatSrc   = "game: Warcraft Wiki and Wowhead Classic boat and zeppelin routes (Horde: Orgrimmar, Undercity and Grom'gol; Alliance: Menethil Harbor, Auberdine, Theramore Isle, Rut'theran Village and Valaar's Berth; both: Ratchet and Booty Bay); dataset has no transport row"
	ptxPortalSrc = "dataset class_spells (mage rows named Teleport: and Portal: by city, with level; no side, reagent or trainer column); game: each side's mage learns its own capitals' spells (Forever guides' mage pages)"
	ptxBGSrc     = "dataset instances (dungeon and raid only: no battleground row), ui_maps (the three battleground maps are named); game: Warsong Gulch from level 10, Arathi Basin from 20, Alterac Valley from 51 (Forever guides' battleground pages)"
	ptxHonorSrc  = "dataset items (name, required_level, binding; no honor cost, rank or title row); game: Alliance ranks Private to Grand Marshal, Horde ranks Scout to High Warlord (Warcraft Wiki PvP ranks)"
	ptxRewardSrc = "dataset items (class_id, subclass_id, armor, required_level), loot_sources (no quest reward row: 0 in the live build); the player's own capture of the reward window; game: warriors and paladins wear mail, hunters and shamans from level 40"
	ptxQuietSrc  = "no such question: the line must not be added"
)

// ptxMix reads each table from the first snapshot that has it.
type ptxMix []store.Source

func (m ptxMix) Open(table string) (io.ReaderAt, int64, error) {
	var last error
	for _, s := range m {
		r, n, err := s.Open(table)
		if err == nil {
			return r, n, nil
		}
		last = err
	}
	return nil, 0, last
}

var (
	ptxOnce  sync.Once
	ptxCache store.DataStore
)

// ptxStore is the class spells and items of the usability snapshot, the zone maps of the world snapshot and the places snapshot's instances and quests.
func ptxStore() store.DataStore {
	ptxOnce.Do(func() {
		ptxCache = store.New(ptxMix{store.DirSource(usabDir), store.DirSource("../../testdata/world_snapshot"), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/advice_snapshot")})
	})
	return ptxCache
}

// ptxFacts is every facts line the advisor adds for the question, in the order the ask path adds them: the limit lines, the standing line, the named and rewarded quests, the place miss, the travel route, the
// spell lines, the mage portals and the boat list. The character is of the side, class and level, with the quest rewards its game showed.
func ptxFacts(q, side, class string, level int, qr map[int]character.QuestReward) string {
	ds := ptxStore()
	c := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &level, QuestRewards: qr}
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.StandingFacts(c, q), ask.NamedQuestFacts(qbStore(), q), ask.QuestRewardFacts(c, qbStore(), nil, q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q),
		ask.TravelRouteFacts(c, nil, ds, q), ask.SpellFacts(c, ds, q), ask.PortalFacts(c, ds, q), ask.TransportListFacts(q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// ptxMageLevel is the level of one of the mage's spells in class_spells, 0 when it has none.
func ptxMageLevel(t *testing.T, spell string) int {
	t.Helper()
	for _, r := range classRows(t, classID("MAGE"), 1, 60) {
		if text(r["name"]) == spell {
			return int(num(r["level"]))
		}
	}
	return 0
}

type ptxCase struct {
	q, side, class string
	level          int
	want, not      []string // markers the facts must carry, and must not
	game, src      string
	before         bool
	qr             map[int]character.QuestReward
}

// ptxRun checks each question's facts for the markers and sets the line they came from beside the dataset and game value.
func ptxRun(t *testing.T, area, title string, cases []ptxCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		if lv == 0 {
			lv = 60
		}
		facts := ptxFacts(tc.q, tc.side, tc.class, lv, tc.qr)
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
		if got == "" {
			got = firstLine(facts)
			if got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref = tc.game + "; carries: " + strings.Join(tc.want, " + ")
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ptxAround is the part of the facts around the marker, one line cut to 200 characters.
func ptxAround(facts, marker string) string {
	i := strings.Index(facts, marker)
	start := strings.LastIndex(facts[:i], "\n") + 1
	end := len(facts)
	if j := strings.Index(facts[i:], "\n"); j >= 0 {
		end = i + j
	}
	line := facts[start:end]
	if k := strings.Index(line, marker); k > 80 {
		line = "…" + line[k-60:]
	}
	if r := []rune(line); len(r) > 200 {
		line = string(r[:200]) + "…"
	}
	return line
}

const (
	ptxList   = "Transport routes (the advisor's own hand-written list"
	ptxMenAu  = "Boat from Menethil Harbor to Auberdine (and back; Alliance only)"
	ptxMenTh  = "Boat from Menethil Harbor to Theramore Isle (and back; Alliance only)"
	ptxRatBB  = "Boat from Ratchet to Booty Bay (and back; both sides)"
	ptxUcOrg  = "Zeppelin from Undercity to Orgrimmar (and back; Horde only)"
	ptxUcGrom = "Zeppelin from Undercity to Grom'gol (and back; Horde only)"
	ptxOrGrom = "Zeppelin from Orgrimmar to Grom'gol (and back; Horde only)"
)

// TestOfflineBenchmarkBoatZeppelinQuestions: a question that names a boat, zeppelin, dock or crossing but is no "how do I get to" question gets the advisor's route list with the side of each, never a port
// that is not on it; a route question keeps the planner's route.
func TestOfflineBenchmarkBoatZeppelinQuestions(t *testing.T) {
	ptxRun(t, "boat-zeppelin-questions", "Offline boats and zeppelins: which ride, which side, which port", []ptxCase{
		{q: "Where do I catch the boat to Theramore?", side: "Alliance", class: "WARRIOR", want: []string{ptxList, ptxMenTh}, game: "the Alliance boat from Menethil Harbor to Theramore Isle", src: ptxBoatSrc, before: true},
		{q: "Which dock in Menethil Harbor goes to Auberdine?", side: "Alliance", class: "WARRIOR", want: []string{ptxMenAu, "give no dock or pier position"}, game: "Menethil Harbor to Auberdine, Alliance; the data has no dock position", src: ptxBoatSrc, before: true},
		{q: "Is there a zeppelin from Thunder Bluff to Undercity?", side: "Horde", class: "WARRIOR", want: []string{ptxList, ptxUcOrg}, not: []string{"Zeppelin from Thunder Bluff", "to Thunder Bluff"}, game: "no zeppelin leaves Thunder Bluff: the Orgrimmar and Undercity ones are the Horde's", src: ptxBoatSrc, before: true},
		{q: "Can the Horde take the boat to Theramore?", side: "Horde", class: "WARRIOR", want: []string{ptxMenTh}, game: "the Theramore boat is the Alliance's", src: ptxBoatSrc, before: true},
		{q: "Which boats can the Alliance take?", side: "Alliance", class: "MAGE", want: []string{ptxMenAu, ptxMenTh, "Boat from Auberdine to Rut'theran Village (and back; Alliance only)", "Boat from Auberdine to Valaar's Berth (and back; Alliance only)", ptxRatBB}, game: "the four Alliance boats and the Ratchet boat both sides share", src: ptxBoatSrc, before: true},
		{q: "Which zeppelins does the Horde have?", side: "Horde", class: "SHAMAN", want: []string{ptxUcOrg, ptxUcGrom, ptxOrGrom}, game: "Orgrimmar, Undercity and Grom'gol", src: ptxBoatSrc, before: true},
		{q: "Where does the zeppelin from Undercity land?", side: "Horde", class: "ROGUE", want: []string{ptxUcOrg, ptxUcGrom}, game: "Orgrimmar and Grom'gol", src: ptxBoatSrc, before: true},
		{q: "How does the Alliance cross to Kalimdor?", side: "Alliance", class: "PRIEST", want: []string{ptxMenAu}, game: "the boat from Menethil Harbor to Auberdine", src: ptxBoatSrc, before: true},
		{q: "Which boat goes to Booty Bay?", side: "Horde", class: "HUNTER", want: []string{ptxRatBB}, game: "the Ratchet boat, either side", src: ptxBoatSrc, before: true},
		{q: "Can the Alliance ride the Orgrimmar zeppelin?", side: "Alliance", class: "PALADIN", want: []string{ptxOrGrom}, game: "the zeppelins are the Horde's", src: ptxBoatSrc, before: true},
		{q: "Does the Alliance have a boat to Azuremyst Isle?", side: "Alliance", class: "DRUID", want: []string{"Boat from Auberdine to Valaar's Berth (and back; Alliance only)"}, game: "Auberdine to Valaar's Berth", src: ptxBoatSrc, before: true},
		{q: "Where is the Dark Portal?", side: "Horde", class: "WARLOCK", want: []string{"Dark Portal: the Dark Portal in the Blasted Lands leads to Outland"}, game: "the Blasted Lands, and back through Hellfire Peninsula", src: ptxBoatSrc, before: true},
		{q: "How do I get from Undercity to Stranglethorn Vale by zeppelin?", side: "Horde", class: "ROGUE", want: []string{"Travel route"}, not: []string{ptxList}, game: "a route question keeps the planner's route", src: ptxBoatSrc},
		{q: "Where do I find the Boatswain?", side: "Alliance", class: "ROGUE", not: []string{ptxList}, game: "an NPC's name is no boat question", src: ptxQuietSrc},
	})
}

// TestOfflineBenchmarkMagePortals: the mage's Teleport and Portal spells by city, with their levels from class_spells and the side of each city, for a mage and for the other classes.
func TestOfflineBenchmarkMagePortals(t *testing.T) {
	tel := func(city string) string {
		var s []string
		if l := ptxMageLevel(t, "Teleport: "+city); l > 0 {
			s = append(s, fmt.Sprintf("Teleport level %d", l))
		}
		if l := ptxMageLevel(t, "Portal: "+city); l > 0 {
			s = append(s, fmt.Sprintf("Portal level %d", l))
		}
		return city + ": " + strings.Join(s, ", ")
	}
	ptxRun(t, "mage-portals", "Offline mage teleports and portals: the cities, their levels and sides", []ptxCase{
		{q: "Which cities can an Alliance mage teleport to?", side: "Alliance", class: "MAGE", want: []string{tel("Stormwind") + " (Alliance city)", tel("Ironforge") + " (Alliance city)", tel("Darnassus") + " (Alliance city)"}, game: "Stormwind, Ironforge and Darnassus", src: ptxPortalSrc, before: true},
		{q: "Which teleport spells does a level 25 mage have?", side: "Horde", class: "MAGE", level: 25, want: []string{tel("Orgrimmar") + " (Horde city)", tel("Undercity") + " (Horde city)"}, game: "the Teleport spells at level 20", src: ptxPortalSrc, before: true},
		{q: "Can a mage teleport to Dalaran?", side: "Alliance", class: "MAGE", want: []string{tel("Dalaran") + " (no side in the advisor's list)"}, game: "the data lists a Teleport: Dalaran row for the mage", src: ptxPortalSrc, before: true},
		{q: "Does a mage get a teleport to Shattrath?", side: "Alliance", class: "MAGE", want: []string{"Mage teleports and portals", "Say so when a destination asked about has no row above"}, not: []string{"Shattrath:"}, game: "no Shattrath row in class_spells: say so", src: ptxPortalSrc, before: true},
		{q: "What level is Portal: Darnassus?", side: "Alliance", class: "MAGE", want: []string{tel("Darnassus")}, not: []string{"no mage portal or teleport destination"}, game: "the Portal: Darnassus row", src: ptxPortalSrc, before: true},
		{q: "Can a Horde mage learn Teleport: Stormwind?", side: "Horde", class: "MAGE", want: []string{tel("Stormwind") + " (Alliance city)", "This character is Horde"}, game: "Stormwind's spells are an Alliance mage's", src: ptxPortalSrc, before: true},
		{q: "What portals does a mage have?", side: "Horde", class: "MAGE", want: []string{tel("Orgrimmar"), tel("Thunder Bluff")}, not: []string{"no mage portal or teleport destination"}, game: "one Portal spell for each capital", src: ptxPortalSrc, before: true},
		{q: "Can I take a mage portal from Orgrimmar to Undercity?", side: "Horde", class: "MAGE", want: []string{tel("Undercity") + " (Horde city)"}, game: "the mage's Portal: Undercity", src: ptxPortalSrc, before: true},
		{q: "Where do I learn the portal spells?", side: "Alliance", class: "MAGE", want: []string{"says nothing of which side may learn it, its reagent, cost, cooldown or trainer"}, game: "the data names no trainer", src: ptxPortalSrc, before: true},
		{q: "Who can create a portal to Stormwind for my party?", side: "Alliance", class: "WARRIOR", want: []string{tel("Stormwind") + " (Alliance city)"}, game: "an Alliance mage, from level 40", src: ptxPortalSrc, before: true},
		{q: "At what level does a mage learn Teleport: Thunder Bluff?", side: "Horde", class: "MAGE", want: []string{"Teleport: Thunder Bluff (mage): level " + fmt.Sprint(ptxMageLevel(t, "Teleport: Thunder Bluff"))}, game: "class_spells: level 30", src: ptxPortalSrc},
		{q: "What level do I get Portal: Orgrimmar?", side: "Horde", class: "MAGE", want: []string{"Portal: Orgrimmar (mage): level " + fmt.Sprint(ptxMageLevel(t, "Portal: Orgrimmar"))}, game: "class_spells: level 40", src: ptxPortalSrc},
		{q: "What level is Teleport: Moonglade?", side: "Alliance", class: "DRUID", want: []string{"Teleport: Moonglade (druid): level 10"}, not: []string{"Mage teleports and portals"}, game: "a druid spell: no mage line", src: ptxPortalSrc},
		{q: "What does Portal of Summoning need?", side: "Horde", class: "WARLOCK", not: []string{"Mage teleports and portals"}, game: "a warlock ritual: no mage line", src: ptxQuietSrc},
		{q: "What is the best mage spec for leveling?", side: "Horde", class: "MAGE", not: []string{"Mage teleports and portals"}, game: "no teleport word: no mage line", src: ptxQuietSrc},
	})
}

// TestOfflineBenchmarkBattlegroundBrackets: a battleground's entry level, bracket, team size or battlemaster: the data holds none, the advisor says so, and the battleground's own map is no unknown place.
func TestOfflineBenchmarkBattlegroundBrackets(t *testing.T) {
	bg := "Battlegrounds: the game data holds no battleground row"
	ptxRun(t, "battleground-brackets", "Offline battlegrounds: entry level and bracket", []ptxCase{
		{q: "Can a level 19 join Warsong Gulch?", side: "Horde", class: "MAGE", want: []string{bg, "give no level or bracket from memory"}, not: []string{"Not in the data"}, game: "Warsong Gulch opens at level 10 (data: none)", src: ptxBGSrc},
		{q: "What level bracket is Arathi Basin?", side: "Alliance", class: "ROGUE", want: []string{bg}, not: []string{"Not in the data"}, game: "Arathi Basin opens at level 20 (data: none)", src: ptxBGSrc},
		{q: "At what level do I unlock Alterac Valley?", side: "Horde", class: "WARRIOR", want: []string{bg}, not: []string{"Not in the data"}, game: "Alterac Valley opens at level 51 (data: none)", src: ptxBGSrc},
		{q: "Where is the Warsong Gulch battlemaster?", side: "Horde", class: "HUNTER", want: []string{bg}, not: []string{"Not in the data"}, game: "ui_maps names Warsong Gulch: it is no place the data lacks", src: ptxBGSrc},
		{q: "How many players are on a team in Arathi Basin?", side: "Alliance", class: "PRIEST", want: []string{bg}, not: []string{"Not in the data"}, game: "15 a side (data: none)", src: ptxBGSrc},
		{q: "Which battleground is best at level 35?", side: "Alliance", class: "PALADIN", want: []string{bg}, game: "Warsong Gulch and Arathi Basin (data: none)", src: ptxBGSrc},
	})
}

// TestOfflineBenchmarkHonorRanks: a PvP rank, a rank's reward or the insignia named without the word "honor" gets the line that the data holds no rank or requirement.
func TestOfflineBenchmarkHonorRanks(t *testing.T) {
	h := "Honor and PvP ranks: the game data holds no honor points, rank, rank requirement or title"
	ptxRun(t, "honor-ranks", "Offline honor ranks: rank questions put without the word honor", []ptxCase{
		{q: "What rank do I need to buy the Insignia?", side: "Horde", class: "WARRIOR", want: []string{h, "give no honor cost, rank number or title from memory"}, game: "the Insignia of the Horde is sold to rank 3 (data: none)", src: ptxHonorSrc, before: true},
		{q: "Which items need rank 7 PvP?", side: "Alliance", class: "MAGE", want: []string{h}, game: "the rank 7 pieces, such as the Knight-Lieutenant's gear (data: none)", src: ptxHonorSrc, before: true},
		{q: "What rank is Sergeant Major?", side: "Alliance", class: "WARRIOR", want: []string{h}, game: "Alliance rank 4 (data: none)", src: ptxHonorSrc, before: true},
		{q: "How do I get the first rank in PvP?", side: "Horde", class: "ROGUE", want: []string{h}, game: "Scout at rank 1 (data: none)", src: ptxHonorSrc, before: true},
		{q: "Which sergeant title do I get at rank 5?", side: "Horde", class: "PRIEST", want: []string{h}, game: "Senior Sergeant at rank 5 (data: none)", src: ptxHonorSrc, before: true},
		{q: "What honor rank is Knight-Lieutenant?", side: "Alliance", class: "PALADIN", want: []string{h}, game: "Alliance rank 7 (data: none)", src: ptxHonorSrc},
		{q: "How many honor points do I need for rank 10?", side: "Horde", class: "WARRIOR", want: []string{h}, game: "rank points by weekly honor (data: none)", src: ptxHonorSrc},
		{q: "What PvP rank do I need for Knight-Captain's Plate Wristguards?", side: "Alliance", class: "WARRIOR", want: []string{h}, game: "rank 5 piece, level 55 in the dataset (rank: none)", src: ptxHonorSrc},
		{q: "Where do I find Corporal Keeshan?", side: "Alliance", class: "WARRIOR", not: []string{h}, game: "an NPC's name is no rank question", src: ptxQuietSrc},
		{q: "What rank of Frostbolt do I get at level 20?", side: "Alliance", class: "MAGE", level: 20, not: []string{h}, game: "a spell rank is no PvP rank", src: ptxQuietSrc},
		{q: "Which Sergeant Slate quest is in Redridge?", side: "Alliance", class: "ROGUE", not: []string{h}, game: "an NPC's name is no rank question", src: ptxQuietSrc},
	})
}

// TestOfflineBenchmarkQuestRewardPickByClass: which of a quest's rewards a class should pick, from the choices the player's own game showed, scored by what the class can wear; and a quest the game never showed.
func TestOfflineBenchmarkQuestRewardPickByClass(t *testing.T) {
	// Betrayal from Within (quest 879): a choice of three mail chest pieces; the dataset's armor is 162, 108 and 204, the last the best.
	qr := map[int]character.QuestReward{879: {Choices: []character.RewardItem{{ID: iBreastplate, Count: 1}, {ID: iVest, Count: 1}, {ID: iBarbaric, Count: 1}}}}
	const best = "Barbaric Iron Breastplate (upgrade for the chest"
	const none = "Barbaric Iron Breastplate (no upgrade)"
	q := "Which reward should I pick for Betrayal from Within?"
	var cases []ptxCase
	for _, tc := range []struct {
		class string
		level int
		mail  bool
		note  string
	}{
		{"WARRIOR", 30, true, "warriors wear mail"}, {"PALADIN", 30, true, "paladins wear mail"}, {"HUNTER", 30, false, "hunters wear leather until level 40"},
		{"HUNTER", 45, true, "hunters wear mail from level 40"}, {"SHAMAN", 45, true, "shamans wear mail from level 40"}, {"SHAMAN", 30, false, "shamans wear leather until level 40"},
		{"ROGUE", 30, false, "rogues wear leather"}, {"DRUID", 30, false, "druids wear leather"}, {"MAGE", 30, false, "mages wear cloth"}, {"PRIEST", 30, false, "priests wear cloth"}, {"WARLOCK", 30, false, "warlocks wear cloth"},
	} {
		c := ptxCase{q: q, side: "Horde", class: tc.class, level: tc.level, qr: qr, src: ptxRewardSrc}
		if tc.mail {
			c.want, c.not = []string{"Betrayal from Within: choose one of: ", best}, []string{none}
			c.game = fmt.Sprintf("a level %d %s: %s, so the highest-armor mail piece (armor 204) is the pick", tc.level, strings.ToLower(tc.class), tc.note)
		} else {
			c.want, c.not = []string{"Betrayal from Within: choose one of: ", none}, []string{"(upgrade"}
			c.game = fmt.Sprintf("a level %d %s: %s, so none of the three is an upgrade", tc.level, strings.ToLower(tc.class), tc.note)
		}
		cases = append(cases, c)
	}
	cases = append(cases,
		ptxCase{q: "What are the quest reward choices for Betrayal from Within?", side: "Horde", class: "WARRIOR", want: []string{"the game data has no quest rewards for these lines", "Say so plainly"}, game: "data finding: loot_sources holds no quest reward row; nothing captured", src: ptxRewardSrc},
		ptxCase{q: "Which reward should I choose for The Missing Shipment?", side: "Horde", class: "MAGE", want: []string{rewardsNotSeenText}, game: "the reward window of the quest was never opened: say so, guess none", src: ptxRewardSrc,
			qr: map[int]character.QuestReward{890: {}}},
	)
	ptxRun(t, "quest-reward-choice", "Offline quest reward choices: the pick for the player's class", cases)
}

// rewardsNotSeenText is what the advisor says of a quest whose reward window the player never opened.
const rewardsNotSeenText = "rewards not seen yet"
