package ask

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/levelup"
	"github.com/WoW-Companion/advisor/internal/store"
)

// spellLevelAsk is the wording of a question about when a class gets an ability or a rank: a level, a rank, learning, training or teaching it, or "when" it is had. A spell
// name in the question alone is no such question ("the best Frostbolt rotation").
var spellLevelAsk = regexp.MustCompile(`(?i)\b(?:levels?|lvl|ranks?|learn\w*|train\w*|teach\w*|unlock\w*|available|when (?:do|does|can|will|would|should|did)|how many)\b|\b(?:how|where)\b[^.?!]{0,20}\b(?:get|obtain|acquire)\b`)

// spellHaveAsk is a question whether a class has a spell: "does a shaman have Astral Recall", "do shamans get Reincarnation". It counts only with a spell named.
var spellHaveAsk = regexp.MustCompile(`(?i)\b(?:does|do|can|will|could)\b[^.?!]{0,30}\b(?:have|has|get|gets|know|knows)\b`)

// spellRankNumber is the rank a question names in digits: "rank 3", "3rd rank".
var spellRankNumber = regexp.MustCompile(`(?i)\brank\s*(\d{1,2})\b|\b(\d{1,2})(?:st|nd|rd|th)\s+rank\b`)

// spellRankWord is the rank a question names in words or Roman numerals: "Rank III", "rank two", "the third rank". A lone "Rank I" is read only in capitals and before a
// stop, as "rank i" is also a sentence ("rank I think").
var (
	spellRankRoman  = regexp.MustCompile(`(?i)\brank\s+(xii|xi|x|ix|viii|vii|vi|v|iv|iii|ii)\b`)
	spellRankOne    = regexp.MustCompile(`\bRank I(?:\s*[?.!,)]|\s*$| of\b| for\b)`)
	spellRankSpoken = regexp.MustCompile(`(?i)\b(?:(first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth|eleventh|twelfth)\s+rank|rank\s+(one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve))\b`)
)

// spellNameRoman is a Roman numeral written straight after a spell's name, as the game's own tooltips write a rank: "Mind Blast IV", "Fireball VI". It is read only in capitals and
// only after the spell's name (see spellRankAfter), so "Phase II" or "Tier X" is no rank.
var spellNameRoman = regexp.MustCompile(`^\s+(XII|XI|X|IX|VIII|VII|VI|V|IV|III|II)\b`)

var spellRankWords = map[string]int{"first": 1, "second": 2, "third": 3, "fourth": 4, "fifth": 5, "sixth": 6, "seventh": 7, "eighth": 8, "ninth": 9, "tenth": 10, "eleventh": 11, "twelfth": 12,
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12,
	"ii": 2, "iii": 3, "iv": 4, "v": 5, "vi": 6, "vii": 7, "viii": 8, "ix": 9, "x": 10, "xi": 11, "xii": 12}

// askedRank is the rank number a question names, 0 when none.
func askedRank(text string) int {
	if m := spellRankNumber.FindStringSubmatch(text); m != nil {
		n, _ := strconv.Atoi(m[1] + m[2])
		return n
	}
	if m := spellRankRoman.FindStringSubmatch(text); m != nil {
		return spellRankWords[strings.ToLower(m[1])]
	}
	if spellRankOne.MatchString(text) {
		return 1
	}
	if m := spellRankSpoken.FindStringSubmatch(text); m != nil {
		return spellRankWords[strings.ToLower(m[1]+m[2])]
	}
	return 0
}

// spellRankAfter is the rank written as a Roman numeral straight after the spell's name in the question ("Mind Blast IV"), 0 when none. The name is matched in any case, the numeral in capitals.
func spellRankAfter(text, name string) int {
	low := strings.ToLower(text)
	n := strings.ToLower(name)
	if len(low) != len(text) {
		return 0
	}
	for from := 0; ; {
		i := strings.Index(low[from:], n)
		if i < 0 {
			return 0
		}
		end := from + i + len(n)
		if m := spellNameRoman.FindStringSubmatch(text[end:]); m != nil {
			return spellRankWords[strings.ToLower(m[1])]
		}
		from = end
	}
}

// spellTopRank is a question for the highest rank: "the max rank", "the highest rank", "the last rank".
var spellTopRank = regexp.MustCompile(`(?i)\b(?:highest|max(?:imum)?|top|last|final|best)\b.{0,20}\branks?\b|\branks?\b.{0,12}\b(?:max|maximum|highest|cap)\b`)

// classTrainerWord makes a trainer question one about the class trainer ("the class trainer", "my class").
var classTrainerWord = regexp.MustCompile(`(?i)\bclass\b`)

