package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// materialUseAsk is a question about what a crafting material is used for: what it makes, which recipes take it, or what a player can craft with it.
var materialUseAsk = regexp.MustCompile(`(?i)\b(?:used|use|uses|using)\b.{0,12}\b(?:for|in|by)\b|\bwhat (?:is|are|does|do)\b.{0,40}\b(?:for|used|uses?|need)\b|\b(?:craft|make|made|create|build|smith|sew|brew)\w*\b.{0,30}\b(?:with|from|out of|using)\b|\b(?:recipes?|crafts?|patterns?|plans?|formulas?|schematics?)\b.{0,30}\b(?:uses?|using|needs?|requires?|take|takes|with)\b|\bwhat\b.{0,20}\b(?:uses?|needs?|takes?|requires?)\b|\bneed\w*\b.{0,30}\bfor\b|` + materialListAsk)

// recipeSkillAsk is a question about the skill a craft is learned at or how to make one: "at what skill can I learn Transmute: Arcanite", "what tailoring skill for a Runecloth Bag", "how much alchemy do I need to
// transmute Arcanite", "can I transmute Iron to Gold", "how do I make an Arcanite Bar". It only adds a line when the question names a recipe or an item a recipe makes.
var recipeSkillAsk = regexp.MustCompile(`(?i)\b(?:what|which)\b.{0,30}\b(?:skill|level)\b|\bskill\b.{0,25}\b(?:needed|required|to (?:make|craft|learn|transmute))\b|` +
	`\bhow (?:much|high)\b.{0,30}\b(?:alchemy|blacksmithing|enchanting|engineering|leatherworking|tailoring|cooking|first aid|smithing)\b|` +
	`\b(?:how (?:do|can|would) (?:i|you)|can i|could i|am i able to)\b.{0,15}\b(?:make|craft|create|transmute|learn|brew|sew)\b`)

// transmuteName turns "transmute Arcanite" and "transmuting an Iron to Gold" into the recipe's own spelling "transmute: arcanite", so the recipe is found by its name.
var transmuteName = regexp.MustCompile(`transmut(?:e|ing)\s+(?:an?\s+|the\s+)?`)

// transmuteListAsk and bagListAsk are the questions that ask for the transmutes there are, or the bags a profession makes, rather than one recipe.
var (
	transmuteListAsk = regexp.MustCompile(`(?i)\btransmut(?:es|ations)\b`)
	bagListAsk       = regexp.MustCompile(`(?i)\b(?:bags|bag|quivers?|ammo pouch(?:es)?|pouches|satchels?)\b.{0,60}\b(?:which|what|list|biggest|bigger|largest|best|can|could|make|craft\w*)\b|\b(?:which|what|list|biggest|bigger|largest|best|can|could)\b.{0,60}\b(?:bags|bag|quivers?|ammo pouch(?:es)?|pouches|satchels?)\b`)
	bagRecipeName    = regexp.MustCompile(`(?i)\b(?:bag|quiver|pouch|satchel)\b`)
	bombName         = regexp.MustCompile(`(?i)bomb`)
)

// craftListAsk is true for a question that asks for the transmutes there are, or the bags a profession makes (a profession named).
func craftListAsk(text string) bool {
	return transmuteListAsk.MatchString(text) || bagListAsk.MatchString(text) && len(professionsNamed(" "+spokenForm(text)+" ")) > 0
}

// maxListed is how many recipes a list line names.
const maxListed = 40

