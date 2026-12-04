package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The quest giver, turn-in, prerequisite and minimum level questions. The dataset names the NPC that gave a quest (an id in quests_observed) for a few quests, holds no turn-in NPC,
// no NPC position, no prerequisite or breadcrumb flag and no minimum level, so a question that asks for one gets the line that says so, and the player's own Questie (named in the
// quest tool's answer) is the only source of the answer.

// questGiverAsk is a question about who gives a quest or where it starts.
var questGiverAsk = regexp.MustCompile(`(?i)\bquest ?givers?\b|\b(?:who|which npc|what npc|where)\b.{0,30}\b(?:gives?|offers?|starts?|begins?|hands? out|picks? up|pick up|accepts?)\b.{0,25}\bquests?\b|\b(?:who|where|which npc)\b.{0,30}\bquests?\b.{0,30}\b(?:starts?|begins?|comes? from|is given|is offered|is picked up)\b|\bwhere\b.{0,20}\bget\b.{0,10}\b(?:the|that|this) quest\b`)

// questTurnInAsk is a question about who or where to hand a quest in to.
var questTurnInAsk = regexp.MustCompile(`(?i)\b(?:where|who|which npc|what npc)\b.{0,40}\b(?:turn(?:ed|ing)?|hand(?:ed|ing)?)\b.{0,25}\bin\b|\bturn-?in (?:npc|point|location|place)s?\b|\b(?:who|which npc|what npc|where)\b.{0,25}\b(?:takes?|accepts?|completes?|finish(?:es)?|ends?)\b.{0,25}\bquests?\b|\bwhere (?:does|do)\b.{0,30}\bquests?\b.{0,20}\b(?:end|finish)\b`)

// questPrereqAsk is a question about what comes before a quest, what it leads to, or a breadcrumb quest.
var questPrereqAsk = regexp.MustCompile(`(?i)\bprereq\w*\b|\bpre-?quests?\b|\bbread ?crumbs?\b|\bfollow[- ]?ups?\b|\b(?:what|which)\b.{0,15}\bquests?\b.{0,25}\b(?:leads?|sends?|unlocks?|opens?|comes? before|precedes?)\b|\b(?:what|which) quest\b.{0,20}\bbefore\b|\b(?:need|have|must|should) to (?:finish|complete|do)\b.{0,50}\bbefore\b|\bquests?\b[^.?!]{0,25}\b(?:required|needed|necessary)\b[^.?!]{0,10}\b(?:before|first|prior to)\b|\bquests?\b.{0,20}\bunlock\w*\b|\b(?:comes?|goes|go|do i do|must i do|done)\b[^.?!]{0,12}\b(?:before|prior to|ahead of)\b[^.?!]{0,25}\bquests?\b`)

// questOrderAsk is a question about the order of a quest chain in other words than before and after: the quest that comes after one, the first or next quest of a chain, a named chain or questline,
// and the quests that give access to a dungeon or raid.
var questOrderAsk = regexp.MustCompile(`(?i)\b(?:what|which)\b.{0,15}\bquests?\b.{0,25}\b(?:comes? after|after|follows?|following)\b|\bquests? (?:after|following)\b|\bfirst quests? (?:in|of|for)\b|\bquest ?chains?\b|\bquestlines?\b|` +
	`\bchains?\b.{0,30}\b(?:starts?|begins?|first|next|order)\b|\b(?:start|begin|before|after|finish|complete|next|first)\b.{0,30}\b[\w']+ chain\b|` +
	`\b(?:last|final|order|how many)\b.{0,40}\b[\w']+ (?:quest ?)?(?:chain|line)\b|\b(?:what|which) order\b.{0,40}\bquests?\b|` +
	`\bquests?\b.{0,25}\b(?:give|gives|giving|grant|grants|needed|required)\b.{0,15}\b(?:access|entry|entrance)\b|\b(?:need|require\w*)\b.{0,8}\b(?:a|any|the) quests?\b.{0,25}\b(?:enter|get into|open)\b`)

