package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// trainerNameAsk is a question that asks where a person stands or which zone or city holds them.
var trainerNameAsk = regexp.MustCompile(`(?i)\b(?:where|whereabouts|locat\w+|find|stands?|standing|which (?:zone|city|area)|what (?:zone|city|area)|directions?|coordinates?|how (?:do|can) i get to)\b`)

// trainerTitle are the words a player may leave off the front of a trainer's name ("Shurome" for "Master Mycologist Shurome").
var trainerTitle = map[string]bool{"master": true, "mycologist": true, "doctor": true, "dr": true, "grand": true, "high": true, "lord": true, "lady": true, "captain": true}

// NamedTrainerFacts is where each Weapon Master or profession trainer the question names stands, from weapon_masters (city, district, map position) and profession_tiers (the place the guides
// give, with the rank): "" for a question that does not ask where, names none of them, or has no dataset. The dataset holds no spawn point for any other NPC, so the line says to name none.
func NamedTrainerFacts(ds store.DataStore, text string) string {
	if ds == nil || !trainerNameAsk.MatchString(text) {
		return ""
	}
	q := " " + names.Normalize(text) + " "
	named := func(name string) bool {
		words := strings.Fields(names.Normalize(name))
		for len(words) > 0 {
			if len(words) > 1 || len(words[0]) >= 5 {
				if strings.Contains(q, " "+strings.Join(words, " ")+" ") {
					return true
				}
			}
			if !trainerTitle[words[0]] || len(words) == 1 {
				return false
			}
			words = words[1:]
		}
		return false
	}
	var lines []string
	seen := map[string]bool{}
	if rows, err := ds.Filter("weapon_masters", store.Range{Column: "npc_id", Min: int64(0), Max: int64(1 << 40)}); err == nil {
		for _, r := range rows {
			name := str(r["name"])
			if name == "" || !named(name) || seen[name] {
				continue
			}
			seen[name] = true
			where := str(r["city"])
			if p := str(r["place"]); p != "" {
				where += ", " + p
			}
			if x, y := fl(r["x"]), fl(r["y"]); x > 0 || y > 0 {
				where += fmt.Sprintf(" (map position %.1f, %.1f, percent of the city map)", x, y)
			}
			lines = append(lines, fmt.Sprintf("- %s: a %s Weapon Master, in %s", name, str(r["faction"]), where))
		}
	}
	if rows, err := ds.Filter("profession_tiers", store.Range{Column: "profession", Min: "A", Max: "~"}); err == nil {
		type entry struct{ place, side, how string }
		byName := map[string][]string{}
		info := map[string]entry{}
		var order []string
		for _, r := range rows {
			name := str(r["trainer_name"])
			if name == "" || !named(name) {
				continue
			}
			if _, ok := info[name]; !ok {
				order = append(order, name)
				how := str(r["how"])
				if how == "trainer" {
					how = ""
				}
				info[name] = entry{str(r["place"]), str(r["faction"]), how}
			}
			byName[name] = append(byName[name], str(r["profession"])+" "+str(r["tier"]))
		}
		sort.Strings(order)
		for _, name := range order {
			e := info[name]
			line := fmt.Sprintf("- %s: teaches %s", name, strings.Join(byName[name], ", "))
			if e.how != "" {
				line += " (as a " + e.how + ")"
			}
			if e.place != "" {
				line += ", in " + e.place
			}
			if e.side != "" {
				line += " (" + e.side + ")"
			}
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Trainers named (from the weapon_masters and profession_tiers tables; answer from these, not from memory; the dataset holds no map position for a profession trainer, so give none for one):\n" + strings.Join(lines, "\n")
}

func fl(v any) float64 { f, _ := v.(float64); return f }
