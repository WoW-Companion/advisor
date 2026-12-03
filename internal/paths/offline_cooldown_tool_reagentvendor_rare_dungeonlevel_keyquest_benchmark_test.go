package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline crafting cooldown, profession tool, reagent vendor, rare spawn, dungeon level range and key quest recheck: what the advisor puts in front of the model to questions about how
// often a transmute, Mooncloth or the Salt Shaker can be made, which tool a profession needs, which vendor sells a crafting reagent, where a rare spawns and what it drops, what level a
// dungeon is for and which quest opens a dungeon or a raid, in wordings the earlier benchmarks did not use, beside the dataset's rows (recipes, items, vendor_sources, profession_routes,
// instances, quests_observed) and the Forever guides' notes the facts send the model to. The dataset holds no cooldown, no vendor NPC name or place for an offer in the snapshot, no creature
// that is a rare, no key or attunement link and no quest that unlocks a dungeon, so a question about one must carry the line that says so, name none from memory and let the model read a
// guide page, which holds them. The level range of a dungeon is in the instances rows and is stated from them. A row marked "before" gave the model the wrong line, none, or no guide to read,
// before the fix. A difference the dataset's own rows cause is marked "(data)". The guides' dungeon level lists were not fetched for this check (no browser use): the rows are the reference.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	vkSrcCool   = "dataset recipes hold a spell, skill line, name, item and learn skill only (no cooldown column); game: a transmute, Mooncloth and the Salt Shaker are crafts with a cooldown; Forever wow-professions guides"
	vkSrcTool   = "dataset profession_routes notes (carry a Mining Pick, Skinning Knife, Fishing Pole; the rod is Blacksmith-made), items (name, buy_price), vendor_sources, recipes (learn_skill)"
	vkSrcVendor = "dataset vendor_sources (item_id, npc_id, price_copper), items (name, buy_price), npcs (name, zone_name)"
	vkSrcRare   = "dataset npcs (classification, zone_name: none for a rare), loot_sources (names only); Warcraft Wiki creature pages (a rare's zone, level and drops)"
	vkSrcLevel  = "dataset instances (instance_type, min_level, max_level, entrance_zone_name, max_players); the guides' dungeon level lists were not fetched (no browser use)"
	vkSrcKey    = "dataset has no key, attunement or entry-quest link (instance_quests only tags a dungeon's quests; items hold a key's name and binding); Warcraft Wiki, Dungeon keys and attunements; Forever dungeon guides"
	vkSrcNoMix  = "no such question: the other topic's line must not be added"
)

// vkCase is one question that must carry the facts line named by head (and none of not), and may (guide 1) or may not (guide -1) read a guide page; guide 0 leaves it open.
type vkCase struct {
	q, ref, head string
	not          []string
	guide        int
	before       bool
}

// vkRun checks a batch of limit-line questions.
func vkRun(t *testing.T, area, title, src string, cases []vkCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		f := ask.LimitFacts(c.q)
		bad := ""
		switch {
		case c.head != "" && !strings.Contains(f, c.head):
			bad = "no " + strings.TrimSuffix(c.head, ":") + " line"
		case c.head != "" && !strings.Contains(f, "Say so"):
			bad = "the line does not tell the model to say the data holds none"
		}
		for _, n := range c.not {
			if bad == "" && strings.Contains(f, n) {
				bad = "wrongly has " + n
			}
		}
		if g := ask.GuideLookup(c.q); bad == "" && (c.guide == 1 && !g || c.guide == -1 && g) {
			bad = map[bool]string{true: "a guide page may not be read", false: "a guide page may be read"}[c.guide == 1]
		}
		got := firstLine(f)
		if got == "" {
			got = "no limit line"
		}
		out = append(out, prRow(c.q, got, c.ref, src, c.before, bad))
	}
	finish(t, area, title, out)
}

// ---- crafting cooldowns ----

const vkCoolLine = "Crafting cooldowns:"

