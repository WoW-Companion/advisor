package ask

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The facts for a question about gathering (ore and herb nodes, skinning, fishing) and about the skill a Cooking or First Aid recipe
// needs: what the game data holds, and a plain line where it holds nothing, so the answer states no skill from memory.

var (
	// mineWords and herbWords name the gathering professions (and what they gather) in a question about a node's skill or zones.
	mineWords = regexp.MustCompile(`(?i)\b(mining|miner|ore|ores|vein|veins|deposit|deposits)\b`)
	mineVerb  = regexp.MustCompile(`(?i)\b(mine|mines|mined|mining|miner|ore|ores|vein|veins|deposit|deposits)\b`)
	herbWords = regexp.MustCompile(`(?i)\b(herbalism|herbalist|herb|herbs|herbing)\b`)
	// nodeAsk are the words that make a bare profession name a question about its nodes.
	nodeAsk = regexp.MustCompile(`(?i)\b(skill|skills|need|needs|require|requires|required|node|nodes|zone|zones|where|level|rank|pick|picks|gather|gathers|gathering|find|farm|best|should|which|found|grow|grows|growing|located|locations?|spawn|spawns|appears?)\b|\b(?:is|are)\b[^.?!]{0,40}\b(?:in|at|on|near|around)\b`)
	// mineDo is "mine" as a verb ("to mine gold", "can I mine"): a bare "mine" is also the possessive, so it counts only after a word that
	// makes it a verb.
	mineDo = regexp.MustCompile(`(?i)\b(?:to|can|i|should|will|could|would|do|did|and|or|you|we|please) mine\b|\b(?:mines|mined)\b`)
	// shortAsk are the words that make a bare metal ("tin", "iron") a question about its vein, beside the mining verbs.
	shortAsk = regexp.MustCompile(`(?i)\b(?:find|farm|gather|gathering|dig|where)\b`)
	// skillAt reads a gathering skill out of a question: "at herbalism 50", "mining skill of 120", "100 mining", "skill 60".
	skillAt   = regexp.MustCompile(`(?i)\b(?:(mining|herbalism)(?: skill)?(?: level)?(?: of| at| is| =|:)? (\d{1,3})|(\d{1,3}) (mining|herbalism)|\bskill(?: level)?(?: of| at| is| =|:)? (\d{1,3})|\bat (\d{2,3})(?: skill)?|\b(\d{2,3}) skill)\b`)
	skinWords = regexp.MustCompile(`(?i)\b(skin|skins|skinning|skinned|skinnable)\b`)
	fishWords = regexp.MustCompile(`(?i)\b(fish|fishing|angling|angler)\b`)
	// lureAsk are the fishing lures and baits by name: a fishing question with no fishing word in it ("how much skill does a lure give?"); lureNot keeps a mob that is lured or pulled out of it.
	lureAsk   = regexp.MustCompile(`(?i)\b(?:lures?|baits?|bobbers?|(?:shiny|bright) baubles?|nightcrawlers?|fish attractors?|flesh eating worms?)\b`)
	lureNot   = regexp.MustCompile(`(?i)\b(?:mobs?|pulls?|pulling|aggro|npcs?|bosse?s?|pets?|taunt\w*|agro|adds?|packs?)\b`)
	recipeAsk = regexp.MustCompile(`(?i)\b(skill|skills|learn|learned|learning|train|trained|training|need|needs|require|requires|required|unlock|rank|when|level|make|makes|making|craft|crafts|crafting|cook|cooks|cooking|high|yet)\b`)
	// aidSourceAsk is the wider wording of where a First Aid recipe comes from: who teaches it, whether a trainer or a book, where to buy the manual. It counts only for a First Aid recipe the question names.
	aidSourceAsk = regexp.MustCompile(`(?i)\b(?:teach\w*|taught|trainers?|books?|manuals?|buy|bought|purchase\w*|sold|sells?|get|source|vendors?|where|who|recipes?)\b`)
	// recipeWhoAsk is the wording of a question for who teaches a recipe, where it is sold or whether a trainer or a book has it, for a recipe of any profession: "where do I buy the recipe for Spider Sausage".
	recipeWhoAsk = regexp.MustCompile(`(?i)\b(?:where|who|buy|bought|purchase\w*|sold|sells?|vendors?|trainers?|teach\w*|taught|books?|source)\b`)
	// bandageSkillAsk is a question for the bandage to make at a First Aid skill, with no bandage named: "which bandage should I make at first aid 150".
	bandageSkillAsk = regexp.MustCompile(`(?i)\b(?:which|what)\b[^.?!]{0,20}\bbandages?\b[^.?!]{0,40}\b(?:make|making|craft|crafting|learn|learning|train|use|using|get|next|best)\b|\bbandages?\b[^.?!]{0,40}\b(?:at|with|for|by)\s+(?:first aid\s+)?(?:skill\s+)?(?:level\s+)?\d{1,3}\b|\b(?:highest|best|top|next|latest)\b[^.?!]{0,15}\bbandages?\b`)
	bandageSkillNum = regexp.MustCompile(`(?i)\b(?:first aid(?: skill)?(?: level)?(?: of| at| is| =|:)? (\d{1,3})|(\d{1,3}) first aid|skill(?: level)?(?: of| at| is| =|:)? (\d{1,3})|(?:at|with|by) (\d{1,3}))\b`)
)

// gatherNames are the herbs and ores of the game by name alone (no skill, zone or number): a question that names one the node table and the guide route hold no row for still gets the line that
// says the data has none, so no skill or zone is named from memory.
const gatherNamesBody = `peacebloom|silverleaf|earthroot|mageroyal|briarthorn|stranglekelp|bruiseweed|wild steelbloom|grave moss|kingsblood|liferoot|fadeleaf|goldthorn|khadgar'?s whisker|wintersbite|firebloom|purple lotus|arthas'? tears|sungrass|blindweed|ghost mushroom|gromsblood|golden sansam|dreamfoil|mountain silversage|plaguebloom|icecap|black lotus|swiftthistle|incendicite|indurium|(?:small |rich )?thorium (?:veins?|ore)|(?:copper|tin|silver|gold|iron|mithril|truesilver|dark iron) (?:ore|veins?|deposits?)`

var gatherNames = regexp.MustCompile(`(?i)\b(?:` + gatherNamesBody + `)\b`)

// gatherGuideWords and gatherProfWords make a question about a node's skill or zone one a guide page may answer where the node table holds no row.
var (
	gatherGuideWords = regexp.MustCompile(`(?i)\b(?:skill|levels?|high|zones?|where|find|found|grow\w*|located|locations?|picks?|picking|gather\w*|nodes?|spawns?|needs?|needed|requires?|required|requirements?)\b|\b(?:is|are)\b[^.?!]{0,40}\b(?:in|at|on|near|around)\b|\bat (?:skill |mining |herbalism )?\d{2,3}\b|\b\d{2,3} (?:mining|herbalism)\b|\b(?:mining|herbalism) \d{2,3}\b`)
	gatherProfWords  = regexp.MustCompile(`(?i)\b(?:herbalism|mining|herbs?|veins?|ores?)\b`)
)

// gatherGuideQuestion is true for a question about the skill or the zones of an ore or herb node: the node table holds a handful of nodes, and a guide page lists the rest.
func gatherGuideQuestion(text string) bool {
	t := metalGear.ReplaceAllString(depositVerb.ReplaceAllString(strings.ToLower(text), " "), " metal-gear ")
	if thereAsk.MatchString(t) && !gatherMakeAsk.MatchString(t) && (gatherProfWords.MatchString(t) || metalIn.MatchString(t)) || metalIn.MatchString(t) && gatherGuideWords.MatchString(t) {
		return true // "which ore is in Tanaris", "is there iron in Hillsbrad", "where is copper in Durotar": a zone asked of a metal
	}
	return (gatherProfWords.MatchString(t) || mineDo.MatchString(t) || gatherNames.MatchString(t)) && (gatherGuideWords.MatchString(t) || isInAsk.MatchString(t))
}

