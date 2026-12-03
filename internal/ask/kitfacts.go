package ask

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/store"
)

// kitLevelAsk is a question about the level an armor kit, a quiver or an ammo pouch needs to be applied, carried or used, or about what it costs or sells for.
var kitLevelAsk = regexp.MustCompile(`(?i)\b(?:levels?|lvl|earliest|how early|(?:can|could|do|may) i (?:use|carry|apply|equip|wear|put on)|when (?:can|do) i (?:use|carry|apply|equip)|required|requirements?|prices?|costs?|how much (?:is|are)|sells?|sold|buy|buys|vendors?|worth|cheap\w*|expensive)\b`)

// kitMakeWords make a question about crafting the item: the recipe lines answer it.
var kitMakeWords = regexp.MustCompile(`(?i)\b(?:make|making|craft\w*|learn|recipe|skill|materials?|reagents?|made|sew)\b`)

// maxKitItems is how many kits, quivers or pouches a question gets a line for.
const maxKitItems = 3

// KitBagFacts is the required level, item level and price of each armor kit, quiver or ammo pouch the question names and asks the level or the price of, from the item row. The row's required level is
// the level to apply, carry or use it; the data holds no armor a kit adds and no slot count. "" for any other question, a question about making one, or one that names none.
func KitBagFacts(ds store.DataStore, text string) string {
	if ds == nil || !kitLevelAsk.MatchString(text) || kitMakeWords.MatchString(text) {
		return ""
	}
	var lines []string
	for _, id := range itemsNamed(ds, text) {
		it, err := ds.Get("items", id)
		if err != nil || it == nil {
			continue
		}
		class, sub := numOf(it["class_id"]), numOf(it["subclass_id"])
		kind := ""
		switch {
		case class == 0 && sub == 6 && strings.HasSuffix(str(it["name"]), "Armor Kit"):
			kind = "armor kit"
		case class == 11 && sub == 2:
			kind = "quiver"
		case class == 11 && sub == 3:
			kind = "ammo pouch"
		default:
			continue
		}
		tip, ok := gear.ItemTooltip(it)
		if !ok {
			continue
		}
		lines = append(lines, "- "+str(it["name"])+" ("+kind+"): "+tip.Text())
		if len(lines) == maxKitItems {
			break
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Armor kits, quivers and ammo pouches named (from the item rows; the row's required level is the level to apply, carry or use it; the data holds no armor a kit adds and no slot count: answer from these, not from memory):\n" + strings.Join(lines, "\n")
}
