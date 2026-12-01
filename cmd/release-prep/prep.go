package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/whatsnew"
)

// versionFiles are the files whose version must equal VERSION, each with the pattern that finds it.
var versionFiles = []struct {
	path string
	re   *regexp.Regexp
}{
	{"overlay/src-tauri/tauri.conf.json", regexp.MustCompile(`("version":\s*")[^"]+(")`)},
	{"overlay/src-tauri/Cargo.toml", regexp.MustCompile(`(?m)(^version = ")[^"]+(")`)},
	{"overlay/src-tauri/Cargo.lock", regexp.MustCompile(`(name = "wow-companion"\nversion = ")[^"]+(")`)},
}

// releaseFiles are all the paths a release-prep commit may change besides the fragments.
func releaseFiles() map[string]bool {
	m := map[string]bool{"VERSION": true, "CHANGELOG.md": true}
	for _, f := range versionFiles {
		m[f.path] = true
	}
	return m
}

func nextVersion(cur, bump string) (string, error) {
	p := strings.Split(strings.TrimSpace(cur), ".")
	if len(p) != 3 {
		return "", fmt.Errorf("VERSION %q is not major.minor.patch", cur)
	}
	n := make([]int, 3)
	for i := range p {
		v, err := strconv.Atoi(p[i])
		if err != nil {
			return "", fmt.Errorf("VERSION %q is not major.minor.patch", cur)
		}
		n[i] = v
	}
	switch bump {
	case "", "patch":
		n[2]++
	case "minor":
		n[1]++
		n[2] = 0
	default:
		return "", fmt.Errorf("BUMP must be patch or minor, not %q", bump)
	}
	return fmt.Sprintf("%d.%d.%d", n[0], n[1], n[2]), nil
}

// prepare reads changes/*.md under root in file-name order, writes the new CHANGELOG section, writes
// VERSION and the version fields from that section's version, and deletes the fragments. It returns the
// new version. Every bullet is cleaned for players (no mission id, no file name) as it is written, and the
// writing advice (length, developer words, numbers) only prints warnings.
func prepare(root, bump string) (string, error) {
	names, _ := filepath.Glob(filepath.Join(root, "changes", "*.md"))
	sort.Strings(names)
	var bullets []string
	var used []string
	for _, n := range names {
		if filepath.Base(n) == "README.md" {
			continue
		}
		b, err := os.ReadFile(n)
		if err != nil {
			return "", err
		}
		warn("changes/"+filepath.Base(n), string(b))
		got := false
		for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
			if strings.HasPrefix(l, "- ") {
				got = true
				if t := whatsnew.Player(l[2:]); t != "" {
					bullets = append(bullets, "- "+t)
				}
			}
		}
		if !got {
			return "", fmt.Errorf("%s has no '- ' bullet lines", filepath.Base(n))
		}
		used = append(used, n)
	}
	if len(used) == 0 {
		return "", fmt.Errorf("no fragments in changes/: nothing to release (add changes/<ID>.md)")
	}
	if len(bullets) == 0 {
		return "", fmt.Errorf("the fragments in changes/ have no player-facing text left once ids and file names are removed")
	}
	vb, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		return "", err
	}
	cl := filepath.Join(root, "CHANGELOG.md")
	old, err := os.ReadFile(cl)
	if err != nil {
		return "", err
	}
	// The release after the newest one in CHANGELOG.md; VERSION only stands in when there is none yet.
	cur := string(vb)
	if rs := whatsnew.Parse(string(old)); len(rs) > 0 {
		cur = rs[0].Version
	}
	next, err := nextVersion(cur, bump)
	if err != nil {
		return "", err
	}
	const head = "# Changelog\n\n"
	if !strings.HasPrefix(string(old), head) {
		return "", fmt.Errorf("CHANGELOG.md does not start with %q", strings.TrimSpace(head))
	}
	section := "## " + next + "\n\n" + strings.Join(bullets, "\n") + "\n\n"
	// Check every version file before writing any.
	type edit struct {
		path string
		data []byte
	}
	var edits []edit
	for _, f := range versionFiles {
		p := filepath.Join(root, f.path)
		b, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		if !f.re.Match(b) {
			return "", fmt.Errorf("no version field found in %s", f.path)
		}
		done := false
		out := f.re.ReplaceAllFunc(b, func(m []byte) []byte {
			if done {
				return m
			}
			done = true
			return []byte(f.re.ReplaceAllString(string(m), "${1}"+next+"${2}"))
		})
		edits = append(edits, edit{p, out})
	}
	edits = append(edits,
		edit{cl, []byte(head + section + strings.TrimPrefix(string(old), head))},
		edit{filepath.Join(root, "VERSION"), []byte(next + "\n")})
	for _, e := range edits {
		if err := os.WriteFile(e.path, e.data, 0o644); err != nil {
			return "", err
		}
	}
	for _, n := range used {
		if err := os.Remove(n); err != nil {
			return "", err
		}
	}
	return next, nil
}

func git(dir string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Dir = dir
	out, err := c.Output()
	return string(out), err
}

// violation returns the message for a commit that changed a guarded file, or "" when it is fine. files are
// the commit's changed paths.
func violation(files []string) string {
	rel := releaseFiles()
	var ver, log bool
	for _, f := range files {
		ver = ver || f == "VERSION"
		log = log || f == "CHANGELOG.md"
	}
	if !ver && !log {
		return ""
	}
	if !(ver && log) {
		return "changes only one of VERSION and CHANGELOG.md"
	}
	for _, f := range files {
		if !rel[f] && !(strings.HasPrefix(f, "changes/") && strings.HasSuffix(f, ".md")) {
			return "changes VERSION or CHANGELOG.md along with " + f
		}
	}
	return ""
}

