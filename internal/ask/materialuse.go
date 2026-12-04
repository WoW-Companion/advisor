package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// materialUseAsk is a question about what a crafting material is used for: what it makes, which recipes take it, or what a player can craft with it.
var materialUseAsk = regexp.MustCompile(`(?i)\b(?:used|use|uses|using)\b.{0,12}\b(?:for|in|by)\b|\bwhat (?:is|are|does|do)\b.{0,40}\b(?:for|used|uses?|need)\b|\b(?:craft|make|made|create|build|smith|sew|brew)\w*\b.{0,30}\b(?:with|from|out of|using)\b|\b(?:recipes?|crafts?|patterns?|plans?|formulas?|schematics?)\b.{0,30}\b(?:uses?|using|needs?|requires?|take|takes|with)\b|\bwhat\b.{0,20}\b(?:uses?|needs?|takes?|requires?)\b|\bneed\w*\b.{0,30}\bfor\b|\b(?:which|what)\b.{0,25}\b(?:enchants?|enchantments?|formulas?|recipes?|potions?|elixirs?|oils?)\b.{0,15}\b(?:needs?|uses?|takes?|requires?)\b|` + materialGoesAsk + `|` + materialListAsk)

// materialGoesAsk are the other ways to ask what a material is for: where it "goes into", which herbs or ores "make" a named potion or bar, and what a player holding a material "can brew".
const materialGoesAsk = `\b(?:go|goes|going)\s+(?:in|into)\b|\b(?:which|what)\s+(?:herbs?|ores?|bars?|materials?|reagents?|ingredients?|mats)\b.{0,25}\b(?:make|makes|go|goes|are needed|is needed|needed|used)\b|` +
	`\b(?:what|which)\b.{0,20}\b(?:can|could|should)\s+(?:i|we)\s+(?:make|brew|craft|create)\b`

// recipeSkillAsk is a question about the skill a craft is learned at or how to make one: "at what skill can I learn Transmute: Arcanite", "what tailoring skill for a Runecloth Bag", "how much alchemy do I need to
// transmute Arcanite", "can I transmute Iron to Gold", "how do I make an Arcanite Bar". It only adds a line when the question names a recipe or an item a recipe makes.
var recipeSkillAsk = regexp.MustCompile(`(?i)\b(?:what|which)\b.{0,30}\b(?:skill|level)\b|\bskill\b.{0,25}\b(?:needed|required|to (?:make|craft|learn|transmute))\b|` +
	`\bhow (?:much|high)\b.{0,30}\b(?:alchemy|blacksmithing|enchanting|engineering|leatherworking|tailoring|cooking|first aid|smithing)\b|` +
	`\b(?:how (?:do|can|would) (?:i|you)|can i|could i|am i able to)\b.{0,15}\b(?:make|craft|create|transmute|learn|brew|sew|smelt|forge)\b|` +
	`\b(?:who|which (?:profession|trade)|what (?:profession|trade))\b.{0,30}\b(?:makes?|crafts?|creates?|sews?|forges?|brews?)\b|` +
	`\bsmelt\w*\b.{0,40}\b(?:skill|needs?|requires?|requirements?|levels?)\b|\bwhen\b.{0,25}\b(?:start|begin|can|could)\b.{0,20}\bsmelt\w*\b|\b(?:what|which) (?:ores?|bars?)\b.{0,25}\b(?:makes?|gives?|smelts?)\b`)

// smeltingName reads "smelting Thorium Bars" and "smelt the copper ore" as the recipe's own "Smelt Thorium" and "Smelt Copper"; smeltMakes reads "what ore makes Bronze" the same way. smeltAliases adds the recipe
// names to the lower-cased question, so the recipe is found by its name whichever way the question puts the metal.
var (
	smeltingName = regexp.MustCompile(`\bsmelt(?:ing|s|ed)?\s+(?:(?:the|my|some|a|an)\s+)?(dark iron|[a-z]+)(?:\s+(?:bars?|ore))?\b`)
	smeltMakes   = regexp.MustCompile(`\b(?:ores?|bars?)\s+(?:that\s+)?(?:makes?|gives?)\s+(?:the\s+|a\s+|some\s+)?(dark iron|bronze|steel|copper|tin|silver|iron|gold|mithril|truesilver|thorium)\b`)
)

func smeltAliases(t string) string {
	for _, re := range []*regexp.Regexp{smeltingName, smeltMakes} {
		for _, m := range re.FindAllStringSubmatch(t, -1) {
			if m[1] != "bars" && m[1] != "ore" {
				t += " smelt " + m[1]
			}
		}
	}
	return t
}

// transmuteName turns "transmute Arcanite" and "transmuting an Iron to Gold" into the recipe's own spelling "transmute: arcanite", so the recipe is found by its name.
var transmuteName = regexp.MustCompile(`transmut(?:e|ing)\s+(?:an?\s+|the\s+)?`)

