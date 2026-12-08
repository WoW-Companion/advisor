// Package dungeonjournal reads the player's own installed DungeonJournal addon, if there is one, for
// its curated dungeon data: bosses in order, notable loot per boss, dungeon quests with their
// prerequisite chains and breadcrumbs, and entrances. It is an optional, read-only integration:
// nothing here ships DungeonJournal data or code. The addon carries no licence, so its data is read
// at runtime from the player's install only, and the index built from it is kept in the player's
// local cache folder and nowhere else. See docs/design/dungeonjournal-interop.md.
package dungeonjournal

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Credit is how an answer names this source.
const Credit = "from your DungeonJournal addon"

// Title is the TOC title that marks the addon whatever its folder is called.
const Title = "DungeonJournal"

// folderName is the addon's usual folder.
const folderName = "ForeverDungeonJournal"

// Status is what is installed.
type Status struct {
	Found   bool
	Dir     string // the addon folder
	Version string // the TOC's Version, "unknown" when it has none
}

var tocField = regexp.MustCompile(`^##\s*([A-Za-z0-9-]+):\s*(\S.*?)\s*$`)

// readTOC returns the "## Key: value" header lines of a TOC.
func readTOC(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<16), 4<<20)
	for sc.Scan() {
		l := strings.TrimPrefix(sc.Text(), "\xef\xbb\xbf")
		if !strings.HasPrefix(l, "##") {
			if strings.TrimSpace(l) != "" && !strings.HasPrefix(l, "#") {
				break // the file list follows the header
			}
			continue
		}
		if m := tocField.FindStringSubmatch(l); m != nil {
			out[m[1]] = m[2]
		}
	}
	return out
}

// plainTitle drops the colour codes ("|cff00ff00Name|r") a TOC title may carry.
var colourCode = regexp.MustCompile(`\|c[0-9a-fA-F]{8}|\|r`)

func plainTitle(s string) string { return strings.TrimSpace(colourCode.ReplaceAllString(s, "")) }

// tocOf is the header of the folder's TOC, preferring the flavour the advisor reads.
func tocOf(dir string) map[string]string {
	tocs, _ := filepath.Glob(filepath.Join(dir, "*.toc"))
	sort.Slice(tocs, func(i, j int) bool {
		rank := func(p string) int {
			b := strings.ToLower(filepath.Base(p))
			if strings.Contains(b, "forever") {
				return 0
			}
			return 1
		}
		if ri, rj := rank(tocs[i]), rank(tocs[j]); ri != rj {
			return ri < rj
		}
		return tocs[i] < tocs[j]
	})
	for _, t := range tocs {
		if h := readTOC(t); h != nil {
			return h
		}
	}
	return nil
}

// Probe looks in <game>/Interface/AddOns for the addon: the folder ForeverDungeonJournal, else any
// folder whose TOC title is DungeonJournal. It reads only the TOC header and never fails.
func Probe(game string) Status {
	root := filepath.Join(game, "Interface", "AddOns")
	if st, ok := probeDir(filepath.Join(root, folderName)); ok {
		return st
	}
	dirs, _ := filepath.Glob(filepath.Join(root, "*"))
	sort.Strings(dirs)
	for _, d := range dirs {
		if filepath.Base(d) == folderName {
			continue
		}
		if st, ok := probeDir(d); ok {
			return st
		}
	}
	return Status{}
}

func probeDir(dir string) (Status, bool) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return Status{}, false
	}
	h := tocOf(dir)
	if h == nil {
		return Status{}, false
	}
	if filepath.Base(dir) != folderName && plainTitle(h["Title"]) != Title {
		return Status{}, false
	}
	v := h["Version"]
	if v == "" {
		v = "unknown"
	}
	return Status{Found: true, Dir: dir, Version: v}, true
}

// Describe is the one-line setup text for the status.
func (s Status) Describe() string {
	if !s.Found {
		return "Not installed; dungeon answers use the game data alone."
	}
	return "Found DungeonJournal v" + strings.TrimPrefix(s.Version, "v") + "."
}

// Loot is one item a boss drops. Classes and Specs are empty when the addon does not limit it.
type Loot struct {
	ItemID  int
	Name    string
	Slot    string
	Classes []string
	Specs   []string
}

// Boss is one encounter, in the order the addon lists the dungeon's bosses.
type Boss struct {
	ID   int
	Name string
	Loot []Loot
}

// Dungeon is one dungeon or raid of the addon.
type Dungeon struct {
	ID       int // the addon's id for it: usually the game's instance (map) id, 0 when none
	Name     string
	Aliases  []string
	Entrance string // the zone the entrance is in, "" when not given
	Bosses   []Boss
	QuestIDs []int
}

