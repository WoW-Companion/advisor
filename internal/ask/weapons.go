package ask

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/store"
)

// NoWeaponFacts stands in for the weapon-skill facts when the dataset has no weapon-skill tables.
const NoWeaponFacts = "Weapon skills: this game data has no weapon-skill facts. For any question about which weapons the class can use or where to train a weapon skill, say you don't have those facts and the player should update the game data. Never answer it from memory: WoW Forever differs from Classic."

// weaponWords make a question one about weapon skills, the weapons a class can use, or where to train.
var weaponWords = regexp.MustCompile(`(?i)\b(weapons?|wield|dual wield|staffs?|staves|axes?|swords?|maces?|daggers?|polearms?|spears?|bows?|guns?|crossbows?|wands?|fist|thrown|throwing|ranged (?:slot|weapons?)|weapon masters?|weapon skills?|unarmed|(?:one|two|1|2)[- ]?(?:hand(?:er|ers|ed)?|h))\b`)

// dualWieldWords make a weapon question one about dual wielding.
var dualWieldWords = regexp.MustCompile(`(?i)\bdual[- ]?wield|\btwin[- ]?blades?\b|\b(?:two|2|both|second) (?:weapons?|swords?|daggers?|axes|maces|fist weapons?|one[- ]?handers?|1h)\b|\b(?:weapons?|swords?|daggers?|axes?|maces?) in (?:each|both|either) hands?\b|\bin (?:each|both) hands?\b|\bwield(?:ing|s)? (?:two|2)\b`)

// namesOtherClassOnly is true for a question about a class other than the character's, or about every class: the character's own dual wield line would read as the answer, so those classes' lines (ProficiencyFacts) answer it.
func namesOtherClassOnly(c character.Character, text string) bool {
	classes := classesNamed(text)
	if len(classes) == 0 {
		return allClassesAsk.MatchString(text)
	}
	return !slices.Contains(classes, strings.ToLower(c.Class))
}

// offHandAsk is a question about whether a class may hold something in its off hand, or when it can: "can my rogue use an off hand",
// "when do I get an offhand". Which off-hand item is best is a gear question, not this one.
var offHandAsk = regexp.MustCompile(`(?i)\b(?:can|could|may|able|allowed|when|what level|how do|where)\b.{0,50}\boff[- ]?hands?\b|\boff[- ]?hands?\b.{0,40}\b(?:allowed|able|unlock\w*|learn\w*|at what level|from what level)\b`)

// weaponUseWords make a question that also names an enchant one about weapon skills after all.
var weaponUseWords = regexp.MustCompile(`(?i)\b(?:wield\w*|dual|weapon (?:skills?|masters?)|train\w*|learn\w*|proficien\w*|can (?:a|an|my|the|i|we)\b.{0,40}\buse)\b`)

// enchantFormulaName is an Enchanting formula named in full ("Enchant Weapon - Crusader", "Enchant 2H Weapon - Impact"): the word Weapon in it names a slot, no weapon skill.
var enchantFormulaName = regexp.MustCompile(`(?i)\benchant\s+(?:2h\s+|two[- ]?hand(?:ed)?\s+)?[a-z]+\s+-\s+[a-z]`)

// weaponBuffItem is a sharpening stone, a weightstone, a wizard or mana oil or a poison: a temporary weapon buff, named beside the weapon it goes on.
var weaponBuffItem = regexp.MustCompile(`(?i)\b(?:sharpening ?stones?|weight ?stones?|(?:wizard|mana|shadow|frost|blessed|brilliant|lesser|minor|holy) oils?|(?:instant|deadly|crippling|wound|mind[- ]numbing|numbing|atrophic) poisons?|poisons?)\b`)

// weaponSkillWords are the words that make a question about a formula, a stone or a poison one about weapon skills after all.
var weaponSkillWords = regexp.MustCompile(`(?i)\b(?:wield\w*|dual|weapon (?:skills?|masters?|trainers?)|train\w*|proficien\w*)\b`)

