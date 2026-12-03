package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// A player names a weapon enchant by the effect's own name ("Crusader", "Mongoose", "Fiery Weapon") as often as by the formula's name ("Enchant Weapon - Crusader"). The formulas the dataset holds are
// the Enchanting recipe rows named "Enchant Weapon - <name>" and "Enchant 2H Weapon - <name>"; a short name the dataset holds no formula for (Mongoose, Executioner and the like) has no recipe, skill or
// materials in it, and the advisor must say so rather than leave the model to give them from memory.

// weaponEnchantNames are the short names of weapon enchants a player uses, in lower case.
var weaponEnchantNames = []string{"crusader", "mongoose", "fiery weapon", "icy chill", "lifestealing", "unholy weapon", "executioner", "battlemaster", "spellsurge", "blade ward", "blood draining",
	"lightning speed", "soulfrost", "sunfire", "savagery", "demonslaying", "dismantle"}

// enchantShortRE names a weapon enchant by its short name.
var enchantShortRE = regexp.MustCompile(`(?i)\b(?:` + strings.Join(weaponEnchantNames, "|") + `)\b`)

// enchantShortNot is a word of the same spelling that is no enchant: the paladin's Crusader Strike and Crusader Aura, Elixir of the Mongoose and the hunter's Mongoose Bite.
var enchantShortNot = regexp.MustCompile(`(?i)\b(?:crusader (?:strike|aura)|argent crusader|elixirs? of the mongoose|mongoose bite|mongoose elixirs?|sunfire (?:hammer|stalker))\b`)

// enchantShortCtx is a word that makes a bare short name an enchant on a weapon: the word enchant, the weapon or its kind, or a proc.
var enchantShortCtx = regexp.MustCompile(`(?i)\b(?:enchant\w*|weapons?|procs?|swords?|maces?|axes?|daggers?|staff|staffs|staves|polearms?|fist|two[- ]?hand\w*|one[- ]?hand\w*|2h|1h|main[- ]?hand|off[- ]?hand|formula|recipe)\b`)

// enchantShortNames are the short enchant names the lower-case question holds in a sense of an enchant: none for a Crusader Strike or an Elixir of the Mongoose, none when the question has no enchant or weapon word.
func enchantShortNames(t string) []string {
	if !enchantShortCtx.MatchString(t) {
		return nil
	}
	t = enchantShortNot.ReplaceAllString(t, " ")
	var out []string
	for _, n := range weaponEnchantNames {
		if wordIn(t, n) {
			out = append(out, n)
		}
	}
	return out
}

// enchantShortAsk is true for a question that names a weapon enchant by its short name.
func enchantShortAsk(text string) bool { return len(enchantShortNames(strings.ToLower(text))) > 0 }

// titleWords spells a lower-case enchant name the way a formula does: "fiery weapon" is "Fiery Weapon".
func titleWords(s string) string {
	w := strings.Fields(s)
	for i := range w {
		w[i] = strings.ToUpper(w[i][:1]) + w[i][1:]
	}
	return strings.Join(w, " ")
}

// enchantShortLines is a line for each weapon enchant the lower-case question names by its short name and no formula covers: the formula's line (skill, materials) when the dataset holds an
// "Enchant Weapon - <name>" or "Enchant 2H Weapon - <name>" recipe, and a line saying the data holds none otherwise. covered holds the formula names (lower case) a line already answers.
func enchantShortLines(ds store.DataStore, t string, covered map[string]bool) []string {
	names := enchantShortNames(t)
	if len(names) == 0 || ds == nil {
		return nil
	}
	recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Enchanting", Max: "Enchanting"})
	if err != nil {
		return nil
	}
	var lines []string
	for _, n := range names {
		title := titleWords(n)
		found := 0
		for _, r := range recs {
			name := str(r["name"])
			if name != "Enchant Weapon - "+title && name != "Enchant 2H Weapon - "+title {
				continue
			}
			found++
			if !covered[strings.ToLower(name)] {
				lines = append(lines, enchantRecipeLine(ds, r))
			}
		}
		if found == 0 {
			lines = append(lines, fmt.Sprintf("- %s (a weapon enchant): the data holds no Enchanting recipe named \"Enchant Weapon - %s\" or \"Enchant 2H Weapon - %s\", so it holds no skill, materials or teacher for it; name none from memory", title, title, title))
		}
	}
	return lines
}
