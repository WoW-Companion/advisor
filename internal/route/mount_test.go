package route

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

func mountHero(level, copper int) character.Character {
	c := townHero(0)
	c.Level, c.Money = &level, &copper
	c.Class, c.Race, c.Faction, c.Realm = "ROGUE", "Skyborne", "Horde", "R"
	c.SkillsCaptured = true
	c.Skills = []character.Skill{{Name: "Lockpicking"}}
	return c
}

func mountOpt() Options {
	o := townOpt()
	o.Places = &Places{UIMaps: map[int]UIMap{5001: {ID: 5001, Name: "Zephras Isle"}}}
	return o
}

func TestMountErrandIsFirstWhenFortyWithTheGold(t *testing.T) {
	p := BuildWith(mountHero(40, 1000000), townIndex(), mountOpt())
	if len(p.Steps) == 0 || p.Steps[0].Errand != ErrandTrain || p.Steps[0].Map != 5001 || p.Steps[0].X != 53.8 || p.Steps[0].Y != 81.3 ||
		!strings.HasPrefix(p.Steps[0].Label, "Learn to ride: Genn Fairweather, Fairweather Stables, Zephras Isle.") {
		t.Fatalf("steps: %+v", p.Steps)
	}
	if len(p.Errands) == 0 || p.Errands[0].N != 1 || p.Errands[0].Why == "" {
		t.Fatalf("errands: %+v", p.Errands)
	}
	if p.Notice != "" {
		t.Errorf("notice %q", p.Notice)
	}
}

func TestMountShortAtFortyHasNoErrandAndNoticeMovesToLater(t *testing.T) {
	c := mountHero(40, 917059)
	p := BuildWith(c, townIndex(), mountOpt())
	for _, s := range p.Steps {
		if s.Errand == ErrandTrain {
			t.Fatalf("errand with no gold: %+v", s)
		}
	}
	AddMountGoal(&p, c, nil)
	if !strings.HasPrefix(p.Notice, "Mount: 8g 30s short of 100g") {
		t.Fatalf("notice %q", p.Notice)
	}
	q := BuildWith(c, townIndex(), mountOpt())
	q.Notice = "Quest data is old"
	AddMountGoal(&q, c, nil)
	if q.Notice != "Quest data is old" || len(q.Later) == 0 || !strings.HasPrefix(q.Later[0].Label, "Mount: 8g 30s short") || q.Later[0].N != 1 {
		t.Fatalf("notice %q later %+v", q.Notice, q.Later)
	}
}