// WeaponQuestion reports whether a question is about which weapons a class can use or where to train a
// weapon skill.
func WeaponQuestion(text string) bool {
	if enchantGemAsk(text) && !weaponUseWords.MatchString(text) {
		return false // "which enchant for my weapon" names a weapon and asks about no weapon skill
	}
	if (enchantFormulaName.MatchString(text) || weaponBuffItem.MatchString(text)) && !weaponSkillWords.MatchString(text) {
		return false // "where do I learn Enchant Weapon - Crusader", "can a rogue use a sharpening stone on a dagger" and "does Instant Poison work on daggers" ask about a formula, a stone or a poison, no weapon skill
	}
	return weaponWords.MatchString(text) || offHandAsk.MatchString(text)
}

// weaponRule is added to the prompt of a weapon question: the facts are the only source.
const weaponRule = " Weapon and armour rules come from the weapon-skill facts above, never from your general knowledge: WoW Forever differs from Classic " +
	"(for example priests can use Staves but must buy the skill from a Weapon Master, rogues learn One-Handed Axes, druids Polearms). " +
	"Answer which weapons the class can use, whether the character has the skill, and where to train it only from those facts, naming the masters and cost they list. " +
	"If the facts say there are none, say plainly that you don't have weapon-skill facts (this overrides the wording rule about what is missing). "

// WeaponFacts is the weapon-skill section of the facts: the character's captured weapon skills, the
// class's learnable skills, and for each learnable skill the character lacks the masters of their
// faction with cost and level. Masters are listed only for a weapon question, to spare the budget.
func WeaponFacts(c character.Character, ds store.DataStore, text string) string {
	f := gear.LoadWeaponSkills(c, ds)
	if ds == nil || !f.Have {
		if ds == nil || !WeaponQuestion(text) {
			return ""
		}
		return NoWeaponFacts
	}
	var have []string
	for _, s := range c.Skills {
		if strings.EqualFold(s.Group, "Weapon Skills") {
			t := s.Name
			if s.Rank != nil && s.Max != nil {
				t += fmt.Sprintf(" %d/%d", *s.Rank, *s.Max)
			}
			have = append(have, t)
		}
	}
	var learn []string
	for id := range f.Learnable {
		learn = append(learn, f.Names[id])
	}
	sort.Strings(learn)
	var b strings.Builder
	b.WriteString("Weapon skills (from the game data for WoW Forever; use these, never your memory of Classic):\n")
	switch {
	case !c.SkillsCaptured:
		b.WriteString("- The character's weapon skills were not captured, so what they have learned is unknown.\n")
	case len(have) == 0:
		b.WriteString("- The character has learned no weapon skills.\n")
	default:
		b.WriteString("- The character has learned: " + strings.Join(have, ", ") + ".\n")
	}
	fmt.Fprintf(&b, "- The class can learn: %s.\n", strings.Join(learn, ", "))
	if WeaponQuestion(text) && weaponStartAsk.MatchString(text) {
		b.WriteString(weaponStartFact(f))
	}
	if (dualWieldWords.MatchString(text) || offHandAsk.MatchString(text)) && !namesOtherClassOnly(c, text) {
		b.WriteString(dualWieldFact(c, ds))
	}
	lacking := f.Lacking(c)
	if len(lacking) == 0 {
		named := namedMasterFacts(f, text, nil)
		if !WeaponQuestion(text) {
			named = "" // a question that names a weapon beside an enchant, a stone or a poison asks for no Weapon Master
		}
		if named == "" && WeaponQuestion(text) {
			named = allMasterFacts(f, text, !namesOtherClassOnly(c, text))
		} else if masterAsk.MatchString(text) {
			named += masterCityGap(f, questionCity(text))
		}
		return strings.TrimRight(b.String(), "\n") + named
	}
	if !WeaponQuestion(text) {
		var names []string
		for _, id := range lacking {
			names = append(names, f.Names[id])
		}
		b.WriteString("- Learnable but not learned yet: " + strings.Join(names, ", ") + " (the weapon masters are in the facts when the player asks).\n")
		return strings.TrimRight(b.String(), "\n")
	}
	b.WriteString("- Learnable, not learned yet; train at a Weapon Master (never the class trainer):\n")
	for _, id := range lacking {
		ms := f.MastersFor(id)
		if len(ms) == 0 {
			if f.Default[id] {
				fmt.Fprintf(&b, "  - %s: the class starts knowing it and no Weapon Master teaches it (no master in the data), so it is no skill to train: look for it in the skill list\n", f.Names[id])
				continue
			}
			fmt.Fprintf(&b, "  - %s: no master in the data\n", f.Names[id])
			continue
		}
		parts := masterClauses(ms)
		fmt.Fprintf(&b, "  - %s: %s\n", f.Names[id], strings.Join(parts, "; "))
	}
	tail := namedMasterFacts(f, text, lacking)
	if masterAsk.MatchString(text) {
		tail += masterCityGap(f, questionCity(text))
	}
	return strings.TrimRight(b.String(), "\n") + tail
}

