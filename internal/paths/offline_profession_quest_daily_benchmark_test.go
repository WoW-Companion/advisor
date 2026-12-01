package paths_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline profession quest, daily and weekly activity and holiday event benchmark: what the advisor answers when a player asks about a profession's rank quest,
// a daily, weekly or repeatable quest, or a holiday event's quests, beside the dataset's rows and the wow-professions guide rows it holds, with no network. It reads the
// tradeskills snapshot (profession_tiers: the guide's trainers and rank quests) and the places snapshot (quests_observed). The dataset holds no daily, weekly or repeat
// flag on a quest, no reset time, no quest reward and no event table, so those questions must say so and state none. make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	pqTierSrc   = "dataset profession_tiers (how = quest: the wow-professions guide's rank quests, with the NPC and place)"
	pqRepeatSrc = "dataset quests_observed (no daily, weekly or repeat column; no row tagged daily or weekly)"
	pqEventSrc  = "game holiday calendar (Blizzard news and Wowhead event guides); the dataset has no event table"
	pqNameSrc   = "dataset tables and the advisor's own wording: a question that only shares a word is not about a profession quest, a daily or an event"
)

// pqQuestTiers are the ranks of profession_tiers a quest gives, keyed by profession.
func pqQuestTiers(t *testing.T) map[string][]store.Row {
	t.Helper()
	rows, err := tsStore().Filter("profession_tiers", store.Range{Column: "min_level", Min: int64(0)})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]store.Row{}
	for _, r := range rows {
		if text(r["how"]) == "quest" {
			out[text(r["profession"])] = append(out[text(r["profession"])], r)
		}
	}
	return out
}

// pqNoRepeat is the proof that the dataset marks no quest daily, weekly or repeatable: no column of quests_observed says so and no category or tag does.
func pqNoRepeat(t *testing.T) string {
	t.Helper()
	ds := qbStore()
	for _, c := range evAnyLike(evColumns(ds, "quests_observed", "quest_id"), "daily", "weekly", "repeat", "reset", "reoccur") {
		t.Fatalf("quests_observed has a %s column; the cases must change", c)
	}
	rows, err := ds.Filter("quests_observed", store.Range{Column: "quest_id", Min: int64(0)})
	if err != nil || len(rows) == 0 {
		t.Fatalf("quests_observed: %d rows (%v)", len(rows), err)
	}
	for _, r := range rows {
		for _, col := range []string{"category", "tag"} {
			if s := strings.ToLower(text(r[col])); strings.Contains(s, "daily") || strings.Contains(s, "weekly") || strings.Contains(s, "repeat") {
				t.Fatalf("quest %d is tagged %q; the cases must change", num(r["quest_id"]), s)
			}
		}
	}
	return fmt.Sprintf("%d quests, no repeat column or tag", len(rows))
}

var pqDailyCases = []string{
	"Which daily quests can I do for gold?",
	"What are the daily quests in Shattrath?",
	"Is there a daily cooking quest?",
	"Where do I turn in the daily fishing quest?",
	"What dailies are available at level 60?",
	"What weekly quests are there?",
	"How many daily quests can I do per day?",
	"When do daily quests reset?",
	"What is the weekly raid quest?",
	"What is the repeatable quest for Runecloth turn-in?",
	"Where do I turn in Runecloth for reputation each day?",
	"Can I repeat the Hillsbrad quests every day?",
}

func TestOfflineBenchmarkProfessionQuestDailyRepeatA(t *testing.T) {
	pqRepeat(t, "a", pqDailyCases[:6])
}
func TestOfflineBenchmarkProfessionQuestDailyRepeatB(t *testing.T) {
	pqRepeat(t, "b", pqDailyCases[6:])
}

// pqRepeat: a daily, weekly or repeatable quest question gets the line that the data holds no repeat flag, reset or daily list, with no figure in it.
func pqRepeat(t *testing.T, part string, qs []string) {
	proof := pqNoRepeat(t)
	var out []benchRow
	for _, q := range qs {
		f := ask.LimitFacts(q)
		ok := strings.Contains(f, "Daily, weekly and repeatable quests:") && strings.Contains(f, "Say so") && !evDigit.MatchString(strings.SplitN(f, "Daily, weekly and repeatable quests:", 2)[1])
		adv := "no line saying the data holds no daily or weekly quest: the answer may name dailies from memory"
		if ok {
			adv = "says the data holds no daily, weekly or repeatable flag, reset or list; gives none"
		}
		out = append(out, benchRow{q, adv, "no daily or weekly quest is in the data (" + proof + ")", pqRepeatSrc, resultIf(ok, "no statement that the data holds no daily or weekly quest")})
	}
	finish(t, "advice-daily-weekly-quests-"+part, "Offline daily and weekly quests: no answer in the dataset ("+part+")", out)
}

