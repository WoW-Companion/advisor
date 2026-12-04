package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// Which recipe to make: the recipes that stay orange or yellow the longest, what a crafted item is worth to a vendor, and which gathering
// profession feeds which crafting profession. Each reads the recipe, item and note rows the skill-up answers already use.

// maxChoices is how many recipes a ranked line names.
const maxChoices = 5

// longestColourAsk is a question about which recipes keep giving skill points the longest: a colour word beside "longest", "most" or "stays".
var longestColourAsk = regexp.MustCompile(`(?i)\b(?:longest|longer|most|stays?|stayed|remains?|keeps?|lasts?|farthest|furthest|highest)\b.{0,50}\b(?:orange|yellow)\b|\b(?:orange|yellow)\b.{0,50}\b(?:longest|longer|the most|farthest|furthest|highest)\b`)

// orangeOnly is a question that asks for orange alone ("stays orange the longest"): the recipes are ranked by the skill they turn yellow. Any other question asks for orange or yellow,
// ranked by the skill they turn green.
var orangeOnly = regexp.MustCompile(`(?i)\borange\b`)
var yellowWord = regexp.MustCompile(`(?i)\byellow\b|\bskill-?ups?\b|\bskill points?\b`)

// maxClassicSkill is the highest skill a profession reaches; a recipe the data learns above it is not one to level on.
const maxClassicSkill = 300

// recipeColours reads a recipe row's thresholds: where it is learned, turns yellow, green (halfway to grey) and grey.
func recipeColours(r store.Row) (learn, yellow, green, grey int) {
	learn, yellow, grey = int(numOf(r["learn_skill"])), int(numOf(r["yellow_skill"])), int(numOf(r["grey_skill"]))
	return learn, yellow, (yellow + grey) / 2, grey
}

// LongestColourFacts are the recipes of the profession a question names that stay orange (or orange and yellow) the longest, from the recipe rows' thresholds: the five that turn yellow (or green)
// at the highest skill among those learnable at the skill the question starts at ("at skill 100", "from 60 to 150"), each with the skills it is orange, yellow and green and grey at.
// "" for any other question, a question that names no profession, or without a dataset.
func LongestColourFacts(ds store.DataStore, text string) string {
	if ds == nil || !longestColourAsk.MatchString(text) {
		return ""
	}
	profs := professionsNamed(" " + spokenForm(text) + " ")
	if len(profs) == 0 {
		return ""
	}
	start := 0
	if from, _ := skillRangeAsked(text); from > 0 {
		start = from
	} else if m := skillAtNumber.FindStringSubmatch(text); m != nil {
		fmt.Sscan(m[1]+m[2]+m[3]+m[4], &start)
	}
	toYellow := orangeOnly.MatchString(text) && !yellowWord.MatchString(text)
	var out []string
	for _, prof := range profs[:1] {
		rows, _ := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		type cand struct {
			row               store.Row
			name              string
			learn, y, g, grey int
			spellID           int64
		}
		var all []cand
		seen := map[string]bool{}
		for _, r := range rows {
			learn, y, g, grey := recipeColours(r)
			name := str(r["name"])
			if name == "" || r["yellow_skill"] == nil || r["grey_skill"] == nil || learn > maxClassicSkill || start > 0 && learn > start {
				continue
			}
			end := g
			if toYellow {
				end = y
			}
			if start > 0 && end <= start {
				continue // already past the colour the question asks about at that skill
			}
			all = append(all, cand{r, name, learn, y, g, grey, numOf(r["spell_id"])})
		}
		sort.SliceStable(all, func(i, j int) bool {
			a, b := all[i], all[j]
			ka, kb := a.g, b.g
			if toYellow {
				ka, kb = a.y, b.y
			}
			if start == 0 {
				ka, kb = ka-a.learn, kb-b.learn // no skill given: the recipe that gives skill-ups over the most skill points
			}
			if ka != kb {
				return ka > kb
			}
			return a.spellID < b.spellID
		})
		var lines []string
		for _, c := range all {
			if len(lines) >= maxChoices {
				break
			}
			if seen[c.name] {
				continue // two rows of one name: the first (lowest spell id) is the recipe a guide names
			}
			seen[c.name] = true
			est := ""
			if str(c.row["learn_skill_source"]) == "estimate" {
				est = " (learn skill is the data's own estimate)"
			}
			lines = append(lines, fmt.Sprintf("%d. %s: learned at %d, orange to %d, yellow %d to %d, green %d to %d, grey from %d%s", len(lines)+1, c.name, c.learn, c.y-1, c.y, c.g-1, c.g, c.grey-1, c.grey, est))
		}
		if len(lines) == 0 {
			out = append(out, fmt.Sprintf("Longest-lasting %s recipes: the recipe rows hold no recipe that is still orange or yellow at that skill.", prof))
			continue
		}
		what, at := "orange or yellow", "green"
		if toYellow {
			what, at = "orange", "yellow"
		}
		scope := "every recipe of the profession learned at 300 or less, ranked by the skill points it stays " + what + " over (turning " + at + " minus the skill it is learned at)"
		if start > 0 {
			scope = fmt.Sprintf("recipes learnable at skill %d or less and still %s at it, the one that turns %s at the highest skill first", start, what, at)
		}
		out = append(out, fmt.Sprintf("Recipes that stay %s the longest in %s (from the recipe rows' learn, yellow and grey skills, green halfway between yellow and grey; %s; answer from these, name no other recipe):\n   %s",
			what, prof, scope, strings.Join(lines, "\n   ")))
	}
	return strings.Join(out, "\n")
}

