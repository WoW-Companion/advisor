package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/stats"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The game data holds what an item carries: the amount of each stat on its row (Spell Power, bonus healing and damage, Attack Power, mana per five seconds, Haste Rating, Strength and the rest) and, for a weapon,
// a damage range and a swing speed. It holds nothing of how the game uses them: no spell coefficient, no regeneration rule, no attack power per point of Strength or Agility, no haste conversion and no
// ability damage (class_spells names a spell, its rank and the level it is learned at, and nothing else). A question about one of those gets the line that says so and, for an item the question links
// by [name], the item's own figures from its row. The model may read a guide page for the rest (see GuideLookup).

var (
	// statPowerAsk is a question about spell power, bonus healing or bonus damage: what it does for a spell, how much a class needs, how a spell scales with it.
	statPowerAsk = regexp.MustCompile(`(?i)\b(?:spell ?power|spell damage|bonus (?:healing|damage)|healing (?:power|done|bonus|gear)|coefficients?)\b|\+ ?(?:healing|heals?|damage|dmg|spell damage)\b`)

	// statSpiritNot are the names that hold the word spirit and are no stat: a buff, a talent, a healer NPC, a consumable.
	statSpiritNot = regexp.MustCompile(`(?i)\b(?:spirit healers?|spirit guides?|spirit of \w+|divine spirit|prayer of spirit|spirit tap|ancestral spirits?|spirit link|spirit wolves|spirit wolf|spirit realm|release spirit|spirit (?:totem|beast|mount))\b`)

	// statRegenAsk is a question about mana regeneration: the five-second rule, mana per five seconds, how fast Spirit gives mana back, whether Spirit or mana per five seconds is worth stacking.
	statRegenAsk = regexp.MustCompile(`(?i)\b(?:five|5)[- ]?(?:seconds?|secs?|s)[- ]rule\b|\bfsr\b|\bmp5\b|\bmana (?:per|every) (?:5|five) (?:seconds?|secs?|s)\b|\bmana (?:regen\w*|tick\w*|recover\w*)\b|` +
		`\b(?:regen\w*|recover\w*|restor\w*|gain\w*|get|gets)\b[^.?!]{0,25}\bmana\b[^.?!]{0,40}\b(?:spirit|per tick|in combat|out of combat|while casting|casting|drinking|sitting|resting|per second|a second)\b|` +
		`\bspirit\b[^.?!]{0,40}\b(?:mana|regen\w*|ticks?)\b|\bmana\b[^.?!]{0,40}\b(?:from|per|by|off) spirit\b|\b(?:stack\w*|need|worth|useful|good|better|best|enough|prioriti[sz]\w*|gem|enchant)\b[^.?!]{0,25}\b(?:spirit|mp5)\b|` +
		`\b(?:spirit|mp5)\b[^.?!]{0,25}\b(?:worth|better|useful|good|enough|or|vs\.?|versus|over|matters?)\b`)

	// statAPWord is attack power named, by its words or as AP beside Strength or Agility.
	statAPWord = regexp.MustCompile(`(?i)\b(?:attack power|ranged attack power|rap)\b|\b(?:strength|agility|str|agi)\b[^.?!]{0,40}\bap\b|\bap\b[^.?!]{0,40}\b(?:strength|agility|str|agi)\b`)
	// statAPRatio is a per-point question about attack power: what a point of Strength or Agility gives, a form's or a class's share.
	statAPRatio = regexp.MustCompile(`(?i)\b(?:per|each|every|one|1|a|from|point|points|convert\w*|worth|scal\w+|ratio|gives?|give|get|gets|equal|forms?|cat|bear|feral)\b[^.?!]{0,40}\b(?:strength|agility|str|agi|ap|attack power)\b|\b(?:strength|agility|str|agi)\b[^.?!]{0,40}\b(?:give|gives|get|gets|worth|convert\w*|into|ap|attack power)\b`)

	// statHasteAsk is a question about haste or attack speed: the stat, a rating's worth, what speeds an attack or a cast.
	statHasteAsk = regexp.MustCompile(`(?i)\b(?:haste|hasted|attack speed|swing (?:speed|timer|rate)|(?:cast|casting) speed|spell haste|attack speeds?)\b|\bhow fast\b[^.?!]{0,30}\b(?:attack|swing|cast)\w*\b|\b(?:attack|swing|cast)\w*\b[^.?!]{0,15}\bfaster\b`)

	// statWeaponDPS is damage per second asked of a weapon: the word DPS needs a weapon beside it, since DPS is also a class role.
	statWeaponDPS  = regexp.MustCompile(`(?i)\b(?:dps|damage per second|dmg per sec\w*)\b`)
	statWeaponKind = regexp.MustCompile(`(?i)\b(?:weapons?|daggers?|swords?|axes?|maces?|staves|staff|polearms?|bows?|guns?|crossbows?|wands?|fist weapons?|main[- ]?hands?|off[- ]?hands?|two[- ]?handers?|one[- ]?handers?|2h|1h|thrown)\b`)
	// statWeaponAsk is a question about a weapon's damage or speed in general: what DPS is, whether a slow or fast weapon suits a class, what weapon speed does.
	statWeaponAsk = regexp.MustCompile(`(?i)\bweapon (?:damage|dmg|speed|speeds|dps|swing|delay|timer|range)\b|\b(?:slow|fast|slower|faster|slowest|fastest|high|low)[- ](?:speed )?(?:weapons?|main[- ]?hands?|off[- ]?hands?|daggers?|swords?|axes?|maces?|staves|staff|polearms?)\b|` +
		`\b(?:weapons?|daggers?|swords?|axes?|maces?|staves|staff|polearms?|wands?)\b[^.?!]{0,25}\b(?:speed|swing|damage per second)\b|\bswing (?:speed|timer)\b|\bnormali[sz]\w*\b|\b(?:speed|swing)\b[^.?!]{0,20}\b(?:weapons?|daggers?|swords?|axes?|maces?|main[- ]?hands?|off[- ]?hands?)\b`)

	// statWeaponKindAsk is a question about the speed or damage per hit of a kind of weapon: which kinds are slow or fast, whether two-handers swing slower than one-handers, whether a dagger hits lightly. It is read with
	// the linked items cut out, so an item named for a kind (a Bent Staff) is no kind asked about.
	statWeaponKindAsk = regexp.MustCompile(`(?i)\bweapon (?:types?|kinds?|classes)\b[^.?!]{0,40}\b(?:slow\w*|fast\w*|speeds?|swing\w*|damage|dmg)\b|` +
		`\b(?:two[- ]?handers?|one[- ]?handers?|2h|1h|daggers?|staves|staff|swords?|axes?|maces?|polearms?|fist weapons?|bows?|guns?|crossbows?|wands?)\b[^.?!]{0,40}\b(?:slower|faster|slowest|fastest|swings?|swing speeds?|speeds?|per hit|per swing|hit harder|hits harder|lowest damage|highest damage)\b|` +
		`\b(?:slower|faster|slowest|fastest)\b[^.?!]{0,30}\b(?:two[- ]?handers?|one[- ]?handers?|2h|1h|daggers?|staves|staff|swords?|axes?|maces?|polearms?|fist weapons?)\b`)

	// statItemWeaponAsk is a question about a linked item's damage or speed.
	statItemWeaponAsk = regexp.MustCompile(`(?i)\b(?:dps|damage|dmg|speed|swing\w*|hits?|slow|slower|slowest|fast|faster|fastest|delay|how hard|min|max|range)\b`)
	statStatsWord     = regexp.MustCompile(`(?i)\bstats?\b`)
	// statItemStatAsk is a question about a linked item's stats.
	statItemStatAsk = regexp.MustCompile(`(?i)\b(?:stats?|stat line|gives?|give|has|have|carry|carries|provides?|grants?|bonus|adds?|how much|how many|amount)\b`)
)