// Quest is a dungeon quest with its place in a chain.
type Quest struct {
	ID    int
	Name  string
	Level int
	Giver string
	// Prev are the quests that must be done first; Next the quests it leads to.
	Prev, Next []int
	// Breadcrumbs are the easy quests that lead to this one.
	Breadcrumbs []int
	Dungeon     int // the dungeon's ID, 0 when not tied to one
}

// schema is bumped when the cached index's shape changes.
const schema = 1

// Index is everything read from the install. A nil *Index means there is no DungeonJournal data,
// and every method of a nil Index answers as if the addon were absent.
type Index struct {
	Schema  int
	Version string
	// Key changes with the addon's version and the sizes and times of the files read.
	Key string
	// Removed is true when the addon is no longer installed and this is the last cache kept on this PC.
	Removed  bool
	Dungeons []Dungeon
	Quests   map[int]*Quest
	// Skipped names the data files that could not be read.
	Skipped []string
}

// KeyString is the index's key, "" for nil: a stamp that changes when the data does.
func (ix *Index) KeyString() string {
	if ix == nil {
		return ""
	}
	return ix.Key
}

func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r == '\'' || r == '’' || r == ',' || r == '.':
		case r == '-' || r == '_':
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// FindDungeon is the addon's dungeon for the game's map id or the dungeon's name (aliases too).
// The name is tried first: ids are the addon's own and may not be the game's.
func (ix *Index) FindDungeon(mapID int, name string) *Dungeon {
	if ix == nil {
		return nil
	}
	if n := fold(name); n != "" {
		for i := range ix.Dungeons {
			d := &ix.Dungeons[i]
			if fold(d.Name) == n {
				return d
			}
			for _, a := range d.Aliases {
				if fold(a) == n {
					return d
				}
			}
		}
	}
	if mapID > 0 {
		for i := range ix.Dungeons {
			if ix.Dungeons[i].ID == mapID && name == "" {
				return &ix.Dungeons[i]
			}
		}
	}
	return nil
}

// Quest is the quest with the id, nil when the addon has none.
func (ix *Index) Quest(id int) *Quest {
	if ix == nil {
		return nil
	}
	return ix.Quests[id]
}

// LootFor is the boss's loot that the class and spec can use: an item the addon limits to other
// classes or specs is left out, and one it does not limit stays. An empty class keeps everything.
func (b Boss) LootFor(class, spec string) []Loot {
	var out []Loot
	for _, l := range b.Loot {
		if usable(l.Classes, class) && usable(l.Specs, spec) {
			out = append(out, l)
		}
	}
	return out
}

func usable(limit []string, who string) bool {
	if len(limit) == 0 || who == "" {
		return true
	}
	w := squash(who)
	for _, s := range limit {
		// "DEATHKNIGHT" is "Death Knight"; a spec named "Shadow" fits the talent group "Shadow Magic"
		if l := squash(s); l == w || strings.Contains(w, l) && len(l) >= 4 {
			return true
		}
	}
	return false
}

func squash(s string) string { return strings.ReplaceAll(fold(s), " ", "") }

// Chain is the quest's whole line: its earliest ancestor first, through the quest, to the last
// quest it leads to (following the first link each way). It is just the quest when it has no links.
func (ix *Index) Chain(id int) []*Quest {
	q := ix.Quest(id)
	if q == nil {
		return nil
	}
	seen := map[int]bool{id: true}
	var before []*Quest
	for cur := q; len(cur.Prev) > 0; {
		p := ix.Quest(cur.Prev[0])
		if p == nil || seen[p.ID] {
			break
		}
		seen[p.ID] = true
		before = append(before, p)
		cur = p
	}
	out := make([]*Quest, 0, len(before)+1)
	for i := len(before) - 1; i >= 0; i-- {
		out = append(out, before[i])
	}
	out = append(out, q)
	for cur := q; len(cur.Next) > 0; {
		n := ix.Quest(cur.Next[0])
		if n == nil || seen[n.ID] {
			break
		}
		seen[n.ID] = true
		out = append(out, n)
		cur = n
	}
	return out
}

// Pickups are the dungeon's quests the character could take before a run: not done, not in the
// log, every prerequisite done and no earlier quest of the chain still to do. A quest the addon
// lists with no prerequisites is a chain's start. Ordered by level, then id.
func (ix *Index) Pickups(d *Dungeon, done, inLog map[int]bool) []*Quest {
	if ix == nil || d == nil {
		return nil
	}
	var out []*Quest
	seen := map[int]bool{}
	for _, id := range d.QuestIDs {
		q := ix.Quests[id]
		if q == nil || seen[id] || done[id] || inLog[id] {
			continue
		}
		seen[id] = true
		ready := true
		for _, p := range q.Prev {
			if !done[p] {
				ready = false
			}
		}
		if ready {
			out = append(out, q)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level < out[j].Level
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }
