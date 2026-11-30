package route

import (
	"cmp"
	"github.com/WoW-Companion/advisor/internal/wording"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/advice"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/items"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/unlock"
)

// questieSource reads quests and coordinates from the player's own QuestieDB. What it reads is used
// at run time for the player's local plan only; nothing here is stored in the repo.
type questieSource struct {
	qx     *questie.Index
	opt    Options
	follow func(use []*quest, cur int, opt Options) []*quest                 // set by quests
	place  func(qq *questie.Quest, ax, ay float64) (found, unplaced []*spot) // set by quests: a quest's objectives, none done
	turnin func(qq *questie.Quest, ax, ay float64) *spot                     // set by quests: a quest's turn-in nearest (ax, ay)
}

// eliteOf says whether a quest is elite, by the first source that answers: the capture (an elite flag or a
// group size on the quest's log entry), then the QuestieDB's own quest tag or type, then the dataset.
func (s *questieSource) eliteOf(qq *questie.Quest, lq *character.Quest) bool {
	if lq != nil {
		if e, ok := lq.IsElite(); ok {
			return e
		}
	}
	return qq.Elite || advice.DatasetElite(qq.ID, s.opt.Data)
}

type pt struct {
	m    int
	x, y float64
	n    int // spawns in the cluster
	name string
	id   int    // the entity's id; objects are 0, so a stop never says an object is an NPC
	area string // the subzone's name, else the zone's: where the point is, in words
}

func (s *questieSource) mapName(m int) string {
	best := ""
	ids := make([]int, 0, len(s.qx.Areas))
	for id := range s.qx.Areas {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		a := s.qx.Areas[id]
		if a.UIMap == m && a.Zone != "" && (best == "" || a.Sub == "") {
			best = a.Zone
		}
	}
	if best == "" {
		return cmp.Or(s.opt.Places.Name(m), unknownPlace)
	}
	return best
}

// travelName names a map for a travel step: the zone, or "Sub (Zone)" for a place that is only a
// subzone (a dungeon), else the stop's own place. Never a bare map number.
func (s *questieSource) travelName(m int, place string) string {
	ids := make([]int, 0, len(s.qx.Areas))
	for id := range s.qx.Areas {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	sub, zone := "", ""
	for _, id := range ids {
		a := s.qx.Areas[id]
		if a.UIMap != m {
			continue
		}
		if a.Sub == "" && a.Zone != "" {
			return a.Zone
		}
		if sub == "" && a.Sub != "" {
			sub, zone = a.Sub, a.Zone
		}
	}
	switch {
	case sub != "" && zone != "" && zone != sub:
		return sub + " (" + zone + ")"
	case sub != "":
		return sub
	case zone != "":
		return zone
	}
	return cmp.Or(s.opt.Places.Travel(m), place, "another area")
}

// flights are the maps the player can fly to: the flight masters they opened, else none known.
func (s *questieSource) flights(c character.Character) (map[int]bool, bool) {
	fl := c.Seen.FlightsFor(sideName(c))
	if len(fl) == 0 {
		return nil, false
	}
	out := map[int]bool{}
	for _, f := range fl {
		out[f.Map] = true
	}
	return out, true
}

func (s *questieSource) entity(r questie.Ref) (questie.Entity, bool) {
	if r.Object {
		e, ok := s.qx.Objects[r.ID]
		return e, ok
	}
	e, ok := s.qx.Npcs[r.ID]
	return e, ok
}

// points are the spawns of the refs, as map points.
func (s *questieSource) points(refs []questie.Ref) []pt {
	var out []pt
	for _, r := range refs {
		e, ok := s.entity(r)
		if !ok {
			continue
		}
		for _, sp := range e.Spawns {
			if a, ok := s.qx.Areas[sp.Area]; ok && a.UIMap != 0 {
				place := a.Sub
				if place == "" {
					place = a.Zone
				}
				id := r.ID
				if r.Object {
					id = 0
				}
				out = append(out, pt{m: a.UIMap, x: sp.X, y: sp.Y, n: 1, name: e.Name, id: id, area: place})
			}
		}
	}
	return out
}

// near is the point of pts closest to (x, y), preferring map m; ok is false when pts is empty.
func near(pts []pt, m int, x, y float64, haveXY bool) (pt, bool) {
	var best pt
	found := false
	for _, p := range pts {
		better := !found
		if found {
			switch {
			case (p.m == m) != (best.m == m):
				better = p.m == m
			case haveXY:
				better = math.Hypot(p.x-x, p.y-y) < math.Hypot(best.x-x, best.y-y)
			}
		}
		if better {
			best, found = p, true
		}
	}
	return best, found
}

// clusters groups points of one map that lie within ClusterSize of a cluster's first point, and
// returns each cluster's centroid with its size, biggest first.
func clusters(pts []pt) []pt {
	var out []pt
	var firsts []pt
	for _, p := range pts {
		hit := -1
		for i, f := range firsts {
			if f.m == p.m && math.Hypot(f.x-p.x, f.y-p.y) <= ClusterSize {
				hit = i
				break
			}
		}
		if hit < 0 {
			firsts = append(firsts, p)
			out = append(out, pt{m: p.m, name: p.name, id: p.id, area: p.area})
			hit = len(out) - 1
		}
		c := &out[hit]
		c.x, c.y, c.n = c.x+p.x, c.y+p.y, c.n+1
	}
	for i := range out {
		out[i].x /= float64(out[i].n)
		out[i].y /= float64(out[i].n)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].n > out[j].n })
	return out
}

