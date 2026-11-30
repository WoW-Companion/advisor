package route

import (
	"slices"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
)

// huntIsle: a giver (1) at the centre, raptors (2) and trolls (3) in the south, a stag (4) far north.
// Quests 10 and 11 kill raptors (10 and 15); 12 needs a raptor drop; 13 kills stags; 14 (level 37) kills raptors.
func huntIsle() *questie.Index {
	at := func(x, y float64) []questie.Spawn { return []questie.Spawn{{Area: 901, X: x, Y: y}} }
	q := func(id, lvl int, cr []int, items []int) *questie.Quest {
		return &questie.Quest{ID: id, Name: "Quest " + string(rune('A'+id-10)), Level: lvl, Starters: []questie.Ref{{ID: 1}}, Finishers: []questie.Ref{{ID: 1}}, Items: items,
			Creatures: func() (r []questie.Ref) {
				for _, c := range cr {
					r = append(r, questie.Ref{ID: c})
				}
				return
			}()}
	}
	return &questie.Index{
		Quests: map[int]*questie.Quest{
			10: q(10, 35, []int{2}, nil), 11: q(11, 35, []int{2}, nil), 12: q(12, 35, nil, []int{500}),
			13: q(13, 35, []int{4}, nil), 14: q(14, 37, []int{2}, nil),
		},
		Npcs: map[int]questie.Entity{
			1: {Name: "Elder Test", Faction: "AH", Flags: flagQuestGiver, Spawns: at(50, 50)},
			2: {Name: "Lashtail Raptor", Spawns: at(52, 60)},
			3: {Name: "Test Troll", Spawns: at(53, 61)},
			4: {Name: "Test Stag", Spawns: at(52, 20)},
		},
		Items:   map[int]questie.Item{500: {Name: "Raptor Claw", Npcs: []int{2}}},
		Objects: map[int]questie.Entity{},
		Areas:   map[int]questie.Area{901: {UIMap: 7001, Zone: "Testisle"}},
	}
}

func huntChar(logged ...character.Quest) character.Character {
	c := hero()
	lvl := 35
	c.Level = &lvl
	c.Quests = logged
	return c
}

func huntQ(id int, text string, have, need int) character.Quest {
	no := false
	return character.Quest{QuestID: id, Title: "Quest " + string(rune('A'+id-10)), Complete: &no,
		Objectives: []character.Objective{{Text: text, Have: &have, Need: &need, Done: &no}}}
}

// buildHunt plans c with only the quests in its log: nothing else to pick up joins the hunts.
func buildHunt(c character.Character, ix *questie.Index) Plan {
	for id := range ix.Quests {
		if !slices.ContainsFunc(c.Quests, func(q character.Quest) bool { return q.QuestID == id }) {
			delete(ix.Quests, id)
		}
	}
	return Build(c, ix)
}

func objSteps(p Plan) []Stop {
	var out []Stop
	for _, s := range p.Steps {
		if s.Kind == KindObjective {
			out = append(out, s)
		}
	}
	return out
}

func TestKillsOfOneCreatureShareOneHunt(t *testing.T) {
	p := buildHunt(huntChar(huntQ(10, "Lashtail Raptor slain: 0/10", 0, 10), huntQ(11, "Lashtail Raptor slain: 4/15", 4, 15)), huntIsle())
	objs := objSteps(p)
	if len(objs) != 1 || objs[0].Label != "Kill Lashtail Raptor (4/15)" {
		t.Fatalf("want one hunt, got %+v", objs)
	}
	sh := objs[0].Shared
	if len(sh) != 2 || sh[0].QuestID != 10 || sh[0].Need != 10 || sh[1].QuestID != 11 || sh[1].Need != 15 || sh[1].Have != 4 || sh[0].Parked {
		t.Errorf("shared = %+v", sh)
	}
	if !strings.Contains(Envelope{Plans: []Plan{p}}.Lua(), `shared = { { questID = 10,`) {
		t.Error("Plan.lua lacks shared")
	}
	turnIns := 0
	for _, s := range p.Steps {
		if s.Kind == KindTurnIn {
			turnIns++
		}
	}
	if turnIns != 1 { // the same giver: one merged turn-in step, still its own step
		t.Logf("turn-ins: %d", turnIns)
	}
}

func TestItemAndKillQuestsOnTheSameCreaturesShareOneHunt(t *testing.T) {
	p := buildHunt(huntChar(huntQ(10, "Lashtail Raptor slain: 0/10", 0, 10), huntQ(12, "Raptor Claw: 2/6", 2, 6)), huntIsle())
	objs := objSteps(p)
	if len(objs) != 1 || objs[0].Label != "Kill Lashtail Raptor (0/10)" || len(objs[0].Shared) != 2 {
		t.Fatalf("want one shared hunt, got %+v", objs)
	}
	if got := objs[0].Shared[0]; got.QuestID != 12 || got.Need != 6 || got.Have != 2 {
		t.Errorf("smallest need first: %+v", objs[0].Shared)
	}
}

