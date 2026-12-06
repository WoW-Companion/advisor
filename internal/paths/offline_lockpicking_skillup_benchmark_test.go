package paths_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/benchsummary"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline Lockpicking skill-up benchmark: what the advisor puts in front of the model when a rogue asks how to raise Lockpicking, beside the dataset's lockpicking_routes
// and lock_requirements rows (the WoW Forever Lockpicking route and the client's Lock table) and the game's cap rule (5 x character level, no ranks, no trainer), with no network.
// Earlier benchmarks counted "the dataset has no answer, and the answer says so" as a match. A skill-up question is judged by benchsummary.SkillUpResult instead: when the
// dataset has route data for the skill, an answer that names no place or item to use differs, and an answer must name at least one place or item to use. Each question of the
// earlier lockpicking benchmarks that asked how to raise the skill is run again here, as the player's character would ask it.

const lkSrc = "dataset lockpicking_routes (step, skill range, zone, place, object, faction), lock_requirements (item, required_skill) and the profession_notes rule (cap 5 x character level); game: Lockpicking has no ranks or trainer (WoW Forever Lockpicking guide)"

type lkRoute struct {
	Step    int16   `parquet:"step"`
	From    int16   `parquet:"skill_from"`
	To      int16   `parquet:"skill_to"`
	Faction string  `parquet:"faction"`
	Zone    string  `parquet:"zone_name"`
	Subzone *string `parquet:"subzone,optional"`
	Place   string  `parquet:"place_name"`
	Object  string  `parquet:"object_name"`
	AltOf   *int16  `parquet:"alternative_of,optional"`
	Notes   *string `parquet:"notes,optional"`
}

type lkReq struct {
	Kind     string `parquet:"kind"`
	ID       int32  `parquet:"id"`
	Name     string `parquet:"name"`
	LockID   int32  `parquet:"lock_id"`
	Required int16  `parquet:"required_skill"`
}

type lkNote struct {
	Section  string  `parquet:"section"`
	Subject  string  `parquet:"subject"`
	Related  *string `parquet:"related,optional"`
	SkillMin *int16  `parquet:"skill_min,optional"`
	SkillCap *int16  `parquet:"skill_cap,optional"`
	MinLevel *int16  `parquet:"min_level,optional"`
	Text     string  `parquet:"text"`
}

// lkNames are the places and objects of the route rows below: an answer must name one of them.
var lkNames = []string{"Ratchet", "Buccaneer's Strongbox", "Zoram Strand", "Waterlogged Footlocker", "Lake Everstill", "Practice Lockbox"}

var lkData struct {
	once      sync.Once
	full, old store.DataStore
}

// lkStores builds the datasets once: the current one (route, lock rows and cap rule) and an older one with the rank notes only.
func lkStores(t *testing.T) (full, old store.DataStore) {
	t.Helper()
	lkData.once.Do(func() {
		s := func(v string) *string { return &v }
		i := func(v int16) *int16 { return &v }
		ranks := []lkNote{
			{"ranks", "Apprentice", nil, i(1), i(75), i(1), "tier"}, {"ranks", "Journeyman", nil, i(75), i(150), i(10), "tier"},
			{"ranks", "Expert", nil, i(150), i(225), i(20), "tier"}, {"ranks", "Artisan", nil, i(225), i(300), i(35), "tier"},
		}
		rule := lkNote{"rules", "lockpicking", nil, nil, nil, nil, "Lockpicking has no recipes, ranks or trainer tiers: its cap is five times the character level, up to 300."}
		lkData.full = store.New(store.ReaderSource{
			"profession_notes": pqTable(t, append(ranks, rule)),
			"lockpicking_routes": pqTable(t, []lkRoute{
				{1, 1, 100, "horde", "The Barrens", s("Ratchet"), "the ship near Ratchet", "Buccaneer's Strongbox", nil, s("Inside the ship; the boxes respawn within seconds.")},
				{2, 1, 100, "alliance", "Redridge Mountains", s("Lake Everstill"), "north of Lake Everstill", "Practice Lockbox", nil, s("Many boxes that respawn quickly.")},
				{3, 100, 150, "both", "Ashenvale", s("Zoram Strand"), "Zoram Strand", "Waterlogged Footlocker", nil, s("The ones on land along the shore.")},
				{4, 110, 150, "both", "Ashenvale", s("Zoram Strand"), "Zoram Strand", "Waterlogged Footlocker", i(3), s("The ones in the water, openable from 110.")},
			}),
			"lock_requirements": pqTable(t, []lkReq{{"item", 5, "Battered Junkbox", 1, 1}, {"item", 6, "Worn Junkbox", 24, 70}}),
		})
		lkData.old = store.New(store.ReaderSource{"profession_notes": pqTable(t, ranks)})
	})
	return lkData.full, lkData.old
}