// exploreVerbs start an exploration objective's text in the quest log.
var exploreVerbs = []string{"locate", "explore", "find", "discover", "scout", "search", "reach", "investigate", "survey"}

// exploreObjective is the first open objective that no NPC, object or item step covers and whose text
// reads as exploration; "" when there is none.
func (s *questieSource) exploreObjective(open []string, covered map[string]bool) string {
	for _, o := range open {
		low := strings.ToLower(strings.TrimSpace(o))
		hit := false
		for name := range covered {
			hit = hit || strings.Contains(low, name)
		}
		if hit {
			continue
		}
		for _, v := range exploreVerbs {
			if strings.HasPrefix(low, v+" ") {
				return o
			}
		}
	}
	return ""
}

// centroid is the mean of the points on one map (the player's when it has some, else the first
// point's); many reports that more than one point went into it.
func centroid(pts []pt, curMap int) (pt, bool) {
	m := pts[0].m
	for _, p := range pts {
		if p.m == curMap {
			m = curMap
			break
		}
	}
	out := pt{m: m, name: pts[0].name, area: pts[0].area}
	for _, p := range pts {
		if p.m == m {
			out.x, out.y, out.n = out.x+p.x, out.y+p.y, out.n+1
		}
	}
	out.x /= float64(out.n)
	out.y /= float64(out.n)
	return out, out.n > 1
}