var pqRankCases = []struct{ q, prof, quest string }{
	{"Where do I start the Cooking quest Clamlette Surprise?", "Cooking", "Clamlette Surprise quest"},
	{"What level is the Clamlette Surprise quest?", "Cooking", "Clamlette Surprise quest"},
	{"Where is the Triage quest?", "First Aid", "Triage quest"},
	{"Who gives the Triage quest for First Aid?", "First Aid", "Triage quest"},
	{"What is the Nat Pagle quest for Artisan Fishing?", "Fishing", "Nat Pagle, Angler Extreme quest"},
	{"How do I do the Angler Extreme quest?", "Fishing", "Nat Pagle, Angler Extreme quest"},
	{"Is there a quest for Artisan Cooking?", "Cooking", "Clamlette Surprise quest"},
	{"Does Artisan First Aid need a quest?", "First Aid", "Triage quest"},
	{"Is there a fishing quest I have to do for Artisan?", "Fishing", "Nat Pagle, Angler Extreme quest"},
	{"What is the cooking profession quest?", "Cooking", "Clamlette Surprise quest"},
}

func TestOfflineBenchmarkProfessionQuestRankA(t *testing.T) { pqRank(t, "a", pqRankCases[:5]) }
func TestOfflineBenchmarkProfessionQuestRankB(t *testing.T) { pqRank(t, "b", pqRankCases[5:]) }

// pqRank: a rank quest asked by name, or a profession with the word quest, gets the guide's tier row for it: the quest, the NPC and the place, and the line that the data
// holds no quest steps or reward.
func pqRank(t *testing.T, part string, cases []struct{ q, prof, quest string }) {
	tiers := pqQuestTiers(t)
	var out []benchRow
	for _, tc := range cases {
		rows := tiers[tc.prof]
		if len(rows) != 1 || text(rows[0]["note"]) != tc.quest {
			t.Fatalf("%s: the guide's quest tier is %v; the case must change", tc.prof, rows)
		}
		r := rows[0]
		want := fmt.Sprintf("%s, %s rank (skill %d, character level %d): %s, from %s at %s", tc.prof, text(r["tier"]), num(r["skill_required"]), num(r["min_level"]), tc.quest, text(r["trainer_name"]), text(r["place"]))
		got := ask.ProfessionQuestFacts(tsStore(), tc.q)
		ok := strings.Contains(got, "- "+want) && strings.Count(got, "\n- ") == 1 && strings.Contains(got, "no quest steps")
		adv := firstLineMatching(got, "- ")
		if adv == "" {
			adv = "no line: the answer may give the quest's NPC and steps from memory"
		}
		out = append(out, benchRow{tc.q, adv, want, pqTierSrc, resultIf(ok, "no line, or another quest, NPC, place or level than the guide's tier row")})
	}
	finish(t, "advice-profession-rank-quest-"+part, "Offline profession quests: the rank quests of the guide ("+part+")", out)
}

// TestOfflineBenchmarkProfessionQuestList: a question about which professions have a quest lists the guide's three rank quests and no other; a profession whose ranks are all trainer ranks says so.
func TestOfflineBenchmarkProfessionQuestList(t *testing.T) {
	tiers := pqQuestTiers(t)
	var out []benchRow
	for _, q := range []string{"Which professions have a quest to rank up?", "What are the profession quests?", "Which professions need a rank quest at Artisan?"} {
		got := ask.ProfessionQuestFacts(tsStore(), q)
		ok := strings.Count(got, "\n- ") == len(tiers) && strings.Contains(got, "(from the wow-professions guide") && strings.Contains(got, "no other quest marked as a profession quest")
		for p := range tiers {
			ok = ok && strings.Contains(got, "\n- "+p+", ")
		}
		out = append(out, benchRow{q, fmt.Sprintf("%d quest lines", strings.Count(got, "\n- ")), fmt.Sprintf("%d professions have a rank quest in the guide: Cooking, First Aid, Fishing", len(tiers)), pqTierSrc, resultIf(ok, "a profession quest the guide does not hold, or one missing")})
	}
	for _, tc := range []struct{ q, prof string }{{"Is there a mining quest for the next rank?", "Mining"}, {"Does Alchemy have a profession quest?", "Alchemy"}} {
		got := ask.ProfessionQuestFacts(tsStore(), tc.q)
		_, has := tiers[tc.prof]
		ok := !has && strings.Contains(got, "the guide gives no rank of "+tc.prof+" for a quest")
		out = append(out, benchRow{tc.q, firstLine(strings.TrimPrefix(got, "Profession quests (from the wow-professions guide rows of the game data; answer from these):\n")), "no " + tc.prof + " rank is given by a quest in profession_tiers", pqTierSrc, resultIf(ok, "a quest was given for a profession whose ranks are trainer ranks")})
	}
	finish(t, "advice-profession-quest-list", "Offline profession quests: which professions have one", out)
}