func lkRogue(faction string, level, skill int) character.Character {
	max := min(5*level, 300)
	return character.Character{Name: "Rg", Class: "ROGUE", Faction: faction, Level: &level,
		Professions: []character.Skill{{Name: "Lockpicking", Rank: &skill, Max: &max}}}
}

// lkFacts are the facts a skill-up question gets: the limit line of the topic and the profession plan of the character's skill.
func lkFacts(limit string, c character.Character, ds store.DataStore, q string) string {
	return limit + "\n" + ask.ProfessionPlanFacts(c, ds, q)
}

// lkQuestions are the skill-up questions the earlier lockpicking benchmarks asked, and the one that started this benchmark.
var lkQuestions = []string{
	"How do I level lockpicking?",
	"how do I level lockpicking as a rogue?",
	"how do I raise my lockpicking skill faster?",
	"How do I raise my lockpicking skill?",
	"How do I train lockpicking?",
	"How can I skill up my lockpicking?",
}

// TestOfflineBenchmarkLockpickingSkillUp: a skill-up question names a place or an item to use when the dataset has the route, and the older dataset says no route data is loaded.
func TestOfflineBenchmarkLockpickingSkillUp(t *testing.T) {
	full, old := lkStores(t)
	var out []benchRow
	for _, q := range lkQuestions {
		limit := ask.LimitFacts(q) // the same for every character
		facts := lkFacts(limit, lkRogue("Horde", 40, 91), full, q)
		bad := benchsummary.SkillUpResult(true, facts, lkNames)
		if bad == "match" {
			for _, w := range []string{"cap is 200", "Buccaneer's Strongbox", "Zoram Strand"} {
				if !strings.Contains(facts, w) {
					bad = "differ: no " + w
				}
			}
			for _, n := range []string{"Journeyman", "Artisan", "rank cap", "capital city", "estimated"} {
				if strings.Contains(facts, n) {
					bad = "differ: wrongly has " + n
				}
			}
		}
		out = append(out, benchRow{"\"" + q + "\" (Horde rogue 40, Lockpicking 91)", lastLine(facts), "the Horde step for skill 91 and the next one, cap 200, no rank or trainer", lkSrc, bad})
		facts = lkFacts(limit, lkRogue("Alliance", 40, 91), full, q)
		bad = benchsummary.SkillUpResult(true, facts, lkNames)
		if bad == "match" && !strings.Contains(facts, "Practice Lockbox") {
			bad = "differ: the Alliance step is missing"
		}
		out = append(out, benchRow{"\"" + q + "\" (Alliance rogue 40, Lockpicking 91)", lastLine(facts), "the Alliance step for skill 91", lkSrc, bad})
		facts = lkFacts(limit, lkRogue("Horde", 40, 91), old, q)
		out = append(out, benchRow{"\"" + q + "\" (a dataset without the route tables)", lastLine(facts), "the cap rule and no route data, no place named", lkSrc,
			benchsummary.SkillUpResult(false, facts, lkNames)})
	}
	finish(t, "lockpicking-skill-up", "Offline lockpicking: a skill-up answer names a place or item to use", out)
}
