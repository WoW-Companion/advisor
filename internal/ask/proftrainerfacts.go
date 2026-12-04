package ask

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The facts for a question about where a profession's trainer is ("where is the alchemy trainer?", "where do I learn herbalism?"), from the
// dataset's profession_tiers (the Forever guide trainers, with their places) and trainers (NPCs with a zone and no name or position), so the
// answer names no trainer from memory. The profession plan answers this for a profession the character has; this is for any other.

// trainerProfessions are the professions a trainer question names, by the word a player uses.
var trainerProfessions = []struct {
	name  string
	words []string
}{
	{"Alchemy", []string{"alchemy", "alchemist"}},
	{"Blacksmithing", []string{"blacksmithing", "blacksmith", "smithing"}},
	{"Enchanting", []string{"enchanting", "enchanter"}},
	{"Engineering", []string{"engineering", "engineer"}},
	{"Herbalism", []string{"herbalism", "herbalist"}},
	{"Leatherworking", []string{"leatherworking", "leatherworker"}},
	{"Mining", []string{"mining", "miner"}},
	{"Skinning", []string{"skinning", "skinner"}},
	{"Tailoring", []string{"tailoring", "tailor"}},
	{"Cooking", []string{"cooking", "cook"}},
	{"First Aid", []string{"first aid", "firstaid"}},
	{"Fishing", []string{"fishing", "angling", "fisherman", "fishermen", "angler"}},
}

// trainerRankWord is a rank a question may put between "learn" and the profession ("learn journeyman alchemy").
const trainerRankWord = `(?:(?:apprentice|journeyman|expert|artisan|master) )?`

var trainerWhereWord = regexp.MustCompile(`\b(?:where|who|which|find|locat\w*|nearest|closest|directions?|how (?:do|can) i get to)\b|\bhow (?:do|can|could|would|should|to) (?:i |we |you )?(?:learn|train)\b|\bcan (?:i|we) (?:learn|train|start|pick up|take up)\b|\b(?:is|are) there (?:a |an |any |the )?(?:\w+ ){0,3}(?:trainers?|teachers?|quests?|books?|cookbooks?)\b|\b(?:does|do|has|have)\b[^.?!]{0,40}\b(?:have|has|got|teach|train)\b[^.?!]{0,12}\b(?:a |an |any |the )?(?:\w+ ){0,3}(?:trainers?|teachers?)\b`)

// trainerAskers are, for each profession, the question shapes that ask its trainer: "the alchemy trainer", "trainer for alchemy" and "learn
// alchemy" (not "learn alchemy patterns", which asks a recipe).
var trainerAskers = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(trainerProfessions))
	for i, p := range trainerProfessions {
		var words []string
		for _, w := range p.words {
			words = append(words, regexp.QuoteMeta(w))
		}
		q := "(?:" + strings.Join(words, "|") + ")"
		out[i] = regexp.MustCompile(`\b` + q + `(?: profession)? trainers?\b|\btrainers? (?:who |that )?(?:gives?|offers?|teach(?:es)?|trains?|sells?) (?:me |us |the |a |an )?` + trainerRankWord + `(?:profession )?` + q + `\b|\btrainers? (?:for|of|in) (?:the )?(?:profession )?` + q + `\b|\b(?:learn|trains?|teaches?|taught|start|pick up|take up) (?:the |my |a |an )?` +
			trainerRankWord + `(?:profession )?` + q + `\b( (?:patterns?|recipes?|schematics?|formulas?|plans?|materials?|mats?)\b)?`)
	}
	return out
}()

// trainerBookAskers are, for each profession, the question shapes that ask for the book a rank is learned from ("the Expert Cookbook", "the Expert First Aid book"): the rank's book is sold or
// given where the profession's trainer rows name it, so the trainer facts answer it.
var trainerBookAskers = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(trainerProfessions))
	for i, p := range trainerProfessions {
		var words []string
		for _, w := range p.words {
			words = append(words, regexp.QuoteMeta(w))
		}
		q := "(?:" + strings.Join(words, "|") + ")"
		re := `\b(?:apprentice|journeyman|expert|artisan|master) (?:profession )?` + q + ` (?:books?|manuals?)\b`
		if p.name == "Cooking" {
			re += `|\b(?:expert |artisan |journeyman )?cook ?books?\b`
		}
		out[i] = regexp.MustCompile(re)
	}
	return out
}()

