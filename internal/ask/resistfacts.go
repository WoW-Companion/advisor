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

// resistSchools are the item stat types of the five resistances a fight asks for, by the school's name (stat types 51 fire, 52 frost, 54 shadow, 55 nature, 56 arcane; 53 is holy).
var resistSchools = []struct {
	word string
	stat int64
}{{"fire", 51}, {"frost", 52}, {"nature", 55}, {"shadow", 54}, {"arcane", 56}}

// resistGearAsk is a question about gear for a resistance: "fire resistance gear for Molten Core", "what nature resist do I need", "is there arcane resistance gear". A talent, spell or
// racial that only names a resistance (Frost Resistance Totem, Shadow Resistance Aura) is no gear question: a totem or aura word keeps it out.
var resistGearAsk = regexp.MustCompile(`(?i)\b(?:fire|frost|nature|shadow|arcane)\s+(?:resist(?:ance)?s?|res)\b|\bresist(?:ance)?s?\b.{0,40}\b(?:gear|items?|armou?r|pieces?|sets?|cloaks?|rings?|helms?|boots|gloves|legs|chest|belts?|bracers?|trinkets?|neck\w*)\b|\b(?:gear|items?|armou?r|pieces?|sets?|cloaks?)\b.{0,40}\bresist(?:ance)?s?\b`)

// resistSpellWord names a resistance that is a spell, aura or totem the class casts, not a piece of gear.
var resistSpellWord = regexp.MustCompile(`(?i)\b(?:totems?|auras?|protection|ward|spell|cast|casts|buff|buffs|potions?|elixirs?|flasks?|enchants?|enchanting|talents?|racial|racials|races?)\b`)

// resistNeedAsk is a question about how much of a resistance, or which resistance, a fight or raid asks for: "what resistances do I need for Naxxramas", "do I need resistance for Blackwing Lair", "should I stack
// shadow resistance for Nefarian". It names no gear.
var resistNeedAsk = regexp.MustCompile(`(?i)\bresist(?:ance)?s?\b.{0,40}\b(?:need\w*|requir\w*|enough|target|worth|useful|matters?|important|necessary|stack\w*|for (?:the |a )?(?:fight|boss|raid|encounter)|for (?:` + resistFightWord + `))\b|` +
	`\b(?:need\w*|requir\w*|enough|stack\w*|worth|how much|how many)\b.{0,40}\bresist(?:ance)?s?\b`)

// resistFightWord names a raid or boss a resistance is asked for.
const resistFightWord = `molten core|mc|onyxia|ony|blackwing lair|bwl|zul'?gurub|zg|ruins of ahn'?qiraj|aq ?20|ahn'?qiraj|aq ?40|temple of ahn'?qiraj|naxxramas|naxx|ragnaros|rag|majordomo|magmadar|garr|geddon|baron|sulfuron|golemagg|nefarian|chromaggus|vaelastrasz|razorgore|broodlord|firemaw|ebonroc|flamegor|hakkar|huhuran|viscidus|sapphiron|kel'?thuzad|loatheb|thaddius|four horsemen|ossirian|ouro|c'?thun|jin'?do|mandokir|thekal|arlokk|venoxis|mar'?li|hazza'?rah`

// resistRaceWord names a race: a question that names one and no gear asks for a racial resistance.
var resistRaceWord = regexp.MustCompile(`(?i)\b` + raceNames + `\b`)

// resistGearWord is a word that names a piece of gear: a need question that names one wants the pieces listed.
var resistGearWord = regexp.MustCompile(`(?i)\b(?:gear|items?|armou?r|pieces?|sets?|cloaks?|rings?|helms?|helmets?|boots|gloves|legs|leggings|chest|belts?|bracers?|trinkets?|neck\w*|shoulders?|shields?|wear\w*|equip\w*)\b`)