// gatherMakeAsk is a question of what an ore or herb makes ("what ore makes Bronze", "which herbs make a Great Rage Potion"): the recipe rows answer it, no node's zone is asked.
var gatherMakeAsk = regexp.MustCompile(`\b(?:makes?|made|making|craft\w*|smelt\w*|brew\w*|recipes?)\b`)

// metalIn is a metal named beside a place ("copper in Durotar"); isInAsk is "is Silver Vein in Duskwood": a question whether a node is in a zone.
var (
	metalIn = regexp.MustCompile(`(?i)\b(?:copper|tin|silver|gold|iron|mithril|truesilver|thorium)\b (?:in|at|near|around)\b`)
	isInAsk = regexp.MustCompile(`(?i)\b(?:is|are|does|do)\b[^.?!]{0,30}\b(?:in|at|near)\b`)
)

// depositVerb is "deposit" as the bank's verb and a gold or item deposit, which is no ore deposit; metalGear is a thing made of a metal ("a copper ring"), which is no vein.
var (
	depositVerb = regexp.MustCompile(`\bdeposit(?:s|ing|ed)? (?:my |the |your |some |all |any )?(?:gold|money|silver|copper|items?|stuff|bags?|goods?|mats?|materials?)\b|\bdeposit(?:s|ing|ed)? (?:it |them |these |those )?(?:in|into|at|to) (?:the |my |a )?(?:bank|guild|vault|mailbox)\b|\bbank deposits?\b`)
	metalGear   = regexp.MustCompile(`\b(?:copper|tin|silver|gold|iron|mithril|truesilver|thorium) (?:rings?|rods?|swords?|shortswords?|broadswords?|axes?|daggers?|maces?|hammers?|helms?|helmets?|shields?|bucklers?|boots?|bracers?|belts?|gloves?|gauntlets?|leggings|pants|shoulders?|breastplates?|chestpieces?|armou?r|weapons?|coins?|keys?|wires?|nuggets?|necklaces?|amulets?|pickaxes?)\b`)
)

// maxNodeZones caps the zones listed for one node.
const maxNodeZones = 6

// maxCatches caps the catches listed for one zone.
const maxCatches = 5

// maxRecipeSkills caps how many named recipes get a skill line.
const maxRecipeSkills = 3

// gatherNode is one ore or herb node of the dataset, with the lowest skill any row of it gives and its zones.
type gatherNode struct {
	name  string
	prof  string
	skill int64
	zones []string
	ids   map[int64]bool // the node ids of its rows
}

func gatherNodes(ds store.DataStore) []gatherNode {
	rows, _ := ds.Filter("gathering_nodes", store.Range{Column: "node_id"})
	by := map[string]*gatherNode{}
	var order []string
	// A row of a node the dataset holds under another language's name has no skill: it is the same node (the same id), so its zone belongs to the node that has one.
	type named struct {
		name  string
		skill int64
	}
	skilled := map[int64]named{}
	for _, r := range rows {
		if sk := i64(r["skill_required"]); sk > 0 && str(r["name"]) != "" {
			if have, ok := skilled[i64(r["node_id"])]; !ok || sk < have.skill {
				skilled[i64(r["node_id"])] = named{str(r["name"]), sk}
			}
		}
	}
	for _, r := range rows {
		name, prof, skill := str(r["name"]), str(r["profession"]), i64(r["skill_required"])
		if own, ok := skilled[i64(r["node_id"])]; ok && skill <= 0 {
			name, skill = own.name, own.skill
		}
		if name == "" || skill <= 0 {
			continue
		}
		key := strings.ToLower(prof + "/" + name)
		n := by[key]
		if n == nil {
			n = &gatherNode{name: name, prof: prof, skill: skill, ids: map[int64]bool{}}
			by[key] = n
			order = append(order, key)
		}
		n.ids[i64(r["node_id"])] = true
		n.skill = min(n.skill, skill)
		if z := str(r["zone_name"]); z != "" {
			dup := false
			for _, have := range n.zones {
				dup = dup || have == z
			}
			if !dup {
				n.zones = append(n.zones, z)
			}
		}
	}
	out := make([]gatherNode, 0, len(order))
	for _, k := range order {
		sort.Strings(by[k].zones)
		out = append(out, *by[k])
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].prof != out[j].prof {
			return out[i].prof < out[j].prof
		}
		if out[i].skill != out[j].skill {
			return out[i].skill < out[j].skill
		}
		return out[i].name < out[j].name
	})
	return out
}

// unlistedOre are the ores a question may name that no node row and no guide step holds and that no other ore may stand in for: asking one gets its own "no row" line, never the list of the nodes the table has.
var unlistedOre = regexp.MustCompile(`(?i)\b(?:small|large) obsidian chunks?\b`)

// unlistedLines is a "no row for it" line for each distinct name the pattern finds in the question (at most four).
func unlistedLines(re *regexp.Regexp, t string) []string {
	var lines []string
	seen := map[string]bool{}
	for _, name := range re.FindAllString(t, 4) {
		if !seen[name] {
			seen[name] = true
			lines = append(lines, "- "+name+": the node table and the wow-professions guide route hold no row for it, so state no skill or zone for it")
		}
	}
	return lines
}

// processTalk are the words of a question about turning an ore into a bar or a gem; nodeIntent are the words that make it also a question about the node.
var (
	processTalk = regexp.MustCompile(`(?i)\b(?:smelt\w*|prospect\w*|bars?)\b`)
	nodeIntent  = regexp.MustCompile(`(?i)\b(?:where|find|farm|dig|zones?|nodes?|veins?|deposits?|gather\w*|spawns?|picks?|herbs?)\b`)
)

// transmuteTalk is a question about an alchemy transmute, whose metals are reagents and products, no nodes.
var transmuteTalk = regexp.MustCompile(`(?i)\btransmut\w*`)

// thereAsk is "is there iron in Hillsbrad", "which ore is in Tanaris": a question that names a zone and asks what ore or herb it holds, with the metal alone as the node's name.
var thereAsk = regexp.MustCompile(`(?i)\b(?:is|are) there\b|\b(?:what|which) (?:ores?|herbs?|veins?|nodes?|metals?)\b`)

// darkIronOre is the ore the Iron Ore node must not answer for.
var darkIronOre = regexp.MustCompile(`\bdark iron (?:ore|deposits?|veins?)\b`)

// mithrilTrout is the fish and its recipe: no question about Mithril Ore, whose short name it starts with.
var mithrilTrout = regexp.MustCompile(`\bmithril head trout\b`)

// nodeNamed is true when the question names the node: by its full name, or for a vein by its metal ("tin", "copper").
func nodeNamed(t string, n gatherNode) bool {
	name := strings.ToLower(n.name)
	if wordIn(t, name) || wordIn(t, name+"s") {
		return true
	}
	for _, suffix := range []string{" vein", " deposit"} {
		if short, ok := strings.CutSuffix(name, suffix); ok && wordIn(t, short) && (mineVerb.MatchString(t) || mineDo.MatchString(t) || shortAsk.MatchString(t) || skillUpAsk.MatchString(t)) {
			return true
		}
	}
	return false
}

// wordIn is true when the lower-case needle is in t as a whole word or phrase.
func wordIn(t, needle string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(needle) + `\b`).MatchString(t)
}

