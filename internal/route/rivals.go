package route

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
)

// rivals.json is our own small table of rival quest pairs: taking one makes the other's faction
// hostile, so a player holds both only until they choose. Its "source" key says where it came from.
//
//go:embed rivals.json
var rivalsJSON []byte

type rivalSide struct {
	Quest   int    `json:"quest"`
	Name    string `json:"name"`
	Side    string `json:"side"`
	Faction string `json:"faction"`
	Raises  string `json:"raises"`
}

type rivalPair struct {
	Zone string    `json:"zone"`
	A    rivalSide `json:"a"`
	B    rivalSide `json:"b"`
}

var rivalTable = func() (t struct {
	Source string      `json:"source"`
	Pairs  []rivalPair `json:"pairs"`
}) {
	_ = json.Unmarshal(rivalsJSON, &t)
	return
}()

// rivalChoice is the pair both of whose quests the player holds and has not hidden; ok is false when
// q is not half of such a pair.
func rivalChoice(c character.Character, inLog []int, id int) (pair rivalPair, ok bool) {
	has := func(q int) bool {
		for _, l := range inLog {
			if l == q {
				return !c.IsHidden(q)
			}
		}
		return false
	}
	for _, p := range rivalTable.Pairs {
		if (id == p.A.Quest || id == p.B.Quest) && has(p.A.Quest) && has(p.B.Quest) {
			return p, true
		}
	}
	return rivalPair{}, false
}

// choiceWhy is the line shown for the pair: the plan asks, the player decides.
func (p rivalPair) choiceWhy() string {
	return fmt.Sprintf("Choose %s or %s (rivals): hide the one you skip", p.A.Side, p.B.Side)
}

var repLevelWord = regexp.MustCompile(`(?i)\b(neutral|friendly|honou?red|revered|exalted)\b`)

// repText is the leading words of a reputation objective ("Complete", "Reach") and the "with"/"/" joins.
var repLead = regexp.MustCompile(`(?i)^\s*(?:complete|reach|become|obtain|earn)?\s*(?:(?:neutral|friendly|honou?red|revered|exalted)\b\s*(?:/|,|or|and|with)?\s*)+`)

var repCount = regexp.MustCompile(`\d+\s*/\s*\d+`) // a count ("0/4") means a deed, not a level

// isReputationObjective reports whether o is a reputation level, not a place or a deed.
func isReputationObjective(o character.Objective) bool {
	if strings.EqualFold(o.Type, "reputation") {
		return true
	}
	return !repCount.MatchString(o.Text) && repLead.MatchString(o.Text) && strings.TrimSpace(repLead.ReplaceAllString(o.Text, "")) != ""
}

// reputationNote is the note a quest carries for a reputation objective: the level and faction, and
// what raises it when the rival table knows. need is the level word for the "needs X" turn-in.
func reputationNote(o character.Objective) (note, need string) {
	text := strings.TrimSpace(o.Text)
	need = "reputation"
	for _, w := range repLevelWord.FindAllString(text, -1) {
		need = strings.ToUpper(w[:1]) + strings.ToLower(w[1:]) // the highest one named is last
	}
	faction := strings.TrimSpace(strings.Trim(repLead.ReplaceAllString(text, ""), " :-/(),."))
	if faction == "" {
		faction = text
	}
	faction = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(faction, "with "), "With "))
	how := "the data doesn't say how"
	lf := strings.ToLower(faction)
	for _, p := range rivalTable.Pairs {
		for _, s := range []rivalSide{p.A, p.B} {
			if s.Faction != "" && strings.Contains(lf, strings.ToLower(s.Faction)) {
				how = s.Raises
				faction = s.Faction
			}
		}
	}
	return fmt.Sprintf("Reach %s with %s: %s", need, faction, how), need
}