// transmuteListAsk, bagListAsk and the asks after them are the questions that ask for the transmutes there are, the bags a profession makes, the bars mining smelts, the goggles, helmets or bombs
// an engineer makes, or the rogue poisons and their ranks, rather than one recipe.
var (
	transmuteListAsk = regexp.MustCompile(`(?i)\btransmut(?:es|ations)\b`)
	bagListAsk       = regexp.MustCompile(`(?i)\b(?:bags|bag|quivers?|ammo pouch(?:es)?|pouches|satchels?)\b.{0,60}\b(?:which|what|list|biggest|bigger|largest|best|can|could|make|craft\w*)\b|\b(?:which|what|list|biggest|bigger|largest|best|can|could)\b.{0,60}\b(?:bags|bag|quivers?|ammo pouch(?:es)?|pouches|satchels?)\b`)
	bagRecipeName    = regexp.MustCompile(`(?i)\b(?:bag|quiver|pouch|satchel)\b`)
	bombName         = regexp.MustCompile(`(?i)bomb`)
	smeltListAsk     = regexp.MustCompile(`(?i)\bsmelt(?:s|ing)?\b.{0,40}\b(?:recipes?|list)\b|\b(?:which|what|list|all)\b.{0,40}\bsmelt(?:s|ing)?\b|\b(?:which|what|list|all)\b.{0,30}\bbars\b.{0,30}\bsmelt\w*\b`)
	gearListAsk      = regexp.MustCompile(`(?i)\b(?:which|what|list|all|can|could|best)\b.{0,50}\b(?:goggles|helm(?:et)?s|bombs)\b|\b(?:goggles|helm(?:et)?s|bombs)\b.{0,50}\b(?:are there|can|could|make|craft\w*|list)\b`)
	gogglesName      = regexp.MustCompile(`(?i)goggles|helmet|\bhelm\b`)
	engineerWord     = regexp.MustCompile(`(?i)\bengineer\w*`)
	poisonListAsk    = regexp.MustCompile(`(?i)\bpoisons\b.{0,50}\b(?:which|what|list|all|can|could|make|craft\w*|learn|know|available)\b|\b(?:which|what|list|all)\b.{0,50}\bpoisons\b`)
	poisonRankAsk    = regexp.MustCompile(`(?i)\branks?\b|\bversions?\b`)
	poisonFamilyName = regexp.MustCompile(`(?i)\b(instant|deadly|wound|crippling|mind[- ]?numbing|anesthetic)\s+poisons?\b`)
	poisonCureWord   = regexp.MustCompile(`(?i)\b(?:anti-?venoms?|bandages?|bandaging|cures?|cleanse|antidote)\b`)

	// elixirListAsk and gadgetListAsk ask for the elixirs of Alchemy or the gadgets of Engineering a skill reaches, with no recipe named: "which elixirs can I make at alchemy skill 1", "what engineering gadget can
	// I make at skill 100". skillCeiling is the skill the question gives.
	elixirListAsk   = regexp.MustCompile(`(?i)\b(?:which|what|list|all)\b.{0,50}\belixirs\b|\belixirs\b.{0,50}\b(?:are there|can i|could i|available|list|teach\w*|learn\w*|make|craft\w*)\b|\b(?:which|what)\s+(?:alchemy\s+)?elixir\s+(?:do|can|does|should|is|are|will)\b`)
	gadgetListAsk   = regexp.MustCompile(`(?i)\b(?:which|what|list|all)\b.{0,40}\b(?:gadgets?|gizmos?|engineering (?:recipes?|devices?|items?))\b|\b(?:gadgets?|gizmos?|engineering (?:recipes?|devices?|items?))\b.{0,40}\b(?:are there|can i|could i|do i|available|list|teach\w*|learn\w*|make|craft\w*|unlock\w*)\b`)
	alchemyWord     = regexp.MustCompile(`(?i)\balchem\w*\b`)
	engineeringWord = regexp.MustCompile(`(?i)\bengineer\w*\b`)
	skillCeiling    = regexp.MustCompile(`(?i)\b(?:skill|at|with)\s+(?:of\s+)?(\d{1,3})\b|\b(\d{1,3})\s+(?:skill|alchemy|engineering)\b`)
)

// skillGiven is the skill a question names ("at skill 100", "at 200 alchemy"), 0 when it names none.
func skillGiven(t string) int64 {
	m := skillCeiling.FindStringSubmatch(t)
	if m == nil {
		return 0
	}
	n, _ := strconv.ParseInt(m[1]+m[2], 10, 64)
	return n
}

// elixirSkillList and gadgetSkillList are true for a list of the elixirs or gadgets a skill reaches.
func elixirSkillList(t string) bool {
	return skillGiven(t) > 0 && elixirListAsk.MatchString(t) && alchemyWord.MatchString(t)
}

func gadgetSkillList(t string) bool {
	return skillGiven(t) > 0 && gadgetListAsk.MatchString(t) && engineeringWord.MatchString(t)
}

// poisonRanksFamily is the family a question about a poison's ranks names, in the recipe rows' spelling lower-cased ("deadly poison", "mind-numbing poison"), or "".
func poisonRanksFamily(t string) string {
	if !poisonRankAsk.MatchString(t) || poisonCureWord.MatchString(t) {
		return ""
	}
	m := poisonFamilyName.FindStringSubmatch(t)
	if m == nil {
		return ""
	}
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(m[1], " ", "-")), "-")) + " poison"
}

// craftListAsk is true for a question that asks for the transmutes there are, the bags a profession makes, the bars mining smelts, the goggles, helmets or bombs an engineer makes, or the rogue
// poisons and their ranks (a profession named for the bags).
func craftListAsk(text string) bool {
	if poisonCureWord.MatchString(text) {
		return false
	}
	return transmuteListAsk.MatchString(text) || bagListAsk.MatchString(text) && len(professionsNamed(" "+spokenForm(text)+" ")) > 0 || enchantSlotAsk(text) || kitMakerAsk.MatchString(text) ||
		smeltListAsk.MatchString(text) || gearListAsk.MatchString(text) && engineerWord.MatchString(text) || elixirSkillList(text) || gadgetSkillList(text) || poisonListAsk.MatchString(text) || poisonRanksFamily(strings.ToLower(text)) != ""
}

// maxListed is how many recipes a list line names; maxCeilingListed is how many of the recipes a skill reaches, the highest first dropped last.
const (
	maxListed        = 40
	maxCeilingListed = 12
)