func (s *questieSource) quests(c character.Character, at *questie.Where) []*quest {
	var curMap int
	var x, y float64
	haveXY := at != nil
	if at != nil {
		x, y = at.X, at.Y
		if at.MapID != nil {
			curMap = *at.MapID
		}
	}
	var out []*quest
	spotFrom := func(kind string, q *questie.Quest, refs []questie.Ref, ax, ay float64, haveA bool) *spot {
		p, ok := near(s.points(refs), curMap, ax, ay, haveA)
		if !ok {
			return nil
		}
		return &spot{kind: kind, m: p.m, x: p.x, y: p.y, quests: []int{q.ID}, names: []string{q.Name}, label: p.name, npc: p.id, place: p.area}
	}
	// best is the spot for an objective whose spawns are pts: spawns off the current map only count
	// when none is on it; the biggest nearby cluster wins, a cluster under half the biggest's size is
	// not worth a trip.
	best := func(pts []pt, ax, ay float64) (pt, bool) {
		cs := clusters(pts)
		if len(cs) == 0 {
			return pt{}, false
		}
		var cands []pt
		for _, k := range cs {
			if k.m == curMap {
				cands = append(cands, k)
			}
		}
		if len(cands) == 0 {
			cands = cs
		}
		cands = cands[:1+len(filterBig(cands[1:], cands[0].n))]
		return near(cands, curMap, ax, ay, true)
	}
	side := playerSide(c)
	// objectives resolves q's objectives to spots; an objective with no location is returned as an
	// unplaced spot. done are the lower-cased texts of finished objectives; open the texts of the
	// unfinished ones (nil: unknown, as for a quest not yet in the log).
	objectives := func(q *questie.Quest, done, open []string, ax, ay float64) (found, unplaced []*spot) {
		isDone := func(name string) bool {
			for _, d := range done {
				if name != "" && strings.Contains(d, strings.ToLower(name)) {
					return true
				}
			}
			return false
		}
		textOf := func(name string) string {
			for _, o := range open {
				if name != "" && strings.Contains(strings.ToLower(o), strings.ToLower(name)) {
					return o
				}
			}
			return name
		}
		covered := map[string]bool{}
		addPts := func(verb, name string, pts []pt, fromArea bool, h *huntSrc) {
			if name == "" || isDone(name) {
				return
			}
			// A quest in the log lists what is still open: an objective it does not mention is finished
			// (or not this quest's to do), and is not a step.
			if len(open) > 0 && textOf(name) == name {
				return
			}
			covered[strings.ToLower(name)] = true
			mk := func() *spot {
				sp := &spot{kind: KindObjective, quests: []int{q.ID}, names: []string{q.Name}, label: objectiveLabel(verb, textOf(name))}
				sp.addHunt(q.ID, q.Name, h)
				return sp
			}
			if p, ok := best(pts, ax, ay); ok {
				sp := mk()
				sp.m, sp.x, sp.y, sp.place, sp.areaObj = p.m, p.x, p.y, p.area, fromArea
				found = append(found, sp)
				return
			}
			sp := mk()
			sp.unplaced, sp.label = true, sp.label+" (location unknown)"
			unplaced = append(unplaced, sp)
		}
		add := func(verb, name string, refs []questie.Ref, h *huntSrc) { addPts(verb, name, s.points(refs), false, h) }
		for _, r := range q.Creatures {
			if e, ok := s.entity(r); ok {
				verb := creatureVerb(e, side, textOf(e.Name))
				var h *huntSrc
				if verb == "Kill" && !r.Object {
					h = &huntSrc{ids: []int{r.ID}, open: len(open) > 0}
				}
				add(verb, e.Name, []questie.Ref{r}, h)
			}
		}
		for _, id := range q.Items {
			it, ok := s.qx.Items[id]
			if !ok {
				continue
			}
			var refs []questie.Ref
			for _, n := range it.Npcs {
				refs = append(refs, questie.Ref{ID: n})
			}
			for _, o := range it.Objects {
				refs = append(refs, questie.Ref{Object: true, ID: o})
			}
			var h *huntSrc
			if len(it.Npcs) > 0 {
				h = &huntSrc{ids: slices.Clone(it.Npcs), drop: true, open: len(open) > 0}
			}
			add("Collect", it.Name, refs, h)
		}
		for _, c := range q.Credits {
			var refs []questie.Ref
			for _, n := range c.NPCs {
				refs = append(refs, questie.Ref{ID: n})
			}
			var h *huntSrc
			if len(c.NPCs) > 0 {
				h = &huntSrc{ids: slices.Clone(c.NPCs), open: len(open) > 0}
			}
			add("", c.Name, refs, h)
		}
		// An area objective ("reach the shrine") is a place Questie marks with no NPC or object on it.
		for _, tr := range q.Triggers {
			var pts []pt
			for _, sp := range tr.Spawns {
				if a, ok := s.qx.Areas[sp.Area]; ok && a.UIMap != 0 {
					pts = append(pts, pt{m: a.UIMap, x: sp.X, y: sp.Y, n: 1, name: tr.Text, area: cmp.Or(a.Sub, a.Zone)})
				}
			}
			if !tr.End {
				addPts("", tr.Text, pts, true, nil)
				continue
			}
			// triggerEnd is the exploration objective ("Locate the hunters' camp"): one place, the centroid
			// of its points, whatever the log's own wording of it is.
			name := tr.Text
			if len(open) > 0 && textOf(name) == name {
				name = s.exploreObjective(open, covered)
			}
			if name == "" || len(pts) == 0 || isDone(name) {
				continue
			}
			c, many := centroid(pts, curMap)
			covered[strings.ToLower(name)] = true
			label := name
			if len(open) > 0 {
				label = textOf(name)
			}
			sp := &spot{kind: KindObjective, quests: []int{q.ID}, names: []string{q.Name}, label: objectiveLabel("", label),
				m: c.m, x: c.x, y: c.y, place: c.area, areaObj: true, endObj: true, approx: many}
			found = append(found, sp)
		}
		// An unfinished objective the quest's data does not explain has no place to go.
		for _, o := range open {
			hit := false
			for name := range covered {
				hit = hit || strings.Contains(strings.ToLower(o), name)
			}
			if !hit {
				unplaced = append(unplaced, &spot{kind: KindObjective, unplaced: true, quests: []int{q.ID}, names: []string{q.Name}, label: objectiveLabel("", o) + " (location unknown)"})
			}
		}
		return found, unplaced
	}

	inLog := map[int]bool{}
	for _, lq := range c.Quests {
		inLog[lq.QuestID] = true
		qq := s.qx.Quests[lq.QuestID]
		if qq == nil || (lq.Failed != nil && *lq.Failed) {
			continue
		}
		q := &quest{id: qq.ID, name: qq.Name, level: qq.Level, must: classQuestOf(c, qq), hint: qq.Objective, elite: s.eliteOf(qq, &lq)}
		if lq.Level != nil {
			q.level = *lq.Level
		}
		ready := character.Quest(lq).Ready()
		q.done = ready
		complete := ready
		var done, open []string
		for _, o := range lq.Objectives {
			if o.ObjectiveDone() {
				done = append(done, strings.ToLower(o.Text))
			} else if isReputationObjective(o) {
				// A reputation level is reached by other steps, never a stop: a note, and the turn-in waits.
				note, need := reputationNote(o)
				q.repNotes, q.repNeed = append(q.repNotes, note), need
			} else {
				open = append(open, o.Text)
			}
		}
		q.turnin = spotFrom(KindTurnIn, qq, qq.Finishers, x, y, haveXY)
		if !countedInLog(lq) {
			markTrip(s.qx, q.turnin, qq, at)
		}
		// A quest in the log always has its open objectives as steps, even when the capture lists none.
		if !complete && (len(open) > 0 || lq.Observed || len(lq.Objectives) == 0) {
			ax, ay := x, y
			if q.turnin != nil && !haveXY {
				ax, ay = q.turnin.x, q.turnin.y
			}
			q.objs, q.unplaced = objectives(qq, done, open, ax, ay)
			if len(q.objs) == 0 && len(q.unplaced) == 0 && len(lq.Objectives) == 0 && qq.Objective != "" {
				q.unplaced = []*spot{{kind: KindObjective, unplaced: true, quests: []int{qq.ID}, names: []string{qq.Name}, label: objectiveLabel("", qq.Objective) + " (location unknown)"}}
			}
			q.objs, q.unplaced = s.fromGamePOI(c, qq.ID, q.objs, q.unplaced)
			q.objs, q.unplaced = s.zoneOnly(qq, q, q.objs, q.unplaced)
		}
		// A turn-in is for a quest that is done. When the capture does not say so and no objective step
		// explains what is left, the quest is listed under Find and its turn-in withheld.
		if q.turnin != nil && ready && len(q.unplaced) == 0 {
			q.turnin.ready, q.turnin.level = true, q.level
		}
		if !ready && len(q.objs) == 0 && len(q.unplaced) == 0 && q.repNeed == "" {
			q.turnin = nil
			q.unplaced = []*spot{{kind: KindObjective, unplaced: true, quests: []int{qq.ID}, names: []string{qq.Name}, label: "Finish " + qq.Name + " (location unknown)"}}
		}
		out = append(out, q)
	}

	// Quests not in the log that could be picked up now, whose giver stands on the player's map.
	// Without the quest log nothing says what is already in it, so no pick-up is offered.
	if at != nil && curMap != 0 && (c.QuestsCaptured || len(c.Quests) > 0) {
		who := advice.WhoOf(c)
		ids := make([]int, 0, len(s.qx.Quests))
		for id := range s.qx.Quests {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		for _, id := range ids {
			qq := s.qx.Quests[id]
			if inLog[id] || !qq.Eligible(who) || s.qx.Hostile(qq, who) || items.Unobtainable(qq.Name) {
				continue
			}
			pick := spotFrom(KindPickup, qq, qq.Starters, x, y, true)
			if pick == nil || pick.m != curMap {
				continue
			}
			q := &quest{id: qq.ID, name: qq.Name, level: qq.Level, pickup: pick, must: classQuestOf(c, qq), event: qq.Event != "", elite: s.eliteOf(qq, nil)}
			q.festival = festivalSort(qq.Zone)
			q.xp = s.opt.XP[qq.ID]
			if d := s.qx.DungeonOf(qq.ID); d != nil {
				q.dungeon = d.Name
				q.dMin, q.dMax = s.dungeonLevels(d)
			}
			q.objs, q.unplaced = objectives(qq, nil, nil, pick.x, pick.y)
			q.turnin = spotFrom(KindTurnIn, qq, qq.Finishers, pick.x, pick.y, true)
			markTrip(s.qx, q.turnin, qq, at)
			out = append(out, q)
		}
	}
	s.place = func(qq *questie.Quest, ax, ay float64) ([]*spot, []*spot) { return objectives(qq, nil, nil, ax, ay) }
	s.turnin = func(qq *questie.Quest, ax, ay float64) *spot {
		return spotFrom(KindTurnIn, qq, qq.Finishers, ax, ay, true)
	}
	s.follow = func(use []*quest, cur int, opt Options) []*quest {
		who := advice.WhoOf(c)
		tspot := map[int]*spot{}
		var planned []int
		for _, q := range use {
			if q.turnin != nil {
				planned = append(planned, q.id)
				tspot[q.id] = q.turnin
			}
		}
		found := unlock.Find(unlock.Input{Qx: s.qx, Who: who, Planned: planned, Lines: opt.Lines, Obs: opt.Obs,
			Depth: opt.Depth, OnMap: cur, Skip: items.Unobtainable})
		type ranked struct {
			q    *quest
			dist float64
		}
		var rs []ranked
		for _, f := range found {
			qq := s.qx.Quests[f.ID]
			if qq == nil || tooHigh(qq.Level, *c.Level, c.Reach()) {
				continue
			}
			if !c.ElitesIncluded() && !classQuestOf(c, qq) && s.eliteOf(qq, nil) {
				continue // a follow-up that needs a group is not planned
			}
			ax, ay, haveA := x, y, haveXY
			for _, a := range f.UnlockedBy {
				if t := tspot[a]; t != nil {
					ax, ay, haveA = t.x, t.y, true
					break
				}
			}
			pick := spotFrom(KindPickup, qq, qq.Starters, ax, ay, haveA)
			if pick == nil && f.Start != nil {
				pick = &spot{kind: KindPickup, m: f.Start.Map, x: f.Start.X, y: f.Start.Y, quests: []int{qq.ID}, names: []string{qq.Name}, label: f.Start.NPC}
			}
			if pick == nil || pick.m != cur {
				continue
			}
			q := &quest{id: qq.ID, name: qq.Name, level: qq.Level, pickup: pick, must: classQuestOf(c, qq), event: qq.Event != "",
				elite: s.eliteOf(qq, nil), locked: true, depth: f.Depth, unlockedBy: f.UnlockedBy, chainName: f.Chain, observed: f.Observed}
			q.objs, q.unplaced = objectives(qq, nil, nil, pick.x, pick.y)
			if len(q.unplaced) == 0 {
				q.turnin = spotFrom(KindTurnIn, qq, qq.Finishers, pick.x, pick.y, true)
				markTrip(s.qx, q.turnin, qq, at)
			}
			if q.turnin != nil {
				tspot[q.id] = q.turnin
			}
			rs = append(rs, ranked{q, math.Hypot(pick.x-ax, pick.y-ay)})
		}
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].q.depth != rs[j].q.depth {
				return rs[i].q.depth < rs[j].q.depth
			}
			return rs[i].dist < rs[j].dist
		})
		var out []*quest
		for _, r := range rs {
			out = append(out, r.q)
		}
		return out
	}
	return out
}

