package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline gathering and crafting-material chain benchmark: what the advisor puts before the model when a player asks at what skill an ore is mined or a herb picked and in which zones, what a node
// gives besides the ore, which ore a bar is smelted from at what skill and whether smelting gives anything else, what skill a creature's level needs to skin and which creatures the guide skins at a skill,
// and which base materials the Engineering, Tailoring and Leatherworking skill-up steps take, beside the dataset's rows (gathering_nodes, gathering_yields, recipes, recipe_reagents, profession_routes, the
// wow-professions.com Forever guide's steps and notes), with no network and no browser. The reference of each case is worked out here from the tables, never through the advisor, and holds no figure from
// memory: where the dataset holds no value (a node the table has no row for, a creature's leather, a smelt's learn skill the data calls an estimate) the case checks that the advisor says the data has none,
// and the difference is the dataset's, marked "(data)". A row marked "before" gave the model a wrong line, a partial one or none before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	gcNodeSrc  = "dataset gathering_nodes (name, skill_required, zone_name; the rows of one node_id are one node, whatever language its name is in)"
	gcGuideSrc = "dataset profession_routes (Forever guide gather steps: skill_from, skill_to, notes \"X needs skill N\")"
	gcNoneSrc  = "dataset gathering_nodes and profession_routes hold no skill for it"
	gcYieldSrc = "dataset gathering_yields (item_id, min_count, max_count, windows per node_id), items"
	gcSmeltSrc = "dataset recipes (Mining smelts: creates_item_id, learn_skill, learn_skill_source), recipe_reagents, items; profession_routes (the guide's smelt steps)"
	gcSkinSrc  = "dataset profession_notes (rules, skinning) and profession_routes (the guide's Skinning steps: notes)"
	gcMatSrc   = "dataset profession_routes (the Forever guide's steps and their materials), recipes (creates_item_id), recipe_reagents"
)

// gcFacts is every facts line the advisor adds for a gathering, smelting or crafting question, in the order the ask path adds them, for a character with the profession at the skill.
func gcFacts(prof string, skill int) func(string) string {
	return func(q string) string {
		ds, c := tsStore(), plChar(prof, skill)
		var parts []string
		for _, f := range []string{ask.ProfessionPlanFacts(c, ds, q), ask.LimitFacts(q), ask.GatherFacts(ds, q), ask.MaterialUseFacts(ds, q)} {
			if f != "" {
				parts = append(parts, f)
			}
		}
		return strings.Join(parts, "\n")
	}
}

// gcNode is a node as the table holds it: the name and skill of the rows that have one, every zone of every row of the same node id.
type gcNode struct {
	name, prof string
	skill      int
	ids        map[int64]bool
	zones      []string
}

// gcNodes reads gathering_nodes by node id: a row with no skill (the node under another language's name) belongs to the node its id names.
func gcNodes(t *testing.T) map[string]*gcNode {
	t.Helper()
	rows, err := tsStore().Filter("gathering_nodes", store.Range{Column: "node_id"})
	if err != nil || len(rows) == 0 {
		t.Fatalf("gathering_nodes: no rows (%v)", err)
	}
	byID := map[int64]*gcNode{}
	out := map[string]*gcNode{}
	for _, r := range rows {
		if s := int(num(r["skill_required"])); s > 0 && text(r["name"]) != "" {
			n := out[text(r["name"])]
			if n == nil {
				n = &gcNode{name: text(r["name"]), prof: text(r["profession"]), skill: s, ids: map[int64]bool{}}
				out[n.name] = n
			}
			n.skill = min(n.skill, s)
			n.ids[num(r["node_id"])] = true
			byID[num(r["node_id"])] = n
		}
	}
	seen := map[string]bool{}
	for _, r := range rows {
		n := byID[num(r["node_id"])]
		if z := text(r["zone_name"]); n != nil && z != "" && !seen[n.name+"/"+z] {
			seen[n.name+"/"+z] = true
			n.zones = append(n.zones, z)
		}
	}
	for _, n := range out {
		sort.Strings(n.zones)
	}
	return out
}

