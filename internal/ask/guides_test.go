package ask

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/provider"
)

func TestGuideAllowlist(t *testing.T) {
	ok := []string{
		"https://www.icy-veins.com/wow-forever/rogue-leveling-guide",
		"https://www.wowhead.com/forever/search?q=gelkis",
		"https://www.wowhead.com/forever/news/gelkis-or-magram-which-to-pick",
		"https://www.wowhead.com/forever/item=271802/bludgeon-of-betrayed-virtues",
		"https://www.wowhead.com/forever/quest=1234",
		"https://www.wowhead.com/forever/npc=13417",
	}
	bad := []string{
		"https://www.wowhead.com/classic/item=1", "https://www.wowhead.com/", "https://www.wowhead.com/forever/",
		"https://www.icy-veins.com/wow-classic/x", "https://example.com/forever/x", "https://www.wowhead.com.evil.example/forever/x",
		"https://www.wowhead.com/forever/../classic/x", "http://www.wowhead.com/forever/item=1", "https://www.wowhead.com:8443/forever/item=1",
		"https://u@www.wowhead.com/forever/item=1", "https://www.icy-veins.com/wow-forever/../wow/x", "ftp://www.wowhead.com/forever/x", "",
	}
	for _, u := range ok {
		if _, err := AllowedGuideURL(u); err != nil {
			t.Errorf("%q refused: %v", u, err)
		}
	}
	for _, u := range bad {
		if _, err := AllowedGuideURL(u); err == nil {
			t.Errorf("%q allowed", u)
		}
	}
}

// fakeSites stands in for the guide sites: every request is answered from memory, none leaves the process.
type fakeSites struct{ hits []string }

