package dataset

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/klauspost/compress/zstd"
)

const build = "1.60.1.71037"

var files = map[string]string{"items.parquet": "item bytes", "sub/spells.parquet": "spell bytes"}

func manifestFor(b string, files map[string]string) []byte {
	type table struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	}
	m := struct {
		Version string  `json:"dataset_version"`
		Build   string  `json:"game_build"`
		Tables  []table `json:"tables"`
	}{Version: "v1", Build: b}
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths) // map order is random; the served and archived manifests must be byte-identical
	for _, p := range paths {
		c := files[p]
		sum := sha256.Sum256([]byte(c))
		m.Tables = append(m.Tables, table{p, hex.EncodeToString(sum[:])})
	}
	data, _ := json.Marshal(m)
	return data
}

// archive makes a .tar.zst of `<b>/<name>` entries.
func archive(t *testing.T, b string, entries map[string]string) []byte {
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, c := range entries {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(c)), Typeflag: tar.TypeReg})
		tw.Write([]byte(c))
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func goodEntries(manifest []byte) map[string]string {
	e := map[string]string{build + "/manifest.json": string(manifest)}
	for p, c := range files {
		e[build+"/"+p] = c
	}
	return e
}

type fake struct {
	manifest, tarball []byte
	truncate          bool
	hits              atomic.Int64
}

func (f *fake) serve(t *testing.T) Store {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		switch {
		case strings.HasSuffix(r.URL.Path, "/latest"):
			fmt.Fprintf(w, `{"tag_name":"dataset-%s"}`, build)
		case strings.HasSuffix(r.URL.Path, "/releases"):
			fmt.Fprintf(w, `[{"tag_name":"dataset-1.59.0.1"},{"tag_name":"dataset-%s"}]`, build)
		case strings.HasSuffix(r.URL.Path, ".json"):
			w.Write(f.manifest)
		case strings.HasSuffix(r.URL.Path, ".tar.zst"):
			if f.truncate {
				w.Header().Set("Content-Length", fmt.Sprint(len(f.tarball)))
				w.Write(f.tarball[:len(f.tarball)/2])
				return
			}
			w.Write(f.tarball)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return Store{Root: filepath.Join(t.TempDir(), "cache"), ReleasesURL: srv.URL + "/dl", APIURL: srv.URL + "/api/releases"}
}

func newFake(t *testing.T) *fake {
	m := manifestFor(build, files)
	return &fake{manifest: m, tarball: archive(t, build, goodEntries(m))}
}

func TestEnsureDownloadAndOfflineReuse(t *testing.T) {
	f := newFake(t)
	st := f.serve(t)
	res, err := st.Ensure(context.Background(), "71037", false)
	if err != nil || !res.Downloaded || res.Build != build {
		t.Fatalf("first: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(res.Dir, "sub/spells.parquet")); string(b) != "spell bytes" {
		t.Fatalf("unpacked %q", b)
	}
	entries, _ := os.ReadDir(st.Root)
	if len(entries) != 1 {
		t.Fatalf("cache holds %v", entries)
	}
	hits := f.hits.Load()
	st.ReleasesURL, st.APIURL = "http://127.0.0.1:1", "http://127.0.0.1:1" // network gone
	for _, want := range []string{build, "71037", ""} {
		res, err := st.Ensure(context.Background(), want, false)
		if err != nil || res.Downloaded || res.Build != build || res.Offline != nil {
			t.Fatalf("offline %q: %+v %v", want, res, err)
		}
	}
	// an explicit update with the network down falls back to the cache and says why
	res, err = st.Ensure(context.Background(), "", true)
	if err != nil || res.Offline == nil || res.Build != build {
		t.Fatalf("update offline: %+v %v", res, err)
	}
	if f.hits.Load() != hits {
		t.Fatal("offline reuse touched the server")
	}
}

func TestEnsureFailures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, f *fake)
	}{
		{"hash mismatch", func(t *testing.T, f *fake) {
			e := goodEntries(f.manifest)
			e[build+"/items.parquet"] = "tampered!!"
			f.tarball = archive(t, build, e)
		}},
		{"interrupted download", func(_ *testing.T, f *fake) { f.truncate = true }},
		{"unlisted file", func(t *testing.T, f *fake) {
			e := goodEntries(f.manifest)
			e[build+"/extra.bin"] = "x"
			f.tarball = archive(t, build, e)
		}},
		{"path traversal", func(t *testing.T, f *fake) {
			e := goodEntries(f.manifest)
			e[build+"/../evil"] = "x"
			f.tarball = archive(t, build, e)
		}},
		{"missing file", func(t *testing.T, f *fake) {
			e := goodEntries(f.manifest)
			delete(e, build+"/items.parquet")
			f.tarball = archive(t, build, e)
		}},
		{"manifest differs", func(t *testing.T, f *fake) {
			e := goodEntries(f.manifest)
			e[build+"/manifest.json"] += " "
			f.tarball = archive(t, build, e)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(t)
			c.mutate(t, f)
			st := f.serve(t)
			if _, err := st.Ensure(context.Background(), build, false); err == nil {
				t.Fatal("expected a refusal")
			}
			entries, _ := os.ReadDir(st.Root)
			if len(entries) != 0 {
				t.Fatalf("cache touched: %v", entries)
			}
		})
	}
}

