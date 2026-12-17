package route

import (
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/mount"
)

// mountMap is the UI map of the trainer's zone: the row's own id, else the zone found by name in QuestieDB's
// areas or the dataset's UI maps (0: not known, so the errand has no pin).
func mountMap(src source, opt Options, t mount.Trainer) int {
	if t.Map != 0 {
		return t.Map
	}
	if qs, ok := src.(*questieSource); ok {
		for _, a := range qs.qx.Areas {
			if a.UIMap != 0 && a.Sub == "" && strings.EqualFold(a.Zone, t.Zone) {
				return a.UIMap
			}
		}
	}
	if opt.Places != nil {
		for id, u := range opt.Places.UIMaps {
			if strings.EqualFold(u.Name, t.Zone) {
				return id
			}
		}
	}
	return 0
}

// addMountErrand puts the "learn to ride" milestone first in the run when the character is 40 with the gold. It
// is routed like any other trip: the travel step from where the player stands, over known flight points and boats.
func addMountErrand(p *Plan, c character.Character, src source, opt Options, cur int, known bool) {
	st := mount.Of(c, opt.Others)
	if !st.Ready() {
		return
	}
	stop := Stop{N: 1, Kind: KindErrand, Label: st.Errand(), Map: cur, X: NoPos, Y: NoPos, Place: p.Zone, ZoneOnly: true, Errand: ErrandTrain, Needs: []int{}}
	why := "you are level 40 with the gold for riding"
	if st.HasRow {
		stop.Place = st.Trainer.Zone
		if m := mountMap(src, opt, st.Trainer); m != 0 {
			stop.Map, stop.X, stop.Y, stop.ZoneOnly = m, st.Trainer.X, st.Trainer.Y, false
			if m != cur {
				arr := arrivalFor(c, src, m, nil, p.Start)
				why = travelLabel(c, src, m, arr, cur, known)
			}
		}
	}
	for i := range p.Steps {
		p.Steps[i].N++
		if p.Steps[i].After > 0 {
			p.Steps[i].After++
		}
	}
	p.Steps = append([]Stop{stop}, p.Steps...)
	p.Errands = append(p.Errands, Errand{N: 1, Kind: ErrandTrain, Label: stop.Label, Map: stop.Map, X: stop.X, Y: stop.Y, Why: why})
}

// AddMountGoal puts the mount's progress or class-quest line on a finished plan: in the notice (the panel's dim
// line), or first in Later when the plan already has a notice. A plan kept as it was (Raw) is left alone.
func AddMountGoal(p *Plan, c character.Character, others []character.Character) {
	if p.Raw != "" {
		return
	}
	st := mount.Of(c, others)
	line := st.Line()
	if line == "" {
		line = st.ClassLine()
	}
	if line == "" {
		return
	}
	if p.Notice == "" {
		p.Notice = line
		return
	}
	later := append([]Stop{{Kind: KindErrand, Label: line, X: NoPos, Y: NoPos, ZoneOnly: true, Needs: []int{}}}, p.Later...)
	for i := range later {
		later[i].N = i + 1
	}
	p.Later = later
	// Later stops are numbered by place in the list: the zone routes name them by that number.
	for zi := range p.Zones {
		z := &p.Zones[zi]
		for i := range z.Order {
			z.Order[i]++
		}
		for ai := range z.Areas {
			for i := range z.Areas[ai].Steps {
				z.Areas[ai].Steps[i]++
			}
		}
	}
}
