package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// A question that asks whether a recipe is taught by a trainer, sold by a vendor, dropped or given by a quest ("is Elixir of the Mongoose from a trainer", "does the alchemy trainer teach
// Transmute: Arcanite", "is Thick Armor Kit a vendor recipe"). The recipe rows say whether a trainer teaches it or a recipe item does (learned_from); the dataset names few of the vendors
// and creatures that sell or drop a recipe item and none that give one as a quest reward, so a guide page may be read for the place. The question says no word of a recipe (it names the
// product), so the guide gate also looks the name up in the recipe rows (RecipeSourceGuide).

// recipeSourceAsk is a question about the way a recipe is had: a trainer, a vendor, a drop or a quest beside a word of teaching, learning, selling or dropping.
var recipeSourceAsk = regexp.MustCompile(`(?i)\b(?:trainers?|vendors?|merchants?|quest(?:s|line)?|drops?|dropped|bosses|mobs?)\b[^.?!]{0,60}\b(?:teach(?:es)?|taught|learn\w*|train(?:s|ed)?|sells?|sold|gives?|rewards?|source)\b|` +
	`\b(?:teach(?:es)?|taught|learn(?:ed|t)?|trained|sold|sells?|source|come|comes|came|got|get|gets)\b[^.?!]{0,40}\b(?:by|from|at|via|through|with)\b[^.?!]{0,12}\b(?:an? |the |any )?(?:\w+ )?(?:trainers?|vendors?|merchants?|quests?|drops?|bosses|mobs?)\b|` +
	`\b(?:trainers?|vendors?|drops?|quests?)\b[^.?!]{0,25}\b(?:recipes?|patterns?|plans|schematics?|formulas?)\b|\b(?:recipes?|patterns?|plans|schematics?|formulas?)\b[^.?!]{0,25}\b(?:trainers?|vendors?|drops?|quests?)\b|` +
	`\b(?:is|are|was|come|comes|came|get|got|gets|have|had)\b[^.?!]{0,60}\b(?:from|by)\b[^.?!]{0,12}\b(?:an? |the |any )?(?:\w+ )?(?:trainers?|vendors?|merchants?|quests?|drops?|bosses|mobs?)\b|` +
	`\b(?:how|where)\b[^.?!]{0,20}\b(?:learn\w*|get|obtain|acquire|unlock)\b[^.?!]{0,50}\b(?:recipes?|patterns?|plans|schematics?|formulas?)\b`)

// recipeSourceNot is a question about a class spell, a pet ability or an item: the trainer is a class trainer's.
var recipeSourceNot = regexp.MustCompile(`(?i)\b(?:class trainers?|spell ?book|talents?|rank \d+|pets?)\b`)

// recipeSourceProfessions are the skill lines whose recipes are named in the recipe rows.
var recipeSourceProfessions = []string{"Alchemy", "Blacksmithing", "Enchanting", "Engineering", "Leatherworking", "Tailoring", "Cooking", "First Aid", "Poisons", "Mining"}

// RecipeSourceGuide is true for a question about where, or from whom, a recipe is had that names a recipe of the dataset: the rows say what kind of source it has, a guide page names the place.
// false for any other question or without a dataset.
func RecipeSourceGuide(ds store.DataStore, text string) bool {
	if ds == nil || !recipeSourceAsk.MatchString(text) || recipeSourceNot.MatchString(text) {
		return false
	}
	t := strings.ToLower(text)
	for _, prof := range recipeSourceProfessions {
		rows, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		if err != nil {
			continue
		}
		for _, r := range rows {
			if n := strings.ToLower(str(r["name"])); len(n) >= 5 && wordIn(t, n) {
				return true
			}
		}
	}
	return false
}