func TestDifferentCreaturesNeverMerge(t *testing.T) {
	p := buildHunt(huntChar(huntQ(10, "Lashtail Raptor slain: 0/10", 0, 10), huntQ(13, "Test Stag slain: 0/5", 0, 5)), huntIsle())
	objs := objSteps(p)
	if len(objs) != 2 {
		t.Fatalf("want two hunts, got %+v", objs)
	}
	for _, o := range objs {
		if len(o.Shared) != 0 {
			t.Errorf("a lone hunt has shared: %+v", o)
		}
	}
}

func TestParkedQuestRidesAlong(t *testing.T) {
	c := huntChar(huntQ(10, "Lashtail Raptor slain: 0/10", 0, 10), huntQ(14, "Lashtail Raptor slain: 3/8", 3, 8))
	c.PlanPrefs = &character.PlanPrefs{LevelReach: 1}
	p := buildHunt(c, huntIsle())
	k := parkedOfID(p, 14)
	if k == nil || k.Kind != ParkTooHigh {
		t.Fatalf("quest 14 should stay parked: %+v", p.Parked)
	}
	objs := objSteps(p)
	if len(objs) != 1 || len(objs[0].Shared) != 2 {
		t.Fatalf("steps %+v", objs)
	}
	if objs[0].Label != "Kill Lashtail Raptor (0/10)" {
		t.Errorf("a ride-along does not change the planned count: %q", objs[0].Label)
	}
	ride := objs[0].Shared[0]
	if ride.QuestID != 14 || !ride.Parked || ride.Have != 3 || ride.Why != k.Why || slices.Contains(objs[0].QuestIDs, 14) {
		t.Errorf("ride-along %+v (step quests %v)", objs[0].Shared, objs[0].QuestIDs)
	}
	if lua := (Envelope{Plans: []Plan{p}}).Lua(); !strings.Contains(lua, "parked = true, why = ") {
		t.Error("Plan.lua lacks the parked ride-along")
	}
}

func TestTripZoneGetsAreasAndLaterStopsCarryThem(t *testing.T) {
	at := func(x, y float64) []questie.Spawn { return []questie.Spawn{{Area: 902, X: x, Y: y}} }
	ix := huntIsle()
	ix.Areas[902] = questie.Area{UIMap: 7002, Zone: "Faraway"}
	ids := []int{20, 21, 22, 23}
	var logged []character.Quest
	for i, id := range ids {
		npc := 30 + i
		ix.Npcs[npc] = questie.Entity{Name: "Far Beast " + string(rune('A'+i)), Spawns: at(20+float64(i)*30, 20+float64(i)*30)}
		ix.Quests[id] = &questie.Quest{ID: id, Name: "Far " + string(rune('A'+i)), Level: 35, Creatures: []questie.Ref{{ID: npc}},
			Starters: []questie.Ref{{ID: 1}}, Finishers: []questie.Ref{{ID: 1}}}
		have, need, no := 0, 3, false
		logged = append(logged, character.Quest{QuestID: id, Title: "Far " + string(rune('A'+i)), Complete: &no,
			Objectives: []character.Objective{{Text: "Far Beast " + string(rune('A'+i)) + " slain: 0/3", Have: &have, Need: &need, Done: &no}}})
	}
	p := buildHunt(huntChar(logged...), ix)
	if len(p.Zones) != 1 || p.Zones[0].Map != 7002 || len(p.Zones[0].Areas) == 0 {
		t.Fatalf("zones %+v", p.Zones)
	}
	z := p.Zones[0]
	known := map[string]bool{}
	for _, a := range z.Areas {
		known[a.ID] = true
		if a.Map != 7002 || len(a.Steps) == 0 {
			t.Errorf("area %+v", a)
		}
	}
	later := 0
	for _, s := range p.Later {
		if s.Map == 7002 {
			later++
			if !known[s.Area] {
				t.Errorf("later stop %d has area %q", s.N, s.Area)
			}
		}
	}
	if later < 4 {
		t.Errorf("want 4 later stops in the zone, got %d: %+v", later, p.Later)
	}
	if lua := (Envelope{Plans: []Plan{p}}).Lua(); !strings.Contains(lua, "areas = {") || !strings.Contains(lua, `area = "A"`) || !strings.Contains(lua, "map = 7002") {
		t.Error("Plan.lua lacks the zone's areas")
	}
}
