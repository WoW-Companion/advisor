package questie

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/questiedata"
)

// Where the quest data comes from. The player's own QuestieDB is used when it is installed, readable and
// the same version as the downloaded copy or newer; otherwise the copy this app downloaded (package
// questiedata, the newest verified one in the cache). The downloaded copy is a separate GPL-3.0 release of
// QuestieDB's data: the app only downloads and reads it at runtime and never embeds it.
const (
	SourceLocal    = "local"    // the player's installed QuestieDB
	SourceDownload = "download" // the downloaded questie-forever release
)

// DownloadRoot is the folder the downloaded copies live in; "" means none. Tests point it at a temp folder; a
// test binary that does not says none, so no test reads (or fetches into) the cache of the machine it runs on.
var DownloadRoot = func() string {
	if testing.Testing() {
		return ""
	}
	r, err := questiedata.DefaultRoot()
	if err != nil {
		return ""
	}
	return r
}

// Choice is the source picked for one game folder.
type Choice struct {
	Source  string // SourceLocal, SourceDownload, or "" when there is no readable quest data
	Version string // QuestieDB's version in use
	Local   Status // the install probe, whether or not it was used
	Copy    questiedata.Copy
	// Skipped says why an installed QuestieDB was passed over for the download: "older" or "unreadable".
	Skipped string
	// Err says why the downloaded copy could not be read, when it was the only source.
	Err string
}

// Choose picks the source for the game folder: the local QuestieDB if it is readable and not older than the
// downloaded copy, else the downloaded copy, else nothing. It reads only headers and the cache's pointers.
func Choose(game string) Choice {
	c, ok := downloaded()
	return choose(verifyNewer(Probe(game)), c, ok)
}

// verifyNewer decodes an install whose contract is newer than MaxContract, so a choice never calls it
// readable on its header alone. A decode that fails marks it unreadable with the reason; the index it
// builds is cached, so the Load that follows costs nothing. Other installs pass through untouched.
func verifyNewer(st Status) Status {
	if st.Readable && st.Newer {
		if _, err := Load(st); err != nil {
			st.Readable, st.Reason = false, unreadableReason(st, err)
		}
	}
	return st
}

func unreadableReason(st Status, err error) string {
	return fmt.Sprintf("contract %d decoded badly (%s)", st.Contract, strings.TrimPrefix(err.Error(), ErrUnreadable.Error()+": "))
}

func downloaded() (questiedata.Copy, bool) {
	root := DownloadRoot()
	if root == "" {
		return questiedata.Copy{}, false
	}
	return questiedata.Store{Root: root}.Current()
}

func choose(st Status, dl questiedata.Copy, haveDL bool) Choice {
	c := Choice{Local: st}
	switch {
	case st.Readable && (!haveDL || questiedata.Compare(st.DB, dl.Version) >= 0):
		c.Source, c.Version = SourceLocal, strings.TrimPrefix(st.DB, "v")
		return c
	case haveDL:
		c.Source, c.Version, c.Copy = SourceDownload, dl.Version, dl
		switch {
		case st.Readable:
			c.Skipped = "older"
		case st.DB != "":
			c.Skipped = "unreadable"
		}
		return c
	}
	return c
}

// Describe is the one-line Setup text for the choice.
func (c Choice) Describe() (ok bool, text string) {
	switch c.Source {
	case SourceLocal:
		if c.Local.Newer {
			return true, "Quest data: QuestieDB" + versionSuffix(c.Version) + " (your Questie install, newer format than this app knows: checked OK)"
		}
		return true, "Quest data: QuestieDB" + versionSuffix(c.Version) + " (your Questie install)"
	case SourceDownload:
		note := ""
		switch c.Skipped {
		case "older":
			note = "; your QuestieDB" + versionSuffix(c.Local.DB) + " is older"
		case "unreadable":
			note = "; your QuestieDB" + versionSuffix(c.Local.DB) + " could not be read"
			if c.Local.Reason != "" {
				note += " (" + c.Local.Reason + ")"
			}
		}
		return true, "Quest data: QuestieDB" + versionSuffix(c.Version) + " (downloaded" + note + ")"
	}
	if c.Local.Questie != "" || c.Local.DB != "" {
		return c.Local.Describe()
	}
	return false, "No quest data yet: it downloads by itself when the advisor is online; until then quest suggestions are limited to ForeverScribe's saved data."
}

func versionSuffix(v string) string {
	v = strings.TrimPrefix(v, "v")
	if v == "" || v == "unknown" {
		return ""
	}
	return " " + v
}

// Open loads the index of the chosen source. An installed QuestieDB that cannot be read (a format change)
// falls back to the downloaded copy, not to nothing. The returned Choice says what was used: Source is ""
// when no index could be loaded, and Local.Reason then says why the install failed.
func Open(game string) (*Index, Choice) {
	dl, haveDL := downloaded()
	c := choose(Probe(game), dl, haveDL)
	if c.Source == SourceLocal {
		ix, err := Load(c.Local)
		if err == nil {
			return ix, c
		}
		st := c.Local
		st.Readable, st.Reason = false, unreadableReason(st, err)
		c = choose(st, dl, haveDL)
	}
	if c.Source == SourceDownload {
		ix, err := LoadDownload(c.Copy)
		if err == nil {
			return ix, c
		}
		c.Source, c.Version = "", ""
		c.Err = "the downloaded quest data could not be read (" + err.Error() + "); quest suggestions limited"
	}
	return nil, c
}

// LoadDownload returns the index of a downloaded copy: from the local cache, else a fresh parse of its
// tables that is then cached. The cache key holds the source and the version, so a copy never answers for
// an install or the other way round.
func LoadDownload(c questiedata.Copy) (*Index, error) {
	cf := downloadCacheFile(c)
	if cf != "" {
		if ix := memoIndex(cf); ix != nil {
			return ix, nil
		}
		if ix := readCache(cf); ix != nil {
			setMemoIndex(cf, ix)
			return ix, nil
		}
	}
	ix, err := ParseTables(c.Dir, c.Version)
	if err != nil {
		return nil, err
	}
	if cf != "" {
		writeCache(cf, ix, "download-*.gob")
		setMemoIndex(cf, ix)
	}
	return ix, nil
}

func downloadCacheFile(c questiedata.Copy) string {
	dir := CacheDir()
	if dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s", indexSchema, SourceDownload, c.Version, c.ManifestSHA)))
	return filepath.Join(dir, "download-"+hex.EncodeToString(sum[:8])+".gob")
}

var sources struct {
	sync.Mutex
	last map[string]string
}

// noteSource remembers the choice made for the install at sv and calls OnSource once per change of it.
func noteSource(sv string, c Choice) {
	_, text := c.Describe()
	if c.Source == "" {
		text = ""
	}
	sources.Lock()
	if sources.last == nil {
		sources.last = map[string]string{}
	}
	changed := sources.last[sv] != text
	sources.last[sv] = text
	sources.Unlock()
	if changed && text != "" && OnSource != nil {
		OnSource(text)
	}
}

// OnSource, when set, hears the quest data source chosen for a game folder, once per change of it.
var OnSource func(text string)