// craftSellAsk is a question about selling what a craft makes to a vendor, or whether a craft pays: a sell, vendor or profit word beside a craft word.
var craftSellAsk = regexp.MustCompile(`(?i)\b(?:sell\w*|sold|vendor\w*|profit\w*|worth)\b.{0,60}\b(?:make|making|made|craft\w*|cook\w*|brew\w*|smelt\w*|recipes?)\b|\b(?:make|making|craft\w*|cook\w*|brew\w*|smelt\w*|recipes?)\b.{0,60}\b(?:sell\w*|sold|vendor\w*|profit\w*)\b`)

// sellWord is a question about selling to a vendor or about a profit, with no craft word: enough when it names an item a recipe makes ("can I sell Heavy Linen Bandage to a vendor at a profit").
var sellWord = regexp.MustCompile(`(?i)\b(?:sell\w*|sold|vendor\w*|profit\w*|worth)\b`)

// vendorItems is the ids of the items a vendor row lists, read once for a question.
func vendorItems(ds store.DataStore) map[int64]bool {
	rows, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id"})
	out := make(map[int64]bool, len(rows))
	for _, r := range rows {
		out[numOf(r["item_id"])] = true
	}
	return out
}

// reagentRows is the recipe reagent rows by spell id, read once for a question.
func reagentRows(ds store.DataStore) map[int64][]store.Row {
	rows, _ := ds.Filter("recipe_reagents", store.Range{Column: "spell_id"})
	out := map[int64][]store.Row{}
	for _, r := range rows {
		out[numOf(r["spell_id"])] = append(out[numOf(r["spell_id"])], r)
	}
	return out
}

// itemMemo reads an item row once per question: crafts of one profession share most of their materials.
type itemMemo struct {
	ds   store.DataStore
	rows map[int64]store.Row
}

func (m *itemMemo) get(id int64) (store.Row, error) {
	if r, ok := m.rows[id]; ok {
		return r, nil
	}
	r, err := m.ds.Get("items", id)
	if err == nil {
		m.rows[id] = r
	}
	return r, err
}

// craftValue is a craft's vendor value: the vendor sell price of what it makes against its materials, each a vendor's asking price when a vendor sells it and else what a vendor would pay for it
// (the use the material is put to is lost).
type craftValue struct {
	product, prof, recipe string
	sell, cost            int64
	parts                 []string
	unpriced              bool
	learn                 int
	learnEstimate         bool
	spell, productItem    int64
}