// questItemAsk is a question about the item a quest asks for and the creature that carries it: "which mob drops the quest item", "where does the quest item come from", "what do I need to
// collect for the quest". A quest item is not a quest giver, so questGiverAsk leaves it out.
var questItemAsk = regexp.MustCompile(`(?i)\bquest items?\b[^.?!]{0,60}\b(?:drops?|dropped|dropping|comes? from|came from|get|find|farm|loot|looted|carr(?:y|ies|ied)|located|found|where)\b|` +
	`\b(?:drops?|dropped|come from|comes from|get|find|farm|loot)\b[^.?!]{0,40}\bquest items?\b|` +
	`\b(?:mobs?|creatures?|monsters?|enemies|npcs?)\b[^.?!]{0,30}\bdrops?\b[^.?!]{0,40}\b(?:for|needed for|needed by|wants?|asks? for)\b[^.?!]{0,25}\bquests?\b|` +
	`\b(?:items?|things?)\b[^.?!]{0,20}\b(?:i need|we need|needed|required)\b[^.?!]{0,20}\b(?:for|to (?:finish|complete|do|turn in|hand in))\b[^.?!]{0,25}\bquests?\b|` +
	`\bwhat\b[^.?!]{0,20}\b(?:do i|must i|should i|to)\b[^.?!]{0,10}\b(?:collect|gather|bring|kill)\b[^.?!]{0,30}\bquests?\b`)

// questItemLoose is the wider form for a quest named by its title: "what mob drops the item I need for Stolen Silver".
var questItemLoose = regexp.MustCompile(`(?i)\b(?:mobs?|creatures?|monsters?|enemies)\b[^.?!]{0,30}\bdrops?\b|\bwhere\b[^.?!]{0,30}\bitems?\b[^.?!]{0,30}\b(?:drops?|dropped|come from|comes from)\b|\bitems?\b[^.?!]{0,20}\b(?:i need|we need|needed|required)\b|\bwhat\b[^.?!]{0,20}\b(?:collect|gather|bring)\b`)

// questItemFact says the data holds no link between a quest and the item or creature it asks for.
const questItemFact = "Quest items and what a quest asks for: the game data holds no quest objective (quests and quests_observed have no column for an item, a creature or a kill count a quest wants), so it cannot say which item a quest needs or which creature carries it. It holds a quest item only as an item row (quest class, or bound to a quest) with the loot rows players reported for it, and a quest item with no loot row has no source in it. Say so; name no quest's item, creature or kill count from memory. An item the player names gets its drop rows first (the creature and the share of kills players saw it drop on); the quest tool gives the objective text where the player's own Questie knows the quest."

// questSideLoose is the race, class or faction side of a question that names a quest by its title: "can an Alliance player do Sharptalon's Claw", "who can do A Rogue's Deal", "is Tharil'zun a Horde quest".
var questSideLoose = regexp.MustCompile(`(?i)\b(?:only|restricted|exclusive|locked|available|open|limited)\b[^.?!]{0,20}\b(?:to|for)\b|\bwho can\b[^.?!]{0,15}\b(?:do|take|start|get|pick up|accept|complete)\b|\bwhich (?:race|races|class|classes|faction|side|sides)\b|\b(?:require|requires|requiring|need|needs) (?:a |an |the )?(?:certain |specific |particular )?(?:race|class|faction|side)\b|\b(?:can|could|may|able)\b[^.?!]{0,20}\b(?:horde|alliance|human|orc|dwarf|gnome|troll|tauren|undead|night ?elf|forsaken|warrior|rogue|mage|priest|warlock|hunter|druid|shaman|paladin)s?\b|\b(?:horde|alliance)(?:-only)? quest\b|\b(?:class|race|faction)[- ](?:only|specific|locked|restricted)\b`)

// chainGear is the armor or spell a word "chain" belongs to, which is no quest chain.
var chainGear = regexp.MustCompile(`(?i)\bchain ?(?:mail|armou?r|helm|gloves|boots|legs|leggings|bracers|belt|shoulders?|coif|hauberk|vest|lightning|heal|healing|spell|breastplate|gauntlets|chestpiece|tunic|girdle|wraps?)\b|\bchains of\b`)

