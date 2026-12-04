package ask

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// bossLootWord is a word that asks what a boss, raid or dungeon gives: a drop, loot or the gear of a raid. bossLootStrict is the part of it that is about loot itself, enough
// beside a dungeon or instance word.
var (
	bossLootWord   = regexp.MustCompile(`(?i)\b(?:drops?|dropped|dropping|loot\w*|gear|pieces?|tier|weapons?|trinkets?)\b`)
	bossLootStrict = regexp.MustCompile(`(?i)\b(?:drops?|dropped|dropping|loot\w*)\b`)
	bossGearWord   = regexp.MustCompile(`(?i)\b(?:gear|pieces?|tier|weapons?|trinkets?|equipment)\b`)
	// bossGearCheck is a question of whether the character's own gear is enough for a dungeon, no question of what its bosses give.
	bossGearCheck = regexp.MustCompile(`(?i)\b(?:my|our) (?:gear|equipment)\b|\b(?:gear|equipment) (?:is|are|score|level|check|requirements?)\b|\b(?:enough|ready|good enough)\b[^.?!]{0,10}\b(?:gear|equipment)\b|\b(?:gear|equipment)\b[^.?!]{0,10}\b(?:enough|ready)\b`)
	// bossKindWord is a kind of item a player asks a boss for without the word drop ("a dagger from Edwin VanCleef", "a wand from the Scarlet Monastery bosses"); bossComeWord is how that is asked.
	bossKindWord = regexp.MustCompile(`(?i)\b(?:daggers?|swords?|axes?|maces?|staffs?|staves|polearms?|spears?|bows?|guns?|crossbows?|wands?|shields?|offhands?|off-hands?|fist weapons?|armou?r|mail|plate|leather|cloth|rings?|necklaces?|amulets?|cloaks?|capes?|helms?|helmets?|boots|gloves|gauntlets|bracers?|belts?|robes?|pants|leggings|shoulders?|upgrades?)\b`)
	bossComeWord = regexp.MustCompile(`(?i)\b(?:comes?|coming|came|found|find|get|gets|getting|got|have|has|had|good|best|worth|useful|usable|suit\w*|upgrade\w*|carry|carries|farm\w*)\b`)
	// bossPossessive is a name's 's ("Lord Cobrahn's loot"): the boss is named without it.
	bossPossessive = regexp.MustCompile(`(?i)(\w)['’]s\b`)
	// bossAboutWord names bosses and raids in general; bossPlaceWord names dungeons and instances, which the dungeon facts already answer when one is named.
	bossAboutWord = regexp.MustCompile(`(?i)\b(?:boss(?:es)?|raids?|raiding|encounters?)\b`)
	bossPlaceWord = regexp.MustCompile(`(?i)\b(?:dungeons?|instances?)\b`)
)

const (
	maxBossesAsked = 3
	maxBossItems   = 2
	maxBossSources = 3
)

// bossFirstNameRune is the shortest word of a boss's name that names it alone ("Ragnaros", "VanCleef"); a shorter word must be the whole name.
const bossFirstNameRune = 6

// bossNameStop are words of boss names too common to name one.
var bossNameStop = map[string]bool{"the": true, "high": true, "priest": true, "priestess": true, "lord": true, "lady": true, "baron": true, "baroness": true, "master": true, "overlord": true,
	"general": true, "chief": true, "warchief": true, "captain": true, "archmage": true, "doctor": true, "instructor": true, "magistrate": true, "highlord": true, "guard": true, "king": true}

// boss is an encounter row of the dataset that a question may name.
type boss struct {
	name, instance, kind string
	creature             int64 // instance_bosses.creature_id; 0 when the row links none
}

