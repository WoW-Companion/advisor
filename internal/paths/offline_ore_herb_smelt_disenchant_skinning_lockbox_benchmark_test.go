package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline ore, herb, smelting, disenchanting, skinning, lockbox and prospecting benchmark: what the advisor puts before the model when a player asks what skill mines an ore or picks a herb, what skill a bar
// is smelted at and from what, what an item disenchants into and at what Enchanting skill, what Skinning a creature of a level needs, what Lockpicking a lockbox needs and what prospecting gives, in words other
// than the ones the gathering, smelting, disenchant and lockpicking benchmarks use, beside the dataset's rows (gathering_nodes, recipes, recipe_reagents, disenchant_yields, profession_notes), the recorded Forever
// guide steps (profession_routes) and the game's own tables, with no network. The facts are the ones the ask path adds for these questions: ask.GatherFacts, ask.MaterialUseFacts, ask.DisenchantFacts and
// ask.LimitFacts. The dataset's node table holds eight nodes, the guide route names the rest without a skill, its Mining recipes hold a learn skill the data itself calls an estimate, its disenchant bands stop
// at item level 45 for armor and 15 for weapons, and it holds no Enchanting skill for a disenchant, no lock table, no Pick Lock spell and no Jewelcrafting recipe, so a case on one of those checks that the advisor
// says the data holds none, names no figure from memory and lets a guide page be read: the difference is the dataset's, marked "(data)". A row marked "before" gave the model a wrong line, an extra one or no guide
// page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ohNodeSrc  = "dataset gathering_nodes (name, skill_required, zone_name); game: Warcraft Wiki Mining and Herbalism skill tables"
	ohGuideSrc = "dataset profession_routes (the Forever gather steps: skill_from, skill_to, materials; notes \"X needs skill N\"); the node table holds no row for it; game: Warcraft Wiki Mining and Herbalism skill tables"
	ohSmeltSrc = "dataset recipes (Mining smelts: learn_skill, learn_skill_source, creates_item_id), recipe_reagents, items (name); game: Warcraft Wiki Smelting"
	ohProcSrc  = "dataset recipes (Mining smelts), the node table; the dataset holds no Jewelcrafting recipe, so no prospecting result; game: prospecting is a Jewelcrafting craft (Warcraft Wiki, Prospecting)"
	ohDESrc    = "dataset disenchant_yields (item_class, quality, min/max_item_level, material_item_id, chance, counts), items; game: only uncommon or better armor and weapons disenchant (Warcraft Wiki, Disenchanting)"
	ohDESkill  = "the dataset has no Enchanting skill column for a disenchant band; game: the Enchanting skill a disenchant needs grows with item level (Warcraft Wiki, Disenchanting; Forever enchanting guide)"
	ohSkinSrc  = "dataset profession_notes (rules, skinning: five times the creature's level from level 20, ten less per level below); game: Warcraft Wiki Skinning (creature level to skill)"
	ohLockSrc  = "the dataset holds no lock table, no lockpicking skill, no Pick Lock spell row and no lockbox contents; game: a rogue's Pick Lock opens a lockbox by skill (Warcraft Wiki, Lockpicking)"
)

