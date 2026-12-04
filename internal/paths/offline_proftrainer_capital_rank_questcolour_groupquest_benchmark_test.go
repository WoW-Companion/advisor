package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline profession trainer, profession rank, quest colour, quest experience and group quest recheck: what the advisor puts in front of the model when a player asks which trainer of a profession stands in a
// capital, what character level, skill and price a rank (Apprentice to Artisan) asks, what colour a quest of a level is for a character and how much of its experience the character keeps, and which quests are
// group quests and for how many players, beside the dataset's rows (profession_tiers, profession_notes ranks, quests_observed: no browser was used) and the game's own rules (the Warcraft Wiki's Mob difficulty colors
// and Experience point pages, written out here apart from the advisor's own code; the Forever wow-professions and leveling guides the earlier benchmarks cite). The dataset holds a trainer's name and place per rank for
// the crafts only (none for Mining, Skinning, Herbalism; Cooking, First Aid and Fishing name a book or a quest giver), a price for the Expert rank of most crafts and for Enchanting's Artisan only, and for a quest a
// level and a players' tag ("group" or "dungeon") on some quests: no group size (suggested_group is empty on every row) and no experience. A difference the dataset's own gap causes is marked "(data)". A row marked
// "before" gave the model no facts, a wrong answer or less than the dataset holds before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	tqTrainerSrc = "dataset profession_tiers (tier, trainer_name, place, faction: the Forever wow-professions guide rows), trainers (npc, zone, no name or position)"
	tqRankSrc    = "dataset profession_tiers (skill_required, min_level, cost_copper, how, trainer_name), profession_notes ranks; Forever wow-professions guide"
	tqColourSrc  = "game: Warcraft Wiki, Mob difficulty colors (red 5 or more above, orange 3 to 4 above, yellow within 2, green down to the gray level; gray level: none below 5, level - 5 - level/10 to 39, level - 1 - level/5 from 40 to 59, level - 9 at 60); dataset: no colour"
	tqXPSrc      = "game: Warcraft Wiki, Experience point (quest XP full up to 5 levels above the quest, then 80, 60, 40, 20 and 10 percent); dataset: no quest XP"
	tqGroupSrc   = "dataset quests_observed (level, faction, category, tag \"group\" or \"dungeon\" on some quests; suggested_group empty); Forever leveling guides name a group size the dataset lacks"
)

