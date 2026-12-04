package levelup

import (
	"fmt"
	"slices"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/questie"
)

// classCities are the capitals that hold a class trainer, by faction then class token, the usual one first and
// the others after it. A city only: the dataset holds no class trainers, so a named NPC comes from the player's
// own captures or their QuestieDB, never from this table. A class with no entry here (a faction that cannot play
// it) gets no line. The lists are the Classic class trainer lists of the Warcraft Wiki.
var classCities = map[string]map[string][]string{
	"horde": {"WARRIOR": {"Undercity", "Orgrimmar", "Thunder Bluff"}, "MAGE": {"Undercity", "Orgrimmar"}, "PRIEST": {"Undercity", "Orgrimmar", "Thunder Bluff"},
		"WARLOCK": {"Undercity", "Orgrimmar"}, "ROGUE": {"Undercity", "Orgrimmar"}, "HUNTER": {"Orgrimmar", "Thunder Bluff"},
		"SHAMAN": {"Orgrimmar", "Thunder Bluff"}, "DRUID": {"Thunder Bluff"}, "PALADIN": {"Silvermoon City"}},
	"alliance": {"WARRIOR": {"Stormwind City", "Ironforge", "Darnassus"}, "PALADIN": {"Stormwind City", "Ironforge"}, "ROGUE": {"Stormwind City", "Ironforge", "Darnassus"},
		"PRIEST": {"Stormwind City", "Ironforge", "Darnassus"}, "MAGE": {"Stormwind City", "Ironforge"}, "WARLOCK": {"Stormwind City", "Ironforge"},
		"HUNTER": {"Ironforge", "Darnassus"}, "SHAMAN": {"Ironforge"}, "DRUID": {"Darnassus"}},
}

// IsClassCity reports whether the name is a capital that holds a class trainer of either side, as a player writes it ("the Ironforge", "Stormwind", "stormwind city").
func IsClassCity(name string) bool {
	k := strings.TrimSuffix(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(name)), "the "), " city")
	for _, byClass := range classCities {
		for _, cities := range byClass {
			for _, c := range cities {
				if strings.TrimSuffix(strings.ToLower(c), " city") == k {
					return true
				}
			}
		}
	}
	return false
}

// flightsTo is the flight point with a direct flight to the city, by city then the zone it stands in.
var flightsTo = map[string]map[string]string{
	"undercity":       {"hillsbrad foothills": "Tarren Mill", "silverpine forest": "The Sepulcher"},
	"orgrimmar":       {"the barrens": "the Crossroads"},
	"stormwind city":  {"westfall": "Sentinel Hill", "redridge mountains": "Lakeshire", "duskwood": "Darkshire"},
	"ironforge":       {"loch modan": "Thelsamar", "wetlands": "Menethil Harbor"},
	"silvermoon city": {"ghostlands": "Tranquillien"},
}

// cityHome is the zone each capital stands beside: a character in it trains in that city when the class has a trainer
// there, not in another capital on the same continent.
var cityHome = map[string]string{
	"Undercity": "Tirisfal Glades", "Orgrimmar": "Durotar", "Thunder Bluff": "Mulgore", "Silvermoon City": "Eversong Woods",
	"Stormwind City": "Elwynn Forest", "Ironforge": "Dun Morogh", "Darnassus": "Teldrassil",
}

// raceCapitals are the capitals of the two races whose classes train in their own city, though the Classic lists above name
// no trainer there: the capital, the classes its trainers teach, and the zones around it whose characters train there. A
// draenei mage or shaman is not sent across the sea to Stormwind City or Ironforge, nor a blood elf mage to Undercity.
// Ghostlands is left out: its flight point reaches Undercity too, and the lists above stay the Classic ones.
var raceCapitals = []struct {
	city    string
	classes []string
	zones   []string
}{
	{"The Exodar", []string{"HUNTER", "MAGE", "PALADIN", "PRIEST", "SHAMAN", "WARRIOR"}, []string{"The Exodar", "Azuremyst Isle", "Ammen Vale", "Bloodmyst Isle"}},
	{"Silvermoon City", []string{"HUNTER", "MAGE", "PALADIN", "PRIEST", "ROGUE", "WARLOCK"}, []string{"Silvermoon City", "Eversong Woods", "Sunstrider Isle"}},
}

// raceCapitalFor is the race capital that trains the class for a character standing in zone, "" when there is none.
func raceCapitalFor(class, zone string) string {
	for _, rc := range raceCapitals {
		for _, z := range rc.zones {
			if strings.EqualFold(z, zone) && slices.Contains(rc.classes, strings.ToUpper(class)) {
				return rc.city
			}
		}
	}
	return ""
}

// TrainPlace is where the character should go to train class spells.
type TrainPlace struct {
	City    string
	From    string   // the flight point to fly from, when a known direct flight reaches the city
	Trainer *Trainer // the class trainer's NPC and position, only when a capture or QuestieDB names one
	Seen    bool     // the trainer is one the player opened
	Here    bool     // the character is already in the city
	Bound   bool     // the character's hearthstone is bound in the city, which the capture says
	Cross   string   // the zeppelin or boat to take first, when the city is on another continent than the zone
}

// ClassCity is the capital for the faction's class trainers, "" when none is known.
func ClassCity(faction, class string) string {
	if l := classCities[strings.ToLower(faction)][strings.ToUpper(class)]; len(l) > 0 {
		return l[0]
	}
	return ""
}