// checkBranch fails when a commit between base and HEAD edits VERSION or CHANGELOG.md without being a
// release-prep commit (only VERSION, CHANGELOG.md, the version fields and changes/ fragments). It does
// nothing when base does not exist (a shallow or fresh clone).
func checkBranch(dir, base string) error {
	if _, err := git(dir, "rev-parse", "--verify", "-q", base); err != nil {
		fmt.Println("release-prep: no", base, "to compare with; guard skipped")
		return nil
	}
	mb, err := git(dir, "merge-base", base, "HEAD")
	if err != nil {
		fmt.Println("release-prep: no merge base with", base, "; guard skipped")
		return nil
	}
	log, err := git(dir, "log", "--no-merges", "--format=%x00%h", "--name-only", strings.TrimSpace(mb)+"..HEAD")
	if err != nil {
		return err
	}
	var bad []string
	for _, blk := range strings.Split(log, "\x00") {
		lines := strings.Fields(blk)
		if len(lines) == 0 {
			continue
		}
		if why := violation(lines[1:]); why != "" {
			bad = append(bad, lines[0]+": "+why)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("a normal change must not edit VERSION or CHANGELOG.md: use changes/<ID>.md; `make release-prep` does the release\n  %s", strings.Join(bad, "\n  "))
	}
	return nil
}

// warn prints the writing advice for one fragment. It never fails anything.
func warn(name, md string) {
	for _, w := range whatsnew.LintFragment(name, md) {
		fmt.Fprintln(os.Stderr, "release-prep: warning:", w)
	}
}

// changedFragments returns the fragment paths (changes/<name>.md) that the branch added or changed since
// its merge-base with base, committed or not. The second result is false when base cannot be found (a
// shallow or fresh clone), when nothing can be said about what changed.
func changedFragments(dir, base string) (map[string]bool, bool) {
	if _, err := git(dir, "rev-parse", "--verify", "-q", base); err != nil {
		return nil, false
	}
	mb, err := git(dir, "merge-base", base, "HEAD")
	if err != nil {
		return nil, false
	}
	diff, err := git(dir, "diff", "--name-only", "--diff-filter=ACMR", strings.TrimSpace(mb), "--", "changes")
	if err != nil {
		return nil, false
	}
	untracked, _ := git(dir, "ls-files", "--others", "--exclude-standard", "--", "changes")
	out := map[string]bool{}
	for _, f := range strings.Fields(diff + "\n" + untracked) {
		out[f] = true
	}
	return out, true
}

// checkFragments reads every changes/*.md under root. The writing advice only prints warnings. A fragment
// that cannot be used at all (no "- " bullet line, or nothing a player could read) fails only when changed
// is nil (everything counts) or lists it as "changes/<name>.md": a bad fragment already on the base branch
// is a warning, so it never fails another change.
func checkFragments(root string, changed map[string]bool) error {
	names, _ := filepath.Glob(filepath.Join(root, "changes", "*.md"))
	sort.Strings(names)
	var bad []string
	for _, n := range names {
		if filepath.Base(n) == "README.md" {
			continue
		}
		b, err := os.ReadFile(n)
		if err != nil {
			return err
		}
		rel := "changes/" + filepath.Base(n)
		warn(rel, string(b))
		why := unusable(string(b))
		switch {
		case why == "":
		case changed == nil || changed[rel]:
			bad = append(bad, rel+": "+why)
		default:
			fmt.Fprintf(os.Stderr, "release-prep: warning: %s: %s (already on the base branch, not failing this change)\n", rel, why)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("a fragment cannot be released:\n  %s", strings.Join(bad, "\n  "))
	}
	return nil
}

// unusable says why a fragment could not be released, or "" when it can.
func unusable(md string) string {
	got := false
	for _, l := range strings.Split(strings.ReplaceAll(md, "\r", ""), "\n") {
		if strings.HasPrefix(l, "- ") {
			got = true
			if whatsnew.Player(l[2:]) != "" {
				return ""
			}
		}
	}
	if !got {
		return "no '- ' bullet lines"
	}
	return "no player-facing text once ids and file names are removed"
}

// versionDrift warns when VERSION or an overlay version field is not the newest CHANGELOG.md version. Only
// release-prep writes them, so drift is a bookkeeping slip to look at, never a reason to fail a change.
func versionDrift(root string) []string {
	cl, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		return nil
	}
	rs := whatsnew.Parse(string(cl))
	if len(rs) == 0 {
		return nil
	}
	want := rs[0].Version
	var out []string
	if b, err := os.ReadFile(filepath.Join(root, "VERSION")); err == nil && strings.TrimSpace(string(b)) != want {
		out = append(out, fmt.Sprintf("VERSION is %q but the newest CHANGELOG.md version is %s; `make release-prep` writes it", strings.TrimSpace(string(b)), want))
	}
	for _, f := range versionFiles {
		b, err := os.ReadFile(filepath.Join(root, f.path))
		if err != nil {
			continue
		}
		if m := f.re.FindSubmatch(b); m == nil {
			out = append(out, "no version field found in "+f.path)
		} else if got := versionOf(f.re, b); got != want {
			out = append(out, fmt.Sprintf("%s has version %q, the newest CHANGELOG.md version is %s", f.path, got, want))
		}
	}
	return out
}

// versionOf is the version the first match of re holds (the text between its two groups).
func versionOf(re *regexp.Regexp, b []byte) string {
	loc := re.FindSubmatchIndex(b)
	if loc == nil || len(loc) < 6 {
		return ""
	}
	return string(b[loc[3]:loc[4]])
}