// ohFacts is every facts line the advisor adds for a question of this benchmark's kinds, in the order the ask path adds them.
func ohFacts(q string) string {
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.GatherFacts(tsStore(), q), ask.MaterialUseFacts(tsStore(), q), ask.DisenchantFacts(bdAdvice(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// ohNodeSkill is the lowest skill the node table gives the node, read straight from the rows.
func ohNodeSkill(t *testing.T, name string) int64 {
	t.Helper()
	rows, err := tsStore().Filter("gathering_nodes", store.Range{Column: "name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		t.Fatalf("gathering_nodes %q: no row (%v)", name, err)
	}
	low := num(rows[0]["skill_required"])
	for _, r := range rows {
		low = min(low, num(r["skill_required"]))
	}
	return low
}

type ohNodeCase struct {
	q, node, prof string
	before        bool
}

// TestOfflineBenchmarkOreHerbNodeRows: the skill the node table holds for an ore or herb is the skill the advisor gives, whatever the words of the question.
func TestOfflineBenchmarkOreHerbNodeRows(t *testing.T) {
	var out []benchRow
	for _, tc := range []ohNodeCase{
		{"Mining requirement for Iron Deposit?", "Iron Deposit", "Mining", true},
		{"Can I mine Silver Vein with 70 mining?", "Silver Vein", "Mining", true},
		{"What is the herbalism requirement for Earthroot?", "Earthroot", "Herbalism", true},
		{"Briarthorn skill requirement?", "Briarthorn", "Herbalism", false},
		{"Which skill picks Silverleaf?", "Silverleaf", "Herbalism", false},
		{"What does Copper Vein need to mine?", "Copper Vein", "Mining", false},
	} {
		want := ohNodeSkill(t, tc.node)
		facts := ohFacts(tc.q)
		line := dpLine(facts, "- "+tc.node+":")
		bad := ""
		if !strings.Contains(line, fmt.Sprintf("needs %s %d", tc.prof, want)) {
			bad = fmt.Sprintf("the line lacks %s %d", tc.prof, want)
		} else if g := ask.GuideLookup(tc.q); !g {
			bad = "guide lookup is off, want on"
		}
		out = append(out, prRow(tc.q, pcCut(line, 170), fmt.Sprintf("%s %d (the node row's lowest skill); a guide page may be read", tc.prof, want), ohNodeSrc, tc.before, bad))
	}
	finish(t, "ore-herb-node-rows", "Offline ore and herb skill: the node table's own rows in other words", out)
}

func TestOfflineBenchmarkOreHerbGuideNodes(t *testing.T) {
	ohRun(t, "ore-herb-guide-nodes", "Offline ore and herb skill: nodes only the Forever guide route names, and ones no row holds", []mxCase{
		{q: "Can I mine Mithril at 150?", want: []string{"Mithril Ore", "Mining 175 to 245"}, guide: 1, game: "Mithril Ore is mined from skill 175", src: ohGuideSrc, data: "the guide step gives a range and no skill note for Mithril Ore", before: true},
		{q: "What is the mining requirement for Truesilver Vein?", want: []string{"Truesilver Ore", "Mining 175 to 245"}, guide: 1, game: "Truesilver is mined from skill 230", src: ohGuideSrc, data: "the guide step gives a range and no skill note for Truesilver", before: true},
		{q: "Herbalism requirement for Wild Steelbloom", want: []string{"Wild Steelbloom", "Herbalism 115 to 170"}, guide: 1, game: "Wild Steelbloom is picked from skill 115", src: ohGuideSrc, data: "the guide step gives a range and no skill note for Wild Steelbloom", before: true},
		{q: "Is Liferoot picked at skill 150?", want: []string{"Liferoot", "its note says it needs Herbalism 150"}, guide: 1, game: "Liferoot is picked from skill 150", src: ohGuideSrc},
		{q: "At what herbalism skill do I get Khadgar's Whisker?", want: []string{"Khadgar's Whisker", "its note says it needs Herbalism 185"}, guide: 1, game: "Khadgar's Whisker is picked from skill 185", src: ohGuideSrc},
		{q: "What skill requirement for Ghost Mushroom?", want: []string{"Ghost Mushroom", "its note says it needs Herbalism 245"}, guide: 1, game: "Ghost Mushroom is picked from skill 245", src: ohGuideSrc},
		{q: "At what skill can I mine Dark Iron Deposit?", want: []string{"Dark Iron Ore: the node table has no row"}, not: []string{"Iron Deposit: needs Mining 125"}, guide: 1, game: "Dark Iron is an ore of its own, mined at a far higher skill than Iron", src: ohGuideSrc, data: "neither the node table nor the guide route holds Dark Iron", before: true},
		{q: "What do I need to mine Small Obsidian Chunk?", want: []string{"small obsidian chunk: the node table"}, not: []string{"Copper Vein", "Tin Vein"}, guide: 1, game: "an obsidian chunk is a node of its own", src: ohGuideSrc, data: "neither the node table nor the guide route holds an obsidian chunk", before: true},
		{q: "Mining skill needed for Large Obsidian Chunk", want: []string{"large obsidian chunk: the node table"}, not: []string{"Copper Vein", "Tin Vein"}, guide: 1, game: "an obsidian chunk is a node of its own", src: ohGuideSrc, data: "neither the node table nor the guide route holds an obsidian chunk", before: true},
		{q: "Which herbs can I pick at herbalism 100?", want: []string{"At Herbalism 100: can gather Peacebloom, Silverleaf, Earthroot, Briarthorn", "only the nodes listed here"}, guide: 1, game: "Mageroyal, Stranglekelp and Bruiseweed are also picked by 100", src: ohNodeSrc, data: "the node table holds four herbs"},
	})
}

// ohRun checks each case against ohFacts.
func ohRun(t *testing.T, area, title string, cases []mxCase) {
	t.Helper()
	mxRunWith(t, ohFacts, area, title, cases)
}

func TestOfflineBenchmarkSmeltRecipesInOtherWords(t *testing.T) {
	sgRun(t, "smelt-other-words", "Offline smelting: the recipe row of a bar asked in other words", ohSmeltSrc, "Mining", []sgCase{
		{"Smelt Truesilver skill", "Smelt Truesilver", true},
		{"Smelt Mithril needs what?", "Smelt Mithril", true},
		{"What does Smelt Mithril need in mining skill?", "Smelt Mithril", false},
		{"What ore makes Bronze Bar?", "Smelt Bronze", true},
		{"At what skill do I learn Smelt Thorium?", "Smelt Thorium", false},
		{"What do I need to smelt Steel Bar?", "Smelt Steel", false},
		{"How do I smelt Dark Iron Bar?", "Smelt Dark Iron", false},
		{"What does Smelt Elementium need?", "Smelt Elementium", false},
	})
}

func TestOfflineBenchmarkSmeltNoNodeLine(t *testing.T) {
	ohRun(t, "smelt-no-node-line", "Offline smelting: a question about the bar is no question about the node", []mxCase{
		{q: "What mining skill is needed to smelt Tin?", want: []string{"Smelt Tin: Mining recipe"}, not: []string{"Tin Vein: needs Mining 65"}, game: "the recipe's skill, not the vein's", src: ohSmeltSrc, before: true},
		{q: "What does Smelt Mithril need in mining skill?", want: []string{"Smelt Mithril: Mining recipe"}, not: []string{"gives no skill for it"}, game: "the recipe's skill, not the ore's", src: ohSmeltSrc, before: true},
		{q: "Can I smelt Silver at Mining 60?", want: []string{"Smelt Silver: Mining recipe"}, not: []string{"At Mining 60: can gather"}, game: "the recipe's skill, not the vein's", src: ohSmeltSrc, before: true},
		{q: "How many Mithril Ore for one Mithril Bar?", want: []string{"made by Mining recipe Smelt Mithril", "from 1 Mithril Ore"}, not: []string{"gives no skill for it"}, game: "one ore makes one bar", src: ohSmeltSrc, before: true},
		// a question that also asks where to mine it keeps the node line
		{q: "Where do I mine Tin Ore to smelt Bronze Bar?", want: []string{"Tin Vein: needs Mining 65"}, game: "the vein is mined where the ore is found", src: ohNodeSrc},
	})
}

func TestOfflineBenchmarkProspectingNoNodeLine(t *testing.T) {
	jc := dpJewelRows(t)
	ohRun(t, "prospecting-no-node-line", "Offline prospecting: a question about the gem is no question about the node", []mxCase{
		{q: "What does prospecting Tin Ore give?", want: []string{"Jewelcrafting and prospecting:"}, not: []string{"Tin Vein"}, guide: 1, game: "prospecting is a Jewelcrafting craft", src: ohProcSrc, before: true},
		{q: "What skill do I need to prospect Thorium Ore?", want: []string{"Jewelcrafting and prospecting:"}, not: []string{"Thorium Ore: the node table"}, guide: 1, game: "prospecting is a Jewelcrafting craft", src: ohProcSrc, before: true},
		{q: "Which ore is prospectable?", want: []string{"Jewelcrafting and prospecting:"}, not: []string{"Copper Vein"}, guide: 1, game: "prospecting is a Jewelcrafting craft", src: ohProcSrc, before: true},
		{q: "How many ore does prospecting need?", want: []string{"Jewelcrafting and prospecting:"}, not: []string{"Copper Vein"}, guide: 1, game: "prospecting is a Jewelcrafting craft", src: ohProcSrc, before: true},
		{q: "What jewelcrafting skill to prospect Mithril?", want: []string{"Jewelcrafting and prospecting:"}, not: []string{"Mithril Ore: the node table"}, guide: 1, game: "prospecting is a Jewelcrafting craft", src: ohProcSrc, before: true},
		{q: "Is jewelcrafting in vanilla?", want: []string{"holds no Jewelcrafting skill line"}, guide: 1, game: "the base game has no Jewelcrafting", src: ohProcSrc},
	})
	if jc != 0 {
		t.Errorf("the dataset holds %d Jewelcrafting recipe rows: the prospecting cases rest on none", jc)
	}
}

func TestOfflineBenchmarkDisenchantInOtherWords(t *testing.T) {
	ohRun(t, "disenchant-other-words", "Offline disenchanting: the Enchanting skill, the material and the bands in other words", []mxCase{
		{q: "What skill to disenchant a level 45 green?", want: []string{"holds no Enchanting skill needed"}, guide: 1, game: "the Enchanting skill a disenchant needs grows with item level", src: ohDESkill, data: "the dataset holds no Enchanting skill for a disenchant", before: true},
		{q: "What skill is required to disenchant?", want: []string{"holds no Enchanting skill needed"}, guide: 1, game: "the Enchanting skill a disenchant needs grows with item level", src: ohDESkill, data: "the dataset holds no Enchanting skill for a disenchant", before: true},
		{q: "What does disenchanting need?", want: []string{"holds no Enchanting skill needed"}, guide: 1, game: "an Enchanting skill that grows with item level", src: ohDESkill, data: "the dataset holds no Enchanting skill for a disenchant", before: true},
		{q: "What enchanting skill do I need to disenchant green items?", want: []string{"holds no Enchanting skill needed"}, guide: 1, game: "an Enchanting skill that grows with item level", src: ohDESkill, data: "the dataset holds no Enchanting skill for a disenchant"},
		{q: "Where do I get Soul Dust?", want: []string{"Soul Dust: a disenchant material"}, game: "Soul Dust comes from disenchanting uncommon armor and weapons", src: ohDESrc, before: true},
		{q: "What does Strange Dust come from?", want: []string{"Strange Dust: a disenchant material"}, game: "Strange Dust comes from disenchanting low level uncommon armor and weapons", src: ohDESrc, before: true},
		{q: "What does a green armor disenchant into at item level 30?", want: []string{"uncommon armor of item level 30: disenchanting gives Soul Dust"}, game: "green armor of item level 30 gives dust", src: ohDESrc},
		{q: "Can I disenchant a [Green Silk Armor] at enchanting 1?", want: []string{"Green Silk Armor: can be disenchanted (uncommon armor, item level 33)", "Soul Dust 83%"}, game: "a green armor item disenchants", src: ohDESrc},
		{q: "Can I disenchant a gray item?", want: []string{"only uncommon or better armor and weapons can be disenchanted"}, game: "a gray or white item cannot be disenchanted", src: ohDESrc},
		{q: "Can I disenchant a white weapon?", want: []string{"only uncommon or better armor and weapons can be disenchanted"}, game: "a gray or white item cannot be disenchanted", src: ohDESrc},
		{q: "What does a level 55 blue weapon disenchant into?", want: []string{"cover uncommon armor (item level 5 to 45), uncommon weapon (item level 5 to 15) and nothing else"}, game: "a blue weapon disenchants into shards", src: ohDESrc, data: "the dataset's bands stop at uncommon armor of item level 45 and weapons of 15"},
	})
}

// ohSkin is the skill the game's table gives a creature of the level: 5 a level from level 20, 10 at level 11 and 10 more a level below, none at level 10 and under.
func ohSkin(level int) string {
	switch {
	case level >= 20:
		return fmt.Sprintf("needs Skinning %d", level*5)
	case level >= 11:
		return fmt.Sprintf("needs Skinning %d", (level-10)*10)
	}
	return "state none"
}

func TestOfflineBenchmarkSkinningLevels(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q      string
		level  int
		before bool
	}{
		{"What is the skinning skill needed for a 50 mob?", 50, true},
		{"How much skinning do I need to skin a level 12 animal?", 12, false},
		{"What skinning skill for lvl 45 mobs?", 45, false},
		{"Skinning needed for a level 19 creature", 19, false},
		{"What skill to skin level 25 bears?", 25, false},
		{"Do I need skinning to skin a level 5 boar?", 5, false},
		{"Can I skin a level 35 mob with 150 skinning?", 35, false},
		{"What skinning skill does a 60 beast need?", 60, true},
	} {
		want := ohSkin(tc.level)
		f := ask.GatherFacts(tsStore(), tc.q)
		line := dpLine(f, fmt.Sprintf("- A level %d creature", tc.level))
		bad := ""
		if !strings.Contains(line, want) {
			bad = "the line lacks " + want
		}
		out = append(out, prRow(tc.q, pcCut(line, 150), fmt.Sprintf("level %d: %s", tc.level, want), ohSkinSrc, tc.before, bad))
	}
	finish(t, "skinning-levels", "Offline skinning: the skill a creature's level needs, in other words", out)
}

func TestOfflineBenchmarkLockboxSkill(t *testing.T) {
	ohRun(t, "lockbox-skill", "Offline lockboxes: the lockpicking skill of a box, in other words", []mxCase{
		{q: "What lockpicking skill does a Thorium Lockbox need?", want: []string{"Lockpicking:", "no lock table"}, guide: 1, game: "each lockbox has a lockpicking skill", src: ohLockSrc, data: "the dataset holds no lock table or lockbox skill"},
		{q: "What does a Battered Junkbox need?", want: []string{"Lockpicking:"}, guide: 1, game: "each junkbox has a lockpicking skill", src: ohLockSrc, data: "the dataset holds no lock table or lockbox skill"},
		{q: "Which lockbox needs lockpicking 175?", want: []string{"Lockpicking:"}, guide: 1, game: "a lockbox is opened at its skill", src: ohLockSrc, data: "the dataset holds no lock table or lockbox skill"},
		{q: "What can a rogue with 150 lockpicking open?", want: []string{"Lockpicking:"}, guide: 1, game: "a rogue opens a box at or below their skill", src: ohLockSrc, data: "the dataset holds no lock table or lockbox skill"},
		{q: "At what level does a rogue learn Pick Lock?", want: []string{"no Pick Lock spell row"}, guide: 1, game: "Pick Lock is a rogue spell learned at a level", src: ohLockSrc, data: "the dataset holds no Pick Lock spell row"},
		{q: "What lockpicking skill does a Sturdy Locked Chest need?", want: []string{"Lockpicking:"}, guide: 1, game: "a locked chest has a skill", src: ohLockSrc, data: "the dataset holds no lock table"},
		// a gathering question names no lockbox
		{q: "What skill do I need to mine Iron Deposit?", want: []string{"Iron Deposit: needs Mining 125"}, not: []string{"Lockpicking:"}, game: "a vein, not a box", src: ohNodeSrc},
	})
}
