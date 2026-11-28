package route

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/lua"
	"github.com/WoW-Companion/advisor/internal/questie"
)

// extrasIsle is a map (901) with a planned quest and an item-started one, and a far map (902).
func extrasIsle() *questie.Index {
	sp := func(area int, x, y float64) []questie.Spawn { return []questie.Spawn{{Area: area, X: x, Y: y}} }
	ix := &questie.Index{
		Npcs: map[int]questie.Entity{
			1: {Name: "Elder Test", Spawns: sp(901, 50, 50)},
			2: {Name: "Skin Mob", Spawns: sp(901, 40, 40)},
			3: {Name: "Far Mob", Spawns: sp(902, 10, 10)},
			4: {Name: "Far Elder", Spawns: sp(902, 12, 12)},
			5: {Name: "Rival Elder", Faction: "H", Spawns: sp(901, 55, 55)},
		},
		Objects: map[int]questie.Entity{},
		Areas:   map[int]questie.Area{901: {UIMap: 7001, Zone: "Testisle"}, 902: {UIMap: 7002, Zone: "Otherisle"}},
		Items: map[int]questie.Item{
			100: {Name: "Odd Skin", Npcs: []int{2}},
			101: {Name: "Far Skin", Npcs: []int{3}},
		},
		Quests: map[int]*questie.Quest{
			10: {ID: 10, Name: "Planned", Level: 9, Starters: []questie.Ref{{ID: 1}}, Finishers: []questie.Ref{{ID: 1}}},
			20: {ID: 20, Name: "Skin Quest", Level: 10, StartItems: []int{100}, Finishers: []questie.Ref{{ID: 1}}},
			21: {ID: 21, Name: "Far Skin Quest", Level: 10, StartItems: []int{101}, Finishers: []questie.Ref{{ID: 4}}},
			22: {ID: 22, Name: "Done Skin Quest", Level: 10, StartItems: []int{100}, Finishers: []questie.Ref{{ID: 1}}},
			23: {ID: 23, Name: "Horde Skin Quest", Level: 10, StartItems: []int{100}, Finishers: []questie.Ref{{ID: 1}}, Races: 1 << 1},
			24: {ID: 24, Name: "Rival Quest", Level: 10, Starters: []questie.Ref{{ID: 5}}, Finishers: []questie.Ref{{ID: 1}}},
			25: {ID: 25, Name: "Too Hard", Level: 30, StartItems: []int{100}, Finishers: []questie.Ref{{ID: 1}}},
		},
	}
	return ix
}

func TestExtraGuideForItemStartedQuest(t *testing.T) {
	c := hero()
	c.Faction, c.Race = "Alliance", "Human"
	c.CompletedQuests = []int{22}
	p := Build(c, extrasIsle())
	g := guideOf(p, 20)
	if g == nil || !g.Extra {
		t.Fatalf("no extra guide for the item-started quest: %+v", p.Guides)
	}
	if g.TurnIn == nil || g.TurnIn.Map != 7001 || g.TurnIn.X != 50 || !strings.Contains(g.TurnIn.Text, "Elder Test") {
		t.Errorf("turn-in %+v", g.TurnIn)
	}
	if pg := guideOf(p, 10); pg == nil || pg.Extra {
		t.Errorf("the planned quest's guide %+v", pg)
	}
	for id, why := range map[int]string{21: "a drop in an unrelated zone", 22: "completed", 23: "another race", 25: "too high"} {
		if guideOf(p, id) != nil {
			t.Errorf("quest %d (%s) has a guide", id, why)
		}
	}
	if !strings.Contains(luaPlanText(p), "planned = false") {
		t.Error("Plan.lua does not mark the extra guide planned = false")
	}
	root := luaRoot(t, p)
	gd := root["characters"].(lua.Table)["Hero"].(lua.Table)["guidance"].(lua.Table)
	if q, ok := gd[int64(20)].(lua.Table); !ok || q["planned"] != false {
		t.Errorf("Plan.lua guidance for 20: %v", gd[int64(20)])
	}
	if q := gd[int64(10)].(lua.Table); q["planned"] != nil {
		t.Errorf("a planned guide carries planned = %v", q["planned"])
	}
}

// readySource is a source that has read the character's quests, as the planner does before it asks for extras.
func readySource(ix *questie.Index, c character.Character, at *questie.Where) *questieSource {
	s := &questieSource{qx: ix}
	s.quests(c, at)
	return s
}

func luaPlanText(p Plan) string { return Envelope{Generated: 1, Plans: []Plan{p}}.Lua() }

func TestExtraGuidesStayInRouteZones(t *testing.T) {
	c := hero()
	pos := 7001
	at := &questie.Where{MapID: &pos, X: 48, Y: 49}
	src := readySource(extrasIsle(), c, at)
	got := src.extras(c, at, []int{7001}, nil, 80)
	for _, q := range got {
		if q.id == 21 {
			t.Error("a quest whose item drops in another zone was offered")
		}
	}
	got = src.extras(c, at, []int{7001, 7002}, nil, 80)
	ids := map[int]int{}
	for i, q := range got {
		ids[q.id] = i
	}
	if _, ok := ids[21]; !ok || ids[20] > ids[21] {
		t.Errorf("with the far zone listed, 21 should follow 20 (nearest zone first): %v", ids)
	}
}

func TestExtraGuidesCapped(t *testing.T) {
	ix := extrasIsle()
	for id := 0; id < MaxExtraGuides+20; id++ {
		ix.Quests[1000+id] = &questie.Quest{ID: 1000 + id, Name: "Bulk " + itoa(id), Level: 10, StartItems: []int{100}, Finishers: []questie.Ref{{ID: 1}}}
	}
	pos := 7001
	at := &questie.Where{MapID: &pos, X: 48, Y: 49}
	got := readySource(ix, hero(), at).extras(hero(), at, []int{7001}, nil, MaxExtraGuides)
	if len(got) != MaxExtraGuides {
		t.Errorf("%d extras, want the cap %d", len(got), MaxExtraGuides)
	}
}

func TestExtraGuidesStopAtOnePointFiveTimesTheSize(t *testing.T) {
	ix := extrasIsle()
	for id := 0; id < 60; id++ {
		ix.Quests[1000+id] = &questie.Quest{ID: 1000 + id, Name: "Bulk " + itoa(id), Level: 10, StartItems: []int{100}, Finishers: []questie.Ref{{ID: 1}}}
	}
	c := hero()
	p := Build(c, ix)
	var planned []Guide
	extra := 0
	for _, g := range p.Guides {
		if g.Extra {
			extra++
		} else {
			planned = append(planned, g)
		}
	}
	base := p
	base.Guides = planned
	if extra == 0 || extra >= 60 {
		t.Errorf("%d extra guides: want some, but not all 60", extra)
	}
	if got, max := len(luaPlanText(p)), float64(len(luaPlanText(base)))*ExtraSizeFactor; float64(got) > max {
		t.Errorf("Plan.lua is %d bytes, over %.0f", got, max)
	}
}
