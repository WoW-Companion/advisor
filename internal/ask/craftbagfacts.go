package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// craftBagAsk is a question about the bags, quivers or ammo pouches a profession makes, or that names one: "which bags can leatherworkers craft", "what is the first bag a tailor can make and at what skill", "what
// skill does Core Felcloth Bag need", "what quiver can a leatherworker craft". A question about its size alone is the bag size line's.
var craftBagAsk = regexp.MustCompile(`(?i)\b(?:bags?|quivers?|ammo ?pouch(?:es)?|pouch(?:es)?|satchels?|sacks?|knapsacks?|silk packs?|haversacks?)\b`)

// craftBagWho is a question that asks what is crafted, by whom or at what skill: a craft word, a craftsman's name or a skill.
var craftBagWho = regexp.MustCompile(`(?i)\b(?:craft\w*|make|makes|making|made|sew\w*|stitch\w*|learn\w*|teach\w*|taught|recipes?|patterns?|skills?|materials?|reagents?|tailors?|tailoring|leatherworkers?|leatherworking|engineers?|engineering)\b`)

// craftBagKinds are the container subclasses a question's words pick out (class 1 containers; the quiver and ammo pouch are class 11).
var craftBagKinds = []struct {
	re         *regexp.Regexp
	class, sub int64
	label      string
}{
	{regexp.MustCompile(`(?i)\bquivers?\b`), 11, 2, "quiver"},
	{regexp.MustCompile(`(?i)\bammo ?pouch(?:es)?\b|\bbullets? pouch`), 11, 3, "ammo pouch"},
	{regexp.MustCompile(`(?i)\bsoul (?:bags?|pouch(?:es)?)\b|\bwarlock bags?\b`), 1, 1, "soul bag"},
	{regexp.MustCompile(`(?i)\bherb(?:alism)? (?:bags?|pouch(?:es)?)\b|\bherbalist'?s? bags?\b`), 1, 2, "herb bag"},
	{regexp.MustCompile(`(?i)\benchant\w* (?:bags?|satchels?|pouch(?:es)?)\b`), 1, 3, "enchanting bag"},
	{regexp.MustCompile(`(?i)\breagent bags?\b`), 1, 11, "reagent bag"},
}

// craftBagKindLabel names the container a row's subclass is, "" for the plain bag.
var craftBagKindLabel = map[int64]string{1: "soul bag", 2: "herb bag", 3: "enchanting bag", 4: "engineering bag", 5: "gem bag", 6: "mining bag", 7: "leatherworking bag", 8: "inscription bag", 11: "reagent bag"}

// craftBagProfessions are the skill lines whose recipes make containers, and the words that name one.
var craftBagProfessions = []struct {
	re   *regexp.Regexp
	name string
}{
	{regexp.MustCompile(`(?i)\btailor\w*|\bsew\w*|\bcloth bags?\b`), "Tailoring"},
	{regexp.MustCompile(`(?i)\bleatherwork\w*|\bquivers?\b|\bammo ?pouch(?:es)?\b`), "Leatherworking"},
	{regexp.MustCompile(`(?i)\bengineer\w*`), "Engineering"},
	{regexp.MustCompile(`(?i)\bblacksmith\w*`), "Blacksmithing"},
}

// craftBagSkillAt is a skill number a question gives: "at 150", "at skill 225", "by 300".
var craftBagSkillAt = regexp.MustCompile(`(?i)\b(?:at|by|with|up to|until|skill)\s+(?:skill\s+|a skill of\s+)?(\d{2,3})\b`)

// craftBagGeneric is a bag asked as one that is crafted, with no profession named.
var craftBagGeneric = regexp.MustCompile(`(?i)\b(?:crafted|craftable|player-?made|made by)\b`)

const (
	maxCraftBagLines = 20
	craftBagHead     = "Crafted bags, quivers and ammo pouches (from the recipe rows: the skill each recipe is learned at and how, in order of skill; the data holds no slot count, so give none from memory):"
)

type craftBag struct {
	name, prof, kind, how string
	skill, carry          int64
	estimate              bool
}

