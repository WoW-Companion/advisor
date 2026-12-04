package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type ccRecipe struct {
	SpellID       int32   `parquet:"spell_id"`
	SkillLineName string  `parquet:"skill_line_name"`
	Name          string  `parquet:"name"`
	LearnSkill    *int16  `parquet:"learn_skill,optional"`
	YellowSkill   *int16  `parquet:"yellow_skill,optional"`
	GreySkill     *int16  `parquet:"grey_skill,optional"`
	CreatesItemID *int32  `parquet:"creates_item_id,optional"`
	LearnSource   *string `parquet:"learn_skill_source,optional"`
}

type ccItem struct {
	ID        int32  `parquet:"id"`
	Name      string `parquet:"name"`
	SellPrice int32  `parquet:"sell_price"`
	BuyPrice  int32  `parquet:"buy_price"`
}

type ccReagent struct {
	SpellID int32 `parquet:"spell_id"`
	Reagent int32 `parquet:"reagent_item_id"`
	Count   int32 `parquet:"count"`
}

type ccVendor struct {
	ItemID int32 `parquet:"item_id"`
}

// ccStore is a small Tailoring and First Aid dataset: a bandage that sells for less than its cloth would, a bag that sells for more than its thread and cloth cost, and four recipes of different lengths.
func ccStore(t *testing.T) store.DataStore {
	return store.New(store.ReaderSource{
		"recipes": table(t, []ccRecipe{
			{1, "First Aid", "Linen Bandage", i16(1), i16(30), i16(60), i32(10), nil},
			{2, "Tailoring", "Linen Bag", i16(5), i16(60), i16(90), i32(11), nil},
			{3, "Tailoring", "Short Hat", i16(1), i16(10), i16(20), i32(12), nil},
			{4, "Tailoring", "Long Cape", i16(20), i16(100), i16(140), i32(13), nil},
			{5, "Tailoring", "Late Robe", i16(90), i16(110), i16(130), i32(14), nil},
		}),
		"items":           table(t, []ccItem{{10, "Linen Bandage", 10, 40}, {11, "Linen Bag", 200, 0}, {12, "Short Hat", 5, 0}, {13, "Long Cape", 5, 0}, {14, "Late Robe", 5, 0}, {20, "Linen Cloth", 13, 55}, {21, "Coarse Thread", 2, 10}}),
		"recipe_reagents": table(t, []ccReagent{{1, 20, 1}, {2, 21, 3}, {2, 20, 3}, {3, 20, 1}, {4, 20, 1}, {5, 20, 1}}),
		"vendor_sources":  table(t, []ccVendor{{21}}),
	})
}

func TestLongestColourFacts(t *testing.T) {
	ds := ccStore(t)
	for _, tc := range []struct {
		q    string
		want []string
		not  []string
	}{
		{"Which Tailoring recipe stays yellow the longest?", []string{"1. Long Cape: learned at 20, orange to 99, yellow 100 to 119, green 120 to 139, grey from 140"}, nil},
		{"Which Tailoring recipe stays orange the longest at skill 15?", []string{"1. Linen Bag: learned at 5, orange to 59, yellow 60 to 74, green 75 to 89"}, []string{"Late Robe", "Short Hat"}},
		{"Which Tailoring recipes stay orange the longest at skill 95?", []string{"1. Late Robe: learned at 90, orange to 109"}, []string{"Short Hat"}},
		{"What is a yellow recipe?", nil, nil},
		{"Which recipe stays yellow the longest?", nil, nil},
	} {
		got := LongestColourFacts(ds, tc.q)
		if tc.want == nil && got != "" {
			t.Errorf("%q: facts %q, want none", tc.q, got)
		}
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%q: no %q in %q", tc.q, w, got)
			}
		}
		for _, n := range tc.not {
			if strings.Contains(got, n) {
				t.Errorf("%q: wrongly has %q", tc.q, n)
			}
		}
	}
}

func TestCraftSellFacts(t *testing.T) {
	ds := ccStore(t)
	lvl := 20
	rank := 50
	c := character.Character{Level: &lvl, Professions: []character.Skill{{Name: "Tailoring", Rank: &rank}}}
	for _, tc := range []struct{ q, want, not string }{
		{"Is it worth making Linen Bandage to sell to a vendor?", "a vendor pays 10c for it; made from 1 Linen Cloth (worth to a vendor 13c); at vendor prices the craft loses 3c", ""},
		{"Can I sell a Linen Bag to a vendor at a profit?", "a vendor pays 2s for it; made from 3 Coarse Thread (bought from a vendor at 10c), 3 Linen Cloth (worth to a vendor 13c); at vendor prices the craft gains 1s 31c", ""},
		{"Which crafted items can I sell to a vendor for a profit?", "1. Linen Bag (recipe Linen Bag, learned at 5): a vendor pays 2s;", "Linen Bandage"},
		{"Which items should I sell to a vendor?", "", "Vendor value"},
	} {
		got := CraftSellFacts(c, ds, tc.q)
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) || tc.not != "" && strings.Contains(got, tc.not) {
			t.Errorf("%q: facts %q, want %q and not %q", tc.q, got, tc.want, tc.not)
		}
	}
}

func TestSkillRangeAsked(t *testing.T) {
	for _, tc := range []struct {
		q        string
		from, to int
	}{
		{"How many bars from 60 to 150?", 60, 150}, {"what do I need to get Tailoring to 225", 0, 225}, {"from 200 to 225 in Engineering", 200, 225},
		{"how do I level mining?", 0, 0}, {"from 300 to 100", 0, 0}, {"get to 400", 0, 0},
	} {
		if from, to := skillRangeAsked(tc.q); from != tc.from || to != tc.to {
			t.Errorf("skillRangeAsked(%q) = %d, %d, want %d, %d", tc.q, from, to, tc.from, tc.to)
		}
	}
}

func TestProfessionAskedRecipeChoice(t *testing.T) {
	rank := 60
	c := character.Character{Professions: []character.Skill{{Name: "Blacksmithing", Rank: &rank}, {Name: "Tailoring", Rank: &rank}, {Name: "Engineering", Rank: &rank}}}
	for _, tc := range []struct{ q, want string }{
		{"Which recipe should I make at Blacksmithing 60?", "Blacksmithing"}, {"What is the best recipe for Tailoring at 100?", "Tailoring"},
		{"How do I go from 200 to 225 in Engineering?", "Engineering"}, {"What is the next recipe for my Tailoring?", "Tailoring"}, {"Which Tailoring recipe now?", "Tailoring"},
		{"Where do I learn Tailoring?", ""}, {"Which gear should I wear at 60?", ""},
	} {
		if got := professionAsked(c, tc.q); got != tc.want {
			t.Errorf("professionAsked(%q) = %q, want %q", tc.q, got, tc.want)
		}
	}
}
