package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/route"
)

// transportListAsk is a question that names a boat, zeppelin, ferry, airship or tram, a dock or pier, the Dark Portal, or a crossing between continents: where one is taken, which ports it joins, who may ride it,
// whether there is one between two places.
var transportListAsk = regexp.MustCompile(`(?i)\b(?:boats?|ships?|sail(?:s|ing)?|zeppelins?|ferr(?:y|ies)|airships?|trams?|docks?|piers?|dark portal|(?:which|what) ports?|sea ?ports?|orbs? of translocation)\b|\borbs?\b[^.?!]{0,30}\b(?:undercity|silvermoon)\b|\b(?:cross\w*|between)\b.{0,30}\b(?:kalimdor|eastern kingdoms|outland|continents?|the sea|the ocean)\b`)

// continentTripAsk is a question about getting to a continent ("how do I get to Outland", "how do I reach Kalimdor as Alliance"): the transport list's boats, zeppelins and Dark Portal, no zone the travel graph can place.
var continentTripAsk = regexp.MustCompile(`(?i)\b(?:get|go|travel|ride|fly|walk|way)\b[^.?!]{0,12}\b(?:to|into) (?:the )?(?:outland|kalimdor|eastern kingdoms)\b|\b(?:reach|enter) (?:the )?(?:outland|kalimdor|eastern kingdoms)\b`)

// darkPortalWords is the Dark Portal by name: a portal of the world, no capital city's service.
var darkPortalWords = regexp.MustCompile(`(?i)\bdark portal\b`)

// TransportListFacts is the advisor's hand-written list of boat, zeppelin, tram and orb routes, with the side that may ride each and the Dark Portal, for a question that names a boat, a zeppelin, a dock or a
// crossing between continents; "" for any other question, and for a route question (how to get from one place to another), which is answered from the travel route the planner builds. The game data holds
// no transport row, so this list is the only ground a question about a port or a ride has.
func TransportListFacts(text string) string {
	text = currentText(text)
	trip := continentTripAsk.MatchString(text)
	if !(transportListAsk.MatchString(text) || trip) || travelRouteAsk.MatchString(text) && !trip { // the travel graph holds no Outland zone: the way there is the Dark Portal, which only this list names
		return ""
	}
	list := route.TransportList()
	list = append(list, "Dark Portal: "+learn.DarkPortalEntrance+" leads to Outland and "+learn.DarkPortalExit+" leads back (both sides)")
	return "Transport routes (the advisor's own hand-written list, the one a plan's route steps use; it is not game data, which holds no boat, zeppelin, dock, pier or schedule row): " + strings.Join(list, "; ") +
		". Answer a boat, zeppelin or crossing question from this list only: say when a port, route or side asked about is not on it, and give no dock or pier position, schedule or ride time from memory."
}
