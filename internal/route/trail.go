package route

import (
	"container/heap"
	"encoding/binary"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"sync"

	"github.com/WoW-Companion/advisor/internal/lua"
)

// The addon saves the 1% map cells the player has walked: WoWCompanionDB.trails[uiMapID] = { v = 1, cells =
// { [y * 100 + x] = true } }. A zone with enough of them is a walkable grid, so a walk inside it goes round
// ground the player has never crossed (mountains, cliffs, water) instead of straight over it.
const (
	trailSide     = 100 // cells along each edge of a zone map
	MinTrailCells = 300 // fewer walked cells than this and the zone keeps straight lines
	walkedCost    = 1.0 // cost of a yard over a walked cell
	unwalkedCost  = 4.0 // cost of a yard over a cell nobody has walked
)

// Trails are the walked cells of each zone map. The nil value holds none.
type Trails struct {
	cells map[int][]bool // uiMapID -> trailSide*trailSide flags, index y*trailSide+x
	count map[int]int
}

// ParseTrails reads WoWCompanionDB.trails out of a SavedVariables file's text; nil when the save has none
// (an older addon) or cannot be parsed.
func ParseTrails(text string) *Trails {
	vars, err := lua.Parse(text)
	if err != nil {
		return nil
	}
	return TrailsFrom(vars)
}

// TrailsFrom reads WoWCompanionDB.trails out of parsed variables.
func TrailsFrom(vars map[string]any) *Trails {
	db, _ := vars["WoWCompanionDB"].(lua.Table)
	raw, _ := db["trails"].(lua.Table)
	if len(raw) == 0 {
		return nil
	}
	t := &Trails{cells: map[int][]bool{}, count: map[int]int{}}
	for k, v := range raw {
		id, ok := k.(int64)
		zone, _ := v.(lua.Table)
		if !ok || zone == nil {
			continue
		}
		cells, _ := zone["cells"].(lua.Table)
		for ck, cv := range cells {
			c, ok := ck.(int64)
			if on, _ := cv.(bool); !ok || !on {
				continue
			}
			t.Add(int(id), int(c%trailSide), int(c/trailSide))
		}
	}
	if len(t.cells) == 0 {
		return nil
	}
	return t
}

// Add marks cell (x, y) of map m as walked.
func (t *Trails) Add(m, x, y int) {
	if x < 0 || y < 0 || x >= trailSide || y >= trailSide {
		return
	}
	if t.cells == nil {
		t.cells, t.count = map[int][]bool{}, map[int]int{}
	}
	g := t.cells[m]
	if g == nil {
		g = make([]bool, trailSide*trailSide)
		t.cells[m] = g
	}
	if !g[y*trailSide+x] {
		g[y*trailSide+x] = true
		t.count[m]++
	}
}

// usable reports whether map m has enough walked cells to route over.
func (t *Trails) usable(m int) bool { return t != nil && t.count[m] >= MinTrailCells }

// Stamp names map m's walked cells: two stamps are equal when the map holds the same cells ("" when none).
func (t *Trails) Stamp(m int) string {
	if t == nil || t.count[m] == 0 {
		return ""
	}
	h := fnv.New64a()
	var b [4]byte
	for i, on := range t.cells[m] {
		if on {
			binary.LittleEndian.PutUint32(b[:], uint32(i))
			h.Write(b[:])
		}
	}
	return strconv.Itoa(t.count[m]) + ":" + strconv.FormatUint(h.Sum64(), 16)
}

// walker measures walks inside one zone map over the trails and remembers each answer for one plan build.
type walker struct {
	t     *Trails
	geo   *Geo
	mu    sync.Mutex // the plan's walker is shared with the session timings, which may run beside the build
	cache map[[5]int]float64
	maps  map[int]bool // every map a walk was asked on, trails or not: what the plan read of the trails
}

func newWalker(t *Trails, g *Geo) *walker {
	if t == nil {
		return nil
	}
	return &walker{t: t, geo: g, cache: map[[5]int]float64{}, maps: map[int]bool{}}
}

func cellOf(v float64) int { return min(trailSide-1, max(0, int(v))) }

