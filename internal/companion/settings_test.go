package companion

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/profile"
)

func TestSettingsApplyToTheNextAsk(t *testing.T) {
	s := New(Config{Ask: ask.Config{Command: []string{"claude"}}})
	if got := s.settings(); got.Length != "standard" || got.Model != "efficient" || got.Reasoning != "low" || got.Client != "claude" || len(got.Choices.Models) != 4 || !got.Usage || got.ModelNote == "" {
		t.Fatalf("defaults %+v", got)
	}
	w := httptest.NewRecorder()
	s.setSettings(w, httptest.NewRequest("POST", "/api/settings", strings.NewReader(`{"length":"brief","model":"custom","custom_model":"--bad","usage":false}`)))
	if o := s.askCfg().Options; o.Length != "brief" || o.Tier != "efficient" || s.settings().Usage {
		t.Errorf("a custom name that is not a model name must fall back: %+v", o)
	}
	s.setSettings(w, httptest.NewRequest("POST", "/api/settings", strings.NewReader(`{"length":"detailed","model":"best","reasoning":"high","usage":true}`)))
	if o := s.askCfg().Options; o.Length != "detailed" || o.Tier != "best" || o.Reasoning != "high" || !s.settings().Usage {
		t.Errorf("%+v", o)
	}
}

// The choices follow the AI client, so the overlay can offer its models and hide what it lacks.
func TestSettingsChoicesFollowTheClient(t *testing.T) {
	for cmd, want := range map[string][2]int{"claude": {4, 3}, "codex": {2, 3}, "gemini": {4, 0}, "my-agent": {0, 0}} {
		got := New(Config{Ask: ask.Config{Command: []string{cmd}}}).settings()
		if len(got.Choices.Models) != want[0] || len(got.Choices.Reasoning) != want[1] {
			t.Errorf("%s: %+v", cmd, got.Choices)
		}
	}
}

// The Play style row saves per character, keeps the guide link, refuses what is not on the lists and
// reaches the next advice.
func TestPlayStyleRow(t *testing.T) {
	s := New(Config{Profiles: filepath.Join(t.TempDir(), "profiles.json")})
	s.chars = []CharInfo{{Key: "Realm:Testwar", Name: "Testwar"}}
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.setProfile(w, httptest.NewRequest("POST", "/api/profile", strings.NewReader(body)))
		return w
	}
	if w := post(`{"character":"Realm:Nobody","role":"tank","focus":"pvp"}`); w.Code != 400 {
		t.Errorf("unknown character = %d", w.Code)
	}
	if w := post(`{"character":"Realm:Testwar","role":"dps","focus":"pvp"}`); w.Code != 400 {
		t.Errorf("bad role = %d", w.Code)
	}
	if w := post(`{"character":"Realm:Testwar","role":"Tank","focus":"dungeons","spec":"Protection"}`); w.Code != 200 {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	e := profile.Get(s.profilesPath(), "Realm:Testwar")
	if e.Profile == nil || e.Profile.Role != "tank" || e.Profile.Spec != "Protection" {
		t.Errorf("stored %+v", e.Profile)
	}
}

// The exact sequence from a play-test: Fury saved, then Spec set back to "Not sure yet" through the
// request the Settings panel sends, then the Talents button's question. The sidecar's ask config names
// the capture on its own (the command line gives it only to the companion), so the question gets the
// spec-only card, never an AI call.
func TestNotSureYetThenTalentsShowsSpecButtons(t *testing.T) {
	capture := "../../testdata/foreverscribe/tree_priest.lua"
	path := filepath.Join(t.TempDir(), "profiles.json")
	t.Setenv(profile.Env, path)
	s := New(Config{ForeverScribe: capture, Profiles: path, Ask: ask.Config{Command: []string{"claude"}}}) // as the command line builds it: no Ask.SavedVariables
	s.chars = []CharInfo{{Key: "Testpriest", Name: "Testpriest"}}
	save := func(body string) {
		t.Helper()
		w := httptest.NewRecorder()
		s.setProfile(w, httptest.NewRequest("POST", "/api/profile", strings.NewReader(body)))
		if w.Code != 200 {
			t.Fatalf("save %s = %d %s", body, w.Code, w.Body)
		}
	}
	q := ask.Question{Character: "Testpriest", Text: "Which talent should I take next for my play style, and why?", Ref: "talents"}
	save(`{"character":"Testpriest","role":"healer","focus":"dungeons","spec":"Test Priest","stat_pref":""}`)
	if _, ok := ask.PlayStyleNeeded(s.askCfg(), q); ok {
		t.Fatal("buttons offered with a spec saved")
	}
	save(`{"character":"Testpriest","role":"healer","focus":"dungeons","spec":"","stat_pref":""}`)
	n, ok := ask.PlayStyleNeeded(s.askCfg(), q)
	if !ok || n.Needs != ask.NeedsSpec || len(n.Specs) == 0 || n.Role != "healer" || n.Focus != "dungeons" {
		t.Errorf("after Not sure yet: %+v, %v", n, ok)
	}
}