// questLevelLoose, questGiverLoose, questTurnInLoose and questPrereqLoose are the wider forms of the same questions that carry no word "quest": the player names the quest by its title ("what is
// the minimum level for Dusky Crab Cakes?"). They count only when the question names a quest the dataset holds.
var (
	questLevelLoose  = regexp.MustCompile(`(?i)\b(?:min(?:imum)?|lowest|required)\b.{0,15}\blevels?\b|\bwhat level\b.{0,25}\b(?:to|do i need|must i|can i)\b|\blevels?\b.{0,20}\b(?:to|do i need to) (?:start|accept|pick up|take|get)\b`)
	questGiverLoose  = regexp.MustCompile(`(?i)\b(?:who|which npc|what npc|where)\b.{0,25}\b(?:gives?|offers?|starts?|begins?|picks? up|pick up|accepts?|get)\b|\bwho\b.{0,15}\bgave\b`)
	questTurnInLoose = regexp.MustCompile(`(?i)\b(?:who|where|which npc)\b.{0,30}\b(?:turn(?:ed|ing)?|hand(?:ed|ing)?|takes?|accepts?|finish(?:es)?|ends?)\b`)
	questPrereqLoose = regexp.MustCompile(`(?i)\b(?:before|after|leads? to|unlocks?|comes? (?:before|after)|needed first|first)\b`)
	questXPLoose     = regexp.MustCompile(`(?i)\b(?:xp|exp|experience)\b`)
)

const (
	questMinLevelFact = "Quest minimum level: the game data holds no minimum level to pick up or accept a quest (quests has a level column with no values, and no minimum level), only the level players report for it (quests_observed). Say so; give no level needed to start a quest from memory, and do not take its reported level for a minimum."
	questGiverFact    = "Quest givers and where a quest starts: the game data names the NPC that gave a quest (an id in quests_observed, with a name only when the npcs table holds the NPC) for a few quests only, and holds no NPC position, no coordinates and no zone for an NPC. Say so; name no quest giver, place or coordinates from memory. The quest tool names the giver and its zone where the player's own Questie knows the quest."
	questTurnInFact   = "Quest turn-in: the game data holds no turn-in NPC for any quest (turn_in_npc_id of quests_observed is empty on every row) and no NPC position, so it says nothing on where a quest is handed in or whether that is the NPC that gave it. Say so; name no turn-in NPC, place or coordinates from memory. The quest tool names the turn-in and its zone where the player's own Questie knows the quest."
	questRewardsFact  = "Quest rewards: the game data holds no reward for any quest: no reward item or choice, no gold, silver or copper and no reputation (quests_observed holds the title, level, side and zone of a quest; loot_sources holds no quest reward row). Say so; name no reward item, amount of money or reputation from memory. What the quest gave in the player's own game is listed above only when their capture has it."
	questPrereqFact   = "Quest prerequisites, follow-ups and breadcrumbs: the game data holds no prerequisite quest, no follow-up or breadcrumb flag and no quest that sends the player to a dungeon; its quest_lines hold the order of three lines only (none a breadcrumb, none a class's) and instance_quests only tags the quests of a dungeon. Say so; name no prerequisite, next quest or breadcrumb from memory. The quest tool lists what a quest comes after and leads to where one of those lines or the player's own Questie holds the quest."
)

