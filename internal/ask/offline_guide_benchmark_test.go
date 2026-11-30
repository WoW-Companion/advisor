package ask

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/benchsummary"
)

// The guide-sourced part of the advice benchmark, with no network: what the guide tool may read for a profession
// answer. Each recorded wow-professions.com Forever leveling guide (the pages the profession benchmark compares plans with,
// in internal/professions/testdata/forever_guides.json) must be a page the tool may fetch, a look-alike address must not
// be, a profession question the facts cannot answer (where a recipe is learned, where a material is farmed) must be
// offered the guide lookup, and a leveling question the planner answers from the dataset must not send the model
// to a guide first.

type benchRow struct{ check, advisor, reference, source, result string }

func TestOfflineBenchmarkGuideSources(t *testing.T) {
	raw, err := os.ReadFile("../professions/testdata/forever_guides.json")
	if err != nil {
		t.Fatal(err)
	}
	var guides struct {
		Professions []struct {
			Profession string `json:"profession"`
			Source     string `json:"source"`
		} `json:"professions"`
	}
	if err := json.Unmarshal(raw, &guides); err != nil || len(guides.Professions) == 0 {
		t.Fatalf("forever_guides.json: %v", err)
	}
	var out []benchRow
	add := func(check, advisor, reference, source string, ok bool) {
		res := "match"
		if !ok {
			res = "differ: " + advisor + " (reference: " + reference + ")"
			t.Errorf("%s: %s, want %s", check, advisor, reference)
		}
		out = append(out, benchRow{check, advisor, reference, source, res})
	}
	for _, g := range guides.Professions {
		u, err := AllowedGuideURL(g.Source)
		got := "refused"
		if err == nil {
			got = "allowed, " + siteOf(u)
		}
		add(g.Profession+" Forever guide page may be read", got, "allowed, Wow-Professions", g.Source, err == nil && siteOf(u) == "Wow-Professions")
	}
	for _, bad := range []string{
		"http://www.wow-professions.com/forever/alchemy-leveling-guide",
		"https://www.wow-professions.com.evil.example/forever/alchemy-leveling-guide",
		"https://www.wow-professions.com/",
	} {
		_, err := AllowedGuideURL(bad)
		got := "refused"
		if err == nil {
			got = "allowed"
		}
		add("look-alike guide address "+bad, got, "refused", "guide site allowlist (guideSites)", err != nil)
	}
	for _, c := range []struct {
		q     string
		offer bool
	}{
		{"Where do I learn the Mooncloth Bag pattern for tailoring?", true},
		{"Where do I farm Runecloth for tailoring?", true},
		{"Which dungeon drops the Plans: Thorium Bracers blacksmithing recipe?", true},
		{"How do I level Alchemy from 150 to 225?", false},
		{"What is the cheapest way to level Cooking to 300?", false},
	} {
		got := GuideLookup(c.q)
		word := map[bool]string{true: "guide lookup offered", false: "no guide lookup"}
		add("profession question: "+c.q, word[got], word[c.offer], "docs/guide-audit.md; the profession plan answers leveling", got == c.offer)
	}
	results := make([]string, len(out))
	for i, r := range out {
		results[i] = r.result
	}
	fmt.Println(benchsummary.AreaLine("guide-sources", results))
	if path := os.Getenv("WOWC_BENCH_REPORT"); path != "" {
		var b strings.Builder
		b.WriteString("### Guide-sourced profession answers\n\n| Check | Advisor | Reference | Source | Result |\n| --- | --- | --- | --- | --- |\n")
		for _, r := range out {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", r.check, r.advisor, r.reference, r.source, r.result)
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		f.WriteString(b.String() + "\n")
	}
}