// ClassCities are every capital that holds a class trainer for the faction's class, the usual one first; nil for a
// class the faction cannot play.
func ClassCities(faction, class string) []string {
	return append([]string(nil), classCities[strings.ToLower(faction)][strings.ToUpper(class)]...)
}

// classCityFor is the capital to train in for a character standing in zone: the city itself when it holds the
// class trainer, else the class's city on the zone's continent (the one a flight from the zone reaches directly,
// when one does), else the usual one. A character in Durotar is not sent across the sea to Undercity when
// Orgrimmar has a trainer too, and one in Loch Modan goes to Ironforge, not past it to Stormwind City.
func classCityFor(faction, class, zone string) string {
	list := classCities[strings.ToLower(faction)][strings.ToUpper(class)]
	if len(list) == 0 {
		return ""
	}
	zone = strings.TrimSpace(zone)
	if c := raceCapitalFor(class, zone); c != "" {
		return c
	}
	for _, c := range list {
		if strings.EqualFold(c, zone) {
			return c
		}
	}
	for _, c := range list {
		if strings.EqualFold(cityHome[c], zone) {
			return c
		}
	}
	if cont := learn.ContinentOf(zone); cont != "" {
		first := ""
		for _, c := range list {
			if learn.ContinentOf(c) != cont {
				continue
			}
			if FlightFrom(c, zone) != "" {
				return c
			}
			if first == "" {
				first = c
			}
		}
		if first != "" {
			return first
		}
	}
	return list[0]
}

// TrainAt chooses the place to train class spells: a class trainer the player opened in the city or
// where they stand, else the class's trainer in the faction's city from QuestieDB, else the city alone.
// It never names an NPC or a position that no source holds.
func TrainAt(c character.Character, qx *questie.Index) (TrainPlace, bool) {
	if ClassCity(c.Faction, c.Class) == "" {
		return TrainPlace{}, false
	}
	var at questie.Where
	zone := ""
	if p := c.LastKnownPosition(); p != nil {
		at = questie.Where{MapID: p.MapID, Zone: p.Zone, X: p.X, Y: p.Y}
		zone = p.Zone
	}
	if zone == "" && c.Location != nil {
		zone = c.Location.Zone // the capture names the zone but gave no position
	}
	zone = strings.TrimSpace(zone)
	city := classCityFor(c.Faction, c.Class, zone)
	pl := TrainPlace{City: city, Here: strings.EqualFold(zone, city)}
	if t, ok := SeenClassTrainer(c); ok && (strings.EqualFold(t.Zone, city) || zone != "" && strings.EqualFold(t.Zone, zone)) {
		pl.City, pl.Trainer, pl.Seen = t.Zone, &t, true
		pl.Here = strings.EqualFold(zone, t.Zone)
	} else if t, ok := cityTrainer(c, qx, city, at); ok {
		pl.Trainer = &t
	}
	if !pl.Here {
		pl.From = FlightFrom(pl.City, zone)
		pl.Bound = c.Hearth != "" && strings.EqualFold(strings.TrimSpace(c.Hearth), pl.City)
		pl.Cross = learn.Crossing(c.Faction, learn.ContinentOf(zone), learn.ContinentOf(pl.City))
	}
	return pl, true
}

// cityTrainer is the character's class trainer for their faction that QuestieDB places in the city or in
// the zone they stand in; a trainer anywhere else (a starting area) is never offered.
func cityTrainer(c character.Character, qx *questie.Index, city string, at questie.Where) (Trainer, bool) {
	var best Trainer
	found := false
	for _, t := range qx.ClassTrainers(c.Class) {
		if !learn.FactionOK(qx.NpcFaction(t.ID), c.Faction) {
			continue
		}
		p, ok := qx.NpcPlace(t.ID, at)
		if !ok || !strings.EqualFold(p.Zone, city) && !(at.Zone != "" && strings.EqualFold(p.Zone, at.Zone)) {
			continue
		}
		if !found {
			best, found = Trainer{t.Name, p.Zone, p.X, p.Y, p.Map}, true
		}
	}
	return best, found
}

// Line is the plain fact: "Train at: Undercity (fly from Tarren Mill)".
func (p TrainPlace) Line(class string) string {
	class = strings.ToLower(class)
	var b strings.Builder
	b.WriteString("Train at: " + p.City)
	switch {
	case p.Trainer != nil && p.Seen:
		fmt.Fprintf(&b, ": %s (%.0f, %.0f), the class trainer you visited", p.Trainer.Name, p.Trainer.X, p.Trainer.Y)
	case p.Trainer != nil:
		fmt.Fprintf(&b, ": %s (%.0f, %.0f)", p.Trainer.Name, p.Trainer.X, p.Trainer.Y)
	default:
		fmt.Fprintf(&b, ", your %s trainer there", class)
	}
	var how []string
	if p.Cross != "" {
		how = append(how, strings.ToLower(p.Cross[:1])+p.Cross[1:])
	}
	if p.From != "" {
		how = append(how, "fly from "+p.From)
	}
	if p.Bound {
		how = append(how, "your hearthstone is bound there")
	}
	switch {
	case p.Here:
		b.WriteString(" (you are here)")
	case len(how) > 0:
		b.WriteString(" (" + strings.Join(how, "; ") + ")")
	}
	return b.String()
}

// FlightFrom is the flight point in zone with a direct flight to the city; "" when none is known.
func FlightFrom(city, zone string) string {
	return flightsTo[strings.ToLower(strings.TrimSpace(city))][strings.ToLower(strings.TrimSpace(zone))]
}
