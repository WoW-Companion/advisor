package dungeonjournal

import (
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/WoW-Companion/advisor/internal/questie"
)

// CacheDir is where the parsed index is kept: a folder in the player's own local cache, one
// sub-folder per addon version. It is never inside the repo, a release, the dataset or anything
// the advisor publishes or uploads, and no digest or answer names it. Tests point it at a temp folder.
var CacheDir = func() string {
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "wowc-advisor", "dungeonjournal")
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}

func cacheFile(st Status) string {
	dir := CacheDir()
	if dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(stamp(st)))
	return filepath.Join(dir, safeName(st.Version), "index-"+hex.EncodeToString(sum[:8])+".gob")
}

func readCache(path string) *Index {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var ix Index
	if gob.NewDecoder(f).Decode(&ix) != nil || ix.Schema != schema {
		return nil
	}
	return &ix
}

// writeCache keeps ix at path and drops the older indexes of this PC: an earlier build of the same
// version, and every other version's folder (the newest read is the one worth keeping).
func writeCache(path string, ix *Index) {
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o700) != nil {
		return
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
		return
	}
	old, _ := filepath.Glob(filepath.Join(dir, "index-*.gob"))
	for _, o := range old {
		if o != path {
			os.Remove(o)
		}
	}
	subs, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), "*"))
	for _, s := range subs {
		if s != dir {
			os.RemoveAll(s)
		}
	}
}

// Load is the index for the installed addon: from the local cache when its version and the sizes
// and times of its data files are unchanged, else a fresh read that is then cached. A cache that
// cannot be read or written is ignored.
func Load(st Status) (*Index, error) {
	cf := cacheFile(st)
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
		writeCache(cf, ix)
		setMemoIndex(cf, ix)
	}
	return ix, nil
}

// LastCache is the newest index kept on this PC, marked Removed: what the advisor keeps using after
// the addon has been uninstalled. nil when there is none.
func LastCache() *Index {
	dir := CacheDir()
	if dir == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*", "index-*.gob"))
	type f struct {
		path string
		mod  int64
	}
	var all []f
	for _, p := range files {
		if fi, err := os.Stat(p); err == nil {
			all = append(all, f{p, fi.ModTime().UnixNano()})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].mod > all[j].mod })
	for _, c := range all {
		key := "removed|" + c.path
		if ix := memoIndex(key); ix != nil {
			return ix
		}
		if ix := readCache(c.path); ix != nil {
			ix.Removed = true
			ix.Key = key + "|" + ix.Key
			setMemoIndex(key, ix)
			return ix
		}
	}
	return nil
}

var memo struct {
	sync.Mutex
	file string
	ix   *Index
}

// The last index loaded stays in memory under its cache file name, which already changes with the
// install's files, so a long-running advisor decodes it once. Callers only read an Index.
func memoIndex(file string) *Index {
	memo.Lock()
	defer memo.Unlock()
	if memo.file == file {
		return memo.ix
	}
	return nil
}

func setMemoIndex(file string, ix *Index) {
	memo.Lock()
	memo.file, memo.ix = file, ix
	memo.Unlock()
}

// OpenGame is the index for a game folder: the install's own data (cached), else, when the addon
// is gone, the last cache on this PC. nil when there is neither: the normal case, and the one
// every feature must work in.
func OpenGame(game string) (*Index, Status) {
	st := Probe(game)
	if !st.Found {
		return LastCache(), st
	}
	ix, err := Load(st)
	if err != nil {
		return nil, st
	}
	return ix, st
}

// ForSavedVariables is the index for the game folder a ForeverScribe.lua path sits in; nil when
// there is none. It never fails.
func ForSavedVariables(sv string) *Index {
	if g := questie.GameFromSavedVariables(sv); g != "" {
		ix, _ := OpenGame(g)
		return ix
	}
	return nil
}