func nodeLine(n gatherNode) string {
	zones := n.zones
	more := ""
	if len(zones) > maxNodeZones {
		zones, more = zones[:maxNodeZones], fmt.Sprintf(" and %d more", len(n.zones)-maxNodeZones)
	}
	where := "no zone in the data"
	if len(zones) > 0 {
		where = strings.Join(zones, ", ") + more
	}
	return fmt.Sprintf("- %s: needs %s %d; found in %s", n.name, n.prof, n.skill, where)
}

// nodeYieldAsk is a question about what a node gives besides the ore or herb itself.
var nodeYieldAsk = regexp.MustCompile(`(?i)\b(?:gives?|yields?|drops?|loot|by-?products?|extras?|besides|stones?|gems?|seeds?|get from|comes? from|come from)\b`)

// nodeYieldMax is how many items a node's yield line names.
const nodeYieldMax = 5

// nodeYieldLine is what players saw the node give, from the dataset's yield rows (the most seen first, the count a pick gave), "" when the table holds none for it.
func nodeYieldLine(ds store.DataStore, n gatherNode) string {
	rows, _ := ds.Filter("gathering_yields", store.Range{Column: "node_id"})
	seen := map[int64]int64{}
	most := map[int64]int64{}
	least := map[int64]int64{}
	for _, r := range rows {
		if !n.ids[i64(r["node_id"])] {
			continue
		}
		id := i64(r["item_id"])
		seen[id] += i64(r["windows"])
		most[id] = max(most[id], i64(r["max_count"]))
		if lo := i64(r["min_count"]); least[id] == 0 || lo < least[id] {
			least[id] = lo
		}
	}
	if len(seen) == 0 {
		return fmt.Sprintf("- %s gives: the data holds no yield rows for it, so name nothing it gives from memory", n.name)
	}
	ids := make([]int64, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if seen[ids[i]] != seen[ids[j]] {
			return seen[ids[i]] > seen[ids[j]]
		}
		return ids[i] < ids[j]
	})
	var parts []string
	for _, id := range ids {
		name := fmt.Sprintf("item %d", id)
		if it, err := ds.Get("items", id); err == nil && str(it["name"]) != "" {
			name = str(it["name"])
		}
		count := fmt.Sprint(least[id])
		if most[id] != least[id] {
			count = fmt.Sprintf("%d to %d", least[id], most[id])
		}
		parts = append(parts, fmt.Sprintf("%s (%s)", name, count))
		if len(parts) == nodeYieldMax {
			break
		}
	}
	more := ""
	if len(ids) > nodeYieldMax {
		more = fmt.Sprintf(" and %d more", len(ids)-nodeYieldMax)
	}
	return fmt.Sprintf("- %s gives (what players saw a pick give, most often first, the count per pick): %s%s; the data holds no drop chance for them", n.name, strings.Join(parts, ", "), more)
}

// nodesOf are the nodes a node question lists: the named ones, else every node of the professions it names.
func nodesOf(nodes, named []gatherNode, profs map[string]bool) []gatherNode {
	if len(named) > 0 {
		return named
	}
	var out []gatherNode
	for _, n := range nodes {
		if profs[n.prof] {
			out = append(out, n)
		}
	}
	return out
}

// skillLines work out, for the gathering skill a question states ("what herbs can I pick at herbalism 50?"), which of the listed nodes it
// reaches and which need more, so the answer compares the skill with the dataset's numbers and does not guess. A skill number with no
// profession beside it counts for the one profession the listed nodes belong to; none for a mix.
func skillLines(ds store.DataStore, listed []gatherNode, t string) []string {
	have := map[string]int64{}
	var bare int64
	for _, m := range skillAt.FindAllStringSubmatch(t, -1) {
		switch {
		case m[1] != "":
			have[profOf(m[1])], _ = strconv.ParseInt(m[2], 10, 64)
		case m[4] != "":
			have[profOf(m[4])], _ = strconv.ParseInt(m[3], 10, 64)
		case m[6] != "": // "at 125", "at 200 skill"
			bare, _ = strconv.ParseInt(m[6], 10, 64)
		case m[7] != "": // "200 skill"
			bare, _ = strconv.ParseInt(m[7], 10, 64)
		default:
			bare, _ = strconv.ParseInt(m[5], 10, 64)
		}
	}
	profs := map[string]bool{}
	for _, n := range listed {
		profs[n.prof] = true
	}
	if bare > 0 && len(profs) == 1 {
		for p := range profs {
			if _, ok := have[p]; !ok {
				have[p] = bare
			}
		}
	}
	var out []string
	for _, p := range []string{"Herbalism", "Mining"} {
		skill, ok := have[p]
		if !ok || !profs[p] {
			continue
		}
		var can, not []string
		for _, n := range listed {
			switch {
			case n.prof != p:
			case n.skill <= skill:
				can = append(can, n.name)
			default:
				not = append(not, fmt.Sprintf("%s (needs %d)", n.name, n.skill))
			}
		}
		line := fmt.Sprintf("At %s %d: ", p, skill)
		if len(can) > 0 {
			line += "can gather " + strings.Join(can, ", ")
		} else {
			line += "can gather none of the listed nodes"
		}
		if len(not) > 0 {
			line += "; not yet " + strings.Join(not, ", ")
		}
		out = append(out, line+".")
		if g := guideBandLine(ds, p, int(skill), t); g != "" {
			out = append(out, g)
		}
	}
	return out
}

// zoneAsk is a question about where to go: the guide route's zones answer it for a stated skill.
var zoneAsk = regexp.MustCompile(`(?i)\b(?:where|zones?|places?|areas?|spots?|go|head|travel|farm)\b|\b(?:which|what)\s+(?:herbs?|ores?|veins?|nodes?)\b`)

// guideBandLine is the zones the wow-professions guide route gathers in at a skill, for a question that asks where: the gathering step whose
// skill band holds the skill (a band includes its first skill and ends below its last), with the herbs or ores it gathers. The node table
// holds only a few nodes and their zones; the guide's step is where it sends a player at that skill, not a skill a zone needs. "" for a
// question that does not ask where, a skill past the route or a route without that step.
func guideBandLine(ds store.DataStore, prof string, skill int, t string) string {
	if !zoneAsk.MatchString(t) {
		return ""
	}
	var hit *gatherStep
	steps := gatherSteps(ds, prof)
	for i, st := range steps {
		if len(st.zones) > 0 && skill >= st.from && skill < st.to {
			hit = &steps[i]
			break
		}
		if len(st.zones) > 0 && skill == st.to {
			hit = &steps[i] // the top of the route: the last step is the one that still gathers at its own end
		}
	}
	if hit != nil {
		st := *hit
		return fmt.Sprintf("At %s %d the wow-professions guide gathers in %s (its step for %s %d to %d: %s; these are the guide's zones for that skill, not a skill a zone needs)",
			prof, skill, strings.Join(st.zones, ", "), prof, st.from, st.to, strings.Join(st.items, ", "))
	}
	return ""
}

// guideZoneLines are the steps of the wow-professions guide route that gather in a zone the question names ("what herbs are found in Arathi Highlands"): the skill band and the herbs or ores the
// step gathers there. The node table holds the zones of only a few nodes, so a zone it does not list would read as holding no herb; the guide's step is where it sends a player, not a skill a zone needs.
func guideZoneLines(ds store.DataStore, t string, profs map[string]bool) []string {
	var out []string
	for _, prof := range []string{"Herbalism", "Mining"} {
		if !profs[prof] {
			continue
		}
		for _, zone := range gatherZones(ds, prof) {
			name := strings.TrimPrefix(strings.ToLower(zone), "the ")
			if !wordIn(t, name) {
				continue
			}
			var bands []string
			for _, st := range gatherSteps(ds, prof) {
				if slices.Contains(st.zones, zone) {
					bands = append(bands, fmt.Sprintf("%s %d to %d: %s", prof, st.from, st.to, strings.Join(st.items, ", ")))
				}
			}
			out = append(out, fmt.Sprintf("In %s the wow-professions guide gathers at %s (its steps, where it levels the skill; not a skill the zone needs)", zone, strings.Join(bands, "; then at ")))
		}
	}
	return out
}