// trainerLevelsAsk is a question for the levels at which a class has something new to learn at its trainer: "what levels does a rogue learn new abilities", "which levels do I visit
// the class trainer".
var trainerLevelsAsk = regexp.MustCompile(`(?i)\b(?:levels|lvls)\b.{0,60}\b(?:new (?:spells?|abilit\w+|ranks?|skills?)|(?:spells?|abilit\w+|ranks?)\b.{0,30}\btrainers?|(?:class )?trainers?)\b|\b(?:new (?:spells?|abilit\w+|ranks?)|trainers?)\b.{0,40}\b(?:levels|lvls)\b|` +
	`\b(?:when|what level|which level|at what level)\b[^.?!]{0,30}\b(?:can|do|should|will|must) (?:i|we)\b[^.?!]{0,20}\b(?:train|learn|get)\b[^.?!]{0,15}\b(?:my |the |an? )?next\b[^.?!]{0,15}\b(?:spells?|abilit\w+|ranks?|skills?)\b|` +
	`\b(?:what|which) levels?\b[^.?!]{0,30}\b(?:get|gets|learn|learns|have|has|gain|gains)\b[^.?!]{0,20}\b(?:something|anything) new\b|` +
	`\b(?:visit|go (?:back )?to|return to|stop by|see|head back to|revisit|check)\b[^.?!]{0,10}\b(?:my |the |a |your )?(?:class |\w+ )?trainers?\b[^.?!]{0,40}\b(?:again|every|how often|when|before)\b|` +
	`\b(?:go|head|return|visit|see|stop|check)\b[^.?!]{0,10}\b(?:my |the |a |your )?(?:class )?trainers?\b[^.?!]{0,20}\b(?:at|by|before) (?:level )?\d{1,2}\b|` +
	`\b(?:worth|need|time|should i)\b[^.?!]{0,30}\b(?:going back|go back|return(?:ing)?|head(?:ing)? back|visit(?:ing)?|stop(?:ping)? by)\b[^.?!]{0,30}\b(?:town|trainers?|city|train(?:ing)?)\b|` +
	`\b(?:which|what) levels?\b[^.?!]{0,50}\b(?:go|going|head|return|visit|stop)\w*\b[^.?!]{0,30}\b(?:town|trainers?|city|train(?:ing)?)\b|\b(?:town|trainers?|city)\b[^.?!]{0,30}\bfor train(?:ing)?\b[^.?!]{0,10}\blevels?\b|\bhow often\b[^.?!]{0,30}\b(?:train|visit|see|go to)\b|\bdo i need to train every\b[^.?!]{0,15}\blevels?\b`)

// trainerNPCLevelAsk is a question for the level of a class trainer itself (the NPC), not the level a player learns at: "what level is the mage trainer".
var trainerNPCLevelAsk = regexp.MustCompile(`(?i)\b(?:level|lvl) (?:is|are) (?:the |a |an |my )?(?:class|warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)\b.{0,25}\btrainers?\b|` +
	`\b(?:level|lvl) of (?:the |a |an |my )?(?:class|warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)\b.{0,25}\btrainers?\b|\b(?:class )?trainers?'?s? (?:npc )?(?:level|lvl)\b|` +
	`\bhow high (?:a )?(?:level )?(?:is|are) (?:the |a |an |my )?(?:class|warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)\b.{0,25}\btrainers?\b`)

// spellsAtLevelAsk is a question for what a class learns at one level: "what spells does a level 20 mage learn", "what do I get at level 30", "new abilities at level 12 for a rogue".
var spellsAtLevelAsk = regexp.MustCompile(`(?i)\b(?:spells?|abilit\w+|ranks?|things?|stuff|new)\b.{0,60}\b(?:level|lvl)\s*(\d{1,2})\b|\b(?:level|lvl)\s*(\d{1,2})\b.{0,60}\b(?:spells?|abilit\w+|ranks?)\b|\b(?:level|lvl)\s*(\d{1,2})\b\s+(?:warrior|paladin|hunter|rogue|priest|shaman|mage|warlock|druid)s?\b.{0,20}\b(?:learn\w*|train\w*|get|gets|gain\w*)\b|\b(?:learn\w*|train\w*|get|gets|gain\w*|unlock\w*|receive\w*)\b.{0,40}\b(?:at|on|by|when (?:i|you|a \w+) (?:hit|reach|am|is)) (?:level|lvl)\s*(\d{1,2})\b`)

// maxLevelSpells caps the entries listed for one level.
const maxLevelSpells = 24

const spellLevelHeader = "Class spell levels (class_spells: the level a rank becomes learnable; the data does not say whether a trainer teaches a rank or the class gets it on reaching the level, " +
	"and holds no training cost, so give none; give no level, rank or class for these spells from memory, and say plainly when a class has no row):"

const trainerNPCFact = "Class trainer level: the game data holds no class trainer NPC, level or position (trainers lists profession trainers only). Say so; give no trainer level from memory. " +
	"What the data does hold is the level each ability and rank is learnable at (class_spells), which the player's own level must reach to learn it."

// spellWords are the characters a spell name is compared on: letters, digits and the apostrophe, the rest spaces.
var spellWords = regexp.MustCompile(`[^a-z0-9' ]+`)

func normSpell(s string) string {
	return strings.Join(strings.Fields(spellWords.ReplaceAllString(strings.ToLower(s), " ")), " ")
}

// minionName is a warlock minion as a player names the spell that summons it: "summon a Felhunter", "get a Succubus", "the Voidwalker".
var minionName = regexp.MustCompile(`(?i)\b(?:summon(?:ing)? (?:a |an |the |my )?)?(imp|voidwalker|succubus|incubus|felhunter)\b`)

// bigMinionName is the Infernal and the Doomguard, which a warlock does not get from a "Summon" spell: Inferno summons the Infernal and Ritual of Doom the Doomguard. An Infernal Stone is the reagent of
// Inferno and no minion, so it is left as it is.
var bigMinionName = regexp.MustCompile(`(?i)\b(?:summon(?:ing)? (?:a |an |the |my )?)?(infernals?|doomguards?)\b(\s+stones?\b)?`)

// bigMinionSpell is the spell that summons each of them.
var bigMinionSpell = map[string]string{"infernal": "Inferno", "doomguard": "Ritual of Doom"}

// minionSpell puts a minion named in a question as the spell that summons it ("summon a felhunter" and "get a felhunter" both read as "summon felhunter"; "an infernal" as Inferno and "a doomguard" as
// Ritual of Doom), so the level of the spell is found. The felguard has no summon spell in the data and is left as it is.
func minionSpell(text string) string {
	if minionPetSpell.MatchString(text) {
		return text // "my Imp's Firebolt" asks about the minion's own spell, not Summon Imp
	}
	text = bigMinionName.ReplaceAllStringFunc(text, func(m string) string {
		sub := bigMinionName.FindStringSubmatch(m)
		if sub[2] != "" {
			return m
		}
		return bigMinionSpell[strings.TrimSuffix(strings.ToLower(sub[1]), "s")]
	})
	return minionName.ReplaceAllString(text, "summon $1")
}