// resistSlotWords name the inventory slot a gear question asks for ("fire resistance cloak").
var resistSlotWords = []struct {
	re   *regexp.Regexp
	slot string
}{
	{regexp.MustCompile(`(?i)\b(?:cloaks?|capes?|back)\b`), "back"}, {regexp.MustCompile(`(?i)\b(?:helms?|helmets?|head|hats?)\b`), "head"},
	{regexp.MustCompile(`(?i)\b(?:rings?|finger)\b`), "ring"}, {regexp.MustCompile(`(?i)\btrinkets?\b`), "trinket"},
	{regexp.MustCompile(`(?i)\b(?:belts?|waist)\b`), "waist"}, {regexp.MustCompile(`(?i)\b(?:boots|feet|shoes)\b`), "feet"},
	{regexp.MustCompile(`(?i)\b(?:gloves|gauntlets|hands)\b`), "hands"}, {regexp.MustCompile(`(?i)\b(?:bracers?|wrists?)\b`), "wrist"},
	{regexp.MustCompile(`(?i)\b(?:legs|leggings|pants)\b`), "legs"}, {regexp.MustCompile(`(?i)\b(?:chest|breastplate|tunic|robe)\b`), "chest"},
	{regexp.MustCompile(`(?i)\b(?:shoulders?|spaulders?|pauldrons?)\b`), "shoulder"}, {regexp.MustCompile(`(?i)\b(?:necks?|necklaces?|amulets?|pendants?)\b`), "neck"},
	{regexp.MustCompile(`(?i)\bshields?\b`), "shield"},
}

// resistSlotAsked is the one slot a gear question names, "" when it names none or several.
func resistSlotAsked(text string) string {
	got := ""
	for _, w := range resistSlotWords {
		if w.re.MatchString(text) {
			if got != "" {
				return ""
			}
			got = w.slot
		}
	}
	return got
}

// ResistanceGearAsked is true for a question about gear for a resistance, or how much of one a fight asks for, so the model may read a guide page for what the data does not hold (which fight needs which resistance).
func ResistanceGearAsked(text string) bool {
	if resistSpellWord.MatchString(text) || resistRaceWord.MatchString(text) && !resistGearWord.MatchString(text) {
		return false // a racial's resistance (Night Elves' nature resistance) is the racial line's, no piece of gear
	}
	return resistGearAsk.MatchString(text) || resistNeedAsk.MatchString(text) && !resistNot.MatchString(text)
}

// maxResistRows caps the pieces listed for one school.
const maxResistRows = 6

// resistSlots names the inventory types an item with a resistance sits in.
var resistSlots = map[int64]string{1: "head", 2: "neck", 3: "shoulder", 5: "chest", 6: "waist", 7: "legs", 8: "feet", 9: "wrist", 10: "hands", 11: "ring", 12: "trinket", 16: "back", 20: "chest", 14: "shield", 23: "off hand"}

// resistArmor names the armor subclass of an item.
var resistArmor = map[int64]string{0: "no armor type", 1: "cloth", 2: "leather", 3: "mail", 4: "plate", 6: "shield"}

type resistRow struct {
	name   string
	slot   string
	armor  string
	level  int64
	amount int64
	bind   int64
}

