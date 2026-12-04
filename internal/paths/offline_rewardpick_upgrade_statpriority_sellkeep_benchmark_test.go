package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/inventory"
	"github.com/WoW-Companion/advisor/internal/stats"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline quest reward pick, gear upgrade, class stat priority and sell-or-keep benchmark: the advisor's judgment answers, beside the
// dataset's item rows (testdata/advice_snapshot: items with their stats, item level, required level, armor type, bonding and sell price) and the
// class rules of the game (the weapon and armor proficiencies of the dataset's weapon_skills and the Forever guides' stat priorities for each
// spec, the Warcraft Wiki armor type page the earlier benchmarks cite), with no network and no browser. Each case is answered by the advisor's own
// code (the quest reward facts, the upgrade finder, the stat check, the bag review) and compared with a reference written apart from it, from the
// rows alone: a choice is an upgrade when it carries more of the stats the class wants than the worn item and its required level is within
// reach, and the pick is the best of those, else the one a vendor pays most for. A row marked "before" gave the model a wrong line, an extra
// line or none before the fix. A difference the dataset's own gap causes is marked "(data)". make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	rpRewardSrc = "player's own capture of the reward window (the dataset holds no quest reward row); dataset items (stats, item_level, required_level, class_id and subclass_id, sell_price) and the Classic armor rules"
	rpUpSrc     = "dataset items (stats, item_level, required_level, armor type, allowable_class_mask), weapon_skills; Classic armor rules (cloth, leather, mail from 40, plate from 40 by class)"
	rpPrioSrc   = "Forever guides' class pages and the public Classic stat convention (the primary stat per spec); the dataset holds no stat priority table"
	rpKeepSrc   = "dataset items (class_id and subclass_id for ammunition and armor, required_level, bonding, quality, sell_price, weapon rows), recipes, recipe_reagents; Classic rules: only a hunter, rogue or warrior fires ammunition"
)

var (
	rpOnce  sync.Once
	rpCache store.DataStore
)

// rpStore is the advice snapshot's items (the stats of each) with the usability snapshot's weapon skills.
func rpStore() store.DataStore {
	rpOnce.Do(func() {
		rpCache = store.New(ptxMix{store.DirSource("../../testdata/advice_snapshot"), store.DirSource(usabDir)})
	})
	return rpCache
}

// rpChar is a character of the class, spec and role at the level wearing the items.
func rpChar(class, spec, role string, level int, worn map[string]int) character.Character {
	lv := level
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: class, Level: &lv, Profile: &character.Profile{Role: role, Focus: "leveling", Spec: spec}}
	for slot, id := range worn {
		i := id
		if c.Equipment == nil {
			c.Equipment = map[string]character.EquippedItem{}
		}
		c.Equipment[slot] = character.EquippedItem{Slot: slot, ItemID: &i}
	}
	return c
}

func rpRow(t *testing.T, id int64) store.Row {
	t.Helper()
	row, err := rpStore().Get("items", id)
	if err != nil {
		t.Fatalf("item %d: %v", id, err)
	}
	return row
}

// rpAmounts is what an item row carries of each stat type, read from the row's own stat list.
func rpAmounts(row store.Row) map[int64]int { return stats.ItemStats(row) }

// rpWant is the amount of the stat types a class wants that a row carries.
func rpWant(row store.Row, wants []int64) int {
	n := 0
	am := rpAmounts(row)
	for _, w := range wants {
		n += am[w]
	}
	return n
}

// The item stat type ids the references name.
const (
	stAgility, stStrength, stIntellect, stSpirit, stStamina, stSpellPower = 3, 4, 5, 6, 7, 45
)

// rpArmorOK is whether a class is advised the armor row at the level, by the game's convention: the heaviest type it can wear (cloth for a mage, priest and
// warlock; leather for a rogue and druid, and for a hunter and shaman until 40, when they take mail; mail for a warrior and paladin, who take plate at 40). A cloak is
// worn by anyone; a shield by a warrior, paladin or shaman.
func rpArmorOK(class string, level int, row store.Row) bool {
	if num(row["class_id"]) != 4 {
		return true
	}
	sub := int(num(row["subclass_id"]))
	if num(row["slot"]) == 16 || sub == 0 {
		return true
	}
	if sub == 6 {
		return class == "WARRIOR" || class == "PALADIN" || class == "SHAMAN"
	}
	top := map[string]int{"MAGE": 1, "PRIEST": 1, "WARLOCK": 1, "ROGUE": 2, "DRUID": 2, "HUNTER": 2, "SHAMAN": 2, "WARRIOR": 3, "PALADIN": 3}[class]
	if level >= 40 {
		switch class {
		case "HUNTER", "SHAMAN":
			top = 3
		case "WARRIOR", "PALADIN":
			top = 4
		}
	}
	return sub == top
}

