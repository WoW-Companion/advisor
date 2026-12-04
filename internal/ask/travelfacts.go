package ask

import (
	"fmt"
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
var travelRouteAsk = regexp.MustCompile(`(?i)\bhow (?:do|can|should|would|could) (?:i|we)\b.{0,20}\b(?:get|go|travel|ride|run|walk|fly|make my way|head)\b.{0,12}\b(?:to|from)\b|\bhow (?:to|do you) (?:get|go|travel)\b.{0,12}\b(?:to|from)\b|\b(?:route|path|way|directions?)\b.{0,12}\b(?:from|to)\b.{2,}|\b(?:fastest|quickest|best|shortest) (?:way|route|path)\b.{0,12}\bto\b|\bhow (?:far|long)\b.{0,30}\bfrom\b.{2,40}\bto\b|\bhow (?:long|many (?:minutes|hours))\b[^.?!]{0,30}\b(?:walk|run|ride|travel|hike|get|go)\b[^.?!]{0,10}\b(?:to|from)\b[^.?!]{2,}|\bhow far\b[^.?!]{0,10}\bis\b[^.?!]{2,40}\bfrom\b[^.?!]{2,}|\b(?:walk(?:ing)?|run(?:ning)?|travel(?:ling)?|trip|ride|riding|on foot)\b[^.?!]{0,8}\b(?:times?|distance|duration)\b[^.?!]{0,15}\b(?:from|to|between)\b[^.?!]{2,}`)

// onFootAsk is a travel question that asks for the way on foot: its time is the walking time, with no flight, boat, zeppelin, tram or hearthstone in it.
var onFootAsk = regexp.MustCompile(`(?i)\bwalk(?:ing|s|ed)?\b|\bon foot\b|\bby foot\b|\bhik(?:e|es|ing)\b|\brun(?:ning)? (?:from|to)\b`)

var (
	travelFromTo = regexp.MustCompile(`(?i)\bfrom\s+(.+?)\s+to\s+(.+)$`)
	travelTo     = regexp.MustCompile(`(?i)\b(?:get|go|travel|ride|run|walk|fly|way|route|path|directions?|head)\b[^.?!]{0,12}?\bto\s+(.+)$`)
	travelToFrom = regexp.MustCompile(`(?i)^.*\bto\s+(.+?)\s+from\s+(.+)$`)
	travelFarIs  = regexp.MustCompile(`(?i)\bhow far\s+is\s+(?:it\s+)?(?:the (?:way|walk|trip|run)\s+)?(?:to\s+)?(.+?)\s+from\s+(.+)$`)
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
	if m := travelFarIs.FindStringSubmatch(text); m != nil {
		return clean(m[2]), clean(m[1])
	}
	if m := travelToFrom.FindStringSubmatch(text); m != nil {
		if f := clean(m[2]); !strings.EqualFold(f, "here") {
			return f, clean(m[1])
		}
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

// travelNotPlace is a destination that is a number, a skill or a level and no place: "150", "level 20 fast", "skill 300", and the tail of "the fastest way to get cooking to 225".
var travelNotPlace = regexp.MustCompile(`(?i)(?:^|\bto\s+)(?:(?:level|lvl|skill|rank|rep|reputation)\s+)?\d{1,3}(?:\s|$|[.,;:!?%)])`)

// travelCorpseWord is a corpse, a body, a ghost, a graveyard or a spirit healer, no place the travel graph holds.
var travelCorpseWord = regexp.MustCompile(`(?i)\b(?:corpses?|my body|ghosts?|graveyards?|spirit healers?)\b`)

// travelRoute is the route a travel question asks for; ok is false for any other question or when no destination is named.
func travelRoute(c character.Character, qx *questie.Index, ds store.DataStore, text string) (r route.TravelRoute, ok bool) {
	if !travelRouteAsk.MatchString(text) && !travelTimesAsk.MatchString(text) {
		return r, false
	}
	if travelCorpseWord.MatchString(text) && deathQuestion(text) {
		return r, false // the way back to a corpse or from a graveyard is the death line's, which names the zone a ghost runs to: the travel graph holds no corpse, body or graveyard
	}
	from, to := travelEnds(text)
	if to == "" || travelNotPlace.MatchString(to) {
		return r, false // "get first aid to 150" and "get to level 20" name a skill or a level, no place the travel graph holds
	}
	return route.Travel(c, qx, route.Options{Now: time.Now().Unix(), Geo: route.GeoFrom(ds), OnFoot: onFootAsk.MatchString(text)}, from, to), true
}

// TravelRouteFacts is the route for a travel question, from the same travel graph the plan uses; "" for any other question or
// when no destination is named.
func TravelRouteFacts(c character.Character, qx *questie.Index, ds store.DataStore, text string) string {
	r, ok := travelRoute(c, qx, ds, text)
	if !ok {
		return ""
	}
	rule := travelRouteRule
	if onFootAsk.MatchString(text) {
		rule += " The question asks for the walk: give the walking time above, on foot with no flight, boat, zeppelin, tram or hearthstone, and say a flight, boat or tram is not part of it."
	}
	if len(r.WalkSteps()) > 0 {
		rule += " " + travelListRule
	}
	return "Travel route (from the advisor's travel engine):\n" + r.Text() + "\n" + rule
}

// travelListRule is told to the model when the app will show the walking directions itself.
const travelListRule = "The app shows the walking directions above (the indented lines) under your answer as a numbered \"Route:\" list, word for word. " +
	"Do not restate, shorten or contradict them: give the summary, the hostile-territory warnings, the flight-point advice and any errands, and refer to the list for the way."

// WithTravelRoute appends the walking directions of a travel question's route to the answer as a numbered list, word for word
// and in order, whatever the model wrote. The text is unchanged when the question is no travel question or the route has no
// directions (a flight only, or no map bounds).
func WithTravelRoute(cfg Config, character, question, text string) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	cc, ok := load(cfg, character)
	if !ok {
		return text
	}
	r, ok := travelRoute(cc.c, cc.qx, cc.ds, question)
	if !ok {
		return text
	}
	return appendRouteList(text, r.WalkSteps())
}

func appendRouteList(text string, steps []string) string {
	if len(steps) == 0 {
		return text
	}
	var b strings.Builder
	b.WriteString(strings.TrimRight(text, "\n") + "\n\nRoute:")
	for i, s := range steps {
		fmt.Fprintf(&b, "\n%d. %s", i+1, s)
	}
	return b.String()
}
