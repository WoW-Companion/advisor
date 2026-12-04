package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/levelup"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/route"
	"github.com/WoW-Companion/advisor/internal/store"
)

// placeAsk is a question that names a place, NPC or dungeon to find: what zone it is, where it is, how to
// get there, whether it is a dungeon. A name that neither the dataset nor the player's QuestieDB knows is a
// miss, and a miss is the cue to look the name up in the guides, whatever the kind of question.
var placeAsk = regexp.MustCompile(`(?i)\b(?:what|which) (?:zone|area|place|region|dungeon|raid|subzone|town|city|continent)\b|\bwhere (?:is|are|can i find|do i find)\b|\bhow (?:do i|to|can i) (?:get|go|travel|fly|run|ride) to\b|\b(?:route|path|directions?|travel|fly|go|run|take me) to\b|\b(?:is|are)\b.{1,60}\b(?:a|an|the) (?:new )?(?:zone|dungeon|raid|place|area|city|town)\b|\bwho is\b`)

// placeStop are capitalised words that are not a place: the question words, sides, classes and races.
var placeStop = map[string]bool{
	"what": true, "which": true, "where": true, "who": true, "how": true, "is": true, "are": true, "do": true, "does": true,
	"can": true, "i": true, "i'm": true, "i'd": true, "it": true, "the": true, "a": true, "an": true, "my": true, "me": true,
	"horde": true, "alliance": true, "wow": true, "forever": true, "classic": true, "azeroth": true, "kalimdor": true,
	"warrior": true, "paladin": true, "hunter": true, "rogue": true, "priest": true, "shaman": true, "mage": true, "warlock": true, "druid": true,
	"human": true, "dwarf": true, "gnome": true, "orc": true, "troll": true, "tauren": true, "undead": true, "night": true, "elf": true,
	"forsaken": true, "humans": true, "dwarves": true, "gnomes": true, "orcs": true, "trolls": true, "taurens": true, "elves": true, // a race as the player writes it, capitalised or plural: a race, no place the data lacks
	"id":  true,                                                                            // the raid ID of a lockout question
	"pvp": true, "pve": true, "bg": true, "bgs": true, "wsg": true, "av": true, "ab": true, // PvP and the battleground short names are no place the data lacks: the battleground line answers them
	"xp": true, "exp": true, // the experience points of a rested XP or kill XP question, no place
	"blood": true, "draenei": true, "also": true, "and": true, "or": true, "please": true, "tell": true, "show": true, "take": true,
}

// PlaceNames are the proper names a place question asks about: capitalised runs of words, at most
// maxPlaceNames, after the question words are dropped. Empty for any other question.
func placeNames(text string) []string {
	text = portalSpell.ReplaceAllString(currentText(text), " ") // "Teleport: Thunder Bluff" is a mage spell named for a city, no place called Teleport Thunder Bluff
	if !placeAsk.MatchString(text) {
		return nil
	}
	words := setPhraseWord.FindAllString(text, -1)
	var out []string
	for i := 0; i < len(words) && len(out) < 3; i++ {
		if !capital(words[i]) || placeStop[strings.ToLower(words[i])] {
			continue
		}
		j := i + 1
		for j < len(words) && j-i < 5 && (capital(words[j]) && !placeStop[strings.ToLower(words[j])] ||
			connectors[words[j]] && j+1 < len(words) && capital(words[j+1])) {
			j++
		}
		out = append(out, strings.Join(words[i:j], " "))
		i = j - 1
	}
	return out
}

// placeKnown reports whether the dataset or the player's QuestieDB holds the name.
func placeKnown(ds store.DataStore, qx *questie.Index, name string) bool {
	if qx.KnowsPlace(name) {
		return true
	}
	if ds == nil {
		return false
	}
	k := names.Normalize(name)
	for _, t := range []string{names.Npcs, names.Instances, names.Items, names.ItemSets} {
		if hits, _, err := names.Find(ds, t, name, 5); err == nil {
			for _, h := range hits {
				if names.Normalize(h.Name) == k {
					return true
				}
			}
		}
	}
	if rows, err := ds.SearchName("ui_maps", name, 5); err == nil {
		for _, r := range rows {
			if n := rowString(r, "name"); strings.EqualFold(n, name) || strings.EqualFold(n, name+" City") || strings.EqualFold(n, "The "+name) { // a player says "Stormwind", the map is "Stormwind City"; "Barrens" for "The Barrens"
				return true
			}
		}
	}
	return false
}

func rowString(r store.Row, k string) string { s, _ := r[k].(string); return s }