func TestFailedUpdateKeepsCache(t *testing.T) {
	f := newFake(t)
	st := f.serve(t)
	if _, err := st.Ensure(context.Background(), build, false); err != nil {
		t.Fatal(err)
	}
	// corrupt the cache, then serve a tampered archive: the bad cache is not replaced by it
	os.WriteFile(filepath.Join(st.Dir(build), "items.parquet"), []byte("rot"), 0o644)
	e := goodEntries(f.manifest)
	e[build+"/items.parquet"] = "tampered!!"
	f.tarball = archive(t, build, e)
	if _, err := st.Ensure(context.Background(), build, false); err == nil {
		t.Fatal("expected refusal")
	}
	if b, _ := os.ReadFile(filepath.Join(st.Dir(build), "items.parquet")); string(b) != "rot" {
		t.Fatalf("cache replaced: %q", b)
	}
	if good, bad := st.Cached(); len(good) != 0 || len(bad) != 1 {
		t.Fatalf("cached %v %v", good, bad)
	}
}

func TestMatches(t *testing.T) {
	for _, c := range []struct {
		game, ver, build string
		want             bool
	}{
		{"1.60.1.71037", "1.60.1", "71037", true},
		{"1.60.1.71037", "", "71037", true},
		{"1.60.1.71037", "1.60.1", "71038", false},
		{"1.60.1.71037", "1.60.1", "1037", false},
		{"1.60.1.71037", "", "", false},
		{"71037", "", "71037", true},
	} {
		if got := Matches(c.game, c.ver, c.build); got != c.want {
			t.Errorf("Matches(%q,%q,%q)=%v", c.game, c.ver, c.build, got)
		}
	}
}

func TestBuildOrder(t *testing.T) {
	if !buildLess("1.9.0.1", "1.10.0.1") || buildLess("1.60.1.71037", "1.60.1.71037") {
		t.Fatal("numeric order")
	}
	if pick([]string{"1.60.1.2", "1.60.1.1"}, "1") != "1.60.1.1" || pick([]string{"2.0.0.5"}, "") != "2.0.0.5" {
		t.Fatal("pick")
	}
}

