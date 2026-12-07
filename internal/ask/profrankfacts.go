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
var rankGeneral = regexp.MustCompile(`\b(?:ranks?|tiers?|upgrad\w+|skill (?:levels?|caps?|limits?|ceilings?|brackets?|thresholds?)|how high|(?:highest|max(?:imum)?) (?:skill|level|rank)|cap(?:ped)? (?:at|is|of))\b`)

// rankLearnLevel is a question for the character level that learning a profession asks, or for when to go back to its trainer, with no rank named: "what level do I need to learn cooking", "at what level can I
// start fishing", "when should I go back to the cooking trainer".
var rankLearnLevel = regexp.MustCompile(`\b(?:what|which|at what|minimum|lowest)\s+(?:character\s+)?levels?\b[^.?!]{0,30}\b(?:learn|train|start|begin|take up|pick up)\b|\b(?:visit|go (?:back )?to|return to|head back to|revisit|stop by)\b[^.?!]{0,25}\btrainers?\b`)

// rankNeeds is a word that asks what a rank takes, as opposed to where it is taught or what a recipe needs.
var rankNeeds = regexp.MustCompile(`\b(?:need|needs|needed|require|requires|required|requirements?|prerequisites?|level|skill|cost|costs|price|much|unlock|unlocks|reach|available|open|get|how|when|what|books?|manuals?)\b`)

// bookNameWords spells the Cookbook, the book of the Cooking ranks, as the profession and a book.
var bookNameWords = strings.NewReplacer(" cookbooks ", " cooking books ", " cookbook ", " cooking book ")

// professionsNamed are the professions a question names, in the order of trainerProfessions.
func professionsNamed(t string) []string {
	t = bookNameWords.Replace(t)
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
	// "what level do I need to learn cooking": the level that starts a profession is the Apprentice rank's, and the ranks after it ask a level of their own
	learnLevel := len(named) == 0 && !general && rankLearnLevel.MatchString(t)
	if len(named) == 0 && !general && !learnLevel || !rankNeeds.MatchString(t) {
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
	table := rankTable(ds)
	var lines []string
	for _, prof := range profs {
		rows, _ := ds.Filter("profession_tiers", store.Range{Column: "profession", Min: prof, Max: prof})
		if learnLevel {
			lines = append(lines, apprenticeLine(prof, table["Apprentice"]))
		}
		for _, tier := range rankOrder {
			if len(want) > 0 && !want[tier] {
				continue
			}
			if line := rankLine(rows, prof, tier, sides, table[tier]); line != "" {
				lines = append(lines, line)
			}
		}
		for n := range want {
			if n == "Master" && !hasTier(rows, "Master") {
				lines = append(lines, fmt.Sprintf("- Master %s: the dataset has no Master rank for %s (the guide's ranks stop at Artisan); state no skill or level for it.", prof, prof))
			}
			if n == "Apprentice" {
				lines = append(lines, apprenticeLine(prof, table["Apprentice"]))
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
		rangeLine(table, want) +
		"\nThe data holds no rank above Artisan. Where a row gives no character level, no trainer or no price, say the data gives none."
}

// rankSpan is one rank of the dataset's rank table (profession_notes, section ranks): the skills the rank covers and the character level it is learned at.
type rankSpan struct{ min, cap, level int64 }

// rankTable is the dataset's rank table by rank name: the same skill ranges and levels for every profession.
func rankTable(ds store.DataStore) map[string]rankSpan {
	rows, _ := ds.Filter("profession_notes", store.Range{Column: "section", Min: "ranks", Max: "ranks"})
	out := map[string]rankSpan{}
	for _, r := range rows {
		if name := str(r["subject"]); name != "" && num(r["skill_cap"]) > 0 {
			out[name] = rankSpan{num(r["skill_min"]), num(r["skill_cap"]), num(r["min_level"])}
		}
	}
	return out
}

// rangeLine is the skills each asked rank covers, from the rank table: "" when the table holds none of them. Every rank of the table when the question asks none by name.
func rangeLine(table map[string]rankSpan, want map[string]bool) string {
	var parts []string
	for _, tier := range append([]string{"Apprentice"}, rankOrder...) {
		sp, ok := table[tier]
		if !ok || len(want) > 0 && !want[tier] {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s skill %d to %d", tier, sp.min, sp.cap))
	}
	if len(parts) == 0 {
		return ""
	}
	return "\nSkill range of each rank (the dataset's rank table, the same for every profession): " + strings.Join(parts, "; ") + "."
}

// apprenticeLine is the first rank: no profession_tiers row, a character starts with it.
func apprenticeLine(prof string, sp rankSpan) string {
	if sp.cap == 0 {
		return fmt.Sprintf("- Apprentice %s: the dataset has no Apprentice row for %s (it is the rank a character starts with); state no skill or level for it.", prof, prof)
	}
	return fmt.Sprintf("- Apprentice %s: the rank a character starts with, no trainer or character level asked; it covers skill %d to %d (the dataset's rank table).", prof, sp.min, sp.cap)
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
func rankLine(rows []store.Row, prof, tier string, sides []string, span rankSpan) string {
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
	} else if span.level > 0 {
		level = fmt.Sprintf("character level %d (from the dataset's rank table; the guide row gives none)", span.level)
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

// levelBoundPlanFacts are the facts of a skill with no ranks (Lockpicking): the cap rule, no rank or trainer, the faction's
// route step for the character's skill and the next, the lockboxes in the bags. The step text comes from the dataset's
// route rows only, so a spot is never named from general knowledge.
func levelBoundPlanFacts(c character.Character, ds store.DataStore, prof string) string {
	pa := professions.ComputePath(c, ds, prof, 0, 1)
	body := strings.TrimSpace(professions.RenderPath(pa))
	if body == "" {
		return ""
	}
	return "The character HAS " + prof + " (it is one of their professions); never say they lack it. " + prof + " spots, the skill cap and the lockboxes come from these facts, never from general knowledge. Give the answer as: the cap rule in one line, the route step for their skill (place, zone, what to pick, any alternative and note), the next step and the level it needs, then the lockboxes in their bags.\n" + capRunes(body, planRunes)
}