// craftValueOf is the value of the craft a recipe row makes; ok is false when the product or a material has no item row, or the recipe lists no reagent.
func craftValueOf(items *itemMemo, vendor map[int64]bool, reagents map[int64][]store.Row, rec store.Row) (craftValue, bool) {
	v := craftValue{prof: str(rec["skill_line_name"]), recipe: str(rec["name"]), learn: int(numOf(rec["learn_skill"])), learnEstimate: str(rec["learn_skill_source"]) == "estimate",
		spell: numOf(rec["spell_id"]), productItem: numOf(rec["creates_item_id"])}
	it, err := items.get(v.productItem)
	if err != nil || str(it["name"]) == "" {
		return v, false
	}
	v.product, v.sell = str(it["name"]), numOf(it["sell_price"])
	rows := reagents[v.spell]
	if len(rows) == 0 {
		return v, false
	}
	for _, r := range rows {
		id := numOf(r["reagent_item_id"])
		m, err := items.get(id)
		if err != nil || str(m["name"]) == "" {
			return v, false
		}
		n := max(numOf(r["count"]), 1)
		each, how := numOf(m["sell_price"]), "worth to a vendor "
		if vendor[id] && numOf(m["buy_price"]) > 0 {
			each, how = numOf(m["buy_price"]), "bought from a vendor at "
		}
		if each == 0 {
			v.unpriced = true
		}
		v.cost += each * n
		v.parts = append(v.parts, fmt.Sprintf("%d %s (%s%s)", n, str(m["name"]), how, moneyOrNone(each)))
	}
	return v, true
}

func moneyOrNone(c int64) string {
	if m := vendors.Money(c); m != "" {
		return m
	}
	return "no price"
}

// net is the vendor sell price less the materials' cost, written as "gains 4c" or "loses 3c".
func (v craftValue) net() string {
	d := v.sell - v.cost
	switch {
	case d > 0:
		return "gains " + vendors.Money(d)
	case d < 0:
		return "loses " + vendors.Money(-d)
	}
	return "breaks even"
}

const craftSellRule = "Vendor value of a craft (vendor prices only: the game data holds no Auction House price, no demand and no number of items one craft makes, so one is taken; the cost counts a material a vendor sells at its asking price and any other material at what a vendor would pay for it, the use it is put to being lost). Answer from these; say a figure is a vendor figure, and name no Auction House price."

// CraftSellFacts is the vendor value of the crafts a question about selling a craft names (an item or a recipe, at most two), or, with no item named, the five crafts of the profession the question
// names (else of the character's crafting professions) whose item sells to a vendor for the most above its materials, among the recipes learnable at the skill the question gives (else the
// character's), from the item and recipe rows. "" for any other question, or without a dataset.
func CraftSellFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil || !sellWord.MatchString(text) {
		return ""
	}
	vendor, reagents, items := vendorItems(ds), reagentRows(ds), &itemMemo{ds, map[int64]store.Row{}}
	var lines []string
	for _, id := range itemsNamed(ds, text) {
		if len(lines) >= maxUseItems {
			break
		}
		recs, err := ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
		if err != nil || len(recs) == 0 {
			continue
		}
		sort.SliceStable(recs, func(i, j int) bool { return numOf(recs[i]["spell_id"]) < numOf(recs[j]["spell_id"]) })
		if v, ok := craftValueOf(items, vendor, reagents, recs[0]); ok {
			lines = append(lines, fmt.Sprintf("- %s (%s recipe %s): a vendor pays %s for it; made from %s; at vendor prices the craft %s%s", v.product, v.prof, v.recipe, moneyOrNone(v.sell), strings.Join(v.parts, ", "), v.net(), unpricedNote(v)))
		}
	}
	if len(lines) > 0 {
		return craftSellRule + "\n" + strings.Join(lines, "\n")
	}
	if !craftSellAsk.MatchString(text) {
		return "" // no craft item named and no craft word: a question about selling gear or loot
	}
	profs := professionsNamed(" " + spokenForm(text) + " ")
	if len(profs) == 0 {
		for _, p := range c.Professions {
			if p.Rank != nil && craftingProfession[p.Name] {
				profs = append(profs, p.Name)
			}
		}
	}
	if len(profs) == 0 {
		return ""
	}
	var out []string
	for _, prof := range profs[:min(len(profs), 2)] {
		out = append(out, craftSellList(c, ds, items, vendor, reagents, text, prof))
	}
	return craftSellRule + "\n" + strings.Join(out, "\n")
}

// craftingProfession is the professions that make items from recipes.
var craftingProfession = map[string]bool{"Alchemy": true, "Blacksmithing": true, "Enchanting": true, "Engineering": true, "Leatherworking": true, "Tailoring": true, "Cooking": true, "First Aid": true}

