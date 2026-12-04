package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gear"
	itemdata "github.com/WoW-Companion/advisor/internal/items"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// itemFitAsk is a question whether a class can use, wear, carry or hold a linked [item]: "can a priest equip [Banded Buckler]", "which classes can use [Tenets of the Silver Hand]".
var itemFitAsk = regexp.MustCompile(`(?i)\b(?:can|could|may|able|allowed|does|do|will|which|what|who)\b[^.?!]{0,50}\b(?:use|uses|wear|wears|equip\w*|carry|carries|hold|holds|wield\w*)\b`)

// classLimitAsk is a question which class, or whether a named class, can use an item: the class words that name the asker.
var classLimitAsk = regexp.MustCompile(`(?i)\b(?:class(?:es)?|warriors?|paladins?|hunters?|rogues?|priests?|shamans?|mages?|warlocks?|druids?)\b`)

// ItemFitFacts says what kind of piece each linked [item] is when the question asks who can use it, for the kinds the class rules turn on: a wand (the Wands weapon skill), a shield (the classes that
// carry one), a relic (the one class whose relic slot takes it), a trinket and an item held in the off hand (no armor type, so any class), with the class limit and level the item row holds.
// "" for a question that is not about using a linked item, an item the dataset lacks, or a piece of no such kind.
func ItemFitFacts(ds store.DataStore, text string) string {
	if ds == nil || !itemFitAsk.MatchString(text) {
		return ""
	}
	var lines []string
	done := map[int64]bool{}
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		name := strings.TrimSpace(m[1])
		hits, _, err := names.Find(ds, names.Items, name, 1)
		if err != nil || len(hits) != 1 || !strings.EqualFold(hits[0].Name, name) {
			continue
		}
		row, err := ds.Get("items", hits[0].ID)
		if err != nil || row == nil {
			continue
		}
		done[hits[0].ID] = true
		kind := itemFitKind(ds, row)
		rank := itemdata.RankGearNote(itemdata.RankFaction(hits[0].Name))
		limited := gear.ClassRestricted(row)
		if kind == "" && rank == "" && !limited {
			continue
		}
		line := "- " + hits[0].Name + ": " + kind
		switch {
		case kind == "" && rank == "":
			line = "- " + hits[0].Name + ": an item whose row limits it to " + gear.ClassList(row) + "; no other class may use it, whatever its armor type"
			limited = false
		case kind == "":
			line = "- " + hits[0].Name + ": " + rank
		case rank != "":
			line += "; " + rank
		}
		if limited {
			line += "; its row limits it to " + gear.ClassList(row)
		}
		if r := num(row["required_level"]); r > 0 {
			line += fmt.Sprintf("; requires level %d", r)
		}
		lines = append(lines, line)
	}
	// An item named in plain words ("can a mage use the Felcloth Bag") is read for its class limit and its rank gear note: the kind of piece it is and its level need the link.
	if classLimitAsk.MatchString(text) {
		for _, id := range itemsNamed(ds, text) {
			if done[id] || len(lines) >= maxLootItems {
				continue
			}
			row, err := ds.Get("items", id)
			if err != nil || row == nil {
				continue
			}
			rank := itemdata.RankGearNote(itemdata.RankFaction(str(row["name"]))) // a rank piece is one faction's: say so for a piece named in plain words too
			switch {
			case gear.ClassRestricted(row):
				line := "- " + str(row["name"]) + ": an item whose row limits it to " + gear.ClassList(row) + "; no other class may use it, whatever its armor type"
				if rank != "" {
					line += "; " + rank
				}
				lines = append(lines, line)
			case rank != "":
				lines = append(lines, "- "+str(row["name"])+": "+rank)
			}
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Who can use a linked item (from the item rows and the class rules; answer from these, not from memory):\n" + strings.Join(lines, "\n")
}

// itemFitKind is what the row is and which classes may use that kind; "" for any other piece.
func itemFitKind(ds store.DataStore, row store.Row) string {
	class, sub, slot := num(row["class_id"]), num(row["subclass_id"]), num(row["slot"])
	switch {
	case class == 2 && sub == 19:
		var who []string
		for _, k := range classOrder {
			f := gear.LoadWeaponSkills(character.Character{Class: strings.ToUpper(k)}, ds)
			for id := range f.Learnable {
				if f.Names[id] == "Wands" {
					who = append(who, titleWord(k))
				}
			}
		}
		if len(who) == 0 {
			return "a wand, worn in the ranged slot; the data lists no class that can learn the Wands weapon skill"
		}
		return "a wand, worn in the ranged slot; only a class that can learn the Wands weapon skill may use it: " + strings.Join(who, ", ")
	case class == 4 && sub == 6:
		var who []string
		for _, k := range classOrder {
			if _, _, _, shield, ok := gear.ArmorLadder(k); ok && shield {
				who = append(who, titleWord(k))
			}
		}
		return "a shield, held in the off hand; only a class that can carry a shield may use it: " + strings.Join(who, ", ")
	case class == 4 && (sub == 7 || sub == 8 || sub == 9):
		kind, holder := map[int64]string{7: "a libram", 8: "an idol", 9: "a totem"}[sub], map[int64]string{7: "paladin", 8: "druid", 9: "shaman"}[sub]
		return kind + ", worn in the relic (ranged) slot; only a " + holder + " holds it, and the data holds no relic effect"
	case slot == 12:
		return "a trinket, worn in either of the two trinket slots; a trinket has no armor type, so any class may wear it unless its row limits it"
	case slot == 23:
		return "an item held in the off hand; it has no armor type, so any class may hold it unless its row limits it, and it takes the off hand a shield or a second weapon would take"
	}
	return ""
}
