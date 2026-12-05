package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// skillColorWord is a recipe difficulty colour as a player writes it.
const skillColorWord = `(?:orange|yellow|green|gr[ae]y)`

// skillColorAsk is a question about the colour of a profession recipe or when it changes: "when does Linen Bandage turn grey", "what does a yellow recipe mean",
// "which colour gives guaranteed skill-ups", "when does it stop giving skill points". A colour beside a quest, an item or a mob is no such question.
var skillColorAsk = regexp.MustCompile(`(?i)\b(?:turn|turns|turned|turning|go|goes|going|become|becomes|change|changes|fade|fades)\b.{0,20}\b` + skillColorWord + `\b|` +
	`\b` + skillColorWord + `\b.{0,40}\b(?:recipes?|skill-?ups?|skill points?|skill gains?|crafts?|crafting|patterns?|schematics?|formulas?|trade ?skills?|professions?|difficulty)\b|` +
	`\b(?:recipes?|skill-?ups?|skill points?|crafts?|crafting|patterns?|schematics?|formulas?|trade ?skills?|professions?)\b.{0,40}\b` + skillColorWord + `\b|` +
	`\b(?:colou?rs?|difficulty|trivial)\b.{0,30}\b(?:recipes?|skill-?ups?|crafts?|patterns?|professions?|trade ?skills?)\b|\b(?:recipes?|skill-?ups?|crafts?|patterns?)\b.{0,30}\b(?:colou?rs?|difficulty|trivial)\b|` +
	`\b(?:stops?|stopped|no longer|quits?)\b.{0,20}\b(?:giv\w+|grant\w*|earn\w*|gett\w+|gain\w*|receiv\w*)\b.{0,15}\b(?:skill|skill-?ups?|points?)\b|\bguaranteed\b.{0,20}\bskill|` +
	`\bno more\b.{0,15}\b(?:skill|skill-?ups?|points?)\b|\b(?:until|till|up to|to) what (?:\w+ )?(?:skill|skill level)\b.{0,40}\b(?:craft\w*|make|making|smelt\w*|cook\w*|brew\w*|use|using|keep|level\w*)\b|` + skillColorMore)

// skillColorMore are the other ways to ask when a recipe stops raising skill, or for the skill range of a recipe: it "stops counting" or "stops being worth crafting", and "how high can I keep making" it.
const skillColorMore = `\bskill ranges?\b|\b(?:stops?|stopped|quits?)\b.{0,25}\b(?:counting|counts?|working|being (?:a )?(?:skill-?ups?|useful|worth)|worth (?:making|crafting|cooking|smelting|brewing|doing))\b|` +
	`\bhow (?:high|far|long)\b.{0,40}\b(?:keep|continue|carry on)\b.{0,20}\b(?:making|crafting|cooking|smelting|brewing|doing)\b`

// skillRangeAsk is a question for the skill range a recipe gives skill-ups over, in the words of a skill range rather than a colour: "what skill range gives skill-ups for Bronze Bar", "what is the skill up range
// for Runecloth Bag", "between which skill levels should I make Copper Dagger", "at which skill do I stop making Smelt Tin". It is a colour question for the recipe it names, and none without one.
var skillRangeAsk = regexp.MustCompile(`(?i)\bskill[- ]?(?:up )?(?:ranges?|levels?|brackets?)\b|\bskill[- ]ups?\b|\bskill up\b|\bstop(?:s|ped)?\s+(?:making|crafting|cooking|smelting|brewing|forging)\b`)

// skillGiveAsk is a question whether a craft still gives skill, put with a skill number ("does making Rough Bronze Leggings at skill 140 give skill", "is Smelt Tin still worth making at skill 70"): a colour question
// for the recipe it names, asked without a colour word. Without a skill number it is any question about a craft.
var skillGiveAsk = regexp.MustCompile(`(?i)\b(?:give|gives|giving|grant\w*|earn\w*|count\w*)\b.{0,20}\b(?:skill|skill-?ups?|skill points?)\b|\bstill (?:worth|useful|good|giving|give|gives|counts?)\b`)

// skillColorBare is a colour word or "colour" with no recipe word beside it: a question about a recipe it names ("what colour is Linen Bandage at skill 40") is a colour question,
// but with no recipe named it is not.
var skillColorBare = regexp.MustCompile(`(?i)\b(?:colou?rs?|` + skillColorWord + `)\b`)

// skillDifficultyBare is "difficulty" or "trivial" for a recipe at a skill ("what difficulty is Mageweave Bag at skill 200"): a recipe colour question when a recipe is named and a skill given, and no quest, mob or item word is beside it.
var skillDifficultyBare = regexp.MustCompile(`(?i)\b(?:difficulty|trivial)\b`)