// gcLine is the node's line as the table gives it: the skill and the first six zones, then how many more.
func gcLine(t *testing.T, name string) string {
	t.Helper()
	n := gcNodes(t)[name]
	if n == nil {
		t.Fatalf("gathering_nodes: no row for %q", name)
	}
	zones, more := n.zones, ""
	if len(zones) > 6 {
		zones, more = zones[:6], fmt.Sprintf(" and %d more", len(n.zones)-6)
	}
	return fmt.Sprintf("- %s: needs %s %d; found in %s%s", n.name, n.prof, n.skill, strings.Join(zones, ", "), more)
}

// gcRef is the reference of a node case: the skill and the zones from the table.
func gcRef(t *testing.T, name string) string {
	n := gcNodes(t)[name]
	return fmt.Sprintf("%s: %s %d; zones %s", name, n.prof, n.skill, strings.Join(n.zones, ", "))
}

// gcNoteSkill is the skill a guide step's note gives the node ("Kingsblood needs skill 125, Liferoot 150"), 0 when no note does.
func gcNoteSkill(t *testing.T, prof, node string) int {
	t.Helper()
	for _, r := range tsRows(t, "profession_routes", "profession", prof) {
		for _, part := range strings.Split(text(r["notes"]), ";") {
			part = strings.TrimSpace(part)
			if i := strings.Index(part, " needs skill "); i > 0 && strings.HasPrefix(part, node) {
				var n int
				fmt.Sscanf(part[i+len(" needs skill "):], "%d", &n)
				return n
			}
			for _, seg := range strings.Split(part, ", ") {
				if strings.HasPrefix(seg, node+" ") {
					var n int
					if _, err := fmt.Sscanf(seg[len(node)+1:], "%d", &n); err == nil {
						return n
					}
				}
			}
		}
	}
	return 0
}

// TestOfflineBenchmarkGatherChainNodeSkill: the skill the table holds for an ore or herb is the skill the advisor gives, with the zones of every row of the node.
func TestOfflineBenchmarkGatherChainNodeSkill(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, node, prof string
		before        bool
	}{
		{"What mining skill do I need for Copper Vein?", "Copper Vein", "Mining", false},
		{"At what mining skill can I mine Tin?", "Tin Vein", "Mining", false},
		{"What skill does Silver Vein need?", "Silver Vein", "Mining", false},
		{"How much mining for Iron Deposit?", "Iron Deposit", "Mining", true},
		{"What herbalism skill do I need for Peacebloom?", "Peacebloom", "Herbalism", true},
		{"At what herbalism skill do I pick Earthroot?", "Earthroot", "Herbalism", false},
		{"What skill is needed for Briarthorn?", "Briarthorn", "Herbalism", false},
	} {
		cases = append(cases, ckCase{q: c.q, ref: gcRef(t, c.node), src: gcNodeSrc, facts: gcFacts(c.prof, 1), want: []string{gcLine(t, c.node)}, before: c.before})
	}
	ckRun(t, "gatherchain-node-skill", "Offline ore and herb skill: the node table's skill and every zone of the node", cases)
}

// TestOfflineBenchmarkGatherChainGuideSkill: an ore or herb with no node row has the skill the guide's step note gives it, or the advisor says the data has none.
func TestOfflineBenchmarkGatherChainGuideSkill(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, node, prof, item string
	}{
		{"At what herbalism skill do I pick Stranglekelp?", "Stranglekelp", "Herbalism", ""},
		{"Is Kingsblood picked at herbalism 125?", "Kingsblood", "Herbalism", ""},
		{"What skill does Liferoot need?", "Liferoot", "Herbalism", ""},
		{"What herbalism for Khadgar's Whisker?", "Khadgar's Whisker", "Herbalism", ""},
		{"Can I pick Ghost Mushroom at 245 herbalism?", "Ghost Mushroom", "Herbalism", ""},
	} {
		n := gcNoteSkill(t, c.prof, c.node)
		if n == 0 {
			t.Fatalf("profession_routes: no note gives %s a skill", c.node)
		}
		cases = append(cases, ckCase{q: c.q, ref: fmt.Sprintf("%s: guide note \"needs skill %d\"", c.node, n), src: gcGuideSrc, facts: gcFacts(c.prof, 1), want: []string{c.node + ": the node table has no row for it", fmt.Sprintf("its note says it needs Herbalism %d", n)}})
	}
	// the data holds no skill for these: the advisor must say so and name no figure
	for _, c := range []struct{ q, node, prof string }{
		{"What mining skill does Gold Vein need?", "Gold Ore", "Mining"},
		{"What skill do I need to mine Thorium?", "Thorium Ore", "Mining"},
		{"At what herbalism skill can I pick Mageroyal?", "Mageroyal", "Herbalism"},
		{"What skill do I need for Fadeleaf?", "Fadeleaf", "Herbalism"},
	} {
		cases = append(cases, ckCase{q: c.q, ref: c.node + ": no node row and no guide note gives a skill", src: gcNoneSrc, facts: gcFacts(c.prof, 1),
			want: []string{c.node + ": the node table has no row for it", "gives no skill for it, so state none"}, dataNote: "the dataset holds no skill for " + c.node})
	}
	cases = append(cases, ckCase{q: "What skill is needed to pick Black Lotus?", ref: "Black Lotus: neither the node table nor the guide route holds it", src: gcNoneSrc, facts: gcFacts("Herbalism", 1),
		want: []string{"black lotus: the node table and the wow-professions guide route hold no row for it, so state no skill or zone for it"}, dataNote: "the dataset holds no row for Black Lotus"})
	ckRun(t, "gatherchain-guide-skill", "Offline ore and herb skill: the guide's note, or the data's none", cases)
}

