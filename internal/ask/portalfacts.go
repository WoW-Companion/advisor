package ask

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/levelup"
	"github.com/WoW-Companion/advisor/internal/store"
)

// portalAsk is a question that names a teleport or a portal; portalElsewhere is one of the portals that are no mage spell (the Dark Portal, a warlock's Portal of Summoning).
var (
	portalAsk       = regexp.MustCompile(`(?i)\b(?:portals?|teleport(?:s|ing|ed|ation)?)\b|\b(?:ports?|ported|porting)\s+(?:me|us|him|her|them|my\s+\w+|the\s+\w+|over|to)\b`)
	portalElsewhere = regexp.MustCompile(`(?i)\bdark portal\b|\bportal of summoning\b|\bsummoning\b`)
	portalSpell     = regexp.MustCompile(`(?i)\b(?:teleport|portal):`)
	// portalSpellCity is a mage spell named for a city ("Portal: Darnassus"): the city is no place asked about.
	// "Teleport Ironforge" and "portal to Stormwind", written with no colon, name the same spell.
	portalSpellCity = regexp.MustCompile(`(?i)\b(?:teleport|portal):\s*(?:the |thunder bluff|[a-z]+(?: city)?)|\b(?:teleport|portal)s?\s+(?:to\s+)?(?:the\s+)?(?:stormwind|ironforge|darnassus|exodar|orgrimmar|undercity|thunder bluff|silvermoon)\b(?: city)?`)
	// portalGroup is a mage's portal asked for by what it does: a spell that "takes my group to Stormwind", "opens a gate to Orgrimmar", "sends the party to Undercity".
	portalGroup = regexp.MustCompile(`(?i)\b(?:takes?|sends?|brings?|carr(?:y|ies)|transports?|ports?)\b[^.?!]{0,25}\b(?:group|party|raid|team|friends|everyone|others)\b|\bopen(?:s|ing)?\b[^.?!]{0,15}\b(?:gate|gates|doorway|doorways)\b|\b(?:gate|gates)\s+(?:to|for)\b`)
	portalWho   = regexp.MustCompile(`(?i)\b(?:who|which class(?:es)?|what class(?:es)?|anyone|someone|create\w*|cast\w*|conjure\w*|open\w*|mak\w+)\b`)
)

// portalGroupCity is a spell asked for by the group it takes to a city ("takes my group to Stormwind", "opens a gate to Orgrimmar", "sends the party to Undercity"): the city is no zone or dungeon asked
// about and the gate is no dungeon's door.
var portalGroupCity = regexp.MustCompile(`(?i)\b(?:takes?|sends?|brings?|carr(?:y|ies)|transports?|ports?|open(?:s|ing)?)\b[^.?!]{0,40}\b(?:gates?|doorways?|group|party|raid|team|friends|everyone|others)\b[^.?!]{0,15}\b(?:to|for)\s+(?:the\s+)?(?:stormwind|ironforge|darnassus|exodar|orgrimmar|undercity|thunder bluff|silvermoon)\b(?: city)?`)

// portalCity reports whether the text names a city one of the rows leads to.
func portalCity(rows []portalRow, text string) bool {
	t := strings.ToLower(text)
	for _, r := range rows {
		if strings.Contains(t, strings.ToLower(r.city)) {
			return true
		}
	}
	return false
}

// portalSides is the side of each city a mage teleports or portals to, from the advisor's own hand-written list (the class_spells rows carry a name and a level, no side).
var portalSides = map[string]string{
	"stormwind": "Alliance", "ironforge": "Alliance", "darnassus": "Alliance", "the exodar": "Alliance", "exodar": "Alliance",
	"orgrimmar": "Horde", "undercity": "Horde", "thunder bluff": "Horde", "silvermoon city": "Horde", "silvermoon": "Horde",
}

// portalOrder lists the cities in the order the facts give them: the Alliance's, then the Horde's, then any other destination.
var portalOrder = []string{"stormwind", "ironforge", "darnassus", "orgrimmar", "undercity", "thunder bluff"}

type portalRow struct {
	city             string
	teleport, portal int // the level of the spell, 0 when the class has none
}