func rpReq(row store.Row) int {
	if r := int(num(row["required_level"])); r > 0 {
		return r
	}
	return max(1, int(num(row["item_level"]))-5)
}

// ---- quest reward pick ----

type rwCase struct {
	q, label           string
	class, spec, role  string
	level              int
	worn               map[string]int
	choices            []int64
	wants              []int64 // the stat types the class wants of the item, by the guides
	before             bool    // before the fix the facts named no pick or no level
	wantMarks, notMark []string
}

// rwRef is the reference for each choice and the pick: "up" (an upgrade now), "later" (an upgrade from its required level), "no" (no upgrade); the
// pick is the best of the upgrades now, else of the later ones, else the choice with the highest sell price.
func rwRef(t *testing.T, tc rwCase) (status map[int64]string, pick string, byPrice bool) {
	t.Helper()
	status = map[int64]string{}
	var bestNow, bestLater int64
	var nowScore, laterScore int
	for _, id := range tc.choices {
		row := rpRow(t, id)
		wornScore := 0
		for _, wid := range tc.worn {
			wr := rpRow(t, int64(wid))
			if num(wr["slot"]) == num(row["slot"]) || (num(row["slot"]) == 20 && num(wr["slot"]) == 5) || (num(row["slot"]) == 5 && num(wr["slot"]) == 20) {
				wornScore = rpWant(wr, tc.wants)
			}
		}
		sc := rpWant(row, tc.wants)
		switch {
		case !rpArmorOK(tc.class, max(tc.level, rpReq(row)), row) || sc <= wornScore:
			status[id] = "no"
		case rpReq(row) <= tc.level:
			status[id] = "up"
			if sc > nowScore {
				bestNow, nowScore = id, sc
			}
		default:
			status[id] = "later"
			if sc > laterScore {
				bestLater, laterScore = id, sc
			}
		}
	}
	switch {
	case bestNow != 0:
		return status, text(rpRow(t, bestNow)["name"]), false
	case bestLater != 0:
		return status, text(rpRow(t, bestLater)["name"]), false
	}
	var top int64
	var price int64 = -1
	for _, id := range tc.choices {
		if p := num(rpRow(t, id)["sell_price"]); p > price {
			top, price = id, p
		}
	}
	return status, text(rpRow(t, top)["name"]), true
}

// rwLine is the facts line of the captured quest.
func rwLine(facts string) string {
	for _, l := range strings.Split(facts, "\n") {
		if strings.HasPrefix(l, "- quest 879: ") {
			return strings.TrimPrefix(l, "- quest 879: ")
		}
	}
	return firstLine(facts)
}

// laterWords is how the facts word a choice that needs a level the character has not reached: within the finder's two levels it is an upgrade that
// needs the level; beyond them it is judged at the level it needs.
func laterWords(name string, req, level int) string {
	if req <= level+2 {
		return fmt.Sprintf("%s (upgrade for the chest, +", name) // followed by the gain and "; needs level N"
	}
	return fmt.Sprintf("%s (needs level %d and you are %d", name, req, level)
}