// gcCanLine is the table's own "At Mining 100: can gather ...; not yet ..." line: the listed nodes of the profession, lowest skill first.
func gcCanLine(t *testing.T, prof string, skill int) string {
	var all []*gcNode
	for _, n := range gcNodes(t) {
		if n.prof == prof {
			all = append(all, n)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].skill != all[j].skill {
			return all[i].skill < all[j].skill
		}
		return all[i].name < all[j].name
	})
	var can, not []string
	for _, n := range all {
		if n.skill <= skill {
			can = append(can, n.name)
		} else {
			not = append(not, fmt.Sprintf("%s (needs %d)", n.name, n.skill))
		}
	}
	line := fmt.Sprintf("At %s %d: can gather %s", prof, skill, strings.Join(can, ", "))
	if len(not) > 0 {
		line += "; not yet " + strings.Join(not, ", ")
	}
	return line + "."
}

// TestOfflineBenchmarkGatherChainZonesAtSkill: where a node is found and what a skill reaches, from every row of the node.
func TestOfflineBenchmarkGatherChainZonesAtSkill(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, node, prof string
		before        bool
	}{
		{"Where do I find Peacebloom?", "Peacebloom", "Herbalism", true},
		{"Which zones have Silverleaf?", "Silverleaf", "Herbalism", true},
		{"Where can I mine Iron Deposits?", "Iron Deposit", "Mining", true},
		{"Where can I mine Copper Ore at skill 1?", "Copper Vein", "Mining", false},
		{"Where do I mine Silver?", "Silver Vein", "Mining", false},
		{"Where do I pick Briarthorn?", "Briarthorn", "Herbalism", false},
	} {
		cases = append(cases, ckCase{q: c.q, ref: gcRef(t, c.node), src: gcNodeSrc, facts: gcFacts(c.prof, 1), want: []string{gcLine(t, c.node)}, before: c.before})
	}
	for _, c := range []struct {
		q, prof string
		skill   int
	}{
		{"What can I mine with 100 mining?", "Mining", 100},
		{"What herbs can I pick at 60 herbalism?", "Herbalism", 60},
	} {
		line := gcCanLine(t, c.prof, c.skill)
		cases = append(cases, ckCase{q: c.q, ref: line, src: gcNodeSrc, facts: gcFacts(c.prof, c.skill), want: []string{line}})
	}
	ckRun(t, "gatherchain-zones", "Offline ore and herb zones: every zone of the node, and what a skill reaches", cases)
}

