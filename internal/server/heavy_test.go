package server

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/unlock"
)

// world is a synthetic QuestieDB index and the account that quests in it: zones of hubs, quest givers,
// creature camps with many spawns, objects, drops and subzones, characters standing in their own zones with
// quests of that zone and the next in the log, and walked trails over every zone. At full size (heavyWorld) it
// is shaped like a played account on a full Questie install, so the plan phase does real work; the light
// capture has no Questie index, and its plans return at once.
type world struct {
	zones, quests, givers, creatures, objects, subs int // per zone, but zones
	logged                                          int // quests in each character's log
	roads, steps                                    int // trails: roads walked across each zone map, cells a road
}

var (
	heavyWorld = world{zones: 24, quests: 160, givers: 36, creatures: 120, objects: 40, subs: 8, logged: 36, roads: 14, steps: 160}
	smallWorld = world{zones: 8, quests: 12, givers: 6, creatures: 8, objects: 3, subs: 2, logged: 4, roads: 2, steps: 30}
)

func (world) area(z int) int     { return 100 + z }
func (world) uiMap(z int) int    { return 1400 + z }
func (world) level(z int) int    { return 5 + 2*z }
func (world) giver(z, g int) int { return 10000 + z*1000 + g }
func (world) mob(z, k int) int   { return 10000 + z*1000 + 100 + k }
func (world) obj(z, k int) int   { return 50000 + z*100 + k }
func (world) item(z, k int) int  { return 70000 + z*100 + k }
func (world) quest(z, q int) int { return 100000 + z*1000 + q }

// home is the zone character c quests in: three zones apart, so each has its own maps.
func (w world) home(c int) int { return (3 * c) % (w.zones - 1) }

var indexes sync.Map // world -> *questie.Index

// index builds w's index once; a rebuild only reads it.
func (w world) index() *questie.Index {
	if ix, ok := indexes.Load(w); ok {
		return ix.(*questie.Index)
	}
	r := rand.New(rand.NewSource(529))
	ix := &questie.Index{DB: "synthetic", Quests: map[int]*questie.Quest{}, Npcs: map[int]questie.Entity{},
		Objects: map[int]questie.Entity{}, Items: map[int]questie.Item{}, Areas: map[int]questie.Area{}}
	items := max(1, w.creatures/2)
	for z := 0; z < w.zones; z++ {
		zone := fmt.Sprintf("Zone%d", z)
		ix.Areas[w.area(z)] = questie.Area{UIMap: w.uiMap(z), Zone: zone}
		subs := make([]int, w.subs)
		for s := range subs {
			subs[s] = 1000 + z*10 + s
			ix.Areas[subs[s]] = questie.Area{UIMap: w.uiMap(z), Zone: zone, Sub: fmt.Sprintf("Sub %d-%d", z, s)}
		}
		hubs := [3][2]float64{{30 + r.Float64()*10, 30 + r.Float64()*10}, {60 + r.Float64()*10, 40 + r.Float64()*10}, {45 + r.Float64()*10, 70 + r.Float64()*10}}
		for g := 0; g < w.givers; g++ {
			h := hubs[g%3]
			ix.Npcs[w.giver(z, g)] = questie.Entity{Name: fmt.Sprintf("Giver %d-%d", z, g), Level: w.level(z) + 5, Faction: "AH",
				Flags: questie.FlagQuestGiver, Spawns: []questie.Spawn{{Area: subs[g%w.subs], X: h[0] + r.Float64()*3, Y: h[1] + r.Float64()*3}}}
		}
		for k := 0; k < w.creatures; k++ {
			cx, cy := 5+r.Float64()*90, 5+r.Float64()*90
			sp := make([]questie.Spawn, 30+r.Intn(120))
			for i := range sp {
				sp[i] = questie.Spawn{Area: subs[k%w.subs], X: min(99, max(1, cx+r.NormFloat64()*6)), Y: min(99, max(1, cy+r.NormFloat64()*6))}
			}
			ix.Npcs[w.mob(z, k)] = questie.Entity{Name: fmt.Sprintf("Beast %d-%d", z, k), Level: w.level(z) + k%5, Spawns: sp}
		}
		for k := 0; k < w.objects; k++ {
			sp := make([]questie.Spawn, 20+r.Intn(180))
			for i := range sp {
				sp[i] = questie.Spawn{Area: w.area(z), X: 1 + r.Float64()*98, Y: 1 + r.Float64()*98}
			}
			ix.Objects[w.obj(z, k)] = questie.Entity{Name: fmt.Sprintf("Crate %d-%d", z, k), Spawns: sp}
		}
		for k := 0; k < items; k++ {
			ix.Items[w.item(z, k)] = questie.Item{Name: fmt.Sprintf("Token %d-%d", z, k), Npcs: []int{w.mob(z, k), w.mob(z, (k+37)%w.creatures)},
				Objects: []int{w.obj(z, k%w.objects)}}
		}
		for q := 0; q < w.quests; q++ {
			lvl := w.level(z) + q%6
			qq := &questie.Quest{ID: w.quest(z, q), Name: fmt.Sprintf("Quest %d-%d", z, q), Level: lvl, MinLevel: max(1, lvl-4), Zone: w.area(z),
				Starters: []questie.Ref{{ID: w.giver(z, q%w.givers)}}, Finishers: []questie.Ref{{ID: w.giver(z, (q+q/7)%w.givers)}}}
			switch q % 3 {
			case 0:
				qq.Creatures = []questie.Ref{{ID: w.mob(z, q%w.creatures)}}
			case 1:
				qq.Items = []int{w.item(z, q%items)}
			default:
				qq.Creatures = []questie.Ref{{ID: w.mob(z, (q*7)%w.creatures)}, {Object: true, ID: w.obj(z, q%w.objects)}}
			}
			if q%5 == 4 {
				qq.PreSingle = []int{w.quest(z, q-1)}
			}
			ix.Quests[qq.ID] = qq
		}
	}
	ix2, _ := indexes.LoadOrStore(w, ix)
	return ix2.(*questie.Index)
}