const (
	statPowerFact = "Spell power and healing: the game data holds the Spell Power, bonus healing (Spell Healing Done) and bonus damage (Spell Damage Done) an item carries, as amounts on the item rows, and nothing about how a spell uses them: " +
		"no coefficient or share of it a spell gets, no damage or healing for any spell or rank, no cast time, no rule for a damage or healing over time or an area spell, and no amount a class or role needs " + effectNone + ". " +
		"Say so; give no coefficient, scaling figure or spell power target from memory, and let the model read a guide page."

	statRegenFact = "Mana regeneration: the game data holds the Spirit, Intellect and mana per five seconds (Mana Regeneration) an item carries, as amounts on the item rows, and no regeneration rule: " +
		"no mana per second from Spirit at a level, no five-second rule (whether and for how long casting stops Spirit regenerating mana), no difference in or out of combat, no effect of a potion, a drink, Innervate or Evocation, and no mana a class needs " + effectNone + ". " +
		"Say so; give no regeneration figure, tick size or timing from memory, and let the model read a guide page."

	statAPFact = "Attack power: the game data holds the Attack Power and Ranged Attack Power an item carries, and the Strength and Agility on it, as amounts on the item rows, and no conversion: " +
		"no attack power from a point of Strength or Agility for any class, form (cat, bear) or ranged weapon, no bonus from a talent or buff, no damage a point of attack power adds, and no weapon speed rule for it. " +
		"Say so; give no attack power per point or damage per attack power from memory, and let the model read a guide page."

	statHasteFact = "Haste and attack speed: the game data holds a weapon's own speed (speed_ms on its item row) and a Haste Rating (with the melee, ranged and spell kinds) only where an item carries one, and no rule for what haste does: " +
		"no conversion of a rating to a percentage, no buff, talent, potion or proc that speeds attacks or casts " + effectNone + ", no effect on the global cooldown, a cast time or the energy and rage a class gains. " +
		"Say so; give no haste or attack speed percentage or conversion from memory, and let the model read a guide page."

	statWeaponFact = "Weapon damage and speed: the item rows of weapons hold a damage range (dmg_min, dmg_max) and a speed (speed_ms), which the dataset computes from the item level tables rather than reading off the tooltip; " +
		"damage per second is the average of the range over the speed in seconds. The data holds no ability damage, no normalised weapon speed, no rule for which weapon speed suits a class or ability and no attack power or enchant bonus to a weapon's damage. " +
		"Say so; give no weapon speed advice or ability figure from memory, and let the model read a guide page."

	statItemHead = "Item stats and weapon damage (from the item rows, whose stat amounts and weapon damage the dataset computes from the item level tables, so a tooltip may differ; answer from these, not from memory):"
)

