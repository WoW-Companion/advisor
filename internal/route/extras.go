package route

import (
	"math"
	"sort"

	"github.com/WoW-Companion/advisor/internal/advice"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/items"
	"github.com/WoW-Companion/advisor/internal/questie"
)

// MaxExtraGuides is the most guides a plan adds for quests it does not route.
const MaxExtraGuides = 80

// ExtraReachSlack is how far above the level reach an extra quest may sit: a quest picked up on the way
// is allowed to be a little harder than one the plan would walk to.
const ExtraReachSlack = 3

// ExtraSizeFactor is how much bigger than its own size without extras a plan's Plan.lua text may grow.
const ExtraSizeFactor = 1.5

// extraSource is a source that can name quests the player may pick up on the way, with their guides.
type extraSource interface {
	// extras returns up to limit quests, nearest zone first, whose giver (or whose starting item's
	// dropper) stands on one of zones (map ids, nearest first), skipping the ids in skip. Each has
	// placed objectives and a placed turn-in.
	extras(c character.Character, at *questie.Where, zones []int, skip map[int]bool, limit int) []*quest
}

type extraCand struct {
	q    *questie.Quest
	rank int     // index of the nearest zone in zones
	dist float64 // from the player, when the source stands on the player's map
	ax   float64 // where the quest starts: the anchor for placing its objectives
	ay   float64
}

// extras implements extraSource. A quest qualifies when it is open to the player (level up to reach
// plus ExtraReachSlack, race, class, side, prerequisites, not done), its starter is an NPC or object on
// a listed zone or an item dropped there, and all its objectives and its turn-in have a place.
func (s *questieSource) extras(c character.Character, at *questie.Where, zones []int, skip map[int]bool, limit int) []*quest {
	if c.Level == nil || len(zones) == 0 || limit <= 0 {
		return nil
	}
	rank := map[int]int{}
	for i, m := range zones {
		if _, ok := rank[m]; !ok {
			rank[m] = i
		}
	}
	curMap, px, py, haveXY := 0, 0.0, 0.0, false
	if at != nil {
		px, py, haveXY = at.X, at.Y, true
		if at.MapID != nil {
			curMap = *at.MapID
		}
	}
	who := advice.WhoOf(c)
	if reach := c.Reach(); reach >= 0 {
		who.Above = reach + ExtraReachSlack
	} else {
		who.Above = 1 << 20
	}
	// nearest is the best spawn of refs on a listed zone: lowest rank, then nearest the player.
	nearest := func(refs []questie.Ref) (extraCand, bool) {
		var best extraCand
		found := false
		for _, p := range s.points(refs) {
			r, ok := rank[p.m]
			if !ok {
				continue
			}
			d := 0.0
			if haveXY && p.m == curMap {
				d = math.Hypot(p.x-px, p.y-py)
			}
			if !found || r < best.rank || (r == best.rank && d < best.dist) {
				best, found = extraCand{rank: r, dist: d, ax: p.x, ay: p.y}, true
			}
		}
		return best, found
	}
	dropRefs := func(id int) []questie.Ref {
		var refs []questie.Ref
		it, ok := s.qx.Items[id]
		if !ok {
			return nil
		}
		for _, n := range it.Npcs {
			refs = append(refs, questie.Ref{ID: n})
		}
		for _, o := range it.Objects {
			refs = append(refs, questie.Ref{Object: true, ID: o})
		}
		return refs
	}

	var cands []extraCand
	for id, qq := range s.qx.Quests {
		if skip[id] || qq == nil || items.Unobtainable(qq.Name) {
			continue
		}
		// Eligible wants a giver; an item-started quest has none, so check a copy that has one.
		probe := *qq
		if len(probe.Starters) == 0 {
			probe.Starters = []questie.Ref{{ID: -1}}
		}
		if !probe.Eligible(who) || s.qx.Hostile(qq, who) {
			continue
		}
		if qq.Elite && !c.ElitesIncluded() && !classQuestOf(c, qq) {
			continue
		}
		var best extraCand
		found := false
		consider := func(refs []questie.Ref) {
			if cd, ok := nearest(refs); ok && (!found || cd.rank < best.rank || (cd.rank == best.rank && cd.dist < best.dist)) {
				best, found = cd, true
			}
		}
		consider(qq.Starters)
		startItems := qq.StartItems
		if len(qq.Starters) == 0 && len(startItems) == 0 {
			startItems = qq.SrcItems[:min(1, len(qq.SrcItems))] // sourceItemId: the item the quest is read from
		}
		for _, it := range startItems {
			consider(dropRefs(it))
		}
		if !found {
			continue
		}
		best.q = qq
		cands = append(cands, best)
	}
	sort.Slice(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		switch {
		case a.rank != b.rank:
			return a.rank < b.rank
		case a.dist != b.dist:
			return a.dist < b.dist
		}
		return a.q.ID < b.q.ID
	})

	var out []*quest
	for _, cd := range cands {
		if len(out) >= limit {
			break
		}
		if q := s.extraQuest(c, cd); q != nil {
			out = append(out, q)
		}
	}
	return out
}

