package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// The game data holds the resistance an armor piece or trinket carries (items.stat_types 51 to 56 with an amount) and the Alchemy recipes of the protection potions, and no more of resistance: no formula,
// cap or partial resist rule, no resistance or immunity of a boss, no effect of a resistance aura, totem or buff (class_spells has the name, rank and level), no amount a protection potion absorbs. What a
// question about resistance asks beyond the gear is the model's to answer from a guide page and the game's own rule, which these lines state, so that it neither names a figure the data lacks nor goes unanswered.

// resistNot is a resistance that is no school's: a crowd control, a disease, a curse or a stat of the player-versus-player kind.
var resistNot = regexp.MustCompile(`(?i)\b(?:stun|stuns|fear|fears|root|roots|snare|snares|silence|disarm|disorient|charm|incapacitate|knockback|cc|crowd control|poison|poisons|disease|diseases|curse|curses|bleed|bleeds|dispel|debuff|debuffs|pvp|resilience|interrupt|pushback|mind control|taunt)s?\s+(?:resist\w*|immun\w*)|\bresist\w*\s+(?:to\s+)?(?:stuns?|fears?|roots?|snares?|silences?|disarms?|charms?|knockbacks?|cc|crowd control|poisons?|diseases?|curses?|bleeds?|dispels?|debuffs?|interrupts?|pushback)\b`)

// resistWord is any word of resistance: the stat, the verb and the spells and potions named for it.
var resistWord = regexp.MustCompile(`(?i)\b(?:fire|frost|nature|shadow|arcane|holy|elemental)\s+(?:resist\w*|protection)\b|\bresist(?:ance)?s?\b|\bresist(?:ed|ing)\b|\bprotection potions?\b|\bpartial resists?\b`)

// resistRuleAsk is a question about how a resistance works: its cap, how much damage it takes off, a partial resist, what a level difference does, how it stacks with armor, or what a spell hit loses to it.
var resistRuleAsk = regexp.MustCompile(`(?i)\bresist(?:ance|ances|s)?\b[^.?!]{0,40}\b(?:cap|capped|max|maximum|limit|ceiling|reduc\w+|mitigat\w*|formula|partial\w*|average|percent\w*|%|calculat\w*|diminish\w*|penetrat\w*|prevent\w*|absorb\w*|stack\w* (?:with|on top of) (?:armou?r|each other|other)|level \d+|levels?\b|damage|spells?|hits?|chance|work|works)\b|` +
	`\b(?:cap|max|maximum|limit|ceiling|reduc\w+|mitigat\w*|formula|partial|prevent\w*|absorb\w*|how much damage|how does|how do|what does|what is the)\b[^.?!]{0,40}\bresist(?:ance|ances|s)?\b|\bpartial resists?\b|\bresist(?:ed|ing)\b|\bresist\b[^.?!]{0,30}\b(?:a |an |the )?(?:level \d+|boss|higher level|spell|hit)\b|\bspell penetration\b|\bresistance (?:vs|versus|against) (?:armou?r|physical)\b`)

// resistRuleAsked is true for a question about how a resistance works, the line that carries the game's rule for it.
func resistRuleAsked(text string) bool {
	if resistNot.MatchString(text) {
		return false
	}
	// "What does the Frost Resistance Totem do" asks about a spell, not the rule; "does the Shadow Resistance Aura reduce shadow damage" asks both.
	return resistRuleAsk.MatchString(resistSpellRE.ReplaceAllString(text, " zzbuffname ")) || resistSpellRE.MatchString(text) && resistSpellReduce.MatchString(text)
}

// resistSpellRE is a resistance spell's name; resistSpellReduce asks what damage it takes off.
var (
	resistSpellRE     = regexp.MustCompile(`(?i)\b` + resistSpellName + `\b`)
	resistSpellReduce = regexp.MustCompile(`(?i)\b(?:reduc\w+|prevent\w*|absorb\w*|mitigat\w*|cap|capped|max|maximum|stack\w* with (?:armou?r|each other))\b`)
)