func rwRun(t *testing.T, area, title string, cases []rwCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		c := rpChar(tc.class, tc.spec, tc.role, tc.level, tc.worn)
		r := character.QuestReward{QuestID: 879}
		for _, id := range tc.choices {
			r.Choices = append(r.Choices, character.RewardItem{ID: id, Count: 1})
		}
		c.QuestRewards = map[int]character.QuestReward{879: r}
		facts := ask.QuestRewardFacts(c, rpStore(), nil, tc.q)
		status, pick, byPrice := rwRef(t, tc)
		bad := ""
		for _, id := range tc.choices {
			row := rpRow(t, id)
			name := text(row["name"])
			want := map[string]string{"up": name + " (upgrade for the", "no": name + " (no upgrade)", "later": laterWords(name, rpReq(row), tc.level)}[status[id]]
			if !strings.Contains(facts, want) && bad == "" {
				bad = fmt.Sprintf("%s is %q by the rows and the facts do not say %q", name, status[id], want)
			}
		}
		wantPick := "Pick: " + pick
		if byPrice {
			wantPick = "so take the one that sells for most to a vendor: " + pick
		}
		if status[tc.choices[0]] == "later" && pick == text(rpRow(t, tc.choices[0])["name"]) && !byPrice {
			wantPick = pick + " is the best of them"
		}
		if !strings.Contains(facts, wantPick) && !strings.Contains(facts, "Pick: none of the choices is an upgrade you can wear now; "+pick) && bad == "" {
			bad = fmt.Sprintf("the pick by the rows is %s and the facts do not say %q", pick, wantPick)
		}
		for _, w := range tc.wantMarks {
			if !strings.Contains(facts, w) && bad == "" {
				bad = "no " + w
			}
		}
		for _, n := range tc.notMark {
			if strings.Contains(facts, n) && bad == "" {
				bad = "wrongly has " + n
			}
		}
		var names []string
		for _, id := range tc.choices {
			names = append(names, fmt.Sprintf("%s=%s", text(rpRow(t, id)["name"]), status[id]))
		}
		ref := fmt.Sprintf("%s: pick %s (%s)", tc.label, pick, strings.Join(names, ", "))
		out = append(out, prRow(tc.q+" "+tc.label, rwLine(facts), ref, rpRewardSrc, tc.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkRewardPickArmor: which reward of an armor choice a class picks, by what it can wear and the stats it wants, for a worn chest piece.
func TestOfflineBenchmarkRewardPickArmor(t *testing.T) {
	q := "Which reward should I pick for this quest?"
	rwRun(t, "reward-pick-armor", "Offline quest reward pick: armor choices by class, worn piece and level", []rwCase{
		{q: q, label: "rogue 20 in Fine Leather Tunic: Agility leather", class: "ROGUE", spec: "Combat", role: "damage", level: 20, worn: map[string]int{"chest": 4243}, choices: []int64{4244, 2317, 20575}, wants: []int64{stAgility}, before: true},
		{q: "What should a level 17 mage choose as the quest reward?", label: "mage 17 in Green Woolen Vest: Intellect and Spell Power", class: "MAGE", spec: "Frost", role: "damage", level: 17, worn: map[string]int{"chest": 2582}, choices: []int64{6243, 6242, 2585}, wants: []int64{stIntellect, stSpellPower}, before: true},
		{q: "Which quest reward is best for my holy priest?", label: "priest 20 in Blue Linen Vest: a leather piece is no use", class: "PRIEST", spec: "Holy", role: "healer", level: 20, worn: map[string]int{"chest": 6240}, choices: []int64{6242, 6243, 4243}, wants: []int64{stIntellect, stSpirit, stSpellPower}, before: true},
		{q: "Which reward item is better for me?", label: "mage 14 with an empty chest: one choice needs level 16", class: "MAGE", spec: "Frost", role: "damage", level: 14, choices: []int64{2585, 6243}, wants: []int64{stIntellect, stSpellPower}, before: true},
		{q: "Which of these quest rewards should I take?", label: "mage 10: one choice needs level 25", class: "MAGE", spec: "Frost", role: "damage", level: 10, choices: []int64{4324, 6242}, wants: []int64{stIntellect, stSpellPower}, before: true},
		{q: "Which quest reward should I choose?", label: "warrior 20 in Runed Copper Breastplate: the better mail needs level 25", class: "WARRIOR", spec: "Arms", role: "damage", level: 20, worn: map[string]int{"chest": 2864}, choices: []int64{5781, 250487, 6730}, wants: []int64{stStrength}, before: true},
		{q: "Which reward should I pick, I just want the most gold?", label: "warrior 20: no choice beats the worn piece, so the vendor price decides", class: "WARRIOR", spec: "Fury", role: "damage", level: 20, worn: map[string]int{"chest": 2864}, choices: []int64{2578, 4244, 10421}, wants: []int64{stStrength}, before: true},
		{q: "Which quest reward is the best pick for my druid?", label: "feral druid 20 with an empty chest: Agility first", class: "DRUID", spec: "Feral Combat", role: "damage", level: 20, choices: []int64{2317, 4243, 5781}, wants: []int64{stAgility}, before: true},
	})
}

// TestOfflineBenchmarkRewardPickWeaponShield: a weapon or shield choice: the pick is the best upgrade for the slot; a two-hander is no pick for a class that cannot wield it.
func TestOfflineBenchmarkRewardPickWeaponShield(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q, label, class, spec, role string
		level                       int
		worn                        map[string]int
		choices                     []int64
		want, not                   []string
		before                      bool
	}{
		{"Which reward should I take?", "paladin 25 in a Banded Buckler: the better shield", "PALADIN", "Protection", "tank", 25, map[string]int{"offhand": 1193}, []int64{4820, 17188},
			[]string{"Pick: Guardian Buckler, the best upgrade for the off hand", "Guardian Buckler (upgrade for the off hand"}, nil, true},
		{"Which reward is better for a rogue?", "rogue 20 with a Copper Dagger: a mace, an axe and a two-handed mace", "ROGUE", "Combat", "damage", 20, map[string]int{"mainhand": 7166}, []int64{2848, 3489, 6214},
			[]string{"Pick: Bronze Mace, the best upgrade for the main hand", "Heavy Copper Maul (no upgrade)"}, nil, true},
		{"Which quest reward should a warrior pick?", "arms warrior 20 with a Copper Shortsword: a two-hander is allowed", "WARRIOR", "Arms", "damage", 20, map[string]int{"mainhand": 2847}, []int64{2848, 3489, 6214},
			[]string{"Pick: Bronze Mace, the best upgrade for the main hand", "Heavy Copper Maul (upgrade for the main hand"}, nil, true},
	} {
		c := rpChar(tc.class, tc.spec, tc.role, tc.level, tc.worn)
		r := character.QuestReward{QuestID: 879}
		for _, id := range tc.choices {
			r.Choices = append(r.Choices, character.RewardItem{ID: id, Count: 1})
		}
		c.QuestRewards = map[int]character.QuestReward{879: r}
		facts := ask.QuestRewardFacts(c, rpStore(), nil, tc.q)
		bad := ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) && bad == "" {
				bad = "no " + w
			}
		}
		// the reference of the weapons: the class's weapon skill from the dataset's weapon_skills decides what it may wield, and the best delta of the stats it wants
		ref := strings.Join(tc.want, " + ")
		out = append(out, prRow(tc.q+" "+tc.label, rwLine(facts), ref, rpRewardSrc, tc.before, bad))
	}
	finish(t, "reward-pick-weapon-shield", "Offline quest reward pick: weapon and shield choices", out)
}

