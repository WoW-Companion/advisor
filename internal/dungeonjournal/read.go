package dungeonjournal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/WoW-Companion/advisor/internal/lua"
)

// ErrUnreadable means the install holds no data this reader could use.
var ErrUnreadable = errors.New("DungeonJournal data not recognised")

// Skip, when set, hears that a data file was skipped (it did not parse), once per addon version and
// file. Debug, when set, hears the quieter facts: a file that read to nothing, and where this
// addon's data disagrees with the client's. Neither text ever reaches an answer.
var (
	Skip  func(msg string)
	Debug func(msg string)
)

var told struct {
	sync.Mutex
	seen map[string]bool
}

// tellOnce calls fn(msg) the first time key is seen.
func tellOnce(fn func(string), key, msg string) {
	if fn == nil {
		return
	}
	told.Lock()
	if told.seen == nil {
		told.seen = map[string]bool{}
	}
	first := !told.seen[key]
	told.seen[key] = true
	told.Unlock()
	if first {
		fn(msg)
	}
}

// DebugNote reports a disagreement between this addon and the dataset or client tables, once.
func DebugNote(msg string) { tellOnce(Debug, "note|"+msg, "DungeonJournal: "+msg) }

// dataFiles are the files read, relative to the addon's Data folder.
var dataFiles = []string{
	"SharedLoot.lua", "Bosses.lua", "Dungeons.lua", "DungeonEntrances.lua", "DungeonAliases.lua",
	"QuestChains.lua", "QuestUpdates.lua", "QuestMaps.lua", "Breadcrumbs.lua",
}

func dataDir(st Status) string { return filepath.Join(st.Dir, "Data") }

