package route

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/store"
)

// Overland directions: where two zones of a walking route meet, which way to head through each zone, and a named
// place near the crossing. The zone rectangles come from the dataset's map_bounds table. World coordinates are the
// client's: x grows to the north, y to the west. A map's percent coordinates run from its north-west corner.

const (
	// maxGap is the widest gap in yards between two rectangles that still counts as a shared border.
	maxGap = 500.0
	// landmarkRadius is how near (map percent) a subzone must lie to its crossing to be named.
	landmarkRadius = 15.0
	// sameSpot is the distance in map percent under which a zone is crossed in place, with no heading.
	sameSpot = 3.0
)

// Bound is one zone map's world rectangle.
type Bound struct {
	Map                    int
	Name                   string
	World                  int
	MinX, MinY, MaxX, MaxY float64
}

// Override is a curated crossing between two zone maps, in each map's percent coordinates. It wins over the computed one.
type Override struct {
	A  int     `json:"a"`
	B  int     `json:"b"`
	AX float64 `json:"a_x"`
	AY float64 `json:"a_y"`
	BX float64 `json:"b_x"`
	BY float64 `json:"b_y"`
}

//go:embed crossings.json
var crossingsJSON []byte

type landmark struct {
	name string
	x, y float64
}

// Geo is the zone geometry for overland directions. The nil value gives none, so every walk keeps its plain wording.
type Geo struct {
	Bounds    map[int]Bound
	Overrides []Override
	byName    map[string]int
	marks     map[int][]landmark // subzones by zone map
}

// GeoFrom reads map_bounds (nil when the dataset has none) and the curated overrides.
func GeoFrom(ds store.DataStore) *Geo {
	if ds == nil {
		return nil
	}
	rows, err := ds.Filter("map_bounds", store.Range{Column: "ui_map_id", Min: int64(0)})
	if err != nil || len(rows) == 0 {
		return nil
	}
	g := &Geo{Bounds: map[int]Bound{}}
	for _, r := range rows {
		id := rowInt(r, "ui_map_id")
		g.Bounds[id] = Bound{Map: id, Name: rowStr(r, "name"), World: rowInt(r, "world_map_id"),
			MinX: rowFloat(r, "world_min_x"), MinY: rowFloat(r, "world_min_y"), MaxX: rowFloat(r, "world_max_x"), MaxY: rowFloat(r, "world_max_y")}
	}
	g.finish()
	return g
}

func rowFloat(r store.Row, k string) float64 {
	switch v := r[k].(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int64:
		return float64(v)
	}
	return 0
}

// finish indexes the zone names and loads the curated overrides.
func (g *Geo) finish() {
	g.byName = map[string]int{}
	for id, b := range g.Bounds {
		k := strings.ToLower(b.Name)
		if old, dup := g.byName[k]; !dup || id < old {
			g.byName[k] = id
		}
	}
	if g.Overrides == nil {
		_ = json.Unmarshal(crossingsJSON, &g.Overrides)
	}
}

// withLandmarks is g with the subzones of the player's Questie data: a subzone sits at the middle of the spawns
// recorded in it. The dataset's areas table names subzones but gives no position.
func (g *Geo) withLandmarks(qx *questie.Index) *Geo {
	if g == nil || qx == nil || g.marks != nil {
		return g
	}
	c := *g
	c.marks = landmarksOf(qx)
	return &c
}

var (
	marksMu    sync.Mutex
	marksCache = map[*questie.Index]map[int][]landmark{}
)

// landmarksOf is the subzones of qx by map. A walk of every NPC spawn is slow, so the answer is kept per index:
// a watching process builds many plans from one index.
func landmarksOf(qx *questie.Index) map[int][]landmark {
	marksMu.Lock()
	defer marksMu.Unlock()
	if m, ok := marksCache[qx]; ok {
		return m
	}
	type sum struct {
		x, y float64
		n    int
	}
	acc := map[int]*sum{}
	for _, e := range qx.Npcs {
		for _, sp := range e.Spawns {
			if a, ok := qx.Areas[sp.Area]; ok && a.Sub != "" && a.UIMap != 0 && sp.X >= 0 && sp.Y >= 0 {
				s := acc[sp.Area]
				if s == nil {
					s = &sum{}
					acc[sp.Area] = s
				}
				s.x, s.y, s.n = s.x+sp.X, s.y+sp.Y, s.n+1
			}
		}
	}
	marks := map[int][]landmark{}
	ids := make([]int, 0, len(acc))
	for id := range acc {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		a, s := qx.Areas[id], acc[id]
		marks[a.UIMap] = append(marks[a.UIMap], landmark{a.Sub, s.x / float64(s.n), s.y / float64(s.n)})
	}
	if len(marksCache) > 4 {
		clear(marksCache)
	}
	marksCache[qx] = marks
	return marks
}

// near is the name of the subzone of map m nearest (x, y), "" when none lies within landmarkRadius.
func nearMark(marks map[int][]landmark, m int, x, y float64) string {
	best, bd := "", landmarkRadius
	for _, l := range marks[m] {
		if d := math.Hypot(l.x-x, l.y-y); d <= bd {
			best, bd = l.name, d
		}
	}
	return best
}

