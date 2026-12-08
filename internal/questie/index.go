package questie

import (
	"bufio"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const indexSchema = 17 // bump when the cached index's shape changes

// Spawn is a place, as percent of the area's map.
type Spawn struct {
	Area int
	X, Y float64
}

type Entity struct {
	Name    string
	Sub     string // the NPC's subname, such as a title
	Level   int
	Rank    int    // 0 normal, 1 elite, 2 rare elite, 3 boss, 4 rare
	Faction string // friendlyToFaction: "A", "H", "AH"; empty when Questie names none
	Flags   int    // npcFlags as canonical bits (the Flag constants)
	Spawns  []Spawn
}

type Ref struct {
	Object bool
	ID     int
}

// Quest is the part of a quest row the advisor uses.
type Quest struct {
	ID         int
	Name       string
	Level      int
	Zone       int // the area or zone the quest belongs to (field 17), 0 when it has none
	MinLevel   int
	MaxLevel   int // 0: none
	Races      uint64
	Classes    uint64
	PreSingle  []int
	PreGroup   []int
	Exclusive  []int
	Next       int // quest that makes this one moot once started or completed
	Parent     int
	Until      int // quest whose completion ends availability
	Disabled   int // quest that disables this one while it is in the log
	Starters   []Ref
	Finishers  []Ref
	Creatures  []Ref // objectives that are kills or talks
	Items      []int // item objectives (item ids)
	SrcItems   []int // items the quest needs besides its objectives: the item it starts with (sourceItemId) and requiredSourceItems
	StartItems []int // items that start the quest when used (startedBy's third list): the quest has no NPC or object to pick it up from
	Credits    []Credit
	Triggers   []Trigger // area objectives ("reach this place"): text and the places Questie marks
	Objective  string    // the objective text shown in the quest log (field 8)
	Event      string    // the holiday event's key (Events) when this is a holiday quest, else ""
	Restricted bool      // a requirement this reader cannot check (skill, reputation, spell, event)
	Elite      bool      // the install's own quest tag or type says elite, group, dungeon or raid (false when the install has no such field)
}

// Trigger is an area objective: Questie marks Spawns on the map for it, and no NPC or object stands there.
type Trigger struct {
	Text   string
	Spawns []Spawn
	End    bool // read from triggerEnd: the quest's exploration objective, whose own text may differ from the log's
}

// Credit is a kill-credit objective: killing any of NPCs counts.
type Credit struct {
	Name string
	NPCs []int
}

// Item is the part of an item row the planner uses: where it comes from.
type Item struct {
	Name    string
	Npcs    []int // NPCs that drop it
	Objects []int // objects that contain it
}

type Area struct {
	UIMap int
	Sub   string // the subzone's own name; empty for a zone
	Zone  string
}

type Index struct {
	Schema int
	DB     string
	Layout string // which field numbering was read: "meta", "classic" or "mixed"
	// FlagLayout says where the npcFlags bit names came from ("enum ..." or a "fallback ..." with the reason); Npcs' Flags are canonical bits.
	FlagLayout string
	Quests     map[int]*Quest
	Npcs       map[int]Entity
	Objects    map[int]Entity
	Items      map[int]Item
	Areas      map[int]Area
	// Dungeons are the dungeons from Zones/dungeons.lua with their creatures and quests;
	// DungeonReason says why there are none. Drops maps a dungeon creature to the items it drops.
	// Nodes are the objects that yield items (herbs, ore, fish, chests), with spawns; NodesReason
	// says why there are none.
	Nodes         map[int]Node
	NodesReason   string
	Dungeons      []Dungeon
	DungeonReason string
	Drops         map[int][]int
}

func num(v any) int {
	switch x := v.(type) {
	case int64:
		return int(x)
	case float64:
		return int(x)
	}
	return 0
}

func mask(v any) uint64 {
	n, _ := v.(int64)
	return uint64(n) & 0xFFFFFFFF // the high bits mark a faction, not a race
}

func ints(v any) []int {
	a, _ := v.([]any)
	var out []int
	for _, e := range a {
		if n := num(e); n != 0 {
			out = append(out, n)
		}
	}
	return out
}

// slot returns element i (1-based) of a positional list that may be stored as an array or as a map
// of the filled positions.
func slot(v any, i int) any {
	switch x := v.(type) {
	case []any:
		if i-1 < len(x) {
			return x[i-1]
		}
	case map[any]any:
		return x[int64(i)]
	}
	return nil
}

func refs(list any, object bool) []Ref {
	var out []Ref
	for _, id := range ints(list) {
		out = append(out, Ref{object, id})
	}
	return out
}

func text(v any) string { s, _ := v.(string); return s }

func spawns(v any) []Spawn {
	m, _ := v.(map[any]any)
	var out []Spawn
	for k, pts := range m {
		area, ok := k.(int64)
		if !ok {
			continue
		}
		pa, _ := pts.([]any)
		for _, p := range pa {
			xy, _ := p.([]any)
			if len(xy) < 2 {
				continue
			}
			x, ok1 := xy[0].(float64)
			y, ok2 := xy[1].(float64)
			if !ok1 || !ok2 {
				if a, b := num(xy[0]), num(xy[1]); a != 0 || b != 0 {
					x, y = float64(a), float64(b)
				} else {
					continue
				}
			}
			out = append(out, Spawn{int(area), x, y})
		}
	}
	sort.Slice(out, func(i, j int) bool { // a stable order keeps the cache reproducible
		a, b := out[i], out[j]
		return a.Area < b.Area || a.Area == b.Area && (a.X < b.X || a.X == b.X && a.Y < b.Y)
	})
	if len(out) > maxSpawns {
		out = out[:maxSpawns]
	}
	return out
}

const maxSpawns = 64

func buildQuest(id int, r rawRow, l Layout) *Quest {
	s := r.scalars()
	sc := func(name string) any { return s[l.sc("quest", name)] }
	q := &Quest{ID: id, Name: text(sc("name")), MinLevel: num(sc("requiredLevel")), Level: num(sc("questLevel")), Zone: num(sc("zoneOrSort")),
		Races: mask(sc("requiredRaces")), Classes: mask(sc("requiredClasses")), Next: num(sc("nextQuestInChain"))}
	q.Parent, q.Until, q.Disabled = num(sc("parentQuest")), num(s[int64(33)]), num(s[int64(36)])
	q.MaxLevel = num(sc("requiredMaxLevel"))
	// A skill, reputation, spell, specialisation, rank, availability-by-quest or special flag.
	for _, f := range l.restricted() {
		if v, ok := s[f]; ok && v != nil && v != int64(0) {
			q.Restricted = true
		}
	}
	q.Elite = l.eliteQuest(s)
	field := func(name string) any { return r[l.at("quest", name)] }
	for t, list := range []any{slot(field("startedBy"), 1), slot(field("startedBy"), 2)} {
		q.Starters = append(q.Starters, refs(list, t == 1)...)
	}
	for t, list := range []any{slot(field("finishedBy"), 1), slot(field("finishedBy"), 2)} {
		q.Finishers = append(q.Finishers, refs(list, t == 1)...)
	}
	q.StartItems = ints(slot(field("startedBy"), 3))
	q.Objective = objectiveText(field("objectivesText"))
	if t := field("triggerEnd"); t != nil {
		if sp := spawns(slot(t, 2)); len(sp) > 0 {
			q.Triggers = append(q.Triggers, Trigger{Text: strings.TrimSpace(text(slot(t, 1))), Spawns: sp, End: true})
		}
	}
	// extraObjectives: {spawns by area, icon, text, index} per objective with a place on the map and
	// no NPC, object or item behind it, such as a spot to use an item at.
	for _, e := range asList(field("extraObjectives")) {
		if sp := spawns(slot(e, 1)); len(sp) > 0 {
			q.Triggers = append(q.Triggers, Trigger{Text: strings.TrimSpace(text(slot(e, 3))), Spawns: sp})
		}
	}
	if n := num(sc("sourceItemId")); n != 0 {
		q.SrcItems = append(q.SrcItems, n)
	}
	q.SrcItems = append(q.SrcItems, ints(field("requiredSourceItems"))...)
	q.PreGroup, q.PreSingle, q.Exclusive = ints(field("preQuestGroup")), ints(field("preQuestSingle")), ints(field("exclusiveTo"))
	if o := field("objectives"); o != nil {
		for _, row := range asList(slot(o, 1)) {
			if id := num(slot(row, 1)); id != 0 {
				q.Creatures = append(q.Creatures, Ref{false, id})
			}
		}
		for _, row := range asList(slot(o, 2)) {
			if id := num(slot(row, 1)); id != 0 {
				q.Creatures = append(q.Creatures, Ref{true, id})
			}
		}
		for _, row := range asList(slot(o, 3)) {
			if id := num(slot(row, 1)); id != 0 {
				q.Items = append(q.Items, id)
			}
		}
		for _, row := range asList(slot(o, 5)) {
			c := Credit{Name: text(slot(row, 3)), NPCs: ints(slot(row, 1))}
			if b := num(slot(row, 2)); b != 0 && len(c.NPCs) == 0 {
				c.NPCs = []int{b}
			}
			if len(c.NPCs) > 0 {
				q.Credits = append(q.Credits, c)
			}
		}
	}
	return q
}

// maxSources bounds the drop sources kept for one item.
const maxSources = 200

func capIDs(ids []int) []int {
	if len(ids) > maxSources {
		return ids[:maxSources]
	}
	return ids
}

// objectiveText reads field 8: a list of text lines (or a single string), joined by a space.
func objectiveText(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	var parts []string
	for _, e := range asList(v) {
		if t := strings.TrimSpace(text(e)); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

func asList(v any) []any { a, _ := v.([]any); return a }

func buildEntity(r rawRow, l Layout, tbl string) Entity {
	s := r.scalars()
	sc := func(name string) any { return s[l.sc(tbl, name)] }
	return Entity{Name: text(sc("name")), Sub: text(sc("subName")), Level: num(sc("maxLevel")), Rank: num(sc("rank")), Faction: text(sc("friendlyToFaction")),
		Flags: l.flags.canon(num(sc("npcFlags"))), Spawns: spawns(r[l.at(tbl, "spawns")])}
}

var areaLine = regexp.MustCompile(`^\s*\[(\d+)\]\s*=\s*(\d+),?\s*(?:--\s*(.*?))?\s*$`)

// parseAreas reads Zones/areaIdToUiMapId.lua's "[area] = uiMap, -- Name -> Zone" lines. The file is
// read as text, never run. Display names come from the comments, which only the main table has.
func parseAreas(path string) map[int]Area {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[int]Area{}
	named := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if strings.Contains(l, "areaIdToUiMap") && strings.Contains(l, "= [[") {
			named = strings.Contains(l, "areaIdToUiMapId = [[")
			continue
		}
		m := areaLine.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		id, _ := strconv.Atoi(m[1])
		ui, _ := strconv.Atoi(m[2])
		a := Area{UIMap: ui}
		if named {
			if sub, zone, ok := strings.Cut(m[3], " -> "); ok {
				a.Sub, a.Zone = sub, zone
			} else {
				a.Zone = m[3]
			}
		}
		out[id] = a
	}
	return out
}

// Parse reads the baked TOC at st.TOC and the zone tables beside it. It returns ErrUnreadable
// (wrapped) when the rows do not decode as expected.
func Parse(st Status) (*Index, error) {
	f, err := os.Open(st.TOC)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	lay := ReadLayout(st)
	ix := &Index{Schema: indexSchema, DB: st.DB, Layout: lay.Source, FlagLayout: lay.flags.Source,
		Quests: map[int]*Quest{}, Npcs: map[int]Entity{}, Objects: map[int]Entity{}, Items: map[int]Item{}}
	quests, npcs, objects, itemRows := map[int]rawRow{}, map[int]rawRow{}, map[int]rawRow{}, map[int]rawRow{}
	wanted := lay.wantedFields()
	good, bad := 0, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	type key struct {
		typ   string
		id    int
		field string
	}
	pending := map[key][]string{} // long values arrive as a "~N~" head and N chunk lines
	store := func(k key, val string) {
		rows := map[string]map[int]rawRow{"Quest": quests, "Npc": npcs, "Object": objects, "Item": itemRows}[k.typ]
		v, err := decodeField(val)
		if err != nil {
			bad++
			return
		}
		good++
		if rows[k.id] == nil {
			rows[k.id] = rawRow{}
		}
		rows[k.id][k.field] = v
	}
	for sc.Scan() {
		typ, id, field, chunk, val, ok := parseLine(sc.Text())
		if !ok || !wanted[typ][field] {
			continue
		}
		k := key{typ, id, field}
		n, _ := strconv.Atoi(strings.Trim(val, "~"))
		switch {
		case chunk > 0:
			if parts := pending[k]; chunk <= len(parts) {
				parts[chunk-1] = val
			}
		case strings.HasPrefix(val, "~") && n > 0 && n <= 64:
			pending[k] = make([]string, n)
		default:
			store(k, val)
		}
	}
	for k, parts := range pending {
		store(k, strings.Join(parts, ""))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(quests) == 0 || bad*10 > good+bad {
		return nil, fmt.Errorf("%w: %d rows decoded, %d did not", ErrUnreadable, good, bad)
	}
	named := 0
	for id, r := range quests {
		q := buildQuest(id, r, lay)
		if q.Name != "" {
			named++
		}
		ix.Quests[id] = q
	}
	if named*2 < len(quests) {
		return nil, fmt.Errorf("%w: most quests have no name", ErrUnreadable)
	}
	// Keep only the NPCs and objects a quest names.
	keep := func(r Ref) {
		if r.Object {
			if row, ok := objects[r.ID]; ok {
				ix.Objects[r.ID] = buildEntity(row, lay, "object")
			}
		} else if row, ok := npcs[r.ID]; ok {
			ix.Npcs[r.ID] = buildEntity(row, lay, "npc")
		}
	}
	for _, q := range ix.Quests {
		for _, group := range [][]Ref{q.Starters, q.Finishers, q.Creatures} {
			for _, r := range group {
				keep(r)
			}
		}
		for _, c := range q.Credits {
			for _, id := range c.NPCs {
				keep(Ref{false, id})
			}
		}
		for _, id := range q.Items {
			row, ok := itemRows[id]
			if !ok {
				continue
			}
			it := Item{Name: text(row.scalars()[lay.sc("item", "name")]), Npcs: capIDs(ints(row[lay.at("item", "npcDrops")])), Objects: capIDs(ints(row[lay.at("item", "objectDrops")]))}
			ix.Items[id] = it
			for _, n := range it.Npcs {
				keep(Ref{false, n})
			}
			for _, o := range it.Objects {
				keep(Ref{true, o})
			}
		}
	}
	ix.keepService(npcs, lay)
	zones := filepath.Join(filepath.Dir(st.TOC), "support", "Forever", "Zones", "areaIdToUiMapId.lua")
	ix.Areas = parseAreas(zones)
	zn, zp := readZoneTables(st.TOC)
	fillZones(ix.Areas, zn, zp)
	ix.markEvents()
	ix.linkDungeons(filepath.Dir(zones), lay, npcs, itemRows)
	ix.linkNodes(lay, objects, itemRows)
	return ix, nil
}

// CacheDir is where the parsed index is kept: the player's local cache folder, never the repo.
// Tests point it at a temp folder.
var CacheDir = func() string {
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "wowc-advisor", "questie")
}

// metaStamp changes when any of the install's meta files does, so a cached index never outlives its layout.
func metaStamp(st Status) string {
	var b strings.Builder
	for _, f := range []string{"questMeta.lua", "npcMeta.lua", "objectMeta.lua", "itemMeta.lua", "../corrections/enum/expansions.lua"} {
		for _, base := range []string{filepath.Dir(st.TOC), filepath.Join(filepath.Dir(st.TOC), "support", "Forever")} {
			if fi, err := os.Stat(filepath.Join(base, "src", "meta", f)); err == nil {
				fmt.Fprintf(&b, "%s:%d:%d;", f, fi.Size(), fi.ModTime().UnixNano())
			}
		}
	}
	return b.String()
}

func cacheFile(st Status, fi os.FileInfo) string {
	dir := CacheDir()
	if dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%d|%d|%s|%d|%s", indexSchema, st.TOC, fi.Size(), fi.ModTime().UnixNano(), st.DB, st.Contract, metaStamp(st))))
	return filepath.Join(dir, "index-"+hex.EncodeToString(sum[:8])+".gob")
}

// Load returns the index for the installed QuestieDB: from the local cache, else a
// fresh parse that is then cached. A cache that cannot be read or written is ignored.
func Load(st Status) (*Index, error) {
	if !st.Readable {
		return nil, fmt.Errorf("%w: %s", ErrUnreadable, st.Reason)
	}
	fi, err := os.Stat(st.TOC)
	if err != nil {
		return nil, err
	}
	cf := cacheFile(st, fi)
	if cf != "" {
		if ix := memoIndex(cf); ix != nil {
			return ix, nil
		}
		if ix := readCache(cf); ix != nil {
			setMemoIndex(cf, ix)
			return ix, nil
		}
	}
	ix, err := Parse(st)
	if err != nil {
		return nil, err
	}
	if cf != "" {
		writeCache(cf, ix, "index-*.gob")
		setMemoIndex(cf, ix)
	}
	return ix, nil
}

// The last few indexes loaded stay in memory under their cache file names, which already change with the
// source and its files, so a long-running advisor decodes an index once and not on every save. Callers only
// read an Index.
var memo struct {
	sync.Mutex
	files map[string]*Index
}

const memoKeep = 4

func memoIndex(file string) *Index {
	memo.Lock()
	defer memo.Unlock()
	return memo.files[file]
}

func setMemoIndex(file string, ix *Index) {
	memo.Lock()
	if memo.files == nil || len(memo.files) >= memoKeep {
		memo.files = map[string]*Index{}
	}
	memo.files[file] = ix
	memo.Unlock()
}

func readCache(path string) *Index {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var ix Index
	if gob.NewDecoder(f).Decode(&ix) != nil || ix.Schema != indexSchema {
		return nil
	}
	return &ix
}

// writeCache stores the index at path and removes the files matching stale (an older build's index of the
// same source) from its folder.
func writeCache(path string, ix *Index, stale string) {
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	old, _ := filepath.Glob(filepath.Join(dir, stale))
	for _, o := range old {
		os.Remove(o) // an older QuestieDB build's index
	}
	tmp, err := os.CreateTemp(dir, "index-*.tmp")
	if err != nil {
		return
	}
	err = gob.NewEncoder(tmp).Encode(ix)
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil || os.Rename(tmp.Name(), path) != nil {
		os.Remove(tmp.Name())
	}
}

// OpenGame loads the quest data index for the game folder: the player's installed QuestieDB, or the
// downloaded copy when there is none, it is older, or it cannot be read (see Choose). A nil index with a
// non-nil Status is the normal "no quest data yet" or "unreadable" case; the Status is the install's.
func OpenGame(game string) (*Index, Status) {
	ix, c := Open(game)
	return ix, c.Local
}

// GameFromSavedVariables derives the game folder from a ForeverScribe.lua path,
// <game>/WTF/Account/<account>/SavedVariables/<file>; "" when the path has another shape.
func GameFromSavedVariables(sv string) string {
	d := filepath.Dir(filepath.Clean(sv))
	for _, want := range []string{"SavedVariables", "", "Account", "WTF"} {
		if want != "" && filepath.Base(d) != want {
			return ""
		}
		d = filepath.Dir(d)
	}
	return d
}

// ForSavedVariables is the index for the game folder a ForeverScribe.lua path sits in, or nil when
// there is no readable Questie there (the normal case). It never fails.
func ForSavedVariables(sv string) *Index {
	if g := GameFromSavedVariables(sv); g != "" {
		ix, c := Open(g)
		noteSource(sv, c)
		switch {
		case c.Source != "":
			setProblem(sv, "") // an index answered: nothing to warn about
		case c.Err != "":
			setProblem(sv, c.Err)
		default:
			noteProblem(sv, c.Local)
		}
		return ix
	}
	return nil
}

var problems struct {
	sync.Mutex
	last map[string]string
}

// noteProblem remembers why the install at sv could not be read ("" when it can, or when there is
// none), and calls OnProblem once per change of that reason.
func noteProblem(sv string, st Status) {
	why := ""
	if !st.Readable && (st.DB != "" || st.Questie != "") {
		_, why = st.Describe()
	}
	setProblem(sv, why)
}

func setProblem(sv, why string) {
	problems.Lock()
	if problems.last == nil {
		problems.last = map[string]string{}
	}
	changed := problems.last[sv] != why
	problems.last[sv] = why
	problems.Unlock()
	if changed && why != "" && OnProblem != nil {
		OnProblem(why)
	}
}

// OnProblem, when set, hears the reason an installed QuestieDB could not be read, once per change.
var OnProblem func(reason string)

// Problem is why the install behind the SavedVariables path at sv was last found unreadable, "" when
// it was readable, absent or not yet looked at. ForSavedVariables sets it.
func Problem(sv string) string {
	problems.Lock()
	defer problems.Unlock()
	return problems.last[sv]
}

// Notice is the player-facing line for an installed QuestieDB that could not be read.
const Notice = "Quest data from QuestieDB couldn't be read (format changed); plan may be stale"