// save is what one save of the account holds: at[c] is character c's capture time (absent: the default),
// level[c] a level other than its zone's, walked the seed of the trails (another seed walks other cells).
type save struct {
	at      map[int]int
	level   map[int]int
	walked  int64
	retrail []int  // zones whose trails gain a road
	events  string // the addon's observed events, as Lua list entries
}

// capture is a ForeverScribe.lua of chars characters, character 0 captured last, and a WoWCompanion.lua with
// trails over every zone map.
func (w world) capture(chars int, s save) (scribe, addon string) {
	var b strings.Builder
	b.WriteString("ForeverScribeDB = {\n[\"schema\"] = 1,\n[\"addonVersion\"] = \"0.10.1\",\n[\"chars\"] = {\n")
	for c := 0; c < chars; c++ {
		z := w.home(c)
		at, lvl := 1700000100-c, w.level(z)+2
		if v, ok := s.at[c]; ok {
			at = v
		}
		if v, ok := s.level[c]; ok {
			lvl = v
		}
		fmt.Fprintf(&b, "[\"Testrealm:Char%d\"] = { [\"snapshot\"] = {\n[\"identity\"] = { [\"name\"] = \"Char%d\", [\"realm\"] = \"Testrealm\", [\"class\"] = \"WARRIOR\", [\"race\"] = \"Human\", [\"faction\"] = \"Alliance\" },\n", c, c)
		fmt.Fprintf(&b, "[\"level\"] = %d, [\"capturedAt\"] = %d,\n[\"location\"] = { [\"zone\"] = \"Zone%d\", [\"mapID\"] = %d, [\"x\"] = %d.5, [\"y\"] = 45.5 },\n[\"quests\"] = {\n", lvl, at, z, w.uiMap(z), 40+c)
		for q := 0; q < w.logged; q++ {
			zz, qq := z+q%2, (3*q)%w.quests
			fmt.Fprintf(&b, "{ [\"questID\"] = %d, [\"title\"] = \"Quest %d-%d\", [\"level\"] = %d, [\"zone\"] = \"Zone%d\", [\"obj\"] = { { [\"text\"] = \"Beast %d-%d slain: 2/8\", [\"have\"] = 2, [\"need\"] = 8, [\"done\"] = false, [\"type\"] = \"monster\" } } },\n",
				w.quest(zz, qq), zz, qq, w.level(zz), zz, zz, qq%w.creatures)
		}
		b.WriteString("},\n} },\n")
	}
	b.WriteString("},\n}\n")
	return b.String(), w.trails(s)
}