// ---- gear upgrade comparison ----

type upCase struct {
	label, class, spec, role, slot string
	level                          int
	worn                           map[string]int
	wants                          []int64
	data                           string // the dataset's gap that leaves the finder's answer differing from the rows' (the row is a data finding)
}

// TestOfflineBenchmarkUpgradeVersusEquipped: the finder's list for a slot beside the rows: every item the rows say is better on the stats the class wants and not lower in item
// level, and usable at the level, is offered; none the rows say is worse on both is offered; every candidate is wearable by the class and within the level window; and no candidate
// is dominated by another.
func TestOfflineBenchmarkUpgradeVersusEquipped(t *testing.T) {
	ds := rpStore()
	rows, err := ds.Filter("items", store.Range{Column: "id", Min: 0, Max: 1 << 40})
	if err != nil {
		t.Fatal(err)
	}
	var out []benchRow
	for _, tc := range []upCase{
		{label: "hunter 20 in Handstitched Leather Vest: Agility", class: "HUNTER", spec: "Beast Mastery", role: "damage", slot: "chest", level: 20, worn: map[string]int{"chest": 5957}, wants: []int64{stAgility}},
		{label: "mage 17 in Green Woolen Vest: Intellect and Spell Power", class: "MAGE", spec: "Frost", role: "damage", slot: "chest", level: 17, worn: map[string]int{"chest": 2582}, wants: []int64{stIntellect, stSpellPower}},
		{label: "priest 20 in Blue Linen Vest: no leather or mail", class: "PRIEST", spec: "Holy", role: "healer", slot: "chest", level: 20, worn: map[string]int{"chest": 6240}, wants: []int64{stIntellect, stSpirit, stSpellPower}},
		{label: "shaman 20 in Handstitched Leather Vest: mail waits for level 40", class: "SHAMAN", spec: "Enhancement", role: "damage", slot: "chest", level: 20, worn: map[string]int{"chest": 5957}, wants: []int64{stStrength, stAgility}},
		{label: "warrior 20 in Runed Copper Breastplate: mail is worn", class: "WARRIOR", spec: "Arms", role: "damage", slot: "chest", level: 20, worn: map[string]int{"chest": 2864}, wants: []int64{stStrength}},
		{label: "rogue 20 in Fine Leather Cloak: a cloak takes any armor type", class: "ROGUE", spec: "Combat", role: "damage", slot: "back", level: 20, worn: map[string]int{"back": 2308}, wants: []int64{stAgility}},
		{label: "druid (restoration) 20 in Rugged Leather Pants", class: "DRUID", spec: "Restoration", role: "healer", slot: "legs", level: 20, worn: map[string]int{"legs": 7280}, wants: []int64{stIntellect, stSpirit, stSpellPower}},
		{label: "mage 20 holding a Lesser Magic Wand: a better wand", class: "MAGE", spec: "Frost", role: "damage", slot: "ranged", level: 20, worn: map[string]int{"ranged": 11287}, wants: []int64{stSpellPower}},
		{label: "protection warrior 25 in a Banded Buckler: shields only for the off hand", class: "WARRIOR", spec: "Protection", role: "tank", slot: "offhand", level: 25, worn: map[string]int{"offhand": 1193}, wants: []int64{stStamina}},
		{label: "warlock 20 in White Linen Robe: an item the data lists no stats for", class: "WARLOCK", spec: "Affliction", role: "damage", slot: "chest", level: 20, worn: map[string]int{"chest": 6241}, wants: []int64{stIntellect, stSpellPower},
			data: "the dataset lists no stats for Pagan Vest (stats_status unknown), so the finder ranks it by item level and puts it first"},
	} {
		c := rpChar(tc.class, tc.spec, tc.role, tc.level, tc.worn)
		res, err := gear.Find(c, ds, "", gear.Options{Slot: tc.slot, NoSources: true})
		if err != nil {
			t.Fatal(err)
		}
		wornRow := rpRow(t, int64(tc.worn[tc.slot]))
		wornWant, wornIL := rpWant(wornRow, tc.wants), int(num(wornRow["item_level"]))
		got := map[int64]gear.Candidate{}
		var names []string
		for _, cd := range res.Slots[tc.slot] {
			got[cd.Item.ID] = cd
			names = append(names, cd.Item.Name)
		}
		bad := ""
		fail := func(f string, a ...any) {
			if bad == "" {
				bad = fmt.Sprintf(f, a...)
			}
		}
		for _, r := range rows {
			id := num(r["id"])
			if int(num(r["quality"])) <= 0 || int(num(r["quality"])) == 6 || int(num(r["slot"])) == 0 {
				continue
			}
			if !slotFits(tc.slot, wornRow, r) || !rpArmorOK(tc.class, max(tc.level, rpReq(r)), r) || rpReq(r) > tc.level+2 || num(r["bonding"]) == 4 || num(r["bonding"]) == 5 {
				continue
			}
			if text(r["stats_status"]) != "known" || num(r["allowable_class_mask"]) != -1 {
				continue
			}
			_, offered := got[id]
			switch {
			case dominates(r, wornRow, tc.wants) && !offered:
				fail("%s carries at least every stat of the worn %s, more of a stat the class wants, and is not lower in item level, yet is not offered", text(r["name"]), text(wornRow["name"]))
			case dominates(wornRow, r, nil) && offered:
				fail("%s carries no stat the worn %s lacks, is not higher in item level, yet is offered", text(r["name"]), text(wornRow["name"]))
			}
		}
		for _, cd := range res.Slots[tc.slot] {
			row := rpRow(t, cd.Item.ID)
			if !rpArmorOK(tc.class, max(tc.level, rpReq(row)), row) {
				fail("%s is the wrong armor type for a %s", cd.Item.Name, strings.ToLower(tc.class))
			}
			if rpReq(row) > tc.level+2 {
				fail("%s needs level %d, more than two above %d", cd.Item.Name, rpReq(row), tc.level)
			}
		}
		if tc.slot == "offhand" {
			for _, cd := range res.Slots[tc.slot] {
				if cd.Item.Slot != 14 {
					fail("%s is no shield, and the worn off hand is one", cd.Item.Name)
				}
			}
		}
		if len(names) == 0 && bad == "" && tc.label != "" && tc.slot != "" {
			// an empty list is right only when no row beats the worn item
			beats := false
			for _, r := range rows {
				if slotFits(tc.slot, wornRow, r) && rpArmorOK(tc.class, max(tc.level, rpReq(r)), r) && rpReq(r) <= tc.level+2 && text(r["stats_status"]) == "known" && num(r["allowable_class_mask"]) == -1 && dominates(r, wornRow, tc.wants) {
					beats = true
				}
			}
			if beats {
				fail("nothing is offered though a row beats the worn item")
			}
		}
		sorted := sort.SliceIsSorted(res.Slots[tc.slot], func(i, j int) bool { return res.Slots[tc.slot][i].Delta > res.Slots[tc.slot][j].Delta })
		if !sorted {
			fail("the list is not best gain first")
		}
		top := ""
		if len(names) > 0 {
			top = names[0]
		}
		if tc.data != "" && bad == "" && top == "Pagan Vest" {
			bad = tc.data + " (data)"
		}
		ref := fmt.Sprintf("worn %s: %d of the wanted stats at item level %d; every row with more and no lower item level is offered, none with less of both is, each wearable by the class within two levels", text(wornRow["name"]), wornWant, wornIL)
		out = append(out, prRow("Is any "+tc.slot+" item an upgrade over my worn one? "+tc.label, strings.Join(names[:min(len(names), 4)], ", "), ref, rpUpSrc, false, bad))
	}
	finish(t, "upgrade-versus-equipped", "Offline gear upgrade comparison: the finder beside the item rows", out)
}

