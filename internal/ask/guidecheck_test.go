package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// reroute sends every request, whatever its host, to one fake guide server.
type reroute struct{ to *url.URL }

func (r reroute) RoundTrip(req *http.Request) (*http.Response, error) {
	c := req.Clone(req.Context())
	c.URL.Scheme, c.URL.Host = r.to.Scheme, r.to.Host
	return http.DefaultTransport.RoundTrip(c)
}

func newGuideSite(t *testing.T) *http.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/forever/search" && r.URL.Query().Get("q") == "desolace":
			fmt.Fprint(w, `<html><title>Search</title><a href="/forever/zone=desolace">Desolace</a></html>`)
		case r.URL.Path == "/forever/search":
			fmt.Fprint(w, `<html><title>Search</title>No results</html>`)
		case r.URL.Path == "/forever/zone=desolace":
			fmt.Fprint(w, `<html><head><title>Desolace &amp; the centaurs</title></head><body><p>Kolkar</p></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	return &http.Client{Transport: reroute{u}}
}

func fetchGuide(t *testing.T, tl *guideTools, raw string) (string, bool) {
	t.Helper()
	args, _ := json.Marshal(map[string]string{"url": raw})
	text, isErr, err := tl.Call(context.Background(), GuideTool, args)
	if err != nil {
		t.Fatal(err)
	}
	return text, isErr
}

func TestGuideCheckReportsPagesRead(t *testing.T) {
	tl := newGuideTools(emptyTools{}, newGuideSite(t))
	fetchGuide(t, tl, "https://www.wowhead.com/forever/search?q=desolace")
	fetchGuide(t, tl, "https://www.wowhead.com/forever/zone=desolace")
	pages := tl.Pages()
	if len(pages) != 1 || pages[0].Title != "Desolace & the centaurs" {
		t.Fatalf("pages %+v", pages)
	}
	if line := SourcesLine(pages); !strings.HasPrefix(line, "Sources: [Desolace & the centaurs](https://www.wowhead.com/forever/zone=desolace)") || tl.Note() != "" {
		t.Errorf("line %q note %q", line, tl.Note())
	}
	if (Grounding{KnowHow: true, Guides: len(pages) > 0}).Footer() != "Tactics: guides" {
		t.Error("a page used says guides")
	}
}

func TestGuideCheckSaysWhenNothingMatched(t *testing.T) {
	tl := newGuideTools(emptyTools{}, newGuideSite(t))
	fetchGuide(t, tl, "https://www.wowhead.com/forever/search?q=nothing")
	note := tl.Note()
	if len(tl.Pages()) != 0 || !strings.Contains(note, "No Icy Veins or Wowhead WoW Forever page covers this") || !strings.Contains(note, "search?q=nothing") {
		t.Errorf("note %q", note)
	}
	if got := (Grounding{KnowHow: true}).Footer(); got != "Tactics: general WoW knowledge" {
		t.Errorf("footer %q", got)
	}
	if n := newGuideTools(emptyTools{}, nil).Note(); !strings.Contains(n, "No Icy Veins or Wowhead WoW Forever page covers this") {
		t.Errorf("empty check note %q", n)
	}
	if got := WithCheckNote(WithCheckNote("a", note), note); got != "a\n\n"+note {
		t.Errorf("note appended %q", got)
	}
}

func TestGuideCheckReportsFailedFetches(t *testing.T) {
	tl := newGuideTools(emptyTools{}, newGuideSite(t))
	fetchGuide(t, tl, "https://www.icy-veins.com/wow-forever/missing-page")
	fetchGuide(t, tl, "https://example.com/wow-forever/x")
	note := tl.Note()
	for _, want := range []string{"https://www.icy-veins.com/wow-forever/missing-page (the page answered 404", "https://example.com/wow-forever/x (refused)", "No Icy Veins or Wowhead WoW Forever page covers this"} {
		if !strings.Contains(note, want) {
			t.Errorf("note lacks %q: %s", want, note)
		}
	}
}

func TestCLIGuideReadsSplitSearchesFromPages(t *testing.T) {
	urls := []string{"https://www.wowhead.com/forever/search?q=x", "https://www.wowhead.com/forever/zone=1", "https://example.com/a"}
	if p := GuidePages(urls); len(p) != 1 || !strings.HasSuffix(p[0].URL, "zone=1") {
		t.Errorf("pages %+v", p)
	}
	if s := GuideSearches(urls); len(s) != 1 || !strings.Contains(s[0], "search?q=x") {
		t.Errorf("searches %v", s)
	}
}

func TestQuestRewardQuestionGetsTheGapNote(t *testing.T) {
	for _, q := range []string{
		"Which Desolace centaur quest line has better rewards for a Rogue, Gelkis or Magram?",
		"What rewards does the Gelkis quest chain give?",
		"Should I pick the Gelkis clan or Magram clan reputation?",
	} {
		f := LimitFacts(q)
		if !strings.Contains(f, "the game data has no quest rewards for these lines") || !strings.Contains(f, "never claim that no reward suits the player's class") {
			t.Errorf("no gap note for %q: %q", q, f)
		}
	}
	if strings.Contains(LimitFacts("Where is the Ragefire Chasm entrance?"), questRewardGapMarker) {
		t.Error("gap note on an unrelated question")
	}
	for _, rule := range []string{KnowHowRule, GapRule} {
		if !strings.Contains(rule, "no quest rewards for these lines") {
			t.Error("rule lacks the gap wording")
		}
	}
}