// weaponStartAsk is a question about the weapon skills a class has from the start, before any Weapon Master: "which weapon skills does a rogue start with".
var weaponStartAsk = regexp.MustCompile(`(?i)\b(?:start|starts|starting|started|begin|begins|beginning|already (?:know|knows|have|has)|default|from the start|new character|at level 1|first level)\b`)

// weaponStartFact is the line of the weapon skills the dataset marks as known from the start (weapon_skills.default_known), "" when it marks none. The dataset marks a skill known at the start for at
// least one race of the class, and holds no race, so the line says the list is every race's together.
func weaponStartFact(f gear.WeaponSkillFacts) string {
	var names []string
	for id := range f.Default {
		names = append(names, f.Names[id])
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return "- The class starts knowing, for at least one of its races: " + strings.Join(names, ", ") + " (the data marks a skill known at the start without saying which race, so a race may start with fewer; the character's own skills are the capture's, not this list).\n"
}

// masterClauses words the masters of one skill, one clause per city and price, so "Hanashi, Sayoc in Orgrimmar, Valley of Honor" is one clause.
func masterClauses(ms []gear.Taught) []string {
	type key struct {
		where string
		cost  int64
		lvl   int
	}
	var order []key
	names := map[key][]string{}
	for _, t := range ms {
		k := key{t.Master.Where(), t.Cost, t.MinLevel}
		if _, ok := names[k]; !ok {
			order = append(order, k)
		}
		names[k] = append(names[k], t.Master.Name)
	}
	var parts []string
	for _, k := range order {
		s := strings.Join(names[k], " or ") + " in " + k.where + " for " + gear.CostText(k.cost)
		if k.lvl > 1 {
			s += fmt.Sprintf(" (level %d)", k.lvl)
		}
		parts = append(parts, s)
	}
	return parts
}

// skillWords are how a player names each weapon skill, by the dataset's skill name.
var skillWords = map[string]*regexp.Regexp{
	"Bows":              regexp.MustCompile(`(?i)\bbows?\b`),
	"Crossbows":         regexp.MustCompile(`(?i)\bcrossbows?\b`),
	"Guns":              regexp.MustCompile(`(?i)\b(?:guns?|rifles?)\b`),
	"Daggers":           regexp.MustCompile(`(?i)\bdaggers?\b`),
	"Fist Weapons":      regexp.MustCompile(`(?i)\bfist\b`),
	"Polearms":          regexp.MustCompile(`(?i)\bpolearms?\b`),
	"Staves":            regexp.MustCompile(`(?i)\b(?:staff|staffs|staves)\b`),
	"Thrown":            regexp.MustCompile(`(?i)\b(?:thrown|throwing)\b`),
	"Wands":             regexp.MustCompile(`(?i)\bwands?\b`),
	"One-Handed Axes":   regexp.MustCompile(`(?i)\b(?:one|1)[- ]?h(?:and(?:ed)?)?\s+axes?\b`),
	"One-Handed Maces":  regexp.MustCompile(`(?i)\b(?:one|1)[- ]?h(?:and(?:ed)?)?\s+maces?\b`),
	"One-Handed Swords": regexp.MustCompile(`(?i)\b(?:one|1)[- ]?h(?:and(?:ed)?)?\s+swords?\b`),
	"Two-Handed Axes":   regexp.MustCompile(`(?i)\b(?:two|2)[- ]?h(?:and(?:ed)?)?\s+axes?\b`),
	"Two-Handed Maces":  regexp.MustCompile(`(?i)\b(?:two|2)[- ]?h(?:and(?:ed)?)?\s+maces?\b`),
	"Two-Handed Swords": regexp.MustCompile(`(?i)\b(?:two|2)[- ]?h(?:and(?:ed)?)?\s+swords?\b`),
}

// unarmedWords name the skill of fighting with no weapon.
var unarmedWords = regexp.MustCompile(`(?i)\bunarmed\b`)

// bareHandWords are the plain names of the six skills that come in a one-handed and a two-handed form; handNamed is a hand named beside a weapon.
var bareHandWords = map[string]*regexp.Regexp{
	"One-Handed Axes": regexp.MustCompile(`(?i)\baxes?\b`), "Two-Handed Axes": regexp.MustCompile(`(?i)\baxes?\b`),
	"One-Handed Maces": regexp.MustCompile(`(?i)\bmaces?\b`), "Two-Handed Maces": regexp.MustCompile(`(?i)\bmaces?\b`),
	"One-Handed Swords": regexp.MustCompile(`(?i)\bswords?\b`), "Two-Handed Swords": regexp.MustCompile(`(?i)\bswords?\b`),
}
var handNamed = regexp.MustCompile(`(?i)\b(?:one|two|1|2)[- ]?h(?:and(?:ed|er)?)?\b`)

// masterAsk is a question about who trains weapon skills or where: a Weapon Master, a weapon trainer, where to train or learn a weapon, what a skill costs.
var masterAsk = regexp.MustCompile(`(?i)\bweapons? (?:skills? )?(?:masters?|trainers?|training|teachers?)\b|\b(?:free|for free|no cost|for nothing)\b[^.?!]{0,30}\b(?:train\w*|learn\w*)\b[^.?!]{0,20}\bweapons?\b|\b(?:what|how much)\b[^.?!]{0,25}\b(?:charges?|asks?)\b[^.?!]{0,10}\bfor\b[^.?!]{0,30}\bweapon\b|\b(?:where|who|which)\b[^.?!]{0,40}\b(?:train\w*|teach\w*|learn\w*)\b|\b(?:train\w*|learn\w*)\b[^.?!]{0,30}\b(?:from|at|with|by)\b|\b(?:how much|cost|costs|price|gold|silver)\b[^.?!]{0,30}\b(?:train\w*|learn\w*|skills?)\b|` +
	`\b(?:cheap\w*|expensive|pricey|affordable)\b[^.?!]{0,30}\b(?:train\w*|learn\w*|skills?)\b|\b(?:train\w*|learn\w*)\b[^.?!]{0,30}\b(?:anywhere|somewhere|at all)\b|` +
	`\b(?:what|which|at what|from what|when)\b[^.?!]{0,20}\b(?:levels?|lvl)\b[^.?!]{0,30}\b(?:train\w*|learn\w*|teach\w*)\b[^.?!]{0,25}\bweapons?\b|` +
	`\b(?:does|do|can|will|could)\b[^.?!]{0,25}\b(?:class |warrior |paladin |hunter |rogue |priest |shaman |mage |warlock |druid )?trainers?\b[^.?!]{0,25}\b(?:teach\w*|train\w*|sell\w*|offer\w*|give\w*)\b[^.?!]{0,25}\bweapons?\b`)

// trainNeedAsk is a question whether a weapon skill has to be trained or bought at all: "does a warlock have to train wands", "do I need to learn staves first".
var trainNeedAsk = regexp.MustCompile(`(?i)\b(?:have|has|need|needs|must)\s+to\s+(?:train|learn|buy|pay)\w*\b`)

// capitalCities are the cities a question may name a Weapon Master's city by.
var capitalCities = []string{"Orgrimmar", "Undercity", "Thunder Bluff", "Stormwind", "Ironforge", "Darnassus"}

// allMasterFacts is the faction's Weapon Masters, with the skills each teaches, for a question that asks who trains weapons or where and names no skill the list above answers: all of them, or those of
// the city the question names (and a line saying so when the faction has none there). "" when the question is no such question or the data has no master.
func allMasterFacts(f gear.WeaponSkillFacts, text string, ownClass bool) string {
	if !masterAsk.MatchString(text) || len(f.Masters) == 0 {
		return ""
	}
	city := questionCity(text)
	var b strings.Builder
	n := 0
	for _, m := range f.Masters {
		if city != "" && !cityIs(m.City, city) {
			continue
		}
		var skills, levels []string
		for i, id := range m.Skills {
			s := f.Names[id]
			if i < len(m.Cost) {
				s += " (" + gear.CostText(m.Cost[i]) + ")"
			}
			if ownClass && !f.Learnable[id] {
				s += " [the class cannot learn it]" // a master teaches the skills of every class: the ones the character's class cannot learn are marked
			}
			skills = append(skills, s)
			if i < len(m.MinLevel) && m.MinLevel[i] > 1 {
				levels = append(levels, fmt.Sprintf("%s from level %d", f.Names[id], m.MinLevel[i]))
			}
		}
		fmt.Fprintf(&b, "\n  - %s in %s: %s", m.Name, m.Where(), strings.Join(skills, ", "))
		if len(levels) > 0 {
			b.WriteString("; character level needed: " + strings.Join(levels, ", "))
		}
		n++
	}
	if n == 0 {
		return masterCityGap(f, city)
	}
	return "\n- Weapon Masters of the character's faction" + map[bool]string{true: " in " + city, false: ""}[city != ""] + " and what each teaches (a skill marked [the class cannot learn it] is taught there to the classes that can learn it, not to this one; never the class trainer):" + b.String()
}

// masterCityGap is the line for a city the question names that has no Weapon Master of the character's faction (Stormwind, asked by a Horde character): where the faction's masters stand.
func masterCityGap(f gear.WeaponSkillFacts, city string) string {
	cities := map[string]bool{}
	var names []string
	for _, m := range f.Masters {
		if cityIs(m.City, city) {
			return ""
		}
		if !cities[m.City] {
			cities[m.City] = true
			names = append(names, m.City)
		}
	}
	if city == "" || len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return "\n- The game data lists no Weapon Master of the character's faction in " + city + "; its Weapon Masters stand in " + strings.Join(names, ", ") + ". Name no master or price for " + city + "."
}

// cityIs reports whether the dataset's city name is the capital a question names: the dataset spells "Stormwind City" where a player says "Stormwind".
func cityIs(dataCity, city string) bool {
	d, c := strings.ToLower(strings.TrimSpace(dataCity)), strings.ToLower(strings.TrimSpace(city))
	return d == c || c != "" && d == c+" city"
}

// questionCity is the capital a question names, "" when none.
func questionCity(text string) string {
	t := strings.ToLower(portalSpellCity.ReplaceAllString(text, " ")) // "Portal: Stormwind" is a mage spell, no city asked about
	city := ""
	for _, c := range capitalCities {
		if wordIn(t, strings.ToLower(c)) {
			city = c
		}
	}
	return city
}

// namedMasterFacts is the Weapon Masters of the faction for each weapon skill the question names that the list above does not already give: a skill the character already has, or one
// its class cannot learn (a question about another class's weapon, or "who teaches bows"). The masters are the dataset's, not the class's: any class that may learn the skill trains
// there. "" when the question names no such skill or the data has no master for it.
func namedMasterFacts(f gear.WeaponSkillFacts, text string, listed []int64) string {
	done := map[int64]bool{}
	for _, id := range listed {
		done[id] = true
	}
	var ids []int64
	for id, name := range f.Names {
		re := skillWords[name]
		if re == nil || done[id] {
			continue
		}
		// "swords", "axes" or "maces" with no hand named ask for the one-handed and the two-handed skill alike
		if re.MatchString(text) || bareHandWords[name] != nil && bareHandWords[name].MatchString(text) && !handNamed.MatchString(text) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return f.Names[ids[i]] < f.Names[ids[j]] })
	var b strings.Builder
	b.WriteString(skillCityGap(f, text))
	if unarmedWords.MatchString(text) && masterAsk.MatchString(text) {
		b.WriteString("\n- Unarmed: every class starts knowing it and no Weapon Master teaches it (the data's weapon skills list no Unarmed skill and no master for it), so it is no skill to train; give no trainer or cost for it")
	}
	for _, id := range ids {
		parts := masterClauses(f.MastersFor(id))
		if len(parts) == 0 {
			if f.Default[id] && f.Learnable[id] && (masterAsk.MatchString(text) || trainNeedAsk.MatchString(text)) {
				fmt.Fprintf(&b, "\n- %s: the class starts knowing it and no Weapon Master teaches it (no master in the data), so it is no skill to train", f.Names[id])
			}
			continue
		}
		who := "the character's class can learn it"
		if !f.Learnable[id] {
			who = "the character's class cannot learn it, but a class that can trains there"
		}
		fmt.Fprintf(&b, "\n- Weapon Masters of the character's faction who teach %s (%s; never the class trainer): %s", f.Names[id], who, strings.Join(parts, "; "))
	}
	return b.String()
}

