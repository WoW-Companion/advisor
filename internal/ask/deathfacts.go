package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The death, resurrection, summoning and world boss lines that read the dataset: the resurrection spells of each class and their levels (class_spells), the zone a dungeon's entrance
// stands in (instances: where a corpse run into it ends), and the raid row each world boss is an encounter of (instance_bosses, instances). The graveyards, spirit healers, timers and
// rules stay with the lines that say the data holds none.

// resurrectSpells are the class spells the game uses to bring a player back, by class: the spell and what the dataset calls it. Rebirth is the druid's, Reincarnation the shaman's own
// return, Create Soulstone the warlock's.
var resurrectSpells = []struct{ class, spell string }{
	{"priest", "Resurrection"},
	{"paladin", "Redemption"},
	{"shaman", "Ancestral Spirit"},
	{"shaman", "Reincarnation"},
	{"druid", "Rebirth"},
	{"warlock", "Create Soulstone"},
}

var classIDNames = map[int64]string{1: "warrior", 2: "paladin", 3: "hunter", 4: "rogue", 5: "priest", 7: "shaman", 8: "mage", 9: "warlock", 11: "druid"}

// resurrectWhoAsk is a question about which classes, or whether a class, can resurrect: "which classes can resurrect", "who can res me", "can a druid battle res", "which class has a combat
// resurrection". A question that asks the level or the rank of a named spell is SpellFacts'.
var resurrectWhoAsk = regexp.MustCompile(`(?i)\b(?:which|what|who|any)\b[^.?!]{0,40}\b(?:resurrect\w*|res|ress|rez|battle res\w*|combat res\w*|brez|self[- ]res\w*|soulstones?)\b|\b(?:resurrect\w*|res|ress|rez)\b[^.?!]{0,15}\b(?:me|people|players|others|party|group|allies|ally|teammates?)\b|\b(?:can|could|does|do|has|have|get|gets)\b[^.?!]{0,30}\b(?:resurrect\w*|battle res\w*|combat res\w*|brez|self[- ]res\w*|rez|res)\b|\b(?:battle|combat) res\w*\b|\bbrez\b|\bself[- ]res\w*\b`)

// resurrectNamedSpell is a resurrection spell asked by its name for a level, which SpellFacts answers with its ranks.
var resurrectNamedSpell = regexp.MustCompile(`(?i)\b(?:what|which|at what|when)\b[^.?!]{0,20}\blevel\b[^.?!]{0,40}\b(?:resurrection|redemption|ancestral spirit|rebirth|reincarnation)\b`)

// resurrectionSickness is the debuff a spirit healer's resurrection leaves, and spiritHealerRes is the spirit healer resurrecting a player: the word "resurrection" there names no spell of a class,
// so a question that has only these is no question of which class resurrects, and no question of the level of the priest's Resurrection.
var (
	resurrectionSickness = regexp.MustCompile(`(?i)\bres(?:urrection)?\s+sickness\b`)
	spiritHealerRes      = regexp.MustCompile(`(?i)\bspirit (?:healers?|guides?)\s+(?:resurrect\w*|res|ress|rez|revives?)\b`)
)

// notResurrectionSpell is the text with resurrection sickness and a spirit healer's resurrection turned into plain words, so that no resurrection spell is read out of them.
func notResurrectionSpell(text string) string {
	return spiritHealerRes.ReplaceAllString(resurrectionSickness.ReplaceAllString(text, " death debuff "), " spirit healer ")
}

// ResurrectionFacts is the line for a question about which classes can resurrect a player: the spell of each class the dataset lists (class_spells) and the levels its ranks are
// learned at, for the classes the question names (else every class that has one); "" for any other question or without a dataset.
func ResurrectionFacts(ds store.DataStore, text string) string {
	text = notResurrectionSpell(text)
	if ds == nil || !resurrectWhoAsk.MatchString(text) || resurrectNamedSpell.MatchString(text) {
		return ""
	}
	rows, err := ds.Filter("class_spells", store.Range{Column: "class_id", Min: int64(1), Max: int64(1 << 20)})
	if err != nil || len(rows) == 0 {
		return ""
	}
	levels := map[string][]int{}
	for _, r := range rows {
		id, _ := r["class_id"].(int64)
		name, _ := r["name"].(string)
		lv := int(numOf(r["level"]))
		cl := classIDNames[id]
		for _, s := range resurrectSpells {
			if s.class == cl && s.spell == name && lv > 0 {
				k := cl + "|" + name
				if !containsInt(levels[k], lv) {
					levels[k] = append(levels[k], lv)
				}
			}
		}
	}
	named := classesNamed(text)
	var lines, none []string
	for _, cl := range classOrder {
		if len(named) > 0 && !containsString(named, cl) {
			continue
		}
		var parts []string
		for _, s := range resurrectSpells {
			if s.class != cl {
				continue
			}
			lv := levels[cl+"|"+s.spell]
			if len(lv) == 0 {
				continue
			}
			sort.Ints(lv)
			var ls []string
			for _, n := range lv {
				ls = append(ls, strconv.Itoa(n))
			}
			parts = append(parts, fmt.Sprintf("%s (learnable at level %s)", s.spell, strings.Join(ls, ", ")))
		}
		if len(parts) == 0 {
			none = append(none, cl)
			continue
		}
		lines = append(lines, fmt.Sprintf("a %s has %s", cl, strings.Join(parts, " and ")))
	}
	if len(lines) == 0 && len(none) == 0 {
		return ""
	}
	b := "Resurrection spells by class (class_spells: a spell's name and the levels its ranks are learnable at): " + strings.Join(lines, "; ") + "."
	if len(none) > 0 {
		b += " The data lists no resurrection or soulstone spell for " + strings.Join(none, ", ") + ": say so for those classes."
	}
	return b + " The data holds no cost, cast time, health restored, cooldown or rule on using one in combat or on what a soulstone or Reincarnation restores. Say so; give none from memory, and let a guide page that was read tell what each does."
}

