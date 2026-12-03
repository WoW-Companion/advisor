package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline zone level range, faction territory, capital city service, profession tool and recipe source recheck: what the advisor puts in front of the model when a player asks which zones suit which
// levels and which side holds a zone or a town, where a capital's bank, auction house, profession trainers and guild master are, which tool a profession needs and where it is had, and whether a recipe is
// taught by a trainer, sold by a vendor, dropped or given by a quest, beside the dataset's rows and the game's own values (the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite; no
// browser was used). The dataset holds no level range, faction or contested flag for a zone (ui_maps has a name, a type and a parent), no bank, auction house, mailbox or flight master in a capital, no
// tool requirement of a profession (a tool is an item row, a vendor row and a recipe) and, for a recipe a recipe item teaches, a vendor or creature the npcs table names for only a few, so a question it
// cannot answer must carry the line that says so and let the model read a guide page; a value the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, a wrong
// line or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	zsLevelSrc   = "dataset ui_maps (name, type, parent; no level column), npcs (a creature's level and zone), quests_observed (a quest's level); game: the Forever leveling guides' zone brackets by side, Warcraft Wiki Zone"
	zsSideSrc    = "dataset ui_maps (no faction column), quests_observed (faction, category), trainers (no faction); game: Warcraft Wiki Zone (Horde, Alliance, contested and neutral zones and towns), the Forever leveling guides"
	zsCitySrc    = "dataset: no bank, auction house, mailbox, innkeeper, stable master or guild master row in a capital; trainers (profession, zone_name), profession_tiers (trainer, place); game: Warcraft Wiki capital city pages, the Forever guides"
	zsToolSrc    = "dataset items (class 2 subclass 14, 16 and 20: name, buy_price), vendor_sources, recipes (the tool a profession makes); advisor tool table (pick, knife, hammer, spanner, rod, pole); game: Warcraft Wiki profession tools"
	zsGuideSrc   = "dataset recipes (learned_from, learn_skill), recipe_items, trainer_spells, vendor_sources, loot_sources; game: the Forever profession guides list where each recipe is had"
	zsKindSrc    = "dataset recipes (learned_from: trainer or item), trainer_spells, trainers, recipe_items, vendor_sources, loot_sources"
	zsQuietSrc   = "no such question: the line must not be added"
	zsNoZone     = "the dataset holds no level range for a zone"
	zsNoSide     = "the dataset holds no zone control, contested or neutral flag for a zone or a town"
	zsNoCity     = "the dataset holds no bank, auction house, mailbox or guild master position in a capital"
	zsLevelMark  = "Zone levels:"
	zsSideMark   = "Zone territory:"
	zsCityMark   = "Capital city services:"
	zsToolMark   = "Profession tools ("
	zsToolNone   = "the advisor's tool table and the game data name no tool item for it; name none"
	zsToolPrefix = "needs the "
)

