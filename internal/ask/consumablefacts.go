package ask

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// consumableWord names a flask, elixir, potion, scroll, oil, stone, Zanza, Juju, food or an augment item. Pet food and a hunter's food are the pet diet's, not this.
var consumableWord = regexp.MustCompile(`(?i)\b(?:flasks?|elixirs?|potions?|scrolls?|juju|zanza|(?:sharpening|weight) ?stones?|(?:wizard|mana|shadow|frost|blessed|brilliant|lesser|minor|shadowoil|holy) oils?|oils?|runes?|armou?r kits?|augment\w*|consumables?|well fed|food|foods|drinks?|dish(?:es)?|meals?|buff food|conjured (?:food|water)|healthstones?)\b`)

// consumablePetFood is a hunter's pet food, the pet diet's question.
var consumablePetFood = regexp.MustCompile(`(?i)\bpets?(?:'s|s)?\b.{0,40}\b(?:foods?|eat|eats|feed\w*|diet)\b|\b(?:foods?|feed\w*|diet)\b.{0,40}\bpets?\b`)

// consumableEffectAsk asks what a consumable gives or does, how much it restores, or which one to use or take: its stat, heal or restore amount, buff, or which flask, elixir, potion or food is best.
var consumableEffectAsk = regexp.MustCompile(`(?i)\b(?:gives?|giving|gave|grants?|provides?|adds?|boosts?|increas\w+|improv\w+|restor\w+|heal\w*|regenerat\w+|buffs?|buffed|stats?|bonus(?:es)?|effects?|amounts?|best|better|worse|worth|good|great|useful|helpful|recommend\w*|versus|vs\.?)\b|` +
	`\bhow (?:much|many)\b.{0,50}\b(?:health|mana|hp|stamina|strength|agility|intellect|spirit|damage|healing|attack power|armou?r|resist\w*|crit\w*|stats?|points?|restores?|heals?|gives?|adds?|grants?|per tick|regen\w*)\b|` +
	`\bwhat\b.{0,40}\b(?:does|do)\b.{0,40}\b(?:do|give|add|grant|provide|restore|heal|boost)\b|\bwhat (?:\w+ ){0,3}(?:should|would|can)\b.{0,15}\b(?:use|bring|take|drink|eat|pick|choose|stock)\b|\bwhat\b.{0,15}\bto (?:use|bring|take|drink|eat|pick|choose|stock)\b|` +
	`\bwhich\b.{0,50}\b(?:to|should i|would you)\b.{0,20}\b(?:use|bring|take|drink|eat|pick|choose|stock|raid with)\b|\bshould i\b.{0,15}\b(?:use|bring|take|drink|eat|pick|choose|stock)\b|\bwhich\b.{0,40}\bshould\b.{0,20}\b(?:i|my \w+)\b.{0,12}\b(?:use|bring|take|drink|eat|pick|choose)\b|` +
	`\bwhich (?:flasks?|elixirs?|potions?|food|foods|scrolls?|oils?|stones?|kits?|augment\w*)\b|` +
	`\bwhat (?:flasks?|elixirs?|potions?|foods?|scrolls?|oils?|stones?)\b.{0,25}\b(?:do|does|would)\b.{0,25}\b(?:use|take|bring|drink|eat|pick|choose|need|carry)\b|` +
	`\b(?:work|works|use|used|apply|applied)\b.{0,25}\b(?:on|onto)\b.{0,25}\b(?:weapons?|daggers?|swords?|maces?|axes?|staff|staffs|staves|bows?|guns?|crossbows?|wands?|fist|polearms?|two[- ]?hand\w*|one[- ]?hand\w*|main[- ]?hand|off[- ]?hand|ranged|thrown)\b`)

// consumableLevelling is a question that picks a potion or dish to make in order to raise Alchemy or Cooking: the profession planner answers it.
var consumableLevelling = regexp.MustCompile(`(?i)\b(?:level\w*|skill(?:ing)?[- ]ups?|grind\w*|train\w*|raise|raising)\b.{0,40}\b(?:alchemy|cooking)\b|\b(?:alchemy|cooking)\b.{0,40}\b(?:level\w*|skill(?:ing)?[- ]ups?|from \d+ to \d+)\b|\bfrom \d+ to \d+\b`)

// consumableHeldAsk asks what the data does hold of a consumable: the level it needs, its binding or its vendor price.
var consumableHeldAsk = regexp.MustCompile(`(?i)\bwhere\b[^.?!]{0,25}\b(?:get|buy|find|learn|obtain|purchase)\b|\b(?:levels?|lvl|skill|requires?|required|requirements?|bind\w*|bound|soulbound|bop|boe|price|prices|priced|costs?|how much (?:is|does|do|for)|sell(?:s|ing)? for|worth|make|made|craft\w*)\b`)