// craftListLines are the lists a question asks for with no recipe named: every Alchemy transmute with its learn skill, the bag, quiver, ammo pouch and satchel recipes of the profession the question
// names, every Mining smelt, an engineer's goggles and helmets or bombs, and the Poisons recipes (a poison's ranks when the question names one), each with its learn skill, from the recipe rows. A
// learn skill the data calls an estimate is starred and the line says so. The rows hold no bag size, so a list gives none.
func craftListLines(ds store.DataStore, t string) []string {
	var lines []string
	var ceiling int64 // the skill a list reaches: only the recipes learned at or below it
	list := func(title, prof string, match func(string) bool) {
		recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		if err != nil {
			return
		}
		type rec struct {
			name     string
			skill    int64
			estimate bool
		}
		var rs []rec
		for _, r := range recs {
			if n := str(r["name"]); match(n) && (ceiling == 0 || numOf(r["learn_skill"]) <= ceiling) {
				rs = append(rs, rec{n, numOf(r["learn_skill"]), str(r["learn_skill_source"]) == "estimate"})
			}
		}
		if len(rs) == 0 {
			return
		}
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].skill != rs[j].skill {
				return rs[i].skill < rs[j].skill
			}
			return rs[i].name < rs[j].name
		})
		if ceiling > 0 && len(rs) > maxCeilingListed {
			title += fmt.Sprintf(" (the %d closest to it of %d)", maxCeilingListed, len(rs))
			rs = rs[len(rs)-maxCeilingListed:]
		}
		var parts []string
		estimates := false
		for i, r := range rs {
			if i == maxListed {
				parts = append(parts, fmt.Sprintf("and %d more", len(rs)-maxListed))
				break
			}
			star := ""
			if r.estimate {
				star, estimates = "*", true
			}
			parts = append(parts, fmt.Sprintf("%s (skill %d)%s", r.name, r.skill, star))
		}
		note := ""
		if estimates {
			note = "; a * marks a learn skill that is the data's own estimate, not a game value: say so"
		}
		lines = append(lines, fmt.Sprintf("- %s: %s; the recipe rows hold each one's skill and materials only%s", title, strings.Join(parts, ", "), note))
	}
	if transmuteListAsk.MatchString(t) {
		list("Alchemy transmutes", "Alchemy", func(n string) bool { return strings.HasPrefix(n, "Transmute: ") })
	}
	if bagListAsk.MatchString(t) {
		for _, prof := range professionsNamed(" " + spokenForm(t) + " ") {
			list(prof+" bags", prof, func(n string) bool { return bagRecipeName.MatchString(n) && !bombName.MatchString(n) })
		}
	}
	if kitMakerAsk.MatchString(t) {
		for _, prof := range []string{"Leatherworking", "Tailoring", "Blacksmithing", "Engineering"} {
			if kitName.MatchString(t) {
				list(prof+" armor kits", prof, func(n string) bool { return strings.HasSuffix(n, "Armor Kit") })
			}
			if quiverName.MatchString(t) {
				list(prof+" quivers and ammo pouches", prof, func(n string) bool { return quiverRecipe.MatchString(n) })
			}
		}
	}
	if elixirSkillList(t) {
		ceiling = skillGiven(t)
		list(fmt.Sprintf("Alchemy elixirs learned at skill %d or lower", ceiling), "Alchemy", func(n string) bool { return strings.Contains(n, "Elixir") })
		ceiling = 0
	}
	if gadgetSkillList(t) {
		ceiling = skillGiven(t)
		list(fmt.Sprintf("Engineering recipes (gadgets, devices, parts and explosives) learned at skill %d or lower", ceiling), "Engineering", func(string) bool { return true })
		ceiling = 0
	}
	if slot := enchantSlotList(t); slot != "" {
		enchantSlotLine(ds, slot, askedSkill(t), &lines)
	}
	if smeltListAsk.MatchString(t) {
		list("Mining smelts", "Mining", func(n string) bool { return strings.HasPrefix(n, "Smelt ") })
	}
	if gearListAsk.MatchString(t) && engineerWord.MatchString(t) {
		if regexp.MustCompile(`\bbombs\b`).MatchString(t) {
			list("Engineering bombs", "Engineering", bombName.MatchString)
		}
		if regexp.MustCompile(`\b(?:goggles|helm(?:et)?s)\b`).MatchString(t) {
			list("Engineering goggles and helmets", "Engineering", gogglesName.MatchString)
		}
	}
	if poisonCureWord.MatchString(t) {
		return lines
	}
	if family := poisonRanksFamily(t); family != "" {
		base := ""
		if recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Poisons", Max: "Poisons"}); err == nil {
			for _, r := range recs {
				if n := str(r["name"]); strings.HasPrefix(strings.ToLower(n), family) && (base == "" || len(n) < len(base)) {
					base = n
				}
			}
		}
		if base != "" {
			list(base+" ranks", "Poisons", func(n string) bool { return strings.HasPrefix(strings.ToLower(n), family) })
		}
	} else if poisonListAsk.MatchString(t) {
		list("Poisons (every rank)", "Poisons", func(string) bool { return true })
	}
	return lines
}

// materialListAsk is a question that asks for a craft's materials in the words players use for them: "what reagents does Mooncloth need", "what are the ingredients for X", "which mats for X",
// "what is X made of", "how many Rune Thread for a Runecloth Bag", "does X need Goldthorn", "what does X require".
const materialListAsk = `\b(?:reagents?|ingredients?|materials?|mats|components?)\b.{0,60}\b(?:for|of|does|do|need\w*|takes?|requires?|go(?:es)? into|used)\b|` +
	`\b(?:what|which|how (?:many|much))\b.{0,40}\b(?:reagents?|ingredients?|materials?|mats|components?)\b|` +
	`\b(?:made|crafted|created|built|brewed|sewn)\s+(?:of|from|out of|with)\b|` +
	`\b(?:does|do|did|will|can)\b.{0,50}\b(?:need|require|take|use)s?\b|` +
	`\bhow (?:many|much)\b.{0,40}\b(?:for|from|to (?:make|craft))\b|` +
	`\b(?:what|which)\s+(?:thread|cloth|leather|dyes?|bolts?|bars?|powders?|ores?|stones?)\b.{0,12}\b(?:for|in|into)\b`

// smeltByproductAsk is a question about what else smelting gives besides the bar.
var smeltByproductAsk = regexp.MustCompile(`(?i)\bsmelt\w*\b.{0,50}\b(?:by-?products?|extras?|anything (?:else|extra|more)|also (?:give|gives|get|make|makes|drop|drops|yield|yields)|bonus|besides|other than|gems?|stones?)\b|\b(?:by-?products?|extras?|anything else|gems?|stones?)\b.{0,40}\bsmelt\w*\b`)

// smeltByproductLine says what the Mining smelt rows make: one bar, and no second item. The smelts the question names get their own recipe, bar and ore.
func smeltByproductLine(ds store.DataStore, t string) string {
	recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Mining", Max: "Mining"})
	if err != nil {
		return ""
	}
	var named []string
	for _, r := range recs {
		name := str(r["name"])
		metal, ok := strings.CutPrefix(strings.ToLower(name), "smelt ")
		if !ok || !wordIn(t, metal) {
			continue
		}
		bar := ""
		if id := numOf(r["creates_item_id"]); id > 0 {
			if it, err := ds.Get("items", id); err == nil {
				bar = str(it["name"])
			}
		}
		if bar != "" {
			named = append(named, name+" makes "+bar+reagentClause(ds, numOf(r["spell_id"])))
		}
	}
	line := "- Smelting byproducts: each Mining smelt recipe row makes one item, the bar, and the data holds no second item, byproduct or chance of one for any smelt; say it gives the bar only and name no extra from memory"
	if len(named) > 0 {
		line += " (" + strings.Join(named, "; ") + ")"
	}
	return line
}

