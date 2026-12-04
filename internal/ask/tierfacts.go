package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The data holds each potion, food and drink as an item row with its required level and price, and a mage's Conjure Water and Conjure Food ranks as class_spells rows with the level each is learned at. It holds
// no heal, mana or restore amount, so which tier suits a level is the tiers' required levels read against the character's level, and nothing about how much a tier restores.

var (
	// tierPickAsk is a choice between tiers: which, best, next, after, should, worth, a tier or an upgrade. A question that only asks the level or the price of a named item has none of these.
	tierPickAsk = regexp.MustCompile(`(?i)\b(?:which|best|better|next|after|should|worth|tiers?|upgrade|upgrades|carry|bring|stock|buy|recommend\w*)\b`)
	tierHealAsk = regexp.MustCompile(`(?i)\b(?:healing|health|heal|hp) potions?\b`)
	tierManaAsk = regexp.MustCompile(`(?i)\bmana potions?\b`)
	tierWater   = regexp.MustCompile(`(?i)\b(?:water|waters|drinks?|milk|juice|nectar)\b`)
	tierFood    = regexp.MustCompile(`(?i)\b(?:foods?|eat|bread|meat)\b`)
	tierConjure = regexp.MustCompile(`(?i)\bconjur\w*\b`)
	// tierNotFood is a food or drink question that is about something else: a dish's buff or recipe, a pet's food, a stat, a raid's consumables or a bag.
	tierNotFood = regexp.MustCompile(`(?i)\b(?:cook\w*|recipes?|well fed|buffs?|buffed|stamina|strength|agility|intellect|spirit|stats?|damage|crit\w*|attack power|healing power|spell power|pets?|feed\w*|diet|bandages?|bags?|elixirs?|flasks?|potions?|scrolls?)\b`)
	// tierNotPotion is a potion question about something else: a flask or elixir, the combat potion kind or a stat.
	tierNotPotion = regexp.MustCompile(`(?i)\b(?:elixirs?|flasks?|scrolls?|cooldowns?|stamina|strength|agility|intellect|spirit|stats?|combat potions?|healthstones?)\b`)
)

// tierLevel is the level a tier question is put at: the one the question names ("at level 30", "a level 45 warrior"), else the character's. 0 when neither is known.
func tierLevel(c character.Character, text string) int {
	if m := ammoLevelAt.FindStringSubmatch(text); m != nil {
		if n, err := strconv.Atoi(m[1] + m[2]); err == nil && n > 0 {
			return n
		}
	}
	if c.Level != nil && *c.Level > 0 {
		return *c.Level
	}
	return 0
}

// tierRow is one tier of a ladder: the item, the level it needs and the price a vendor asks.
type tierRow struct {
	name   string
	level  int64
	price  int64
	vendor int
	rank   int
}

// potionTiers is the healing or mana potion rows of the dataset in tier order (Minor, Lesser, plain, Greater, Superior, Major), each name once with its lowest id (the Classic item, not a Season of Discovery copy).
func potionTiers(ds store.DataStore, kind string) []tierRow {
	rows, err := ds.Filter("items", store.Range{Column: "class_id", Min: int64(0), Max: int64(0)}, store.Range{Column: "subclass_id", Min: int64(1), Max: int64(1)})
	if err != nil {
		return nil
	}
	re := regexp.MustCompile(`^(Minor |Lesser |Greater |Superior |Major )?` + kind + ` Potion$`)
	order := map[string]int{"": 2, "Minor ": 0, "Lesser ": 1, "Greater ": 3, "Superior ": 4, "Major ": 5}
	best := map[string]store.Row{}
	for _, r := range rows {
		name := str(r["name"])
		if re.MatchString(name) {
			if b, ok := best[name]; !ok || numOf(r["id"]) < numOf(b["id"]) {
				best[name] = r
			}
		}
	}
	var out []tierRow
	for name, r := range best {
		out = append(out, tierRow{name: name, level: numOf(r["required_level"]), price: numOf(r["buy_price"]), rank: order[re.FindStringSubmatch(name)[1]]})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].rank != out[j].rank {
			return out[i].rank < out[j].rank
		}
		return out[i].name < out[j].name
	})
	return out
}

// tierSentence says which tier of a ladder (sorted by level) a level may use and which comes next: "At level 30 the highest healing potion tier the character may use is X (level 21); the next, Y, needs level 35."
func tierSentence(l []tierRow, level int, what string) string {
	if level <= 0 {
		return "The question names no level and the character's is not known, so name no tier as the one to use; give the levels above."
	}
	cur, next := -1, -1
	for i, t := range l {
		if t.level <= int64(level) {
			cur = i
		} else if next < 0 {
			next = i
		}
	}
	s := fmt.Sprintf("At level %d ", level)
	if cur < 0 {
		s += fmt.Sprintf("no %s tier is open yet", what)
	} else {
		s += fmt.Sprintf("the highest %s tier the character may use is %s (level %d)", what, l[cur].name, l[cur].level)
	}
	if next >= 0 {
		s += fmt.Sprintf("; the next, %s, needs level %d", l[next].name, l[next].level)
	} else {
		s += "; no higher tier is in the data"
	}
	return s + "."
}

