package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// classQuestClassWord maps what a class quest is asked by (the demon, the totem, the stance, the form, the pet, the mount) to the class whose quest it is, for a question that names no class.
var classQuestClassWord = []struct {
	re    *regexp.Regexp
	class string
}{
	{regexp.MustCompile(`(?i)\b(?:voidwalker|succubus|incubus|felhunter|felsteed|dreadsteed|demons?|minions?)\b`), "warlock"},
	{regexp.MustCompile(`(?i)\b(?:totems?|call of (?:the )?(?:earth|fire|water|air))\b`), "shaman"},
	{regexp.MustCompile(`(?i)\b(?:defensive stance|berserker stance|stances?)\b`), "warrior"},
	{regexp.MustCompile(`(?i)\b(?:bear|cat|aquatic|travel|moonkin) form\b|\bforms?\b`), "druid"},
	{regexp.MustCompile(`(?i)\b(?:tame beast|tam(?:e|ing)|pets?)\b`), "hunter"},
	{regexp.MustCompile(`(?i)\b(?:warhorse|charger|redemption)\b`), "paladin"},
}

// classQuestRowWord is a word of a question that is about a quest or its level, which a quest named by its title needs beside the title for the quest's row to be given.
var classQuestRowWord = regexp.MustCompile(`(?i)\bquests?\b|\blevels?\b|\blvl\b|\bwhen\b|\bwhere\b|\bwhat is\b`)

// ClassQuestRowFacts is the class quests the dataset holds: the quests players reported under a class's own heading in quests_observed, by title, level and side, for a question about the
// class quests of a class (named, else the one the demon, totem, stance, form, pet or mount names, else the character's) or about one of those quests by its title. The rows tie no quest to a
// spell, give no order, giver or reward, so the line says so and gives none from memory; a class with no row there is said to have none. "" for any other question.
func ClassQuestRowFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	rows, err := ds.Filter("quests_observed", store.Range{Column: "quest_id", Min: int64(1)})
	if err != nil || len(rows) == 0 {
		return ""
	}
	byClass := map[string][]store.Row{}
	for _, r := range rows {
		if cat, _ := r["category"].(string); cat != "" && isClassName(cat) {
			k := strings.ToLower(cat)
			byClass[k] = append(byClass[k], r)
		}
	}
	var classes []string
	// a quest named by its title, with a word of a quest or its level beside it, is the class's whose heading it sits under
	if classQuestRowWord.MatchString(text) {
		for _, id := range namedQuests(ds, text) {
			for k, rs := range byClass {
				for _, r := range rs {
					if qid, _ := r["quest_id"].(int64); qid == id && !containsStr(classes, k) {
						classes = append(classes, k)
					}
				}
			}
		}
	}
	if len(classes) == 0 {
		if !classQuestAsk.MatchString(text) {
			return ""
		}
		classes = classesNamed(text)
		if len(classes) == 0 {
			for _, w := range classQuestClassWord {
				if w.re.MatchString(text) {
					classes = []string{w.class}
					break
				}
			}
		}
		if len(classes) == 0 && c.Class != "" {
			classes = []string{strings.ToLower(c.Class)}
		}
	}
	sort.Strings(classes)
	var out []string
	for _, k := range classes {
		if !isClassName(k) {
			continue
		}
		out = append(out, classQuestRowLine(k, byClass[k]))
	}
	return strings.Join(out, "\n")
}

func containsStr(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// isClassName is true for the name of a playable class, in any case.
func isClassName(s string) bool {
	return containsStr(classOrder, strings.ToLower(s))
}

// classQuestRowLine is the line for one class: its reported quests grouped by side and level, or the statement that none is reported.
func classQuestRowLine(class string, rows []store.Row) string {
	head := strings.ToUpper(class[:1]) + class[1:]
	if len(rows) == 0 {
		return fmt.Sprintf("Class quests players reported for the %s (quests_observed, heading %q): none. The data names no %s class quest, title or level. Say so; give none from memory, and offer a guide page.", class, head, class)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, _ := rows[i]["level"].(int64)
		b, _ := rows[j]["level"].(int64)
		if a != b {
			return a < b
		}
		x, _ := rows[i]["quest_id"].(int64)
		y, _ := rows[j]["quest_id"].(int64)
		return x < y
	})
	type group struct {
		label  string
		titles []string
	}
	var groups []*group
	index := map[string]*group{}
	var top int64
	for _, r := range rows {
		side, _ := r["faction"].(string)
		if side == "" {
			side = "no side given"
		} else {
			side = strings.ToUpper(side[:1]) + side[1:]
		}
		lvl, _ := r["level"].(int64)
		label := fmt.Sprintf("%s, level %d", side, lvl)
		if lvl > top {
			top = lvl
		}
		if tag, _ := r["tag"].(string); tag != "" {
			label += fmt.Sprintf(" (a player's %q tag)", tag)
		}
		g := index[label]
		if g == nil {
			g = &group{label: label}
			index[label] = g
			groups = append(groups, g)
		}
		if title, _ := r["title"].(string); title != "" && !containsStr(g.titles, title) {
			g.titles = append(g.titles, title)
		}
	}
	var parts []string
	for _, g := range groups {
		parts = append(parts, g.label+": "+strings.Join(g.titles, ", "))
	}
	return fmt.Sprintf("Class quests players reported for the %s (quests_observed, heading %q; a title, a level and a side only, so no quest is tied to a spell, a minion, a totem, a stance, a form or a mount, and the data gives no order, giver or reward): %s. "+
		"The highest level reported is %d; the data names no other %s class quest. Say so; give no other class quest, level or order from memory, and a guide page may be read.", class, head, strings.Join(parts, "; "), top, class)
}