// maxUseItems is how many materials a question gets a line for; maxUseExamples is how many recipes a profession's line names.
const (
	maxUseItems    = 2
	maxUseExamples = 3
)

// spellRankLevelAsk is a question for the level a numbered rank of a spell is learned at: "what level do I get Corruption rank 3".
var spellRankLevelAsk = regexp.MustCompile(`(?i)\b(?:what|which|at what) level\b[^.?!]{0,50}\brank\s*\d{1,2}\b|\bwhen\b[^.?!]{0,20}\b(?:learn|get|train|have|unlock)\w*\b[^.?!]{0,40}\brank\s*\d{1,2}\b|\brank\s*\d{1,2}\b[^.?!]{0,30}\b(?:level|learn\w*|train\w*)\b`)

// craftWord is a word of a craft question: a recipe, a skill, a material or making something.
var craftWord = regexp.MustCompile(`(?i)\b(?:recipes?|craft\w*|mak(?:e|es|ing)|made|skill|reagents?|materials?|mats|ingredients?|patterns?|schematics?|formulas?|plans|profession|smith\w*|alchem\w*|enchant\w*|tailor\w*|leatherwork\w*|engineer\w*|cook\w*)\b`)

// MaterialUseFacts is the crafting uses of each item the question names and asks the use of, from the recipe reagent rows: how many recipes take it, which professions,
// and the first few recipes of each (lowest skill first). An item no recipe takes says so. "" for any other question, a question that names no item, or without a dataset.
func MaterialUseFacts(ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	if spellRankLevelAsk.MatchString(text) && !craftWord.MatchString(text) {
		return "" // the level of a spell's rank is the spell level line's, even when a recipe or a material has the spell's name (Corruption)
	}
	if (vendorPriceAsk.MatchString(text) || repairAsk.MatchString(text)) && !craftWord.MatchString(text) {
		return "" // what a vendor pays or charges and what a repair costs are priced by the item row and the gold line, not a quantity of a material for a recipe ("how much ... for")
	}
	useAsk := materialUseAsk.MatchString(text) || craftCostAsk.MatchString(text)
	enchantNamed := enchantGemAsk(text) || enchantShortAsk(text) // an enchant asked about by name has its recipe's line, whatever it is asked
	byproduct := smeltByproductAsk.MatchString(text)
	if !useAsk && !recipeSkillAsk.MatchString(text) && !craftListAsk(text) && !enchantNamed && !byproduct {
		return ""
	}
	t := smeltAliases(transmuteName.ReplaceAllString(strings.ToLower(text), "transmute: "))
	if byproduct {
		if l := smeltByproductLine(ds, t); l != "" {
			return craftUsesHead + l
		}
	}
	lines, covered := enchantRecipeLines(ds, t)
	if covered == nil {
		covered = map[string]bool{}
	}
	lines = append(lines, enchantShortLines(ds, t, covered)...)
	if enchantNamed && !useAsk && !recipeSkillAsk.MatchString(text) && !craftListAsk(text) {
		if len(lines) == 0 {
			return ""
		}
		return craftUsesHead + strings.Join(lines, "\n")
	}
	for _, l := range craftRecipeLines(ds, t, covered) {
		if len(lines) < maxUseItems {
			lines = append(lines, l)
		}
	}
	for _, id := range itemsNamed(ds, text) {
		if len(lines) >= maxUseItems {
			break
		}
		if it, err := ds.Get("items", id); err == nil && covered[strings.ToLower(str(it["name"]))] && madeByLine(ds, id) == "" {
			continue // an enchant's own line answers it; an item a recipe makes keeps its own line beside a recipe row of the same name
		}
		if !useAsk && madeByLine(ds, id) == "" {
			continue // a skill or how-to-make question is about a craft: an ore or a cloth that no recipe makes has no line
		}
		if line := materialUseLine(ds, id); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 || poisonRanksFamily(t) != "" {
		lines = append(lines, craftListLines(ds, t)...) // a poison's ranks are a list beside the recipe line of its first rank
	}
	if len(lines) == 0 {
		return ""
	}
	out := craftUsesHead + strings.Join(lines, "\n")
	if craftCostAsk.MatchString(text) {
		out += "\n" + craftCostFact
	}
	return out
}

// craftUsesHead opens the crafting uses line.
const craftUsesHead = "Crafting uses (what each material named is a reagent of, and what each recipe named is made from, from the recipe rows; answer from these, name no other recipe, material or use from memory):\n"

// craftCostAsk is a question about what a craft costs: a cost or price word beside making, crafting, cooking or enchanting, or the materials of one.
var craftCostAsk = regexp.MustCompile(`(?i)\b(?:costs?|prices?|how much|gold|cheap\w*|expensive|afford\w*|worth|profit\w*)\b.{0,50}\b(?:make|making|made|craft\w*|brew\w*|cook\w*|enchant\w*|materials?|ingredients?|reagents?)\b|\b(?:make|making|craft\w*|brew\w*|cook\w*|materials?|ingredients?|reagents?)\b.{0,50}\b(?:costs?|prices?|how much|gold|cheap\w*|expensive|afford\w*|worth|profit\w*)\b`)

// craftCostFact says the data holds no market price for a craft.
const craftCostFact = "Cost to make: the game data holds no Auction House or market price, so no gold cost, price or profit of a craft can be worked out; it holds the recipe's materials (above) and a vendor price (an item row's buy price) " +
	"only for an item a vendor sells. Say so; state no gold cost, price or profit from memory, and price only a material a vendor sells."

// itemsNamed are the ids of the items the question names in full: a linked [name], or a run of one to six words that is exactly an item's name (the longest run first,
// no word used twice). Reagents are what a question names, so items no recipe takes are dropped later.
func itemsNamed(ds store.DataStore, text string) []int64 {
	var ids []int64
	seen := map[int64]bool{}
	addOne := func(name string) bool {
		hits, _, err := names.Find(ds, names.Items, name, 1)
		if err != nil || len(hits) != 1 || names.Normalize(hits[0].Name) != names.Normalize(name) || seen[hits[0].ID] {
			return false
		}
		seen[hits[0].ID] = true
		ids = append(ids, hits[0].ID)
		return true
	}
	// add takes a name as written, or a plural of one ("Bronze Bars" is the Bronze Bar): the item's own name is the only match either way
	add := func(name string) bool {
		if addOne(name) {
			return true
		}
		n := len(name)
		return n > 4 && (name[n-1] == 's' || name[n-1] == 'S') && !strings.HasSuffix(strings.ToLower(name), "ss") && addOne(name[:n-1])
	}
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		add(strings.TrimSpace(m[1]))
	}
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '\'' || r == '-')
	})
	used := make([]bool, len(words))
	for n := 6; n >= 1; n-- {
		for i := 0; i+n <= len(words); i++ {
			if anyTrue(used[i:i+n]) || n == 1 && len(words[i]) < 5 {
				continue
			}
			if add(strings.Join(words[i:i+n], " ")) {
				for j := i; j < i+n; j++ {
					used[j] = true
				}
			}
		}
	}
	return ids
}