func (g *Geo) near(m int, x, y float64) string {
	return nearMark(g.marks, m, x, y)
}

// toMap turns world coordinates into b's percent coordinates.
func (b Bound) toMap(wx, wy float64) (x, y float64) {
	return (b.MaxY - wy) / (b.MaxY - b.MinY) * 100, (b.MaxX - wx) / (b.MaxX - b.MinX) * 100
}

// span is the rectangle's width (east-west) and height (north-south) in yards.
func (b Bound) span() (w, h float64) { return b.MaxY - b.MinY, b.MaxX - b.MinX }

// mid is the middle of the overlap of [a0,a1] and [b0,b1], or of the gap between them. The gap in yards is returned.
func mid(a0, a1, b0, b1 float64) (m, gap float64) {
	lo, hi := math.Max(a0, b0), math.Min(a1, b1)
	if lo <= hi {
		return (lo + hi) / 2, 0
	}
	return (lo + hi) / 2, lo - hi
}

// crossing is where zone maps a and b meet, in a's and in b's percent coordinates. ok is false without bounds for both,
// on different continents, or when the rectangles lie too far apart to share a border.
func (g *Geo) crossing(a, b int) (ax, ay, bx, by float64, ok bool) {
	if g == nil {
		return
	}
	for _, o := range g.Overrides {
		switch {
		case o.A == a && o.B == b:
			return o.AX, o.AY, o.BX, o.BY, true
		case o.A == b && o.B == a:
			return o.BX, o.BY, o.AX, o.AY, true
		}
	}
	A, okA := g.Bounds[a]
	B, okB := g.Bounds[b]
	if !okA || !okB || A.World != B.World || a == b {
		return
	}
	wx, gx := mid(A.MinX, A.MaxX, B.MinX, B.MaxX)
	wy, gy := mid(A.MinY, A.MaxY, B.MinY, B.MaxY)
	if gx > maxGap || gy > maxGap {
		return
	}
	// Across a gap the middle of the gap lies outside both rectangles: each zone's point is moved onto its own edge.
	ax, ay = A.toMap(wx, wy)
	bx, by = B.toMap(wx, wy)
	return clampPct(ax), clampPct(ay), clampPct(bx), clampPct(by), true
}

// clampPct keeps a map percent coordinate on the map, between 0 and 100.
func clampPct(v float64) float64 { return math.Min(100, math.Max(0, v)) }

var compass = [8]string{"north", "north-east", "east", "south-east", "south", "south-west", "west", "north-west"}

// heading is the compass point from (x0, y0) to (x1, y1) on zone map b, "" when they are almost the same spot.
func (b Bound) heading(x0, y0, x1, y1 float64) string {
	w, h := b.span()
	dx, dy := (x1-x0)/100*w, (y1-y0)/100*h // yards east, yards south
	if math.Hypot(x1-x0, y1-y0) < sameSpot {
		return ""
	}
	deg := math.Atan2(dx, -dy) * 180 / math.Pi
	return compass[(int(math.Round(deg/45))+8)%8]
}

func at(x, y float64) string { return fmt.Sprintf("about (%.0f, %.0f)", x, y) }

// directions words a run of walked zones, one line per zone. near is where the player stands in the first zone and
// arrive where the walk ends in the last, each nil when unknown (the first zone then starts from its middle). It
// returns nil, and the caller keeps its plain wording, unless every zone and every border of the run is known.
func (g *Geo) directions(zones []string, near, arrive *[2]float64) []string {
	if g == nil || len(zones) < 2 {
		return nil
	}
	ids := make([]int, len(zones))
	for i, z := range zones {
		id, ok := g.byName[strings.ToLower(z)]
		if !ok {
			return nil
		}
		ids[i] = id
	}
	type pair struct{ ax, ay, bx, by float64 }
	cr := make([]pair, len(zones)-1)
	for i := range cr {
		var p pair
		var ok bool
		if p.ax, p.ay, p.bx, p.by, ok = g.crossing(ids[i], ids[i+1]); !ok {
			return nil
		}
		cr[i] = p
	}
	entry := [2]float64{50, 50}
	if near != nil {
		entry = *near
	}
	var out []string
	for i, z := range zones {
		b := g.Bounds[ids[i]]
		if i == len(zones)-1 { // the last zone: to the destination when known, else in at the crossing
			if arrive == nil {
				line := "into " + z + ", entering at " + at(entry[0], entry[1])
				if l := g.near(ids[i], entry[0], entry[1]); l != "" {
					line += ", past " + l
				}
				out = append(out, line)
				break
			}
			out = append(out, dirLine(g, b, z, entry, *arrive, ""))
			break
		}
		exit := [2]float64{cr[i].ax, cr[i].ay}
		out = append(out, dirLine(g, b, z, entry, exit, g.near(ids[i], exit[0], exit[1])))
		entry = [2]float64{cr[i].bx, cr[i].by}
	}
	return out
}

func dirLine(g *Geo, b Bound, zone string, from, to [2]float64, past string) string {
	h := b.heading(from[0], from[1], to[0], to[1])
	line := "across " + zone
	if h != "" {
		line = h + " through " + zone
	}
	line += " to " + at(to[0], to[1])
	if past != "" {
		line += ", past " + past
	}
	return line
}