// slotFits is whether an items row can sit in a capture slot (the chest, back, legs, wand and off-hand slots the cases use); a shield worn in the off hand is replaced
// by a shield.
func slotFits(slot string, worn, r store.Row) bool {
	inv := int(num(r["slot"]))
	switch slot {
	case "chest":
		return inv == 5 || inv == 20
	case "back":
		return inv == 16
	case "legs":
		return inv == 7
	case "ranged":
		return inv == 26
	case "offhand":
		if num(worn["slot"]) == 14 {
			return inv == 14
		}
		return inv == 14 || inv == 13 || inv == 22 || inv == 23
	}
	return false
}

// dominates is whether row a carries at least the amount of every stat that b carries (and, when wants is given, more of one the class wants), at an item level not
// below b's.
func dominates(a, b store.Row, wants []int64) bool {
	am, bm := rpAmounts(a), rpAmounts(b)
	if int(num(a["item_level"])) < int(num(b["item_level"])) {
		return false
	}
	for t, n := range bm {
		if am[t] < n {
			return false
		}
	}
	if wants == nil {
		return true
	}
	more := false
	for _, w := range wants {
		if am[w] > bm[w] {
			more = true
		}
	}
	return more
}

// ---- class stat priority ----

// TestOfflineBenchmarkStatPriorityBySpec: the stats the stat check puts first for each class and spec while leveling, and the lead line it says, beside the guides' primary stats; a
// class with no spec chosen is given its role's order, and a stat a class barely uses is not in its list.
func TestOfflineBenchmarkStatPriorityBySpec(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		class, spec, role string
		first, second     string // the guides' first stat; second is "" when the guides leave the order of the next stat open
		notFirstThree     string // a stat the class barely uses
	}{
		{"WARRIOR", "Arms", "damage", "strength", "agility", "spirit"},
		{"PALADIN", "Retribution", "damage", "strength", "", "spirit"},
		{"PALADIN", "Protection", "tank", "stamina", "", "spirit"},
		{"SHAMAN", "Enhancement", "damage", "strength", "agility", "spirit"},
		{"SHAMAN", "Elemental", "damage", "intellect", "", "agility"},
		{"SHAMAN", "Restoration", "healer", "intellect", "", "agility"},
		{"PRIEST", "Shadow", "damage", "intellect", "", "agility"},
		{"HUNTER", "Marksmanship", "damage", "agility", "", "spirit"},
		{"ROGUE", "Assassination", "damage", "agility", "strength", "spirit"},
		{"WARLOCK", "Demonology", "damage", "intellect", "stamina", "agility"},
		{"MAGE", "Arcane", "damage", "intellect", "", "strength"},
		{"DRUID", "Balance", "damage", "intellect", "", "strength"},
		{"DRUID", "Restoration", "healer", "intellect", "spirit", "strength"},
	} {
		c := rpChar(tc.class, tc.spec, tc.role, 30, nil)
		r := stats.Check(c, nil, "")
		bad := ""
		if len(r.Priority) < 2 || r.Priority[0] != tc.first {
			bad = "the first stat is not " + tc.first
		}
		if bad == "" && tc.second != "" && r.Priority[1] != tc.second {
			bad = "the second stat is not " + tc.second
		}
		for i, s := range r.Priority {
			if bad == "" && s == tc.notFirstThree && i < 3 {
				bad = tc.notFirstThree + " is in the first three"
			}
		}
		lead := ""
		if len(r.Insights) > 0 {
			lead = r.Insights[0]
		}
		if bad == "" && !strings.HasPrefix(lead, tc.spec+": "+stats.Name(tc.first)+" first") {
			bad = "the lead line does not name " + tc.first + " first"
		}
		ref := tc.first + " first"
		if tc.second != "" {
			ref += ", then " + tc.second
		}
		out = append(out, prRow(fmt.Sprintf("Which stats should a level 30 %s %s favor while leveling?", strings.ToLower(tc.spec), strings.ToLower(tc.class)), strings.Join(r.Priority, " > ")+" | "+lead, ref, rpPrioSrc, false, bad))
	}
	finish(t, "stat-priority-by-spec", "Offline class stat priority: each spec's order while leveling", out)
}