// poiWindow is how long before the capture a quest map point may have been seen and still count as
// this session's.
const poiWindow = 12 * 60 * 60

// fromGamePOI places the first unplaced objective of a quest in the log at the point the client's
// quest map gave for it (captured as questPOI). The client gives one point per quest, for its current
// objective, so only that first objective is placed, approximately; the others stay unplaced.
func (s *questieSource) fromGamePOI(c character.Character, id int, objs, unplaced []*spot) ([]*spot, []*spot) {
	p, ok := c.QuestPOI[id]
	if !ok || len(unplaced) == 0 || p.Map == 0 {
		return objs, unplaced
	}
	if c.CapturedAt != nil && p.SeenAt > 0 && p.SeenAt < *c.CapturedAt-poiWindow {
		return objs, unplaced // from an earlier session
	}
	sp := *unplaced[0]
	sp.unplaced, sp.approx, sp.game = false, true, true
	sp.m, sp.x, sp.y = p.Map, p.X, p.Y
	sp.place = s.mapName(p.Map)
	sp.label = strings.TrimSuffix(sp.label, " (location unknown)")
	return append(objs, &sp), unplaced[1:]
}

// zoneOnly turns the unplaced objectives of a quest in the log into steps that name only the zone:
// neither the dataset nor the player's Questie database gives a position, and none is guessed. Such a
// step is ordered by the quest's own turn-in (or the zone's map) and shows no coordinates.
func (s *questieSource) zoneOnly(qq *questie.Quest, q *quest, objs, unplaced []*spot) ([]*spot, []*spot) {
	if len(unplaced) == 0 {
		return objs, unplaced
	}
	m, zone := 0, ""
	if a, ok := s.qx.Areas[qq.Zone]; ok && a.UIMap != 0 {
		m, zone = a.UIMap, a.Zone
	}
	if q.turnin != nil {
		m = q.turnin.m
		zone = cmp.Or(zone, s.mapName(m))
	}
	if m == 0 {
		return objs, unplaced // no zone known either: it stays under Find
	}
	zone = cmp.Or(zone, s.mapName(m))
	named := s.subzonesIn(qq.Objective+" "+strings.Join(spotLabels(unplaced), " "), m)
	byOrder := len(named) == len(unplaced)
	for i, u := range unplaced {
		sp := *u
		// The text names a subzone: its centre is an approximate spot, never a guess at a point.
		if c, ok := s.pickSubzone(u.label, named, i, byOrder); ok {
			sp.unplaced, sp.approx, sp.m, sp.x, sp.y, sp.place = false, true, m, c.x, c.y, c.sub
			sp.label = strings.TrimSuffix(u.label, " (location unknown)")
			objs = append(objs, &sp)
			continue
		}
		sp.unplaced, sp.zoneOnly, sp.m, sp.place = false, true, m, zone
		sp.label = wording.Somewhere(strings.TrimSuffix(u.label, " (location unknown)"), zone)
		if q.turnin != nil {
			sp.x, sp.y = q.turnin.x, q.turnin.y // for ordering only; never shown
		} else {
			sp.x, sp.y = 50, 50
		}
		objs = append(objs, &sp)
	}
	return objs, nil
}