// zsFacts is every facts line the advisor adds for a question of these kinds, for a level 45 Horde mage, in the order the ask path adds them.
func zsFacts(q, class string) string {
	c := character.Character{Name: "Zstest", Faction: "Horde", Class: "MAGE", Level: ip(45)}
	if class != "" {
		c.Class = class
	}
	ds := tsStore()
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.ProfessionToolFacts(ds, q), ask.GuideGapFacts(q), ask.ProfessionTrainerFacts(c, ds, q), ask.TrainerWhereFacts(c, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// zsGuide is true when the model may read a guide page for the question: the text rules and the recipe rows' names (the decision of ask.Config.dataGuide for a recipe source question).
func zsGuide(q string) bool { return ask.GuideLookup(q) || ask.RecipeSourceGuide(rmStore(), q) }

// zsRun runs the cases through zsFacts and zsGuide: a case holds when its facts carry every want and none of the not, and the guide lookup is what guide says.
func zsRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := zsFacts(tc.q, tc.class)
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
		if g := zsGuide(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkZoneRangeLevels: which zones suit a level, how hard a zone is and how high a zone's level is, in the words a player uses: the data holds no zone level range, so the line says so and a guide page may be read.
func TestOfflineBenchmarkZoneRangeLevels(t *testing.T) {
	z := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{zsLevelMark}, guide: 1, game: game, src: zsLevelSrc, data: zsNoZone, before: before}
	}
	zsRun(t, "zonerange-levels", "Offline zone levels: which zones suit which levels", []egCase{
		z("What level are the Hillsbrad Foothills?", "the guides give the Hillsbrad Foothills bracket", false),
		z("What are the level ranges of Eastern Plaguelands?", "the guides give the Eastern Plaguelands bracket", false),
		z("What level is Winterspring?", "the guides give the Winterspring bracket", false),
		z("Is Un'Goro Crater good at level 50?", "the guides give the Un'Goro Crater bracket", false),
		z("Is Silithus a high level zone?", "the guides give the Silithus bracket", true),
		z("How hard is Stranglethorn Vale at level 30?", "the guides give the Stranglethorn Vale bracket", true),
		z("Which zone is best at 35 for Alliance?", "the guides name the Alliance zones for the level", true),
		z("Where do level 20 to 25 quests happen?", "the guides name the zones for the levels", true),
		z("What zone is hardest on the Eastern Kingdoms?", "the guides give each Eastern Kingdoms zone's bracket", true),
		z("Which Horde zones should I do between 20 and 30?", "the guides list the Horde zones for the levels", true),
		z("Which Alliance zones are in the 30s?", "the guides list the Alliance zones for the levels", true),
		z("What zone has the highest level mobs?", "the guides give the zone brackets", false),
	})
}

// TestOfflineBenchmarkZoneRangeSides: which side holds a zone or a town, whether it is neutral or contested and whether guards attack: the data holds no zone control flag, so the line says so and no side is named from memory.
func TestOfflineBenchmarkZoneRangeSides(t *testing.T) {
	s := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{zsSideMark}, guide: 1, game: game, src: zsSideSrc, data: zsNoSide, before: before}
	}
	zsRun(t, "zonerange-sides", "Offline zone territory: who holds a zone or a town", []egCase{
		s("Is Winterspring contested?", "the guides say which towns of Winterspring are neutral and which are not", false),
		s("Can the Horde quest in Darkshore?", "the guides say which zones a side may quest in", false),
		s("Is Blasted Lands neutral?", "the guides say which side holds the Blasted Lands", true),
		s("Is Gadgetzan neutral for both factions?", "the Warcraft Wiki lists Gadgetzan among the neutral towns", true),
		s("Which cities are neutral?", "the Warcraft Wiki lists the neutral goblin towns", true),
		s("Is Ratchet a safe town?", "the Warcraft Wiki lists Ratchet among the neutral towns", true),
		s("Are there Alliance guards in Ashenvale?", "the guides say which Ashenvale towns each side holds", true),
		s("Does Horde own Hillsbrad?", "the guides say which Hillsbrad towns each side holds", true),
		s("Who controls Arathi Highlands?", "the guides say which Arathi Highlands towns each side holds", true),
		s("What faction owns Tarren Mill?", "the guides say which side holds Tarren Mill", true),
	})
}

// TestOfflineBenchmarkCapitalServiceKinds: where a capital's profession trainers, guild master, bank and auction house are, and what a capital has: the data holds none of them by position, so the line says so and a guide page may be read.
func TestOfflineBenchmarkCapitalServiceKinds(t *testing.T) {
	c := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{zsCityMark}, guide: 1, game: game, src: zsCitySrc, data: zsNoCity, before: before}
	}
	zsRun(t, "capital-services", "Offline capital city services: trainers, guild master, bank and auction house", []egCase{
		c("Where is the auction house in Orgrimmar?", "the guides name the Orgrimmar auction house's place", false),
		c("Where is the bank in Stormwind?", "the guides name the Stormwind bank's place", false),
		c("Where is the mailbox in Undercity?", "the guides name the Undercity mailboxes", false),
		c("Where are the profession trainers in Thunder Bluff?", "the guides name each Thunder Bluff profession trainer's place", true),
		c("Where can I find all the trainers in Orgrimmar?", "the guides name each Orgrimmar trainer's place", true),
		c("Which city has the most profession trainers?", "the guides say which capitals hold every profession's trainer", true),
		c("What services does Orgrimmar have?", "the guides list the Orgrimmar services", true),
		c("Does Undercity have a bank?", "the guides list the Undercity services", true),
		c("Does Darnassus have an auction house?", "the guides list the Darnassus services", true),
		c("Where is the guild master in Ironforge?", "the guides name the Ironforge guild master's place", true),
	})
}