// multiRepo serves releases for the given builds.
func multiRepo(t *testing.T, builds ...string) Store {
	arch := map[string][]byte{}
	var tags []string
	for _, b := range builds {
		m := manifestFor(b, files)
		e := map[string]string{b + "/manifest.json": string(m)}
		for p, c := range files {
			e[b+"/"+p] = c
		}
		arch[b] = archive(t, b, e)
		tags = append(tags, fmt.Sprintf(`{"tag_name":"dataset-%s"}`, b))
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for b, a := range arch {
			if strings.Contains(r.URL.Path, "dataset-"+b+"/") {
				if strings.HasSuffix(r.URL.Path, ".json") {
					w.Write(manifestFor(b, files))
				} else {
					w.Write(a)
				}
				return
			}
		}
		if strings.HasSuffix(r.URL.Path, "/releases") {
			fmt.Fprintf(w, "[%s]", strings.Join(tags, ","))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return Store{Root: filepath.Join(t.TempDir(), "cache"), ReleasesURL: srv.URL + "/dl", APIURL: srv.URL + "/api/releases"}
}

func TestSyncSwitchesToGameBuild(t *testing.T) {
	st := multiRepo(t, "1.60.1.71091", "1.60.1.71139")
	if _, err := st.Ensure(context.Background(), "1.60.1.71091", false); err != nil {
		t.Fatal(err)
	}
	r, err := st.Sync(context.Background(), "71139")
	if err != nil || r.Build != "1.60.1.71139" || !r.Updated || r.Missing {
		t.Fatalf("sync = %+v, %v", r, err)
	}
	if good, _ := st.Cached(); len(good) != 2 {
		t.Errorf("old dataset not kept for go-back: %v", good)
	}
}

func TestSyncMissingGameBuildKeepsOlder(t *testing.T) {
	st := multiRepo(t, "1.60.1.71091", "1.60.1.71200")
	r, err := st.Sync(context.Background(), "71139")
	if err != nil || r.Build != "1.60.1.71091" || !r.Missing {
		t.Fatalf("sync = %+v, %v", r, err)
	}
	if good, _ := st.Cached(); len(good) != 1 || good[0] != "1.60.1.71091" {
		t.Errorf("cache = %v (a newer-than-game build must not be fetched)", good)
	}
}

func TestBuildNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"71139", "71091", true}, {"71091", "71139", false}, {"71091", "71091", false}, {"1.60.1.71139", "", true}, {"", "1", false}} {
		if got := BuildNewer(c.a, c.b); got != c.want {
			t.Errorf("BuildNewer(%q,%q)=%v", c.a, c.b, got)
		}
	}
}

// With no dataset for the game's build, Ensure answers with the newest older one: cached first, else
// the newest published older release, and says it is a fallback.
func TestEnsureFallsBackToNewestOlder(t *testing.T) {
	st := multiRepo(t, "1.60.1.71139")
	if _, err := st.Ensure(context.Background(), "71139", false); err != nil {
		t.Fatal(err)
	}
	res, err := st.Ensure(context.Background(), "71309", false)
	if err != nil || !res.Fallback || res.Build != "1.60.1.71139" || res.Downloaded {
		t.Fatalf("cached fallback: %+v %v", res, err)
	}
	st.ReleasesURL, st.APIURL = "http://127.0.0.1:1", "http://127.0.0.1:1" // and with the network gone
	if res, err = st.Ensure(context.Background(), "71309", false); err != nil || !res.Fallback || res.Build != "1.60.1.71139" {
		t.Fatalf("offline fallback: %+v %v", res, err)
	}
	pub := multiRepo(t, "1.60.1.71091", "1.60.1.71139", "1.60.1.71400") // nothing cached: the newest not past the game
	res, err = pub.Ensure(context.Background(), "71309", false)
	if err != nil || !res.Fallback || !res.Downloaded || res.Build != "1.60.1.71139" {
		t.Fatalf("published fallback: %+v %v", res, err)
	}
	if _, err := multiRepo(t).Ensure(context.Background(), "71309", false); !errors.Is(err, ErrNoDataset) {
		t.Fatalf("nothing anywhere: %v", err)
	}
}

func TestMismatchNotice(t *testing.T) {
	if got := MismatchNotice("1.60.1.71139", "1.60.1", "71309"); got != "Dataset is build 1.60.1.71139, game is 71309; advice may miss changes from the patch" {
		t.Errorf("notice %q", got)
	}
	if MismatchNotice("1.60.1.71139", "1.60.1", "71139") != "" || MismatchNotice("", "", "71139") != "" || MismatchNotice("1.60.1.71139", "", "") != "" {
		t.Error("a matching or unknown build has no notice")
	}
}

