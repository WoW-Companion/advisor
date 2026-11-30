package guideaudit

import (
	"os"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

func TestParse(t *testing.T) {
	es, err := Parse(strings.NewReader("# c\n- id: a-1\n  category: a\n  question: \"Q, with: colon?\"\n  facts: [\"x y\", \"z\"]\n"))
	if err != nil || len(es) != 1 || es[0].Question != "Q, with: colon?" || len(es[0].Facts) != 2 || es[0].Facts[0] != "x y" {
		t.Fatalf("%+v %v", es, err)
	}
	if _, err := Parse(strings.NewReader("- id: a\n  category: b\n")); err == nil {
		t.Error("an incomplete entry was accepted")
	}
}

func TestFactsInAndTactics(t *testing.T) {
	if n := FactsIn("The GELKIS clan, not magram.", []string{"gelkis", "Magram", "rep"}); n != 2 {
		t.Errorf("found %d", n)
	}
	if got := TacticsLabel("Tactics: guides · Levels: your game"); got != "guides" {
		t.Errorf("label %q", got)
	}
	if TacticsLabel("") != "" {
		t.Error("label from nothing")
	}
}

func TestResultPass(t *testing.T) {
	e := Entry{Facts: []string{"a", "b"}}
	for _, c := range []struct {
		r    Result
		want bool
	}{
		{Result{Entry: e, FactsFound: 2, Pages: 1, Sources: true}, true},
		{Result{Entry: e, FactsFound: 2, Pages: 1}, false},
		{Result{Entry: e, FactsFound: 1}, false},
		{Result{Entry: e, FactsFound: 2, Err: "error"}, false},
	} {
		if c.r.Pass() != c.want {
			t.Errorf("%+v", c.r)
		}
	}
}

// The shipped question set is 38 questions in 10 categories, and the pipeline offers guide pages or a web search for each.
func TestQuestionSetIsOfferedGuides(t *testing.T) {
	f, err := os.Open("../ask/testdata/guide_audit.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	es, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 38 || len(Categories(es)) != 10 {
		t.Errorf("%d questions in %d categories", len(es), len(Categories(es)))
	}
	cfg := ask.Config{API: &ask.API{}, Guides: true}
	for _, e := range es {
		if !cfg.GuidesFor(ask.Question{Text: e.Question}) && !ask.WebGap(e.Question, "") {
			t.Errorf("%s: no guide lookup offered", e.ID)
		}
	}
}