// questRewardsAsk is a question about what a single quest gives: the gold, an item, a choice or reputation, with the word quest. A question questRewardAsk or questXPAsk answers is left to them.
var questRewardsAsk = regexp.MustCompile(`(?i)\bquests?\b[^.?!]{0,60}\b(?:gives?|giving|pays?|paying|grants?|awards?|rewards?|rewarding|choice of (?:items?|rewards?)|reward choices?)\b|\b(?:pick|choose|select)\b[^.?!]{0,30}\b(?:reward|rewards)\b[^.?!]{0,30}\bquests?\b|\b(?:get|gets|receive|receives|earn|earns|win)\b[^.?!]{0,40}\bfrom\b[^.?!]{0,40}\bquests?\b|\b(?:gold|money|silver|copper)\b[^.?!]{0,12}\brewards?\b[^.?!]{0,30}\bquests?\b|\bquests?\b[^.?!]{0,40}\b(?:best|most|biggest)\b[^.?!]{0,15}\b(?:gold|money|rewards?)\b|\b(?:best|most|biggest)\b[^.?!]{0,15}\b(?:gold|money)\b[^.?!]{0,15}\brewards?\b|\b(?:pick|choose|take|select|want|should|best|better)\b[^.?!]{0,60}\b(?:from|out of|of) (?:this|that|the|a|my) quests?\b|\bquest (?:reward )?choices?\b`)

// questRewardsLoose is the wider form for a quest named by its title: "what does Stolen Silver give", "how much gold does Stolen Silver pay".
var questRewardsLoose = regexp.MustCompile(`(?i)\b(?:rewards?|pays?|paying|grants?|awards?)\b|\b(?:pick(?: (?:the|a|an|one|between|from|my|your)\b|s\b)|choose|chooses|choice|choices|select)\b|\b(?:fixed|set) (?:items?|rewards?)\b|\b(?:what|which|how much|how many)\b[^.?!]{0,60}\bgives?\b|\b(?:get|receive)\b[^.?!]{0,20}\bfrom\b`)

// questLimitFacts is the no-data line of each quest giver, turn-in, prerequisite or breadcrumb question the text asks (the first three topics of the quest questions; the minimum level has
// its own line in limitTopics).
func questLimitFacts(text string) []string {
	var out []string
	if questGiverAsk.MatchString(text) && !questItemAsk.MatchString(text) {
		out = append(out, questGiverFact)
	}
	if questItemAsk.MatchString(text) {
		out = append(out, questItemFact)
	}
	if questTurnInAsk.MatchString(text) && !tierTokenAsked(text) { // a tier set token's turn-in is the tier token line's
		out = append(out, questTurnInFact)
	}
	if (questPrereqAsk.MatchString(text) && !levelCapPrepAsk.MatchString(text)) || questOrderAsk.MatchString(text) && !chainGear.MatchString(text) { // getting ready for the level cap is no quest prerequisite
		out = append(out, questPrereqFact)
	}
	if questRewardsAsk.MatchString(text) && !questRewardAsk.MatchString(text) && !questXPAsk.MatchString(text) {
		out = append(out, questRewardsFact)
	}
	return out
}

// questTitleMinRune is the shortest title (letters and digits) a question may name a quest by: shorter ones are common words.
const questTitleMinRune = 8