func (s *questieSource) followUps(use []*quest, cur int, opt Options) []*quest {
	if s.follow == nil {
		return nil
	}
	return s.follow(use, cur, opt)
}

// classQuestOf reports whether qq is a class quest for c's class: those stops are must-include.
func classQuestOf(c character.Character, qq *questie.Quest) bool {
	return advice.WhoOf(c).ClassID > 0 && qq.ClassQuest()
}

// filterBig keeps the leading clusters at least half the size of the biggest.
func filterBig(cs []pt, biggest int) []pt {
	var out []pt
	for _, c := range cs {
		if c.n*2 >= biggest {
			out = append(out, c)
		}
	}
	return out
}

// npcFlags are the bits of an NPC's npcFlags the planner reads.
const (
	flagQuestGiver = questie.FlagQuestGiver
	flagTrainer    = questie.FlagTrainer
	flagVendor     = questie.FlagVendor
	flagRepair     = questie.FlagRepair
)

// friendly reports whether e is an NPC to talk to, not a mob to fight, for a player of side ("H", "A"
// or "" when unknown). Questie's friendlyToFaction ("A", "H", "AH") must include the player's side, or
// name no faction while the NPC gives quests. With the side unknown any named faction counts.
func friendly(e questie.Entity, side string) bool {
	if e.Faction != "" {
		return questie.FactionAdmits(e.Faction, side)
	}
	return e.Flags&flagQuestGiver != 0
}

