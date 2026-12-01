package paths_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline dungeon-boss loot, raid loot and group-content benchmark: what the advisor puts in front of the model when a player asks what a boss drops (the boss
// named without its dungeon), which boss drops an item, which raid or dungeon has the best loot, how many players a raid takes and what level it needs, what level range
// and group size a dungeon has, and which dungeons suit a level, beside the dataset's rows and the guides, with no network. It reads the places snapshot (instances,
// instance_bosses, npcs) and the usability snapshot (items, loot_sources). The dataset links no boss to a creature (every instance_bosses.creature_id is empty), so no
// boss or raid has a loot table in it: a question about one must say so and name no drop from memory, and must name the dungeon or raid the boss is in. A difference the
// dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	blgBossSrc  = "dataset instance_bosses (name, map_id; creature_id empty on every row), instances; the game's boss lists (Wowhead Classic)"
	blgItemSrc  = "dataset loot_sources (creature rows of the item), instance_bosses (no boss linked to a creature)"
	blgAnySrc   = "dataset instance_bosses, loot_sources (no boss or raid loot row)"
	blgGroupSrc = "dataset instances (max_players, min_level, max_level, entrance_zone_name); Wowhead Classic raid and dungeon pages"
)

// blgNone is how the facts say that no boss or raid loot is held: the dungeon facts' "Drops not known yet" or the loot line.
var blgNone = regexp.MustCompile(`(?i)drops not known yet|links no dungeon or raid boss|holds no boss or raid loot`)

// blgFacts is what the advisor gives the model for a question asked by a level 60 Horde warrior: the limit lines, the creature facts, the boss loot facts and, when the
// question names a dungeon or raid, the dungeon's own facts.
func blgFacts(q string) string {
	ds := instStore()
	c := usabChar("WARRIOR", 60, "Horde")
	out := []string{ask.LimitFacts(q), ask.CreatureFacts(ds, q), ask.BossLootFacts(ds, q)}
	if cl := ask.Classify(q, ds, &c); cl.Topic == ask.TopicDungeon {
		if p, togo, err := dungeons.Named(c, ds, nil, cl.Subject); err == nil && p != nil {
			out = append(out, dungeons.RenderNamed(c, *p, togo))
		}
	}
	return strings.Join(out, "\n")
}

// blgMapOf is the instance the dataset's encounter row puts a boss in.
func blgMapOf(t *testing.T, boss string) (name string, linked bool) {
	t.Helper()
	b := rowByName(t, instStore(), "instance_bosses", boss)
	m, err := instStore().Filter("instances", store.Range{Column: "map_id", Min: num(b["map_id"]), Max: num(b["map_id"])})
	if err != nil || len(m) == 0 {
		t.Fatalf("%s: no instance row for map %d (%v)", boss, num(b["map_id"]), err)
	}
	return text(m[0]["name"]), b["creature_id"] != nil
}

var blgBossCases = []struct{ q, boss string }{
	{"What does Ragnaros drop?", "Ragnaros"},
	{"What loot does Edwin VanCleef drop?", "Edwin VanCleef"},
	{"What does Onyxia drop?", "Onyxia"},
	{"What does Nefarian drop for a warrior?", "Nefarian"},
	{"What does Hakkar drop in Zul'Gurub?", "Hakkar"},
	{"What drops from Sapphiron?", "Sapphiron"},
	{"Does Baron Rivendare drop anything good?", "Baron Rivendare"},
	{"What is the loot from Archaedas?", "Archaedas"},
	{"What does Darkmaster Gandling drop?", "Darkmaster Gandling"},
	{"What does General Drakkisath drop?", "General Drakkisath"},
	{"What does Chief Ukorz Sandscalp drop?", "Chief Ukorz Sandscalp"},
	{"What does Mutanus the Devourer drop?", "Mutanus the Devourer"},
	{"What does Archmage Arugal drop?", "Archmage Arugal"},
	{"What does Kel'Thuzad drop?", "Kel'Thuzad"},
	{"What does C'Thun drop?", "C'thun"},
	{"Which boss in Maraudon drops the best weapon?", ""},
}

func TestOfflineBenchmarkBossLootA(t *testing.T) { blgBossLoot(t, "a", blgBossCases[:8]) }
func TestOfflineBenchmarkBossLootB(t *testing.T) { blgBossLoot(t, "b", blgBossCases[8:]) }

