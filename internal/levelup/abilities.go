package levelup

import (
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// RankLevel is one rank of a class ability and the level the dataset says it becomes learnable at.
type RankLevel struct {
	Rank  int
	Level int
}

// Ability is one spell of a class with every rank the dataset lists and its level. A spell with no rank has one RankLevel of rank 0.
type Ability struct {
	Class string // lower-case class name
	Name  string
	Ranks []RankLevel // by rank; the lowest level of a rank
	Quest string      // the class quest that teaches a rank, when the dataset says one does
	// Talent is true when the dataset's talent_nodes lists the spell as a talent: a talent point buys its first rank, so the level of that rank is the lowest the spell can be had at (its
	// row's level), not the level a trainer teaches it; the trainer teaches the later ranks.
	Talent bool
}

// className is the lower-case class name of a dataset class_id.
func className(id int64) string {
	for k, v := range ClassIDs {
		if v == id {
			return strings.ToLower(k)
		}
	}
	return ""
}

// SpellClasses maps each class spell name in the dataset, lower-cased, to the classes (lower-case names) that list it; nil without class_spells.
func SpellClasses(ds store.DataStore) map[string][]string {
	if ds == nil {
		return nil
	}
	rows, err := ds.Filter("class_spells", store.Range{Column: "class_id", Min: int64(1), Max: int64(1 << 20)})
	if err != nil || len(rows) == 0 {
		return nil
	}
	out := map[string][]string{}
	for _, r := range rows {
		id, _ := r["class_id"].(int64)
		name, _ := r["name"].(string)
		cl := className(id)
		n := strings.ToLower(strings.TrimSpace(name))
		if cl == "" || n == "" {
			continue
		}
		if !hasString(out[n], cl) {
			out[n] = append(out[n], cl)
		}
	}
	return out
}

func hasString(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// Abilities lists a class's abilities among the lower-cased names (every ability when want is nil), each with its ranks and levels, in the dataset's order. What no class trainer
// or level gives is left out as the trainer list leaves it out: a talent or its effect, the passive half of a stance or form, and a rune ability. Two rows of one rank (the
// dataset lists a spell's rune variant beside it) are one rank at the lower level, and a rank-less row of a ranked spell is no rank.
func Abilities(ds store.DataStore, class string, want map[string]bool) []Ability {
	cid, ok := ClassIDs[strings.ToUpper(class)]
	if ds == nil || !ok {
		return nil
	}
	rows, err := ds.Filter("class_spells", store.Range{Column: "class_id", Min: cid, Max: cid})
	if err != nil || len(rows) == 0 {
		return nil
	}
	quest := questTaught(ds)
	talents := talentNames(ds, cid)
	late := lateRanked(ds, cid)
	byName := map[string]*Ability{}
	ranked := map[string]map[int]int{}
	plain := map[string]int{}
	var order []string
	for _, r := range rows {
		id, _ := r["spell_id"].(int64)
		name, _ := r["name"].(string)
		lv, _ := r["level"].(int64)
		rk, _ := r["rank"].(int64)
		n := strings.ToLower(strings.TrimSpace(name))
		if id == 0 || n == "" || want != nil && !want[n] || isRuneAbility(id, lv) || isTalentEffect(talents, name, rk, lv) || sideEffect(late, name, rk, lv) {
			continue
		}
		a := byName[n]
		if a == nil {
			a = &Ability{Class: strings.ToLower(class), Name: strings.TrimSpace(name), Talent: rk > 0 && talents[n]}
			byName[n] = a
			ranked[n] = map[int]int{}
			order = append(order, n)
		}
		if q := quest[id].Quest; q != "" && a.Quest == "" {
			a.Quest = q
		}
		if rk > 0 {
			if cur, has := ranked[n][int(rk)]; !has || int(lv) < cur {
				ranked[n][int(rk)] = int(lv)
			}
		} else if cur, has := plain[n]; !has || int(lv) < cur {
			plain[n] = int(lv)
		}
	}
	var out []Ability
	for _, n := range order {
		a := byName[n]
		if len(ranked[n]) > 0 {
			for rk, lv := range ranked[n] {
				a.Ranks = append(a.Ranks, RankLevel{rk, lv})
			}
			sort.Slice(a.Ranks, func(i, j int) bool { return a.Ranks[i].Rank < a.Ranks[j].Rank })
		} else {
			a.Ranks = []RankLevel{{0, plain[n]}}
		}
		out = append(out, *a)
	}
	return out
}

// Untrained is a class_spells row of a class that no class trainer teaches, and why: Kind is "talent" (a talent point buys it, so Level is the lowest it can be had at), "rune" (an
// engraving a rune item teaches) or "effect" (the passive or effect half of another spell).
type Untrained struct {
	Name  string // as the dataset spells it
	Kind  string
	Level int
}

// UntrainedSpells lists the rows of the class's class_spells that Abilities leaves out for want of a trainer (a talent or its effect, a rune ability, a passive or effect half), by lower-cased
// name among want (every name when want is nil), at the lowest level of the name's rows, in the dataset's order. A name Abilities lists with a rank is not here: the trainer teaches it.
func UntrainedSpells(ds store.DataStore, class string, want map[string]bool) []Untrained {
	cid, ok := ClassIDs[strings.ToUpper(class)]
	if ds == nil || !ok {
		return nil
	}
	rows, err := ds.Filter("class_spells", store.Range{Column: "class_id", Min: cid, Max: cid})
	if err != nil || len(rows) == 0 {
		return nil
	}
	listed := map[string]bool{}
	for _, a := range Abilities(ds, class, nil) {
		listed[strings.ToLower(a.Name)] = true
	}
	talents := talentNames(ds, cid)
	late := lateRanked(ds, cid)
	at := map[string]*Untrained{}
	var order []string
	for _, r := range rows {
		id, _ := r["spell_id"].(int64)
		name, _ := r["name"].(string)
		lv, _ := r["level"].(int64)
		rk, _ := r["rank"].(int64)
		n := strings.ToLower(strings.TrimSpace(name))
		if id == 0 || n == "" || listed[n] || want != nil && !want[n] {
			continue
		}
		kind := ""
		switch {
		case isRuneAbility(id, lv):
			kind = "rune"
		case hiddenName(name):
			kind = "effect"
		case isTalentEffect(talents, name, rk, lv):
			kind = "talent"
		case sideEffect(late, name, rk, lv):
			kind = "effect"
		}
		if kind == "" {
			continue
		}
		u := at[n]
		if u == nil {
			u = &Untrained{Name: strings.TrimSpace(name), Kind: kind, Level: int(lv)}
			at[n] = u
			order = append(order, n)
		} else if int(lv) < u.Level {
			u.Level = int(lv)
		}
	}
	var out []Untrained
	for _, n := range order {
		out = append(out, *at[n])
	}
	return out
}

// TrainerLevels are the levels at which a class has an ability or a rank to learn (class_spells, the same rows as Abilities), ascending and without a duplicate. A rank learnable
// at level 1 is what the class starts with, not a trainer visit, and is left out; so is the first rank of a talent, which a talent point buys.
func TrainerLevels(ds store.DataStore, class string) []int {
	seen := map[int]bool{}
	for _, a := range Abilities(ds, class, nil) {
		for i, r := range a.Ranks {
			if r.Level > 1 && !(a.Talent && i == 0) {
				seen[r.Level] = true
			}
		}
	}
	var out []int
	for lv := range seen {
		out = append(out, lv)
	}
	sort.Ints(out)
	return out
}