// trails is a WoWCompanion.lua with s's events and trails: roads walked at random across every zone map.
func (w world) trails(s save) string {
	var a strings.Builder
	fmt.Fprintf(&a, "WoWCompanionDB = {\n[\"observed\"] = { [\"events\"] = {\n%s} },\n[\"trails\"] = {\n", s.events)
	for z := 0; z < w.zones; z++ {
		r := rand.New(rand.NewSource(s.walked*1000 + int64(z))) // each map its own roads: one map's change moves no other
		fmt.Fprintf(&a, "[%d] = { [\"v\"] = 1, [\"cells\"] = {", w.uiMap(z))
		seen := map[int]bool{}
		roads := w.roads
		if slices.Contains(s.retrail, z) {
			roads++
		}
		for road := 0; road < roads; road++ {
			x, y := r.Intn(100), r.Intn(100)
			for s := 0; s < w.steps; s++ {
				x, y = min(99, max(0, x+r.Intn(3)-1)), min(99, max(0, y+r.Intn(3)-1))
				if c := y*100 + x; !seen[c] {
					seen[c] = true
					fmt.Fprintf(&a, " [%d] = true,", c)
				}
			}
		}
		a.WriteString(" } },\n")
	}
	a.WriteString("},\n}\n")
	return a.String()
}

// game is a fresh game folder holding w's capture of chars characters; the rebuild reads w's index, and
// nothing is kept from an earlier rebuild.
func (w world) game(t testing.TB, chars int) Config {
	t.Helper()
	cfg := syntheticGame(t, 1, 1)
	w.write(t, cfg, chars, save{})
	ix := w.index()
	old := questieFor
	questieFor = func(string) *questie.Index { return ix }
	t.Cleanup(func() { questieFor = old; keepResults(nil, nil) })
	t.Setenv(unlock.Env, filepath.Join(t.TempDir(), "observed-unlocks.json"))
	keepResults(nil, nil)
	return cfg
}

// write saves the account as s says.
func (w world) write(t testing.TB, cfg Config, chars int, s save) {
	t.Helper()
	scribe, addon := w.capture(chars, s)
	if err := os.WriteFile(cfg.SavedVariables, []byte(scribe), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unlock.AddonSV(cfg.SavedVariables), []byte(addon), 0o644); err != nil {
		t.Fatal(err)
	}
}

// BenchmarkWriteDigestHeavy times rebuilds of the heavy fixture (3 characters, 36 logged quests each, a
// full-size synthetic Questie index, trails over every zone) per phase: the first rebuild (nothing kept), then
// a save of the first character alone (the others' plans kept). Run it with:
//
//	go test ./internal/server -run '^$' -bench Heavy -benchtime 1x -v
func BenchmarkWriteDigestHeavy(b *testing.B) {
	cfg := heavyWorld.game(b, 3)
	for i := 0; i < b.N; i++ {
		keepResults(nil, nil)
		heavyWorld.write(b, cfg, 3, save{})
		out, err := WriteDigest(cfg, "")
		if err != nil {
			b.Fatal(err)
		}
		b.Logf("cold: total %v; %s", out.Took.Round(1e6), FormatPhases(out))
		heavyWorld.write(b, cfg, 3, save{at: map[int]int{0: 1700000200 + i}, level: map[int]int{0: heavyWorld.level(heavyWorld.home(0)) + 3}})
		out, err = WriteDigest(cfg, "")
		if err != nil {
			b.Fatal(err)
		}
		b.Logf("one character saved: total %v; %s", out.Took.Round(1e6), FormatPhases(out))
	}
}
