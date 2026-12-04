package route

import (
	"cmp"
	"fmt"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/questie"
)

// Travel answers "how do I get from A to B?" from the same travel graph the plan uses: only the flight points the
// character has opened, the transports of the character's side and the zone borders. Teleports and portals are left out.

// Territory is how a zone stands to the character's side.
const (
	TerritoryFriendly  = "friendly"
	TerritoryContested = "contested"
	TerritoryHostile   = "hostile"
)

// Leg modes.
const (
	ModeFly    = "fly"
	ModeWalk   = "walk"
	ModeHearth = "hearth"
)

// zoneHolder is who holds a zone in Classic: "H", "A" or "C" (contested). The game data holds no such flag (ui_maps
// has no faction column and QuestieDB's areas name zones only), so this is written by hand from public game facts.
var zoneHolder = func() map[string]string {
	m := map[string]string{}
	add := func(side string, zones ...string) {
		for _, z := range zones {
			m[strings.ToLower(z)] = side
		}
	}
	add("H", "Orgrimmar", "Durotar", "The Barrens", "Mulgore", "Thunder Bluff", "Tirisfal Glades", "Undercity", "Silverpine Forest",
		"Eversong Woods", "Silvermoon City", "Ghostlands")
	add("A", "Stormwind City", "Elwynn Forest", "Westfall", "Redridge Mountains", "Duskwood", "Dun Morogh", "Ironforge", "Loch Modan",
		"Wetlands", "Teldrassil", "Darnassus", "Darkshore", "Azuremyst Isle", "The Exodar", "Bloodmyst Isle")
	add("C", "Hillsbrad Foothills", "Alterac Mountains", "Arathi Highlands", "The Hinterlands", "Western Plaguelands", "Eastern Plaguelands",
		"Badlands", "Searing Gorge", "Burning Steppes", "Swamp of Sorrows", "Blasted Lands", "Deadwind Pass", "Stranglethorn Vale",
		"Stonetalon Mountains", "Ashenvale", "Desolace", "Feralas", "Thousand Needles", "Dustwallow Marsh", "Tanaris", "Un'Goro Crater",
		"Silithus", "Felwood", "Winterspring", "Moonglade", "Azshara", "Riverglades")
	return m
}()

// ZoneTerritory is how a zone stands to a character's side: friendly, contested or hostile; "" when the zone is not listed
// or the character's side is not known.
func ZoneTerritory(c character.Character, zone string) string {
	h, side := zoneHolder[strings.ToLower(strings.TrimSpace(zone))], sideLetter(c)
	switch {
	case h == "" || side == "":
		return ""
	case h == "C":
		return TerritoryContested
	case h == side:
		return TerritoryFriendly
	}
	return TerritoryHostile
}

// TravelZone is a zone a leg enters and how it stands to the character's side.
type TravelZone struct {
	Zone      string `json:"zone"`
	Territory string `json:"territory,omitempty"`
}

// TravelLeg is one step of a travel route.
type TravelLeg struct {
	Mode    string       `json:"mode" jsonschema:"fly, zeppelin, boat, tram, portal, hearth or walk (walk or ride)"`
	From    string       `json:"from"`
	To      string       `json:"to"`
	Minutes int          `json:"minutes"`
	Text    string       `json:"text"`
	Zones   []TravelZone `json:"zones,omitempty" jsonschema:"the zones the leg enters, in order, each with how it stands to the character's side"`
	Steps   []string     `json:"steps,omitempty" jsonschema:"for a walk: one line per zone with the heading, where to leave it (map coordinates) and a place nearby"`
}

// TravelFaster is the route when one unknown flight point were learned.
type TravelFaster struct {
	Learn   string `json:"learn"`
	Minutes int    `json:"minutes"`
	Saves   int    `json:"saves"`
	Text    string `json:"text"`
}

// TravelRoute is the answer: ordered legs, the flight points to learn on the way and the faster route if one were learned.
type TravelRoute struct {
	From    string        `json:"from"`
	To      string        `json:"to"`
	Found   bool          `json:"found"`
	Minutes int           `json:"minutes"`
	Legs    []TravelLeg   `json:"legs"`
	Learn   []string      `json:"learn,omitempty" jsonschema:"flight points on the way the character has not opened yet"`
	Faster  *TravelFaster `json:"faster,omitempty"`
	Notes   []string      `json:"notes,omitempty"`
}

