package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/questie"
)

// eventWhenAsk is a question for the dates of a holiday event, or for a list of them, when no event is named: when one runs, starts or ends, how long it lasts, which there are.
var eventWhenAsk = regexp.MustCompile(`(?i)\b(?:when|dates?|schedule|calendar|starts?|begins?|ends?|how long|lasts?|runs?|running|which|list|now|today|currently)\b`)

// eventNoWindow is the event a question names that the advisor's table holds no window for: the Darkmoon Faire comes monthly and the fishing contest weekly, which the table does not hold.
var eventNoWindow = regexp.MustCompile(`(?i)\b(?:darkmoon faire|(?:stranglethorn )?fishing extravaganza|extravaganza)\b`)

// EventWindowFacts is the usual dates of the holiday event a question names, from the advisor's own event table (the game moves each by a few days some years); with no event named, a question for
// the dates of the events, or which there are, gets every event's. The game data holds no event date, so this table is the only ground for a date outside the "Running today" lines. "" for any other question.
func EventWindowFacts(text string) string {
	text = currentText(text)
	if !holidayAsk.MatchString(text) {
		return ""
	}
	events := questie.EventsNamed(text)
	none := eventNoWindow.MatchString(text)
	if len(events) == 0 && !none {
		if !eventWhenAsk.MatchString(text) {
			return ""
		}
		events = questie.Events
	}
	var parts []string
	for _, e := range events {
		parts = append(parts, e.Name+" "+e.Window())
	}
	var b strings.Builder
	if len(parts) > 0 {
		b.WriteString("Holiday event windows (the advisor's own table of the usual dates; the game moves an event by a few days some years, so say \"usually\" and that the game's calendar decides; the game data holds no event date): " + strings.Join(parts, "; ") + ".")
	}
	if none {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString("The table holds no window for the Darkmoon Faire or the Stranglethorn Fishing Extravaganza: say so, give no date or day from memory, and read a guide page for it.")
	}
	return b.String()
}
