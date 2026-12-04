package paths_test

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline dungeon range and group size, weapon skill training, talent respec cost, zone exploration experience, recipe training cost and world drop gear recheck: what the advisor puts in front of the
// model when a player asks, in words the earlier benchmarks did not use, what level a dungeon is for and how many players it takes, where a weapon skill is trained and what it costs by class, what a talent
// reset costs, what exploring gives, what a trainer charges for a recipe and what skill it asks, and which gear drops in the world, beside the dataset's rows and the Forever guides' recorded values. The
// dataset holds a dungeon's level range and player cap (instances; a cap of 10 or 20 on a five-player dungeon is the table's, the advisor's party rule gives 5), each Weapon Master's skills, costs and levels
// (weapon_masters, curated from the Wowhead Classic NPC pages with costs and levels from the Forever rules) and each recipe's trainer, price and required skill (trainer_spells); it holds no talent respec fee,
// no exploration experience, no world drop flag or loot level range and no quest reward. No browser was used, so a guide value is checked only as "the advisor states what the dataset holds, says what it lacks,
// names no value from memory and offers the guide lookup"; a row whose value the dataset lacks is a data finding, marked "(data)". A row marked "before" gave the model no line, a wrong line or no guide page
// before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	dgwDungeonSrc   = "dataset instances (min_level, max_level, entrance_zone_name, max_players; some five-player dungeons hold a cap of 10 or 20, which the advisor's party rule of 5 replaces); game: the Forever dungeon guides and Wowhead Classic list the same level ranges; a dungeon takes 5 players, Blackrock Spire's upper part 10, Zul'Gurub and the Ruins of Ahn'Qiraj 20, the other raids 40"
	dgwWeaponSrc    = "dataset weapon_masters (name, city, skills, cost_copper, min_level) and weapon_skills (class_name, learnable); game: a Weapon Master of the faction teaches the weapon skills the class can learn (the Forever class guides)"
	dgwRespecSrc    = "dataset: no talent respec fee row; game: the class trainer resets talents for a fee that depends on the resets already made (Warcraft Wiki, Talent; the Forever class guides)"
	dgwExploreSrc   = "dataset: no exploration experience, area or discovery row (ui_maps holds maps with no level or area list); game: each newly discovered area gives experience that depends on the zone (Warcraft Wiki, Exploration; the Forever leveling guides)"
	dgwRecipeSrc    = "dataset trainer_spells (npc_id, spell_id, cost_copper, required_skill), recipes (learn_skill), trainers; game: the Forever profession guides list the same recipes and skill levels"
	dgwWorldDropSrc = "dataset loot_sources (kills, drops and the share for the creatures players reported), items (required level, slot, quality); no world drop flag, no loot level range, no quest reward row; game: the Forever leveling guides name the quest rewards and the gear to look for by zone"

	dgwFees    = "Gold and fees:"
	dgwExplore = "Zone exploration XP:"
	dgwDrops   = "Drop chances and world drops:"
	dgwQuestRw = "Quest-line rewards and faction choices:"
	dgwSizes   = "Party and raid sizes"

	dgwNoRespec  = "the dataset holds no talent respec fee"
	dgwNoExplore = "the dataset holds no experience for exploring or discovering an area"
	dgwNoDrops   = "the dataset holds no world drop flag or loot level range"
	dgwNoQuestRw = "the dataset holds no quest reward row"
)

// dgwFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, for the character that puts it.
func dgwFacts(c mrcCase) string {
	ds := pcbStore()
	side, class, lv := c.side, c.class, c.level
	if side == "" {
		side = "Horde"
	}
	if class == "" {
		class = "MAGE"
	}
	if lv == 0 {
		lv = 40
	}
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	var parts []string
	for _, f := range []string{ask.WeaponFacts(ch, ds, c.q), ask.GroupSizeFacts(ds, c.q), ask.LimitFacts(c.q), ask.GuideGapFacts(c.q), ask.PlaceMissFacts(ds, nil, c.q), ask.XPFacts(ch, c.q),
		ask.TrainerWhereFacts(ch, c.q), ask.ProfessionTrainerFacts(ch, ds, c.q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// dgwRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func dgwRun(t *testing.T, area, title string, cases []mrcCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := dgwFacts(tc)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = mrcAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = mrcAround(facts, n)
			}
		}
		if g := pcbGuide(tc.q); bad == "" && tc.guide != g {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// dgwDungeonCase is one dungeon or raid question: the dungeon it names, the players the game gives it, and whether the party and raid sizes line must answer it too.
type dgwDungeonCase struct {
	q, dungeon string
	players    string // the players the line must give: "5 players", "20 players", "5 players in Lower Blackrock Spire, 10 in Upper"
	sizes      bool   // a question of how many players: the party and raid sizes line is added
	level      int
}

// TestOfflineBenchmarkDungeonRangeGroupSizeWordings: the level range and the number of players of a dungeon or raid, asked by name in words the earlier benchmarks did not use, against the instances row and the
// game's own party sizes.
// TestOfflineBenchmarkDungeonRangeGroupSizeWordingsA and B: the level range and the number of players of a dungeon or raid, asked by name in words the earlier benchmarks did not use, against the instances row and
// the game's own party sizes.
func TestOfflineBenchmarkDungeonRangeGroupSizeWordingsA(t *testing.T) {
	dgwDungeons(t, "a", dgwDungeonCasesA)
}
func TestOfflineBenchmarkDungeonRangeGroupSizeWordingsB(t *testing.T) {
	dgwDungeons(t, "b", dgwDungeonCasesB)
}

var dgwDungeonCasesA = []dgwDungeonCase{
	{"What level range is Shadowfang Keep for?", "Shadowfang Keep", "5 players", false, 40},
	{"How many players do I need for Scarlet Monastery?", "Scarlet Monastery", "5 players", true, 40},
	{"How many people can enter Zul'Gurub?", "Zul'Gurub", "20 players", true, 40},
	{"Is Blackrock Depths a 5-man or 10-man?", "Blackrock Depths", "5 players", false, 40},
	{"What's the minimum level to enter Wailing Caverns?", "Wailing Caverns", "5 players", false, 40},
	{"How many players for Sunken Temple?", "Sunken Temple", "5 players", true, 40},
	{"How big is Upper Blackrock Spire?", "Blackrock Spire", "5 players in Lower Blackrock Spire, 10 in Upper", false, 40},
	{"What is the recommended group size for Maraudon?", "Maraudon", "5 players", true, 45},
	{"How many players should run Stratholme?", "Stratholme", "5 players", true, 58},
}

var dgwDungeonCasesB = []dgwDungeonCase{
	{"Is Ragefire Chasm a 5 man?", "Ragefire Chasm", "5 players", false, 15},
	{"How many people for Onyxia?", "Onyxia's Lair", "40 players", true, 60},
	{"What is the player cap in Molten Core?", "Molten Core", "40 players", false, 60},
	{"How many players can be in Naxxramas?", "Naxxramas", "40 players", true, 60},
	{"Level range for Razorfen Downs and number of players?", "Razorfen Downs", "5 players", false, 40},
	{"What level do I need to enter Zul'Farrak?", "Zul'Farrak", "5 players", false, 40},
	{"How many players do I need for the Ruins of Ahn'Qiraj?", "Ruins of Ahn'Qiraj", "20 players", true, 60},
	{"Is Uldaman a level 40 dungeon?", "Uldaman", "5 players", false, 40},
	{"How many players does Blackwing Lair take?", "Blackwing Lair", "40 players", true, 60},
}

func dgwDungeons(t *testing.T, part string, cases []dgwDungeonCase) {
	t.Helper()
	ds := instStore()
	var out []benchRow
	for _, tc := range cases {
		lo, hi := vkInstance(t, tc.dungeon)
		lv := tc.level
		c := character.Character{Faction: "Horde", Class: "MAGE", Level: &lv}
		levels := fmt.Sprintf("about levels %d–%d", lo, hi)
		if lo == hi {
			levels = fmt.Sprintf("level %d", lo)
		}
		got, bad := "no dungeon named", ""
		cl := ask.Classify(tc.q, ds, &c)
		switch p, togo, err := dungeons.Named(c, ds, nil, dungeons.Mentioned(ds, nil, tc.q)); {
		case cl.Topic != ask.TopicDungeon || cl.Subject != tc.dungeon:
			bad = fmt.Sprintf("the question is not about %s (topic %q, subject %q)", tc.dungeon, cl.Topic, cl.Subject)
		case err != nil || p == nil:
			bad = "the dungeon plan has no such dungeon"
		default:
			txt := dungeons.RenderNamed(c, *p, togo)
			got = firstLineMatching(txt, tc.dungeon)
			switch {
			case !strings.Contains(txt, levels):
				bad = "no " + levels
			case !strings.Contains(txt, tc.players):
				bad = "no " + tc.players
			case tc.sizes && !strings.Contains(ask.GroupSizeFacts(ds, tc.q), dgwSizes):
				bad = "no party and raid sizes line"
			}
		}
		ref := fmt.Sprintf("dataset instances: %s %s; game: %s", tc.dungeon, strings.TrimPrefix(levels, "about "), tc.players)
		out = append(out, prRow(tc.q, got, ref, dgwDungeonSrc, false, bad))
	}
	finish(t, "dungeonrange-groupsize-"+part, "Offline dungeon level range and group size: the range of the row and the players of the game", out)
}

// TestOfflineBenchmarkDungeonSizeRowCaps: a five-player dungeon the table caps at 10 or 20 (Sunken Temple, Blackrock Depths, the rest) is no group a player can bring: the advisor gives the game's 5, and each such
// row is a data finding.
func TestOfflineBenchmarkDungeonSizeRowCaps(t *testing.T) {
	ds := instStore()
	lv := 60
	c := character.Character{Faction: "Horde", Class: "MAGE", Level: &lv}
	var out []benchRow
	for _, tc := range []struct {
		name  string
		cap   int64
		party int
	}{{"Sunken Temple", 20, 5}, {"Shadowfang Keep", 10, 5}, {"Deadmines", 10, 5}, {"Dire Maul", 5, 5}, {"Scholomance", 5, 5}} {
		rows, err := ds.Filter("instances", store.Range{Column: "name", Min: tc.name, Max: tc.name})
		if err != nil || len(rows) == 0 {
			t.Fatalf("instances %q: %v", tc.name, err)
		}
		row := num(rows[0]["max_players"])
		p, togo, err := dungeons.Named(c, ds, nil, tc.name)
		bad, got := "", "no plan"
		if err == nil && p != nil {
			txt := dungeons.RenderNamed(c, *p, togo)
			got = firstLineMatching(txt, tc.name)
			if !strings.Contains(txt, fmt.Sprintf("%d players", tc.party)) {
				bad = fmt.Sprintf("no %d players", tc.party)
			}
		} else {
			bad = "no dungeon plan"
		}
		if bad == "" && row != int64(tc.party) {
			bad = fmt.Sprintf("the instances row holds a cap of %d for a %d-player dungeon", row, tc.party)
			bad += " (data)"
		}
		out = append(out, prRow(fmt.Sprintf("How many players take %s?", tc.name), got, fmt.Sprintf("dataset instances: max_players %d; game: %d players", row, tc.party), dgwDungeonSrc, false, bad))
	}
	finish(t, "dungeon-rowcaps", "Offline dungeon player caps: the table's cap against the game's party of five", out)
}

// TestOfflineBenchmarkWeaponMasterCostWordings: where a weapon skill is trained and what it costs, asked by class, skill, city and in words about the price, against the weapon_masters rows.
func TestOfflineBenchmarkWeaponMasterCostWordings(t *testing.T) {
	w := func(q, side, class string, level int, game string, want ...string) mrcCase {
		return mrcCase{q: q, side: side, class: class, level: level, want: want, guide: false, ref: game, src: dgwWeaponSrc}
	}
	withGuide := func(c mrcCase) mrcCase { // "where can I learn" also lets the model read a guide page
		c.guide = true
		return c
	}
	wb := func(q, side, class string, level int, game string, want ...string) mrcCase { // the masters and their prices were not in the facts before the fix
		c := w(q, side, class, level, game, want...)
		c.before = true
		return c
	}
	dgwRun(t, "weaponmaster-cost", "Offline weapon skill training: the Weapon Master, the city and the price by class", []mrcCase{
		withGuide(w("Where can a warrior learn two-handed swords?", "Alliance", "WARRIOR", 20, "Woo Ping in Stormwind City teaches Two-Handed Swords for 10s", "Woo Ping in Stormwind City for 10s")),
		w("How much does it cost to train bows as a hunter?", "Horde", "HUNTER", 20, "Hanashi and Sayoc in Orgrimmar teach Bows for 10s", "Hanashi or Sayoc in Orgrimmar, Valley of Honor for 10s"),
		w("What does a weapon master charge for staves?", "Alliance", "PRIEST", 30, "Ilyenia Moonfire in Darnassus and Woo Ping in Stormwind City teach Staves for 10s", "Ilyenia Moonfire in Darnassus for 10s", "Woo Ping in Stormwind City for 10s"),
		w("How much for a paladin to learn polearms?", "Alliance", "PALADIN", 40, "Woo Ping in Stormwind City teaches Polearms for 1g from level 20", "Woo Ping in Stormwind City for 1g (level 20)"),
		w("How much is the weapon trainer for 2H maces in Thunder Bluff?", "Horde", "SHAMAN", 30, "Ansekhwa in Thunder Bluff teaches Two-Handed Maces for 10s", "Ansekhwa in Thunder Bluff, Lower Rise for 10s"),
		w("Cost of the weapon skill for crossbows?", "Alliance", "ROGUE", 20, "Woo Ping in Stormwind City teaches Crossbows for 10s", "Woo Ping in Stormwind City for 10s"),
		w("Who teaches thrown weapons to a rogue?", "Alliance", "ROGUE", 20, "Ilyenia Moonfire in Darnassus teaches Thrown for 10s", "Ilyenia Moonfire in Darnassus for 10s"),
		w("Where's the weapon master in Ironforge?", "Alliance", "WARRIOR", 20, "Buliwyf Stonehand in Ironforge teaches the axes, maces, guns and fist weapons for 10s each", "Buliwyf Stonehand in Ironforge: One-Handed Axes (10s)"),
		w("Can a mage learn swords and where?", "Horde", "MAGE", 20, "Archibald in Undercity teaches One-Handed Swords for 10s", "who teach One-Handed Swords", "Archibald in Undercity, War Quarter for 10s"),
		wb("Is weapon skill training free?", "Horde", "WARRIOR", 20, "each skill costs 10s at a Weapon Master, Polearms 1g from level 20", "Weapon Masters of the character's faction and what each teaches", "Sayoc in Orgrimmar, Valley of Honor: One-Handed Axes (10s)"),
		wb("Does weapon skill training cost anything?", "Horde", "MAGE", 20, "each skill costs 10s at a Weapon Master", "Weapon Masters of the character's faction and what each teaches", "Archibald in Undercity, War Quarter: Polearms (1g)"),
	})
}

// TestOfflineBenchmarkTalentRespecCostProgression: what a talent reset costs and how it climbs with each reset, asked by number of resets, level and build.
func TestOfflineBenchmarkTalentRespecCostProgression(t *testing.T) {
	g := func(q string, level int, game string) mrcCase {
		return mrcCase{q: q, level: level, want: []string{dgwFees, "no talent respec cost"}, guide: true, ref: game, src: dgwRespecSrc, data: dgwNoRespec}
	}
	gb := func(q string, level int, game string) mrcCase { // no gold and fees line before the fix
		c := g(q, level, game)
		c.before = true
		return c
	}
	dgwRun(t, "respec-progression", "Offline talent respec cost: the fee and the climb with each reset", []mrcCase{
		g("How much does the second respec cost?", 40, "the fee depends on the resets already made"),
		g("What is the respec cost cap?", 60, "the fee climbs with each reset to a cap"),
		g("Does the respec cost go up each time?", 40, "the fee climbs with the resets already made"),
		gb("How much gold for the sixth talent reset?", 60, "the fee depends on the resets already made"),
		g("What is the first respec price at level 10?", 10, "the first reset costs the lowest fee"),
		g("Does respeccing cost more at level 60 than level 20?", 60, "the fee depends on the resets already made, no level"),
		g("How much to respec to a new build?", 40, "a fee at the class trainer"),
		gb("What does a spec reset cost after five resets?", 50, "the fee depends on the resets already made"),
	})
}

// TestOfflineBenchmarkZoneExplorationExperience: the experience that discovering an area gives, asked by zone, level and as a leveling choice.
func TestOfflineBenchmarkZoneExplorationExperience(t *testing.T) {
	e := func(q string, level int, game string) mrcCase {
		return mrcCase{q: q, level: level, want: []string{dgwExplore, "no experience for exploring"}, guide: true, ref: game, src: dgwExploreSrc, data: dgwNoExplore, before: true}
	}
	dgwRun(t, "exploration-xp", "Offline zone exploration experience: what discovering an area gives", []mrcCase{
		e("How much XP do I get from exploring Elwynn Forest?", 10, "each area discovered gives experience that grows with the zone's level"),
		e("Does discovering zones give experience?", 20, "discovering an area gives experience"),
		e("Do I get XP for finding new locations?", 20, "discovering an area gives experience"),
		e("Is exploring worth it for leveling XP?", 20, "a guide's verdict, from its page"),
		e("How much XP is it to uncover the whole map of Duskwood?", 25, "the sum of the zone's area discoveries"),
		e("How many explored areas give XP in Barrens?", 20, "each area of the zone gives experience"),
		e("What level should I be to explore Winterspring for XP?", 50, "the zone's own level range"),
		{q: "How much experience does a new area discovery give at level 30?", level: 30, want: []string{dgwExplore, "no experience for exploring"}, guide: true, ref: "discovering an area gives experience that grows with the zone's level", src: dgwExploreSrc, data: dgwNoExplore, before: true},
	})
}

// dgwTrainerPrice is the price a recipe answer gives for a trainer: "Learn it from Cook Torka in Durotar (51, 42) for 40s."
var dgwTrainerPrice = regexp.MustCompile(`(?:Learn it|Also: learn it) from .* for ([0-9gsc ]+)\.$`)

// TestOfflineBenchmarkRecipeTrainingCosts: what a profession trainer charges for a recipe and what skill it asks, from the advisor's recipe answer, against the trainer_spells rows.
func TestOfflineBenchmarkRecipeTrainingCosts(t *testing.T) {
	ds := rmStore()
	lv := 60
	c := character.Character{Faction: "Horde", Class: "MAGE", Level: &lv}
	var out []benchRow
	for _, tc := range []struct{ recipe, prof string }{
		{"Coyote Steak", "Cooking"}, {"Goblin Deviled Clams", "Cooking"}, {"Spider Sausage", "Cooking"}, {"Green Woolen Vest", "Tailoring"}, {"Fiery Slippers", "Tailoring"},
		{"Dusky Belt", "Leatherworking"}, {"Enchant Weapon - Minor Striking", "Enchanting"}, {"Deadly Poison", "Poisons"}, {"Minor Troll's Blood Elixir", "Alchemy"},
		{"Healing Potion", "First Aid"}, {"Lesser Healing Potion", "First Aid"}, {"Heavy Linen Bandage", "First Aid"},
	} {
		rec, err := ds.Filter("recipes", store.Range{Column: "name", Min: tc.recipe, Max: tc.recipe})
		if err != nil || len(rec) == 0 {
			t.Fatalf("recipe %q: %v", tc.recipe, err)
		}
		spell := num(rec[0]["spell_id"])
		rows, _ := ds.Filter("trainer_spells", store.Range{Column: "spell_id", Min: spell, Max: spell})
		prices, skill := map[string]bool{}, int64(0)
		var shown []string
		for _, r := range rows {
			if p := num(r["cost_copper"]); p > 0 && !prices[vendors.Money(p)] {
				prices[vendors.Money(p)] = true
				shown = append(shown, vendors.Money(p))
			}
			skill = num(r["required_skill"])
		}
		sort.Strings(shown)
		if len(prices) == 0 || skill == 0 {
			t.Fatalf("recipe %q: trainer_spells holds no cost or skill", tc.recipe)
		}
		res, err := learn.Find(c, ds, nil, tc.recipe)
		wantSkill := fmt.Sprintf("It needs %s %d", tc.prof, skill)
		bad, named := "", 0
		for _, l := range strings.Split(res.Text, "\n") {
			if m := dgwTrainerPrice.FindStringSubmatch(l); m != nil {
				named++
				if !prices[m[1]] {
					bad = "price " + m[1] + " is no row's price"
				}
			}
		}
		switch {
		case err != nil:
			bad = err.Error()
		case named == 0:
			bad = "no trainer price"
		case !strings.Contains(res.Text, wantSkill):
			bad = "no " + wantSkill
		}
		q := fmt.Sprintf("How much does the %s trainer charge for %s, and what skill do I need?", tc.prof, tc.recipe)
		out = append(out, prRow(q, firstLine(res.Text), fmt.Sprintf("dataset trainer_spells: %s for %s (a trainer's own price), skill %d", tc.recipe, strings.Join(shown, " or "), skill), dgwRecipeSrc, false, bad))
	}
	finish(t, "recipe-trainingcost", "Offline recipe training cost: the trainer's price and the skill each recipe asks", out)
}

// TestOfflineBenchmarkWorldDropGearWordings: which gear drops in the world or comes from a quest at a level, asked in words about random mobs and the open world.
func TestOfflineBenchmarkWorldDropGearWordings(t *testing.T) {
	d := func(q, class string, level int, game string) mrcCase {
		return mrcCase{q: q, class: class, level: level, want: []string{dgwDrops}, guide: true, ref: game, src: dgwWorldDropSrc, data: dgwNoDrops}
	}
	db := func(q, class string, level int, game string) mrcCase { // no world drop line before the fix
		c := d(q, class, level, game)
		c.before = true
		return c
	}
	r := func(q, class string, level int, game string) mrcCase {
		return mrcCase{q: q, class: class, level: level, want: []string{dgwQuestRw}, guide: true, ref: game, src: dgwWorldDropSrc, data: dgwNoQuestRw}
	}
	dgwRun(t, "worlddrop-gear", "Offline world drop and quest reward gear: what the data holds by level", []mrcCase{
		db("What gear drops in the world at level 30?", "WARRIOR", 30, "the leveling guides name the gear to look for by zone"),
		d("Which world drop gear should a level 35 rogue look for?", "ROGUE", 35, "the leveling guides name the gear to look for by zone"),
		db("Any good blue drops from regular mobs in Hillsbrad?", "MAGE", 25, "the guides name the blue drops of the zone"),
		d("What weapon should I look for as a world drop at 40 as a mage?", "MAGE", 40, "the guides name the world drop weapons by level"),
		d("Is there a good world drop weapon at level 25?", "ROGUE", 25, "the guides name the world drop weapons by level"),
		r("Which quest rewards give good gear at level 15?", "WARRIOR", 15, "the leveling guides name the quest rewards by level"),
		r("Which quest reward should I pick at level 28 as a hunter?", "HUNTER", 28, "the leveling guides name the quest rewards by level"),
	})
}