// TestOfflineBenchmarkCapitalTrainerAndFlight: a named profession's trainer in a capital is the rows', a flight master is the flight line's: neither is replaced by the service line.
func TestOfflineBenchmarkCapitalTrainerAndFlight(t *testing.T) {
	zsRun(t, "capital-trainer-flight", "Offline capital city: a named profession trainer and a flight master", []egCase{
		{q: "Which capital has an alchemy trainer?", want: []string{"Alchemy trainers (from the game data; answer from these)"}, game: "the profession_tiers trainers by rank and place", src: zsCitySrc},
		{q: "Where is the cooking trainer in Ironforge?", want: []string{"Cooking trainers (from the game data; answer from these)"}, game: "the profession_tiers trainers by rank and place", src: zsCitySrc},
		{q: "Where do I find the flight master in Ironforge?", want: []string{"Flight paths:"}, guide: 1, game: "the Forever flight path guides name each flight master", src: zsCitySrc, data: "the dataset holds no flight master row"},
		{q: "Where is the wind rider master in Orgrimmar?", want: []string{"Flight paths:"}, guide: 1, game: "the Forever flight path guides name each flight master", src: zsCitySrc, data: "the dataset holds no flight master row"},
	})
}

// zsToolLine is a tool facts line of a profession, "- Mining: needs the Mining Pick".
func zsToolLine(prof, tool string) string { return "- " + prof + ": " + zsToolPrefix + tool }

// TestOfflineBenchmarkProfessionToolAsks: which tool a profession needs, where it is bought or made, what it costs, and what a practitioner carries, in the words a player uses: the line names the tool item from the advisor's table and the dataset's vendor and recipe rows (where a vendor sells the tool the vendor lookup answers).
func TestOfflineBenchmarkProfessionToolAsksA(t *testing.T) {
	zsRun(t, "tools-asks-a", "Offline profession tools: which tool and where it is had (a)", zsToolCases()[:7])
}

// TestOfflineBenchmarkProfessionToolAsksB: the same, for what a practitioner carries and the tools of the professions as a group.
func TestOfflineBenchmarkProfessionToolAsksB(t *testing.T) {
	zsRun(t, "tools-asks-b", "Offline profession tools: what a practitioner carries (b)", zsToolCases()[7:])
}

func zsToolCases() []egCase {
	p := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{zsToolMark}, want...), game: game, src: zsToolSrc, before: before}
	}
	pick, knife, hammer, spanner, rod, pole := zsToolLine("Mining", "Mining Pick"), zsToolLine("Skinning", "Skinning Knife"), zsToolLine("Blacksmithing", "Blacksmith Hammer"),
		zsToolLine("Engineering", "Arclight Spanner"), zsToolLine("Enchanting", "Runed Copper Rod"), zsToolLine("Fishing", "Fishing Pole")
	none := func(prof string) string { return "- " + prof + ": " + zsToolNone }
	return []egCase{
		p("Do I need a mining pick to mine?", "mining takes a Mining Pick", false, pick),
		p("Can I skin without a skinning knife?", "skinning takes a Skinning Knife", false, knife),
		p("Do engineers need a tool?", "engineering takes an Arclight Spanner", false, spanner),
		p("Do I need a rod to enchant?", "enchanting takes a Runed Rod", false, rod),
		p("Do I need a hammer for blacksmithing?", "blacksmithing takes a Blacksmith Hammer", false, hammer),
		p("Where do I get a Runed Copper Rod?", "an enchanter makes the Runed Copper Rod", true, rod),
		p("Where do I get an Arclight Spanner?", "an engineer makes the Arclight Spanner", true, spanner),
		p("What does a tailor need to carry?", "tailoring takes no tool", true, none("Tailoring")),
		p("What do I need to start blacksmithing?", "blacksmithing takes a Blacksmith Hammer", true, hammer),
		p("What do I need to start enchanting?", "enchanting takes a Runed Rod", true, rod),
		p("What items do I need to craft as an engineer?", "engineering takes an Arclight Spanner", true, spanner),
		p("Which professions need a tool?", "mining, skinning, blacksmithing, engineering, enchanting and fishing each take one", true, pick, knife, hammer, spanner, rod, pole, none("Alchemy")),
		p("What tools do gatherers need?", "mining, skinning and fishing take one, herbalism none", true, pick, knife, pole, none("Herbalism")),
	}
}

