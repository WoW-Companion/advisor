package gather

import (
	"fmt"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The zones of the dataset's own gathering_nodes, for the answer when no QuestieDB node is loaded: the dataset names the zones of each
// ore and herb node it holds (with the skill it needs), though no coordinates, so a player without Questie is told those zones and not that
// no spot is known.

// maxDatasetZones is how many zones a dataset answer lists: the table ranks its zones by how many players reported them, and holds
// no coordinates to choose a few by.
const maxDatasetZones = 6

// dataNode is a node of the dataset with its lowest skill and the zones it was reported in (the report count of each).
type dataNode struct {
	id    int64
	name  string
	kind  string
	skill int
	zones map[string]int
}

// datasetNodeList are the dataset's nodes grouped by node id, in name order; none without a table.
func (g *Gatherer) datasetNodeList() []*dataNode {
	if g == nil || g.ds == nil {
		return nil
	}
	rows, _ := g.ds.Filter("gathering_nodes", store.Range{Column: "node_id"})
	by := map[string]*dataNode{}
	var order []string
	// A row of a node the dataset holds under another language's name has no skill: it is the same node (the same id), so its zone belongs to the node that has one.
	owner := map[int64]string{}
	for _, r := range rows {
		if i64(r["skill_required"]) > 0 && str(r["name"]) != "" {
			owner[i64(r["node_id"])] = str(r["name"])
		}
	}
	for _, r := range rows {
		name, kind := str(r["name"]), kindOfProfession(str(r["profession"]))
		if own, ok := owner[i64(r["node_id"])]; ok && i64(r["skill_required"]) <= 0 {
			name = own
		}
		if name == "" || kind == "" {
			continue
		}
		key := strings.ToLower(kind + "/" + name)
		n := by[key]
		if n == nil {
			n = &dataNode{id: i64(r["node_id"]), name: name, kind: kind, zones: map[string]int{}}
			by[key] = n
			order = append(order, key)
		}
		if s := int(i64(r["skill_required"])); s > 0 && (n.skill == 0 || s < n.skill) {
			n.skill = s
		}
		if z := str(r["zone_name"]); z != "" {
			n.zones[z] += int(i64(r["reporters"])) + 1
		}
	}
	sort.Strings(order)
	out := make([]*dataNode, 0, len(order))
	for _, k := range order {
		if by[k].skill > 0 { // a node with no skill is a localized or partial row: the facts leave it out too
			out = append(out, by[k])
		}
	}
	return out
}

// yieldNodes are the ids of the nodes the dataset says yield an item whose name holds the query or is held in it, with the first such item's
// name (the exact one first).
func (g *Gatherer) yieldNodes(q string) (map[int64]bool, string) {
	items, _ := g.ds.SearchName("items", q, 8)
	ids := map[int64]string{}
	name, exact := "", false
	for _, it := range items {
		low := strings.ToLower(str(it["name"]))
		if low == "" || !strings.Contains(low, q) && !strings.Contains(q, low) {
			continue
		}
		ids[i64(it["id"])] = str(it["name"])
		if name == "" || !exact && low == q {
			name, exact = str(it["name"]), low == q
		}
	}
	nodes := map[int64]bool{}
	if len(ids) == 0 {
		return nodes, ""
	}
	rows, _ := g.ds.Filter("gathering_yields", store.Range{Column: "node_id"})
	for _, r := range rows {
		if _, ok := ids[i64(r["item_id"])]; ok {
			nodes[i64(r["node_id"])] = true
		}
	}
	return nodes, name
}

// dataZones are the zones the nodes were reported in, the character's own first, then the most reported, up to maxDatasetZones.
func dataZones(c character.Character, nodes []*dataNode) []Zone {
	own := whereOf(c).Zone
	count := map[string]int{}
	names := map[string][]string{}
	skill := map[string]int{}
	for _, n := range nodes {
		for z, k := range n.zones {
			count[z] += k
			names[z] = append(names[z], n.name)
			if n.skill > 0 && (skill[z] == 0 || n.skill < skill[z]) {
				skill[z] = n.skill
			}
		}
	}
	var out []Zone
	for z := range count {
		sort.Strings(names[z])
		out = append(out, Zone{Zone: z, Here: own != "" && strings.EqualFold(z, own), Nodes: dedupe(names[z]), Skill: skill[z]})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Here != b.Here {
			return a.Here
		}
		if count[a.Zone] != count[b.Zone] {
			return count[a.Zone] > count[b.Zone]
		}
		return a.Zone < b.Zone
	})
	return out[:min(maxDatasetZones, len(out))]
}

func dedupe(s []string) []string {
	var out []string
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

// datasetNote says where the zones come from and what they lack.
const datasetNote = "the game data's zones, no coordinates"

// datasetFind is Find from the dataset's nodes: the zones of the nodes whose name, or an item they yield, is the item asked for.
func (g *Gatherer) datasetFind(c character.Character, item, verb string) (Result, bool) {
	q := strings.ToLower(strings.TrimSpace(item))
	nodes := g.datasetNodeList()
	if q == "" || len(nodes) == 0 {
		return Result{}, false
	}
	kinds := verbKinds(verb)
	byYield, yname := g.yieldNodes(q)
	var hit []*dataNode
	name := yname
	for _, n := range nodes {
		if !inKinds(n.kind, kinds) {
			continue
		}
		low := strings.ToLower(n.name)
		if byYield[n.id] || strings.Contains(low, q) || strings.Contains(q, low) {
			hit = append(hit, n)
			if name == "" {
				name = n.name
			}
		}
	}
	if len(hit) == 0 {
		return Result{}, false
	}
	res := Result{Query: strings.TrimSpace(item), Item: name, Kind: hit[0].kind, Zones: dataZones(c, hit)}
	if len(res.Zones) == 0 {
		return Result{}, false
	}
	res.Text = zonesTextMarked(verbPhrase(res.Kind)+" "+name, res.Zones, datasetNote)
	return res, true
}

// datasetLevel is ForLevel from the dataset's nodes: the zones of the nodes the skill reaches, the best of them those within 50 points under it.
func (g *Gatherer) datasetLevel(c character.Character, kind string, rank int) (Result, bool) {
	var ok []*dataNode
	top := 0
	for _, n := range g.datasetNodeList() {
		if n.kind == kind && n.skill <= rank {
			ok = append(ok, n)
			top = max(top, n.skill)
		}
	}
	var good []*dataNode
	for _, n := range ok {
		if n.skill >= max(rank-50, 0) {
			good = append(good, n)
		}
	}
	if len(good) == 0 {
		for _, n := range ok {
			if n.skill == top {
				good = append(good, n)
			}
		}
	}
	zs := dataZones(c, good)
	if len(zs) == 0 {
		return Result{}, false
	}
	sk := skillName(kind)
	return Result{Kind: kind, Skill: rank, Zones: zs, Text: zonesTextMarked(fmt.Sprintf("At %s %d", sk, rank), zs, datasetNote)}, true
}
