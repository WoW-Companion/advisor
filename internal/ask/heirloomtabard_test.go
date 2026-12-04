package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

// TestLimitFactsWordings: the wordings of gold, honor, heirloom, buff and stacking questions that the limit facts must answer with the line that says what the data holds.
func TestLimitFactsWordings(t *testing.T) {
	for _, tc := range []struct {
		q, has, not string
	}{
		{"Can I carry more than 200 gold?", "Gold and fees:", ""},
		{"Can I reach rank 10 in a month?", "Honor and PvP ranks:", ""},
		{"Can I reach rank 3 of Frostbolt?", "", "Honor and PvP ranks:"},
		{"Is Spirit of Zanza a flask or elixir?", "Potions, elixirs and flasks:", ""},
		{"Do heirloom items exist in this game?", "Heirlooms:", ""},
		{"Is there an heirloom that gives bonus experience for leveling?", "Heirlooms:", "Rested XP:"},
		{"Does Well Fed from two different foods stack?", "Cooking fires and food effects:", "Stack size:"},
		{"What is the stack size of Linen Cloth?", "Stack size:", ""},
		{"Does a new food replace the old Well Fed buff?", "Cooking fires and food effects:", "Stack size:"},
	} {
		got := LimitFacts(tc.q)
		if tc.has != "" && !strings.Contains(got, tc.has) {
			t.Errorf("%q: no %q line", tc.q, tc.has)
		}
		if tc.not != "" && strings.Contains(got, tc.not) {
			t.Errorf("%q: wrongly has %q", tc.q, tc.not)
		}
	}
}

func TestShortSpellAlias(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"What level is PW:S rank 4?", "What level is Power Word: Shield rank 4?"},
		{"When do I get pws rank 3", "When do I get Power Word: Shield rank 3"},
		{"SW:P rank 5 level?", "Shadow Word: Pain rank 5 level?"},
		{"Is SWD worth it?", "Is Shadow Word: Death worth it?"},
		{"Which pawns are best?", "Which pawns are best?"},
	} {
		if got := shortSpellAlias(tc.q); got != tc.want {
			t.Errorf("%q: %q, want %q", tc.q, got, tc.want)
		}
	}
}

func TestSpellRankLevelAsk(t *testing.T) {
	for _, tc := range []struct {
		q    string
		rank bool
	}{
		{"What level do I get Corruption rank 3?", true},
		{"When do I learn Sinister Strike rank 3?", true},
		{"Fireball rank 5 level?", true},
		{"What skill do I need to make Elixir of Wisdom?", false},
		{"What level is the Corruption recipe?", false},
	} {
		if got := spellRankLevelAsk.MatchString(tc.q) && !craftWord.MatchString(tc.q); got != tc.rank {
			t.Errorf("%q: %v, want %v", tc.q, got, tc.rank)
		}
	}
}

func TestTabardRow(t *testing.T) {
	if !tabardRow(store.Row{"slot": int64(19)}) || tabardRow(store.Row{"slot": int64(4)}) || tabardRow(store.Row{}) {
		t.Error("only a row in the tabard slot (19) is a tabard")
	}
}
