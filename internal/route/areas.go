package route

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Plan by area (Plan.lua 1.8). The route's stops are grouped into a few named areas, the areas are ordered
// so the route never doubles back (the area where the run leaves the zone is last), and each area lists
// its tasks. `steps` stay as they were; each step gains `area`.
const (
	// AreaRadius is the clustering radius in map percent: about 300 yards (the same scale as PickupDetour).
	AreaRadius = 6.0
	// MaxAreas is what the merge step cuts a crowded zone down to.
	MaxAreas = 5
	// mergeAbove: more areas than this are merged (smallest first) down to MaxAreas.
	mergeAbove = 6
	// yardsPerPercent is the map-percent to yards scale; walkYardsPerMinute is a walking pace (7 yd/s).
	yardsPerPercent    = 50.0
	walkYardsPerMinute = 420.0
)

// Area is one named part of the zone with its tasks.
type Area struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Map    int     `json:"map"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Radius float64 `json:"radius"`
	Tasks  []Task  `json:"tasks"`
	Eta    int     `json:"eta"`    // minutes on foot from the previous area (from the start for the first)
	Travel string  `json:"travel"` // "Walk about 450 yards"
	Exit   bool    `json:"exit,omitempty"`
	Steps  []int   `json:"steps"` // the numbers of the steps in the area, in the order to do them
}

// Task is one thing to do in an area: "pickup", "turnin", "hunt" (concurrent kill and collect
// objectives), or "errand".
type Task struct {
	Kind     string  `json:"kind"`
	Label    string  `json:"label"`
	QuestIDs []int   `json:"quest_ids,omitempty"`
	N        int     `json:"n"` // how many steps or objectives the task covers
	X        float64 `json:"x,omitempty"`
	Y        float64 `json:"y,omitempty"`
	Radius   float64 `json:"radius,omitempty"` // a hunt's region
}

type cluster struct {
	idx    []int // indexes into Plan.Steps
	cx, cy float64
}

func (c *cluster) recompute(steps []Stop) {
	c.cx, c.cy = 0, 0
	k := 0
	for _, i := range c.idx {
		if placed(steps[i]) {
			c.cx, c.cy, k = c.cx+steps[i].X, c.cy+steps[i].Y, k+1
		}
	}
	if k > 0 {
		c.cx /= float64(k)
		c.cy /= float64(k)
	}
}

func (c *cluster) merge(o *cluster, steps []Stop) {
	c.idx = append(c.idx, o.idx...)
	c.recompute(steps)
}

func placed(s Stop) bool { return s.X >= 0 && s.Y >= 0 && !s.Unplaced && !s.ZoneOnly }

// buildAreas fills p.Areas and each step's Area. It leaves a plan with fewer than two placed stops alone.
func buildAreas(p *Plan) { buildAreasIn(p, areaRenumber) }

// areaRenumber is false only in tests of the planner's own order, which the area route replaces.
var areaRenumber = true

// buildAreasIn builds the areas; with renumber the steps are put in area route order and numbered 1..N.
// A trip zone's later stops keep their numbers (the trip's order refers to them).
func buildAreasIn(p *Plan, renumber bool) {
	p.Areas = nil
	for i := range p.Steps {
		p.Steps[i].Area = ""
	}
	// The run's own map: the one most placed stops are on.
	count := map[int]int{}
	for _, s := range p.Steps {
		if s.Kind != KindTravel && placed(s) {
			count[s.Map]++
		}
	}
	mp, best := 0, 0
	for m, n := range count {
		if n > best || n == best && m < mp {
			mp, best = m, n
		}
	}
	if best < 2 {
		return
	}
	var cl []*cluster
	for i, s := range p.Steps {
		if s.Kind != KindTravel && s.Map == mp && placed(s) {
			c := &cluster{idx: []int{i}}
			c.recompute(p.Steps)
			cl = append(cl, c)
		}
	}
	// Same subzone first (when the stops are within two radii of each other), then by radius.
	for changed := true; changed; {
		changed = false
		for a := 0; a < len(cl) && !changed; a++ {
			for b := a + 1; b < len(cl) && !changed; b++ {
				if samePlace(p, cl[a], cl[b]) && dist(cl[a].cx, cl[a].cy, cl[b].cx, cl[b].cy) <= 2*AreaRadius {
					cl[a].merge(cl[b], p.Steps)
					cl = append(cl[:b], cl[b+1:]...)
					changed = true
				}
			}
		}
	}
	nearest := func() (int, int, float64) {
		ba, bb, bd := -1, -1, math.MaxFloat64
		for a := range cl {
			for b := a + 1; b < len(cl); b++ {
				if d := dist(cl[a].cx, cl[a].cy, cl[b].cx, cl[b].cy); d < bd {
					ba, bb, bd = a, b, d
				}
			}
		}
		return ba, bb, bd
	}
	for len(cl) > 1 {
		a, b, d := nearest()
		if d > AreaRadius {
			break
		}
		cl[a].merge(cl[b], p.Steps)
		cl = append(cl[:b], cl[b+1:]...)
	}
	if len(cl) > mergeAbove {
		for len(cl) > MaxAreas {
			// Merge the smallest area into its nearest neighbour.
			s := 0
			for i := range cl {
				if len(cl[i].idx) < len(cl[s].idx) {
					s = i
				}
			}
			n, nd := -1, math.MaxFloat64
			for i := range cl {
				if d := dist(cl[s].cx, cl[s].cy, cl[i].cx, cl[i].cy); i != s && d < nd {
					n, nd = i, d
				}
			}
			cl[n].merge(cl[s], p.Steps)
			cl = append(cl[:s], cl[s+1:]...)
		}
	}
	// Stops with no position or on another map ride with the area of the step before them.
	owner := make([]int, len(p.Steps))
	for i := range owner {
		owner[i] = -1
	}
	for ci, c := range cl {
		for _, i := range c.idx {
			owner[i] = ci
		}
	}
	for i, s := range p.Steps {
		if owner[i] >= 0 || s.Kind == KindTravel {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			if owner[j] >= 0 {
				owner[i] = owner[j]
				break
			}
		}
		if owner[i] < 0 {
			owner[i] = 0
		}
		cl[owner[i]].idx = append(cl[owner[i]].idx, i)
	}
	for _, c := range cl {
		sort.Ints(c.idx)
	}

	order := orderAreas(p, cl, mp)
	cl = reorder(cl, order)
	for ci, c := range cl {
		for _, i := range c.idx {
			owner[i] = ci
		}
	}
	// A dependency that the order cannot satisfy moves the dependent step to the later area.
	byN := map[int]int{}
	for i, s := range p.Steps {
		byN[s.N] = i
	}
	for moved := true; moved; {
		moved = false
		for i, s := range p.Steps {
			if owner[i] < 0 {
				continue
			}
			for _, n := range s.Needs {
				if j, ok := byN[n]; ok && owner[j] > owner[i] {
					owner[i], moved = owner[j], true
				}
			}
		}
	}
	for ci := range cl {
		cl[ci].idx = nil
	}
	for i := range p.Steps {
		if owner[i] >= 0 {
			cl[owner[i]].idx = append(cl[owner[i]].idx, i)
		}
	}
	var exitC *cluster
	if e := exitArea(p, cl, mp); e >= 0 {
		exitC = cl[e]
	}
	cl = slicesDeleteEmpty(cl)
	exitIdx := -1
	for ci, c := range cl {
		c.recompute(p.Steps)
		if c == exitC {
			exitIdx = ci
		}
	}

	var seqs [][]int
	px, py := startPoint(p, mp, cl)
	names := nameAreas(p, cl, mp)
	for ci, c := range cl {
		id := string(rune('A' + ci))
		seq := orderWithin(p, c, mp, px, py)
		a := Area{ID: id, Name: names[ci], Map: mp, X: round1(c.cx), Y: round1(c.cy), Exit: ci == exitIdx}
		for _, i := range seq {
			a.Steps = append(a.Steps, p.Steps[i].N)
			p.Steps[i].Area = id
			if d := dist(p.Steps[i].X, p.Steps[i].Y, c.cx, c.cy); placed(p.Steps[i]) {
				a.Radius = math.Max(a.Radius, d)
			}
		}
		a.Radius = round1(math.Max(a.Radius, 1))
		yards := p.walk.pct(mp, px, py, c.cx, c.cy) * yardsPerPercent
		a.Travel = fmt.Sprintf("Walk about %d yards", int(math.Round(yards/10)*10))
		a.Eta = int(math.Ceil(yards / walkYardsPerMinute))
		a.Tasks = tasksOf(p, a, seq)
		seqs = append(seqs, seq)
		if len(seq) > 0 {
			last := p.Steps[seq[len(seq)-1]]
			if placed(last) {
				px, py = last.X, last.Y
			}
		}
		p.Areas = append(p.Areas, a)
	}
	// Attached errands ("while you're here") join the area of the step they ride on.
	for _, e := range p.Errands {
		if e.Attach == 0 {
			continue
		}
		if i, ok := byN[e.Attach]; ok {
			for ai := range p.Areas {
				if p.Areas[ai].ID == p.Steps[i].Area {
					p.Areas[ai].Tasks = append(p.Areas[ai].Tasks, Task{Kind: "errand", Label: strings.ToUpper(e.Label[:1]) + e.Label[1:], N: 1, X: e.X, Y: e.Y})
				}
			}
		}
	}
	if renumber {
		renumberByArea(p, seqs)
	}
}

var aroundStep = regexp.MustCompile(`around step (\d+)`)

// renumberByArea puts the steps in area route order: each area's steps in their in-area order, area after
// area. A step outside every area (travel) stays right after the area step that preceded it, or first when
// none did. Steps are numbered 1..N and every reference to a step number is remapped.
func renumberByArea(p *Plan, seqs [][]int) {
	after := map[int][]int{} // old index of an area step -> the floating steps that followed it
	var lead []int
	last := -1
	for i, s := range p.Steps {
		switch {
		case s.Area != "":
			last = i
		case last < 0:
			lead = append(lead, i)
		default:
			after[last] = append(after[last], i)
		}
	}
	order := append([]int(nil), lead...)
	for _, seq := range seqs {
		for _, i := range seq {
			order = append(order, i)
			order = append(order, after[i]...)
		}
	}
	if len(order) != len(p.Steps) {
		return // a step left out of every area: leave the numbers alone
	}
	newN := map[int]int{}
	for k, i := range order {
		newN[p.Steps[i].N] = k + 1
	}
	to := func(n int) int {
		if m, ok := newN[n]; ok && n > 0 {
			return m
		}
		return n
	}
	remap := func(ns []int, sorted bool) {
		for k, n := range ns {
			ns[k] = to(n)
		}
		if sorted {
			sort.Ints(ns)
		}
	}
	steps := make([]Stop, len(order))
	for k, i := range order {
		steps[k] = p.Steps[i]
	}
	for k := range steps {
		s := &steps[k]
		s.N = k + 1
		remap(s.Needs, true)
		s.After = to(s.After)
	}
	p.Steps = steps
	for ai := range p.Areas {
		remap(p.Areas[ai].Steps, false)
	}
	for gi := range p.Guides {
		remap(p.Guides[gi].Steps, true)
	}
	for hi := range p.Here {
		remap(p.Here[hi].Steps, true)
	}
	for ei := range p.Errands {
		e := &p.Errands[ei]
		e.N, e.Attach = to(e.N), to(e.Attach)
		e.Why = aroundStep.ReplaceAllStringFunc(e.Why, func(t string) string {
			n, _ := strconv.Atoi(strings.TrimPrefix(t, "around step "))
			return fmt.Sprintf("around step %d", to(n))
		})
	}
	sort.SliceStable(p.Errands, func(i, j int) bool { return p.Errands[i].N < p.Errands[j].N })
}

func slicesDeleteEmpty(cl []*cluster) []*cluster {
	var out []*cluster
	for _, c := range cl {
		if len(c.idx) > 0 {
			out = append(out, c)
		}
	}
	return out
}

func reorder(cl []*cluster, order []int) []*cluster {
	out := make([]*cluster, 0, len(cl))
	for _, i := range order {
		out = append(out, cl[i])
	}
	return out
}

func samePlace(p *Plan, a, b *cluster) bool {
	for _, i := range a.idx {
		for _, j := range b.idx {
			pa, pb := p.Steps[i].Place, p.Steps[j].Place
			if pa != "" && pa == pb && pa != p.Zone {
				return true
			}
		}
	}
	return false
}

// startPoint is where the route starts on the run's map: the player's position, else the first placed stop.
func startPoint(p *Plan, mp int, cl []*cluster) (float64, float64) {
	if p.Start != nil && p.Start.Map == mp && p.Start.X >= 0 && p.Start.Y >= 0 {
		return p.Start.X, p.Start.Y
	}
	for _, s := range p.Steps {
		if s.Map == mp && placed(s) {
			return s.X, s.Y
		}
	}
	return cl[0].cx, cl[0].cy
}

// exitArea is the index of the area nearest the plan's exit, -1 when the plan has none on this map.
func exitArea(p *Plan, cl []*cluster, mp int) int {
	if p.Exit == nil || p.Exit.Map != mp || p.Exit.X < 0 {
		return -1
	}
	return nearestArea(cl, p.Exit.X, p.Exit.Y)
}

func nearestArea(cl []*cluster, x, y float64) int {
	best, bd := -1, math.MaxFloat64
	for i, c := range cl {
		if d := dist(x, y, c.cx, c.cy); d < bd {
			best, bd = i, d
		}
	}
	return best
}

// orderAreas returns the order of the areas (indexes into cl): the exit area last, the fewest broken
// dependencies, then the shortest path from the start. At most 6 areas are listed, so every order is tried.
func orderAreas(p *Plan, cl []*cluster, mp int) []int {
	n := len(cl)
	px, py := startPoint(p, mp, cl)
	exit := exitArea(p, cl, mp)
	byN := map[int]int{}
	for i, s := range p.Steps {
		byN[s.N] = i
	}
	owner := map[int]int{}
	for ci, c := range cl {
		for _, i := range c.idx {
			owner[i] = ci
		}
	}
	violations := func(pos []int) int {
		v := 0
		for i, s := range p.Steps {
			oi, ok := owner[i]
			if !ok {
				continue
			}
			for _, nn := range s.Needs {
				if j, ok := byN[nn]; ok {
					if oj, ok := owner[j]; ok && pos[oj] > pos[oi] {
						v++
					}
				}
			}
		}
		return v
	}
	var bestOrder []int
	bestV, bestL := math.MaxInt, math.MaxFloat64
	perm := make([]int, 0, n)
	used := make([]bool, n)
	var rec func()
	rec = func() {
		if len(perm) == n {
			if exit >= 0 && perm[n-1] != exit {
				return
			}
			pos := make([]int, n)
			for k, ci := range perm {
				pos[ci] = k
			}
			v := violations(pos)
			l, x, y := 0.0, px, py
			for _, ci := range perm {
				l += p.walk.pct(mp, x, y, cl[ci].cx, cl[ci].cy)
				x, y = cl[ci].cx, cl[ci].cy
			}
			if v < bestV || v == bestV && l < bestL-1e-9 {
				bestV, bestL = v, l
				bestOrder = append(bestOrder[:0], perm...)
			}
			return
		}
		for i := 0; i < n; i++ {
			if !used[i] {
				used[i] = true
				perm = append(perm, i)
				rec()
				perm = perm[:len(perm)-1]
				used[i] = false
			}
		}
	}
	rec()
	return bestOrder
}

// orderWithin orders an area's steps nearest-first from (x, y), a step only after what it needs in the area.
func orderWithin(p *Plan, c *cluster, mp int, x, y float64) []int {
	inArea := map[int]bool{}
	for _, i := range c.idx {
		inArea[p.Steps[i].N] = true
	}
	done := map[int]bool{}
	left := append([]int(nil), c.idx...)
	var out []int
	for len(left) > 0 {
		pick, bd := -1, math.MaxFloat64
		for k, i := range left {
			ready := true
			for _, n := range p.Steps[i].Needs {
				if inArea[n] && !done[n] {
					ready = false
				}
			}
			if !ready {
				continue
			}
			d := 0.0
			if placed(p.Steps[i]) {
				d = p.walk.pct(mp, x, y, p.Steps[i].X, p.Steps[i].Y)
			}
			if d < bd {
				pick, bd = k, d
			}
		}
		if pick < 0 {
			pick = 0 // a cycle: never happens for a built plan, but never loop
		}
		i := left[pick]
		left = append(left[:pick], left[pick+1:]...)
		done[p.Steps[i].N] = true
		out = append(out, i)
		if placed(p.Steps[i]) {
			x, y = p.Steps[i].X, p.Steps[i].Y
		}
	}
	return out
}

// npcOf is the NPC a pickup or turn-in label names: "Pick up X from Elder Test", "Turn in X to Elder Test".
func npcOf(label string) string {
	for _, sep := range []string{" from ", " to "} {
		if k := strings.LastIndex(label, sep); k >= 0 {
			return strings.TrimSpace(label[k+len(sep):])
		}
	}
	return ""
}

// subzoneOf is the subzone of the area's placed stop nearest its centre ("" when no stop is in a subzone:
// its Place is empty or only the zone).
func subzoneOf(p *Plan, c *cluster) string {
	best, bd := "", math.MaxFloat64
	for _, i := range c.idx {
		s := p.Steps[i]
		if s.Place == "" || s.Place == p.Zone || !placed(s) {
			continue
		}
		if d := dist(s.X, s.Y, c.cx, c.cy); d < bd || d == bd && s.Place < best {
			best, bd = s.Place, d
		}
	}
	return best
}

// nameAreas names each area after the subzone whose QuestieDB-positioned centre is nearest its centre (within
// landmarkRadius), else the subzone of its nearest stop. Areas in one subzone
// are told apart by "(north)" and "(south)" (the northmost and southmost; "(centre)" between them). An
// area with no subzone is named after an NPC of its pick-ups and turn-ins, else "<zone> north".
func nameAreas(p *Plan, cl []*cluster, mp int) []string {
	names := make([]string, len(cl))
	groups := map[string][]int{}
	var subs []string
	for ci, c := range cl {
		sub := nearMark(p.marks, mp, c.cx, c.cy)
		if sub == "" {
			sub = subzoneOf(p, c)
		}
		if sub != "" {
			if groups[sub] == nil {
				subs = append(subs, sub)
			}
			groups[sub] = append(groups[sub], ci)
		}
	}
	used := map[string]bool{}
	for _, sub := range subs {
		g := groups[sub]
		if len(g) == 1 {
			names[g[0]] = sub
			used[sub] = true
			continue
		}
		sort.SliceStable(g, func(a, b int) bool { return cl[g[a]].cy < cl[g[b]].cy })
		for k, ci := range g {
			dir := "centre"
			switch k {
			case 0:
				dir = "north"
			case len(g) - 1:
				dir = "south"
			}
			names[ci] = sub + " (" + dir + ")"
			for n := 2; used[names[ci]]; n++ {
				names[ci] = fmt.Sprintf("%s (%s %d)", sub, dir, n)
			}
			used[names[ci]] = true
		}
	}
	// The zone's own centre, for "north/south" fallbacks.
	var mx, my float64
	for _, c := range cl {
		mx += c.cx
		my += c.cy
	}
	mx /= float64(len(cl))
	my /= float64(len(cl))
	for ci, c := range cl {
		if names[ci] != "" {
			continue
		}
		npcs := map[string]int{}
		for _, i := range c.idx {
			s := p.Steps[i]
			if s.Kind == KindPickup || s.Kind == KindTurnIn {
				if n := npcOf(s.Label); n != "" {
					npcs[n]++
				}
			}
		}
		name := topKey(npcs)
		if name == "" || used[name] {
			name = compassName(p.Zone, c.cx-mx, c.cy-my, used)
		}
		used[name] = true
		names[ci] = name
	}
	return names
}

func topKey(m map[string]int) string {
	best, bn := "", 0
	for k, n := range m {
		if n > bn || n == bn && k < best {
			best, bn = k, n
		}
	}
	return best
}

func compassName(zone string, dx, dy float64, used map[string]bool) string {
	dir := "centre"
	switch {
	case math.Abs(dx) < 1 && math.Abs(dy) < 1:
	case math.Abs(dy) >= math.Abs(dx) && dy < 0:
		dir = "north"
	case math.Abs(dy) >= math.Abs(dx):
		dir = "south"
	case dx < 0:
		dir = "west"
	default:
		dir = "east"
	}
	if zone == "" {
		zone = "Zone"
	}
	name := zone + " " + dir
	for k := 2; used[name]; k++ {
		name = fmt.Sprintf("%s %s %d", zone, dir, k)
	}
	return name
}

// tasksOf turns an area's ordered steps into tasks: consecutive pickups (or turn-ins) at one spot merge,
// consecutive objectives are one hunt, an errand step is an errand.
func tasksOf(p *Plan, a Area, seq []int) []Task {
	var tasks []Task
	var group []Stop
	flush := func() {
		if len(group) == 0 {
			return
		}
		tasks = append(tasks, taskOf(group))
		group = nil
	}
	for _, i := range seq {
		s := p.Steps[i]
		if len(group) > 0 && !joins(group[len(group)-1], s) {
			flush()
		}
		group = append(group, s)
	}
	flush()
	return tasks
}

func joins(a, b Stop) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case KindObjective:
		return true
	case KindPickup, KindTurnIn:
		return a.Map == b.Map && dist(a.X, a.Y, b.X, b.Y) < 0.5 && npcOf(a.Label) == npcOf(b.Label)
	}
	return false
}

func taskOf(g []Stop) Task {
	t := Task{Kind: g[0].Kind, N: len(g)}
	var quests, labels []string
	seen := map[int]bool{}
	for _, s := range g {
		ids := s.QuestIDs
		if len(ids) == 0 && s.QuestID != 0 {
			ids = []int{s.QuestID}
		}
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				t.QuestIDs = append(t.QuestIDs, id)
			}
		}
		if s.Quest != "" {
			quests = append(quests, strings.Split(s.Quest, ", ")...)
		}
		labels = append(labels, s.Label)
	}
	switch t.Kind {
	case KindTurnIn, KindPickup:
		verb := "Turn in "
		if t.Kind == KindPickup {
			verb = "Pick up "
		}
		if len(quests) == 0 {
			t.Label = strings.Join(labels, "; ")
		} else {
			t.Label = verb + strings.Join(dedupe(quests), ", ")
			if n := npcOf(g[0].Label); n != "" {
				t.Label += " (" + n + ")"
			}
		}
	case KindObjective:
		t.Kind = "hunt"
		t.Label = "Hunt: " + strings.Join(dedupe(labels), "; ")
		var cx, cy float64
		k := 0
		for _, s := range g {
			if placed(s) {
				cx, cy, k = cx+s.X, cy+s.Y, k+1
			}
		}
		if k > 0 {
			cx, cy = cx/float64(k), cy/float64(k)
			t.X, t.Y = round1(cx), round1(cy)
			for _, s := range g {
				if placed(s) {
					t.Radius = math.Max(t.Radius, dist(s.X, s.Y, cx, cy))
				}
			}
			t.Radius = round1(math.Max(t.Radius, 1))
		}
	case KindErrand:
		t.Kind = "errand"
		t.Label = strings.Join(labels, "; ")
	default:
		t.Label = strings.Join(labels, "; ")
	}
	return t
}

func dedupe(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// NextArea is the "what next" line: the first area with work left. "" when the plan has no areas.
func NextArea(p Plan) string {
	if len(p.Areas) == 0 {
		return ""
	}
	a := p.Areas[0]
	return fmt.Sprintf("Next: %s, %s", a.Name, taskCount(len(a.Tasks)))
}

func taskCount(n int) string {
	if n == 1 {
		return "1 task"
	}
	return fmt.Sprintf("%d tasks", n)
}

// renderAreas lists the areas in route order, for the prompt's facts.
func renderAreas(p Plan) string {
	if len(p.Areas) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(NextArea(p) + "\nAreas in route order:\n")
	for _, a := range p.Areas {
		exit := ""
		if a.Exit {
			exit = " [leave the zone from here, last]"
		}
		fmt.Fprintf(&b, "%s. %s (%s)%s\n", a.ID, a.Name, taskCount(len(a.Tasks)), exit)
		for _, t := range a.Tasks {
			fmt.Fprintf(&b, "   - %s\n", t.Label)
		}
	}
	return b.String()
}

// buildZoneAreas groups each trip zone's later stops into areas the way buildAreas does for the run
// here (Plan.lua 1.9): a player who arrives without a /reload then has the area view. A zone's
// ZonePlan.Areas lists them in route order; each later stop in an area carries its `area`.
func buildZoneAreas(p *Plan) {
	for i := range p.Later {
		p.Later[i].Area = ""
	}
	for zi := range p.Zones {
		z := &p.Zones[zi]
		z.Areas = nil
		sub := &Plan{Zone: z.Zone, walk: p.walk, marks: p.marks}
		if z.Arrival.Known {
			sub.Start = &Point{Map: z.Map, X: z.Arrival.X, Y: z.Arrival.Y}
		}
		at := map[int]int{} // sub step index -> index in p.Later
		for _, n := range z.Order {
			if n >= 1 && n <= len(p.Later) && p.Later[n-1].Map == z.Map {
				at[len(sub.Steps)] = n - 1
				sub.Steps = append(sub.Steps, p.Later[n-1])
			}
		}
		linkSteps(sub.Steps)
		buildAreasIn(sub, false)
		z.Areas = sub.Areas
		for si, li := range at {
			p.Later[li].Area = sub.Steps[si].Area
		}
	}
}