// resistSpellName names a spell, aura or totem that gives resistance. The class_spells rows hold each one's name, rank and level and nothing of its effect.
const resistSpellName = `(?:(?:fire|frost|nature|shadow|arcane) resistance (?:aura|totem)s?|resistance (?:aura|totem)s?|(?:prayer of )?shadow protection|aspect of the wild|(?:mark|gift) of the wild|elemental resistance|shadow ward)`

// resistBuffAsk is a question about what a resistance aura, totem or buff gives or does: the amount, the range, whether it stacks or is worth a slot.
var resistBuffAsk = regexp.MustCompile(`(?i)\b` + resistSpellName + `\b[^.?!]{0,60}\b(?:do|does|give|gives|giving|grant|grants|provide|provides|how much|how many|amount|work|works|range|duration|last|lasts|stack|stacks|stacking|worth|useful|good|best|effect|effects|bonus|reduce|reduces|help|helps)\b|` +
	`\b(?:what|how much|how many)\b[^.?!]{0,50}\b` + resistSpellName + `\b`)

// resistSpellLevelAsk is a question for the level or rank of a spell: the spell level line answers it.
var resistSpellLevelAsk = regexp.MustCompile(`(?i)\b(?:what level|which level|at what level|when (?:do|does|can|will)|how many ranks|ranks? of|trainer|learn\w*|train\w*)\b`)

// resistBuffFact says the data holds no effect for a resistance spell.
const resistBuffFact = "Resistance auras, totems and buffs: the game data holds no effect for a resistance spell: not the resistance a paladin's Fire, Frost or Shadow Resistance Aura, a shaman's Fire, Frost or Nature Resistance Totem, a priest's Shadow Protection or Prayer of Shadow Protection, " +
	"a hunter's Aspect of the Wild or a druid's Mark of the Wild or Gift of the Wild gives, nor its range, duration, rank amounts or whether two of them add together (class_spells has a spell's name, rank and the level it is learned at, and nothing else). " +
	"Say so; name no amount, range, duration or stacking rule from memory. The game's own rule: a resistance spell adds resistance of its own school only (Mark of the Wild and Gift of the Wild add some of every school), and what it adds counts toward the resistance a fight asks for like an item's. " +
	"A guide page may be read for the amounts and for which fights use each."

// resistRuleFact says the data holds no resistance rule and gives the game's.
const resistRuleFact = "Resistance rules: the game data holds no resistance formula, cap, partial resist rule or level penalty and no resistance or immunity of any boss or creature (an armor piece or trinket carries a resistance amount, and nothing else of resistance is stored). " +
	"Say so for the data; give no boss's resistance or immunity and no other figure from memory. " + resistRuleSentence

// resistPotionAsk is a question about the protection or resistance potions: what they are, which exist, whether one is worth taking. A potion named is also a consumable line's.
var resistPotionAsk = regexp.MustCompile(`(?i)\b(?:(?:greater |lesser |minor )?(?:fire|frost|nature|shadow|arcane|holy) protection (?:potions?|elixirs?)|(?:magic|elemental) resistance potions?|protection potions?|resist(?:ance)? (?:potions?|elixirs?|flasks?)|(?:potions?|elixirs?|flasks?)\b[^.?!]{0,30}\b(?:resist(?:ance)?s?|protection|protect)|(?:resist(?:ance)?s?|protection|protect)\b[^.?!]{0,30}\b(?:potions?|elixirs?|flasks?)|flask of chromatic resistance)\b`)

// resistPotionName is the name of a protection potion: Shadow Protection Potion holds the name of a priest's spell.
var resistPotionName = regexp.MustCompile(`(?i)\b(?:greater |lesser |minor )?(?:fire|frost|nature|shadow|arcane|holy) protection (?:potions?|elixirs?)\b`)

// protectionPotionName matches an Alchemy recipe's name for a potion or flask of resistance.
var protectionPotionName = regexp.MustCompile(`(?i)protection potion|resistance potion|chromatic resistance`)