// skillCityGap is the line for a skill the question names beside a capital whose Weapon Masters of the character's faction teach none of it ("swords in Orgrimmar", asked by the Horde: Hanashi and
// Sayoc teach no sword): the masters that do teach it are listed with their own cities, and without this line the answer reads as if the named capital taught it. "" when the question names no capital, no
// skill, or a capital the faction has no master in (masterCityGap says so), or when a master there teaches every skill named.
func skillCityGap(f gear.WeaponSkillFacts, text string) string {
	city := questionCity(text)
	if city == "" || !masterAsk.MatchString(text) {
		return ""
	}
	hasMaster := false
	for _, m := range f.Masters {
		hasMaster = hasMaster || cityIs(m.City, city)
	}
	if !hasMaster {
		return ""
	}
	var missing, elsewhere []string
	seen := map[string]bool{}
	for id, name := range f.Names {
		re := skillWords[name]
		if re == nil || !(re.MatchString(text) || bareHandWords[name] != nil && bareHandWords[name].MatchString(text) && !handNamed.MatchString(text)) {
			continue
		}
		ms := f.MastersFor(id)
		if len(ms) == 0 {
			continue
		}
		here := false
		var cities []string
		for _, t := range ms {
			if cityIs(t.Master.City, city) {
				here = true
			} else {
				cities = append(cities, t.Master.City)
			}
		}
		if here {
			continue
		}
		missing = append(missing, name)
		for _, c := range cities {
			if !seen[c] {
				seen[c] = true
				elsewhere = append(elsewhere, c)
			}
		}
	}
	if len(missing) == 0 {
		return ""
	}
	sort.Strings(missing)
	sort.Strings(elsewhere)
	return "\n- No Weapon Master of the character's faction in " + city + " teaches " + strings.Join(missing, " or ") + "; the ones who do stand in " + strings.Join(elsewhere, ", ") + ". Name no " + city + " master or price for it."
}

