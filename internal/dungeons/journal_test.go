package dungeons

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/dungeonjournal"
)

// journal is an invented DungeonJournal index for the synthetic dataset's Wailing Caverns: its boss
// carries a loot list with an upgrade for the priest (item 1, which the dataset does not list for
// this dungeon), a warrior-only item and an unnamed one; a boss the dataset has not heard of; and a
// two-quest chain with a breadcrumb.
func journal() *dungeonjournal.Index {
	return &dungeonjournal.Index{
		Schema: 1, Version: "1.0", Key: "k",
		Dungeons: []dungeonjournal.Dungeon{{
			ID: 2, Name: "Wailing Caverns", Entrance: "The Barrens",
			Bosses: []dungeonjournal.Boss{
				{ID: 1, Name: "Boss C", Loot: []dungeonjournal.Loot{{ItemID: 1}, {ItemID: 77, Name: "Iron Axe", Classes: []string{"WARRIOR"}}, {Name: "Odd Charm"}}},
				{ID: 2, Name: "Phantom Boss"},
			},
			QuestIDs: []int{8001, 8002},
		}},
		Quests: map[int]*dungeonjournal.Quest{
			8000: {ID: 8000, Name: "Smoke Signal"},
			8001: {ID: 8001, Name: "Chasm Errand", Level: 18, Giver: "Rask", Next: []int{8002}, Breadcrumbs: []int{8000}},
			8002: {ID: 8002, Name: "Second Errand", Level: 19, Prev: []int{8001}},
		},
	}
}

func TestAbsentJournalChangesNoAnswer(t *testing.T) {
	ds, c := synth(t), priest(20)
	want, err := PlanWith(c, ds, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := PlanWithJournal(c, ds, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if Render(c, got, 0) != Render(c, want, 0) {
		t.Errorf("a nil journal changed the plan:\n%s\nvs\n%s", Render(c, got, 0), Render(c, want, 0))
	}
	a, _, _ := Named(c, ds, nil, "Wailing Caverns")
	b, _, _ := NamedWith(c, ds, nil, nil, "Wailing Caverns")
	if RenderNamed(c, *a, 0) != RenderNamed(c, *b, 0) || strings.Contains(RenderNamed(c, *b, 0), "DungeonJournal") {
		t.Error("a nil journal changed a named dungeon")
	}
	// a journal that knows no such dungeon adds nothing either
	other := &dungeonjournal.Index{Dungeons: []dungeonjournal.Dungeon{{Name: "Elsewhere"}}}
	if c2, _, _ := NamedWith(c, ds, nil, other, "Wailing Caverns"); c2.Journal || RenderNamed(c, *c2, 0) != RenderNamed(c, *a, 0) {
		t.Error("an unrelated journal changed the answer")
	}
}

func TestJournalBossesLootAndQuests(t *testing.T) {
	var notes []string
	old := dungeonjournal.Debug
	dungeonjournal.Debug = func(m string) { notes = append(notes, m) }
	t.Cleanup(func() { dungeonjournal.Debug = old })

	c := priest(20)
	p, _, err := NamedWith(c, synth(t), nil, journal(), "Wailing Caverns")
	if err != nil || p == nil || !p.Journal {
		t.Fatalf("named: %+v %v", p, err)
	}
	if len(p.JournalBosses) != 2 || p.JournalBosses[0].Name != "Boss C" {
		t.Fatalf("bosses %+v", p.JournalBosses)
	}
	var loot []string
	for _, l := range p.JournalBosses[0].Loot {
		loot = append(loot, l.Name)
	}
	// the priest's upgrade first, then the unnamed-by-id item the addon names; the warrior's axe is left out
	if got := strings.Join(loot, ","); got != "Mind Hood,Odd Charm" || !p.JournalBosses[0].Loot[0].Upgrade {
		t.Errorf("loot for a priest = %s", got)
	}
	var fromJournal int
	for _, d := range p.Drops {
		if d.Journal {
			fromJournal++
			if d.Item != "Mind Hood" || d.Boss != "Boss C" {
				t.Errorf("journal drop %+v", d)
			}
		}
	}
	if fromJournal != 1 {
		t.Errorf("%d drops from the journal, drops %+v", fromJournal, p.Drops)
	}
	// 8001 is a chain start; 8002 waits for it. 8000 is a breadcrumb, not a dungeon quest.
	var picks []string
	for _, q := range p.Pickups {
		if q.Journal {
			picks = append(picks, q.Title+"/"+q.Giver)
		}
	}
	if got := strings.Join(picks, ","); got != "Chasm Errand/Rask" {
		t.Errorf("journal pickups = %q", got)
	}
	text := RenderNamed(c, *p, 0)
	for _, want := range []string{"Bosses in order, with the loot your class and spec can use (from your DungeonJournal addon)", "1. Boss C: Mind Hood (an upgrade for you), Odd Charm", "2. Phantom Boss",
		"Chasm Errand -> Second Errand", "Breadcrumb: Smoke Signal leads to Chasm Errand", "[from your DungeonJournal addon]", "(from your DungeonJournal addon)"} {
		if !strings.Contains(text, want) {
			t.Errorf("render missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Iron Axe") {
		t.Error("a warrior's axe was listed for a priest")
	}
	// disagreements go to the debug log, never into the answer
	if len(notes) == 0 || !strings.Contains(strings.Join(notes, "|"), "Phantom Boss") || strings.Contains(text, "disagree") || strings.Contains(text, "not in the dataset") {
		t.Errorf("notes %v", notes)
	}
	if !strings.Contains(p.JournalFacts(), "not general knowledge") {
		t.Error("the facts do not say they are facts")
	}
}

func TestJournalChainStopsOnDoneQuestsAndPickupsFollow(t *testing.T) {
	c := priest(20)
	c.CompletedQuests = []int{8001}
	p, _, _ := NamedWith(c, synth(t), nil, journal(), "Wailing Caverns")
	var picks []string
	for _, q := range p.Pickups {
		if q.Journal {
			picks = append(picks, q.Title)
		}
	}
	if got := strings.Join(picks, ","); got != "Second Errand" {
		t.Errorf("after the first quest: %q", got)
	}
	if got := RenderNamed(c, *p, 0); !strings.Contains(got, "Chasm Errand [done] -> Second Errand") {
		t.Errorf("chain does not mark the done quest:\n%s", got)
	}
}
