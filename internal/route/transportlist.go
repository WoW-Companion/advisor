package route

// TransportList is the advisor's own hand-written list of the zeppelin, boat, tram and orb routes the travel graph rides, one line each, worded as a route step is
// and with the side that may ride it: the same table the planner uses, so a question about a boat or a zeppelin is answered from the routes a plan would name.
func TransportList() []string {
	out := make([]string, 0, len(transports))
	for _, t := range transports {
		side := "both sides"
		switch t.faction {
		case "H":
			side = "Horde only"
		case "A":
			side = "Alliance only"
		}
		line := t.label + " (and back; " + side + ")"
		if t.to == "Riverglades" {
			line += ", from community guides, to be confirmed in game"
		}
		out = append(out, line)
	}
	return out
}
