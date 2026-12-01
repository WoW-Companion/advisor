package ask

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/store"
)

// The facts for a profession quest question ("where do I do the Clamlette Surprise quest?", "which professions have a rank quest?"), from the dataset's
// profession_tiers: the ranks the wow-professions guide gives for a quest (how = quest), with the quest's name, the NPC and the place. The quest rows of
// quests_observed hold a title, a level, a side and a zone and no profession, so no other quest is called a profession quest.

// repeatQuestAsk is a question about a daily, weekly or repeatable quest: how often it can be done, when it resets, how many a day, or which are on offer.
var repeatQuestAsk = regexp.MustCompile(`(?i)\b(?:dailies|daily|weeklies|weekly|repeatable|repeating|repeated)\b.{0,40}\b(?:quests?|turn[- ]?ins?|tasks?|activit\w+|chores?)\b|\bquests?\b.{0,40}\b(?:daily|dailies|weekly|repeatable|repeated|(?:every|each) (?:day|week)|(?:once|twice) (?:a|per) (?:day|week)|per (?:day|week))\b|\b(?:dailies|weeklies)\b|\bturn[- ]?ins?\b.{0,40}\b(?:every|each) (?:day|week)\b|\b(?:redo|repeat|do|farm)\b.{0,15}\bquests?\b.{0,20}\b(?:again|over and over|repeatedly)\b`)

const repeatQuestFact = "Daily, weekly and repeatable quests: the game data holds no daily, weekly or repeatable flag on any quest (quests_observed has no repeat column and its category is the zone or a player's tag), no list of the quests on offer on a day or week, no reset time, no limit on how many can be done in a day and no reward. Say so; name no daily or weekly quest, no reset hour, no daily limit and no reward from memory. A holiday event's quests are only those its own name ties to an event, by the advisor's calendar, and the data holds no repeat rule for them."

// profQuestNames are the rank quests of the guide's tiers, by the name a player uses.
var profQuestNames = regexp.MustCompile(`(?i)\bclamlette surprise\b|\btriage\b|\bangler extreme\b|\bnat pagle\b.{0,40}\bquests?\b|\bquests?\b.{0,40}\bnat pagle\b`)

// profQuestWord is the word quest, which beside a profession name makes a profession quest question.
var profQuestWord = regexp.MustCompile(`\bquests?\b|\bquest ?line\b|\bquest ?chain\b`)

var profQuestGeneric = regexp.MustCompile(`(?i)\bprofession quests?\b|\btradeskill quests?\b|\b(?:professions?|tradeskills?) (?:that |which |with |have |has |need |needs |needing |require |requires )*(?:a |an |the |any )?quests?\b|\b(?:artisan|expert|master) (?:rank |level )?quests?\b|\brank quests?\b|\b(?:artisan|expert|master) .{0,30}\bquests?\b`)

// ProfessionQuestFacts is the quests the dataset's profession_tiers gives a profession rank for, when the question names a rank quest, a profession with the
// word quest or asks about profession quests; "" for any other question or without a dataset.
func ProfessionQuestFacts(ds store.DataStore, text string) string {
	if ds == nil {
		return ""
	}
	t := " " + spokenForm(text) + " "
	named := profQuestNames.MatchString(text)
	var want []string
	if profQuestWord.MatchString(t) {
		for _, p := range trainerProfessions {
			for _, w := range p.words {
				if strings.Contains(t, " "+w+" ") {
					want = append(want, p.name)
					break
				}
			}
		}
	}
	generic := profQuestGeneric.MatchString(text)
	if !named && !generic && len(want) == 0 {
		return ""
	}
	rows, _ := ds.Filter("profession_tiers", store.Range{Column: "min_level", Min: int64(0)})
	var lines []string
	seen := map[string]bool{}
	for _, r := range rows {
		if str(r["how"]) != "quest" {
			continue
		}
		prof := str(r["profession"])
		note := str(r["note"])
		if named && !questNamed(text, note) || !named && len(want) > 0 && !contains(want, prof) {
			continue
		}
		line := fmt.Sprintf("- %s, %s rank (skill %d, character level %d): %s", prof, str(r["tier"]), num(r["skill_required"]), num(r["min_level"]), note)
		if n := str(r["trainer_name"]); n != "" {
			line += ", from " + n
		}
		if p := str(r["place"]); p != "" {
			line += " at " + p
		}
		if f := str(r["faction"]); f != "" && !strings.EqualFold(f, "both") {
			line += " (" + f + ")"
		}
		if !seen[line] {
			seen[line] = true
			lines = append(lines, line)
		}
	}
	head := "Profession quests (from the wow-professions guide rows of the game data; answer from these):\n"
	if len(lines) == 0 {
		if len(want) == 0 {
			return ""
		}
		return head + "- the guide gives no rank of " + strings.Join(want, ", ") + " for a quest: its ranks are trainer ranks.\n" + profQuestLimit
	}
	return head + strings.Join(lines, "\n") + "\n" + profQuestLimit
}

const profQuestLimit = "The data holds no quest steps, objectives, reward or follow-up for these quests, no repeat flag, and no other quest marked as a profession quest (quests_observed holds a title, level, side and zone only; a recipe a quest teaches is a recipe row with learned_from quest). Name no quest step, reward or other profession quest from memory."

func questNamed(text, note string) bool {
	n := strings.ToLower(note)
	for _, name := range []string{"clamlette surprise", "triage", "angler extreme"} {
		if strings.Contains(n, name) && strings.Contains(strings.ToLower(text), name) {
			return true
		}
	}
	return strings.Contains(strings.ToLower(text), "nat pagle") && strings.Contains(n, "nat pagle")
}