// "Not set" is a real choice: both empty clears the profile, one empty saves it empty and the card
// asks only for that one, a refused save leaves what was saved.
func TestPlayStyleNotSet(t *testing.T) {
	capture := "../../testdata/foreverscribe/tree_priest.lua"
	path := filepath.Join(t.TempDir(), "profiles.json")
	t.Setenv(profile.Env, path)
	s := New(Config{ForeverScribe: capture, Profiles: path, Ask: ask.Config{Command: []string{"claude"}}})
	s.chars = []CharInfo{{Key: "Testpriest", Name: "Testpriest"}}
	post := func(body string) int {
		w := httptest.NewRecorder()
		s.setProfile(w, httptest.NewRequest("POST", "/api/profile", strings.NewReader(body)))
		return w.Code
	}
	q := ask.Question{Character: "Testpriest", Text: "Which talent should I take next for my play style, and why?", Ref: "talents"}

	if post(`{"character":"Testpriest","role":"healer","focus":"dungeons","spec":"Test Priest"}`) != 200 {
		t.Fatal("save")
	}
	// One field Not set: saved empty, the card asks for only that one.
	if post(`{"character":"Testpriest","role":"","focus":"dungeons","spec":"Test Priest"}`) != 200 {
		t.Fatal("role Not set was refused")
	}
	if p := profile.Get(path, "Testpriest").Profile; p == nil || p.Role != "" || p.Focus != "dungeons" {
		t.Fatalf("stored %+v", p)
	}
	n, ok := ask.PlayStyleNeeded(s.askCfg(), q)
	if !ok || len(n.Roles) == 0 || len(n.Activities) != 0 || n.Focus != "dungeons" {
		t.Errorf("role missing: %+v, %v", n, ok)
	}
	// Spec cleared on its own.
	post(`{"character":"Testpriest","role":"healer","focus":"dungeons","spec":"Test Priest"}`)
	post(`{"character":"Testpriest","role":"healer","focus":"dungeons","spec":""}`)
	if p := profile.Get(path, "Testpriest").Profile; p == nil || p.Spec != "" || p.Role != "healer" {
		t.Errorf("spec not cleared: %+v", p)
	}
	// A refused save changes nothing.
	if post(`{"character":"Testpriest","role":"dps","focus":"dungeons"}`) != 400 {
		t.Error("a bad role was accepted")
	}
	if p := profile.Get(path, "Testpriest").Profile; p == nil || p.Role != "healer" {
		t.Errorf("a refused save changed the profile: %+v", p)
	}
	// Both Not set: the profile is removed and the full card comes back.
	if post(`{"character":"Testpriest","role":"","focus":"","spec":""}`) != 200 {
		t.Fatal("clearing was refused")
	}
	if p := profile.Get(path, "Testpriest").Profile; p != nil {
		t.Errorf("profile not removed: %+v", p)
	}
	if b, _ := os.ReadFile(path); strings.Contains(string(b), "Testpriest") {
		t.Errorf("entry still stored: %s", b)
	}
	n, ok = ask.PlayStyleNeeded(s.askCfg(), q)
	if !ok || n.Needs != ask.NeedsPlayStyle || len(n.Roles) == 0 || len(n.Activities) == 0 {
		t.Errorf("after clearing: %+v, %v", n, ok)
	}
}

// The Settings toggle: on opts the character in, off clears it, an unknown character is refused, and the
// play style stays.
func TestSeasonalToggleRoundTrip(t *testing.T) {
	s := New(Config{Profiles: filepath.Join(t.TempDir(), "profiles.json")})
	s.chars = []CharInfo{{Key: "Realm:Testwar", Name: "Testwar"}}
	post := func(body string) int {
		w := httptest.NewRecorder()
		s.setSeasonal(w, httptest.NewRequest("POST", "/api/seasonal", strings.NewReader(body)))
		return w.Code
	}
	if post(`{"character":"Realm:Nobody","on":true}`) != 400 {
		t.Error("unknown character accepted")
	}
	if post(`{"character":"Realm:Testwar","on":true}`) != 200 || profile.Get(s.profilesPath(), "Realm:Testwar").Seasonal != "on" {
		t.Error("on not saved")
	}
	if post(`{"character":"Realm:Testwar","on":false}`) != 200 || profile.Get(s.profilesPath(), "Realm:Testwar").Seasonal != "" {
		t.Error("off not saved")
	}
}

func TestGuideLookupSettingDefaultsOnAndReachesTheAsk(t *testing.T) {
	s := New(Config{Ask: ask.Config{Command: []string{"claude"}}})
	if !s.settings().Guides || !s.askCfg().Guides {
		t.Fatal("the guide lookup should start on")
	}
	post := func(body string) {
		s.setSettings(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/settings", strings.NewReader(body)))
	}
	post(`{"length":"brief","guides":false}`)
	if s.settings().Guides || s.askCfg().Guides {
		t.Error("the setting did not turn off")
	}
	post(`{"length":"brief"}`)
	if s.askCfg().Guides {
		t.Error("a request without the setting changed it")
	}
}
