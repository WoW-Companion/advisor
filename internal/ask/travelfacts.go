package ask

import (
	"regexp"
	"strings"
	"time"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/route"
	"github.com/WoW-Companion/advisor/internal/store"
)

// travelRouteAsk is a question about the way from one place to another: "how do I get to Badlands", "how do I go from
// Orgrimmar to Badlands", "route from X to Y", "fastest way to Y".
var travelRouteAsk = regexp.MustCompile(`(?i)\bhow (?:do|can|should|would|could) (?:i|we)\b.{0,20}\b(?:get|go|travel|ride|run|walk|fly|make my way|head)\b.{0,12}\b(?:to|from)\b|\bhow (?:to|do you) (?:get|go|travel)\b.{0,12}\b(?:to|from)\b|\b(?:route|path|way|directions?)\b.{0,12}\b(?:from|to)\b.{2,}|\b(?:fastest|quickest|best|shortest) (?:way|route|path)\b.{0,12}\bto\b|\bhow (?:far|long)\b.{0,30}\bfrom\b.{2,40}\bto\b`)

var (
	travelFromTo = regexp.MustCompile(`(?i)\bfrom\s+(.+?)\s+to\s+(.+)$`)
	travelTo     = regexp.MustCompile(`(?i)\b(?:get|go|travel|ride|run|walk|fly|way|route|path|directions?|head)\b[^.?!]{0,12}?\bto\s+(.+)$`)
	travelTail   = regexp.MustCompile(`(?i)\s+(?:with|as|on|by|using|without|if|when|please|from here|at level|and then)\b.*$`)
)

// travelEnds are the start and destination a travel question names; from is "" when the question gives none (the
// character's position), to is "" when it names no destination.
func travelEnds(text string) (from, to string) {
	clean := func(s string) string {
		s = travelTail.ReplaceAllString(strings.TrimSpace(s), "")
		s = strings.Trim(s, " .?!,;:\"'")
		for _, p := range []string{"the ", "a ", "an "} {
			s = strings.TrimPrefix(s, p)
		}
		return s
	}
	if m := travelFromTo.FindStringSubmatch(text); m != nil {
		return clean(m[1]), clean(m[2])
	}
	if m := travelTo.FindStringSubmatch(text); m != nil {
		return "", clean(m[1])
	}
	return "", ""
}

const travelRouteRule = "Travel route: answer from the route above, leg by leg, in that order. It uses only the flight points the character has opened and the " +
	"boats and zeppelins of their side. Never offer a flight to or from a flight point that is not a leg of it; a flight point it lists to learn may be mentioned only as " +
	"\"learn it when you arrive\" (and the faster route only as what it would give once learned), never as a leg. Name the zones it marks hostile or contested as such. " +
	"Add no leg, port, zone or time from memory. Zone territory is the advisor's own hand-written list, not game data; teleports, portals and class spells are not in the route."

// TravelRouteFacts is the route for a travel question, from the same travel graph the plan uses; "" for any other question or
// when no destination is named.
func TravelRouteFacts(c character.Character, qx *questie.Index, ds store.DataStore, text string) string {
	if !travelRouteAsk.MatchString(text) && !travelTimesAsk.MatchString(text) {
		return ""
	}
	from, to := travelEnds(text)
	if to == "" {
		return ""
	}
	r := route.Travel(c, qx, route.Options{Now: time.Now().Unix(), Geo: route.GeoFrom(ds)}, from, to)
	return "Travel route (from the advisor's travel engine):\n" + r.Text() + "\n" + travelRouteRule
}
