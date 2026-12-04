package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/store"
)

// ammoBagAsk is a question that names a quiver, an ammo pouch or a class bag (a soul, herb, enchanting, mining or gem bag): who may use it, which ammo it holds, what level it needs.
var ammoBagAsk = regexp.MustCompile(`(?i)\b(?:quivers?|(?:ammo|bullet|arrow|shot) ?pouch(?:es)?|ammo bags?|soul (?:bags?|pouch(?:es)?)|felcloth bags?|herb(?:alism)? bags?|enchanting bags?|mining bags?|gem bags?|class bags?|special bags?)\b|\b(?:bags?|pouch(?:es)?|satchels?)\b[^.?!]{0,30}\b(?:for|hold(?:s|ing)?|carry|carries|carrying|store|stores|storing|fit|fits)\b[^.?!]{0,20}\b(?:arrows?|bullets?|ammo(?:nition)?|soul shards?|herbs?|ores?|gems?|enchanting (?:materials?|mats|reagents?))\b|\b(?:arrows?|bullets?|ammo(?:nition)?|soul shards?|herbs?|ores?|gems?|enchanting (?:materials?|mats|reagents?))\b[^.?!]{0,30}\b(?:bags?|pouch(?:es)?|satchels?)\b`)

// AmmoBagFacts says what the dataset holds for a quiver, an ammo pouch or a class bag: the class limit on each row and the ammo each holds. "" for any other question, or without a dataset.
func AmmoBagFacts(ds store.DataStore, text string) string {
	if ds == nil || !ammoBagAsk.MatchString(text) {
		return ""
	}
	rows, err := ds.Filter("items", store.Range{Column: "slot", Min: int64(18), Max: int64(18)})
	if err != nil {
		return ""
	}
	var quivers, limited int
	classBags := map[string]bool{}
	held := map[int64][]quiverRow{} // the quivers (subclass 2) and ammo pouches (subclass 3) the data lists
	for _, r := range rows {
		cl, _ := r["class_id"].(int64)
		switch {
		case cl == 11:
			quivers++
			sub, _ := r["subclass_id"].(int64)
			held[sub] = append(held[sub], quiverRow{str(r["name"]), numOf(r["required_level"]), numOf(r["buy_price"])})
			if gear.ClassRestricted(r) {
				limited++
			}
		case cl == 1 && gear.ClassRestricted(r):
			name, _ := r["name"].(string)
			classBags[name+" ("+gear.ClassList(r)+" only)"] = true
		}
	}
	var b strings.Builder
	b.WriteString("Quivers, ammo pouches and class bags: ")
	if quivers > 0 {
		fmt.Fprintf(&b, "a quiver (container subclass 2) holds arrows and an ammo pouch (subclass 3) holds bullets; %d of the %d quivers and pouches in the data carry a class limit, so none is for one class, and only a hunter, rogue or warrior fires ammo (a bow or crossbow takes arrows, a gun bullets, a thrown weapon neither), so for any other class one has no use. A row's required level is the level to carry it. ", limited, quivers)
	}
	b.WriteString(quiverList(held))
	if len(classBags) > 0 {
		var names []string
		for n := range classBags {
			names = append(names, n)
		}
		sort.Strings(names)
		fmt.Fprintf(&b, "Bags with a class limit in the data: %s; the other special bags carry none. ", strings.Join(names, ", "))
	}
	b.WriteString(specialBagKinds(rows))
	b.WriteString("The data holds no slot count or ammo speed for any of them. Say so; give none from memory.")
	return b.String()
}

// bagKinds are the container subclasses of a special bag (items class 1) in the order they are told, and the item kind the game lets each hold.
var bagKinds = []struct {
	sub                           int64
	article, name, holds, carrier string
}{
	{1, "a", "soul bag", "soul shards", "a warlock"},
	{2, "an", "herb bag", "herbs", "an herbalist"},
	{3, "an", "enchanting bag", "enchanting materials", "an enchanter"},
	{6, "a", "mining bag", "ore, bars and stones", "a miner"},
	{5, "a", "gem bag", "gems", "a jewelcrafter"},
}

// specialBagKinds says which special bags (soul, herb, enchanting, mining, gem) the data lists by container subclass, and what each kind holds by the game's rule: a special bag holds only the item kind it is
// made for, and the data lists no content row, so the rule is the game's and not a row. A kind the data lists no bag of is named so.
func specialBagKinds(rows []store.Row) string {
	bySub := map[int64][]string{}
	for _, r := range rows {
		if cl, _ := r["class_id"].(int64); cl != 1 {
			continue
		}
		sub, _ := r["subclass_id"].(int64)
		if name, _ := r["name"].(string); name != "" && sub != 0 {
			bySub[sub] = append(bySub[sub], name)
		}
	}
	var listed, missing, rule []string
	for _, k := range bagKinds {
		rule = append(rule, fmt.Sprintf("%s holds only %s (for %s)", k.article+" "+k.name, k.holds, k.carrier))
		if names := bySub[k.sub]; len(names) > 0 {
			sort.Strings(names)
			listed = append(listed, fmt.Sprintf("%ss: %s", k.name, strings.Join(names, ", ")))
		} else {
			missing = append(missing, k.name)
		}
	}
	out := "What a special bag holds (the game's rule; the data lists no content row, only each bag's container subclass): " + strings.Join(rule, "; ") + "; a quiver holds only arrows and an ammo pouch only bullets; nothing else goes in one, so an ordinary item stays in an ordinary bag. "
	if len(listed) > 0 {
		out += "The data lists these by subclass: " + strings.Join(listed, "; ") + ". "
	}
	if len(missing) > 0 {
		out += "It lists no " + strings.Join(missing, " and no ") + ". "
	}
	return out
}

// quiverRow is a quiver or an ammo pouch of the data: its name, the level it needs and the price a vendor asks.
type quiverRow struct {
	name       string
	level, buy int64
}

// quiverList names the quivers and the ammo pouches the data lists, lowest level first, each with the level it needs and its buy price, so a question for the one to carry at a level is answered from the rows.
func quiverList(held map[int64][]quiverRow) string {
	var out string
	for _, k := range []struct {
		sub  int64
		name string
	}{{2, "Quivers (arrows)"}, {3, "Ammo pouches (bullets)"}} {
		rows := held[k.sub]
		if len(rows) == 0 {
			continue
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].level < rows[j].level })
		var parts []string
		for _, r := range rows {
			parts = append(parts, fmt.Sprintf("%s (needs level %d, buy price %s)", r.name, r.level, moneyOrNone(r.buy)))
		}
		out += k.name + " the data lists: " + strings.Join(parts, "; ") + ". "
	}
	if out == "" {
		return ""
	}
	return out + "A character can carry any of them from the level it needs; the data holds no slot count, so say it cannot tell which of two that need the same level holds more. "
}