// minionPetSpell is a spell of a warlock's minion named in a question (Firebolt, Torment, Spell Lock): the minion beside it is no summon spell, and class_spells holds no such pet spell.
var minionPetSpell = regexp.MustCompile(`(?i)\b(?:firebolt|blood pact|phase shift|torment|consume shadows|lash of pain|soothing kiss|seduction|spell lock|devour magic|tainted blood|paranoia|lesser invisibility)\b`)

// enslaveDemon is the name a player knows Subjugate Demon by; the dataset holds the spell under the later name.
var enslaveDemon = regexp.MustCompile(`(?i)\benslave demon\b`)

// petOwn is "my pet", "the pet", "your dead pet": the pet a hunter's pet spell is cast on.
const petOwn = `(?:my|the|your|a|his|her|their)\s+(?:dead\s+|hurt\s+|wounded\s+|injured\s+)?pets?`

// petSpellWords are the ways a hunter names a pet spell without its name: "revive my pet", "heal my pet", "call my pet", "dismiss the pet", "feed my pet", "tame a boar", "my first pet". Each is read
// as the spell it is (Revive Pet, Mend Pet, Call Pet, Dismiss Pet, Feed Pet, Tame Beast), so the level of that spell is found, and not the level of the druid's Revive or the priest's Heal.
var petSpellWords = []struct {
	re    *regexp.Regexp
	spell string
}{
	{regexp.MustCompile(`(?i)\b(?:revive|resurrect|res|rez)\s+` + petOwn), "Revive Pet"},
	{regexp.MustCompile(`(?i)\b(?:heal|healing|mend|mending)\s+` + petOwn), "Mend Pet"},
	{regexp.MustCompile(`(?i)\bcall(?:ing)?\s+` + petOwn), "Call Pet"},
	{regexp.MustCompile(`(?i)\bdismiss(?:ing)?\s+` + petOwn), "Dismiss Pet"},
	{regexp.MustCompile(`(?i)\bfeed(?:ing)?\s+` + petOwn), "Feed Pet"},
	{regexp.MustCompile(`(?i)\b(?:first|own|new) (?:hunter )?pets?\b|\b(?:get|gets|have|has|use|keep|own)(?:ting)?\s+(?:a|my|their|his|her|the)\s+(?:hunter )?pet\b|\btam(?:e|ing)\b`), "Tame Beast"},
}

// petSpellAlias puts a hunter's pet spell named by what it does ("revive my pet") as the spell's own name. It reads only a hunter's question (the question or the character is a hunter, or neither
// names a class), and leaves a question that already names Tame Beast as it is.
func petSpellAlias(c character.Character, text string) string {
	if !strings.Contains(strings.ToLower(text), "pet") && !strings.Contains(strings.ToLower(text), "tam") {
		return text
	}
	if cl := classesNamed(text); len(cl) > 0 {
		if !slices.Contains(cl, "hunter") {
			return text
		}
	} else if c.Class != "" && !strings.EqualFold(c.Class, "hunter") {
		return text
	}
	for _, w := range petSpellWords {
		if w.spell == "Tame Beast" && tameBeastName.MatchString(text) {
			continue
		}
		text = w.re.ReplaceAllString(text, w.spell)
	}
	return text
}

// formSpellWord is a druid's form named by the animal it makes: "become a bear", "turn into a cat", "shift into a dire bear". Each is read as the form's own name (Bear Form, Cat Form), so the
// level of that spell is found.
var formSpellWord = regexp.MustCompile(`(?i)\b(?:becom(?:e|es|ing)|turn(?:s|ing)?\s+into|shift(?:s|ing)?\s+into|shapeshift(?:s|ing)?\s+into|transform(?:s|ing)?\s+into|chang(?:e|es|ing)\s+into|morph(?:s|ing)?\s+into)\s+(?:a\s+|an\s+|the\s+)?(dire bear|bear|cat|moonkin)\b`)

// formSpellAlias puts a druid's form named by the animal ("become a bear") as the form's own name. It reads only a druid's question (the question or the character is a druid, or neither names a class).
func formSpellAlias(c character.Character, text string) string {
	if !formSpellWord.MatchString(text) {
		return text
	}
	if cl := classesNamed(text); len(cl) > 0 {
		if !slices.Contains(cl, "druid") {
			return text
		}
	} else if c.Class != "" && !strings.EqualFold(c.Class, "druid") {
		return text
	}
	return formSpellWord.ReplaceAllString(text, "$1 Form")
}

// stoneSpellWord is a warlock's stone named by what the spell does: "make a Healthstone", "create Soulstones", "conjure a firestone".
var stoneSpellWord = regexp.MustCompile(`(?i)\b(?:make|makes|making|create|creates|creating|conjure|conjures|conjuring|craft|crafts|crafting)\s+(?:a\s+|an\s+|the\s+|my\s+)?(health|soul|fire|spell)stones?\b`)

// stoneBareWord is a warlock's stone named with no verb: "at what level do I get a soulstone", "my first healthstone". A Major, Greater, Lesser or Minor stone is an item's rank and is left as it is.
var stoneBareWord = regexp.MustCompile(`(?i)\b(?:(?:major|greater|lesser|minor)\s+)?(health|soul|fire|spell)stones?\b`)