// consumableItemName is a lower-case item name of a potion, elixir, flask, scroll, oil, stone or the like: the kinds of consumable a player asks the level or price of.
var consumableItemName = regexp.MustCompile(`\b(?:potions?|elixirs?|flasks?|scrolls?|oils?|stones?|weightstones?|runes?|juju|zanza|draught|philter|tonic|brew)\b|^spirit of zanza|\bjuju\b`)

const maxConsumableItems = 3

// foodDrinkMark starts the line of a food or drink item row (items subclass 5) named by its own name, so a question about its level or price is answered with no consumable word in it.
const foodDrinkMark = "food or drink"

// namedFoodDrink is true when one of the consumable lines is a food or drink item row.
func namedFoodDrink(named []string) bool {
	return slices.ContainsFunc(named, func(l string) bool { return strings.Contains(l, ": "+foodDrinkMark+",") })
}

// foodWord names cooked food in general, with no dish named: "which food gives the most stamina".
var foodWord = regexp.MustCompile(`(?i)\b(?:foods?|dish(?:es)?|meals?|well fed|buff food)\b`)

// DishBuffGuide is true for a question about what a cooked dish gives (its buff, stat or restore) or which food to cook or eat: the data holds a dish as an item row and a recipe row and no effect, and a
// guide page holds the buff. The dish is named by the recipes of ds (nil: only the words food, dish or meal count).
func DishBuffGuide(ds store.DataStore, text string) bool {
	if !consumableEffectAsk.MatchString(text) || consumablePetFood.MatchString(text) || consumableLevelling.MatchString(text) || potionAsk.MatchString(text) || potionWord.MatchString(text) {
		return false
	}
	if foodWord.MatchString(text) {
		return true
	}
	for _, l := range consumablesNamed(ds, strings.ToLower(text)) {
		if strings.Contains(l, "made with Cooking") {
			return true
		}
	}
	return false
}

// consumableFact says what the game data does not hold about a consumable.
const consumableFact = "Consumables (flasks, elixirs, potions, scrolls, food, oils, stones, Zanza, Juju and augment items): the game data holds no effect for any of them: no stat or amount a flask, elixir, scroll or buff food gives, no weapon type a sharpening stone, weightstone or oil goes on, no ability an engraving rune gives, " +
	"no heal or restore amount of a potion or a dish, no Well Fed or buff text, no duration, no ranking of which to use for a class, role or fight, and no augment item (an item row has a name, levels, binding, quality and prices only; " +
	"items.stats is empty for every consumable). Say so; name no stat, amount, duration or best pick from memory. What the data does hold is each consumable's required level, binding and vendor price, which recipe makes it and the skill it needs."

// ConsumableFacts is the consumables section of the facts for a question about what a flask, elixir, potion, scroll, oil, stone or food gives or does, how much it restores, or which one to use: the line that says the game data holds no
// effect, then, for each consumable the question names, what the data does hold of it. "" for any other question, a question that is a potion cooldown or duration question (the potion line answers it), a pet-food question or without a dataset.
func ConsumableFacts(ds store.DataStore, text string) string {
	raid := raidConsumableAsked(text)
	effect := consumableEffectAsk.MatchString(text) || raid
	if !effect && !consumableHeldAsk.MatchString(text) || consumablePetFood.MatchString(text) || consumableLevelling.MatchString(text) || potionAsk.MatchString(text) {
		return ""
	}
	t := strings.ToLower(text)
	named := consumablesNamed(ds, t)
	if !effect { // a level, binding or price question: the rows' own facts, with no line about effects
		if len(named) == 0 || !consumableWord.MatchString(text) && !potionWord.MatchString(text) && !namedFoodDrink(named) {
			return ""
		}
		return "What the data holds of the consumables named (answer from these, not from memory):\n" + strings.Join(named, "\n")
	}
	if !consumableWord.MatchString(text) && len(named) == 0 {
		if raid { // "what do raiders bring", "which weapon buff in raids": no consumable named, the raid's own line
			return raidConsumableFact
		}
		return ""
	}
	if cookingAsk.MatchString(text) && len(named) == 0 && !potionWord.MatchString(text) {
		if raid {
			return raidConsumableFact // the dish's restore is the cooking line's; what a raid asks players to bring is this line's
		}
		return "" // a dish's restore or Well Fed question: the cooking line answers it
	}
	out := consumableFact
	if raid {
		out += "\n" + raidConsumableFact
	}
	if len(named) > 0 {
		out += "\nWhat the data holds of the consumables named:\n" + strings.Join(named, "\n")
	}
	return out
}

