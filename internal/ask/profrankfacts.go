package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The facts for a question about what a profession rank needs ("what level do I need for Expert Cooking?", "what do I need for Artisan First Aid?", "what are the
// fishing ranks?"), from the dataset's profession_tiers: the skill and the character level each rank asks, how it is gained (a trainer, a book or a quest), who
// gives it and what it costs. The trainer facts answer where; this answers what it takes, for any profession and not only one the character has.

// rankOrder is the order the guide's ranks run in.
var rankOrder = []string{"Journeyman", "Expert", "Artisan", "Master"}

// rankWord is a rank named in a question.
var rankWord = regexp.MustCompile(`\b(apprentice|journeyman|expert|artisan|master)\b`)

// rankGeneral is a question about the ranks or tiers of a profession as a whole.
var rankGeneral = regexp.MustCompile(`\b(?:ranks?|tiers?)\b`)

// rankNeeds is a word that asks what a rank takes, as opposed to where it is taught or what a recipe needs.
var rankNeeds = regexp.MustCompile(`\b(?:need|needs|needed|require|requires|required|requirements?|prerequisites?|level|skill|cost|costs|price|much|unlock|unlocks|reach|available|open|get|how|when|what)\b`)

// professionsNamed are the professions a question names, in the order of trainerProfessions.
func professionsNamed(t string) []string {
	var out []string
	for _, p := range trainerProfessions {
		for _, w := range p.words {
			if strings.Contains(t, " "+w+" ") {
				out = append(out, p.name)
				break
			}
		}
	}
	return out
}

// ProfessionRankFacts are the rows of the dataset's profession_tiers for the ranks a question asks the needs of, on the side the question or the character has (both
// without one); "" for any other question, a question that names no rank or ranks word, or without a dataset.
func ProfessionRankFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	t := " " + spokenForm(text) + " "
	named := rankWord.FindAllString(t, -1)
	general := rankGeneral.MatchString(t)
	if len(named) == 0 && !general || !rankNeeds.MatchString(t) {
		return ""
	}
	profs := professionsNamed(t)
	if len(profs) == 0 || len(profs) > 2 {
		return ""
	}
	want := map[string]bool{}
	for _, n := range named {
		want[strings.ToUpper(n[:1])+n[1:]] = true
	}
	sides := trainerSides(c, text)
	var lines []string
	for _, prof := range profs {
		rows, _ := ds.Filter("profession_tiers", store.Range{Column: "profession", Min: prof, Max: prof})
		for _, tier := range rankOrder {
			if len(want) > 0 && !want[tier] {
				continue
			}
			if line := rankLine(rows, prof, tier, sides); line != "" {
				lines = append(lines, line)
			}
		}
		for n := range want {
			if n == "Master" && !hasTier(rows, "Master") {
				lines = append(lines, fmt.Sprintf("- Master %s: the dataset has no Master rank for %s (the guide's ranks stop at Artisan); state no skill or level for it.", prof, prof))
			}
			if n == "Apprentice" {
				lines = append(lines, fmt.Sprintf("- Apprentice %s: the dataset has no Apprentice row for %s (it is the rank a character starts with); state no skill or level for it.", prof, prof))
			}
		}
		if len(rows) == 0 {
			lines = append(lines, fmt.Sprintf("- %s: the dataset has no rank rows; state no skill or level for any rank.", prof))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Profession ranks (what each rank asks, from the wow-professions guide rows of the game data; answer from these, name no other skill, level or price from memory):\n" + strings.Join(lines, "\n") +
		"\nThe data holds no skill range for a rank beyond these rows and no rank above Artisan. Where a row gives no character level, no trainer or no price, say the data gives none."
}

func hasTier(rows []store.Row, tier string) bool {
	for _, r := range rows {
		if str(r["tier"]) == tier {
			return true
		}
	}
	return false
}

// rankLine is one rank's line: the skill and character level it asks, how it is gained, who gives it for the sides and the price.
func rankLine(rows []store.Row, prof, tier string, sides []string) string {
	var skills, levels, prices, givers []string
	how, found := "", false
	for _, r := range rows {
		if str(r["tier"]) != tier {
			continue
		}
		if f := str(r["faction"]); f != "" && !strings.EqualFold(f, "both") && !containsFold(sides, f) {
			continue
		}
		found = true
		if n := num(r["skill_required"]); n > 0 {
			skills = addOnce(skills, fmt.Sprint(n))
		}
		if n := num(r["min_level"]); n > 0 {
			levels = addOnce(levels, fmt.Sprint(n))
		}
		if n := num(r["cost_copper"]); n > 0 {
			prices = addOnce(prices, professions.Money(n))
		}
		if h := str(r["how"]); h != "" {
			how = h
		}
		if name := str(r["trainer_name"]); name != "" {
			g := name
			if p := str(r["place"]); p != "" {
				g += " in " + p
			}
			if h := str(r["how"]); h != "" && h != "trainer" {
				g += " (" + h
				if n := str(r["note"]); n != "" {
					g += ": " + n
				}
				g += ")"
			}
			if f := str(r["faction"]); f != "" && !strings.EqualFold(f, "both") && len(sides) > 1 {
				g += " [" + f + "]"
			}
			givers = addOnce(givers, g)
		}
	}
	if !found {
		return ""
	}
	need := fmt.Sprintf("needs %s skill %s", prof, orNone(skills, "(the data gives no skill)"))
	level := "the data gives no character level for it"
	if len(levels) > 0 {
		level = "character level " + strings.Join(levels, " or ")
	}
	gained := "trained by its trainer"
	switch how {
	case "book":
		gained = "learned from a book"
	case "quest":
		gained = "gained by a quest"
	}
	price := "no price in the data"
	if len(prices) > 0 {
		price = "price " + strings.Join(prices, " or ")
	}
	who := "the dataset names no trainer for it"
	if len(givers) > 0 {
		if len(givers) > maxTierTrainers {
			givers = givers[:maxTierTrainers]
		}
		who = "from " + strings.Join(givers, "; ")
	}
	return fmt.Sprintf("- %s %s: %s and %s; %s, %s; %s.", tier, prof, need, level, gained, who, price)
}

func orNone(l []string, none string) string {
	if len(l) == 0 {
		return none
	}
	return strings.Join(l, " or ")
}

func addOnce(l []string, s string) []string {
	for _, x := range l {
		if x == s {
			return l
		}
	}
	return append(l, s)
}

func containsFold(l []string, s string) bool {
	for _, x := range l {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