// NamedQuestFacts is the no-data line of a quest question that names a quest by its title and has no word "quest" ("what is the minimum level for Dusky Crab Cakes?"): the lines LimitFacts
// does not already give. The prerequisite line is left out for a quest that sits in one of the dataset's quest lines, whose order the quest tool gives. "" when the text names no quest of
// quests_observed or asks none of these things.
func NamedQuestFacts(ds store.DataStore, text string) string {
	if ds == nil || !(dungeonQuestCountAsk.MatchString(text) || dungeonQuestNamedAsk.MatchString(text) || dungeonQuestAsk.MatchString(text) || questItemLoose.MatchString(text) || questSideLoose.MatchString(text) || questXPLoose.MatchString(text) || questRewardsLoose.MatchString(text) || questLevelLoose.MatchString(text) || questGiverLoose.MatchString(text) || questTurnInLoose.MatchString(text) || questPrereqLoose.MatchString(text) || questGroupLoose.MatchString(text)) {
		return ""
	}
	if dungeonQuestCountAsk.MatchString(text) {
		if line := dungeonQuestCountLine(ds, text); line != "" {
			return line
		}
	}
	ids := namedQuests(ds, text)
	headingLine := ""
	if cut := partyWords.ReplaceAllString(text, " "); questGroupLoose.MatchString(cut) || questGroupAsk.MatchString(cut) {
		headingLine = headingGroupLine(ds, text)
	}
	var dungeonLine string
	if dungeonQuestNamedAsk.MatchString(text) && dungeons.Mentioned(ds, nil, text) != "" && !strings.Contains(LimitFacts(text), firstWords(dungeonQuestFact)) {
		dungeonLine = dungeonQuestFact
	}
	if len(ids) == 0 {
		return strings.TrimSpace(dungeonLine + "\n" + headingLine)
	}
	inLine := true
	for _, id := range ids {
		inLine = inLine && quests.Of(ds, id).Found
	}
	have := LimitFacts(text)
	var want []string
	add := func(on bool, line string) {
		if on && !strings.Contains(have, firstWords(line)) {
			want = append(want, line)
		}
	}
	add(questXPLoose.MatchString(text), questXPFact)
	add(questRewardsLoose.MatchString(text) && !questRewardAsk.MatchString(text) && !questXPAsk.MatchString(text), questRewardsFact)
	add(questLevelLoose.MatchString(text), questMinLevelFact)
	add(questGiverLoose.MatchString(text), questGiverFact)
	add(questTurnInLoose.MatchString(text), questTurnInFact)
	add(questPrereqLoose.MatchString(text) && !inLine, questPrereqFact)
	add(questItemLoose.MatchString(text), questItemFact)
	rowGiven := false // the named quest's row (faction, heading, level, tag) is given once
	if questSideLoose.MatchString(text) && !raceQuestAsk.MatchString(text) {
		want = append(want, raceQuestFact+namedQuestSides(ds, ids))
		rowGiven = true
	}
	add(questGroupLoose.MatchString(text), questGroupFact)
	if dungeonLine != "" {
		want = append(want, dungeonLine+namedQuestSides(ds, ids))
		rowGiven = true
	} else if dungeonQuestAsk.MatchString(text) { // the kind-only dungeon line is LimitFacts's: the named quest's row (its heading and its tag) is added to it
		want = append(want, strings.TrimSpace(namedQuestSides(ds, ids)))
		rowGiven = true
	}
	if (questGroupLoose.MatchString(text) || questGroupAsk.MatchString(text)) && !rowGiven { // a group question names the tag a player gave the quest, which is the only group fact the data holds
		if row := namedQuestTags(ds, ids); row != "" {
			want = append(want, row+" A \"group\" or \"dungeon\" tag is a player's mark, no size; an empty tag says nothing.")
		}
	}
	if headingLine != "" {
		want = append(want, headingLine)
	}
	return strings.Join(want, "\n")
}

// NamedQuestGroupGuide is true for a question about the group, party or elite status of a quest the text names by its title (no word "quest"): the data holds a players' tag on some quests and no
// group size, so a guide page may be read for the rest.
func NamedQuestGroupGuide(ds store.DataStore, text string) bool {
	return ds != nil && questGroupLoose.MatchString(text) && strings.Contains(NamedQuestFacts(ds, text), firstWords(questGroupFact))
}

// dungeonQuestCountLine is what the dataset ties to the dungeon a count question names: the number of quests its instance_quests rows hold, as the least the dungeon has, or that it holds none. "" when no dungeon is named
// or the dataset has none of the table.
func dungeonQuestCountLine(ds store.DataStore, text string) string {
	name := dungeons.Mentioned(ds, nil, text)
	n, ok := dungeons.QuestCount(ds, name)
	if !ok {
		return ""
	}
	if n == 0 {
		return fmt.Sprintf("What the data holds for %s: no quest filed under its heading (instance_quests has no row for it). That is a gap of the data, not a dungeon with no quests: give no count, say a guide page lists them.", name)
	}
	return fmt.Sprintf("What the data holds for %s: %d quest(s) filed under its heading (instance_quests, both sides, from the quests the data knows). That is the least it has, not its total; give no other count from memory, and a guide page lists them all.", name, n)
}

