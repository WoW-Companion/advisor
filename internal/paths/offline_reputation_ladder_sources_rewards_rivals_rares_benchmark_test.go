package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline reputation, faction reward, rival faction, rare spawn and elite quest recheck: what the advisor puts in front of the model when a player asks how many points a standing holds, which mobs, quests
// and turn-ins raise a faction, what a standing buys or opens, which factions work against each other or are closed to a side, where a rare spawn stands and which quests are elite or need a group, beside the
// dataset's rows and the game's own rules and the Forever guides they come from (no browser was used). The dataset holds no faction, no reputation points, no standing an item or a vendor asks for and no link
// between factions (docs/schema.md lists no such table), and no creature's rank (npcs.classification is 0 or empty on every row of the published rows, so no rare or elite is marked and no zone is held); it holds
// a quest's level and a players' tag ("group" or "dungeon") on some quests (quests_observed). So a question the data cannot answer must carry the line that says so and let the model read a guide page, a ladder
// question must carry the game's thresholds the advisor counts with (checked here against the points written out apart from the advisor's own table), and a quest the data tags must come back from the quest tool
// with the tag and level of its row. A difference the dataset's own gap causes is marked "(data)". A row marked "before" gave the model no ladder, no line or no guide lookup before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rbsLadderSrc = "game reputation thresholds (Warcraft Wiki, Reputation: Hated -42000, Hostile -6000, Unfriendly -3000, Neutral 0, Friendly 3000, Honored 9000, Revered 21000, Exalted 42000, full at 43000); dataset: no faction or standing table"
	rbsGainSrc   = "dataset: no faction, no points per kill, quest or turn-in and no grind route (items, quests_observed, loot_sources carry no reputation); game: the Forever reputation guides and each faction's Warcraft Wiki page"
	rbsRewardSrc = "dataset: no standing an item, vendor or recipe asks for (vendor_sources hold an npc, an item and a price); game: the Forever reputation guides and each faction's quartermaster"
	rbsRivalSrc  = "dataset: no faction, no link between factions and no side rule for a faction; game: the Forever reputation guides and Warcraft Wiki (Reputation, each faction's page)"
	rbsRareSrc   = "dataset npcs (classification 0 or null on every row, no spawn or respawn column, zone_name null on most rows); game: Warcraft Wiki and the Forever guides name each rare and its zone"
	rbsEliteSrc  = "dataset quests_observed (level, tag \"group\" or \"dungeon\" on some quests, suggested_group empty); game: Wowhead Classic quest pages and the Forever leveling guides"

	rbsRepMark    = "Reputation: the game data holds no faction reputation"
	rbsLadderMark = "Reputation standings (the game's thresholds"
	rbsRivalWords = "no rivalry between factions"
	rbsRareMark   = "Rare spawns and named elites: the game data marks no creature as a rare"
	rbsEliteMark  = "Elite and group quests: the game data holds no elite flag"
)

// rbsFloors are the points each standing starts at, as the game publishes them and written out here apart from the advisor's own table; Exalted's bar is full at 43000.
var rbsStandings = []struct {
	name  string
	floor int
}{{"Hated", -42000}, {"Hostile", -6000}, {"Unfriendly", -3000}, {"Neutral", 0}, {"Friendly", 3000}, {"Honored", 9000}, {"Revered", 21000}, {"Exalted", 42000}}

const rbsCap = 43000

func rbsIndex(name string) int {
	for i, s := range rbsStandings {
		if s.name == name {
			return i
		}
	}
	return -1
}

// rbsSpan is the points a standing holds: the next standing's start less its own, or the cap less Exalted's start.
func rbsSpan(i int) int {
	if i == len(rbsStandings)-1 {
		return rbsCap - rbsStandings[i].floor
	}
	return rbsStandings[i+1].floor - rbsStandings[i].floor
}