// shortSpellNames are the abbreviations players write for a priest's spells: PW:S and PWS for Power Word: Shield, SW:P and SWP for Shadow Word: Pain, SW:D for Shadow Word: Death.
var shortSpellNames = []struct {
	re   *regexp.Regexp
	name string
}{
	{regexp.MustCompile(`(?i)\bpw[: ]?s\b`), "Power Word: Shield"},
	{regexp.MustCompile(`(?i)\bsw[: ]?p\b`), "Shadow Word: Pain"},
	{regexp.MustCompile(`(?i)\bsw[: ]?d\b`), "Shadow Word: Death"},
}

// shortSpellAlias puts a spell abbreviation as the spell's own name.
func shortSpellAlias(text string) string {
	for _, a := range shortSpellNames {
		text = a.re.ReplaceAllString(text, a.name)
	}
	return text
}

// createStoneName is the spell's own name, Create Soulstone and the others.
var createStoneName = regexp.MustCompile(`(?i)\bcreate (?:health|soul|fire|spell)stone\b`)

// stoneSpellAlias puts a warlock's stone, made or only named ("make a Healthstone", "at what level do I get a soulstone"), as the spell's own name (Create Healthstone). It reads only a warlock's question (the question or the character is a
// warlock, or neither names a class), as a mage conjures food and water and no stone.
func stoneSpellAlias(c character.Character, text string) string {
	if !stoneBareWord.MatchString(text) {
		return text
	}
	if cl := classesNamed(text); len(cl) > 0 {
		if !slices.Contains(cl, "warlock") {
			return text
		}
	} else if c.Class != "" && !strings.EqualFold(c.Class, "warlock") {
		return text
	}
	text = stoneSpellWord.ReplaceAllString(text, "Create ${1}stone")
	var b strings.Builder
	last := 0
	for _, loc := range stoneBareWord.FindAllStringSubmatchIndex(text, -1) {
		whole := text[loc[0]:loc[1]]
		if strings.ContainsAny(whole, " \t") || strings.HasSuffix(strings.ToLower(text[:loc[0]]), "create ") {
			continue // a Major, Greater, Lesser or Minor stone is an item's rank, and a stone after "Create" is already the spell
		}
		b.WriteString(text[last:loc[0]])
		b.WriteString("Create " + text[loc[2]:loc[3]] + "stone")
		last = loc[1]
	}
	b.WriteString(text[last:])
	return b.String()
}

// tameBeastName is the spell's own name in a question: "Tame Beast", and not "tame beasts".
var tameBeastName = regexp.MustCompile(`(?i)\btame beast\b`)

// pickPocketWord is the rogue's Pick Pocket written as one word, as players write it.
var pickPocketWord = regexp.MustCompile(`(?i)\bpick-?pocket(?:ing|ed|s)?\b`)

// antiVenomName is a First Aid antidote (Anti-Venom, Strong Anti-Venom): the "Venom" inside it is no rogue's talent. trainerCharge is the verb of "how much do the trainers charge", no warrior's Charge.
var (
	antiVenomName = regexp.MustCompile(`(?i)\b(?:(?:strong|potent|powerful) )?anti-?venoms?\b`)
	trainerCharge = regexp.MustCompile(`(?i)\b(?:trainers?|teachers?|vendors?|npcs?|they|it)\s+charge(?:s|d)?\b`)
)

// spellsNamed are the class spell names a question names, longest first, each cut from the question once it is read so that "Flash Heal" is not also "Heal".
func spellsNamed(known map[string][]string, text string) []string {
	text = minionSpell(text)
	if _, ok := known["subjugate demon"]; ok {
		text = enslaveDemon.ReplaceAllString(text, "Subjugate Demon")
	}
	t := " " + normSpell(text) + " "
	var names []string
	for n := range known {
		if len(n) >= 4 {
			names = append(names, n)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		if len(names[i]) != len(names[j]) {
			return len(names[i]) > len(names[j])
		}
		return names[i] < names[j]
	})
	var found []string
	for _, n := range names {
		k := normSpell(n)
		if k == "" {
			continue
		}
		if i := strings.Index(t, " "+k+" "); i >= 0 {
			found = append(found, n)
			t = t[:i+1] + strings.Repeat("#", len(k)) + t[i+1+len(k):]
		}
	}
	// A spell of three letters (Sap, Rip) is read only as it is written in a spell's own capitals, as "sap" and "rip" are words too; the longer names above need no such mark.
	for n := range known {
		if len(n) == 3 {
			if title := strings.ToUpper(n[:1]) + n[1:]; regexp.MustCompile(`\b` + regexp.QuoteMeta(title) + `\b`).MatchString(text) {
				found = append(found, n)
			}
		}
	}
	// the question's order, for the lines
	t0 := " " + normSpell(text) + " "
	sort.SliceStable(found, func(i, j int) bool {
		return strings.Index(t0, " "+normSpell(found[i])+" ") < strings.Index(t0, " "+normSpell(found[j])+" ")
	})
	if len(found) > 3 {
		found = found[:3]
	}
	return found
}

