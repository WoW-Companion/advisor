package dungeonjournal

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Every file below is invented: made-up dungeons, bosses, items and quests in the table shapes the
// reader accepts. Nothing here is DungeonJournal's own data or code.
var fixtureFiles = map[string]string{
	"Dungeons.lua": `local _, FDJ = ...
-- a comment with a { brace and a "quote
FDJ.Dungeons = FDJ.Dungeons or {}
local function helper() return { 1, 2 } end
FDJ.Dungeons = {
  [9001] = { name = "Ember Chasm", aliases = { "chasm" }, entrance = "Cinder Plains",
    bosses = { 7001, { name = "Ash Warden", loot = { 5001, { id = 5002, name = "Ashen Cap", classes = { "PRIEST" } }, { 5003, name = "Ember Blade", classes = { "WARRIOR" } } } }, "Sootmother" },
    quests = { 8001 } },
  ["Hollow Vault"] = { bosses = { { name = "Vault Keeper", shared = "vaultset" } } },
}`,
	"Bosses.lua": `local _, FDJ = ...
FDJ.Bosses = {
  [7001] = { name = "Cinder Lord", order = 1, dungeon = 9001, loot = { 5001, { 5004, name = "Lava Ring", specs = { "Shadow" } } } },
  [7002] = { name = "Lava Hound", order = 2, dungeon = 9001, loot = { [5006] = true } },
}`,
	"SharedLoot.lua":       `FDJ.SharedLoot = { vaultset = { 5100, 5101 } }`,
	"QuestChains.lua":      `FDJ.QuestChains = { { 8001, 8002, 8003 }, [8010] = { prev = 8002, name = "Side Step", level = 9 }, { quests = { 8020, 8021 }, dungeon = "Ember Chasm" } }`,
	"QuestUpdates.lua":     `FDJ.QuestUpdates = { [8000] = { name = "Smoke on the Hill" }, [8001] = { name = "Embers Awake", level = 6, giver = "Rask" }, [8002] = { name = "Into the Chasm", level = 7 }, [8003] = { name = "The Lord Below", level = 9 } }`,
	"QuestMaps.lua":        `FDJ.QuestMaps = { [8001] = 9001, [8002] = "Ember Chasm", [8003] = 9001 }`,
	"Breadcrumbs.lua":      `FDJ.Breadcrumbs = { [8001] = 8000 }`,
	"DungeonEntrances.lua": `FDJ.DungeonEntrances = { [9001] = { zone = "Cinder Plains", x = 1, y = 2 }, ["Hollow Vault"] = "Dusk Marsh" }`,
	"DungeonAliases.lua":   `FDJ.DungeonAliases = { ["ecm"] = "Ember Chasm" }`,
}

var (
	fixtureOnce sync.Once
	fixtureGame string
)