// CraftedBagFacts is the bags, quivers and ammo pouches that recipes make, from the recipe rows: the skill each is learned at, whether a trainer or a recipe item teaches it and, for a quiver or an ammo pouch, the
// level it takes to carry. A question that names one gets that bag; a question about a profession's bags (or quivers, soul, herb or enchanting bags) gets that profession's list, cut at the skill the question gives. The
// rows hold no slot count and no guide step for a bag, so the line says so. "" for any other question, a question about a bag's size alone, or without a dataset.
func CraftedBagFacts(ds store.DataStore, text string) string {
	if ds == nil || !craftBagAsk.MatchString(text) || !craftBagWho.MatchString(text) {
		return ""
	}
	var named []craftBag
	for _, id := range itemsNamed(ds, text) {
		it, err := ds.Get("items", id)
		if err != nil || it == nil {
			continue
		}
		if c := numOf(it["class_id"]); c != 1 && c != 11 {
			continue
		}
		rows, _ := ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
		for _, r := range rows {
			if b, ok := craftBagOf(ds, r, it); ok {
				named = append(named, b)
				break
			}
		}
	}
	if len(named) > 0 {
		return craftBagHead + "\n" + craftBagLines(named, len(named))
	}
	var profs []string
	for _, p := range craftBagProfessions {
		if p.re.MatchString(text) {
			profs = append(profs, p.name)
		}
	}
	var kinds []int
	for i, k := range craftBagKinds {
		if k.re.MatchString(text) {
			kinds = append(kinds, i)
		}
	}
	generic := craftBagGeneric.MatchString(text)
	if len(profs) == 0 && len(kinds) == 0 && !generic {
		return ""
	}
	if len(profs) == 0 {
		profs = []string{"Tailoring", "Leatherworking"}
	}
	limit := int64(0)
	if m := craftBagSkillAt.FindStringSubmatch(text); m != nil {
		limit, _ = strconv.ParseInt(m[1], 10, 64)
	}
	containers := containerItems(ds)
	var all []craftBag
	for _, prof := range profs {
		rows, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		if err != nil {
			continue
		}
		for _, r := range rows {
			it := containers[numOf(r["creates_item_id"])]
			if it == nil {
				continue
			}
			b, ok := craftBagOf(ds, r, it)
			if !ok || limit > 0 && b.skill > limit {
				continue
			}
			c, sub := numOf(it["class_id"]), numOf(it["subclass_id"])
			if len(kinds) > 0 {
				match := false
				for _, i := range kinds {
					match = match || craftBagKinds[i].class == c && craftBagKinds[i].sub == sub
				}
				if !match {
					continue
				}
			} else if sub != 0 && c == 1 {
				continue // a plain bag question leaves the soul, herb, enchanting and reagent bags to the question that names them
			}
			all = append(all, b)
		}
	}
	if len(all) == 0 {
		return ""
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].skill < all[j].skill })
	if limit > 0 && len(all) > maxCraftBagLines { // a skill given asks for what that skill reaches: the highest are the answer
		all = all[len(all)-maxCraftBagLines:]
	}
	return craftBagHead + "\n" + craftBagLines(all, maxCraftBagLines)
}

// containerItems are the container and quiver item rows by id: one read of the items table by class, so a profession's recipes are matched without a lookup each.
func containerItems(ds store.DataStore) map[int64]store.Row {
	out := map[int64]store.Row{}
	for _, class := range []int64{1, 11} {
		rows, err := ds.Filter("items", store.Range{Column: "class_id", Min: class, Max: class})
		if err != nil {
			continue
		}
		for _, r := range rows {
			out[numOf(r["id"])] = r
		}
	}
	return out
}

// craftBagOf is a recipe row that makes a container: the bag's name, kind, skill and how it is learned.
func craftBagOf(ds store.DataStore, r, it store.Row) (craftBag, bool) {
	c, sub := numOf(it["class_id"]), numOf(it["subclass_id"])
	if c != 1 && c != 11 {
		return craftBag{}, false
	}
	kind := "bag"
	switch {
	case c == 11 && sub == 2:
		kind = "quiver"
	case c == 11 && sub == 3:
		kind = "ammo pouch"
	case c == 11:
		return craftBag{}, false
	case craftBagKindLabel[sub] != "":
		kind = craftBagKindLabel[sub]
	}
	how := "a trainer teaches it"
	switch str(r["learned_from"]) {
	case "item":
		how = "a recipe item teaches it"
	case "both":
		how = "a trainer or a recipe item teaches it"
	}
	b := craftBag{name: str(it["name"]), prof: str(r["skill_line_name"]), kind: kind, how: how, skill: numOf(r["learn_skill"]), estimate: str(r["learn_skill_source"]) == "estimate"}
	if c == 11 {
		if l := numOf(it["required_level"]); l > 1 {
			b.carry = l
		}
	}
	return b, b.name != ""
}

func craftBagLines(bs []craftBag, max int) string {
	var out []string
	for i, b := range bs {
		if i == max {
			out = append(out, fmt.Sprintf("(%d more rows not listed)", len(bs)-max))
			break
		}
		s := fmt.Sprintf("- %s (%s, %s): learned at skill %d, %s", b.name, b.kind, b.prof, b.skill, b.how)
		if b.estimate {
			s = fmt.Sprintf("- %s (%s, %s): learned at about skill %d (the rows give an estimate), %s", b.name, b.kind, b.prof, b.skill, b.how)
		}
		if b.skill <= 1 {
			s = fmt.Sprintf("- %s (%s, %s): %s; the rows give no skill", b.name, b.kind, b.prof, b.how)
		}
		if b.carry > 0 {
			s += fmt.Sprintf("; needs level %d to carry", b.carry)
		}
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}
