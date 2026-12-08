package questiedata

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

// A synthetic release: the store only hashes files, so the "tables" are invented bytes.
type fakeRelease struct {
	version  string
	files    map[string][]byte // as listed in the manifest
	manifest []byte
	archive  []byte
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// makeRelease builds one version's release; tamper gives a file other bytes than its manifest hash was taken from.
func makeRelease(t *testing.T, version, tag string, tamper map[string]string) fakeRelease {
	t.Helper()
	r := fakeRelease{version: version, files: map[string][]byte{}}
	m := Manifest{Name: "questie-forever", Version: version, License: License, Created: tag}
	for _, n := range append(append([]string{}, RequiredTables...), "LICENSE", "NOTICE") {
		body := []byte(n + " of " + version + " " + tag)
		r.files[n] = body
		f := File{n, sum(body)}
		if strings.HasSuffix(n, ".parquet") {
			m.Tables = append(m.Tables, f)
		} else {
			m.Files = append(m.Files, f)
		}
		if other, ok := tamper[n]; ok {
			r.files[n] = []byte(other)
		}
	}
	r.manifest, _ = json.Marshal(m)
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	put := func(name string, body []byte) {
		tw.WriteHeader(&tar.Header{Name: TagPrefix + version + "/" + name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write(body)
	}
	for n, b := range r.files {
		put(n, b)
	}
	put("manifest.json", r.manifest)
	tw.Close()
	zw.Close()
	r.archive = buf.Bytes()
	return r
}

// serve publishes the releases (newest first, as the API lists them) plus some tags that are not ours.
func serve(t *testing.T, rs ...fakeRelease) Store {
	t.Helper()
	mux := http.NewServeMux()
	var tags []string
	for _, r := range rs {
		tags = append(tags, fmt.Sprintf(`{"tag_name":%q}`, TagPrefix+r.version))
		mux.HandleFunc("/dl/download/"+TagPrefix+r.version+"/manifest.json", func(w http.ResponseWriter, _ *http.Request) { w.Write(r.manifest) })
		mux.HandleFunc("/dl/download/"+TagPrefix+r.version+"/"+TagPrefix+r.version+".tar.zst", func(w http.ResponseWriter, _ *http.Request) { w.Write(r.archive) })
	}
	tags = append(tags, `{"tag_name":"dataset-1.60.1.71309"}`, `{"tag_name":"questie-forever-9.9.9","draft":true}`, `{"tag_name":"questie-forever-preview"}`)
	mux.HandleFunc("/api", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintf(w, "[%s]", strings.Join(tags, ",")) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return Store{Root: filepath.Join(t.TempDir(), "questie"), APIURL: srv.URL + "/api", ReleasesURL: srv.URL + "/dl"}
}

func TestSyncInstallsNewestAndSkipsOtherTags(t *testing.T) {
	st := serve(t, makeRelease(t, "1.1.9", "a", nil), makeRelease(t, "1.1.11", "b", nil), makeRelease(t, "1.1.10", "c", nil))
	res, err := st.Sync(context.Background())
	if err != nil || res.Version != "1.1.11" || !res.Updated {
		t.Fatalf("sync %+v %v", res, err)
	}
	c, ok := st.Current()
	if !ok || c.Version != "1.1.11" || c.Dir != filepath.Join(st.Root, "1.1.11") {
		t.Fatalf("current %+v %v", c, ok)
	}
	if res, err = st.Sync(context.Background()); err != nil || res.Updated {
		t.Fatalf("a second sync with nothing new: %+v %v", res, err)
	}
}

func TestBadSHAKeepsPreviousCopy(t *testing.T) {
	good := makeRelease(t, "1.1.10", "a", nil)
	bad := makeRelease(t, "1.1.11", "b", map[string]string{"quests.parquet": "changed after the manifest was made"})
	st := serve(t, good)
	if _, err := st.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	st2 := serve(t, bad, good)
	st2.Root = st.Root
	if _, err := st2.Sync(context.Background()); err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("a changed table was accepted: %v", err)
	}
	if c, ok := st.Current(); !ok || c.Version != "1.1.10" {
		t.Fatalf("the last good copy is gone: %+v %v", c, ok)
	}
	if left, _ := filepath.Glob(filepath.Join(st.Root, ".download-*")); len(left) != 0 {
		t.Fatalf("leftovers %v", left)
	}
	if _, err := os.Stat(filepath.Join(st.Root, "1.1.11")); err == nil {
		t.Fatal("the bad copy was installed")
	}
}

func TestRepublishSwitchesPointerAndKeepsTwoCopies(t *testing.T) {
	st := serve(t, makeRelease(t, "1.1.9", "a", nil))
	st.Sync(context.Background())
	st = serveAt(t, st.Root, makeRelease(t, "1.1.10", "b", nil))
	st.Sync(context.Background())
	st = serveAt(t, st.Root, makeRelease(t, "1.1.10", "republished", nil))
	if res, err := st.Sync(context.Background()); err != nil || !res.Updated {
		t.Fatalf("republish: %+v %v", res, err)
	}
	c, _ := st.Current()
	if !strings.Contains(filepath.Base(c.Dir), "1.1.10.rev-") || c.Manifest.Created != "republished" {
		t.Fatalf("not switched through the pointer: %+v", c)
	}
	st = serveAt(t, st.Root, makeRelease(t, "1.1.11", "d", nil))
	st.Sync(context.Background())
	if got := st.versions(); strings.Join(got, " ") != "1.1.11 1.1.10" {
		t.Fatalf("copies kept: %v", got)
	}
}

func serveAt(t *testing.T, root string, rs ...fakeRelease) Store {
	st := serve(t, rs...)
	st.Root = root
	return st
}

func TestUnsafeArchiveRefused(t *testing.T) {
	r := makeRelease(t, "1.1.11", "a", nil)
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: TagPrefix + "1.1.11/../evil", Mode: 0o644, Size: 1, Typeflag: tar.TypeReg})
	tw.Write([]byte("x"))
	tw.Close()
	zw.Close()
	r.archive = buf.Bytes()
	st := serve(t, r)
	if _, err := st.Sync(context.Background()); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("got %v", err)
	}
	if _, ok := st.Current(); ok {
		t.Fatal("a refused archive was installed")
	}
}

func TestManifestChecks(t *testing.T) {
	good := makeRelease(t, "1.1.11", "a", nil)
	if _, err := ParseManifest(good.manifest); err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(string) string{
		"other licence": func(s string) string { return strings.Replace(s, `"GPL-3.0"`, `"MIT"`, 1) },
		"no NOTICE":     func(s string) string { return strings.Replace(s, `"NOTICE"`, `"NOTES"`, 1) },
		"bad version":   func(s string) string { return strings.Replace(s, `"1.1.11"`, `"preview"`, 1) },
		"unsafe path":   func(s string) string { return strings.Replace(s, `"LICENSE"`, `"../LICENSE"`, 1) },
	} {
		if _, err := ParseManifest([]byte(edit(string(good.manifest)))); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestCompare(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"1.1.11", "1.1.9", 1}, {"1.1.9", "1.1.11", -1}, {"v1.1.11", "1.1.11", 0}, {"1.2.0", "1.1.99", 1}, {"unknown", "1.1.11", 0}} {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%q,%q) = %d", c.a, c.b, got)
		}
	}
}
