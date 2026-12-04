package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

type rsRecipe struct {
	SpellID       int32  `parquet:"spell_id"`
	SkillLineName string `parquet:"skill_line_name"`
	Name          string `parquet:"name"`
	LearnSkill    int16  `parquet:"learn_skill"`
}

type rsRoute struct {
	Profession  string `parquet:"profession"`
	Kind        string `parquet:"kind"`
	RecipeSpell int32  `parquet:"recipe_spell_id"`
	SkillFrom   int16  `parquet:"skill_from"`
	SkillTo     int16  `parquet:"skill_to"`
}

// TestSmeltAliases: a smelt asked as "smelting X bars", "smelt the X ore" or "what ore makes X" is the recipe's own name "smelt x", added to the question; any other question is left as it was.
func TestSmeltAliases(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"when do i start smelting thorium bars?", "smelt thorium"},
		{"until what skill does smelting copper give skill-ups?", "smelt copper"},
		{"how long should i smelt the dark iron ore?", "smelt dark iron"},
		{"what ore makes bronze?", "smelt bronze"},
		{"what ores make steel?", "smelt steel"},
		{"how do i make a bronze bar?", ""},
	} {
		got := smeltAliases(tc.q)
		if tc.want == "" && got != tc.q || tc.want != "" && !strings.HasSuffix(got, " "+tc.want) {
			t.Errorf("smeltAliases(%q) = %q, want the question with %q added", tc.q, got, tc.want)
		}
	}
}

// TestGuideStepClauseCraftsAndSmelts: the guide's step is beside the recipe's skill for a craft as well as a smelt, with the profession's own verb, and a step that spans no skills is left out.
func TestGuideStepClauseCraftsAndSmelts(t *testing.T) {
	ds := store.New(store.ReaderSource{"profession_routes": table(t, []rsRoute{
		{"Mining", "craft", 1, 65, 75}, {"Alchemy", "craft", 2, 90, 120}, {"Enchanting", "craft", 3, 150, 150}, {"Alchemy", "gather", 4, 1, 50},
	})})
	for _, tc := range []struct {
		row  store.Row
		want string
	}{
		{store.Row{"spell_id": int64(1), "skill_line_name": "Mining", "name": "Smelt Tin"}, "; the wow-professions guide smelts it at Mining 65 to 75"},
		{store.Row{"spell_id": int64(2), "skill_line_name": "Alchemy", "name": "Elixir of Wisdom"}, "; the wow-professions guide crafts it at Alchemy 90 to 120"},
		{store.Row{"spell_id": int64(3), "skill_line_name": "Enchanting", "name": "Runed Golden Rod"}, ""},
		{store.Row{"spell_id": int64(4), "skill_line_name": "Alchemy", "name": "Gathering step"}, ""},
		{store.Row{"spell_id": int64(9), "skill_line_name": "Alchemy", "name": "No step"}, ""},
	} {
		if got := smeltGuideClause(ds, tc.row); got != tc.want {
			t.Errorf("%v: clause %q, want %q", tc.row["name"], got, tc.want)
		}
	}
}

// TestMaterialAndSkillUpAsks: a herb asked where it "goes into", which herbs "make" a potion, what a player holding herbs "can brew", when to start smelting a bar, and up to what mining skill a smelt gives points.
func TestMaterialAndSkillUpAsks(t *testing.T) {
	for _, tc := range []struct {
		q   string
		ask func(string) bool
	}{
		{"What does Mageroyal go into?", materialUseAsk.MatchString},
		{"Which herbs make a Great Rage Potion?", materialUseAsk.MatchString},
		{"I have Kingsblood and Stranglekelp, what can I brew?", materialUseAsk.MatchString},
		{"When do I start smelting Thorium Bars?", recipeSkillAsk.MatchString},
		{"Up to what mining skill can I level by smelting tin bars?", skillColorAsk.MatchString},
	} {
		if !tc.ask(tc.q) {
			t.Errorf("%q is not taken for the question it is", tc.q)
		}
	}
	if skillColorAsk.MatchString("What mining skill do I need for Tin Vein?") {
		t.Error("a node's skill is taken for a recipe colour question")
	}
}

// TestLockpickingIsNoMiningPick: picking a lock, a junkbox or a chest, and a thieves' tools question, get the lockpicking line and no Mining Pick; a Mining question still gets the pick. A blacksmith's metal skeleton key
// is a lockbox key, the Scholomance Skeleton Key a dungeon's.
func TestLockpickingIsNoMiningPick(t *testing.T) {
	ds := store.New(store.ReaderSource{})
	for _, q := range []string{"Do rogues need thieves' tools to pick locks?", "What skill do I need to pick a Junkbox?", "Which tool lets me pick a locked chest?", "Do I need a lockpick to open doors?"} {
		if got := ProfessionToolFacts(ds, q); strings.Contains(got, "Mining") {
			t.Errorf("%q: tool facts wrongly name the Mining Pick:\n%s", q, got)
		}
	}
	if got := ProfessionToolFacts(ds, "Which pick do I need for mining?"); !strings.Contains(got, "- Mining:") {
		t.Errorf("a mining pick question lost its Mining line:\n%s", got)
	}
	for _, tc := range []struct{ q, want, not string }{
		{"Where do I get Thieves' Tools?", "Thieves' Tools: the data holds no item row of that name", ""},
		{"What does a Golden Skeleton Key open?", "Lockpicking:", "Dungeon keys and attunements"},
		{"How do I make a Silver Skeleton Key?", "", "Dungeon keys and attunements"},
		{"What does the Skeleton Key open in Scholomance?", "Dungeon keys and attunements", "Lockpicking:"},
	} {
		got := LimitFacts(tc.q)
		if tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("%q: limit facts lack %q:\n%s", tc.q, tc.want, got)
		}
		if tc.not != "" && strings.Contains(got, tc.not) {
			t.Errorf("%q: limit facts wrongly have %q:\n%s", tc.q, tc.not, got)
		}
	}
}
