package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/provider"
	"github.com/WoW-Companion/advisor/internal/worldbench"
)

func TestKindOf(t *testing.T) {
	for text, want := range map[string]QKind{
		"What should I do next?":                          Personal,
		"What is in my bags?":                             Personal,
		"Am I ready for the next level?":                  Personal,
		"How much gold do I have?":                        Personal,
		"Where is The Drowned City?":                      World,
		"Which quest gives a rogue dagger in Duskwood?":   World,
		"Where do I train skinning near me?":              Mixed,
		"Which faction should my rogue pick in Desolace?": Mixed,
		"How do I get from Orgrimmar to the Badlands?":    World,
	} {
		if got := KindOf(text); got != want {
			t.Errorf("KindOf(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestDisagreementRule(t *testing.T) {
	cfg := Config{API: &API{Adapter: provider.Anthropic{}}, Guides: true}
	world := cfg.Prompt(Question{Text: "Where is The Drowned City?"})
	for _, want := range []string{"search the web first", "disagree", "answer with the web", "authority for the character's own state"} {
		if !strings.Contains(world, want) {
			t.Errorf("world prompt lacks %q", want)
		}
	}
	if p := cfg.Prompt(Question{Text: "What should I do next?"}); strings.Contains(p, "disagree") || strings.Contains(p, "search the web first") {
		t.Error("personal prompt carries the search rule")
	}
}

// TestWorldBenchmarkRouting counts the benchmark questions that reach a web search: before (search only
// where the old data-gap rules said the facts had nothing) and after (every world or mixed question).
// The answer text is checked by internal/worldbench (recorded answers, or make world-benchmark live).
func TestWorldBenchmarkRouting(t *testing.T) {
	before, after := 0, 0
	for _, c := range worldbench.Cases {
		b := struct{ q string }{c.Q}
		if WebGap(b.q, "Facts: a weak row.") {
			before++
		}
		if KindOf(b.q).SearchesFirst() {
			after++
		} else {
			t.Errorf("%q does not search first", b.q)
		}
	}
	t.Logf("world benchmark routing: before %d/%d, after %d/%d", before, len(worldbench.Cases), after, len(worldbench.Cases))
	if after != len(worldbench.Cases) {
		t.Errorf("after = %d, want %d", after, len(worldbench.Cases))
	}
}

// TestWorldBenchmarkPrompts: every benchmark question's prompt carries the search-first and disagreement rules.
func TestWorldBenchmarkPrompts(t *testing.T) {
	cfg := Config{API: &API{Adapter: provider.Anthropic{}}, Guides: true}
	for _, c := range worldbench.Cases {
		p := cfg.Prompt(Question{Text: c.Q})
		for _, want := range []string{"search the web first", "answer with the web"} {
			if !strings.Contains(p, want) {
				t.Errorf("%q: prompt lacks %q", c.Q, want)
			}
		}
	}
}
