package questie

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/questiedata"
	"github.com/parquet-go/parquet-go"
)

// The same invented world twice: as a QuestieDB install's baked rows and as the downloaded copy's tables.

type fq struct {
	id            int
	name          string
	level         int
	start, finish int
}

var sourceQuests = []fq{{1, "Logged Task", 9, 100, 100}, {2, "Gather Kelp", 9, 100, 100}, {8, "Far Away", 9, 103, 103}}

func sourceRows() []row {
	var r []row
	for _, q := range sourceQuests {
		r = append(r, row{"Quest", q.id, "S", map[int]any{1: q.name, 4: q.level - 1, 5: q.level, 17: 901}},
			row{"Quest", q.id, "2", []any{[]any{q.start}}}, row{"Quest", q.id, "3", []any{[]any{q.finish}}})
	}
	r = append(r,
		row{"Quest", 1, "10", []any{[]any{[]any{200, nil, 0}}}},   // a kill objective
		row{"Quest", 2, "10", []any{nil, nil, []any{[]any{401}}}}, // an item objective
		row{"Quest", 2, "13", []any{99}},                          // needs quest 99
		row{"Npc", 100, "S", map[int]any{1: "Elder Mira", 14: "Elder"}},
		row{"Npc", 100, "7", map[int]any{902: []any{[]any{50.5, 60.5}}, 901: []any{[]any{10.0, 10.0}, []any{33.3, 48.17}}}},
		row{"Npc", 103, "S", map[int]any{1: "Distant Hermit"}},
		row{"Npc", 103, "7", map[int]any{903: []any{[]any{20.0, 20.0}}}},
		row{"Npc", 104, "S", map[int]any{1: "Herb Teacher", 14: "Herbalism Trainer", 15: 16}}, // no quest names it
		row{"Npc", 104, "7", map[int]any{901: []any{[]any{70.0, 70.0}}}},
		row{"Npc", 200, "S", map[int]any{1: "Reef Crab", 5: 12, 6: 1}},
		row{"Npc", 200, "7", map[int]any{902: []any{[]any{70.0, 30.0}}}},
		row{"Object", 300, "S", map[int]any{1: "Copper Vein"}},
		row{"Object", 300, "4", map[int]any{901: []any{[]any{44.0, 55.0}}}},
		row{"Item", 400, "S", map[int]any{1: "Copper Ore", 10: 5}},
		row{"Item", 400, "3", []any{300}},
		row{"Item", 401, "S", map[int]any{1: "Kelp Frond"}},
		row{"Item", 401, "2", []any{200}})
	return r
}

func sp(area int32, x, y float32) tSpawn { return tSpawn{area, x, y} }

func sourceTables() (quests []tQuest, npcs []tNPC, objects []tObject, items []tItem, areas []tArea, bits []tFlagBit) {
	for _, q := range sourceQuests {
		z := int32(901)
		quests = append(quests, tQuest{ID: int32(q.id), Name: q.name, QuestLevel: int32(q.level), RequiredLevel: int32(q.level - 1), ZoneOrSort: &z,
			StarterNPCs: []int32{int32(q.start)}, EnderNPCs: []int32{int32(q.finish)}})
	}
	quests[0].ObjectiveNPCs = []int32{200}
	quests[1].ObjectiveItems = []int32{401}
	quests[1].PreQuestSingle = []int32{99}
	npcs = []tNPC{
		{ID: 100, Name: "Elder Mira", SubName: "Elder", Spawns: []tSpawn{sp(901, 10, 10), sp(901, 33.3, 48.17), sp(902, 50.5, 60.5)}},
		{ID: 103, Name: "Distant Hermit", Spawns: []tSpawn{sp(903, 20, 20)}},
		{ID: 104, Name: "Herb Teacher", SubName: "Herbalism Trainer", NPCFlags: 16, Spawns: []tSpawn{sp(901, 70, 70)}},
		{ID: 200, Name: "Reef Crab", MaxLevel: 12, Rank: 1, Spawns: []tSpawn{sp(902, 70, 30)}},
	}
	objects = []tObject{{ID: 300, Name: "Copper Vein", Spawns: []tSpawn{sp(901, 44, 55)}}}
	five := int32(5)
	items = []tItem{{ID: 400, Name: "Copper Ore", RequiredLevel: &five, ObjectDrops: []int32{300}}, {ID: 401, Name: "Kelp Frond", NPCDrops: []int32{200}}}
	u1, u2 := int32(7001), int32(7002)
	areas = []tArea{{AreaID: 5}, {AreaID: 901, UIMapID: &u1, Zone: "Testisle"}, {AreaID: 902, UIMapID: &u1, Zone: "Testisle", SubZone: "Kelp Cove"}, {AreaID: 903, UIMapID: &u2, Zone: "Farland"}}
	for name, bit := range classicFlagBits {
		bits = append(bits, tFlagBit{name, int64(bit)})
	}
	return
}