// namedQuestSides is what quests_observed holds of the side of each quest a question names: the faction the players who reported it were of, or that none is given. It is a dataset value, not a rule of the game.
func namedQuestSides(ds store.DataStore, ids []int64) string {
	var out []string
	for _, id := range ids {
		rows, err := ds.Filter("quests_observed", store.Range{Column: "quest_id", Min: id, Max: id})
		if err != nil || len(rows) == 0 {
			continue
		}
		r := rows[0]
		title, _ := r["title"].(string)
		side, _ := r["faction"].(string)
		if side == "" {
			side = "no faction given"
		}
		cat, _ := r["category"].(string)
		lvl := "no level"
		if n, ok := r["level"].(int64); ok && n > 0 {
			lvl = fmt.Sprintf("level %d", n)
		}
		tag, _ := r["tag"].(string)
		if tag == "" {
			tag = "no tag"
		}
		out = append(out, fmt.Sprintf("%s: faction %s, heading %q, %s, tag %s", title, side, cat, lvl, tag))
		if len(out) == 3 {
			break
		}
	}
	if len(out) == 0 {
		return ""
	}
	return " What quests_observed holds for the quest named: " + strings.Join(out, "; ") + "."
}

// firstWords is a fact's heading, the words before its first colon.
func firstWords(line string) string {
	head, _, _ := strings.Cut(line, ":")
	return head + ":"
}

// namedQuests are the quests of quests_observed whose title the text holds (an exact title, whole words, no case or accents).
func namedQuests(ds store.DataStore, text string) []int64 {
	rows, err := ds.Filter("quests_observed", store.Range{Column: "quest_id", Min: int64(1)})
	if err != nil {
		return nil
	}
	norm := " " + names.Normalize(text) + " "
	words := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' })
	var ids []int64
	for _, r := range rows {
		title, _ := r["title"].(string)
		n := names.Normalize(title)
		if len([]rune(strings.ReplaceAll(n, " ", ""))) >= questTitleMinRune && strings.Contains(norm, " "+n+" ") || shortTitleNamed(title, words) {
			id, _ := r["quest_id"].(int64)
			ids = append(ids, id)
		}
	}
	return ids
}

// headingSuffix are the last words of a zone's name a player leaves off ("Hillsbrad" for Hillsbrad Foothills, "Stranglethorn" for Stranglethorn Vale, "Redridge" for Redridge Mountains).
var headingSuffix = map[string]bool{"vale": true, "foothills": true, "mountains": true, "highlands": true, "glades": true, "forest": true, "marsh": true, "marshes": true, "hills": true, "plains": true, "wastes": true, "valley": true, "peaks": true}

// headingShortName is a normalized zone heading without its last word when that word is one players leave off and what stays is at least six letters ("hillsbrad foothills" gives "hillsbrad");
// "" for any other heading.
func headingShortName(norm string) string {
	i := strings.LastIndex(norm, " ")
	if i < 0 || !headingSuffix[norm[i+1:]] || len([]rune(norm[:i])) < 6 {
		return ""
	}
	return norm[:i]
}

// shortTitleNamed is true for a quest whose whole title is one capitalised word of six or seven letters ("Arikara") that the question holds spelt the same and not as its first word: a title that short is
// otherwise too common a word to name a quest by (questTitleMinRune).
func shortTitleNamed(title string, words []string) bool {
	if n := len([]rune(title)); n < 6 || n >= questTitleMinRune || strings.ContainsAny(title, " '-") {
		return false
	}
	for i, w := range words {
		if i > 0 && w == title {
			return true
		}
	}
	return false
}

// partyWords are the people of a group ("summon a party member"): cut from a question before its group words are looked for, they name no quest, so no zone's tagged quests are listed for it.
var partyWords = regexp.MustCompile(`(?i)\b(?:party|group) members?\b`)

// maxHeadingQuests caps the quests listed for one heading.
const maxHeadingQuests = 8