func anyTrue(b []bool) bool {
	for _, v := range b {
		if v {
			return true
		}
	}
	return false
}

// materialUseLine is the line for one item: "- Runecloth: a reagent of 30 recipes: Tailoring 20 (Runecloth Bag, ...), ...". "" for an item the dataset does not hold.
func materialUseLine(ds store.DataStore, id int64) string {
	item, err := ds.Get("items", id)
	if err != nil {
		return ""
	}
	name := str(item["name"])
	rows, err := ds.Filter("recipe_reagents", store.Range{Column: "reagent_item_id", Min: id, Max: id})
	if err != nil {
		return ""
	}
	type use struct {
		name  string
		skill int64
	}
	by := map[string][]use{}
	seen := map[int64]bool{}
	lo, hi := int64(1<<62), int64(0)
	for _, r := range rows {
		spell := numOf(r["spell_id"])
		seen[spell] = true
		lo, hi = min(lo, spell), max(hi, spell)
	}
	total := 0
	if len(seen) > 0 {
		recs, err := ds.Filter("recipes", store.Range{Column: "spell_id", Min: lo, Max: hi})
		if err != nil {
			return ""
		}
		for _, rec := range recs {
			if !seen[numOf(rec["spell_id"])] {
				continue
			}
			seen[numOf(rec["spell_id"])] = false // one use per recipe
			prof := str(rec["skill_line_name"])
			if prof == "" {
				prof = "another profession"
			}
			by[prof] = append(by[prof], use{str(rec["name"]), numOf(rec["learn_skill"])})
			total++
		}
	}
	made := madeByLine(ds, id)
	if total == 0 {
		if made != "" {
			return "- " + name + ": no recipe in the data takes it as a reagent; " + made
		}
		return "- " + name + ": no recipe in the data takes it as a reagent, so name no craft for it"
	}
	profs := make([]string, 0, len(by))
	for p := range by {
		profs = append(profs, p)
	}
	sort.Slice(profs, func(i, j int) bool {
		if len(by[profs[i]]) != len(by[profs[j]]) {
			return len(by[profs[i]]) > len(by[profs[j]])
		}
		return profs[i] < profs[j]
	})
	var parts []string
	for _, p := range profs {
		us := by[p]
		sort.SliceStable(us, func(i, j int) bool {
			if us[i].skill != us[j].skill {
				return us[i].skill < us[j].skill
			}
			return us[i].name < us[j].name
		})
		var ex []string
		for _, u := range us {
			if len(ex) < maxUseExamples {
				ex = append(ex, u.name)
			}
		}
		parts = append(parts, fmt.Sprintf("%s %d (%s)", p, len(us), strings.Join(ex, ", ")))
	}
	line := fmt.Sprintf("- %s: a reagent of %d recipes: %s", name, total, strings.Join(parts, "; "))
	if made != "" {
		line += "; " + made
	}
	return line
}

// maxMadeBy is how many recipes that make an item the made-by clause names.
const maxMadeBy = 2

// madeByLine is the clause saying which recipes make the item and what each takes, from the recipe rows: "made by Cooking recipe Boiled Clams (skill 50) from 1 Clam Meat, 1 Refreshing Spring Water".
// "" for an item no recipe makes. A question about what an item needs, or its ingredients, is answered from it, and an item a recipe makes is never said to have no craft.
func madeByLine(ds store.DataStore, id int64) string {
	recs, err := ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
	if err != nil || len(recs) == 0 {
		return ""
	}
	sort.SliceStable(recs, func(i, j int) bool { return numOf(recs[i]["spell_id"]) < numOf(recs[j]["spell_id"]) })
	var parts []string
	for _, rec := range recs {
		if len(parts) >= maxMadeBy {
			break
		}
		prof := str(rec["skill_line_name"])
		if prof == "" {
			prof = "a"
		}
		parts = append(parts, fmt.Sprintf("%s recipe %s%s%s%s", prof, str(rec["name"]), skillClause(rec), reagentClause(ds, numOf(rec["spell_id"])), smeltGuideClause(ds, rec)))
	}
	if len(parts) == 0 {
		return ""
	}
	return "it is made by " + strings.Join(parts, "; and by ")
}

// smeltGuideClause is the step of the wow-professions guide's route that makes the recipe: "; the wow-professions guide smelts it at Mining 65 to 75" for a Mining smelt, "; the wow-professions guide crafts
// it at Alchemy 90 to 120" for any other craft, or "" for a recipe the route has no step for. The guide's range is where a player makes it, beside the recipe's learn skill, which for most recipes is the data's
// own estimate; a player reads the two together.
func smeltGuideClause(ds store.DataStore, rec store.Row) string {
	spell, prof, name := numOf(rec["spell_id"]), str(rec["skill_line_name"]), str(rec["name"])
	if spell == 0 || prof == "" {
		return ""
	}
	rows, err := ds.Filter("profession_routes", store.Range{Column: "recipe_spell_id", Min: spell, Max: spell})
	if err != nil {
		return ""
	}
	verb := "crafts"
	if prof == "Mining" && strings.HasPrefix(name, "Smelt ") {
		verb = "smelts"
	}
	for _, r := range rows {
		if str(r["kind"]) == "craft" && str(r["profession"]) == prof && numOf(r["skill_to"]) > numOf(r["skill_from"]) {
			return fmt.Sprintf("; the wow-professions guide %s it at %s %d to %d", verb, prof, numOf(r["skill_from"]), numOf(r["skill_to"]))
		}
	}
	return ""
}