// SpellFacts is the facts for a question about when a class learns an ability or a rank, how many ranks a spell has, the levels a class trainer teaches at, or the level of a class
// trainer: every rank of the named spell and its level for the class the question names (else the character's class, else each class that has it), from class_spells; a plain
// statement when the class named has no such spell; the levels of a class with something new; the statement that the data holds no class trainer NPC or level. "" for any other question or without a
// dataset.
func SpellFacts(c character.Character, ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	text = notResurrectionSpell(text)
	text = resistPotionName.ReplaceAllString(text, " resist-potion ") // a Shadow Protection Potion is no priest's Shadow Protection
	text = worldBuffText(text)                                        // Rallying Cry of the Dragonslayer is no warrior rune ability and the Dire Maul buff is no druid's Maul
	named := text
	text = shortSpellAlias(formSpellAlias(c, stoneSpellAlias(c, petSpellAlias(c, pickPocketWord.ReplaceAllString(text, "Pick Pocket")))))
	stoneMade := stoneSpellWord.MatchString(named) && createStoneName.MatchString(text) // "how do I make a Healthstone" asks for the spell that makes it: its level answers
	text = trainerCharge.ReplaceAllString(antiVenomName.ReplaceAllString(text, " first-aid-antidote "), " trainer-fee ")
	var out []string
	classes := classesNamed(text)
	if trainerNPCLevelAsk.MatchString(text) {
		out = append(out, trainerNPCFact)
	}
	// A class quest that teaches a spell ("how do I get Tame Beast") is a question about when the class has the spell too.
	levelsAsk, spellAsk := trainerLevelsAsk.MatchString(text), spellLevelAsk.MatchString(text) || classQuestAsk.MatchString(text) || stoneMade
	if levelsAsk && !classTrainerWord.MatchString(text) && len(professionsNamed(" "+spokenForm(text)+" ")) > 0 {
		levelsAsk = false // "when should I go back to the cooking trainer" asks about a profession trainer, whose ranks are the profession rank facts, not the class trainer's levels
	}
	lv := askedLevel(text)
	family := spellFamilyNamed(text)
	haveAsk := spellHaveAsk.MatchString(text)
	if !levelsAsk && !spellAsk && lv == 0 && !family && !haveAsk {
		return strings.Join(out, "\n")
	}
	known := levelup.SpellClasses(ds)
	names := spellsNamed(known, text)
	if haveAsk && len(names) > 0 {
		spellAsk = true // "does a shaman have Astral Recall" asks whether the class has the spell: its levels answer it
	}
	if !levelsAsk && !spellAsk && lv == 0 && !family {
		return strings.Join(out, "\n")
	}
	if lv > 1 && len(names) == 0 && learnAtLevel.MatchString(text) && !levelNotSpell.MatchString(text) {
		cl := classes
		if len(cl) == 0 && c.Class != "" {
			cl = []string{strings.ToLower(c.Class)}
		}
		for _, k := range cl {
			out = append(out, levelLine(ds, k, lv))
		}
	}
	if family && len(names) == 0 {
		out = append(out, spellFamilyLines(c, ds, text, classes)...)
	}
	if !levelsAsk && !spellAsk {
		return strings.Join(out, "\n")
	}
	if levelsAsk && len(names) == 0 {
		cl := classes
		if len(cl) == 0 && c.Class != "" {
			cl = []string{strings.ToLower(c.Class)}
		}
		for _, k := range cl {
			if lv := levelup.TrainerLevels(ds, k); len(lv) > 0 {
				var s []string
				for _, n := range lv {
					s = append(s, strconv.Itoa(n))
				}
				out = append(out, fmt.Sprintf("Levels a %s learns a new ability or rank (class_spells; level 1 is what the class starts with, left out): %s. Give these as the levels a class trainer has something new; the data holds no training cost.", k, strings.Join(s, ", ")))
			}
		}
	}
	if spellAsk {
		lines := spellLevelLines(c, ds, text, classes, known, names)
		lines = append(lines, talentOnlyLines(c, ds, text, classes, known)...)
		if len(lines) > 0 {
			out = append(out, spellLevelHeader+"\n"+strings.Join(lines, "\n"))
		}
	}
	return strings.Join(out, "\n")
}

// talentOnlyLines is a line for each talent the question names that class_spells holds no row for (Shadowform, a priest talent): a talent point buys it, no class trainer teaches it, and
// the dataset holds no level for it, so a level asked for it is not one to give from memory. The class is the one the question names, else the character's.
func talentOnlyLines(c character.Character, ds store.DataStore, text string, classes []string, known map[string][]string) []string {
	if len(classes) == 0 && c.Class != "" {
		classes = []string{strings.ToLower(c.Class)}
	}
	t := " " + normSpell(minionSpell(text)) + " "
	var out []string
	for _, k := range classes {
		var found []string
		for name := range levelup.TalentNames(ds, k) {
			if _, ok := known[name]; ok || len(name) < 6 || !strings.Contains(t, " "+normSpell(name)+" ") {
				continue
			}
			found = append(found, name)
		}
		sort.Strings(found)
		for _, n := range found {
			out = append(out, fmt.Sprintf("- %s (%s): a talent (talent_nodes) with no class_spells row, so a talent point buys it, no class trainer teaches it, and the data holds no level for it (talent_nodes has no tier, row or level). Say so; give no level for it from memory.", titleSpell(n), k))
		}
	}
	return out
}

// firstTalentLevel is the level of a character's first talent point: none exists before it, whatever level class_spells lists a talent's spell at.
const firstTalentLevel = 10

const talentFloorNote = "no talent point exists before level 10 (the first comes at level 10, one more each level), so a talent cannot be had before level 10, and the data holds no talent tier to say how much later. Give no level below 10 for it."

// untrainedLine is the line for a spell the dataset lists for the class that no class trainer teaches: a talent, a rune ability, or the passive or effect half of another spell.
func untrainedLine(class string, u levelup.Untrained) string {
	switch u.Kind {
	case "talent":
		if u.Level < firstTalentLevel {
			return fmt.Sprintf("- %s (%s): a talent (talent_nodes), so a talent point buys it and no class trainer teaches it; class_spells lists it at level %d, but %s", u.Name, class, u.Level, talentFloorNote)
		}
		return fmt.Sprintf("- %s (%s): a talent (talent_nodes), so a talent point buys it and no class trainer teaches it; class_spells lists it at level %d, the lowest level it can be had at.", u.Name, class, u.Level)
	case "rune":
		return fmt.Sprintf("- %s (%s): a rune ability (class_spells lists it at level %d with a rune spell id), taught by a rune item, not by level or by a class trainer.", u.Name, class, u.Level)
	}
	return fmt.Sprintf("- %s (%s): the passive, effect or talent half of another spell (class_spells level %d); no class trainer teaches it as a spell of its own.", u.Name, class, u.Level)
}

