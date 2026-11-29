package route

import (
	"bytes"
	"strings"
	"testing"

	"github.com/parquet-go/parquet-go"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

type hintItem struct {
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

func TestTurnInStepGetsTheRewardUpgradeHint(t *testing.T) {
	var buf bytes.Buffer
	rows := []hintItem{
		{1, "Worn Dagger", 10, 10, 2, 2, 15, 13, -1, []int16{7}, "known", 0},
		{2, "Bludgeon of Betrayed Virtues", 22, 10, 2, 2, 15, 13, -1, []int16{3, 7}, "known", 0},
	}
	if err := parquet.Write(&buf, rows); err != nil {
		t.Fatal(err)
	}
	ds := store.New(store.ReaderSource{"items": store.SizedReaderAt{ReaderAt: bytes.NewReader(buf.Bytes()), Size: int64(buf.Len())}})
	lvl, one := 20, 1
	c := character.Character{Name: "Rogue", Class: "ROGUE", Level: &lvl,
		Equipment: map[string]character.EquippedItem{"mainhand": {Slot: "mainhand", ItemID: &one}},
		QuestRewards: map[int]character.QuestReward{
			7: {QuestID: 7, Choices: []character.RewardItem{{ID: 2, Count: 1}}},
		}}
	p := Plan{Steps: []Stop{
		{N: 1, Kind: KindTurnIn, QuestID: 7, Label: "Turn in Fangs to Bob"},
		{N: 2, Kind: KindTurnIn, QuestID: 8, Label: "Turn in Other to Bob"},
		{N: 3, Kind: KindPickup, QuestID: 7, Label: "Pick up Fangs"},
	}}
	addRewardHints(&p, c, ds)
	if got := p.Steps[0].Label; !strings.HasSuffix(got, "(reward upgrade: Bludgeon of Betrayed Virtues (main hand))") {
		t.Fatalf("turn-in with an upgrade choice: %q", got)
	}
	if p.Steps[1].Label != "Turn in Other to Bob" || p.Steps[2].Label != "Pick up Fangs" {
		t.Fatalf("other steps unchanged: %+v", p.Steps)
	}
}