// MagePortals are the mage's Teleport: and Portal: spells by the city each is named for, with the level it is learnable at, from class_spells; nil without rows.
func magePortals(ds store.DataStore) []portalRow {
	by := map[string]*portalRow{}
	var order []string
	for _, a := range levelup.Abilities(ds, "mage", nil) {
		kind, city, ok := strings.Cut(a.Name, ": ")
		kind = strings.ToLower(kind)
		if !ok || kind != "teleport" && kind != "portal" || len(a.Ranks) == 0 {
			continue
		}
		k := strings.ToLower(city)
		r := by[k]
		if r == nil {
			r = &portalRow{city: city}
			by[k] = r
			order = append(order, k)
		}
		if kind == "teleport" {
			r.teleport = a.Ranks[0].Level
		} else {
			r.portal = a.Ranks[0].Level
		}
	}
	var out []portalRow
	seen := map[string]bool{}
	for _, k := range portalOrder {
		if r := by[k]; r != nil {
			out = append(out, *r)
			seen[k] = true
		}
	}
	for _, k := range order {
		if !seen[k] {
			out = append(out, *by[k])
		}
	}
	return out
}

// PortalFacts is the mage's teleport and portal spells for a question that names a teleport or a portal and concerns a mage (the question says mage, names a "Teleport:" or "Portal:" spell, or the
// character is a mage and names no other class): each city a spell leads to with the level of its Teleport and its Portal, from class_spells, with the side of the city from the advisor's own list.
// "" for any other question, for the Dark Portal and a warlock's Portal of Summoning, and without the rows.
func PortalFacts(c character.Character, ds store.DataStore, text string) string {
	text = currentText(text)
	if ds == nil || portalElsewhere.MatchString(text) {
		return ""
	}
	rows := magePortals(ds)
	// a spell that takes the group to a city is a Portal, asked for with no word of one: only a mage's question, and only about a city the mage has a spell for
	group := !portalAsk.MatchString(text) && portalGroup.MatchString(text) && portalCity(rows, text) && (strings.EqualFold(c.Class, "MAGE") || slices.Contains(classesNamed(text), "mage"))
	if !portalAsk.MatchString(text) && !group {
		return ""
	}
	classes := classesNamed(text)
	mage := false
	for _, k := range classes {
		mage = mage || k == "mage"
	}
	if len(rows) == 0 {
		return ""
	}
	if !mage {
		// no mage named: a mage character's own question, or a question that asks who makes a portal to one of the cities, or names a "Teleport:" or "Portal:" spell of one
		if len(classes) > 0 || !strings.EqualFold(c.Class, "MAGE") && !(portalCity(rows, text) && (portalWho.MatchString(text) || portalSpell.MatchString(text))) {
			return ""
		}
	}
	var parts []string
	for _, r := range rows {
		var s []string
		if r.teleport > 0 {
			s = append(s, fmt.Sprintf("Teleport level %d", r.teleport))
		}
		if r.portal > 0 {
			s = append(s, fmt.Sprintf("Portal level %d", r.portal))
		}
		side := "no side in the advisor's list"
		if v := portalSides[strings.ToLower(r.city)]; v != "" {
			side = v + " city"
		}
		parts = append(parts, fmt.Sprintf("%s: %s (%s)", r.city, strings.Join(s, ", "), side))
	}
	own := ""
	switch strings.ToLower(strings.TrimSpace(c.Faction)) {
	case "horde":
		own = " This character is Horde: the Horde cities above are its own; an Alliance city's spell is an Alliance mage's."
	case "alliance":
		own = " This character is Alliance: the Alliance cities above are its own; a Horde city's spell is a Horde mage's."
	}
	return "Mage teleports and portals (class_spells, class mage: each spell is named for the city it leads to; a Teleport takes the caster, a Portal opens a gate for the group; the data gives only the level a spell is learnable at, " +
		"and says nothing of which side may learn it, its reagent, cost, cooldown or trainer): " + strings.Join(parts, "; ") + ". A mage learns the spells of its own side's cities only (the advisor's own list of city sides, not game data)." + own +
		" Say so when a destination asked about has no row above; name no destination, level, reagent or trainer from memory."
}