// ResistanceGearFacts is the armor the dataset lists with a resistance (an item's stat types 51 to 56 and the amount), for a question about resistance gear: for the school the question
// names, or each of the five when it names none, the pieces with the most of it at or below the character's level (or the level the question names) that the character's class may
// wear by the item's class limit. The dataset holds no resistance a boss or raid asks for and no cap, so the line says so. "" for any other question or without a dataset.
func ResistanceGearFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil || !ResistanceGearAsked(text) {
		return ""
	}
	level := 60
	if m := ammoLevelAt.FindStringSubmatch(text); m != nil {
		level, _ = strconv.Atoi(m[1] + m[2])
	} else if c.Level != nil && *c.Level > 0 {
		level = *c.Level
	}
	t := strings.ToLower(text)
	var want []int
	for i, s := range resistSchools {
		if regexp.MustCompile(`\b` + s.word + `\b`).MatchString(t) {
			want = append(want, i)
		}
	}
	perSchool := maxResistRows
	if len(want) == 0 {
		for i := range resistSchools {
			want = append(want, i)
		}
		perSchool = 3
	}
	needOnly := resistNeedAsk.MatchString(text) && !resistGearWord.MatchString(text)
	slotAsked := resistSlotAsked(text)
	rows, err := ds.Filter("items", store.Range{Column: "class_id", Min: int64(4), Max: int64(4)}, store.Range{Column: "quality", Min: int64(2), Max: int64(5)}, store.Range{Column: "required_level", Min: int64(0), Max: int64(level)})
	if err != nil || len(rows) == 0 {
		return ""
	}
	classBit := int64(0)
	if id, ok := resistClassIDs[strings.ToUpper(c.Class)]; ok {
		classBit = 1 << (id - 1)
	}
	by := map[int64][]resistRow{}
	for _, r := range rows {
		if mask, _ := r["allowable_class_mask"].(int64); classBit != 0 && mask > 0 && mask&classBit == 0 {
			continue
		}
		slot := resistSlots[num(r["slot"])]
		if slot == "" || slotAsked != "" && slot != slotAsked {
			continue
		}
		types, _ := r["stat_types"].([]any)
		flat, _ := r["stats"].([]any)
		n := len(types)
		if n == 0 || len(flat) != 2*n {
			continue
		}
		name, _ := r["name"].(string)
		for i := 0; i < n; i++ {
			typ, _ := flat[i].(int64)
			amt, _ := flat[n+i].(int64)
			if typ < 51 || typ > 56 || amt <= 0 {
				continue
			}
			by[typ] = append(by[typ], resistRow{name, slot, resistArmor[num(r["subclass_id"])], num(r["required_level"]), amt, num(r["bonding"])})
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Resistance gear (items class 4; stat types 51 fire, 52 frost, 54 shadow, 55 nature, 56 arcane, each with an amount): the game data holds no resistance a boss or raid asks for, no resistance cap or per-fight target and no set marked as a resistance set. Say so; name no figure, fight or piece from memory beyond the pieces here, a guide page that was read and the game's own rule that follows. %s", resistRuleSentence)
	if needOnly {
		b.WriteString(" The question names no gear, so no piece is listed: the figure a fight asks for is in a guide page, and the gear that gives it is asked for by its slot or school.")
		return b.String()
	}
	fmt.Fprintf(&b, " The armor%s with the most of the resistance at or below level %d%s:", map[bool]string{true: " for the " + slotAsked + " slot", false: ""}[slotAsked != ""], level, map[bool]string{true: " that the character's class may wear (its class limit)", false: ""}[classBit != 0])
	for _, i := range want {
		s := resistSchools[i]
		l := by[s.stat]
		sort.SliceStable(l, func(a, z int) bool {
			if l[a].amount != l[z].amount {
				return l[a].amount > l[z].amount
			}
			if l[a].level != l[z].level {
				return l[a].level > l[z].level
			}
			return l[a].name < l[z].name
		})
		if len(l) == 0 {
			fmt.Fprintf(&b, " %s resistance: no piece in the data at or below that level.", titleWord(s.word))
			continue
		}
		var parts []string
		for j, r := range l {
			if j == perSchool {
				break
			}
			bind := ""
			switch r.bind {
			case 1:
				bind = ", bind on pickup"
			case 2:
				bind = ", bind on equip"
			}
			parts = append(parts, fmt.Sprintf("%s (%s, %s, +%d, needs level %d%s)", r.name, r.slot, r.armor, r.amount, r.level, bind))
		}
		fmt.Fprintf(&b, " %s resistance: %s.", titleWord(s.word), strings.Join(parts, "; "))
	}
	return b.String()
}

// resistClassIDs are the class ids of the items' class limit mask.
var resistClassIDs = map[string]int64{"WARRIOR": 1, "PALADIN": 2, "HUNTER": 3, "ROGUE": 4, "PRIEST": 5, "SHAMAN": 7, "MAGE": 8, "WARLOCK": 9, "DRUID": 11}

// resistRuleSentence is the game's own rule for what a resistance does and where it stops helping: the same in the gear line and the rule line.
const resistRuleSentence = "The game's own rule: a resistance lowers only damage of its own school (Fire, Frost, Nature, Shadow or Arcane; armor is what lowers Physical damage), as an average with a 75% ceiling, so one hit may be resisted in full, in part or not at all; " +
	"it takes five resistance per level of the attacker to reach that ceiling (315 against a level 63 boss), and more adds nothing."