// craftListLines are the lists a question asks for with no recipe named: every Alchemy transmute with its learn skill, and the bag, quiver, ammo pouch and satchel recipes of the profession the question names
// with their learn skill, from the recipe rows. The rows hold no bag size, so a list gives none.
func craftListLines(ds store.DataStore, t string) []string {
	var lines []string
	list := func(prof, label string, match func(string) bool) {
		recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		if err != nil {
			return
		}
		type rec struct {
			name  string
			skill int64
		}
		var rs []rec
		for _, r := range recs {
			if n := str(r["name"]); match(n) {
				rs = append(rs, rec{n, numOf(r["learn_skill"])})
			}
		}
		if len(rs) == 0 {
			return
		}
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].skill != rs[j].skill {
				return rs[i].skill < rs[j].skill
			}
			return rs[i].name < rs[j].name
		})
		var parts []string
		for i, r := range rs {
			if i == maxListed {
				parts = append(parts, fmt.Sprintf("and %d more", len(rs)-maxListed))
				break
			}
			parts = append(parts, fmt.Sprintf("%s (skill %d)", r.name, r.skill))
		}
		lines = append(lines, fmt.Sprintf("- %s %s: %s; the recipe rows hold each one's skill and materials only", prof, label, strings.Join(parts, ", ")))
	}
	if transmuteListAsk.MatchString(t) {
		list("Alchemy", "transmutes", func(n string) bool { return strings.HasPrefix(n, "Transmute: ") })
	}
	if bagListAsk.MatchString(t) {
		for _, prof := range professionsNamed(" " + spokenForm(t) + " ") {
			list(prof, "bags", func(n string) bool { return bagRecipeName.MatchString(n) && !bombName.MatchString(n) })
		}
	}
	return lines
}

// materialListAsk is a question that asks for a craft's materials in the words players use for them: "what reagents does Mooncloth need", "what are the ingredients for X", "which mats for X",
// "what is X made of", "how many Rune Thread for a Runecloth Bag", "does X need Goldthorn", "what does X require".
const materialListAsk = `\b(?:reagents?|ingredients?|materials?|mats|components?)\b.{0,60}\b(?:for|of|does|do|need\w*|takes?|requires?|go(?:es)? into|used)\b|` +
	`\b(?:what|which|how (?:many|much))\b.{0,40}\b(?:reagents?|ingredients?|materials?|mats|components?)\b|` +
	`\b(?:made|crafted|created|built|brewed|sewn)\s+(?:of|from|out of|with)\b|` +
	`\b(?:does|do|did|will|can)\b.{0,50}\b(?:need|require|take|use)s?\b|` +
	`\bhow (?:many|much)\b.{0,40}\b(?:for|to (?:make|craft))\b`

// maxUseItems is how many materials a question gets a line for; maxUseExamples is how many recipes a profession's line names.
const (
	maxUseItems    = 2
	maxUseExamples = 3
)

// MaterialUseFacts is the crafting uses of each item the question names and asks the use of, from the recipe reagent rows: how many recipes take it, which professions,
// and the first few recipes of each (lowest skill first). An item no recipe takes says so. "" for any other question, a question that names no item, or without a dataset.
func MaterialUseFacts(ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	useAsk := materialUseAsk.MatchString(text) || craftCostAsk.MatchString(text)
	if !useAsk && !recipeSkillAsk.MatchString(text) && !craftListAsk(text) {
		return ""
	}
	t := transmuteName.ReplaceAllString(strings.ToLower(text), "transmute: ")
	lines, covered := enchantRecipeLines(ds, t)
	if covered == nil {
		covered = map[string]bool{}
	}
	for _, l := range craftRecipeLines(ds, t, covered) {
		if len(lines) < maxUseItems {
			lines = append(lines, l)
		}
	}
	for _, id := range itemsNamed(ds, text) {
		if len(lines) >= maxUseItems {
			break
		}
		if it, err := ds.Get("items", id); err == nil && covered[strings.ToLower(str(it["name"]))] && madeByLine(ds, id) == "" {
			continue // an enchant's own line answers it; an item a recipe makes keeps its own line beside a recipe row of the same name
		}
		if !useAsk && madeByLine(ds, id) == "" {
			continue // a skill or how-to-make question is about a craft: an ore or a cloth that no recipe makes has no line
		}
		if line := materialUseLine(ds, id); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		lines = craftListLines(ds, t)
	}
	if len(lines) == 0 {
		return ""
	}
	out := "Crafting uses (what each material named is a reagent of, and what each recipe named is made from, from the recipe rows; answer from these, name no other recipe, material or use from memory):\n" + strings.Join(lines, "\n")
	if craftCostAsk.MatchString(text) {
		out += "\n" + craftCostFact
	}
	return out
}