// bossesNamed are the dataset's encounters the text names: by the whole name, or by a distinctive word of it that no other encounter has. An encounter named like its own
// instance ("The Molten Core") is the instance, not a boss, and is left out.
func bossesNamed(ds store.DataStore, text string) (found []boss, anyLinked bool) {
	rows, err := ds.Filter("instance_bosses", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil || len(rows) == 0 {
		return nil, false
	}
	inst, err := ds.Filter("instances", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		return nil, false
	}
	instName, instKind, instNorm := map[int64]string{}, map[int64]string{}, map[string]bool{}
	for _, r := range inst {
		id := num(r["map_id"])
		if instName[id] == "" {
			instName[id], instKind[id] = text0(r["name"]), text0(r["instance_type"])
		}
		n := names.Normalize(text0(r["name"]))
		instNorm[n], instNorm[strings.TrimPrefix(n, "the ")] = true, true
	}
	hay := " " + names.Normalize(text) + " | " + names.Normalize(bossPossessive.ReplaceAllString(text, "$1")) + " "
	owner := map[string]map[string]bool{} // a word of a name -> the distinct names that hold it
	type cand struct {
		boss boss
		norm string
	}
	var cands []cand
	seen := map[string]bool{}
	for _, r := range rows {
		n := names.Normalize(text0(r["name"]))
		if r["creature_id"] != nil {
			anyLinked = true
		}
		if n == "" || instNorm[n] || instNorm[strings.TrimPrefix(n, "the ")] {
			continue
		}
		for _, w := range strings.Fields(n) {
			if owner[w] == nil {
				owner[w] = map[string]bool{}
			}
			owner[w][n] = true
		}
		if seen[n] {
			continue
		}
		seen[n] = true
		id := num(r["map_id"])
		cands = append(cands, cand{boss{name: text0(r["name"]), instance: instName[id], kind: instKind[id], creature: num(r["creature_id"])}, n})
	}
	for _, c := range cands {
		hit := len(c.norm) >= 4 && strings.Contains(hay, " "+c.norm+" ")
		for _, w := range strings.Fields(c.norm) {
			if !hit && len(w) >= bossFirstNameRune && !bossNameStop[w] && len(owner[w]) == 1 && strings.Contains(hay, " "+w+" ") {
				hit = true
			}
		}
		if hit && c.boss.instance != "" && !slices.ContainsFunc(found, func(b boss) bool { return b.name == c.boss.name }) {
			found = append(found, c.boss)
			if len(found) == maxBossesAsked {
				break
			}
		}
	}
	return found, anyLinked
}

// bossLootAsked is true for a question that asks what a boss, raid or dungeon gives: a loot word, which boss gives an item, or a kind of item asked where it comes from.
func bossLootAsked(text string) bool {
	text = weaponBuffWord.ReplaceAllString(text, " ") // "which weapon buff in raids" asks for a buff, no weapon drop
	return bossLootWord.MatchString(text) || bossGiveAsk.MatchString(text) || bossKindWord.MatchString(text) && bossComeWord.MatchString(text)
}

// BossLootGuide is true for a question about the loot of a dungeon boss the dataset names (or of the bosses of a dungeon), which the data holds no table of (BossLootFacts says so): a guide page
// lists the notable drops and the classes they suit, so the model may read one for it. A raid boss's loot is a guide question already (GuideLookup).
func BossLootGuide(ds store.DataStore, text string) bool {
	if ds == nil || !bossLootAsked(text) {
		return false
	}
	if bosses, _ := bossesNamed(ds, text); len(bosses) > 0 {
		return true
	}
	return bossLootGeneric(text)
}

// bossLootGeneric is a question of the loot of bosses in general: the word boss or raid, or a dungeon or instance beside a word of loot, a kind of item or gear ("which dungeon should my mage run for gear").
func bossLootGeneric(text string) bool {
	return bossAboutWord.MatchString(text) || bossPlaceWord.MatchString(text) && (bossLootStrict.MatchString(text) || bossKindWord.MatchString(text) || bossGearWord.MatchString(text) && !bossGearCheck.MatchString(text))
}

// BossLootFacts is what the dataset holds of a boss's or a raid's loot, for a question that asks what a boss, a raid or a dungeon boss drops or which boss drops an item: the
// dungeon or raid each named boss is an encounter of, the statement that the data links no boss to a creature and so holds no loot table, item or drop rate of a boss, and for each
// item the question names the sources loot_sources records. A boss the data does link to a creature gets the creature's drops. "" for a question that is not about boss loot.
func BossLootFacts(ds store.DataStore, text string) string {
	if ds == nil || !bossLootAsked(text) {
		return ""
	}
	bosses, anyLinked := bossesNamed(ds, text)
	generic := bossLootGeneric(text)
	if len(bosses) == 0 && !generic {
		return ""
	}
	var lines []string
	for _, b := range bosses {
		kind := b.kind
		if kind == "" {
			kind = "dungeon"
		}
		line := fmt.Sprintf("- %s: an encounter of %s (%s)", b.name, b.instance, kind)
		if b.creature == 0 {
			line += "; the data links it to no creature, so it holds no loot, item or drop rate for it"
		} else if row, err := ds.Get("npcs", b.creature); err == nil && row != nil {
			line = strings.TrimSuffix(creatureLine(ds, b.creature, row), ".")
			line = fmt.Sprintf("- %s: an encounter of %s (%s); %s", b.name, b.instance, kind, strings.TrimPrefix(line, "- "))
		} else {
			line += fmt.Sprintf("; the data links it to creature %d and holds no loot row for it", b.creature)
		}
		lines = append(lines, line)
	}
	lines = append(lines, bossItemLines(ds, text, anyLinked)...)
	head := "Boss and raid loot: the game data links no dungeon or raid boss to a creature (instance_bosses.creature_id is empty on every row), so it holds no boss or raid loot: no loot table, no item a named boss drops and no drop rate for a boss. Say so; name no boss drop, set piece, tier or chance from memory. loot_sources lists the creatures players reported, and no boss is among them."
	if anyLinked {
		head = "Boss and raid loot: the game data holds a boss's loot only for an encounter linked to a creature (instance_bosses.creature_id); for any other it holds no loot table, item or drop rate. Say so; name no boss drop, set piece, tier or chance from memory."
	}
	if len(lines) == 0 {
		return head
	}
	return head + "\n" + strings.Join(lines, "\n")
}

// bossItemLines are the sources loot_sources records for each item the text names, in the order named.
func bossItemLines(ds store.DataStore, text string, anyLinked bool) []string {
	words := setPhraseWord.FindAllString(text, -1)
	var out []string
	seen := map[int64]bool{}
	lookups := 0
	for i := 0; i < len(words) && lookups < maxCreatureLookups && len(out) < maxBossItems; i++ {
		if !capital(words[i]) {
			continue
		}
		for n := min(5, len(words)-i); n >= 1 && lookups < maxCreatureLookups; n-- {
			if !capital(words[i+n-1]) || !nameShaped(words[i:i+n]) {
				continue
			}
			phrase := strings.Join(words[i:i+n], " ")
			k := names.Normalize(phrase)
			if len(k) < creatureMinNameRune {
				continue
			}
			lookups++
			hits, _, err := names.Find(ds, names.Items, phrase, 3)
			if err != nil {
				continue
			}
			found := false
			for _, h := range hits {
				if names.Normalize(h.Name) != k {
					continue
				}
				found = true
				if !seen[h.ID] {
					seen[h.ID] = true
					out = append(out, bossItemLine(ds, h, anyLinked))
				}
				break
			}
			if found {
				i += n - 1
				break
			}
		}
	}
	return out
}

// bossItemLine is one item's recorded sources: the creatures players saw drop it (with the share of kills), and how many vendor, crafting and object rows it has.
func bossItemLine(ds store.DataStore, it names.Match, anyLinked bool) string {
	rows, err := ds.Filter("loot_sources", store.Range{Column: "item_id", Min: it.ID, Max: it.ID})
	if err != nil || len(rows) == 0 {
		return fmt.Sprintf("- %s: no source recorded in loot_sources, so the data does not say which boss or creature drops it", it.Name)
	}
	var creatures []store.Row
	other := map[string]int{}
	for _, r := range rows {
		if text0(r["source_kind"]) == "creature" {
			creatures = append(creatures, r)
		} else {
			other[text0(r["source_kind"])]++
		}
	}
	var parts []string
	for _, r := range creatures {
		if len(parts) == maxBossSources {
			break
		}
		who := fmt.Sprintf("creature %d", num(r["source_id"]))
		if n, err := ds.Get("npcs", num(r["source_id"])); err == nil && n != nil && text0(n["name"]) != "" {
			who = text0(n["name"])
		}
		drops := fmt.Sprintf("%d drops", num(r["drops"]))
		if num(r["drops"]) == 1 {
			drops = "1 drop"
		}
		parts = append(parts, fmt.Sprintf("%s (%s in %d kills reported)", who, drops, num(r["kills"])))
	}
	var extra []string
	for _, k := range []string{"sold by", "crafted", "object", "quest reward"} {
		if other[k] > 0 {
			extra = append(extra, fmt.Sprintf("%d %s", other[k], k))
		}
	}
	line := fmt.Sprintf("- %s: ", it.Name)
	if len(creatures) == 0 {
		line += "no creature source recorded"
	} else {
		line += fmt.Sprintf("%d creature source", len(creatures))
		if len(creatures) != 1 {
			line += "s"
		}
		line += " recorded: " + strings.Join(parts, ", ")
		if len(creatures) > len(parts) {
			line += fmt.Sprintf(" and %d more", len(creatures)-len(parts))
		}
	}
	if len(extra) > 0 {
		line += "; also " + strings.Join(extra, ", ") + " rows"
	}
	if !anyLinked {
		line += "; no dungeon or raid boss is linked to any of them"
	}
	return line
}