// potionWord is a potion, elixir, flask or scroll word: a consumable that is not a dish.
var potionWord = regexp.MustCompile(`(?i)\b(?:flasks?|elixirs?|potions?|scrolls?|juju|zanza|oils?|stones?|weightstones?|runes?|kits?|healthstones?)\b`)

// consumablesNamed is a line for each consumable the lower-case question names (at most maxConsumableItems): an Alchemy or Cooking recipe's product, or an Enchanting recipe's oil or stone, with what the item row
// and the recipe hold of it. A consumable no recipe makes (a vendor's water, a scroll, Zanza) is named by no line; the generic line covers it.
func consumablesNamed(ds store.DataStore, t string) []string {
	if ds == nil {
		return nil
	}
	type hit struct {
		name string
		line string
	}
	var hits []hit
	for _, prof := range []string{"Alchemy", "Cooking", "Enchanting"} {
		recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		if err != nil {
			continue
		}
		for _, r := range recs {
			name, id := str(r["name"]), numOf(r["creates_item_id"])
			if len(name) < 8 || id == 0 || !strings.Contains(t, strings.ToLower(name)) || !wordIn(t, strings.ToLower(name)) || strings.Contains(t, "raw "+strings.ToLower(name)) {
				continue // "Raw Rockscale Cod" is the fish, not the dish
			}
			parts := []string{}
			if row, err := ds.Get("items", id); err == nil {
				if prof == "Enchanting" && numOf(row["class_id"]) != 0 {
					continue
				}
				if tip, ok := gear.ItemTooltip(row); ok {
					if tip.RequiredLevel > 0 {
						parts = append(parts, fmt.Sprintf("requires level %d", tip.RequiredLevel))
					} else {
						parts = append(parts, "no required level listed")
					}
					if tip.Binding != "" {
						parts = append(parts, tip.Binding)
					}
				}
				if p := vendors.Money(numOf(row["buy_price"])); p != "" {
					parts = append(parts, "vendor price "+p)
				}
			} else if prof == "Enchanting" {
				continue
			}
			if n := numOf(r["learn_skill"]); n > 1 {
				parts = append(parts, fmt.Sprintf("made with %s at skill %d", prof, n))
			} else {
				parts = append(parts, "made with "+prof)
			}
			hits = append(hits, hit{name, "- " + name + ": " + strings.Join(parts, ", ")})
		}
	}
	// a consumable no recipe makes (a scroll, a vendor's potion, a drop) is named by its own item row: the lowest id of a name, which is the Classic item, not a Season of Discovery copy
	if rows, err := ds.Filter("items", store.Range{Column: "class_id", Min: int64(0), Max: int64(0)}); err == nil {
		best := map[string]store.Row{}
		for _, r := range rows {
			name := strings.ToLower(str(r["name"]))
			if len(name) < 8 || !strings.Contains(t, name) || !wordIn(t, name) {
				continue
			}
			// a food or drink a vendor sells (a raw fish or a drop is a material, not this)
			if !consumableItemName.MatchString(name) && !(numOf(r["subclass_id"]) == 5 && vendorRowCount(ds, numOf(r["id"])) > 0) {
				continue
			}
			if b, ok := best[name]; !ok || numOf(r["id"]) < numOf(b["id"]) {
				best[name] = r
			}
		}
		keys := make([]string, 0, len(best))
		for k := range best {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			r := best[k]
			name := str(r["name"])
			if slices.ContainsFunc(hits, func(h hit) bool { return strings.EqualFold(h.name, name) }) {
				continue
			}
			parts := []string{}
			if numOf(r["subclass_id"]) == 5 {
				parts = append(parts, foodDrinkMark)
			}
			if tip, ok := gear.ItemTooltip(r); ok {
				if tip.RequiredLevel > 0 {
					parts = append(parts, fmt.Sprintf("requires level %d", tip.RequiredLevel))
				} else {
					parts = append(parts, "no required level listed")
				}
				if tip.Binding != "" {
					parts = append(parts, tip.Binding)
				}
			}
			if p := vendors.Money(numOf(r["buy_price"])); p != "" {
				parts = append(parts, "vendor price "+p)
			}
			if n := vendorRowCount(ds, numOf(r["id"])); n > 0 {
				parts = append(parts, fmt.Sprintf("%d vendor row(s)", n))
			}
			if len(parts) > 0 {
				hits = append(hits, hit{name, "- " + name + ": " + strings.Join(parts, ", ")})
			}
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(hits[i].name) > len(hits[j].name) })
	var out, kept []string
	for _, h := range hits {
		low := strings.ToLower(h.name)
		inside := false
		for _, k := range kept {
			inside = inside || strings.Contains(k, low)
		}
		if inside || len(out) >= maxConsumableItems {
			continue
		}
		kept = append(kept, low)
		out = append(out, h.line)
	}
	return out
}
