package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

func TestProfessionQuestFacts(t *testing.T) {
	ds := store.NewDir("../../testdata/tradeskills_snapshot")
	for _, tc := range []struct{ q, want string }{
		{"Where do I start the Clamlette Surprise quest?", "- Cooking, Artisan rank (skill 225, character level 35): Clamlette Surprise quest, from Dirge Quikcleave at Gadgetzan, Tanaris"},
		{"Where is the Triage quest?", "First Aid, Artisan rank"},
		{"Is there a fishing quest for Artisan?", "Nat Pagle, Angler Extreme quest"},
		{"Does Alchemy have a profession quest?", "the guide gives no rank of Alchemy for a quest"},
	} {
		if got := ProfessionQuestFacts(ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("ProfessionQuestFacts(%q) = %q, want %q", tc.q, got, tc.want)
		}
	}
	for _, q := range []string{"Where is the Cooking trainer?", "Which quest should I do next?", "What level do I learn Frostbolt?"} {
		if got := ProfessionQuestFacts(ds, q); got != "" {
			t.Errorf("ProfessionQuestFacts(%q) = %q, want none", q, got)
		}
	}
	if got := ProfessionQuestFacts(nil, "Where is the Triage quest?"); got != "" {
		t.Errorf("ProfessionQuestFacts(nil store) = %q, want none", got)
	}
	for _, q := range []string{"When do daily quests reset?", "What weekly quests are there?"} {
		if !strings.Contains(LimitFacts(q), "Daily, weekly and repeatable quests:") {
			t.Errorf("LimitFacts(%q) has no daily quest line", q)
		}
	}
}
