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

// TransportListFacts is the advisor's hand-written list of boat, zeppelin, tram and orb routes, with the side that may ride each and the Dark Portal, for a question that names a boat, a zeppelin, a dock or a
// crossing between continents; "" for any other question, and for a route question (how to get from one place to another), which is answered from the travel route the planner builds. The game data holds
// no transport row, so this list is the only ground a question about a port or a ride has.
func TransportListFacts(text string) string {
	text = currentText(text)
	if !transportListAsk.MatchString(text) || travelRouteAsk.MatchString(text) {
		return ""
	}
	list := route.TransportList()
	list = append(list, "Dark Portal: "+learn.DarkPortalEntrance+" leads to Outland and "+learn.DarkPortalExit+" leads back (both sides)")
	return "Transport routes (the advisor's own hand-written list, the one a plan's route steps use; it is not game data, which holds no boat, zeppelin, dock, pier or schedule row): " + strings.Join(list, "; ") +
		". Answer a boat, zeppelin or crossing question from this list only: say when a port, route or side asked about is not on it, and give no dock or pier position, schedule or ride time from memory."
}