// writeAddon lays an addon out under game; extra replaces or adds data files.
func writeAddon(t testing.TB, game, folder, toc string, extra map[string]string) {
	dir := filepath.Join(game, "Interface", "AddOns", folder)
	if err := os.MkdirAll(filepath.Join(dir, "Data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, folder+".toc"), []byte(toc), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, body := range fixtureFiles {
		if v, ok := extra[name]; ok {
			body = v
		}
		if err := os.WriteFile(filepath.Join(dir, "Data", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const tocText = "## Interface: 11508\n## Title: DungeonJournal\n## Version: 9.0.1\nData\\Dungeons.lua\n"

// fixture is the shared install, built once.
func fixture(t testing.TB) string {
	fixtureOnce.Do(func() {
		fixtureGame, _ = os.MkdirTemp("", "dj-fixture")
		writeAddon(t, fixtureGame, folderName, tocText, nil)
	})
	return fixtureGame
}

func TestMain(m *testing.M) {
	code := m.Run()
	if fixtureGame != "" {
		os.RemoveAll(fixtureGame)
	}
	os.Exit(code)
}

// isolate points the cache at a temp folder and forgets what the last test kept in memory.
func isolate(t *testing.T) string {
	dir := t.TempDir()
	old := CacheDir
	CacheDir = func() string { return dir }
	setMemoIndex("", nil)
	t.Cleanup(func() { CacheDir = old; setMemoIndex("", nil) })
	return dir
}

func TestProbe(t *testing.T) {
	st := Probe(fixture(t))
	if !st.Found || st.Version != "9.0.1" || filepath.Base(st.Dir) != folderName {
		t.Errorf("probe = %+v", st)
	}
	other := t.TempDir()
	writeAddon(t, other, "SomeOtherFolder", "## Title: |cff00ff00DungeonJournal|r\n## Version: 2.0\n", nil)
	if st := Probe(other); !st.Found || st.Version != "2.0" {
		t.Errorf("a folder titled DungeonJournal: %+v", st)
	}
	none := t.TempDir()
	writeAddon(t, none, "Questie", "## Title: Questie\n## Version: 1\n", nil)
	if st := Probe(none); st.Found || !strings.Contains(st.Describe(), "Not installed") {
		t.Errorf("absent addon found: %+v", st)
	}
	if Probe(t.TempDir()).Found {
		t.Error("an empty game folder has the addon")
	}
}

func parsed(t *testing.T) *Index {
	t.Helper()
	ix, err := Parse(Probe(fixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	return ix
}

func TestEveryTableShapeParses(t *testing.T) {
	ix := parsed(t)
	d := ix.FindDungeon(0, "ember chasm")
	if d == nil || d.ID != 9001 || d.Entrance != "Cinder Plains" {
		t.Fatalf("dungeon = %+v", d)
	}
	// inline boss by id, inline table, a bare name, then the Bosses file's second boss by its order
	var names []string
	for _, b := range d.Bosses {
		names = append(names, b.Name)
	}
	if got := strings.Join(names, ","); got != "Cinder Lord,Ash Warden,Sootmother,Lava Hound" {
		t.Errorf("bosses in order = %s", got)
	}
	if got := ix.FindDungeon(0, "Chasm"); got != d {
		t.Error("alias from the dungeon table not found")
	}
	if got := ix.FindDungeon(0, "ECM"); got != d {
		t.Error("alias from the aliases file not found")
	}
	hv := ix.FindDungeon(0, "Hollow Vault")
	if hv == nil || hv.Entrance != "Dusk Marsh" || len(hv.Bosses) != 1 || len(hv.Bosses[0].Loot) != 2 {
		t.Errorf("name-keyed dungeon with shared loot: %+v", hv)
	}
	if lava := d.Bosses[3]; len(lava.Loot) != 1 || lava.Loot[0].ItemID != 5006 {
		t.Errorf("set-shaped loot: %+v", lava.Loot)
	}
}

func TestLootIsFilteredByClassAndSpec(t *testing.T) {
	d := parsed(t).FindDungeon(0, "Ember Chasm")
	ids := func(b Boss, class, spec string) (out []int) {
		for _, l := range b.LootFor(class, spec) {
			out = append(out, l.ItemID)
		}
		return
	}
	if got := ids(d.Bosses[1], "PRIEST", ""); len(got) != 2 || got[1] != 5002 {
		t.Errorf("priest sees %v", got)
	}
	if got := ids(d.Bosses[1], "WARRIOR", ""); len(got) != 2 || got[1] != 5003 {
		t.Errorf("warrior sees %v", got)
	}
	if got := ids(d.Bosses[0], "PRIEST", "Shadow Magic"); len(got) != 2 {
		t.Errorf("shadow priest sees %v", got)
	}
	if got := ids(d.Bosses[0], "PRIEST", "Discipline"); len(got) != 1 {
		t.Errorf("discipline priest sees %v", got)
	}
}

func TestQuestChainsAndBreadcrumbs(t *testing.T) {
	ix := parsed(t)
	var chain []string
	for _, q := range ix.Chain(8002) {
		chain = append(chain, q.Name)
	}
	if got := strings.Join(chain, ">"); got != "Embers Awake>Into the Chasm>The Lord Below" {
		t.Errorf("chain = %s", got)
	}
	if q := ix.Quest(8010); q == nil || len(q.Prev) != 1 || q.Prev[0] != 8002 || q.Level != 9 {
		t.Errorf("quest with a prerequisite field: %+v", q)
	}
	if q := ix.Quest(8001); q == nil || len(q.Breadcrumbs) != 1 || q.Breadcrumbs[0] != 8000 || q.Giver != "Rask" {
		t.Errorf("breadcrumb: %+v", q)
	}
	d := ix.FindDungeon(0, "Ember Chasm")
	pick := func(done ...int) (out []int) {
		set := map[int]bool{}
		for _, id := range done {
			set[id] = true
		}
		for _, q := range ix.Pickups(d, set, nil) {
			out = append(out, q.ID)
		}
		return
	}
	// the chain starts (8001; 8020 from the chain file's own dungeon tie) are offered, the later steps wait
	if got := pick(); !contains(got, 8001) || !contains(got, 8020) || contains(got, 8002) || contains(got, 8003) || contains(got, 8021) {
		t.Errorf("first pickups = %v", got)
	}
	if got := pick(8001); !contains(got, 8002) || contains(got, 8001) {
		t.Errorf("after the first quest: %v", got)
	}
}

func contains(l []int, n int) bool {
	for _, x := range l {
		if x == n {
			return true
		}
	}
	return false
}

func TestAnUnparseableFileIsSkippedAndToldOnce(t *testing.T) {
	game := t.TempDir()
	writeAddon(t, game, folderName, "## Title: DungeonJournal\n## Version: 8.8.8\n", map[string]string{"Bosses.lua": `FDJ.Bosses = { [1] = { name = "Broken" `})
	var told []string
	old := Skip
	Skip = func(m string) { told = append(told, m) }
	t.Cleanup(func() { Skip = old })
	for i := 0; i < 2; i++ {
		ix, err := Parse(Probe(game))
		if err != nil {
			t.Fatal(err)
		}
		if len(ix.Skipped) != 1 || ix.Skipped[0] != "Bosses.lua" || ix.FindDungeon(0, "Ember Chasm") == nil {
			t.Fatalf("skipped %v; the other files must still load", ix.Skipped)
		}
	}
	if len(told) != 1 || !strings.Contains(told[0], "Bosses.lua") {
		t.Errorf("told %v, want one line naming the file", told)
	}
}

func TestNothingReadableIsAnError(t *testing.T) {
	game := t.TempDir()
	junk := map[string]string{}
	for f := range fixtureFiles {
		junk[f] = "this is not a table {"
	}
	writeAddon(t, game, folderName, "## Title: DungeonJournal\n## Version: 7.7.7\n", junk)
	if _, err := Parse(Probe(game)); err == nil {
		t.Error("an install of unreadable files parsed")
	}
}

func TestCacheIsReusedUntilTheAddonChanges(t *testing.T) {
	cache := isolate(t)
	game := t.TempDir()
	writeAddon(t, game, folderName, tocText, nil)
	st := Probe(game)
	if _, err := Load(st); err != nil {
		t.Fatal(err)
	}
	cf := cacheFile(st)
	if !strings.HasPrefix(cf, cache) || !strings.Contains(cf, "9.0.1") {
		t.Fatalf("cache file %s is not under the cache folder, in a folder named for the version", cf)
	}
	// Reused: a marker written into the cache file comes back, so no re-read happened.
	cached := readCache(cf)
	if cached == nil {
		t.Fatal("nothing was cached")
	}
	cached.Dungeons[0].Name = "From The Cache"
	writeCache(cf, cached)
	setMemoIndex("", nil)
	got, _ := Load(st)
	if got.Dungeons[0].Name != "From The Cache" {
		t.Error("an unchanged addon was read again")
	}
	// A new version rebuilds, and the old version's folder is dropped.
	writeAddon(t, game, folderName, strings.Replace(tocText, "9.0.1", "9.0.2", 1), nil)
	st2 := Probe(game)
	setMemoIndex("", nil)
	got, err := Load(st2)
	if err != nil || got.Version != "9.0.2" || got.Dungeons[0].Name == "From The Cache" {
		t.Fatalf("version change: %+v %v", got, err)
	}
	if _, err := os.Stat(filepath.Dir(cf)); err == nil {
		t.Error("the old version's cache was kept")
	}
	// A changed data file (size and time) rebuilds too.
	setMemoIndex("", nil)
	before := cacheFile(st2)
	os.WriteFile(filepath.Join(st2.Dir, "Data", "QuestMaps.lua"), []byte(fixtureFiles["QuestMaps.lua"]+"\n-- more\n"), 0o644)
	os.Chtimes(filepath.Join(st2.Dir, "Data", "QuestMaps.lua"), time.Now(), time.Now().Add(time.Hour))
	if cacheFile(st2) == before {
		t.Error("a changed data file kept the same cache key")
	}
}

func TestRemovedAddonKeepsTheLastCacheMarked(t *testing.T) {
	isolate(t)
	game := t.TempDir()
	if ix, st := OpenGame(game); ix != nil || st.Found {
		t.Fatal("no addon and no cache must give nothing")
	}
	writeAddon(t, game, folderName, tocText, nil)
	if ix, _ := OpenGame(game); ix == nil || ix.Removed {
		t.Fatal("installed addon not read")
	}
	if err := os.RemoveAll(filepath.Join(game, "Interface")); err != nil {
		t.Fatal(err)
	}
	setMemoIndex("", nil)
	ix, st := OpenGame(game)
	if st.Found || ix == nil || !ix.Removed || ix.FindDungeon(0, "Ember Chasm") == nil {
		t.Errorf("after removal: found=%v index=%+v", st.Found, ix)
	}
}

func TestNilIndexAnswersAsAbsent(t *testing.T) {
	var ix *Index
	if ix.FindDungeon(1, "x") != nil || ix.Quest(1) != nil || ix.Chain(1) != nil || ix.Pickups(nil, nil, nil) != nil || ix.KeyString() != "" {
		t.Error("a nil index answered")
	}
}

// The cache is private to the PC: no digest, release, dataset or hosted code may name the cache folder or read the last cache.
func TestNothingPublishedReadsTheCache(t *testing.T) {
	for _, pkg := range []string{"digest", "release", "dataset", "hosted", "whatsnew"} {
		files, _ := filepath.Glob(filepath.Join("..", pkg, "*.go"))
		if len(files) == 0 {
			t.Fatalf("no sources found for %s", pkg)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, _ := os.ReadFile(f)
			for _, bad := range []string{"dungeonjournal.CacheDir", "dungeonjournal.LastCache", "dungeonjournal.Load", "dungeonjournal.OpenGame", "dungeonjournal.ForSavedVariables"} {
				if strings.Contains(string(b), bad) {
					t.Errorf("%s references %s", f, bad)
				}
			}
		}
	}
	// and nothing outside this package names the cache folder at all
	var users []string
	filepath.Walk(filepath.Join("..", "..", "internal"), func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") && !strings.Contains(p, "internal/dungeonjournal/") {
			if b, _ := os.ReadFile(p); strings.Contains(string(b), "dungeonjournal.CacheDir") {
				users = append(users, p)
			}
		}
		return nil
	})
	if len(users) > 0 {
		t.Errorf("the cache folder is named in %v", users)
	}
}
