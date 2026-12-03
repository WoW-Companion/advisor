package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// ammoAsk is a question about ammunition: arrows, bullets, shot, slugs or "ammo" itself, or an ammo item by its name. A quiver or pouch alone is AmmoBagFacts'.
var ammoAsk = regexp.MustCompile(`(?i)\bammo(?:nition)?\b|\barrows?\b|\bbullets?\b|\b(?:light|heavy|solid|compact) shots?\b|\bslugs?\b|\bgyro-?shot\b|\bthorium shells?\b|\bcrossbow bolts?\b|\bcrossbows?\b.{0,40}\bbolts?\b`)

// arrowWords and bulletWords say which ammo a question is about: by the ammo's name or by the weapon that fires it.
var (
	arrowWords  = regexp.MustCompile(`(?i)\barrows?\b|\bbows?\b|\bcrossbows?\b|\bbolts?\b|\bquivers?\b`)
	bulletWords = regexp.MustCompile(`(?i)\bbullets?\b|\bguns?\b|\brifles?\b|\bshots?\b|\bslugs?\b|\bshells?\b|\bgyro-?shot\b|\bammo pouch(?:es)?\b`)
	noAmmoWords = regexp.MustCompile(`(?i)\b(?:wands?|thrown|throwing|darts?|knives|axes)\b`)
	ammoLevelAt = regexp.MustCompile(`(?i)\b(?:level|lvl)\s*(\d{1,2})\b|\bat (\d{1,2})\b`)
)

// maxAmmoRows caps the ammo rows listed for one kind.
const maxAmmoRows = 12

const ammoRule = "Ammunition (items class 6: subclass 2 arrow, subclass 3 bullet; the dataset links no weapon to its ammo, so this rule is the game's): a bow or crossbow fires arrows, a gun fires bullets, a thrown weapon and a wand need none, and only a hunter, rogue or warrior fires ammo. "

type ammoRow struct {
	name  string
	level int64
}

// AmmoFacts is what the dataset holds on ammunition for a question about it: the arrows and bullets it lists with the level each needs, the rule of which weapon fires which and which
// class fires any, the highest ammo of each kind the character (or the level the question names) can use, and the statement that the data holds no ammo damage or stack size. "" for any
// other question or without a dataset.
func AmmoFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil || !ammoAsk.MatchString(text) {
		return ""
	}
	rows, err := ds.Filter("items", store.Range{Column: "class_id", Min: int64(6), Max: int64(6)})
	if err != nil {
		return ""
	}
	kinds := map[int64][]ammoRow{}
	for _, r := range rows {
		sub, _ := r["subclass_id"].(int64)
		name, _ := r["name"].(string)
		lv, _ := r["required_level"].(int64)
		if (sub == 2 || sub == 3) && name != "" {
			kinds[sub] = append(kinds[sub], ammoRow{name, lv})
		}
	}
	for _, l := range kinds {
		sort.SliceStable(l, func(i, j int) bool {
			if l[i].level != l[j].level {
				return l[i].level < l[j].level
			}
			return l[i].name < l[j].name
		})
	}
	t := strings.ToLower(text)
	named := map[int64]bool{}
	for sub, l := range kinds {
		for _, r := range l {
			if strings.Contains(t, strings.ToLower(strings.TrimPrefix(r.name, "Crafted "))) {
				named[sub] = true
			}
		}
	}
	wantArrow, wantBullet := arrowWords.MatchString(text) || named[2], bulletWords.MatchString(text) || named[3]
	if noAmmoWords.MatchString(text) && !wantArrow && !wantBullet {
		return ammoRule + "Say so; the data holds no ammo for them."
	}
	if wantArrow == wantBullet {
		wantArrow, wantBullet = true, true
	}
	level := 0
	if m := ammoLevelAt.FindStringSubmatch(text); m != nil {
		level, _ = strconv.Atoi(m[1] + m[2])
	} else if c.Level != nil {
		level = *c.Level
	}
	var b strings.Builder
	b.WriteString(ammoRule)
	for _, k := range []struct {
		sub  int64
		want bool
		word string
	}{{2, wantArrow, "Arrows"}, {3, wantBullet, "Bullets"}} {
		l := kinds[k.sub]
		if !k.want || len(l) == 0 {
			continue
		}
		var parts []string
		for i, r := range l {
			if i == maxAmmoRows {
				parts = append(parts, fmt.Sprintf("and %d more", len(l)-maxAmmoRows))
				break
			}
			parts = append(parts, fmt.Sprintf("%s (needs level %d)", r.name, r.level))
		}
		for _, r := range l {
			if strings.Contains(t, strings.ToLower(strings.TrimPrefix(r.name, "Crafted "))) {
				fmt.Fprintf(&b, "%s needs character level %d to use. ", r.name, r.level)
			}
		}
		fmt.Fprintf(&b, "%s the data lists: %s. ", k.word, strings.Join(parts, ", "))
		if level > 0 {
			best := ""
			for _, r := range l {
				if r.level <= int64(level) {
					best = fmt.Sprintf("%s (needs level %d)", r.name, r.level)
				}
			}
			if best == "" {
				best = "none in the data at or below that level"
			}
			fmt.Fprintf(&b, "The highest %s the data lists at level %d: %s. ", strings.ToLower(k.word), level, best)
		}
	}
	b.WriteString("The data holds no ammo damage, bonus, stack size or vendor of its own for any of them, and lists the ammo it has seen, not necessarily every one: say so; give no damage figure, stack size or ammo not named here from memory.")
	return b.String()
}