// TestOfflineBenchmarkCoolToolCooldownAsks: how often a transmute, Mooncloth, Refined Deeprock Salt or the Salt Shaker can be made, asked as a count in a day, back to back, as a wait or as a
// lockout, gets the line that the data holds no cooldown, and a guide page may be read.
func TestOfflineBenchmarkCoolToolCooldownAsks(t *testing.T) {
	cool := func(q, ref string, before bool, not ...string) vkCase {
		return vkCase{q: q, ref: ref, head: vkCoolLine, not: not, guide: 1, before: before}
	}
	vkRun(t, "advice-cooldown-asks", "Offline crafting cooldowns: counts in a day, waits and lockouts", vkSrcCool, []vkCase{
		cool("Can I do two transmutes in the same day?", "no cooldown column in the data: say so, give no length", true),
		cool("Can I transmute twice a day?", "no cooldown column in the data: say so", true),
		cool("How many days between Mooncloth crafts?", "no cooldown column in the data: say so, give no days", true),
		cool("Can I craft Refined Deeprock Salt more than once a day?", "no cooldown column in the data: say so", true),
		cool("Can I craft two Arcanite Bars back to back?", "no cooldown column in the data: say so", true),
		cool("What recipes lock me out for a day after crafting?", "no cooldown column or list of recipes with one: say so", true),
		cool("Do I have to wait to use the Salt Shaker again?", "no cooldown column in the data: say so", false),
		cool("Is there a lockout on Transmute: Iron to Gold?", "a transmute's cooldown, not a raid lockout: no raid line", true, "Raid lockouts and resets:"),
		cool("Can I stack multiple transmute cooldowns?", "a transmute's cooldown, not an item stack: no stack line", true, "Stack size:"),
		cool("How often can an alchemist transmute Arcanite?", "no cooldown column in the data: say so", false),
		cool("Is the Transmute Arcanite cooldown shared with Elemental Fire?", "no shared-cooldown group in the data: say so", false),
		cool("What is the Mooncloth wait time?", "no cooldown column in the data: say so", false),
	})
}

// TestOfflineBenchmarkCoolToolCooldownControls: a raid lockout, a hearthstone cooldown and a plain recipe question get no crafting cooldown line, and a raid lockout still gets its own line.
func TestOfflineBenchmarkCoolToolCooldownControls(t *testing.T) {
	vkRun(t, "advice-cooldown-controls", "Offline crafting cooldowns: other questions get no such line", vkSrcNoMix, []vkCase{
		{q: "Is there a lockout on Molten Core?", ref: "a raid lockout: the lockout line, no crafting line", head: "Raid lockouts and resets:", not: []string{vkCoolLine}},
		{q: "How long is the hearthstone cooldown?", ref: "the hearthstone's line, no crafting line", not: []string{vkCoolLine}},
		{q: "What does Mooncloth make?", ref: "the recipe rows answer: no crafting line", not: []string{vkCoolLine}},
		{q: "How many stacks of Mooncloth fit in my bank?", ref: "an item stack: no crafting cooldown line", not: []string{vkCoolLine}},
	})
}

// ---- profession tools ----

// TestOfflineBenchmarkCoolToolToolAsks: whether a profession needs its tool, asked as "required", "needed", "without", "have to carry" or "which tool lets", names the tool and where to get it,
// from the profession's route notes and the vendor and recipe rows.
func TestOfflineBenchmarkCoolToolToolAsks(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct {
		q, prof, tool string
		before        bool
	}{
		{"Is a pick required for mining?", "Mining", "Mining Pick", true},
		{"Can I mine without a pick?", "Mining", "Mining Pick", true},
		{"Can I skin without a skinning knife?", "Skinning", "Skinning Knife", true},
		{"Is a skinning knife required to skin?", "Skinning", "Skinning Knife", true},
		{"Is a hammer needed for blacksmithing?", "Blacksmithing", "Blacksmith Hammer", true},
		{"What does a blacksmith have to carry?", "Blacksmithing", "Blacksmith Hammer", true},
		{"Which tool is required to fish?", "Fishing", "Fishing Pole", true},
		{"Which tool lets an engineer craft?", "Engineering", "Arclight Spanner", true},
		{"Which rod does an enchanter use?", "Enchanting", "Runed Copper Rod", false},
		{"Does an enchanter need a rod to enchant?", "Enchanting", "Runed Copper Rod", false},
		{"Do miners need a pickaxe?", "Mining", "Mining Pick", false},
		{"What equipment does a skinner need?", "Skinning", "Skinning Knife", false},
	} {
		f := ask.ProfessionToolFacts(ds, tc.q)
		want := sctToolWant(t, ds, tc.prof, tc.tool)
		bad := ""
		if want == "" || !strings.Contains(f, "- "+tc.prof+": needs the "+tc.tool) || !strings.Contains(f, want) {
			bad = "no tool line, or another tool, or a way to get it the rows do not give"
		}
		out = append(out, prRow(tc.q, strings.ReplaceAll(f, "\n", " "), tc.tool+"; "+want, vkSrcTool, tc.before, bad))
	}
	for _, q := range []string{"Is there a tool for tailoring?"} {
		f := ask.ProfessionToolFacts(ds, q)
		bad := ""
		if !strings.Contains(f, "- Tailoring: the advisor's tool table and the game data name no tool item") || strings.Contains(f, "needs the") {
			bad = "a tool was named for a profession whose guide steps name none"
		}
		out = append(out, prRow(q, strings.ReplaceAll(f, "\n", " "), "no tool item for Tailoring in the guide's steps", vkSrcTool, false, bad))
	}
	for _, q := range []string{"Where can I buy a Mining Pick?", "What tools does the advisor have?", "Which macros do I need?"} {
		f := ask.ProfessionToolFacts(ds, q)
		bad := ""
		if f != "" {
			bad = "a tool line was added to a question that is not about which tool a profession needs"
		}
		out = append(out, prRow(q, "tool facts: "+map[bool]string{true: "yes", false: "none"}[f != ""], "no tool line: not a which-tool question (a vendor question is the vendor tool's)", vkSrcTool, false, bad))
	}
	finish(t, "advice-tool-asks", "Offline profession tools: required, needed, without and have-to-carry wordings", out)
}