// skillClause is " (skill 175)" for a recipe row that holds a learn skill above 1, and " (skill 175, the data's own estimate)" when the row's learn_skill_source says the skill is an estimate: the
// answer must call an estimate one, as the colour and recipe-skill facts do. "" for a row with no learn skill.
func skillClause(r store.Row) string {
	n := numOf(r["learn_skill"])
	switch {
	case n <= 1:
		return ""
	case str(r["learn_skill_source"]) == "estimate":
		return fmt.Sprintf(" (skill %d, the data's own estimate)", n)
	}
	return fmt.Sprintf(" (skill %d)", n)
}

// reagentClause is " from 2 Strange Dust, 4 Large Brilliant Shard" for a recipe's spell, from the reagent rows, or " (the data lists no reagents for it)". A reagent row whose item the items table does not
// name is counted and said ("and 3 more materials the data holds no item name for"), so a partial list is never taken for the whole recipe.
func reagentClause(ds store.DataStore, spell int64) string {
	rows, err := ds.Filter("recipe_reagents", store.Range{Column: "spell_id", Min: spell, Max: spell})
	if err != nil {
		return " (the data lists no reagents for it)"
	}
	var mats []string
	unnamed := 0
	for _, r := range rows {
		it, err := ds.Get("items", numOf(r["reagent_item_id"]))
		if err != nil || str(it["name"]) == "" {
			unnamed++
			continue
		}
		mats = append(mats, fmt.Sprintf("%d %s", max(numOf(r["count"]), 1), str(it["name"])))
	}
	if len(mats) == 0 && unnamed == 0 {
		return " (the data lists no reagents for it)"
	}
	sort.Strings(mats)
	more := ""
	if unnamed > 0 {
		more = fmt.Sprintf("%d more material%s the data holds no item name for", unnamed, map[bool]string{true: "", false: "s"}[unnamed == 1])
	}
	switch {
	case len(mats) == 0:
		return " (the data lists " + more + ", and names none of them: name no material from memory)"
	case more != "":
		return " from " + strings.Join(mats, ", ") + " (and " + more + ": name none from memory)"
	}
	return " from " + strings.Join(mats, ", ")
}

// enchantRecipeLines is a line for each Enchanting formula ("Enchant Bracer - Minor Stamina") the lower-case question names (at most maxUseItems, the longest name first): the skill it needs and the
// materials of its recipe row. An enchant is no item (the dataset may hold an item of the same name that is no reagent of anything), so the item lookup cannot answer it. The second result is the
// lower-case names the lines cover, so the item lookup leaves an item of the same name out.
func enchantRecipeLines(ds store.DataStore, t string) (lines []string, covered map[string]bool) {
	recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Enchanting", Max: "Enchanting"})
	if err != nil {
		return nil, nil
	}
	var hits []store.Row
	for _, r := range recs {
		if name := str(r["name"]); strings.HasPrefix(name, "Enchant ") && wordIn(t, strings.ToLower(name)) {
			hits = append(hits, r)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(str(hits[i]["name"])) > len(str(hits[j]["name"])) })
	covered = map[string]bool{}
	var kept []string
	for _, r := range hits {
		name := str(r["name"])
		low := strings.ToLower(name)
		inside := false
		for _, k := range kept {
			inside = inside || strings.Contains(k, low)
		}
		if inside || len(lines) >= maxUseItems {
			continue
		}
		kept = append(kept, low)
		covered[low] = true
		lines = append(lines, enchantRecipeLine(ds, r))
	}
	return lines, covered
}

// enchantRecipeLine is the line of one Enchanting formula: the skill it needs, the materials of its recipe row and its slot.
func enchantRecipeLine(ds store.DataStore, r store.Row) string {
	name := str(r["name"])
	return fmt.Sprintf("- %s: an Enchanting recipe%s%s; it makes no item, the enchant goes on the gear%s", name, skillClause(r), reagentClause(ds, numOf(r["spell_id"])), enchantSlotClause(name))
}

// craftRecipeLines is a line for each recipe the lower-case question names by a recipe name that no item bears ("Transmute: Arcanite" makes Arcanite Bar, "Smelt Thorium" makes Thorium Bar), longest
// name first: the profession, the skill it needs, what it makes and its materials, from the recipe rows. A recipe named for the item it makes is the item lookup's, and an Enchanting formula the
// enchant lines'. The names are added to covered, so the item lookup leaves an item of the same name out.
func craftRecipeLines(ds store.DataStore, t string, covered map[string]bool) []string {
	recs, err := ds.Filter("recipes", store.Range{Column: "spell_id"})
	if err != nil {
		return nil
	}
	var hits []store.Row
	for _, r := range recs {
		name := str(r["name"])
		low := strings.ToLower(name)
		if len(low) < 6 || str(r["skill_line_name"]) == "Enchanting" || !strings.Contains(t, low) || !wordIn(t, low) {
			continue
		}
		if id := numOf(r["creates_item_id"]); id > 0 {
			if it, err := ds.Get("items", id); err == nil && strings.EqualFold(str(it["name"]), name) {
				continue
			}
		}
		hits = append(hits, r)
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(str(hits[i]["name"])) > len(str(hits[j]["name"])) })
	var kept []string
	var lines []string
	for _, r := range hits {
		name := str(r["name"])
		low := strings.ToLower(name)
		inside := false
		for _, k := range kept {
			inside = inside || k != low && strings.Contains(k, low) // a longer recipe name holds it; the same name twice is two rows
		}
		if inside || len(lines) >= maxUseItems {
			continue
		}
		kept = append(kept, low)
		covered[low] = true
		prof := str(r["skill_line_name"])
		if prof == "" {
			prof = "a"
		}
		rows := ""
		if n := sameName(recs, name, str(r["skill_line_name"])); n > 1 {
			rows = fmt.Sprintf(" (one of the %d rows the data holds for this name; they may differ)", n)
		}
		skill := skillClause(r)
		makes := ""
		if id := numOf(r["creates_item_id"]); id > 0 {
			if it, err := ds.Get("items", id); err == nil && str(it["name"]) != "" {
				makes = "; it makes " + str(it["name"])
			}
		}
		lines = append(lines, fmt.Sprintf("- %s: %s recipe%s%s%s%s%s", name, prof, skill, makes, reagentClause(ds, numOf(r["spell_id"])), smeltGuideClause(ds, r), rows))
	}
	return lines
}

