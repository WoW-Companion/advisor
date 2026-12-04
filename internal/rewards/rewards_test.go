package rewards

import (
	"bytes"
	"strings"
	"testing"

	"github.com/parquet-go/parquet-go"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/lua"
	"github.com/WoW-Companion/advisor/internal/store"
)

type itemRow struct {
	ID            int64   `parquet:"id"`
	Name          string  `parquet:"name"`
	ItemLevel     int32   `parquet:"item_level"`
	RequiredLevel int32   `parquet:"required_level"`
	Quality       int32   `parquet:"quality"`
	ClassID       int32   `parquet:"class_id"`
	SubclassID    int32   `parquet:"subclass_id"`
	Slot          int32   `parquet:"slot"`
	ClassMask     int32   `parquet:"allowable_class_mask"`
	StatTypes     []int16 `parquet:"stat_types,list"`
	StatsStatus   string  `parquet:"stats_status"`
	Bonding       int32   `parquet:"bonding"`
}

type lineRow struct {
	LineID   int64  `parquet:"line_id"`
	Name     string `parquet:"name"`
	Position int32  `parquet:"position"`
	QuestID  int64  `parquet:"quest_id"`
}

func table[T any](t *testing.T, rows []T) store.SizedReaderAt {
	t.Helper()
	var buf bytes.Buffer
	if err := parquet.Write(&buf, rows); err != nil {
		t.Fatal(err)
	}
	return store.SizedReaderAt{ReaderAt: bytes.NewReader(buf.Bytes()), Size: int64(buf.Len())}
}

func item(id int64, name string, ilvl, slot, sub int32, stats ...int16) itemRow {
	return itemRow{id, name, ilvl, 10, 2, 2, sub, slot, -1, stats, "known", 0}
}

// A rogue with a weak dagger; item 2 is a melee upgrade (agility), 3 a caster staff the rogue cannot use.
func fixture(t *testing.T) (character.Character, store.DataStore) {
	ds := store.New(store.ReaderSource{
		"items": table(t, []itemRow{
			item(1, "Worn Dagger", 10, 13, 15, 7),
			item(2, "Bludgeon of Betrayed Virtues", 22, 13, 15, 3, 7),
			item(3, "Mage Staff", 22, 17, 10, 5),
			item(4, "Wooden Shield", 20, 14, 6, 7),
		}),
		"quest_lines": table(t, []lineRow{
			{1, "Fang Line", 1, 101}, {1, "Fang Line", 2, 102},
			{2, "Staff Line", 1, 201}, {2, "Staff Line", 2, 202},
		}),
	})
	lvl, one := 20, 1
	c := character.Character{Name: "Rogue", Class: "ROGUE", Level: &lvl, Equipment: map[string]character.EquippedItem{
		"mainhand": {Slot: "mainhand", ItemID: &one},
	}}
	return c, ds
}

func rw(id int, choices ...int64) character.QuestReward {
	r := character.QuestReward{QuestID: id}
	for _, c := range choices {
		r.Choices = append(r.Choices, character.RewardItem{ID: c, Count: 1})
	}
	return r
}

func TestComparisonNamesTheLineWithTheMeleeUpgrade(t *testing.T) {
	c, ds := fixture(t)
	c.QuestRewards = map[int]character.QuestReward{102: rw(102, 2), 202: rw(202, 3)}
	got := Facts(c, ds, nil, "which quest line has the better final reward, Fang Line or Staff Line?", nil)
	if !strings.Contains(got, `the better line for this character is "Fang Line"`) {
		t.Fatalf("want Fang Line named:\n%s", got)
	}
	if !strings.Contains(got, "Bludgeon of Betrayed Virtues (upgrade for the main hand") || !strings.Contains(got, "FINAL quest") {
		t.Fatalf("want the final reward scored and marked:\n%s", got)
	}
}