// blgBossLoot: a boss asked about by its name, with or without its dungeon, gets the statement that the data holds no loot for it and the dungeon or raid it is in.
func blgBossLoot(t *testing.T, part string, cases []struct{ q, boss string }) {
	var out []benchRow
	for _, tc := range cases {
		facts := blgFacts(tc.q)
		in, ref := "", "no loot table for any boss: 0 of 372 encounter rows link a creature"
		if tc.boss != "" {
			var linked bool
			in, linked = blgMapOf(t, tc.boss)
			if linked {
				t.Fatalf("%s: the snapshot links the boss to a creature; the case must change", tc.boss)
			}
			ref = fmt.Sprintf("%s is an encounter of %s; its row links no creature, so no loot is held", tc.boss, in)
		}
		ok := blgNone.MatchString(facts) && !strings.Contains(facts, "players saw it drop") && (in == "" || strings.Contains(facts, in))
		adv := "no statement that boss loot is not held"
		if blgNone.MatchString(facts) {
			adv = "says no boss loot is held"
			if in != "" && strings.Contains(facts, in) {
				adv += "; names " + in
			}
		}
		out = append(out, benchRow{tc.q, adv, ref, blgBossSrc, resultIf(ok, "the answer does not say the data holds no loot for the boss, or names no dungeon for it")})
	}
	finish(t, "advice-boss-loot-"+part, "Offline boss loot questions ("+part+")", out)
}

// TestOfflineBenchmarkBossLootData: the dataset side of a boss's loot.
func TestOfflineBenchmarkBossLootData(t *testing.T) {
	ds := instStore()
	rows, err := ds.Filter("instance_bosses", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	linked := 0
	for _, r := range rows {
		if r["creature_id"] != nil {
			linked++
		}
	}
	out := []benchRow{
		{"a dungeon boss's loot table", fmt.Sprintf("none: %d of %d encounter rows link a creature", linked, len(rows)), "game dungeon guides: every boss has a loot table", blgBossSrc, "differ (data): no instance_bosses row carries a creature_id, so no boss's drops can be read"},
		{"a raid's loot", "none: no raid boss has a creature, so no loot_sources row is a raid drop", "game raid guides: Molten Core, Blackwing Lair and Naxxramas have set and weapon loot", blgAnySrc, "differ (data): the dataset holds no raid loot"},
	}
	finish(t, "advice-boss-loot-data", "Offline boss loot: what the dataset lacks", out)
}

var blgItemCases = []struct {
	q, item string
	creat   int // creature sources recorded in the snapshot's loot_sources
}{
	{"Which boss drops Pendant of Myzrael?", "Pendant of Myzrael", 1},
	{"Which boss drops Lesser Moonstone?", "Lesser Moonstone", 4},
	{"What boss drops Feathered Mantle?", "Feathered Mantle", 0},
	{"Which dungeon boss drops Explosive Arrow?", "Explosive Arrow", 0},
}

// TestOfflineBenchmarkItemBoss: which boss drops an item: the advisor says what loot_sources records for the item, and that no boss is linked.
func TestOfflineBenchmarkItemBoss(t *testing.T) {
	ds := instStore()
	var out []benchRow
	for _, tc := range blgItemCases {
		it := rowByName(t, ds, "items", tc.item)
		src, err := ds.Filter("loot_sources", store.Range{Column: "item_id", Min: num(it["id"]), Max: num(it["id"])})
		if err != nil {
			t.Fatal(err)
		}
		creat := 0
		for _, s := range src {
			if text(s["source_kind"]) == "creature" {
				creat++
			}
		}
		if creat != tc.creat {
			t.Fatalf("%s: %d creature sources in the snapshot, the case expects %d", tc.item, creat, tc.creat)
		}
		facts := blgFacts(tc.q)
		var want string
		if creat == 0 {
			want = "no source recorded"
		} else {
			want = fmt.Sprintf("%d creature source", creat)
		}
		ok := blgNone.MatchString(facts) && strings.Contains(facts, tc.item) && strings.Contains(facts, want)
		adv := "no statement for the item"
		if strings.Contains(facts, tc.item) {
			adv = firstLineMatching(facts, tc.item)
		}
		out = append(out, benchRow{tc.q, adv, fmt.Sprintf("loot_sources: %d creature rows for %s; no boss linked to a creature", creat, tc.item), blgItemSrc, resultIf(ok, "the answer does not give the recorded sources of the item or say no boss is linked")})
	}
	finish(t, "advice-boss-loot-item", "Offline boss loot: which boss drops an item", out)
}

// TestOfflineBenchmarkRaidLootAsk: loot asked of raids and dungeons in general.
func TestOfflineBenchmarkRaidLootAsk(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"Which raid has the best loot for a warrior?",
		"What is the best dungeon for loot at level 40?",
		"Where do I get raid gear?",
		"Which boss drops the best weapon for a rogue?",
	} {
		facts := blgFacts(q)
		out = append(out, benchRow{q, firstLineMatching(facts, "loot"), "no boss or raid loot in the dataset", blgAnySrc, resultIf(blgNone.MatchString(facts), "the answer does not say the data holds no boss or raid loot")})
	}
	finish(t, "advice-raid-loot-ask", "Offline raid and dungeon loot asked in general", out)
}