// craftSellList is the profession's crafts that sell to a vendor for the most above their materials, among the recipes learnable at the skill asked (else the character's, else any up to 300).
func craftSellList(c character.Character, ds store.DataStore, items *itemMemo, vendor map[int64]bool, reagents map[int64][]store.Row, text, prof string) string {
	if !craftingProfession[prof] {
		return "   " + prof + " makes no item from a recipe: no craft to sell."
	}
	start := 0
	if from, _ := skillRangeAsked(text); from > 0 {
		start = from
	} else if m := skillAtNumber.FindStringSubmatch(text); m != nil {
		fmt.Sscan(m[1]+m[2]+m[3]+m[4], &start)
	} else {
		for _, p := range c.Professions {
			if strings.EqualFold(p.Name, prof) && p.Rank != nil {
				start = *p.Rank
			}
		}
	}
	rows, _ := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
	var all []craftValue
	seen := map[int64]bool{}
	for _, r := range rows {
		item, learn := numOf(r["creates_item_id"]), int(numOf(r["learn_skill"]))
		if item == 0 || seen[item] || learn > maxClassicSkill || start > 0 && learn > start {
			continue
		}
		if v, ok := craftValueOf(items, vendor, reagents, r); ok && v.sell > v.cost && !v.unpriced {
			seen[item] = true
			all = append(all, v)
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if di, dj := all[i].sell-all[i].cost, all[j].sell-all[j].cost; di != dj {
			return di > dj
		}
		return all[i].spell < all[j].spell
	})
	scope := "learned at 300 or less"
	if start > 0 {
		scope = fmt.Sprintf("learnable at skill %d or less", start)
	}
	if len(all) == 0 {
		return fmt.Sprintf("   No %s craft (%s) sells to a vendor for more than its materials cost at vendor prices.", prof, scope)
	}
	var lines []string
	for _, v := range all[:min(len(all), maxChoices)] {
		lines = append(lines, fmt.Sprintf("%d. %s (recipe %s, learned at %d%s): a vendor pays %s; made from %s; the craft gains %s", len(lines)+1, v.product, v.recipe, v.learn, estimateNote(v), moneyOrNone(v.sell), strings.Join(v.parts, ", "), vendors.Money(v.sell-v.cost)))
	}
	return fmt.Sprintf("   The %s crafts (%s) that sell to a vendor for the most above their materials, every material priced:\n   %s", prof, scope, strings.Join(lines, "\n   "))
}

func unpricedNote(v craftValue) string {
	if v.unpriced {
		return " (a material has no price in the data, so the figure leaves it out)"
	}
	return ""
}

func estimateNote(v craftValue) string {
	if v.learnEstimate {
		return ", the data's own estimate"
	}
	return ""
}

// pairingAsk is a question about which professions go together: a pairing word, or which gathering or crafting profession suits a crafter or a gatherer.
var pairingAsk = regexp.MustCompile(`(?i)\bpair\w*\b|\bgo(?:es)? (?:best |well |great )?(?:with|together)\b|\bcombin\w+\b|\bcomplement\w*\b|\b(?:best|good|right|which)\b.{0,15}\b(?:gather\w*|crafting|crafter|primary)\b.{0,20}\bprofession\b|\bwhich (?:gatherer|crafter)\b|\b(?:gathering|gatherer)\b.{0,20}\b(?:for|with)\b.{0,30}\b(?:alchemy|blacksmith\w*|engineer\w*|leatherwork\w*|tailor\w*|enchant\w*)\b`)

// classProfessionAsk is a question about which professions a class should take ("which professions should a mage take", "best professions for a warrior"): the pairing notes' answer, with the class named.
var classProfessionAsk = regexp.MustCompile(`(?i)\b(?:which|what|best|good|right|recommended|ideal|top)\b[^.?!]{0,30}\bprofessions?\b|\bprofessions?\b[^.?!]{0,30}\b(?:for|should|suit\w*|fit\w*|recommend\w*|good|best)\b`)