// maxResistPotions caps the potions listed.
const maxResistPotions = 16

// ResistancePotionFacts lists the protection and resistance potions the Alchemy recipes of the dataset hold, for a question about them: the name, the Alchemy skill and the level the item needs. The data holds
// no amount a potion absorbs and no duration; a potion not in the list has no recipe row. "" for any other question or without a dataset.
func ResistancePotionFacts(ds store.DataStore, text string) string {
	if ds == nil || !resistPotionAsk.MatchString(text) || resistNot.MatchString(text) {
		return ""
	}
	recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Alchemy", Max: "Alchemy"})
	if err != nil {
		return ""
	}
	type potion struct {
		name         string
		skill, level int64
	}
	var ps []potion
	seen := map[string]bool{}
	for _, r := range recs {
		name := str(r["name"])
		if !protectionPotionName.MatchString(name) || seen[name] {
			continue
		}
		seen[name] = true
		p := potion{name: name, skill: numOf(r["learn_skill"])}
		if id := numOf(r["creates_item_id"]); id != 0 {
			if row, err := ds.Get("items", id); err == nil {
				p.level = numOf(row["required_level"])
			}
		}
		ps = append(ps, p)
	}
	if len(ps) == 0 {
		return ""
	}
	sort.SliceStable(ps, func(i, j int) bool {
		if ps[i].skill != ps[j].skill {
			return ps[i].skill < ps[j].skill
		}
		return ps[i].name < ps[j].name
	})
	var parts []string
	for i, p := range ps {
		if i == maxResistPotions {
			break
		}
		s := fmt.Sprintf("%s (Alchemy skill %d", p.name, p.skill)
		if p.level > 0 {
			s += fmt.Sprintf(", needs level %d", p.level)
		}
		parts = append(parts, s+")")
	}
	return "Resistance potions (Alchemy recipes whose name is a protection or resistance potion; items.stats is empty for every consumable): the game data holds no amount of damage a potion absorbs, no school it covers beyond its name, no duration, " +
		"no cooldown and no ranking of which to take for a fight. Say so; name no amount, duration or fight from memory. What it holds: " + strings.Join(parts, "; ") + ". A potion not in this list has no recipe in the data."
}

// ResistanceTopicFacts is the resistance lines for a question: the rule line for how a resistance works, the line for a resistance aura, totem or buff, and the protection potions. "" for any other question.
func ResistanceTopicFacts(ds store.DataStore, text string) string {
	var out []string
	if resistRuleAsked(text) {
		out = append(out, resistRuleFact)
	}
	if resistBuffAsk.MatchString(text) && !resistSpellLevelAsk.MatchString(text) && !resistNot.MatchString(text) && !resistPotionAsk.MatchString(text) {
		out = append(out, resistBuffFact)
	}
	if p := ResistancePotionFacts(ds, text); p != "" {
		out = append(out, p)
	}
	return strings.Join(out, "\n")
}

// resistImmuneAsk is a question about a boss or creature being immune to a school, or a boss's resistance: the data holds none, a guide page names them.
var resistImmuneAsk = regexp.MustCompile(`(?i)\b(?:immune|immunity|immunities|immunes?)\b[^.?!]{0,40}\b(?:fire|frost|nature|shadow|arcane|holy|magic|spells?|elemental)\b|\b(?:fire|frost|nature|shadow|arcane|holy)\b[^.?!]{0,30}\b(?:immune|immunity|immunities)\b`)

// resistGuideAsk is true for a question about resistance the data cannot answer (a fight's resistance, a boss's immunity, a cap, a protection potion or a resistance spell's effect), so the model may read a guide page.
func resistGuideAsk(text string) bool {
	if resistNot.MatchString(text) {
		return false
	}
	return resistWord.MatchString(text) || resistImmuneAsk.MatchString(text) || resistBuffAsk.MatchString(text) && !resistSpellLevelAsk.MatchString(text)
}