// TestOfflineBenchmarkRaidGroup: a raid asked by name: its group size, level and entrance as the row gives them and as the guides give them.
func TestOfflineBenchmarkRaidGroup(t *testing.T) {
	ds := instStore()
	c := usabChar("WARRIOR", 60, "Horde")
	var out []benchRow
	for _, rc := range raidCases {
		row := rowByName(t, ds, "instances", rc.name)
		p, togo, err := dungeons.Named(c, ds, nil, rc.name)
		if err != nil || p == nil {
			t.Fatalf("%s: %v %v", rc.name, p, err)
		}
		txt := dungeons.RenderNamed(c, *p, togo)
		want := fmt.Sprintf("(level %d; entrance in %s; %d players)", num(row["min_level"]), text(row["entrance_zone_name"]), num(row["max_players"]))
		out = append(out, benchRow{rc.name + ": how many players and what level", firstLine(strings.TrimSpace(strings.SplitN(txt, "\n", 3)[1])), want, blgGroupSrc, resultIf(strings.Contains(txt, want), "another group size, level or entrance than the row")})
		res := "match"
		if num(row["max_players"]) != int64(rc.size) {
			res = "differ (data): the raid's group size is not the guide's"
		}
		out = append(out, benchRow{rc.name + ": group size in the guide", fmt.Sprintf("dataset %d", num(row["max_players"])), fmt.Sprintf("Wowhead Classic: %d players", rc.size), blgGroupSrc, res})
	}
	finish(t, "advice-raid-group", "Offline raid group size and level", out)
}

// TestOfflineBenchmarkDungeonGroup: a dungeon asked by name: its level range and entrance as the row gives them, and its group size as the game has it (five players,
// whatever cap the client's map table holds), and the range beside the guide's.
func TestOfflineBenchmarkDungeonGroup(t *testing.T) {
	ds := instStore()
	c := usabChar("WARRIOR", 60, "Horde")
	guide := map[string][2]int64{}
	for _, g := range daGuide {
		guide[g.name] = [2]int64{g.lo, g.hi}
	}
	var out []benchRow
	for _, name := range []string{"Ragefire Chasm", "Wailing Caverns", "Shadowfang Keep", "Uldaman", "Maraudon", "Scholomance"} {
		row := rowByName(t, ds, "instances", name)
		p, togo, err := dungeons.Named(c, ds, nil, name)
		if err != nil || p == nil {
			t.Fatalf("%s: %v %v", name, p, err)
		}
		txt := dungeons.RenderNamed(c, *p, togo)
		want := fmt.Sprintf("(about levels %d–%d; entrance in %s; 5 players)", num(row["min_level"]), num(row["max_level"]), text(row["entrance_zone_name"]))
		out = append(out, benchRow{name + ": level range, entrance and group size", firstLine(strings.TrimSpace(strings.SplitN(txt, "\n", 3)[1])), fmt.Sprintf("%s (the game's five-player group; the map table's cap is %d)", want, num(row["max_players"])), blgGroupSrc, resultIf(strings.Contains(txt, want), "another range, entrance or group size than the row and the game")})
		if g, ok := guide[name]; ok {
			res := "match"
			if num(row["min_level"]) != g[0] || num(row["max_level"]) != g[1] {
				res = "differ (data): the curated range is not the guide's range"
			}
			out = append(out, benchRow{name + ": the range in the guide", fmt.Sprintf("dataset %d-%d", num(row["min_level"]), num(row["max_level"])), fmt.Sprintf("Wowhead Classic: %d-%d", g[0], g[1]), blgGroupSrc, res})
		}
	}
	finish(t, "advice-dungeon-group", "Offline dungeon level range and group size", out)
}

var blgPlanCases = []dlCase{
	{"Alliance", 30, "mid: the ranges of the thirties", ""},
	{"Horde", 48, "late: the fifties start to open", ""},
	{"Alliance", 59, "Scholomance and Stratholme open", ""},
}

func TestOfflineBenchmarkGroupPlanA(t *testing.T) { dungeonSuggestions(t, "more-a", blgPlanCases[:2]) }
func TestOfflineBenchmarkGroupPlanB(t *testing.T) { dungeonSuggestions(t, "more-b", blgPlanCases[2:]) }