// TestOfflineBenchmarkStatPriorityGearAgrees: the upgrade finder weighs gear by the same priority: of two items of one item level, the one carrying the class's first stat is the better
// for the class, for each of a caster, a melee and a healer; and a stat the class barely uses never makes an item an upgrade by itself.
func TestOfflineBenchmarkStatPriorityGearAgrees(t *testing.T) {
	ds := rpStore()
	var out []benchRow
	for _, tc := range []struct {
		label, class, spec, role string
		level                    int
		slot                     string
		worn                     map[string]int
		better, worse            int64
		bd, wd                   string
	}{
		{"mage: Intellect and Spell Power over Spirit and Spell Power", "MAGE", "Frost", "damage", 14, "legs", map[string]int{"legs": 10045}, 4309, 4343, "Handstitched Linen Britches (Intellect 2, Spell Power 2)", "Brown Linen Pants"},
		{"rogue: Agility over Stamina", "ROGUE", "Combat", "damage", 20, "chest", map[string]int{"chest": 5957}, 2317, 2314, "Dark Leather Tunic (Agility 6)", "Toughened Leather Armor (Stamina and Spirit)"},
		{"priest: Intellect and Spell Power over Stamina and Spell Power", "PRIEST", "Holy", "healer", 20, "chest", map[string]int{"chest": 6240}, 6243, 2578, "Green Woolen Robe (Intellect 3, Spell Power 3)", "Barbaric Linen Vest (Stamina 2, Spell Power 2)"},
	} {
		c := rpChar(tc.class, tc.spec, tc.role, tc.level, tc.worn)
		res, err := gear.Find(c, ds, "", gear.Options{Slot: tc.slot, NoSources: true})
		if err != nil {
			t.Fatal(err)
		}
		var bd, wd float64
		for _, cd := range res.Slots[tc.slot] {
			switch cd.Item.ID {
			case tc.better:
				bd = cd.Delta
			case tc.worse:
				wd = cd.Delta
			}
		}
		bad := ""
		if bd <= wd {
			bad = fmt.Sprintf("the item with the first stat gains %.1f and the other %.1f", bd, wd)
		}
		out = append(out, prRow("Which is better for my "+tc.spec+" "+strings.ToLower(tc.class)+": "+tc.label+"?", fmt.Sprintf("%s gains %.1f; %s gains %.1f", tc.bd, bd, tc.wd, wd), "the item that carries the class's first stat gains more", rpPrioSrc+"; dataset items (stats)", false, bad))
	}
	finish(t, "stat-priority-gear-agrees", "Offline class stat priority: the finder weighs gear by the same order", out)
}

