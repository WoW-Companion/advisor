package ask

import (
	"slices"
	"testing"
)

func TestEnchantShortNames(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want []string
	}{
		{"does crusader work on a two-handed weapon?", []string{"crusader"}},
		{"is the mongoose enchant better than crusader for a rogue?", []string{"crusader", "mongoose"}},
		{"what skill do i need for the fiery weapon enchant?", []string{"fiery weapon"}},
		{"how long does elixir of the mongoose last? use it on a weapon?", nil},
		{"what level do paladins learn crusader strike? is it a weapon skill?", nil},
		{"is crusader a good name?", nil},
	} {
		if got := enchantShortNames(tc.q); !slices.Equal(got, tc.want) {
			t.Errorf("enchantShortNames(%q) = %v, want %v", tc.q, got, tc.want)
		}
	}
}