// sideName is the faction's capture name, "Horde" or "Alliance": from the faction, else from the race; "" when neither says.
func sideName(c character.Character) string {
	switch playerSide(c) {
	case "H":
		return "Horde"
	case "A":
		return "Alliance"
	}
	return ""
}

// playerSide is "H" for a Horde character and "A" for an Alliance one, from the captured faction, else
// the race; "" when the capture says neither.
func playerSide(c character.Character) string {
	switch strings.ToLower(c.Faction) {
	case "horde":
		return "H"
	case "alliance":
		return "A"
	}
	switch strings.ToLower(strings.ReplaceAll(c.Race, " ", "")) {
	case "orc", "undead", "scourge", "tauren", "troll", "bloodelf", "goblin", "nightborne", "highmountaintauren", "magharorc", "vulpera", "zandalaritroll":
		return "H"
	case "human", "dwarf", "nightelf", "gnome", "draenei", "worgen", "kultiran", "darkirondwarf", "lightforgeddraenei", "voidelf", "mechagnome", "dracthyr":
		return "A"
	}
	return ""
}

var (
	logKill  = regexp.MustCompile(`(?i)\b(slain|killed)\b`)
	logTalk  = regexp.MustCompile(`(?i)^\s*(talk to|speak with|speak to)\b|\bspoken to\b`)
	logOther = regexp.MustCompile(`(?i)\b(placed|used|explored|discovered|destroyed|freed|rescued|escorted|captured|defeated|delivered)\b`)
)

