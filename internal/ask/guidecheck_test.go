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

func fetchGuide(t *testing.T, tl *icyTools, raw string) (string, bool) {
	t.Helper()
	args, _ := json.Marshal(map[string]string{"url": raw})
	text, isErr, err := tl.Call(context.Background(), IcyTool, args)
	if err != nil {
		t.Fatal(err)
	}
	return text, isErr
}

func TestGuideCheckReportsPagesRead(t *testing.T) {
	tl := newIcyTools(emptyTools{}, newGuideSite(t))
	fetchGuide(t, tl, "https://www.wowhead.com/forever/search?q=desolace")
	fetchGuide(t, tl, "https://www.wowhead.com/forever/zone=desolace")
	c := tl.Check()
	if !c.Used() || len(c.Pages) != 1 || c.Pages[0].Title != "Desolace & the centaurs" || !strings.HasSuffix(c.Pages[0].URL, "/forever/zone=desolace") {
		t.Fatalf("check %+v", c)
	}
	if line := c.Line(); !strings.HasPrefix(line, "Sources: Desolace & the centaurs (https://www.wowhead.com/forever/zone=desolace)") || c.Note() != "" {
		t.Errorf("line %q note %q", line, c.Note())
	}
	if (Grounding{KnowHow: true, Guides: c.Used()}).Footer() != "Tactics: guides" {
		t.Error("a page used says guides")
	}
	pages, note := Usage{Check: c}.CheckReport(true)
	if len(pages) != 1 || note != "" {
		t.Errorf("report %v %q", pages, note)
	}
}

func TestGuideCheckSaysWhenNothingMatched(t *testing.T) {
	tl := newIcyTools(emptyTools{}, newGuideSite(t))
	fetchGuide(t, tl, "https://www.wowhead.com/forever/search?q=nothing")
	c := tl.Check()
	note := c.Note()
	if c.Used() || !strings.Contains(note, "No Icy Veins or Wowhead WoW Forever page covers this") || !strings.Contains(note, `search "nothing"`) {
		t.Errorf("note %q", note)
	}
	if got := (Grounding{KnowHow: true, Guides: c.Used()}).Footer(); got != "Tactics: general WoW knowledge" {
		t.Errorf("footer %q", got)
	}
	// a check that fetched nothing at all also says so
	if n := newIcyTools(emptyTools{}, nil).Check().Note(); !strings.Contains(n, "No Icy Veins or Wowhead WoW Forever page covers this") {
		t.Errorf("empty check note %q", n)
	}
	if p, n := (Usage{}).CheckReport(false); p != nil || n != "" {
		t.Error("no check, no report")
	}
	if _, n := (Usage{}).CheckReport(true); !strings.Contains(n, "doesn't report") {
		t.Errorf("unreported note %q", n)
	}
}

func TestGuideCheckReportsFailedFetches(t *testing.T) {
	tl := newIcyTools(emptyTools{}, newGuideSite(t))
	fetchGuide(t, tl, "https://www.icy-veins.com/wow-forever/missing-page")
	fetchGuide(t, tl, "https://example.com/wow-forever/x")
	note := tl.Check().Note()
	for _, want := range []string{"Couldn't read https://www.icy-veins.com/wow-forever/missing-page: the page answered 404", "Couldn't read https://example.com/wow-forever/x: refused", "No Icy Veins or Wowhead WoW Forever page covers this"} {
		if !strings.Contains(note, want) {
			t.Errorf("note lacks %q: %s", want, note)
		}
	}
}

func TestGuideCheckStopsAfterThreeFetches(t *testing.T) {
	tl := newIcyTools(emptyTools{}, newGuideSite(t))
	for i := 0; i < MaxGuideFetches; i++ {
		fetchGuide(t, tl, "https://www.wowhead.com/forever/zone=desolace")
	}
	if text, isErr := fetchGuide(t, tl, "https://www.wowhead.com/forever/zone=desolace"); !isErr || !strings.Contains(text, "limit") || len(tl.Check().Pages) != MaxGuideFetches {
		t.Errorf("fourth fetch: %q %v", text, isErr)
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