// extraQuest resolves a candidate's objectives and turn-in; nil when any of them has no place.
func (s *questieSource) extraQuest(c character.Character, cd extraCand) *quest {
	qq := cd.q
	if s.place == nil {
		return nil
	}
	q := &quest{id: qq.ID, name: qq.Name, level: qq.Level, must: classQuestOf(c, qq), elite: s.eliteOf(qq, nil)}
	var unplaced []*spot
	q.objs, unplaced = s.place(qq, cd.ax, cd.ay)
	if len(unplaced) > 0 {
		return nil
	}
	q.turnin = s.turnin(qq, cd.ax, cd.ay)
	if q.turnin == nil || q.turnin.m == 0 {
		return nil
	}
	for _, sp := range q.chain() {
		if sp.m == 0 {
			return nil
		}
		sp.level, sp.elite = q.level, q.elite
	}
	return q
}

// addExtraGuides adds a guide for each quest the player may pick up on the way: one the plan does not
// route, whose giver (or whose starting item's dropper) is in the zone of HERE or of a trip. They are
// marked Extra, nearest zone first, at most MaxExtraGuides, and dropped farthest first while the plan's
// Plan.lua text would grow past ExtraSizeFactor times its size without them.
func addExtraGuides(p *Plan, c character.Character, src source, at *questie.Where, cur int) {
	es, ok := src.(extraSource)
	if !ok {
		return
	}
	zones := []int{cur}
	for _, t := range p.Trips {
		zones = append(zones, t.Map)
	}
	for _, z := range p.Zones {
		zones = append(zones, z.Map)
	}
	have := map[int]bool{}
	for _, g := range p.Guides {
		have[g.QuestID] = true
	}
	for _, id := range p.Basis.InLog {
		have[id] = true
	}
	qs := es.extras(c, at, zones, have, MaxExtraGuides)
	if len(qs) == 0 {
		return
	}
	rank := map[int]int{} // nearest first; guides sorts by id, the cut needs this order
	for i, q := range qs {
		rank[q.id] = i
	}
	extra := guides(qs, p.Steps, p.Zone, src.mapName)
	sort.Slice(extra, func(i, j int) bool { return rank[extra[i].QuestID] < rank[extra[j].QuestID] })
	for i := range extra {
		extra[i].Extra = true
	}
	base := p.Guides
	size := func(n int) int {
		q := *p
		q.Guides = withGuides(base, extra[:n])
		return len(Envelope{Plans: []Plan{q}}.Lua())
	}
	limit := int(float64(size(0)) * ExtraSizeFactor)
	n := sort.Search(len(extra)+1, func(k int) bool { return size(k) > limit }) - 1 // the most that fit
	p.Guides = withGuides(base, extra[:n])
}

// withGuides is base and extra together, by quest id.
func withGuides(base, extra []Guide) []Guide {
	out := append(append([]Guide(nil), base...), extra...)
	sort.Slice(out, func(i, j int) bool { return out[i].QuestID < out[j].QuestID })
	return out
}