// craftCostAsk is a question about what a craft costs: a cost or price word beside making, crafting, cooking or enchanting, or the materials of one.
var craftCostAsk = regexp.MustCompile(`(?i)\b(?:costs?|prices?|how much|gold|cheap\w*|expensive|afford\w*|worth|profit\w*)\b.{0,50}\b(?:make|making|made|craft\w*|brew\w*|cook\w*|enchant\w*|materials?|ingredients?|reagents?)\b|\b(?:make|making|craft\w*|brew\w*|cook\w*|materials?|ingredients?|reagents?)\b.{0,50}\b(?:costs?|prices?|how much|gold|cheap\w*|expensive|afford\w*|worth|profit\w*)\b`)

// craftCostFact says the data holds no market price for a craft.
const craftCostFact = "Cost to make: the game data holds no Auction House or market price, so no gold cost, price or profit of a craft can be worked out; it holds the recipe's materials (above) and a vendor price (an item row's buy price) " +
	"only for an item a vendor sells. Say so; state no gold cost, price or profit from memory, and price only a material a vendor sells."

// itemsNamed are the ids of the items the question names in full: a linked [name], or a run of one to five words that is exactly an item's name (the longest run first,
// no word used twice). Reagents are what a question names, so items no recipe takes are dropped later.
func itemsNamed(ds store.DataStore, text string) []int64 {
	var ids []int64
	seen := map[int64]bool{}
	add := func(name string) bool {
		hits, _, err := names.Find(ds, names.Items, name, 1)
		if err != nil || len(hits) != 1 || names.Normalize(hits[0].Name) != names.Normalize(name) || seen[hits[0].ID] {
			return false
		}
		seen[hits[0].ID] = true
		ids = append(ids, hits[0].ID)
		return true
	}
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		add(strings.TrimSpace(m[1]))
	}
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '\'' || r == '-')
	})
	used := make([]bool, len(words))
	for n := 5; n >= 1; n-- {
		for i := 0; i+n <= len(words); i++ {
			if anyTrue(used[i:i+n]) || n == 1 && len(words[i]) < 5 {
				continue
			}
			if add(strings.Join(words[i:i+n], " ")) {
				for j := i; j < i+n; j++ {
					used[j] = true
				}
			}
		}
	}
	return ids
}

func anyTrue(b []bool) bool {
	for _, v := range b {
		if v {
			return true
		}
	}
	return false
}

// materialUseLine is the line for one item: "- Runecloth: a reagent of 30 recipes: Tailoring 20 (Runecloth Bag, ...), ...". "" for an item the dataset does not hold.
func materialUseLine(ds store.DataStore, id int64) string {
	item, err := ds.Get("items", id)
	if err != nil {
		return ""
	}
	name := str(item["name"])
	rows, err := ds.Filter("recipe_reagents", store.Range{Column: "reagent_item_id", Min: id, Max: id})
	if err != nil {
		return ""
	}
	type use struct {
		name  string
		skill int64
	}
	by := map[string][]use{}
	seen := map[int64]bool{}
	lo, hi := int64(1<<62), int64(0)
	for _, r := range rows {
		spell := numOf(r["spell_id"])
		seen[spell] = true
		lo, hi = min(lo, spell), max(hi, spell)
	}
	total := 0
	if len(seen) > 0 {
		recs, err := ds.Filter("recipes", store.Range{Column: "spell_id", Min: lo, Max: hi})
		if err != nil {
			return ""
		}
		for _, rec := range recs {
			if !seen[numOf(rec["spell_id"])] {
				continue
			}
			seen[numOf(rec["spell_id"])] = false // one use per recipe
			prof := str(rec["skill_line_name"])
			if prof == "" {
				prof = "another profession"
			}
			by[prof] = append(by[prof], use{str(rec["name"]), numOf(rec["learn_skill"])})
			total++
		}
	}
	made := madeByLine(ds, id)
	if total == 0 {
		if made != "" {
			return "- " + name + ": no recipe in the data takes it as a reagent; " + made
		}
		return "- " + name + ": no recipe in the data takes it as a reagent, so name no craft for it"
	}
	profs := make([]string, 0, len(by))
	for p := range by {
		profs = append(profs, p)
	}
	sort.Slice(profs, func(i, j int) bool {
		if len(by[profs[i]]) != len(by[profs[j]]) {
			return len(by[profs[i]]) > len(by[profs[j]])
		}
		return profs[i] < profs[j]
	})
	var parts []string
	for _, p := range profs {
		us := by[p]
		sort.SliceStable(us, func(i, j int) bool {
			if us[i].skill != us[j].skill {
				return us[i].skill < us[j].skill
			}
			return us[i].name < us[j].name
		})
		var ex []string
		for _, u := range us {
			if len(ex) < maxUseExamples {
				ex = append(ex, u.name)
			}
		}
		parts = append(parts, fmt.Sprintf("%s %d (%s)", p, len(us), strings.Join(ex, ", ")))
	}
	line := fmt.Sprintf("- %s: a reagent of %d recipes: %s", name, total, strings.Join(parts, "; "))
	if made != "" {
		line += "; " + made
	}
	return line
}