// statLabels are the client's item stat names (the dataset's stat_types) of the stats an item row carries.
var statLabels = map[int64]string{
	0: "Mana", 1: "Health", 3: "Agility", 4: "Strength", 5: "Intellect", 6: "Spirit", 7: "Stamina",
	12: "Defense Rating", 13: "Dodge Rating", 14: "Parry Rating", 15: "Block Rating",
	28: "Melee Haste Rating", 29: "Ranged Haste Rating", 30: "Spell Haste Rating",
	31: "Hit Rating", 32: "Crit Rating", 35: "Resilience Rating", 36: "Haste Rating", 37: "Expertise Rating",
	38: "Attack Power", 39: "Ranged Attack Power", 41: "Bonus Healing (Spell Healing Done)", 42: "Bonus Damage (Spell Damage Done)",
	43: "Mana Regeneration (mana per 5 seconds)", 44: "Armor Penetration Rating", 45: "Spell Power", 46: "Health Regeneration", 47: "Spell Penetration", 48: "Block Value", 50: "Extra Armor",
	51: "Fire Resistance", 52: "Frost Resistance", 53: "Holy Resistance", 54: "Shadow Resistance", 55: "Nature Resistance", 56: "Arcane Resistance",
}

// statRuleWord is a word of a question about how a stat or a weapon works, not about the figure on an item's row: a linked item asked only what it carries gets its own figures and none of the rules below.
var statRuleWord = regexp.MustCompile(`(?i)\b(?:scal\w+|coefficients?|works?|affect\w*|worth|needs?|needed|enough|better|best|stack\w*|benefit\w*|matters?|rules?|formulas?|suit\w*|too (?:slow|fast)|good for|bad for|how does|how do|why)\b`)

// statTopics are the stat topics a question asks: the lines they get and whether each has a line of its own.
type statTopics struct{ power, regen, ap, haste, weapon bool }

// statAsked is the topics the question asks, and whether it links an item whose own row answers it (so the general lines, which say what the data lacks of the rules, are left out).
func statAsked(text string) (t statTopics, itemOnly bool) {
	text = currentText(text)
	t.power = statPowerAsk.MatchString(text)
	t.regen = statRegenAsk.MatchString(statSpiritNot.ReplaceAllString(text, " "))
	linked := len(itemInBrackets.FindAllString(text, 1)) > 0
	bare := itemInBrackets.ReplaceAllString(text, " ")
	t.ap = statAPWord.MatchString(text) && !consumableWord.MatchString(text) && (!linked || statAPRatio.MatchString(bare))
	t.haste = statHasteAsk.MatchString(text)
	t.weapon = statWeaponAsk.MatchString(text) || statWeaponDPS.MatchString(text) && statWeaponKind.MatchString(text) || statWeaponKindAsk.MatchString(bare)
	return t, linked && !statRuleWord.MatchString(bare) && !statAPRatio.MatchString(bare)
}