// skillColorQuestWord marks a colour question about quests, mobs or items, which is not a recipe question.
var skillColorQuestWord = regexp.MustCompile(`(?i)\b(?:quests?|mobs?|creatures?|enemies|enemy|loot|drops?|gear|items?|armou?r|weapons?|nameplates?|con)\b`)

// skillAtNumber reads the skill a question gives: "at skill 100", "with 150 skill", "at 60", "at enchanting 8", "60 tailoring".
var skillAtNumber = regexp.MustCompile(`(?i)\b(?:skill(?: level| of| is| at)?|at|with|have|having|reach(?:ed)?|hit)\s*(\d{1,3})\b|\b(\d{1,3})\s*skill\b|\b` + skillProfession + `\s+(\d{1,3})\b|\b(\d{1,3})\s+` + skillProfession + `\b`)

// skillProfession is a profession as a player writes it beside the skill number ("at enchanting 8", "60 tailoring").
const skillProfession = `(?:alchemy|blacksmith(?:ing)?|enchant(?:ing)?|engineer(?:ing)?|herbalism|leatherwork(?:ing)?|mining|skinning|tailor(?:ing)?|cooking|first aid|fishing)`

// skillUpTalk makes a colour question that names an item a question about a craft's skill-up ("will crafting a green item raise my blacksmithing"): the item is what the craft makes.
var skillUpTalk = regexp.MustCompile(`(?i)\b(?:raise|level|improve|increase|train)\w*\b[^.?!]{0,25}\b(?:blacksmith\w*|tailor\w*|leatherwork\w*|alchem\w*|enchant\w*|engineer\w*|mining|cooking|first aid|skill|profession)\b|\bskill-?ups?\b|\bskill points?\b|\b(?:for|to get|to gain|to raise) (?:my |some |the )?(?:skill|skilling|skill-?ups?|skill points?)\b`)

// trivialSkillAsk is the grey skill asked in the trade's own word: "what is the trivial skill of Rugged Armor Kit". The words quest, mob or item beside it do not count (a kit is an item), but with no recipe named it gives nothing.
var trivialSkillAsk = regexp.MustCompile(`(?i)\btrivial\b`)

// skillColorRule is the game's own rule for the colours, from the recipe rows' two thresholds.
const skillColorRule = "Recipe colours (from the recipe rows: each holds the skill a recipe turns yellow and the skill it turns grey, and the skill it is learned at): orange from the skill the recipe is learned at up to its yellow skill, " +
	"yellow from its yellow skill, green from halfway between the yellow and grey skill, grey from its grey skill. Orange always gives a skill point, yellow usually, green seldom and grey never; " +
	"the data holds no skill-up chance for a colour, so name no percentage as the game's (the advisor plans with 1, 0.75 and 0.25 points a craft: its own estimate). " +
	"A recipe is a different colour at a different skill, so a colour answer names the recipe and the skill."

// SkillColorFacts is the colour thresholds of the recipes a question about a recipe colour names (by name, by the name of the recipe item, or linked as [Name]),
// from the recipe rows, with the colour at a skill the question gives, and the rule for the colours. "" for any other question.
func SkillColorFacts(ds store.DataStore, text string) string {
	asked := skillColorAsk.MatchString(text) || skillGiveAsk.MatchString(text) && skillAtNumber.MatchString(text) && !skillColorQuestWord.MatchString(text)
	ranged := skillRangeAsk.MatchString(text)
	if ds == nil || !asked && !ranged && !skillColorBare.MatchString(text) && !skillUpTalk.MatchString(text) && !(skillDifficultyBare.MatchString(text) && skillAtNumber.MatchString(text) && !skillColorQuestWord.MatchString(text)) && !trivialSkillAsk.MatchString(text) {
		return ""
	}
	t := smeltAliases(strings.ToLower(text))
	rows, _ := ds.Filter("recipes", store.Range{Column: "spell_id"})
	type hit struct {
		row  store.Row
		name string
	}
	var hits []hit
	seen := map[string]bool{}
	add := func(r store.Row) {
		key := fmt.Sprint(r["spell_id"])
		if name := str(r["name"]); name != "" && !seen[key] {
			seen[key] = true
			hits = append(hits, hit{r, name})
		}
	}
	for _, r := range rows {
		name := strings.ToLower(str(r["name"]))
		if len(name) >= 5 && strings.Contains(t, name) && (wordIn(t, name) || pluralNamed(t, name)) {
			add(r)
		}
	}
	for _, name := range recipeItemNames(text) {
		for _, r := range learn.RecipesOfItem(ds, name) {
			add(r)
		}
	}
	if len(hits) == 0 && (asked || ranged || skillAtNumber.MatchString(text)) && !skillColorQuestWord.MatchString(text) {
		// a recipe named as the item it makes ("Copper Bar", the recipe's Smelt Copper) is that recipe
		items, _ := ds.Filter("items", store.Range{Column: "id"})
		made := map[int64]bool{}
		for _, it := range items {
			if name := strings.ToLower(str(it["name"])); len(name) >= 5 && strings.Contains(t, name) && wordIn(t, name) {
				made[numOf(it["id"])] = true
			}
		}
		for _, r := range rows {
			if id := numOf(r["creates_item_id"]); id > 0 && made[id] {
				add(r)
			}
		}
	}
	if len(hits) == 0 && !asked {
		return "" // a colour word with no recipe named
	}
	if len(hits) == 0 && skillColorQuestWord.MatchString(text) && !recipeTalk.MatchString(text) && !skillUpTalk.MatchString(text) {
		return "" // a colour of a quest, a mob or an item
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(hits[i].name) > len(hits[j].name) })
	var kept []hit
	for _, h := range hits {
		inside := false
		for _, k := range kept {
			inside = inside || strings.Contains(strings.ToLower(k.name), strings.ToLower(h.name)) && str(k.row["skill_line_name"]) == str(h.row["skill_line_name"])
		}
		if !inside && len(kept) < maxRecipeSkills {
			kept = append(kept, h)
		}
	}
	skill := -1
	if m := skillAtNumber.FindAllStringSubmatch(text, -1); len(m) == 1 {
		for _, g := range m[0][1:] {
			if n, err := strconv.Atoi(g); err == nil && g != "" {
				skill = n
			}
		}
	}
	var lines []string
	for _, h := range kept {
		lines = append(lines, "- "+skillColorLine(h.row, h.name, skill))
	}
	if len(lines) == 0 {
		return skillColorRule
	}
	return skillColorRule + "\nRecipes named:\n" + strings.Join(lines, "\n")
}