// gatherZones are the zones the guide route's gathering steps of a profession name, in route order, once each.
func gatherZones(ds store.DataStore, prof string) []string {
	var out []string
	for _, st := range gatherSteps(ds, prof) {
		for _, z := range st.zones {
			if !slices.Contains(out, z) {
				out = append(out, z)
			}
		}
	}
	return out
}

func profOf(word string) string {
	if strings.EqualFold(word, "mining") {
		return "Mining"
	}
	return "Herbalism"
}

// guideNode is a herb or ore the wow-professions guide route has the player gather that the node table holds no skill for: where the guide
// gathers it, and the skill the guide's own note gives it, 0 when it gives none.
type guideNode struct {
	name, prof string
	from, to   int
	zones      []string
	skill      int
	more       []guideBand // the later steps of the route that gather it again, in skill order
}

// guideBand is one later step of the guide route that gathers an item: the skill band and the zones the guide gives for it.
type guideBand struct {
	from, to int
	zones    []string
}

// gatherStep is one gathering step of a profession's guide route: the skill band, the zones, the note and the names of what it gathers.
type gatherStep struct {
	from, to int
	zones    []string
	notes    string
	items    []string
}

// gatherSteps are the gathering steps of the dataset's profession_routes (the wow-professions guide) for a profession, in skill order. The
// materials cell holds its item ids, then their names, then their counts; a cell in another shape names nothing.
func gatherSteps(ds store.DataStore, prof string) []gatherStep {
	rows, _ := ds.Filter("profession_routes", store.Range{Column: "profession", Min: prof, Max: prof})
	var out []gatherStep
	for _, r := range rows {
		if str(r["kind"]) != "gather" || i64(r["alternative_of"]) > 0 {
			continue
		}
		st := gatherStep{from: int(i64(r["skill_from"])), to: int(i64(r["skill_to"])), notes: str(r["notes"])}
		if l, ok := r["where"].([]any); ok {
			for _, z := range l {
				if name, ok := z.(string); ok && name != "" {
					st.zones = append(st.zones, name)
				}
			}
		}
		if l, ok := r["materials"].([]any); ok && len(l)%3 == 0 {
			n := len(l) / 3
			for _, v := range l[n : 2*n] {
				if name, ok := v.(string); ok && name != "" {
					st.items = append(st.items, name)
				}
			}
		}
		if st.to > st.from {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].from < out[j].from })
	return out
}

// guideNodes are the herbs and ores the dataset's Herbalism and Mining route steps gather that no node of nodes carries, each with the first
// step that gathers it and the later steps that gather it again (the guide moves to other zones as the skill grows). An ore matches a node by
// its metal ("Tin Ore" is the Tin Vein).
func guideNodes(ds store.DataStore, nodes []gatherNode) []guideNode {
	metal := map[string]bool{}
	have := map[string]bool{}
	for _, n := range nodes {
		l := strings.ToLower(n.name)
		have[l] = true
		metal[strings.TrimSuffix(strings.TrimSuffix(l, " vein"), " deposit")] = true
	}
	var out []guideNode
	seen := map[string]int{}
	for _, prof := range []string{"Herbalism", "Mining"} {
		for _, step := range gatherSteps(ds, prof) {
			for _, name := range step.items {
				l := strings.ToLower(name)
				if have[l] || metal[strings.TrimSuffix(l, " ore")] {
					continue
				}
				skill := 0
				if hit := regexp.MustCompile(`(?:\b` + regexp.QuoteMeta(name) + ` needs skill |, ` + regexp.QuoteMeta(name) + ` )(\d+)\b`).FindStringSubmatch(step.notes); hit != nil {
					skill, _ = strconv.Atoi(hit[1])
				}
				if i, ok := seen[l]; ok {
					if out[i].prof == prof {
						out[i].more = append(out[i].more, guideBand{from: step.from, to: step.to, zones: step.zones})
						if out[i].skill == 0 {
							out[i].skill = skill
						}
					}
					continue
				}
				seen[l] = len(out)
				out = append(out, guideNode{name: name, prof: prof, from: step.from, to: step.to, zones: step.zones, skill: skill})
			}
		}
	}
	return out
}

// guideNodeNamed is true when the question names the guide node: by its full name, or for an ore by its metal ("mithril") beside a mining word.
func guideNodeNamed(t string, g guideNode) bool {
	name := strings.ToLower(g.name)
	if wordIn(t, name) || wordIn(t, name+"s") { // "ghost mushrooms", "kingsbloods"
		return true
	}
	short, ok := strings.CutSuffix(name, " ore")
	return ok && wordIn(t, short) && (mineVerb.MatchString(t) || mineDo.MatchString(t) || shortAsk.MatchString(t))
}

func guideNodeLine(g guideNode) string {
	where := ""
	if len(g.zones) > 0 {
		where = " in " + strings.Join(g.zones, ", ")
	}
	s := fmt.Sprintf("- %s: the node table has no row for it; the wow-professions guide gathers it at %s %d to %d%s", g.name, g.prof, g.from, g.to, where)
	for _, b := range g.more {
		s += fmt.Sprintf(", then at %d to %d", b.from, b.to)
		if len(b.zones) > 0 {
			s += " in " + strings.Join(b.zones, ", ")
		}
	}
	if g.skill > 0 {
		return s + fmt.Sprintf(", and its note says it needs %s %d", g.prof, g.skill)
	}
	return s + ", and gives no skill for it, so state none"
}

// skillUpAsk is a question about the range of skill a node gives skill-ups for ("up to what skill does copper give skill-ups?"), which the
// node table does not hold: its skill is only the lowest that gathers it.
var skillUpAsk = regexp.MustCompile(`(?i)\bskill[- ]?ups?\b|\bskill points?\b|\b(?:stops?|quits?) (?:giving|giving me|working)\b|\b(?:up to|until|till|how high|how far) (?:what |which )?(?:skill|level|mining|herbalism)\b|\bgrey\b|\bgray\b`)

// nodeBands are the bands of skill the guide route gathers an item in, as "Mining 1 to 65, 65 to 125": the item is the herb of that name, or for
// a vein or deposit its ore ("Tin Vein" is Tin Ore). "" when the route gathers it nowhere.
func nodeBands(ds store.DataStore, prof, node string) string {
	l := strings.ToLower(node)
	item := strings.TrimSuffix(strings.TrimSuffix(l, " vein"), " deposit")
	if item != l {
		item += " ore"
	}
	var bands []string
	for _, step := range gatherSteps(ds, prof) {
		for _, name := range step.items {
			if strings.EqualFold(name, item) {
				bands = append(bands, fmt.Sprintf("%d to %d", step.from, step.to))
				break
			}
		}
	}
	if len(bands) == 0 {
		return ""
	}
	return prof + " " + strings.Join(bands, ", ")
}

