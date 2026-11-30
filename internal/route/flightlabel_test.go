package route

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

// stubPlaces is a source that only names maps and the town a flight master stands in.
type stubPlaces struct {
	source
	towns map[int64]string
}

func (s stubPlaces) mapName(m int) string {
	return map[int]string{1: "Thunder Bluff", 2: "Desolace"}[m]
}
func (s stubPlaces) flightPlace(npc int64) string { return s.towns[npc] }

func flyText(t *testing.T, o *character.Observed, towns map[int64]string) string {
	t.Helper()
	c := character.Character{Faction: "Horde", Seen: o}
	flights := flightPoints(c, stubPlaces{towns: towns})
	legs := []leg{{from: "Thunder Bluff", to: "Desolace", e: edge{kind: edgeFlight}}}
	text, _ := legsText(legs, flights, nil, nil, nil)
	return text
}

func TestFlightLegNamesThePlace(t *testing.T) {
	tal := character.SeenFlight{NPC: 1, Name: "Tal", Map: 1, Faction: "Horde"}
	thalon := character.SeenFlight{NPC: 2, Name: "Thalon", Map: 2, Faction: "Horde"}
	tests := []struct {
		name  string
		seen  character.Observed
		towns map[int64]string
		want  string
	}{
		{"recorded node name", character.Observed{Flights: []character.SeenFlight{
			{NPC: 1, Name: "Tal", Map: 1, Faction: "Horde", Node: "Thunder Bluff, Mulgore"},
			{NPC: 2, Name: "Thalon", Map: 2, Faction: "Horde", Node: "Shadowprey Village, Desolace"}}},
			nil, "Fly from Thunder Bluff to Shadowprey Village (Desolace)"},
		{"captured nodes by position", character.Observed{Flights: []character.SeenFlight{
			{NPC: 1, Name: "Tal", Map: 1, X: 47, Y: 50, Faction: "Horde"}, {NPC: 2, Name: "Thalon", Map: 2, X: 36.3, Y: 29.4, Faction: "Horde"}},
			Nodes: []character.FlightNode{
				{ID: 22, Map: 1, X: 47.0, Y: 49.8, Name: "Thunder Bluff, Mulgore", State: "reachable"},
				{ID: 80, Map: 2, X: 36.0, Y: 30.0, Name: "Shadowprey Village, Desolace", State: "reachable"},
				{ID: 81, Map: 2, X: 66.0, Y: 6.0, Name: "Nijel's Point, Desolace", State: "unreachable"}}},
			map[int64]string{1: "The Pools of Vision"}, "Fly from Thunder Bluff to Shadowprey Village (Desolace)"},
		{"node too far away is ignored", character.Observed{Flights: []character.SeenFlight{tal, thalon},
			Nodes: []character.FlightNode{{ID: 80, Map: 2, X: 50, Y: 50, Name: "Shadowprey Village, Desolace"}}},
			nil, "Fly from Thunder Bluff flight point to Desolace flight point"},
		{"data town without a capture", character.Observed{Flights: []character.SeenFlight{tal, thalon}},
			map[int64]string{1: "The Pools of Vision", 2: "Shadowprey Village"}, "Fly from The Pools of Vision to Shadowprey Village (Desolace)"},
		{"zone fallback", character.Observed{Flights: []character.SeenFlight{tal, thalon}},
			nil, "Fly from Thunder Bluff flight point to Desolace flight point"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := flyText(t, &tc.seen, tc.towns)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			if strings.Contains(got, "Tal") && !strings.Contains(got, "Thunder") || strings.Contains(got, "Thalon") {
				t.Errorf("a flight master's name is the label: %q", got)
			}
		})
	}
}

func TestFlightLegChainsWithBoat(t *testing.T) {
	c := character.Character{Faction: "Horde", Seen: &character.Observed{Flights: []character.SeenFlight{
		{NPC: 1, Name: "Tal", Map: 1, Faction: "Horde", Node: "Thunder Bluff, Mulgore"},
		{NPC: 2, Name: "Thalon", Map: 2, Faction: "Horde", Node: "Ratchet, The Barrens"}}}}
	flights := flightPoints(c, stubPlaces{})
	legs := []leg{
		{from: "Thunder Bluff", to: "Desolace", e: edge{kind: edgeFlight}},
		{from: "Desolace", to: "Stranglethorn Vale", e: edge{kind: edgeTransport, label: "Boat from Ratchet to Booty Bay", via: "boat"}},
	}
	got, _ := legsText(legs, flights, nil, nil, nil)
	want := "Fly from Thunder Bluff to Ratchet (Desolace), then boat from Ratchet to Booty Bay, then ride to Stranglethorn Vale"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