// spellFamily is a group of one class's spells that a player asks for by the word for the group ("which totems does a shaman get", "what forms does a druid learn", "the warlock's summon
// spells"), not by the name of one spell: the shaman's totems, the druid's forms, the warlock's summons.
type spellFamily struct {
	class  string
	ask    *regexp.Regexp
	suffix string            // a member's name ends with it (lower case)
	prefix string            // or begins with it
	also   string            // or begins with this one (the greater blessings)
	extra  map[string]string // or is one of these (lower case name: what it is), a spell of the group that has no common name
	label  string
}

var spellFamilies = []spellFamily{
	{class: "shaman", ask: regexp.MustCompile(`(?i)\btotems?\b`), suffix: " totem", label: "totems"},
	{class: "druid", ask: regexp.MustCompile(`(?i)\b(?:forms?|shapeshift\w*)\b`), suffix: " form", label: "forms"},
	{class: "warlock", ask: regexp.MustCompile(`(?i)\b(?:summons?|summoning|demons?|minions?|pets?)\b`), prefix: "summon ", extra: map[string]string{"inferno": "summons the Infernal", "ritual of doom": "summons the Doomguard"}, label: "summon spells"},
	{class: "warrior", ask: regexp.MustCompile(`(?i)\bstances?\b`), suffix: " stance", label: "stances"},
	{class: "paladin", ask: regexp.MustCompile(`(?i)\bauras?\b`), suffix: " aura", label: "auras"},
	{class: "paladin", ask: regexp.MustCompile(`(?i)\bblessings?\b`), prefix: "blessing of ", also: "greater blessing of ", label: "blessings"},
}

// spellFamilyAsk is the wording of a question about when or at what level a group of spells is learned, or which of them a level has: a level, learning, getting, listing, "all", "first".
var spellFamilyAsk = regexp.MustCompile(`(?i)\bwhat are (?:the|all)\b|\b(?:levels?|lvl|when|learn\w*|train\w*|unlock\w*|gets?|list|all|available|first|second|next|new|which)\b`)

// spellFamilyEffect is a question about what a group of spells does, which the level facts do not answer: the family list is left to the questions that ask for levels or learning.
var spellFamilyEffect = regexp.MustCompile(`(?i)\b(?:effects?|duration|lasts?|range|cooldown|cost|mana|reagents?|works?|best|should|stack\w*|radius|tick\w*|bonus|buffs?|rage|lose|switch\w*|swap\w*|active)\b`)

// spellFamilyLevel is the character level a question puts on the group: "which totems can a level 20 shaman use".
var spellFamilyLevel = regexp.MustCompile(`(?i)\b(?:level|lvl)\s*(\d{1,2})\b`)

// spellFamilyNamed is true when the question names the group of spells of a class, in the words of a question for its levels.
func spellFamilyNamed(text string) bool {
	if !spellFamilyAsk.MatchString(text) || spellFamilyEffect.MatchString(text) {
		return false
	}
	for _, f := range spellFamilies {
		if f.ask.MatchString(text) {
			return true
		}
	}
	return false
}

func (f spellFamily) has(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	_, listed := f.extra[n]
	return f.suffix != "" && strings.HasSuffix(n, f.suffix) || f.prefix != "" && strings.HasPrefix(n, f.prefix) || f.also != "" && strings.HasPrefix(n, f.also) || listed
}

// spellFamilyLines is the lines for a question that asks for a class's group of spells by the word for it and no spell by name: every member of the group with the level of its first rank the trainer
// teaches, the first learned first, from class_spells (a talent in the group is named as one, with the level it can first be had at); with a character level in the question, the members by that level and
// those after it. The class is the one the question names, else the character's. Nothing for a question about what the group does, or a class that has no such group.
func spellFamilyLines(c character.Character, ds store.DataStore, text string, classes []string) []string {
	if !spellFamilyAsk.MatchString(text) || spellFamilyEffect.MatchString(text) {
		return nil
	}
	if len(classes) == 0 && c.Class != "" {
		classes = []string{strings.ToLower(c.Class)}
	}
	by := 0
	if m := spellFamilyLevel.FindStringSubmatch(text); m != nil {
		by, _ = strconv.Atoi(m[1])
	}
	var out []string
	for _, f := range spellFamilies {
		if !hasClass(classes, f.class) || !f.ask.MatchString(text) {
			continue
		}
		type member struct {
			text  string
			level int
		}
		var all []member
		for _, a := range levelup.Abilities(ds, f.class, nil) {
			if !f.has(a.Name) || len(a.Ranks) == 0 {
				continue
			}
			// the ranks are the trainer's: a talent's Rank 1, bought with a point, is already left out
			first, ranks := a.Ranks[0], a.Ranks
			s := fmt.Sprintf("%s level %d", a.Name, first.Level)
			if what := f.extra[strings.ToLower(a.Name)]; what != "" {
				s += " (" + what + ")"
			}
			if last := ranks[len(ranks)-1]; last.Rank > 1 && last.Level > first.Level {
				s += fmt.Sprintf(" (%d ranks, the highest at %d)", len(ranks), last.Level)
			}
			if a.Talent {
				s += " (a talent: a point buys Rank 1, the trainer teaches the later ranks)"
			}
			all = append(all, member{s, first.Level})
		}
		for _, u := range levelup.UntrainedSpells(ds, f.class, nil) {
			if u.Kind == "talent" && f.has(u.Name) {
				if u.Level < firstTalentLevel {
					all = append(all, member{fmt.Sprintf("%s (a talent: a point buys it, no trainer teaches it; class_spells lists it at level %d, but %s)", u.Name, u.Level, strings.TrimSuffix(talentFloorNote, ".")), u.Level})
					continue
				}
				all = append(all, member{fmt.Sprintf("%s (a talent: a point buys it, no trainer teaches it; the lowest level it can be had at is %d)", u.Name, u.Level), u.Level})
			}
		}
		if len(all) == 0 {
			continue
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].level < all[j].level })
		var now, later []string
		for _, m := range all {
			if by > 0 && m.level > by {
				later = append(later, m.text)
			} else {
				now = append(now, m.text)
			}
		}
		head := fmt.Sprintf("The %s's %s in class_spells (the level a spell becomes learnable, first learned first; the data does not say whether a trainer teaches one or a class quest does, and holds no effect or cost; give no %s from memory):", f.class, f.label, strings.TrimSuffix(f.label, "s"))
		if by > 0 {
			have := "none"
			if len(now) > 0 {
				have = strings.Join(now, "; ")
			}
			l := fmt.Sprintf("%s learnable by level %d: %s.", head, by, have)
			if len(later) > 0 {
				l += " Not yet at level " + strconv.Itoa(by) + ": " + strings.Join(later, "; ") + "."
			}
			out = append(out, l)
		} else {
			out = append(out, head+" "+strings.Join(now, "; ")+".")
		}
	}
	return out
}