// tqFacts is every facts line the advisor adds for a question of these kinds, in the order the ask path adds them, for a character of the side and level.
func tqFacts(q, side string, level int) string {
	c := character.Character{Name: "Benchtest", Faction: side, Class: "WARRIOR", Level: &level}
	ds := qbStore()
	var parts []string
	for _, f := range []string{ask.NamedTrainerFacts(ds, q), ask.LimitFacts(q), ask.NamedQuestFacts(ds, q), ask.GuideGapFacts(q), ask.GroupSizeFacts(ds, q),
		ask.ProfessionTrainerFacts(c, ds, q), ask.ProfessionRankFacts(c, ds, q), ask.XPFacts(c, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// tqGrey is the gray level of the game's rule, written out apart from the advisor's own function.
func tqGrey(p int) int {
	switch {
	case p < 5:
		return 0
	case p < 40:
		return p - 5 - p/10
	case p < 60:
		return p - 1 - p/5
	}
	return p - 9
}

// tqColour is the colour of a quest of level m for a character of level p, from the game's rule.
func tqColour(p, m int) string {
	switch d := m - p; {
	case d >= 5:
		return "red"
	case d >= 3:
		return "orange"
	case d >= -2:
		return "yellow"
	case m > tqGrey(p):
		return "green"
	}
	return "gray"
}

// tqShare is the percent of a quest's XP a character keeps when d levels above the quest, from the game's rule.
func tqShare(d int) int {
	switch {
	case d <= 5:
		return 100
	case d >= 10:
		return 10
	}
	return 100 - (d-5)*20
}

type tqCase struct {
	q, side   string
	level     int      // the character's level; 0 is 45
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	ref, src  string
	data      string // set when the dataset's own gap leaves the value unanswered: the row is a data finding
	before    bool
}

func tqRun(t *testing.T, area, title string, cases []tqCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		if lv == 0 {
			lv = 45
		}
		facts := tqFacts(tc.q, tc.side, lv)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if g := ask.GuideLookup(tc.q) || ask.NamedQuestGroupGuide(qbStore(), tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- trainer by capital ----

const (
	tqNoneMark = "places no "
	tqNPCMark  = "trainer NPC with no name or position"
)

// TestOfflineBenchmarkTrainerByCapitalA: which trainer of a craft stands in a capital: the dataset's trainer names it, and a capital the dataset holds none for says so.
func TestOfflineBenchmarkTrainerByCapitalA(t *testing.T) {
	tqRun(t, "trainer-capital-a", "Offline profession trainer by capital (crafts, first half)", []tqCase{
		{q: "Where is the alchemy trainer in Orgrimmar?", side: "Horde", want: []string{"Yelmak in Orgrimmar"}, ref: "Yelmak, Journeyman Alchemy, Orgrimmar", src: tqTrainerSrc},
		{q: "Where is the blacksmithing trainer in Stormwind?", side: "Alliance", want: []string{"Therum Deepforge in Stormwind City"}, ref: "Therum Deepforge, Journeyman Blacksmithing, Stormwind City", src: tqTrainerSrc},
		{q: "Where is the enchanting trainer in Undercity?", side: "Horde", want: []string{"Lavinia Crowe in Undercity"}, ref: "Lavinia Crowe, Journeyman Enchanting, Undercity", src: tqTrainerSrc},
		{q: "Where can I learn tailoring in Ironforge?", side: "Alliance", want: []string{"Jormund Stonebrow in Ironforge"}, ref: "Jormund Stonebrow, Journeyman Tailoring, Ironforge", src: tqTrainerSrc},
		{q: "Where is the engineering trainer in Darnassus?", side: "Alliance", want: []string{"In Darnassus the dataset " + tqNoneMark + "Engineering trainer"}, not: []string{"in Darnassus."}, ref: "no Engineering trainer row in Darnassus: Stormwind City, Ironforge and Duskwood only", src: tqTrainerSrc, before: true},
		{q: "Is there a leatherworking trainer in Thunder Bluff?", side: "Horde", want: []string{"Tarn in Thunder Bluff", "Una in Thunder Bluff"}, ref: "Tarn (Journeyman) and Una (Expert), Thunder Bluff", src: tqTrainerSrc, before: true},
		{q: "Where is the Expert blacksmithing trainer in Orgrimmar?", side: "Horde", want: []string{"Expert: Saru Steelfury in Orgrimmar"}, ref: "Saru Steelfury, Expert Blacksmithing, Orgrimmar", src: tqTrainerSrc},
	})
}

// TestOfflineBenchmarkTrainerByCapitalB: the rest of the capital cases, with the professions whose trainers the dataset does not name.
func TestOfflineBenchmarkTrainerByCapitalB(t *testing.T) {
	tqRun(t, "trainer-capital-b", "Offline profession trainer by capital (second half)", []tqCase{
		{q: "Where is the engineering trainer in Orgrimmar?", side: "Horde", want: []string{"Nogg in Orgrimmar", "Roxxik in Orgrimmar"}, ref: "Nogg (Journeyman) and Roxxik (Expert), Orgrimmar", src: tqTrainerSrc},
		{q: "Where do I train alchemy in Darnassus?", side: "Alliance", want: []string{"Sylvanna Forestmoon in Darnassus", "Ainethil in Darnassus"}, ref: "Sylvanna Forestmoon (Journeyman) and Ainethil (Expert), Darnassus", src: tqTrainerSrc},
		{q: "Is there an engineering trainer in Thunder Bluff?", side: "Horde", want: []string{"In Thunder Bluff the dataset " + tqNoneMark + "Engineering trainer"}, ref: "no Engineering trainer row in Thunder Bluff: Orgrimmar and Undercity only", src: tqTrainerSrc, before: true},
		{q: "Does Stormwind have a cooking trainer?", side: "Alliance", want: []string{"In Stormwind City the trainers table places a Cooking " + tqNPCMark}, ref: "the trainers table has a Cooking trainer NPC in Stormwind City; no name or position", src: tqTrainerSrc, before: true, data: "dataset names no Cooking trainer"},
		{q: "Does Orgrimmar have a mining trainer?", side: "Horde", want: []string{"In Orgrimmar the trainers table places a Mining " + tqNPCMark}, ref: "the trainers table has a Mining trainer NPC in Orgrimmar; no name or position", src: tqTrainerSrc, before: true, data: "dataset names no Mining trainer"},
		{q: "Where is the herbalism trainer in Undercity?", side: "Horde", want: []string{"In Undercity the dataset " + tqNoneMark + "Herbalism trainer"}, ref: "the dataset's Herbalism trainers stand in Hillsbrad Foothills only; the game has one in Undercity", src: tqTrainerSrc, before: true, data: "dataset has no Undercity Herbalism trainer"},
		{q: "Where is the tailoring trainer in Undercity?", side: "Horde", want: []string{"Rhiannon Davis in Undercity", "Josef Gregorian in Undercity"}, ref: "Rhiannon Davis (Journeyman) and Josef Gregorian (Expert), Undercity", src: tqTrainerSrc},
	})
}

// ---- profession ranks ----

// TestOfflineBenchmarkTierRankNeedsA: the skill, the character level, the price and the giver of a rank, from the dataset's rows.
func TestOfflineBenchmarkTierRankNeedsA(t *testing.T) {
	tqRun(t, "profession-rank-a", "Offline profession ranks: skill, level and price (first half)", []tqCase{
		{q: "What level do I need for Expert Alchemy?", side: "Alliance", level: 30, want: []string{"Expert Alchemy: needs Alchemy skill 125 and character level 20", "price 50s"}, ref: "skill 125, character level 20, 50 silver", src: tqRankSrc},
		{q: "How much does Expert Tailoring cost?", side: "Horde", level: 30, want: []string{"Expert Tailoring: needs Tailoring skill 125 and character level 20", "price 50s"}, ref: "skill 125, character level 20, 50 silver", src: tqRankSrc},
		{q: "How much does Artisan Enchanting cost to learn?", side: "Alliance", level: 30, want: []string{"Artisan Enchanting: needs Enchanting skill 200 and character level 35", "price 5g"}, ref: "skill 200, character level 35, 5 gold", src: tqRankSrc},
		{q: "How much does Journeyman Blacksmithing cost to learn?", side: "Horde", level: 30, want: []string{"Journeyman Blacksmithing: needs Blacksmithing skill 50 and character level 10", "no price in the data"}, ref: "skill 50, character level 10; the dataset holds no Journeyman price", src: tqRankSrc, data: "dataset has no Journeyman price"},
		{q: "How much gold does Artisan Blacksmithing cost?", side: "Horde", level: 50, want: []string{"Artisan Blacksmithing: needs Blacksmithing skill 200 and character level 35", "no price in the data"}, ref: "skill 200, character level 35, Brikk Keencraft; the dataset holds no Artisan price", src: tqRankSrc, data: "dataset has no Artisan price"},
		{q: "What skill do I need to learn Artisan Leatherworking?", side: "Horde", level: 30, want: []string{"Artisan Leatherworking: needs Leatherworking skill 200 and character level 35", "Hahrana Ironhide in Camp Mojache"}, ref: "skill 200, character level 35, Hahrana Ironhide, Camp Mojache", src: tqRankSrc},
	})
}

// TestOfflineBenchmarkTierRankNeedsB: ranks gained by a book or a quest, the rank a character starts with, and ranks the game lacks.
func TestOfflineBenchmarkTierRankNeedsB(t *testing.T) {
	tqRun(t, "profession-rank-b", "Offline profession ranks: books, quests and the ends of the ladder (second half)", []tqCase{
		{q: "What character level and skill do I need for Artisan Cooking?", side: "Alliance", level: 30, want: []string{"Artisan Cooking: needs Cooking skill 225 and character level 35", "Clamlette Surprise"}, ref: "skill 225, character level 35, the Clamlette Surprise quest from Dirge Quikcleave", src: tqRankSrc},
		{q: "At what level can I learn Artisan First Aid?", side: "Alliance", level: 30, want: []string{"Artisan First Aid: needs First Aid skill 225 and character level 35", "Triage"}, ref: "skill 225, character level 35, the Triage quest from Doctor Gregory Victor", src: tqRankSrc},
		{q: "What do I need to learn Expert Fishing?", side: "Horde", level: 30, want: []string{"Expert Fishing: needs Fishing skill 125 and character level 20", "learned from a book"}, ref: "skill 125, character level 20, a book from Old Man Heming", src: tqRankSrc},
		{q: "What is the level requirement for Journeyman Mining?", side: "Alliance", level: 30, want: []string{"Journeyman Mining: needs Mining skill 50 and character level 10", "names no trainer"}, ref: "skill 50, character level 10 (the rank table); the dataset names no Mining trainer", src: tqRankSrc, data: "dataset names no Mining trainer"},
		{q: "What level do I need for Apprentice Herbalism?", side: "Horde", level: 30, want: []string{"Apprentice Herbalism: the rank a character starts with, no trainer or character level asked"}, ref: "no level asked: the rank a character starts with", src: tqRankSrc},
		{q: "What level is Master Engineering?", side: "Horde", level: 30, want: []string{"Master Engineering: the dataset has no Master rank for Engineering"}, ref: "the game's ranks stop at Artisan", src: tqRankSrc},
	})
}

// ---- quest colour and experience ----

// tqXPCase is a quest of level m put to a character of level p: the facts must carry the game's colour and the share of its XP the character keeps.
type tqXPCase struct {
	q, side string
	p, m    int
	before  bool
}

func tqXPCases(cases []tqXPCase) []tqCase {
	var out []tqCase
	for _, c := range cases {
		col := tqColour(c.p, c.m)
		share := tqShare(c.p - c.m)
		out = append(out, tqCase{q: c.q, side: c.side, level: c.p, guide: 1, before: c.before,
			want: []string{fmt.Sprintf("A level %d creature or quest is %s for a level %d character", c.m, col, c.p), fmt.Sprintf("A level %d quest gives a level %d character %d%% of its XP", c.m, c.p, share)},
			ref:  fmt.Sprintf("a level %d quest is %s for a level %d character (gray level %d); it gives %d%% of its XP", c.m, col, c.p, tqGrey(c.p), share), src: tqColourSrc + "; " + tqXPSrc})
	}
	return out
}

// TestOfflineBenchmarkQuestColourXPShareA: the colour of a quest of a level for a character, and the share of its XP the character keeps.
func TestOfflineBenchmarkQuestColourXPShareA(t *testing.T) {
	tqRun(t, "quest-colour-a", "Offline quest colour and XP share (first half)", tqXPCases([]tqXPCase{
		{"What colour is a level 25 quest for a level 20 character?", "Alliance", 20, 25, false},
		{"What colour is a level 40 quest at level 35?", "Alliance", 35, 40, false},
		{"Which colour is a level 36 quest for a level 33 player?", "Horde", 33, 36, true},
		{"Quest in my log is level 22, what colour is it?", "Horde", 18, 22, true},
		{"Is a level 41 quest yellow at level 47?", "Horde", 47, 41, true},
		{"Is a level 24 quest green for a level 30 character?", "Horde", 30, 24, false},
	}))
}

// TestOfflineBenchmarkQuestColourXPShareB: the XP a character keeps from a quest below the character's level, and the quest colours at the edges of the ladder.
func TestOfflineBenchmarkQuestColourXPShareB(t *testing.T) {
	tqRun(t, "quest-colour-b", "Offline quest colour and XP share (second half)", tqXPCases([]tqXPCase{
		{"Quest XP penalty if I'm 7 levels above the quest?", "Alliance", 38, 31, true},
		{"What percent XP do I get from a quest 9 levels below me?", "Alliance", 38, 29, false},
		{"How much XP does a level 38 quest give a level 50 character?", "Alliance", 50, 38, false},
		{"What colour is a level 6 quest for a level 10 character?", "Horde", 10, 6, false},
		{"What colour is a level 52 quest when I am level 60?", "Alliance", 60, 52, false},
	}))
}

// ---- group quests ----

// TestOfflineBenchmarkGroupQuestTagsA: a quest a question names by its title: the dataset's tag and level come back with the line that says the data holds no size, and a guide page may be read.
func TestOfflineBenchmarkGroupQuestTagsA(t *testing.T) {
	tqRun(t, "group-quest-a", "Offline group quests: a named quest (first half)", []tqCase{
		{q: "How many players do I need for Tharil'zun?", side: "Alliance", level: 25, want: []string{`Tharil'zun: level 25, faction alliance, heading "Redridge Mountains", tag group`, "no suggested group size"}, guide: 1, ref: "tagged group by players, level 25, Redridge Mountains; no size in the dataset", src: tqGroupSrc, before: true, data: "dataset holds no group size"},
		{q: "Is Protecting the Herd a group quest and how many players?", side: "Alliance", level: 15, want: []string{`Protecting the Herd: level 12, faction alliance, heading "Dun Morogh", tag group`}, guide: 1, ref: "tagged group by players, level 12, Dun Morogh; no size in the dataset", src: tqGroupSrc, before: true, data: "dataset holds no group size"},
		{q: "Is Panther Mastery a group quest?", side: "Horde", level: 40, want: []string{`Panther Mastery: level 40, faction horde, heading "Stranglethorn Vale", tag group`}, guide: 1, ref: "the level 40 Horde row is tagged group; the other rows of the title carry no tag", src: tqGroupSrc, before: true},
	})
}

// TestOfflineBenchmarkGroupQuestTagsA2: the rest of the cases of TestOfflineBenchmarkGroupQuestTagsA.
func TestOfflineBenchmarkGroupQuestTagsA2(t *testing.T) {
	tqRun(t, "group-quest-a2", "Offline group quests: a named quest (second half)", []tqCase{
		{q: "How many players does Humbert's Sword need?", side: "Horde", level: 30, want: []string{`Humbert's Sword: level 30, faction horde, heading "Hillsbrad Foothills", tag group`}, guide: 1, ref: "tagged group by players, level 30, Hillsbrad Foothills; no size in the dataset", src: tqGroupSrc, before: true, data: "dataset holds no group size"},
		{q: "Is Horde Presence a group quest?", side: "Horde", level: 29, want: []string{`Horde Presence: level 29, faction horde, heading "The Barrens", tag group`}, guide: 1, ref: "tagged group by players, level 29, The Barrens; no size in the dataset", src: tqGroupSrc, before: true},
		{q: "How many people do I need for Encrusted Tail Fins?", side: "Horde", level: 34, want: []string{`Encrusted Tail Fins: level 35, faction horde, heading "Thousand Needles", tag group`}, guide: 1, ref: "tagged group by players, level 35, Thousand Needles; no size in the dataset", src: tqGroupSrc, before: true, data: "dataset holds no group size"},
	})
}

// TestOfflineBenchmarkGroupQuestTagsB: the quests of a zone or a dungeon a question names: the quests players tagged come back with their level and side, the dungeon's party of five, and the line that says the data holds no size.
func TestOfflineBenchmarkGroupQuestTagsB(t *testing.T) {
	tqRun(t, "group-quest-b", "Offline group quests: a zone or dungeon heading (second half)", []tqCase{
		{q: "Which quests in Redridge Mountains need a group?", side: "Alliance", level: 25, want: []string{"Shadow Magic (level 23, group tag, alliance)", "Tharil'zun (level 25, group tag, alliance)", "no suggested group size"}, guide: 1, ref: "Shadow Magic (23) and Tharil'zun (25) are tagged group in Redridge Mountains", src: tqGroupSrc, before: true},
		{q: "Which quests in Hillsbrad Foothills are elite?", side: "Alliance", level: 30, want: []string{"Humbert's Sword (level 30, group tag, horde)", "Preserving Knowledge (level 38, group tag, alliance)", "The Crown of Will (level 39, group tag, horde)"}, guide: 1, ref: "three quests tagged group in Hillsbrad Foothills; the dataset has no elite flag", src: tqGroupSrc, before: true, data: "dataset holds no elite flag"},
		{q: "How many players do I need for the Scarlet Monastery quests?", side: "Horde", level: 45, want: []string{"Vorrel's Revenge (level 33, group tag, horde)", "Into The Scarlet Monastery (level 42, dungeon tag, horde)", "A dungeon takes a party of 5 players"}, guide: 1, ref: "seven Scarlet Monastery quests tagged group or dungeon; a dungeon takes a party of 5", src: tqGroupSrc, before: true, data: "dataset holds no group size"},
		{q: "Which quests in Wailing Caverns need a party?", side: "Horde", level: 20, want: []string{"Leaders of the Fang (level 22, dungeon tag, horde)", "A dungeon takes a party of 5 players"}, guide: 1, ref: "Wailing Caverns quests tagged dungeon; a dungeon takes a party of 5", src: tqGroupSrc, before: true},
		{q: "Which quests in Thousand Needles need a group?", side: "Horde", level: 33, want: []string{"Test of Strength (level 30, group tag, horde)", "Arikara (level 28, group tag, horde)"}, guide: 1, ref: "Thousand Needles quests tagged group include Arikara (28) and Test of Strength (30)", src: tqGroupSrc, before: true},
		{q: "Is there a group quest in Dun Morogh?", side: "Alliance", level: 12, want: []string{"Protecting the Herd (level 12, group tag, alliance)"}, guide: 1, ref: "Protecting the Herd (12) is tagged group in Dun Morogh", src: tqGroupSrc, before: true},
	})
}
