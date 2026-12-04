package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

type craftBagRecipe struct {
	Spell     int64  `parquet:"spell_id"`
	Skill     string `parquet:"skill_line_name"`
	Name      string `parquet:"name"`
	Item      int64  `parquet:"creates_item_id"`
	Learn     int64  `parquet:"learn_skill"`
	LearnFrom string `parquet:"learned_from"`
	Source    string `parquet:"learn_skill_source"`
}

type craftBagItem struct {
	ID    int64  `parquet:"id"`
	Name  string `parquet:"name"`
	Class int32  `parquet:"class_id"`
	Sub   int32  `parquet:"subclass_id"`
	Level int32  `parquet:"required_level"`
}

func craftBagDS(t *testing.T) store.DataStore {
	t.Helper()
	return store.New(store.ReaderSource{
		"recipes": parquetOf(t, []craftBagRecipe{
			{1, "Tailoring", "Test Linen Bag", 11, 5, "trainer", "trainer"}, {2, "Tailoring", "Test Silk Pack", 12, 125, "item", "recipe_item"},
			{3, "Tailoring", "Test Soul Bag", 13, 230, "item", "estimate"}, {4, "Leatherworking", "Test Heavy Quiver", 14, 125, "trainer", "trainer"},
			{5, "Leatherworking", "Test Ammo Pouch", 15, 25, "trainer", "trainer"}, {6, "Tailoring", "Test Shirt", 16, 40, "trainer", "trainer"},
		}),
		"items": parquetOf(t, []craftBagItem{
			{11, "Test Linen Bag", 1, 0, 0}, {12, "Test Silk Pack", 1, 0, 0}, {13, "Test Soul Bag", 1, 1, 0}, {14, "Test Heavy Quiver", 11, 2, 30}, {15, "Test Ammo Pouch", 11, 3, 1}, {16, "Test Shirt", 4, 0, 0},
		}),
	})
}

// A question about the bags a profession crafts, or the skill of a named bag, gets the rows' skill and how each is learned and says the rows hold no slot count; a question about anything else gets none.
func TestCraftedBagFacts(t *testing.T) {
	ds := craftBagDS(t)
	for _, tc := range []struct {
		q    string
		want []string
		not  []string
	}{
		{"which bags can a tailor craft?", []string{"- Test Linen Bag (bag, Tailoring): learned at skill 5, a trainer teaches it", "- Test Silk Pack (bag, Tailoring): learned at skill 125, a recipe item teaches it", "no slot count"}, []string{"Soul Bag", "Shirt", "Quiver"}},
		{"what bag does tailoring make at 100", []string{"Test Linen Bag"}, []string{"Test Silk Pack"}},
		{"which soul bags can tailors make?", []string{"- Test Soul Bag (soul bag, Tailoring): learned at about skill 230 (the rows give an estimate)"}, []string{"Linen Bag"}},
		{"what quiver can a leatherworker craft?", []string{"- Test Heavy Quiver (quiver, Leatherworking): learned at skill 125, a trainer teaches it; needs level 30 to carry"}, []string{"Ammo Pouch"}},
		{"which ammo pouches can leatherworkers make?", []string{"- Test Ammo Pouch (ammo pouch, Leatherworking): learned at skill 25"}, []string{"Quiver", "needs level"}},
		{"what skill do I need to craft a Test Silk Pack?", []string{"- Test Silk Pack (bag, Tailoring): learned at skill 125"}, []string{"Linen Bag"}},
	} {
		got := CraftedBagFacts(ds, tc.q)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%q: facts lack %q:\n%s", tc.q, w, got)
			}
		}
		for _, n := range tc.not {
			if strings.Contains(got, n) {
				t.Errorf("%q: facts hold %q:\n%s", tc.q, n, got)
			}
		}
	}
	for _, q := range []string{"how many slots does a Test Linen Bag have?", "what is the best bag for a hunter?", "where do I buy a bag?", "what helm should I wear?", "which tailoring recipe makes mooncloth?"} {
		if got := CraftedBagFacts(ds, q); got != "" {
			t.Errorf("%q: a crafted bag list for another question:\n%s", q, got)
		}
	}
	if got := CraftedBagFacts(nil, "which bags can a tailor craft?"); got != "" {
		t.Errorf("no dataset: %s", got)
	}
}

// The gates of the lines the specialization, class quest and bag size questions get.
func TestSpecClassQuestAndBagSizeGates(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"Which specialization lets me make Thorium Brotherhood armor?", specChoiceFact},
		{"which specialization makes the best weapons for a warrior", specChoiceFact},
		{"Is there an Engineering specialization quest at level 40?", specChoiceFact},
		{"where do I learn the engineering specialization?", specChoiceFact},
		{"How do I get the priest Shadow Word Pain quest?", classQuestFact},
		{"Which quest gives paladins their first Seal?", classQuestFact},
		{"Which quest gives a hunter the Quel'Thalas ranged weapon?", classQuestFact},
		{"How many slots does a Small Silk Pack have?", bagSizeFact},
		{"How many slots does Crusader's Knapsack have?", bagSizeFact},
	} {
		if got := LimitFacts(tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("%q: facts lack the line %.40q:\n%s", tc.q, tc.want, got)
		}
	}
	for _, tc := range []struct{ q, not string }{
		{"What is the gnome Engineering Specialization racial?", specChoiceFact},
		{"Is sword specialization good for a human warrior?", specChoiceFact},
		{"What does weapon specialization do for armor?", specChoiceFact},
		{"How many slots does the pack mule have?", bagSizeFact},
	} {
		if got := LimitFacts(tc.q); strings.Contains(got, tc.not) {
			t.Errorf("%q: facts hold the line %.40q:\n%s", tc.q, tc.not, got)
		}
	}
}
