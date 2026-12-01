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
var materialUseAsk = regexp.MustCompile(`(?i)\b(?:used|use|uses|using)\b.{0,12}\b(?:for|in|by)\b|\bwhat (?:is|are|does|do)\b.{0,40}\b(?:for|used|uses?|need)\b|\b(?:craft|make|made|create|build|smith|sew|brew)\w*\b.{0,30}\b(?:with|from|out of|using)\b|\b(?:recipes?|crafts?|patterns?|plans?|formulas?|schematics?)\b.{0,30}\b(?:uses?|using|needs?|requires?|take|takes|with)\b|\bwhat\b.{0,20}\b(?:uses?|needs?|takes?|requires?)\b|\bneed\w*\b.{0,30}\bfor\b`)

// maxUseItems is how many materials a question gets a line for; maxUseExamples is how many recipes a profession's line names.
const (
	maxUseItems    = 2
	maxUseExamples = 3
)

// MaterialUseFacts is the crafting uses of each item the question names and asks the use of, from the recipe reagent rows: how many recipes take it, which professions,
// and the first few recipes of each (lowest skill first). An item no recipe takes says so. "" for any other question, a question that names no item, or without a dataset.
func MaterialUseFacts(ds store.DataStore, text string) string {
	if ds == nil || !materialUseAsk.MatchString(text) {
		return ""
	}
	var lines []string
	for _, id := range itemsNamed(ds, text) {
		if line := materialUseLine(ds, id); line != "" {
			lines = append(lines, line)
		}
		if len(lines) >= maxUseItems {
			break
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Crafting uses (what each material named is a reagent of, from the recipe rows; answer from these, name no other recipe or use from memory):\n" + strings.Join(lines, "\n")
}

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
		spell := numOf(rec["spell_id"])
		rows, err := ds.Filter("recipe_reagents", store.Range{Column: "spell_id", Min: spell, Max: spell})
		if err != nil {
			continue
		}
		var mats []string
		for _, r := range rows {
			it, err := ds.Get("items", numOf(r["reagent_item_id"]))
			if err != nil || str(it["name"]) == "" {
				continue
			}
			mats = append(mats, fmt.Sprintf("%d %s", max(numOf(r["count"]), 1), str(it["name"])))
		}
		sort.Strings(mats)
		from := " (the data lists no reagents for it)"
		if len(mats) > 0 {
			from = " from " + strings.Join(mats, ", ")
		}
		parts = append(parts, fmt.Sprintf("%s recipe %s%s%s", prof, str(rec["name"]), skill, from))
	}
	if len(parts) == 0 {
		return ""
	}
	return "it is made by " + strings.Join(parts, "; and by ")
}