// gcYield is the items a node gives as "Name (n)" or "Name (lo to hi)", from the yield rows of every node id of the node, the most seen first.
func gcYield(t *testing.T, name string, take int) []string {
	t.Helper()
	n := gcNodes(t)[name]
	rows, err := tsStore().Filter("gathering_yields", store.Range{Column: "node_id"})
	if err != nil {
		t.Fatal(err)
	}
	seen, lo, hi := map[int64]int64{}, map[int64]int64{}, map[int64]int64{}
	for _, r := range rows {
		if !n.ids[num(r["node_id"])] {
			continue
		}
		id := num(r["item_id"])
		seen[id] += num(r["windows"])
		hi[id] = max(hi[id], num(r["max_count"]))
		if lo[id] == 0 || num(r["min_count"]) < lo[id] {
			lo[id] = num(r["min_count"])
		}
	}
	var ids []int64
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if seen[ids[i]] != seen[ids[j]] {
			return seen[ids[i]] > seen[ids[j]]
		}
		return ids[i] < ids[j]
	})
	var out []string
	for _, id := range ids[:min(take, len(ids))] {
		it, err := tsStore().Get("items", id)
		if err != nil {
			t.Fatalf("items %d: %v", id, err)
		}
		c := fmt.Sprint(lo[id])
		if hi[id] != lo[id] {
			c = fmt.Sprintf("%d to %d", lo[id], hi[id])
		}
		out = append(out, fmt.Sprintf("%s (%s)", text(it["name"]), c))
	}
	return out
}

// TestOfflineBenchmarkGatherChainNodeYields: what a vein or herb gives besides the ore is what the yield rows hold, with the count a pick gave; before the fix the advisor gave the node's skill and zones only.
func TestOfflineBenchmarkGatherChainNodeYields(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct{ q, node, prof string }{
		{"What does a Tin Vein give?", "Tin Vein", "Mining"},
		{"What drops from a Copper Vein besides ore?", "Copper Vein", "Mining"},
		{"What do I get from mining Iron Deposit?", "Iron Deposit", "Mining"},
		{"Does Silver Vein give any stone?", "Silver Vein", "Mining"},
		{"What does Earthroot give when picked?", "Earthroot", "Herbalism"},
	} {
		y := gcYield(t, c.node, 3)
		cases = append(cases, ckCase{q: c.q, ref: c.node + " yields: " + strings.Join(y, ", "), src: gcYieldSrc, facts: gcFacts(c.prof, 1), want: y, before: true})
	}
	ckRun(t, "gatherchain-node-yields", "Offline ore and herb nodes: what a node gives besides the ore or herb", cases)
}

// gcSmelt is the table's smelt: the recipe's skill and whether it is an estimate, the bar and the ore, and the guide's range for it.
func gcSmelt(t *testing.T, name string, byItem bool) (want []string, ref string) {
	t.Helper()
	rows := tsRows(t, "recipes", "name", name)
	var rec store.Row
	for _, r := range rows {
		if text(r["skill_line_name"]) == "Mining" {
			rec = r
		}
	}
	if rec == nil {
		t.Fatalf("recipes: no Mining row %q", name)
	}
	bar, err := tsStore().Get("items", num(rec["creates_item_id"]))
	if err != nil {
		t.Fatal(err)
	}
	var mats []string
	for _, r := range tsRows(t, "recipe_reagents", "spell_id", num(rec["spell_id"])) {
		it, err := tsStore().Get("items", num(r["reagent_item_id"]))
		if err != nil {
			t.Fatal(err)
		}
		mats = append(mats, fmt.Sprintf("%d %s", num(r["count"]), text(it["name"])))
	}
	sort.Strings(mats) // the advisor lists a recipe's materials in name order
	est := ""
	if text(rec["learn_skill_source"]) == "estimate" {
		est = ", the data's own estimate"
	}
	head := fmt.Sprintf("- %s: Mining recipe (skill %d%s); it makes %s from %s", name, num(rec["learn_skill"]), est, text(bar["name"]), strings.Join(mats, ", "))
	if byItem { // a question that names the bar, not the recipe, gets the bar's line: the recipe that makes it
		head = fmt.Sprintf("it is made by Mining recipe %s (skill %d%s) from %s", name, num(rec["learn_skill"]), est, strings.Join(mats, ", "))
	}
	want = []string{head}
	ref = fmt.Sprintf("%s: learn skill %d%s; makes %s from %s", name, num(rec["learn_skill"]), est, text(bar["name"]), strings.Join(mats, ", "))
	for _, r := range tsRows(t, "profession_routes", "profession", "Mining") {
		if text(r["recipe_name"]) == name && num(r["skill_to"]) > num(r["skill_from"]) {
			g := fmt.Sprintf("the wow-professions guide smelts it at Mining %d to %d", num(r["skill_from"]), num(r["skill_to"]))
			want = append(want, g)
			ref += "; guide step Mining " + fmt.Sprintf("%d to %d", num(r["skill_from"]), num(r["skill_to"]))
			break
		}
	}
	return want, ref
}