func writeTable[T any](t *testing.T, dir, name string, rows []T) string {
	t.Helper()
	p := filepath.Join(dir, name+".parquet")
	if err := parquet.WriteFile(p, rows); err != nil {
		t.Fatal(err)
	}
	return p
}

// downloadedCopy writes a copy of the invented tables as the cache holds it: Root/<version> with a manifest.
func downloadedCopy(t *testing.T, root, version string) string {
	t.Helper()
	dir := filepath.Join(root, version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	q, n, o, i, a, b := sourceTables()
	paths := []string{writeTable(t, dir, "quests", q), writeTable(t, dir, "npcs", n), writeTable(t, dir, "objects", o),
		writeTable(t, dir, "items", i), writeTable(t, dir, "areas", a), writeTable(t, dir, "npc_flag_bits", b)}
	for _, f := range []string{"LICENSE", "NOTICE"} {
		p := filepath.Join(dir, f)
		os.WriteFile(p, []byte(f+" of the invented copy"), 0o644)
		paths = append(paths, p)
	}
	m := questiedata.Manifest{Name: "questie-forever", Version: version, License: questiedata.License, Created: "2026-12-07T00:00:00Z"}
	for _, p := range paths {
		body, _ := os.ReadFile(p)
		h := sha256.Sum256(body)
		f := questiedata.File{Path: filepath.Base(p), SHA256: hex.EncodeToString(h[:])}
		if strings.HasSuffix(p, ".parquet") {
			m.Tables = append(m.Tables, f)
		} else {
			m.Files = append(m.Files, f)
		}
	}
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// withDownload points the downloaded-copy cache at a temp folder holding version, "" for none.
func withDownload(t *testing.T, version string) {
	t.Helper()
	root := t.TempDir()
	if version != "" {
		downloadedCopy(t, root, version)
	}
	DownloadRoot = func() string { return root }
	t.Cleanup(func() { DownloadRoot = func() string { return "" } })
}

func localInstall(t *testing.T, version, contract string) string {
	t.Helper()
	hdr := strings.Replace(strings.Replace(header, "9.9.9", version, 1), "Contract-Version: 4", "Contract-Version: "+contract, 1)
	return install(t, hdr, sourceRows())
}

func TestNoLocalInstallUsesTheDownload(t *testing.T) {
	game := t.TempDir() // no Interface/AddOns at all
	CacheDir = func() string { return filepath.Join(game, "cache") }
	withDownload(t, "1.1.11")
	ix, c := Open(game)
	if ix == nil || c.Source != SourceDownload || c.Version != "1.1.11" {
		t.Fatalf("choice %+v", c)
	}
	if ok, text := c.Describe(); !ok || text != "Quest data: QuestieDB 1.1.11 (downloaded)" {
		t.Fatalf("%v %q", ok, text)
	}
	if giver, ok := ix.Npcs[100]; !ok || giver.Name != "Elder Mira" {
		t.Fatalf("no quest giver in the downloaded index: %+v", giver)
	}
}

func TestNewerLocalInstallWins(t *testing.T) {
	for _, local := range []string{"1.1.11", "1.1.12"} { // the same version, and a newer one
		game := localInstall(t, local, "4")
		withDownload(t, "1.1.11")
		ix, c := Open(game)
		if ix == nil || c.Source != SourceLocal {
			t.Fatalf("local %s: %+v", local, c)
		}
		if _, text := c.Describe(); text != "Quest data: QuestieDB "+local+" (your Questie install)" {
			t.Fatalf("%q", text)
		}
	}
	game := localInstall(t, "1.1.9", "4") // an older one loses
	withDownload(t, "1.1.11")
	if _, c := Open(game); c.Source != SourceDownload || c.Skipped != "older" {
		t.Fatalf("older local: %+v", c)
	}
}

// brokenInstall is an install of the given contract whose rows do not decode.
func brokenInstall(t *testing.T, version, contract string) string {
	t.Helper()
	game := localInstall(t, version, contract)
	hdr := strings.Replace(strings.Replace(header, "9.9.9", version, 1), "Contract-Version: 4", "Contract-Version: "+contract, 1)
	garbage := "## X-Quest-1-S: !!not base64!!\n## X-Quest-2-S: !!not base64!!\n"
	p := filepath.Join(game, "Interface", "AddOns", "QuestieDB", "QuestieDB_Forever.toc")
	if err := os.WriteFile(p, []byte(hdr+garbage), 0o644); err != nil {
		t.Fatal(err)
	}
	return game
}

func TestUnreadableLocalInstallFallsBackToTheDownload(t *testing.T) {
	game := brokenInstall(t, "1.1.12", "7") // a newer contract whose storage does not decode
	withDownload(t, "1.1.11")
	ix, c := Open(game)
	if ix == nil || c.Source != SourceDownload || c.Skipped != "unreadable" {
		t.Fatalf("choice %+v", c)
	}
	sv := filepath.Join(game, "WTF", "Account", "A", "SavedVariables", "ForeverScribe.lua")
	if got := ForSavedVariables(sv); got == nil || Problem(sv) != "" {
		t.Fatalf("the notice-and-empty path was taken: index %v, problem %q", got != nil, Problem(sv))
	}
	if _, text := c.Describe(); !strings.Contains(text, "downloaded; your QuestieDB 1.1.12 could not be read (contract 7 decoded badly") {
		t.Fatalf("%q", text)
	}
	if _, text := Choose(game).Describe(); !strings.Contains(text, "could not be read") {
		t.Fatalf("Setup says %q", text)
	}
	withDownload(t, "") // and with no download either, the old notice stays
	if ix, c := Open(game); ix != nil || c.Source != "" {
		t.Fatalf("%+v", c)
	}
}

func TestNewerContractThatDecodesIsUsedAndFlagged(t *testing.T) {
	game := localInstall(t, "1.1.14", "7")
	withDownload(t, "1.1.11")
	const want = "Quest data: QuestieDB 1.1.14 (your Questie install, newer format than this app knows: checked OK)"
	if ok, text := Choose(game).Describe(); !ok || text != want {
		t.Fatalf("Setup says %q", text)
	}
	ix, c := Open(game)
	if ix == nil || c.Source != SourceLocal || !c.Local.Newer {
		t.Fatalf("choice %+v", c)
	}
	var heard []string
	OnSource = func(s string) { heard = append(heard, s) }
	t.Cleanup(func() { OnSource = nil })
	sv := filepath.Join(game, "WTF", "Account", "A", "SavedVariables", "ForeverScribe.lua")
	for range 2 {
		ForSavedVariables(sv)
	}
	if len(heard) != 1 || heard[0] != want {
		t.Fatalf("heard %q", heard)
	}
	if _, c := Open(localInstall(t, "1.1.6", "6")); c.Local.Newer {
		t.Fatal("contract 6 is flagged as newer than known")
	}
}

// An older local install that decodes still beats no data at all.
func TestOlderLocalInstallBeatsNoData(t *testing.T) {
	game := localInstall(t, "1.1.9", "6")
	withDownload(t, "")
	if ix, c := Open(game); ix == nil || c.Source != SourceLocal {
		t.Fatalf("%+v", c)
	}
}

func TestSourceChoiceIsLoggedOncePerChange(t *testing.T) {
	game := localInstall(t, "1.1.9", "4")
	withDownload(t, "1.1.11")
	sv := filepath.Join(game, "WTF", "Account", "A", "SavedVariables", "ForeverScribe.lua")
	var heard []string
	OnSource = func(s string) { heard = append(heard, s) }
	t.Cleanup(func() { OnSource = nil })
	for range 3 {
		ForSavedVariables(sv)
	}
	if len(heard) != 1 || !strings.Contains(heard[0], "(downloaded; your QuestieDB 1.1.9 is older)") {
		t.Fatalf("heard %q", heard)
	}
}

// The index built from the downloaded tables equals the one read from the install's rows.
func TestIndexFromBothSourcesIsEqual(t *testing.T) {
	local, st := OpenGame(localInstall(t, "1.1.11", "4"))
	if local == nil {
		t.Fatalf("local not readable: %+v", st)
	}
	dir := downloadedCopy(t, t.TempDir(), "1.1.11")
	down, err := ParseTables(dir, "1.1.11")
	if err != nil {
		t.Fatal(err)
	}
	same := func(name string, a, b any) {
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s differ:\n local    %+v\n download %+v", name, a, b)
		}
	}
	same("Quests", local.Quests, down.Quests)
	same("Npcs", local.Npcs, down.Npcs)
	same("Objects", local.Objects, down.Objects)
	same("Items", local.Items, down.Items)
	same("Areas", local.Areas, down.Areas)
	same("Nodes", local.Nodes, down.Nodes)
	if local.DB != down.DB || len(down.Npcs) != 4 || len(down.Nodes) != 1 || len(down.Services("trainer")) != 1 {
		t.Errorf("DB %q/%q, %d npcs, %d nodes, %d trainers", local.DB, down.DB, len(down.Npcs), len(down.Nodes), len(down.Services("trainer")))
	}
}

func TestDownloadedIndexIsCachedByVersion(t *testing.T) {
	game := t.TempDir()
	CacheDir = func() string { return filepath.Join(game, "cache") }
	withDownload(t, "1.1.11")
	c, _ := downloaded()
	first, err := LoadDownload(c)
	if err != nil {
		t.Fatal(err)
	}
	if files, _ := filepath.Glob(filepath.Join(CacheDir(), "download-*.gob")); len(files) != 1 {
		t.Fatalf("cache files %v", files)
	}
	memo.Lock()
	memo.files = nil // as after a restart: the file answers
	memo.Unlock()
	again, err := LoadDownload(c)
	if err != nil || !reflect.DeepEqual(first.Quests, again.Quests) {
		t.Fatalf("cached copy differs: %v", err)
	}
	if downloadCacheFile(c) == downloadCacheFile(questiedata.Copy{Version: "1.1.12", ManifestSHA: c.ManifestSHA}) {
		t.Fatal("the cache key ignores the version")
	}
}
