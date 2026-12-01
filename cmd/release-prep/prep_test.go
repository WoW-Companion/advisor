package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/whatsnew"
)

func write(t *testing.T, root, name, body string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	root := t.TempDir()
	write(t, root, "VERSION", "0.7.9\n")
	write(t, root, "CHANGELOG.md", "# Changelog\n\n## 0.7.9\n\n- Old.\n")
	write(t, root, "overlay/src-tauri/tauri.conf.json", "{\n  \"version\": \"0.7.9\",\n  \"x\": 1\n}\n")
	write(t, root, "overlay/src-tauri/Cargo.toml", "[package]\nname = \"wow-companion\"\nversion = \"0.7.9\"\n[dependencies]\nfoo = { version = \"1\" }\n")
	write(t, root, "overlay/src-tauri/Cargo.lock", "[[package]]\nname = \"other\"\nversion = \"0.7.9\"\n\n[[package]]\nname = \"wow-companion\"\nversion = \"0.7.9\"\n")
	return root
}

func read(t *testing.T, root, name string) string {
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPrepareTwoFragments(t *testing.T) {
	root := fixture(t)
	write(t, root, "changes/ADV-2.md", "- Second.\n")
	write(t, root, "changes/ADV-1.md", "- First.\n- First b.\n")
	write(t, root, "changes/README.md", "docs\n")
	v, err := prepare(root, "")
	if err != nil || v != "0.7.10" {
		t.Fatalf("prepare = %q, %v", v, err)
	}
	want := "# Changelog\n\n## 0.7.10\n\n- First.\n- First b.\n- Second.\n\n## 0.7.9\n\n- Old.\n"
	if got := read(t, root, "CHANGELOG.md"); got != want {
		t.Errorf("CHANGELOG:\n%s", got)
	}
	if read(t, root, "VERSION") != "0.7.10\n" {
		t.Error("VERSION not bumped")
	}
	if !strings.Contains(read(t, root, "overlay/src-tauri/tauri.conf.json"), `"version": "0.7.10"`) ||
		!strings.Contains(read(t, root, "overlay/src-tauri/Cargo.toml"), "version = \"0.7.10\"\n[dep") ||
		!strings.Contains(read(t, root, "overlay/src-tauri/Cargo.toml"), `foo = { version = "1" }`) {
		t.Error("version fields not bumped")
	}
	lock := read(t, root, "overlay/src-tauri/Cargo.lock")
	if !strings.Contains(lock, "name = \"other\"\nversion = \"0.7.9\"") || !strings.Contains(lock, "name = \"wow-companion\"\nversion = \"0.7.10\"") {
		t.Errorf("lock:\n%s", lock)
	}
	for _, n := range []string{"ADV-1.md", "ADV-2.md"} {
		if _, err := os.Stat(filepath.Join(root, "changes", n)); err == nil {
			t.Errorf("%s not deleted", n)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "changes", "README.md")); err != nil {
		t.Error("README deleted")
	}
}

func TestPrepareMinorAndRefusals(t *testing.T) {
	root := fixture(t)
	if _, err := prepare(root, ""); err == nil {
		t.Error("no fragments should be refused")
	}
	write(t, root, "changes/ADV-1.md", "- One.\n")
	if _, err := prepare(root, "major"); err == nil {
		t.Error("bad bump accepted")
	}
	if read(t, root, "VERSION") != "0.7.9\n" {
		t.Error("refusal changed VERSION")
	}
	if v, err := prepare(root, "minor"); err != nil || v != "0.8.0" {
		t.Errorf("minor = %q, %v", v, err)
	}
}

func TestViolation(t *testing.T) {
	cases := []struct {
		files []string
		bad   bool
	}{
		{[]string{"internal/a.go", "changes/ADV-1.md"}, false},
		{[]string{"VERSION", "internal/a.go"}, true},
		{[]string{"CHANGELOG.md"}, true},
		{[]string{"VERSION", "CHANGELOG.md", "overlay/src-tauri/Cargo.toml", "overlay/src-tauri/tauri.conf.json", "overlay/src-tauri/Cargo.lock", "changes/ADV-1.md"}, false},
		{[]string{"overlay/src-tauri/Cargo.lock", "internal/a.go"}, false},
	}
	for _, c := range cases {
		if got := violation(c.files) != ""; got != c.bad {
			t.Errorf("violation(%v) = %v", c.files, got)
		}
	}
}

// A 150-character bullet with a number and a developer word is advice only: the check and prepare pass.
func TestWritingAdviceOnlyWarns(t *testing.T) {
	root := fixture(t)
	write(t, root, "changes/ADV-1.md", "- The sidecar endpoint now answers 75% sooner"+strings.Repeat(" and more", 14)+".\n")
	if n := len(whatsnew.LintFragment("x", read(t, root, "changes/ADV-1.md"))); n < 3 {
		t.Fatalf("fixture raises %d warnings, want the length, developer word and odds ones", n)
	}
	if err := checkFragments(root, nil); err != nil {
		t.Errorf("writing advice failed the check: %v", err)
	}
	if _, err := prepare(root, ""); err != nil {
		t.Errorf("writing advice failed prepare: %v", err)
	}
}

// A mission id and a file name never reach CHANGELOG.md, whatever the fragment said.
func TestPrepareRemovesIdsAndFileNames(t *testing.T) {
	root := fixture(t)
	write(t, root, "changes/ADV-1.md", "- Fixed ADV-159 plan wording (ADV-12).\n- Edited updates.json again.\n- Plain line.\n")
	if _, err := prepare(root, ""); err != nil {
		t.Fatal(err)
	}
	got := read(t, root, "CHANGELOG.md")
	for _, bad := range []string{"ADV-", "updates.json"} {
		if strings.Contains(got, bad) {
			t.Errorf("CHANGELOG.md still holds %q:\n%s", bad, got)
		}
	}
	if !strings.Contains(got, "- Fixed plan wording.\n- Edited again.\n- Plain line.\n") {
		t.Errorf("CHANGELOG.md:\n%s", got)
	}
}

// A fragment that cannot be released fails the change that added it, never one that only finds it on main.
func TestUnusableFragmentFailsOnlyWhenChanged(t *testing.T) {
	root := fixture(t)
	write(t, root, "changes/ADV-1.md", "- Fine.\n")
	write(t, root, "changes/ADV-2.md", "no bullets here\n")
	if err := checkFragments(root, map[string]bool{}); err != nil {
		t.Errorf("a fragment already on the base failed the check: %v", err)
	}
	err := checkFragments(root, map[string]bool{"changes/ADV-2.md": true})
	if err == nil || !strings.Contains(err.Error(), "ADV-2.md") || strings.Contains(err.Error(), "ADV-1.md") {
		t.Errorf("a changed bad fragment: %v", err)
	}
	if checkFragments(root, nil) == nil {
		t.Error("with no base to compare with, everything counts as changed")
	}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// changedFragments names what the branch added or changed since its merge-base, and nothing on the base.
func TestChangedFragmentsAreThoseOfTheBranch(t *testing.T) {
	root := t.TempDir()
	write(t, root, "changes/ADV-1.md", "no bullets\n")
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "base")
	gitIn(t, root, "checkout", "-q", "-b", "work")
	write(t, root, "changes/ADV-2.md", "- Two.\n")
	got, ok := changedFragments(root, "main")
	if !ok || !got["changes/ADV-2.md"] || got["changes/ADV-1.md"] {
		t.Errorf("changedFragments = %v, %v", got, ok)
	}
	if err := checkFragments(root, got); err != nil {
		t.Errorf("the malformed fragment on the base failed the branch: %v", err)
	}
	if _, ok := changedFragments(root, "no-such-ref"); ok {
		t.Error("a missing base should be reported")
	}
}

// release-prep writes VERSION and the version fields from the newest CHANGELOG version, not the other way.
func TestPrepareWritesVersionFromChangelog(t *testing.T) {
	root := fixture(t)
	write(t, root, "VERSION", "0.7.1\n")
	write(t, root, "changes/ADV-1.md", "- One.\n")
	v, err := prepare(root, "")
	if err != nil || v != "0.7.10" {
		t.Fatalf("prepare = %q, %v", v, err)
	}
	if got := read(t, root, "VERSION"); got != "0.7.10\n" {
		t.Errorf("VERSION = %q", got)
	}
	if d := versionDrift(root); len(d) != 0 {
		t.Errorf("drift after a release: %v", d)
	}
	write(t, root, "VERSION", "0.7.3\n")
	if d := versionDrift(root); len(d) != 1 || !strings.Contains(d[0], "VERSION") {
		t.Errorf("drift = %v", d)
	}
}