// potionTierFacts is the healing and mana potion ladders the question asks for.
func potionTierFacts(ds store.DataStore, level int, text string) string {
	heal, mana := tierHealAsk.MatchString(text), tierManaAsk.MatchString(text)
	if !heal && !mana || tierNotPotion.MatchString(text) {
		return ""
	}
	var parts []string
	for _, k := range []struct {
		on                bool
		kind, what, title string
	}{{heal, "Healing", "healing potion", "Healing potions"}, {mana, "Mana", "mana potion", "Mana potions"}} {
		if !k.on {
			continue
		}
		l := potionTiers(ds, k.kind)
		if len(l) == 0 {
			continue
		}
		var names []string
		for _, t := range l {
			n := fmt.Sprintf("%s (level %d", t.name, t.level)
			if p := vendors.Money(t.price); p != "" {
				n += ", " + p
			}
			names = append(names, n+")")
		}
		parts = append(parts, k.title+": "+strings.Join(names, ", ")+". "+tierSentence(l, level, k.what))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Potion tiers (items subclass 1, each name's lowest id, the Classic item: the level a tier needs and the price its row gives; the data holds no heal or mana amount, so the tiers are ordered by required level only, and the amount a tier restores is not in the data). " +
		strings.Join(parts, " ") + " Say so; name no restore amount from memory."
}

// vendorFoodTiers is the food and drink rows (items subclass 5) that two or more vendors sell, grouped by the level they need, with the names sold by the most vendors first.
func vendorFoodTiers(ds store.DataStore) (levels []int64, names map[int64][]string) {
	rows, err := ds.Filter("items", store.Range{Column: "class_id", Min: int64(0), Max: int64(0)}, store.Range{Column: "subclass_id", Min: int64(5), Max: int64(5)})
	if err != nil {
		return nil, nil
	}
	sold, err := ds.Filter("vendor_sources", store.Range{Column: "item_id"})
	if err != nil {
		return nil, nil
	}
	vend := map[int64]int{}
	for _, v := range sold {
		vend[numOf(v["item_id"])]++
	}
	type item struct {
		name   string
		vendor int
	}
	byName := map[string]store.Row{}
	for _, r := range rows {
		name := str(r["name"])
		if numOf(r["required_level"]) < 1 || numOf(r["buy_price"]) <= 0 || vend[numOf(r["id"])] < 2 {
			continue
		}
		if b, ok := byName[name]; !ok || numOf(r["id"]) < numOf(b["id"]) {
			byName[name] = r
		}
	}
	tiers := map[int64][]item{}
	for name, r := range byName {
		lv := numOf(r["required_level"])
		tiers[lv] = append(tiers[lv], item{name, vend[numOf(r["id"])]})
	}
	names = map[int64][]string{}
	for lv, l := range tiers {
		sort.Slice(l, func(i, j int) bool {
			if l[i].vendor != l[j].vendor {
				return l[i].vendor > l[j].vendor
			}
			return l[i].name < l[j].name
		})
		for i, it := range l {
			if i == 4 {
				break
			}
			names[lv] = append(names[lv], it.name)
		}
		levels = append(levels, lv)
	}
	sort.Slice(levels, func(i, j int) bool { return levels[i] < levels[j] })
	return levels, names
}

// foodTierFacts is the vendor food and drink ladder, for a question that asks which food or drink a level may buy.
func foodTierFacts(ds store.DataStore, level int) string {
	levels, names := vendorFoodTiers(ds)
	if len(levels) == 0 {
		return ""
	}
	var parts []string
	for _, lv := range levels {
		parts = append(parts, fmt.Sprintf("level %d: %s", lv, strings.Join(names[lv], ", ")))
	}
	out := "Food and drink tiers (items subclass 5 that two or more vendors sell, by the level each needs, the names most vendors sell first; the data holds each item's level and price, no restore amount and no mark of which restores health and which mana, so tell a drink from a dish by its name): " +
		strings.Join(parts, "; ") + "."
	if level > 0 {
		cur, next := int64(-1), int64(-1)
		for _, lv := range levels {
			if lv <= int64(level) {
				cur = lv
			} else if next < 0 {
				next = lv
			}
		}
		if cur >= 0 {
			out += fmt.Sprintf(" At level %d the highest food and drink tier the character may use needs level %d: %s", level, cur, strings.Join(names[cur], ", "))
			if next >= 0 {
				out += fmt.Sprintf("; the next tier needs level %d.", next)
			} else {
				out += "; no higher tier is sold."
			}
		}
	}
	return out
}

// conjureFacts is a mage's Conjure Water and Conjure Food ranks with the level each is learned at, the highest the level has and the conjured items the dataset lists with the level each needs.
func conjureFacts(ds store.DataStore, level int, water, food bool) string {
	spells, err := ds.Filter("class_spells", store.Range{Column: "name", Min: "Conjure", Max: "Conjure~"})
	if err != nil {
		return ""
	}
	items, _ := ds.Filter("items", store.Range{Column: "class_id", Min: int64(0), Max: int64(0)}, store.Range{Column: "subclass_id", Min: int64(5), Max: int64(5)})
	var parts []string
	for _, k := range []struct {
		on        bool
		spell     string
		isWater   bool
		itemsName string
	}{{water, "Conjure Water", true, "water"}, {food, "Conjure Food", false, "food"}} {
		if !k.on {
			continue
		}
		var ranks []tierRow
		for _, r := range spells {
			if str(r["name"]) == k.spell && numOf(r["class_id"]) == 8 && numOf(r["rank"]) > 0 {
				ranks = append(ranks, tierRow{name: "Rank " + strconv.FormatInt(numOf(r["rank"]), 10), level: numOf(r["level"]), rank: int(numOf(r["rank"]))})
			}
		}
		if len(ranks) == 0 {
			continue
		}
		sort.Slice(ranks, func(i, j int) bool { return ranks[i].rank < ranks[j].rank })
		var list []string
		for _, r := range ranks {
			list = append(list, fmt.Sprintf("%s (level %d)", r.name, r.level))
		}
		s := fmt.Sprintf("%s ranks and the level each is learned at: %s. ", k.spell, strings.Join(list, ", "))
		if level > 0 {
			cur, next := -1, -1
			for i, r := range ranks {
				if r.level <= int64(level) {
					cur = i
				} else if next < 0 {
					next = i
				}
			}
			if cur < 0 {
				s += fmt.Sprintf("At level %d a mage has learned no %s rank. ", level, k.spell)
			} else {
				s += fmt.Sprintf("At level %d the highest %s rank a mage has learned is %s (level %d)", level, k.spell, ranks[cur].name, ranks[cur].level)
				if next >= 0 {
					s += fmt.Sprintf("; %s comes at level %d. ", ranks[next].name, ranks[next].level)
				} else {
					s += "; no higher rank is in the data. "
				}
			}
		}
		best := map[string]store.Row{}
		for _, r := range items {
			name := str(r["name"])
			if !strings.HasPrefix(name, "Conjured ") || strings.Contains(name, "Water") != k.isWater {
				continue
			}
			if b, ok := best[name]; !ok || numOf(r["id"]) < numOf(b["id"]) {
				best[name] = r
			}
		}
		var made []tierRow
		for name, r := range best {
			made = append(made, tierRow{name: name, level: numOf(r["required_level"])})
		}
		sort.Slice(made, func(i, j int) bool {
			if made[i].level != made[j].level {
				return made[i].level < made[j].level
			}
			return made[i].name < made[j].name
		})
		if len(made) > 0 {
			var l []string
			for _, m := range made {
				l = append(l, fmt.Sprintf("%s (level %d)", m.name, m.level))
			}
			s += "Conjured " + k.itemsName + " the data lists: " + strings.Join(l, ", ") + ". "
		}
		parts = append(parts, strings.TrimSpace(s))
	}
	if len(parts) == 0 {
		return ""
	}
	return "A mage's conjured food and water (class_spells and items rows; the data links no spell rank to the item it makes and holds no amount a conjured item restores): " + strings.Join(parts, " ")
}

// ConsumableTierFacts is the tier line for a question that asks which healing or mana potion, which vendor food or drink, or which conjured water or food a level suits: the ladder of tiers with the level each needs,
// the highest tier the character's level (or the level the question names) may use and the next. "" for any other question, a potion cooldown, a protection potion, a dish's buff, a pet's food or without a dataset.
func ConsumableTierFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil || !tierPickAsk.MatchString(text) || potionAsk.MatchString(text) || resistPotionAsk.MatchString(text) || consumablePetFood.MatchString(text) || consumableLevelling.MatchString(text) || raidConsumableAsked(text) {
		return ""
	}
	level := tierLevel(c, text)
	if p := potionTierFacts(ds, level, text); p != "" {
		return p
	}
	water, food := tierWater.MatchString(text), tierFood.MatchString(text)
	conjure := tierConjure.MatchString(text)
	if !water && !food || tierNotFood.MatchString(text) {
		return ""
	}
	var out []string
	if !conjure {
		if f := foodTierFacts(ds, level); f != "" {
			out = append(out, f)
		}
	}
	if conjure || strings.EqualFold(c.Class, "MAGE") {
		if m := conjureFacts(ds, level, water || conjure && !food, food || conjure && !water); m != "" {
			out = append(out, m)
		}
	}
	return strings.Join(out, "\n")
}