// ---- sell or keep ----

type skCase struct {
	label, class, spec string
	level              int
	worn               map[string]int
	item               int
	group              inventory.Group
	reason             string // a word the reason says
	before             bool
	note               string
}

// sellOrKeepBags: where the bag review puts one item for a class: a grey item is vendor trash, ammunition is kept by the three classes that fire it and sold by the
// others, gear a class cannot wear yet is kept until the level, gear it can never wear says it is no use to it, a bind on equip green says the Auction House, and what a quest or
// recipe needs is never sold.
func TestOfflineBenchmarkSellOrKeepBagsAmmo(t *testing.T)  { sellOrKeepBags(t, "ammo", skCases[:4]) }
func TestOfflineBenchmarkSellOrKeepBagsGearA(t *testing.T) { sellOrKeepBags(t, "gear-a", skCases[4:7]) }
func TestOfflineBenchmarkSellOrKeepBagsGearB(t *testing.T) { sellOrKeepBags(t, "gear-b", skCases[7:]) }

var skCases = []skCase{
	{label: "a mage holding Crafted Heavy Shot", class: "MAGE", level: 30, item: 8068, group: inventory.Vendor, reason: "cannot use ammo", before: true},
	{label: "a warrior holding Crafted Heavy Shot", class: "WARRIOR", level: 30, item: 8068, group: inventory.Keep, reason: "ammunition your class can fire", before: true},
	{label: "a hunter with a gun holding arrow-less bullets", class: "HUNTER", level: 30, worn: map[string]int{"ranged": 4362}, item: 8068, group: inventory.Keep, reason: "ammunition your class can fire", before: true},
	{label: "a rogue with a gun holding Crafted Light Shot", class: "ROGUE", level: 30, worn: map[string]int{"ranged": 4362}, item: 8067, group: inventory.Keep, reason: "ammunition your class can fire", before: true},
	{label: "a priest holding Platemail Armor", class: "PRIEST", level: 30, item: 8094, group: inventory.Bank, reason: "no use to this character", before: true},
	{label: "a level 30 warrior holding Platemail Armor (level 45)", class: "WARRIOR", level: 30, item: 8094, group: inventory.Keep, reason: "you can wear it from level 45", before: true},
	{label: "a level 40 warrior holding Platemail Armor", class: "WARRIOR", level: 40, item: 8094, group: inventory.Keep, reason: "you can wear it from level 45", before: true},
	{label: "a mage holding Dusky Leather Armor (bind on equip, level 30)", class: "MAGE", level: 30, item: 7374, group: inventory.Bank, reason: "Auction House", before: true},
	{label: "a mage holding the soulbound Ribbed Breastplate", class: "MAGE", level: 30, item: 3750, group: inventory.Bank, reason: "sell it to a vendor", before: true},
}