// headingGroupLine is, for each quest heading (a zone, a dungeon or a class) a group, elite or party size question names, the quests of quests_observed under it that a player tagged "group" or
// "dungeon", with their level and side, and that the data holds no size for any of them. "" when the text names no heading. The line opens with the group fact's own heading so a guide page may be read.
func headingGroupLine(ds store.DataStore, text string) string {
	rows, err := ds.Filter("quests_observed", store.Range{Column: "quest_id", Min: int64(1)})
	if err != nil {
		return ""
	}
	norm := " " + names.Normalize(text) + " "
	byHeading := map[string][]store.Row{}
	var headings []string
	for _, r := range rows {
		cat, _ := r["category"].(string)
		if cat == "" {
			continue
		}
		if _, ok := byHeading[cat]; !ok {
			if n := names.Normalize(cat); len([]rune(strings.ReplaceAll(n, " ", ""))) >= questTitleMinRune-2 && (strings.Contains(norm, " "+n+" ") || strings.Contains(norm, " "+headingShortName(n)+" ") && headingShortName(n) != "") {
				headings = append(headings, cat)
				byHeading[cat] = nil
			} else {
				continue
			}
		}
		byHeading[cat] = append(byHeading[cat], r)
	}
	if len(headings) == 0 {
		return ""
	}
	sort.Strings(headings)
	var parts []string
	for _, h := range headings {
		var tagged []store.Row
		for _, r := range byHeading[h] {
			if tag, _ := r["tag"].(string); tag != "" {
				tagged = append(tagged, r)
			}
		}
		sort.SliceStable(tagged, func(i, j int) bool { return num(tagged[i]["level"]) < num(tagged[j]["level"]) })
		if len(tagged) == 0 {
			parts = append(parts, fmt.Sprintf("under %s no quest carries a tag (that is no sign of a solo quest)", h))
			continue
		}
		var list []string
		for i, r := range tagged {
			if i == maxHeadingQuests {
				list = append(list, fmt.Sprintf("and %d more", len(tagged)-maxHeadingQuests))
				break
			}
			title, _ := r["title"].(string)
			tag, _ := r["tag"].(string)
			side, _ := r["faction"].(string)
			if side == "" {
				side = "no faction given"
			}
			list = append(list, fmt.Sprintf("%s (level %d, %s tag, %s)", title, num(r["level"]), tag, side))
		}
		parts = append(parts, fmt.Sprintf("under %s players tagged: %s", h, strings.Join(list, "; ")))
	}
	extra := ""
	for _, h := range headings {
		if dungeons.Mentioned(ds, nil, h) != "" {
			extra = fmt.Sprintf(" A dungeon takes a party of %d players (the instances rows), so a quest inside one is done with up to %d.", dungeons.DungeonParty, dungeons.DungeonParty)
			break
		}
	}
	return "Elite and group quests: the quests players tagged, by heading (quests_observed), " + strings.Join(parts, ". ") + ". The tag is a player's mark; the data holds no suggested group size for any quest. Say so; name no size or elite status from memory." + extra
}

// maxNamedTags caps the rows listed for the quests a group question names.
const maxNamedTags = 5

// namedQuestTags is what quests_observed holds of the tag, level, side and heading of each quest a group question names, the tagged rows first (a title can sit on several rows, and the tag is on one of them).
func namedQuestTags(ds store.DataStore, ids []int64) string {
	var tagged, plain []string
	for _, id := range ids {
		rows, err := ds.Filter("quests_observed", store.Range{Column: "quest_id", Min: id, Max: id})
		if err != nil || len(rows) == 0 {
			continue
		}
		r := rows[0]
		title, _ := r["title"].(string)
		side, _ := r["faction"].(string)
		if side == "" {
			side = "no faction given"
		}
		cat, _ := r["category"].(string)
		tag, _ := r["tag"].(string)
		row := fmt.Sprintf("%s: level %d, faction %s, heading %q, tag %s", title, num(r["level"]), side, cat, map[bool]string{true: tag, false: "none"}[tag != ""])
		if tag != "" {
			tagged = append(tagged, row)
		} else {
			plain = append(plain, row)
		}
	}
	rows := append(tagged, plain...)
	if len(rows) == 0 {
		return ""
	}
	if len(rows) > maxNamedTags {
		rows = rows[:maxNamedTags]
	}
	return "What quests_observed holds for the quest named: " + strings.Join(rows, "; ") + "."
}