// learnAtLevel is a verb of getting a spell, which with a level makes a question for what is learned there.
var learnAtLevel = regexp.MustCompile(`(?i)\b(?:learn\w*|train\w*|get|gets|gain\w*|unlock\w*|receive\w*|new)\b`)

// levelNotSpell is the thing a question asks for at a level that is no class spell: a flight path, a zone, a quest, gear, a ring, neck piece or trinket, an armor type, a bag, the hearthstone. "which flight paths should I get at level 20" is
// no question for what a class learns at level 20.
var levelNotSpell = regexp.MustCompile(`(?i)\b(?:flight ?(?:paths?|masters?|points?|nodes?)|zones?|areas?|quests?|gear|bags?|hearthstones?|rings?|necks?|necklaces?|amulets?|trinkets?|jewel(?:le)?ry|armou?r|cloth|leather|mail|plate)\b`)

// askedLevel is the character level a question names for what a class learns there, 0 when none or the question is not that kind.
func askedLevel(text string) int {
	if !spellsAtLevelAsk.MatchString(text) {
		return 0
	}
	m := spellsAtLevelAsk.FindStringSubmatch(text)
	for _, g := range m[1:] {
		if g != "" {
			n, _ := strconv.Atoi(g)
			return n
		}
	}
	return 0
}

// levelLine lists the abilities and ranks a class learns at exactly one level, from class_spells; "" when it learns none there.
func levelLine(ds store.DataStore, class string, level int) string {
	var items []string
	for _, a := range levelup.Abilities(ds, class, nil) {
		for _, r := range a.Ranks {
			if r.Level != level {
				continue
			}
			if a.Talent && r.Rank == a.Ranks[0].Rank && r.Level < firstTalentLevel {
				items = append(items, fmt.Sprintf("%s Rank %d (a talent: a point buys it, and %s)", a.Name, r.Rank, strings.TrimSuffix(talentFloorNote, ".")))
			} else if a.Talent && r.Rank == a.Ranks[0].Rank {
				items = append(items, fmt.Sprintf("%s Rank %d (a talent: a point buys it; the level is only the lowest it can be had at)", a.Name, r.Rank))
			} else if r.Rank > 0 {
				items = append(items, fmt.Sprintf("%s Rank %d", a.Name, r.Rank))
			} else {
				items = append(items, a.Name)
			}
		}
	}
	if len(items) == 0 {
		return fmt.Sprintf("Learned at level %d by a %s: no class_spells row has this level, so the class learns nothing new at it in the data. Say so; name no spell from memory.", level, class)
	}
	sort.Strings(items)
	more := ""
	if len(items) > maxLevelSpells {
		more = fmt.Sprintf(" and %d more", len(items)-maxLevelSpells)
		items = items[:maxLevelSpells]
	}
	return fmt.Sprintf("Learned at level %d by a %s (class_spells: the level a spell or rank becomes learnable; the data does not say whether a trainer teaches it or a quest does, and holds no training cost, so give none): %s%s. Give no other spell for this level from memory.", level, class, strings.Join(items, ", "), more)
}

// spellLevelLines is one line for each spell the question names and class it concerns.
func spellLevelLines(c character.Character, ds store.DataStore, text string, classes []string, known map[string][]string, names []string) []string {
	rank := askedRank(text)
	top := spellTopRank.MatchString(text)
	own := strings.ToLower(c.Class)
	var lines []string
	for _, n := range names {
		have := known[n]
		var want []string
		var none []string
		switch {
		case len(classes) > 0:
			for _, k := range classes {
				if hasClass(have, k) {
					want = append(want, k)
				} else {
					none = append(none, k)
				}
			}
		case hasClass(have, own):
			want = []string{own}
		default:
			want = have
			if len(want) > 4 {
				want = want[:4]
			}
		}
		shown := 0
		for _, k := range want {
			ab := levelup.Abilities(ds, k, map[string]bool{n: true})
			if len(ab) == 0 {
				if u := levelup.UntrainedSpells(ds, k, map[string]bool{n: true}); len(u) > 0 {
					lines = append(lines, untrainedLine(k, u[0]))
					shown++
				} else if len(classes) > 0 {
					none = append(none, k)
				}
				continue
			}
			r := rank
			if r == 0 {
				r = spellRankAfter(text, n)
			}
			l := abilityLine(ab[0], r, top)
			if r == 0 {
				l += rankAtLevelNote(ab[0], text, c, top)
			}
			lines = append(lines, l)
			shown++
		}
		for _, k := range none {
			l := fmt.Sprintf("- %s: no class_spells row for a %s", titleSpell(n), k)
			if shown == 0 && len(have) > 0 {
				l += " (the dataset lists it for: " + strings.Join(have, ", ") + ")"
			}
			lines = append(lines, l+". Say a "+k+" has no such spell in the data.")
		}
	}
	return lines
}