// gcSmeltCases are the smelt questions: the ore a bar is smelted from, its count and its skill, with the guide's range where the guide route smelts it.
func gcSmeltCases(t *testing.T) []ckCase {
	var cases []ckCase
	for _, c := range []struct {
		q, smelt string
		byItem   bool
		before   bool
	}{
		{"At what mining skill can I smelt Tin?", "Smelt Tin", false, true},
		{"What do I need to smelt Bronze Bar and at what skill?", "Smelt Bronze", false, true},
		{"What does Smelt Silver need?", "Smelt Silver", false, true},
		{"What do I smelt Iron Bar from?", "Smelt Iron", false, false},
		{"Can I smelt Gold at 150 mining?", "Smelt Gold", false, false},
		{"How do I make Steel Bar?", "Smelt Steel", true, false},
		{"What do I need to smelt Mithril?", "Smelt Mithril", false, false},
		{"What do I need to smelt Dark Iron?", "Smelt Dark Iron", false, false},
		{"What ore do I need for Thorium Bar?", "Smelt Thorium", true, false},
	} {
		want, ref := gcSmelt(t, c.smelt, c.byItem)
		cases = append(cases, ckCase{q: c.q, ref: ref, src: gcSmeltSrc, facts: gcFacts("Mining", 1), want: want, before: c.before})
	}
	return cases
}

// The smelt questions are three tests, each within the CPU cap of a test.
func TestOfflineBenchmarkGatherChainSmeltsA(t *testing.T) {
	ckRun(t, "gatherchain-smelts-a", "Offline smelting: the ore, the bar, the skill and the guide's range (copper to silver)", gcSmeltCases(t)[:3])
}

func TestOfflineBenchmarkGatherChainSmeltsB(t *testing.T) {
	ckRun(t, "gatherchain-smelts-b", "Offline smelting: the ore, the bar, the skill and the guide's range (iron to steel)", gcSmeltCases(t)[3:6])
}

func TestOfflineBenchmarkGatherChainSmeltsC(t *testing.T) {
	ckRun(t, "gatherchain-smelts-c", "Offline smelting: the ore, the bar, the skill and the guide's range (mithril to thorium)", gcSmeltCases(t)[6:])
}

// gcSmeltOreCases are the questions for the ore a bar takes, in the words a player uses, and the smelting byproduct questions: the recipe rows make the bar and no second item.
func gcSmeltOreCases(t *testing.T) []ckCase {
	silver, _ := gcSmelt(t, "Smelt Silver", false)
	iron, _ := gcSmelt(t, "Smelt Iron", false)
	return []ckCase{
		{q: "What ore for Silver Bar?", ref: "Smelt Silver makes Silver Bar from 1 Silver Ore", src: gcSmeltSrc, facts: gcFacts("Mining", 1), want: []string{"it is made by Mining recipe Smelt Silver", "from 1 Silver Ore"}, before: true},
		{q: "Which ore do I need for Mithril Bar?", ref: "Smelt Mithril makes Mithril Bar from 1 Mithril Ore", src: gcSmeltSrc, facts: gcFacts("Mining", 1), want: []string{"it is made by Mining recipe Smelt Mithril", "from 1 Mithril Ore"}},
		{q: "Does smelting Iron give anything extra?", ref: "the Mining smelt rows make one item, the bar: " + strings.Join(iron, "; "), src: gcSmeltSrc, facts: gcFacts("Mining", 1),
			want: []string{"Smelting byproducts:", "no second item, byproduct or chance of one for any smelt", "Smelt Iron makes Iron Bar from 1 Iron Ore"}, before: true},
		{q: "Does smelting give a byproduct?", ref: "the Mining smelt rows make one item, the bar", src: gcSmeltSrc, facts: gcFacts("Mining", 1), want: []string{"Smelting byproducts:", "say it gives the bar only"}, before: true},
		{q: "Do I get any gems when I smelt silver?", ref: "the Mining smelt rows make one item, the bar: " + strings.Join(silver, "; "), src: gcSmeltSrc, facts: gcFacts("Mining", 1), want: []string{"Smelting byproducts:", "Smelt Silver makes Silver Bar from 1 Silver Ore"}, before: true},
	}
}