// stamp changes when the addon's version or any data file's size or time does.
func stamp(st Status) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d|%s|", schema, st.Version)
	for _, f := range dataFiles {
		if fi, err := os.Stat(filepath.Join(dataDir(st), f)); err == nil {
			fmt.Fprintf(&b, "%s:%d:%d;", f, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return b.String()
}

// ref points at a dungeon by the addon's id or by name.
type ref struct {
	id   int
	name string
}

func (r ref) ok() bool { return r.id != 0 || r.name != "" }

type builder struct {
	st      Status
	ix      *Index
	shared  map[string][]Loot
	bosses  map[int]Boss
	bossRef map[int]ref // a boss the Bosses file ties to a dungeon
	order   map[int]int
	qref    map[int]ref // quests tied to a dungeon by the quest files
	dref    map[ref][]int
}

// Parse reads the install's data files into an Index. A file that does not parse is skipped and
// told once per version; the others still load. It fails only when nothing usable was read.
func Parse(st Status) (*Index, error) {
	if !st.Found {
		return nil, fmt.Errorf("%w: not installed", ErrUnreadable)
	}
	b := &builder{st: st, ix: &Index{Schema: schema, Version: st.Version, Key: stamp(st), Quests: map[int]*Quest{}},
		shared: map[string][]Loot{}, bosses: map[int]Boss{}, bossRef: map[int]ref{}, order: map[int]int{},
		qref: map[int]ref{}, dref: map[ref][]int{}}
	steps := map[string]func(lua.Table){
		"SharedLoot.lua": b.readShared, "Bosses.lua": b.readBosses, "Dungeons.lua": b.readDungeons,
		"DungeonEntrances.lua": b.readEntrances, "DungeonAliases.lua": b.readAliases,
		"QuestChains.lua": b.readChains, "QuestUpdates.lua": b.readQuestUpdates,
		"QuestMaps.lua": b.readQuestMaps, "Breadcrumbs.lua": b.readBreadcrumbs,
	}
	for _, f := range dataFiles {
		raw, err := os.ReadFile(filepath.Join(dataDir(st), f))
		if err != nil {
			continue // a file this version of the addon does not have
		}
		tables, bad := fileTables(string(raw))
		if len(tables) == 0 {
			b.ix.Skipped = append(b.ix.Skipped, f)
			tellOnce(Skip, st.Version+"|"+f, fmt.Sprintf("DungeonJournal %s: %s skipped (%d tables could not be read)", st.Version, f, bad))
			continue
		}
		role := strings.ToLower(strings.TrimSuffix(f, ".lua"))
		steps[f](pickTable(tables, role))
	}
	b.finish()
	if len(b.ix.Dungeons) == 0 && len(b.ix.Quests) == 0 {
		tellOnce(Debug, st.Version+"|empty", "DungeonJournal "+st.Version+": no dungeons or quests found in its data files")
		return nil, fmt.Errorf("%w: no dungeons or quests found", ErrUnreadable)
	}
	return b.ix, nil
}

// ---- table helpers ----

type entry struct {
	key any
	val any
}

// entries lists a table's pairs: integer keys in order, then string keys in name order.
func entries(v any) []entry {
	t, ok := v.(lua.Table)
	if !ok {
		return nil
	}
	var ints []int64
	var strs []string
	for k := range t {
		switch k := k.(type) {
		case int64:
			ints = append(ints, k)
		case string:
			strs = append(strs, k)
		}
	}
	sort.Slice(ints, func(i, j int) bool { return ints[i] < ints[j] })
	sort.Strings(strs)
	out := make([]entry, 0, len(t))
	for _, k := range ints {
		out = append(out, entry{k, t[k]})
	}
	for _, k := range strs {
		out = append(out, entry{k, t[k]})
	}
	return out
}

// get is the value of the first of names present as a string key, ignoring case.
func get(t lua.Table, names ...string) any {
	for _, n := range names {
		if v, ok := t[n]; ok {
			return v
		}
	}
	for _, n := range names {
		for k, v := range t {
			if s, ok := k.(string); ok && strings.EqualFold(s, n) {
				return v
			}
		}
	}
	return nil
}

func str(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func num(v any) int {
	switch n := v.(type) {
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

// ids is a number, or a table of numbers (or of tables with an id), as a list. A table keyed by
// number to true is a set: its keys are the list.
func ids(v any) []int {
	switch x := v.(type) {
	case lua.Table:
		var out []int
		for _, e := range entries(x) {
			switch ev := e.val.(type) {
			case bool:
				if k, ok := e.key.(int64); ok && ev {
					out = append(out, int(k))
				}
			case lua.Table:
				if n := num(get(ev, "id", "questID", "quest", "ID")); n != 0 {
					out = append(out, n)
				}
			default:
				if n := num(ev); n != 0 {
					out = append(out, n)
				}
			}
		}
		return out
	default:
		if n := num(v); n != 0 {
			return []int{n}
		}
	}
	return nil
}

// words is a string, a list of strings, or a set of strings (name = true).
func words(v any) []string {
	switch x := v.(type) {
	case string:
		if s := strings.TrimSpace(x); s != "" {
			return []string{s}
		}
	case lua.Table:
		var out []string
		for _, e := range entries(x) {
			switch ev := e.val.(type) {
			case string:
				if s := strings.TrimSpace(ev); s != "" {
					out = append(out, s)
				}
			case bool:
				if k, ok := e.key.(string); ok && ev {
					out = append(out, k)
				}
			}
		}
		return out
	}
	return nil
}

func refOf(v any) ref {
	switch x := v.(type) {
	case string:
		return ref{name: strings.TrimSpace(x)}
	case lua.Table:
		return refOf(get(x, "id", "name", "dungeon"))
	}
	return ref{id: num(v)}
}

// ---- readers ----

const maxLoot = 80

func lootOf(v any, shared map[string][]Loot) []Loot {
	var out []Loot
	for _, e := range entries(v) {
		var l Loot
		switch x := e.val.(type) {
		case lua.Table:
			l.ItemID = num(get(x, "id", "itemID", "itemId", "item"))
			if l.ItemID == 0 {
				l.ItemID = num(x[int64(1)])
			}
			if l.ItemID == 0 {
				if k, ok := e.key.(int64); ok {
					l.ItemID = int(k)
				}
			}
			l.Name = str(get(x, "name", "itemName"))
			l.Slot = str(get(x, "slot", "equipSlot", "invType"))
			l.Classes = words(get(x, "classes", "class"))
			l.Specs = words(get(x, "specs", "spec", "specializations"))
		case string:
			l.Name = strings.TrimSpace(x)
		case bool:
			k, ok := e.key.(int64)
			if !ok || !x {
				continue
			}
			l.ItemID = int(k)
		default:
			l.ItemID = num(x)
		}
		if l.ItemID != 0 || l.Name != "" {
			out = append(out, l)
		}
		if len(out) >= maxLoot {
			break
		}
	}
	return out
}

func (b *builder) readShared(t lua.Table) {
	for _, e := range entries(t) {
		if k, ok := e.key.(string); ok {
			b.shared[strings.ToLower(k)] = lootOf(e.val, nil)
		}
	}
}

func (b *builder) bossOf(v any, key any) (Boss, ref, bool) {
	t, ok := v.(lua.Table)
	if !ok {
		return Boss{}, ref{}, false
	}
	bo := Boss{ID: num(get(t, "id", "bossID", "encounterID", "npcID", "creatureID"))}
	if k, ok := key.(int64); ok && bo.ID == 0 {
		bo.ID = int(k)
	}
	bo.Name = str(get(t, "name", "bossName", "title"))
	if k, ok := key.(string); ok && bo.Name == "" {
		bo.Name = k
	}
	if bo.Name == "" {
		return Boss{}, ref{}, false
	}
	bo.Loot = lootOf(get(t, "loot", "drops", "items"), nil)
	for _, s := range words(get(t, "shared", "sharedLoot")) {
		bo.Loot = append(bo.Loot, b.shared[strings.ToLower(s)]...)
	}
	b.order[bo.ID] = num(get(t, "order", "index", "position"))
	return bo, refOf(get(t, "dungeon", "dungeonID", "instance", "instanceID", "map", "mapID")), true
}

func (b *builder) readBosses(t lua.Table) {
	for _, e := range entries(t) {
		bo, r, ok := b.bossOf(e.val, e.key)
		if !ok {
			continue
		}
		if bo.ID == 0 {
			bo.ID = -(len(b.bosses) + 1) // no id of its own: still kept, found only through its dungeon
		}
		b.bosses[bo.ID] = bo
		if r.ok() {
			b.bossRef[bo.ID] = r
		}
	}
}

func (b *builder) readDungeons(t lua.Table) {
	for _, e := range entries(t) {
		dt, ok := e.val.(lua.Table)
		if !ok {
			continue
		}
		d := Dungeon{ID: num(get(dt, "id", "instanceID", "mapID", "instanceId", "mapId", "ID"))}
		if k, ok := e.key.(int64); ok && d.ID == 0 {
			d.ID = int(k)
		}
		d.Name = str(get(dt, "name", "title", "dungeon", "instanceName"))
		if k, ok := e.key.(string); ok && d.Name == "" {
			d.Name = k
		}
		if d.Name == "" {
			continue
		}
		d.Aliases = words(get(dt, "aliases", "alias", "shortName"))
		d.Entrance = entranceZone(get(dt, "entrance", "entranceZone"))
		d.QuestIDs = ids(get(dt, "quests", "questIDs", "questIds"))
		for _, be := range entries(get(dt, "bosses", "encounters")) {
			switch x := be.val.(type) {
			case lua.Table:
				if bo, _, ok := b.bossOf(x, nil); ok {
					d.Bosses = append(d.Bosses, bo)
				}
			case string:
				d.Bosses = append(d.Bosses, Boss{Name: strings.TrimSpace(x)})
			default:
				if bo, ok := b.bosses[num(x)]; ok {
					d.Bosses = append(d.Bosses, bo)
				}
			}
		}
		b.ix.Dungeons = append(b.ix.Dungeons, d)
	}
}

func entranceZone(v any) string {
	if t, ok := v.(lua.Table); ok {
		return str(get(t, "zone", "zoneName", "location", "name", "map"))
	}
	return str(v)
}

func (b *builder) dungeonBy(r ref) *Dungeon {
	for i := range b.ix.Dungeons {
		d := &b.ix.Dungeons[i]
		if r.name != "" && fold(d.Name) == fold(r.name) || r.id != 0 && d.ID == r.id {
			return d
		}
	}
	return nil
}

func (b *builder) readEntrances(t lua.Table) {
	for _, e := range entries(t) {
		r := refOf(e.key)
		if k, ok := e.key.(int64); ok {
			r = ref{id: int(k)}
		}
		if d := b.dungeonBy(r); d != nil && d.Entrance == "" {
			d.Entrance = entranceZone(e.val)
		}
	}
}

func (b *builder) readAliases(t lua.Table) {
	for _, e := range entries(t) {
		k, ok := e.key.(string)
		if !ok {
			continue
		}
		switch v := e.val.(type) {
		case string: // alias = full name
			if d := b.dungeonBy(ref{name: v}); d != nil {
				d.Aliases = append(d.Aliases, k)
			}
		case lua.Table: // full name = {aliases}
			if d := b.dungeonBy(ref{name: k}); d != nil {
				d.Aliases = append(d.Aliases, words(v)...)
			}
		}
	}
}

func (b *builder) quest(id int) *Quest {
	q := b.ix.Quests[id]
	if q == nil {
		q = &Quest{ID: id}
		b.ix.Quests[id] = q
	}
	return q
}

func addUnique(l []int, n int) []int {
	for _, x := range l {
		if x == n {
			return l
		}
	}
	return append(l, n)
}

func (b *builder) link(prev, next int) {
	if prev == 0 || next == 0 || prev == next {
		return
	}
	p, n := b.quest(prev), b.quest(next)
	p.Next = addUnique(p.Next, next)
	n.Prev = addUnique(n.Prev, prev)
}

// questFields applies the fields one quest table may carry.
func (b *builder) questFields(id int, t lua.Table) {
	q := b.quest(id)
	if s := str(get(t, "name", "title")); s != "" {
		q.Name = s
	}
	if n := num(get(t, "level", "questLevel", "lvl")); n > 0 {
		q.Level = n
	}
	if s := str(get(t, "giver", "start", "startNPC", "npc")); s != "" {
		q.Giver = s
	}
	for _, p := range ids(get(t, "prev", "previous", "prereq", "prerequisite", "prerequisites", "requires", "preQuest", "after")) {
		b.link(p, id)
	}
	for _, n := range ids(get(t, "next", "nextQuest", "leadsTo", "followUp")) {
		b.link(id, n)
	}
	for _, c := range ids(get(t, "breadcrumb", "breadcrumbs")) {
		if c != id {
			q.Breadcrumbs = addUnique(q.Breadcrumbs, c)
			b.quest(c)
		}
	}
	if r := refOf(get(t, "dungeon", "dungeonID", "instance", "instanceID", "map")); r.ok() {
		b.qref[id] = r
	}
}

func (b *builder) readChains(t lua.Table) {
	for _, e := range entries(t) {
		ct, ok := e.val.(lua.Table)
		if !ok {
			continue
		}
		if steps := get(ct, "quests", "chain", "steps", "ids"); steps != nil {
			b.chain(ids(steps), refOf(get(ct, "dungeon", "dungeonID", "instance", "instanceID", "map")))
			continue
		}
		if pos := lua.List(ct); len(pos) > 0 && get(ct, "next", "prev", "name") == nil {
			b.chain(ids(ct), ref{})
			continue
		}
		if k, ok := e.key.(int64); ok {
			b.questFields(int(k), ct)
		}
	}
}

// chain links the quests in the order listed.
func (b *builder) chain(order []int, r ref) {
	for i, id := range order {
		b.quest(id)
		if r.ok() {
			b.qref[id] = r
		}
		if i > 0 {
			b.link(order[i-1], id)
		}
	}
}

func (b *builder) readQuestUpdates(t lua.Table) {
	for _, e := range entries(t) {
		if k, ok := e.key.(int64); ok {
			if qt, ok := e.val.(lua.Table); ok {
				b.questFields(int(k), qt)
			}
		}
	}
}

// readQuestMaps reads either quest = dungeon (a number, a name or a table) or dungeon = {quests}.
func (b *builder) readQuestMaps(t lua.Table) {
	for _, e := range entries(t) {
		if vt, ok := e.val.(lua.Table); ok && len(lua.List(vt)) > 0 && get(vt, "dungeon", "dungeonID", "instance", "map") == nil {
			r := refOf(e.key)
			if k, ok := e.key.(int64); ok {
				r = ref{id: int(k)}
			}
			b.dref[r] = append(b.dref[r], ids(vt)...)
			continue
		}
		if k, ok := e.key.(int64); ok {
			var r ref
			if vt, ok := e.val.(lua.Table); ok {
				r = refOf(get(vt, "dungeon", "dungeonID", "instance", "map"))
			} else {
				r = refOf(e.val)
			}
			if r.ok() {
				b.quest(int(k))
				b.qref[int(k)] = r
			}
		}
	}
}

// readBreadcrumbs reads quest = breadcrumb quest (or a list of them): the easy quests that lead to it.
func (b *builder) readBreadcrumbs(t lua.Table) {
	for _, e := range entries(t) {
		k, ok := e.key.(int64)
		if !ok {
			continue
		}
		q := b.quest(int(k))
		v := e.val
		if vt, ok := v.(lua.Table); ok {
			if f := get(vt, "breadcrumb", "breadcrumbs", "quests"); f != nil {
				v = f
			}
		}
		for _, c := range ids(v) {
			if c != q.ID {
				q.Breadcrumbs = addUnique(q.Breadcrumbs, c)
				b.quest(c)
			}
		}
	}
}

// finish ties bosses and quests to their dungeons.
func (b *builder) finish() {
	// bosses the Bosses file ties to a dungeon, in the order it gives, after those a dungeon lists itself
	var loose []int
	for id := range b.bossRef {
		loose = append(loose, id)
	}
	sort.Slice(loose, func(i, j int) bool {
		a, c := loose[i], loose[j]
		if b.order[a] != b.order[c] {
			return b.order[a] < b.order[c]
		}
		return a < c
	})
	for _, id := range loose {
		d := b.dungeonBy(b.bossRef[id])
		if d == nil {
			continue
		}
		have := false
		for _, x := range d.Bosses {
			if fold(x.Name) == fold(b.bosses[id].Name) {
				have = true
			}
		}
		if !have {
			d.Bosses = append(d.Bosses, b.bosses[id])
		}
	}
	for i := range b.ix.Dungeons {
		d := &b.ix.Dungeons[i]
		for j, bo := range d.Bosses {
			if len(bo.Loot) == 0 && bo.ID != 0 {
				d.Bosses[j].Loot = b.bosses[bo.ID].Loot // a dungeon that names its bosses by id
			}
		}
	}
	for r, qs := range b.dref {
		if d := b.dungeonBy(r); d != nil {
			for _, q := range qs {
				d.QuestIDs = addUnique(d.QuestIDs, q)
			}
		}
	}
	qids := make([]int, 0, len(b.qref))
	for id := range b.qref {
		qids = append(qids, id)
	}
	sort.Ints(qids)
	for _, id := range qids {
		if d := b.dungeonBy(b.qref[id]); d != nil {
			d.QuestIDs = addUnique(d.QuestIDs, id)
		}
	}
	for i := range b.ix.Dungeons {
		d := &b.ix.Dungeons[i]
		for _, id := range d.QuestIDs {
			if q := b.ix.Quests[id]; q != nil && q.Dungeon == 0 {
				q.Dungeon = d.ID
			}
		}
		// a quest of the chain that a dungeon quest leads from or to belongs with it
	}
}
