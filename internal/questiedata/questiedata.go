// Package questiedata finds, downloads, verifies and caches the published copy of QuestieDB's data for
// WoW: Forever, so the advisor has quest data when the player has no (or an older, or an unreadable)
// QuestieDB of their own.
//
// The copy is the data repository's `questie-forever-<QuestieDB version>` release: Parquet tables, a
// manifest with a sha256 for every file, and the GPL v3 LICENSE and NOTICE. It is a separate GPL-3.0
// work from the dataset (`dataset-<build>` releases). The app is MIT and only downloads and reads it at
// runtime: nothing here, and nothing in the repository or the binary, embeds that data.
//
// A copy is cached at `<root>/<version>`; the cache only ever holds directories whose every file matched
// the manifest's sha256 when they were put there, and a failed download leaves the previous copy alone.
package questiedata

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultReleasesURL = "https://github.com/WoW-Companion/data/releases"
	DefaultAPIURL      = "https://api.github.com/repos/WoW-Companion/data/releases"

	// TagPrefix starts the tag of every release of this copy.
	TagPrefix = "questie-forever-"
	// ManifestAsset is the release's loose manifest; the archive is `questie-forever-<version>.tar.zst`.
	ManifestAsset = "manifest.json"
	// License is the only licence a manifest may carry.
	License = "GPL-3.0"

	maxManifest = 8 << 20
	maxArchive  = 256 << 20 // compressed bytes read for one release
	maxUnpacked = 2 << 30
	pageSize    = 100
	maxPages    = 5
	keepCopies  = 2 // the newest copies kept in the cache: the current one and its fallback
)

// Tables a release must hold for the reader to build an index.
var RequiredTables = []string{"quests.parquet", "npcs.parquet", "objects.parquet", "items.parquet", "areas.parquet", "npc_flag_bits.parquet"}

// ErrNone means no verified copy is cached and none could be downloaded.
var ErrNone = errors.New("no quest data available")

var versionRE = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// File is one file a manifest lists, with its sha256.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Manifest is the part of a release's manifest.json the loader checks and shows.
type Manifest struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	License  string `json:"license"`
	Created  string `json:"created"`
	Upstream struct {
		Tag       string `json:"tag"`
		SourceURL string `json:"source_url"`
		Authors   string `json:"authors"`
	} `json:"upstream"`
	Tables []File `json:"tables"`
	Files  []File `json:"files"`
}

// Copy is one verified copy in the cache.
type Copy struct {
	Version  string
	Dir      string
	Manifest Manifest
	// ManifestSHA is the sha256 of the copy's manifest.json: it changes when the release is republished.
	ManifestSHA string
	raw         []byte
}

// Store downloads into and reads from one cache root.
type Store struct {
	Root        string       // cache root; each copy is Root/<version>
	ReleasesURL string       // download base, default DefaultReleasesURL
	APIURL      string       // releases API, default DefaultAPIURL
	HTTP        *http.Client // default http.DefaultClient
}

// DefaultRoot is the per-user cache: %LOCALAPPDATA%\wowc\questie on Windows, the XDG cache on Linux and
// ~/Library/Caches on macOS.
func DefaultRoot() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "wowc", "questie"), nil
}

func (s Store) client() *http.Client {
	if s.HTTP != nil {
		return s.HTTP
	}
	return http.DefaultClient
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return strings.TrimRight(v, "/")
}

func (s Store) assetURL(version, name string) string {
	return orDefault(s.ReleasesURL, DefaultReleasesURL) + "/download/" + url.PathEscape(TagPrefix+version) + "/" + url.PathEscape(name)
}