// republished makes a fake whose served dataset differs from the first one.
func republished(t *testing.T, f *fake) {
	nf := map[string]string{"items.parquet": "new item bytes", "sub/spells.parquet": "spell bytes"}
	f.manifest = manifestFor(build, nf)
	e := map[string]string{build + "/manifest.json": string(f.manifest)}
	for p, c := range nf {
		e[build+"/"+p] = c
	}
	f.tarball = archive(t, build, e)
}

// An update puts the new revision in a fresh sibling directory and switches a pointer: the live
// directory is never renamed, and when something holds it (here: it cannot be removed) the switch
// still succeeds and the held directory is cleaned up by a later prune.
func TestRefreshNeverRenamesLiveDirectory(t *testing.T) {
	if os.Getuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("needs a directory that cannot be emptied")
	}
	f := newFake(t)
	st := f.serve(t)
	if _, err := st.Ensure(context.Background(), build, false); err != nil {
		t.Fatal(err)
	}
	live := st.Dir(build)
	held := filepath.Join(live, "sub")
	if err := os.Chmod(held, 0o500); err != nil { // its files cannot be unlinked
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(held, 0o755) })
	republished(t, f)
	b, updated, err := st.Refresh(context.Background(), build)
	if err != nil || !updated || b != build {
		t.Fatalf("refresh: %q %v %v", b, updated, err)
	}
	if got, _ := os.ReadFile(filepath.Join(st.Dir(build), "items.parquet")); string(got) != "new item bytes" || st.Dir(build) == live {
		t.Fatalf("not switched: %q %s", got, st.Dir(build))
	}
	if BuildOf(st.Dir(build)) != build {
		t.Errorf("BuildOf(%s)", st.Dir(build))
	}
	if _, err := os.Stat(held); err != nil {
		t.Fatalf("the held directory was renamed or removed: %v", err)
	}
	if good, bad := st.Cached(); len(good) != 1 || len(bad) != 0 {
		t.Fatalf("cached %v %v", good, bad)
	}
	os.Chmod(held, 0o755) // released
	st.Prune()
	if _, err := os.Stat(live); !os.IsNotExist(err) {
		t.Errorf("old directory left after the prune: %v", err)
	}
	if good, _ := st.Cached(); len(good) != 1 || good[0] != build {
		t.Errorf("cached after prune %v", good)
	}
}

// A second update replaces the first revision too, and nothing but the current directory stays.
func TestRefreshTwiceLeavesOneDirectory(t *testing.T) {
	f := newFake(t)
	st := f.serve(t)
	if _, err := st.Ensure(context.Background(), build, false); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"second", "third"} {
		nf := map[string]string{"items.parquet": c, "sub/spells.parquet": "spell bytes"}
		f.manifest = manifestFor(build, nf)
		e := map[string]string{build + "/manifest.json": string(f.manifest)}
		for p, v := range nf {
			e[build+"/"+p] = v
		}
		f.tarball = archive(t, build, e)
		if _, up, err := st.Refresh(context.Background(), build); err != nil || !up {
			t.Fatalf("%s: %v %v", c, up, err)
		}
	}
	var dirs []string
	entries, _ := os.ReadDir(st.Root)
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) != 1 || dirs[0] != filepath.Base(st.Dir(build)) {
		t.Fatalf("cache holds %v", dirs)
	}
	if got, _ := os.ReadFile(filepath.Join(st.Dir(build), "items.parquet")); string(got) != "third" {
		t.Fatalf("items %q", got)
	}
}

// The data repository also publishes questie-forever-* releases: the newest dataset is found among them,
// not taken from whichever release came out last.
func TestResolveNewestIgnoresOtherReleases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"tag_name":"questie-forever-1.1.11"},{"tag_name":"dataset-1.60.1.71309"},{"tag_name":"dataset-1.60.1.71139"}]`)
	}))
	defer srv.Close()
	got, err := Store{APIURL: srv.URL}.resolve(context.Background(), "")
	if err != nil || got != "1.60.1.71309" {
		t.Fatalf("got %q %v", got, err)
	}
}