// maxMadeBy is how many recipes that make an item the made-by clause names.
const maxMadeBy = 2

// madeByLine is the clause saying which recipes make the item and what each takes, from the recipe rows: "made by Cooking recipe Boiled Clams (skill 50) from 1 Clam Meat, 1 Refreshing Spring Water".
// "" for an item no recipe makes. A question about what an item needs, or its ingredients, is answered from it, and an item a recipe makes is never said to have no craft.
func madeByLine(ds store.DataStore, id int64) string {
	recs, err := ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
	if err != nil || len(recs) == 0 {
		return ""
	}
	sort.SliceStable(recs, func(i, j int) bool { return numOf(recs[i]["spell_id"]) < numOf(recs[j]["spell_id"]) })
	var parts []string
	for _, rec := range recs {
		if len(parts) >= maxMadeBy {
			break
		}
		prof := str(rec["skill_line_name"])
		if prof == "" {
			prof = "a"
		}
		skill := ""
		if n := numOf(rec["learn_skill"]); n > 1 {
			skill = fmt.Sprintf(" (skill %d)", n)
		}
		parts = append(parts, fmt.Sprintf("%s recipe %s%s%s", prof, str(rec["name"]), skill, reagentClause(ds, numOf(rec["spell_id"]))))
	}
	if len(parts) == 0 {
		return ""
	}
	return "it is made by " + strings.Join(parts, "; and by ")
}

// reagentClause is " from 2 Strange Dust, 4 Large Brilliant Shard" for a recipe's spell, from the reagent rows, or " (the data lists no reagents for it)".
func reagentClause(ds store.DataStore, spell int64) string {
	rows, err := ds.Filter("recipe_reagents", store.Range{Column: "spell_id", Min: spell, Max: spell})
	if err != nil {
		return " (the data lists no reagents for it)"
	}
	var mats []string
	for _, r := range rows {
		it, err := ds.Get("items", numOf(r["reagent_item_id"]))
		if err != nil || str(it["name"]) == "" {
			continue
		}
		mats = append(mats, fmt.Sprintf("%d %s", max(numOf(r["count"]), 1), str(it["name"])))
	}
	if len(mats) == 0 {
		return " (the data lists no reagents for it)"
	}
	sort.Strings(mats)
	return " from " + strings.Join(mats, ", ")
}