// profTrainerOf is the profession a question asks the trainer of: "the alchemy trainer", "trainer for tailoring", "where do I learn herbalism",
// "who teaches expert blacksmithing", "where can I train mining". "" for any other question.
func profTrainerOf(text string) string {
	t := " " + spokenForm(text) + " "
	if !trainerWhereWord.MatchString(t) {
		return ""
	}
	for i, re := range trainerAskers {
		for _, m := range re.FindAllStringSubmatch(t, -1) {
			if m[len(m)-1] == "" {
				return trainerProfessions[i].name
			}
		}
	}
	for i, re := range trainerBookAskers {
		if re.MatchString(t) {
			return trainerProfessions[i].name
		}
	}
	return ""
}

// maxTierTrainers caps the trainers listed for one rank.
const maxTierTrainers = 6

// ProfessionTrainerFacts are the trainers the dataset names for the profession a question asks the trainer of, on the character's side (both
// sides without one), rank by rank, and the places of the trainers it lists with no name; "" for any other question or without a dataset.
func ProfessionTrainerFacts(c character.Character, ds store.DataStore, text string) string {
	prof := profTrainerOf(text)
	if prof == "" || ds == nil {
		return ""
	}
	sides := trainerSides(c, text)
	tiers, _ := ds.Filter("profession_tiers", store.Range{Column: "profession", Min: prof, Max: prof})
	var lines []string
	unnamed := unnamedRanks(tiers, text, prof)
	for _, side := range sides {
		byTier := map[string][]string{}
		var order []string
		for _, r := range tiers {
			name, place, tier := str(r["trainer_name"]), str(r["place"]), str(r["tier"])
			if name == "" || tier == "" {
				continue
			}
			if f := str(r["faction"]); f != "" && !strings.EqualFold(f, "both") && !strings.EqualFold(f, side) {
				continue
			}
			entry := name
			if place != "" {
				entry += " in " + place
			}
			if how := str(r["how"]); how != "" && how != "trainer" {
				entry += " (" + how
				if n := str(r["note"]); n != "" {
					entry += ": " + n
				}
				entry += ")"
			}
			if _, ok := byTier[tier]; !ok {
				order = append(order, tier)
			}
			byTier[tier] = append(byTier[tier], entry)
		}
		var parts []string
		for _, tier := range order {
			es, more := byTier[tier], ""
			if len(es) > maxTierTrainers {
				es, more = es[:maxTierTrainers], fmt.Sprintf(" and %d more", len(es)-maxTierTrainers)
			}
			parts = append(parts, tier+": "+strings.Join(es, "; ")+more)
		}
		label := side
		if len(sides) == 1 {
			label = "For " + side
		}
		parts = append(parts, unnamed...)
		if len(parts) == 0 {
			lines = append(lines, label+": the dataset names no "+prof+" trainer.")
		} else {
			lines = append(lines, label+": "+strings.Join(parts, ". ")+".")
		}
	}
	where := "no zone"
	if zones := trainerZones(ds, prof, sides); len(zones) > 0 {
		where = strings.Join(zones, ", ")
	}
	capLine := ""
	if l := capitalTrainerLine(tiers, ds, text, prof, sides); l != "" {
		capLine = "\n" + l
	}
	return fmt.Sprintf("%s trainers (from the game data; answer from these): %s%s\nThe trainers table places %s trainer NPCs, with no name or position, in: %s. "+
		"The data holds no coordinates for any profession trainer. Name no trainer, city or coordinates beyond these; where it names none, say so. A profession trainer is not a class trainer.",
		prof, strings.Join(lines, " "), capLine, prof, where)
}

// capitals are the six capitals a trainer question names, by the word a player uses and the place the dataset gives its trainers.
var capitals = []struct{ word, place string }{
	{"orgrimmar", "Orgrimmar"}, {"undercity", "Undercity"}, {"thunder bluff", "Thunder Bluff"},
	{"stormwind", "Stormwind City"}, {"ironforge", "Ironforge"}, {"darnassus", "Darnassus"},
}