// fmRef is a flight master of the data and the zone it stands in.
type fmRef struct{ name, zone, place string }

// flightMasterZones are the data's flight masters that serve the character's side, by id order.
func flightMasterZones(c character.Character, qx *questie.Index) []fmRef {
	ids := make([]int, 0, 64)
	for id, e := range qx.Npcs {
		if e.IsFlightMaster() && sideServed(e.Faction, sideName(c)) {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	var out []fmRef
	for _, id := range ids {
		e := qx.Npcs[id]
		for _, sp := range e.Spawns {
			if a, ok := qx.Areas[sp.Area]; ok && a.Zone != "" {
				out = append(out, fmRef{e.Name, a.Zone, a.Sub})
				break
			}
		}
	}
	return out
}

// resolvePlace is the zone a place name stands in: a zone or city of the graph, a town or flight point of the data, or the
// zone an NPC (a quest giver, a flight master) spawns in. what is the NPC or place when one was matched by name.
func resolvePlace(c character.Character, g *graph, src *questieSource, name string) (zone, what string, ok bool) {
	zone, what, ok = resolveOne(c, g, src, name)
	if ok {
		return
	}
	// "Gorrik in the Badlands": the name before " in ", else the place after it.
	if a, b, found := strings.Cut(name, " in "); found {
		b = strings.TrimPrefix(strings.TrimSpace(b), "the ")
		if zone, what, ok = resolveOne(c, g, src, a); ok {
			return
		}
		return resolveOne(c, g, src, b)
	}
	return
}

func resolveOne(c character.Character, g *graph, src *questieSource, name string) (zone, what string, ok bool) {
	k := strings.ToLower(strings.TrimSpace(name))
	if k == "" {
		return "", "", false
	}
	if z, ok := placeBind(g, src, name); ok {
		return z, "", true
	}
	// An NPC by exact name, else by a name that contains the words.
	ids := make([]int, 0, 16)
	for id, e := range src.qx.Npcs {
		if strings.EqualFold(e.Name, name) || (len(k) >= 4 && strings.Contains(strings.ToLower(e.Name), k)) {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	best, bestExact := -1, false
	for _, id := range ids {
		e := src.qx.Npcs[id]
		if !sideServed(e.Faction, sideName(c)) {
			continue
		}
		if ex := strings.EqualFold(e.Name, name); best < 0 || (ex && !bestExact) {
			best, bestExact = id, ex
		}
	}
	if best < 0 {
		return "", "", false
	}
	e := src.qx.Npcs[best]
	for _, sp := range e.Spawns {
		if a, ok := src.qx.Areas[sp.Area]; ok && a.Zone != "" {
			return a.Zone, e.Name, true
		}
	}
	return "", "", false
}

// Travel is the route from one place to another for c. from "" is the character's position. A nil index gives a note and no
// route. opt.Now dates the hearthstone's readiness.
func Travel(c character.Character, qx *questie.Index, opt Options, from, to string) TravelRoute {
	out := TravelRoute{From: strings.TrimSpace(from), To: strings.TrimSpace(to), Legs: []TravelLeg{}}
	if qx == nil {
		out.Notes = []string{"No Questie data (install Questie for your client): places cannot be placed without it."}
		return out
	}
	src := &questieSource{qx: qx, opt: opt}
	g := newGraph(c)
	g.geo = opt.Geo.withLandmarks(qx)
	if opt.OnFoot {
		g.walkOnly()
	}
	var near *[2]float64
	if out.From == "" && c.Location != nil && c.Location.X != nil && c.Location.Y != nil {
		near = &[2]float64{*c.Location.X, *c.Location.Y}
	}
	if out.From == "" && c.Location != nil {
		out.From = c.Location.Zone
		if out.From == "" && c.Location.MapID != nil {
			out.From, _ = qx.ZoneForMap(*c.Location.MapID)
		}
	}
	if out.From == "" {
		out.Notes = []string{"No start given and the capture has no position for the character."}
		return out
	}
	start, _, ok := resolvePlace(c, g, src, out.From)
	if !ok {
		out.Notes = []string{"The advisor cannot place the start '" + out.From + "'."}
		return out
	}
	dest, _, ok := resolvePlace(c, g, src, out.To)
	if !ok {
		out.Notes = []string{"The advisor cannot place the destination '" + out.To + "'."}
		return out
	}
	flights, fms := flightPoints(c, src), flightMasterZones(c, qx)
	if opt.OnFoot {
		flights, fms = map[string][]flightPoint{}, nil
	}

	legs, minutes, ok := g.route(start, dest, flights)
	if !ok {
		out.Notes = []string{fmt.Sprintf("The travel graph does not join %s and %s.", start, dest)}
		if opt.OnFoot {
			out.Notes = []string{fmt.Sprintf("No way on foot joins %s and %s in the travel graph: a boat, zeppelin, tram or flight is the only way, so there is no walking time to give.", start, dest)}
		}
		return out
	}
	out.Found = true
	var hearthLeg *TravelLeg
	// The hearthstone, only when it is ready now and its bind is on a faster path.
	if wait, usable := c.HearthWait(cmp.Or(opt.Now, derefInt64(c.CapturedAt))); usable && wait == 0 && !opt.OnFoot {
		if hz, ok := placeBind(g, src, c.Hearth); ok && !strings.EqualFold(hz, start) {
			if hl, hm, ok := g.route(hz, dest, flights); ok && hearthMinutes+hm < minutes {
				legs, minutes = hl, hearthMinutes+hm
				hearthLeg = &TravelLeg{Mode: ModeHearth, From: start, To: hz, Minutes: hearthMinutes, Text: "Hearth to " + strings.TrimSpace(c.Hearth),
					Zones: []TravelZone{{hz, ZoneTerritory(c, hz)}}}
				start, near = hz, nil
			}
		}
	}
	out.Minutes = minutes
	if hearthLeg != nil {
		out.Legs = append(out.Legs, *hearthLeg)
	}
	out.Legs = append(out.Legs, travelLegs(c, legs, flights, g.geo, near)...)
	if len(out.Legs) == 0 {
		out.Notes = append(out.Notes, "Already there: "+dest+".")
	}

	// Flight points to learn: zones the route enters (or ends in) whose flight master the character has not opened.
	seen := map[string]bool{}
	entered := []string{dest}
	for _, l := range out.Legs {
		for _, z := range l.Zones {
			entered = append(entered, z.Zone)
		}
	}
	for _, z := range entered {
		k := strings.ToLower(z)
		if seen[k] || len(flights[k]) > 0 || strings.EqualFold(z, out.From) {
			continue
		}
		seen[k] = true
		for _, f := range fms {
			if strings.EqualFold(f.zone, z) {
				out.Learn = append(out.Learn, learnText(f, z))
				break
			}
		}
	}

	// The fastest route if one unknown flight point were learned (the hearthstone is left out of the comparison).
	plain, plainMin, _ := g.route(start, dest, flights)
	_ = plain
	var best *TravelFaster
	tried := map[string]bool{}
	for _, f := range fms {
		k := strings.ToLower(f.zone)
		if tried[k] || len(flights[k]) > 0 || learn.Landmass(f.zone) == "" {
			continue
		}
		tried[k] = true
		with := map[string][]flightPoint{}
		for z, p := range flights {
			with[z] = p
		}
		with[k] = []flightPoint{{zone: f.zone, label: cmp.Or(f.place, f.zone+" flight point"), ask: f.name}}
		wl, wm, ok := g.route(start, dest, with)
		if !ok || wm >= plainMin || (best != nil && wm >= best.Minutes) {
			continue
		}
		best = &TravelFaster{Learn: learnText(f, f.zone), Minutes: wm, Saves: plainMin - wm,
			Text: legsSummary(c, travelLegs(c, wl, with, g.geo, near))}
	}
	out.Faster = best
	return out
}

// learnText names a flight point to learn by its place, with the flight master as the secondary detail.
func learnText(f fmRef, zone string) string {
	if f.place == "" {
		return zone + " flight point (ask " + f.name + ")"
	}
	return f.place + " (" + zone + " flight point, ask " + f.name + ")"
}

// travelLegs words a path as legs: consecutive walks are one leg, each flight or transport its own.
func travelLegs(c character.Character, legs []leg, flights map[string][]flightPoint, geo *Geo, near *[2]float64) []TravelLeg {
	var out []TravelLeg
	for i := 0; i < len(legs); {
		l := legs[i]
		tz := func(z string) TravelZone { return TravelZone{z, ZoneTerritory(c, z)} }
		switch l.e.kind {
		case edgeTransport:
			out = append(out, TravelLeg{Mode: l.e.via, From: l.from, To: l.to, Minutes: l.e.minutes, Text: l.e.label, Zones: []TravelZone{tz(l.to)}})
			i++
		case edgeFlight:
			to := nearestPoint(flights[strings.ToLower(l.to)], nil)
			text := "Fly to " + flightWhere(to)
			if pts := flights[strings.ToLower(l.from)]; len(pts) > 0 {
				text = "Fly from " + nearestPoint(pts, nil).label + " to " + flightWhere(to)
			}
			out = append(out, TravelLeg{Mode: ModeFly, From: l.from, To: l.to, Minutes: l.e.minutes, Text: text, Zones: []TravelZone{tz(l.to)}})
			i++
		default:
			w := TravelLeg{Mode: ModeWalk, From: l.from}
			for i < len(legs) && legs[i].e.kind == edgeWalk {
				w.To = legs[i].to
				w.Minutes += legs[i].e.minutes
				w.Zones = append(w.Zones, tz(legs[i].to))
				i++
			}
			w.Text = "Walk or ride from " + w.From + " to " + w.To
			zones := []string{w.From}
			for _, z := range w.Zones {
				zones = append(zones, z.Zone)
			}
			var start *[2]float64
			if len(out) == 0 {
				start = near
			}
			w.Steps = geo.directions(zones, start, nil)
			out = append(out, w)
		}
	}
	return out
}

func legsSummary(c character.Character, legs []TravelLeg) string {
	parts := make([]string, 0, len(legs))
	for _, l := range legs {
		parts = append(parts, legText(l))
	}
	return strings.Join(parts, "; ")
}

// legText is a leg in words, with the zones that are not friendly flagged.
func legText(l TravelLeg) string {
	var flags []string
	for _, z := range l.Zones {
		switch z.Territory {
		case TerritoryHostile:
			flags = append(flags, z.Zone+" is enemy territory (hostile)")
		case TerritoryContested:
			flags = append(flags, z.Zone+" is contested")
		}
	}
	s := l.Text
	if l.Mode == ModeWalk && len(l.Steps) > 0 {
		s = "Walk or ride from " + l.From + " to " + l.To + fmt.Sprintf(" (about %d min)", l.Minutes)
		if len(flags) > 0 {
			s += ": " + strings.Join(flags, "; ")
		}
		return s + "\n   " + strings.Join(l.Steps, "\n   ")
	}
	if l.Mode == ModeWalk && len(l.Zones) > 0 {
		names := make([]string, 0, len(l.Zones))
		for _, z := range l.Zones {
			names = append(names, z.Zone)
		}
		s = "Walk or ride from " + l.From + " through " + strings.Join(names, ", ")
	}
	s += fmt.Sprintf(" (about %d min)", l.Minutes)
	if len(flags) > 0 {
		s += ": " + strings.Join(flags, "; ")
	}
	return s
}

// WalkSteps is the direction lines of every walk leg, in order, word for word; nil for a route with none (a flight
// only, or no map bounds to word the zones from).
func (r TravelRoute) WalkSteps() []string {
	var out []string
	for _, l := range r.Legs {
		if l.Mode == ModeWalk {
			out = append(out, l.Steps...)
		}
	}
	return out
}

// Text is the route in plain words for an answer: the legs in order, what to learn and the faster route.
func (r TravelRoute) Text() string {
	if !r.Found {
		return strings.Join(r.Notes, " ")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Route from %s to %s, about %d min:", r.From, r.To, r.Minutes)
	for i, l := range r.Legs {
		fmt.Fprintf(&b, "\n%d. %s", i+1, legText(l))
	}
	for _, n := range r.Notes {
		b.WriteString("\n" + n)
	}
	for _, l := range r.Learn {
		b.WriteString("\nLearn on arrival (not a leg of this route, the character has not opened it yet): " + l)
	}
	if f := r.Faster; f != nil {
		fmt.Fprintf(&b, "\nOnce %s is learned: about %d min (saves %d): %s", f.Learn, f.Minutes, f.Saves, f.Text)
	}
	return b.String()
}
