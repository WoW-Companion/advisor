package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline guide lookup case: the Desolace centaur question, which the dataset cannot answer (it has no quest-reward rows and no
// faction-vendor reputation rows). The facts block says so, and with the lookup setting on the guide fetch tool is offered through a prompt
// that names the character fit and the copyright rule. Nothing is fetched. make offline-benchmark runs it.
func TestOfflineBenchmarkGuideLookupDesolace(t *testing.T) {
	const q = "I am moving to Desolace, and there are two quest lines for a Centaur faction. Which one provides the best reward for a Rogue?"
	cfg := ask.Config{SavedVariables: "../../testdata/foreverscribe/level30_caster.lua", API: &ask.API{}, Guides: true}
	question := ask.Question{Character: "Testrealm:Testmage", Text: q}
	if facts := ask.Facts(cfg, question); !strings.Contains(facts, "Dataset gap: our data has no quest-reward rows") {
		t.Errorf("the facts do not note the gap: %q", facts)
	}
	p := cfg.Prompt(question)
	for _, want := range []string{"guide_fetch", "class, spec and professions", "at most 3 pages", "wowhead.com/forever/search"} {
		if !strings.Contains(p, want) {
			t.Errorf("the prompt lacks %q", want)
		}
	}
	cfg.Guides = false
	if strings.Contains(cfg.Prompt(question), "guide_fetch") {
		t.Error("the lookup is offered with the setting off")
	}
}
