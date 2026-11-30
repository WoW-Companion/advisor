package server

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/route"
	"github.com/WoW-Companion/advisor/internal/store"
)

// TravelRouteInput is the travel_route argument.
type TravelRouteInput struct {
	Character string `json:"character,omitempty" jsonschema:"character name; omit when only one was captured"`
	From      string `json:"from,omitempty" jsonschema:"where the trip starts: a zone, town or flight point; omit for the character's position"`
	To        string `json:"to" jsonschema:"where the trip ends: a zone, town, flight point, or an NPC or quest giver by name"`
}

// TravelRouteOutput is the travel_route result.
type TravelRouteOutput struct {
	route.TravelRoute
	Text string `json:"text" jsonschema:"the route in words, to answer from"`
}

func addTravelTools(s *mcp.Server, cfg Config) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "travel_route",
		Description: "Answers 'how do I get from A to B?' for one captured character (by name; omit if only one) from the same travel graph the route plan uses: ordered legs " +
			"(fly, zeppelin, boat, tram, hearth, walk or ride) with the places, rough minutes and how each zone entered stands to the character's side (friendly, contested or hostile), " +
			"using ONLY the flight points the character has opened and the transports of their side. Also names the flight points to learn on the way and the faster route once one were learned. " +
			"Call it BEFORE suggesting any flight or route between places; never suggest a flight point that is not a leg of it (an unopened one may only be mentioned as 'learn it when you arrive'). " +
			"Teleports, portals and class spells are not included.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in TravelRouteInput) (*mcp.CallToolResult, TravelRouteOutput, error) {
		none := TravelRouteOutput{}
		if in.To == "" {
			return toolError("Give a destination (to)."), none, nil
		}
		f, errResult := load(cfg.SavedVariables)
		if errResult != nil {
			return errResult, none, nil
		}
		c, err := chosen(cfg, f, in.Character)
		if err != nil {
			return toolError(err.Error()), none, nil
		}
		qx := questie.ForSavedVariables(cfg.SavedVariables)
		var ds store.DataStore
		if cfg.Dataset != "" {
			ds = store.Shared(cfg.Dataset)
		}
		r := route.Travel(c, qx, route.Options{Now: time.Now().Unix(), Geo: route.GeoFrom(ds)}, in.From, in.To)
		return nil, TravelRouteOutput{r, r.Text()}, nil
	})
}