func hasClass(l []string, k string) bool {
	for _, x := range l {
		if x == k {
			return true
		}
	}
	return false
}

// titleSpell is a lower-cased spell name as the dataset spells it, when only the lower-case is known: each word capitalised.
func titleSpell(n string) string {
	w := strings.Fields(n)
	for i, s := range w {
		if i == 0 || !strings.Contains(" of the and to in a ", " "+s+" ") {
			w[i] = strings.ToUpper(s[:1]) + s[1:]
		}
	}
	return strings.Join(w, " ")
}

// abilityLine is "- Frostbolt (mage): Rank 1 level 4; Rank 2 level 8; ... Rank 11 level 60. 11 ranks." with what the question asked for.
func abilityLine(a levelup.Ability, rank int, top bool) string {
	var parts []string
	for _, r := range a.Ranks {
		if r.Rank == 0 {
			parts = append(parts, fmt.Sprintf("level %d", r.Level))
		} else {
			parts = append(parts, fmt.Sprintf("Rank %d level %d", r.Rank, r.Level))
		}
	}
	l := fmt.Sprintf("- %s (%s): %s.", a.Name, a.Class, strings.Join(parts, "; "))
	if last := a.Ranks[len(a.Ranks)-1]; last.Rank > 0 {
		l += fmt.Sprintf(" %d ranks, the highest Rank %d at level %d.", len(a.Ranks), last.Rank, last.Level)
		if rank > 0 {
			if hit := rankAt(a, rank); hit >= 0 {
				l += fmt.Sprintf(" Rank %d: level %d.", rank, hit)
			} else {
				l += fmt.Sprintf(" There is no Rank %d.", rank)
			}
		}
	} else if rank > 1 {
		l += fmt.Sprintf(" It has no ranks, so no Rank %d.", rank)
	}
	if top && a.Ranks[len(a.Ranks)-1].Rank == 0 {
		l += " It has one rank only."
	}
	if a.Quest != "" {
		l += " A class quest teaches it: " + a.Quest + "."
	}
	if a.Talent {
		if a.Ranks[0].Level < firstTalentLevel {
			l += " It is also a talent (talent_nodes): a talent point buys its first rank, not a trainer visit, and the trainer teaches the later ranks; Rank 1's class_spells level is " + strconv.Itoa(a.Ranks[0].Level) + ", but " + talentFloorNote
		} else {
			l += " It is also a talent (talent_nodes): a talent point buys its first rank, so Rank 1's level is the lowest it can be had at, not a trainer visit, and the trainer teaches the later ranks."
		}
	}
	return l
}

// rankNowAsk is a question for the rank a character has, can learn or should use at a level: "which rank of Frostbolt do I have at level 25", "what rank should I be using", "when is the next
// rank of Immolate".
var rankNowAsk = regexp.MustCompile(`(?i)\b(?:which|what|best|highest|current|newest|latest|next)\b[^.?!]{0,25}\branks?\b|\branks?\b[^.?!]{0,30}\b(?:do i|can i|should i|am i|will i|have|use|using|learn|train)\b`)

// rankLevelNamed is a level a question names for the rank it asks about: "at level 25", "by 30", "a level 12 mage".
var rankLevelNamed = regexp.MustCompile(`(?i)\b(?:level|lvl)\s*(\d{1,2})\b|\b(?:at|by)\s+(\d{1,2})\b`)

// rankAtLevelNote says which rank of the ability the class can have at a level and when the next one comes, from the ranks' own levels, so the model reads no list to find it. The level is the one the
// question names, else the character's own; "" when the question asks for no rank, the level is unknown or the ability has no ranks.
func rankAtLevelNote(a levelup.Ability, text string, c character.Character, top bool) string {
	if !rankNowAsk.MatchString(text) && !top || len(a.Ranks) == 0 || a.Ranks[len(a.Ranks)-1].Rank == 0 {
		return ""
	}
	lv := 0
	if m := rankLevelNamed.FindStringSubmatch(text); m != nil {
		lv, _ = strconv.Atoi(m[1] + m[2])
	} else if top {
		return "" // "the highest rank" with no level is the ability's top rank, not the one a level allows
	} else if c.Level != nil {
		lv = *c.Level
	}
	if lv <= 0 {
		return ""
	}
	var have, next *levelup.RankLevel
	for i := range a.Ranks {
		if a.Ranks[i].Level <= lv {
			have = &a.Ranks[i]
		} else if next == nil {
			next = &a.Ranks[i]
		}
	}
	var b strings.Builder
	switch {
	case have == nil:
		fmt.Fprintf(&b, " At level %d no rank is learnable yet.", lv)
	default:
		fmt.Fprintf(&b, " At level %d the highest rank learnable is Rank %d (level %d).", lv, have.Rank, have.Level)
	}
	if next != nil {
		fmt.Fprintf(&b, " The next, Rank %d, comes at level %d.", next.Rank, next.Level)
	} else {
		b.WriteString(" No higher rank follows.")
	}
	return b.String()
}

func rankAt(a levelup.Ability, rank int) int {
	for _, r := range a.Ranks {
		if r.Rank == rank {
			return r.Level
		}
	}
	return -1
}