// pct is the walk from (x0, y0) to (x1, y1) on map m in map percent (a unit of yardsPerPercent yards). With no
// usable trail it is the straight line, bit for bit what the planner used before trails.
func (w *walker) pct(m int, x0, y0, x1, y1 float64) float64 {
	if w != nil {
		w.mu.Lock()
		w.maps[m] = true
		w.mu.Unlock()
	}
	if w == nil || !w.t.usable(m) {
		return dist(x0, y0, x1, y1)
	}
	ax, ay, bx, by := cellOf(x0), cellOf(y0), cellOf(x1), cellOf(y1)
	if ax == bx && ay == by {
		return dist(x0, y0, x1, y1)
	}
	if ay > by || ay == by && ax > bx { // a walk costs the same both ways: one cache entry for the pair
		ax, ay, bx, by = bx, by, ax, ay
	}
	k := [5]int{m, ax, ay, bx, by}
	w.mu.Lock()
	v, ok := w.cache[k]
	w.mu.Unlock()
	if ok {
		return v
	}
	cw, ch := yardsPerPercent, yardsPerPercent
	if b, ok := w.geo.bound(m); ok {
		if bw, bh := b.span(); bw > 0 && bh > 0 {
			cw, ch = bw/trailSide, bh/trailSide
		}
	}
	v = w.t.cheapest(m, ax, ay, bx, by, cw, ch) / yardsPerPercent
	w.mu.Lock()
	w.cache[k] = v
	w.mu.Unlock()
	return v
}

// WalkPct is the in-zone walk from (x0, y0) to (x1, y1) on map m in map percent, the same distance the plan's
// areas and leg yards use: over the walked cells when the zone has enough of them, else the straight line.
func (p Plan) WalkPct(m int, x0, y0, x1, y1 float64) float64 { return p.walk.pct(m, x0, y0, x1, y1) }

// WalkedMaps are the maps the plan has measured a walk on so far, in order: the part of the trails it read. Nil
// when it measures straight lines only.
func (p Plan) WalkedMaps() []int {
	w := p.walk
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]int, 0, len(w.maps))
	for m := range w.maps {
		out = append(out, m)
	}
	slices.Sort(out)
	return out
}

// UseTrails measures the plan's in-zone walks over trails t (nil: straight lines) and geo's zone rectangles, for
// a plan put together by hand; a plan the planner builds already carries its own.
func (p *Plan) UseTrails(t *Trails, geo *Geo) { p.walk = newWalker(t, geo) }

func (g *Geo) bound(m int) (Bound, bool) {
	if g == nil {
		return Bound{}, false
	}
	b, ok := g.Bounds[m]
	return b, ok
}

type node struct {
	i int32
	f float64
}
type queue []node

func (q queue) Len() int           { return len(q) }
func (q queue) Less(a, b int) bool { return q[a].f < q[b].f }
func (q queue) Swap(a, b int)      { q[a], q[b] = q[b], q[a] }
func (q *queue) Push(x any)        { *q = append(*q, x.(node)) }
func (q *queue) Pop() any {
	old := *q
	n := old[len(old)-1]
	*q = old[:len(old)-1]
	return n
}

// cheapest is the A* cost in yards from cell (ax, ay) to (bx, by) over 8 neighbours; a walked cell costs
// walkedCost a yard, an unwalked one unwalkedCost. cw and ch are a cell's width and height in yards.
func (t *Trails) cheapest(m, ax, ay, bx, by int, cw, ch float64) float64 {
	g := t.cells[m]
	cost := func(i int) float64 {
		if g[i] {
			return walkedCost
		}
		return unwalkedCost
	}
	h := func(x, y int) float64 { return math.Hypot(float64(x-bx)*cw, float64(y-by)*ch) * walkedCost }
	best := make([]float64, trailSide*trailSide)
	for i := range best {
		best[i] = math.Inf(1)
	}
	start, goal := ay*trailSide+ax, by*trailSide+bx
	best[start] = 0
	q := &queue{{int32(start), h(ax, ay)}}
	for q.Len() > 0 {
		n := heap.Pop(q).(node)
		i := int(n.i)
		if i == goal {
			return best[i]
		}
		x, y := i%trailSide, i/trailSide
		if n.f > best[i]+h(x, y)+1e-9 { // a stale entry
			continue
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				nx, ny := x+dx, y+dy
				if dx == 0 && dy == 0 || nx < 0 || ny < 0 || nx >= trailSide || ny >= trailSide {
					continue
				}
				j := ny*trailSide + nx
				c := best[i] + math.Hypot(float64(dx)*cw, float64(dy)*ch)*(cost(i)+cost(j))/2
				if c < best[j] {
					best[j] = c
					heap.Push(q, node{int32(j), c + h(nx, ny)})
				}
			}
		}
	}
	return math.Inf(1)
}