// TestOfflineBenchmarkZoneRangeControls: a question that is none of these must not get their lines or their guide lookup.
func TestOfflineBenchmarkZoneRangeControls(t *testing.T) {
	no := func(q, game string, guide int, not ...string) egCase {
		return egCase{q: q, not: not, guide: guide, game: game, src: zsQuietSrc}
	}
	zsRun(t, "zonerange-controls", "Offline zone, city, tool and recipe lines: no line for other questions", []egCase{
		no("What mining level do I need for Thorium?", "a skill question: no tool line", 0, zsToolMark),
		no("What level do I need for mining?", "a skill question: no tool line", 0, zsToolMark),
		no("Where do I buy a two-handed hammer?", "a weapon is no profession tool", 0, zsToolMark),
		no("Where can I buy a Mining Pick?", "a vendor question is the vendor lookup's: no tool line", 1, zsToolMark),
		no("Where do I buy a blacksmith hammer?", "a vendor question is the vendor lookup's: no tool line", 1, zsToolMark),
		no("Where is the weapon master in Ironforge?", "a weapon master has its own rows: no service line", 0, zsCityMark),
		no("What do I need to learn alchemy?", "a trainer question: no tool line", 0, zsToolMark),
		no("What materials do I need for enchanting?", "a reagent question: no tool line", 0, zsToolMark),
		no("Does the mage trainer teach Fireball?", "a class trainer teaches a spell: no recipe source guide", -1),
		no("Is Frostbolt learned from a trainer?", "a class trainer teaches a spell: no recipe source guide", -1),
		no("Where is the class trainer in Undercity?", "a class trainer is the class trainer line's: no service line", 0, zsCityMark),
		no("Is Wetlands good for a level 12?", "a level and a zone, no territory question", 0, zsSideMark),
		no("Where can I mine copper in The Barrens as a horde?", "a gathering question: no zone level line", 0, zsLevelMark),
	})
}

// TestOfflineBenchmarkRecipeSourceAsks: whether a recipe is taught by a trainer, sold, dropped or given by a quest, asked about a named recipe in the words a player uses: the rows say what kind of source it has and no place is named for a recipe item, so a guide page may be read.
func TestOfflineBenchmarkRecipeSourceAsksA(t *testing.T) {
	zsRun(t, "recipe-source-asks-a", "Offline recipe source: trainer, vendor, drop or quest (a)", zsSourceCases()[:8])
}

// TestOfflineBenchmarkRecipeSourceAsksB: the same, for the other recipes.
func TestOfflineBenchmarkRecipeSourceAsksB(t *testing.T) {
	zsRun(t, "recipe-source-asks-b", "Offline recipe source: trainer, vendor, drop or quest (b)", zsSourceCases()[8:])
}