// capitalTrainerLine says, for each capital the question names, which of the profession's trainers the dataset places in it, or that it places none there. "" when no capital is named.
func capitalTrainerLine(tiers []store.Row, ds store.DataStore, text, prof string, sides []string) string {
	t := " " + spokenForm(text) + " "
	var out []string
	for _, c := range capitals {
		if !strings.Contains(t, " "+c.word+" ") {
			continue
		}
		var here []string
		for _, r := range tiers {
			if strings.EqualFold(str(r["place"]), c.place) && str(r["trainer_name"]) != "" {
				here = addOnce(here, str(r["tier"])+": "+str(r["trainer_name"]))
			}
		}
		switch {
		case len(here) > 0:
			out = append(out, fmt.Sprintf("In %s the dataset places %s.", c.place, strings.Join(here, "; ")))
		case slices.Contains(trainerZones(ds, prof, sides), c.place):
			out = append(out, fmt.Sprintf("In %s the trainers table places a %s trainer NPC with no name or position; the guide rows name none there.", c.place, prof))
		default:
			out = append(out, fmt.Sprintf("In %s the dataset places no %s trainer: say so and name none there; the trainers listed above stand elsewhere.", c.place, prof))
		}
	}
	return strings.Join(out, " ")
}

// sideWords are the words of a question that name a side: its name and its capitals.
var sideWords = map[string][]string{
	"Horde":    {"horde", "orgrimmar", "undercity", "thunder bluff"},
	"Alliance": {"alliance", "stormwind", "ironforge", "darnassus"},
}

// trainerSides are the sides a trainer answer covers: the side the question names (by its name or one of its capitals), both when it names
// both, else the character's own, else both.
func trainerSides(c character.Character, text string) []string {
	t := " " + spokenForm(text) + " "
	var named []string
	for _, side := range []string{"Horde", "Alliance"} {
		for _, w := range sideWords[side] {
			if strings.Contains(t, " "+w+" ") {
				named = append(named, side)
				break
			}
		}
	}
	switch {
	case len(named) == 1:
		return named
	case len(named) == 0:
		for _, s := range []string{"Horde", "Alliance"} {
			if strings.EqualFold(c.Faction, s) {
				return []string{s}
			}
		}
	}
	return []string{"Horde", "Alliance"}
}

// trainerZones are the zones the trainers table places the profession's trainers in, leaving out a continent and the other side's home zones.
func trainerZones(ds store.DataStore, prof string, sides []string) []string {
	rows, _ := ds.Filter("trainers", store.Range{Column: "profession", Min: prof, Max: prof})
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		z := str(r["zone_name"])
		if z == "" || z == "Kalimdor" || z == "Eastern Kingdoms" || seen[z] {
			continue
		}
		if side := gather.SideOfZone(z); side != "" {
			ok := false
			for _, s := range sides {
				ok = ok || strings.EqualFold(s, side)
			}
			if !ok {
				continue
			}
		}
		seen[z] = true
		out = append(out, z)
	}
	sort.Strings(out)
	return out
}

// unnamedRanks are the ranks the question names that the dataset gives no trainer for, one phrase each: a rank with a row and no name (Journeyman), the first rank and a rank above Artisan.
func unnamedRanks(tiers []store.Row, text, prof string) []string {
	t := " " + spokenForm(text) + " "
	var out []string
	for _, n := range rankWord.FindAllString(t, -1) {
		tier := strings.ToUpper(n[:1]) + n[1:]
		named, has := false, false
		for _, r := range tiers {
			if str(r["tier"]) == tier {
				has = true
				named = named || str(r["trainer_name"]) != ""
			}
		}
		switch {
		case tier == "Apprentice":
			out = addOnce(out, "Apprentice: no row in the data, no trainer named; a new character can learn it")
		case !has:
			out = addOnce(out, tier+": the dataset has no "+tier+" rank for "+prof)
		case !named:
			out = addOnce(out, tier+": a "+prof+" trainer teaches it, the dataset names none")
		}
	}
	return out
}