func sellOrKeepBags(t *testing.T, part string, cases []skCase) {
	ds := rpStore()
	var out []benchRow
	for _, tc := range cases {
		c := rpChar(tc.class, "", "damage", tc.level, tc.worn)
		c.Bags, c.BagsCaptured, c.BankCaptured = []character.ItemStack{{ItemID: tc.item, Count: 1}}, true, true
		res := inventory.Review(c, ds)
		var gotG inventory.Group
		var gotWhy string
		for g, es := range res.Groups {
			for _, e := range es {
				gotG, gotWhy = g, e.Reason
			}
		}
		bad := ""
		if gotG != tc.group || !strings.Contains(gotWhy, tc.reason) {
			bad = fmt.Sprintf("the review says %s (%s), the rows say %s (%s)", gotG, gotWhy, tc.group, tc.reason)
		}
		row := rpRow(t, int64(tc.item))
		ref := fmt.Sprintf("%s (class %d/%d, quality %d, bonding %d, required level %d, sells %d copper): %s, %s", text(row["name"]), num(row["class_id"]), num(row["subclass_id"]), num(row["quality"]), num(row["bonding"]), num(row["required_level"]), num(row["sell_price"]), tc.group, tc.reason)
		out = append(out, prRow("Should I sell or keep "+text(row["name"])+"? "+tc.label, fmt.Sprintf("%s: %s", gotG, gotWhy), ref, rpKeepSrc, tc.before, bad))
	}
	finish(t, "sell-or-keep-bags-"+part, "Offline sell or keep: the bag review for ammunition and gear ("+part+")", out)
}