// rbsFacts is every facts line the advisor adds for a reputation question, in the order the ask path adds them, for a level 45 warrior of the side with no reputation captured. The creature, named-quest and quest-reward
// lines (a name scan of the npcs and quests tables each) are added only for the questions that name a creature, a quest or a quest's reward: full.
func rbsFacts(q, side string, full bool) string {
	level := 45
	c := character.Character{Name: "Benchtest", Faction: side, Class: "WARRIOR", Level: &level}
	lines := []string{ask.LimitFacts(q), ask.StandingFacts(c, q)}
	if full {
		ds := qbStore()
		lines = append(lines, ask.CreatureFacts(ds, q), ask.NamedQuestFacts(ds, q), ask.QuestRewardFacts(c, ds, nil, q))
	}
	var parts []string
	for _, f := range append(lines, ask.GuideGapFacts(q)) {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// rbsHas is "" when the facts hold every marker and none of the not words, else the first failing one.
func rbsHas(facts string, want, not []string) string {
	if facts == "" {
		return "no facts for the question"
	}
	for _, w := range want {
		if !strings.Contains(facts, w) {
			return "facts lack " + w
		}
	}
	for _, w := range not {
		if strings.Contains(facts, w) {
			return "facts hold " + w
		}
	}
	return ""
}

// rbsCase is one question with the character's side: the markers its facts must carry, the guide page it may read (1 yes, -1 no, 0 not checked) and the game's value.
type rbsCase struct {
	q, side   string
	want, not []string
	guide     int
	ref, src  string
	before    bool
	full      bool // the creature, named-quest and quest-reward lines are wanted
}

// rbsRun checks every case and writes the table.
func rbsRun(t *testing.T, area, title string, cases []rbsCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := rbsFacts(c.q, c.side, c.full)
		bad := rbsHas(facts, c.want, c.not)
		if g := ask.GuideLookup(c.q); bad == "" && c.guide == 1 && !g {
			bad = "no guide page may be read"
		} else if bad == "" && c.guide == -1 && g {
			bad = "a guide page may be read for a question the facts answer"
		}
		row := prRow(c.q, ckGot(facts, c.want), c.ref, c.src, c.before, bad)
		out = append(out, row)
	}
	finish(t, area, title, out)
}

// ---- the ladder ----

// rbsLadderCase is a question of the points between two standings: the facts must carry the ladder, each standing's own points in the range and the start of both ends, so the total is the game's.
type rbsLadderCase struct {
	q, from, to string
	before      bool
}

// TestOfflineBenchmarkStandingPointsLadder: how many points each standing holds and where it starts is the game's table, which the advisor carries as one line for a ladder question.
func TestOfflineBenchmarkStandingPointsLadder(t *testing.T) {
	cases := []rbsLadderCase{
		{q: "How much reputation do I need to go from Neutral to Friendly?", from: "Neutral", to: "Friendly"},
		{q: "How many reputation points from Friendly to Honored?", from: "Friendly", to: "Honored"},
		{q: "How much rep from Honored to Revered?", from: "Honored", to: "Revered"},
		{q: "How much reputation from Revered to Exalted?", from: "Revered", to: "Exalted"},
		{q: "How much reputation is it from Neutral all the way to Exalted?", from: "Neutral", to: "Exalted"},
		{q: "How much rep to go from Unfriendly to Neutral?", from: "Unfriendly", to: "Neutral"},
		{q: "How much rep do I need to get from Hated to Neutral?", from: "Hated", to: "Neutral"},
		{q: "How many points do I need for Honored?", from: "Neutral", to: "Honored"},
		{q: "How many points is the whole bar of Honored?", from: "Honored", to: "Revered"},
		{q: "What standing comes after Revered?", from: "Revered", to: "Exalted"},
		{q: "What is the highest reputation standing?", from: "Revered", to: "Exalted"},
		{q: "What is the order of reputation standings?", from: "Hated", to: "Exalted", before: true},
		{q: "Is Exalted 43000 points?", from: "Exalted", to: "Exalted", before: true},
	}
	var out []benchRow
	for _, c := range cases {
		facts := rbsFacts(c.q, "Alliance", false)
		i, j := rbsIndex(c.from), rbsIndex(c.to)
		total := 0
		for k := i; k < j; k++ {
			total += rbsSpan(k)
		}
		if i == j { // a single standing: its own span and the cap
			total = rbsSpan(i)
		}
		bad := rbsHas(facts, []string{rbsLadderMark, fmt.Sprintf("%s %d", c.from, rbsStandings[i].floor), fmt.Sprintf("%s %d", c.to, rbsStandings[j].floor)}, nil)
		for k := i; bad == "" && k < max(j, i+1); k++ {
			bad = rbsHas(facts, []string{fmt.Sprintf("%s %d", rbsStandings[k].name, rbsSpan(k))}, nil)
		}
		if bad == "" && i == j && !strings.Contains(facts, fmt.Sprintf("full at %d", rbsCap)) {
			bad = "the cap is not given"
		}
		ref := fmt.Sprintf("%d points from the start of %s to the start of %s", total, c.from, c.to)
		if i == j {
			ref = fmt.Sprintf("Exalted holds %d points of the %d bar", total, rbsCap)
		}
		out = append(out, prRow(c.q, ckGot(facts, []string{rbsLadderMark}), ref, rbsLadderSrc, c.before, bad))
	}
	finish(t, "advice-reputation-ladder", "Offline reputation ladder: points per standing", out)
}

// ---- the sources of a reputation ----

// rbsGainSources are the cases of the two tests below (A and B, two halves so each stays under the CPU cap): which mobs, quests and turn-ins raise a faction is no row of the dataset; the facts say so, name none, and a guide page may be read.
func rbsGainCases() []rbsCase {
	g := func(q, side, ref string, before bool) rbsCase {
		return rbsCase{q: q, side: side, want: []string{rbsRepMark}, guide: 1, ref: ref, src: rbsGainSrc, before: before}
	}
	return []rbsCase{
		g("What is the fastest way to get Exalted with Argent Dawn?", "Alliance", "kill Scourge in the Plaguelands, Stratholme and Scholomance and turn in Scourgestones and Valor tokens", false),
		g("How do I get Honored with Timbermaw Hold fast?", "Horde", "kill the furbolgs of Felwood and Winterspring and turn in Deadwood Headdress Feathers and Winterfall Spirit Beads", false),
		g("How do I grind Thorium Brotherhood reputation?", "Alliance", "Lokhtos Darkbargainer's turn-ins of Fiery Cores, Lava Cores and Blood of the Mountain and kills in Blackrock Depths", false),
		g("What is the best way to raise Cenarion Circle reputation?", "Horde", "Silithus quests and kills, the Twilight Hammer cultists and the Ahn'Qiraj ruins and temple", false),
		g("How do I gain Hydraxian Waterlords reputation?", "Alliance", "kills inside Molten Core and the Aqual Quintessence turn-in", false),
		g("How do I earn Zandalar Tribe reputation quickly?", "Horde", "Zul'Gurub kills and turn-ins of coins and bijous to the Zandalar Tribe", false),
		g("How do I raise Bloodsail Buccaneers reputation?", "Alliance", "kill Booty Bay, Ratchet, Gadgetzan and Everlook goblins", false),
		g("How do I farm rep with Argent Dawn?", "Horde", "the same Plaguelands, Stratholme and Scholomance kills and turn-ins as the fastest route", false),
		g("What do I turn in to Thorium Brotherhood?", "Alliance", "Fiery Cores, Lava Cores and Blood of the Mountain to Lokhtos", true),
		g("What is the cheapest way to get rep with a faction?", "Alliance", "no faction named: the guides list the dungeon runs, turn-ins and quests of each faction", true),
		g("How do I get Stormwind reputation as a human?", "Alliance", "the city's own quests and turn-ins, set out in the Forever faction guide", false),
		g("How do I raise Frostwolf Clan reputation?", "Horde", "win and fight in Alterac Valley and turn in Armor Scraps", false),
		g("How do I earn Stormpike Guard reputation?", "Alliance", "win and fight in Alterac Valley and turn in Armor Scraps", false),
		{q: "Which quests give Thorium Brotherhood reputation?", side: "Alliance", want: []string{rbsRepMark, "Quest rewards:"}, full: true, guide: 1, ref: "the Lokhtos turn-in quests; the dataset holds no quest's reputation", src: rbsGainSrc},
	}
}

func TestOfflineBenchmarkStandingGainSourcesA(t *testing.T) {
	rbsRun(t, "advice-reputation-sources-a", "Offline reputation sources: kills, quests and turn-ins (first half)", rbsGainCases()[:7])
}

func TestOfflineBenchmarkStandingGainSourcesB(t *testing.T) {
	rbsRun(t, "advice-reputation-sources-b", "Offline reputation sources: kills, quests and turn-ins (second half)", rbsGainCases()[7:])
}

// ---- what a standing buys ----

// rbsFactionRewards are the cases of the two tests below (A and B, two halves so each stays under the CPU cap): which item a faction's quartermaster sells at a standing, and which standing a mount or a plan asks for, is no dataset row; the facts say so and name no standing.
func rbsRewardCases() []rbsCase {
	r := func(q, side, ref string, before bool) rbsCase {
		return rbsCase{q: q, side: side, want: []string{rbsRepMark}, guide: 1, ref: ref, src: rbsRewardSrc, before: before}
	}
	return []rbsCase{
		r("What does the Timbermaw Hold quartermaster sell at Revered?", "Horde", "the quartermaster's goods are listed by standing in the Forever faction guide", false),
		r("What rewards does Argent Dawn give at Exalted?", "Alliance", "Argent Dawn's Exalted rewards are listed in the Forever faction guide", false),
		r("What do Cenarion Circle vendors sell at Friendly?", "Horde", "the Cenarion Circle vendors' goods by standing, in the Forever faction guide", false),
		r("What do I get from Zandalar Tribe at Exalted?", "Horde", "the Zandalar Tribe's rewards by standing, in the Forever faction guide", false),
		r("What standing do I need for the Stormpike Battle Charger?", "Alliance", "Exalted with the Stormpike Guard", false),
		r("Do I need reputation for the Frostwolf Howler?", "Horde", "yes: Exalted with the Frostwolf Clan", false),
		r("What reputation does Wintersaber Trainers need for the mount?", "Alliance", "Exalted with the Wintersaber Trainers", false),
		r("What standing do I need to buy Thorium Brotherhood plans?", "Alliance", "Lokhtos sells each plan at its own standing, named in the Forever faction guide", false),
		r("What does Honored with Stormwind get me?", "Alliance", "the city quartermaster and the racial mount's standing, per the Forever faction guide", true),
		r("What does Exalted with Orgrimmar unlock?", "Horde", "the city quartermaster's goods at Exalted, per the Forever faction guide", false),
		r("What does Revered with the Thorium Brotherhood unlock?", "Alliance", "Lokhtos's Revered plans, per the Forever faction guide", false),
		r("What can I buy from the Argent Dawn quartermaster at Honored?", "Alliance", "the quartermaster's Honored goods, per the Forever faction guide", false),
	}
}

func TestOfflineBenchmarkStandingFactionRewardsA(t *testing.T) {
	rbsRun(t, "advice-reputation-rewards-a", "Offline faction rewards by standing (first half)", rbsRewardCases()[:6])
}

func TestOfflineBenchmarkStandingFactionRewardsB(t *testing.T) {
	rbsRun(t, "advice-reputation-rewards-b", "Offline faction rewards by standing (second half)", rbsRewardCases()[6:])
}

// ---- rival and closed factions ----

// rbsRivalFactions are the cases of the two tests below (A and B, two halves so each stays under the CPU cap): which factions work against each other, what lowers a reputation and which side may earn a faction is no dataset row; the facts say so and a guide page may be read.
func rbsRivalCases() []rbsCase {
	v := func(q, side, ref string) rbsCase {
		return rbsCase{q: q, side: side, want: []string{rbsRepMark, rbsRivalWords}, guide: 1, ref: ref, src: rbsRivalSrc, before: true}
	}
	return []rbsCase{
		v("Does killing Booty Bay guards lower my Steamwheedle Cartel reputation?", "Alliance", "yes: killing Booty Bay goblins lowers the Cartel towns' reputation and raises Bloodsail Buccaneers'"),
		v("Does Bloodsail Buccaneers reputation hurt Booty Bay standing?", "Horde", "yes: Bloodsail and the Booty Bay, Ratchet, Gadgetzan and Everlook towns work against each other"),
		v("If I help the Bloodsail Buccaneers will Booty Bay guards attack me?", "Alliance", "yes, once the towns' standing falls to Hostile or Hated"),
		v("Does gaining Gelkis Clan reputation lower Magram Clan reputation?", "Horde", "yes: the Gelkis and Magram clans of Desolace are rivals"),
		v("Can I be Exalted with both Stormpike Guard and Frostwolf Clan?", "Alliance", "no: Stormpike is Alliance and Frostwolf is Horde, and a character earns one"),
		v("Can an Alliance player earn Frostwolf Clan reputation?", "Alliance", "no: Frostwolf Clan is the Horde's Alterac Valley faction"),
		v("Do Horde players get Stormpike Guard rep?", "Horde", "no: Stormpike Guard is the Alliance's Alterac Valley faction"),
		v("Can a Horde player become Friendly with Stormwind?", "Horde", "no: Stormwind is an Alliance city faction"),
		v("Does Argent Dawn reputation work for the Horde?", "Horde", "yes: Argent Dawn takes both sides"),
		v("Can I earn rep with both Cenarion Circle and Thorium Brotherhood?", "Alliance", "yes: the two do not work against each other"),
		v("Can an orc gain Darnassus reputation?", "Horde", "no: Darnassus is a night elf, Alliance faction"),
		v("What happens to my Thunder Bluff reputation if I kill Thunder Bluff guards?", "Horde", "killing a faction's guards lowers that faction's reputation"),
		v("What happens at Hated reputation?", "Alliance", "the faction's guards attack on sight and its vendors will not trade"),
		v("Can I still enter Stormwind with Hated rep?", "Alliance", "the city's guards attack a Hated player on sight"),
	}
}

func TestOfflineBenchmarkStandingRivalFactionsA(t *testing.T) {
	rbsRun(t, "advice-reputation-rivals-a", "Offline rival and closed factions (first half)", rbsRivalCases()[:7])
}

func TestOfflineBenchmarkStandingRivalFactionsB(t *testing.T) {
	rbsRun(t, "advice-reputation-rivals-b", "Offline rival and closed factions (second half)", rbsRivalCases()[7:])
}

// ---- rare spawns ----

// TestOfflineBenchmarkStandingRareSpawns: the dataset marks no creature a rare or an elite and places almost none, so the rare line says so and a guide page may be read; a creature the dataset knows keeps its own row's level and zone and no rank.
func TestOfflineBenchmarkStandingRareSpawns(t *testing.T) {
	r := func(q, ref string) rbsCase {
		return rbsCase{q: q, side: "Alliance", want: []string{rbsRareMark}, guide: 1, ref: ref, src: rbsRareSrc}
	}
	cases := []rbsCase{
		r("Where does the rare Gruff Swiftbite spawn?", "Gruff Swiftbite is a rare in Elwynn Forest"),
		r("Is Mor'Ladim a rare elite in Duskwood?", "Mor'Ladim is a rare elite of Duskwood"),
		r("Where can I find rare spawns in Duskwood?", "the Duskwood rares are listed by name and spot in the Forever guides"),
		r("Do I need a group for the rare elite in Westfall?", "a rare elite needs a group; a plain rare does not"),
		r("How long until a rare respawns?", "a rare's respawn time varies by creature, from a few minutes to hours"),
		r("Which rares can I solo at level 25?", "plain rares near level 25 can be soloed; rare elites need a group"),
		r("Where can I hunt rare elites for loot at level 38?", "the rare elites of the level 35 to 40 zones are listed in the guides"),
		r("Can I tame a rare spawn?", "a hunter can tame a rare beast; an elite cannot be tamed"),
	}
	rbsRun(t, "advice-rare-spawns", "Offline rare spawn questions", cases)

	// The dataset's own rows: a creature the dataset names keeps its level and no rank, and none of the rows says rare or elite.
	ds := qbStore()
	var out []benchRow
	facts := ask.CreatureFacts(ds, "Is Mechanical Squirrel a rare?")
	bad := rbsHas(facts, []string{"Mechanical Squirrel", "rank (rare or elite) not held", "level 1"}, []string{"is a rare", "is an elite"})
	out = append(out, prRow("Is Mechanical Squirrel a rare?", ckGot(facts, []string{"Mechanical Squirrel"}), "npcs row 2671: level 1, no rank in the row", rbsRareSrc, false, bad))
	ranked, rows := 0, 0
	if r, err := ds.Filter("npcs", store.Range{Column: "classification", Min: int64(0), Max: int64(127)}); err == nil {
		rows = len(r)
		for _, v := range r {
			if n := num(v["classification"]); n >= 1 {
				ranked++
			}
		}
	}
	row := benchRow{"npcs rows that mark a rare, a rare elite, an elite or a boss", fmt.Sprintf("%d of %d rows with a classification", ranked, rows), "the schema lists classification 1 elite, 2 rare elite, 3 boss, 4 rare; the game has hundreds of rares", rbsRareSrc,
		resultIf(ranked > 0, "no row is marked")}
	if ranked == 0 {
		row.result = "differ (data): classification is 0 or null on every row, so no creature is a rare or an elite"
	}
	out = append(out, row)
	finish(t, "advice-rare-spawn-rows", "Offline rare spawn rows of the dataset", out)
}

// ---- elite and group quests ----

// rbsEliteQuests are real quests of quests_observed that players tagged, with the tag and level their rows hold.
var rbsEliteQuests = []struct {
	id    int64
	title string
}{{314, "Protecting the Herd"}, {19, "Tharil'zun"}, {628, "Excelsior"}, {193, "Panther Mastery"}, {474, "Defeat Nek'rosh"}, {547, "Humbert's Sword"}, {1014, "Arugal Must Die"}, {115, "Shadow Magic"}}

// TestOfflineBenchmarkEliteQuests: whether a quest is a group quest and its level are the dataset's tag and level for the quest, which the quest tool returns; the facts say the data holds no elite flag or group size.
func TestOfflineBenchmarkStandingEliteQuestRows(t *testing.T) {
	ds := qbStore()
	var out []benchRow
	for _, e := range rbsEliteQuests {
		row := qbQuest(t, e.id)
		tag, _ := row["tag"].(string)
		level := num(row["level"])
		f := quests.FactsOf(ds, nil, e.id)
		want := "a group quest"
		if tag == "dungeon" {
			want = "a dungeon quest"
		}
		bad := ""
		switch {
		case f == nil:
			bad = "the quest tool does not know the quest"
		case f.Tag != tag:
			bad = fmt.Sprintf("tag %q, the row holds %q", f.Tag, tag)
		case int64(f.Level) != level:
			bad = fmt.Sprintf("level %d, the row holds %d", f.Level, level)
		case f.GroupWords() != want:
			bad = fmt.Sprintf("says %q, not %q", f.GroupWords(), want)
		}
		got := ""
		if f != nil {
			got = fmt.Sprintf("%s: level %d, tag %s, %s", e.title, f.Level, f.Tag, f.GroupWords())
		}
		out = append(out, prRow("quest tool: "+e.title, got, fmt.Sprintf("quests_observed row %d: level %d, tag %s", e.id, level, tag), rbsEliteSrc, false, bad))
	}
	finish(t, "advice-elite-quest-rows", "Offline elite and group quest rows", out)
}

// TestOfflineBenchmarkStandingEliteQuestQuestions: the question put about an elite or group quest carries the line that the data holds no elite flag or group size, and a guide page may be read for the rest, a quest named by its title or not.
func TestOfflineBenchmarkStandingEliteQuestQuestions(t *testing.T) {
	e := func(q, ref string, before bool) rbsCase {
		return rbsCase{q: q, side: "Alliance", want: []string{rbsEliteMark}, guide: 1, ref: ref, src: rbsEliteSrc, before: before}
	}
	cases := []rbsCase{
		e("Is Protecting the Herd a group quest?", "a group quest of Dun Morogh (tag group in the row)", false),
		e("What level is the elite quest Tharil'zun?", "level 25, a group quest of Redridge Mountains", false),
		e("Is the quest Excelsior an elite quest?", "a group quest of Stranglethorn Vale", false),
		e("Is Panther Mastery a group quest?", "a group quest of Stranglethorn Vale", false),
		e("Which Dun Morogh quest needs a group?", "Protecting the Herd is the group quest of Dun Morogh", false),
		e("Which elite quests are in Stranglethorn Vale?", "Excelsior, Panther Mastery and Raptor Mastery carry the group tag", false),
		e("Are elite quests soloable?", "an elite or group quest is meant for a party; some can be done alone at a higher level", false),
		e("What does the Elite tag on a quest mean?", "the quest is meant for a group", false),
	}
	rbsRun(t, "advice-elite-quest-questions", "Offline elite and group quest questions", cases)
}

// TestOfflineBenchmarkStandingEliteQuestNamed: a quest named by its title with no word "quest" gets the named-quest line, and the guide page is read through the quest title.
func TestOfflineBenchmarkStandingEliteQuestNamed(t *testing.T) {
	ds := qbStore()
	var out []benchRow
	for _, c := range []struct {
		q, ref string
		before bool
	}{
		{"How many players do I need for Defeat Nek'rosh?", "a group quest of Wetlands (tag group in the row)", true},
		{"Do I need a group for Humbert's Sword?", "a group quest of Hillsbrad Foothills (tag group in the row)", true},
	} {
		facts := rbsFacts(c.q, "Alliance", true)
		bad := rbsHas(facts, []string{rbsEliteMark}, nil)
		if bad == "" && !ask.GuideLookup(c.q) && !ask.NamedQuestGroupGuide(ds, c.q) {
			bad = "no guide page may be read"
		}
		out = append(out, prRow(c.q, ckGot(facts, []string{rbsEliteMark}), c.ref, rbsEliteSrc, c.before, bad))
	}
	// A group quest asked by its zone and no title: the question has no word the group line keys on without the quest's own wording.
	q := "Which quest in Wetlands is for a group?"
	facts := rbsFacts(q, "Alliance", true)
	bad := rbsHas(facts, []string{rbsEliteMark}, nil)
	if bad == "" && !ask.GuideLookup(q) {
		bad = "no guide page may be read"
	}
	out = append(out, prRow(q, ckGot(facts, []string{rbsEliteMark}), "Defeat Nek'rosh and The Thandol Span are the group quests of Wetlands", rbsEliteSrc, true, bad))
	finish(t, "advice-elite-quest-named", "Offline elite and group quests named by title", out)
}

// TestOfflineBenchmarkStandingDataGaps: the rows the dataset would need to answer these questions itself; each gap is a data finding, not the advisor's to fix.
func TestOfflineBenchmarkStandingDataGaps(t *testing.T) {
	ds := qbStore()
	gap := func(check, got, ref, src string, empty bool, why string) benchRow {
		r := benchRow{check, got, ref, src, "match"}
		if empty {
			r.result = "differ (data): " + why
		}
		return r
	}
	var out []benchRow
	_, err := ds.Get("factions", 1)
	out = append(out, gap("a faction table (standing, rival, side)", "no faction table", "the game has about sixty factions, each with a side, a rival and a standing ladder of rewards", rbsRewardSrc, err != nil, "the dataset has no faction table"))
	zoned, _ := ds.Filter("npcs", store.Range{Column: "zone_id", Min: int64(1)})
	out = append(out, gap("npcs that name their zone", fmt.Sprintf("%d rows", len(zoned)), "every rare stands in one zone", rbsRareSrc, len(zoned) == 0, "no creature row of the published rows places it in a zone"))
	sized, _ := ds.Filter("quests_observed", store.Range{Column: "suggested_group", Min: int64(1)})
	out = append(out, gap("quests that hold a suggested group size", fmt.Sprintf("%d rows", len(sized)), "an elite quest says its group size (2 to 5 players) on its Wowhead page", rbsEliteSrc, len(sized) == 0, "suggested_group is empty on every observed quest"))
	finish(t, "advice-reputation-data-gaps", "Offline reputation, rare spawn and elite quest data gaps", out)
}