// sameName is how many of the rows bear the name in the profession.
func sameName(rows []store.Row, name, prof string) int {
	n := 0
	for _, r := range rows {
		if str(r["name"]) == name && str(r["skill_line_name"]) == prof {
			n++
		}
	}
	return n
}

// kitMakerAsk is a question that asks which profession makes an armor kit, a quiver or an ammo pouch, or lists the armor kits there are: "which profession makes quivers", "what armor kits does
// leatherworking make", "list the armor kits".
var (
	kitMakerAsk  = regexp.MustCompile(`(?i)\b(?:which|what|who)\b.{0,40}\b(?:professions?|trades?|makes?|crafts?|creates?|sews?)\b.{0,40}\b(?:quivers?|ammo pouch(?:es)?|armou?r kits?)\b|\b(?:quivers?|ammo pouch(?:es)?|armou?r kits?)\b.{0,40}\b(?:made by|crafted by|which profession|what profession)\b|\b(?:which|what|list|all)\b.{0,30}\barmou?r kits?\b.{0,40}\b(?:there|are|make|can|craft\w*|skill|exist|available)\b|\b(?:list|all)\b.{0,20}\b(?:quivers|ammo pouch(?:es)?)\b|\b(?:can|could|does|do|may)\b.{0,30}\b(?:tailors?|leatherworkers?|blacksmiths?|engineers?|enchanters?|alchemists?|tailoring|leatherworking|blacksmithing|engineering)\b.{0,25}\b(?:make|craft|create|sew)\b.{0,15}\barmou?r kits?\b|\bhow\b.{0,20}\b(?:make|craft|create)\b.{0,10}\barmou?r kits\b|\barmou?r kits\b.{0,30}\b(?:as an?|with|for an?)\s+(?:leatherworker|tailor|blacksmith|engineer|leatherworking)\b`)
	kitName      = regexp.MustCompile(`(?i)\barmou?r kits?\b`)
	quiverName   = regexp.MustCompile(`(?i)\bquivers?\b|\bammo pouch(?:es)?\b`)
	quiverRecipe = regexp.MustCompile(`(?i)\bquiver\b|\bammo pouch\b`)
)

// enchantSlotWords are the words a player uses for the slot of an Enchanting formula, and the word its name gives the slot ("Enchant Bracer - Minor Stamina" is for the wrist).
var enchantSlotWords = []struct {
	re   *regexp.Regexp
	slot string
}{
	{regexp.MustCompile(`(?i)\boff[- ]?hands?\b`), "Off-Hand"},
	{regexp.MustCompile(`(?i)\bmain[- ]?hands?\b`), "Weapon"},
	{regexp.MustCompile(`(?i)\b(?:bracers?|wrists?|bracer slot)\b`), "Bracer"},
	{regexp.MustCompile(`(?i)\b(?:chests?|chest ?pieces?|robes?)\b`), "Chest"},
	{regexp.MustCompile(`(?i)\b(?:boots?|feet|foot)\b`), "Boots"},
	{regexp.MustCompile(`(?i)\b(?:cloaks?|capes?|back)\b`), "Cloak"},
	{regexp.MustCompile(`(?i)\b(?:2h|two[- ]?hand(?:ed|er)?)\b`), "2H Weapon"},
	{regexp.MustCompile(`(?i)\b(?:1h|one[- ]?hand(?:ed|er)?)\b`), "Weapon"},
	{regexp.MustCompile(`(?i)\b(?:gloves?|hands?|gauntlets?)\b`), "Gloves"},
	{regexp.MustCompile(`(?i)\bshields?\b`), "Shield"},
	{regexp.MustCompile(`(?i)\b(?:weapons?|swords?|axes?|maces?|daggers?)\b`), "Weapon"},
	{regexp.MustCompile(`(?i)\b(?:necks?|necklaces?|amulets?)\b`), "Necklace"},
	{regexp.MustCompile(`(?i)\brings?\b`), "Ring"},
	{regexp.MustCompile(`(?i)\b(?:helm|helmets?|head|legs?|pants|shoulders?|belts?|waist|trinkets?|bows?|guns?|staffs?|staves)\b`), ""},
}

// enchantSlotAsk is a question about which slot an Enchanting formula is for or which formulas a slot has: "what slot is Enchant Chest - Major Health for", "which enchants can I put on bracers".
var (
	enchantSlotAskRE = regexp.MustCompile(`(?i)\benchant(?:s|ing|ed|ments?)?\b`)
	enchantSlotCtxRE = regexp.MustCompile(`(?i)\b(?:slots?|go(?:es)? on|put on|goes? onto|fits?|work(?:s)? on|which (?:piece|pieces|gear|items?)|what (?:piece|pieces|gear|items?)|which enchants?|what enchants?|enchants? (?:are there|exist|do i have)|can i (?:enchant|put)|(?:which|what) (?:enchant\w* )?formulas?|enchants? (?:for|on)|formulas? (?:for|are for))\b|\benchant(?:ing)? (?:my|the|a|an|this|that|your|his|her|their)\b|\b(?:best|good|better|top|great|recommended|worth)\s+(?:\w+\s+){0,2}enchants?\b|\b(?:which|what)\s+(?:\w+\s+){1,2}enchants\b|\benchants\b[^.?!]{0,30}\b(?:available|can i (?:make|do|learn|craft|use|put)|(?:does|do) an? enchanter learn|do i learn)\b`)
	// enchantNotRE is a disenchant question, a question of levelling the profession (its skill, trainer or rod, "levelling enchanting"): no list of the formulas of a slot.
	enchantNotRE = regexp.MustCompile(`(?i)\b(?:disenchant\w*|enchanting (?:skill|trainer|rod|levelling|leveling)|level(?:l)?ing (?:up )?(?:my |the |your )?enchanting)\b`)
	// enchantSlotsAsk is a question of which slots can be enchanted, asked with no slot named; enchantPluralAsk is a question of which enchants there are, asked with no slot named.
	enchantSlotsAsk  = regexp.MustCompile(`(?i)\b(?:which|what)\s+(?:slots?|pieces?|parts?)\b[^.?!]{0,25}\benchant\w*|\benchant\w*\s+slots?\b|\bwhat can (?:i|you|be) enchant\w*|\bwhich (?:gear|items?)\b[^.?!]{0,15}\b(?:be|can i) enchanted?\b`)
	enchantPluralAsk = regexp.MustCompile(`(?i)\benchants\b|\benchant(?:ing)? formulas\b`)
)

