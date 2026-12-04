package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/provider"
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

// worldBenchmark are the Operator's past world questions with the key facts a right answer holds.
var worldBenchmark = []struct {
	q    string
	keys []string
}{
	{"Where is The Drowned City?", []string{"Vile Reef", "Stranglethorn"}},
	{"Where is Riverglades and how do I get there?", nil},
	{"Which Desolace centaur faction is best for a melee rogue?", []string{"Gelkis"}},
	{"Where can I buy rogue poisons near me?", nil},
	{"Where do I train Artisan skinning in Orgrimmar?", []string{"Thuwd"}},
	{"How do I get from Orgrimmar to the Badlands?", nil},
	{"How do I level skinning past 225?", nil},
}

// TestWorldBenchmarkRouting counts the benchmark questions that reach a web search: before (search only
// where the old data-gap rules said the facts had nothing) and after (every world or mixed question).
// Answer text needs a live search and is not measured here.
func TestWorldBenchmarkRouting(t *testing.T) {
	before, after := 0, 0
	for _, b := range worldBenchmark {
		if WebGap(b.q, "Facts: a weak row.") {
			before++
		}
		if KindOf(b.q).SearchesFirst() {
			after++
		} else {
			t.Errorf("%q does not search first", b.q)
		}
	}
	t.Logf("world benchmark routing: before %d/%d, after %d/%d", before, len(worldBenchmark), after, len(worldBenchmark))
	if after < 6 {
		t.Errorf("after = %d, want 6 or more", after)
	}
}