// creatureVerb is the verb for a creature objective. The game's own objective text (the quest log's
// line for it, "" when none) decides first: "slain" is Kill, "Talk to" is Talk to, and another verb the
// game uses is kept as written (""). Without it, an NPC friendly to the player's side is talked to and
// any other is killed.
func creatureVerb(e questie.Entity, side, logText string) string {
	switch {
	case logKill.MatchString(logText):
		return "Kill"
	case logTalk.MatchString(logText):
		return "Talk to"
	case logOther.MatchString(logText):
		return ""
	case friendly(e, side):
		return "Talk to"
	}
	return "Kill"
}

// npc is the entity of an NPC id (the stop's NPC), for the "here" blocks.
func (s *questieSource) npc(id int) (questie.Entity, bool) {
	e, ok := s.qx.Npcs[id]
	return e, ok
}

// festivalSorts are Questie's negative zone-or-sort values for holiday and festival quests: Seasonal,
// Lunar Festival, Midsummer, Brewfest, Noblegarden, Love is in the Air, Winter Veil, Children's Week,
// Hallow's End, Harvest Festival, New Year.
var festivalSorts = map[int]bool{-22: true, -284: true, -366: true, -369: true, -370: true, -374: true, -376: true,
	-1001: true, -1002: true, -1003: true, -1005: true, -1006: true, -1007: true, -1008: true}

func festivalSort(zone int) bool { return festivalSorts[zone] }

// dungeonLevels is the level range the options give a dungeon, by instance id, else by name; 0, 0 when unknown.
func (s *questieSource) dungeonLevels(d *questie.Dungeon) (lo, hi int) {
	for _, l := range s.opt.Dungeons {
		if (d.Instance != 0 && l.Map == d.Instance) || strings.EqualFold(l.Name, d.Name) {
			return l.Min, l.Max
		}
	}
	return 0, 0
}

// isInstance reports whether UI map m is a dungeon or other instance.
func (s *questieSource) isInstance(m int) bool {
	return s.opt.Places.IsInstance(m) || s.travelName(m, "") != s.mapName(m)
}