func zsSourceCases() []egCase {
	r := func(q, game string, before bool) egCase {
		return egCase{q: q, guide: 1, game: game, src: zsGuideSrc, before: before}
	}
	return []egCase{
		r("Where do I learn Goblin Land Mine?", "the guides name where the recipe is had", false),
		r("Where do I find Black Dragonscale Boots pattern?", "the guides name the pattern's drop", false),
		r("Which vendor sells Recipe: Mageblood Potion?", "the guides name the vendor", false),
		r("Is Elixir of the Mongoose from a trainer?", "a recipe item teaches it: the guides name the drop", true),
		r("Does the alchemy trainer teach Transmute: Arcanite?", "a recipe item teaches it: the guides name the drop", true),
		r("Is Flask of Petrification learned from a trainer or a drop?", "a recipe item teaches it: the guides name the drop", true),
		r("Can I learn Mithril Spurs from a trainer?", "a plans item teaches it: the guides name the source", true),
		r("Does a trainer teach Thorium Bracers?", "a plans item teaches it: the guides name the source", true),
		r("Is Enchant Weapon - Crusader a trainer recipe?", "a formula item teaches it: the guides name the source", true),
		r("How can I learn the Sulfuron Hammer plans?", "the plans item is a drop: the guides name it", true),
		r("Is Smelt Dark Iron a trainer recipe?", "the rows name its trainers: a guide confirms them", true),
		r("Is Gnomish Death Ray a trainer schematic?", "a schematic item teaches it: the guides name the source", true),
		r("Is Arcanite Reaper from a trainer?", "a plans item teaches it: the guides name the source", true),
		r("Is Thick Armor Kit learned from a trainer?", "the rows name its trainers: a guide confirms them", true),
		r("Is Spider Sausage a trainer recipe?", "the rows name its trainers: a guide confirms them", true),
		r("Which recipes are sold by vendors?", "the guides list the vendor recipes", false),
	}
}

// zsKindCases are recipes the rows give a source kind: a recipe item (learned_from item) or a trainer.
var zsKindCases = []string{
	"Elixir of the Mongoose", "Transmute: Arcanite", "Flask of Petrification", "Mithril Spurs", "Thorium Bracers", "Enchant Weapon - Crusader", "Gnomish Death Ray", "Arcanite Reaper", "Runecloth Bag", "Goblin Rocket Boots",
	"Smelt Dark Iron", "Thick Armor Kit", "Spider Sausage", "Dense Sharpening Stone", "Dense Blasting Powder", "Arclight Spanner",
}

// TestOfflineBenchmarkRecipeSourceKind: the source the advisor's recipe answer gives is the rows': a recipe a trainer teaches is learned from a trainer, and a recipe a recipe item teaches is learned from that item, never from a trainer; a recipe whose item has no named vendor or creature says no place is named.
func TestOfflineBenchmarkRecipeSourceKind(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, name := range zsKindCases {
		rows, err := ds.Filter("recipes", store.Range{Column: "name", Min: name, Max: name})
		if err != nil || len(rows) == 0 {
			t.Fatalf("recipe %q: no row in the snapshot", name)
		}
		from := text(rows[0]["learned_from"])
		res, err := learn.Find(rmChar("Horde", 60), ds, nil, name)
		low := strings.ToLower(res.Text)
		ok := err == nil
		want := ""
		switch from {
		case "trainer":
			ok = ok && (len(res.Ways) > 0 || strings.HasPrefix(res.Text, "Ask a"))
			for _, w := range res.Ways {
				ok = ok && w.Kind == learn.Trainer
			}
			want = "a trainer teaches it"
		case "item":
			ok = ok && !strings.Contains(low, "trainer") && (strings.Contains(low, "recipe item") || strings.Contains(low, "learned from"))
			for _, w := range res.Ways {
				ok = ok && w.Kind != learn.Trainer
			}
			want = "a recipe item teaches it (no trainer)"
		default:
			ok = false
			want = "learned_from is " + from
		}
		result := resultIf(ok, "the answer names a source kind other than the rows' "+from)
		if ok && from == "item" && len(res.Ways) == 0 {
			result = "differ: (data) the rows name no vendor or creature for the recipe item, so no place is given"
		}
		out = append(out, benchRow{fmt.Sprintf("%s (%s): trainer, vendor, drop or quest", name, text(rows[0]["skill_line_name"])), firstLine(res.Text), want, zsKindSrc, result})
	}
	finish(t, "recipe-source-kind", "Offline recipe source: the kind of source against the rows", out)
}