// skillUpLines say, for each node a skill-up question names, that the data holds no range of skill it gives skill-ups for, and where the
// guide route gathers it.
func skillUpLines(ds store.DataStore, t string, named []gatherNode, gnamed []guideNode) []string {
	if !skillUpAsk.MatchString(t) {
		return nil
	}
	var out []string
	for _, n := range named {
		line := "- " + n.name + " skill-ups: the node table holds no range of skill it gives skill-ups for (its skill is only the lowest that can gather it); name no range from memory"
		if b := nodeBands(ds, n.prof, n.name); b != "" {
			line += "; the wow-professions guide route gathers it at skill " + b
		}
		out = append(out, line)
	}
	for _, g := range gnamed {
		line := "- " + g.name + " skill-ups: the data holds no range of skill it gives skill-ups for; name none from memory"
		if b := nodeBands(ds, g.prof, g.name); b != "" {
			line += "; the wow-professions guide route gathers it at skill " + b
		}
		out = append(out, line)
	}
	return out
}

// nodeFacts is the dataset's skill and zones for the ore or herb nodes the question names (all of a profession's when it names only the
// profession), and what the data does not hold.
// nodeMetalNamed is true when the question names the node by its metal alone ("is there iron in Hillsbrad"): the vein or deposit of that metal.
func nodeMetalNamed(t string, n gatherNode) bool {
	name := strings.ToLower(n.name)
	for _, suffix := range []string{" vein", " deposit"} {
		if short, ok := strings.CutSuffix(name, suffix); ok && wordIn(t, short) {
			return true
		}
	}
	return false
}

// gatherZonesNamed are the zones of the node table and of the guide's Mining and Herbalism steps that the question names, at most maxZoneAsks, in the order they are first held.
func gatherZonesNamed(ds store.DataStore, nodes []gatherNode, t string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(z string) {
		if len(out) < maxZoneAsks && !seen[z] && zoneNamed(t, z) {
			seen[z] = true
			out = append(out, z)
		}
	}
	for _, n := range nodes {
		for _, z := range n.zones {
			add(z)
		}
	}
	for _, prof := range []string{"Mining", "Herbalism"} {
		for _, st := range gatherSteps(ds, prof) {
			for _, z := range st.zones {
				add(z)
			}
		}
	}
	return out
}

// maxZoneAsks caps the zones one question gets a line for.
const maxZoneAsks = 3

// zoneNodeLines say, for each zone a gathering question names, which nodes of the table are found there and where the wow-professions guide gathers there, so "what ore is in Tanaris" and "is Silver Vein in
// Duskwood" are answered from the rows and not from the truncated zone list of a node. The professions are the ones the question's words or named nodes belong to.
func zoneNodeLines(ds store.DataStore, nodes []gatherNode, zones []string, named []gatherNode, gnamed []guideNode, profs map[string]bool) []string {
	want := map[string]bool{}
	for p := range profs {
		want[p] = true
	}
	for _, n := range named {
		want[n.prof] = true
	}
	for _, g := range gnamed {
		want[g.prof] = true
	}
	var out []string
	for _, z := range zones {
		for _, prof := range []string{"Mining", "Herbalism"} {
			if !want[prof] {
				continue
			}
			var here []string
			for _, n := range nodes {
				if n.prof != prof {
					continue
				}
				for _, nz := range n.zones {
					if nz == z {
						here = append(here, fmt.Sprintf("%s (needs %s %d)", n.name, prof, n.skill))
					}
				}
			}
			line := "In " + z + " the node table lists "
			if len(here) > 0 {
				line += strings.Join(here, ", ")
			} else {
				line += "no " + prof + " node"
			}
			var steps []string
			for _, st := range gatherSteps(ds, prof) {
				for _, sz := range st.zones {
					if sz == z {
						steps = append(steps, fmt.Sprintf("%s %d to %d (%s)", prof, st.from, st.to, strings.Join(st.items, ", ")))
					}
				}
			}
			if len(steps) > 0 {
				line += "; the wow-professions guide gathers there at " + strings.Join(steps, ", then at ") + " (its steps, not a skill the zone needs)"
			} else {
				line += "; no step of the wow-professions guide route gathers there"
			}
			out = append(out, line+".")
		}
	}
	return out
}

func nodeFacts(ds store.DataStore, t string) string {
	// A question about smelting a bar or prospecting an ore asks what the ore becomes and at what skill the recipe is learned, not what skill mines the node: no node line (its "state none" for
	// an ore the table lacks would beside the recipe row read as the smelt's own skill) unless the question also asks where or how to mine it.
	if processTalk.MatchString(t) && !nodeIntent.MatchString(t) && !mineDo.MatchString(t) {
		return ""
	}
	// A question about a transmute ("where do I learn Transmute: Iron to Gold") names metals as the recipe's reagents and product, not nodes: no node line unless it also asks about mining or a vein.
	if transmuteTalk.MatchString(t) && !mineVerb.MatchString(t) && !mineDo.MatchString(t) {
		return ""
	}
	// Dark Iron Ore is an ore of its own, not Iron Ore with a word before it: the data holds no node, skill or zone for it, so the Iron Ore row must not answer for it.
	t = metalGear.ReplaceAllString(depositVerb.ReplaceAllString(t, " "), " metal-gear ")
	darkIron := darkIronOre.MatchString(t)
	t = mithrilTrout.ReplaceAllString(darkIronOre.ReplaceAllString(t, " darkironore "), " mithrilheadtrout ")
	nodes := gatherNodes(ds)
	zones := gatherZonesNamed(ds, nodes, t)
	var named []gatherNode
	for _, n := range nodes {
		if nodeNamed(t, n) || len(zones) > 0 && thereAsk.MatchString(t) && nodeMetalNamed(t, n) {
			named = append(named, n)
		}
	}
	profs := map[string]bool{}
	if mineWords.MatchString(t) || mineDo.MatchString(t) {
		profs["Mining"] = true
	}
	if herbWords.MatchString(t) {
		profs["Herbalism"] = true
	}
	var gnamed []guideNode
	for _, g := range guideNodes(ds, nodes) {
		if guideNodeNamed(t, g) {
			gnamed = append(gnamed, g)
		}
	}
	var lines []string
	if darkIron {
		lines = append(lines, "- Dark Iron Ore: the node table has no row for it and the wow-professions guide gathers no ore of that name, so state no skill or zone for it (it is not Iron Ore)")
	}
	switch {
	case len(named) > 0 || len(gnamed) > 0:
		for _, n := range named {
			lines = append(lines, nodeLine(n))
			if nodeYieldAsk.MatchString(t) {
				lines = append(lines, nodeYieldLine(ds, n))
			}
		}
		for _, g := range gnamed {
			lines = append(lines, guideNodeLine(g))
		}
	case darkIron:
	case unlistedOre.MatchString(t) && (nodeAsk.MatchString(t) || skillAt.MatchString(t)):
		lines = append(lines, unlistedLines(unlistedOre, t)...)
	case (len(profs) > 0 || gatherNames.MatchString(t)) && (nodeAsk.MatchString(t) || skillAt.MatchString(t) || len(zones) > 0):
		// A herb or ore the table and the guide lack gets its own "no row" line first, so the profession's nodes listed after it are not read as the answer for it.
		if gatherNames.MatchString(t) {
			lines = append(lines, unlistedLines(gatherNames, t)...)
		}
		for _, n := range nodes {
			if profs[n.prof] {
				lines = append(lines, nodeLine(n))
			}
		}
		lines = append(lines, guideZoneLines(ds, t, profs)...)
	default:
		return ""
	}
	lines = append(lines, zoneNodeLines(ds, nodes, zones, named, gnamed, profs)...)
	lines = append(lines, skillLines(ds, nodesOf(nodes, named, profs), t)...)
	lines = append(lines, skillUpLines(ds, t, named, gnamed)...)
	none := "Gathering nodes: the game data holds a skill and zones for only the nodes listed here. For any other ore or herb (and for a node listed with no skill), " +
		"say the data has none; name no skill or zone from memory."
	if len(lines) == 0 {
		return none
	}
	return "Gathering nodes (the skill each needs and where it is found, from the game data; answer from these):\n" + strings.Join(lines, "\n") + "\n" + none
}