// flightPlace is the subzone a flight master stands in, "" when the dataset does not place the NPC.
func (s *questieSource) flightPlace(npc int64) string {
	e, ok := s.qx.Npcs[int(npc)]
	if !ok {
		return ""
	}
	for _, sp := range e.Spawns {
		if a, ok := s.qx.Areas[sp.Area]; ok && a.Sub != "" {
			return a.Sub
		}
	}
	return ""
}

// countedInLog reports whether the logged quest has an objective with a count to reach ("0/8").
func countedInLog(lq character.Quest) bool {
	for _, o := range lq.Objectives {
		if o.Need != nil && *o.Need > 0 {
			return true
		}
	}
	return false
}

// markTrip marks a turn-in spot as a trip when the quest has nothing to do and is handed in at another
// NPC or object (questie.TripOf). The spot keeps the position the planner chose.
func markTrip(qx *questie.Index, sp *spot, qq *questie.Quest, at *questie.Where) {
	if sp == nil {
		return
	}
	if t, ok := qx.TripOf(qq.ID, at); ok {
		sp.trip = &t
	}
}

func spotLabels(spots []*spot) []string {
	var out []string
	for _, sp := range spots {
		out = append(out, sp.label)
	}
	return out
}

// subzone is a named subzone of a map with the centre of the NPC spawns the dataset puts in it.
type subzone struct {
	name, sub string
	x, y      float64
	at        int // where the name first appears in the text
}

// subzonesIn lists, in the order the text names them, the subzones of UI map m whose name (without a
// leading "the") appears in text and whose centre the dataset can give: the mean of the NPC spawns in it.
func (s *questieSource) subzonesIn(text string, m int) []subzone {
	low := strings.ToLower(text)
	var out []subzone
	seen := map[string]bool{}
	for id, a := range s.qx.Areas {
		if a.UIMap != m || a.Sub == "" {
			continue
		}
		name := strings.ToLower(strings.TrimPrefix(strings.ToLower(a.Sub), "the "))
		if len(name) < 4 || seen[name] {
			continue
		}
		i := strings.Index(low, name)
		if i < 0 {
			continue
		}
		var sx, sy float64
		n := 0
		for _, e := range s.qx.Npcs {
			for _, sp := range e.Spawns {
				if sp.Area == id {
					sx, sy, n = sx+sp.X, sy+sp.Y, n+1
				}
			}
		}
		if n == 0 {
			continue
		}
		seen[name] = true
		out = append(out, subzone{name: name, sub: a.Sub, x: round1(sx / float64(n)), y: round1(sy / float64(n)), at: i})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].at < out[j].at })
	return out
}

// pickSubzone is the subzone an unplaced objective belongs to: the one its own label names, else the
// i-th named one when the text names exactly as many as there are objectives.
func (s *questieSource) pickSubzone(label string, named []subzone, i int, byOrder bool) (subzone, bool) {
	low := strings.ToLower(label)
	for _, z := range named {
		if strings.Contains(low, z.name) {
			return z, true
		}
	}
	if byOrder && i < len(named) {
		return named[i], true
	}
	return subzone{}, false
}

// entranceOf is the dungeon's name and the map of the zone its entrance stands in, for instance map m.
func (s *questieSource) entranceOf(m int) (string, int) {
	for _, d := range s.qx.Dungeons {
		a, ok := s.qx.Areas[d.Area]
		if d.Instance != m && !(ok && a.UIMap == m) {
			continue
		}
		zone := 0
		if pa, ok := s.qx.Areas[d.Parent]; ok {
			zone = pa.UIMap
		}
		return d.Name, zone
	}
	return "", 0
}

// dungeonOf is the dungeon the quest leads to, named with the zone its entrance is in ("Razorfen Kraul (The
// Barrens)"), and the map of that zone.
func (s *questieSource) dungeonOf(questID int) (string, int) {
	d := s.qx.DungeonOf(questID)
	if d == nil || d.Name == "" {
		return "", 0
	}
	pa, ok := s.qx.Areas[d.Parent]
	if !ok || pa.Zone == "" || pa.Zone == d.Name {
		return d.Name, pa.UIMap
	}
	return d.Name + " (" + pa.Zone + ")", pa.UIMap
}