// enchantRecipeLines is a line for each Enchanting formula ("Enchant Bracer - Minor Stamina") the lower-case question names (at most maxUseItems, the longest name first): the skill it needs and the
// materials of its recipe row. An enchant is no item (the dataset may hold an item of the same name that is no reagent of anything), so the item lookup cannot answer it. The second result is the
// lower-case names the lines cover, so the item lookup leaves an item of the same name out.
func enchantRecipeLines(ds store.DataStore, t string) (lines []string, covered map[string]bool) {
	recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Enchanting", Max: "Enchanting"})
	if err != nil {
		return nil, nil
	}
	var hits []store.Row
	for _, r := range recs {
		if name := str(r["name"]); strings.HasPrefix(name, "Enchant ") && wordIn(t, strings.ToLower(name)) {
			hits = append(hits, r)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(str(hits[i]["name"])) > len(str(hits[j]["name"])) })
	covered = map[string]bool{}
	var kept []string
	for _, r := range hits {
		name := str(r["name"])
		low := strings.ToLower(name)
		inside := false
		for _, k := range kept {
			inside = inside || strings.Contains(k, low)
		}
		if inside || len(lines) >= maxUseItems {
			continue
		}
		kept = append(kept, low)
		covered[low] = true
		skill := ""
		if n := numOf(r["learn_skill"]); n > 1 {
			skill = fmt.Sprintf(" (skill %d)", n)
		}
		lines = append(lines, fmt.Sprintf("- %s: an Enchanting recipe%s%s; it makes no item, the enchant goes on the gear", name, skill, reagentClause(ds, numOf(r["spell_id"]))))
	}
	return lines, covered
}

// craftRecipeLines is a line for each recipe the lower-case question names by a recipe name that no item bears ("Transmute: Arcanite" makes Arcanite Bar, "Smelt Thorium" makes Thorium Bar), longest
// name first: the profession, the skill it needs, what it makes and its materials, from the recipe rows. A recipe named for the item it makes is the item lookup's, and an Enchanting formula the
// enchant lines'. The names are added to covered, so the item lookup leaves an item of the same name out.
func craftRecipeLines(ds store.DataStore, t string, covered map[string]bool) []string {
	recs, err := ds.Filter("recipes", store.Range{Column: "spell_id"})
	if err != nil {
		return nil
	}
	var hits []store.Row
	for _, r := range recs {
		name := str(r["name"])
		low := strings.ToLower(name)
		if len(low) < 6 || str(r["skill_line_name"]) == "Enchanting" || !strings.Contains(t, low) || !wordIn(t, low) {
			continue
		}
		if id := numOf(r["creates_item_id"]); id > 0 {
			if it, err := ds.Get("items", id); err == nil && strings.EqualFold(str(it["name"]), name) {
				continue
			}
		}
		hits = append(hits, r)
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(str(hits[i]["name"])) > len(str(hits[j]["name"])) })
	var kept []string
	var lines []string
	for _, r := range hits {
		name := str(r["name"])
		low := strings.ToLower(name)
		inside := false
		for _, k := range kept {
			inside = inside || k != low && strings.Contains(k, low) // a longer recipe name holds it; the same name twice is two rows
		}
		if inside || len(lines) >= maxUseItems {
			continue
		}
		kept = append(kept, low)
		covered[low] = true
		prof := str(r["skill_line_name"])
		if prof == "" {
			prof = "a"
		}
		rows := ""
		if n := sameName(recs, name, str(r["skill_line_name"])); n > 1 {
			rows = fmt.Sprintf(" (one of the %d rows the data holds for this name; they may differ)", n)
		}
		skill := ""
		if n := numOf(r["learn_skill"]); n > 1 {
			skill = fmt.Sprintf(" (skill %d)", n)
		}
		makes := ""
		if id := numOf(r["creates_item_id"]); id > 0 {
			if it, err := ds.Get("items", id); err == nil && str(it["name"]) != "" {
				makes = "; it makes " + str(it["name"])
			}
		}
		lines = append(lines, fmt.Sprintf("- %s: %s recipe%s%s%s%s", name, prof, skill, makes, reagentClause(ds, numOf(r["spell_id"])), rows))
	}
	return lines
}

// sameName is how many of the rows bear the name in the profession.
func sameName(rows []store.Row, name, prof string) int {
	n := 0
	for _, r := range rows {
		if str(r["name"]) == name && str(r["skill_line_name"]) == prof {
			n++
		}
	}
	return n
}