func (f *fakeSites) RoundTrip(r *http.Request) (*http.Response, error) {
	f.hits = append(f.hits, r.URL.String())
	body := "<html><head><title>Gelkis or Magram [guide]</title></head><body><p>Pick Gelkis for leatherworking recipes.</p></body></html>"
	return &http.Response{StatusCode: 200, Status: "200 OK", Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

func TestGuideFetchReadsAllowedPagesOnly(t *testing.T) {
	sites := &fakeSites{}
	tools := newGuideTools(emptyTools{}, &http.Client{Transport: sites})
	call := func(u string) (string, bool) {
		args, _ := json.Marshal(map[string]string{"url": u})
		text, isErr, err := tools.Call(context.Background(), GuideTool, args)
		if err != nil {
			t.Fatal(err)
		}
		return text, isErr
	}
	if text, isErr := call("https://www.wowhead.com/forever/news/gelkis-or-magram"); isErr || !strings.Contains(text, "leatherworking") {
		t.Errorf("page %q %v", text, isErr)
	}
	if _, isErr := call("https://www.wowhead.com/classic/news/x"); !isErr || len(sites.hits) != 1 {
		t.Errorf("a refused page was fetched: %v", sites.hits)
	}
	call("https://www.wowhead.com/forever/quest=1")
	call("https://www.wowhead.com/forever/quest=2")
	call("https://www.wowhead.com/forever/quest=3")
	if _, isErr := call("https://www.wowhead.com/forever/quest=4"); !isErr || len(sites.hits) != 4 || MaxGuideFetches != 4 {
		t.Errorf("a fifth fetch went out: %v", sites.hits)
	}
	if got := tools.Pages(); len(got) != 4 || got[0].Title != "Gelkis or Magram (guide)" {
		t.Errorf("pages %+v", got)
	}
}

func TestSourcesLine(t *testing.T) {
	pages := []Source{{"Gelkis or Magram", "https://www.wowhead.com/forever/news/x"}, {"Rogue guide", "https://www.icy-veins.com/wow-forever/rogue"}}
	want := "Sources: [Gelkis or Magram](https://www.wowhead.com/forever/news/x), [Rogue guide](https://www.icy-veins.com/wow-forever/rogue)"
	if got := WithSources("Gelkis.\n", pages); got != "Gelkis.\n\n"+want || WithSources(WithSources("a", pages), pages) != "a\n\n"+want {
		t.Errorf("answer %q", got)
	}
	if WithSources("a", nil) != "a" {
		t.Error("a line without pages")
	}
	if got := (Grounding{Guides: true}).Footer(); got != "Tactics: guides" {
		t.Errorf("footer %q", got)
	}
}

const desolace = "I am moving to Desolace, and there are two quest lines for a Centaur faction. Which one provides the best reward for a Rogue?"

func TestGuideGapQuestions(t *testing.T) {
	for _, q := range []string{desolace, "Which faction should I pick, Gelkis or Magram?", "What does the rep vendor sell at honored?", "Best reward from the questline?"} {
		if !GuideGap(q) {
			t.Errorf("%q has no gap", q)
		}
	}
	for _, q := range []string{"What should I do next?", "How do I beat the Deadmines?", "Where is my trainer?"} {
		if GuideGap(q) || GuideGapFacts(q) != "" {
			t.Errorf("%q has a gap", q)
		}
	}
}

// Questions the dataset may not answer get the guide tool by kind, not by the words of one question; the data
// questions stay without it.
func TestGuideLookupKinds(t *testing.T) {
	for _, q := range []string{
		"Should I side with the Foo or the Bar clan?",
		"What does the Quux quartermaster sell at Honored?",
		"Where does the Frobnicator come from?",
		"Where can I get Widget Dust?",
		"Where is the best place to farm Gadget Ore at skill 150?",
		"What loot does the Sample Crypt drop for a Mage?",
		"Which Sample Caverns drops are good for a Druid?",
		"Where do I learn the Widget Elixir recipe?",
		"What are the steps of the Warlock class quest?",
		"Walk me through the steps of the Sample quest",
	} {
		if !GuideLookup(q) {
			t.Errorf("%q gets no guide lookup", q)
		}
	}
	for _, q := range []string{"What should I do next?", "How do I beat the Deadmines?", "Where is my trainer?", "Which talent should I take?", "Am I ready for the next level?"} {
		if GuideLookup(q) {
			t.Errorf("%q gets a guide lookup", q)
		}
	}
	if GuideGapFacts("Where does the Frobnicator come from?") != "" {
		t.Error("a lookup-only question got the dataset gap note")
	}
}

// toolsOffered is how many tools the model is shown for q under cfg, read from the request a fake API server saw.
func toolsOffered(t *testing.T, cfg Config, q Question) int {
	t.Helper()
	var seen []string
	srv := chatServer(t, &seen)
	defer srv.Close()
	a, err := APIFor(provider.ClientRef{Kind: "api", Provider: "custom", BaseURL: srv.URL, Model: "m"}, Options{}, memKeys{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg.API, cfg.Server = a, fakeAdvisor
	if _, _, _, err := RespondUsage(context.Background(), cfg, q, cfg.Prompt(q), false, nil); err != nil {
		t.Fatal(err)
	}
	_, n, _ := strings.Cut(seen[0], "|tools=")
	return map[string]int{"1": 1, "2": 2}[n]
}

func TestGuideToolOfferedBySettingAndButton(t *testing.T) {
	gap := Question{Character: "R:New", Text: desolace}
	other := Question{Character: "R:New", Text: "what now?"}
	button := Question{Character: "R:New", Text: "what now?", Icy: true}
	for _, c := range []struct {
		name   string
		guides bool
		q      Question
		want   int
	}{
		{"setting on, facts missing", true, gap, 2},
		{"setting on, the data answers", true, other, 1},
		{"setting off, facts missing", false, gap, 1},
		{"setting off, the button", false, button, 2},
	} {
		if got := toolsOffered(t, Config{Guides: c.guides}, c.q); got != c.want {
			t.Errorf("%s: %d tools, want %d", c.name, got, c.want)
		}
	}
	on, off := Config{API: &API{}, Guides: true}, Config{API: &API{}}
	if p := on.Prompt(gap); !strings.Contains(p, "guide_fetch") || !strings.Contains(p, "at most one short phrase") {
		t.Errorf("the prompt has no lookup rule: %s", p)
	}
	if strings.Contains(off.Prompt(gap), "guide_fetch") {
		t.Error("the lookup rule is there with the setting off")
	}
	if strings.Contains(on.Prompt(other), "guide_fetch") {
		t.Error("the lookup rule is there without a gap")
	}
}