func (t statTopics) any() bool { return t.power || t.regen || t.ap || t.haste || t.weapon }

// statGuideAsk is true for a question the spell power, regeneration, attack power, haste and weapon damage lines answer: a guide page may be read for what the data lacks. A linked item's own figures
// are on its row, so a question that asks only those reads no page.
func statGuideAsk(text string) bool {
	t, itemOnly := statAsked(text)
	return t.any() && !itemOnly
}

// StatFacts is the facts for a question about spell power, healing power, mana regeneration, attack power, haste or weapon damage and speed: what the data holds and lacks of each, and the figures on the row
// of each item the question links by [name]. "" for any other question.
func StatFacts(ds store.DataStore, text string) string {
	t, itemOnly := statAsked(text)
	text = currentText(text)
	var out []string
	for _, l := range []struct {
		asked bool
		fact  string
	}{{t.power, statPowerFact}, {t.regen, statRegenFact}, {t.ap, statAPFact}, {t.haste, statHasteFact}, {t.weapon, statWeaponFact}} {
		if l.asked && !itemOnly {
			out = append(out, l.fact)
		}
	}
	if ds != nil {
		if lines := statItemLines(ds, text, t); len(lines) > 0 {
			out = append(out, statItemHead+"\n"+strings.Join(lines, "\n"))
		}
	}
	return strings.Join(out, "\n")
}

// statItemLines are the lines of the items the question links by [name]: the damage and speed of a weapon when asked, the stats an item carries when a stat is asked.
func statItemLines(ds store.DataStore, text string, t statTopics) []string {
	weapon := statItemWeaponAsk.MatchString(itemInBrackets.ReplaceAllString(text, " ")) && !t.power && !t.regen && !t.ap || t.weapon
	bare := itemInBrackets.ReplaceAllString(text, " ")
	itemStats := t.power || t.regen || t.ap || statAPWord.MatchString(bare) || statStatsWord.MatchString(bare) || t.haste && !weapon || !weapon && statItemStatAsk.MatchString(bare)
	if !weapon && !itemStats {
		return nil
	}
	var lines []string
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		name := strings.TrimSpace(m[1])
		hits, _, err := names.Find(ds, names.Items, name, 1)
		var row store.Row
		if err == nil && len(hits) == 1 && strings.EqualFold(hits[0].Name, name) {
			row, _ = ds.Get("items", hits[0].ID)
		}
		if row == nil {
			lines = append(lines, "- "+name+": the dataset has no row for this item, so its stats, damage and speed are not known")
			continue
		}
		if weapon {
			lines = append(lines, "- "+name+": "+statWeaponLine(row))
		}
		if itemStats {
			lines = append(lines, "- "+name+": "+statStatLine(row))
		}
	}
	return lines
}

// statWeaponLine is a weapon's damage range, speed and damage per second from its row.
func statWeaponLine(row store.Row) string {
	lo, hi, ms := i64(row["dmg_min"]), i64(row["dmg_max"]), i64(row["speed_ms"])
	if row["dmg_min"] == nil || row["dmg_max"] == nil || ms <= 0 {
		return "the row holds no damage range or speed (it is not a weapon, or the data lacks them), so it has no damage per second"
	}
	secs := float64(ms) / 1000
	avg := float64(lo+hi) / 2
	return fmt.Sprintf("damage %d to %d, speed %.2f seconds, %.1f damage per second (average %.1f over %.2f seconds)", lo, hi, secs, avg/secs, avg, secs)
}

// statStatLine is the stats an item row carries, in the row's order, with the amount of each where the data has it.
func statStatLine(row store.Row) string {
	types, _ := row["stat_types"].([]any)
	status := str(row["stats_status"])
	if len(types) == 0 {
		if status == "unknown" {
			return "the data lists no stats for this item (stats not known: it may carry stats the data does not list)"
		}
		return "the item row lists no stats"
	}
	amounts := stats.ItemStats(row)
	var parts []string
	done := map[int64]bool{}
	for _, v := range types {
		id := i64(v)
		if done[id] {
			continue // the amounts of a repeated type are already summed
		}
		done[id] = true
		label := statLabels[id]
		if label == "" {
			label = fmt.Sprintf("stat %d", id)
		}
		if n, ok := amounts[id]; ok {
			parts = append(parts, fmt.Sprintf("+%d %s", n, label))
		} else {
			parts = append(parts, label+" (amount not in the data)")
		}
	}
	return strings.Join(parts, ", ")
}
