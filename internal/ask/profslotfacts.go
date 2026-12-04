package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// profSlotAsk is a question about how many professions a character holds: the primary slots, whether Cooking, Fishing and First Aid take one, and how many professions may be learned.
var profSlotAsk = regexp.MustCompile(`(?i)\bhow many\b[^.?!]{0,30}\bprofessions?\b|\b(?:professions?|trade ?skills?)\b[^.?!]{0,25}\b(?:slots?|limit|maximum|max|cap)\b|\b(?:slots?|limit|maximum|max|cap)\b[^.?!]{0,25}\b(?:professions?|trade ?skills?)\b|\b(?:primary|main|secondary)\b[^.?!]{0,20}\b(?:professions?|skills?|trade ?skills?)\b|` +
	`\b(?:can|may|could|do|does)\b[^.?!]{0,30}\b(?:learn|have|take|pick|hold|know|keep|train)\b[^.?!]{0,30}\b(?:two|three|four|all|both|more than (?:two|2)|\d+)\b[^.?!]{0,25}\b(?:professions?|trade ?skills?|crafts|gathering)\b|\b(?:cooking|fishing|first aid)\b[^.?!]{0,30}\b(?:count|counts|take|takes|use|uses|cost|costs)\b[^.?!]{0,20}\b(?:slot|professions?|a profession)\b`)

// ProfessionSlotFacts is the dataset's rule on how many professions a character holds (profession_notes: the slots rule and which professions are primary or secondary), for a question about the profession limit. "" for any other question or when the data holds no rule.
func ProfessionSlotFacts(ds store.DataStore, text string) string {
	text = currentText(text)
	if ds == nil || !profSlotAsk.MatchString(text) {
		return ""
	}
	var rule string
	rows, _ := ds.Filter("profession_notes", store.Range{Column: "section", Min: "rules", Max: "rules"})
	for _, r := range rows {
		if strings.EqualFold(str(r["subject"]), "slots") {
			rule = str(r["text"])
		}
	}
	if rule == "" {
		return ""
	}
	var primary, secondary []string
	rows, _ = ds.Filter("profession_notes", store.Range{Column: "section", Min: "professions", Max: "professions"})
	for _, r := range rows {
		switch str(r["related"]) {
		case "primary":
			primary = append(primary, str(r["subject"]))
		case "secondary":
			secondary = append(secondary, str(r["subject"]))
		}
	}
	line := "Profession slots (the game data's rule; answer from it): " + rule
	if len(primary) > 0 && len(secondary) > 0 {
		line += fmt.Sprintf(" Primary professions: %s. Secondary professions (no slot): %s.", strings.Join(primary, ", "), strings.Join(secondary, ", "))
	}
	return line + " The rule holds no cost of dropping a profession and no limit on recipes; give none from memory."
}
