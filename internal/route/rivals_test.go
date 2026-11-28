package route

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
)

// rivalWorld is readyWorld plus the rival pair 1367/1368, a quest with a reputation objective (1000)
// and an unrelated quest (1001), all finishing at NPC 101 on the home map.
func rivalWorld() *questie.Index {
	ix := readyWorld()
	for _, id := range []int{1000, 1001, 1367, 1368} {
		q := &questie.Quest{ID: id, Name: "Quest " + itoa(id), Level: 9, Finishers: []questie.Ref{{ID: 101}}}
		if id == 1000 || id == 1001 {
			q.Creatures = []questie.Ref{{ID: 1}}
		}
		ix.Quests[id] = q
	}
	return ix
}

func rivalChar(prefs *character.PlanPrefs, logged ...character.Quest) character.Character {
	c := readyChar(7001, 48, 49)
	c.QuestsCaptured = true
	c.Quests = logged
	c.PlanPrefs = prefs
	return c
}

func logQ(id int, objs ...character.Objective) character.Quest {
	return character.Quest{QuestID: id, Title: "Quest " + itoa(id), Objectives: objs}
}

func TestReputationObjectiveIsANoteNotAStop(t *testing.T) {
	rep := character.Objective{Text: "Neutral / Friendly Gelkis Clan Centaur", Type: "reputation"}
	kill := character.Objective{Text: "Near Giver slain: 0/1"}
	p := Build(rivalChar(nil, logQ(1000, rep, kill)), rivalWorld())
	for _, s := range p.Steps {
		if strings.Contains(s.Label, "Gelkis") || s.Kind == KindTurnIn && s.QuestID == 1000 {
			t.Errorf("reputation or the waiting turn-in on the route: %+v", s)
		}
	}
	if len(p.Find) != 0 || stepIndex(p, KindObjective, 1000) < 0 {
		t.Errorf("the other objective should route and nothing sit under Find: steps %v, find %+v", stepKinds(p), p.Find)
	}
	want := "Quest 1000: Reach Friendly with Gelkis Clan Centaur: kill Magram centaurs or turn in Gelkis quests"
	if !hasNote(p.Notes, want) {
		t.Errorf("notes %q lack %q", p.Notes, want)
	}
	var later bool
	for _, l := range p.Later {
		later = later || l.Kind == KindTurnIn && l.QuestID == 1000 && strings.HasSuffix(l.Label, "(needs Friendly)")
	}
	if !later {
		t.Errorf("turn-in should wait in later as needs Friendly: %+v", p.Later)
	}
}

func TestReputationNoteSaysWhenTheDataDoesNotKnow(t *testing.T) {
	note, need := reputationNote(character.Objective{Text: "Honored with Some Faction", Type: "reputation"})
	if need != "Honored" || note != "Reach Honored with Some Faction: the data doesn't say how" {
		t.Errorf("got %q, %q", note, need)
	}
}

func TestIsReputationObjective(t *testing.T) {
	for text, want := range map[string]bool{
		"Complete Neutral / Friendly Gelkis Clan Centaur": true,
		"Friendly with Magram Clan Centaur":               true,
		"Neutral":                                         false,
		"Friendly Fire victims slain: 0/4":                false,
		"Kill 5 Gelkis Outrunners":                        false,
	} {
		if got := isReputationObjective(character.Objective{Text: text}); got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
	if !isReputationObjective(character.Objective{Text: "x", Type: "reputation"}) {
		t.Error("objective type reputation must count")
	}
}

func TestRivalQuestsAreAChoice(t *testing.T) {
	both := []character.Quest{logQ(1367), logQ(1368)}
	p := Build(rivalChar(nil, both...), rivalWorld())
	for _, s := range p.Steps {
		if s.QuestID == 1367 || s.QuestID == 1368 {
			t.Errorf("a rival quest was routed: %+v", s)
		}
	}
	var choice int
	for _, k := range p.Parked {
		if k.Why == "Choose Gelkis or Magram (rivals): hide the one you skip" {
			choice++
		}
	}
	if choice != 1 || len(p.Parked) != 2 {
		t.Errorf("want one choice line over two parked quests, got %+v", p.Parked)
	}
}

func TestHidingOneRivalRoutesTheOther(t *testing.T) {
	prefs := &character.PlanPrefs{Hidden: map[int]bool{1367: true}}
	p := Build(rivalChar(prefs, logQ(1367), logQ(1368)), rivalWorld())
	if stepIndex(p, KindObjective, 1368) < 0 && stepIndex(p, KindTurnIn, 1368) < 0 && len(p.Find) == 0 && len(p.Trips) == 0 {
		t.Errorf("Gelkis should route once Magram is hidden: %v", stepKinds(p))
	}
	for _, k := range p.Parked {
		if k.QuestID == 1368 {
			t.Errorf("Gelkis parked: %+v", k)
		}
	}
}

func TestUnrelatedQuestIsUnchangedByRivals(t *testing.T) {
	p := Build(rivalChar(nil, logQ(1001, character.Objective{Text: "Near Giver slain: 0/1"})), rivalWorld())
	if stepIndex(p, KindObjective, 1001) < 0 || len(p.Parked) != 0 || len(p.Notes) != 0 {
		t.Errorf("steps %v parked %+v notes %q", stepKinds(p), p.Parked, p.Notes)
	}
}

func hasNote(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