// skinningSkill is the skill a skinner needs for a creature of the level, by the rule the dataset's notes state: 5 per level from level
// 20, and below that 10 at level 11 and 10 more for each level. ok is false for a level the rule does not reach (10 and under).
func skinningSkill(level int) (skill int, ok bool) {
	switch {
	case level >= 20:
		return level * 5, true
	case level >= 11:
		return (level - 10) * 10, true
	}
	return 0, false
}

// skinMobLevel is a creature's level given without the word "level": "a 50 mob", "for 45 beasts", "a 30 level boar".
var skinMobLevel = regexp.MustCompile(`\b(\d{1,2})[- ](?:level[- ])?(?:mobs?|creatures?|beasts?|animals?|monsters?|critters?|boars?|wolf|wolves|bears?|raptors?|cats?|tigers?|spiders?|scorpids?)\b`)

// skinningFacts is the dataset's skinning rule and the skill it gives for each creature level the question names.
func skinningFacts(ds store.DataStore, text string) string {
	var rule string
	rows, _ := ds.Filter("profession_notes", store.Range{Column: "section", Min: "rules", Max: "rules"})
	for _, r := range rows {
		if strings.EqualFold(str(r["subject"]), "skinning") {
			rule = str(r["text"])
		}
	}
	if rule == "" {
		return "Skinning: the game data holds no rule for the skill a creature needs. Say so; name no skill from memory."
	}
	var b strings.Builder
	b.WriteString("Skinning (the game data's rule; answer from it): " + rule + "\n")
	seen := map[int]bool{}
	levels := atLevel.FindAllStringSubmatch(text, 4)
	levels = append(levels, skinMobLevel.FindAllStringSubmatch(text, 4)...)
	for _, m := range levels {
		lvl, _ := strconv.Atoi(m[1])
		if seen[lvl] {
			continue
		}
		seen[lvl] = true
		if skill, ok := skinningSkill(lvl); ok {
			fmt.Fprintf(&b, "- A level %d creature needs Skinning %d.\n", lvl, skill)
		} else {
			fmt.Fprintf(&b, "- A level %d creature: the rule gives no skill below level 11, so state none.\n", lvl)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// fishRouteAsk is a fishing question about where to fish at a skill, how to raise the skill or what a rank needs: the guide route's bands answer it.
var fishRouteAsk = regexp.MustCompile(`(?i)\bskill\b|\bwhere\b|\bzones?\b|\bplaces?\b|\bspots?\b|\b(?:level|raise|train|rank|start|begin|improve|increase|grind|power)\w*\b|\b(?:apprentice|journeyman|expert|artisan)\b|\b\d{1,3}\b`)

// fishRouteLine is the dataset's Fishing route steps (the wow-professions guide): the skill band, the zones the guide fishes it in and its note. It is where the guide levels the skill, not a skill a zone needs. "" when the data holds no Fishing step.
func fishRouteLine(ds store.DataStore) string {
	steps := gatherSteps(ds, "Fishing")
	if len(steps) == 0 {
		return ""
	}
	var parts []string
	for _, st := range steps {
		p := fmt.Sprintf("Fishing %d to %d", st.from, st.to)
		if len(st.zones) > 0 {
			p += " in " + strings.Join(st.zones, ", ")
		}
		if st.notes != "" {
			p += " (" + st.notes + ")"
		}
		parts = append(parts, p)
	}
	return "\nThe wow-professions guide's Fishing route (where it levels the skill, in order; the guide's own steps, not a skill a zone needs; answer a where-to-fish-at-a-skill question from it): " + strings.Join(parts, "; ") + "."
}

// fishingFacts says the data holds no fishing skill or pool, and lists the catches the data's fishing reports hold for a zone the
// question names.
func fishingFacts(ds store.DataStore, t string) string {
	var b strings.Builder
	b.WriteString("Fishing: the game data holds no fishing skill needed for a zone, a pool or a catch and no fishing pool locations. " +
		"It also holds no lure or bait effect, no bite time and no skill gained per cast or catch (a fishing pole is only an item row). " +
		"Say so; name no skill number, pool, lure bonus or bite time from memory.")
	if fishRouteAsk.MatchString(t) {
		b.WriteString(fishRouteLine(ds))
	}
	rows, _ := ds.Filter("fishing_catches", store.Range{Column: "zone_id"})
	byZone := map[string][]store.Row{}
	for _, r := range rows {
		byZone[str(r["zone_name"])] = append(byZone[str(r["zone_name"])], r)
	}
	var zones []string
	for z := range byZone {
		zones = append(zones, z)
	}
	sort.Strings(zones)
	named := false
	for _, z := range zones {
		if z == "" || !zoneNamed(t, z) {
			continue
		}
		named = true
		rs := byZone[z]
		sort.SliceStable(rs, func(i, j int) bool {
			if a, b := f64(rs[i]["rate"]), f64(rs[j]["rate"]); a != b {
				return a > b
			}
			return i64(rs[i]["item_id"]) < i64(rs[j]["item_id"])
		})
		var parts []string
		for _, r := range rs[:min(maxCatches, len(rs))] {
			name := fmt.Sprintf("item %d", i64(r["item_id"]))
			if it, err := ds.Get("items", i64(r["item_id"])); err == nil && str(it["name"]) != "" {
				name = str(it["name"])
			}
			parts = append(parts, fmt.Sprintf("%s (%.0f%% of %d casts)", name, 100*f64(r["rate"]), i64(r["casts"])))
		}
		fmt.Fprintf(&b, "\nCatches reported in %s, best rate first: %s.", z, strings.Join(parts, ", "))
	}
	if fish := caughtFacts(ds, t, rows); fish != "" {
		named = true
		b.WriteString(fish)
	}
	if !named && len(zones) > 0 {
		b.WriteString("\nThe data's fishing reports cover only these zones: " + strings.Join(zones, ", ") + ". For any other zone, say there is no report.")
	}
	return b.String()
}

// zoneTail are the last words of a zone's name that a player leaves off ("Stranglethorn", "Hillsbrad", "Silverpine").
var zoneTail = map[string]bool{"vale": true, "forest": true, "foothills": true, "mountains": true, "highlands": true, "glades": true, "city": true}

// minZoneShort is the shortest short name of a zone (after the leading "the" and the trailing word are left off) a question may name it by.
const minZoneShort = 6

// zoneNamed is true when the question names the zone: by its full name, without a leading "the" ("fish in Barrens" is the zone The
// Barrens) or without a trailing "Vale", "Forest", "Foothills" or "Mountains" ("Stranglethorn", "Hillsbrad").
func zoneNamed(t, zone string) bool {
	z := strings.ToLower(zone)
	if wordIn(t, z) {
		return true
	}
	z = strings.TrimPrefix(z, "the ")
	if wordIn(t, z) {
		return true
	}
	if i := strings.LastIndex(z, " "); i > 0 && zoneTail[z[i+1:]] && i >= minZoneShort {
		return wordIn(t, z[:i])
	}
	return false
}

// homeNote marks a capital or starting zone of one faction, which a character of the other side does not fish in ("Alliance zone, "), and
// is "" for any other zone.
func homeNote(zone string) string {
	switch gather.SideOfZone(zone) {
	case "horde":
		return "Horde home zone, "
	case "alliance":
		return "Alliance home zone, "
	}
	return ""
}

// minFishName is the shortest fish name (after a leading "raw") a question may name a catch by: a shorter one is a common word.
const minFishName = 6

// caughtFacts is where each fish the question names is caught, by the dataset's fishing reports, best rate first: for "where do I catch
// Longjaw Mud Snapper?", with or without "raw" in the name. "" when the question names no catch.
func caughtFacts(ds store.DataStore, t string, rows []store.Row) string {
	ids := map[int64]bool{}
	var order []int64
	for _, r := range rows {
		if id := i64(r["item_id"]); !ids[id] {
			ids[id] = true
			order = append(order, id)
		}
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	var b strings.Builder
	for _, id := range order {
		it, err := ds.Get("items", id)
		name := strings.ToLower(str(it["name"]))
		if err != nil || name == "" {
			continue
		}
		short := strings.TrimPrefix(name, "raw ")
		if len(short) < minFishName || !wordIn(t, name) && !wordIn(t, short) {
			continue
		}
		if !wordIn(t, name) && !catchWords.MatchString(t) && dishNamed(ds, t, short) {
			continue // "Smoked Sagefish" is the dish, not the Raw Sagefish it is cooked from
		}
		var at []store.Row
		for _, r := range rows {
			if i64(r["item_id"]) == id && str(r["zone_name"]) != "" {
				at = append(at, r)
			}
		}
		if len(at) == 0 {
			continue
		}
		sort.SliceStable(at, func(i, j int) bool { return f64(at[i]["rate"]) > f64(at[j]["rate"]) })
		var parts []string
		for _, r := range at[:min(maxNodeZones, len(at))] {
			parts = append(parts, fmt.Sprintf("%s (%s%.0f%% of %d casts)", str(r["zone_name"]), homeNote(str(r["zone_name"])), 100*f64(r["rate"]), i64(r["casts"])))
		}
		fmt.Fprintf(&b, "\n%s is caught in these zones, best rate first: %s. The reports cover only the zones they list; for any other zone, say there is no report.", str(it["name"]), strings.Join(parts, ", "))
	}
	return b.String()
}

func f64(v any) float64 { f, _ := v.(float64); return f }

func str(v any) string { s, _ := v.(string); return s }

func i64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int32:
		return int64(x)
	case int16:
		return int64(x)
	case int:
		return int64(x)
	}
	return 0
}

// catchWords make a question one that asks where a fish is caught.
var catchWords = regexp.MustCompile(`(?i)\b(?:catch\w*|caught|casts?|where|zones?|lakes?|pools?|schools?|bites?)\b`)

// dishNamed is true when the question names a Cooking recipe whose name holds the fish's short name ("Smoked Sagefish" holds "sagefish"): the question is about the dish, whose catch zones are none of its answer.
func dishNamed(ds store.DataStore, t, short string) bool {
	recs, _ := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Cooking", Max: "Cooking"})
	for _, r := range recs {
		if n := strings.ToLower(str(r["name"])); strings.Contains(n, short) && wordIn(t, n) {
			return true
		}
	}
	return false
}

// catchAsk is a question that asks where, or whether, a fish is caught.
var catchAsk = regexp.MustCompile(`(?i)\b(?:catch\w*|caught|where|find|get|fish\w*)\b`)

// FishCatchGuide is true for a question that asks where a fish the dataset's fishing reports hold is caught: the reports cover a few zones, and a guide page lists the rest.
func FishCatchGuide(ds store.DataStore, text string) bool {
	if ds == nil || !catchAsk.MatchString(text) {
		return false
	}
	return fishCaughtFacts(ds, strings.ToLower(text)) != ""
}

// fishCaughtFacts is the fishing section for a question that names a catch but has no fishing word ("where do I catch Longjaw Mud Snapper?"):
// the same no-data line as any fishing question, then the zones that catch the fish.
func fishCaughtFacts(ds store.DataStore, t string) string {
	rows, _ := ds.Filter("fishing_catches", store.Range{Column: "zone_id"})
	if len(rows) == 0 || caughtFacts(ds, t, rows) == "" {
		return ""
	}
	return fishingFacts(ds, t)
}

// craftedProfessions are the professions whose recipes make gadgets, bags, kits and gear that carry an ore, herb, fish or skinning word in their names.
var craftedProfessions = []string{"Engineering", "Tailoring", "Leatherworking", "Blacksmithing"}

// maskCraftedNames replaces each engineering, tailoring, leatherworking or blacksmithing recipe the lower-case question names ("Big Iron Bomb", "Handful of Copper Bolts", "Cenarion Herb Bag", "Herbalist's Gloves",
// "Goblin Mining Helmet", "Aquadynamic Fish Attractor", with an "s" for a plural) with a neutral word: the thing made is no Iron Deposit, Copper Vein, herb, mining or fishing question, and its ore, herb or fish word
// must not bring the node or fishing line. A question that names the ore itself ("where do I mine Iron to make a Big Iron Bomb") still has it.
func maskCraftedNames(ds store.DataStore, t string) string {
	var names []string
	for _, prof := range craftedProfessions {
		rows, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		if err != nil {
			continue
		}
		for _, r := range rows {
			if n := strings.ToLower(str(r["name"])); len(n) >= 5 && strings.Contains(t, n) {
				names = append(names, n)
			}
		}
	}
	sort.SliceStable(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })
	for _, n := range names {
		t = regexp.MustCompile(`\b`+regexp.QuoteMeta(n)+`s?\b`).ReplaceAllString(t, " crafted-item ")
	}
	return t
}

// GatherFacts is the gathering section of the facts for a question about an ore or herb node's skill or zones, about the skill a
// creature needs to be skinned, or about fishing: what the game data holds, and a line saying it holds nothing for the rest. "" for any
// other question or without a dataset.
func GatherFacts(ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	t := maskCraftedNames(ds, strings.ToLower(text))
	var out []string
	if s := nodeFacts(ds, t); s != "" {
		out = append(out, s)
	}
	if skinWords.MatchString(t) {
		out = append(out, skinningFacts(ds, t))
	}
	if fishWords.MatchString(t) || lureAsk.MatchString(t) && !lureNot.MatchString(t) {
		out = append(out, fishingFacts(ds, t))
	} else if s := fishCaughtFacts(ds, t); s != "" {
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}

// RecipeSkillFacts are the Cooking, First Aid and Poisons recipes the question names (by name, by the name of the recipe item that teaches
// them, or linked as [Name]) with the skill and rank each needs and the item each makes, from the recipe rows,
// for a question that asks what a recipe needs. A linked recipe the data lacks says so.
func RecipeSkillFacts(ds store.DataStore, text string) string {
	ladderAsk := bandageSkillAsk.MatchString(text) // "which bandage is best at first aid 200" holds none of the make, skill or learn words recipeAsk wants
	asked := recipeAsk.MatchString(text) || ladderAsk
	source := aidSourceAsk.MatchString(text)
	if ds == nil || (!asked && !source) {
		return ""
	}
	t := strings.ToLower(text)
	rows, _ := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Cooking", Max: "Cooking"})
	more, _ := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "First Aid", Max: "First Aid"})
	poisons, _ := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Poisons", Max: "Poisons"})
	more = append(more, poisons...)
	type hit struct{ name, prof string }
	var hits []hit
	itemNames := map[string]bool{} // the lower-case names of the recipe items the question names
	for _, r := range append(rows, more...) {
		name := str(r["name"])
		if name != "" && (wordIn(t, strings.ToLower(name)) || wordIn(t, strings.ToLower(name)+"s")) { // "Silk Bandages" is the Silk Bandage recipe
			hits = append(hits, hit{name, str(r["skill_line_name"])})
		}
	}
	// a dish or bandage named as the item it makes ("Mithril Head Trout", the recipe's Mithril Headed Trout) is that recipe
	if len(hits) == 0 {
		for _, r := range append(rows, more...) {
			id := num(r["creates_item_id"])
			if id <= 0 {
				continue
			}
			if it, err := ds.Get("items", id); err == nil && str(it["name"]) != "" && str(r["name"]) != "" && wordIn(t, strings.ToLower(str(it["name"]))) {
				hits = append(hits, hit{str(r["name"]), str(r["skill_line_name"])})
			}
		}
	}
	// a recipe item the question names ("Recipe: Mithril Head Trout", or linked) is the recipe it teaches, whatever that recipe is called
	for _, name := range recipeItemNames(text) {
		for _, r := range learn.RecipesOfItem(ds, name) {
			if prof := str(r["skill_line_name"]); (prof == "Cooking" || prof == "First Aid" || prof == "Poisons") && str(r["name"]) != "" {
				itemNames[strings.ToLower(name)] = true
				hits = append(hits, hit{str(r["name"]), prof})
			}
		}
	}
	if !asked { // only the wider source wording: it is a First Aid recipe's question, and a dish's or poison's only when it asks who teaches or sells the recipe
		var aid []hit
		for _, h := range hits {
			if h.prof == "First Aid" || recipeWhoAsk.MatchString(text) {
				aid = append(aid, h)
			}
		}
		hits = aid
	}
	if len(hits) == 0 && asked && bandageSkillAsk.MatchString(text) {
		return bandageLadder(more, text)
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(hits[i].name) > len(hits[j].name) })
	var kept []hit
	for _, h := range hits {
		inside := false
		for _, k := range kept {
			inside = inside || strings.Contains(strings.ToLower(k.name), strings.ToLower(h.name))
		}
		if !inside && len(kept) < maxRecipeSkills {
			kept = append(kept, h)
		}
	}
	var lines []string
	for _, h := range kept {
		res, err := learn.Find(character.Character{}, ds, nil, h.name)
		if err != nil {
			continue
		}
		rank := rankSentence(res.Text)
		if h.prof == "Poisons" {
			rank = "" // Poisons is a rogue class skill with no Journeyman or Expert rank
		}
		where := ""
		if source {
			where = recipeWhere(res.Text) // who teaches or sells the recipe, or that a recipe item does and the data names no place
		}
		lines = append(lines, fmt.Sprintf("- %s (%s): %s", h.name, h.prof, strings.Join(strings.Fields(where+" "+res.Gate.Line+" "+rank+" "+learn.MakesLine(res)), " ")))
	}
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		name := strings.TrimSpace(m[1])
		known := itemNames[strings.ToLower(name)]
		for _, h := range kept {
			known = known || strings.EqualFold(h.name, name)
		}
		if !known && recipeTalk.MatchString(text) {
			lines = append(lines, "- "+name+": the game data has no Cooking or First Aid recipe row for this, so the skill it needs is not known; state none")
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Recipe skills (what each needs, from the recipe rows; answer from these, not from memory; \"about\" marks the data's own estimate):\n" + strings.Join(lines, "\n")
}

// recipeItemPrefixed finds a recipe item named with its kind ("Recipe: Mithril Head Trout", "Manual: Silk Bandage") in a question's text.
var recipeItemPrefixed = regexp.MustCompile(`(?i)\b(recipe|manual): *([^?.!,;\[\]\n]+)`)

// recipeItemNames are the names a question gives a recipe item: each linked name and each name written with its kind.
func recipeItemNames(text string) []string {
	var out []string
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	for _, m := range recipeItemPrefixed.FindAllStringSubmatch(text, maxLootItems) {
		out = append(out, strings.TrimSpace(m[1])+": "+strings.TrimSpace(m[2]))
	}
	return out
}

// recipeTalk makes a question's linked name one about a Cooking or First Aid recipe.
var recipeTalk = regexp.MustCompile(`(?i)\b(cook|cooks|cooking|cooked|first aid|bandage|bandages|recipe|recipes|dish|food|poison|poisons)\b`)

// rankSentence is the rank sentence of a recipe answer ("Skill above 75 needs the Journeyman rank, trained from character level 10."), or "".
// recipeWhere is the lines of a learn answer that say where a recipe is learned (a trainer, a vendor or a recipe item), before the lines that give the skill it needs and what it makes.
func recipeWhere(text string) string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "It needs") || strings.HasPrefix(l, "It makes") || strings.HasPrefix(l, "The trainer will show") || strings.HasPrefix(l, "Skill above") {
			break
		}
		out = append(out, strings.TrimSpace(l))
	}
	return strings.Join(out, " ")
}