// ---- reagent vendors ----

// vkOffers is the dataset's own reading of an item's vendor offers: how many rows vendor_sources holds for the item name and the cheapest and dearest price, "" when it holds none.
func vkOffers(t *testing.T, ds store.DataStore, item string) (n int64, lo, hi int64) {
	t.Helper()
	items := tsRows(t, "items", "name", item)
	best := int64(-1)
	for _, it := range items {
		rows, err := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: num(it["id"]), Max: num(it["id"])})
		if err != nil {
			t.Fatal(err)
		}
		if int64(len(rows)) > best {
			best, n, lo, hi = int64(len(rows)), int64(len(rows)), 0, 0
			for _, r := range rows {
				p := num(r["price_copper"])
				if lo == 0 || p < lo {
					lo = p
				}
				hi = max(hi, p)
			}
		}
	}
	return n, lo, hi
}

// TestOfflineBenchmarkCoolToolReagentVendors: the vendor lookup for a crafting reagent says how many vendor offers the dataset lists and at what price, as the rows give them, and states that it
// names no vendor when the offers carry no NPC; a reagent the snapshot lists no offer for is said to be a gap in the data, never a made-up vendor.
func TestOfflineBenchmarkCoolToolReagentVendors(t *testing.T) {
	ds := tsStore()
	const noNPC = "the snapshot's offers carry no vendor NPC name or place; the game and the guides name the vendor and the city"
	var out []benchRow
	for _, tc := range []struct{ item, zone string }{
		{"Rune Thread", "Orgrimmar"}, {"Imbued Vial", "Stormwind"}, {"Coarse Thread", ""}, {"Fine Thread", "Ironforge"}, {"Weak Flux", ""}, {"Soothing Spices", ""},
		{"Bleach", ""}, {"Heavy Stock", ""}, {"Coarse Blasting Powder", "Undercity"},
	} {
		n, lo, hi := vkOffers(t, ds, tc.item)
		price := vendors.Money(lo)
		if hi != lo {
			price += " to " + vendors.Money(hi)
		}
		res := vendors.Search(ds, nil, vendors.Query{Text: tc.item, Zone: tc.zone})
		want := fmt.Sprintf("%s (%d offers, %s)", tc.item, n, price)
		row := prRow(fmt.Sprintf("Which vendor sells %s?%s", tc.item, map[bool]string{true: " (in " + tc.zone + ")"}[tc.zone != ""]), res.Text, want, vkSrcVendor, false,
			map[bool]string{true: "", false: "the offers the dataset lists were not stated"}[n > 0 && strings.Contains(res.Text, want) && len(res.Found) == 0 && strings.Contains(res.Gap, "gap in the data")])
		if row.result == "match" {
			row.result = "differ (data): " + noNPC
		}
		out = append(out, row)
	}
	for _, item := range []string{"Flash Powder", "Light Feather", "Ankh", "Symbol of Kings", "Arcane Powder", "Holy Candle"} {
		res := vendors.Search(ds, nil, vendors.Query{Text: item})
		bad := ""
		if len(res.Found) != 0 || !strings.Contains(res.Gap, "gap in the data, not proof") {
			bad = "a vendor was named, or the line does not say the data has a gap"
		}
		row := prRow(fmt.Sprintf("Where do I buy %s?", item), res.Text, "the data lists no offer for it (class reagent vendors: Warcraft Wiki)", vkSrcVendor, false, bad)
		if row.result == "match" {
			row.result = "differ (data): the snapshot holds no vendor_sources row for the reagent; the game's reagent vendors and the guides sell it"
		}
		out = append(out, row)
	}
	finish(t, "advice-reagent-vendors", "Offline reagent vendors: the offers the dataset lists, and a gap said as a gap", out)
}