// dualWieldFact is the line for a question about dual wielding: Dual Wield is a class spell, not a weapon skill, so the Weapon Masters
// do not teach it; the level is the class's own, and the dataset holds no price for it.
func dualWieldFact(c character.Character, ds store.DataStore) string {
	level, ok := gear.DualWieldLevel(c.Class, ds)
	if !ok {
		return "- Dual Wield: this class cannot dual wield; name no level for it.\n"
	}
	return fmt.Sprintf("- Dual Wield is a class trainer spell, not a weapon skill, so a Weapon Master does not teach it: this class learns it at level %d. It holds one-handed weapons in both hands (a two-hand weapon, a shield or a held item takes the off hand, so it cannot be dual wielded). The game data holds no price for it, so name none; it holds no dual wield hit penalty or off hand damage rule either, so name none for those.\n", level)
}

// weaponChoiceKind is a kind of weapon a player chooses between ("a bow or a gun", "a two-hand mace"), weaponChoiceWho a spec or a class the choice is for, weaponChoiceCue the words that make it a choice, and
// weaponChoiceNot the words of another weapon question (where a skill is trained, what a poison or an enchant does, how fast a weapon swings, whether a class can wield one at all).
var (
	weaponChoiceKind = regexp.MustCompile(`(?i)\b(?:weapons?|daggers?|swords?|axes?|maces?|staffs?|staves|polearms?|bows?|guns?|crossbows?|wands?|fist weapons?|off-?hands?|(?:one|two|1|2)[- ]?hand(?:er|ers|ed)?|[12]h)\b`)
	weaponChoiceWho  = regexp.MustCompile(`(?i)\b(?:fury|arms|protection|prot|combat|assassination|subtlety|retribution|ret|holy|enhancement|elemental|restoration|resto|feral|balance|shadow|discipline|beast mastery|marksmanship|survival|affliction|demonology|destruction|arcane|fire|frost|tank|tanking|dps|healer|healing|leveling|levelling)\b`)
	weaponChoiceCue  = regexp.MustCompile(`(?i)\b(?:which|what|should|shall|best|better|prefer\w*|choose|pick|right|ideal|good|go with|use|carry|wield|want|or|vs\.?|versus)\b`)
	weaponChoiceNot  = regexp.MustCompile(`(?i)\b(?:train\w*|learn\w*|masters?|enchant\w*|poisons?|stones?|oils?|speed|skills?|buy|sell|vendors?|price|cost|quests?|drops?|can|could|may|able|allowed|dual[- ]?wield\w*|damage|where|find|farm\w*|dungeons?|raids?|bosse?s?|instances?)\b`)
)

// weaponChoiceAsk is a question about which weapon type a class or spec should use. It is the pattern of the weapon-choice line; weaponChoiceFor says whether the question is one.
var weaponChoiceAsk = regexp.MustCompile(weaponChoiceKind.String())

// weaponChoiceFor is true for a question that asks which weapon, or which kind of weapon, a named class or spec should use, with no other weapon question in it.
func weaponChoiceFor(text string) bool {
	return weaponChoiceKind.MatchString(text) && (weaponChoiceWho.MatchString(text) || len(classesNamed(text)) > 0) && weaponChoiceCue.MatchString(text) && !weaponChoiceNot.MatchString(text) && !enchantGemAsk(text)
}

// weaponChoiceFact says what the data holds of a spec's weapon: the skills a class can learn and each weapon's own numbers, and no preferred type.
const weaponChoiceFact = "Weapon choice by class and spec: the game data holds the weapon skills a class can learn (the weapon skill lines above) and each weapon item's damage, speed, stats and level, and no spec's preferred weapon type, no ranking of one weapon type above another and no spec-to-weapon table. " +
	"Say which weapon types the class can use from those lines; which type a spec prefers is a guide page's, which may be read, and the advisor names no preferred type, speed or stat reason from memory."