// skillColorLine is one recipe's colour bands from its row, and its colour at skill (-1: none given).
func skillColorLine(r store.Row, name string, skill int) string {
	prof := str(r["skill_line_name"])
	if prof == "" {
		prof = "no profession in the data"
	}
	if r["yellow_skill"] == nil || r["grey_skill"] == nil {
		return fmt.Sprintf("%s (%s): the recipe row holds no yellow or grey skill, so its colours are not known; say so and name none.", name, prof)
	}
	learnAt, yellow, grey := int(i64(r["learn_skill"])), int(i64(r["yellow_skill"])), int(i64(r["grey_skill"]))
	green := (yellow + grey) / 2
	about := ""
	if str(r["learn_skill_source"]) == "estimate" {
		about = "about "
	}
	if yellow >= grey {
		orange := fmt.Sprintf("its learn skill %s%d is not below its yellow skill, so it has no orange band either", about, learnAt)
		if learnAt < yellow {
			orange = fmt.Sprintf("its orange runs from %s%d to %d, then grey from %d", about, learnAt, yellow-1, grey)
		}
		return fmt.Sprintf("%s (%s): the row gives yellow at %d and grey at %d, which leaves no yellow or green band; %s. The row may be complete (a few recipes go from orange to grey) or incomplete (a data gap): name no yellow or green band from it, and say a guide page may hold them.", name, prof, yellow, grey, orange)
	}
	var b strings.Builder
	orange := fmt.Sprintf("orange %s%d to %d", about, learnAt, yellow-1)
	if learnAt >= yellow {
		orange = fmt.Sprintf("no orange band (the row's learn skill %s%d is not below its yellow skill)", about, learnAt)
	}
	fmt.Fprintf(&b, "%s (%s): %s, yellow %d to %d, green %d to %d, grey from %d", name, prof, orange, yellow, green-1, green, grey-1, grey)
	if about != "" {
		b.WriteString(" (the learn skill is the data's own estimate)")
	}
	b.WriteString(".")
	if skill >= 0 {
		fmt.Fprintf(&b, " At skill %d it is %s.", skill, colourAtSkill(skill, learnAt, yellow, green, grey))
	}
	return b.String()
}

// colourAtSkill is the colour of a recipe at a skill; a skill under the recipe's learn skill is one the recipe cannot be learned at.
func colourAtSkill(skill, learnAt, yellow, green, grey int) string {
	switch {
	case skill >= grey:
		return "grey (no skill-up)"
	case skill >= green:
		return "green"
	case skill >= yellow:
		return "yellow"
	case skill >= learnAt || learnAt >= yellow:
		return "orange"
	}
	return fmt.Sprintf("below the skill the recipe is learned at (%d)", learnAt)
}

// pluralNamed is true when the lower-case question names the recipe in the plural ("Heavy Silk Bandages", "Mithril Headed Trouts"): a player puts bandages and dishes in the plural.
func pluralNamed(t, name string) bool {
	return strings.Contains(t, name+"s") && wordIn(t, name+"s") || strings.Contains(t, name+"es") && wordIn(t, name+"es")
}