// ---- rare spawns ----

const vkRareLine = "Rare spawns and named elites:"

// TestOfflineBenchmarkCoolToolRareAsks: which rare drops an item, and where a named rare spawns or what it drops, in more wordings, gets the line that the data marks no creature as a rare and
// holds no spawn point, and a guide page may be read; a rare item, a rare herb or an elite quest gets none.
func TestOfflineBenchmarkCoolToolRareAsks(t *testing.T) {
	rare := func(q, ref string, before bool) vkCase {
		return vkCase{q: q, ref: ref, head: vkRareLine, guide: 1, before: before}
	}
	cases := []vkCase{
		rare("What rare drops Skullflame Shield?", "no creature is marked a rare and no row says which creature drops it: say so", true),
		rare("What rare drops the Ironfur Patch?", "no creature is marked a rare: say so", true),
		rare("Which rare mob drops Skullflame Shield?", "no creature is marked a rare: say so", false),
		rare("Where is the rare spawn in Westfall?", "no zone or spawn point for any creature: say so", false),
		rare("How long until the rare respawns?", "no respawn timer for any creature: say so", false),
		rare("What is the spawn location of the rare Lord Roccor?", "no spawn point for any creature: say so", false),
		rare("Are there any rare spawns near Goldshire?", "no spawn point for any creature: say so", false),
		rare("Which rares are in Stranglethorn Vale?", "no zone for any creature: say so", false),
		{q: "What rare quality items drop in Duskwood?", ref: "an item's quality, no creature meant: no rare line", not: []string{vkRareLine}, guide: -1},
		{q: "What is the best rare herb for alchemy?", ref: "a herb, no creature meant: no rare line", not: []string{vkRareLine}},
	}
	vkRun(t, "advice-rare-asks", "Offline rare spawns: which rare drops an item, and more wordings", vkSrcRare, cases)
}

// ---- dungeon level ranges ----