func TestMissingCaptureSaysNotSeen(t *testing.T) {
	c, ds := fixture(t)
	c.QuestRewards = map[int]character.QuestReward{102: rw(102, 2)}
	got := Facts(c, ds, nil, "compare Fang Line and Staff Line rewards", nil)
	if !strings.Contains(got, "rewards not seen yet") {
		t.Fatalf("the Staff Line was never seen:\n%s", got)
	}
}

func TestHintOnUpgradeChoiceOnly(t *testing.T) {
	c, ds := fixture(t)
	c.QuestRewards = map[int]character.QuestReward{102: rw(102, 3, 2), 202: rw(202, 3)}
	sc := NewScorer(c, ds)
	if got, want := Hint(sc, c, 102), "reward upgrade: Bludgeon of Betrayed Virtues (main hand)"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := Hint(sc, c, 202); got != "" {
		t.Fatalf("a staff is no upgrade for a rogue: %q", got)
	}
	if got := Hint(sc, c, 999); got != "" {
		t.Fatalf("unseen quest: %q", got)
	}
}

func TestOlderCaptureWithoutTheTableIsUnchanged(t *testing.T) {
	vars, err := lua.Parse(`WoWCompanionDB = { characters = { ["A-R"] = { name = "A" } } }`)
	if err != nil {
		t.Fatal(err)
	}
	f, err := character.LoadWoWC(vars)
	if err != nil || len(f.Characters) != 1 || f.Characters[0].QuestRewards != nil {
		t.Fatalf("no table, no rewards: %v %+v", err, f.Characters)
	}
	c, ds := fixture(t)
	if got := Facts(c, ds, nil, "something unrelated", nil); got != "" && !strings.Contains(got, NotSeen) {
		t.Fatalf("no capture, no line named, want nothing: %q", got)
	}
	if got := Hint(NewScorer(c, ds), c, 102); got != "" {
		t.Fatalf("no hint without rewards: %q", got)
	}
}

func TestParseQuestRewards(t *testing.T) {
	vars, err := lua.Parse(`WoWCompanionDB = { characters = {}, questRewards = { [102] = { choices = { { id = 2, name = "X", count = 1 } }, fixed = { { id = 9 } }, money = 120, xp = 900, rep = { { faction = "Ratchet", amount = 250 } }, seenAt = 5 } } }`)
	if err != nil {
		t.Fatal(err)
	}
	r := character.ParseQuestRewards(vars)[102]
	if len(r.Choices) != 1 || r.Choices[0].ID != 2 || len(r.Fixed) != 1 || r.Money != 120 || r.XP != 900 || len(r.Rep) != 1 || r.Rep[0].Amount != 250 || r.SeenAt != 5 {
		t.Fatalf("%+v", r)
	}
}

// A choice of two names the pick: the better upgrade; and when none is an upgrade, it says so and says the data has no sell price to choose by.
func TestPickLineNamesTheUpgradeOrSaysNone(t *testing.T) {
	c, ds := fixture(t)
	for _, tc := range []struct {
		choices []int64
		want    string
	}{
		{[]int64{3, 2}, "Pick: Bludgeon of Betrayed Virtues, the best upgrade for the main hand"},
		{[]int64{3, 4}, "Pick: none is an upgrade for this character, and the data holds no sell price to choose by."},
	} {
		c.QuestRewards = map[int]character.QuestReward{102: rw(102, tc.choices...)}
		if got := Facts(c, ds, nil, "which reward should I pick for Fang Line?", nil); !strings.Contains(got, tc.want) {
			t.Errorf("choices %v: want %q in\n%s", tc.choices, tc.want, got)
		}
	}
	c.QuestRewards = map[int]character.QuestReward{102: rw(102, 2)}
	if got := Facts(c, ds, nil, "which reward should I pick for Fang Line?", nil); strings.Contains(got, "Pick:") {
		t.Errorf("a single reward is no choice:\n%s", got)
	}
}
