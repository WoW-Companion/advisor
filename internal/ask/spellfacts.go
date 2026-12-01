package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/levelup"
	"github.com/WoW-Companion/advisor/internal/store"
)

// spellLevelAsk is the wording of a question about when a class gets an ability or a rank: a level, a rank, learning, training or teaching it, or "when" it is had. A spell
// name in the question alone is no such question ("the best Frostbolt rotation").
var spellLevelAsk = regexp.MustCompile(`(?i)\b(?:levels?|lvl|ranks?|learn\w*|train\w*|teach\w*|unlock\w*|available|when (?:do|does|can|will|would|should|did)|how many)\b`)

// spellRankNumber is the rank a question names: "rank 3", "Rank III is not read", "third rank" is not either, only digits.
var spellRankNumber = regexp.MustCompile(`(?i)\brank\s*(\d{1,2})\b|\b(\d{1,2})(?:st|nd|rd|th)\s+rank\b`)

// spellTopRank is a question for the highest rank: "the max rank", "the highest rank", "the last rank".
var spellTopRank = regexp.MustCompile(`(?i)\b(?:highest|max(?:imum)?|top|last|final|best)\b.{0,20}\branks?\b|\branks?\b.{0,12}\b(?:max|maximum|highest|cap)\b`)

// trainerLevelsAsk is a question for the levels at which a class has something new to learn at its trainer: "what levels does a rogue learn new abilities", "which levels do I visit
// the class trainer".
var trainerLevelsAsk = regexp.MustCompile(`(?i)\b(?:levels|lvls)\b.{0,60}\b(?:new (?:spells?|abilit\w+|ranks?|skills?)|(?:spells?|abilit\w+|ranks?)\b.{0,30}\btrainers?|(?:class )?trainers?)\b|\b(?:new (?:spells?|abilit\w+|ranks?)|trainers?)\b.{0,40}\b(?:levels|lvls)\b`)

// trainerNPCLevelAsk is a question for the level of a class trainer itself (the NPC), not the level a player learns at: "what level is the mage trainer".
var trainerNPCLevelAsk = regexp.MustCompile(`(?i)\b(?:level|lvl) (?:is|are) (?:the |a |an |my )?(?:class|warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)\b.{0,25}\btrainers?\b|` +
	`\b(?:level|lvl) of (?:the |a |an |my )?(?:class|warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)\b.{0,25}\btrainers?\b|\b(?:class )?trainers?'?s? (?:npc )?(?:level|lvl)\b|` +
	`\bhow high (?:a )?(?:level )?(?:is|are) (?:the |a |an |my )?(?:class|warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)\b.{0,25}\btrainers?\b`)

const spellLevelHeader = "Class spell levels (class_spells: the level a rank becomes learnable; the data does not say whether a trainer teaches a rank or the class gets it on reaching the level, " +
	"and holds no training cost, so give none; give no level, rank or class for these spells from memory, and say plainly when a class has no row):"

const trainerNPCFact = "Class trainer level: the game data holds no class trainer NPC, level or position (trainers lists profession trainers only). Say so; give no trainer level from memory. " +
	"What the data does hold is the level each ability and rank is learnable at (class_spells), which the player's own level must reach to learn it."

// spellWords are the characters a spell name is compared on: letters, digits and the apostrophe, the rest spaces.
var spellWords = regexp.MustCompile(`[^a-z0-9' ]+`)

func normSpell(s string) string {
	return strings.Join(strings.Fields(spellWords.ReplaceAllString(strings.ToLower(s), " ")), " ")
}

// spellsNamed are the class spell names a question names, longest first, each cut from the question once it is read so that "Flash Heal" is not also "Heal".
func spellsNamed(known map[string][]string, text string) []string {
	t := " " + normSpell(text) + " "
	var names []string
	for n := range known {
		if len(n) >= 4 {
			names = append(names, n)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		if len(names[i]) != len(names[j]) {
			return len(names[i]) > len(names[j])
		}
		return names[i] < names[j]
	})
	var found []string
	for _, n := range names {
		k := normSpell(n)
		if k == "" {
			continue
		}
		if i := strings.Index(t, " "+k+" "); i >= 0 {
			found = append(found, n)
			t = t[:i+1] + strings.Repeat("#", len(k)) + t[i+1+len(k):]
		}
	}
	// the question's order, for the lines
	t0 := " " + normSpell(text) + " "
	sort.SliceStable(found, func(i, j int) bool {
		return strings.Index(t0, " "+normSpell(found[i])+" ") < strings.Index(t0, " "+normSpell(found[j])+" ")
	})
	if len(found) > 3 {
		found = found[:3]
	}
	return found
}