var pqHolidayCases = []struct{ q, key string }{
	{"What does the Winter Veil daily give?", "winter-veil"},
	{"Which holiday quests give gold at level 60?", ""},
	{"What are the Lunar Festival quests?", "lunar-festival"},
	{"What is the Brewfest quest?", "brewfest"},
	{"What daily quest gives Darkmoon Faire tickets?", ""},
	{"Is the Fishing Extravaganza on this week?", ""},
	{"How often does the Stranglethorn Fishing Extravaganza happen?", ""},
	{"Which Hallow's End quests can I do at level 30?", "hallows-end"},
}

// TestOfflineBenchmarkProfessionQuestHolidayEvents: a holiday quest or event question gets the line that the data holds no event table or reward, with no date or figure; an event the advisor
// lists is found by name, and the Darkmoon Faire and the Fishing Extravaganza, which it lists none of, are not.
func TestOfflineBenchmarkProfessionQuestHolidayEvents(t *testing.T) {
	var out []benchRow
	for _, tc := range pqHolidayCases {
		f := ask.LimitFacts(tc.q)
		ok := strings.Contains(f, "Holiday and world events:") && strings.Contains(f, "Say so")
		e, found := questie.FindEvent(tc.q)
		if tc.key != "" {
			ok = ok && found && e.Key == tc.key
		} else {
			ok = ok && !found
		}
		adv := fmt.Sprintf("says the data holds no event table: %v; event %q", strings.Contains(f, "Holiday and world events:"), e.Key)
		out = append(out, benchRow{tc.q, adv, fmt.Sprintf("event %q (the advisor's table); no event date, vendor, reward or repeat rule is in the data", tc.key), pqEventSrc, resultIf(ok, "no statement that the data holds no event table, or the wrong event")})
	}
	for _, tc := range []struct {
		day  time.Time
		want string
	}{{evAt(2026, 12, 25), "winter-veil"}, {evAt(2026, 10, 31), "hallows-end"}, {evAt(2026, 6, 25), "midsummer"}} {
		got := evKeys(tc.day)
		out = append(out, benchRow{tc.day.Format("January 2") + ": the holiday quests on offer", got, tc.want + " (the game's calendar)", pqEventSrc, resultIf(got == tc.want, "the running event differs from the calendar")})
	}
	finish(t, "advice-holiday-event-quests", "Offline holiday events: their quests, dates and rewards", out)
}

// TestOfflineBenchmarkProfessionQuestNoFalseLines: a question that only shares a word with a profession quest, a daily or an event gets none of those lines.
func TestOfflineBenchmarkProfessionQuestNoFalseLines(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"Where is the Cooking trainer?", "Where do I learn Artisan Fishing?", "How do I use Rain of Fire?", "What mining skill does Mithril Ore need?",
		"Which quest should I do next?", "Where do I find the Alchemy trainer in Orgrimmar?", "What does a daily repair cost?", "what is the weekly honor decay?",
	} {
		f := ask.LimitFacts(q)
		pq := ask.ProfessionQuestFacts(tsStore(), q)
		bad := strings.Contains(f, "Daily, weekly and repeatable quests:") && !strings.Contains(q, "weekly") || pq != ""
		out = append(out, benchRow{fmt.Sprintf("%q", q), fmt.Sprintf("daily line %v; profession quest line %v", strings.Contains(f, "Daily, weekly and repeatable quests:"), pq != ""), "neither: it asks a trainer, a spell, a skill, a repair or a plan", pqNameSrc, resultIf(!bad, "a daily or profession quest line was added")})
	}
	finish(t, "advice-profession-quest-false-lines", "Offline profession quests and dailies: questions that only share a word", out)
}