// advisorKnown reports whether a name a question puts beside its own subject is one the advisor's own tables hold: the holiday event, the port of a boat or zeppelin, or the capital of a class trainer the
// question is about. None is a place or an NPC the data lacks, so none is a cue to look the name up as a stranger: the event, transport and class trainer lines answer it.
func advisorKnown(text, name string) bool {
	text = currentText(text)
	if holidayAsk.MatchString(text) && (holidayAsk.MatchString(name) || len(questie.EventsNamed(name)) > 0) {
		return true
	}
	if transportListAsk.MatchString(text) && portNamed(name) {
		return true
	}
	if weaponMasterTitle.MatchString(name) && WeaponQuestion(text) {
		return true // "which city has a Weapon Master": the title of the trainers the weapon facts list, no place the data lacks
	}
	if gatherNodeName.MatchString(name) && (mineVerb.MatchString(text) || mineDo.MatchString(text) || herbWords.MatchString(text) || gatherNames.MatchString(text)) {
		return true // "which zone has Silver Vein", "where do I mine Mithril": an ore or herb node the gathering lines answer, no place the data lacks
	}
	if worldBossAsk.MatchString(text) && worldBossNamed(name) {
		return true // a world boss is the dataset's raid encounter (an instance_bosses row), no creature the npcs table must hold: the world boss line answers it
	}
	if rankTitle.MatchString(name) {
		return true // "the Expert cooking trainer": a profession rank, which the profession trainer and rank lines answer, is no place or NPC the data lacks
	}
	return trainerWhereAsk.MatchString(text) && levelup.IsClassCity(name)
}

// worldBossNamed is true when the name is one of the six world bosses, by its full name or its key ("Lord Kazzak", "Kazzak").
func worldBossNamed(name string) bool {
	n := strings.ToLower(name)
	for _, w := range worldBosses {
		if strings.Contains(n, w.key) {
			return true
		}
	}
	return false
}

// zoneAfterNode is the zone of a capitalised run that starts with an ore or herb name and a zone ("Copper in Durotar", "Silver Vein in Hillsbrad Foothills") in a question: the node is the gathering
// lines' own, so only the zone is a name the data may lack. The name is returned whole for any other run.
func zoneAfterNode(text, name string) string {
	if node, zone, ok := strings.Cut(name, " in "); ok && gatherNodeName.MatchString(node) {
		return zone
	}
	if node, ok := strings.CutSuffix(name, " in"); ok && gatherNodeName.MatchString(node) {
		return node // "Silver Vein in The Barrens": the run stops before "The", so only the node is left
	}
	return name
}

// gatherNodeName is a capitalised name that is an ore or herb node as a player says it: a node of the gathering table or the guide, or a bare metal ("Mithril", "Truesilver").
var gatherNodeName = regexp.MustCompile(`(?i)^(?:copper|tin|silver|gold|iron|mithril|truesilver|thorium|dark iron)$|^(?:` + gatherNamesBody + `)$`)

// portNamed is true when the name is a port of the transport list, in full or by its first word as a player says it: "Theramore" for Theramore Isle, "Menethil" for Menethil Harbor.
func portNamed(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	for port := range route.TransportNames() {
		if port == n || strings.HasPrefix(port, n+" ") {
			return true
		}
	}
	return false
}

// rankTitle is a capitalised run made only of a profession rank, a profession and the word trainer ("Expert", "Journeyman First Aid", "Artisan Fishing Trainer"), with at least one such word.
var rankTitle = regexp.MustCompile(`(?i)^(?:(?:apprentice|journeyman|expert|artisan|master|alchemy|blacksmithing|enchanting|engineering|herbalism|leatherworking|mining|skinning|tailoring|cooking|first aid|fishing|lockpicking|poisons|trainers?)\b\s*)+$`)

// weaponMasterTitle is the title of the NPCs who train weapon skills, as a capitalised run in a question.
var weaponMasterTitle = regexp.MustCompile(`(?i)^weapon (?:masters?|trainers?)$`)

// missedPlaces are the names a place question asks about that no source holds.
func missedPlaces(ds store.DataStore, qx *questie.Index, text string) []string {
	var miss []string
	for _, n := range placeNames(text) {
		n = zoneAfterNode(text, n)
		if !placeKnown(ds, qx, n) && !advisorKnown(text, n) {
			miss = append(miss, n)
		}
	}
	return miss
}

// placeMiss reports whether the question names a place the data does not hold.
func (c Config) placeMiss(q Question) bool {
	if len(placeNames(q.Text)) == 0 {
		return false
	}
	cc, ok := load(c, q.Character)
	if !ok {
		// No readable capture: only the dataset (when set) can name a place.
		var ds store.DataStore
		if c.Dataset != "" {
			ds = store.NewDir(c.Dataset)
		}
		return len(missedPlaces(ds, nil, q.Text)) > 0
	}
	return len(missedPlaces(cc.ds, cc.qx, q.Text)) > 0
}

// PlaceMissFacts is the line for a question that names a place, NPC or dungeon the data does not hold: say
// so, then say what the guides say, with sources. "" when every name is held.
func PlaceMissFacts(ds store.DataStore, qx *questie.Index, text string) string {
	miss := missedPlaces(ds, qx, text)
	if len(miss) == 0 {
		return ""
	}
	return "Not in the data: \"" + strings.Join(miss, "\", \"") + "\" is in neither the game data nor the player's QuestieDB (it may be new to WoW Forever). " +
		"Say so in one plain line, never \"no match\", and name no zone, level, position or route for it from memory. Then look it up in the WoW Forever guides " +
		"when you can read them, and say what the guide says, with its sources; when you cannot read them, say the guides may know it and offer Check guides."
}
