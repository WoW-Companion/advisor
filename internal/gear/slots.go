package gear

import (
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// inventorySlots say where an item of each inventory type (the dataset's items.slot) goes, as the character's slots hold it: the capture's slots are head, neck,
// shoulder, back, chest, wrist, hands, waist, legs, feet, two finger slots, two trinket slots, main hand, off hand and ranged (slotsOf, slotOrder), and a shirt and a tabard
// have a slot of their own that the gear advice never fills.
var inventorySlots = map[int64]string{
	1:  "head slot",
	2:  "neck slot",
	3:  "shoulder slot",
	4:  "shirt slot (a slot of its own, beside the chest armor)",
	5:  "chest slot",
	6:  "waist slot",
	7:  "legs slot",
	8:  "feet slot",
	9:  "wrist slot",
	10: "hands slot",
	11: "finger slot: either of the two ring slots",
	12: "trinket slot: either of the two trinket slots",
	13: "one-hand weapon: the main hand, or the off hand for a class that can dual wield",
	14: "shield: the off hand",
	15: "ranged slot (a bow)",
	16: "back slot (a cloak)",
	17: "two-hand weapon: the main hand, and it takes the off hand too",
	18: "bag: a bag slot, not a worn slot",
	19: "tabard slot (a slot of its own, beside the chest armor)",
	20: "chest slot (a robe)",
	21: "main hand weapon: the main hand",
	22: "off hand weapon: the off hand",
	23: "held in off hand: the off hand",
	24: "ammo: the ammo slot",
	25: "ranged slot (a thrown weapon)",
	26: "ranged slot (a gun, crossbow or wand)",
	28: "relic: the ranged slot (a libram, idol or totem)",
}

// InventorySlot is where an item of an inventory type goes; "" for 0 (not equippable) or a type the table does not hold.
func InventorySlot(inv int64) string { return inventorySlots[inv] }

// SlotLine is where the item row's slot puts it ("back slot (a cloak)"); "" for no row or an item that is not worn.
func SlotLine(row store.Row) string {
	if row == nil {
		return ""
	}
	return InventorySlot(i64(row["slot"]))
}

// BindingRules says what each binding of the dataset (items.bonding) lets a player do with the item, as the item tooltip words it: the same sentences for every item.
func BindingRules() string {
	var parts []string
	for _, b := range []struct {
		name string
		id   int64
	}{{"Bind on Pickup", 1}, {"Bind on Equip", 2}, {"Bind on Use", 3}} {
		if t, ok := ItemTooltip(store.Row{"bonding": b.id, "sell_price": int64(1)}); ok {
			parts = append(parts, b.name+" ("+t.Trade+")")
		}
	}
	return strings.Join(parts, "; ")
}