func TestOfflineBenchmarkGatherChainSmeltOreA(t *testing.T) {
	ckRun(t, "gatherchain-smelt-ore-a", "Offline smelting: the ore for a bar in a player's words", gcSmeltOreCases(t)[:2])
}

func TestOfflineBenchmarkGatherChainSmeltByproducts(t *testing.T) {
	ckRun(t, "gatherchain-smelt-byproducts", "Offline smelting: what else smelting gives", gcSmeltOreCases(t)[2:])
}

// gcRouteNote is the first part of the note of the Skinning guide step that covers the skill.
func gcRouteNote(t *testing.T, skill int) string {
	t.Helper()
	for _, r := range tsRows(t, "profession_routes", "profession", "Skinning") {
		if int(num(r["skill_from"])) <= skill && skill < int(num(r["skill_to"])) {
			return strings.TrimSpace(strings.SplitN(text(r["notes"]), ";", 2)[0])
		}
	}
	t.Fatalf("profession_routes: no Skinning step covers %d", skill)
	return ""
}

// TestOfflineBenchmarkGatherChainSkinning: the skill a creature's level needs by the dataset's rule, and the creatures the guide skins at a skill.
func TestOfflineBenchmarkGatherChainSkinning(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q     string
		level int
	}{
		{"What skinning skill does a level 12 creature need?", 12},
		{"How much skinning to skin a level 17 boar?", 17},
		{"What skinning skill for a level 20 mob?", 20},
		{"What skill to skin a level 38 beast?", 38},
		{"What skinning skill does a level 60 creature need?", 60},
		{"Do I need skinning for a level 8 creature?", 8},
	} {
		want := ohSkin(c.level)
		w := fmt.Sprintf("- A level %d creature needs Skinning ", c.level)
		if want == "state none" {
			w = fmt.Sprintf("- A level %d creature: the rule gives no skill below level 11, so state none", c.level)
		} else {
			w += strings.TrimPrefix(want, "needs Skinning ") + "."
		}
		cases = append(cases, ckCase{q: c.q, ref: fmt.Sprintf("level %d: %s (five a level from 20, ten at 11 and ten more a level below)", c.level, want), src: gcSkinSrc, facts: gcFacts("Skinning", 1), want: []string{w}})
	}
	for _, c := range []struct {
		q      string
		skill  int
		before bool
	}{
		{"What should I skin at skinning 100?", 100, true},
		{"What mobs should I skin to get from 150 to 160?", 150, true},
		{"Where do I skin from 225 to 280?", 225, true},
		{"How do I level skinning from 1 to 75?", 1, false},
	} {
		note := gcRouteNote(t, c.skill)
		cases = append(cases, ckCase{q: c.q, ref: fmt.Sprintf("guide step covering Skinning %d: %s", c.skill, note), src: gcSkinSrc, facts: gcFacts("Skinning", c.skill), want: []string{"note: " + note}, before: c.before})
	}
	ckRun(t, "gatherchain-skinning", "Offline skinning: a creature's level, and the creatures the guide skins at a skill", cases)
}

// TestOfflineBenchmarkGatherChainLeather: the dataset holds no leather by creature level, so a question for the creatures that drop a leather gets no creature or level line.
func TestOfflineBenchmarkGatherChainLeather(t *testing.T) {
	var out []benchRow
	for _, q := range []string{"What level mobs drop Heavy Leather?", "Where do I get Light Leather?", "What drops Medium Leather?"} {
		got := gcFacts("Skinning", 1)(q)
		bad := ""
		if strings.Contains(strings.ToLower(got), "creature") {
			bad = "the advisor named a creature for a leather the dataset holds no creature level for: " + got
		}
		row := prRow(q, "no creature or level line; the reagent line of the leather, if any", "the dataset's loot rows for this leather are crafts and objects, with no creature level (dataset loot_sources, npcs)", "dataset loot_sources, npcs (min_level, max_level)", false, bad)
		if bad == "" {
			row.result = "differ (data): the dataset holds no creature level for a leather drop"
		}
		out = append(out, row)
	}
	finish(t, "gatherchain-leather", "Offline leather: the data holds no leather by creature level", out)
}