func enchantSlotAsk(text string) bool {
	return enchantSlotAskRE.MatchString(text) && enchantSlotCtxRE.MatchString(text) && !enchantNotRE.MatchString(text) && !gemBag.MatchString(text)
}

// enchantSlotClause is what an Enchanting formula's name says of its slot: the word after "Enchant" up to the dash, "" for a name without one.
func enchantSlotClause(name string) string {
	slot := enchantSlot(name)
	if slot == "" {
		return ""
	}
	return fmt.Sprintf(" (slot: %s, the word after \"Enchant\" in the formula's name; the data holds no other slot rule)", slot)
}

func enchantSlot(name string) string {
	rest, ok := strings.CutPrefix(name, "Enchant ")
	if !ok {
		return ""
	}
	slot, _, ok := strings.Cut(rest, " - ")
	if !ok {
		return ""
	}
	return slot
}

// enchantSlotList is the slot a list question names, as the formulas' names spell it; "slots" for a question of which slots can be enchanted, "*" for one of which enchants a skill makes with no slot named, and "" when the
// question is not the question of which enchants a slot has.
func enchantSlotList(t string) string {
	if !enchantSlotAsk(t) {
		return ""
	}
	for _, w := range enchantSlotWords {
		if w.re.MatchString(t) {
			if w.slot == "" {
				return "?"
			}
			return w.slot
		}
	}
	switch {
	case enchantSlotsAsk.MatchString(t):
		return "slots"
	case enchantPluralAsk.MatchString(t) && askedSkill(t) > 0:
		return "*"
	}
	return ""
}

// askedSkill is the profession skill a question gives ("at skill 90", "with 75 Enchanting", "at 100"), 0 when it gives none.
func askedSkill(t string) int {
	m := skillAtNumber.FindStringSubmatch(t)
	for i := 1; i < len(m); i++ {
		if m[i] != "" {
			n, _ := strconv.Atoi(m[i])
			return n
		}
	}
	return 0
}

// enchantSlotLine adds the line of the Enchanting formulas of one slot with their learn skill, from the recipe rows; a slot no formula names says so and lists the slots the formulas do name. A skill the
// question gives (skill > 0) sets the formulas it can learn apart from the ones that need more. slot "*" lists the formulas that skill learns in every slot, and "slots" the slots the formulas name.
func enchantSlotLine(ds store.DataStore, slot string, skill int, lines *[]string) {
	recs, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: "Enchanting", Max: "Enchanting"})
	if err != nil {
		return
	}
	type rec struct {
		name     string
		slot     string
		skill    int64
		estimate bool
	}
	var rs []rec
	slots := map[string]int{}
	for _, r := range recs {
		n := str(r["name"])
		if s := enchantSlot(n); s != "" {
			slots[s]++
			if s == slot || slot == "*" {
				rs = append(rs, rec{n, s, numOf(r["learn_skill"]), str(r["learn_skill_source"]) == "estimate"})
			}
		}
	}
	var have []string
	for s := range slots {
		have = append(have, s)
	}
	sort.Strings(have)
	if slot == "slots" {
		var parts []string
		for _, s := range have {
			parts = append(parts, fmt.Sprintf("%s (%d formulas)", s, slots[s]))
		}
		*lines = append(*lines, "- Enchanting formulas by slot (the slot is the word after \"Enchant\" in a formula's name; the data holds no other slot rule, so a slot it names no formula for has no enchant in it): "+strings.Join(parts, ", "))
		return
	}
	if len(rs) == 0 {
		what := slot
		if slot == "?" {
			what = "that slot"
		}
		*lines = append(*lines, fmt.Sprintf("- Enchanting formulas for %s: none in the data; the formulas it holds are for %s (the slot is the word after \"Enchant\" in a formula's name)", what, strings.Join(have, ", ")))
		return
	}
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].skill != rs[j].skill {
			return rs[i].skill < rs[j].skill
		}
		return rs[i].name < rs[j].name
	})
	more := ""
	if skill > 0 { // the formulas the skill learns first; the rest need more skill
		var within []rec
		for _, r := range rs {
			if r.skill <= int64(skill) {
				within = append(within, r)
			}
		}
		if rest := len(rs) - len(within); rest > 0 {
			if len(within) == 0 {
				more = fmt.Sprintf("none is learnable at skill %d; the lowest needs skill %d (%s)", skill, rs[0].skill, rs[0].name)
			} else {
				more = fmt.Sprintf("%d more need more than skill %d, the next at skill %d (%s)", rest, skill, rs[len(within)].skill, rs[len(within)].name)
			}
		}
		rs = within
	}
	var parts []string
	estimates := false
	for i, r := range rs {
		if i == maxListed {
			parts = append(parts, fmt.Sprintf("and %d more", len(rs)-maxListed))
			break
		}
		star := ""
		if r.estimate {
			star, estimates = "*", true
		}
		parts = append(parts, fmt.Sprintf("%s (skill %d)%s", r.name, r.skill, star))
	}
	note := ""
	if estimates {
		note = "; a * marks a learn skill that is the data's own estimate, not a game value: say so"
	}
	head := "Enchanting formulas for " + slot + ":"
	if slot == "*" {
		head = fmt.Sprintf("Enchanting formulas at skill %d, every slot:", skill)
	}
	body := strings.Join(parts, ", ")
	if body == "" {
		body = "none"
	}
	if more != "" {
		body += "; " + more
	}
	*lines = append(*lines, fmt.Sprintf("- %s %s; the recipe rows hold each one's skill and materials only, no effect%s", head, body, note))
}