// SpellFacts is the facts for a question about when a class learns an ability or a rank, how many ranks a spell has, the levels a class trainer teaches at, or the level of a class
// trainer: every rank of the named spell and its level for the class the question names (else the character's class, else each class that has it), from class_spells; a plain
// statement when the class named has no such spell; the levels of a class with something new; the statement that the data holds no class trainer NPC or level. "" for any other question or without a
// dataset.
func SpellFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	var out []string
	classes := classesNamed(text)
	if trainerNPCLevelAsk.MatchString(text) {
		out = append(out, trainerNPCFact)
	}
	levelsAsk, spellAsk := trainerLevelsAsk.MatchString(text), spellLevelAsk.MatchString(text)
	if !levelsAsk && !spellAsk {
		return strings.Join(out, "\n")
	}
	known := levelup.SpellClasses(ds)
	names := spellsNamed(known, text)
	if levelsAsk && len(names) == 0 {
		cl := classes
		if len(cl) == 0 && c.Class != "" {
			cl = []string{strings.ToLower(c.Class)}
		}
		for _, k := range cl {
			if lv := levelup.TrainerLevels(ds, k); len(lv) > 0 {
				var s []string
				for _, n := range lv {
					s = append(s, strconv.Itoa(n))
				}
				out = append(out, fmt.Sprintf("Levels a %s learns a new ability or rank (class_spells; level 1 is what the class starts with, left out): %s. Give these as the levels a class trainer has something new; the data holds no training cost.", k, strings.Join(s, ", ")))
			}
		}
	}
	if spellAsk {
		if lines := spellLevelLines(c, ds, text, classes, known, names); len(lines) > 0 {
			out = append(out, spellLevelHeader+"\n"+strings.Join(lines, "\n"))
		}
	}
	return strings.Join(out, "\n")
}

// spellLevelLines is one line for each spell the question names and class it concerns.
func spellLevelLines(c character.Character, ds store.DataStore, text string, classes []string, known map[string][]string, names []string) []string {
	rank := 0
	if m := spellRankNumber.FindStringSubmatch(text); m != nil {
		rank, _ = strconv.Atoi(m[1] + m[2])
	}
	top := spellTopRank.MatchString(text)
	own := strings.ToLower(c.Class)
	var lines []string
	for _, n := range names {
		have := known[n]
		var want []string
		var none []string
		switch {
		case len(classes) > 0:
			for _, k := range classes {
				if hasClass(have, k) {
					want = append(want, k)
				} else {
					none = append(none, k)
				}
			}
		case hasClass(have, own):
			want = []string{own}
		default:
			want = have
			if len(want) > 4 {
				want = want[:4]
			}
		}
		shown := 0
		for _, k := range want {
			ab := levelup.Abilities(ds, k, map[string]bool{n: true})
			if len(ab) == 0 {
				if len(classes) > 0 {
					none = append(none, k)
				}
				continue
			}
			lines = append(lines, abilityLine(ab[0], rank, top))
			shown++
		}
		for _, k := range none {
			l := fmt.Sprintf("- %s: no class_spells row for a %s", titleSpell(n), k)
			if shown == 0 && len(have) > 0 {
				l += " (the dataset lists it for: " + strings.Join(have, ", ") + ")"
			}
			lines = append(lines, l+". Say a "+k+" has no such spell in the data.")
		}
	}
	return lines
}

func hasClass(l []string, k string) bool {
	for _, x := range l {
		if x == k {
			return true
		}
	}
	return false
}

// titleSpell is a lower-cased spell name as the dataset spells it, when only the lower-case is known: each word capitalised.
func titleSpell(n string) string {
	w := strings.Fields(n)
	for i, s := range w {
		if i == 0 || !strings.Contains(" of the and to in a ", " "+s+" ") {
			w[i] = strings.ToUpper(s[:1]) + s[1:]
		}
	}
	return strings.Join(w, " ")
}

// abilityLine is "- Frostbolt (mage): Rank 1 level 4; Rank 2 level 8; ... Rank 11 level 60. 11 ranks." with what the question asked for.
func abilityLine(a levelup.Ability, rank int, top bool) string {
	var parts []string
	for _, r := range a.Ranks {
		if r.Rank == 0 {
			parts = append(parts, fmt.Sprintf("level %d", r.Level))
		} else {
			parts = append(parts, fmt.Sprintf("Rank %d level %d", r.Rank, r.Level))
		}
	}
	l := fmt.Sprintf("- %s (%s): %s.", a.Name, a.Class, strings.Join(parts, "; "))
	if last := a.Ranks[len(a.Ranks)-1]; last.Rank > 0 {
		l += fmt.Sprintf(" %d ranks, the highest Rank %d at level %d.", len(a.Ranks), last.Rank, last.Level)
		if rank > 0 {
			if hit := rankAt(a, rank); hit >= 0 {
				l += fmt.Sprintf(" Rank %d: level %d.", rank, hit)
			} else {
				l += fmt.Sprintf(" There is no Rank %d.", rank)
			}
		}
	} else if rank > 1 {
		l += fmt.Sprintf(" It has no ranks, so no Rank %d.", rank)
	}
	if top && a.Ranks[len(a.Ranks)-1].Rank == 0 {
		l += " It has one rank only."
	}
	if a.Quest != "" {
		l += " A class quest teaches it: " + a.Quest + "."
	}
	return l
}

func rankAt(a levelup.Ability, rank int) int {
	for _, r := range a.Ranks {
		if r.Rank == rank {
			return r.Level
		}
	}
	return -1
}