// gcReagents is a recipe's materials as the advisor words them after "from": "2 Linen Cloth, 1 Coarse Thread".
func gcReagents(t *testing.T, recipe string) string {
	t.Helper()
	var spell int64
	for _, r := range tsRows(t, "recipes", "name", recipe) {
		spell = num(r["spell_id"])
		break
	}
	var mats []string
	for _, r := range tsRows(t, "recipe_reagents", "spell_id", spell) {
		it, err := tsStore().Get("items", num(r["reagent_item_id"]))
		if err != nil {
			t.Fatal(err)
		}
		mats = append(mats, fmt.Sprintf("%d %s", num(r["count"]), text(it["name"])))
	}
	if len(mats) == 0 {
		t.Fatalf("recipe_reagents: no rows for %q", recipe)
	}
	sort.Strings(mats)
	return strings.Join(mats, ", ")
}

// TestOfflineBenchmarkGatherChainSkillUpMaterials: the base materials of the Engineering, Tailoring and Leatherworking steps, for the step at a skill and for a range, from the guide's rows.
func TestOfflineBenchmarkGatherChainSkillUpMaterials(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, prof string
		skill   int
		before  bool
	}{
		{"Which recipe should I make at Engineering 130?", "Engineering", 130, false},
		{"What do I craft to level Tailoring at 150?", "Tailoring", 150, false},
		{"What is the next recipe for my Leatherworking at 150?", "Leatherworking", 150, false},
		{"What should I make for Tailoring at skill 40?", "Tailoring", 40, false},
	} {
		want, ref := plOrder(t, c.prof, c.skill)
		cases = append(cases, ckCase{q: c.q, ref: ref, src: gcMatSrc, facts: plPlanFacts(c.prof, c.skill), want: want, before: c.before})
	}
	for _, c := range []struct {
		q, prof  string
		from, to int
		before   bool
	}{
		{"What materials do I need for Tailoring 1 to 100?", "Tailoring", 1, 100, true},
		{"What materials do I need for Leatherworking 1 to 100?", "Leatherworking", 1, 100, true},
		{"What do I need to get Engineering from 130 to 200?", "Engineering", 130, 200, false},
		{"How much leather to take Leatherworking from 100 to 150?", "Leatherworking", 100, 150, false},
		{"What cloth do I need for Tailoring from 150 to 200?", "Tailoring", 150, 200, false},
	} {
		want, ref := plTotal(t, c.prof, c.from, c.to)
		cases = append(cases, ckCase{q: c.q, ref: ref, src: gcMatSrc, facts: plPlanFacts(c.prof, c.from), want: want, before: c.before})
	}
	ckRun(t, "gatherchain-skillup-materials", "Offline crafting skill-ups: the materials of a step and of a range", cases)
}

// gcCraftCases are the base materials of a craft that feeds a skill-up step, from the recipe rows.
func gcCraftCases(t *testing.T) []ckCase {
	var cases []ckCase
	for _, c := range []struct{ q, recipe string }{
		{"What do I need to make a Bolt of Linen Cloth?", "Bolt of Linen Cloth"},
		{"What are the materials for Rough Blasting Powder?", "Rough Blasting Powder"},
		{"What do I need for Light Leather?", "Light Leather"},
		{"What does a Handful of Copper Bolts take?", "Handful of Copper Bolts"},
	} {
		mats := gcReagents(t, c.recipe)
		cases = append(cases, ckCase{q: c.q, ref: c.recipe + " takes " + mats, src: gcMatSrc, facts: gcFacts("Engineering", 1), want: []string{"from " + mats}})
	}
	return cases
}

func TestOfflineBenchmarkGatherChainCraftMaterialsA(t *testing.T) {
	ckRun(t, "gatherchain-craft-materials-a", "Offline crafting materials: what a skill-up craft takes (cloth and powder)", gcCraftCases(t)[:2])
}

func TestOfflineBenchmarkGatherChainCraftMaterialsB(t *testing.T) {
	ckRun(t, "gatherchain-craft-materials-b", "Offline crafting materials: what a skill-up craft takes (leather and bolts)", gcCraftCases(t)[2:])
}
