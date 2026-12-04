package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/provider"
)

// searchAPI is an Anthropic-kind client whose server records each request's tools and answers with a
// search that cites one page.
func searchAPI(t *testing.T, tools *[]any) (*API, func()) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		*tools, _ = b["tools"].([]any)
		fmt.Fprint(w, `{"content":[{"type":"server_tool_use","id":"s","name":"web_search","input":{"query":"q"}},`+
			`{"type":"server_tool_use","id":"s2","name":"web_search","input":{"query":"q2"}},`+
			`{"type":"text","text":"Take the boat.","citations":[{"url":"https://www.wowhead.com/forever/zone=9","title":"Riverglades [guide]"}]}],"usage":{"input_tokens":5,"output_tokens":3}}`)
	}))
	a, err := APIFor(provider.ClientRef{Kind: "api", Provider: "anthropic", BaseURL: srv.URL + "/v1", Model: "m"}, Options{}, memKeys{"anthropic": "k"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return a, srv.Close
}

func askWeb(t *testing.T, guides bool, text string) (tools []any, u Usage) {
	a, done := searchAPI(t, &tools)
	defer done()
	cfg := Config{API: a, Guides: guides, Server: fakeAdvisor}
	q := Question{ID: "1", Character: "c", Text: text}
	_, _, u, err := RespondUsage(context.Background(), cfg, q, cfg.Prompt(q), false, nil)
	if err != nil {
		t.Fatal(err)
	}
	return
}

func hasWebSearch(tools []any) (maxUses float64, ok bool) {
	for _, x := range tools {
		if m, _ := x.(map[string]any); m["type"] == "web_search_20250305" {
			n, _ := m["max_uses"].(float64)
			return n, true
		}
	}
	return 0, false
}

func TestSearchOfferedOnlyWhenFactsMiss(t *testing.T) {
	tools, u := askWeb(t, true, "How do I get to Riverglades from Orgrimmar?")
	if n, ok := hasWebSearch(tools); !ok || n != MaxWebSearches || MaxWebSearches != 3 {
		t.Errorf("miss: tools %v", tools)
	}
	if u.Searches != 2 || len(u.Sources) != 1 || u.Sources[0].Title != "Riverglades (guide)" {
		t.Errorf("usage %+v", u)
	}
	if got := WithSources("Take the boat.", u.Sources); !strings.Contains(got, "Sources: [Riverglades (guide)](https://www.wowhead.com/forever/zone=9)") {
		t.Errorf("sources %q", got)
	}
	tools, _ = askWeb(t, true, "What should I do next?")
	if _, ok := hasWebSearch(tools); ok {
		t.Errorf("facts answer: tools %v", tools)
	}
}

func TestSettingOffRemovesSearch(t *testing.T) {
	tools, _ := askWeb(t, false, "How do I get to Riverglades from Orgrimmar?")
	if _, ok := hasWebSearch(tools); ok {
		t.Errorf("setting off still offered search: %v", tools)
	}
	if strings.Contains(Config{API: &API{Adapter: provider.Anthropic{}}}.Prompt(Question{Text: "How do I get to Riverglades?"}), "Tactics: web") {
		t.Error("rule present with setting off")
	}
}

func TestWebGap(t *testing.T) {
	for text, want := range map[string]bool{
		"Which new dungeon was added to Forever?":        true,
		"How do I get to Riverglades from Orgrimmar?":    true,
		"Where does this staff drop?":                    true,
		"Which faction should I pick, Gelkis or Magram?": true,
		"What should I do next?":                         false,
		"Am I ready for the next level?":                 false,
	} {
		if got := WebGap(text, ""); got != want {
			t.Errorf("WebGap(%q) = %v", text, got)
		}
	}
	if WebGap("How do I get to Badlands from Orgrimmar?", "Travel route (from the advisor's travel engine):\nfly") {
		t.Error("a routed travel question is answered by the facts")
	}
}

func TestCLIArgvEnablesSearch(t *testing.T) {
	c := WithSearch(WithBrowse(Argv(Presets["claude"], "p", "mcp.json"), Presets["claude"]), Presets["claude"], "")
	j := strings.Join(c, " ")
	if !strings.Contains(j, "--tools WebFetch,WebSearch") || !strings.HasSuffix(strings.Split(j, "--allowedTools ")[1], "WebSearch") || !strings.Contains(j, "WebFetch(domain:wow-professions.com)") {
		t.Errorf("claude argv %s", j)
	}
	g := strings.Join(WithSearch(Argv(Presets["gemini"], "p", "mcp.json"), Presets["gemini"], "/x/policy-search.toml"), " ")
	if !strings.Contains(g, "--policy /x/policy-search.toml") || !strings.Contains(string(GeminiSearchPolicy()), "google_web_search") {
		t.Errorf("gemini argv %s", g)
	}
	if strings.Join(WithSearch(Presets["codex"], Presets["codex"], "x"), " ") != strings.Join(Presets["codex"], " ") {
		t.Error("codex argv changed")
	}
	if !CanSearch(Config{Command: Presets["gemini"]}) || CanSearch(Config{Command: Presets["codex"]}) || CanSearch(Config{API: &API{Adapter: provider.OpenAI{}}}) {
		t.Error("CanSearch")
	}
}

func TestForeverSourcesAreFetchable(t *testing.T) {
	for _, u := range []string{"https://www.wow-professions.com/guides/x", "https://us.forums.blizzard.com/en/wow/t/1", "https://www.reddit.com/r/wowforever/comments/1"} {
		if _, err := AllowedGuideURL(u); err != nil {
			t.Errorf("%s refused", u)
		}
	}
	for _, u := range []string{"https://www.reddit.com/r/wow/comments/1", "https://example.com/forever/x", "http://www.wowhead.com/forever/x"} {
		if _, err := AllowedGuideURL(u); err == nil {
			t.Errorf("%s allowed", u)
		}
	}
	if SearchNote(2) != "searched the web: 2 searches" || SearchNote(0) != "" {
		t.Error("SearchNote")
	}
}

func TestWebGapDungeonEntrance(t *testing.T) {
	route := "Travel route (from the advisor's travel engine):\nride to Stranglethorn Vale"
	for _, tc := range []struct {
		name, text, facts string
		want              bool
	}{
		{"unverified row", "Where is the Drowned City?", dungeons.UnverifiedEntrance + " The game data guesses Durotar", true},
		{"unverified row, a route", "How do I get to the Drowned City?", route + "\n" + dungeons.UnverifiedEntrance, true},
		{"missing row", "Where is the Drowned City dungeon?", "", true},
		{"missing row, no place", "How do I get to the Drowned City?", "Travel route (from the advisor's travel engine):\nThe advisor cannot place the destination 'Drowned City'.", true},
		{"verified row, routed", "How do I get to Reef Hold?", "entrance in Stranglethorn Vale (41.5, 62.2)\n" + route, false},
	} {
		if got := WebGap(tc.text, tc.facts); got != tc.want {
			t.Errorf("%s: WebGap = %v", tc.name, got)
		}
	}
}