// bandageLadder is the First Aid bandages the recipe rows list, lowest skill first, with the skill each is learned at and the skills it turns yellow and grey, and for a skill the question names which
// of them are open and which still give a skill-up. "" when the rows hold no bandage.
func bandageLadder(rows []store.Row, text string) string {
	type bandage struct {
		name           string
		learn, yel, gr int
		est            bool
	}
	var all []bandage
	for _, r := range rows {
		if name := str(r["name"]); strings.HasSuffix(name, " Bandage") || name == "Bandage" {
			all = append(all, bandage{name, int(num(r["learn_skill"])), int(num(r["yellow_skill"])), int(num(r["grey_skill"])), str(r["learn_skill_source"]) == "estimate"})
		}
	}
	if len(all) == 0 {
		return ""
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].yel < all[j].yel })
	skill := 0
	if m := bandageSkillNum.FindStringSubmatch(text); m != nil {
		for _, g := range m[1:] {
			if n, err := strconv.Atoi(g); err == nil && n >= 1 && n <= 300 {
				skill = n
				break
			}
		}
	}
	// A learn skill the dataset only estimates is no proof that a bandage is open: Heavy Mageweave, Runecloth and Heavy Runecloth are estimated at 200, 200 and 230 beside yellow skills of 240, 260 and 290.
	// A recipe is open at its yellow skill whatever its learn skill, so an estimated one counts as open at the skill only from its yellow skill; below that it is listed apart as unsure.
	var list, open, useful, unsure []string
	for _, b := range all {
		about := ""
		if b.est {
			about = "about "
		}
		list = append(list, fmt.Sprintf("%s (learned at %s%d, yellow %d, grey %d)", b.name, about, b.learn, b.yel, b.gr))
		if skill == 0 || b.learn > skill {
			continue
		}
		if b.est && b.learn > 1 && b.yel > skill {
			unsure = append(unsure, fmt.Sprintf("%s (estimated at %d, yellow %d)", b.name, b.learn, b.yel))
			continue
		}
		open = append(open, b.name)
		if skill < b.gr {
			useful = append(useful, b.name)
		}
	}
	out := "First Aid bandages (from the recipe rows, lowest first; \"about\" marks the data's own estimate of the skill a recipe is learned at, which its yellow skill checks; the heal of each is not in the data): " + strings.Join(list, "; ") + "."
	if skill > 0 {
		out += fmt.Sprintf(" At First Aid %d the bandages whose recipe is learned at or below that skill are: %s", skill, strings.Join(open, ", "))
		if len(useful) > 0 && len(open) > 0 {
			out += fmt.Sprintf("; the highest is %s, and those not yet grey (still a skill-up) are: %s", open[len(open)-1], strings.Join(useful, ", "))
		}
		out += "."
		if len(unsure) > 0 {
			out += " Not counted as open: " + strings.Join(unsure, ", ") + ": the data's own estimate of their learn skill is below their yellow skill, so the game may ask more skill than the estimate; say the skill is not certain."
		}
	}
	return out
}

func rankSentence(text string) string {
	for _, s := range strings.Split(text, "\n") {
		if i := strings.Index(s, "Skill above "); i >= 0 {
			return strings.TrimSpace(s[i:])
		}
	}
	return ""
}
