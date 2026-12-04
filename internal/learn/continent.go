package learn

import (
	"strings"
	"unicode"
)

// continents maps a zone's name to its continent. The dataset has no continent column and
// Questie's area table names zones only, so the zones with a profession trainer or a city are listed.
var continents = func() map[string]string {
	m := map[string]string{}
	add := func(c string, zones ...string) {
		for _, z := range zones {
			m[strings.ToLower(z)] = c
		}
	}
	add("Eastern Kingdoms", "Elwynn Forest", "Stormwind City", "Dun Morogh", "Ironforge", "Loch Modan", "Westfall",
		"Redridge Mountains", "Duskwood", "Wetlands", "Arathi Highlands", "Hillsbrad Foothills", "Alterac Mountains",
		"Silverpine Forest", "Tirisfal Glades", "Undercity", "Western Plaguelands", "Eastern Plaguelands",
		"The Hinterlands", "Searing Gorge", "Burning Steppes", "Badlands", "Swamp of Sorrows", "Blasted Lands",
		"Stranglethorn Vale", "Deadwind Pass", "Eversong Woods", "Silvermoon City", "Ghostlands", "Isle of Quel'Danas",
		"Eastern Kingdoms", "Uldaman", "Riverglades", "Deathknell", "Coldridge Valley", "Northshire Valley", "Sunstrider Isle")
	add("Kalimdor", "Durotar", "Orgrimmar", "Mulgore", "Thunder Bluff", "Teldrassil", "Darnassus", "Darkshore",
		"Ashenvale", "Stonetalon Mountains", "The Barrens", "Northern Barrens", "Southern Barrens", "Desolace",
		"Feralas", "Dustwallow Marsh", "Thousand Needles", "Tanaris", "Un'Goro Crater", "Silithus", "Winterspring",
		"Felwood", "Moonglade", "Azshara", "Azuremyst Isle", "The Exodar", "Bloodmyst Isle", "Mount Hyjal", "Shen'dralas", "Darkspear Islands", "Kalimdor", "Valley of Trials", "Camp Narache", "Shadowglen", "Echo Isles", "Ammen Vale")
	add("Outland", "Hellfire Peninsula", "Zangarmarsh", "Terokkar Forest", "Nagrand", "Blade's Edge Mountains",
		"Netherstorm", "Shadowmoon Valley", "Shattrath City")
	return m
}()

// continentOf is the zone's continent, or "" when the zone is not known.
func continentOf(zone string) string { return continents[strings.ToLower(strings.TrimSpace(zone))] }

// ContinentOf is the zone's continent, or "" when the zone is not known.
func ContinentOf(zone string) string { return continentOf(zone) }

// zoneShort are the short names players type for a zone ("Hillsbrad", "STV", "the Barrens"), so a question that uses one still names a zone.
var zoneShort = []string{"hillsbrad", "stranglethorn", "stv", "arathi", "stonetalon", "redridge", "silverpine", "tirisfal", "barrens", "dustwallow", "ungoro", "un'goro", "wpl", "epl", "elwynn", "plaguelands"}

// ZoneIn reports whether the text names a zone the advisor knows, as whole words ("what level is Duskwood?").
func ZoneIn(text string) bool {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return r != '\'' && !unicode.IsLetter(r) })
	t := " " + strings.Join(words, " ") + " "
	for z := range continents {
		if strings.Contains(t, " "+z+" ") {
			return true
		}
	}
	for _, z := range zoneShort {
		if strings.Contains(t, " "+z+" ") {
			return true
		}
	}
	return false
}

// crossings are the ways between continents, by lower-case faction, from and to: the zeppelin or boat that joins
// Eastern Kingdoms and Kalimdor, and the Dark Portal that leads to Outland from the Blasted Lands.
var crossings = map[[3]string]string{
	{"horde", "Eastern Kingdoms", "Kalimdor"}:    "Zeppelin to Orgrimmar",
	{"horde", "Kalimdor", "Eastern Kingdoms"}:    "Zeppelin to Undercity",
	{"alliance", "Eastern Kingdoms", "Kalimdor"}: "Boat to Auberdine",
	{"alliance", "Kalimdor", "Eastern Kingdoms"}: "Boat to Menethil Harbor",
}

const (
	darkPortalIn  = "the Dark Portal in the Blasted Lands"
	darkPortalOut = "the Dark Portal in Hellfire Peninsula"
)

// DarkPortalEntrance and DarkPortalExit are the Dark Portal as a crossing names it, from the Blasted Lands side and from Hellfire Peninsula.
const (
	DarkPortalEntrance = darkPortalIn
	DarkPortalExit     = darkPortalOut
)

// Crossing is the travel step between two continents for a faction: "Zeppelin to Orgrimmar", or for
// Outland the Dark Portal (after the zeppelin or boat first when the player is on Kalimdor). "" when both
// are the same continent, or either is not known: the player then walks or rides.
func Crossing(faction, from, to string) string {
	if from == "" || to == "" || from == to {
		return ""
	}
	faction = strings.ToLower(strings.TrimSpace(faction)) // the capture says "Horde", a setting may say "horde"
	switch {
	case to == "Outland":
		if from == "Eastern Kingdoms" {
			return "Travel to " + darkPortalIn + " and step through"
		}
		if hub := crossings[[3]string{faction, from, "Eastern Kingdoms"}]; hub != "" {
			return hub + ", then " + darkPortalIn
		}
	case from == "Outland":
		if to == "Eastern Kingdoms" {
			return "Step through " + darkPortalOut
		}
		if hub := crossings[[3]string{faction, "Eastern Kingdoms", to}]; hub != "" {
			return "Step through " + darkPortalOut + ", then " + hub
		}
	}
	return crossings[[3]string{faction, from, to}]
}

// islands are the places the continent table puts on Kalimdor or the Eastern Kingdoms that stand on an island of their
// own: no flight and no road reaches them, only a boat or a portal.
var islands = map[string]string{
	"azuremyst isle": "Azuremyst Isle", "ammen vale": "Azuremyst Isle", "the exodar": "Azuremyst Isle", "bloodmyst isle": "Azuremyst Isle",
}

// Landmass is the piece of land a zone stands on: its continent, except for the islands off Kalimdor (Azuremyst Isle, Ammen Vale, the
// Exodar, Bloodmyst Isle), which a flight or a walk from the mainland never reaches. "" when the zone is not known.
func Landmass(zone string) string {
	if i := islands[strings.ToLower(strings.TrimSpace(zone))]; i != "" {
		return i
	}
	return continentOf(zone)
}