// vkInstance is the instances row of a dungeon or raid by name.
func vkInstance(t *testing.T, name string) (lo, hi int64) {
	t.Helper()
	rows, err := instStore().Filter("instances", store.Range{Column: "name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		t.Fatalf("instances %q: %v", name, err)
	}
	return num(rows[0]["min_level"]), num(rows[0]["max_level"])
}

// TestOfflineBenchmarkCoolToolDungeonLevels: what level a dungeon is for, asked by its short name or its wing, names the dungeon the rows hold and gives the level range the row gives.
func TestOfflineBenchmarkCoolToolDungeonLevels(t *testing.T) {
	ds := instStore()
	lvl := 30
	c := character.Character{Faction: "Horde", Class: "WARRIOR", Level: &lvl}
	var out []benchRow
	for _, tc := range []struct {
		q, dungeon string
		before     bool
	}{
		{"Level for DM East?", "Dire Maul", true},
		{"What level is DM Tribute?", "Dire Maul", true},
		{"What level is Zul Farrak?", "Zul'Farrak", true},
		{"What levels is Zul Gurub for?", "Zul'Gurub", true},
		{"What level is RFC?", "Ragefire Chasm", false},
		{"What level should I do SM Cathedral?", "Scarlet Monastery", false},
		{"When can I run BRD?", "Blackrock Depths", false},
		{"Levels for UBRS?", "Blackrock Spire", false},
		{"What's the level for Strat?", "Stratholme", false},
		{"Scholo level?", "Scholomance", false},
		{"What level is Gnomer?", "Gnomeregan", false},
		{"What level is Mara?", "Maraudon", false},
		{"What are levels for ST?", "Sunken Temple", false},
		{"Level range for BFD?", "Blackfathom Deeps", false},
		{"What level is the Stockade?", "Stormwind Stockade", false},
		{"RFK level range?", "Razorfen Kraul", false},
	} {
		lo, hi := vkInstance(t, tc.dungeon)
		name := dungeons.Mentioned(ds, nil, tc.q)
		got := "no dungeon named"
		bad := "the dungeon was not found by that name"
		if name == tc.dungeon {
			p, _, err := dungeons.Named(c, ds, nil, name)
			if err == nil && p != nil && p.MinLevel != nil && p.MaxLevel != nil {
				got = fmt.Sprintf("%s: levels %d-%d", p.Name, *p.MinLevel, *p.MaxLevel)
				bad = ""
				if int64(*p.MinLevel) != lo || int64(*p.MaxLevel) != hi {
					bad = "another level range than the row's"
				}
			}
		}
		out = append(out, prRow(tc.q, got, fmt.Sprintf("%s: levels %d-%d", tc.dungeon, lo, hi), vkSrcLevel, tc.before, bad))
	}
	finish(t, "advice-dungeon-level-names", "Offline dungeon level ranges: short names and wings", out)
}

// TestOfflineBenchmarkCoolToolDungeonLevelNoZoneLine: a recommended level asked for a dungeon is the instances row's, so the advisor does not tell the model the data holds no level range for a zone,
// even where the dungeon's name is also a zone's (Uldaman); a question about a zone's level still gets that line.
func TestOfflineBenchmarkCoolToolDungeonLevelNoZoneLine(t *testing.T) {
	const zoneLine = "Zone levels:"
	vkRun(t, "advice-dungeon-level-zone-line", "Offline dungeon level ranges: a dungeon is no zone", vkSrcLevel, []vkCase{
		{q: "What's the recommended level for Uldaman?", ref: "Uldaman: levels 35-45 from the instances row", not: []string{zoneLine}, before: true},
		{q: "What level range should I be for Uldaman?", ref: "Uldaman: levels 35-45 from the instances row", not: []string{zoneLine}, before: true},
		{q: "What's the recommended level for Maraudon?", ref: "Maraudon: levels 40-52 from the instances row", not: []string{zoneLine}},
		{q: "What's the recommended level for Zul'Farrak?", ref: "Zul'Farrak: levels 44-54 from the instances row", not: []string{zoneLine}},
		{q: "What level range should I be for Ragefire Chasm?", ref: "Ragefire Chasm: levels 13-18 from the instances row", not: []string{zoneLine}},
		{q: "What's the recommended level for Desolace?", ref: "a zone: no level range in the data, say so", head: zoneLine},
		{q: "What level should I be to quest in Stranglethorn Vale?", ref: "a zone: no level range in the data, say so", head: zoneLine},
	})
}

// ---- key quests ----

const vkKeyLine = "Dungeon keys and attunements:"

// TestOfflineBenchmarkCoolToolKeyQuests: which quest or chain unlocks a dungeon or a raid, or gives its key or attunement item, asked by the item's name or by "what quests unlock", gets the line
// that the data holds no key, attunement or entry quest, names none, and lets the model read a guide page.
func TestOfflineBenchmarkCoolToolKeyQuests(t *testing.T) {
	key := func(q, ref string, before bool) vkCase {
		return vkCase{q: q, ref: ref, head: vkKeyLine, guide: 1, before: before}
	}
	vkRun(t, "advice-key-quests", "Offline key and attunement quests: item names and unlock wordings", vkSrcKey, []vkCase{
		key("How do I get the Orb of Command?", "an attunement item for Blackwing Lair: no row, say so, read a guide", true),
		key("What is the Orb of Command?", "an attunement item for Blackwing Lair: no row, say so, read a guide", true),
		key("Where do I start the Marks of Ascension?", "a step of the Upper Blackrock Spire key chain: no row, say so, read a guide", true),
		key("What quests unlock Blackwing Lair?", "no entry quest link in the data: say so, read a guide", true),
		key("What's the quest to unlock Dire Maul?", "no entry quest link in the data: say so, read a guide", true),
		key("Which quest chain opens Onyxia's Lair?", "no entry quest link in the data: say so, read a guide", true),
		key("Which quest chain gives me the Scholomance key?", "no key link in the data: say so, read a guide", false),
		key("What quest gives the Skeleton Key?", "no key link in the data: say so, read a guide", false),
		key("Is there a quest chain for the Shadowforge Key?", "no key link in the data: say so, read a guide", false),
		key("Who gives the Seal of Ascension quest?", "no key link in the data: say so, read a guide", false),
		key("Does the Sunken Temple key come from a quest?", "no key link in the data: say so, read a guide", false),
		key("What is the quest line for the Onyxia attunement?", "no attunement link in the data: say so, read a guide", false),
		{q: "What quest do I need to unlock my class's hunter pet?", ref: "a hunter's quest, no dungeon or raid named: no key line", not: []string{vkKeyLine}},
		{q: "Which quest chain opens the Barrens for Horde?", ref: "a zone, no dungeon or raid named: no key line", not: []string{vkKeyLine}},
	})
}