func containsInt(l []int, n int) bool {
	for _, x := range l {
		if x == n {
			return true
		}
	}
	return false
}

func containsString(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// entranceLine is "its entrance is in <zone> (level a-b, n players)" for the one dungeon or raid the text names, from instances; "" when none is named or its row names no zone.
func entranceLine(ds store.DataStore, text string) (name, line string) {
	name = dungeons.Mentioned(ds, nil, text)
	if name == "" {
		return "", ""
	}
	rows, err := ds.Filter("instances", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		return name, ""
	}
	for _, r := range rows {
		if n, _ := r["name"].(string); n != name {
			continue
		}
		zone, _ := r["entrance_zone_name"].(string)
		if zone == "" || store.EntranceUnverified(r) {
			continue // an unverified zone is a guess, never worded as where the dungeon is
		}
		return name, fmt.Sprintf("its entrance is in %s (level %d-%d, %d players)", zone, numOf(r["min_level"]), numOf(r["max_level"]), dungeons.PartySize(name, r["instance_type"] == "raid", int(numOf(r["max_players"]))))
	}
	return name, ""
}

// CorpseRunFacts is the line for a question about dying that names a dungeon or raid: the zone its entrance stands in, from instances. The dungeon's graveyard and the way back are not in the data.
func CorpseRunFacts(ds store.DataStore, text string) string {
	if ds == nil || !deathQuestion(text) {
		return ""
	}
	name, line := entranceLine(ds, text)
	if name == "" {
		return ""
	}
	if line == "" {
		return fmt.Sprintf("Corpse run into %s: it is in the data but its row names no entrance zone, so name none and name no graveyard.", name)
	}
	return "Corpse run into " + name + ": what the data holds for " + name + " is that " + line + ". Give that zone as where the run back to the instance ends; the data holds no graveyard, spirit healer or distance for it, so name none and let a guide page that was read tell where a ghost starts."
}

// worldBosses are the open-world bosses of the game, as the dataset names their encounters.
var worldBosses = []struct{ name, key string }{
	{"Lord Kazzak", "kazzak"},
	{"Azuregos", "azuregos"},
	{"Emeriss", "emeriss"},
	{"Lethon", "lethon"},
	{"Taerar", "taerar"},
	{"Ysondre", "ysondre"},
}

// WorldBossFacts is the line for a question about a world boss: for each boss the question names (all six when it names none), the raid instance whose encounter list holds it and that
// instance's player cap, from instance_bosses and instances; "" for any other question or without a dataset.
func WorldBossFacts(ds store.DataStore, text string) string {
	if ds == nil || !worldBossAsk.MatchString(text) {
		return ""
	}
	t := strings.ToLower(text)
	asked := dragonsWord.MatchString(t)
	var want []string
	for _, w := range worldBosses {
		if strings.Contains(t, w.key) || asked && strings.Contains("emeriss lethon taerar ysondre", w.key) {
			want = append(want, w.name)
		}
	}
	if len(want) == 0 {
		for _, w := range worldBosses {
			want = append(want, w.name)
		}
	}
	bosses, err := ds.Filter("instance_bosses", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		return ""
	}
	inst, err := ds.Filter("instances", store.Range{Column: "map_id", Min: int64(0)})
	if err != nil {
		return ""
	}
	byMap := map[int64]store.Row{}
	for _, r := range inst {
		if m, ok := r["map_id"].(int64); ok {
			byMap[m] = r
		}
	}
	var lines []string
	for _, w := range want {
		for _, r := range bosses {
			if n, _ := r["name"].(string); n != w {
				continue
			}
			m, _ := r["map_id"].(int64)
			ir, ok := byMap[m]
			if !ok {
				continue
			}
			in, _ := ir["name"].(string)
			kind, _ := ir["instance_type"].(string)
			size := "no player cap in its row"
			if n := numOf(ir["max_players"]); n > 0 {
				size = fmt.Sprintf("%d players", n)
			}
			lines = append(lines, fmt.Sprintf("%s is an encounter of %s (%s, %s)", w, in, kind, size))
			break
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "World boss rows the data holds: " + strings.Join(lines, "; ") + ". Give these as the raid each boss is listed under and its cap; the data names no zone for any of them, so name the zone only from a guide page that was read."
}

var dragonsWord = regexp.MustCompile(`(?i)\bdragons? of (?:the )?nightmare\b|\bemerald dragons?\b|\b(?:green|nightmare) dragons\b|\bfour dragons\b`)