// professionChoiceAsk is a question that sets professions against each other ("should a hunter take skinning and leatherworking or mining and herbalism", "which is better, mining or herbalism").
var professionChoiceAsk = regexp.MustCompile(`(?i)\b(?:should|which|better|best|rather|instead|prefer|choose|pick|take)\b[^.?!]{0,80}\b(?:or|vs\.?|versus)\b`)

// professionGoldWord marks a pairing question that also asks about gold or self-use.
var professionGoldWord = regexp.MustCompile(`(?i)\b(?:gold|money|profit\w*|sell\w*|rich|income|earn\w*|cash)\b`)

// pairingGoldLine is what a pairing question about gold is told: the data cannot rank the pairs by gold.
const pairingGoldLine = "Gold or self-use: the game data holds vendor prices only, no Auction House price or demand, so it cannot say which pair earns more gold: say so and rank no pair by gold. " +
	"A gathering profession (Mining, Herbalism, Skinning) costs no materials to level and what it yields can be sold or fed to the crafting profession it pairs with; a crafting profession spends materials on every skill-up."

// ProfessionPairingFacts are the pairings of the advisor's notes (profession_notes) for the professions a pairing question names, best fit for the character first (the notes of every
// pair when none is named), or says the notes hold none for two professions asked together. "" for any other question, or without a dataset.
func ProfessionPairingFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	t := " " + spokenForm(text) + " "
	profs := inMentionOrder(t, professionsNamed(t))
	class := ""
	if cl := talentClassesIn(text); len(cl) == 1 {
		class = cl[0]
	}
	switch {
	case pairingAsk.MatchString(text):
	case classProfessionAsk.MatchString(text) && class != "":
	case len(profs) >= 2 && professionChoiceAsk.MatchString(text):
	default:
		return ""
	}
	if len(profs) == 0 && class == "" && !strings.Contains(t, " gathering ") && !strings.Contains(t, " gatherer ") && !strings.Contains(t, " crafter ") {
		return ""
	}
	if class != "" && !strings.EqualFold(class, c.Class) {
		// a class the question names is the class asked about: the asking character's own class, holdings and play style are not its
		c = character.Character{Class: class}
	}
	// one profession named: every pair it is in; two or more: only the pairs among them
	named := func(a professions.Advice) bool {
		n := 0
		for _, p := range profs {
			if strings.EqualFold(p, a.A) || strings.EqualFold(p, a.B) {
				n++
			}
		}
		return len(profs) == 0 || n >= min(len(profs), 2)
	}
	var lines []string
	noNote := ""
	if len(profs) == 2 {
		found := false
		for _, a := range professions.Pairings(c, ds) {
			if strings.EqualFold(profs[0], a.A) && strings.EqualFold(profs[1], a.B) || strings.EqualFold(profs[1], a.A) && strings.EqualFold(profs[0], a.B) {
				found = true
			}
		}
		if !found {
			noNote = fmt.Sprintf("   The game data has no pairing note for %s and %s together: say so, and say either pair works.", profs[0], profs[1])
		}
	}
	for _, a := range professions.Pairings(c, ds) {
		if !named(a) || a.Reason == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s + %s: %s", a.A, a.B, a.Reason))
		if len(lines) >= 4 {
			break
		}
	}
	if noNote != "" {
		lines = append(lines, strings.TrimSpace(noNote))
	}
	if professionGoldWord.MatchString(text) {
		lines = append(lines, "- "+pairingGoldLine)
	}
	head := "Profession pairings (the advisor's curated notes, best fit for the character first; the game data holds no rule that a pair must be taken, any two primary professions are fine, and Cooking, Fishing and First Aid cost no slot; answer from these, name no other pairing):\n"
	if len(lines) == 0 {
		return ""
	}
	return head + strings.Join(lines, "\n")
}

// inMentionOrder is the professions in the order the question first names them.
func inMentionOrder(t string, profs []string) []string {
	at := func(name string) int {
		best := len(t)
		for _, p := range trainerProfessions {
			if p.name != name {
				continue
			}
			for _, w := range p.words {
				if i := strings.Index(t, " "+w+" "); i >= 0 && i < best {
					best = i
				}
			}
		}
		return best
	}
	out := append([]string(nil), profs...)
	sort.SliceStable(out, func(i, j int) bool { return at(out[i]) < at(out[j]) })
	return out
}