// Compare orders two QuestieDB versions ("1.1.11", "v1.1.9"): negative when a is older, 0 when equal or
// either is not a version, positive when a is newer.
func Compare(a, b string) int {
	pa, oka := parse(a)
	pb, okb := parse(b)
	if !oka || !okb {
		return 0
	}
	for i := range pa {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// ValidVersion reports whether v reads as a version such as "1.1.11" (a leading "v" is allowed).
func ValidVersion(v string) bool { _, ok := parse(v); return ok }

func parse(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if !versionRE.MatchString(v) {
		return out, false
	}
	for i, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Dir is where the copy for version lives: the directory its pointer file names (a replaced copy), else
// Root/<version>.
func (s Store) Dir(version string) string {
	if rev := s.revision(version); rev != "" {
		return filepath.Join(s.Root, rev)
	}
	return filepath.Join(s.Root, version)
}

var revisionRE = regexp.MustCompile(`^([0-9]+\.[0-9]+\.[0-9]+)\.rev-[A-Za-z0-9]+$`)

const pointerExt = ".cur"

func (s Store) revision(version string) string {
	data, err := os.ReadFile(filepath.Join(s.Root, version+pointerExt))
	if err != nil {
		return ""
	}
	name := strings.TrimSpace(string(data))
	if m := revisionRE.FindStringSubmatch(name); m == nil || m[1] != version {
		return ""
	}
	if fi, err := os.Stat(filepath.Join(s.Root, name)); err != nil || !fi.IsDir() {
		return ""
	}
	return name
}

// verified remembers the directories whose files matched their manifest in this process: a directory is
// never changed once installed (a replacement is a new directory), so it is hashed once.
var verified sync.Map

// verifyDir re-hashes every file the manifest in dir lists and returns the manifest and its bytes.
func verifyDir(dir string) (Manifest, []byte, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return Manifest{}, nil, err
	}
	m, err := ParseManifest(raw)
	if err != nil {
		return m, raw, err
	}
	if _, ok := verified.Load(dir); ok {
		return m, raw, nil
	}
	for _, f := range append(append([]File{}, m.Tables...), m.Files...) {
		sum, err := fileSHA(filepath.Join(dir, filepath.FromSlash(f.Path)))
		if err != nil {
			return m, raw, fmt.Errorf("%s: %w", f.Path, err)
		}
		if sum != f.SHA256 {
			return m, raw, fmt.Errorf("%s: sha256 %s, manifest says %s", f.Path, sum, f.SHA256)
		}
	}
	verified.Store(dir, true)
	return m, raw, nil
}

// copyOf is the verified copy for version, if the cache has one.
func (s Store) copyOf(version string) (Copy, bool) {
	dir := s.Dir(version)
	m, raw, err := verifyDir(dir)
	if err != nil || m.Version != version {
		return Copy{}, false
	}
	sum := sha256.Sum256(raw)
	return Copy{Version: version, Dir: dir, Manifest: m, ManifestSHA: hex.EncodeToString(sum[:]), raw: raw}, true
}

// versions lists the versions the cache has a directory or pointer for, newest first.
func (s Store) versions() []string {
	entries, _ := os.ReadDir(s.Root)
	seen := map[string]bool{}
	var out []string
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), pointerExt)
		if m := revisionRE.FindStringSubmatch(name); m != nil {
			name = m[1]
		}
		if versionRE.MatchString(name) && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Slice(out, func(i, j int) bool { return Compare(out[i], out[j]) > 0 })
	return out
}

// Current is the newest copy in the cache whose files verify, which a failed or interrupted download never
// replaces. ok is false when there is none.
func (s Store) Current() (c Copy, ok bool) {
	for _, v := range s.versions() {
		if c, ok = s.copyOf(v); ok {
			return c, true
		}
	}
	return Copy{}, false
}

// ParseManifest decodes and checks a release's manifest.json: the right name and licence, a version,
// safe paths, sha256 sums, every table the reader needs, and the LICENSE and NOTICE files.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return m, err
	}
	if m.Name != "questie-forever" || m.License != License {
		return m, fmt.Errorf("manifest is for %q under licence %q, not a %s copy", m.Name, m.License, License)
	}
	if !versionRE.MatchString(m.Version) {
		return m, fmt.Errorf("manifest version %q is not a version", m.Version)
	}
	have := map[string]bool{}
	for _, f := range append(append([]File{}, m.Tables...), m.Files...) {
		if !safePath(f.Path) || f.Path == "manifest.json" || len(f.SHA256) != 64 {
			return m, fmt.Errorf("manifest entry %q is not usable", f.Path)
		}
		have[f.Path] = true
	}
	for _, need := range append(append([]string{}, RequiredTables...), "LICENSE", "NOTICE") {
		if !have[need] {
			return m, fmt.Errorf("manifest lacks %s", need)
		}
	}
	return m, nil
}

// safePath accepts a clean relative slash path that stays inside its directory.
func safePath(p string) bool {
	return p != "" && !strings.ContainsAny(p, `\:`) && path.Clean(p) == p && !path.IsAbs(p) &&
		p != "." && !strings.HasPrefix(p, "../")
}

type release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

// Latest is the newest published version: the highest `questie-forever-<version>` tag of the releases list.
func (s Store) Latest(ctx context.Context) (string, error) {
	best := ""
	for page := 1; page <= maxPages; page++ {
		body, err := s.get(ctx, fmt.Sprintf("%s?per_page=%d&page=%d", orDefault(s.APIURL, DefaultAPIURL), pageSize, page), maxManifest)
		if err != nil {
			return "", err
		}
		var rs []release
		if err := json.Unmarshal(body, &rs); err != nil {
			return "", fmt.Errorf("release list: %w", err)
		}
		for _, r := range rs {
			v, ok := strings.CutPrefix(r.Tag, TagPrefix)
			if ok && versionRE.MatchString(v) && !r.Draft && !r.Prerelease && (best == "" || Compare(v, best) > 0) {
				best = v
			}
		}
		if len(rs) < pageSize {
			break
		}
	}
	if best == "" {
		return "", errors.New("no questie-forever release is published")
	}
	return best, nil
}

func (s Store) get(ctx context.Context, u string, limit int64) ([]byte, error) {
	resp, err := s.open(ctx, u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", u, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("GET %s: larger than %d bytes", u, limit)
	}
	return data, nil
}

func (s Store) open(ctx context.Context, u string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", u, resp.Status)
	}
	return resp, nil
}

// SyncResult is what Sync did.
type SyncResult struct {
	Version string // the newest published version
	Updated bool   // the cache gained or replaced that copy by this call
}

// Sync is the update rule: look up the newest published version, and download, verify and install it when
// the cache lacks it or holds a copy whose manifest differs (a republish). Any failure leaves the cache as it
// was, so the last good copy stays in use.
func (s Store) Sync(ctx context.Context) (SyncResult, error) {
	s.prune()
	v, err := s.Latest(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	raw, err := s.get(ctx, s.assetURL(v, ManifestAsset), maxManifest)
	if err != nil {
		return SyncResult{Version: v}, err
	}
	want, err := ParseManifest(raw)
	if err != nil {
		return SyncResult{Version: v}, fmt.Errorf("questie-forever-%s manifest: %w", v, err)
	}
	if want.Version != v {
		return SyncResult{Version: v}, fmt.Errorf("release %s holds a manifest for version %s", v, want.Version)
	}
	if have, ok := s.copyOf(v); ok && bytes.Equal(have.raw, raw) {
		return SyncResult{Version: v}, nil
	}
	if err := s.download(ctx, v, want, raw); err != nil {
		return SyncResult{Version: v}, err
	}
	s.dropOld()
	return SyncResult{Version: v, Updated: true}, nil
}

// download fetches, verifies and installs one version. The cache only ever switches to a complete
// verified directory; on any failure the temporary directory is removed.
func (s Store) download(ctx context.Context, version string, want Manifest, manifest []byte) error {
	if err := os.MkdirAll(s.Root, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(s.Root, ".download-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	resp, err := s.open(ctx, s.assetURL(version, TagPrefix+version+".tar.zst"))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := unpack(io.LimitReader(resp.Body, maxArchive), TagPrefix+version, want, manifest, tmp); err != nil {
		return fmt.Errorf("questie-forever-%s: %w", version, err)
	}
	if _, _, err := verifyDir(tmp); err != nil {
		return fmt.Errorf("questie-forever-%s: %w", version, err)
	}
	return s.install(version, tmp)
}

// install puts the verified directory tmp in place. A first install is a rename to Root/<version>. A
// replacement never renames the live directory (on Windows that fails while a file in it is open): tmp becomes
// a fresh sibling Root/<version>.rev-<token> and the pointer file Root/<version>.cur is switched to it.
func (s Store) install(version, tmp string) error {
	if _, err := os.Stat(s.Dir(version)); err != nil {
		return os.Rename(tmp, s.Dir(version))
	}
	rev := filepath.Join(s.Root, version+".rev-"+strconv.FormatInt(time.Now().UnixNano(), 36))
	if err := os.Rename(tmp, rev); err != nil {
		return err
	}
	if err := s.point(version, filepath.Base(rev)); err != nil {
		os.RemoveAll(rev)
		return err
	}
	s.pruneVersion(version)
	return nil
}

func (s Store) point(version, name string) error {
	ptr := filepath.Join(s.Root, version+pointerExt)
	tmp := ptr + ".tmp"
	if err := os.WriteFile(tmp, []byte(name+"\n"), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, ptr); err != nil {
		os.Remove(tmp) // a reader may hold the pointer open on Windows: write it in place
		return os.WriteFile(ptr, []byte(name+"\n"), 0o644)
	}
	return nil
}

// pruneVersion removes the directories of a version that its pointer no longer names.
func (s Store) pruneVersion(version string) {
	cur := filepath.Base(s.Dir(version))
	entries, _ := os.ReadDir(s.Root)
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == cur {
			continue
		}
		if name == version || (revisionRE.MatchString(name) && revisionRE.FindStringSubmatch(name)[1] == version) {
			os.RemoveAll(filepath.Join(s.Root, name))
		}
	}
}

// prune retries the removal of directories an earlier switch left because something held them.
func (s Store) prune() {
	for _, v := range s.versions() {
		if _, err := os.Stat(filepath.Join(s.Root, v+pointerExt)); err == nil {
			s.pruneVersion(v)
		}
	}
}

// dropOld removes the copies older than the newest keepCopies.
func (s Store) dropOld() {
	vs := s.versions()
	if len(vs) <= keepCopies {
		return
	}
	for _, v := range vs[keepCopies:] {
		entries, _ := os.ReadDir(s.Root)
		for _, e := range entries {
			name := e.Name()
			base := strings.TrimSuffix(name, pointerExt)
			if m := revisionRE.FindStringSubmatch(base); m != nil {
				base = m[1]
			}
			if base == v {
				os.RemoveAll(filepath.Join(s.Root, name))
			}
		}
	}
}
